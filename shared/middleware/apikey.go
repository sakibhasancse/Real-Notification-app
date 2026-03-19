package middleware

import (
	"context"
	"crypto/sha256"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TenantContext holds the resolved tenant information for a request.
type TenantContext struct {
	AccountID     string
	ApplicationID string
	APIKeyID      string
}

// APIKeyAuth middleware validates the X-API-Key header and injects tenant context.
func APIKeyAuth(pool *pgxpool.Pool) fiber.Handler {
	return func(c *fiber.Ctx) error {
		rawKey := c.Get("X-API-Key")
		if rawKey == "" {
			// Also check Authorization: Bearer header
			auth := c.Get("Authorization")
			if strings.HasPrefix(auth, "Bearer ") {
				rawKey = strings.TrimPrefix(auth, "Bearer ")
			}
		}

		if rawKey == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "API key required. Provide X-API-Key header.",
				"code":  fiber.StatusUnauthorized,
			})
		}

		// Hash the raw key
		hash := fmt.Sprintf("%x", sha256.Sum256([]byte(rawKey)))

		// Lookup key in database
		var keyID, accountID, applicationID string
		var revoked bool
		var expiresAt *time.Time

		err := pool.QueryRow(context.Background(),
			`SELECT id, account_id, application_id, revoked, expires_at
			 FROM api_keys WHERE key_hash = $1`,
			hash,
		).Scan(&keyID, &accountID, &applicationID, &revoked, &expiresAt)

		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Invalid API key.",
				"code":  fiber.StatusUnauthorized,
			})
		}

		if revoked {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "API key has been revoked.",
				"code":  fiber.StatusUnauthorized,
			})
		}

		if expiresAt != nil && time.Now().After(*expiresAt) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "API key has expired.",
				"code":  fiber.StatusUnauthorized,
			})
		}

		// Update last_used_at asynchronously
		go pool.Exec(context.Background(),
			`UPDATE api_keys SET last_used_at = NOW() WHERE id = $1`, keyID,
		)

		// Inject tenant context into Fiber locals
		c.Locals("account_id", accountID)
		c.Locals("application_id", applicationID)
		c.Locals("api_key_id", keyID)

		return c.Next()
	}
}

// GetTenantContext extracts the tenant context from Fiber locals.
func GetTenantContext(c *fiber.Ctx) TenantContext {
	return TenantContext{
		AccountID:     fmt.Sprintf("%v", c.Locals("account_id")),
		ApplicationID: fmt.Sprintf("%v", c.Locals("application_id")),
		APIKeyID:      fmt.Sprintf("%v", c.Locals("api_key_id")),
	}
}
