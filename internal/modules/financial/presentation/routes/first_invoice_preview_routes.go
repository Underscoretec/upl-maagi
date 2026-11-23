package routes

import (
	"github.com/gin-gonic/gin"

	authServices "maagi/internal/modules/auth/application/services"
	authMiddleware "maagi/internal/modules/auth/interfaces/http/middleware"
	"maagi/internal/modules/financial/presentation/handlers"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// SetupFirstInvoicePreviewRoutes registers the read-only first-invoice simulator at
// GET /api/v1/config/first-invoice (noun resource under the config namespace; rent is an optional
// query param → rules-only when omitted, computed when supplied). No-op when handler is nil.
// Read-gated by financial:read (the simulator reveals the tenant's billing config) — reads only,
// composes nothing persistent.
func SetupFirstInvoicePreviewRoutes(
	r *gin.Engine,
	handler *handlers.FirstInvoicePreviewHandler,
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

	// API-namespace migration: /config/first-invoice → /settings/config/first-invoice
	// (tenant self-service config simulator; moves with the rest of /config).
	// Agents creating a lease (leases:create, no financial:read) need the live proforma preview too.
	api.GET("/settings/config/first-invoice",
		authMiddle.RequireAnyPermission(
			authMiddleware.PermissionPair{Resource: "financial", Action: "read"},
			authMiddleware.PermissionPair{Resource: "leases", Action: "create"},
		), handler.Preview)
}
