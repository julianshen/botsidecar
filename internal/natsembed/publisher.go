package natsembed

import (
	"fmt"

	"github.com/nats-io/nats.go"
)

// Publisher publishes messages to NATS. The webhook handler depends on this interface
// so tests can inject a fake.
type Publisher interface {
	Publish(subject string, data []byte) error
}

// ConnPublisher wraps a nats.Conn.
type ConnPublisher struct {
	nc *nats.Conn
}

// ConnectPublisher dials url and returns a Publisher.
func ConnectPublisher(url string) (*ConnPublisher, error) {
	nc, err := nats.Connect(url)
	if err != nil {
		return nil, fmt.Errorf("nats connect %s: %w", url, err)
	}
	return &ConnPublisher{nc: nc}, nil
}

// Publish implements Publisher.
func (p *ConnPublisher) Publish(subject string, data []byte) error {
	if p == nil || p.nc == nil {
		return fmt.Errorf("publisher not connected")
	}
	return p.nc.Publish(subject, data)
}

// Close drains and closes the connection.
func (p *ConnPublisher) Close() {
	if p == nil || p.nc == nil {
		return
	}
	_ = p.nc.Drain()
	p.nc.Close()
}

// Conn exposes the underlying connection (for subscribers in tests).
func (p *ConnPublisher) Conn() *nats.Conn { return p.nc }
