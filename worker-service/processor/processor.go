package processor

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	notificationv1 "github.com/notification-system/proto/notification/v1"
	"github.com/notification-system/shared/config"
	"github.com/notification-system/shared/database"
	"github.com/notification-system/shared/kafka"
	"github.com/notification-system/shared/logger"
	"github.com/notification-system/shared/middleware"
	"github.com/notification-system/shared/models"
	sharedRedis "github.com/notification-system/shared/redis"

	"github.com/google/uuid"
)

const (
	// Redis pub/sub channel for live delivery via WebSocket gateway
	websocketPushChannel = "push-notifications"
)

// PushMessage is the shape published to Redis for WebSocket gateway.
type PushMessage struct {
	NotificationID string            `json:"notification_id"`
	UserID         string            `json:"user_id"`
	AccountID      string            `json:"account_id"`
	ApplicationID  string            `json:"application_id"`
	Title          string            `json:"title"`
	Message        string            `json:"message"`
	Priority       string            `json:"priority"`
	Channel        string            `json:"channel"`
	Metadata       map[string]string `json:"metadata,omitempty"`
	Timestamp      time.Time         `json:"timestamp"`
}

// Processor handles notification processing with retry logic.
type Processor struct {
	db          *database.DB
	redis       *sharedRedis.Client
	producer    *kafka.Producer
	cfg         *config.Config
	log         *logger.Logger
	emailConn   *grpc.ClientConn
	smsConn     *grpc.ClientConn
	pushConn    *grpc.ClientConn
	emailClient notificationv1.NotificationChannelServiceClient
	smsClient   notificationv1.NotificationChannelServiceClient
	pushClient  notificationv1.NotificationChannelServiceClient
}

// New creates a new Processor with gRPC connections to channel services.
func New(cfg *config.Config, db *database.DB, redis *sharedRedis.Client, producer *kafka.Producer, log *logger.Logger) (*Processor, error) {
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}

	emailConn, err := grpc.NewClient(cfg.GRPC.EmailServiceAddr, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to email service: %w", err)
	}

	smsConn, err := grpc.NewClient(cfg.GRPC.SMSServiceAddr, opts...)
	if err != nil {
		emailConn.Close()
		return nil, fmt.Errorf("failed to connect to sms service: %w", err)
	}

	pushConn, err := grpc.NewClient(cfg.GRPC.PushServiceAddr, opts...)
	if err != nil {
		emailConn.Close()
		smsConn.Close()
		return nil, fmt.Errorf("failed to connect to push service: %w", err)
	}

	log.Info().
		Str("email_addr", cfg.GRPC.EmailServiceAddr).
		Str("sms_addr", cfg.GRPC.SMSServiceAddr).
		Str("push_addr", cfg.GRPC.PushServiceAddr).
		Msg("connected to channel services")

	return &Processor{
		db:          db,
		redis:       redis,
		producer:    producer,
		cfg:         cfg,
		log:         log,
		emailConn:   emailConn,
		smsConn:     smsConn,
		pushConn:    pushConn,
		emailClient: notificationv1.NewNotificationChannelServiceClient(emailConn),
		smsClient:   notificationv1.NewNotificationChannelServiceClient(smsConn),
		pushClient:  notificationv1.NewNotificationChannelServiceClient(pushConn),
	}, nil
}

// Close closes all gRPC connections.
func (p *Processor) Close() {
	if p.emailConn != nil {
		p.emailConn.Close()
	}
	if p.smsConn != nil {
		p.smsConn.Close()
	}
	if p.pushConn != nil {
		p.pushConn.Close()
	}
}

// ProcessNotification processes a single notification event for one channel.
func (p *Processor) ProcessNotification(ctx context.Context, event kafka.NotificationEvent) error {
	log := p.log.WithNotificationID(event.ID).WithUserID(event.UserID)

	// Handle WebSocket channel directly via Redis pub/sub
	if event.Channel == models.ChannelWebSocket || event.Channel == "websocket" {
		return p.handleWebSocketChannel(ctx, event)
	}

	// Handle in-app channel — store in DB and publish to Redis
	if event.Channel == models.ChannelInApp || event.Channel == "inapp" {
		return p.handleInAppChannel(ctx, event)
	}

	// Check if scheduled for later
	if event.ScheduledAt != nil && event.ScheduledAt.After(time.Now()) {
		log.Info().Time("scheduled_at", *event.ScheduledAt).Msg("notification scheduled for later, re-queuing")
		return p.producer.PublishToTopic(ctx, kafka.TopicForChannel(event.Channel), event)
	}

	// Update status to processing
	p.db.Pool.Exec(ctx,
		`UPDATE notifications SET status = $1, updated_at = NOW() WHERE id = $2`,
		models.StatusProcessing, event.ID,
	)

	// Get user info for delivery
	var email, phone string
	err := p.db.Pool.QueryRow(ctx,
		`SELECT COALESCE(email, ''), COALESCE(phone, '') FROM users WHERE id = $1`, event.UserID,
	).Scan(&email, &phone)
	if err != nil {
		log.Error().Err(err).Msg("user not found")
		p.producer.PublishToDLQ(ctx, event, "user not found")
		return nil
	}

	start := time.Now()
	err = p.sendToChannelWithRetry(ctx, event, email, phone, log)
	duration := time.Since(start).Seconds()
	middleware.NotificationProcessingDuration.WithLabelValues(event.Channel).Observe(duration)

	if err != nil {
		p.updateChannelStatus(ctx, event.ID, event.Channel, models.StatusFailed, err.Error(), event.Attempt)
		middleware.NotificationsProcessed.WithLabelValues(event.Channel, "failed").Inc()
		// Publish to DLQ if max attempts reached
		if event.Attempt >= event.MaxAttempts {
			p.producer.PublishToDLQ(ctx, event, err.Error())
		}
		p.db.Pool.Exec(ctx, `UPDATE notifications SET status = $1, updated_at = NOW() WHERE id = $2`, models.StatusFailed, event.ID)
		return nil
	}

	p.updateChannelStatus(ctx, event.ID, event.Channel, models.StatusSent, "", event.Attempt)
	middleware.NotificationsProcessed.WithLabelValues(event.Channel, "success").Inc()
	p.db.Pool.Exec(ctx, `UPDATE notifications SET status = $1, updated_at = NOW() WHERE id = $2`, models.StatusSent, event.ID)

	// After successful delivery, push real-time notification to WebSocket clients
	p.publishToRedisForWebSocket(ctx, event)

	log.WithChannel(event.Channel).Info().
		Dur("duration_ms", time.Duration(duration*1000)*time.Millisecond).
		Msg("channel delivery succeeded")

	return nil
}

// handleWebSocketChannel publishes to Redis pub/sub for live delivery.
func (p *Processor) handleWebSocketChannel(ctx context.Context, event kafka.NotificationEvent) error {
	p.publishToRedisForWebSocket(ctx, event)
	p.updateChannelStatus(ctx, event.ID, "websocket", models.StatusSent, "", 0)
	return nil
}

// handleInAppChannel stores the notification in inapp_messages and also publishes to Redis.
func (p *Processor) handleInAppChannel(ctx context.Context, event kafka.NotificationEvent) error {
	_, err := p.db.Pool.Exec(ctx,
		`INSERT INTO inapp_messages (id, notification_id, application_id, account_id, user_id, title, message, priority)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		 ON CONFLICT DO NOTHING`,
		uuid.New().String(), event.ID, event.ApplicationID, event.AccountID,
		event.UserID, event.Title, event.Message, event.Priority,
	)
	if err != nil {
		p.log.Error().Err(err).Str("notification_id", event.ID).Msg("failed to store inapp message")
		return err
	}

	p.updateChannelStatus(ctx, event.ID, "inapp", models.StatusDelivered, "", 0)
	// Also push real-time to WebSocket so open browser tab gets the badge update
	p.publishToRedisForWebSocket(ctx, event)
	return nil
}

// publishToRedisForWebSocket publishes the notification payload to the user's Redis pub/sub channel.
func (p *Processor) publishToRedisForWebSocket(ctx context.Context, event kafka.NotificationEvent) {
	msg := PushMessage{
		NotificationID: event.ID,
		UserID:         event.UserID,
		AccountID:      event.AccountID,
		ApplicationID:  event.ApplicationID,
		Title:          event.Title,
		Message:        event.Message,
		Priority:       event.Priority,
		Channel:        event.Channel,
		Metadata:       event.Metadata,
		Timestamp:      time.Now().UTC(),
	}
	data, err := json.Marshal(msg)
	if err != nil {
		p.log.Error().Err(err).Msg("failed to marshal push message")
		return
	}
	if err := p.redis.PublishNotification(ctx, websocketPushChannel, string(data)); err != nil {
		p.log.Error().Err(err).Str("redis_channel", websocketPushChannel).Msg("failed to publish to Redis pub/sub")
	} else {
		p.log.Debug().Str("redis_channel", websocketPushChannel).Str("notification_id", event.ID).Msg("published to Redis pub/sub")
	}
}

func (p *Processor) sendToChannelWithRetry(ctx context.Context, event kafka.NotificationEvent, email, phone string, log *logger.Logger) error {
	var lastErr error

	for attempt := 0; attempt <= event.MaxAttempts; attempt++ {
		if attempt > 0 {
			// Exponential backoff: 30s, 60s, 2min, 4min, 8min
			base := 30 * time.Second
			delay := time.Duration(math.Pow(2, float64(attempt-1))) * base
			if delay > 8*time.Minute {
				delay = 8 * time.Minute
			}
			log.Info().Int("attempt", attempt).Dur("delay", delay).Str("channel", event.Channel).Msg("retrying after backoff")
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
			}
		}

		err := p.sendToChannel(ctx, event, email, phone)
		if err == nil {
			return nil
		}
		lastErr = err
		log.Warn().Err(err).Int("attempt", attempt).Str("channel", event.Channel).Msg("delivery attempt failed")
		event.Attempt = attempt + 1
	}

	return fmt.Errorf("all %d attempts failed for channel %s: %w", event.MaxAttempts+1, event.Channel, lastErr)
}

func (p *Processor) sendToChannel(ctx context.Context, event kafka.NotificationEvent, email, phone string) error {
	req := &notificationv1.SendNotificationRequest{
		NotificationId: event.ID,
		UserId:         event.UserID,
		Title:          event.Title,
		Message:        event.Message,
		Metadata:       event.Metadata,
		RecipientEmail: email,
		RecipientPhone: phone,
	}

	switch event.Priority {
	case models.PriorityLow:
		req.Priority = notificationv1.Priority_PRIORITY_LOW
	case models.PriorityHigh:
		req.Priority = notificationv1.Priority_PRIORITY_HIGH
	case models.PriorityCritical:
		req.Priority = notificationv1.Priority_PRIORITY_CRITICAL
	default:
		req.Priority = notificationv1.Priority_PRIORITY_NORMAL
	}

	var resp *notificationv1.SendNotificationResponse
	var err error

	switch event.Channel {
	case models.ChannelEmail:
		req.Channel = notificationv1.Channel_CHANNEL_EMAIL
		resp, err = p.emailClient.SendNotification(ctx, req)
	case models.ChannelSMS:
		req.Channel = notificationv1.Channel_CHANNEL_SMS
		resp, err = p.smsClient.SendNotification(ctx, req)
	case models.ChannelPush:
		req.Channel = notificationv1.Channel_CHANNEL_PUSH
		resp, err = p.pushClient.SendNotification(ctx, req)
	default:
		return fmt.Errorf("unknown channel: %s", event.Channel)
	}

	if err != nil {
		return fmt.Errorf("grpc call failed: %w", err)
	}
	if !resp.Success {
		return fmt.Errorf("channel service returned error: %s", resp.ErrorMessage)
	}
	return nil
}

func (p *Processor) getEnabledChannels(ctx context.Context, userID string, requestedChannels []string) []string {
	cached, err := p.redis.GetCachedUserPreferences(ctx, userID)
	if err == nil && cached != "" {
		var prefs []models.UserPreference
		if json.Unmarshal([]byte(cached), &prefs) == nil {
			return filterChannels(prefs, requestedChannels)
		}
	}

	rows, err := p.db.Pool.Query(ctx, `SELECT channel, enabled FROM user_preferences WHERE user_id = $1`, userID)
	if err != nil {
		return requestedChannels
	}
	defer rows.Close()

	var prefs []models.UserPreference
	for rows.Next() {
		var pref models.UserPreference
		rows.Scan(&pref.Channel, &pref.Enabled)
		prefs = append(prefs, pref)
	}

	prefsJSON, _ := json.Marshal(prefs)
	p.redis.CacheUserPreferences(ctx, userID, string(prefsJSON))
	return filterChannels(prefs, requestedChannels)
}

func filterChannels(prefs []models.UserPreference, requested []string) []string {
	if len(prefs) == 0 {
		return requested
	}
	enabledMap := make(map[string]bool)
	for _, p := range prefs {
		enabledMap[p.Channel] = p.Enabled
	}
	var result []string
	for _, ch := range requested {
		if enabled, ok := enabledMap[ch]; !ok || enabled {
			result = append(result, ch)
		}
	}
	if len(result) == 0 {
		return requested
	}
	return result
}

func (p *Processor) updateChannelStatus(ctx context.Context, notificationID, channel, status, lastError string, attempts int) {
	errStr := &lastError
	if lastError == "" {
		errStr = nil
	}
	_, err := p.db.Pool.Exec(ctx,
		`UPDATE notification_channels
		 SET status = $1, attempts = $2, last_error = $3,
		     sent_at = CASE WHEN $1 IN ('sent', 'delivered') THEN NOW() ELSE sent_at END,
		     updated_at = NOW()
		 WHERE notification_id = $4 AND channel = $5`,
		status, attempts, errStr, notificationID, channel,
	)
	if err != nil {
		p.log.Error().Err(err).Str("notification_id", notificationID).Str("channel", channel).Msg("failed to update channel status")
	}
}
