package routes

import (
	"context"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	authServices "maagi/internal/modules/auth/application/services"
	authMiddleware "maagi/internal/modules/auth/interfaces/http/middleware"
	ownerHttpHandlers "maagi/internal/modules/owner/interfaces/http/handlers"
	"maagi/internal/modules/owner/presentation/handlers"
	userServices "maagi/internal/modules/user/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// ownerActionSunset is the Sunset advertised on the deprecated owner/agreement
// action-verb POSTs, superseded by PATCH /:id { action } (API item 6).
const ownerActionSunset = "Mon, 15 Mar 2027 00:00:00 GMT"

// ownerActionDeprecated builds the shared Deprecated middleware for a legacy
// POST /:id/<verb> action endpoint, pointing clients at the PATCH successor.
func ownerActionDeprecated(successorPath, action string) gin.HandlerFunc {
	return presentation.Deprecated(presentation.DeprecationInfo{
		Successor: successorPath,
		Sunset:    ownerActionSunset,
		Message:   `Use PATCH ` + successorPath + ` with {"action":"` + action + `"}.`,
	})
}

// PropertyHandler interface for property operations under owner routes
type PropertyHandler interface {
	ListPropertiesByOwner(c *gin.Context)
	GetPropertyOwnerStats(c *gin.Context)
}

// propertyHandlerAdapter wraps property handler methods to adapt :id parameter to :owner_id
// This is necessary because Gin requires consistent parameter names within a route group,
// and owner routes use :id, while property handlers expect :owner_id
func propertyHandlerAdapter(handler func(*gin.Context)) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get :id parameter and add it as :owner_id for the property handler
		ownerID := c.Param("id")
		c.Params = append(c.Params, gin.Param{Key: "owner_id", Value: ownerID})
		handler(c)
	}
}

// SetupOwnerRoutes sets up all owner-related routes
// Following Pattern B: Handlers are passed as parameters (created by OwnerModule)
func SetupOwnerRoutes(
	r *gin.Engine,
	ownerHandler *handlers.OwnerHandler,
	ownerFinancialHandler *ownerHttpHandlers.OwnerFinancialHandler,
	ownerGroupHandler *ownerHttpHandlers.OwnerGroupHandler,
	propertyHandler PropertyHandler,
	userActivityService *userServices.UserActivityService,
	authService *authServices.AuthService,
	authzService *authServices.AuthorizationService,
	statementReviewHandler ...*ownerHttpHandlers.OwnerStatementReviewHandler,
) {
	var reviewHandler *ownerHttpHandlers.OwnerStatementReviewHandler
	if len(statementReviewHandler) > 0 {
		reviewHandler = statementReviewHandler[0]
	}

	// Initialize authentication middleware for permission checks (bug #88)
	authMiddle := authMiddleware.NewAuthMiddleware(authService, authzService)

	setupOwnerRoutesInternal(r, ownerHandler, ownerFinancialHandler, ownerGroupHandler, propertyHandler, userActivityService, reviewHandler, true, authMiddle)
}

// SetupOwnerRoutesWithoutAuth sets up owner routes without authentication middleware (for testing)
func SetupOwnerRoutesWithoutAuth(
	r *gin.Engine,
	ownerHandler *handlers.OwnerHandler,
	ownerFinancialHandler *ownerHttpHandlers.OwnerFinancialHandler,
	ownerGroupHandler *ownerHttpHandlers.OwnerGroupHandler,
	propertyHandler PropertyHandler,
	userActivityService *userServices.UserActivityService,
	statementReviewHandler ...*ownerHttpHandlers.OwnerStatementReviewHandler,
) {
	var reviewHandler *ownerHttpHandlers.OwnerStatementReviewHandler
	if len(statementReviewHandler) > 0 {
		reviewHandler = statementReviewHandler[0]
	}
	setupOwnerRoutesInternal(r, ownerHandler, ownerFinancialHandler, ownerGroupHandler, propertyHandler, userActivityService, reviewHandler, false, nil)
}

// setupOwnerRoutesInternal is the internal implementation that handles both scenarios
func setupOwnerRoutesInternal(
	r *gin.Engine,
	ownerHandler *handlers.OwnerHandler,
	ownerFinancialHandler *ownerHttpHandlers.OwnerFinancialHandler,
	ownerGroupHandler *ownerHttpHandlers.OwnerGroupHandler,
	propertyHandler PropertyHandler,
	userActivityService *userServices.UserActivityService,
	statementReviewHandler *ownerHttpHandlers.OwnerStatementReviewHandler,
	withAuth bool,
	authMiddle *authMiddleware.AuthMiddleware,
) {
	// Handlers are now passed as parameters - no duplication!

	// Apply authentication and data access control middleware to all owner routes
	api := r.Group("/api/v1")
	if withAuth {
		api.Use(sharedMiddleware.AuthMiddleware())
		api.Use(sharedMiddleware.TenantContextMiddleware())
		api.Use(sharedMiddleware.DataAccessMiddleware())
	} else {
		// For testing: add a middleware that injects context values from request context
		api.Use(func(c *gin.Context) {
			// Transfer context values set by test helper
			// Convert uuid.UUID to string for handler compatibility
			if tenantID := c.Request.Context().Value(presentation.TenantIDKey); tenantID != nil {
				// Convert to string if it's a uuid.UUID
				switch v := tenantID.(type) {
				case string:
					c.Set("tenant_id", v)
				case uuid.UUID:
					c.Set("tenant_id", v.String())
				case domain.ID:
					c.Set("tenant_id", v.String())
				default:
					c.Set("tenant_id", fmt.Sprintf("%v", v))
				}
			}
			if userID := c.Request.Context().Value(presentation.UserIDKey); userID != nil {
				// Convert to string if it's a uuid.UUID
				switch v := userID.(type) {
				case string:
					c.Set("user_id", v)
				case uuid.UUID:
					c.Set("user_id", v.String())
				case domain.ID:
					c.Set("user_id", v.String())
				default:
					c.Set("user_id", fmt.Sprintf("%v", v))
				}
			}
			if userRoles := c.Request.Context().Value(presentation.UserRolesKey); userRoles != nil {
				c.Set("user_roles", userRoles)
			}
			c.Next()
		})
	}

	// Owner CRUD routes
	owners := api.Group("/owners")
	{
		// ========== Owner Group Operations ==========
		// Must be registered before /:id routes to avoid "groups" being matched as an :id parameter
		owners.POST("/groups", ownerGroupHandler.CreateGroup)
		owners.GET("/groups", ownerGroupHandler.ListGroups)
		owners.GET("/groups/:group_id", ownerGroupHandler.GetGroup)
		owners.PUT("/groups/:group_id", ownerGroupHandler.UpdateGroup)
		owners.DELETE("/groups/:group_id", ownerGroupHandler.ArchiveGroup)
		owners.POST("/groups/:group_id/members", ownerGroupHandler.AddMembers)
		owners.DELETE("/groups/:group_id/members/:owner_id", ownerGroupHandler.RemoveMember)

		// Bulk operations (must be before :id routes to avoid conflicts)
		if authMiddle != nil {
			owners.PATCH("/bulk-status", authMiddle.RequirePermission("owners", "approve"), ownerHandler.BulkUpdateStatus)
		} else {
			owners.PATCH("/bulk-status", ownerHandler.BulkUpdateStatus)
		}

		// Approval endpoints (static paths before :id)
		owners.PUT("/expenses/:expense_id/approve", ownerFinancialHandler.ApproveExpense)
		owners.PUT("/adjustments/:adjustment_id/approve", ownerFinancialHandler.ApproveAdjustment)

		// Payment operations (static paths before :id)
		owners.POST("/payment-waves/process", ownerFinancialHandler.ProcessPaymentWave)
		owners.GET("/payment-waves/schedule", ownerFinancialHandler.GetPaymentWaveSchedule)
		owners.POST("/transfer-orders", ownerFinancialHandler.CreateTransferOrders)
		owners.GET("/pending-statements", ownerFinancialHandler.GetPendingStatements)
		owners.GET("/financial-dashboard", ownerFinancialHandler.GetFinancialDashboard)

		// Code-based lookup (static path before :id to avoid routing conflicts)
		owners.GET("/codes/:code", ownerHandler.FindOwnerByCode)

		// Summary cards for the list (static path before :id)
		owners.GET("/stats", ownerHandler.GetOwnerStats)

		// Basic owner management
		// GET returns masked sensitive data (default for all users)
		// GET /full requires elevated permissions (finance_manager, agency_admin, platform_admin)
		// Guard owner creation with owners:create (S4.6, folded from fix/rbac-quick-wins). nil-guard
		// fallback preserves behaviour when the middleware is absent (e.g. some tests).
		if authMiddle != nil {
			owners.POST("", authMiddle.RequirePermission("owners", "create"), ownerHandler.CreateOwner)
		} else {
			owners.POST("", ownerHandler.CreateOwner)
		}
		owners.GET("", ownerHandler.ListOwners)
		owners.GET("/summary", ownerHandler.GetOwnerSummary) // portfolio counts of the owner directory
		owners.GET("/:id", ownerHandler.GetOwner)
		owners.GET("/:id/full", ownerHandler.GetOwnerFull)
		owners.PUT("/:id", ownerHandler.UpdateOwner)
		owners.DELETE("/:id", ownerHandler.DeleteOwner)

		// Bank account management
		owners.POST("/:id/bank-accounts", ownerHandler.CreateBankAccount)
		owners.GET("/:id/bank-accounts", ownerHandler.GetBankAccounts)
		owners.GET("/:id/bank-accounts/full", ownerHandler.GetBankAccountsFull)
		owners.PATCH("/:id/bank-accounts/:account_id", ownerHandler.UpdateBankAccount)
		owners.DELETE("/:id/bank-accounts/:account_id", ownerHandler.DeleteBankAccount)

		// Invitation management
		owners.POST("/:id/send-invitation", ownerHandler.SendInvitation)

		// Profile verification management (bug #88: require owners:approve permission).
		// PATCH /owners/:id { action: verify|reject|verify_identity|reject_identity }
		// is canonical (API item 6); the POST verbs are deprecated. Plain partial
		// updates continue via the permission-free PUT /owners/:id.
		vdep := func(a string) gin.HandlerFunc { return ownerActionDeprecated("/api/v1/owners/:id", a) }
		if authMiddle != nil {
			owners.PATCH("/:id", authMiddle.RequirePermission("owners", "approve"), ownerHandler.PatchOwner)
			owners.POST("/:id/verify", vdep("verify"), authMiddle.RequirePermission("owners", "approve"), ownerHandler.VerifyOwner)
			owners.POST("/:id/reject", vdep("reject"), authMiddle.RequirePermission("owners", "approve"), ownerHandler.RejectOwner)
			owners.POST("/:id/identity/verify", vdep("verify_identity"), authMiddle.RequirePermission("owners", "approve"), ownerHandler.VerifyOwnerIdentity)
			owners.POST("/:id/identity/reject", vdep("reject_identity"), authMiddle.RequirePermission("owners", "approve"), ownerHandler.RejectOwnerIdentity)
		} else {
			// Testing path — no auth middleware
			owners.PATCH("/:id", ownerHandler.PatchOwner)
			owners.POST("/:id/verify", vdep("verify"), ownerHandler.VerifyOwner)
			owners.POST("/:id/reject", vdep("reject"), ownerHandler.RejectOwner)
			owners.POST("/:id/identity/verify", vdep("verify_identity"), ownerHandler.VerifyOwnerIdentity)
			owners.POST("/:id/identity/reject", vdep("reject_identity"), ownerHandler.RejectOwnerIdentity)
		}

		// Document management (onboarding & verification)
		owners.POST("/:id/documents", ownerHandler.UploadDocument)
		owners.GET("/:id/documents", ownerHandler.ListDocuments)

		// ========== Property Operations (RESTful) ==========
		owners.GET("/:id/properties", propertyHandlerAdapter(propertyHandler.ListPropertiesByOwner))
		owners.GET("/:id/properties/stats", propertyHandlerAdapter(propertyHandler.GetPropertyOwnerStats)) // Deprecated — use /:id/analytics

		// ========== Analytics ==========
		owners.GET("/:id/analytics", ownerHandler.GetOwnerAnalytics)

		// ========== Financial Operations ==========
		// Owner statements need finance access (agency_financials:view): preview,
		// generation, review and sending alike. Agency admins and owners pass
		// through their wildcard permission until agency_admin is narrowed.
		statements := owners.Group("")
		if authMiddle != nil {
			statements.Use(authMiddle.RequirePermission("agency_financials", "view"))
		}
		// Month-wide: every active owner for a month; generate all; send all ready.
		statements.GET("/statements", ownerFinancialHandler.ListStatementMonth)
		statements.POST("/statements", ownerFinancialHandler.GenerateStatementMonth)
		statements.POST("/statements/deliveries", ownerFinancialHandler.SendStatementMonth)
		statements.GET("/statements/estimates", ownerFinancialHandler.EstimateStatementMonth)
		statements.GET("/:id/statements/preview", ownerFinancialHandler.PreviewStatement)
		statements.GET("/:id/statements/preview/pdf", ownerFinancialHandler.PreviewStatementPDF)
		statements.GET("/:id/statements/preview/html", ownerFinancialHandler.PreviewStatementHTML)
		statements.POST("/:id/statements/preview/emails", ownerFinancialHandler.SendStatementPreview)
		statements.POST("/:id/statements", ownerFinancialHandler.GenerateStatement)
		statements.GET("/:id/statements", ownerFinancialHandler.ListStatements)
		statements.GET("/:id/statements/:statement_id", ownerFinancialHandler.GetStatement)
		statements.GET("/:id/statements/:statement_id/pdf", ownerFinancialHandler.DownloadStatementPDF)
		statements.DELETE("/:id/statements/:statement_id", ownerFinancialHandler.DeleteStatement)
		statements.PATCH("/:id/statements/:statement_id", ownerFinancialHandler.UpdateStatement)
		statements.POST("/:id/statements/:statement_id/revisions", ownerFinancialHandler.AmendStatement)
		statements.POST("/:id/statements/:statement_id/send", ownerFinancialHandler.SendStatement)
		statements.POST("/:id/statements/:statement_id/rental-income", ownerFinancialHandler.RecordRentalIncome)
		statements.POST("/:id/statements/:statement_id/expenses", ownerFinancialHandler.RecordExpense)
		statements.POST("/:id/statements/:statement_id/adjustments", ownerFinancialHandler.RecordAdjustment)
		owners.GET("/:id/payment-schedule", ownerFinancialHandler.GetOwnerPaymentSchedule)
		owners.PUT("/:id/payment-schedule", ownerFinancialHandler.UpdateOwnerPaymentSchedule)
		owners.GET("/:id/balance", ownerFinancialHandler.GetOwnerBalance)
		owners.GET("/:id/financial-summary", ownerFinancialHandler.GetOwnerFinancialSummary)

		// Phase 9: statement review/finalize lifecycle endpoints.
		// Registered conditionally so existing callers that do not supply the handler still compile.
		if statementReviewHandler != nil {
			statements.POST("/:id/statements/:statement_id/open-review", statementReviewHandler.OpenForReview)
			statements.POST("/:id/statements/:statement_id/refresh", statementReviewHandler.RefreshFromLedger)
			statements.POST("/:id/statements/:statement_id/defer-line", statementReviewHandler.DeferLineItem)
			statements.POST("/:id/statements/:statement_id/annotate-line", statementReviewHandler.AnnotateLineItem)
			statements.POST("/:id/statements/:statement_id/finalize", statementReviewHandler.Finalize)
			statements.POST("/:id/statements/:statement_id/mark-sent", statementReviewHandler.MarkSent)
			statements.POST("/:id/statements/:statement_id/discard", statementReviewHandler.Discard)
			statements.POST("/:id/statements/:statement_id/reopen", statementReviewHandler.Reopen)
		}
	}
}

// mockEventBus is a temporary mock for event bus until proper dependency injection is set up
type mockEventBus struct{}

func (m *mockEventBus) Publish(ctx context.Context, event domain.DomainEvent) error {
	return nil // No-op for now
}

func (m *mockEventBus) Subscribe(eventType string, handler domain.EventHandler) error {
	return nil // No-op for now
}

func (m *mockEventBus) Close() error {
	return nil // No-op for now
}
