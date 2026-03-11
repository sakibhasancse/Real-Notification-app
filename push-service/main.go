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

	notificationv1 "github.com/notification-system/proto/notification/v1"
	"github.com/notification-system/shared/config"
	"github.com/notification-system/shared/logger"
	"github.com/notification-system/shared/middleware"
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
	redis *sharedRedis.Client
	log   *logger.Logger
}

func (s *pushServer) SendNotification(ctx context.Context, req *notificationv1.SendNotificationRequest) (*notificationv1.SendNotificationResponse, error) {
	log := s.log.WithNotificationID(req.NotificationId).WithUserID(req.UserId)

	// Build push message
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

	data, err := json.Marshal(msg)
	if err != nil {
		log.Error().Err(err).Msg("failed to marshal push message")
		return &notificationv1.SendNotificationResponse{
			Success:      false,
			ErrorMessage: "failed to serialize message",
			Status:       notificationv1.Status_STATUS_FAILED,
		}, nil
	}

	// Publish to Redis pub/sub channel
	if err := s.redis.PublishNotification(ctx, "push-notifications", string(data)); err != nil {
		log.Error().Err(err).Msg("failed to publish push notification to redis")
		middleware.NotificationsProcessed.WithLabelValues("push", "failed").Inc()
		return &notificationv1.SendNotificationResponse{
			Success:      false,
			ErrorMessage: "failed to publish to push channel",
			Status:       notificationv1.Status_STATUS_FAILED,
		}, nil
	}

	messageID := uuid.New().String()
	log.Info().
		Str("message_id", messageID).
		Str("priority", req.Priority.String()).
		Msg("🔔 push notification published to Redis pub/sub")

	middleware.NotificationsProcessed.WithLabelValues("push", "success").Inc()

	return &notificationv1.SendNotificationResponse{
		Success:   true,
		MessageId: messageID,
		Status:    notificationv1.Status_STATUS_SENT,
	}, nil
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

	log.Info().Msg("starting push notification service (mock)")

	// Initialize Redis for pub/sub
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
	notificationv1.RegisterNotificationChannelServiceServer(s, &pushServer{redis: redisClient, log: log})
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
