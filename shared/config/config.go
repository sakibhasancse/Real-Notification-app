package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds all configuration for the application.
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Redis    RedisConfig
	Kafka    KafkaConfig
	GRPC     GRPCConfig
	JWT      JWTConfig
}

// ServerConfig holds HTTP server settings.
type ServerConfig struct {
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

// DatabaseConfig holds PostgreSQL settings.
type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
	MaxConns int32
}

// RedisConfig holds Redis settings.
type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

// KafkaConfig holds Kafka settings.
type KafkaConfig struct {
	Brokers        []string
	NotifyTopic    string
	DLQTopic       string
	ConsumerGroup  string
	MaxRetries     int
	RetryBaseDelay time.Duration
}

// GRPCConfig holds gRPC service addresses.
type GRPCConfig struct {
	EmailServiceAddr string
	SMSServiceAddr   string
	PushServiceAddr  string
	Port             string
}

// JWTConfig holds JWT settings.
type JWTConfig struct {
	Secret     string
	Expiration time.Duration
}

// Load returns a Config populated from environment variables with sensible defaults.
func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port:         getEnv("SERVER_PORT", "8080"),
			ReadTimeout:  getDurationEnv("SERVER_READ_TIMEOUT", 10*time.Second),
			WriteTimeout: getDurationEnv("SERVER_WRITE_TIMEOUT", 10*time.Second),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "notification"),
			Password: getEnv("DB_PASSWORD", "notification"),
			DBName:   getEnv("DB_NAME", "notification_db"),
			SSLMode:  getEnv("DB_SSL_MODE", "disable"),
			MaxConns: int32(getIntEnv("DB_MAX_CONNS", 20)),
		},
		Redis: RedisConfig{
			Addr:     getEnv("REDIS_ADDR", "localhost:6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getIntEnv("REDIS_DB", 0),
		},
		Kafka: KafkaConfig{
			Brokers:        []string{getEnv("KAFKA_BROKERS", "localhost:9092")},
			NotifyTopic:    getEnv("KAFKA_NOTIFY_TOPIC", "notifications"),
			DLQTopic:       getEnv("KAFKA_DLQ_TOPIC", "notifications-dlq"),
			ConsumerGroup:  getEnv("KAFKA_CONSUMER_GROUP", "notification-workers"),
			MaxRetries:     getIntEnv("KAFKA_MAX_RETRIES", 3),
			RetryBaseDelay: getDurationEnv("KAFKA_RETRY_BASE_DELAY", 1*time.Second),
		},
		GRPC: GRPCConfig{
			EmailServiceAddr: getEnv("GRPC_EMAIL_ADDR", "localhost:50051"),
			SMSServiceAddr:   getEnv("GRPC_SMS_ADDR", "localhost:50052"),
			PushServiceAddr:  getEnv("GRPC_PUSH_ADDR", "localhost:50053"),
			Port:             getEnv("GRPC_PORT", "50051"),
		},
		JWT: JWTConfig{
			Secret:     getEnv("JWT_SECRET", "notification-system-secret-key-change-in-production"),
			Expiration: getDurationEnv("JWT_EXPIRATION", 24*time.Hour),
		},
	}
}

// DSN returns the PostgreSQL connection string.
func (d *DatabaseConfig) DSN() string {
	return "postgres://" + d.User + ":" + d.Password + "@" + d.Host + ":" + d.Port + "/" + d.DBName + "?sslmode=" + d.SSLMode
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getIntEnv(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}

func getDurationEnv(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}
