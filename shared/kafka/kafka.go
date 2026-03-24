package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/notification-system/shared/config"
	"github.com/notification-system/shared/logger"
	kafkago "github.com/segmentio/kafka-go"
)

// Producer wraps Kafka writer for publishing messages.
type Producer struct {
	writers   map[string]*kafkago.Writer // topic -> writer
	dlqWriter *kafkago.Writer
	brokers   []string
	logger    *logger.Logger
}

// Consumer wraps Kafka reader for consuming messages.
type Consumer struct {
	reader *kafkago.Reader
	logger *logger.Logger
	cfg    config.KafkaConfig
}

// NotificationEvent represents a notification event in the queue.
type NotificationEvent struct {
	ID            string            `json:"id"`
	AccountID     string            `json:"account_id"`
	ApplicationID string            `json:"application_id"`
	UserID        string            `json:"user_id"`
	TraceID       string            `json:"trace_id"`
	Title         string            `json:"title"`
	Message       string            `json:"message"`
	Priority      string            `json:"priority"`
	Channel       string            `json:"channel"` // single channel per message
	Channels      []string          `json:"channels,omitempty"`
	ScheduledAt   *time.Time        `json:"scheduled_at,omitempty"`
	Metadata      map[string]string `json:"metadata,omitempty"`
	Variables     map[string]string `json:"variables,omitempty"`
	Attempt       int               `json:"attempt"`
	MaxAttempts   int               `json:"max_attempts"`
	CreatedAt     time.Time         `json:"created_at"`
}

// NewProducer creates a new Kafka producer with per-topic writers.
func NewProducer(cfg config.KafkaConfig, log *logger.Logger) *Producer {
	topics := []string{
		cfg.NotifyTopic,
		cfg.EmailTopic,
		cfg.SMSTopic,
		cfg.PushTopic,
		cfg.WebSocketTopic,
		cfg.InAppTopic,
	}

	writers := make(map[string]*kafkago.Writer, len(topics))
	for _, topic := range topics {
		writers[topic] = &kafkago.Writer{
			Addr:         kafkago.TCP(cfg.Brokers...),
			Topic:        topic,
			Balancer:     &kafkago.Hash{}, // partition by user_id for ordering
			BatchTimeout: 10 * time.Millisecond,
			BatchSize:    100,
			Async:        false,
			RequiredAcks: kafkago.RequireOne,
		}
	}

	dlqWriter := &kafkago.Writer{
		Addr:         kafkago.TCP(cfg.Brokers...),
		Topic:        cfg.DLQTopic,
		Balancer:     &kafkago.LeastBytes{},
		BatchTimeout: 10 * time.Millisecond,
		RequiredAcks: kafkago.RequireOne,
	}

	log.Info().Strs("brokers", cfg.Brokers).Msg("kafka producer initialized")
	return &Producer{writers: writers, dlqWriter: dlqWriter, brokers: cfg.Brokers, logger: log}
}

// Publish sends a notification event to a specific topic.
func (p *Producer) PublishToTopic(ctx context.Context, topic string, event NotificationEvent) error {
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	writer, ok := p.writers[topic]
	if !ok {
		// lazy-create writer for unknown topics
		writer = &kafkago.Writer{
			Addr:         kafkago.TCP(p.brokers...),
			Topic:        topic,
			Balancer:     &kafkago.Hash{},
			BatchTimeout: 10 * time.Millisecond,
			RequiredAcks: kafkago.RequireOne,
		}
		p.writers[topic] = writer
	}

	msg := kafkago.Message{
		Key:   []byte(event.UserID),
		Value: data,
		Headers: []kafkago.Header{
			{Key: "notification_id", Value: []byte(event.ID)},
			{Key: "account_id", Value: []byte(event.AccountID)},
			{Key: "trace_id", Value: []byte(event.TraceID)},
			{Key: "channel", Value: []byte(event.Channel)},
			{Key: "priority", Value: []byte(event.Priority)},
		},
	}

	if err := writer.WriteMessages(ctx, msg); err != nil {
		p.logger.Error().Err(err).Str("topic", topic).Str("notification_id", event.ID).Msg("failed to publish event")
		return fmt.Errorf("failed to publish event: %w", err)
	}

	p.logger.Info().Str("topic", topic).Str("notification_id", event.ID).Str("channel", event.Channel).Msg("event published to kafka")
	return nil
}

// Publish sends to the default notifications topic (backward compat).
func (p *Producer) Publish(ctx context.Context, event NotificationEvent) error {
	return p.PublishToTopic(ctx, "notifications", event)
}

// PublishBatch sends multiple notification events to Kafka.
func (p *Producer) PublishBatch(ctx context.Context, events []NotificationEvent) error {
	// group by topic
	byTopic := make(map[string][]NotificationEvent)
	for _, e := range events {
		topic := topicForChannel(e.Channel)
		byTopic[topic] = append(byTopic[topic], e)
	}

	for topic, evts := range byTopic {
		messages := make([]kafkago.Message, 0, len(evts))
		for _, event := range evts {
			data, err := json.Marshal(event)
			if err != nil {
				p.logger.Error().Err(err).Str("notification_id", event.ID).Msg("failed to marshal event")
				continue
			}
			messages = append(messages, kafkago.Message{
				Key:   []byte(event.UserID),
				Value: data,
			})
		}

		writer, ok := p.writers[topic]
		if !ok {
			continue
		}

		if err := writer.WriteMessages(ctx, messages...); err != nil {
			return fmt.Errorf("failed to publish batch to %s: %w", topic, err)
		}
	}

	p.logger.Info().Int("count", len(events)).Msg("batch events published to kafka")
	return nil
}

// PublishToDLQ sends a failed event to the dead letter queue.
func (p *Producer) PublishToDLQ(ctx context.Context, event NotificationEvent, reason string) error {
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal DLQ event: %w", err)
	}

	msg := kafkago.Message{
		Key:   []byte(event.UserID),
		Value: data,
		Headers: []kafkago.Header{
			{Key: "notification_id", Value: []byte(event.ID)},
			{Key: "dlq_reason", Value: []byte(reason)},
			{Key: "original_attempts", Value: []byte(fmt.Sprintf("%d", event.Attempt))},
			{Key: "channel", Value: []byte(event.Channel)},
		},
	}

	if err := p.dlqWriter.WriteMessages(ctx, msg); err != nil {
		return fmt.Errorf("failed to publish to DLQ: %w", err)
	}

	p.logger.Warn().Str("notification_id", event.ID).Str("reason", reason).Str("channel", event.Channel).Msg("event sent to DLQ")
	return nil
}

// Close closes the Kafka producer connections.
func (p *Producer) Close() error {
	for _, w := range p.writers {
		w.Close()
	}
	p.dlqWriter.Close()
	p.logger.Info().Msg("kafka producer closed")
	return nil
}

// NewConsumer creates a new Kafka consumer for a specific topic and group.
func NewConsumer(cfg config.KafkaConfig, log *logger.Logger) *Consumer {
	return NewConsumerForTopic(cfg, cfg.NotifyTopic, cfg.ConsumerGroup, log)
}

// NewConsumerForTopic creates a consumer for a specific topic + consumer group.
func NewConsumerForTopic(cfg config.KafkaConfig, topic, group string, log *logger.Logger) *Consumer {
	reader := kafkago.NewReader(kafkago.ReaderConfig{
		Brokers:        cfg.Brokers,
		Topic:          topic,
		GroupID:        group,
		MinBytes:       1,
		MaxBytes:       10e6, // 10MB
		MaxWait:        500 * time.Millisecond,
		CommitInterval: time.Second,
		StartOffset:    kafkago.LastOffset,
	})

	log.Info().Strs("brokers", cfg.Brokers).Str("topic", topic).Str("group", group).Msg("kafka consumer initialized")
	return &Consumer{reader: reader, logger: log, cfg: cfg}
}

// NewMultiTopicConsumer creates a new Kafka consumer for multiple topics.
func NewMultiTopicConsumer(cfg config.KafkaConfig, topics []string, group string, log *logger.Logger) *Consumer {
	reader := kafkago.NewReader(kafkago.ReaderConfig{
		Brokers:        cfg.Brokers,
		GroupTopics:    topics,
		GroupID:        group,
		MinBytes:       1,
		MaxBytes:       10e6, // 10MB
		MaxWait:        500 * time.Millisecond,
		CommitInterval: time.Second,
		StartOffset:    kafkago.LastOffset,
	})

	log.Info().Strs("brokers", cfg.Brokers).Strs("topics", topics).Str("group", group).Msg("kafka multi-topic consumer initialized")
	return &Consumer{reader: reader, logger: log, cfg: cfg}
}

// Consume reads messages from Kafka and calls the handler for each.
func (c *Consumer) Consume(ctx context.Context, handler func(context.Context, NotificationEvent) error) error {
	c.logger.Info().Msg("starting kafka consumer loop")

	for {
		select {
		case <-ctx.Done():
			c.logger.Info().Msg("kafka consumer context cancelled")
			return nil
		default:
		}

		msg, err := c.reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			c.logger.Error().Err(err).Msg("failed to read kafka message")
			continue
		}

		var event NotificationEvent
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			c.logger.Error().Err(err).Msg("failed to unmarshal kafka message")
			continue
		}

		c.logger.Info().
			Str("notification_id", event.ID).
			Str("channel", event.Channel).
			Int64("offset", msg.Offset).
			Int("partition", msg.Partition).
			Msg("consumed notification event")

		if err := handler(ctx, event); err != nil {
			c.logger.Error().Err(err).Str("notification_id", event.ID).Msg("failed to process event")
		}
	}
}

// Close closes the Kafka consumer.
func (c *Consumer) Close() error {
	c.logger.Info().Msg("kafka consumer closed")
	return c.reader.Close()
}

// topicForChannel returns the Kafka topic for a given notification channel.
func topicForChannel(channel string) string {
	switch channel {
	case "email":
		return "notifications.email"
	case "sms":
		return "notifications.sms"
	case "push":
		return "notifications.push"
	case "websocket":
		return "notifications.websocket"
	case "inapp":
		return "notifications.inapp"
	default:
		return "notifications"
	}
}

// TopicForChannel is the exported version for use in other packages.
func TopicForChannel(channel string) string {
	return topicForChannel(channel)
}
