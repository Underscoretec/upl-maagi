package http

import (
	"maagi/internal/modules/owner/interfaces/http/handlers"

	"github.com/gin-gonic/gin"
)

// SetupOwnerRoutes registers all owner module routes
func SetupOwnerRoutes(
	r *gin.Engine,
	ownerFinancialHandler *handlers.OwnerFinancialHandler,
	ownerGroupHandler *handlers.OwnerGroupHandler,
	authMiddleware gin.HandlerFunc,
	auditMiddleware gin.HandlerFunc,
) {
	api := r.Group("/api/v1")

	// Apply authentication middleware to all owner routes
	protected := api.Group("/owners")
	protected.Use(authMiddleware)
	protected.Use(auditMiddleware)
	{
		// ========== Owner Group Operations ==========
		// Nested under /owners/groups to follow resource hierarchy
		protected.POST("/groups", ownerGroupHandler.CreateGroup)
		protected.GET("/groups", ownerGroupHandler.ListGroups)
		protected.GET("/groups/:id", ownerGroupHandler.GetGroup)
		protected.PUT("/groups/:id", ownerGroupHandler.UpdateGroup)
		protected.DELETE("/groups/:id", ownerGroupHandler.ArchiveGroup)
		protected.POST("/groups/:id/members", ownerGroupHandler.AddMembers)
		protected.DELETE("/groups/:id/members/:owner_id", ownerGroupHandler.RemoveMember)

		// ========== Statement Operations ==========

		// Owner-specific statement endpoints
		protected.POST("/:owner_id/statements", ownerFinancialHandler.GenerateStatement)
		protected.GET("/:owner_id/statements", ownerFinancialHandler.ListStatements)
		protected.GET("/:owner_id/statements/:statement_id", ownerFinancialHandler.GetStatement)
		protected.POST("/:owner_id/statements/:statement_id/send", ownerFinancialHandler.SendStatement)

		// ========== Financial Operations ==========

		// Rental income, expenses, and adjustments
		protected.POST("/:owner_id/statements/:statement_id/rental-income", ownerFinancialHandler.RecordRentalIncome)
		protected.POST("/:owner_id/statements/:statement_id/expenses", ownerFinancialHandler.RecordExpense)
		protected.POST("/:owner_id/statements/:statement_id/adjustments", ownerFinancialHandler.RecordAdjustment)

		// Approval endpoints (not nested under owner_id since expense/adjustment IDs are unique)
		protected.PUT("/expenses/:expense_id/approve", ownerFinancialHandler.ApproveExpense)
		protected.PUT("/adjustments/:adjustment_id/approve", ownerFinancialHandler.ApproveAdjustment)

		// ========== Payment Operations ==========

		// Payment wave processing (tenant-wide operation)
		protected.POST("/payment-waves/process", ownerFinancialHandler.ProcessPaymentWave)
		protected.GET("/payment-waves/schedule", ownerFinancialHandler.GetPaymentWaveSchedule)

		// Transfer orders (tenant-wide operation)
		protected.POST("/transfer-orders", ownerFinancialHandler.CreateTransferOrders)

		// Owner-specific payment schedule
		protected.GET("/:owner_id/payment-schedule", ownerFinancialHandler.GetOwnerPaymentSchedule)
		protected.PUT("/:owner_id/payment-schedule", ownerFinancialHandler.UpdateOwnerPaymentSchedule)

		// ========== Reporting Operations ==========

		// Owner-specific financial reporting
		protected.GET("/:owner_id/balance", ownerFinancialHandler.GetOwnerBalance)
		protected.GET("/:owner_id/financial-summary", ownerFinancialHandler.GetOwnerFinancialSummary)

		// Tenant-wide pending statements
		protected.GET("/pending-statements", ownerFinancialHandler.GetPendingStatements)
		protected.GET("/financial-dashboard", ownerFinancialHandler.GetFinancialDashboard)
	}
}
