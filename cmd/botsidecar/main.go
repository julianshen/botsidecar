// Command botsidecar is a Kubernetes pod sidecar that receives GitHub webhooks,
// verifies signatures, allowlists repositories, and publishes to embedded localhost NATS.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/julianshen/botsidecar/internal/config"
	"github.com/julianshen/botsidecar/internal/natsembed"
	"github.com/julianshen/botsidecar/internal/webhook"
)

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags|log.LUTC)

	cfg, err := config.Load()
	if err != nil {
		logger.Fatalf("config: %v", err)
	}

	ns, err := natsembed.Start(cfg.NATSHost, cfg.NATSPort)
	if err != nil {
		logger.Fatalf("natsembed: %v", err)
	}
	defer ns.Shutdown()
	logger.Printf("event=nats_ready url=%s", ns.ClientURL())

	pub, err := natsembed.ConnectPublisher(ns.ClientURL())
	if err != nil {
		logger.Fatalf("publisher: %v", err)
	}
	defer pub.Close()

	mux := http.NewServeMux()
	mux.Handle(cfg.WebhookPath, &webhook.Handler{
		Secret:    cfg.WebhookSecret,
		Allowlist: cfg.Allowlist,
		Pub:       pub,
		Log:       logger,
	})
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	httpServer := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}

	var metricsServer *http.Server
	if cfg.MetricsAddr != "" {
		mm := http.NewServeMux()
		mm.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/plain; version=0.0.4")
			_, _ = w.Write([]byte(renderMetrics()))
		})
		metricsServer = &http.Server{Addr: cfg.MetricsAddr, Handler: mm, ReadHeaderTimeout: 5 * time.Second}
		go func() {
			logger.Printf("event=metrics_listen addr=%s", cfg.MetricsAddr)
			if err := metricsServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				logger.Printf("event=metrics_error err=%v", err)
			}
		}()
	}

	httpErr := make(chan error, 1)
	go func() {
		logger.Printf("event=http_listen addr=%s path=%s", cfg.HTTPAddr, cfg.WebhookPath)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			httpErr <- err
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		logger.Printf("event=shutdown signal=%v", sig)
	case err := <-httpErr:
		logger.Printf("event=http_error err=%v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(ctx)
	if metricsServer != nil {
		_ = metricsServer.Shutdown(ctx)
	}
}
