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

	"github.com/notification-system/admin-api/handlers"
	"github.com/notification-system/shared/config"
	"github.com/notification-system/shared/database"
	"github.com/notification-system/shared/kafka"
	"github.com/notification-system/shared/logger"
	"github.com/notification-system/shared/middleware"
)

func main() {
	cfg := config.Load()
	log := logger.New("admin-api")

	log.Info().Msg("starting admin API service")

	db, err := database.New(cfg.Database, log)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}
	defer db.Close()

	ctx := context.Background()
	if err := db.RunMigrations(ctx); err != nil {
		log.Fatal().Err(err).Msg("failed to run migrations")
	}

	producer := kafka.NewProducer(cfg.Kafka, log)
	defer producer.Close()

	app := fiber.New(fiber.Config{
		AppName:      "Notification Admin API",
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{"error": err.Error(), "code": code})
		},
	})

	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization,X-Tenant-ID,x-tenant-id,X-Requested-With",
	}))
	app.Use(middleware.MetricsMiddleware())
	app.Use(middleware.RequestLogger(log))

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "service": "admin-api", "timestamp": time.Now().UTC()})
	})
	app.Get("/metrics", adaptor.HTTPHandler(promhttp.Handler()))

	h := handlers.New(db.Pool, producer, cfg, log)

	api := app.Group("/admin/v1")
	api.Post("/auth/login", h.AuthLogin)
	api.Post("/auth/signup", h.AuthSignup)

	// Apply JWT authentication to all other admin routes
	api.Use(middleware.JWTAuth(cfg.JWT.Secret, log))

	api.Get("/users", h.ListUsers)
	api.Put("/users/:id", h.UpdateUser)
	api.Delete("/users/:id", h.DeleteUser)

	api.Post("/accounts", h.CreateAccount)
	api.Get("/accounts/:id", h.GetAccount)
	api.Get("/accounts", h.ListAccounts)

	api.Post("/accounts/:id/applications", h.CreateApplication)
	api.Get("/accounts/:id/applications", h.ListApplications)

	api.Post("/applications/:id/api-keys", h.CreateAPIKey)
	api.Get("/applications/:id/api-keys", h.ListAPIKeys)
	api.Delete("/api-keys/:id", h.RevokeAPIKey)

	api.Post("/templates", h.CreateTemplate)
	api.Put("/templates/:id", h.UpdateTemplate)
	api.Get("/templates", h.ListTemplates)
	api.Post("/templates/preview", h.PreviewTemplate)

	api.Get("/notifications", h.ListNotifications)
	api.Get("/notifications/:id", h.GetNotificationDetail)
	api.Post("/notifications/:id/retry", h.RetryNotification)

	api.Get("/stats/summary", h.GetStatsSummary)

	// Provider Configuration routes
	api.Get("/providers/audit", h.ListAllProviderAuditLogs)        // must be before /:id
	api.Get("/providers", h.ListProviders)
	api.Post("/providers", h.CreateProvider)
	api.Get("/providers/:id", h.GetProvider)
	api.Put("/providers/:id", h.UpdateProvider)
	api.Delete("/providers/:id", h.DeleteProvider)
	api.Patch("/providers/:id/toggle", h.ToggleProvider)
	api.Patch("/providers/:id/set-default", h.SetDefaultProvider)
	api.Post("/providers/:id/test", h.TestProvider)
	api.Get("/providers/:id/health", h.GetProviderHealth)
	api.Get("/providers/:id/audit", h.ListProviderAuditLogs)

	// Fallback chain routes
	api.Get("/channels/:channel/fallback", h.GetFallbackChain)
	api.Put("/channels/:channel/fallback", h.UpdateFallbackChain)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	port := getEnv("ADMIN_SERVER_PORT", "8082")
	go func() {
		if err := app.Listen(":" + port); err != nil {
			log.Fatal().Err(err).Msg("failed to start server")
		}
	}()

	log.Info().Str("port", port).Msg("admin API service started")

	<-quit
	log.Info().Msg("shutting down admin API service")
	if err := app.ShutdownWithTimeout(10 * time.Second); err != nil {
		log.Error().Err(err).Msg("error during shutdown")
	}

	_ = log
	_ = log
}

func init() {
	log.SetFlags(0)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
