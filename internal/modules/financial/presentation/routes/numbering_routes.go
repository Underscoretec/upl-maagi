package routes

import (
	"github.com/gin-gonic/gin"

	authServices "maagi/internal/modules/auth/application/services"
	authMiddleware "maagi/internal/modules/auth/interfaces/http/middleware"
	"maagi/internal/modules/financial/presentation/handlers"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// SetupNumberingRoutes registers the generic, document-type-keyed numbering
// settings endpoints under /api/v1/numbering/:documentType (e.g.
// /api/v1/numbering/invoice). No-op when handler is nil.
func SetupNumberingRoutes(
	r *gin.Engine,
	handler *handlers.NumberingHandler,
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

	g := api.Group("/numbering/:documentType")
	g.GET("", handler.GetActiveScheme)
	// Document-numbering scheme changes are finance-admin config. Gate the writes
	// with the existing financial:update permission — finance-capable agency roles
	// hold it; external roles (owner/renter/vendor) and non-finance staff do not.
	// Reads (active scheme, history, preview dry-run) stay broadly readable. WS F /
	// permission-matrix.md P1 hardening.
	g.PUT("", authMiddle.RequirePermission("financial", "update"), handler.UpdateScheme)
	g.GET("/history", handler.GetSchemeHistory)
	g.POST("/preview", handler.PreviewScheme)
	g.POST("/confirm", authMiddle.RequirePermission("financial", "update"), handler.ConfirmScheme)
}
