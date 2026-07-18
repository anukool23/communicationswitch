# communicationswitch

Provider-agnostic communications for Go. v1 sends **email via [Resend](https://resend.com)**; more providers/channels plug in behind the same `Sender` interface — switching is a config change, not a code change.

**No credentials live in the library.** The consumer builds a `Config` from its own env and passes it in — same pattern as `dbswitch`, `storageswitch`, and `search-switch`.

```bash
go get github.com/anukool23/communicationswitch
```

## Usage

```go
import (
	cs "github.com/anukool23/communicationswitch"
	"github.com/anukool23/communicationswitch/client"
)

sender, err := client.New(cs.Config{
	Provider:    cs.ProviderResend,
	DefaultFrom: "Lumea <no-reply@lumea.ink>",
	Resend:      cs.ResendConfig{APIKey: os.Getenv("RESEND_API_KEY")}, // consumer-supplied
})
if err != nil { /* ... */ }

err = sender.SendEmail(ctx, cs.Message{
	To:      []string{"user@example.com"},
	Subject: "Your code",
	HTML:    "<p>123456</p>",
})
```

`Message.From` is optional when `DefaultFrom` is set. Provide `HTML` and/or `Text` (at least one).

## Design

- **Root package** (`communicationswitch`) — the `Sender` interface, `Message`, `Config`, errors. Depend on this, never on a provider.
- **`resend/`** — the Resend provider (dependency-free: `net/http` + `encoding/json`).
- **`client/`** — the factory: `client.New(cfg)` builds the selected provider. It's a sub-package to avoid an import cycle (providers import the root).

Adding a provider = a new sub-package implementing `Sender` + one `case` in `client.New`. Consumers don't change.

## Errors

- `client.New` → wraps `ErrUnknownProvider` for an unrecognised provider, or errors if the selected provider's key is missing.
- A non-2xx provider response → `*SendError{Provider, Status, Body}` (branch on it with `errors.As`).
- Missing `From`/`To`/body → a validation error before any network call.

## License

MIT
