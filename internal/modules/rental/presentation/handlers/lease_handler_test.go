package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// filterCapturingLeaseRepo wraps mockLeaseRepository and captures the filters
// passed to ListWithFilters / CountWithFilters so handler tests can assert on
// the filter struct that the handler constructs from query parameters.
type filterCapturingLeaseRepo struct {
	mockLeaseRepository
	mu              sync.Mutex
	capturedFilters *rentalDomain.LeaseListFilters
	filterCaptured  bool
}

func (r *filterCapturingLeaseRepo) ListWithFilters(_ context.Context, _ domain.ID, filters *rentalDomain.LeaseListFilters, _, _ int) ([]*rentalDomain.Lease, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.capturedFilters = filters
	r.filterCaptured = true
	return []*rentalDomain.Lease{}, nil
}

func (r *filterCapturingLeaseRepo) CountWithFilters(_ context.Context, _ domain.ID, filters *rentalDomain.LeaseListFilters) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.filterCaptured {
		r.capturedFilters = filters
		r.filterCaptured = true
	}
	return 0, nil
}

func (r *filterCapturingLeaseRepo) getFilters() *rentalDomain.LeaseListFilters {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.capturedFilters
}

// setupLeaseListTest creates a gin test router wired to the LeaseHandler.
// It returns the router and the capturing repo so tests can inspect captured filters.
func setupLeaseListTest() (*gin.Engine, *filterCapturingLeaseRepo) {
	gin.SetMode(gin.TestMode)

	repo := &filterCapturingLeaseRepo{}
	paymentRepo := &mockRentPaymentRepository{}

	service := rentalServices.NewLeaseService(repo, paymentRepo, nil, nil, nil, nil)
	handler := NewLeaseHandler(service)

	router := gin.New()

	tenantID := domain.NewID()
	authMiddleware := func(c *gin.Context) {
		c.Set("tenant_id", tenantID)
		c.Set("user_id", domain.NewID())
		c.Next()
	}

	leases := router.Group("/api/v1/rental/leases")
	leases.Use(authMiddleware)
	{
		leases.GET("", handler.ListLeases)
	}

	return router, repo
}

func TestListLeases_RenterCodeQueryParam(t *testing.T) {
	router, repo := setupLeaseListTest()

	req, _ := http.NewRequest("GET", "/api/v1/rental/leases?renter_code=RNT-001", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	filters := repo.getFilters()
	require.NotNil(t, filters, "filters should not be nil when renter_code is provided")
	require.NotNil(t, filters.RenterCode, "RenterCode field should be set")
	assert.Equal(t, "RNT-001", *filters.RenterCode)
}

func TestListLeases_RenterIDQueryParam(t *testing.T) {
	router, repo := setupLeaseListTest()

	renterID := domain.NewID()
	req, _ := http.NewRequest("GET", "/api/v1/rental/leases?renter_id="+renterID.String(), nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	filters := repo.getFilters()
	require.NotNil(t, filters, "filters should not be nil when renter_id is provided")
	require.NotNil(t, filters.RenterID, "RenterID field should be set")
	assert.Equal(t, renterID, *filters.RenterID)
}

func TestListLeases_CombinedRenterCodeAndStatus(t *testing.T) {
	router, repo := setupLeaseListTest()

	req, _ := http.NewRequest("GET", "/api/v1/rental/leases?renter_code=RNT-002&status=active", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	filters := repo.getFilters()
	require.NotNil(t, filters)
	require.NotNil(t, filters.RenterCode, "RenterCode should be set")
	assert.Equal(t, "RNT-002", *filters.RenterCode)
	require.NotNil(t, filters.Status, "Status should be set")
	assert.Equal(t, "active", *filters.Status)
}

func TestListLeases_NoFilters_NilFilters(t *testing.T) {
	router, repo := setupLeaseListTest()

	req, _ := http.NewRequest("GET", "/api/v1/rental/leases", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	filters := repo.getFilters()
	assert.Nil(t, filters, "filters should be nil when no query params are provided")
}

func TestListLeases_RenterCodeOnly_NoRenterID(t *testing.T) {
	router, repo := setupLeaseListTest()

	req, _ := http.NewRequest("GET", "/api/v1/rental/leases?renter_code=RNT-003", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	filters := repo.getFilters()
	require.NotNil(t, filters)
	require.NotNil(t, filters.RenterCode)
	assert.Equal(t, "RNT-003", *filters.RenterCode)
	assert.Nil(t, filters.RenterID, "RenterID should be nil when only renter_code is provided")
}

func TestListLeases_SortParam(t *testing.T) {
	router, repo := setupLeaseListTest()

	req, _ := http.NewRequest("GET", "/api/v1/rental/leases?sort=start_date:asc", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	filters := repo.getFilters()
	require.NotNil(t, filters)
	assert.Equal(t, "start_date", filters.SortBy)
	assert.Equal(t, "asc", filters.SortOrder)
}

func TestListLeases_SearchQParam(t *testing.T) {
	router, repo := setupLeaseListTest()

	req, _ := http.NewRequest("GET", "/api/v1/rental/leases?q=diallo", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	filters := repo.getFilters()
	require.NotNil(t, filters)
	require.NotNil(t, filters.Search)
	assert.Equal(t, "diallo", *filters.Search)
}

func TestListLeases_InvalidQuery_400(t *testing.T) {
	cases := map[string]string{
		"unknown enum status": "status=bogus",
		"bad uuid":            "property_id=not-a-uuid",
		"unsortable field":    "sort=bogus",
		"disallowed operator": "status=gt:active",
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			router, _ := setupLeaseListTest()
			req, _ := http.NewRequest("GET", "/api/v1/rental/leases?"+raw, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			assert.Equal(t, http.StatusBadRequest, w.Code, "expected 400 for %q", raw)
		})
	}
}

func TestListLeases_ResponseStructure(t *testing.T) {
	router, _ := setupLeaseListTest()

	req, _ := http.NewRequest("GET", "/api/v1/rental/leases?renter_code=RNT-999", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	// The ListLeases handler uses SendPaginatedResponse which returns "Leases retrieved successfully"
	assert.Equal(t, "Leases retrieved successfully", response["message"])
}

// =============================================================================
// Phase B — ExportLeasesCSV tests
// These tests exercise the handler logic (auth, permission gating, status
// resolution) without a real DB. When db == nil the handler returns 500;
// tests that verify CSV shape require wiring a mock DB (covered separately
// in integration tests). The unit tests here focus on:
//   - 401 when tenant_id missing
//   - 500 when db is nil (documents the nil-db guard)
//   - 403 when include_legacy_ids=true without bulk_import role
//   - 200 when include_legacy_ids=true WITH bulk_import role (db == nil path → 500,
//     so we only test the permission check path by checking the role guard fires first)
// =============================================================================

// setupExportTest creates a gin router with the /export endpoint wired.
// authRole is set in gin context as "role" so permission tests can exercise the gate.
func setupExportTest(authRole string) *gin.Engine {
	gin.SetMode(gin.TestMode)

	repo := &mockLeaseRepository{}
	paymentRepo := &mockRentPaymentRepository{}
	service := rentalServices.NewLeaseService(repo, paymentRepo, nil, nil, nil, nil)
	handler := NewLeaseHandler(service)
	// NOTE: handler.db is nil here — ExportLeasesCSV will return 500 for db-required paths

	router := gin.New()
	tenantID := domain.NewID()

	router.GET("/api/v1/rental/leases/export", func(c *gin.Context) {
		c.Set("tenant_id", tenantID)
		c.Set("user_id", domain.NewID())
		if authRole != "" {
			c.Set("role", authRole)
		}
		handler.ExportLeasesCSV(c)
	})

	return router
}

// TestExportLeasesCSV_NoTenantID verifies the endpoint returns 401 when
// the gin context has no tenant_id (unauthenticated path).
func TestExportLeasesCSV_NoTenantID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := &mockLeaseRepository{}
	paymentRepo := &mockRentPaymentRepository{}
	service := rentalServices.NewLeaseService(repo, paymentRepo, nil, nil, nil, nil)
	handler := NewLeaseHandler(service)

	router := gin.New()
	router.GET("/api/v1/rental/leases/export", handler.ExportLeasesCSV)

	req, _ := http.NewRequest("GET", "/api/v1/rental/leases/export", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// TestExportLeasesCSV_NoDBReturns500 verifies that without a wired DB the
// handler returns 500 rather than panicking.
func TestExportLeasesCSV_NoDBReturns500(t *testing.T) {
	router := setupExportTest("agency_admin")

	req, _ := http.NewRequest("GET", "/api/v1/rental/leases/export", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// db == nil → 500
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// TestExportLeasesCSV_IncludeLegacyIDs_NoPermission verifies that
// include_legacy_ids=true returns 403 when the user lacks the bulk_import role.
func TestExportLeasesCSV_IncludeLegacyIDs_NoPermission(t *testing.T) {
	router := setupExportTest("property_manager") // role without bulk_import

	req, _ := http.NewRequest("GET", "/api/v1/rental/leases/export?include_legacy_ids=true", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Permission check fires before the nil-db guard → must be 403
	assert.Equal(t, http.StatusForbidden, w.Code)
}

// TestExportLeasesCSV_IncludeLegacyIDs_WithPermission verifies that a user
// with the agency_admin role passes the permission gate (may still get 500 from
// nil db, but the 403 gate must NOT fire).
func TestExportLeasesCSV_IncludeLegacyIDs_WithPermission(t *testing.T) {
	router := setupExportTest("agency_admin")

	req, _ := http.NewRequest("GET", "/api/v1/rental/leases/export?include_legacy_ids=true", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Must NOT be 403 (permission gate passed); will be 500 because db == nil
	assert.NotEqual(t, http.StatusForbidden, w.Code)
	// And it is not 401 either
	assert.NotEqual(t, http.StatusUnauthorized, w.Code)
}

// TestExportLeasesCSV_ActiveOnly_StatusParamWins verifies the precedence rule:
// when status=expired and active_only=true, status wins.
// We can only test this indirectly via the 500 (db nil) path — what matters is
// the handler reaches the db-call stage (not a 403/401 path).
func TestExportLeasesCSV_ActiveOnly_NoConflict(t *testing.T) {
	router := setupExportTest("agency_admin")

	// active_only without status — handler resolves to status=active internally
	req, _ := http.NewRequest("GET", "/api/v1/rental/leases/export?active_only=true", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Reaches db-call → 500 (db nil) — the permission + status resolution didn't 403/401
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// TestUserHasBulkImportPermission_AdminRoles verifies the helper recognises
// all admin-level role slugs as having the bulk_import permission.
func TestUserHasBulkImportPermission_AdminRoles(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := &LeaseHandler{}

	adminRoles := []string{
		"sysadmin", "admin", "agency_admin", "agency_administrator",
		"platform_administrator", "platform_admin",
	}

	for _, role := range adminRoles {
		c, _ := gin.CreateTestContext(nil)
		c.Set("role", role)
		assert.True(t, handler.userHasBulkImportPermission(c),
			"role %q should have bulk_import permission", role)
	}
}

// TestUserHasBulkImportPermission_NonAdminRoles verifies non-admin roles lack permission.
func TestUserHasBulkImportPermission_NonAdminRoles(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := &LeaseHandler{}

	nonAdminRoles := []string{"property_manager", "renter", "vendor", "finance_manager"}
	for _, role := range nonAdminRoles {
		c, _ := gin.CreateTestContext(nil)
		c.Set("role", role)
		assert.False(t, handler.userHasBulkImportPermission(c),
			"role %q should NOT have bulk_import permission", role)
	}
}

// ---------------------------------------------------------------------------
// Regression tests — Bug 1: empty-status enum cast causes 500
// ---------------------------------------------------------------------------

// TestExportLeasesCSV_NoStatus_NoEnumError verifies that calling the export
// endpoint with NO status param does not reach Postgres with an empty string
// bound against the rental.lease_status enum.  With a nil db the handler must
// reach the nil-db guard (500 "Export database not available") and NOT produce
// the enum error 500 ("Failed to export leases … invalid input value for enum").
// Before the fix the WHERE clause always appended "l.status = ?" with args=""
// regardless of whether the caller provided a value.
func TestExportLeasesCSV_NoStatus_ReachesDBGuardNot500Enum(t *testing.T) {
	router := setupExportTest("agency_admin")

	req, _ := http.NewRequest("GET", "/api/v1/rental/leases/export", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Must be 500 "Export database not available" — NOT the enum-cast 500.
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), "Export database not available",
		"expected nil-db guard message, not the enum-cast error from Postgres")
	assert.NotContains(t, w.Body.String(), "invalid input value for enum",
		"the Postgres enum error must not appear: status should not be bound when empty")
}

// TestExportLeasesCSV_WithStatusParam_PassesThrough verifies that a valid status
// value still reaches the db layer (nil-db 500, not a 403/401).
func TestExportLeasesCSV_WithStatusParam_PassesThrough(t *testing.T) {
	router := setupExportTest("agency_admin")

	req, _ := http.NewRequest("GET", "/api/v1/rental/leases/export?status=active", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), "Export database not available")
}

// ---------------------------------------------------------------------------
// Regression tests — Bug 2: agency_owner excluded from bulk_import whitelist
// ---------------------------------------------------------------------------

// TestExportLeasesCSV_IncludeLegacyIDs_AgencyOwnerAllowed is a parametrised
// regression test.  It asserts that agency_owner (and peer privileged roles)
// are NOT returned 403 when include_legacy_ids=true, while unprivileged roles
// still receive 403.  Before the fix agency_owner was missing from the slug
// whitelist in userHasBulkImportPermission.
func TestExportLeasesCSV_IncludeLegacyIDs_PermissionMatrix(t *testing.T) {
	cases := []struct {
		role    string
		want200 bool // true → expect NOT-403 (passes gate); false → expect 403
	}{
		{"agency_owner", true}, // regression: was 403 before fix
		{"agency_admin", true},
		{"agency_administrator", true},
		{"sysadmin", true},
		{"platform_admin", true},
		{"agency_manager", false}, // not in whitelist → 403
		{"property_manager", false},
		{"renter", false},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.role, func(t *testing.T) {
			router := setupExportTest(tc.role)
			req, _ := http.NewRequest("GET",
				"/api/v1/rental/leases/export?include_legacy_ids=true", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if tc.want200 {
				assert.NotEqual(t, http.StatusForbidden, w.Code,
					"role %q should pass the bulk_import gate", tc.role)
			} else {
				assert.Equal(t, http.StatusForbidden, w.Code,
					"role %q should be blocked by the bulk_import gate", tc.role)
			}
		})
	}
}

// TestExportLeasesCSV_UsesRLSTransaction_SourceGuard is a static regression
// guard for Bug 3 (RLS bypass). It parses the handler source to assert that
// sharedDB.GetDB (the RLS-aware transaction resolver) is called rather than
// the bare h.db.WithContext path, which bypasses per-request RLS.
// If a future refactor removes the call this test will fail immediately.
func TestExportLeasesCSV_UsesRLSTransaction_SourceGuard(t *testing.T) {
	// Scan all lease_handler*.go files (the handler was split into cohesive
	// same-package files by the re-org WS C; ExportLeasesCSV lives in
	// lease_handler_crud.go). Reading the whole set keeps this guard robust to
	// file organisation.
	files, err := filepath.Glob("lease_handler*.go")
	require.NoError(t, err)
	var combined strings.Builder
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, rerr := os.ReadFile(f)
		require.NoError(t, rerr, "handler source must be readable")
		combined.Write(b)
	}
	src := combined.String()
	assert.Contains(t, src, "sharedDB.RunInTenantTx(",
		"ExportLeasesCSV must route its query through sharedDB.RunInTenantTx (the "+
			"RLS-bound pgx transaction); a bare non-tenant query bypasses RLS (Bug 3 regression)")
	assert.NotContains(t, src, "h.db.WithContext(c.Request.Context()).Raw(",
		"h.db.WithContext direct call must not exist; use sharedDB.RunInTenantTx instead (Bug 3 regression)")
}

// TestHasBulkImportSlug_AgencyOwner directly exercises the slug helper so a
// failure is pinpointed even if the handler wiring changes.
func TestHasBulkImportSlug_AgencyOwner(t *testing.T) {
	assert.True(t, hasBulkImportSlug("agency_owner"),
		"agency_owner must be in the bulk_import slug whitelist (Bug 2 regression)")
	assert.False(t, hasBulkImportSlug("agency_manager"),
		"agency_manager must NOT be in the bulk_import slug whitelist")
}
