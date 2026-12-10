package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	documentsServices "maagi/internal/modules/documents/application/services"
	"maagi/internal/modules/documents/domain"
	"maagi/internal/shared/documentrender"
	sharedDomain "maagi/internal/shared/domain"
)

type memRenderFailures struct {
	items   []domain.RenderFailure
	retried []sharedDomain.ID
}

func (m *memRenderFailures) Record(context.Context, domain.RenderFailure) error { return nil }
func (m *memRenderFailures) Clear(context.Context, sharedDomain.ID, string, sharedDomain.ID, string) error {
	return nil
}
func (m *memRenderFailures) List(context.Context, sharedDomain.ID, int) ([]domain.RenderFailure, error) {
	return m.items, nil
}
func (m *memRenderFailures) Find(_ context.Context, _ sharedDomain.ID, id sharedDomain.ID) (*domain.RenderFailure, error) {
	for i := range m.items {
		if m.items[i].ID == id {
			f := m.items[i]
			return &f, nil
		}
	}
	return nil, sharedDomain.NewNotFoundError("render failure", id.String())
}
func (m *memRenderFailures) MarkRetried(_ context.Context, _ sharedDomain.ID, id sharedDomain.ID) error {
	m.retried = append(m.retried, id)
	return nil
}

type memRenderQueue struct{ reqs []documentrender.Request }

func (q *memRenderQueue) Enqueue(_ context.Context, reqs ...documentrender.Request) error {
	q.reqs = append(q.reqs, reqs...)
	return nil
}

func renderFailureRouter(t *testing.T, repo *memRenderFailures, queue *memRenderQueue) (*gin.Engine, sharedDomain.ID) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	tenantID := sharedDomain.NewID()
	h := NewRenderFailureHandler(documentsServices.NewRenderFailureService(repo, queue))
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("tenant_id", tenantID); c.Next() })
	r.GET("/render_failures", h.ListRenderFailures)
	r.PATCH("/render_failures/:id", h.PatchRenderFailure)
	return r, tenantID
}

func TestRenderFailureHandler(t *testing.T) {
	failure := domain.RenderFailure{
		ID: sharedDomain.NewID(), Kind: string(documentrender.KindInvoiceNotice), EntityID: sharedDomain.NewID(),
		Label: "AV-0007", ErrorCode: domain.RenderErrorTimeout, Attempts: 5, FailedAt: time.Now(),
	}

	t.Run("lists the failures in snake_case", func(t *testing.T) {
		r, _ := renderFailureRouter(t, &memRenderFailures{items: []domain.RenderFailure{failure}}, &memRenderQueue{})
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/render_failures", nil))
		if w.Code != http.StatusOK {
			t.Fatalf("status %d: %s", w.Code, w.Body.String())
		}
		var body struct {
			Data []map[string]any `json:"data"`
		}
		_ = json.Unmarshal(w.Body.Bytes(), &body)
		if len(body.Data) != 1 || body.Data[0]["error_code"] != domain.RenderErrorTimeout || body.Data[0]["label"] != "AV-0007" {
			t.Fatalf("body %s", w.Body.String())
		}
	})

	t.Run("retry queues the render again", func(t *testing.T) {
		repo := &memRenderFailures{items: []domain.RenderFailure{failure}}
		queue := &memRenderQueue{}
		r, _ := renderFailureRouter(t, repo, queue)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPatch, "/render_failures/"+failure.ID.String(), strings.NewReader(`{"action":"retry"}`)))
		if w.Code != http.StatusOK {
			t.Fatalf("status %d: %s", w.Code, w.Body.String())
		}
		if len(queue.reqs) != 1 || queue.reqs[0].EntityID != failure.EntityID || len(repo.retried) != 1 {
			t.Fatalf("queued %+v, retried %v", queue.reqs, repo.retried)
		}
	})

	t.Run("an unknown action is refused", func(t *testing.T) {
		r, _ := renderFailureRouter(t, &memRenderFailures{items: []domain.RenderFailure{failure}}, &memRenderQueue{})
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPatch, "/render_failures/"+failure.ID.String(), strings.NewReader(`{"action":"delete"}`)))
		if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "invalid_action") {
			t.Fatalf("status %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("an unknown failure is not found", func(t *testing.T) {
		r, _ := renderFailureRouter(t, &memRenderFailures{}, &memRenderQueue{})
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPatch, "/render_failures/"+sharedDomain.NewID().String(), strings.NewReader(`{"action":"retry"}`)))
		if w.Code != http.StatusNotFound {
			t.Fatalf("status %d: %s", w.Code, w.Body.String())
		}
	})
}
