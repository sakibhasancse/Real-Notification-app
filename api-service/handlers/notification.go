package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/notification-system/shared/config"
	"github.com/notification-system/shared/database"
	"github.com/notification-system/shared/kafka"
	"github.com/notification-system/shared/logger"
	"github.com/notification-system/shared/middleware"
	"github.com/notification-system/shared/models"
	sharedRedis "github.com/notification-system/shared/redis"
)

// Handler holds all dependencies for HTTP handlers.
type Handler struct {
	db       *database.DB
	redis    *sharedRedis.Client
	producer *kafka.Producer
	cfg      *config.Config
	log      *logger.Logger
}

// New creates a new Handler with all dependencies.
func New(db *database.DB, redis *sharedRedis.Client, producer *kafka.Producer, cfg *config.Config, log *logger.Logger) *Handler {
	return &Handler{
		db:       db,
		redis:    redis,
		producer: producer,
		cfg:      cfg,
		log:      log,
	}
}

// CreateNotification handles POST /api/v1/notifications
func (h *Handler) CreateNotification(c *fiber.Ctx) error {
	var req models.CreateNotificationRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "invalid request body",
			Code:  fiber.StatusBadRequest,
		})
	}

	// Validation
	if req.UserID == "" || req.Title == "" || req.Message == "" {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "user_id, title, and message are required",
			Code:  fiber.StatusBadRequest,
		})
	}

	if req.Priority == "" {
		req.Priority = models.PriorityNormal
	}

	// If no channels specified, get from user preferences
	if len(req.Channels) == 0 {
		channels, err := h.getUserPreferredChannels(c.Context(), req.UserID)
		if err != nil {
			h.log.Warn().Err(err).Str("user_id", req.UserID).Msg("failed to get user preferences, defaulting to email")
			req.Channels = []string{models.ChannelEmail}
		} else {
			req.Channels = channels
		}
	}

	// Insert notification into database
	notificationID := uuid.New().String()
	var scheduledAt *time.Time
	if req.ScheduledAt != nil {
		scheduledAt = req.ScheduledAt
	}

	_, err := h.db.Pool.Exec(c.Context(),
		`INSERT INTO notifications (id, user_id, title, message, priority, status, scheduled_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		notificationID, req.UserID, req.Title, req.Message, req.Priority, models.StatusPending, scheduledAt,
	)
	if err != nil {
		h.log.Error().Err(err).Msg("failed to insert notification")
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error: "failed to create notification",
			Code:  fiber.StatusInternalServerError,
		})
	}

	// Insert channel records
	for _, ch := range req.Channels {
		_, err := h.db.Pool.Exec(c.Context(),
			`INSERT INTO notification_channels (id, notification_id, channel, status)
			 VALUES ($1, $2, $3, $4)`,
			uuid.New().String(), notificationID, ch, models.StatusPending,
		)
		if err != nil {
			h.log.Error().Err(err).Str("channel", ch).Msg("failed to insert notification channel")
		}
	}

	// Publish to Kafka
	event := kafka.NotificationEvent{
		ID:          notificationID,
		UserID:      req.UserID,
		Title:       req.Title,
		Message:     req.Message,
		Priority:    req.Priority,
		Channels:    req.Channels,
		ScheduledAt: scheduledAt,
		Metadata:    req.Metadata,
		Attempt:     0,
		CreatedAt:   time.Now().UTC(),
	}

	if err := h.producer.Publish(c.Context(), event); err != nil {
		h.log.Error().Err(err).Str("notification_id", notificationID).Msg("failed to publish to kafka")
		// Update status to failed if Kafka publish fails
		h.db.Pool.Exec(c.Context(),
			`UPDATE notifications SET status = $1, updated_at = NOW() WHERE id = $2`,
			models.StatusFailed, notificationID,
		)
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error: "failed to queue notification",
			Code:  fiber.StatusInternalServerError,
		})
	}

	// Increment metrics
	middleware.NotificationsCreated.Inc()

	h.log.Info().Str("notification_id", notificationID).Strs("channels", req.Channels).Msg("notification created")

	return c.Status(fiber.StatusCreated).JSON(models.NotificationResponse{
		ID:          notificationID,
		UserID:      req.UserID,
		Title:       req.Title,
		Message:     req.Message,
		Priority:    req.Priority,
		Status:      models.StatusPending,
		Channels:    req.Channels,
		ScheduledAt: scheduledAt,
		CreatedAt:   time.Now().UTC(),
	})
}

// BatchCreateNotifications handles POST /api/v1/notifications/batch
func (h *Handler) BatchCreateNotifications(c *fiber.Ctx) error {
	var req models.BatchNotificationRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "invalid request body",
			Code:  fiber.StatusBadRequest,
		})
	}

	if len(req.Notifications) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "at least one notification is required",
			Code:  fiber.StatusBadRequest,
		})
	}

	if len(req.Notifications) > 1000 {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "maximum 1000 notifications per batch",
			Code:  fiber.StatusBadRequest,
		})
	}

	results := make([]models.NotificationResponse, 0, len(req.Notifications))
	events := make([]kafka.NotificationEvent, 0, len(req.Notifications))

	for _, n := range req.Notifications {
		if n.Priority == "" {
			n.Priority = models.PriorityNormal
		}
		if len(n.Channels) == 0 {
			n.Channels = []string{models.ChannelEmail}
		}

		notificationID := uuid.New().String()

		_, err := h.db.Pool.Exec(c.Context(),
			`INSERT INTO notifications (id, user_id, title, message, priority, status, scheduled_at)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			notificationID, n.UserID, n.Title, n.Message, n.Priority, models.StatusPending, n.ScheduledAt,
		)
		if err != nil {
			h.log.Error().Err(err).Msg("failed to insert batch notification")
			continue
		}

		for _, ch := range n.Channels {
			h.db.Pool.Exec(c.Context(),
				`INSERT INTO notification_channels (id, notification_id, channel, status) VALUES ($1, $2, $3, $4)`,
				uuid.New().String(), notificationID, ch, models.StatusPending,
			)
		}

		event := kafka.NotificationEvent{
			ID:          notificationID,
			UserID:      n.UserID,
			Title:       n.Title,
			Message:     n.Message,
			Priority:    n.Priority,
			Channels:    n.Channels,
			ScheduledAt: n.ScheduledAt,
			Metadata:    n.Metadata,
			Attempt:     0,
			CreatedAt:   time.Now().UTC(),
		}
		events = append(events, event)

		results = append(results, models.NotificationResponse{
			ID:          notificationID,
			UserID:      n.UserID,
			Title:       n.Title,
			Message:     n.Message,
			Priority:    n.Priority,
			Status:      models.StatusPending,
			Channels:    n.Channels,
			ScheduledAt: n.ScheduledAt,
			CreatedAt:   time.Now().UTC(),
		})
	}

	// Batch publish to Kafka
	if err := h.producer.PublishBatch(c.Context(), events); err != nil {
		h.log.Error().Err(err).Msg("failed to batch publish to kafka")
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error: "failed to queue batch notifications",
			Code:  fiber.StatusInternalServerError,
		})
	}

	h.log.Info().Int("count", len(results)).Msg("batch notifications created")

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"notifications": results,
		"total":         len(results),
	})
}

// GetNotification handles GET /api/v1/notifications/:id
func (h *Handler) GetNotification(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "notification id is required",
			Code:  fiber.StatusBadRequest,
		})
	}

	var n models.Notification
	err := h.db.Pool.QueryRow(c.Context(),
		`SELECT id, user_id, title, message, priority, status, scheduled_at, created_at, updated_at
		 FROM notifications WHERE id = $1`, id,
	).Scan(&n.ID, &n.UserID, &n.Title, &n.Message, &n.Priority, &n.Status, &n.ScheduledAt, &n.CreatedAt, &n.UpdatedAt)

	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse{
			Error: "notification not found",
			Code:  fiber.StatusNotFound,
		})
	}

	// Get channel statuses
	rows, err := h.db.Pool.Query(c.Context(),
		`SELECT id, notification_id, channel, status, attempts, last_error, sent_at, created_at
		 FROM notification_channels WHERE notification_id = $1`, id,
	)
	if err == nil {
		defer rows.Close()
		var channels []models.NotificationChannel
		for rows.Next() {
			var ch models.NotificationChannel
			rows.Scan(&ch.ID, &ch.NotificationID, &ch.Channel, &ch.Status, &ch.Attempts, &ch.LastError, &ch.SentAt, &ch.CreatedAt)
			channels = append(channels, ch)
		}

		return c.JSON(fiber.Map{
			"notification": n,
			"channels":     channels,
		})
	}

	return c.JSON(n)
}

// ListNotifications handles GET /api/v1/notifications
func (h *Handler) ListNotifications(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))
	status := c.Query("status")
	userID := c.Query("user_id")

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize

	// Build query
	query := `SELECT id, user_id, title, message, priority, status, scheduled_at, created_at, updated_at FROM notifications`
	countQuery := `SELECT COUNT(*) FROM notifications`
	var args []interface{}
	var conditions []string
	argIdx := 1

	if status != "" {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, status)
		argIdx++
	}
	if userID != "" {
		conditions = append(conditions, fmt.Sprintf("user_id = $%d", argIdx))
		args = append(args, userID)
		argIdx++
	}

	if len(conditions) > 0 {
		where := " WHERE "
		for i, cond := range conditions {
			if i > 0 {
				where += " AND "
			}
			where += cond
		}
		query += where
		countQuery += where
	}

	// Get total count
	var total int64
	h.db.Pool.QueryRow(c.Context(), countQuery, args...).Scan(&total)

	// Add pagination
	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", argIdx, argIdx+1)
	args = append(args, pageSize, offset)

	rows, err := h.db.Pool.Query(c.Context(), query, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error: "failed to query notifications",
			Code:  fiber.StatusInternalServerError,
		})
	}
	defer rows.Close()

	var notifications []models.Notification
	for rows.Next() {
		var n models.Notification
		rows.Scan(&n.ID, &n.UserID, &n.Title, &n.Message, &n.Priority, &n.Status, &n.ScheduledAt, &n.CreatedAt, &n.UpdatedAt)
		notifications = append(notifications, n)
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))

	return c.JSON(models.PaginatedResponse{
		Data:       notifications,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	})
}

// GetUserPreferences handles GET /api/v1/users/:id/preferences
func (h *Handler) GetUserPreferences(c *fiber.Ctx) error {
	userID := c.Params("id")

	// Try cache first
	cached, err := h.redis.GetCachedUserPreferences(c.Context(), userID)
	if err == nil && cached != "" {
		var prefs []models.UserPreference
		json.Unmarshal([]byte(cached), &prefs)
		return c.JSON(fiber.Map{
			"user_id":     userID,
			"preferences": prefs,
			"cached":      true,
		})
	}

	rows, err := h.db.Pool.Query(c.Context(),
		`SELECT id, user_id, channel, enabled, quiet_hours_start, quiet_hours_end
		 FROM user_preferences WHERE user_id = $1`, userID,
	)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error: "failed to query preferences",
			Code:  fiber.StatusInternalServerError,
		})
	}
	defer rows.Close()

	var prefs []models.UserPreference
	for rows.Next() {
		var p models.UserPreference
		rows.Scan(&p.ID, &p.UserID, &p.Channel, &p.Enabled, &p.QuietHoursStart, &p.QuietHoursEnd)
		prefs = append(prefs, p)
	}

	// Cache preferences
	prefsJSON, _ := json.Marshal(prefs)
	h.redis.CacheUserPreferences(c.Context(), userID, string(prefsJSON))

	return c.JSON(fiber.Map{
		"user_id":     userID,
		"preferences": prefs,
		"cached":      false,
	})
}

// UpdateUserPreferences handles PUT /api/v1/users/:id/preferences
func (h *Handler) UpdateUserPreferences(c *fiber.Ctx) error {
	userID := c.Params("id")

	var prefs []models.UserPreference
	if err := c.BodyParser(&prefs); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "invalid request body",
			Code:  fiber.StatusBadRequest,
		})
	}

	for _, p := range prefs {
		_, err := h.db.Pool.Exec(c.Context(),
			`INSERT INTO user_preferences (id, user_id, channel, enabled, quiet_hours_start, quiet_hours_end)
			 VALUES ($1, $2, $3, $4, $5, $6)
			 ON CONFLICT (user_id, channel) 
			 DO UPDATE SET enabled = $4, quiet_hours_start = $5, quiet_hours_end = $6, updated_at = NOW()`,
			uuid.New().String(), userID, p.Channel, p.Enabled, p.QuietHoursStart, p.QuietHoursEnd,
		)
		if err != nil {
			h.log.Error().Err(err).Str("channel", p.Channel).Msg("failed to update preference")
		}
	}

	// Invalidate cache
	h.redis.RDB.Del(c.Context(), fmt.Sprintf("prefs:%s", userID))

	return c.JSON(fiber.Map{
		"message": "preferences updated",
		"user_id": userID,
	})
}

// GenerateToken handles POST /api/v1/auth/token
func (h *Handler) GenerateToken(c *fiber.Ctx) error {
	var req models.TokenRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "invalid request body",
			Code:  fiber.StatusBadRequest,
		})
	}

	if req.UserID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "user_id is required",
			Code:  fiber.StatusBadRequest,
		})
	}

	token, expiresAt, err := middleware.GenerateJWT(req.UserID, h.cfg.JWT.Secret, h.cfg.JWT.Expiration)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error: "failed to generate token",
			Code:  fiber.StatusInternalServerError,
		})
	}

	return c.JSON(models.TokenResponse{
		Token:     token,
		ExpiresAt: expiresAt,
	})
}

func (h *Handler) getUserPreferredChannels(ctx context.Context, userID string) ([]string, error) {
	rows, err := h.db.Pool.Query(ctx,
		`SELECT channel FROM user_preferences WHERE user_id = $1 AND enabled = true`, userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var channels []string
	for rows.Next() {
		var ch string
		rows.Scan(&ch)
		channels = append(channels, ch)
	}

	if len(channels) == 0 {
		return []string{models.ChannelEmail}, nil
	}
	return channels, nil
}
