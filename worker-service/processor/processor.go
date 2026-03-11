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
)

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

// ProcessNotification processes a single notification event.
func (p *Processor) ProcessNotification(ctx context.Context, event kafka.NotificationEvent) error {
	log := p.log.WithNotificationID(event.ID).WithUserID(event.UserID)

	// Check if scheduled for later
	if event.ScheduledAt != nil && event.ScheduledAt.After(time.Now()) {
		log.Info().Time("scheduled_at", *event.ScheduledAt).Msg("notification scheduled for later, re-queuing")
		return p.producer.Publish(ctx, event)
	}

	// Update status to processing
	p.db.Pool.Exec(ctx,
		`UPDATE notifications SET status = $1, updated_at = NOW() WHERE id = $2`,
		models.StatusProcessing, event.ID,
	)

	// Get user info for delivery
	var email, phone string
	err := p.db.Pool.QueryRow(ctx,
		`SELECT email, COALESCE(phone, '') FROM users WHERE id = $1`, event.UserID,
	).Scan(&email, &phone)
	if err != nil {
		log.Error().Err(err).Msg("user not found")
		p.producer.PublishToDLQ(ctx, event, "user not found")
		return nil
	}

	// Get enabled channels from user preferences (with cache)
	enabledChannels := p.getEnabledChannels(ctx, event.UserID, event.Channels)

	allSuccess := true
	for _, channel := range enabledChannels {
		start := time.Now()

		err := p.sendToChannel(ctx, event, channel, email, phone)
		duration := time.Since(start).Seconds()

		middleware.NotificationProcessingDuration.WithLabelValues(channel).Observe(duration)

		if err != nil {
			allSuccess = false
			log.WithChannel(channel).Error().Err(err).Msg("channel delivery failed")

			// Retry with exponential backoff
			if event.Attempt < p.cfg.Kafka.MaxRetries {
				event.Attempt++
				delay := time.Duration(math.Pow(2, float64(event.Attempt))) * p.cfg.Kafka.RetryBaseDelay
				log.Info().Int("attempt", event.Attempt).Dur("delay", delay).Msg("scheduling retry")

				time.Sleep(delay)

				if retryErr := p.sendToChannel(ctx, event, channel, email, phone); retryErr != nil {
					// Update channel status to failed
					p.updateChannelStatus(ctx, event.ID, channel, models.StatusFailed, retryErr.Error(), event.Attempt)
					middleware.NotificationsProcessed.WithLabelValues(channel, "failed").Inc()

					if event.Attempt >= p.cfg.Kafka.MaxRetries {
						p.producer.PublishToDLQ(ctx, event, fmt.Sprintf("channel %s: %s", channel, retryErr.Error()))
					}
				} else {
					p.updateChannelStatus(ctx, event.ID, channel, models.StatusSent, "", event.Attempt)
					middleware.NotificationsProcessed.WithLabelValues(channel, "success").Inc()
				}
			} else {
				p.updateChannelStatus(ctx, event.ID, channel, models.StatusFailed, err.Error(), event.Attempt)
				middleware.NotificationsProcessed.WithLabelValues(channel, "failed").Inc()
				p.producer.PublishToDLQ(ctx, event, fmt.Sprintf("max retries exceeded for channel %s", channel))
			}
		} else {
			p.updateChannelStatus(ctx, event.ID, channel, models.StatusSent, "", event.Attempt)
			middleware.NotificationsProcessed.WithLabelValues(channel, "success").Inc()
			log.WithChannel(channel).Info().Dur("duration_ms", time.Duration(duration*1000)*time.Millisecond).Msg("channel delivery succeeded")
		}
	}

	// Update overall notification status
	finalStatus := models.StatusSent
	if !allSuccess {
		finalStatus = models.StatusFailed
	}
	p.db.Pool.Exec(ctx,
		`UPDATE notifications SET status = $1, updated_at = NOW() WHERE id = $2`,
		finalStatus, event.ID,
	)

	return nil
}

func (p *Processor) sendToChannel(ctx context.Context, event kafka.NotificationEvent, channel, email, phone string) error {
	req := &notificationv1.SendNotificationRequest{
		NotificationId: event.ID,
		UserId:         event.UserID,
		Title:          event.Title,
		Message:        event.Message,
		Metadata:       event.Metadata,
		RecipientEmail: email,
		RecipientPhone: phone,
	}

	// Set priority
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

	switch channel {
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
		return fmt.Errorf("unknown channel: %s", channel)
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
	// Try cache
	cached, err := p.redis.GetCachedUserPreferences(ctx, userID)
	if err == nil && cached != "" {
		var prefs []models.UserPreference
		if json.Unmarshal([]byte(cached), &prefs) == nil {
			return filterChannels(prefs, requestedChannels)
		}
	}

	// Query database
	rows, err := p.db.Pool.Query(ctx,
		`SELECT channel, enabled FROM user_preferences WHERE user_id = $1`, userID,
	)
	if err != nil {
		return requestedChannels
	}
	defer rows.Close()

	var prefs []models.UserPreference
	for rows.Next() {
		var p models.UserPreference
		rows.Scan(&p.Channel, &p.Enabled)
		prefs = append(prefs, p)
	}

	// Cache for future use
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
	_, err := p.db.Pool.Exec(ctx,
		`UPDATE notification_channels 
		 SET status = $1, attempts = $2, last_error = $3, sent_at = CASE WHEN $1 = 'sent' THEN NOW() ELSE sent_at END, updated_at = NOW()
		 WHERE notification_id = $4 AND channel = $5`,
		status, attempts, lastError, notificationID, channel,
	)
	if err != nil {
		p.log.Error().Err(err).Str("notification_id", notificationID).Str("channel", channel).Msg("failed to update channel status")
	}
}
