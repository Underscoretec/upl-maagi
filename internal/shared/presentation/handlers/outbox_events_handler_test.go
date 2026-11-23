package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

type fakeReplayer struct {
	err      error
	replayed []string
	reasons  []string
}

func (f *fakeReplayer) FindEvents(context.Context, string, string, int) ([]*outbox.OutboxEvent, error) {
	return []*outbox.OutboxEvent{{ID: "e1", EventType: "tenant.created", Status: "published"}}, nil
}
func (f *fakeReplayer) ReplayPublished(_ context.Context, id string, _ uuid.UUID, reason string) error {
	if f.err != nil {
		return f.err
	}
	f.replayed = append(f.replayed, id)
	f.reasons = append(f.reasons, reason)
	return nil
}

func TestOutboxEventsHandler_Replay(t *testing.T) {
	gin.SetMode(gin.TestMode)
	run := func(store *fakeReplayer, id, body string) int {
		r := gin.New()
		r.Use(func(c *gin.Context) { c.Set("user_id", uuid.NewString()) })
		h := NewOutboxEventsHandler(store)
		r.GET("/events", h.FindEvents)
		r.PATCH("/events/:id", h.PatchEvent)
		w := httptest.NewRecorder()
		method, path := http.MethodPatch, "/events/"+id
		if id == "" {
			method, path = http.MethodGet, "/events"+body
			body = ""
		}
		r.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		return w.Code
	}
	id := uuid.NewString()

	ok := &fakeReplayer{}
	if code := run(ok, id, `{"action":"replay","reason":"owner provisioning failed"}`); code != http.StatusOK || len(ok.replayed) != 1 || ok.reasons[0] != "owner provisioning failed" {
		t.Fatalf("replay: %d %+v", code, ok)
	}
	if code := run(&fakeReplayer{}, id, `{"action":"replay"}`); code != http.StatusBadRequest {
		t.Fatalf("a reason is required, got %d", code)
	}
	if code := run(&fakeReplayer{}, id, `{"action":"delete","reason":"x"}`); code != http.StatusBadRequest {
		t.Fatalf("unknown action, got %d", code)
	}
	if code := run(&fakeReplayer{err: outbox.ErrReplayTooSoon}, id, `{"action":"replay","reason":"x"}`); code != http.StatusConflict {
		t.Fatalf("too soon, got %d", code)
	}
	if code := run(&fakeReplayer{err: domain.NewDomainError("not_found", "x")}, id, `{"action":"replay","reason":"x"}`); code != http.StatusNotFound {
		t.Fatalf("not found, got %d", code)
	}
	if code := run(&fakeReplayer{}, "", ``); code != http.StatusBadRequest {
		t.Fatalf("a filter is required, got %d", code)
	}
	if code := run(&fakeReplayer{}, "", `?event_type=tenant.created`); code != http.StatusOK {
		t.Fatalf("find, got %d", code)
	}
}
