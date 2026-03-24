package handlers

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"strconv"
	"text/template"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/notification-system/shared/config"
	"github.com/notification-system/shared/kafka"
	"github.com/notification-system/shared/logger"
	"github.com/notification-system/shared/models"
)

// Handler holds dependencies for admin endpoints.
type Handler struct {
	db       *pgxpool.Pool
	producer *kafka.Producer
	cfg      *config.Config
	log      *logger.Logger
}

// New creates a new admin API handler.
func New(db *pgxpool.Pool, producer *kafka.Producer, cfg *config.Config, log *logger.Logger) *Handler {
	return &Handler{
		db:       db,
		producer: producer,
		cfg:      cfg,
		log:      log,
	}
}

// CreateAccount POST /admin/v1/accounts
func (h *Handler) CreateAccount(c *fiber.Ctx) error {
	role := c.Locals("role")
	if role != "ADMIN" {
		return c.Status(403).JSON(models.ErrorResponse{Error: "forbidden: administration only", Code: 403})
	}

	var a models.Account
	if err := c.BodyParser(&a); err != nil {
		return c.Status(400).JSON(models.ErrorResponse{Error: "invalid body", Code: 400})
	}
	a.ID = uuid.New().String()
	if a.Plan == "" {
		a.Plan = models.PlanFree
	}
	if a.QuotaPerDay == 0 {
		a.QuotaPerDay = 10000
	}

	_, err := h.db.Exec(c.Context(),
		`INSERT INTO accounts (id, name, email, plan, status, quota_per_day) VALUES ($1, $2, $3, $4, 'active', $5)`,
		a.ID, a.Name, a.Email, a.Plan, a.QuotaPerDay,
	)
	if err != nil {
		return c.Status(500).JSON(models.ErrorResponse{Error: "failed to create account", Code: 500})
	}
	return c.Status(201).JSON(a)
}

// GetAccount GET /admin/v1/accounts/:id
func (h *Handler) GetAccount(c *fiber.Ctx) error {
	id := c.Params("id")
	accountID := c.Locals("account_id")
	
	// If not system admin, can only see their own account
	if accountID != nil && accountID.(string) != id {
		return c.Status(403).JSON(models.ErrorResponse{Error: "forbidden", Code: 403})
	}

	var a models.Account
	err := h.db.QueryRow(c.Context(), `SELECT id, name, email, plan, status, quota_per_day, created_at FROM accounts WHERE id = $1`, id).
		Scan(&a.ID, &a.Name, &a.Email, &a.Plan, &a.Status, &a.QuotaPerDay, &a.CreatedAt)
	if err != nil {
		return c.Status(404).JSON(models.ErrorResponse{Error: "account not found", Code: 404})
	}
	return c.JSON(a)
}

// ListAccounts GET /admin/v1/accounts
func (h *Handler) ListAccounts(c *fiber.Ctx) error {
	accountID := c.Locals("account_id")
	query := `SELECT id, name, email, plan, status, quota_per_day, created_at FROM accounts`
	var args []interface{}
	
	if accountID != nil {
		query += ` WHERE id = $1`
		args = append(args, accountID)
	}
	query += ` ORDER BY created_at DESC`

	rows, err := h.db.Query(c.Context(), query, args...)
	if err != nil {
		return c.Status(500).JSON(models.ErrorResponse{Error: "db error", Code: 500})
	}
	defer rows.Close()

	accounts := []models.Account{}
	for rows.Next() {
		var a models.Account
		rows.Scan(&a.ID, &a.Name, &a.Email, &a.Plan, &a.Status, &a.QuotaPerDay, &a.CreatedAt)
		accounts = append(accounts, a)
	}
	if accounts == nil {
		accounts = []models.Account{}
	}
	return c.JSON(accounts)
}

// CreateApplication POST /admin/v1/accounts/:id/applications
func (h *Handler) CreateApplication(c *fiber.Ctx) error {
	targetAccountID := c.Params("id")
	accountID := c.Locals("account_id")
	role := c.Locals("role")

	if role != "ADMIN" && (accountID == nil || accountID.(string) != targetAccountID) {
		return c.Status(403).JSON(models.ErrorResponse{Error: "forbidden", Code: 403})
	}

	var app models.Application
	if err := c.BodyParser(&app); err != nil {
		return c.Status(400).JSON(models.ErrorResponse{Error: "invalid body", Code: 400})
	}
	app.ID = uuid.New().String()
	app.AccountID = targetAccountID

	_, err := h.db.Exec(c.Context(),
		`INSERT INTO applications (id, account_id, name, description, status) VALUES ($1, $2, $3, $4, 'active')`,
		app.ID, app.AccountID, app.Name, app.Description,
	)
	if err != nil {
		return c.Status(500).JSON(models.ErrorResponse{Error: "failed to create app", Code: 500})
	}
	return c.Status(201).JSON(app)
}

// ListApplications GET /admin/v1/accounts/:id/applications
func (h *Handler) ListApplications(c *fiber.Ctx) error {
	accountID := c.Locals("account_id")
	targetAccountID := c.Params("id")
	
	// If not system admin, can only see own applications
	if accountID != nil && accountID.(string) != targetAccountID {
		return c.Status(403).JSON(models.ErrorResponse{Error: "forbidden", Code: 403})
	}

	rows, _ := h.db.Query(c.Context(), `SELECT id, account_id, name, description, status, created_at FROM applications WHERE account_id = $1 ORDER BY created_at DESC`, targetAccountID)
	defer rows.Close()

	apps := []models.Application{}
	for rows.Next() {
		var a models.Application
		rows.Scan(&a.ID, &a.AccountID, &a.Name, &a.Description, &a.Status, &a.CreatedAt)
		apps = append(apps, a)
	}
	if apps == nil {
		apps = []models.Application{}
	}
	return c.JSON(apps)
}

// CreateAPIKey POST /admin/v1/applications/:id/api-keys
func (h *Handler) CreateAPIKey(c *fiber.Ctx) error {
	appID := c.Params("id")
	var req struct {
		Name string `json:"name"`
	}
	if err := c.BodyParser(&req); err != nil || req.Name == "" {
		return c.Status(400).JSON(models.ErrorResponse{Error: "name required", Code: 400})
	}

	accountID := c.Locals("account_id")
	role := c.Locals("role")

	var appAccountID string
	err := h.db.QueryRow(c.Context(), `SELECT account_id FROM applications WHERE id = $1`, appID).Scan(&appAccountID)
	if err != nil {
		return c.Status(404).JSON(models.ErrorResponse{Error: "application not found", Code: 404})
	}

	if role != "ADMIN" && (accountID == nil || accountID.(string) != appAccountID) {
		return c.Status(403).JSON(models.ErrorResponse{Error: "forbidden", Code: 403})
	}

	rawKey, keyHash, keyPrefix, _ := generateAPIKey("nk_live_")
	keyID := uuid.New().String()

	_, err = h.db.Exec(c.Context(),
		`INSERT INTO api_keys (id, application_id, account_id, name, key_hash, key_prefix) VALUES ($1, $2, $3, $4, $5, $6)`,
		keyID, appID, appAccountID, req.Name, keyHash, keyPrefix,
	)
	if err != nil {
		return c.Status(500).JSON(models.ErrorResponse{Error: "failed to save key", Code: 500})
	}

	k := models.APIKeyWithRaw{
		APIKey: models.APIKey{
			ID:            keyID,
			ApplicationID: appID,
			AccountID:     appAccountID,
			Name:          req.Name,
			KeyPrefix:     keyPrefix,
			CreatedAt:     time.Now().UTC(),
		},
		RawKey: rawKey,
	}

	return c.Status(201).JSON(k)
}

// RevokeAPIKey DELETE /admin/v1/api-keys/:id
func (h *Handler) RevokeAPIKey(c *fiber.Ctx) error {
	id := c.Params("id")
	accountID := c.Locals("account_id")
	role := c.Locals("role")

	if role != "ADMIN" {
		var keyAccountID string
		err := h.db.QueryRow(c.Context(), `SELECT account_id FROM api_keys WHERE id = $1`, id).Scan(&keyAccountID)
		if err != nil {
			return c.Status(404).JSON(models.ErrorResponse{Error: "key not found", Code: 404})
		}
		if accountID == nil || accountID.(string) != keyAccountID {
			return c.Status(403).JSON(models.ErrorResponse{Error: "forbidden", Code: 403})
		}
	}

	h.db.Exec(c.Context(), `UPDATE api_keys SET revoked = true WHERE id = $1`, id)
	return c.SendStatus(204)
}

// ListAPIKeys GET /admin/v1/applications/:id/api-keys
func (h *Handler) ListAPIKeys(c *fiber.Ctx) error {
	appID := c.Params("id")
	accountID := c.Locals("account_id")
	role := c.Locals("role")

	var appAccountID string
	err := h.db.QueryRow(c.Context(), `SELECT account_id FROM applications WHERE id = $1`, appID).Scan(&appAccountID)
	if err != nil {
		return c.Status(404).JSON(models.ErrorResponse{Error: "application not found", Code: 404})
	}

	if role != "ADMIN" && (accountID == nil || accountID.(string) != appAccountID) {
		return c.Status(403).JSON(models.ErrorResponse{Error: "forbidden", Code: 403})
	}

	rows, err := h.db.Query(c.Context(), `SELECT id, application_id, account_id, name, key_prefix, revoked, last_used_at, expires_at, created_at FROM api_keys WHERE application_id = $1 ORDER BY created_at DESC`, appID)
	if err != nil {
		h.log.Error().Err(err).Str("app_id", appID).Msg("failed to list api keys")
		return c.Status(500).JSON(models.ErrorResponse{Error: "db error", Code: 500})
	}
	defer rows.Close()

	keys := []models.APIKey{}
	for rows.Next() {
		var k models.APIKey
		rows.Scan(&k.ID, &k.ApplicationID, &k.AccountID, &k.Name, &k.KeyPrefix, &k.Revoked, &k.LastUsedAt, &k.ExpiresAt, &k.CreatedAt)
		keys = append(keys, k)
	}
	if keys == nil {
		keys = []models.APIKey{}
	}
	return c.JSON(keys)
}

func generateAPIKey(prefix string) (raw, hash, keyPrefix string, err error) {
	b := make([]byte, 32)
	rand.Read(b)
	raw = prefix + hex.EncodeToString(b)
	sum := sha256.Sum256([]byte(raw))
	hash = hex.EncodeToString(sum[:])
	keyPrefix = raw[:12]
	return
}

// CreateTemplate POST /admin/v1/templates
func (h *Handler) CreateTemplate(c *fiber.Ctx) error {
	var t models.NotificationTemplate
	if err := c.BodyParser(&t); err != nil {
		return c.Status(400).JSON(models.ErrorResponse{Error: "invalid body", Code: 400})
	}

	t.AccountID = c.Locals("account_id").(string)
	role := c.Locals("role")

	// Verify application belongs to account
	var appAccountID string
	err := h.db.QueryRow(c.Context(), `SELECT account_id FROM applications WHERE id = $1`, t.ApplicationID).Scan(&appAccountID)
	if err != nil {
		return c.Status(404).JSON(models.ErrorResponse{Error: "application not found", Code: 404})
	}
	if role != "ADMIN" && (t.AccountID != appAccountID) {
		return c.Status(403).JSON(models.ErrorResponse{Error: "forbidden", Code: 403})
	}

	t.ID = uuid.New().String()
	t.Version = 1
	t.IsActive = true

	_, err = h.db.Exec(c.Context(),
		`INSERT INTO notification_templates (id, application_id, account_id, name, channel, subject, body, body_html, is_active, version)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		t.ID, t.ApplicationID, t.AccountID, t.Name, t.Channel, t.Subject, t.Body, t.BodyHTML, t.IsActive, t.Version,
	)
	if err != nil {
		return c.Status(500).JSON(models.ErrorResponse{Error: "db error", Code: 500})
	}
	return c.Status(201).JSON(t)
}

// UpdateTemplate PUT /admin/v1/templates/:id
func (h *Handler) UpdateTemplate(c *fiber.Ctx) error {
	id := c.Params("id")
	accountID := c.Locals("account_id")
	role := c.Locals("role")

	if role != "ADMIN" {
		var tmplAccountID string
		err := h.db.QueryRow(c.Context(), `SELECT account_id FROM notification_templates WHERE id = $1`, id).Scan(&tmplAccountID)
		if err != nil {
			return c.Status(404).JSON(models.ErrorResponse{Error: "template not found", Code: 404})
		}
		if accountID == nil || accountID.(string) != tmplAccountID {
			return c.Status(403).JSON(models.ErrorResponse{Error: "forbidden", Code: 403})
		}
	}

	var t models.NotificationTemplate
	if err := c.BodyParser(&t); err != nil {
		return c.Status(400).JSON(models.ErrorResponse{Error: "invalid body", Code: 400})
	}

	_, err := h.db.Exec(c.Context(),
		`UPDATE notification_templates SET name = $1, subject = $2, body = $3, body_html = $4, is_active = $5, version = version + 1, updated_at = NOW() WHERE id = $6`,
		t.Name, t.Subject, t.Body, t.BodyHTML, t.IsActive, id,
	)
	if err != nil {
		return c.Status(500).JSON(models.ErrorResponse{Error: "db error", Code: 500})
	}
	return c.JSON(fiber.Map{"message": "updated", "id": id})
}

// ListTemplates GET /admin/v1/templates
func (h *Handler) ListTemplates(c *fiber.Ctx) error {
	accountID := c.Locals("account_id")
	appID := c.Query("application_id")
	
	query := `SELECT id, application_id, account_id, name, channel, subject, body, body_html, is_active, version, created_at, updated_at 
	          FROM notification_templates WHERE account_id = $1`
	args := []interface{}{accountID}
	
	if appID != "" {
		query += ` AND application_id = $2`
		args = append(args, appID)
	}
	query += ` ORDER BY created_at DESC`

	rows, err := h.db.Query(c.Context(), query, args...)
	if err != nil {
		return c.Status(500).JSON(models.ErrorResponse{Error: "db error", Code: 500})
	}
	defer rows.Close()

	var tmpls []models.NotificationTemplate
	for rows.Next() {
		var t models.NotificationTemplate
		rows.Scan(&t.ID, &t.ApplicationID, &t.AccountID, &t.Name, &t.Channel, &t.Subject, &t.Body, &t.BodyHTML, &t.IsActive, &t.Version, &t.CreatedAt, &t.UpdatedAt)
		tmpls = append(tmpls, t)
	}
	if tmpls == nil {
		tmpls = []models.NotificationTemplate{}
	}
	return c.JSON(tmpls)
}

// PreviewTemplate POST /admin/v1/templates/preview
func (h *Handler) PreviewTemplate(c *fiber.Ctx) error {
	var req struct {
		Body      string            `json:"body"`
		Variables map[string]string `json:"variables"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(models.ErrorResponse{Error: "invalid body", Code: 400})
	}

	// Use shared helper for rendering
	rendered, err := renderTemplate(req.Body, req.Variables)
	if err != nil {
		return c.Status(400).JSON(models.ErrorResponse{Error: fmt.Sprintf("template error: %v", err), Code: 400})
	}

	return c.JSON(fiber.Map{"rendered": rendered})
}

// ListNotifications GET /admin/v1/notifications
func (h *Handler) ListNotifications(c *fiber.Ctx) error {
	accountID := c.Locals("account_id")
	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "20"))
	offset := (page - 1) * pageSize

	query := `SELECT n.id, n.application_id, n.account_id, n.user_id, n.title, n.message, n.priority, n.status, n.created_at, u.email, u.phone
		      FROM notifications n LEFT JOIN users u ON n.user_id = u.id
			  WHERE n.account_id = $1 OR $1 IS NULL
			  ORDER BY n.created_at DESC LIMIT $2 OFFSET $3`

	rows, err := h.db.Query(c.Context(), query, accountID, pageSize, offset)
	if err != nil {
		return c.Status(500).JSON(models.ErrorResponse{Error: "db error", Code: 500})
	}
	defer rows.Close()

	type notifWithUser struct {
		models.Notification
		Email string `json:"user_email"`
		Phone string `json:"user_phone"`
	}
	notifs := []notifWithUser{}

	for rows.Next() {
		var n notifWithUser
		rows.Scan(&n.ID, &n.ApplicationID, &n.AccountID, &n.UserID, &n.Title, &n.Message, &n.Priority, &n.Status, &n.CreatedAt, &n.Email, &n.Phone)
		notifs = append(notifs, n)
	}

	var total int64
	h.db.QueryRow(c.Context(), `SELECT COUNT(*) FROM notifications WHERE account_id = $1 OR $1 IS NULL`, accountID).Scan(&total)

	return c.JSON(models.PaginatedResponse{
		Data:       notifs,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: int(math.Ceil(float64(total) / float64(pageSize))),
	})
}

// GetNotificationDetail GET /admin/v1/notifications/:id
func (h *Handler) GetNotificationDetail(c *fiber.Ctx) error {
	id := c.Params("id")
	accountID := c.Locals("account_id")
	role := c.Locals("role")

	var n models.Notification
	err := h.db.QueryRow(c.Context(), `SELECT id, application_id, account_id, user_id, title, message, priority, status, created_at FROM notifications WHERE id = $1`, id).
		Scan(&n.ID, &n.ApplicationID, &n.AccountID, &n.UserID, &n.Title, &n.Message, &n.Priority, &n.Status, &n.CreatedAt)
	if err != nil {
		return c.Status(404).JSON(models.ErrorResponse{Error: "not found", Code: 404})
	}

	if role != "ADMIN" && (accountID == nil || accountID.(string) != n.AccountID) {
		return c.Status(403).JSON(models.ErrorResponse{Error: "forbidden", Code: 403})
	}

	rows, _ := h.db.Query(c.Context(), `SELECT id, notification_id, channel, provider, status, attempts, last_error, sent_at, created_at FROM notification_channels WHERE notification_id = $1`, id)
	defer rows.Close()
	channels := []models.NotificationChannel{}
	for rows.Next() {
		var ch models.NotificationChannel
		rows.Scan(&ch.ID, &ch.NotificationID, &ch.Channel, &ch.Provider, &ch.Status, &ch.Attempts, &ch.LastError, &ch.SentAt, &ch.CreatedAt)
		channels = append(channels, ch)
	}

	return c.JSON(fiber.Map{"notification": n, "channels": channels})
}

// RetryNotification POST /admin/v1/notifications/:id/retry
func (h *Handler) RetryNotification(c *fiber.Ctx) error {
	id := c.Params("id")
	accountID := c.Locals("account_id")
	role := c.Locals("role")

	var n models.Notification
	err := h.db.QueryRow(c.Context(), `SELECT id, application_id, account_id, user_id, title, message, priority FROM notifications WHERE id = $1`, id).
		Scan(&n.ID, &n.ApplicationID, &n.AccountID, &n.UserID, &n.Title, &n.Message, &n.Priority)
	if err != nil {
		return c.Status(404).JSON(models.ErrorResponse{Error: "not found", Code: 404})
	}

	if role != "ADMIN" && (accountID == nil || accountID.(string) != n.AccountID) {
		return c.Status(403).JSON(models.ErrorResponse{Error: "forbidden", Code: 403})
	}

	rows, _ := h.db.Query(c.Context(), `SELECT channel FROM notification_channels WHERE notification_id = $1 AND status IN ('failed', 'pending')`, id)
	defer rows.Close()
	channels := []string{}
	for rows.Next() {
		var ch string
		rows.Scan(&ch)
		channels = append(channels, ch)
	}

	if len(channels) == 0 {
		return c.Status(400).JSON(models.ErrorResponse{Error: "no failed/pending channels to retry", Code: 400})
	}

	h.db.Exec(c.Context(), `UPDATE notifications SET status = 'pending', updated_at = NOW() WHERE id = $1`, id)

	traceID := uuid.New().String()
	for _, ch := range channels {
		h.db.Exec(c.Context(), `UPDATE notification_channels SET status = 'pending', attempts = 0, last_error = NULL, updated_at = NOW() WHERE notification_id = $1 AND channel = $2`, id, ch)

		event := kafka.NotificationEvent{
			ID:            n.ID,
			AccountID:     n.AccountID,
			ApplicationID: n.ApplicationID,
			UserID:        n.UserID,
			TraceID:       traceID,
			Title:         n.Title,
			Message:       n.Message,
			Priority:      n.Priority,
			Channel:       ch,
			Attempt:       0,
			MaxAttempts:   h.cfg.Kafka.MaxRetries,
			CreatedAt:     time.Now().UTC(),
		}
		h.producer.PublishToTopic(c.Context(), kafka.TopicForChannel(ch), event)
	}

	return c.JSON(fiber.Map{"message": "retried", "channels": channels})
}

// GetStatsSummary GET /admin/v1/stats/summary
func (h *Handler) GetStatsSummary(c *fiber.Ctx) error {
	accountID := c.Locals("account_id")
	
	var totalSent, totalDelivered, totalFailed, totalPending int64
	
	h.db.QueryRow(c.Context(), `SELECT COUNT(*) FROM notification_channels WHERE account_id = $1 OR $1 IS NULL`, accountID).Scan(&totalSent)
	h.db.QueryRow(c.Context(), `SELECT COUNT(*) FROM notification_channels WHERE (account_id = $1 OR $1 IS NULL) AND status IN ('delivered', 'sent')`, accountID).Scan(&totalDelivered)
	h.db.QueryRow(c.Context(), `SELECT COUNT(*) FROM notification_channels WHERE (account_id = $1 OR $1 IS NULL) AND status = 'failed'`, accountID).Scan(&totalFailed)
	h.db.QueryRow(c.Context(), `SELECT COUNT(*) FROM notification_channels WHERE (account_id = $1 OR $1 IS NULL) AND status IN ('pending', 'processing')`, accountID).Scan(&totalPending)

	rate := 0.0
	if totalSent > 0 {
		rate = float64(totalDelivered) / float64(totalSent) * 100.0
	}

	byChannel := make(map[string]int64)
	rows, _ := h.db.Query(c.Context(), `SELECT channel, COUNT(*) FROM notification_channels WHERE account_id = $1 OR $1 IS NULL GROUP BY channel`, accountID)
	defer rows.Close()
	for rows.Next() {
		var ch string
		var ct int64
		rows.Scan(&ch, &ct)
		byChannel[ch] = ct
	}

	return c.JSON(models.StatsSummary{
		TotalSent:      totalSent,
		TotalDelivered: totalDelivered,
		TotalFailed:    totalFailed,
		TotalPending:   totalPending,
		DeliveryRate:   rate,
		ByChannel:      byChannel,
	})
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
