package logger

import (
	"io"
	"os"
	"time"

	"github.com/rs/zerolog"
)

// Logger wraps zerolog for structured logging across services.
type Logger struct {
	zerolog.Logger
}

// New creates a new structured logger with the given service name.
func New(serviceName string) *Logger {
	var output io.Writer

	if os.Getenv("LOG_FORMAT") == "json" {
		output = os.Stdout
	} else {
		output = zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: time.RFC3339,
		}
	}

	level := zerolog.InfoLevel
	if l := os.Getenv("LOG_LEVEL"); l != "" {
		if parsed, err := zerolog.ParseLevel(l); err == nil {
			level = parsed
		}
	}

	zl := zerolog.New(output).
		Level(level).
		With().
		Timestamp().
		Str("service", serviceName).
		Caller().
		Logger()

	return &Logger{Logger: zl}
}

// WithRequestID returns a new logger with the request ID field.
func (l *Logger) WithRequestID(requestID string) *Logger {
	nl := l.Logger.With().Str("request_id", requestID).Logger()
	return &Logger{Logger: nl}
}

// WithUserID returns a new logger with the user ID field.
func (l *Logger) WithUserID(userID string) *Logger {
	nl := l.Logger.With().Str("user_id", userID).Logger()
	return &Logger{Logger: nl}
}

// WithNotificationID returns a new logger with the notification ID field.
func (l *Logger) WithNotificationID(notificationID string) *Logger {
	nl := l.Logger.With().Str("notification_id", notificationID).Logger()
	return &Logger{Logger: nl}
}

// WithChannel returns a new logger with the channel field.
func (l *Logger) WithChannel(channel string) *Logger {
	nl := l.Logger.With().Str("channel", channel).Logger()
	return &Logger{Logger: nl}
}
