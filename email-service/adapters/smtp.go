package adapters

import (
	"context"
	"fmt"
	"net/smtp"
	"strings"
)

type smtpSender struct {
	host     string
	port     string
	username string
	password string
	from     string
}

func NewSMTPSender(creds map[string]string) (Sender, error) {
	s := &smtpSender{
		host:     creds["smtp_host"],
		port:     creds["smtp_port"],
		username: creds["smtp_username"],
		password: creds["smtp_password"],
		from:     creds["from_email"],
	}
	
	if s.host == "" || s.port == "" || s.from == "" {
		return nil, fmt.Errorf("missing required SMTP credentials (host, port, from_email)")
	}
	
	return s, nil
}

func (s *smtpSender) Type() string {
	return "smtp"
}

func (s *smtpSender) Send(ctx context.Context, to string, subject string, htmlBody string) error {
	addr := fmt.Sprintf("%s:%s", s.host, s.port)
	
	// Ensure basic headers
	msg := []byte(fmt.Sprintf("To: %s\r\n"+
		"From: %s\r\n"+
		"Subject: %s\r\n"+
		"Content-Type: text/html; charset=UTF-8\r\n\r\n"+
		"%s\r\n", to, s.from, subject, htmlBody))

	// Some local testing servers (e.g., MailHog) don't need auth
	var auth smtp.Auth
	if s.username != "" {
		auth = smtp.PlainAuth("", s.username, s.password, s.host)
	}

	// Use a channel for context cancellation
	errCh := make(chan error, 1)
	go func() {
		errCh <- smtp.SendMail(addr, auth, s.from, []string{to}, msg)
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-errCh:
		if err != nil {
			// If SendMail complains about unencrypted connection, try an insecure dial (for local dev)
			if strings.Contains(err.Error(), "unencrypted connection") {
				return s.sendInsecure(addr, to, subject, htmlBody)
			}
			return fmt.Errorf("smtp delivery failed: %w", err)
		}
		return nil
	}
}

// Fallback for local testing against servers without TLS (like MailHog)
func (s *smtpSender) sendInsecure(addr, to, subject, htmlBody string) error {
	c, err := smtp.Dial(addr)
	if err != nil {
		return err
	}
	defer c.Close()

	if err = c.Mail(s.from); err != nil {
		return err
	}
	if err = c.Rcpt(to); err != nil {
		return err
	}

	w, err := c.Data()
	if err != nil {
		return err
	}

	msg := []byte(fmt.Sprintf("To: %s\r\n"+
		"From: %s\r\n"+
		"Subject: %s\r\n"+
		"Content-Type: text/html; charset=UTF-8\r\n\r\n"+
		"%s\r\n", to, s.from, subject, htmlBody))

	_, err = w.Write(msg)
	if err != nil {
		return err
	}
	
	err = w.Close()
	if err != nil {
		return err
	}
	return c.Quit()
}
