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
	writer    *kafkago.Writer
	dlqWriter *kafkago.Writer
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
	ID          string            `json:"id"`
	UserID      string            `json:"user_id"`
	Title       string            `json:"title"`
	Message     string            `json:"message"`
	Priority    string            `json:"priority"`
	Channels    []string          `json:"channels"`
	ScheduledAt *time.Time        `json:"scheduled_at,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	Attempt     int               `json:"attempt"`
	CreatedAt   time.Time         `json:"created_at"`
}

// NewProducer creates a new Kafka producer.
func NewProducer(cfg config.KafkaConfig, log *logger.Logger) *Producer {
	writer := &kafkago.Writer{
		Addr:         kafkago.TCP(cfg.Brokers...),
		Topic:        cfg.NotifyTopic,
		Balancer:     &kafkago.LeastBytes{},
		BatchTimeout: 10 * time.Millisecond,
		BatchSize:    100,
		Async:        false,
		RequiredAcks: kafkago.RequireAll,
	}

	dlqWriter := &kafkago.Writer{
		Addr:         kafkago.TCP(cfg.Brokers...),
		Topic:        cfg.DLQTopic,
		Balancer:     &kafkago.LeastBytes{},
		BatchTimeout: 10 * time.Millisecond,
		RequiredAcks: kafkago.RequireAll,
	}

	log.Info().Strs("brokers", cfg.Brokers).Str("topic", cfg.NotifyTopic).Msg("kafka producer initialized")
	return &Producer{writer: writer, dlqWriter: dlqWriter, logger: log}
}

// Publish sends a notification event to Kafka.
func (p *Producer) Publish(ctx context.Context, event NotificationEvent) error {
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	msg := kafkago.Message{
		Key:   []byte(event.UserID),
		Value: data,
		Headers: []kafkago.Header{
			{Key: "notification_id", Value: []byte(event.ID)},
			{Key: "priority", Value: []byte(event.Priority)},
		},
	}

	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		p.logger.Error().Err(err).Str("notification_id", event.ID).Msg("failed to publish event")
		return fmt.Errorf("failed to publish event: %w", err)
	}

	p.logger.Info().Str("notification_id", event.ID).Msg("event published to kafka")
	return nil
}

// PublishBatch sends multiple notification events to Kafka.
func (p *Producer) PublishBatch(ctx context.Context, events []NotificationEvent) error {
	messages := make([]kafkago.Message, 0, len(events))
	for _, event := range events {
		data, err := json.Marshal(event)
		if err != nil {
			p.logger.Error().Err(err).Str("notification_id", event.ID).Msg("failed to marshal event")
			continue
		}
		messages = append(messages, kafkago.Message{
			Key:   []byte(event.UserID),
			Value: data,
			Headers: []kafkago.Header{
				{Key: "notification_id", Value: []byte(event.ID)},
				{Key: "priority", Value: []byte(event.Priority)},
			},
		})
	}

	if err := p.writer.WriteMessages(ctx, messages...); err != nil {
		return fmt.Errorf("failed to publish batch: %w", err)
	}

	p.logger.Info().Int("count", len(messages)).Msg("batch events published to kafka")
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
		},
	}

	if err := p.dlqWriter.WriteMessages(ctx, msg); err != nil {
		return fmt.Errorf("failed to publish to DLQ: %w", err)
	}

	p.logger.Warn().Str("notification_id", event.ID).Str("reason", reason).Msg("event sent to DLQ")
	return nil
}

// Close closes the Kafka producer connections.
func (p *Producer) Close() error {
	p.writer.Close()
	p.dlqWriter.Close()
	p.logger.Info().Msg("kafka producer closed")
	return nil
}

// NewConsumer creates a new Kafka consumer.
func NewConsumer(cfg config.KafkaConfig, log *logger.Logger) *Consumer {
	reader := kafkago.NewReader(kafkago.ReaderConfig{
		Brokers:        cfg.Brokers,
		Topic:          cfg.NotifyTopic,
		GroupID:        cfg.ConsumerGroup,
		MinBytes:       1,
		MaxBytes:       10e6,
		MaxWait:        500 * time.Millisecond,
		CommitInterval: time.Second,
		StartOffset:    kafkago.LastOffset,
	})

	log.Info().Strs("brokers", cfg.Brokers).Str("topic", cfg.NotifyTopic).Str("group", cfg.ConsumerGroup).Msg("kafka consumer initialized")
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
