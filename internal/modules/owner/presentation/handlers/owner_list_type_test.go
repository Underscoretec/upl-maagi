package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"maagi/internal/modules/owner/application/services"
	"maagi/internal/shared/domain"
)

type listTypeStub struct {
	OwnerServiceInterface
	gotType string
}

func (s *listTypeStub) ListOwnersByType(_ context.Context, _ domain.ID, _, _ int, _, _, _, _, ownerType string) (*services.OwnersResponse, error) {
	s.gotType = ownerType
	return &services.OwnersResponse{}, nil
}

type statsStub struct{}

func (statsStub) GetOwnerStatistics(context.Context, domain.ID) (*services.OwnerStatistics, error) {
	return &services.OwnerStatistics{Total: services.OwnerStatCount{Count: 3}}, nil
}

func ownerListRouter(h *OwnerHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("tenant_id", domain.NewID().String()) })
	r.GET("/owners", h.ListOwners)
	r.GET("/owners/stats", h.GetOwnerStats)
	return r
}

func TestListOwners_ReadsOwnerType(t *testing.T) {
	stub := &listTypeStub{}
	r := ownerListRouter(NewOwnerHandler(stub))

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/owners?owner_type=company", nil))
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "company", stub.gotType)

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/owners?owner_type=bogus", nil))
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGetOwnerStats(t *testing.T) {
	h := NewOwnerHandler(&listTypeStub{})
	r := ownerListRouter(h)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/owners/stats", nil))
	assert.Equal(t, http.StatusNotImplemented, w.Code)

	h.SetStatsProvider(statsStub{})
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/owners/stats", nil))
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"count":3`)
}
