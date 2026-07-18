// Package communicationswitch is a provider-agnostic communications layer.
// v1 supports email via Resend; more providers/channels plug in behind the same
// Sender interface — swapping them is a config change, not a code change.
//
// The library holds NO credentials. The consumer builds a Config from its own
// env and passes it in, exactly like dbswitch/storageswitch/search-switch.
package communicationswitch

import (
	"context"
	"errors"
	"fmt"
)

// Provider names.
const (
	ProviderResend = "resend"
)

// Message is a provider-agnostic email. Each provider translates it to its own
// API shape. `From` may be empty when a DefaultFrom is configured.
type Message struct {
	From    string   // "Name <you@domain>" or "you@domain"; falls back to Config.DefaultFrom
	To      []string // required
	Subject string
	HTML    string // provide HTML and/or Text (at least one)
	Text    string
	ReplyTo string
	CC      []string
	BCC     []string
}

// Sender is the contract every provider implements. Consumers depend on this,
// never on a concrete provider.
type Sender interface {
	SendEmail(ctx context.Context, msg Message) error
}

// Config is the whole integration surface. Build it from env and pass to
// client.New. Only the selected provider's credentials are needed.
type Config struct {
	Provider    string // e.g. ProviderResend
	DefaultFrom string // used when a Message has no From
	Resend      ResendConfig
}

// ResendConfig carries the Resend API key — supplied by the consumer, never
// hardcoded here.
type ResendConfig struct {
	APIKey string
}

// ErrUnknownProvider is returned by the factory for an unrecognised provider.
var ErrUnknownProvider = errors.New("communicationswitch: unknown provider")

// SendError reports a provider API failure (non-2xx response).
type SendError struct {
	Provider string
	Status   int
	Body     string
}

func (e *SendError) Error() string {
	return fmt.Sprintf("communicationswitch/%s: send failed (status %d): %s", e.Provider, e.Status, e.Body)
}

// ValidateMessage checks the minimum fields any provider needs.
func ValidateMessage(msg Message, defaultFrom string) error {
	if msg.From == "" && defaultFrom == "" {
		return errors.New("communicationswitch: message has no From and no DefaultFrom configured")
	}
	if len(msg.To) == 0 {
		return errors.New("communicationswitch: message has no recipients")
	}
	if msg.HTML == "" && msg.Text == "" {
		return errors.New("communicationswitch: message has neither HTML nor Text body")
	}
	return nil
}
