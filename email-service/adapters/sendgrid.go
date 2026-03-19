package adapters

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/notification-system/shared/models"
)

type sendGridSender struct {
	apiKey    string
	fromEmail string
	fromName  string
	client    *http.Client
}

func NewSendGridSender(cfg models.ProviderConfig, creds map[string]string) (Sender, error) {
	apiKey := creds["sendgrid_api_key"]
	fromEmail := creds["from_email"]
	
	if apiKey == "" || fromEmail == "" {
		return nil, fmt.Errorf("missing required SendGrid credentials")
	}

	return &sendGridSender{
		apiKey:    apiKey,
		fromEmail: fromEmail,
		fromName:  cfg.Name,
		client:    &http.Client{Timeout: 10 * time.Second},
	}, nil
}

func (s *sendGridSender) Type() string {
	return "sendgrid"
}

func (s *sendGridSender) Send(ctx context.Context, to string, subject string, htmlBody string) error {
	url := "https://api.sendgrid.com/v3/mail/send"
	
	// SendGrid v3 JSON payload structure
	payload := map[string]interface{}{
		"personalizations": []map[string]interface{}{
			{
				"to": []map[string]string{
					{"email": to},
				},
				"subject": subject,
			},
		},
		"from": map[string]string{
			"email": s.fromEmail,
			"name":  s.fromName,
		},
		"content": []map[string]string{
			{
				"type":  "text/html",
				"value": htmlBody,
			},
		},
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("sendgrid delivery failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("sendgrid returned non-200 status code: %d", resp.StatusCode)
	}

	return nil
}
