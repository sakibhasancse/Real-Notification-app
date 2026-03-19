package adapters

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/notification-system/shared/models"
)

type messageBirdSender struct {
	apiKey     string
	originator string
	client     *http.Client
}

func NewMessageBirdSender(cfg models.ProviderConfig, creds map[string]string) (Sender, error) {
	apiKey := creds["api_key"]
	originator := creds["originator"]
	
	if apiKey == "" || originator == "" {
		return nil, fmt.Errorf("missing required MessageBird credentials")
	}

	return &messageBirdSender{
		apiKey:     apiKey,
		originator: originator,
		client:     &http.Client{Timeout: 10 * time.Second},
	}, nil
}

func (s *messageBirdSender) Type() string {
	return "messagebird"
}

func (s *messageBirdSender) Send(ctx context.Context, to string, message string) error {
	apiURL := "https://rest.messagebird.com/messages"

	data := url.Values{}
	data.Set("recipients", to)
	data.Set("originator", s.originator)
	data.Set("body", message)

	req, err := http.NewRequestWithContext(ctx, "POST", apiURL, strings.NewReader(data.Encode()))
	if err != nil {
		return err
	}

	req.Header.Add("Authorization", "AccessKey "+s.apiKey)
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("messagebird delivery failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("messagebird returned non-200 status code: %d", resp.StatusCode)
	}

	return nil
}
