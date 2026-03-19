package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/notification-system/shared/config"
	"github.com/notification-system/shared/logger"
)

// Client wraps the Redis client.
type Client struct {
	RDB    *redis.Client
	logger *logger.Logger
}

// New creates a new Redis client.
func New(cfg config.RedisConfig, log *logger.Logger) (*Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:         cfg.Addr,
		Password:     cfg.Password,
		DB:           cfg.DB,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolSize:     20,
		MinIdleConns: 5,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	log.Info().Str("addr", cfg.Addr).Msg("redis connected")
	return &Client{RDB: rdb, logger: log}, nil
}

// Close closes the Redis connection.
func (c *Client) Close() error {
	c.logger.Info().Msg("redis connection closed")
	return c.RDB.Close()
}

// SetUserConnection stores a WebSocket connection mapping.
func (c *Client) SetUserConnection(ctx context.Context, userID, serverID string) error {
	key := fmt.Sprintf("ws:conn:%s", userID)
	return c.RDB.SAdd(ctx, key, serverID).Err()
}

// RemoveUserConnection removes a WebSocket connection mapping.
func (c *Client) RemoveUserConnection(ctx context.Context, userID, serverID string) error {
	key := fmt.Sprintf("ws:conn:%s", userID)
	return c.RDB.SRem(ctx, key, serverID).Err()
}

// GetUserConnections returns all server IDs for a user's connections.
func (c *Client) GetUserConnections(ctx context.Context, userID string) ([]string, error) {
	key := fmt.Sprintf("ws:conn:%s", userID)
	return c.RDB.SMembers(ctx, key).Result()
}

// CacheUserPreferences caches user notification preferences.
func (c *Client) CacheUserPreferences(ctx context.Context, userID string, prefs string) error {
	key := fmt.Sprintf("prefs:%s", userID)
	return c.RDB.Set(ctx, key, prefs, 10*time.Minute).Err()
}

// GetCachedUserPreferences retrieves cached user preferences.
func (c *Client) GetCachedUserPreferences(ctx context.Context, userID string) (string, error) {
	key := fmt.Sprintf("prefs:%s", userID)
	return c.RDB.Get(ctx, key).Result()
}

// PublishNotification publishes a notification to a Redis pub/sub channel.
func (c *Client) PublishNotification(ctx context.Context, channel, message string) error {
	return c.RDB.Publish(ctx, channel, message).Err()
}

// Subscribe subscribes to a Redis pub/sub channel.
func (c *Client) Subscribe(ctx context.Context, channels ...string) *redis.PubSub {
	return c.RDB.Subscribe(ctx, channels...)
}

// RecordSpan records a trace span to Redis.
func (c *Client) RecordSpan(ctx context.Context, span interface{}) error {
	// Accept interface{} so we can import models without a circular dependency if this file moves,
	// however since it's just JSON, we can marshal it directly.
	spanJSON, err := json.Marshal(span)
	if err != nil {
		return err
	}
	
	// Fast-track extraction via map since it's already an interface or struct.
	var spanMap map[string]interface{}
	json.Unmarshal(spanJSON, &spanMap)
	traceID := spanMap["trace_id"].(string)

	key := fmt.Sprintf("trace:%s", traceID)
	pipe := c.RDB.Pipeline()
	pipe.RPush(ctx, key, spanJSON)
	pipe.Expire(ctx, key, 24*time.Hour) // Keep traces for 24 hours
	
	// Add to recent traces sorted sent for UI listing
	pipe.ZAdd(ctx, "recent_traces", redis.Z{
		Score:  float64(time.Now().UnixNano() / int64(time.Millisecond)),
		Member: traceID,
	})
	// keep only the last 100 traces
	pipe.ZRemRangeByRank(ctx, "recent_traces", 0, -101)
	
	_, err = pipe.Exec(ctx)
	return err
}

// GetTrace retrieves a trace by ID.
func (c *Client) GetTrace(ctx context.Context, traceID string) ([]string, error) {
	key := fmt.Sprintf("trace:%s", traceID)
	return c.RDB.LRange(ctx, key, 0, -1).Result()
}

// GetRecentTraces retrieves recent trace IDs.
func (c *Client) GetRecentTraces(ctx context.Context, limit int64) ([]string, error) {
	// We want the most recent traces, so ZREVRANGE
	return c.RDB.ZRevRange(ctx, "recent_traces", 0, limit-1).Result()
}
