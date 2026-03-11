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
		`CREATE TABLE IF NOT EXISTS users (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			email VARCHAR(255) UNIQUE NOT NULL,
			phone VARCHAR(20),
			name VARCHAR(255) NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS user_preferences (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id UUID REFERENCES users(id) ON DELETE CASCADE,
			channel VARCHAR(20) NOT NULL,
			enabled BOOLEAN DEFAULT true,
			quiet_hours_start TIME,
			quiet_hours_end TIME,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			UNIQUE(user_id, channel)
		)`,
		`CREATE TABLE IF NOT EXISTS notifications (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id UUID REFERENCES users(id) ON DELETE CASCADE,
			title VARCHAR(500) NOT NULL,
			message TEXT NOT NULL,
			priority VARCHAR(20) DEFAULT 'normal',
			status VARCHAR(20) DEFAULT 'pending',
			scheduled_at TIMESTAMP WITH TIME ZONE,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS notification_channels (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			notification_id UUID REFERENCES notifications(id) ON DELETE CASCADE,
			channel VARCHAR(20) NOT NULL,
			status VARCHAR(20) DEFAULT 'pending',
			attempts INT DEFAULT 0,
			last_error TEXT,
			sent_at TIMESTAMP WITH TIME ZONE,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_notifications_user_id ON notifications(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_notifications_status ON notifications(status)`,
		`CREATE INDEX IF NOT EXISTS idx_notifications_scheduled_at ON notifications(scheduled_at)`,
		`CREATE INDEX IF NOT EXISTS idx_notification_channels_notification_id ON notification_channels(notification_id)`,
		`CREATE INDEX IF NOT EXISTS idx_notification_channels_status ON notification_channels(status)`,
		`CREATE INDEX IF NOT EXISTS idx_user_preferences_user_id ON user_preferences(user_id)`,
		// Seed a test user
		`INSERT INTO users (id, email, phone, name)
		 VALUES ('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'testuser@example.com', '+8801700000000', 'Test User')
		 ON CONFLICT (id) DO NOTHING`,
		// Seed user preferences
		`INSERT INTO user_preferences (user_id, channel, enabled)
		 VALUES
		   ('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'email', true),
		   ('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'sms', true),
		   ('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'push', true)
		 ON CONFLICT (user_id, channel) DO NOTHING`,
	}

	for i, m := range migrations {
		if _, err := db.Pool.Exec(ctx, m); err != nil {
			return fmt.Errorf("migration %d failed: %w", i, err)
		}
	}

	db.logger.Info().Int("count", len(migrations)).Msg("database migrations applied")
	return nil
}
