package routes

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/notification-system/shared/config"
	"github.com/notification-system/shared/database"
	"github.com/notification-system/shared/logger"
	"github.com/notification-system/shared/middleware"

	"github.com/notification-system/api-service/handlers"
)

// Setup configures all routes for the API service.
func Setup(app *fiber.App, h *handlers.Handler, db *database.DB, cfg *config.Config, log *logger.Logger) {
	api := app.Group("/api/v1")

	// Public routes (no auth needed)
	api.Post("/auth/token", h.GenerateToken)

	// Rate limiter
	api.Use(middleware.RateLimiter(1000, 1*time.Minute))

	// API-key authenticated routes (primary path for SDK clients)
	apiKeyRoutes := api.Group("", middleware.APIKeyAuth(db.Pool))
	apiKeyRoutes.Post("/notifications", h.CreateNotification)
	apiKeyRoutes.Post("/notifications/batch", h.BatchCreateNotifications)
	apiKeyRoutes.Get("/notifications/:id", h.GetNotification)
	apiKeyRoutes.Get("/notifications", h.ListNotifications)
	apiKeyRoutes.Post("/users", h.CreateUser)
	apiKeyRoutes.Get("/users/:id/preferences", h.GetUserPreferences)
	apiKeyRoutes.Put("/users/:id/preferences", h.UpdateUserPreferences)

	// In-App inbox (JWT for end-user access)
	jwtRoutes := api.Group("", middleware.JWTAuth(cfg.JWT.Secret, log))
	jwtRoutes.Get("/inapp/messages", h.ListInAppMessages)
	jwtRoutes.Patch("/inapp/messages/:id/read", h.MarkInAppRead)
	jwtRoutes.Post("/inapp/messages/read-all", h.MarkAllInAppRead)
}
