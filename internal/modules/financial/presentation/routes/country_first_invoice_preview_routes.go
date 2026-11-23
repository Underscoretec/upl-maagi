package routes

import (
	"github.com/gin-gonic/gin"

	authServices "maagi/internal/modules/auth/application/services"
	authMiddleware "maagi/internal/modules/auth/interfaces/http/middleware"
	"maagi/internal/modules/financial/presentation/handlers"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// SetupCountryFirstInvoicePreviewRoutes registers the platform-admin country first-invoice simulator at
// GET /api/v1/admin/config/countries/:code/first-invoice. No-op when handler is nil.
//
// SystemAdminOnly, NOT tenant-scoped: it composes from a country's L0→L1 config (global
// config.country_profiles reference data), so it applies RequireAuth + SystemAdminOnlyMiddleware ONLY —
// no TenantContext/DataAccess middleware (there is no tenant). The `:code` param name matches the
// existing /admin/config/countries/:code group so `/first-invoice` is just another static child (no
// route conflict), even though it is registered here (Financial) rather than in the tenant config routes.
func SetupCountryFirstInvoicePreviewRoutes(
	r *gin.Engine,
	handler *handlers.CountryFirstInvoicePreviewHandler,
	authService *authServices.AuthService,
	authzService *authServices.AuthorizationService,
) {
	if handler == nil {
		return
	}
	authMiddle := authMiddleware.NewAuthMiddleware(authService, authzService)
	admin := r.Group("/api/v1/admin")
	admin.Use(authMiddle.RequireAuth())
	admin.Use(sharedMiddleware.SystemAdminOnlyMiddleware())

	admin.GET("/config/countries/:code/first-invoice", handler.Preview)
}
