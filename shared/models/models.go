package models

import (
	"time"
)

// ─────────────────────────────────────────────
// MULTI-TENANT ENTITIES
// ─────────────────────────────────────────────

// Account represents a tenant company.
type Account struct {
	ID          string    `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Email       string    `json:"email" db:"email"`
	Plan        string    `json:"plan" db:"plan"`
	Status      string    `json:"status" db:"status"`
	QuotaPerDay int       `json:"quota_per_day" db:"quota_per_day"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// Application represents a product/service owned by an account.
type Application struct {
	ID          string    `json:"id" db:"id"`
	AccountID   string    `json:"account_id" db:"account_id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description,omitempty" db:"description"`
	Status      string    `json:"status" db:"status"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// APIKey represents an API key scoped to an application.
type APIKey struct {
	ID            string     `json:"id" db:"id"`
	ApplicationID string     `json:"application_id" db:"application_id"`
	AccountID     string     `json:"account_id" db:"account_id"`
	Name          string     `json:"name" db:"name"`
	KeyHash       string     `json:"-" db:"key_hash"`
	KeyPrefix     string     `json:"key_prefix" db:"key_prefix"`
	Revoked       bool       `json:"revoked" db:"revoked"`
	LastUsedAt    *time.Time `json:"last_used_at,omitempty" db:"last_used_at"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty" db:"expires_at"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
}

// APIKeyWithRaw is returned on creation only — includes the raw key.
type APIKeyWithRaw struct {
	APIKey
	RawKey string `json:"key"`
}

// NotificationTemplate is a reusable message template with variable slots.
type NotificationTemplate struct {
	ID            string    `json:"id" db:"id"`
	ApplicationID string    `json:"application_id" db:"application_id"`
	AccountID     string    `json:"account_id" db:"account_id"`
	Name          string    `json:"name" db:"name"`
	Channel       string    `json:"channel" db:"channel"`
	Subject       string    `json:"subject,omitempty" db:"subject"`
	Body          string    `json:"body" db:"body"`
	BodyHTML      string    `json:"body_html,omitempty" db:"body_html"`
	IsActive      bool      `json:"is_active" db:"is_active"`
	Version       int       `json:"version" db:"version"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

// InAppMessage is a notification stored for an in-app inbox.
type InAppMessage struct {
	ID             string    `json:"id" db:"id"`
	NotificationID string    `json:"notification_id" db:"notification_id"`
	ApplicationID  string    `json:"application_id" db:"application_id"`
	AccountID      string    `json:"account_id" db:"account_id"`
	UserID         string    `json:"user_id" db:"user_id"`
	Title          string    `json:"title" db:"title"`
	Message        string    `json:"message" db:"message"`
	Priority       string    `json:"priority" db:"priority"`
	IsRead         bool      `json:"is_read" db:"is_read"`
	ReadAt         *time.Time `json:"read_at,omitempty" db:"read_at"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}

// ─────────────────────────────────────────────
// USER ENTITIES
// ─────────────────────────────────────────────

// User represents a user in the system.
type User struct {
	ID            string    `json:"id" db:"id"`
	ApplicationID string    `json:"application_id" db:"application_id"`
	AccountID     string    `json:"account_id" db:"account_id"`
	Email         string    `json:"email" db:"email"`
	Phone         string    `json:"phone,omitempty" db:"phone"`
	Name          string    `json:"name" db:"name"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

// UserPreference represents a user's notification channel preference.
type UserPreference struct {
	ID              string  `json:"id" db:"id"`
	UserID          string  `json:"user_id" db:"user_id"`
	Channel         string  `json:"channel" db:"channel"`
	Enabled         bool    `json:"enabled" db:"enabled"`
	QuietHoursStart *string `json:"quiet_hours_start,omitempty" db:"quiet_hours_start"`
	QuietHoursEnd   *string `json:"quiet_hours_end,omitempty" db:"quiet_hours_end"`
}

// ─────────────────────────────────────────────
// DASHBOARD USER ENTITIES
// ─────────────────────────────────────────────

// DashboardUser represents an administrator or tenant user logging into the UI.
type DashboardUser struct {
	ID           string    `json:"id" db:"id"`
	Email        string    `json:"email" db:"email"`
	PasswordHash string    `json:"-" db:"password_hash"`
	FirstName    string    `json:"first_name" db:"first_name"`
	LastName     string    `json:"last_name" db:"last_name"`
	Role         string    `json:"role" db:"role"`
	AccountID    *string   `json:"account_id,omitempty" db:"account_id"` // null for global admins
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// AuthLoginRequest is the payload for user login.
type AuthLoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// AuthSignupRequest is the payload for client/tenant signup.
type AuthSignupRequest struct {
	Email       string `json:"email" validate:"required,email"`
	Password    string `json:"password" validate:"required,min=6"`
	FirstName   string `json:"first_name" validate:"required"`
	LastName    string `json:"last_name" validate:"required"`
	CompanyName string `json:"company_name" validate:"required"`
}

// AuthResponse is returned on successful login or signup.
type AuthResponse struct {
	Token string         `json:"token"`
	User  DashboardUser  `json:"user"`
}

// ─────────────────────────────────────────────
// NOTIFICATION ENTITIES
// ─────────────────────────────────────────────

// Notification represents a notification record.
type Notification struct {
	ID            string     `json:"id" db:"id"`
	ApplicationID string     `json:"application_id" db:"application_id"`
	AccountID     string     `json:"account_id" db:"account_id"`
	UserID        string     `json:"user_id" db:"user_id"`
	TemplateID    *string    `json:"template_id,omitempty" db:"template_id"`
	Title         string     `json:"title" db:"title"`
	Message       string     `json:"message" db:"message"`
	Priority      string     `json:"priority" db:"priority"`
	Status        string     `json:"status" db:"status"`
	Channels      []string   `json:"channels,omitempty"`
	ScheduledAt   *time.Time `json:"scheduled_at,omitempty" db:"scheduled_at"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at" db:"updated_at"`
}

// NotificationChannel represents the delivery status for a specific channel.
type NotificationChannel struct {
	ID             string     `json:"id" db:"id"`
	NotificationID string     `json:"notification_id" db:"notification_id"`
	ApplicationID  string     `json:"application_id" db:"application_id"`
	AccountID      string     `json:"account_id" db:"account_id"`
	Channel        string     `json:"channel" db:"channel"`
	Provider       string     `json:"provider,omitempty" db:"provider"`
	Status         string     `json:"status" db:"status"`
	Attempts       int        `json:"attempts" db:"attempts"`
	LastError      *string    `json:"last_error,omitempty" db:"last_error"`
	SentAt         *time.Time `json:"sent_at,omitempty" db:"sent_at"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at" db:"updated_at"`
}

// ─────────────────────────────────────────────
// REQUEST / RESPONSE TYPES
// ─────────────────────────────────────────────

// CreateNotificationRequest is the request body for creating a notification.
type CreateNotificationRequest struct {
	UserID      string            `json:"user_id" validate:"required,uuid"`
	TemplateID  *string           `json:"template_id,omitempty"`
	Title       string            `json:"title" validate:"required_without=TemplateID,min=1,max=500"`
	Message     string            `json:"message" validate:"required_without=TemplateID,min=1"`
	Priority    string            `json:"priority" validate:"omitempty,oneof=low normal high critical"`
	Channels    []string          `json:"channels" validate:"omitempty,dive,oneof=email sms push websocket inapp"`
	ScheduledAt *time.Time        `json:"scheduled_at,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	Variables   map[string]string `json:"variables,omitempty"`
}

// BatchNotificationRequest holds multiple notification create requests.
type BatchNotificationRequest struct {
	Notifications []CreateNotificationRequest `json:"notifications" validate:"required,min=1,max=1000,dive"`
}

// NotificationResponse is the response for a created notification.
type NotificationResponse struct {
	ID          string     `json:"id"`
	ApplicationID string   `json:"application_id"`
	AccountID   string     `json:"account_id"`
	UserID      string     `json:"user_id"`
	Title       string     `json:"title"`
	Message     string     `json:"message"`
	Priority    string     `json:"priority"`
	Status      string     `json:"status"`
	Channels    []string   `json:"channels,omitempty"`
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

// PaginatedResponse wraps a list response with pagination metadata.
type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Total      int64       `json:"total"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
	TotalPages int         `json:"total_pages"`
}

// ErrorResponse is the standard error response.
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    int    `json:"code"`
	Details string `json:"details,omitempty"`
}

// HealthResponse is the health check response.
type HealthResponse struct {
	Status    string            `json:"status"`
	Service   string            `json:"service"`
	Timestamp time.Time         `json:"timestamp"`
	Checks    map[string]string `json:"checks,omitempty"`
}

// TokenRequest is the request body for generating a JWT token.
type TokenRequest struct {
	UserID string `json:"user_id" validate:"required"`
}

// TokenResponse is the response with the generated JWT token.
type TokenResponse struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

// StatsSummary holds aggregated delivery statistics.
type StatsSummary struct {
	TotalSent      int64   `json:"total_sent"`
	TotalDelivered int64   `json:"total_delivered"`
	TotalFailed    int64   `json:"total_failed"`
	TotalPending   int64   `json:"total_pending"`
	DeliveryRate   float64 `json:"delivery_rate"`
	ByChannel      map[string]int64 `json:"by_channel"`
}

// ─────────────────────────────────────────────
// CONSTANTS
// ─────────────────────────────────────────────

// Notification statuses
const (
	StatusPending    = "pending"
	StatusProcessing = "processing"
	StatusSent       = "sent"
	StatusFailed     = "failed"
	StatusDelivered  = "delivered"
	StatusScheduled  = "scheduled"
)

// Priority levels
const (
	PriorityLow      = "low"
	PriorityNormal   = "normal"
	PriorityHigh     = "high"
	PriorityCritical = "critical"
)

// Channels
const (
	ChannelEmail     = "email"
	ChannelSMS       = "sms"
	ChannelPush      = "push"
	ChannelWebSocket = "websocket"
	ChannelInApp     = "inapp"
)

// Account plans
const (
	PlanFree       = "free"
	PlanPro        = "pro"
	PlanEnterprise = "enterprise"
)

// TraceSpan represents a single operation in a distributed trace.
type TraceSpan struct {
	TraceID     string    `json:"trace_id"`
	ServiceName string    `json:"service_name"`
	EventName   string    `json:"event_name"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	DurationMs  int64     `json:"duration_ms"`
	Error       *string   `json:"error,omitempty"`
}

// TraceSummary represents a high-level overview of a trace for the UI.
type TraceSummary struct {
	TraceID   string    `json:"trace_id"`
	StartTime time.Time `json:"start_time"`
	Duration  int64     `json:"duration_ms"`
	Spans     int       `json:"span_count"`
	HasErrors bool      `json:"has_errors"`
}

// ─────────────────────────────────────────────
// PROVIDER CONFIGURATION ENTITIES
// ─────────────────────────────────────────────

// ProviderConfig represents a configured notification provider for a channel.
type ProviderConfig struct {
	ID                   string     `json:"id" db:"id"`
	AccountID            *string    `json:"account_id,omitempty" db:"account_id"` // null = global/system provider
	Channel              string     `json:"channel" db:"channel"`                // email | sms | push
	ProviderType         string     `json:"provider_type" db:"provider_type"`    // smtp | ses | sendgrid | twilio | messagebird | fcm | apns
	Name                 string     `json:"name" db:"name"`
	Credentials          map[string]string `json:"credentials,omitempty"`        // decrypted & masked for UI (never raw)
	CredentialsEncrypted string     `json:"-" db:"credentials_encrypted"`       // AES-256-GCM blob, never sent to UI
	IsEnabled            bool       `json:"is_enabled" db:"is_enabled"`
	IsDefault            bool       `json:"is_default" db:"is_default"`
	Environment          string     `json:"environment" db:"environment"`        // development | staging | production
	RateLimitPerMin      int        `json:"rate_limit_per_min" db:"rate_limit_per_min"`
	MaxRetries           int        `json:"max_retries" db:"max_retries"`
	RetryStrategy        string     `json:"retry_strategy" db:"retry_strategy"`  // linear | exponential | fixed
	FallbackOrder        int        `json:"fallback_order" db:"fallback_order"`
	Status               string     `json:"status" db:"status"`                 // active | inactive | error | unknown
	LastCheckedAt        *time.Time `json:"last_checked_at,omitempty" db:"last_checked_at"`
	LastError            *string    `json:"last_error,omitempty" db:"last_error"`
	CreatedAt            time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at" db:"updated_at"`
	// Health summary (joined)
	Health               *ProviderHealthStatus `json:"health,omitempty"`
}

// ProviderAuditLog is an immutable record of every change to a provider config.
type ProviderAuditLog struct {
	ID         string                 `json:"id" db:"id"`
	ProviderID *string                `json:"provider_id,omitempty" db:"provider_id"`
	AccountID  *string                `json:"account_id,omitempty" db:"account_id"`
	ChangedBy  string                 `json:"changed_by" db:"changed_by"` // email of actor
	Action     string                 `json:"action" db:"action"`         // created | updated | deleted | enabled | disabled | tested | rotated
	Diff       map[string]interface{} `json:"diff,omitempty" db:"diff"`   // {field: {old, new}}
	CreatedAt  time.Time              `json:"created_at" db:"created_at"`
}

// ProviderHealthStatus tracks live health data for a provider.
type ProviderHealthStatus struct {
	ID               string     `json:"id" db:"id"`
	ProviderID       string     `json:"provider_id" db:"provider_id"`
	Status           string     `json:"status" db:"status"` // active | error | unknown
	LastSuccessAt    *time.Time `json:"last_success_at,omitempty" db:"last_success_at"`
	LastFailureAt    *time.Time `json:"last_failure_at,omitempty" db:"last_failure_at"`
	LastError        *string    `json:"last_error,omitempty" db:"last_error"`
	SuccessCount24h  int        `json:"success_count_24h" db:"success_count_24h"`
	FailureCount24h  int        `json:"failure_count_24h" db:"failure_count_24h"`
	UpdatedAt        time.Time  `json:"updated_at" db:"updated_at"`
}

// TestProviderRequest is the payload for testing a provider.
type TestProviderRequest struct {
	To      string            `json:"to"`       // email address, phone number, or FCM token
	Subject string            `json:"subject,omitempty"`
	Message string            `json:"message"`
	Payload map[string]string `json:"payload,omitempty"` // custom k/v for push
}

// TestProviderResponse is the result of a provider test.
type TestProviderResponse struct {
	Success    bool   `json:"success"`
	LatencyMs  int64  `json:"latency_ms"`
	Message    string `json:"message"`
	ProviderID string `json:"provider_id"`
	Error      string `json:"error,omitempty"`
}

// FallbackChainEntry represents one provider's position in a fallback chain.
type FallbackChainEntry struct {
	ProviderID    string `json:"provider_id"`
	ProviderName  string `json:"provider_name"`
	ProviderType  string `json:"provider_type"`
	FallbackOrder int    `json:"fallback_order"`
	IsEnabled     bool   `json:"is_enabled"`
}

// UpdateFallbackChainRequest sets the ordered list of provider IDs for a channel fallback chain.
type UpdateFallbackChainRequest struct {
	ProviderIDs []string `json:"provider_ids"` // ordered: index 0 = primary
}
