package adapters

import (
	"context"
	"fmt"

	"github.com/notification-system/shared/models"
)

// Sender defines the standard interface for an email delivery plugin.
type Sender interface {
	// Send dispatches an email to a single recipient with a subject and HTML body.
	Send(ctx context.Context, to string, subject string, htmlBody string) error
	
	// Type returns the provider type (e.g., "smtp", "sendgrid", "ses")
	Type() string
}

// NewSender acts as a factory, instantiating the correct Sender adapter 
// based on the provided configuration's ProviderType.
func NewSender(cfg models.ProviderConfig, rawCredentials map[string]string) (Sender, error) {
	switch cfg.ProviderType {
	case "smtp":
		return NewSMTPSender(rawCredentials)
	case "sendgrid":
		return NewSendGridSender(cfg, rawCredentials)
	case "ses":
		return NewSESSender(cfg, rawCredentials)
	default:
		return nil, fmt.Errorf("unsupported email provider type: %s", cfg.ProviderType)
	}
}
