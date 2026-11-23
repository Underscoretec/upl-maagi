package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
	"maagi/internal/shared/presentation"
)

// --- In-memory DeadLetterReader fake ---

// stubOutboxStore is an in-memory implementation of outbox.DeadLetterReader.
// The real OutboxHandler is constructed with this fake — no parallel "stub
// handler" is needed, so the production handler logic is exercised directly.
type stubOutboxStore struct {
	events        map[string]*outbox.OutboxEvent
	countByStatus map[string]int64
	unpublished   int64
	listErr       error
	getErr        error
	requeueErr    error
	discardErr    error
	countErr      error
}

func newStubStore() *stubOutboxStore {
	return &stubOutboxStore{
		events:        make(map[string]*outbox.OutboxEvent),
		countByStatus: make(map[string]int64),
	}
}

func (s *stubOutboxStore) addEvent(e *outbox.OutboxEvent) {
	s.events[e.ID] = e
}

// --- DeadLetterReader implementation ---

func (s *stubOutboxStore) ListDeadLetter(_ context.Context, filters outbox.DeadLetterFilters) ([]*outbox.OutboxEvent, error) {
	if s.listErr != nil {
		return nil, s.listErr
	}
	all := make([]*outbox.OutboxEvent, 0, len(s.events))
	for _, e := range s.events {
		if e.Status == "dead_letter" {
			all = append(all, e)
		}
	}
	limit := filters.Limit
	if limit <= 0 {
		limit = 50
	}
	start := filters.Offset
	if start > len(all) {
		start = len(all)
	}
	end := start + limit
	if end > len(all) {
		end = len(all)
	}
	return all[start:end], nil
}

func (s *stubOutboxStore) CountDeadLetter(_ context.Context, _ outbox.DeadLetterFilters) (int64, error) {
	if s.listErr != nil {
		return 0, s.listErr
	}
	var n int64
	for _, e := range s.events {
		if e.Status == "dead_letter" {
			n++
		}
	}
	return n, nil
}

func (s *stubOutboxStore) GetDeadLetterEvent(_ context.Context, eventID string) (*outbox.OutboxEvent, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	e, ok := s.events[eventID]
	if !ok {
		return nil, domain.NewDomainError("not_found", "event not found")
	}
	return e, nil
}

func (s *stubOutboxStore) RequeueFromDeadLetter(_ context.Context, eventIDs []string, _ uuid.UUID) error {
	if s.requeueErr != nil {
		return s.requeueErr
	}
	for _, id := range eventIDs {
		if e, ok := s.events[id]; ok && e.Status == "dead_letter" {
			e.Status = "pending"
		}
	}
	return nil
}

func (s *stubOutboxStore) DiscardFromDeadLetter(_ context.Context, eventIDs []string, _ string, _ uuid.UUID) error {
	if s.discardErr != nil {
		return s.discardErr
	}
	for _, id := range eventIDs {
		if e, ok := s.events[id]; ok && e.Status == "dead_letter" {
			e.Status = "discarded"
		}
	}
	return nil
}

func (s *stubOutboxStore) CountUnpublished(_ context.Context) (int64, error) {
	if s.countErr != nil {
		return 0, s.countErr
	}
	return s.unpublished, nil
}

func (s *stubOutboxStore) CountByStatus(_ context.Context, status string) (int64, error) {
	if s.countErr != nil {
		return 0, s.countErr
	}
	return s.countByStatus[status], nil
}

// --- Test helpers ---

// fakeAuthMiddleware injects a deterministic user_id so the handler's audit
// extraction (RequeueDeadLetter / DiscardDeadLetter) succeeds. In production
// this value is set by the JWT middleware.
const testUserID = "11111111-1111-1111-1111-111111111111"

func fakeAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("user_id", testUserID)
		c.Next()
	}
}

func newTestRouter(stub *stubOutboxStore) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	// Real OutboxHandler, constructed with the in-memory fake reader.
	handler := NewOutboxHandler(stub)

	outbox := r.Group("/api/v1/outbox")
	outbox.Use(fakeAuthMiddleware())
	outbox.GET("/dead-letter", handler.ListDeadLetter)
	outbox.GET("/dead-letter/:id", handler.InspectDeadLetter)
	outbox.PATCH("/dead-letter/:id", handler.PatchDeadLetter)
	outbox.POST("/dead-letter/:id/requeue", handler.RequeueDeadLetter)
	outbox.POST("/dead-letter/:id/discard", handler.DiscardDeadLetter)
	outbox.GET("/metrics", handler.OutboxMetrics)

	return r
}

func makeDeadLetterEvent(id string) *outbox.OutboxEvent {
	now := time.Now()
	return &outbox.OutboxEvent{
		ID:                id,
		TenantID:          uuid.NewString(),
		AggregateType:     "payment.aggregate",
		AggregateID:       uuid.NewString(),
		EventType:         "payment.received",
		EventVersion:      1,
		PublishedAttempts: 3,
		Status:            "dead_letter",
		DeadLetteredAt:    &now,
	}
}

// --- Tests ---

func TestOutboxHandler_ListDeadLetter_Success(t *testing.T) {
	stub := newStubStore()
	stub.addEvent(makeDeadLetterEvent(uuid.NewString()))
	stub.addEvent(makeDeadLetterEvent(uuid.NewString()))
	r := newTestRouter(stub)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/outbox/dead-letter", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	// Assert the standard paginated envelope (items + metadata) per CLAUDE-API-GUIDELINES.md.
	var body struct {
		Success bool                        `json:"success"`
		Message string                      `json:"message"`
		Data    presentation.PaginatedData  `json:"data"`
	}
	require.NoError(t, json.NewDecoder(w.Body).Decode(&body))
	assert.True(t, body.Success)
	assert.Equal(t, int64(2), body.Data.Total)
	assert.Equal(t, 1, body.Data.Page)
	assert.Equal(t, 20, body.Data.PageSize) // default
	assert.Equal(t, 1, body.Data.TotalPages)
	assert.False(t, body.Data.HasNext)
	assert.False(t, body.Data.HasPrevious)
}

func TestOutboxHandler_ListDeadLetter_Pagination(t *testing.T) {
	stub := newStubStore()
	for i := 0; i < 25; i++ {
		stub.addEvent(makeDeadLetterEvent(uuid.NewString()))
	}
	r := newTestRouter(stub)

	t.Run("default page size returns first 20", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/outbox/dead-letter", nil)
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		var body struct {
			Data struct {
				Items       []map[string]any `json:"items"`
				Total       int64            `json:"total"`
				Page        int              `json:"page"`
				PageSize    int              `json:"page_size"`
				TotalPages  int              `json:"total_pages"`
				HasNext     bool             `json:"has_next"`
				HasPrevious bool             `json:"has_previous"`
			} `json:"data"`
		}
		require.NoError(t, json.NewDecoder(w.Body).Decode(&body))
		assert.Equal(t, 20, len(body.Data.Items))
		assert.Equal(t, int64(25), body.Data.Total)
		assert.Equal(t, 1, body.Data.Page)
		assert.Equal(t, 2, body.Data.TotalPages)
		assert.True(t, body.Data.HasNext)
		assert.False(t, body.Data.HasPrevious)
	})

	t.Run("page 2 returns remaining 5 with has_previous=true", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/outbox/dead-letter?page=2", nil)
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		var body struct {
			Data struct {
				Items       []map[string]any `json:"items"`
				Total       int64            `json:"total"`
				Page        int              `json:"page"`
				HasNext     bool             `json:"has_next"`
				HasPrevious bool             `json:"has_previous"`
			} `json:"data"`
		}
		require.NoError(t, json.NewDecoder(w.Body).Decode(&body))
		assert.Equal(t, 5, len(body.Data.Items))
		assert.Equal(t, 2, body.Data.Page)
		assert.False(t, body.Data.HasNext)
		assert.True(t, body.Data.HasPrevious)
	})

	t.Run("custom page_size", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/outbox/dead-letter?page=1&page_size=10", nil)
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		var body struct {
			Data struct {
				Items      []map[string]any `json:"items"`
				PageSize   int              `json:"page_size"`
				TotalPages int              `json:"total_pages"`
			} `json:"data"`
		}
		require.NoError(t, json.NewDecoder(w.Body).Decode(&body))
		assert.Equal(t, 10, len(body.Data.Items))
		assert.Equal(t, 10, body.Data.PageSize)
		assert.Equal(t, 3, body.Data.TotalPages)
	})

	t.Run("page_size over 100 is capped", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/outbox/dead-letter?page_size=500", nil)
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		var body struct {
			Data struct {
				PageSize int `json:"page_size"`
			} `json:"data"`
		}
		require.NoError(t, json.NewDecoder(w.Body).Decode(&body))
		assert.Equal(t, 100, body.Data.PageSize) // PaginationParams caps at 100
	})
}

func TestOutboxHandler_ListDeadLetter_InvalidPaginationParams(t *testing.T) {
	stub := newStubStore()
	r := newTestRouter(stub)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/outbox/dead-letter?page=not-a-number", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestOutboxHandler_ListDeadLetter_InternalError(t *testing.T) {
	stub := newStubStore()
	stub.listErr = domain.NewDomainError("internal", "db down")
	r := newTestRouter(stub)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/outbox/dead-letter", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestOutboxHandler_InspectDeadLetter_Success(t *testing.T) {
	stub := newStubStore()
	id := uuid.NewString()
	stub.addEvent(makeDeadLetterEvent(id))
	r := newTestRouter(stub)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/outbox/dead-letter/"+id, nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestOutboxHandler_InspectDeadLetter_NotFound(t *testing.T) {
	stub := newStubStore()
	stub.getErr = domain.NewDomainError("not_found", "not found")
	r := newTestRouter(stub)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/outbox/dead-letter/"+uuid.NewString(), nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)

	var body presentation.APIErrorResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&body))
	assert.Equal(t, "event_not_found", body.Code)
}

// The legacy action-verb POSTs are removed: they return 410 Gone unconditionally,
// with the RFC 8594 successor headers pointing at the PATCH dispatcher. The real
// requeue/discard behaviour (state validation, reason validation, audit columns)
// is exercised by the PATCH dispatcher tests in outbox_patch_test.go.

func TestOutboxHandler_RequeueDeadLetter_Removed410(t *testing.T) {
	stub := newStubStore()
	id := uuid.NewString()
	stub.addEvent(makeDeadLetterEvent(id))
	r := newTestRouter(stub)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, "/api/v1/outbox/dead-letter/"+id+"/requeue", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusGone, w.Code)
	// Endpoint is a no-op now — the stored event is untouched.
	assert.Equal(t, "dead_letter", stub.events[id].Status)

	var body presentation.APIErrorResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&body))
	assert.Equal(t, "ENDPOINT_REMOVED", body.Code)
	assert.Equal(t, `</api/v1/outbox/dead-letter/:id>; rel="successor-version"`, w.Header().Get("Link"))
}

func TestOutboxHandler_DiscardDeadLetter_Removed410(t *testing.T) {
	stub := newStubStore()
	id := uuid.NewString()
	stub.addEvent(makeDeadLetterEvent(id))
	r := newTestRouter(stub)

	body, _ := json.Marshal(map[string]string{"reason": "any reason"})
	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, "/api/v1/outbox/dead-letter/"+id+"/discard",
		bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusGone, w.Code)
	assert.Equal(t, "dead_letter", stub.events[id].Status)

	var respBody presentation.APIErrorResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&respBody))
	assert.Equal(t, "ENDPOINT_REMOVED", respBody.Code)
}

func TestOutboxHandler_OutboxMetrics_Success(t *testing.T) {
	stub := newStubStore()
	stub.unpublished = 5
	stub.countByStatus["dead_letter"] = 2
	stub.countByStatus["discarded"] = 1
	r := newTestRouter(stub)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/outbox/metrics", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var respBody presentation.SuccessResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&respBody))
	assert.True(t, respBody.Success)
}

func TestOutboxHandler_OutboxMetrics_InternalError(t *testing.T) {
	stub := newStubStore()
	stub.countErr = domain.NewDomainError("internal", "db error")
	r := newTestRouter(stub)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/outbox/metrics", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
