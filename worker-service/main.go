package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/notification-system/shared/config"
	"github.com/notification-system/shared/database"
	"github.com/notification-system/shared/kafka"
	"github.com/notification-system/shared/logger"
	sharedRedis "github.com/notification-system/shared/redis"

	"github.com/notification-system/worker-service/processor"
)

func main() {
	cfg := config.Load()
	log := logger.New("worker-service")

	log.Info().Msg("starting notification worker service")

	// Initialize database
	db, err := database.New(cfg.Database, log)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}
	defer db.Close()

	// Initialize Redis
	redisClient, err := sharedRedis.New(cfg.Redis, log)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to redis")
	}
	defer redisClient.Close()

	// Initialize Kafka consumer and producer (for DLQ)
	topics := []string{
		cfg.Kafka.NotifyTopic,
		cfg.Kafka.WebSocketTopic,
		cfg.Kafka.InAppTopic,
	}
	consumer := kafka.NewMultiTopicConsumer(cfg.Kafka, topics, cfg.Kafka.ConsumerGroup, log)
	defer consumer.Close()

	producer := kafka.NewProducer(cfg.Kafka, log)
	defer producer.Close()

	// Initialize processor
	proc, err := processor.New(cfg, db, redisClient, producer, log)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to create processor")
	}
	defer proc.Close()

	// Metrics server
	go func() {
		mux := http.NewServeMux()
		mux.Handle("/metrics", promhttp.Handler())
		mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"status":"ok","service":"worker-service"}`))
		})
		log.Info().Msg("metrics server listening on :9090")
		if err := http.ListenAndServe(":9090", mux); err != nil {
			log.Error().Err(err).Msg("metrics server failed")
		}
	}()

	// Start consuming
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		if err := consumer.Consume(ctx, proc.ProcessNotification); err != nil {
			log.Error().Err(err).Msg("consumer error")
		}
	}()

	log.Info().Msg("worker service started, consuming notifications")

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("shutting down worker service")
	cancel()
}
