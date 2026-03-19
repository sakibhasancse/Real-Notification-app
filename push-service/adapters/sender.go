package adapters

import (
	"context"
	"fmt"

	"github.com/notification-system/shared/models"
)

// Sender defines the standard interface for a Push delivery plugin.
type Sender interface {
	// Send dispatches a push notification to a device token.
	Send(ctx context.Context, token string, title string, body string, data map[string]string) error
	
	// Type returns the provider type (e.g., "fcm", "apns")
	Type() string
}

// NewSender acts as a factory, instantiating the correct Sender adapter 
// based on the provided configuration's ProviderType.
func NewSender(cfg models.ProviderConfig, rawCredentials map[string]string) (Sender, error) {
	switch cfg.ProviderType {
	case "fcm":
		return NewFCMSender(cfg, rawCredentials)
	default:
		return nil, fmt.Errorf("unsupported push provider type: %s", cfg.ProviderType)
	}
}
