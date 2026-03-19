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

type twilioSender struct {
	accountSID string
	authToken  string
	fromNumber string
	client     *http.Client
}

func NewTwilioSender(cfg models.ProviderConfig, creds map[string]string) (Sender, error) {
	sid := creds["account_sid"]
	token := creds["auth_token"]
	from := creds["from_number"]
	
	if sid == "" || token == "" || from == "" {
		return nil, fmt.Errorf("missing required Twilio credentials")
	}

	return &twilioSender{
		accountSID: sid,
		authToken:  token,
		fromNumber: from,
		client:     &http.Client{Timeout: 10 * time.Second},
	}, nil
}

func (s *twilioSender) Type() string {
	return "twilio"
}

func (s *twilioSender) Send(ctx context.Context, to string, message string) error {
	apiURL := fmt.Sprintf("https://api.twilio.com/2010-04-01/Accounts/%s/Messages.json", s.accountSID)

	data := url.Values{}
	data.Set("To", to)
	data.Set("From", s.fromNumber)
	data.Set("Body", message)

	req, err := http.NewRequestWithContext(ctx, "POST", apiURL, strings.NewReader(data.Encode()))
	if err != nil {
		return err
	}

	req.SetBasicAuth(s.accountSID, s.authToken)
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("twilio delivery failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("twilio returned non-200 status code: %d", resp.StatusCode)
	}

	return nil
}
