package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// PatchDeadLetter dispatcher tests — focused on the discriminator surface
// (the surface unreachable from the legacy POST tests). The happy paths for
// each action reuse the existing legacy-POST tests' assertions via
// dispatchRequeue / dispatchDiscard so we don't duplicate the per-state
// behaviour here.

func patchBody(t *testing.T, body map[string]any) *bytes.Reader {
	t.Helper()
	raw, err := json.Marshal(body)
	require.NoError(t, err)
	return bytes.NewReader(raw)
}

func TestPatchDeadLetter_InvalidUUIDReturns400(t *testing.T) {
	stub := newStubStore()
	r := newTestRouter(stub)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPatch,
		"/api/v1/outbox/dead-letter/not-a-uuid", patchBody(t, map[string]any{"action": "requeue"}))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "invalid_event_id")
}

func TestPatchDeadLetter_MissingActionReturns400(t *testing.T) {
	stub := newStubStore()
	r := newTestRouter(stub)

	id := uuid.NewString()
	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPatch,
		"/api/v1/outbox/dead-letter/"+id, patchBody(t, map[string]any{}))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "outbox_action_missing")
}

func TestPatchDeadLetter_UnknownActionReturns400(t *testing.T) {
	stub := newStubStore()
	r := newTestRouter(stub)

	id := uuid.NewString()
	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPatch,
		"/api/v1/outbox/dead-letter/"+id, patchBody(t, map[string]any{"action": "publish"}))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "outbox_action_unknown")
	assert.Contains(t, w.Body.String(), "requeue")
	assert.Contains(t, w.Body.String(), "discard")
}

func TestPatchDeadLetter_DiscardWithoutReasonReturns400(t *testing.T) {
	stub := newStubStore()
	id := uuid.NewString()
	stub.addEvent(makeDeadLetterEvent(id))
	r := newTestRouter(stub)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPatch,
		"/api/v1/outbox/dead-letter/"+id, patchBody(t, map[string]any{"action": "discard"}))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "outbox_action_field_missing")
}

func TestPatchDeadLetter_RequeueHappyPath(t *testing.T) {
	stub := newStubStore()
	id := uuid.NewString()
	stub.addEvent(makeDeadLetterEvent(id))
	r := newTestRouter(stub)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPatch,
		"/api/v1/outbox/dead-letter/"+id, patchBody(t, map[string]any{"action": "requeue"}))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "Event requeued successfully")
	assert.Contains(t, w.Body.String(), `"new_status":"pending"`)
}

func TestPatchDeadLetter_DiscardHappyPath(t *testing.T) {
	stub := newStubStore()
	id := uuid.NewString()
	stub.addEvent(makeDeadLetterEvent(id))
	r := newTestRouter(stub)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPatch,
		"/api/v1/outbox/dead-letter/"+id, patchBody(t, map[string]any{"action": "discard", "reason": "obsolete"}))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "Event discarded successfully")
	assert.Contains(t, w.Body.String(), `"discard_reason":"obsolete"`)
}

func TestPatchDeadLetter_NotInDeadLetterStateReturns409(t *testing.T) {
	stub := newStubStore()
	id := uuid.NewString()
	ev := makeDeadLetterEvent(id)
	ev.Status = "pending"
	stub.addEvent(ev)
	r := newTestRouter(stub)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPatch,
		"/api/v1/outbox/dead-letter/"+id, patchBody(t, map[string]any{"action": "requeue"}))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusConflict, w.Code)
	assert.Contains(t, w.Body.String(), "event_not_in_dead_letter_state")
}

// Suppress unused-import errors when the stub package is unreferenced in
// dispatcher-only tests (kept for shared helpers across test files).
var _ = outbox.OutboxEvent{}
