package adapters

import (
	"context"
	"fmt"

	"github.com/notification-system/shared/models"
)

// Sender defines the standard interface for an SMS delivery plugin.
type Sender interface {
	// Send dispatches an SMS message to a single phone number.
	Send(ctx context.Context, to string, message string) error
	
	// Type returns the provider type (e.g., "twilio", "messagebird")
	Type() string
}

// NewSender acts as a factory, instantiating the correct Sender adapter 
// based on the provided configuration's ProviderType.
func NewSender(cfg models.ProviderConfig, rawCredentials map[string]string) (Sender, error) {
	switch cfg.ProviderType {
	case "twilio":
		return NewTwilioSender(cfg, rawCredentials)
	case "messagebird":
		return NewMessageBirdSender(cfg, rawCredentials)
	default:
		return nil, fmt.Errorf("unsupported sms provider type: %s", cfg.ProviderType)
	}
}
