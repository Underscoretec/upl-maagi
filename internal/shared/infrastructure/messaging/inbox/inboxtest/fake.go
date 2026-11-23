// Package inboxtest provides an in-memory inbox.Store double for handler unit tests.
//
// It replaces the former sqlite/stub GORM handle that handler idempotency tests
// used to back the inbox. Tests inject a *Fake, exercise the handler, then assert
// over the recorded idempotency keys — no database.
package inboxtest

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// Fake is an in-memory inbox.Store. It enforces the same insert-first idempotency
// as the real store: a (messageID, handlerName) pair is processed at most once.
// Safe for concurrent use.
type Fake struct {
	mu      sync.Mutex
	records []*inbox.InboxEvent // in processing order
	keys    map[string]struct{} // messageID|handlerName claimed
}

// NewFake returns an empty in-memory inbox store.
func NewFake() *Fake {
	return &Fake{keys: make(map[string]struct{})}
}

func key(messageID, handlerName string) string { return messageID + "|" + handlerName }

func (f *Fake) claim(tenantID, messageID, handlerName, eventType string, payload json.RawMessage) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	k := key(messageID, handlerName)
	if _, ok := f.keys[k]; ok {
		return false
	}
	f.keys[k] = struct{}{}
	f.records = append(f.records, &inbox.InboxEvent{
		TenantID:    tenantID,
		MessageID:   messageID,
		HandlerName: handlerName,
		EventType:   eventType,
		Payload:     payload,
		ProcessedAt: time.Now().UTC(),
		CreatedAt:   time.Now().UTC(),
	})
	return true
}

func (f *Fake) release(messageID, handlerName string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	k := key(messageID, handlerName)
	delete(f.keys, k)
	kept := f.records[:0]
	for _, r := range f.records {
		if r.MessageID == messageID && r.HandlerName == handlerName {
			continue
		}
		kept = append(kept, r)
	}
	f.records = kept
}

func (f *Fake) IsProcessed(_ context.Context, messageID, handlerName string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	_, ok := f.keys[key(messageID, handlerName)]
	return ok, nil
}

func (f *Fake) MarkAsProcessed(_ context.Context, tenantID, messageID, handlerName, eventType string, payload json.RawMessage) error {
	if !f.claim(tenantID, messageID, handlerName, eventType, payload) {
		return fmt.Errorf("event already processed: messageID=%s, handler=%s", messageID, handlerName)
	}
	return nil
}

func (f *Fake) ProcessIdempotent(ctx context.Context, tenantID, messageID, handlerName, eventType string, payload json.RawMessage, handler func(ctx context.Context) error) error {
	if !f.claim(tenantID, messageID, handlerName, eventType, payload) {
		return nil // already claimed — skip
	}
	if err := handler(ctx); err != nil {
		f.release(messageID, handlerName)
		return err
	}
	return nil
}

func (f *Fake) snapshot() []*inbox.InboxEvent {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]*inbox.InboxEvent, len(f.records))
	copy(out, f.records)
	return out
}

func (f *Fake) GetProcessedEvents(_ context.Context, handlerName string, limit int) ([]*inbox.InboxEvent, error) {
	var out []*inbox.InboxEvent
	for _, r := range f.snapshot() {
		if r.HandlerName == handlerName {
			out = append(out, r)
		}
	}
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (f *Fake) GetProcessedEventsByTenant(_ context.Context, tenantID string, limit int) ([]*inbox.InboxEvent, error) {
	var out []*inbox.InboxEvent
	for _, r := range f.snapshot() {
		if r.TenantID == tenantID {
			out = append(out, r)
		}
	}
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (f *Fake) CleanupProcessedEvents(_ context.Context, _ time.Duration) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := int64(len(f.records))
	f.records = nil
	f.keys = make(map[string]struct{})
	return n, nil
}

func (f *Fake) CountProcessed(_ context.Context) (int64, error) {
	return int64(len(f.snapshot())), nil
}

func (f *Fake) CountProcessedByHandler(_ context.Context, handlerName string) (int64, error) {
	var n int64
	for _, r := range f.snapshot() {
		if r.HandlerName == handlerName {
			n++
		}
	}
	return n, nil
}

func (f *Fake) CountProcessedByEventType(_ context.Context, eventType string) (int64, error) {
	var n int64
	for _, r := range f.snapshot() {
		if r.EventType == eventType {
			n++
		}
	}
	return n, nil
}

func (f *Fake) CountProcessedSince(_ context.Context, since time.Time) (int64, error) {
	var n int64
	for _, r := range f.snapshot() {
		if !r.ProcessedAt.Before(since) {
			n++
		}
	}
	return n, nil
}

func (f *Fake) GetHandlerStatistics(_ context.Context) (map[string]int64, error) {
	out := make(map[string]int64)
	for _, r := range f.snapshot() {
		out[r.HandlerName]++
	}
	return out, nil
}

func (f *Fake) GetEventTypeStatistics(_ context.Context) (map[string]int64, error) {
	out := make(map[string]int64)
	for _, r := range f.snapshot() {
		out[r.EventType]++
	}
	return out, nil
}

func (f *Fake) GetStorageSize(_ context.Context) (int64, error) { return 0, nil }

var _ inbox.Store = (*Fake)(nil)
