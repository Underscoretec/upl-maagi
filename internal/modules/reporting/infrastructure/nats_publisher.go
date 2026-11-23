package infrastructure

import (
	"context"
	"fmt"

	"github.com/nats-io/nats.go"
)

// NATSRawPublisher wraps a *nats.Conn and satisfies the NATSPublisher interface
// required by AgencyRollupService. It publishes raw byte payloads on a NATS
// subject without the domain-event envelope used by the general event bus.
type NATSRawPublisher struct {
	conn *nats.Conn
}

// NewNATSRawPublisher wraps conn in a NATSRawPublisher. conn may be nil; in that
// case all Publish calls are no-ops, which lets the service run without NATS
// (useful in unit tests and development).
func NewNATSRawPublisher(conn *nats.Conn) *NATSRawPublisher {
	return &NATSRawPublisher{conn: conn}
}

// PublishRaw publishes payload to subject on the NATS connection.
// If the underlying connection is nil or has been closed, the error is wrapped
// and returned to the caller.
func (p *NATSRawPublisher) PublishRaw(_ context.Context, subject string, payload []byte) error {
	if p.conn == nil {
		// No-op — NATS not configured.
		return nil
	}
	if err := p.conn.Publish(subject, payload); err != nil {
		return fmt.Errorf("nats publish on subject %q: %w", subject, err)
	}
	return nil
}
