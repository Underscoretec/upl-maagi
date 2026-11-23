package middleware

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// ModuleChecker is the narrow port RequireModule depends on. The shared
// EntitlementService (internal/shared/application/services) satisfies it; the
// middleware takes the interface, not the concrete service, so the presentation
// layer stays free of the application/infrastructure wiring and the guard is
// unit-testable with a fake.
type ModuleChecker interface {
	// ModuleEnabled reports whether moduleCode is enabled for the tenant's plan.
	ModuleEnabled(ctx context.Context, tenantID domain.ID, moduleCode string) (bool, error)
}

// RequireModule returns a gin middleware that admits a request only when the
// caller's tenant is on a plan that enables moduleCode (see config.plan_modules,
// enforced per-plan by the subscription-plans design). It must run AFTER the auth
// / tenant-context middleware so tenant_id is present in the gin context.
//
// Responses carry a stable error code (backend returns codes, the frontend
// localizes — see feedback_backend_error_codes_not_i18n):
//   - 401 entitlement.tenant_context_missing — no resolvable tenant on the request
//   - 403 entitlement.module_disabled        — tenant's plan does not include the module
//   - 500 entitlement.check_failed           — the entitlement lookup itself errored
//
// If checker is nil the middleware is a no-op pass-through: a route stays open
// rather than being hard-closed by a wiring gap (fail-open is intentional here —
// module gating is an entitlement boundary, not a security boundary; RBAC still
// enforces permissions on the same routes).
func RequireModule(checker ModuleChecker, moduleCode string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if checker == nil {
			c.Next()
			return
		}

		tenantID, ok := tenantIDForModuleCheck(c)
		if !ok {
			presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized,
				"entitlement.tenant_context_missing", "Tenant context is required.", nil)
			c.Abort()
			return
		}

		enabled, err := checker.ModuleEnabled(c.Request.Context(), tenantID, moduleCode)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError,
				"entitlement.check_failed", "Could not verify plan entitlements.", err)
			c.Abort()
			return
		}
		if !enabled {
			presentation.SendErrorResponseWithCode(c, http.StatusForbidden,
				"entitlement.module_disabled", "This feature is not included in your plan.", nil)
			c.Abort()
			return
		}

		c.Next()
	}
}

// tenantIDForModuleCheck reads tenant_id from the gin context, accepting either a
// domain.ID or a string (both shapes are set across the middleware stack). Mirrors
// the tenant-extraction helpers in the ocr/statements handlers.
func tenantIDForModuleCheck(c *gin.Context) (domain.ID, bool) {
	raw, exists := c.Get("tenant_id")
	if !exists {
		return domain.ID{}, false
	}
	switch v := raw.(type) {
	case domain.ID:
		return v, true
	case string:
		id, err := domain.ParseID(v)
		if err != nil {
			return domain.ID{}, false
		}
		return id, true
	}
	return domain.ID{}, false
}
