package main

import (
	"context"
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
	"github.com/notification-system/shared/logger"
	sharedRedis "github.com/notification-system/shared/redis"
	"github.com/notification-system/websocket-gateway/hub"
)

func main() {
	cfg := config.Load()
	log := logger.New("websocket-gateway")

	log.Info().Msg("starting WebSocket gateway")

	// Initialize Redis
	redisClient, err := sharedRedis.New(cfg.Redis, log)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to redis")
	}
	defer redisClient.Close()

	// Create WebSocket hub
	wsHub := hub.New(redisClient, cfg, log)

	// Start Redis subscriber for push notifications
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go wsHub.SubscribeToNotifications(ctx)

	// Create Fiber app
	app := fiber.New(fiber.Config{
		AppName:      "WebSocket Gateway",
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	})

	app.Use(recover.New())
	app.Use(cors.New())

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":      "ok",
			"service":     "websocket-gateway",
			"connections": wsHub.ConnectionCount(),
			"timestamp":   time.Now().UTC(),
		})
	})

	// Metrics
	app.Get("/metrics", adaptor.HTTPHandler(promhttp.Handler()))

	// WebSocket endpoint
	app.Use("/ws", wsHub.UpgradeMiddleware())
	app.Get("/ws", wsHub.HandleWebSocket())

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		port := cfg.Server.Port
		if port == "8080" {
			port = "8083"
		}
		if err := app.Listen(":" + port); err != nil {
			log.Fatal().Err(err).Msg("failed to start server")
		}
	}()

	log.Info().Msg("WebSocket gateway started")

	<-quit
	log.Info().Msg("shutting down WebSocket gateway")
	cancel()
	wsHub.CloseAll()
	app.ShutdownWithTimeout(5 * time.Second)
}
