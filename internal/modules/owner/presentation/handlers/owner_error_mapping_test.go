package handlers

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"maagi/internal/modules/owner/application/services"
	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

type errStub struct {
	OwnerServiceInterface
	err error
}

func (s errStub) GetOwner(context.Context, domain.ID, domain.ID, domain.ID) (*services.OwnerResponse, error) {
	return nil, s.err
}
func (s errStub) CreateOwner(context.Context, services.CreateOwnerRequest, domain.ID, domain.ID) (*services.OwnerResponse, error) {
	return nil, s.err
}

func errRouter(h *OwnerHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("tenant_id", domain.NewID().String())
		c.Set("user_id", domain.NewID().String())
	})
	r.GET("/owners/:id", h.GetOwner)
	r.POST("/owners", h.CreateOwner)
	return r
}

func TestGetOwner_OnlyNotFoundIs404(t *testing.T) {
	url := "/owners/" + domain.NewID().String()
	cases := map[string]struct {
		err  error
		want int
	}{
		"not found, wrapped": {fmt.Errorf("failed to get owner: %w", ownerDomain.ErrOwnerNotFound), http.StatusNotFound},
		"database error":     {errors.New("connection refused"), http.StatusInternalServerError},
	}
	for name, tc := range cases {
		w := httptest.NewRecorder()
		errRouter(NewOwnerHandler(errStub{err: tc.err})).ServeHTTP(w, httptest.NewRequest(http.MethodGet, url, nil))
		assert.Equal(t, tc.want, w.Code, name)
	}
}

func TestCreateOwner_WrappedRuleErrorIs400WithCode(t *testing.T) {
	wrapped := fmt.Errorf("validation failed: %w", domain.NewDomainError("NAME_REQUIRED", "first name is required for individuals"))
	body := bytes.NewBufferString(`{"owner_type":"individual","email":"a@b.co"}`)
	req := httptest.NewRequest(http.MethodPost, "/owners", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	errRouter(NewOwnerHandler(errStub{err: wrapped})).ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), `"code":"NAME_REQUIRED"`)
}
