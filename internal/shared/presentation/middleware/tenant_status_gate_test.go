package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type stubStatusChecker struct {
	status string
	err    error
}

func (s stubStatusChecker) GetStatus(context.Context, string) (string, error) { return s.status, s.err }
func (s stubStatusChecker) Invalidate(string)                                 {}

func statusGateRequest(t *testing.T, checker TenantStatusChecker, role string) *httptest.ResponseRecorder {
	t.Helper()
	prev := tenantStatusChecker
	SetTenantStatusChecker(checker)
	t.Cleanup(func() { SetTenantStatusChecker(prev) })

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("tenant_id", "550e8400-e29b-41d4-a716-446655440001")
		c.Set("role", role)
		c.Next()
	})
	r.Use(TenantContextMiddleware())
	r.GET("/test", func(c *gin.Context) { c.Status(http.StatusOK) })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/test", nil))
	return w
}

func TestTenantStatusGate(t *testing.T) {
	cases := []struct {
		name    string
		checker stubStatusChecker
		role    string
		code    int
		errCode string
	}{
		{"active agency passes", stubStatusChecker{status: "active"}, "agency_admin", http.StatusOK, ""},
		{"suspended agency is refused", stubStatusChecker{status: "suspended"}, "agency_admin", http.StatusForbidden, "tenant_suspended"},
		{"inactive agency is refused", stubStatusChecker{status: "inactive"}, "renter", http.StatusForbidden, "tenant_inactive"},
		{"unreadable status fails closed", stubStatusChecker{err: errors.New("db down")}, "agency_admin", http.StatusServiceUnavailable, "tenant_status_unavailable"},
		{"platform admin is exempt", stubStatusChecker{err: errors.New("db down")}, "platform_admin", http.StatusOK, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := statusGateRequest(t, tc.checker, tc.role)
			assert.Equal(t, tc.code, w.Code)
			if tc.errCode != "" {
				assert.Contains(t, w.Body.String(), tc.errCode)
			}
		})
	}
}
