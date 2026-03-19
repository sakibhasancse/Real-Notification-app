package handlers

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/smtp"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/notification-system/shared/crypto"
	"github.com/notification-system/shared/models"
)

// ─────────────────────────────────────────────────────────────────────────────
// HELPERS
// ─────────────────────────────────────────────────────────────────────────────

// providerCredentialFields defines which credential fields correspond to each
// provider type. This is used for validation and masking hints.
var providerCredentialFields = map[string][]string{
	"smtp":        {"host", "port", "username", "password", "from_email", "from_name"},
	"ses":         {"aws_access_key_id", "aws_secret_access_key", "aws_region", "from_email"},
	"sendgrid":    {"api_key", "from_email", "from_name"},
	"twilio":      {"account_sid", "auth_token", "from_number"},
	"messagebird": {"api_key", "originator"},
	"fcm":         {"server_key", "project_id"},
	"apns":        {"key_id", "team_id", "bundle_id", "private_key"},
}

// writeAuditLog inserts an immutable audit record for a provider change.
func (h *Handler) writeProviderAuditLog(c *fiber.Ctx, providerID, accountID *string, action string, diff map[string]interface{}) {
	changedBy, _ := c.Locals("email").(string)
	if changedBy == "" {
		changedBy = "system"
	}

	diffJSON, _ := json.Marshal(diff)

	h.db.Exec(c.Context(),
		`INSERT INTO provider_audit_logs (id, provider_id, account_id, changed_by, action, diff)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		uuid.New().String(), providerID, accountID, changedBy, action, string(diffJSON),
	)
}

// scanProvider scans a single provider row from a PGX query.
func scanProvider(row interface {
	Scan(dest ...interface{}) error
}) (*models.ProviderConfig, error) {
	var p models.ProviderConfig
	var accountID *string
	var lastError *string
	var lastCheckedAt *time.Time
	err := row.Scan(
		&p.ID, &accountID, &p.Channel, &p.ProviderType, &p.Name,
		&p.CredentialsEncrypted,
		&p.IsEnabled, &p.IsDefault, &p.Environment,
		&p.RateLimitPerMin, &p.MaxRetries, &p.RetryStrategy,
		&p.FallbackOrder, &p.Status, &lastCheckedAt, &lastError,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	p.AccountID = accountID
	p.LastCheckedAt = lastCheckedAt
	p.LastError = lastError

	// Decrypt & mask credentials for UI
	if p.CredentialsEncrypted != "" {
		if creds, err := crypto.DecryptCredentials(p.CredentialsEncrypted); err == nil {
			p.Credentials = crypto.MaskCredentials(creds)
		}
	}
	return &p, nil
}

const providerSelectCols = `
	id, account_id, channel, provider_type, name,
	credentials_encrypted,
	is_enabled, is_default, environment,
	rate_limit_per_min, max_retries, retry_strategy,
	fallback_order, status, last_checked_at, last_error,
	created_at, updated_at`

// ─────────────────────────────────────────────────────────────────────────────
// LIST  GET /admin/v1/providers
// ─────────────────────────────────────────────────────────────────────────────

func (h *Handler) ListProviders(c *fiber.Ctx) error {
	accountID := c.Locals("account_id")
	role := c.Locals("role")
	channel := c.Query("channel")
	environment := c.Query("environment")

	query := `SELECT ` + providerSelectCols + ` FROM provider_configs WHERE 1=1`
	args := []interface{}{}

	// Scope: non-ADMIN users can only see their own account's providers
	if role != "ADMIN" {
		if accountID == nil {
			return c.Status(403).JSON(models.ErrorResponse{Error: "forbidden", Code: 403})
		}
		args = append(args, accountID)
		query += fmt.Sprintf(` AND account_id = $%d`, len(args))
	}

	if channel != "" {
		args = append(args, channel)
		query += fmt.Sprintf(` AND channel = $%d`, len(args))
	}
	if environment != "" {
		args = append(args, environment)
		query += fmt.Sprintf(` AND environment = $%d`, len(args))
	}

	query += ` ORDER BY channel, fallback_order, created_at`

	rows, err := h.db.Query(c.Context(), query, args...)
	if err != nil {
		return c.Status(500).JSON(models.ErrorResponse{Error: "db error", Code: 500})
	}
	defer rows.Close()

	providers := []models.ProviderConfig{}
	for rows.Next() {
		p, err := scanProvider(rows)
		if err != nil {
			continue
		}
		// Attach health status
		health := &models.ProviderHealthStatus{}
		if err := h.db.QueryRow(c.Context(),
			`SELECT id, provider_id, status, last_success_at, last_failure_at, last_error, success_count_24h, failure_count_24h, updated_at
			 FROM provider_health_status WHERE provider_id = $1`, p.ID,
		).Scan(&health.ID, &health.ProviderID, &health.Status, &health.LastSuccessAt, &health.LastFailureAt,
			&health.LastError, &health.SuccessCount24h, &health.FailureCount24h, &health.UpdatedAt); err == nil {
			p.Health = health
		}
		providers = append(providers, *p)
	}

	return c.JSON(providers)
}

// ─────────────────────────────────────────────────────────────────────────────
// GET  GET /admin/v1/providers/:id
// ─────────────────────────────────────────────────────────────────────────────

func (h *Handler) GetProvider(c *fiber.Ctx) error {
	id := c.Params("id")
	accountID := c.Locals("account_id")
	role := c.Locals("role")

	p, err := scanProvider(h.db.QueryRow(c.Context(),
		`SELECT `+providerSelectCols+` FROM provider_configs WHERE id = $1`, id))
	if err != nil {
		return c.Status(404).JSON(models.ErrorResponse{Error: "provider not found", Code: 404})
	}

	if role != "ADMIN" && (accountID == nil || (p.AccountID != nil && accountID.(string) != *p.AccountID)) {
		return c.Status(403).JSON(models.ErrorResponse{Error: "forbidden", Code: 403})
	}

	// Attach health
	health := &models.ProviderHealthStatus{}
	if err := h.db.QueryRow(c.Context(),
		`SELECT id, provider_id, status, last_success_at, last_failure_at, last_error, success_count_24h, failure_count_24h, updated_at
		 FROM provider_health_status WHERE provider_id = $1`, id,
	).Scan(&health.ID, &health.ProviderID, &health.Status, &health.LastSuccessAt, &health.LastFailureAt,
		&health.LastError, &health.SuccessCount24h, &health.FailureCount24h, &health.UpdatedAt); err == nil {
		p.Health = health
	}

	return c.JSON(p)
}

// ─────────────────────────────────────────────────────────────────────────────
// CREATE  POST /admin/v1/providers
// ─────────────────────────────────────────────────────────────────────────────

type createProviderRequest struct {
	Channel         string            `json:"channel"`
	ProviderType    string            `json:"provider_type"`
	Name            string            `json:"name"`
	Credentials     map[string]string `json:"credentials"`
	IsEnabled       bool              `json:"is_enabled"`
	IsDefault       bool              `json:"is_default"`
	Environment     string            `json:"environment"`
	RateLimitPerMin int               `json:"rate_limit_per_min"`
	MaxRetries      int               `json:"max_retries"`
	RetryStrategy   string            `json:"retry_strategy"`
}

func (h *Handler) CreateProvider(c *fiber.Ctx) error {
	accountID := c.Locals("account_id")
	email, _ := c.Locals("email").(string)

	var req createProviderRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(models.ErrorResponse{Error: "invalid body", Code: 400})
	}
	if req.Channel == "" || req.ProviderType == "" || req.Name == "" {
		return c.Status(400).JSON(models.ErrorResponse{Error: "channel, provider_type, and name are required", Code: 400})
	}
	if req.Credentials == nil {
		req.Credentials = map[string]string{}
	}

	// Set defaults
	if req.Environment == "" {
		req.Environment = "production"
	}
	if req.RetryStrategy == "" {
		req.RetryStrategy = "exponential"
	}
	if req.RateLimitPerMin == 0 {
		req.RateLimitPerMin = 1000
	}
	if req.MaxRetries == 0 {
		req.MaxRetries = 3
	}

	// Encrypt credentials
	encCreds, err := crypto.EncryptCredentials(req.Credentials)
	if err != nil {
		return c.Status(500).JSON(models.ErrorResponse{Error: "failed to encrypt credentials", Code: 500})
	}

	// Determine next fallback order
	var nextOrder int
	h.db.QueryRow(c.Context(),
		`SELECT COALESCE(MAX(fallback_order) + 1, 0) FROM provider_configs WHERE channel = $1 AND account_id = $2`,
		req.Channel, accountID,
	).Scan(&nextOrder)

	id := uuid.New().String()
	var acctID *string
	if accountID != nil {
		s := accountID.(string)
		acctID = &s
	}

	// If setting as default, clear existing defaults for this channel
	if req.IsDefault && acctID != nil {
		h.db.Exec(c.Context(),
			`UPDATE provider_configs SET is_default = false, updated_at = NOW() WHERE channel = $1 AND account_id = $2`,
			req.Channel, *acctID)
	}

	_, dbErr := h.db.Exec(c.Context(),
		`INSERT INTO provider_configs
		 (id, account_id, channel, provider_type, name, credentials_encrypted,
		  is_enabled, is_default, environment, rate_limit_per_min, max_retries, retry_strategy, fallback_order, status)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, 'inactive')`,
		id, acctID, req.Channel, req.ProviderType, req.Name, encCreds,
		req.IsEnabled, req.IsDefault, req.Environment,
		req.RateLimitPerMin, req.MaxRetries, req.RetryStrategy, nextOrder,
	)
	if dbErr != nil {
		h.log.Error().Err(dbErr).Msg("failed to create provider")
		return c.Status(500).JSON(models.ErrorResponse{Error: "failed to create provider", Code: 500})
	}

	// Seed empty health record
	h.db.Exec(c.Context(),
		`INSERT INTO provider_health_status (id, provider_id, status) VALUES ($1, $2, 'unknown') ON CONFLICT (provider_id) DO NOTHING`,
		uuid.New().String(), id)

	// Audit log
	h.writeProviderAuditLog(c, &id, acctID, "created", map[string]interface{}{
		"name": req.Name, "channel": req.Channel, "provider_type": req.ProviderType,
		"environment": req.Environment, "created_by": email,
	})

	p, _ := scanProvider(h.db.QueryRow(c.Context(),
		`SELECT `+providerSelectCols+` FROM provider_configs WHERE id = $1`, id))
	return c.Status(201).JSON(p)
}

// ─────────────────────────────────────────────────────────────────────────────
// UPDATE  PUT /admin/v1/providers/:id
// ─────────────────────────────────────────────────────────────────────────────

type updateProviderRequest struct {
	Name            string            `json:"name"`
	Credentials     map[string]string `json:"credentials"` // nil = don't change
	IsEnabled       *bool             `json:"is_enabled"`
	IsDefault       *bool             `json:"is_default"`
	Environment     string            `json:"environment"`
	RateLimitPerMin *int              `json:"rate_limit_per_min"`
	MaxRetries      *int              `json:"max_retries"`
	RetryStrategy   string            `json:"retry_strategy"`
}

func (h *Handler) UpdateProvider(c *fiber.Ctx) error {
	id := c.Params("id")
	accountID := c.Locals("account_id")
	role := c.Locals("role")

	// Fetch current
	existing, err := scanProvider(h.db.QueryRow(c.Context(),
		`SELECT `+providerSelectCols+` FROM provider_configs WHERE id = $1`, id))
	if err != nil {
		return c.Status(404).JSON(models.ErrorResponse{Error: "provider not found", Code: 404})
	}

	if role != "ADMIN" && (accountID == nil || (existing.AccountID != nil && accountID.(string) != *existing.AccountID)) {
		return c.Status(403).JSON(models.ErrorResponse{Error: "forbidden", Code: 403})
	}

	var req updateProviderRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(models.ErrorResponse{Error: "invalid body", Code: 400})
	}

	// Build diff
	diff := map[string]interface{}{}

	name := existing.Name
	if req.Name != "" && req.Name != existing.Name {
		diff["name"] = map[string]string{"old": existing.Name, "new": req.Name}
		name = req.Name
	}

	environment := existing.Environment
	if req.Environment != "" && req.Environment != existing.Environment {
		diff["environment"] = map[string]string{"old": existing.Environment, "new": req.Environment}
		environment = req.Environment
	}

	retryStrategy := existing.RetryStrategy
	if req.RetryStrategy != "" && req.RetryStrategy != existing.RetryStrategy {
		diff["retry_strategy"] = map[string]string{"old": existing.RetryStrategy, "new": req.RetryStrategy}
		retryStrategy = req.RetryStrategy
	}

	rateLimitPerMin := existing.RateLimitPerMin
	if req.RateLimitPerMin != nil {
		diff["rate_limit_per_min"] = map[string]int{"old": existing.RateLimitPerMin, "new": *req.RateLimitPerMin}
		rateLimitPerMin = *req.RateLimitPerMin
	}

	maxRetries := existing.MaxRetries
	if req.MaxRetries != nil {
		diff["max_retries"] = map[string]int{"old": existing.MaxRetries, "new": *req.MaxRetries}
		maxRetries = *req.MaxRetries
	}

	isEnabled := existing.IsEnabled
	if req.IsEnabled != nil {
		isEnabled = *req.IsEnabled
		diff["is_enabled"] = map[string]bool{"old": existing.IsEnabled, "new": isEnabled}
	}

	isDefault := existing.IsDefault
	if req.IsDefault != nil && *req.IsDefault != existing.IsDefault {
		isDefault = *req.IsDefault
		diff["is_default"] = map[string]bool{"old": existing.IsDefault, "new": isDefault}
	}

	// Re-encrypt credentials if provided
	encCreds := existing.CredentialsEncrypted
	if req.Credentials != nil {
		diff["credentials"] = "rotated"
		encCreds, err = crypto.EncryptCredentials(req.Credentials)
		if err != nil {
			return c.Status(500).JSON(models.ErrorResponse{Error: "failed to encrypt credentials", Code: 500})
		}
	}

	// If setting as default, unset others
	if isDefault && existing.AccountID != nil {
		h.db.Exec(c.Context(),
			`UPDATE provider_configs SET is_default = false, updated_at = NOW() WHERE channel = $1 AND account_id = $2 AND id != $3`,
			existing.Channel, *existing.AccountID, id)
	}

	_, dbErr := h.db.Exec(c.Context(),
		`UPDATE provider_configs SET
		 name = $1, credentials_encrypted = $2, is_enabled = $3, is_default = $4, environment = $5,
		 rate_limit_per_min = $6, max_retries = $7, retry_strategy = $8, updated_at = NOW()
		 WHERE id = $9`,
		name, encCreds, isEnabled, isDefault, environment,
		rateLimitPerMin, maxRetries, retryStrategy, id,
	)
	if dbErr != nil {
		return c.Status(500).JSON(models.ErrorResponse{Error: "db error", Code: 500})
	}

	if len(diff) > 0 {
		h.writeProviderAuditLog(c, &id, existing.AccountID, "updated", diff)
	}

	p, _ := scanProvider(h.db.QueryRow(c.Context(),
		`SELECT `+providerSelectCols+` FROM provider_configs WHERE id = $1`, id))
	return c.JSON(p)
}

// ─────────────────────────────────────────────────────────────────────────────
// DELETE  DELETE /admin/v1/providers/:id
// ─────────────────────────────────────────────────────────────────────────────

func (h *Handler) DeleteProvider(c *fiber.Ctx) error {
	id := c.Params("id")
	accountID := c.Locals("account_id")
	role := c.Locals("role")

	existing, err := scanProvider(h.db.QueryRow(c.Context(),
		`SELECT `+providerSelectCols+` FROM provider_configs WHERE id = $1`, id))
	if err != nil {
		return c.Status(404).JSON(models.ErrorResponse{Error: "provider not found", Code: 404})
	}

	if role != "ADMIN" && (accountID == nil || (existing.AccountID != nil && accountID.(string) != *existing.AccountID)) {
		return c.Status(403).JSON(models.ErrorResponse{Error: "forbidden", Code: 403})
	}

	h.db.Exec(c.Context(), `DELETE FROM provider_configs WHERE id = $1`, id)
	h.writeProviderAuditLog(c, &id, existing.AccountID, "deleted", map[string]interface{}{
		"name": existing.Name, "channel": existing.Channel,
	})
	return c.SendStatus(204)
}

// ─────────────────────────────────────────────────────────────────────────────
// TOGGLE  PATCH /admin/v1/providers/:id/toggle
// ─────────────────────────────────────────────────────────────────────────────

func (h *Handler) ToggleProvider(c *fiber.Ctx) error {
	id := c.Params("id")
	accountID := c.Locals("account_id")
	role := c.Locals("role")

	existing, err := scanProvider(h.db.QueryRow(c.Context(),
		`SELECT `+providerSelectCols+` FROM provider_configs WHERE id = $1`, id))
	if err != nil {
		return c.Status(404).JSON(models.ErrorResponse{Error: "provider not found", Code: 404})
	}

	if role != "ADMIN" && (accountID == nil || (existing.AccountID != nil && accountID.(string) != *existing.AccountID)) {
		return c.Status(403).JSON(models.ErrorResponse{Error: "forbidden", Code: 403})
	}

	newEnabled := !existing.IsEnabled
	h.db.Exec(c.Context(),
		`UPDATE provider_configs SET is_enabled = $1, updated_at = NOW() WHERE id = $2`, newEnabled, id)

	action := "enabled"
	if !newEnabled {
		action = "disabled"
	}
	h.writeProviderAuditLog(c, &id, existing.AccountID, action, map[string]interface{}{
		"is_enabled": map[string]bool{"old": existing.IsEnabled, "new": newEnabled},
	})

	return c.JSON(fiber.Map{"id": id, "is_enabled": newEnabled})
}

// ─────────────────────────────────────────────────────────────────────────────
// SET DEFAULT  PATCH /admin/v1/providers/:id/set-default
// ─────────────────────────────────────────────────────────────────────────────

func (h *Handler) SetDefaultProvider(c *fiber.Ctx) error {
	id := c.Params("id")
	accountID := c.Locals("account_id")
	role := c.Locals("role")

	existing, err := scanProvider(h.db.QueryRow(c.Context(),
		`SELECT `+providerSelectCols+` FROM provider_configs WHERE id = $1`, id))
	if err != nil {
		return c.Status(404).JSON(models.ErrorResponse{Error: "provider not found", Code: 404})
	}

	if role != "ADMIN" && (accountID == nil || (existing.AccountID != nil && accountID.(string) != *existing.AccountID)) {
		return c.Status(403).JSON(models.ErrorResponse{Error: "forbidden", Code: 403})
	}

	// Unset existing defaults for this channel
	if existing.AccountID != nil {
		h.db.Exec(c.Context(),
			`UPDATE provider_configs SET is_default = false, updated_at = NOW() WHERE channel = $1 AND account_id = $2`,
			existing.Channel, *existing.AccountID)
	}
	h.db.Exec(c.Context(),
		`UPDATE provider_configs SET is_default = true, updated_at = NOW() WHERE id = $1`, id)

	h.writeProviderAuditLog(c, &id, existing.AccountID, "set_default", map[string]interface{}{
		"channel": existing.Channel,
	})

	return c.JSON(fiber.Map{"id": id, "is_default": true, "channel": existing.Channel})
}

// ─────────────────────────────────────────────────────────────────────────────
// TEST  POST /admin/v1/providers/:id/test
// ─────────────────────────────────────────────────────────────────────────────

func (h *Handler) TestProvider(c *fiber.Ctx) error {
	id := c.Params("id")
	accountID := c.Locals("account_id")
	role := c.Locals("role")

	existing, err := scanProvider(h.db.QueryRow(c.Context(),
		`SELECT `+providerSelectCols+` FROM provider_configs WHERE id = $1`, id))
	if err != nil {
		return c.Status(404).JSON(models.ErrorResponse{Error: "provider not found", Code: 404})
	}

	if role != "ADMIN" && (accountID == nil || (existing.AccountID != nil && accountID.(string) != *existing.AccountID)) {
		return c.Status(403).JSON(models.ErrorResponse{Error: "forbidden", Code: 403})
	}

	var req models.TestProviderRequest
	c.BodyParser(&req)

	// Decrypt credentials
	creds, decErr := crypto.DecryptCredentials(existing.CredentialsEncrypted)
	if decErr != nil {
		return c.Status(500).JSON(models.ErrorResponse{Error: "failed to decrypt credentials", Code: 500})
	}

	start := time.Now()
	resp := models.TestProviderResponse{ProviderID: id}

	switch existing.ProviderType {
	case "smtp":
		resp = testSMTPProvider(id, creds, req)
	case "ses":
		resp = testHTTPProvider(id, "https://email.us-east-1.amazonaws.com/", creds)
	case "sendgrid":
		resp = testHTTPProvider(id, "https://api.sendgrid.com/v3/mail/send", creds)
	case "twilio":
		resp = testHTTPProvider(id, fmt.Sprintf("https://api.twilio.com/2010-04-01/Accounts/%s.json", creds["account_sid"]), creds)
	case "messagebird":
		resp = testHTTPProvider(id, "https://rest.messagebird.com/messages", creds)
	case "fcm":
		resp = testHTTPProvider(id, "https://fcm.googleapis.com/fcm/send", creds)
	case "apns":
		resp = testTCPProvider(id, "api.push.apple.com:443")
	default:
		resp = testTCPProvider(id, "google.com:443")
	}

	resp.LatencyMs = time.Since(start).Milliseconds()

	// Update health status
	now := time.Now()
	if resp.Success {
		h.db.Exec(c.Context(),
			`INSERT INTO provider_health_status (id, provider_id, status, last_success_at, success_count_24h, updated_at)
			 VALUES ($1, $2, 'active', $3, 1, NOW())
			 ON CONFLICT (provider_id) DO UPDATE SET
			   status = 'active', last_success_at = $3,
			   success_count_24h = provider_health_status.success_count_24h + 1,
			   updated_at = NOW()`,
			uuid.New().String(), id, now)
		h.db.Exec(c.Context(),
			`UPDATE provider_configs SET status = 'active', last_checked_at = $1, last_error = NULL, updated_at = NOW() WHERE id = $2`,
			now, id)
	} else {
		errMsg := resp.Error
		h.db.Exec(c.Context(),
			`INSERT INTO provider_health_status (id, provider_id, status, last_failure_at, last_error, failure_count_24h, updated_at)
			 VALUES ($1, $2, 'error', $3, $4, 1, NOW())
			 ON CONFLICT (provider_id) DO UPDATE SET
			   status = 'error', last_failure_at = $3, last_error = $4,
			   failure_count_24h = provider_health_status.failure_count_24h + 1,
			   updated_at = NOW()`,
			uuid.New().String(), id, now, errMsg)
		h.db.Exec(c.Context(),
			`UPDATE provider_configs SET status = 'error', last_checked_at = $1, last_error = $2, updated_at = NOW() WHERE id = $3`,
			now, errMsg, id)
	}

	h.writeProviderAuditLog(c, &id, existing.AccountID, "tested", map[string]interface{}{
		"success": resp.Success, "latency_ms": resp.LatencyMs, "error": resp.Error,
	})

	return c.JSON(resp)
}

// ─────────────────────────────────────────────────────────────────────────────
// HEALTH  GET /admin/v1/providers/:id/health
// ─────────────────────────────────────────────────────────────────────────────

func (h *Handler) GetProviderHealth(c *fiber.Ctx) error {
	id := c.Params("id")
	accountID := c.Locals("account_id")
	role := c.Locals("role")

	existing, err := scanProvider(h.db.QueryRow(c.Context(),
		`SELECT `+providerSelectCols+` FROM provider_configs WHERE id = $1`, id))
	if err != nil {
		return c.Status(404).JSON(models.ErrorResponse{Error: "provider not found", Code: 404})
	}
	if role != "ADMIN" && (accountID == nil || (existing.AccountID != nil && accountID.(string) != *existing.AccountID)) {
		return c.Status(403).JSON(models.ErrorResponse{Error: "forbidden", Code: 403})
	}

	var health models.ProviderHealthStatus
	err = h.db.QueryRow(c.Context(),
		`SELECT id, provider_id, status, last_success_at, last_failure_at, last_error, success_count_24h, failure_count_24h, updated_at
		 FROM provider_health_status WHERE provider_id = $1`, id,
	).Scan(&health.ID, &health.ProviderID, &health.Status, &health.LastSuccessAt, &health.LastFailureAt,
		&health.LastError, &health.SuccessCount24h, &health.FailureCount24h, &health.UpdatedAt)

	if err != nil {
		// Return empty health if not yet recorded
		return c.JSON(models.ProviderHealthStatus{ProviderID: id, Status: "unknown"})
	}
	return c.JSON(health)
}

// ─────────────────────────────────────────────────────────────────────────────
// AUDIT  GET /admin/v1/providers/:id/audit
// ─────────────────────────────────────────────────────────────────────────────

func (h *Handler) ListProviderAuditLogs(c *fiber.Ctx) error {
	id := c.Params("id")
	accountID := c.Locals("account_id")
	role := c.Locals("role")
	limit, _ := strconv.Atoi(c.Query("limit", "50"))

	existing, err := scanProvider(h.db.QueryRow(c.Context(),
		`SELECT `+providerSelectCols+` FROM provider_configs WHERE id = $1`, id))
	if err != nil {
		return c.Status(404).JSON(models.ErrorResponse{Error: "provider not found", Code: 404})
	}
	if role != "ADMIN" && (accountID == nil || (existing.AccountID != nil && accountID.(string) != *existing.AccountID)) {
		return c.Status(403).JSON(models.ErrorResponse{Error: "forbidden", Code: 403})
	}

	rows, err := h.db.Query(c.Context(),
		`SELECT id, provider_id, account_id, changed_by, action, diff, created_at
		 FROM provider_audit_logs WHERE provider_id = $1 ORDER BY created_at DESC LIMIT $2`, id, limit)
	if err != nil {
		return c.Status(500).JSON(models.ErrorResponse{Error: "db error", Code: 500})
	}
	defer rows.Close()

	logs := []models.ProviderAuditLog{}
	for rows.Next() {
		var l models.ProviderAuditLog
		var diffJSON *string
		if err := rows.Scan(&l.ID, &l.ProviderID, &l.AccountID, &l.ChangedBy, &l.Action, &diffJSON, &l.CreatedAt); err == nil {
			if diffJSON != nil {
				json.Unmarshal([]byte(*diffJSON), &l.Diff)
			}
			logs = append(logs, l)
		}
	}
	return c.JSON(logs)
}

// ─────────────────────────────────────────────────────────────────────────────
// GLOBAL AUDIT  GET /admin/v1/providers/audit
// ─────────────────────────────────────────────────────────────────────────────

func (h *Handler) ListAllProviderAuditLogs(c *fiber.Ctx) error {
	accountID := c.Locals("account_id")
	role := c.Locals("role")
	limit, _ := strconv.Atoi(c.Query("limit", "100"))

	query := `SELECT id, provider_id, account_id, changed_by, action, diff, created_at FROM provider_audit_logs WHERE 1=1`
	args := []interface{}{}
	if role != "ADMIN" {
		if accountID == nil {
			return c.Status(403).JSON(models.ErrorResponse{Error: "forbidden", Code: 403})
		}
		args = append(args, accountID)
		query += fmt.Sprintf(` AND account_id = $%d`, len(args))
	}
	args = append(args, limit)
	query += fmt.Sprintf(` ORDER BY created_at DESC LIMIT $%d`, len(args))

	rows, err := h.db.Query(c.Context(), query, args...)
	if err != nil {
		return c.Status(500).JSON(models.ErrorResponse{Error: "db error", Code: 500})
	}
	defer rows.Close()

	logs := []models.ProviderAuditLog{}
	for rows.Next() {
		var l models.ProviderAuditLog
		var diffJSON *string
		if err := rows.Scan(&l.ID, &l.ProviderID, &l.AccountID, &l.ChangedBy, &l.Action, &diffJSON, &l.CreatedAt); err == nil {
			if diffJSON != nil {
				json.Unmarshal([]byte(*diffJSON), &l.Diff)
			}
			logs = append(logs, l)
		}
	}
	return c.JSON(logs)
}

// ─────────────────────────────────────────────────────────────────────────────
// FALLBACK CHAIN  GET/PUT /admin/v1/channels/:channel/fallback
// ─────────────────────────────────────────────────────────────────────────────

func (h *Handler) GetFallbackChain(c *fiber.Ctx) error {
	channel := c.Params("channel")
	accountID := c.Locals("account_id")
	role := c.Locals("role")

	query := `SELECT id, name, provider_type, fallback_order, is_enabled FROM provider_configs WHERE channel = $1`
	args := []interface{}{channel}
	if role != "ADMIN" {
		if accountID == nil {
			return c.Status(403).JSON(models.ErrorResponse{Error: "forbidden", Code: 403})
		}
		args = append(args, accountID)
		query += fmt.Sprintf(` AND account_id = $%d`, len(args))
	}
	query += ` ORDER BY fallback_order ASC`

	rows, err := h.db.Query(c.Context(), query, args...)
	if err != nil {
		return c.Status(500).JSON(models.ErrorResponse{Error: "db error", Code: 500})
	}
	defer rows.Close()

	chain := []models.FallbackChainEntry{}
	for rows.Next() {
		var e models.FallbackChainEntry
		if err := rows.Scan(&e.ProviderID, &e.ProviderName, &e.ProviderType, &e.FallbackOrder, &e.IsEnabled); err == nil {
			chain = append(chain, e)
		}
	}
	return c.JSON(fiber.Map{"channel": channel, "chain": chain})
}

func (h *Handler) UpdateFallbackChain(c *fiber.Ctx) error {
	channel := c.Params("channel")
	accountID := c.Locals("account_id")
	role := c.Locals("role")

	var req models.UpdateFallbackChainRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(models.ErrorResponse{Error: "invalid body", Code: 400})
	}

	for i, pid := range req.ProviderIDs {
		// Verify ownership
		var pAcctID *string
		if err := h.db.QueryRow(c.Context(), `SELECT account_id FROM provider_configs WHERE id = $1`, pid).Scan(&pAcctID); err != nil {
			continue
		}
		if role != "ADMIN" && (accountID == nil || (pAcctID != nil && accountID.(string) != *pAcctID)) {
			return c.Status(403).JSON(models.ErrorResponse{Error: "forbidden", Code: 403})
		}

		isDefault := i == 0
		h.db.Exec(c.Context(),
			`UPDATE provider_configs SET fallback_order = $1, is_default = $2, updated_at = NOW() WHERE id = $3 AND channel = $4`,
			i, isDefault, pid, channel)
	}

	var acctID *string
	if accountID != nil {
		s := accountID.(string)
		acctID = &s
	}
	h.writeProviderAuditLog(c, nil, acctID, "fallback_chain_updated", map[string]interface{}{
		"channel": channel, "provider_ids": req.ProviderIDs,
	})

	return h.GetFallbackChain(c)
}

// ─────────────────────────────────────────────────────────────────────────────
// CONNECTIVITY TEST HELPERS
// ─────────────────────────────────────────────────────────────────────────────

func testSMTPProvider(providerID string, creds map[string]string, req models.TestProviderRequest) models.TestProviderResponse {
	host := creds["host"]
	port := creds["port"]
	if port == "" {
		port = "587"
	}
	address := net.JoinHostPort(host, port)

	conn, err := net.DialTimeout("tcp", address, 5*time.Second)
	if err != nil {
		return models.TestProviderResponse{
			Success:    false,
			ProviderID: providerID,
			Error:      fmt.Sprintf("TCP connection failed: %v", err),
			Message:    "SMTP connectivity test failed",
		}
	}
	defer conn.Close()

	// Try SMTP greeting
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return models.TestProviderResponse{
			Success:    false,
			ProviderID: providerID,
			Error:      fmt.Sprintf("SMTP handshake failed: %v", err),
			Message:    "SMTP connectivity test failed",
		}
	}
	defer client.Close()

	return models.TestProviderResponse{
		Success:    true,
		ProviderID: providerID,
		Message:    fmt.Sprintf("SMTP connectivity OK — %s:%s responded", host, port),
	}
}

func testHTTPProvider(providerID, url string, creds map[string]string) models.TestProviderResponse {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return models.TestProviderResponse{
			Success:    false,
			ProviderID: providerID,
			Error:      fmt.Sprintf("HTTP check failed: %v", err),
			Message:    "Provider API endpoint unreachable",
		}
	}
	defer resp.Body.Close()

	// 200-299 or 401/403 all mean the endpoint is reachable (auth errors expected without real creds)
	reachable := resp.StatusCode < 500
	msg := fmt.Sprintf("HTTP %d — endpoint reachable", resp.StatusCode)
	if !reachable {
		return models.TestProviderResponse{
			Success:    false,
			ProviderID: providerID,
			Error:      fmt.Sprintf("Server error: HTTP %d", resp.StatusCode),
			Message:    msg,
		}
	}
	return models.TestProviderResponse{
		Success:    true,
		ProviderID: providerID,
		Message:    msg,
	}
}

func testTCPProvider(providerID, address string) models.TestProviderResponse {
	conn, err := net.DialTimeout("tcp", address, 5*time.Second)
	if err != nil {
		return models.TestProviderResponse{
			Success:    false,
			ProviderID: providerID,
			Error:      fmt.Sprintf("TCP connection failed: %v", err),
			Message:    "Connectivity test failed",
		}
	}
	conn.Close()
	return models.TestProviderResponse{
		Success:    true,
		ProviderID: providerID,
		Message:    fmt.Sprintf("TCP connectivity OK — %s is reachable", address),
	}
}
