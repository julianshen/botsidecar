package config

import (
	"os"
	"path/filepath"
	"testing"
)

func envMap(m map[string]string) getenvFunc {
	return func(k string) string { return m[k] }
}

func TestLoad_Defaults_AC41(t *testing.T) {
	// AC-4.1
	cfg, err := LoadFromEnv(envMap(map[string]string{
		"WEBHOOK_SECRET": "s",
		"ALLOWLIST":      "acme/widgets",
	}))
	if err != nil {
		t.Fatalf("AC-4.1: Load error: %v", err)
	}
	if string(cfg.WebhookSecret) != "s" {
		t.Fatalf("AC-4.1: secret=%q", cfg.WebhookSecret)
	}
	if !cfg.Allowlist.Contains("acme/widgets") {
		t.Fatal("AC-4.1: allowlist missing acme/widgets")
	}
	if cfg.NATSHost != "127.0.0.1" || cfg.NATSPort != 4222 {
		t.Fatalf("AC-4.1: nats=%s:%d", cfg.NATSHost, cfg.NATSPort)
	}
	if cfg.HTTPAddr != ":8080" || cfg.WebhookPath != "/webhook" {
		t.Fatalf("AC-4.1: http=%s path=%s", cfg.HTTPAddr, cfg.WebhookPath)
	}
}

func TestLoad_RejectsNonLoopback_AC42(t *testing.T) {
	// AC-4.2
	_, err := LoadFromEnv(envMap(map[string]string{
		"WEBHOOK_SECRET": "s",
		"ALLOWLIST":      "acme/widgets",
		"NATS_HOST":      "0.0.0.0",
	}))
	if err == nil {
		t.Fatal("AC-4.2: expected error for NATS_HOST=0.0.0.0")
	}
}

func TestLoad_MissingRequired_AC43(t *testing.T) {
	// AC-4.3
	_, err := LoadFromEnv(envMap(map[string]string{
		"ALLOWLIST": "acme/widgets",
	}))
	if err == nil {
		t.Fatal("AC-4.3: expected error when secret missing")
	}
	_, err = LoadFromEnv(envMap(map[string]string{
		"WEBHOOK_SECRET": "s",
	}))
	if err == nil {
		t.Fatal("AC-4.3: expected error when allowlist missing")
	}
}

func TestLoad_FromFiles_AC44(t *testing.T) {
	// AC-4.4
	dir := t.TempDir()
	sec := filepath.Join(dir, "secret")
	al := filepath.Join(dir, "allowlist")
	if err := os.WriteFile(sec, []byte("file-secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(al, []byte("acme/fromfile\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadFromEnv(envMap(map[string]string{
		"WEBHOOK_SECRET_FILE": sec,
		"ALLOWLIST_FILE":      al,
	}))
	if err != nil {
		t.Fatalf("AC-4.4: %v", err)
	}
	if string(cfg.WebhookSecret) != "file-secret" {
		t.Fatalf("AC-4.4: secret=%q", cfg.WebhookSecret)
	}
	if !cfg.Allowlist.Contains("acme/fromfile") {
		t.Fatal("AC-4.4: allowlist missing acme/fromfile")
	}
}

func TestIsLoopbackHost_IPv6_AC_Review(t *testing.T) {
	// AC review gap: IPv6 loopback
	cfg, err := LoadFromEnv(envMap(map[string]string{
		"WEBHOOK_SECRET": "s",
		"ALLOWLIST":      "acme/widgets",
		"NATS_HOST":      "::1",
	}))
	if err != nil {
		t.Fatalf("::1 should be accepted: %v", err)
	}
	if cfg.NATSHost != "::1" {
		t.Fatalf("host=%s", cfg.NATSHost)
	}
	_, err = LoadFromEnv(envMap(map[string]string{
		"WEBHOOK_SECRET": "s",
		"ALLOWLIST":      "acme/widgets",
		"NATS_HOST":      "localhost",
	}))
	if err != nil {
		t.Fatalf("localhost should be accepted: %v", err)
	}
}
