package routes

import (
	"github.com/gin-gonic/gin"

	authServices "maagi/internal/modules/auth/application/services"
	authMiddleware "maagi/internal/modules/auth/interfaces/http/middleware"
	"maagi/internal/modules/financial/presentation/handlers"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// SetupCommissionRuleRoutes registers the agency commission-override authoring
// endpoints (financial.commission_rules):
//
//	POST   /api/v1/commission-rules            → create an override
//	GET    /api/v1/commission-rules            → list (scope, scope_id, kind, include_expired)
//	GET    /api/v1/commission-rules/effective  → preview the rule a lease would resolve
//	GET    /api/v1/commission-rules/:id        → get one
//	PATCH  /api/v1/commission-rules/:id         → update mutable fields (or expire via effective_to)
//	DELETE /api/v1/commission-rules/:id        → delete
//
// Tenant-scoped (tenant from JWT). Agency staff set the commission of the leases,
// units, properties and engagements they manage: reading needs leases:read or
// commissions:read, writing leases:write or commissions:write. The agency default
// (scope "tenant") is tenant configuration: the handler restricts writing it to
// the agency administrator. No-op when handler is nil.
func SetupCommissionRuleRoutes(
	r *gin.Engine,
	handler *handlers.CommissionRuleHandler,
	authService *authServices.AuthService,
	authzService *authServices.AuthorizationService,
) {
	if handler == nil {
		return
	}

	authMiddle := authMiddleware.NewAuthMiddleware(authService, authzService)
	api := r.Group("/api/v1")
	api.Use(authMiddle.RequireAuth())
	api.Use(sharedMiddleware.TenantContextMiddleware())
	api.Use(sharedMiddleware.DataAccessMiddleware())

	canRead := authMiddle.RequireAnyPermission(
		authMiddleware.PermissionPair{Resource: "leases", Action: "read"},
		authMiddleware.PermissionPair{Resource: "commissions", Action: "read"},
	)
	canWrite := authMiddle.RequireAnyPermission(
		authMiddleware.PermissionPair{Resource: "leases", Action: "write"},
		authMiddleware.PermissionPair{Resource: "commissions", Action: "write"},
	)

	g := api.Group("/commission-rules")
	g.POST("", canWrite, handler.Create)
	g.GET("", canRead, handler.List)
	g.GET("/effective", canRead, handler.Effective)
	g.GET("/:id", canRead, handler.Get)
	g.PATCH("/:id", canWrite, handler.Update)
	g.DELETE("/:id", canWrite, handler.Delete)
}
