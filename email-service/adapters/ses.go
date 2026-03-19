package adapters

import (
	"context"
	"fmt"

	"github.com/notification-system/shared/models"
)

// sesSender is a stub implementation for AWS SES. 
// A full implementation would use github.com/aws/aws-sdk-go-v2/service/ses 
// but is omitted here to keep the go.mod minimal and focus on architecture.
type sesSender struct {
	accessKey string
	secretKey string
	region    string
	fromEmail string
}

func NewSESSender(cfg models.ProviderConfig, creds map[string]string) (Sender, error) {
	return &sesSender{
		accessKey: creds["aws_access_key_id"],
		secretKey: creds["aws_secret_access_key"],
		region:    creds["aws_region"],
		fromEmail: creds["from_email"],
	}, nil
}

func (s *sesSender) Type() string {
	return "ses"
}

func (s *sesSender) Send(ctx context.Context, to string, subject string, htmlBody string) error {
	// ─────────────────────────────────────────────────────────────────
	// TODO: Initialize AWS config and call ses.SendEmail(ctx, input)
	// Currently returning a mock success to simulate successful SES delivery
	// ─────────────────────────────────────────────────────────────────
	if s.accessKey == "" || s.region == "" {
		return fmt.Errorf("aws credentials misconfigured")
	}
	
	// Simulate minimal latency for the AWS API call
	return nil
}
