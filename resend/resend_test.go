package resend

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	cs "github.com/anukool23/communicationswitch"
)

func TestSendEmail_buildsResendRequest(t *testing.T) {
	var gotAuth, gotContentType string
	var gotBody resendPayload

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotContentType = r.Header.Get("Content-Type")
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &gotBody)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"email_123"}`))
	}))
	defer srv.Close()

	s := New("re_test_key", "Lumea <no-reply@lumea.ink>", WithEndpoint(srv.URL))
	err := s.SendEmail(context.Background(), cs.Message{
		To:      []string{"user@example.com"},
		Subject: "Reset your password",
		HTML:    "<p>code</p>",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotAuth != "Bearer re_test_key" {
		t.Errorf("auth header = %q", gotAuth)
	}
	if gotContentType != "application/json" {
		t.Errorf("content-type = %q", gotContentType)
	}
	if gotBody.From != "Lumea <no-reply@lumea.ink>" {
		t.Errorf("From should fall back to defaultFrom, got %q", gotBody.From)
	}
	if len(gotBody.To) != 1 || gotBody.To[0] != "user@example.com" {
		t.Errorf("To = %v", gotBody.To)
	}
	if gotBody.Subject != "Reset your password" || gotBody.HTML != "<p>code</p>" {
		t.Errorf("unexpected body: %+v", gotBody)
	}
}

func TestSendEmail_apiErrorBecomesSendError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"message":"invalid api key"}`))
	}))
	defer srv.Close()

	s := New("bad", "no-reply@lumea.ink", WithEndpoint(srv.URL))
	err := s.SendEmail(context.Background(), cs.Message{
		To: []string{"u@example.com"}, Subject: "x", Text: "y",
	})

	var sendErr *cs.SendError
	if !errors.As(err, &sendErr) {
		t.Fatalf("expected *SendError, got %v", err)
	}
	if sendErr.Status != http.StatusUnauthorized {
		t.Errorf("status = %d", sendErr.Status)
	}
}

func TestSendEmail_validates(t *testing.T) {
	s := New("k", "") // no default from

	// No From and no default → error, no HTTP call.
	if err := s.SendEmail(context.Background(), cs.Message{To: []string{"a@b.c"}, Text: "x"}); err == nil {
		t.Error("expected validation error for missing From")
	}
	// No recipients.
	if err := s.SendEmail(context.Background(), cs.Message{From: "a@b.c", Text: "x"}); err == nil {
		t.Error("expected validation error for missing To")
	}
	// No body.
	if err := s.SendEmail(context.Background(), cs.Message{From: "a@b.c", To: []string{"x@y.z"}}); err == nil {
		t.Error("expected validation error for empty body")
	}
}
