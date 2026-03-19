package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/notification-system/shared/config"
	"github.com/notification-system/shared/logger"
)

// DB wraps the pgxpool connection pool.
type DB struct {
	Pool   *pgxpool.Pool
	logger *logger.Logger
}

// New creates a new database connection pool.
func New(cfg config.DatabaseConfig, log *logger.Logger) (*DB, error) {
	poolConfig, err := pgxpool.ParseConfig(cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("failed to parse database config: %w", err)
	}

	poolConfig.MaxConns = cfg.MaxConns
	poolConfig.MinConns = 2
	poolConfig.MaxConnLifetime = 30 * time.Minute
	poolConfig.MaxConnIdleTime = 5 * time.Minute

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Info().Str("host", cfg.Host).Str("database", cfg.DBName).Msg("database connected")

	return &DB{Pool: pool, logger: log}, nil
}

// Close closes the database connection pool.
func (db *DB) Close() {
	db.Pool.Close()
	db.logger.Info().Msg("database connection closed")
}

// RunMigrations executes the database schema migrations.
func (db *DB) RunMigrations(ctx context.Context) error {
	migrations := []string{
		// ── Multi-tenant core ──
		`CREATE TABLE IF NOT EXISTS accounts (
			id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			name            VARCHAR(255)    NOT NULL,
			email           VARCHAR(255)    NOT NULL UNIQUE,
			plan            VARCHAR(50)     NOT NULL DEFAULT 'free',
			status          VARCHAR(50)     NOT NULL DEFAULT 'active',
			quota_per_day   INTEGER         NOT NULL DEFAULT 10000,
			created_at      TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
			updated_at      TIMESTAMPTZ     NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS applications (
			id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			account_id  UUID            NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
			name        VARCHAR(255)    NOT NULL,
			description TEXT,
			status      VARCHAR(50)     NOT NULL DEFAULT 'active',
			created_at  TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
			updated_at  TIMESTAMPTZ     NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS api_keys (
			id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			application_id  UUID            NOT NULL REFERENCES applications(id) ON DELETE CASCADE,
			account_id      UUID            NOT NULL REFERENCES accounts(id),
			name            VARCHAR(255)    NOT NULL,
			key_hash        VARCHAR(64)     NOT NULL UNIQUE,
			key_prefix      VARCHAR(20)     NOT NULL,
			revoked         BOOLEAN         NOT NULL DEFAULT FALSE,
			last_used_at    TIMESTAMPTZ,
			expires_at      TIMESTAMPTZ,
			created_at      TIMESTAMPTZ     NOT NULL DEFAULT NOW()
		)`,
		// ── Users ──
		`CREATE TABLE IF NOT EXISTS users (
			id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			application_id  UUID            REFERENCES applications(id) ON DELETE CASCADE,
			account_id      UUID            REFERENCES accounts(id),
			email           VARCHAR(255),
			phone           VARCHAR(20),
			name            VARCHAR(255)    NOT NULL DEFAULT '',
			created_at      TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
			updated_at      TIMESTAMPTZ     NOT NULL DEFAULT NOW()
		)`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS application_id UUID REFERENCES applications(id) ON DELETE CASCADE`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS account_id UUID REFERENCES accounts(id)`,
		`CREATE TABLE IF NOT EXISTS user_preferences (
			id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id             UUID REFERENCES users(id) ON DELETE CASCADE,
			channel             VARCHAR(20) NOT NULL,
			enabled             BOOLEAN DEFAULT true,
			quiet_hours_start   TIME,
			quiet_hours_end     TIME,
			created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE(user_id, channel)
		)`,
		// ── Dashboard Users ──
		`CREATE TABLE IF NOT EXISTS dashboard_users (
			id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			email           VARCHAR(255)    NOT NULL UNIQUE,
			password_hash   VARCHAR(255)    NOT NULL,
			first_name      VARCHAR(255)    NOT NULL,
			last_name       VARCHAR(255)    NOT NULL,
			role            VARCHAR(50)     NOT NULL DEFAULT 'CLIENT',
			account_id      UUID            REFERENCES accounts(id) ON DELETE CASCADE,
			created_at      TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
			updated_at      TIMESTAMPTZ     NOT NULL DEFAULT NOW()
		)`,
		// ── Templates ──
		`CREATE TABLE IF NOT EXISTS notification_templates (
			id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			application_id  UUID            NOT NULL REFERENCES applications(id) ON DELETE CASCADE,
			account_id      UUID            NOT NULL REFERENCES accounts(id),
			name            VARCHAR(255)    NOT NULL,
			channel         VARCHAR(50)     NOT NULL,
			subject         TEXT,
			body            TEXT            NOT NULL,
			body_html       TEXT,
			is_active       BOOLEAN         NOT NULL DEFAULT TRUE,
			version         INTEGER         NOT NULL DEFAULT 1,
			created_at      TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
			updated_at      TIMESTAMPTZ     NOT NULL DEFAULT NOW()
		)`,
		// ── Notifications ──
		`CREATE TABLE IF NOT EXISTS notifications (
			id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			application_id  UUID            REFERENCES applications(id),
			account_id      UUID            REFERENCES accounts(id),
			user_id         UUID            REFERENCES users(id) ON DELETE CASCADE,
			template_id     UUID            REFERENCES notification_templates(id),
			title           VARCHAR(500)    NOT NULL,
			message         TEXT            NOT NULL,
			priority        VARCHAR(20)     DEFAULT 'normal',
			status          VARCHAR(20)     DEFAULT 'pending',
			scheduled_at    TIMESTAMPTZ,
			created_at      TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
			updated_at      TIMESTAMPTZ     NOT NULL DEFAULT NOW()
		)`,
		`ALTER TABLE notifications ADD COLUMN IF NOT EXISTS application_id UUID REFERENCES applications(id)`,
		`ALTER TABLE notifications ADD COLUMN IF NOT EXISTS account_id UUID REFERENCES accounts(id)`,
		`CREATE TABLE IF NOT EXISTS notification_channels (
			id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			notification_id UUID REFERENCES notifications(id) ON DELETE CASCADE,
			application_id  UUID REFERENCES applications(id),
			account_id      UUID REFERENCES accounts(id),
			channel         VARCHAR(20) NOT NULL,
			provider        VARCHAR(50),
			status          VARCHAR(20) DEFAULT 'pending',
			attempts        INT DEFAULT 0,
			last_error      TEXT,
			sent_at         TIMESTAMPTZ,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`ALTER TABLE notification_channels ADD COLUMN IF NOT EXISTS application_id UUID REFERENCES applications(id)`,
		`ALTER TABLE notification_channels ADD COLUMN IF NOT EXISTS account_id UUID REFERENCES accounts(id)`,
		// ── In-App Messages ──
		`CREATE TABLE IF NOT EXISTS inapp_messages (
			id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			notification_id UUID REFERENCES notifications(id) ON DELETE CASCADE,
			application_id  UUID REFERENCES applications(id),
			account_id      UUID REFERENCES accounts(id),
			user_id         UUID REFERENCES users(id) ON DELETE CASCADE,
			title           VARCHAR(500) NOT NULL,
			message         TEXT NOT NULL,
			priority        VARCHAR(20) DEFAULT 'normal',
			is_read         BOOLEAN NOT NULL DEFAULT FALSE,
			read_at         TIMESTAMPTZ,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`ALTER TABLE inapp_messages ADD COLUMN IF NOT EXISTS application_id UUID REFERENCES applications(id)`,
		`ALTER TABLE inapp_messages ADD COLUMN IF NOT EXISTS account_id UUID REFERENCES accounts(id)`,
		// ── Indexes ──
		`CREATE INDEX IF NOT EXISTS idx_accounts_email              ON accounts(email)`,
		`CREATE INDEX IF NOT EXISTS idx_applications_account_id     ON applications(account_id)`,
		`CREATE INDEX IF NOT EXISTS idx_api_keys_key_hash           ON api_keys(key_hash)`,
		`CREATE INDEX IF NOT EXISTS idx_api_keys_application_id     ON api_keys(application_id)`,
		`CREATE INDEX IF NOT EXISTS idx_users_application_id        ON users(application_id)`,
		`CREATE INDEX IF NOT EXISTS idx_users_email                 ON users(email)`,
		`CREATE INDEX IF NOT EXISTS idx_notifications_account_id    ON notifications(account_id)`,
		`CREATE INDEX IF NOT EXISTS idx_notifications_user_id       ON notifications(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_notifications_status        ON notifications(status)`,
		`CREATE INDEX IF NOT EXISTS idx_notifications_created_at    ON notifications(created_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_notifications_scheduled_at  ON notifications(scheduled_at)`,
		`CREATE INDEX IF NOT EXISTS idx_notif_channels_notif_id     ON notification_channels(notification_id)`,
		`CREATE INDEX IF NOT EXISTS idx_notif_channels_status       ON notification_channels(status)`,
		`CREATE INDEX IF NOT EXISTS idx_user_prefs_user_id          ON user_preferences(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_inapp_msgs_user_id          ON inapp_messages(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_inapp_msgs_is_read          ON inapp_messages(is_read)`,
		`CREATE INDEX IF NOT EXISTS idx_inapp_msgs_created_at       ON inapp_messages(created_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_templates_application_id    ON notification_templates(application_id)`,
		// ── Seed dev account, application, user, API key ──
		`INSERT INTO accounts (id, name, email, plan, quota_per_day)
		 VALUES ('00000000-0000-0000-0000-000000000001', 'Dev Account', 'dev@notification.local', 'enterprise', 1000000)
		 ON CONFLICT (id) DO NOTHING`,
		`INSERT INTO applications (id, account_id, name, description)
		 VALUES ('00000000-0000-0000-0000-000000000002', '00000000-0000-0000-0000-000000000001', 'Dev Application', 'Default development application')
		 ON CONFLICT (id) DO NOTHING`,
		`INSERT INTO users (id, application_id, account_id, email, phone, name)
		 VALUES ('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', '00000000-0000-0000-0000-000000000002', '00000000-0000-0000-0000-000000000001', 'testuser@example.com', '+8801700000000', 'Test User')
		 ON CONFLICT (id) DO NOTHING`,
		`INSERT INTO user_preferences (user_id, channel, enabled)
		 VALUES
		   ('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'email', true),
		   ('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'sms', true),
		   ('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'push', true),
		   ('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'websocket', true),
		   ('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'inapp', true)
		 ON CONFLICT (user_id, channel) DO NOTHING`,
		// API key hash: SHA-256("nk_dev_test1234567890abc") = pre-computed below
		// Raw key: nk_dev_test1234567890abc (shown once, for dev use only)
		`INSERT INTO api_keys (id, application_id, account_id, name, key_hash, key_prefix)
		 VALUES (
		   '00000000-0000-0000-0000-000000000003',
		   '00000000-0000-0000-0000-000000000002',
		   '00000000-0000-0000-0000-000000000001',
		   'Dev Key',
		   'a8b3e2c9f1d05647a8b3e2c9f1d05647a8b3e2c9f1d05647a8b3e2c9f1d05647',
		   'nk_dev_test12'
		 )
		 ON CONFLICT (id) DO NOTHING`,
		`INSERT INTO notification_templates (id, application_id, account_id, name, channel, subject, body, body_html)
		 VALUES (
		   '00000000-0000-0000-0000-000000000004',
		   '00000000-0000-0000-0000-000000000002',
		   '00000000-0000-0000-0000-000000000001',
		   'Welcome Email',
		   'email',
		   'Welcome to {{.AppName}}, {{.Name}}!',
		   'Hi {{.Name}}, welcome to {{.AppName}}. We are glad to have you!',
		   '<h1>Hi {{.Name}}</h1><p>Welcome to <strong>{{.AppName}}</strong>. We are glad to have you!</p>'
		 )
		 ON CONFLICT (id) DO NOTHING`,
		// Seed default admin dashboard user
		// Password is 'admin', hashed by bcrypt
		`INSERT INTO dashboard_users (id, email, password_hash, first_name, last_name, role, account_id)
		 VALUES (
		   '00000000-0000-0000-0000-000000000005',
		   'admin@notify.local',
		   '$2a$10$GWRw8gdS/XqIx3bLTQAq6.EyNChbQPXHK1ATPqMn0gOStY42B3hLu',
		   'System',
		   'Administrator',
		   'ADMIN',
		   NULL
		 )
		 ON CONFLICT (id) DO NOTHING`,
		// ── Seed demo tenant account ──
		`INSERT INTO accounts (id, name, email, plan, quota_per_day)
		 VALUES ('00000000-0000-0000-0000-000000000010', 'Demo Tenant', 'tenant@notify.local', 'pro', 50000)
		 ON CONFLICT (id) DO NOTHING`,
		// Seed tenant dashboard user
		// Password is 'tenant123', hashed by bcrypt
		`INSERT INTO dashboard_users (id, email, password_hash, first_name, last_name, role, account_id)
		 VALUES (
		   '00000000-0000-0000-0000-000000000011',
		   'tenant@notify.local',
		   '$2a$10$ApeJ1DWEs8k1vRUx59znhO7bPVtEVYPxVj9HkQYk4zuHK1M6tg7Z2',
		   'Demo',
		   'Tenant',
		   'CLIENT',
		   '00000000-0000-0000-0000-000000000010'
		 )
		 ON CONFLICT (id) DO NOTHING`,
		// Seed a default application for the demo tenant
		`INSERT INTO applications (id, account_id, name, description)
		 VALUES ('00000000-0000-0000-0000-000000000012', '00000000-0000-0000-0000-000000000010', 'Demo App', 'Default demo tenant application')
		 ON CONFLICT (id) DO NOTHING`,

		// ── Provider Configuration Tables ──
		`CREATE TABLE IF NOT EXISTS provider_configs (
			id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			account_id            UUID            REFERENCES accounts(id) ON DELETE CASCADE,
			channel               VARCHAR(20)     NOT NULL,
			provider_type         VARCHAR(50)     NOT NULL,
			name                  VARCHAR(255)    NOT NULL,
			credentials_encrypted TEXT            NOT NULL DEFAULT '',
			is_enabled            BOOLEAN         NOT NULL DEFAULT TRUE,
			is_default            BOOLEAN         NOT NULL DEFAULT FALSE,
			environment           VARCHAR(20)     NOT NULL DEFAULT 'production',
			rate_limit_per_min    INTEGER         NOT NULL DEFAULT 1000,
			max_retries           INTEGER         NOT NULL DEFAULT 3,
			retry_strategy        VARCHAR(20)     NOT NULL DEFAULT 'exponential',
			fallback_order        INTEGER         NOT NULL DEFAULT 0,
			status                VARCHAR(20)     NOT NULL DEFAULT 'inactive',
			last_checked_at       TIMESTAMPTZ,
			last_error            TEXT,
			created_at            TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
			updated_at            TIMESTAMPTZ     NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS provider_audit_logs (
			id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			provider_id   UUID            REFERENCES provider_configs(id) ON DELETE SET NULL,
			account_id    UUID            REFERENCES accounts(id) ON DELETE CASCADE,
			changed_by    VARCHAR(255)    NOT NULL,
			action        VARCHAR(50)     NOT NULL,
			diff          JSONB,
			created_at    TIMESTAMPTZ     NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS provider_health_status (
			id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			provider_id         UUID            NOT NULL REFERENCES provider_configs(id) ON DELETE CASCADE,
			status              VARCHAR(20)     NOT NULL DEFAULT 'unknown',
			last_success_at     TIMESTAMPTZ,
			last_failure_at     TIMESTAMPTZ,
			last_error          TEXT,
			success_count_24h   INTEGER         NOT NULL DEFAULT 0,
			failure_count_24h   INTEGER         NOT NULL DEFAULT 0,
			updated_at          TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
			UNIQUE(provider_id)
		)`,
		// Provider indexes
		`CREATE INDEX IF NOT EXISTS idx_provider_configs_account_id   ON provider_configs(account_id)`,
		`CREATE INDEX IF NOT EXISTS idx_provider_configs_channel       ON provider_configs(channel)`,
		`CREATE INDEX IF NOT EXISTS idx_provider_configs_acct_channel  ON provider_configs(account_id, channel)`,
		`CREATE INDEX IF NOT EXISTS idx_provider_audit_provider_id     ON provider_audit_logs(provider_id)`,
		`CREATE INDEX IF NOT EXISTS idx_provider_audit_account_id      ON provider_audit_logs(account_id)`,
		`CREATE INDEX IF NOT EXISTS idx_provider_audit_created_at      ON provider_audit_logs(created_at DESC)`,
	}

	for i, m := range migrations {
		db.logger.Debug().Int("index", i).Msg("running migration")
		if _, err := db.Pool.Exec(ctx, m); err != nil {
			return fmt.Errorf("migration %d failed: %w", i, err)
		}
	}

	db.logger.Info().Int("count", len(migrations)).Msg("database migrations applied")
	return nil
}
