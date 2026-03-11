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
	"github.com/notification-system/shared/logger"
	"github.com/notification-system/shared/middleware"
)

type smsServer struct {
	notificationv1.UnimplementedNotificationChannelServiceServer
	log *logger.Logger
}

func (s *smsServer) SendNotification(ctx context.Context, req *notificationv1.SendNotificationRequest) (*notificationv1.SendNotificationResponse, error) {
	start := time.Now()
	log := s.log.WithNotificationID(req.NotificationId).WithUserID(req.UserId)

	// Simulate SMS sending latency (50-300ms)
	delay := time.Duration(50+rand.Intn(250)) * time.Millisecond
	time.Sleep(delay)

	// Simulate 95% success rate
	if rand.Float64() < 0.05 {
		log.Warn().
			Str("to", req.RecipientPhone).
			Msg("📱 SMS delivery failed (simulated)")

		middleware.NotificationsProcessed.WithLabelValues("sms", "failed").Inc()

		return &notificationv1.SendNotificationResponse{
			Success:      false,
			ErrorMessage: "SMS gateway temporarily unavailable (simulated failure)",
			Status:       notificationv1.Status_STATUS_FAILED,
		}, nil
	}

	messageID := uuid.New().String()

	log.Info().
		Str("to", req.RecipientPhone).
		Str("message", truncate(req.Message, 160)).
		Str("message_id", messageID).
		Str("priority", req.Priority.String()).
		Dur("simulated_latency", delay).
		Msg("📱 SMS sent successfully")

	duration := time.Since(start).Seconds()
	middleware.NotificationsProcessed.WithLabelValues("sms", "success").Inc()
	middleware.NotificationProcessingDuration.WithLabelValues("sms").Observe(duration)

	return &notificationv1.SendNotificationResponse{
		Success:   true,
		MessageId: messageID,
		Status:    notificationv1.Status_STATUS_SENT,
	}, nil
}

func (s *smsServer) SendBatchNotification(ctx context.Context, req *notificationv1.SendBatchRequest) (*notificationv1.SendBatchResponse, error) {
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

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

func main() {
	cfg := config.Load()
	log := logger.New("sms-service")

	log.Info().Msg("starting SMS service (mock)")

	// Metrics server
	go func() {
		mux := http.NewServeMux()
		mux.Handle("/metrics", promhttp.Handler())
		mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"status":"ok","service":"sms-service"}`))
		})
		log.Info().Msg("metrics server listening on :9092")
		http.ListenAndServe(":9092", mux)
	}()

	// gRPC server
	port := "50052"
	_ = cfg

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to listen")
	}

	s := grpc.NewServer()
	notificationv1.RegisterNotificationChannelServiceServer(s, &smsServer{log: log})
	reflection.Register(s)

	go func() {
		log.Info().Str("port", port).Msg("SMS gRPC server listening")
		if err := s.Serve(lis); err != nil {
			log.Fatal().Err(err).Msg("failed to serve")
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("shutting down SMS service")
	s.GracefulStop()
}
