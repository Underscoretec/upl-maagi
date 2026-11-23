// Package outboxtest provides an in-memory outbox.Writer double for unit tests.
//
// It replaces the former sqlite-backed outbox.OutboxStore that service unit
// tests used purely to satisfy the event-write side. Tests inject a *Fake,
// exercise the service, then assert over the recorded events — no database, no
// sqlite driver.
package outboxtest

import (
	"context"
	"sync"

	"maagi/internal/shared/domain"
)

// Fake is an in-memory outbox.Writer. It records every event handed to
// SaveEventCtx so tests can assert on what the service published. It is safe for
// concurrent use.
type Fake struct {
	mu     sync.Mutex
	events []domain.DomainEvent
	// err, when set, is returned by SaveEventCtx to exercise failure paths.
	err error
}

// NewFake returns an empty in-memory outbox writer.
func NewFake() *Fake {
	return &Fake{}
}

// SaveEventCtx records the event (unless a failure has been injected).
func (f *Fake) SaveEventCtx(_ context.Context, event domain.DomainEvent) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	f.events = append(f.events, event)
	return nil
}

// FailWith makes every subsequent SaveEventCtx return err (and stop recording),
// to exercise the service's error-handling path.
func (f *Fake) FailWith(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.err = err
}

// Events returns a snapshot copy of the recorded events.
func (f *Fake) Events() []domain.DomainEvent {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]domain.DomainEvent, len(f.events))
	copy(out, f.events)
	return out
}

// Len returns the number of recorded events.
func (f *Fake) Len() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.events)
}

// EventTypes returns the GetEventType() of each recorded event, in order.
func (f *Fake) EventTypes() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]string, len(f.events))
	for i, e := range f.events {
		out[i] = e.GetEventType()
	}
	return out
}

// Reset discards all recorded events (and any injected failure).
func (f *Fake) Reset() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.events = nil
	f.err = nil
}
