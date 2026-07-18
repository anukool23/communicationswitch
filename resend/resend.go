// Package resend implements communicationswitch.Sender over the Resend HTTP API
// (https://resend.com). Dependency-free — just net/http + encoding/json.
package resend

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	cs "github.com/anukool23/communicationswitch"
)

const defaultEndpoint = "https://api.resend.com/emails"

// Sender sends email through Resend. Construct via New; the API key is supplied
// by the caller and never stored anywhere else.
type Sender struct {
	apiKey      string
	defaultFrom string
	endpoint    string
	http        *http.Client
}

// Option customises a Sender (mainly for tests / custom transports).
type Option func(*Sender)

// WithEndpoint overrides the Resend API URL (used in tests).
func WithEndpoint(url string) Option { return func(s *Sender) { s.endpoint = url } }

// WithHTTPClient injects a custom HTTP client (timeouts, transport).
func WithHTTPClient(c *http.Client) Option { return func(s *Sender) { s.http = c } }

func New(apiKey, defaultFrom string, opts ...Option) *Sender {
	s := &Sender{
		apiKey:      apiKey,
		defaultFrom: defaultFrom,
		endpoint:    defaultEndpoint,
		http:        http.DefaultClient,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// resendPayload is Resend's request body shape.
type resendPayload struct {
	From    string   `json:"from"`
	To      []string `json:"to"`
	Subject string   `json:"subject"`
	HTML    string   `json:"html,omitempty"`
	Text    string   `json:"text,omitempty"`
	ReplyTo string   `json:"reply_to,omitempty"`
	CC      []string `json:"cc,omitempty"`
	BCC     []string `json:"bcc,omitempty"`
}

func (s *Sender) SendEmail(ctx context.Context, msg cs.Message) error {
	if err := cs.ValidateMessage(msg, s.defaultFrom); err != nil {
		return err
	}

	from := msg.From
	if from == "" {
		from = s.defaultFrom
	}

	body, err := json.Marshal(resendPayload{
		From:    from,
		To:      msg.To,
		Subject: msg.Subject,
		HTML:    msg.HTML,
		Text:    msg.Text,
		ReplyTo: msg.ReplyTo,
		CC:      msg.CC,
		BCC:     msg.BCC,
	})
	if err != nil {
		return fmt.Errorf("communicationswitch/resend: marshal: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("communicationswitch/resend: build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	req.Header.Set("Content-Type", "application/json")

	res, err := s.http.Do(req)
	if err != nil {
		return fmt.Errorf("communicationswitch/resend: request failed: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
		return &cs.SendError{Provider: "resend", Status: res.StatusCode, Body: string(b)}
	}
	return nil
}
