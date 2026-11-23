package routes

import (
	"github.com/gin-gonic/gin"

	authServices "maagi/internal/modules/auth/application/services"
	authMiddleware "maagi/internal/modules/auth/interfaces/http/middleware"
	"maagi/internal/modules/financial/presentation/handlers"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// SetupInvoiceReconcileRoutes registers the agency-admin import↔schedule
// reconciliation endpoints (P0.3). The reconciliation RUN is the resource (a
// noun collection), not an action verb on /invoices:
//
//	POST /api/v1/invoices/reconciliations      → create a reconciliation run
//	GET  /api/v1/invoices/reconciliations/:id  → run status + report
//
// Tenant-scoped (tenant from JWT) and gated AgencyAdminOnly — reconciliation is a
// heavy migration operation (recognizes owner payouts/commission, drains credit),
// so it is restricted to the agency administrator, not every finance role. No-op
// when handler is nil.
func SetupInvoiceReconcileRoutes(
	r *gin.Engine,
	handler *handlers.InvoiceReconcileHandler,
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
	g.POST("/reconciliations", sharedMiddleware.AgencyAdminOnlyMiddleware(), handler.CreateReconcile)
	g.GET("/reconciliations/:id", sharedMiddleware.AgencyAdminOnlyMiddleware(), handler.GetReconcile)
}
