package webhook_test

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/julianshen/botsidecar/internal/allowlist"
	"github.com/julianshen/botsidecar/internal/metrics"
	"github.com/julianshen/botsidecar/internal/natsembed"
	"github.com/julianshen/botsidecar/internal/webhook"
	"github.com/nats-io/nats.go"
)

func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

func sign(secret, body []byte) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func TestIntegration_StackPublishAndReject_AC71_AC72_AC73(t *testing.T) {
	// AC-7.1 AC-7.2 AC-7.3 — embedded NATS + HTTP handler stack
	ns, err := natsembed.Start("127.0.0.1", 0)
	if err != nil {
		t.Fatalf("AC-7.1: nats start: %v", err)
	}
	defer ns.Shutdown()

	pub, err := natsembed.ConnectPublisher(ns.ClientURL())
	if err != nil {
		t.Fatalf("AC-7.1: publisher: %v", err)
	}
	defer pub.Close()

	subNC, err := nats.Connect(ns.ClientURL())
	if err != nil {
		t.Fatal(err)
	}
	defer subNC.Close()
	ch := make(chan *nats.Msg, 1)
	if _, err = subNC.Subscribe("github.webhook.>", func(m *nats.Msg) { ch <- m }); err != nil {
		t.Fatal(err)
	}
	if err := subNC.Flush(); err != nil {
		t.Fatal(err)
	}

	secret := []byte("integration-secret")
	al, err := allowlist.ParseCSV("acme/widgets")
	if err != nil {
		t.Fatal(err)
	}
	h := &webhook.Handler{Secret: secret, Allowlist: al, Pub: pub}

	httpPort := freePort(t)
	addr := fmt.Sprintf("127.0.0.1:%d", httpPort)
	mux := http.NewServeMux()
	mux.Handle("/webhook", h)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 2 * time.Second}
	go func() { _ = srv.ListenAndServe() }()
	defer srv.Close()
	base := "http://" + addr
	waitHTTP(t, base+"/healthz")

	// AC-7.1
	resp, err := http.Get(base + "/healthz")
	if err != nil {
		t.Fatalf("AC-7.1: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("AC-7.1: status=%d", resp.StatusCode)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	resp.Body.Close()

	// AC-7.2
	body := []byte(`{"repository":{"full_name":"acme/widgets"}}`)
	req, _ := http.NewRequest(http.MethodPost, base+"/webhook", bytes.NewReader(body))
	req.Header.Set("X-Hub-Signature-256", sign(secret, body))
	req.Header.Set("X-GitHub-Event", "push")
	req.Header.Set("X-GitHub-Delivery", "int-1")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("AC-7.2: status=%d", resp.StatusCode)
	}
	resp.Body.Close()
	select {
	case msg := <-ch:
		var env map[string]any
		if err := json.Unmarshal(msg.Data, &env); err != nil {
			t.Fatal(err)
		}
		if msg.Subject != "github.webhook.push" {
			t.Fatalf("AC-7.2: subject=%s", msg.Subject)
		}
		if env["repository"] != "acme/widgets" {
			t.Fatalf("AC-7.2: env=%v", env)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("AC-7.2: timeout waiting for NATS message")
	}

	// AC-7.3
	before := metrics.RejectedBadSignature.Load()
	req, _ = http.NewRequest(http.MethodPost, base+"/webhook", bytes.NewReader(body))
	req.Header.Set("X-Hub-Signature-256", "sha256=00")
	req.Header.Set("X-GitHub-Event", "push")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("AC-7.3: status=%d", resp.StatusCode)
	}
	resp.Body.Close()
	if metrics.RejectedBadSignature.Load() <= before {
		t.Fatal("AC-7.3: rejected counter did not increment")
	}
}

func waitHTTP(t *testing.T, url string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := http.Get(url)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == 200 {
				return
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("timeout waiting for %s", url)
}
