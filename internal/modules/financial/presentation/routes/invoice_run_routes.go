package routes

import (
	"github.com/gin-gonic/gin"

	authServices "maagi/internal/modules/auth/application/services"
	authMiddleware "maagi/internal/modules/auth/interfaces/http/middleware"
	"maagi/internal/modules/financial/presentation/handlers"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// SetupInvoiceRunRoutes registers the admin force-run endpoint
// POST /api/v1/invoices/runs (idempotent renter-invoice generation for a period,
// whole tenant or a single renter). No-op when handler is nil.
func SetupInvoiceRunRoutes(
	r *gin.Engine,
	handler *handlers.InvoiceRunHandler,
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

	g := api.Group("/invoices")
	// Force-run is finance-admin config/operation — gate with financial:create
	// (same permission as creating invoices; external roles don't hold it).
	g.POST("/runs", authMiddle.RequirePermission("financial", "create"), handler.CreateRun)
}
