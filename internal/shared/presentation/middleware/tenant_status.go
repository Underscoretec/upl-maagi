package middleware

import "context"

// TenantStatusChecker looks up tenant status for middleware enforcement.
// Implemented by tenant_status_cache in the tenant module.
type TenantStatusChecker interface {
	GetStatus(ctx context.Context, tenantID string) (string, error)
	Invalidate(tenantID string)
}

// tenantStatusChecker is the package-level checker used by TenantContextMiddleware.
// Set via SetTenantStatusChecker() during application startup.
var tenantStatusChecker TenantStatusChecker

// SetTenantStatusChecker registers the tenant status checker for use by
// TenantContextMiddleware. Must be called during application startup before
// any HTTP requests are served.
func SetTenantStatusChecker(checker TenantStatusChecker) {
	tenantStatusChecker = checker
}
