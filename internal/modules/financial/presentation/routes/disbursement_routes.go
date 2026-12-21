package routes

import (
	"github.com/gin-gonic/gin"

	authServices "maagi/internal/modules/auth/application/services"
	authMiddleware "maagi/internal/modules/auth/interfaces/http/middleware"
	"maagi/internal/modules/financial/presentation/handlers"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// SetupDisbursementRoutes wires the Phase 1 disbursement endpoints.
//
//	POST   /api/v1/disbursements               — DisbursementHandler.Create
//	GET    /api/v1/disbursements               — DisbursementHandler.List
//	GET    /api/v1/disbursements/kpis          — DisbursementHandler.GetKPIs
//	GET    /api/v1/disbursements/cleared-funds — DisbursementHandler.GetClearedFunds (F2b-B)
//	GET    /api/v1/disbursements/:id           — DisbursementHandler.GetByID
//	PATCH  /api/v1/disbursements/:id           — DisbursementHandler.Patch
//	GET    /api/v1/disbursements/:id/payments  — DisbursementHandler.ListPayments
//	POST   /api/v1/disbursements/:id/payments  — DisbursementHandler.CreatePayment
//
// NOTE: /kpis and /cleared-funds must be registered BEFORE /:id to avoid Gin
// routing ambiguity.
// Called by FinancialModule.RegisterRoutes.
func SetupDisbursementRoutes(
	r *gin.Engine,
	disbursementHandler *handlers.DisbursementHandler,
	authService *authServices.AuthService,
	authzService *authServices.AuthorizationService,
) {
	if disbursementHandler == nil {
		return
	}

	authMiddle := authMiddleware.NewAuthMiddleware(authService, authzService)
	api := r.Group("/api/v1")
	api.Use(authMiddle.RequireAuth())
	api.Use(sharedMiddleware.TenantContextMiddleware())
	api.Use(sharedMiddleware.DataAccessMiddleware())

	disbursementRoutes := api.Group("/disbursements")
	{
		// Static sub-paths BEFORE /:id (Gin static-before-dynamic rule).
		disbursementRoutes.GET("/kpis", authMiddle.RequirePermission("financial", "read"), disbursementHandler.GetKPIs)

		// F2b-B observability surface: derived per-owner cleared-funds
		// balance. Gated by agency_financials:view — the owner-financial
		// read slug used by the shared statements endpoints (see
		// internal/shared/statements/http/routes.go) — rather than
		// financial:read, since this surfaces an owner-specific balance.
		disbursementRoutes.GET("/cleared-funds", authMiddle.RequirePermission("agency_financials", "view"), disbursementHandler.GetClearedFunds)

		// Collection operations
		// Financial access matrix: preparing a payout requires disbursements:prepare
		// (aligns the API with the Payment Center nav gate); the approve/mark-paid
		// transition on PATCH stays financial:update pending the approval-authority
		// capability.
		disbursementRoutes.POST("", authMiddle.RequirePermission("disbursements", "prepare"), disbursementHandler.Create)
		disbursementRoutes.GET("", authMiddle.RequirePermission("financial", "read"), disbursementHandler.List)

		// Single-resource operations
		disbursementRoutes.GET("/:id", authMiddle.RequirePermission("financial", "read"), disbursementHandler.GetByID)
		disbursementRoutes.PATCH("/:id", authMiddle.RequirePermission("financial", "update"), disbursementHandler.Patch)
		// Payments that settle a payout (one or several); recording one moves
		// money like mark_deposited does, so it takes the same permission.
		disbursementRoutes.GET("/:id/payments", authMiddle.RequirePermission("financial", "read"), disbursementHandler.ListPayments)
		disbursementRoutes.POST("/:id/payments", authMiddle.RequirePermission("financial", "update"), disbursementHandler.CreatePayment)
	}
}

// SetupPartyAccountRoutes wires the Phase 1 payment destination endpoints.
//
//	POST   /api/v1/payment-destinations              — PartyAccountHandler.Create
//	GET    /api/v1/payment-destinations              — PartyAccountHandler.List
//	GET    /api/v1/payment-destinations/:id          — PartyAccountHandler.GetByID
//	PATCH  /api/v1/payment-destinations/:id          — PartyAccountHandler.Update
//	GET    /api/v1/payment-destinations/:id/history  — PartyAccountHandler.History
//	GET    /api/v1/payment-destinations/:id/details  — PartyAccountHandler.Details
//	POST   /api/v1/payment-destinations/:id/verify   — PartyAccountHandler.Verify
//	DELETE /api/v1/payment-destinations/:id          — PartyAccountHandler.SoftDelete
//
// NOTE: /:id/verify sub-paths are registered automatically under /:id
// by Gin's router; no static-before-dynamic issue here since /verify is
// nested under the /:id param group.
// Called by FinancialModule.RegisterRoutes.
func SetupPartyAccountRoutes(
	r *gin.Engine,
	destinationHandler *handlers.PartyAccountHandler,
	authService *authServices.AuthService,
	authzService *authServices.AuthorizationService,
) {
	if destinationHandler == nil {
		return
	}

	authMiddle := authMiddleware.NewAuthMiddleware(authService, authzService)
	api := r.Group("/api/v1")
	api.Use(authMiddle.RequireAuth())
	api.Use(sharedMiddleware.TenantContextMiddleware())
	api.Use(sharedMiddleware.DataAccessMiddleware())

	destRoutes := api.Group("/payment-destinations")
	{
		// Collection operations
		destRoutes.POST("", authMiddle.RequirePermission("financial", "create"), destinationHandler.Create)
		destRoutes.GET("", authMiddle.RequirePermission("financial", "read"), destinationHandler.List)

		// Single-resource operations
		destRoutes.GET("/:id", authMiddle.RequirePermission("financial", "read"), destinationHandler.GetByID)
		// What a collection account received (to reconcile with its statement).
		destRoutes.GET("/:id/payments", authMiddle.RequirePermission("financial", "read"), destinationHandler.ListPayments)
		// Who changed the account, when, and what.
		destRoutes.GET("/:id/history", authMiddle.RequirePermission("financial", "read"), destinationHandler.History)
		// The full account numbers (masked everywhere else); each read is
		// recorded in the history. Same permission as editing the account.
		destRoutes.GET("/:id/details", authMiddle.RequirePermission("financial", "update"), destinationHandler.Details)
		// Canonical: partial update + verify transition via {"action":...}.
		destRoutes.PATCH("/:id", authMiddle.RequirePermission("financial", "update"), destinationHandler.Patch)
		destRoutes.DELETE("/:id", authMiddle.RequirePermission("financial", "delete"), destinationHandler.SoftDelete)

		// Deprecated action-verb POST (API item 6) — successor PATCH /payment-destinations/:id.
		destRoutes.POST("/:id/verify", authMiddle.RequirePermission("financial", "update"), financialActionDeprecation("payment-destinations", "verify"), destinationHandler.Verify)
	}
}

// SetupReviewRoutes wires the review bucket: imported statement lines that
// can't be placed yet. Reading needs financial:read; sorting a line out needs
// financial:review_decide (finance_manager via financial:*, agency_owner and
// agency_admin explicitly). Lines come only from imports.
//
//	GET   /api/v1/financial/review-items
//	PATCH /api/v1/financial/review-items/:id   { action: decide }
func SetupReviewRoutes(
	r *gin.Engine,
	reviewHandler *handlers.ReviewHandler,
	authService *authServices.AuthService,
	authzService *authServices.AuthorizationService,
) {
	if reviewHandler == nil {
		return
	}
	authMiddle := authMiddleware.NewAuthMiddleware(authService, authzService)
	api := r.Group("/api/v1")
	api.Use(authMiddle.RequireAuth())
	api.Use(sharedMiddleware.TenantContextMiddleware())
	api.Use(sharedMiddleware.DataAccessMiddleware())

	review := api.Group("/financial/review-items")
	review.GET("", authMiddle.RequirePermission("financial", "read"), reviewHandler.List)
	review.PATCH("/:id", authMiddle.RequirePermission("financial", "review_decide"), reviewHandler.Patch)
}
