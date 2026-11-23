package routes

import (
	"github.com/gin-gonic/gin"

	"maagi/internal/modules/owner/interfaces/http/handlers"
	"maagi/internal/shared/presentation/middleware"
)

// SetupOwnerPortalRoutes sets up all owner portal routes using the /me pattern
// These endpoints are specifically designed for the Owner Portal UI and enforce
// privacy boundaries as defined in docs/proposals/owner/CLARIFICATIONS.md
// Following Pattern B: Handler is passed as parameter (created by OwnerModule)
func SetupOwnerPortalRoutes(r *gin.Engine, portalHandler *handlers.OwnerPortalHandler) {
	setupOwnerPortalRoutesInternal(r, portalHandler, true)
}

// SetupOwnerPortalRoutesWithoutAuth sets up owner portal routes without authentication middleware (for testing)
func SetupOwnerPortalRoutesWithoutAuth(r *gin.Engine, portalHandler *handlers.OwnerPortalHandler) {
	setupOwnerPortalRoutesInternal(r, portalHandler, false)
}

// setupOwnerPortalRoutesInternal is the internal implementation that handles both scenarios
func setupOwnerPortalRoutesInternal(r *gin.Engine, portalHandler *handlers.OwnerPortalHandler, withAuth bool) {
	// Handler is now passed as parameter - no duplication!

	// Apply authentication middleware to all owner portal routes
	api := r.Group("/api/v1")
	if withAuth {
		api.Use(middleware.AuthMiddleware())
		api.Use(middleware.TenantContextMiddleware())
		api.Use(middleware.DataAccessMiddleware())
	}

	// Owner Portal routes using /me pattern
	// All routes automatically use the authenticated owner's ID from JWT token
	ownerPortal := api.Group("/owners/me")
	{
		// ========== Home Dashboard Endpoint ==========
		// Aggregated dashboard data for owner portal landing page
		ownerPortal.GET("/home", portalHandler.GetOwnerHomeDashboard)

		// ========== Property Endpoints ==========
		// Properties owned by the authenticated owner with lease and agreement information
		ownerPortal.GET("/properties", portalHandler.GetMyProperties)

		// ========== Financial Endpoints ==========
		// Financial balance, summaries, and statements for the authenticated owner
		ownerPortal.GET("/financial/balance", portalHandler.GetMyFinancialBalance)
		ownerPortal.GET("/financial/summary", portalHandler.GetMyFinancialSummary)
		ownerPortal.GET("/financial/statements", portalHandler.GetMyStatements)

		// ========== F4 Statement Endpoints ==========
		// /me/statements/preview must be registered before /me/statements to avoid
		// the Gin router treating "preview" as a dynamic segment.
		ownerPortal.GET("/statements/preview", portalHandler.GetMyStatementPreview)
		ownerPortal.GET("/statements/:statement_id/pdf", portalHandler.GetMyStatementPDF)
		ownerPortal.GET("/statements", portalHandler.GetMyStatementList)

		// ========== Payment Status Endpoints ==========
		// Privacy: Tenant names sanitized to "First L." format
		ownerPortal.GET("/payments", portalHandler.GetMyPayments)
		ownerPortal.GET("/payments/overdue", portalHandler.GetMyOverduePayments)

		// ========== Legal Document Endpoints ==========
		// Access to owner's legal documents (agreements, leases, inspections, etc.)
		ownerPortal.GET("/documents", portalHandler.GetMyDocuments)
		ownerPortal.GET("/documents/search", portalHandler.SearchMyDocuments) // Query param: ?q=search_term

		// ========== Message Endpoints ==========
		// Communication with agency only (NO direct tenant contact)
		// Enforces privacy boundary: owners can only message agency managers
		ownerPortal.GET("/messages", portalHandler.GetMyMessages)
		ownerPortal.POST("/messages", portalHandler.SendMessage) // Send message to agency
		ownerPortal.PUT("/messages/:id/read", portalHandler.MarkMessageAsRead)
		ownerPortal.GET("/messages/unread-count", portalHandler.GetUnreadMessageCount)
		ownerPortal.GET("/messages/threads/:parent_id", portalHandler.GetMessageThread)

		// ========== Activity Timeline Endpoints ==========
		// Activity feed for owner (payments, maintenance, documents, communications)
		ownerPortal.GET("/activities", portalHandler.GetMyActivities)
		ownerPortal.GET("/activities/recent", portalHandler.GetMyRecentActivities)
		ownerPortal.GET("/activities/urgent", portalHandler.GetMyUrgentActivities)

		// ========== Agreement Endpoints ==========
		// Management agreements for the authenticated owner
		ownerPortal.GET("/agreements", portalHandler.GetMyAgreements)
		ownerPortal.GET("/agreements/:id", portalHandler.GetMyAgreementByID)

		// ========== Engagement / Analytics / Maintenance / Reports Endpoints ==========
		ownerPortal.GET("/engagements", portalHandler.GetMyEngagements)
		ownerPortal.GET("/analytics", portalHandler.GetMyAnalytics)
		ownerPortal.GET("/maintenance", portalHandler.GetMyMaintenance)
		reports := ownerPortal.Group("/reports")
		{
			reports.GET("/annual-statement", portalHandler.GetMyAnnualStatement)
		}
	}
}

// Note: mockEventBus is already defined in owner_routes.go
