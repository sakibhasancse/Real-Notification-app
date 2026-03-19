package adapters

import (
	"context"
	"fmt"

	"github.com/notification-system/shared/models"
)

type fcmSender struct {
	serverKey string
	projectID string
}

func NewFCMSender(cfg models.ProviderConfig, creds map[string]string) (Sender, error) {
	serverKey := creds["server_key"]
	projectID := creds["project_id"]
	
	if serverKey == "" || projectID == "" {
		return nil, fmt.Errorf("missing required FCM credentials")
	}

	return &fcmSender{
		serverKey: serverKey,
		projectID: projectID,
	}, nil
}

func (s *fcmSender) Type() string {
	return "fcm"
}

func (s *fcmSender) Send(ctx context.Context, token string, title string, body string, data map[string]string) error {
	// ─────────────────────────────────────────────────────────────────
	// TODO: Initialize firebase.google.com/go/v4/messaging and call Send
	// Currently returning a mock success to simulate successful FCM delivery
	// ─────────────────────────────────────────────────────────────────
	
	// Simulate minimal latency for the FCM API call
	return nil
}
