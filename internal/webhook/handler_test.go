package webhook

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/julianshen/botsidecar/internal/allowlist"
)

type fakePub struct {
	mu       sync.Mutex
	subjects []string
	payloads [][]byte
	err      error
}

func (f *fakePub) Publish(subject string, data []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	f.subjects = append(f.subjects, subject)
	cp := make([]byte, len(data))
	copy(cp, data)
	f.payloads = append(f.payloads, cp)
	return nil
}

func (f *fakePub) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.subjects)
}

func sign(secret, body []byte) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func newHandler(secret string, repos string, pub *fakePub) *Handler {
	al, err := allowlist.ParseCSV(repos)
	if err != nil {
		panic(err)
	}
	return &Handler{Secret: []byte(secret), Allowlist: al, Pub: pub}
}

func post(h http.Handler, body []byte, hdr map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewReader(body))
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

func TestHandler_BadSignature_AC61(t *testing.T) {
	// AC-6.1
	pub := &fakePub{}
	h := newHandler("secret", "acme/widgets", pub)
	body := []byte(`{"repository":{"full_name":"acme/widgets"}}`)
	rr := post(h, body, map[string]string{
		"X-Hub-Signature-256": "sha256=deadbeef",
		"X-GitHub-Event":      "push",
		"X-GitHub-Delivery":   "d1",
	})
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("AC-6.1: status=%d", rr.Code)
	}
	if pub.count() != 0 {
		t.Fatalf("AC-6.1: expected 0 publishes, got %d", pub.count())
	}
}

func TestHandler_NotAllowlisted_AC62(t *testing.T) {
	// AC-6.2
	pub := &fakePub{}
	secret := "secret"
	h := newHandler(secret, "acme/widgets", pub)
	body := []byte(`{"repository":{"full_name":"evil/other"}}`)
	rr := post(h, body, map[string]string{
		"X-Hub-Signature-256": sign([]byte(secret), body),
		"X-GitHub-Event":      "push",
		"X-GitHub-Delivery":   "d2",
	})
	if rr.Code != http.StatusAccepted {
		t.Fatalf("AC-6.2: status=%d body=%s", rr.Code, rr.Body.String())
	}
	if pub.count() != 0 {
		t.Fatalf("AC-6.2: expected 0 publishes, got %d", pub.count())
	}
}

func TestHandler_AllowlistedPublish_AC63(t *testing.T) {
	// AC-6.3
	pub := &fakePub{}
	secret := "secret"
	h := newHandler(secret, "acme/widgets", pub)
	body := []byte(`{"repository":{"full_name":"acme/widgets"},"action":"opened"}`)
	rr := post(h, body, map[string]string{
		"X-Hub-Signature-256": sign([]byte(secret), body),
		"X-GitHub-Event":      "pull_request",
		"X-GitHub-Delivery":   "d3",
		"X-GitHub-Hook-ID":    "99",
	})
	if rr.Code != http.StatusAccepted {
		t.Fatalf("AC-6.3: status=%d", rr.Code)
	}
	if pub.count() != 1 {
		t.Fatalf("AC-6.3: expected 1 publish, got %d", pub.count())
	}
	if pub.subjects[0] != "github.webhook.pull_request" {
		t.Fatalf("AC-6.3: subject=%s", pub.subjects[0])
	}
	var env map[string]any
	if err := json.Unmarshal(pub.payloads[0], &env); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"event", "delivery", "repository", "payload"} {
		if _, ok := env[k]; !ok {
			t.Fatalf("AC-6.3: missing envelope field %s", k)
		}
	}
	if env["event"] != "pull_request" || env["delivery"] != "d3" || env["repository"] != "acme/widgets" {
		t.Fatalf("AC-6.3: envelope=%v", env)
	}
}

func TestHandler_PublishError_AC64(t *testing.T) {
	// AC-6.4
	pub := &fakePub{err: errors.New("nats down")}
	secret := "secret"
	h := newHandler(secret, "acme/widgets", pub)
	body := []byte(`{"repository":{"full_name":"acme/widgets"}}`)
	rr := post(h, body, map[string]string{
		"X-Hub-Signature-256": sign([]byte(secret), body),
		"X-GitHub-Event":      "push",
		"X-GitHub-Delivery":   "d4",
	})
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("AC-6.4: status=%d", rr.Code)
	}
}

func TestHandler_MissingRepo_AC65(t *testing.T) {
	// AC-6.5
	pub := &fakePub{}
	secret := "secret"
	h := newHandler(secret, "acme/widgets", pub)
	body := []byte(`{"zen":"non-repo ping-like"}`)
	rr := post(h, body, map[string]string{
		"X-Hub-Signature-256": sign([]byte(secret), body),
		"X-GitHub-Event":      "ping",
		"X-GitHub-Delivery":   "d5",
	})
	if rr.Code != http.StatusAccepted {
		t.Fatalf("AC-6.5: status=%d", rr.Code)
	}
	if pub.count() != 0 {
		t.Fatalf("AC-6.5: expected 0 publishes, got %d", pub.count())
	}
}

func TestHandler_ArbitraryEvent_AC66(t *testing.T) {
	// AC-6.6
	pub := &fakePub{}
	secret := "secret"
	h := newHandler(secret, "acme/widgets", pub)
	body := []byte(`{"repository":{"full_name":"acme/widgets"}}`)
	rr := post(h, body, map[string]string{
		"X-Hub-Signature-256": sign([]byte(secret), body),
		"X-GitHub-Event":      "issues",
		"X-GitHub-Delivery":   "d6",
	})
	if rr.Code != http.StatusAccepted {
		t.Fatalf("AC-6.6: status=%d", rr.Code)
	}
	if pub.count() != 1 || pub.subjects[0] != "github.webhook.issues" {
		t.Fatalf("AC-6.6: subjects=%v", pub.subjects)
	}
	// second event type
	rr = post(h, body, map[string]string{
		"X-Hub-Signature-256": sign([]byte(secret), body),
		"X-GitHub-Event":      "ping",
		"X-GitHub-Delivery":   "d7",
	})
	if rr.Code != http.StatusAccepted || pub.subjects[1] != "github.webhook.ping" {
		t.Fatalf("AC-6.6: ping path failed status=%d subjects=%v", rr.Code, pub.subjects)
	}
	_ = io.Discard
}

func TestHandler_MethodNotAllowed(t *testing.T) {
	pub := &fakePub{}
	h := newHandler("secret", "acme/widgets", pub)
	req := httptest.NewRequest(http.MethodGet, "/webhook", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status=%d", rr.Code)
	}
}

func TestHandler_BodyTooLarge_AC_Review(t *testing.T) {
	// Review gap: MaxBodyBytes enforcement
	pub := &fakePub{}
	secret := "secret"
	h := newHandler(secret, "acme/widgets", pub)
	// Construct body larger than MaxBodyBytes without allocating full 10MiB+ in test memory twice:
	// use a custom reader via httptest with MaxBodyBytes+1 zeros.
	body := make([]byte, MaxBodyBytes+1)
	req := httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewReader(body))
	req.Header.Set("X-Hub-Signature-256", sign([]byte(secret), body))
	req.Header.Set("X-GitHub-Event", "push")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413, got %d", rr.Code)
	}
	if pub.count() != 0 {
		t.Fatalf("expected 0 publishes, got %d", pub.count())
	}
}

func TestHandler_MissingEventHeader_AC_Review(t *testing.T) {
	pub := &fakePub{}
	secret := "secret"
	h := newHandler(secret, "acme/widgets", pub)
	body := []byte(`{"repository":{"full_name":"acme/widgets"}}`)
	rr := post(h, body, map[string]string{
		"X-Hub-Signature-256": sign([]byte(secret), body),
		"X-GitHub-Delivery":   "d-missing-event",
	})
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
	if pub.count() != 0 {
		t.Fatalf("expected 0 publishes")
	}
}
