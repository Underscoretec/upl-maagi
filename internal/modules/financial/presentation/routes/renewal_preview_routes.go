package routes

import (
	"github.com/gin-gonic/gin"

	authServices "maagi/internal/modules/auth/application/services"
	authMiddleware "maagi/internal/modules/auth/interfaces/http/middleware"
	"maagi/internal/modules/financial/presentation/handlers"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// SetupRenewalPreviewRoutes registers the read-only renewal simulator at
// GET /api/v1/config/renewal (noun resource under the config namespace; rent optional → rules-only
// when omitted, computed when supplied). Read-gated by financial:read — reads only, persists nothing.
func SetupRenewalPreviewRoutes(
	r *gin.Engine,
	handler *handlers.RenewalPreviewHandler,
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

	// API-namespace migration: /config/renewal → /settings/config/renewal.
	api.GET("/settings/config/renewal",
		authMiddle.RequirePermission("financial", "read"), handler.Preview)
}
