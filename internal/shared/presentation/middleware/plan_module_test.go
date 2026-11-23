package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"maagi/internal/shared/domain"
)

// fakeModuleChecker is a stand-in ModuleChecker for the middleware unit tests.
type fakeModuleChecker struct {
	enabled bool
	err     error
	gotID   domain.ID
	gotCode string
	calls   int
}

func (f *fakeModuleChecker) ModuleEnabled(_ context.Context, tenantID domain.ID, moduleCode string) (bool, error) {
	f.calls++
	f.gotID = tenantID
	f.gotCode = moduleCode
	return f.enabled, f.err
}

// runRequireModule drives one request through a real gin engine with RequireModule
// in the chain, returning the recorder and whether the downstream handler ran.
// setup runs as a preceding middleware so it can seed the gin context (tenant_id).
func runRequireModule(checker ModuleChecker, moduleCode string, setup func(c *gin.Context)) (*httptest.ResponseRecorder, bool) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	if setup != nil {
		r.Use(func(c *gin.Context) { setup(c); c.Next() })
	}
	r.Use(RequireModule(checker, moduleCode))

	nextRan := false
	r.GET("/", func(c *gin.Context) {
		nextRan = true
		c.Status(http.StatusOK)
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	return w, nextRan
}

func TestRequireModule_EnabledPassesThrough(t *testing.T) {
	tid := domain.NewID()
	checker := &fakeModuleChecker{enabled: true}

	w, nextRan := runRequireModule(checker, "insights", func(c *gin.Context) {
		c.Set("tenant_id", tid)
	})

	assert.True(t, nextRan, "downstream handler should run when the module is enabled")
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, 1, checker.calls)
	assert.Equal(t, tid, checker.gotID)
	assert.Equal(t, "insights", checker.gotCode)
}

func TestRequireModule_DisabledReturns403(t *testing.T) {
	checker := &fakeModuleChecker{enabled: false}

	w, nextRan := runRequireModule(checker, "insights", func(c *gin.Context) {
		c.Set("tenant_id", domain.NewID())
	})

	assert.False(t, nextRan, "downstream handler must not run when the module is disabled")
	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Contains(t, w.Body.String(), "entitlement.module_disabled")
}

func TestRequireModule_AcceptsStringTenantID(t *testing.T) {
	tid := domain.NewID()
	checker := &fakeModuleChecker{enabled: true}

	_, nextRan := runRequireModule(checker, "sales", func(c *gin.Context) {
		c.Set("tenant_id", tid.String()) // string form, as some middleware sets it
	})

	assert.True(t, nextRan)
	assert.Equal(t, tid, checker.gotID, "string tenant_id should be parsed to the same domain.ID")
}

func TestRequireModule_MissingTenantReturns401(t *testing.T) {
	checker := &fakeModuleChecker{enabled: true}

	w, nextRan := runRequireModule(checker, "insights", nil) // no tenant_id set

	assert.False(t, nextRan)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "entitlement.tenant_context_missing")
	assert.Equal(t, 0, checker.calls, "checker must not be consulted without a tenant")
}

func TestRequireModule_CheckerErrorReturns500(t *testing.T) {
	checker := &fakeModuleChecker{err: errors.New("db down")}

	w, nextRan := runRequireModule(checker, "insights", func(c *gin.Context) {
		c.Set("tenant_id", domain.NewID())
	})

	assert.False(t, nextRan)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), "entitlement.check_failed")
}

func TestRequireModule_NilCheckerFailsOpen(t *testing.T) {
	w, nextRan := runRequireModule(nil, "insights", func(c *gin.Context) {
		c.Set("tenant_id", domain.NewID())
	})

	assert.True(t, nextRan, "a nil checker should pass through (fail-open), not hard-close the route")
	assert.Equal(t, http.StatusOK, w.Code)
}
