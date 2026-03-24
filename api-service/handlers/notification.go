package handlers

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"text/template"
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

// CreateUser handles POST /api/v1/users
func (h *Handler) CreateUser(c *fiber.Ctx) error {
	tenant := middleware.GetTenantContext(c)

	var req struct {
		Email string `json:"email"`
		Phone string `json:"phone"`
		Name  string `json:"name"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{Error: "invalid request body", Code: 400})
	}

	id := uuid.New().String()
	_, err := h.db.Pool.Exec(c.Context(),
		`INSERT INTO users (id, application_id, account_id, email, phone, name)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		id, tenant.ApplicationID, tenant.AccountID, req.Email, req.Phone, req.Name,
	)
	if err != nil {
		h.log.Error().Err(err).Msg("failed to create user")
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{Error: "failed to create user", Code: 500})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"id":             id,
		"email":          req.Email,
		"phone":          req.Phone,
		"name":           req.Name,
		"account_id":     tenant.AccountID,
		"application_id": tenant.ApplicationID,
	})
}

// CreateNotification handles POST /api/v1/notifications
func (h *Handler) CreateNotification(c *fiber.Ctx) error {
	tenant := middleware.GetTenantContext(c)

	var req models.CreateNotificationRequest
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

	if req.Priority == "" {
		req.Priority = models.PriorityNormal
	}

	// Resolve template if provided
	if req.TemplateID != nil && *req.TemplateID != "" {
		if err := h.applyTemplate(c.Context(), req.TemplateID, req.Variables, &req); err != nil {
			h.log.Warn().Err(err).Str("template_id", *req.TemplateID).Msg("template resolution failed, using raw content")
		}
	}

	if req.Title == "" || req.Message == "" {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "title and message are required (or provide a valid template_id)",
			Code:  fiber.StatusBadRequest,
		})
	}

	// If no channels specified, get from user preferences
	if len(req.Channels) == 0 {
		channels, err := h.getUserPreferredChannels(c.Context(), req.UserID)
		if err != nil {
			req.Channels = []string{models.ChannelEmail}
		} else {
			req.Channels = channels
		}
	}

	traceID := uuid.New().String()
	notificationID := uuid.New().String()

	var scheduledAt *time.Time
	if req.ScheduledAt != nil {
		scheduledAt = req.ScheduledAt
	}

	// Insert notification record
	_, err := h.db.Pool.Exec(c.Context(),
		`INSERT INTO notifications (id, application_id, account_id, user_id, template_id, title, message, priority, status, scheduled_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		notificationID, tenant.ApplicationID, tenant.AccountID, req.UserID,
		req.TemplateID, req.Title, req.Message, req.Priority, models.StatusPending, scheduledAt,
	)
	if err != nil {
		h.log.Error().Err(err).Msg("failed to insert notification")
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error: "failed to create notification",
			Code:  fiber.StatusInternalServerError,
		})
	}

	// Per-channel: insert delivery record and publish to channel-specific Kafka topic
	for _, ch := range req.Channels {
		channelID := uuid.New().String()
		_, err := h.db.Pool.Exec(c.Context(),
			`INSERT INTO notification_channels (id, notification_id, application_id, account_id, channel, status)
			 VALUES ($1, $2, $3, $4, $5, $6)`,
			channelID, notificationID, tenant.ApplicationID, tenant.AccountID, ch, models.StatusPending,
		)
		if err != nil {
			h.log.Error().Err(err).Str("channel", ch).Msg("failed to insert notification channel")
			continue
		}

		event := kafka.NotificationEvent{
			ID:            notificationID,
			AccountID:     tenant.AccountID,
			ApplicationID: tenant.ApplicationID,
			UserID:        req.UserID,
			TraceID:       traceID,
			Title:         req.Title,
			Message:       req.Message,
			Priority:      req.Priority,
			Channel:       ch,
			ScheduledAt:   scheduledAt,
			Metadata:      req.Metadata,
			Variables:     req.Variables,
			Attempt:       0,
			MaxAttempts:   h.cfg.Kafka.MaxRetries,
			CreatedAt:     time.Now().UTC(),
		}

		topic := kafka.TopicForChannel(ch)
		if publishErr := h.producer.PublishToTopic(c.Context(), topic, event); publishErr != nil {
			h.log.Error().Err(publishErr).Str("channel", ch).Str("topic", topic).Msg("failed to publish to kafka")
		}
	}

	middleware.NotificationsCreated.Inc()
	h.log.Info().Str("notification_id", notificationID).Strs("channels", req.Channels).Str("trace_id", traceID).Msg("notification created")

	return c.Status(fiber.StatusCreated).JSON(models.NotificationResponse{
		ID:            notificationID,
		ApplicationID: tenant.ApplicationID,
		AccountID:     tenant.AccountID,
		UserID:        req.UserID,
		Title:         req.Title,
		Message:       req.Message,
		Priority:      req.Priority,
		Status:        models.StatusPending,
		Channels:      req.Channels,
		ScheduledAt:   scheduledAt,
		CreatedAt:     time.Now().UTC(),
	})
}

// BatchCreateNotifications handles POST /api/v1/notifications/batch
func (h *Handler) BatchCreateNotifications(c *fiber.Ctx) error {
	tenant := middleware.GetTenantContext(c)

	var req models.BatchNotificationRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{Error: "invalid request body", Code: 400})
	}

	if len(req.Notifications) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{Error: "at least one notification is required", Code: 400})
	}
	if len(req.Notifications) > 1000 {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{Error: "maximum 1000 notifications per batch", Code: 400})
	}

	results := make([]models.NotificationResponse, 0, len(req.Notifications))
	traceID := uuid.New().String()

	for _, n := range req.Notifications {
		if n.Priority == "" {
			n.Priority = models.PriorityNormal
		}
		if len(n.Channels) == 0 {
			n.Channels = []string{models.ChannelEmail}
		}

		notificationID := uuid.New().String()
		_, err := h.db.Pool.Exec(c.Context(),
			`INSERT INTO notifications (id, application_id, account_id, user_id, title, message, priority, status, scheduled_at)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
			notificationID, tenant.ApplicationID, tenant.AccountID,
			n.UserID, n.Title, n.Message, n.Priority, models.StatusPending, n.ScheduledAt,
		)
		if err != nil {
			h.log.Error().Err(err).Msg("failed to insert batch notification")
			continue
		}

		for _, ch := range n.Channels {
			h.db.Pool.Exec(c.Context(),
				`INSERT INTO notification_channels (id, notification_id, application_id, account_id, channel, status)
				 VALUES ($1, $2, $3, $4, $5, $6)`,
				uuid.New().String(), notificationID, tenant.ApplicationID, tenant.AccountID, ch, models.StatusPending,
			)
			event := kafka.NotificationEvent{
				ID:            notificationID,
				AccountID:     tenant.AccountID,
				ApplicationID: tenant.ApplicationID,
				UserID:        n.UserID,
				TraceID:       traceID,
				Title:         n.Title,
				Message:       n.Message,
				Priority:      n.Priority,
				Channel:       ch,
				ScheduledAt:   n.ScheduledAt,
				Metadata:      n.Metadata,
				Attempt:       0,
				MaxAttempts:   h.cfg.Kafka.MaxRetries,
				CreatedAt:     time.Now().UTC(),
			}
			h.producer.PublishToTopic(c.Context(), kafka.TopicForChannel(ch), event)
		}

		results = append(results, models.NotificationResponse{
			ID:            notificationID,
			ApplicationID: tenant.ApplicationID,
			AccountID:     tenant.AccountID,
			UserID:        n.UserID,
			Title:         n.Title,
			Message:       n.Message,
			Priority:      n.Priority,
			Status:        models.StatusPending,
			Channels:      n.Channels,
			ScheduledAt:   n.ScheduledAt,
			CreatedAt:     time.Now().UTC(),
		})
	}

	h.log.Info().Int("count", len(results)).Str("trace_id", traceID).Msg("batch notifications created")
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"notifications": results,
		"total":         len(results),
		"trace_id":      traceID,
	})
}

// GetNotification handles GET /api/v1/notifications/:id
func (h *Handler) GetNotification(c *fiber.Ctx) error {
	tenant := middleware.GetTenantContext(c)
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{Error: "notification id is required", Code: 400})
	}

	var n models.Notification
	err := h.db.Pool.QueryRow(c.Context(),
		`SELECT id, application_id, account_id, user_id, title, message, priority, status, scheduled_at, created_at, updated_at
		 FROM notifications WHERE id = $1 AND account_id = $2`, id, tenant.AccountID,
	).Scan(&n.ID, &n.ApplicationID, &n.AccountID, &n.UserID, &n.Title, &n.Message, &n.Priority, &n.Status, &n.ScheduledAt, &n.CreatedAt, &n.UpdatedAt)

	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse{Error: "notification not found", Code: 404})
	}

	rows, err := h.db.Pool.Query(c.Context(),
		`SELECT id, notification_id, channel, provider, status, attempts, last_error, sent_at, created_at
		 FROM notification_channels WHERE notification_id = $1`, id,
	)
	var channels []models.NotificationChannel
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var ch models.NotificationChannel
			rows.Scan(&ch.ID, &ch.NotificationID, &ch.Channel, &ch.Provider, &ch.Status, &ch.Attempts, &ch.LastError, &ch.SentAt, &ch.CreatedAt)
			channels = append(channels, ch)
		}
	}

	return c.JSON(fiber.Map{
		"notification": n,
		"channels":     channels,
	})
}

// ListNotifications handles GET /api/v1/notifications
func (h *Handler) ListNotifications(c *fiber.Ctx) error {
	tenant := middleware.GetTenantContext(c)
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

	query := `SELECT id, application_id, account_id, user_id, title, message, priority, status, scheduled_at, created_at, updated_at FROM notifications WHERE account_id = $1`
	countQuery := `SELECT COUNT(*) FROM notifications WHERE account_id = $1`
	args := []interface{}{tenant.AccountID}
	argIdx := 2

	if status != "" {
		query += fmt.Sprintf(" AND status = $%d", argIdx)
		countQuery += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, status)
		argIdx++
	}
	if userID != "" {
		query += fmt.Sprintf(" AND user_id = $%d", argIdx)
		countQuery += fmt.Sprintf(" AND user_id = $%d", argIdx)
		args = append(args, userID)
		argIdx++
	}

	var total int64
	h.db.Pool.QueryRow(c.Context(), countQuery, args...).Scan(&total)

	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", argIdx, argIdx+1)
	args = append(args, pageSize, offset)

	rows, err := h.db.Pool.Query(c.Context(), query, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{Error: "failed to query notifications", Code: 500})
	}
	defer rows.Close()

	var notifications []models.Notification
	for rows.Next() {
		var n models.Notification
		rows.Scan(&n.ID, &n.ApplicationID, &n.AccountID, &n.UserID, &n.Title, &n.Message, &n.Priority, &n.Status, &n.ScheduledAt, &n.CreatedAt, &n.UpdatedAt)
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

	cached, err := h.redis.GetCachedUserPreferences(c.Context(), userID)
	if err == nil && cached != "" {
		var prefs []models.UserPreference
		json.Unmarshal([]byte(cached), &prefs)
		return c.JSON(fiber.Map{"user_id": userID, "preferences": prefs, "cached": true})
	}

	rows, err := h.db.Pool.Query(c.Context(),
		`SELECT id, user_id, channel, enabled, quiet_hours_start, quiet_hours_end FROM user_preferences WHERE user_id = $1`, userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{Error: "failed to query preferences", Code: 500})
	}
	defer rows.Close()

	var prefs []models.UserPreference
	for rows.Next() {
		var p models.UserPreference
		rows.Scan(&p.ID, &p.UserID, &p.Channel, &p.Enabled, &p.QuietHoursStart, &p.QuietHoursEnd)
		prefs = append(prefs, p)
	}

	prefsJSON, _ := json.Marshal(prefs)
	h.redis.CacheUserPreferences(c.Context(), userID, string(prefsJSON))
	return c.JSON(fiber.Map{"user_id": userID, "preferences": prefs, "cached": false})
}

// UpdateUserPreferences handles PUT /api/v1/users/:id/preferences
func (h *Handler) UpdateUserPreferences(c *fiber.Ctx) error {
	userID := c.Params("id")

	var prefs []models.UserPreference
	if err := c.BodyParser(&prefs); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{Error: "invalid request body", Code: 400})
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

	h.redis.RDB.Del(c.Context(), fmt.Sprintf("prefs:%s", userID))
	return c.JSON(fiber.Map{"message": "preferences updated", "user_id": userID})
}

// GenerateToken handles POST /api/v1/auth/token
func (h *Handler) GenerateToken(c *fiber.Ctx) error {
	var req models.TokenRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{Error: "invalid request body", Code: 400})
	}
	if req.UserID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{Error: "user_id is required", Code: 400})
	}

	token, expiresAt, err := middleware.GenerateJWT(req.UserID, h.cfg.JWT.Secret, h.cfg.JWT.Expiration)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{Error: "failed to generate token", Code: 500})
	}

	return c.JSON(models.TokenResponse{Token: token, ExpiresAt: expiresAt})
}

// ListInAppMessages handles GET /api/v1/inapp/messages
func (h *Handler) ListInAppMessages(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	h.log.Debug().Str("user_id", userID).Msg("fetching in-app messages")
	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))
	unreadOnly := c.Query("unread_only") == "true"

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	var globalCount int64
	err := h.db.Pool.QueryRow(c.Context(), "SELECT COUNT(*) FROM inapp_messages").Scan(&globalCount)
	if err != nil {
		h.log.Error().Err(err).Msg("failed to count inapp_messages")
	}
	h.log.Debug().Int64("global_count", globalCount).Msg("total messages in DB according to api-service")

	rows, _ := h.db.Pool.Query(c.Context(), "SELECT tablename FROM pg_catalog.pg_tables WHERE schemaname = 'public'")
	var tables []string
	for rows.Next() {
		var t string
		rows.Scan(&t)
		tables = append(tables, t)
	}
	h.log.Debug().Strs("tables", tables).Msg("tables visible to api-service")

	query := `SELECT id, notification_id, user_id, title, message, priority, is_read, read_at, created_at FROM inapp_messages WHERE user_id = $1`
	args := []interface{}{userID}
	if unreadOnly {
		query += " AND is_read = false"
	}
	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
	args = append(args, pageSize, offset)

	rows, err = h.db.Pool.Query(c.Context(), query, args...)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{Error: "failed to query messages", Code: 500})
	}
	defer rows.Close()

	var messages []models.InAppMessage
	for rows.Next() {
		var m models.InAppMessage
		if scanErr := rows.Scan(&m.ID, &m.NotificationID, &m.UserID, &m.Title, &m.Message, &m.Priority, &m.IsRead, &m.ReadAt, &m.CreatedAt); scanErr != nil {
			h.log.Error().Err(scanErr).Msg("failed to scan inapp message")
			continue
		}
		messages = append(messages, m)
	}
	h.log.Debug().Int("count", len(messages)).Str("user_id", userID).Msg("fetched in-app messages")

	var total int64
	h.db.Pool.QueryRow(c.Context(), `SELECT COUNT(*) FROM inapp_messages WHERE user_id = $1`, userID).Scan(&total)

	return c.JSON(models.PaginatedResponse{
		Data:       messages,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: int(math.Ceil(float64(total) / float64(pageSize))),
	})
}

// MarkInAppRead handles PATCH /api/v1/inapp/messages/:id/read
func (h *Handler) MarkInAppRead(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	msgID := c.Params("id")
	h.db.Pool.Exec(c.Context(),
		`UPDATE inapp_messages SET is_read = true, read_at = NOW() WHERE id = $1 AND user_id = $2`,
		msgID, userID,
	)
	return c.JSON(fiber.Map{"message": "marked as read", "id": msgID})
}

// MarkAllInAppRead handles POST /api/v1/inapp/messages/read-all
func (h *Handler) MarkAllInAppRead(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	h.db.Pool.Exec(c.Context(),
		`UPDATE inapp_messages SET is_read = true, read_at = NOW() WHERE user_id = $1 AND is_read = false`,
		userID,
	)
	return c.JSON(fiber.Map{"message": "all messages marked as read"})
}

// ─────────────────────────────────────────────
// Internal helpers
// ─────────────────────────────────────────────

func (h *Handler) applyTemplate(ctx context.Context, templateID *string, variables map[string]string, req *models.CreateNotificationRequest) error {
	var subject, body, bodyHTML string
	err := h.db.Pool.QueryRow(ctx,
		`SELECT subject, body, body_html FROM notification_templates WHERE id = $1 AND is_active = true`,
		*templateID,
	).Scan(&subject, &body, &bodyHTML)
	if err != nil {
		return fmt.Errorf("template not found: %w", err)
	}

	data := make(map[string]interface{})
	for k, v := range variables {
		data[k] = v
	}

	rendered, err := renderTemplate(body, data)
	if err == nil {
		req.Message = rendered
	}
	if subject != "" {
		renderedSubject, err := renderTemplate(subject, data)
		if err == nil {
			req.Title = renderedSubject
		}
	}
	return nil
}

func renderTemplate(tmplStr string, data interface{}) (string, error) {
	tmpl, err := template.New("notif").Parse(tmplStr)
	if err != nil {
		return tmplStr, err
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return tmplStr, err
	}
	return buf.String(), nil
}

func (h *Handler) getUserPreferredChannels(ctx context.Context, userID string) ([]string, error) {
	rows, err := h.db.Pool.Query(ctx,
		`SELECT channel FROM user_preferences WHERE user_id = $1 AND enabled = true`, userID)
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

// generateAPIKey creates a new API key (32 random bytes, base16 encoded with prefix).
func generateAPIKey(prefix string) (raw, hash, keyPrefix string, err error) {
	b := make([]byte, 32)
	if _, err = rand.Read(b); err != nil {
		return
	}
	raw = prefix + hex.EncodeToString(b)
	sum := sha256.Sum256([]byte(raw))
	hash = hex.EncodeToString(sum[:])
	if len(raw) >= 12 {
		keyPrefix = raw[:12]
	} else {
		keyPrefix = raw
	}
	return
}
