package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/notification-system/shared/models"
)

// CacheFallbackChain stores the fallback chain for a given account and channel in Redis.
// It expires after 5 minutes to ensure dynamic updates reflect reasonably quickly without hitting the DB.
func (c *Client) CacheFallbackChain(ctx context.Context, accountID, channel string, chain []models.ProviderConfig) error {
	key := fmt.Sprintf("fallback:%s:%s", accountID, channel)
	
	data, err := json.Marshal(chain)
	if err != nil {
		return fmt.Errorf("failed to marshal fallback chain: %w", err)
	}

	return c.RDB.Set(ctx, key, data, 5*time.Minute).Err()
}

// GetCachedFallbackChain retrieves the cached fallback chain for a given account and channel.
// Returns a slice of ProviderConfig or an error if not found.
func (c *Client) GetCachedFallbackChain(ctx context.Context, accountID, channel string) ([]models.ProviderConfig, error) {
	key := fmt.Sprintf("fallback:%s:%s", accountID, channel)
	
	val, err := c.RDB.Get(ctx, key).Result()
	if err != nil {
		return nil, err // redis.Nil indicates cache miss
	}

	var chain []models.ProviderConfig
	if err := json.Unmarshal([]byte(val), &chain); err != nil {
		return nil, fmt.Errorf("failed to unmarshal fallback chain: %w", err)
	}

	return chain, nil
}

// InvalidateFallbackChain immediately clears the cached chain, useful for admin API updates.
func (c *Client) InvalidateFallbackChain(ctx context.Context, accountID, channel string) error {
	key := fmt.Sprintf("fallback:%s:%s", accountID, channel)
	return c.RDB.Del(ctx, key).Err()
}
