package main

import (
	"context"
	"encoding/json"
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

	"github.com/notification-system/push-service/adapters"
	notificationv1 "github.com/notification-system/proto/notification/v1"
	"github.com/notification-system/shared/config"
	"github.com/notification-system/shared/crypto"
	"github.com/notification-system/shared/database"
	"github.com/notification-system/shared/logger"
	"github.com/notification-system/shared/middleware"
	"github.com/notification-system/shared/models"
	sharedRedis "github.com/notification-system/shared/redis"
)

// PushMessage matches the WebSocket gateway PushMessage struct.
type PushMessage struct {
	NotificationID string            `json:"notification_id"`
	UserID         string            `json:"user_id"`
	Title          string            `json:"title"`
	Message        string            `json:"message"`
	Priority       string            `json:"priority"`
	Channel        string            `json:"channel"`
	Metadata       map[string]string `json:"metadata,omitempty"`
	Timestamp      time.Time         `json:"timestamp"`
}

type pushServer struct {
	notificationv1.UnimplementedNotificationChannelServiceServer
	db    *database.DB
	redis *sharedRedis.Client
	log   *logger.Logger
}

func (s *pushServer) SendNotification(ctx context.Context, req *notificationv1.SendNotificationRequest) (*notificationv1.SendNotificationResponse, error) {
	start := time.Now()
	log := s.log.WithNotificationID(req.NotificationId).WithUserID(req.UserId)

	messageID := uuid.New().String()

	var accountID string
	err := s.db.Pool.QueryRow(ctx, `SELECT account_id FROM notifications WHERE id = $1`, req.NotificationId).Scan(&accountID)
	if err != nil {
		log.Error().Err(err).Msg("failed to find account_id for notification")
		return &notificationv1.SendNotificationResponse{Success: false, ErrorMessage: "account not found", Status: notificationv1.Status_STATUS_FAILED}, nil
	}

	chain, err := s.redis.GetCachedFallbackChain(ctx, accountID, "push")
	if err != nil || len(chain) == 0 {
		rows, err := s.db.Pool.Query(ctx, 
			`SELECT id, provider_type, name, credentials_encrypted, environment 
			 FROM provider_configs 
			 WHERE account_id = $1 AND channel = 'push' AND is_enabled = true 
			 ORDER BY fallback_order ASC`, accountID)
		if err == nil {
			for rows.Next() {
				var p models.ProviderConfig
				rows.Scan(&p.ID, &p.ProviderType, &p.Name, &p.CredentialsEncrypted, &p.Environment)
				chain = append(chain, p)
			}
			rows.Close()
			if len(chain) > 0 {
				s.redis.CacheFallbackChain(ctx, accountID, "push", chain)
			}
		}
	}

	if len(chain) == 0 {
		return &notificationv1.SendNotificationResponse{Success: false, ErrorMessage: "no active push providers configured", Status: notificationv1.Status_STATUS_FAILED}, nil
	}

	var finalErr error
	var sentProviderID string
	for i, provider := range chain {
		log.Info().Str("provider", provider.Name).Int("order", i).Msg("attempting Push delivery via provider")
		
		creds, _ := crypto.DecryptCredentials(provider.CredentialsEncrypted)
		sender, err := adapters.NewSender(provider, creds)
		if err != nil {
			finalErr = err
			s.recordHealth(ctx, provider.ID, "error", err)
			continue
		}

		err = sender.Send(ctx, req.Metadata["push_token"], req.Title, req.Message, req.Metadata)
		if err == nil {
			sentProviderID = provider.ID
			s.recordHealth(ctx, provider.ID, "active", nil)
			finalErr = nil
			break
		}
		
		log.Warn().Err(err).Str("provider", provider.Name).Msg("provider delivery failed, falling back if available")
		s.recordHealth(ctx, provider.ID, "error", err)
		finalErr = err
	}

	if finalErr != nil {
		middleware.NotificationsProcessed.WithLabelValues("push", "failed").Inc()
		return &notificationv1.SendNotificationResponse{Success: false, ErrorMessage: finalErr.Error(), Status: notificationv1.Status_STATUS_FAILED}, nil
	}

	log.Info().
		Str("to_token", req.Metadata["push_token"]).
		Str("provider_id", sentProviderID).
		Msg("🔔 push notification sent successfully via adapter")

	if s.db != nil {
		_, err := s.db.Pool.Exec(ctx,
			`UPDATE notification_channels 
			 SET status = 'sent', provider = $1, sent_at = NOW(), updated_at = NOW()
			 WHERE notification_id = $2 AND channel = 'push'`,
			sentProviderID, req.NotificationId,
		)
		if err != nil {
			log.Error().Err(err).Msg("failed to update push channel status in db")
		}
	}

	// Also publish to Redis for the WebSocket gateway to consume (in-app live update)
	msg := PushMessage{
		NotificationID: req.NotificationId,
		UserID:         req.UserId,
		Title:          req.Title,
		Message:        req.Message,
		Priority:       req.Priority.String(),
		Channel:        "push",
		Metadata:       req.Metadata,
		Timestamp:      time.Now().UTC(),
	}
	if data, err := json.Marshal(msg); err == nil {
		s.redis.PublishNotification(ctx, "push-notifications", string(data))
	}

	duration := time.Since(start).Seconds()
	middleware.NotificationsProcessed.WithLabelValues("push", "success").Inc()
	middleware.NotificationProcessingDuration.WithLabelValues("push").Observe(duration)

	return &notificationv1.SendNotificationResponse{
		Success:   true,
		MessageId: messageID,
		Status:    notificationv1.Status_STATUS_SENT,
	}, nil
}

func (s *pushServer) recordHealth(ctx context.Context, providerID, status string, err error) {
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

func (s *pushServer) SendBatchNotification(ctx context.Context, req *notificationv1.SendBatchRequest) (*notificationv1.SendBatchResponse, error) {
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
	log := logger.New("push-service")

	log.Info().Msg("starting push notification service")

	// Initialize database
	var db *database.DB
	dbConn, err := database.New(cfg.Database, log)
	if err != nil {
		log.Warn().Err(err).Msg("database not available, push service restricted")
	} else {
		db = dbConn
		defer db.Close()
	}

	// Initialize Redis for pub/sub & caching
	redisClient, err := sharedRedis.New(cfg.Redis, log)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to redis")
	}
	defer redisClient.Close()

	// Metrics server
	go func() {
		mux := http.NewServeMux()
		mux.Handle("/metrics", promhttp.Handler())
		mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"status":"ok","service":"push-service"}`))
		})
		log.Info().Msg("metrics server listening on :9093")
		http.ListenAndServe(":9093", mux)
	}()

	// gRPC server
	port := "50053"

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to listen")
	}

	s := grpc.NewServer()
	notificationv1.RegisterNotificationChannelServiceServer(s, &pushServer{db: db, redis: redisClient, log: log})
	reflection.Register(s)

	go func() {
		log.Info().Str("port", port).Msg("push gRPC server listening")
		if err := s.Serve(lis); err != nil {
			log.Fatal().Err(err).Msg("failed to serve")
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("shutting down push service")
	s.GracefulStop()
}
