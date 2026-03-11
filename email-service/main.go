package main

import (
	"context"
	"math/rand"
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

	notificationv1 "github.com/notification-system/proto/notification/v1"
	"github.com/notification-system/shared/config"
	"github.com/notification-system/shared/database"
	"github.com/notification-system/shared/logger"
	"github.com/notification-system/shared/middleware"
)

type emailServer struct {
	notificationv1.UnimplementedNotificationChannelServiceServer
	db  *database.DB
	log *logger.Logger
}

func (s *emailServer) SendNotification(ctx context.Context, req *notificationv1.SendNotificationRequest) (*notificationv1.SendNotificationResponse, error) {
	start := time.Now()
	log := s.log.WithNotificationID(req.NotificationId).WithUserID(req.UserId)

	// Simulate email sending latency (100-500ms)
	delay := time.Duration(100+rand.Intn(400)) * time.Millisecond
	time.Sleep(delay)

	messageID := uuid.New().String()

	log.Info().
		Str("to", req.RecipientEmail).
		Str("subject", req.Title).
		Str("message_id", messageID).
		Str("priority", req.Priority.String()).
		Dur("simulated_latency", delay).
		Msg("📧 email sent successfully")

	// Store in database
	if s.db != nil {
		_, err := s.db.Pool.Exec(ctx,
			`UPDATE notification_channels 
			 SET status = 'sent', sent_at = NOW(), updated_at = NOW()
			 WHERE notification_id = $1 AND channel = 'email'`,
			req.NotificationId,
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

	// Initialize database (optional for email mock)
	var db *database.DB
	dbConn, err := database.New(cfg.Database, log)
	if err != nil {
		log.Warn().Err(err).Msg("database not available, email service running without persistence")
	} else {
		db = dbConn
		defer db.Close()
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
	notificationv1.RegisterNotificationChannelServiceServer(s, &emailServer{db: db, log: log})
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
