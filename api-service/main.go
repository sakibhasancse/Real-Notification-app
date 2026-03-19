package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/adaptor/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/notification-system/shared/config"
	"github.com/notification-system/shared/database"
	"github.com/notification-system/shared/kafka"
	"github.com/notification-system/shared/logger"
	"github.com/notification-system/shared/middleware"
	sharedRedis "github.com/notification-system/shared/redis"

	"github.com/notification-system/api-service/handlers"
	"github.com/notification-system/api-service/routes"
)

func main() {
	cfg := config.Load()
	log := logger.New("api-service")

	log.Info().Msg("starting notification API service")

	// Initialize database
	db, err := database.New(cfg.Database, log)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}
	defer db.Close()

	// Run migrations
	ctx := context.Background()
	if err := db.RunMigrations(ctx); err != nil {
		log.Fatal().Err(err).Msg("failed to run migrations")
	}

	// Initialize Redis
	redisClient, err := sharedRedis.New(cfg.Redis, log)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to redis")
	}
	defer redisClient.Close()

	// Initialize Kafka producer
	producer := kafka.NewProducer(cfg.Kafka, log)
	defer producer.Close()

	// Create Fiber app
	app := fiber.New(fiber.Config{
		AppName:      "Notification API Service",
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"error": err.Error(),
				"code":  code,
			})
		},
	})

	// Global middleware
	app.Use(recover.New())
	app.Use(cors.New())
	app.Use(middleware.MetricsMiddleware())
	app.Use(middleware.RequestLogger(log))

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":    "ok",
			"service":   "api-service",
			"timestamp": time.Now().UTC(),
		})
	})

	// Prometheus metrics endpoint
	app.Get("/metrics", adaptor.HTTPHandler(promhttp.Handler()))

	// Initialize handlers
	h := handlers.New(db, redisClient, producer, cfg, log)

	// Setup routes
	routes.Setup(app, h, db, cfg, log)

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := app.Listen(":" + cfg.Server.Port); err != nil {
			log.Fatal().Err(err).Msg("failed to start server")
		}
	}()

	log.Info().Str("port", cfg.Server.Port).Msg("API service started")

	<-quit
	log.Info().Msg("shutting down API service")

	if err := app.ShutdownWithTimeout(10 * time.Second); err != nil {
		log.Error().Err(err).Msg("error during shutdown")
	}

	_ = log
	_ = log
}

func init() {
	// Suppress default Go logger
	log.SetFlags(0)
}
