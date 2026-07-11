// Package webhook implements the GitHub webhook HTTP edge:
// verify signature → allowlist → publish envelope to NATS.
package webhook

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/julianshen/botsidecar/internal/allowlist"
	"github.com/julianshen/botsidecar/internal/envelope"
	"github.com/julianshen/botsidecar/internal/metrics"
	"github.com/julianshen/botsidecar/internal/natsembed"
	"github.com/julianshen/botsidecar/internal/signature"
)

// MaxBodyBytes is the maximum webhook body size accepted (10 MiB).
const MaxBodyBytes = 10 << 20

// Handler serves POST webhook deliveries.
type Handler struct {
	Secret    []byte
	Allowlist *allowlist.Set
	Pub       natsembed.Publisher
	Log       *log.Logger // optional; defaults to log.Default()
}

type repoPayload struct {
	Repository *struct {
		FullName string `json:"full_name"`
	} `json:"repository"`
}

func (h *Handler) logger() *log.Logger {
	if h.Log != nil {
		return h.Log
	}
	return log.Default()
}

// ServeHTTP implements http.Handler.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	defer func() {
		ms := metrics.ObserveHandler(time.Since(start))
		h.logger().Printf("event=handler_done handler_duration_ms=%d method=%s path=%s", ms, r.Method, r.URL.Path)
	}()

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Read at most MaxBodyBytes+1 so we can detect overflow without unbounded memory use.
	body, err := io.ReadAll(io.LimitReader(r.Body, MaxBodyBytes+1))
	if err != nil {
		http.Error(w, "read body", http.StatusBadRequest)
		return
	}
	if int64(len(body)) > MaxBodyBytes {
		http.Error(w, "body too large", http.StatusRequestEntityTooLarge)
		return
	}

	sigHeader := r.Header.Get("X-Hub-Signature-256")
	if err := signature.VerifyHubSignature256(h.Secret, body, sigHeader); err != nil {
		metrics.RejectedBadSignature.Add(1)
		h.logger().Printf("event=rejected_bad_signature err=%v", err)
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	event := r.Header.Get("X-GitHub-Event")
	delivery := r.Header.Get("X-GitHub-Delivery")
	hookID := r.Header.Get("X-GitHub-Hook-ID")

	var rp repoPayload
	// Payload may be invalid JSON after a valid signature only in adversarial cases;
	// treat parse failure as drop-safe 202 without publish (no repo), but log it.
	if err := json.Unmarshal(body, &rp); err != nil {
		h.logger().Printf("event=payload_unmarshal_error err=%v delivery=%q", err, delivery)
	}
	fullName := ""
	if rp.Repository != nil {
		fullName = rp.Repository.FullName
	}

	if !h.Allowlist.Contains(fullName) {
		metrics.DroppedNotAllowlisted.Add(1)
		h.logger().Printf("event=dropped_not_allowlisted repository=%q delivery=%q github_event=%q", fullName, delivery, event)
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte("dropped"))
		return
	}

	metrics.AcceptedAllowlisted.Add(1)

	subj, err := envelope.Subject(event)
	if err != nil {
		// Valid signature + allowlisted but missing event header — cannot form subject.
		// Return 400 rather than publishing to a bogus subject.
		h.logger().Printf("event=bad_event_header err=%v delivery=%q", err, delivery)
		http.Error(w, "missing or invalid X-GitHub-Event", http.StatusBadRequest)
		return
	}

	env := envelope.Envelope{
		Event:      event,
		Delivery:   delivery,
		HookID:     hookID,
		Repository: fullName,
		Payload:    json.RawMessage(body),
	}
	data, err := json.Marshal(env)
	if err != nil {
		http.Error(w, "marshal envelope", http.StatusInternalServerError)
		return
	}

	if err := h.Pub.Publish(subj, data); err != nil {
		metrics.PublishErrors.Add(1)
		h.logger().Printf("event=publish_error err=%v subject=%s delivery=%q", err, subj, delivery)
		http.Error(w, "publish failed", http.StatusInternalServerError)
		return
	}

	metrics.Published.Add(1)
	h.logger().Printf("event=published subject=%s repository=%q delivery=%q", subj, fullName, delivery)
	w.WriteHeader(http.StatusAccepted)
	_, _ = w.Write([]byte("accepted"))
}
