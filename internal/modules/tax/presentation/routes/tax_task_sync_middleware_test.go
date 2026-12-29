package routes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	sharedDomain "maagi/internal/shared/domain"
)

type recordingTrigger struct{ tenants []sharedDomain.ID }

func (r *recordingTrigger) RequestTaxTaskSync(_ context.Context, id sharedDomain.ID) {
	r.tenants = append(r.tenants, id)
}

func TestTaxTaskSyncAfterWrite_OnlySuccessfulWrites(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tenant := sharedDomain.NewID()
	trigger := &recordingTrigger{}
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("tenant_id", tenant); c.Next() })
	r.Use(taxTaskSyncAfterWrite(trigger))
	r.GET("/x", func(c *gin.Context) { c.Status(http.StatusOK) })
	r.PATCH("/x", func(c *gin.Context) { c.Status(http.StatusOK) })
	r.POST("/bad", func(c *gin.Context) { c.Status(http.StatusConflict) })

	for _, req := range []*http.Request{
		httptest.NewRequest(http.MethodGet, "/x", nil),
		httptest.NewRequest(http.MethodPost, "/bad", nil),
		httptest.NewRequest(http.MethodPatch, "/x", nil),
	} {
		r.ServeHTTP(httptest.NewRecorder(), req)
	}
	if len(trigger.tenants) != 1 || trigger.tenants[0] != tenant {
		t.Fatalf("expected one sync for the successful write, got %v", trigger.tenants)
	}
}

func TestTaxTaskSyncAfterWrite_ReadsAStringTenant(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tenant := sharedDomain.NewID()
	trigger := &recordingTrigger{}
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("tenant_id", tenant.String()); c.Next() })
	r.Use(taxTaskSyncAfterWrite(trigger))
	r.PATCH("/x", func(c *gin.Context) { c.Status(http.StatusOK) })
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPatch, "/x", nil))
	if len(trigger.tenants) != 1 || trigger.tenants[0] != tenant {
		t.Fatalf("the tax routes set the tenant as a string; expected one sync, got %v", trigger.tenants)
	}
}
