// Package client is communicationswitch's factory: it builds the configured
// provider and returns it as a communicationswitch.Sender.
//
// It lives in a sub-package (not the root) because providers import the root
// for its types — a factory in the root would be an import cycle. Same reason
// storageswitch keeps its factory in router/.
package client

import (
	"fmt"

	cs "github.com/anukool23/communicationswitch"
	"github.com/anukool23/communicationswitch/resend"
)

// New builds a Sender from config, switching on cfg.Provider. Only the selected
// provider's credentials are required.
func New(cfg cs.Config) (cs.Sender, error) {
	switch cfg.Provider {
	case cs.ProviderResend:
		if cfg.Resend.APIKey == "" {
			return nil, fmt.Errorf("communicationswitch: resend provider selected but Resend.APIKey is empty")
		}
		return resend.New(cfg.Resend.APIKey, cfg.DefaultFrom), nil
	default:
		return nil, fmt.Errorf("%w: %q", cs.ErrUnknownProvider, cfg.Provider)
	}
}
