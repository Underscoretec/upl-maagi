package routes

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// fakeRequire grants resource:action when it appears in the comma-separated
// X-Test-Perms request header, mimicking AuthMiddleware.RequirePermission.
func fakeRequire(resource, action string) gin.HandlerFunc {
	want := resource + ":" + action
	return func(c *gin.Context) {
		for _, p := range strings.Split(c.GetHeader("X-Test-Perms"), ",") {
			if strings.TrimSpace(p) == want {
				c.Next()
				return
			}
		}
		c.AbortWithStatus(http.StatusForbidden)
	}
}

// registeredTaxRoutes returns the (method, path) of every permission-gated tax route
// registered by SetupTaxRoutesWithServices + SetupTaxStatementRoutes. The services are
// nil: only the route table is inspected, no handler runs.
func registeredTaxRoutes(t *testing.T) (main, statements []gin.RouteInfo) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	r := gin.New()
	SetupTaxRoutesWithServices(r, nil, nil, nil, nil, nil, nil, nil)
	for _, ri := range r.Routes() {
		if ri.Path == "/api/v1/tax/health" {
			continue // public, ungated
		}
		main = append(main, ri)
	}

	rs := gin.New()
	SetupTaxStatementRoutes(rs, nil, nil, nil)
	statements = rs.Routes()

	if len(main) == 0 || len(statements) == 0 {
		t.Fatal("no tax routes registered")
	}
	return main, statements
}

// replay registers each route on a fresh engine behind the given gate with a 200
// handler, so a request's status shows exactly what the gate decided.
func replay(gate gin.HandlerFunc, routes []gin.RouteInfo) *gin.Engine {
	e := gin.New()
	g := e.Group("", gate)
	for _, ri := range routes {
		g.Handle(ri.Method, ri.Path, func(c *gin.Context) { c.Status(http.StatusOK) })
	}
	return e
}

func doRequest(e *gin.Engine, method, path, perms string) int {
	req := httptest.NewRequest(method, path, nil)
	req.Header.Set("X-Test-Perms", perms)
	w := httptest.NewRecorder()
	e.ServeHTTP(w, req)
	return w.Code
}

func TestTaxRoutes_WritesRequireTaxManage_ReadsRequireTaxView(t *testing.T) {
	routes, _ := registeredTaxRoutes(t)
	e := replay(taxPermissionGate(fakeRequire), routes)

	writes := 0
	for _, ri := range routes {
		// Owner portal routes carry no tax permission: the owner is resolved from the portal user.
		if strings.HasPrefix(ri.Path, "/api/v1/owners/me/") {
			continue
		}
		read := isTaxReadMethod(ri.Method)
		writePerm := "tax:manage"
		if isFundingPlanPath(ri.Path) {
			writePerm = "tax:plan_propose"
		}
		if !read {
			writes++
		}
		name := ri.Method + " " + ri.Path

		if got := doRequest(e, ri.Method, ri.Path, ""); got != http.StatusForbidden {
			t.Errorf("%s with no permission: got %d, want 403", name, got)
		}
		viewOnly := doRequest(e, ri.Method, ri.Path, "tax:view")
		switch {
		case read && viewOnly != http.StatusOK:
			t.Errorf("%s (read) with tax:view: got %d, want 200", name, viewOnly)
		case !read && viewOnly != http.StatusForbidden:
			t.Errorf("%s (write) with tax:view only: got %d, want 403", name, viewOnly)
		}
		if got := doRequest(e, ri.Method, ri.Path, "tax:view,"+writePerm); got != http.StatusOK {
			t.Errorf("%s with tax:view+%s: got %d, want 200", name, writePerm, got)
		}
		if isFundingPlanPath(ri.Path) && !read {
			if got := doRequest(e, ri.Method, ri.Path, "tax:view,tax:manage"); got != http.StatusForbidden {
				t.Errorf("%s with tax:manage only: got %d, want 403 (needs tax:plan_propose)", name, got)
			}
		}
	}
	// Guard against the route table silently shrinking (e.g. the setup panicking
	// half-way or a refactor dropping the write groups).
	if writes < 15 {
		t.Errorf("only %d tax write routes found; expected the accounts, declarations, payments, legal-proceedings and assessments writes", writes)
	}
}

// Statement generation POSTs render PDFs from existing data: they stay on tax:view.
func TestTaxStatementRoutes_StayOnTaxView(t *testing.T) {
	_, statements := registeredTaxRoutes(t)
	e := replay(fakeRequire("tax", "view"), statements)
	for _, ri := range statements {
		if got := doRequest(e, ri.Method, ri.Path, "tax:view"); got != http.StatusOK {
			t.Errorf("%s %s with tax:view: got %d, want 200", ri.Method, ri.Path, got)
		}
	}
}

func TestIsTaxReadMethod(t *testing.T) {
	for _, m := range []string{http.MethodGet, http.MethodHead, http.MethodOptions} {
		if !isTaxReadMethod(m) {
			t.Errorf("%s should be a read", m)
		}
	}
	for _, m := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		if isTaxReadMethod(m) {
			t.Errorf("%s should be a write", m)
		}
	}
}

// The owner portal funding plan routes sit outside the tax permission gate and are scoped by the owner resolved
// from the portal user.
func TestOwnerPortalFundingPlanRoutesRegistered(t *testing.T) {
	routes, _ := registeredTaxRoutes(t)
	want := map[string]bool{
		"GET /api/v1/owners/me/tax/funding-plans":                false,
		"PATCH /api/v1/owners/me/tax/funding-plans/versions/:id": false,
		"GET /api/v1/owners/me/tax/documents":                    false,
		"GET /api/v1/owners/me/tax/documents/file":               false,
		"GET /api/v1/owners/me/tax/report":                       false,
		"GET /api/v1/owners/me/tax/document-pack":                false,
		"PATCH /api/v1/owners/me/tax/documents":                  false,
		"PATCH /api/v1/owners/me/tax/authorizations/:id":         false,
	}
	for _, ri := range routes {
		k := ri.Method + " " + ri.Path
		if _, ok := want[k]; ok {
			want[k] = true
		}
	}
	for k, found := range want {
		if !found {
			t.Errorf("route %s not registered", k)
		}
	}
}
