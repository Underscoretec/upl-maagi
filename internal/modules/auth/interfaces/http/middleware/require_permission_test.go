package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"maagi/internal/shared/domain"
)

// fakeAuthorizer is a test double for resourceAuthorizer.
type fakeAuthorizer struct {
	allow bool
	err   error
}

func (f fakeAuthorizer) CanAccessResource(_ context.Context, _ domain.ID, _ string, _ string) (bool, error) {
	return f.allow, f.err
}
func (f fakeAuthorizer) CanAccessTenant(_ context.Context, _ domain.ID, _ domain.ID) (bool, error) {
	return f.allow, f.err
}
func (f fakeAuthorizer) IsAgencyAdmin(_ context.Context, _ domain.ID) (bool, error) {
	return f.allow, f.err
}

// newTestRouter builds a gin engine whose /guarded route is protected by
// RequirePermission(resource, action) using the given authorizer. A pre-handler
// seeds user_id as RequireAuth would.
func newTestRouter(authorizer resourceAuthorizer, setUser bool, resource, action string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	m := &AuthMiddleware{authzService: authorizer}
	grp := r.Group("/g")
	if setUser {
		grp.Use(func(c *gin.Context) {
			c.Set("user_id", domain.NewID())
			c.Next()
		})
	}
	grp.Use(m.RequirePermission(resource, action))
	grp.GET("/guarded", func(c *gin.Context) { c.String(http.StatusOK, "ok") })
	return r
}

// TestRequirePermission_Enforcement verifies the RequirePermission contract used by
// the Phase-1 authz fixes (imports → tenant:bulk_import, roles → roles:*): a caller
// whose authorizer denies the permission gets 403; one who is granted it proceeds.
// This is the enforcement half; TestFinancialViewGrantMapping (user services) is the
// permission-mapping half proving external roles never hold these permissions.
func TestRequirePermission_Enforcement(t *testing.T) {
	t.Run("denied without permission -> 403", func(t *testing.T) {
		r := newTestRouter(fakeAuthorizer{allow: false}, true, "tenant", "bulk_import")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/g/guarded", nil))
		assert.Equal(t, http.StatusForbidden, w.Code)
		assert.Contains(t, w.Body.String(), "insufficient_permissions")
	})

	t.Run("allowed with permission -> 200", func(t *testing.T) {
		r := newTestRouter(fakeAuthorizer{allow: true}, true, "tenant", "bulk_import")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/g/guarded", nil))
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "ok", w.Body.String())
	})

	t.Run("unauthenticated (no user_id) -> 401", func(t *testing.T) {
		r := newTestRouter(fakeAuthorizer{allow: true}, false, "roles", "create")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/g/guarded", nil))
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("authorizer error -> 500 (fail closed, not allowed)", func(t *testing.T) {
		r := newTestRouter(fakeAuthorizer{allow: false, err: assertErr{}}, true, "roles", "assign")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/g/guarded", nil))
		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.NotEqual(t, http.StatusOK, w.Code) // never falls open on error
	})
}

type assertErr struct{}

func (assertErr) Error() string { return "authz backend unavailable" }
