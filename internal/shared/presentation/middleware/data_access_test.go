package middleware

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestIsAgencyAdmin(t *testing.T) {
	tests := []struct {
		name     string
		roles    []string
		expected bool
	}{
		{
			name:     "matches display name Agency Administrator",
			roles:    []string{"Agency Administrator"},
			expected: true,
		},
		{
			name:     "matches slug agency_admin",
			roles:    []string{"agency_admin"},
			expected: true,
		},
		{
			name:     "matches Agency Admin variant",
			roles:    []string{"Agency Admin"},
			expected: true,
		},
		{
			name:     "matches when both name and slug present",
			roles:    []string{"Agency Administrator", "agency_admin"},
			expected: true,
		},
		{
			name:     "no match for unrelated role",
			roles:    []string{"Property Manager"},
			expected: false,
		},
		{
			name:     "no match for empty roles",
			roles:    []string{},
			expected: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := isAgencyAdmin(tc.roles)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestIsSystemAdmin(t *testing.T) {
	tests := []struct {
		name     string
		roles    []string
		expected bool
	}{
		{
			name:     "matches Platform Administrator",
			roles:    []string{"Platform Administrator"},
			expected: true,
		},
		{
			name:     "matches platform_administrator slug",
			roles:    []string{"platform_administrator"},
			expected: true,
		},
		{
			name:     "matches System Admin",
			roles:    []string{"System Admin"},
			expected: true,
		},
		{
			name:     "matches system_admin slug",
			roles:    []string{"system_admin"},
			expected: true,
		},
		{
			name:     "no match for Agency Administrator",
			roles:    []string{"Agency Administrator"},
			expected: false,
		},
		{
			name:     "no match for empty roles",
			roles:    []string{},
			expected: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := isSystemAdmin(tc.roles)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestIsFinancialManager(t *testing.T) {
	tests := []struct {
		name     string
		roles    []string
		expected bool
	}{
		{
			name:     "matches Agency Financial Manager",
			roles:    []string{"Agency Financial Manager"},
			expected: true,
		},
		{
			name:     "matches Financial Manager",
			roles:    []string{"Financial Manager"},
			expected: true,
		},
		{
			name:     "matches financial_manager slug",
			roles:    []string{"financial_manager"},
			expected: true,
		},
		{
			name:     "no match for Agency Administrator",
			roles:    []string{"Agency Administrator"},
			expected: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := isFinancialManager(tc.roles)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestIsPropertyManager(t *testing.T) {
	tests := []struct {
		name     string
		roles    []string
		expected bool
	}{
		{
			name:     "matches Agency Property Manager",
			roles:    []string{"Agency Property Manager"},
			expected: true,
		},
		{
			name:     "matches Property Manager",
			roles:    []string{"Property Manager"},
			expected: true,
		},
		{
			name:     "matches property_manager slug",
			roles:    []string{"property_manager"},
			expected: true,
		},
		{
			name:     "no match for Agency Administrator",
			roles:    []string{"Agency Administrator"},
			expected: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := isPropertyManager(tc.roles)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestIsPropertyOwner(t *testing.T) {
	tests := []struct {
		name     string
		roles    []string
		expected bool
	}{
		{
			name:     "matches Property Owner",
			roles:    []string{"Property Owner"},
			expected: true,
		},
		{
			name:     "matches owner slug",
			roles:    []string{"owner"},
			expected: true,
		},
		{
			name:     "no match for Agency Administrator",
			roles:    []string{"Agency Administrator"},
			expected: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := isPropertyOwner(tc.roles)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestIsTenant(t *testing.T) {
	tests := []struct {
		name     string
		roles    []string
		expected bool
	}{
		{
			name:     "matches Tenant",
			roles:    []string{"Tenant"},
			expected: true,
		},
		{
			name:     "matches Renter",
			roles:    []string{"Renter"},
			expected: true,
		},
		{
			name:     "matches tenant slug",
			roles:    []string{"tenant"},
			expected: true,
		},
		{
			name:     "matches renter slug",
			roles:    []string{"renter"},
			expected: true,
		},
		{
			name:     "no match for Agency Administrator",
			roles:    []string{"Agency Administrator"},
			expected: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := isTenant(tc.roles)
			assert.Equal(t, tc.expected, result)
		})
	}
}

// TestRoleMatchingWithJWTValues validates that the is*() functions
// correctly match role strings as they would appear in JWT tokens
// (both display names and slugs).
func TestRoleMatchingWithJWTValues(t *testing.T) {
	// Simulate JWT roles containing both name and slug (as our fix produces)
	agencyAdminJWTRoles := []string{"Agency Administrator", "agency_admin"}
	platformAdminJWTRoles := []string{"Platform Administrator", "platform_administrator"}
	financialManagerJWTRoles := []string{"Agency Financial Manager", "financial_manager"}
	propertyManagerJWTRoles := []string{"Agency Property Manager", "property_manager"}
	ownerJWTRoles := []string{"Property Owner", "owner"}
	renterJWTRoles := []string{"Renter", "renter"}

	// Agency Admin should match isAgencyAdmin but NOT other role checks
	assert.True(t, isAgencyAdmin(agencyAdminJWTRoles), "agency admin JWT roles should match isAgencyAdmin")
	assert.False(t, isSystemAdmin(agencyAdminJWTRoles), "agency admin should not match isSystemAdmin")
	assert.False(t, isFinancialManager(agencyAdminJWTRoles), "agency admin should not match isFinancialManager")
	assert.False(t, isPropertyManager(agencyAdminJWTRoles), "agency admin should not match isPropertyManager")
	assert.False(t, isPropertyOwner(agencyAdminJWTRoles), "agency admin should not match isPropertyOwner")
	assert.False(t, isTenant(agencyAdminJWTRoles), "agency admin should not match isTenant")

	// Platform Admin should match isSystemAdmin but NOT isAgencyAdmin
	assert.True(t, isSystemAdmin(platformAdminJWTRoles), "platform admin JWT roles should match isSystemAdmin")
	assert.False(t, isAgencyAdmin(platformAdminJWTRoles), "platform admin should not match isAgencyAdmin")

	// Financial Manager
	assert.True(t, isFinancialManager(financialManagerJWTRoles), "financial manager JWT roles should match")
	assert.False(t, isAgencyAdmin(financialManagerJWTRoles), "financial manager should not match isAgencyAdmin")

	// Property Manager
	assert.True(t, isPropertyManager(propertyManagerJWTRoles), "property manager JWT roles should match")
	assert.False(t, isAgencyAdmin(propertyManagerJWTRoles), "property manager should not match isAgencyAdmin")

	// Owner
	assert.True(t, isPropertyOwner(ownerJWTRoles), "owner JWT roles should match")
	assert.False(t, isAgencyAdmin(ownerJWTRoles), "owner should not match isAgencyAdmin")

	// Renter
	assert.True(t, isTenant(renterJWTRoles), "renter JWT roles should match")
	assert.False(t, isAgencyAdmin(renterJWTRoles), "renter should not match isAgencyAdmin")
}

// AgencyAdminOnlyMiddleware must work on auth-only chains (no DataAccessMiddleware → no "user_roles"),
// resolving the raw roles/role claims — the fix for gating /tenants/current/subscription (C2 follow-up).
func TestAgencyAdminOnlyMiddleware_RolesFallback(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cases := []struct {
		name string
		set  func(*gin.Context)
		want int
	}{
		{"user_roles present (DataAccess chain)", func(c *gin.Context) { c.Set("user_roles", []string{"agency_admin"}) }, 200},
		{"raw roles []string (auth-only chain)", func(c *gin.Context) { c.Set("roles", []string{"Agency Administrator"}) }, 200},
		{"raw roles []interface{}", func(c *gin.Context) { c.Set("roles", []interface{}{"agency_admin"}) }, 200},
		{"single role string", func(c *gin.Context) { c.Set("role", "Agency Admin") }, 200},
		{"non-admin role", func(c *gin.Context) { c.Set("roles", []string{"renter"}) }, 403},
		{"no roles at all", func(c *gin.Context) {}, 403},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest("PUT", "/x", nil)
			tc.set(c)
			called := false
			AgencyAdminOnlyMiddleware()(c)
			if !c.IsAborted() {
				called = true
			}
			if tc.want == 200 {
				assert.True(t, called, "should pass through for %s", tc.name)
			} else {
				assert.Equal(t, 403, w.Code, "should 403 for %s", tc.name)
			}
		})
	}
}
