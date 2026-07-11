// Package config loads process configuration from environment variables and files.
package config

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"

	"github.com/julianshen/botsidecar/internal/allowlist"
)

// Config is loaded once at process start.
type Config struct {
	WebhookSecret []byte
	Allowlist     *allowlist.Set
	HTTPAddr      string
	WebhookPath   string
	NATSHost      string
	NATSPort      int
	MetricsAddr   string
}

// Load reads configuration from the process environment.
// Required: WEBHOOK_SECRET or WEBHOOK_SECRET_FILE; ALLOWLIST or ALLOWLIST_FILE.
// NATS_HOST must be a loopback address (default 127.0.0.1).
func Load() (*Config, error) {
	return LoadFromEnv(os.Getenv)
}

// getenv is the env lookup function type used by tests.
type getenvFunc func(key string) string

// LoadFromEnv is like Load but uses the provided getenv (for tests).
func LoadFromEnv(getenv getenvFunc) (*Config, error) {
	secret, err := loadSecret(getenv)
	if err != nil {
		return nil, err
	}
	al, err := loadAllowlist(getenv)
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		WebhookSecret: secret,
		Allowlist:     al,
		HTTPAddr:      defaultString(getenv("HTTP_ADDR"), ":8080"),
		WebhookPath:   defaultString(getenv("WEBHOOK_PATH"), "/webhook"),
		NATSHost:      defaultString(getenv("NATS_HOST"), "127.0.0.1"),
		NATSPort:      4222,
		MetricsAddr:   strings.TrimSpace(getenv("METRICS_ADDR")),
	}

	if p := strings.TrimSpace(getenv("NATS_PORT")); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil || n <= 0 || n > 65535 {
			return nil, fmt.Errorf("invalid NATS_PORT %q", p)
		}
		cfg.NATSPort = n
	}

	if !isLoopbackHost(cfg.NATSHost) {
		return nil, fmt.Errorf("NATS_HOST %q is not a loopback address (refusing non-local bind)", cfg.NATSHost)
	}
	if cfg.WebhookPath == "" || cfg.WebhookPath[0] != '/' {
		return nil, fmt.Errorf("WEBHOOK_PATH must start with /")
	}
	return cfg, nil
}

func loadSecret(getenv getenvFunc) ([]byte, error) {
	if v := getenv("WEBHOOK_SECRET"); v != "" {
		return []byte(v), nil
	}
	if path := strings.TrimSpace(getenv("WEBHOOK_SECRET_FILE")); path != "" {
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("WEBHOOK_SECRET_FILE: %w", err)
		}
		// Trim a single trailing newline common in K8s secret mounts.
		return []byte(strings.TrimRight(string(b), "\r\n")), nil
	}
	return nil, fmt.Errorf("missing required config: set WEBHOOK_SECRET or WEBHOOK_SECRET_FILE")
}

func loadAllowlist(getenv getenvFunc) (*allowlist.Set, error) {
	if v := getenv("ALLOWLIST"); v != "" {
		return allowlist.ParseCSV(v)
	}
	if path := strings.TrimSpace(getenv("ALLOWLIST_FILE")); path != "" {
		return allowlist.ParseFile(path)
	}
	return nil, fmt.Errorf("missing required config: set ALLOWLIST or ALLOWLIST_FILE")
}

func defaultString(v, def string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return def
	}
	return v
}

// isLoopbackHost accepts 127.0.0.1, ::1, and localhost. Rejects 0.0.0.0 and non-loopback unicast.
func isLoopbackHost(host string) bool {
	host = strings.TrimSpace(host)
	if host == "" {
		return false
	}
	// Strip optional brackets for IPv6 literals.
	h := strings.Trim(host, "[]")
	if strings.EqualFold(h, "localhost") {
		return true
	}
	ip := net.ParseIP(h)
	if ip == nil {
		return false
	}
	return ip.IsLoopback()
}
