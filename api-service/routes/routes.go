package routes

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/notification-system/shared/config"
	"github.com/notification-system/shared/logger"
	"github.com/notification-system/shared/middleware"

	"github.com/notification-system/api-service/handlers"
)

// Setup configures all routes for the API service.
func Setup(app *fiber.App, h *handlers.Handler, cfg *config.Config, log *logger.Logger) {
	api := app.Group("/api/v1")

	// Public routes
	api.Post("/auth/token", h.GenerateToken)

	// Rate limiter for API routes
	api.Use(middleware.RateLimiter(100, 1*time.Minute))

	// Protected routes
	protected := api.Group("", middleware.JWTAuth(cfg.JWT.Secret, log))

	// Notification routes
	protected.Post("/notifications", h.CreateNotification)
	protected.Post("/notifications/batch", h.BatchCreateNotifications)
	protected.Get("/notifications/:id", h.GetNotification)
	protected.Get("/notifications", h.ListNotifications)

	// User preference routes
	protected.Get("/users/:id/preferences", h.GetUserPreferences)
	protected.Put("/users/:id/preferences", h.UpdateUserPreferences)
}
