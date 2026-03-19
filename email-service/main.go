package main

import (
	"context"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/notification-system/email-service/adapters"
	notificationv1 "github.com/notification-system/proto/notification/v1"
	"github.com/notification-system/shared/config"
	"github.com/notification-system/shared/crypto"
	"github.com/notification-system/shared/database"
	"github.com/notification-system/shared/logger"
	"github.com/notification-system/shared/middleware"
	"github.com/notification-system/shared/models"
	sharedRedis "github.com/notification-system/shared/redis"
)

type emailServer struct {
	notificationv1.UnimplementedNotificationChannelServiceServer
	db    *database.DB
	redis *sharedRedis.Client
	log   *logger.Logger
}

func (s *emailServer) SendNotification(ctx context.Context, req *notificationv1.SendNotificationRequest) (*notificationv1.SendNotificationResponse, error) {
	start := time.Now()
	log := s.log.WithNotificationID(req.NotificationId).WithUserID(req.UserId)

	messageID := uuid.New().String()

	// 1. Get AccountID from Notification
	var accountID string
	err := s.db.Pool.QueryRow(ctx, `SELECT account_id FROM notifications WHERE id = $1`, req.NotificationId).Scan(&accountID)
	if err != nil {
		log.Error().Err(err).Msg("failed to find account_id for notification")
		return &notificationv1.SendNotificationResponse{Success: false, ErrorMessage: "account not found", Status: notificationv1.Status_STATUS_FAILED}, nil
	}

	// 2. Fetch Fallback Chain
	chain, err := s.redis.GetCachedFallbackChain(ctx, accountID, "email")
	if err != nil || len(chain) == 0 {
		rows, err := s.db.Pool.Query(ctx, 
			`SELECT id, provider_type, name, credentials_encrypted, environment 
			 FROM provider_configs 
			 WHERE account_id = $1 AND channel = 'email' AND is_enabled = true 
			 ORDER BY fallback_order ASC`, accountID)
		if err == nil {
			for rows.Next() {
				var p models.ProviderConfig
				rows.Scan(&p.ID, &p.ProviderType, &p.Name, &p.CredentialsEncrypted, &p.Environment)
				chain = append(chain, p)
			}
			rows.Close()
			if len(chain) > 0 {
				s.redis.CacheFallbackChain(ctx, accountID, "email", chain)
			}
		}
	}

	if len(chain) == 0 {
		return &notificationv1.SendNotificationResponse{Success: false, ErrorMessage: "no active email providers configured", Status: notificationv1.Status_STATUS_FAILED}, nil
	}

	// 3. Attempt Delivery (Fallback loop)
	var finalErr error
	var sentProviderID string
	for i, provider := range chain {
		log.Info().Str("provider", provider.Name).Int("order", i).Msg("attempting delivery via provider")
		
		creds, _ := crypto.DecryptCredentials(provider.CredentialsEncrypted)
		sender, err := adapters.NewSender(provider, creds)
		if err != nil {
			finalErr = err
			s.recordHealth(ctx, provider.ID, "error", err)
			continue
		}

		err = sender.Send(ctx, req.RecipientEmail, req.Title, req.Message)
		if err == nil {
			// Success!
			sentProviderID = provider.ID
			s.recordHealth(ctx, provider.ID, "active", nil)
			finalErr = nil
			break
		}
		
		// Failed, record and move to next
		log.Warn().Err(err).Str("provider", provider.Name).Msg("provider delivery failed, falling back if available")
		s.recordHealth(ctx, provider.ID, "error", err)
		finalErr = err
	}

	if finalErr != nil {
		return &notificationv1.SendNotificationResponse{Success: false, ErrorMessage: finalErr.Error(), Status: notificationv1.Status_STATUS_FAILED}, nil
	}

	log.Info().
		Str("to", req.RecipientEmail).
		Str("provider_id", sentProviderID).
		Msg("📧 email sent successfully via adapter")

	// Store in database
	if s.db != nil {
		_, err := s.db.Pool.Exec(ctx,
			`UPDATE notification_channels 
			 SET status = 'sent', provider = $1, sent_at = NOW(), updated_at = NOW()
			 WHERE notification_id = $2 AND channel = 'email'`,
			sentProviderID, req.NotificationId,
		)
		if err != nil {
			log.Error().Err(err).Msg("failed to update email channel status in db")
		}
	}

	duration := time.Since(start).Seconds()
	middleware.NotificationsProcessed.WithLabelValues("email", "success").Inc()
	middleware.NotificationProcessingDuration.WithLabelValues("email").Observe(duration)

	return &notificationv1.SendNotificationResponse{
		Success:   true,
		MessageId: messageID,
		Status:    notificationv1.Status_STATUS_SENT,
	}, nil
}

func (s *emailServer) recordHealth(ctx context.Context, providerID, status string, err error) {
	var errStr *string
	if err != nil {
		e := err.Error()
		errStr = &e
	}

	if status == "active" {
		s.db.Pool.Exec(ctx,
			`INSERT INTO provider_health_status (id, provider_id, status, last_success_at, success_count_24h, updated_at)
			 VALUES ($1, $2, 'active', NOW(), 1, NOW())
			 ON CONFLICT (provider_id) DO UPDATE SET
			   status = 'active', last_success_at = NOW(),
			   success_count_24h = provider_health_status.success_count_24h + 1,
			   updated_at = NOW()`,
			uuid.New().String(), providerID)
	} else {
		s.db.Pool.Exec(ctx,
			`INSERT INTO provider_health_status (id, provider_id, status, last_failure_at, last_error, failure_count_24h, updated_at)
			 VALUES ($1, $2, 'error', NOW(), $3, 1, NOW())
			 ON CONFLICT (provider_id) DO UPDATE SET
			   status = 'error', last_failure_at = NOW(), last_error = $3,
			   failure_count_24h = provider_health_status.failure_count_24h + 1,
			   updated_at = NOW()`,
			uuid.New().String(), providerID, errStr)
	}
}

func (s *emailServer) SendBatchNotification(ctx context.Context, req *notificationv1.SendBatchRequest) (*notificationv1.SendBatchResponse, error) {
	var results []*notificationv1.SendNotificationResponse
	var totalSent, totalFailed int32

	for _, n := range req.Notifications {
		resp, err := s.SendNotification(ctx, n)
		if err != nil {
			totalFailed++
			results = append(results, &notificationv1.SendNotificationResponse{
				Success:      false,
				ErrorMessage: err.Error(),
				Status:       notificationv1.Status_STATUS_FAILED,
			})
		} else {
			if resp.Success {
				totalSent++
			} else {
				totalFailed++
			}
			results = append(results, resp)
		}
	}

	return &notificationv1.SendBatchResponse{
		Results:     results,
		TotalSent:   totalSent,
		TotalFailed: totalFailed,
	}, nil
}

func main() {
	cfg := config.Load()
	log := logger.New("email-service")

	log.Info().Msg("starting email service (mock)")

	// Initialize database
	var db *database.DB
	dbConn, err := database.New(cfg.Database, log)
	if err != nil {
		log.Warn().Err(err).Msg("database not available, email service restricted")
	} else {
		db = dbConn
		defer db.Close()
	}

	// Initialize Redis
	redisClient, err := sharedRedis.New(cfg.Redis, log)
	if err != nil {
		log.Warn().Err(err).Msg("redis not available, fallback chain cache disabled")
	} else {
		defer redisClient.Close()
	}

	// Metrics server
	go func() {
		mux := http.NewServeMux()
		mux.Handle("/metrics", promhttp.Handler())
		mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"status":"ok","service":"email-service"}`))
		})
		log.Info().Msg("metrics server listening on :9091")
		http.ListenAndServe(":9091", mux)
	}()

	// gRPC server
	port := cfg.GRPC.Port
	if port != "50051" {
		port = "50051"
	}

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to listen")
	}

	s := grpc.NewServer()
	notificationv1.RegisterNotificationChannelServiceServer(s, &emailServer{db: db, redis: redisClient, log: log})
	reflection.Register(s)

	go func() {
		log.Info().Str("port", port).Msg("email gRPC server listening")
		if err := s.Serve(lis); err != nil {
			log.Fatal().Err(err).Msg("failed to serve")
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("shutting down email service")
	s.GracefulStop()
}
