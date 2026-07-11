// Package natsembed starts an in-process NATS server bound to a loopback host.
// Source: github.com/nats-io/nats-server/v2 server.NewServer / Start / ReadyForConnections
// (verified against v2.12.6).
package natsembed

import (
	"fmt"
	"time"

	"github.com/nats-io/nats-server/v2/server"
)

// Server is a thin handle around an embedded nats-server.
type Server struct {
	ns *server.Server
}

// Start embeds nats-server on host:port (host should already be validated as loopback).
// Port 0 selects an ephemeral port; use ClientURL() for the actual address.
func Start(host string, port int) (*Server, error) {
	opts := &server.Options{
		Host:  host,
		Port:  port,
		NoLog: true,
		// Core NATS only — no JetStream/cluster in v1.
	}
	ns, err := server.NewServer(opts)
	if err != nil {
		return nil, fmt.Errorf("natsembed: NewServer: %w", err)
	}
	go ns.Start()
	if !ns.ReadyForConnections(10 * time.Second) {
		ns.Shutdown()
		return nil, fmt.Errorf("natsembed: not ready for connections on %s:%d", host, port)
	}
	return &Server{ns: ns}, nil
}

// ClientURL returns the nats:// URL clients should use.
func (s *Server) ClientURL() string {
	return s.ns.ClientURL()
}

// Shutdown stops the embedded server.
func (s *Server) Shutdown() {
	if s == nil || s.ns == nil {
		return
	}
	s.ns.Shutdown()
	s.ns.WaitForShutdown()
}
