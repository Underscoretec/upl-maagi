package routes

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"

	authServices "maagi/internal/modules/auth/application/services"
	authMiddleware "maagi/internal/modules/auth/interfaces/http/middleware"
	"maagi/internal/modules/financial/domain"
	"maagi/internal/modules/financial/presentation/handlers"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// financialActionDeprecation annotates a legacy action-verb POST route so callers
// migrate to PATCH /invoices/:id { action }. Mirrors the tenant deprecation.go
// precedent. `action` is the value the caller should pass in the PATCH body.
func financialActionDeprecation(resource, action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Deprecation", "true")
		c.Header("Sunset", "Thu, 01 Oct 2026 00:00:00 GMT")
		c.Header("Link", "</api/v1/"+resource+`/{id}>; rel="successor-version"`)
		c.Header("X-Deprecation-Message",
			`Use PATCH /api/v1/`+resource+`/:id with {"action":"`+action+`"} instead.`)
		c.Next()
	}
}

// SetupFinancialRoutes sets up all financial-related routes
// Following Pattern B: Handlers are passed as parameters (created by FinancialModule)
func SetupFinancialRoutes(
	r *gin.Engine,
	invoiceHandler *handlers.InvoiceHandler,
	revenueHandler *handlers.RevenueHandler,
	paymentHandler *handlers.PaymentHandler,
	reportingHandler *handlers.ReportingHandler,
	recurringScheduleHandler *handlers.RecurringScheduleHandler,
	accountHandler *handlers.AccountHandler,
	expenseHandler *handlers.ExpenseHandler,
	vendorHandler *handlers.VendorHandler,
	ledgerAdjustmentHandler *handlers.LedgerAdjustmentHandler,
	authService *authServices.AuthService,
	authzService *authServices.AuthorizationService,
	// Phase 8 — Owner Advances: handler (nil-safe, checked below)
	ownerAdvanceHandler *handlers.OwnerAdvanceHandler,
	// P6c: payment center handler (ad-hoc vendor payment + renter refund).
	// Passed as a named parameter before the variadic so callers can still use the
	// original variadic form for recurringExpenseScheduleHandlers.
	paymentCenterHandler *handlers.PaymentCenterHandler,
	// Go-forward invoice-first: record a payment against a renter's open invoices
	// (nil-safe, checked below).
	invoiceSettlementHandler *handlers.InvoiceSettlementHandler,
	// Mobile-money: tenant-facing BYO credential management (nil-safe, checked below).
	paymentProviderCredentialHandler *handlers.PaymentProviderCredentialHandler,
	// Subscription-plan entitlement checker for the vendors module gate (S3b.5).
	// nil = not gated (fail-open), e.g. in tests that don't wire entitlements.
	vendorModuleChecker sharedMiddleware.ModuleChecker,
	// Phase 5: recurring expense schedule handler (variadic for backwards compatibility)
	recurringExpenseScheduleHandlers ...*handlers.RecurringExpenseScheduleHandler,
) {
	// Note: Handlers are now passed as parameters - no duplication!

	// Initialize authentication middleware
	authMiddle := authMiddleware.NewAuthMiddleware(authService, authzService)

	// Add public health endpoint (no auth required)
	r.GET("/api/v1/financial/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"success": true,
			"message": "Financial module is healthy",
			"data": gin.H{
				"status":  "healthy",
				"module":  "financial",
				"version": "1.0.0",
			},
		})
	})

	// Apply authentication middleware to all financial routes
	api := r.Group("/api/v1")
	api.Use(authMiddle.RequireAuth())
	api.Use(sharedMiddleware.TenantContextMiddleware())
	api.Use(sharedMiddleware.DataAccessMiddleware())

	// Payment gateways (mobile-money BYO keys) — tenant-scoped config. API-namespace
	// migration: relocated /tenants/current/payment-gateways → /settings/payment-gateways.
	// Managing keys is restricted to the tenant owner + admin via payment_gateways:manage;
	// reads (masked) via payment_gateways:read. Secrets never returned in plaintext.
	if paymentProviderCredentialHandler != nil {
		gwRoutes := api.Group("/settings/payment-gateways")
		{
			gwRoutes.GET("/available", authMiddle.RequirePermission("payment_gateways", "read"), paymentProviderCredentialHandler.ListAvailableGateways)
			// The renter-facing enabled-gateways projection lives under the renter-portal
			// namespace GET /renters/me/payment-gateways (persona-gated) — see below.
			gwRoutes.GET("", authMiddle.RequirePermission("payment_gateways", "read"), paymentProviderCredentialHandler.ListProviderCredentials)
			gwRoutes.PUT("/:provider", authMiddle.RequirePermission("payment_gateways", "manage"), paymentProviderCredentialHandler.SaveProviderCredential)
			gwRoutes.PATCH("/:provider", authMiddle.RequirePermission("payment_gateways", "manage"), paymentProviderCredentialHandler.PatchProviderCredential)
		}
	}

	// Invoice routes - with role-based access control
	invoiceRoutes := api.Group("/invoices")
	{
		// Create invoices: system_admin, manager, agent
		invoiceRoutes.POST("", authMiddle.RequirePermission("financial", "create"), invoiceHandler.CreateInvoice)

		// View invoices: system_admin, manager, owner, agent (filtered by permissions)
		invoiceRoutes.GET("", authMiddle.RequirePermission("financial", "read"), invoiceHandler.ListInvoices)
		invoiceRoutes.GET("/:id", authMiddle.RequirePermission("financial", "read"), invoiceHandler.GetInvoice)

		// HTML preview (no PDF, no persistence): existing invoice + draft/proforma
		invoiceRoutes.GET("/:id/preview", authMiddle.RequirePermission("financial", "read"), invoiceHandler.PreviewInvoice)
		invoiceRoutes.POST("/preview", authMiddle.RequirePermission("financial", "read"), invoiceHandler.PreviewInvoiceDraft)

		// Update invoice status: system_admin, manager
		invoiceRoutes.PUT("/:id/status", authMiddle.RequirePermission("financial", "update"), invoiceHandler.UpdateInvoiceStatus)

		// Canonical invoice actions (send / mark-paid / cancel) via PATCH-with-action
		// (no-action-verbs-in-URLs convention).
		invoiceRoutes.PATCH("/:id", authMiddle.RequirePermission("financial", "update"), invoiceHandler.PatchInvoice)

		// Legacy action-verb POSTs (send/mark-paid/cancel) removed — long past
		// sunset (2026-10-01), zero live callers. Use PATCH /invoices/:id { action }.

		// View invoice stats: system_admin, manager, owner
		invoiceRoutes.GET("/stats", authMiddle.RequirePermission("financial", "read"), invoiceHandler.GetInvoiceStats)

		// Process overdue: system_admin only
		invoiceRoutes.POST("/process-overdue", authMiddle.RequirePermission("system", "admin"), invoiceHandler.ProcessOverdueInvoices)
	}

	// Revenue routes - with role-based access control
	revenueRoutes := api.Group("/revenue")
	{
		// Create revenue records: system_admin, manager only
		revenueRoutes.POST("", authMiddle.RequirePermission("financial", "create"), revenueHandler.CreateRevenue)

		// View revenue stats: system_admin, manager, owner
		revenueRoutes.GET("/stats", authMiddle.RequirePermission("financial", "read"), revenueHandler.GetRevenueStats)

		// Advanced analytics: system_admin, manager only
		revenueRoutes.GET("/growth-analysis", authMiddle.RequirePermission("reports", "view"), revenueHandler.GetRevenueGrowthAnalysis)
		revenueRoutes.GET("/category-report", authMiddle.RequirePermission("reports", "view"), revenueHandler.GetRevenueByCategoryReport)
		revenueRoutes.GET("/projections", authMiddle.RequirePermission("reports", "view"), revenueHandler.GetRevenueProjections)

		// Generate reports: system_admin, manager, owner
		revenueRoutes.GET("/report", authMiddle.RequirePermission("financial", "read"), revenueHandler.GenerateRevenueReport)
		revenueRoutes.GET("/time-series", authMiddle.RequirePermission("financial", "read"), revenueHandler.GetRevenueTimeSeries)
	}

	// Renter-portal self-service payment endpoints (successor namespace /renters/me/*).
	// Persona-gated by the api group's DataAccessMiddleware (renter allowlist in
	// data_access.go) + own-scoped inside the handlers — deliberately NO
	// RequirePermission, matching every other /renters/me portal endpoint. Renters
	// hold no financial:*/payments:* grants; the security boundary is persona + the
	// handler's resolved-renter-vs-owning-renter check.
	renterMe := api.Group("/renters/me")
	{
		renterMe.POST("/payments", paymentHandler.InitiateMyPayment)
		renterMe.GET("/payment-summary", paymentHandler.GetMyLeasePaymentSummary)
		renterMe.GET("/payments/:id", paymentHandler.GetMyPayment)
		renterMe.GET("/payments/:id/receipt", paymentHandler.GetMyPaymentReceipt)
		renterMe.GET("/payments/:id/receipt/download", paymentHandler.DownloadMyPaymentReceipt)
		if paymentProviderCredentialHandler != nil {
			renterMe.GET("/payment-gateways", paymentProviderCredentialHandler.ListEnabledGateways)
		}
	}

	// Payment routes - with role-based access control
	paymentRoutes := api.Group("/payments")
	{
		// Initiate payments: system_admin, manager, agent
		paymentRoutes.POST("", authMiddle.RequirePermission("financial", "create"), paymentHandler.InitiatePayment)

		// View payments: system_admin, manager, owner, agent (filtered by permissions)
		paymentRoutes.GET("", authMiddle.RequirePermission("financial", "read"), paymentHandler.ListPayments)
		paymentRoutes.GET("/:id", authMiddle.RequirePermission("financial", "read"), paymentHandler.GetPayment)

		// Refund payments: system_admin, manager only.
		// Canonical: PATCH /payments/:id {"action":"refund"}; the verb POST is deprecated.
		paymentRoutes.PATCH("/:id", authMiddle.RequirePermission("financial", "update"), paymentHandler.PatchPayment)
		paymentRoutes.POST("/:id/refund", authMiddle.RequirePermission("financial", "update"), financialActionDeprecation("payments", "refund"), paymentHandler.RefundPayment)

		// View payment stats: system_admin, manager, owner
		paymentRoutes.GET("/stats", authMiddle.RequirePermission("financial", "read"), paymentHandler.GetPaymentStats)

		// Payment method catalog: any authenticated tenant member with financial read permission
		paymentRoutes.GET("/methods", authMiddle.RequirePermission("financial", "read"), paymentHandler.ListPaymentMethods)

		// Advanced analytics: system_admin, manager only
		paymentRoutes.GET("/method-analytics", authMiddle.RequirePermission("reports", "view"), paymentHandler.GetPaymentMethodAnalytics)

		// P6c / P0a: payment center endpoints (nil-safe — skipped if handler not wired)
		if paymentCenterHandler != nil {
			// Record a vendor payment: POST /api/v1/payments/vendor
			paymentRoutes.POST("/vendor", authMiddle.RequirePermission("disbursements", "prepare"), paymentCenterHandler.RecordVendorPayment)

			// Record a renter refund: POST /api/v1/payments/renter-refund
			paymentRoutes.POST("/renter-refund", authMiddle.RequirePermission("disbursements", "prepare"), paymentCenterHandler.RecordRenterRefund)

			// P0a: Payment Center KPI dashboard endpoint
			// GET /api/v1/payments/center-kpi?year=2025&month=4  (or date_from/date_to or all_time=true)
			paymentRoutes.GET("/center-kpi", authMiddle.RequirePermission("financial", "read"), paymentCenterHandler.GetPaymentCenterKPI)
		}

		// Invoice-first: record a payment against a renter's open invoices
		// (allocate → settle → overpayment→credit). POST /api/v1/payments/invoice-settlement
		if invoiceSettlementHandler != nil {
			paymentRoutes.POST("/invoice-settlement", authMiddle.RequirePermission("financial", "create"), invoiceSettlementHandler.RecordPayment)
			// Universal clearance: PATCH-with-action on a staged invoice-mode payment
			// — {action:"clear"} settles it, {action:"reverse"} cancels a still-pending cheque.
			// PATCH /api/v1/payments/invoice-settlement/:paymentId
			paymentRoutes.PATCH("/invoice-settlement/:paymentId", authMiddle.RequirePermission("financial", "update"), invoiceSettlementHandler.PatchPayment)
		}
	}

	// Payment links: the agency issues (and sends) a link for a lease ...
	api.POST("/payment-links", authMiddle.RequirePermission("financial", "create"), paymentHandler.IssuePaymentLink)
	api.GET("/payment-links", authMiddle.RequirePermission("financial", "read"), paymentHandler.ListPaymentLinks)
	api.PATCH("/payment-links/:id", authMiddle.RequirePermission("financial", "update"), paymentHandler.PatchPaymentLink)
	// ... and the renter pays through it without signing in. Public: the token is
	// the credential; rate-limited per client IP.
	publicLinks := r.Group("/api/v1/public/payment-links")
	publicLinks.Use(sharedMiddleware.IPRateLimit(60, time.Minute))
	{
		publicLinks.GET("/:token", paymentHandler.GetPublicPaymentLink)
		publicLinks.POST("/:token/payments", paymentHandler.StartPublicLinkPayment)
		publicLinks.GET("/:token/payments/:payment_id", paymentHandler.GetPublicLinkPayment)
		publicLinks.GET("/:token/payments/:payment_id/receipt", paymentHandler.DownloadPublicLinkReceipt)
	}

	// Payment webhook routes (no auth required for webhooks)
	webhookRoutes := r.Group("/api/v1/payments/webhooks")
	{
		webhookRoutes.POST("/:provider", paymentHandler.HandleWebhook)
	}

	// Account routes - unified endpoint for renter and owner accounts
	accountRoutes := api.Group("/accounts")
	{
		// Renter account routes
		renterRoutes := accountRoutes.Group("/renters")
		{
			renterRoutes.POST("", authMiddle.RequirePermission("financial", "create"), accountHandler.CreateRenterAccount)
			renterRoutes.GET("", authMiddle.RequirePermission("financial", "read"), accountHandler.ListRenterAccounts)
			renterRoutes.GET("/stats", authMiddle.RequirePermission("financial", "read"), accountHandler.GetRenterAccountStats)
			renterRoutes.POST("/ledger/batch", authMiddle.RequirePermission("financial", "create"), accountHandler.PostBatchRenterLedgerEntries)
			renterRoutes.GET("/:id", authMiddle.RequirePermission("financial", "read"), accountHandler.GetRenterAccount)

			// Settlement lifecycle. Canonical: PATCH /accounts/renters/:id {"action":...}.
			renterRoutes.PATCH("/:id", authMiddle.RequirePermission("financial", "update"), accountHandler.PatchRenterAccount)
			// Deprecated action-verb POSTs (API item 6).
			renterRoutes.POST("/:id/initiate-settlement", authMiddle.RequirePermission("financial", "update"), financialActionDeprecation("accounts/renters", "initiate-settlement"), accountHandler.InitiateSettlement)
			renterRoutes.POST("/:id/complete-settlement", authMiddle.RequirePermission("financial", "update"), financialActionDeprecation("accounts/renters", "complete-settlement"), accountHandler.CompleteSettlement)
			renterRoutes.POST("/:id/write-off", authMiddle.RequirePermission("financial", "update"), financialActionDeprecation("accounts/renters", "write-off"), accountHandler.WriteOffAccount)
			renterRoutes.POST("/:id/escalate", authMiddle.RequirePermission("financial", "update"), financialActionDeprecation("accounts/renters", "escalate"), accountHandler.EscalateToCollections)

			// Ledger entries — P10: unified filter contract (date_from/to, property_code, renter_code,
			// status, category, entry_type, source_type, source_id, counterparty_account_id, q, amount range)
			renterRoutes.GET("/:id/ledger", authMiddle.RequirePermission("financial", "read"), accountHandler.GetRenterLedgerFiltered)
			// Legacy filtered endpoint (kept for backward compatibility with P7 callers)
			renterRoutes.GET("/:id/ledger/filtered", authMiddle.RequirePermission("financial", "read"), accountHandler.GetAccountLedgerFiltered)
			renterRoutes.POST("/:id/ledger/charges", authMiddle.RequirePermission("financial", "create"), accountHandler.PostCharge)
			renterRoutes.POST("/:id/ledger/payments", authMiddle.RequirePermission("financial", "create"), accountHandler.PostPayment)
			renterRoutes.POST("/:id/ledger/double-entry-payment", authMiddle.RequirePermission("financial", "create"), accountHandler.PostDoubleEntryPayment)
		}

		// Owner account routes
		ownerRoutes := accountRoutes.Group("/owners")
		{
			ownerRoutes.POST("", authMiddle.RequirePermission("financial", "create"), accountHandler.CreateOwnerAccount)
			ownerRoutes.GET("", authMiddle.RequirePermission("financial", "read"), accountHandler.ListOwnerAccounts)
			ownerRoutes.GET("/stats", authMiddle.RequirePermission("financial", "read"), accountHandler.GetOwnerAccountStats)
			ownerRoutes.GET("/pending-payout", authMiddle.RequirePermission("financial", "read"), accountHandler.GetPendingPayout)
			ownerRoutes.POST("/ledger/batch", authMiddle.RequirePermission("financial", "create"), accountHandler.PostBatchOwnerLedgerEntries)
			ownerRoutes.GET("/:id", authMiddle.RequirePermission("financial", "read"), accountHandler.GetOwnerAccount)
			// P10: unified filter contract on owner ledger
			ownerRoutes.GET("/:id/ledger", authMiddle.RequirePermission("financial", "read"), accountHandler.GetOwnerLedgerFiltered)
			// Legacy filtered endpoint (kept for backward compatibility)
			ownerRoutes.GET("/:id/ledger/filtered", authMiddle.RequirePermission("financial", "read"), accountHandler.GetAccountLedgerFiltered)
			ownerRoutes.POST("/:id/ledger/credits", authMiddle.RequirePermission("financial", "create"), accountHandler.PostOwnerCredit)
			ownerRoutes.POST("/:id/ledger/debits", authMiddle.RequirePermission("financial", "create"), accountHandler.PostOwnerDebit)
			ownerRoutes.POST("/:id/ledger/payouts", authMiddle.RequirePermission("disbursements", "prepare"), accountHandler.PostOwnerPayout)
		}

		// Agency account routes (one per tenant)
		agencyRoutes := accountRoutes.Group("/agency")
		{
			agencyRoutes.GET("", authMiddle.RequirePermission("financial", "read"), accountHandler.GetAgencyAccount)
			// P10: unified filter contract on agency ledger (status/renter_code not applicable here)
			agencyRoutes.GET("/ledger", authMiddle.RequirePermission("financial", "read"), accountHandler.GetAgencyLedgerFiltered)
			agencyRoutes.GET("/stats", authMiddle.RequirePermission("financial", "read"), accountHandler.GetAgencyStats)
			// P2: period summary for the three-card header on the agency tab.
			// NOTE: /period-summary must be registered BEFORE /:id-style routes to avoid
			// Gin routing ambiguity.
			agencyRoutes.GET("/period-summary", authMiddle.RequirePermission("financial", "read"), accountHandler.GetAgencyPeriodSummary)
			agencyRoutes.POST("/ledger/income", authMiddle.RequirePermission("financial", "create"), accountHandler.PostAgencyIncome)
			agencyRoutes.POST("/ledger/expense", authMiddle.RequirePermission("financial", "create"), accountHandler.PostAgencyExpense)
		}
	}

	// Financial reporting reads (financial-summary, financial-report,
	// agent-performance, anomalies, transaction-stats, commission-stats) are NO
	// LONGER registered here. Phase 7 (API namespace cleanup) made the reporting
	// module the single owner of /api/v1/reporting; these routes are now registered
	// by SetupReportingRoutes and delegate back to this module's ReportingHandler
	// via the FinancialReportsProvider port (wired in financial Startup). The
	// reportingHandler param is retained for signature stability + the module field
	// (m.reportingHandler) is what gets wired.
	_ = reportingHandler

	// Recurring Invoice Schedule routes - with role-based access control
	recurringRoutes := api.Group("/recurring-schedules")
	{
		// Create schedules: system_admin, manager, agent
		recurringRoutes.POST("", authMiddle.RequirePermission("financial", "create"), recurringScheduleHandler.CreateSchedule)

		// Generate invoice immediately and create recurring schedule: system_admin, manager, agent
		recurringRoutes.POST("/generate-and-schedule", recurringScheduleHandler.GenerateImmediateAndSchedule)

		// View schedules: system_admin, manager, owner, agent (filtered by permissions)
		recurringRoutes.GET("", authMiddle.RequirePermission("financial", "read"), recurringScheduleHandler.ListSchedules)
		recurringRoutes.GET("/:id", authMiddle.RequirePermission("financial", "read"), recurringScheduleHandler.GetSchedule)

		// Update schedules: system_admin, manager. PATCH is the canonical
		// partial-update + action endpoint (pause/resume/cancel via {action});
		// PUT stays for full replace.
		recurringRoutes.PUT("/:id", authMiddle.RequirePermission("financial", "update"), recurringScheduleHandler.UpdateSchedule)
		recurringRoutes.PATCH("/:id", authMiddle.RequirePermission("financial", "update"), recurringScheduleHandler.PatchSchedule)

		// Schedule lifecycle POSTs (pause/resume/cancel) removed — long past sunset
		// (2026-10-01), zero live callers. Use PATCH /recurring-schedules/:id { action }.

		// Preview: system_admin, manager
		recurringRoutes.GET("/:id/preview", authMiddle.RequirePermission("financial", "read"), recurringScheduleHandler.PreviewInvoice)

		// Analytics: system_admin, manager, owner
		recurringRoutes.GET("/stats", authMiddle.RequirePermission("financial", "read"), recurringScheduleHandler.GetScheduleStats)

		// Manual generation trigger: system_admin only (for testing)
		recurringRoutes.POST("/trigger-generation", authMiddle.RequirePermission("financial", "read"), recurringScheduleHandler.TriggerGeneration)
	}

	// Expense routes
	// NOTE: /statistics is registered BEFORE /:id to avoid gin routing ambiguity.
	expenseRoutes := api.Group("/expenses")
	{
		expenseRoutes.POST("", authMiddle.RequirePermission("financial", "create"), expenseHandler.CreateExpense)
		expenseRoutes.GET("", authMiddle.RequirePermission("financial", "read"), expenseHandler.ListExpenses)
		expenseRoutes.GET("/statistics", authMiddle.RequirePermission("financial", "read"), expenseHandler.GetExpenseStatistics)
		expenseRoutes.GET("/:id", authMiddle.RequirePermission("financial", "read"), expenseHandler.GetExpense)
		// PATCH /:id: partial update OR a state-transition action (submit/approve/
		// reject/mark-paid/void) selected by the body `action` field.
		expenseRoutes.PATCH("/:id", authMiddle.RequirePermission("financial", "update"), expenseHandler.PatchExpense)
		expenseRoutes.DELETE("/:id", authMiddle.RequirePermission("financial", "delete"), expenseHandler.DeleteExpense)
		// Legacy action-verb POSTs (submit/approve/reject/mark-paid/void) removed —
		// long past sunset (2026-10-01), zero live callers. Use PATCH /expenses/:id { action }.
		expenseRoutes.POST("/:id/receipts", authMiddle.RequirePermission("financial", "update"), expenseHandler.AttachExpenseReceipt)
		expenseRoutes.DELETE("/:id/receipts/:file_id", authMiddle.RequirePermission("financial", "update"), expenseHandler.RemoveExpenseReceipt)
	}

	// Vendor routes — gated by the per-plan `vendors` module (S3b.5). Starter plans
	// disable vendors; a disabled tenant gets 403 entitlement.module_disabled before
	// the handler. The gate reads config.plan_modules live (fail-open if unwired).
	vendorRoutes := api.Group("/vendors")
	vendorRoutes.Use(sharedMiddleware.RequireModule(vendorModuleChecker, "vendors"))
	{
		vendorRoutes.POST("", authMiddle.RequirePermission("financial", "create"), vendorHandler.CreateVendor)
		vendorRoutes.GET("", authMiddle.RequirePermission("financial", "read"), vendorHandler.ListVendors)
		vendorRoutes.GET("/:id", authMiddle.RequirePermission("financial", "read"), vendorHandler.GetVendor)
		vendorRoutes.PATCH("/:id", authMiddle.RequirePermission("financial", "update"), vendorHandler.UpdateVendor)
		vendorRoutes.GET("/:id/account", authMiddle.RequirePermission("financial", "read"), vendorHandler.GetVendorAccount)
		vendorRoutes.GET("/:id/expenses", authMiddle.RequirePermission("financial", "read"), vendorHandler.GetVendorExpenses)
	}

	// Ledger Adjustment routes (Phase 2b)
	// The only UI-facing path for writing corrective entries to financial.ledger_entries.
	// All writes go through: Create → AttachDocument → Submit → Approve →
	//   [SecondApprove if high-value] → Post.
	// NOTE: /pending must be registered BEFORE /:id to avoid gin routing ambiguity.
	adjRoutes := api.Group("/ledger-adjustments")
	{
		// Listing
		adjRoutes.GET("", authMiddle.RequirePermission("financial", "read"), ledgerAdjustmentHandler.ListLedgerAdjustments)
		adjRoutes.GET("/pending", authMiddle.RequirePermission("financial", "read"), ledgerAdjustmentHandler.GetPendingApprovals)

		// Create
		adjRoutes.POST("", authMiddle.RequirePermission("financial", "create"), ledgerAdjustmentHandler.CreateLedgerAdjustment)

		// Single record
		adjRoutes.GET("/:id", authMiddle.RequirePermission("financial", "read"), ledgerAdjustmentHandler.GetLedgerAdjustment)
		// Canonical: partial update + approval-workflow transitions via {"action":...}.
		adjRoutes.PATCH("/:id", authMiddle.RequirePermission("financial", "update"), ledgerAdjustmentHandler.PatchLedgerAdjustment)

		// Lifecycle transitions (API item 6): deprecated action-verb POSTs —
		// superseded by PATCH /ledger-adjustments/:id {"action":...}.
		adjRoutes.POST("/:id/submit", authMiddle.RequirePermission("financial", "update"), financialActionDeprecation("ledger-adjustments", "submit"), ledgerAdjustmentHandler.SubmitLedgerAdjustment)
		adjRoutes.POST("/:id/approve", authMiddle.RequirePermission("financial", "update"), financialActionDeprecation("ledger-adjustments", "approve"), ledgerAdjustmentHandler.ApproveLedgerAdjustment)
		adjRoutes.POST("/:id/second-approve", authMiddle.RequirePermission("financial", "update"), financialActionDeprecation("ledger-adjustments", "second-approve"), ledgerAdjustmentHandler.SecondApproveLedgerAdjustment)
		adjRoutes.POST("/:id/reject", authMiddle.RequirePermission("financial", "update"), financialActionDeprecation("ledger-adjustments", "reject"), ledgerAdjustmentHandler.RejectLedgerAdjustment)

		// Ledger write (the only UI path to write to financial.ledger_entries)
		adjRoutes.POST("/:id/post", authMiddle.RequirePermission("financial", "create"), financialActionDeprecation("ledger-adjustments", "post"), ledgerAdjustmentHandler.PostLedgerAdjustment)
		adjRoutes.POST("/:id/reverse", authMiddle.RequirePermission("financial", "update"), financialActionDeprecation("ledger-adjustments", "reverse"), ledgerAdjustmentHandler.ReverseLedgerAdjustment)

		// Supporting documents
		adjRoutes.POST("/:id/documents", authMiddle.RequirePermission("financial", "update"), ledgerAdjustmentHandler.AttachAdjustmentDocument)
	}

	// P5 — Transaction legs modal.
	// NOTE: registered outside the /accounts group so the URL is /api/v1/transactions/{id}/legs.
	// /transactions/{id}/legs must be registered before any generic /:id group to satisfy
	// Gin's static-before-dynamic rule.
	transactionRoutes := api.Group("/transactions")
	{
		transactionRoutes.GET("/:id/legs", authMiddle.RequirePermission("financial", "read"), accountHandler.GetTransactionLegs)
	}

	// Phase 8 — Owner Advances: routes for agency-facing, aggregate, and owner-portal endpoints.
	// CRITICAL ordering rule: static segments (/advances, /advances/statistics, /advances/aging)
	// MUST be registered BEFORE the parameterised group (/owners/:id/advances) so that
	// gin does not match the literal word "advances" as the value of :id.
	if ownerAdvanceHandler != nil {
		// ── Agency aggregate routes (no :id) ──────────────────────────────
		agencyAdvRoutes := api.Group("/owners/advances")
		{
			agencyAdvRoutes.GET("", authMiddle.RequirePermission("financial", "read"), ownerAdvanceHandler.ListAllAdvances)
			agencyAdvRoutes.GET("/statistics", authMiddle.RequirePermission("financial", "read"), ownerAdvanceHandler.GetAdvanceStatistics)
			agencyAdvRoutes.GET("/aging", authMiddle.RequirePermission("financial", "read"), ownerAdvanceHandler.GetAdvanceAgingReport)
		}

		// ── Agency per-owner routes (/owners/:id/advances) ─────────────────
		// Registered AFTER the static group above to respect Gin's static-before-dynamic rule.
		ownerAdvRoutes := api.Group("/owners/:id/advances")
		{
			ownerAdvRoutes.GET("", authMiddle.RequirePermission("financial", "read"), ownerAdvanceHandler.ListAdvancesForOwner)
			ownerAdvRoutes.POST("", authMiddle.RequirePermission("financial", "create"), ownerAdvanceHandler.CreateAdvanceForOwner)
			ownerAdvRoutes.GET("/:advance_id", authMiddle.RequirePermission("financial", "read"), ownerAdvanceHandler.GetAdvanceForOwner)
			// Canonical: approval-workflow transitions via {"action":...}.
			ownerAdvRoutes.PATCH("/:advance_id", authMiddle.RequirePermission("financial", "update"), ownerAdvanceHandler.PatchAdvanceForOwner)
			// Deprecated action-verb POSTs (API item 6) — successor PATCH .../advances/:advance_id.
			ownerAdvRoutes.POST("/:advance_id/approve", authMiddle.RequirePermission("financial", "update"), financialActionDeprecation("owners/:id/advances", "approve"), ownerAdvanceHandler.ApproveAndDisburseAdvance)
			ownerAdvRoutes.POST("/:advance_id/reject", authMiddle.RequirePermission("financial", "update"), financialActionDeprecation("owners/:id/advances", "reject"), ownerAdvanceHandler.RejectAdvance)
			ownerAdvRoutes.POST("/:advance_id/write-off", authMiddle.RequirePermission("financial", "update"), financialActionDeprecation("owners/:id/advances", "write-off"), ownerAdvanceHandler.WriteOffAdvance)
			ownerAdvRoutes.GET("/:advance_id/ledger", authMiddle.RequirePermission("financial", "read"), ownerAdvanceHandler.GetAdvanceLedger)
			ownerAdvRoutes.GET("/:advance_id/recoupments", authMiddle.RequirePermission("financial", "read"), ownerAdvanceHandler.GetAdvanceRecoupments)
		}

		// ── Owner-portal self-service routes (/owners/me/financial/advances) ─────
		meAdvRoutes := api.Group("/owners/me/financial/advances")
		{
			meAdvRoutes.GET("", ownerAdvanceHandler.ListMyAdvances)
			meAdvRoutes.POST("", ownerAdvanceHandler.RequestMyAdvance)
			meAdvRoutes.GET("/:advance_id", ownerAdvanceHandler.GetMyAdvance)
			meAdvRoutes.GET("/:advance_id/recoupments", ownerAdvanceHandler.GetMyAdvanceRecoupments)
		}
	}

	// Phase 5: Recurring Expense Schedule routes — nested under /expenses/schedules
	// so they share the existing /expenses group's auth middleware.
	// NOTE: /run-now and /schedules (list) must be registered BEFORE /:id to avoid gin ambiguity.
	if len(recurringExpenseScheduleHandlers) > 0 && recurringExpenseScheduleHandlers[0] != nil {
		schedHandler := recurringExpenseScheduleHandlers[0]
		schedRoutes := expenseRoutes.Group("/schedules")
		{
			// Admin-only: trigger immediate generation for all due schedules
			schedRoutes.POST("/run-now", authMiddle.RequirePermission("financial", "update"), schedHandler.RunNow)

			// CRUD
			schedRoutes.GET("", authMiddle.RequirePermission("financial", "read"), schedHandler.ListSchedules)
			schedRoutes.POST("", authMiddle.RequirePermission("financial", "create"), schedHandler.CreateSchedule)
			schedRoutes.GET("/:id", authMiddle.RequirePermission("financial", "read"), schedHandler.GetSchedule)
			// PATCH dispatches partial update + actions (pause/resume/cancel) via {action}.
			schedRoutes.PATCH("/:id", authMiddle.RequirePermission("financial", "update"), schedHandler.PatchSchedule)
			schedRoutes.DELETE("/:id", authMiddle.RequirePermission("financial", "delete"), schedHandler.DeleteSchedule)

			// Schedule lifecycle POSTs (pause/resume/cancel) removed — long past
			// sunset (2026-10-01), zero live callers. Use PATCH /expenses/schedules/:id { action }.
		}
	}
}

// SetupDisbursementRoutes wires the Phase 1 disbursement endpoints.
//
//	POST   /api/v1/disbursements               — DisbursementHandler.Create
//	GET    /api/v1/disbursements               — DisbursementHandler.List
//	GET    /api/v1/disbursements/kpis          — DisbursementHandler.GetKPIs
//	GET    /api/v1/disbursements/cleared-funds — DisbursementHandler.GetClearedFunds (F2b-B)
//	GET    /api/v1/disbursements/:id           — DisbursementHandler.GetByID
//	PATCH  /api/v1/disbursements/:id           — DisbursementHandler.Patch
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
	}
}

// SetupPaymentDestinationRoutes wires the Phase 1 payment destination endpoints.
//
//	POST   /api/v1/payment-destinations              — PaymentDestinationHandler.Create
//	GET    /api/v1/payment-destinations              — PaymentDestinationHandler.List
//	GET    /api/v1/payment-destinations/:id          — PaymentDestinationHandler.GetByID
//	PATCH  /api/v1/payment-destinations/:id          — PaymentDestinationHandler.Update
//	POST   /api/v1/payment-destinations/:id/verify   — PaymentDestinationHandler.Verify
//	DELETE /api/v1/payment-destinations/:id          — PaymentDestinationHandler.SoftDelete
//
// NOTE: /:id/verify sub-paths are registered automatically under /:id
// by Gin's router; no static-before-dynamic issue here since /verify is
// nested under the /:id param group.
// Called by FinancialModule.RegisterRoutes.
func SetupPaymentDestinationRoutes(
	r *gin.Engine,
	destinationHandler *handlers.PaymentDestinationHandler,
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
		// Canonical: partial update + verify transition via {"action":...}.
		destRoutes.PATCH("/:id", authMiddle.RequirePermission("financial", "update"), destinationHandler.Patch)
		destRoutes.DELETE("/:id", authMiddle.RequirePermission("financial", "delete"), destinationHandler.SoftDelete)

		// Deprecated action-verb POST (API item 6) — successor PATCH /payment-destinations/:id.
		destRoutes.POST("/:id/verify", authMiddle.RequirePermission("financial", "update"), financialActionDeprecation("payment-destinations", "verify"), destinationHandler.Verify)
	}
}

// SetupPaymentBatchRoutes wires the P6/P7 batch-payout endpoints.
//
//	GET  /api/v1/payment-batches/{id}             — PaymentBatchHandler.GetBatchDetail
//	POST /api/v1/payment-batches/{id}/retry-failed — PaymentBatchHandler.RetryFailedBatchRows
//	POST /api/v1/payment-batches/{id}/complete     — PaymentBatchHandler.MarkBatchCompleted (P7)
//
// Called by FinancialModule.RegisterRoutes after SetupFinancialRoutes.
func SetupPaymentBatchRoutes(
	r *gin.Engine,
	batchHandler *handlers.PaymentBatchHandler,
	authService *authServices.AuthService,
	authzService *authServices.AuthorizationService,
) {
	if batchHandler == nil {
		return
	}

	authMiddle := authMiddleware.NewAuthMiddleware(authService, authzService)
	api := r.Group("/api/v1")
	api.Use(authMiddle.RequireAuth())
	api.Use(sharedMiddleware.TenantContextMiddleware())
	api.Use(sharedMiddleware.DataAccessMiddleware())

	// NOTE: static sub-paths (/retry-failed, /complete) must be registered BEFORE
	// the plain /:id GET to satisfy Gin's static-before-dynamic rule for nested paths.
	batchRoutes := api.Group("/payment-batches")
	{
		batchRoutes.GET("/:id", authMiddle.RequirePermission("financial", "read"), batchHandler.GetBatchDetail)
		batchRoutes.POST("/:id/retry-failed", authMiddle.RequirePermission("financial", "create"), batchHandler.RetryFailedBatchRows)
		// P7: complete a batch and trigger auto-statement generation.
		batchRoutes.POST("/:id/complete", authMiddle.RequirePermission("financial", "create"), batchHandler.MarkBatchCompleted)
	}
}

// SetupFinancialDashboardRoutes wires the P0b Aperçu Financier KPI endpoint.
//
//	GET /api/v1/financial/dashboard-kpi
//
// Called by FinancialModule.RegisterRoutes after SetupFinancialRoutes.
func SetupFinancialDashboardRoutes(
	r *gin.Engine,
	financialDashboardHandler *handlers.FinancialDashboardHandler,
	authService *authServices.AuthService,
	authzService *authServices.AuthorizationService,
) {
	if financialDashboardHandler == nil {
		return
	}

	authMiddle := authMiddleware.NewAuthMiddleware(authService, authzService)
	api := r.Group("/api/v1")
	api.Use(authMiddle.RequireAuth())
	api.Use(sharedMiddleware.TenantContextMiddleware())
	api.Use(sharedMiddleware.DataAccessMiddleware())

	// P0b — Aperçu Financier KPI dashboard endpoint
	// GET /api/v1/financial/dashboard-kpi?year=2025&month=4  (or date_from/date_to or all_time=true)
	financialRouteGroup := api.Group("/financial")
	financialRouteGroup.GET("/dashboard-kpi", authMiddle.RequirePermission("financial", "read"), financialDashboardHandler.GetFinancialDashboardKPI)
}

// SetupInvoiceLedgerReconciliationRoutes wires the IF-1 read-only invoice/ledger
// reconciliation harness endpoint.
//
//	GET /api/v1/financial/reconciliation/invoice-ledger?lease_id=<uuid>
//
// docs/proposals/agency/financial/invoice/09-invoice-ledger-reconciliation.md
// docs/BACKLOG.md §A IF-1. Called by FinancialModule.RegisterRoutes after
// SetupFinancialRoutes.
func SetupInvoiceLedgerReconciliationRoutes(
	r *gin.Engine,
	reconciliationHandler *handlers.InvoiceLedgerReconciliationHandler,
	authService *authServices.AuthService,
	authzService *authServices.AuthorizationService,
) {
	if reconciliationHandler == nil {
		return
	}

	authMiddle := authMiddleware.NewAuthMiddleware(authService, authzService)
	api := r.Group("/api/v1")
	api.Use(authMiddle.RequireAuth())
	api.Use(sharedMiddleware.TenantContextMiddleware())
	api.Use(sharedMiddleware.DataAccessMiddleware())

	financialRouteGroup := api.Group("/financial")
	financialRouteGroup.GET("/reconciliation/invoice-ledger", authMiddle.RequirePermission("financial", "read"), reconciliationHandler.GetReconciliation)
}

// SetupPhase11Routes wires the Phase 11 dashboard aggregate endpoints.
// Called by FinancialModule.RegisterRoutes after SetupFinancialRoutes.
func SetupPhase11Routes(
	r *gin.Engine,
	dashboardHandler *handlers.DashboardHandler,
	authService *authServices.AuthService,
	authzService *authServices.AuthorizationService,
) {
	if dashboardHandler == nil {
		return
	}

	authMiddle := authMiddleware.NewAuthMiddleware(authService, authzService)
	api := r.Group("/api/v1")
	api.Use(authMiddle.RequireAuth())
	api.Use(sharedMiddleware.TenantContextMiddleware())
	api.Use(sharedMiddleware.DataAccessMiddleware())

	// Part B — Vendor payables aging
	// Static route registered BEFORE /:id group to satisfy Gin's static-before-dynamic rule.
	vendorRoutes := api.Group("/vendors")
	vendorRoutes.GET("/payables/aging", authMiddle.RequirePermission("financial", "read"), dashboardHandler.GetVendorPayablesAging)

	// Part C — Advance exposure summary
	// Registered BEFORE /:id/advances to respect Gin's static-before-dynamic rule.
	advRoutes := api.Group("/owners/advances")
	advRoutes.GET("/exposure-summary", authMiddle.RequirePermission("financial", "read"), dashboardHandler.GetAdvanceExposureSummary)

	// Part D — Dashboard aggregate endpoints
	dashRoutes := api.Group("/dashboards")
	dashRoutes.GET("/financial/expenses-summary", authMiddle.RequirePermission("financial", "read"), dashboardHandler.GetFinancialExpensesSummary)
	dashRoutes.GET("/agency/expenses-kpi", authMiddle.RequirePermission("financial", "read"), dashboardHandler.GetAgencyExpensesKPI)
	dashRoutes.GET("/property-manager/expenses-kpi", authMiddle.RequirePermission("financial", "read"), dashboardHandler.GetPropertyManagerExpensesKPI)
}

// SetupCollectionsRoutes wires the F2a Collections workspace read endpoint.
//
//	GET /api/v1/collections — CollectionsHandler.ListCollections
//
// Gated by the seeded `collections:view` permission (migration
// 20261016174858_provision_agency_financial_visibility_permissions.sql),
// which already grants agency_owner/agency_admin/finance_manager/accountant/
// agency_manager/office_manager — the same visibility-matrix permission the
// future Collections FE workspace card is scoped to (NOT the generic
// "financial"/"read" permission every other list in this file uses, since the
// task calls for the specific Collections permission once seeded). Called by
// FinancialModule.RegisterRoutes after SetupFinancialRoutes.
func SetupCollectionsRoutes(
	r *gin.Engine,
	collectionsHandler *handlers.CollectionsHandler,
	authService *authServices.AuthService,
	authzService *authServices.AuthorizationService,
) {
	if collectionsHandler == nil {
		return
	}

	authMiddle := authMiddleware.NewAuthMiddleware(authService, authzService)
	api := r.Group("/api/v1")
	api.Use(authMiddle.RequireAuth())
	api.Use(sharedMiddleware.TenantContextMiddleware())
	api.Use(sharedMiddleware.DataAccessMiddleware())

	api.GET("/collections", authMiddle.RequirePermission("collections", "view"), collectionsHandler.ListCollections)
}

// SetupArrearsRoutes wires the Arrears (Impayés) case-queue read endpoint.
// Gated on collections:view — the arrears queue is the collections/legal
// follow-up companion to the Collections workspace, held by the same roles
// (collections_agent + finance leadership) per the financial access matrix.
// Called by FinancialModule.RegisterRoutes after SetupCollectionsRoutes.
func SetupArrearsRoutes(
	r *gin.Engine,
	arrearsHandler *handlers.ArrearsHandler,
	promiseHandler *handlers.PaymentPromiseHandler,
	authService *authServices.AuthService,
	authzService *authServices.AuthorizationService,
) {
	if arrearsHandler == nil {
		return
	}

	authMiddle := authMiddleware.NewAuthMiddleware(authService, authzService)
	api := r.Group("/api/v1")
	api.Use(authMiddle.RequireAuth())
	api.Use(sharedMiddleware.TenantContextMiddleware())
	api.Use(sharedMiddleware.DataAccessMiddleware())

	api.GET("/arrears", authMiddle.RequirePermission("collections", "view"), arrearsHandler.ListArrears)

	// Payment promises (arrears case management). Read on collections:view,
	// write (create/resolve) on collections:manage.
	if promiseHandler != nil {
		api.GET("/arrears/promises", authMiddle.RequirePermission("collections", "view"), promiseHandler.ListPromises)
		api.GET("/arrears/promises/:id", authMiddle.RequirePermission("collections", "view"), promiseHandler.GetPromise)
		api.POST("/arrears/promises", authMiddle.RequirePermission("collections", "manage"), promiseHandler.CreatePromise)
		api.PATCH("/arrears/promises/:id", authMiddle.RequirePermission("collections", "manage"), promiseHandler.UpdatePromise)
	}
}

// SetupBankCatalogRoutes wires the Phase 1 cheque-payment bank catalog endpoints.
// Called by FinancialModule.RegisterRoutes after SetupFinancialRoutes.
// The bank catalog is a global reference table (no tenant_id, no RLS); all
// authenticated users may query it.  Only system administrators may write to it.
func SetupBankCatalogRoutes(
	r *gin.Engine,
	bankCatalogHandler *handlers.BankCatalogHandler,
	authService *authServices.AuthService,
	authzService *authServices.AuthorizationService,
) {
	if bankCatalogHandler == nil {
		return
	}

	authMiddle := authMiddleware.NewAuthMiddleware(authService, authzService)

	// All authenticated users can read the bank catalog.
	api := r.Group("/api/v1")
	api.Use(authMiddle.RequireAuth())
	api.Use(sharedMiddleware.TenantContextMiddleware())
	api.Use(sharedMiddleware.DataAccessMiddleware())

	// Bank catalog — read-only for all authenticated users.
	// NOTE: /search must be registered BEFORE /:id to avoid Gin routing ambiguity.
	bankRoutes := api.Group("/banks")
	{
		bankRoutes.GET("", bankCatalogHandler.ListBanks)
		bankRoutes.GET("/search", bankCatalogHandler.SearchBanks)
	}

	// Admin-only bank catalog management.
	adminBankRoutes := api.Group("/admin/banks")
	adminBankRoutes.Use(authMiddle.RequirePermission("system", "admin"))
	{
		adminBankRoutes.POST("", bankCatalogHandler.CreateBank)
	}
}

// SetupRenterStatementRoutes wires the agency Statements UI's renter-statement
// endpoints (list / generate-PDF / download). Called by
// FinancialModule.RegisterRoutes after SetupFinancialRoutes. Flag-independent:
// statements (once issued) are readable/downloadable regardless of the
// invoice-first go-forward flag.
func SetupRenterStatementRoutes(
	r *gin.Engine,
	renterStatementHandler *handlers.RenterStatementHandler,
	authService *authServices.AuthService,
	authzService *authServices.AuthorizationService,
) {
	if renterStatementHandler == nil {
		return
	}

	authMiddle := authMiddleware.NewAuthMiddleware(authService, authzService)

	api := r.Group("/api/v1")
	api.Use(authMiddle.RequireAuth())
	api.Use(sharedMiddleware.TenantContextMiddleware())
	api.Use(sharedMiddleware.DataAccessMiddleware())

	// Renter self-scoped avis d'échéance — canonical portal namespace
	// (GET /renters/me/statements), consistent with the other /renters/me endpoints.
	// Persona-gated (DataAccessMiddleware + the /renters/me allowlist) + own-scoped
	// inside the handler; NO financial:* permission.
	renterMe := api.Group("/renters/me")
	{
		renterMe.GET("/statements", renterStatementHandler.ListMyRenterStatements)
		renterMe.GET("/statements/:id/document", renterStatementHandler.GetMyRenterStatementDocument)
		renterMe.GET("/statements/:id/document/content", renterStatementHandler.GetMyRenterStatementDocumentContent)
	}

	statementRoutes := api.Group("/renter-statements")
	{
		// DEPRECATED alias for the self-scoped endpoints — canonical is
		// GET /renters/me/statements (above). Kept live with Deprecation/Link headers
		// for any client not yet migrated. Registered before the /:id routes; gin gives
		// the static "me" segment priority over the ":id" param.
		statementMeDeprecated := presentation.Deprecated(presentation.DeprecationInfo{
			Successor: "/api/v1/renters/me/statements",
			Message:   "Use /api/v1/renters/me/statements instead of /api/v1/renter-statements/me.",
		})
		statementRoutes.GET("/me", statementMeDeprecated, renterStatementHandler.ListMyRenterStatements)
		statementRoutes.GET("/me/:id/document", statementMeDeprecated, renterStatementHandler.GetMyRenterStatementDocument)
		statementRoutes.GET("/me/:id/document/content", statementMeDeprecated, renterStatementHandler.GetMyRenterStatementDocumentContent)

		// Agency Statements UI endpoints (financial:* permission required).
		statementRoutes.GET("", authMiddle.RequirePermission("financial", "read"), renterStatementHandler.ListRenterStatements)
		statementRoutes.GET("/:id/document", authMiddle.RequirePermission("financial", "read"), renterStatementHandler.GetRenterStatementDocument)
		statementRoutes.GET("/:id/document/content", authMiddle.RequirePermission("financial", "read"), renterStatementHandler.GetRenterStatementDocumentContent)
		// generate / send actions (PATCH-with-action, no verb URLs).
		statementRoutes.PATCH("/:id", authMiddle.RequirePermission("financial", "update"), renterStatementHandler.PatchRenterStatement)
	}
}

// SetupAdminRoutes registers platform-admin-only financial administration endpoints.
//
// Routes:
//
//	POST /api/v1/outbox/replay-transactions-to-ledger?tenant_id=<uuid>  (P5)
//	POST /api/v1/outbox/reconcile-owner-balances?tenant_id=<uuid>       (owner-balance non-accumulation remediation)
//
// Protected by RequireAuth + SystemAdminOnlyMiddleware.
func SetupAdminRoutes(
	r *gin.Engine,
	adminHandler *handlers.AdminHandler,
	authService *authServices.AuthService,
	authzService *authServices.AuthorizationService,
) {
	authMiddle := authMiddleware.NewAuthMiddleware(authService, authzService)

	adminGroup := r.Group("/api/v1/outbox")
	adminGroup.Use(authMiddle.RequireAuth())
	adminGroup.Use(sharedMiddleware.TenantContextMiddleware())
	adminGroup.Use(sharedMiddleware.SystemAdminOnlyMiddleware())
	{
		adminGroup.POST("/replay-transactions-to-ledger", adminHandler.ReplayTransactionsToLedger)
		adminGroup.POST("/reconcile-owner-balances", adminHandler.ReconcileOwnerBalances)
	}
}

// Mock implementations for development/testing
type MockEventBus struct{}

func (m *MockEventBus) Publish(ctx context.Context, event sharedDomain.DomainEvent) error {
	// Mock implementation - in production this would publish to event bus
	return nil
}

func (m *MockEventBus) Close() error {
	return nil
}

func (m *MockEventBus) Subscribe(topic string, handler sharedDomain.EventHandler) error {
	return nil
}

type MockLogger struct{}

func (m *MockLogger) Info(message string, fields ...sharedDomain.Field) {
	// Mock implementation - in production this would log to actual logger
}

func (m *MockLogger) Error(message string, fields ...sharedDomain.Field) {
	// Mock implementation - in production this would log to actual logger
}

func (m *MockLogger) Warn(message string, fields ...sharedDomain.Field) {
	// Mock implementation - in production this would log to actual logger
}

func (m *MockLogger) Debug(message string, fields ...sharedDomain.Field) {
	// Mock implementation - in production this would log to actual logger
}

func (m *MockLogger) Fatal(message string, fields ...sharedDomain.Field) {
	// Mock implementation - in production this would log to actual logger and exit
}

func (m *MockLogger) With(fields ...sharedDomain.Field) sharedDomain.Logger {
	// Mock implementation - in production this would return logger with fields
	return m
}

// Mock repository implementations
type MockInvoiceRepository struct{}

func (m *MockInvoiceRepository) FirstInvoiceExists(ctx context.Context, leaseID sharedDomain.ID, periodStart time.Time) (bool, error) {
	return false, nil
}

func (m *MockInvoiceRepository) RecurringInvoiceExists(ctx context.Context, leaseID sharedDomain.ID, periodStart time.Time) (bool, error) {
	return false, nil
}

func (m *MockInvoiceRepository) Create(ctx context.Context, invoice *domain.Invoice) error {
	return nil
}
func (m *MockInvoiceRepository) Update(ctx context.Context, invoice *domain.Invoice) error {
	return nil
}
func (m *MockInvoiceRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*domain.Invoice, error) {
	return &domain.Invoice{}, nil
}
func (m *MockInvoiceRepository) GetByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Invoice, int64, error) {
	return []*domain.Invoice{}, 0, nil
}
func (m *MockInvoiceRepository) GetByClient(ctx context.Context, clientID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Invoice, int64, error) {
	return []*domain.Invoice{}, 0, nil
}
func (m *MockInvoiceRepository) GetBySearch(ctx context.Context, tenantID sharedDomain.ID, query string, limit, offset int) ([]*domain.Invoice, int64, error) {
	return []*domain.Invoice{}, 0, nil
}
func (m *MockInvoiceRepository) GetByStatus(ctx context.Context, status domain.InvoiceStatus, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Invoice, int64, error) {
	return []*domain.Invoice{}, 0, nil
}
func (m *MockInvoiceRepository) GetOverdueInvoices(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Invoice, int64, error) {
	return []*domain.Invoice{}, 0, nil
}
func (m *MockInvoiceRepository) GetInvoiceStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.InvoiceStats, error) {
	return &domain.InvoiceStats{}, nil
}
func (m *MockInvoiceRepository) Delete(ctx context.Context, id sharedDomain.ID) error { return nil }
func (m *MockInvoiceRepository) GetByNumber(ctx context.Context, invoiceNumber string, tenantID sharedDomain.ID) (*domain.Invoice, error) {
	return &domain.Invoice{}, nil
}
func (m *MockInvoiceRepository) GetByDateRange(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time, limit, offset int) ([]*domain.Invoice, int64, error) {
	return []*domain.Invoice{}, 0, nil
}
func (m *MockInvoiceRepository) GetByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*domain.Invoice, error) {
	return []*domain.Invoice{}, nil
}
func (m *MockInvoiceRepository) GetOutstandingAmount(ctx context.Context, tenantID sharedDomain.ID) (sharedDomain.Money, error) {
	return sharedDomain.Money{}, nil
}
func (m *MockInvoiceRepository) GetRevenueByPeriod(ctx context.Context, tenantID sharedDomain.ID, period string, from, to time.Time) ([]*domain.RevenueData, error) {
	return []*domain.RevenueData{}, nil
}
func (m *MockInvoiceRepository) BulkUpdateStatus(ctx context.Context, invoiceIDs []sharedDomain.ID, status domain.InvoiceStatus) error {
	return nil
}
func (m *MockInvoiceRepository) BulkSend(ctx context.Context, invoiceIDs []sharedDomain.ID, sentBy sharedDomain.ID) error {
	return nil
}

type MockRevenueRepository struct{}

func (m *MockRevenueRepository) Create(ctx context.Context, revenue *domain.Revenue) error {
	return nil
}
func (m *MockRevenueRepository) Update(ctx context.Context, revenue *domain.Revenue) error {
	return nil
}
func (m *MockRevenueRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*domain.Revenue, error) {
	return &domain.Revenue{}, nil
}
func (m *MockRevenueRepository) GetByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Revenue, int64, error) {
	return []*domain.Revenue{}, 0, nil
}
func (m *MockRevenueRepository) GetRevenueStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.RevenueStats, error) {
	return &domain.RevenueStats{}, nil
}
func (m *MockRevenueRepository) GetRevenueGrowth(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time, interval string) ([]*domain.RevenueGrowth, error) {
	return []*domain.RevenueGrowth{}, nil
}
func (m *MockRevenueRepository) GetByPeriod(ctx context.Context, tenantID sharedDomain.ID, period string, limit, offset int) ([]*domain.Revenue, int64, error) {
	return []*domain.Revenue{}, 0, nil
}
func (m *MockRevenueRepository) GetBySource(ctx context.Context, source string, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Revenue, int64, error) {
	return []*domain.Revenue{}, 0, nil
}
func (m *MockRevenueRepository) GetByDateRange(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time) ([]*domain.Revenue, error) {
	return []*domain.Revenue{}, nil
}
func (m *MockRevenueRepository) GetRevenueByCategory(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) ([]*domain.CategoryRevenue, error) {
	return []*domain.CategoryRevenue{}, nil
}
func (m *MockRevenueRepository) GetProjectedRevenue(ctx context.Context, tenantID sharedDomain.ID, months int) ([]*domain.RevenueProjection, error) {
	return []*domain.RevenueProjection{}, nil
}
func (m *MockRevenueRepository) Delete(ctx context.Context, id sharedDomain.ID) error { return nil }

type MockTransactionRepository struct{}

func (m *MockTransactionRepository) Create(ctx context.Context, transaction *domain.Transaction) error {
	return nil
}
func (m *MockTransactionRepository) Update(ctx context.Context, transaction *domain.Transaction) error {
	return nil
}
func (m *MockTransactionRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*domain.Transaction, error) {
	return &domain.Transaction{}, nil
}
func (m *MockTransactionRepository) GetByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Transaction, int64, error) {
	return []*domain.Transaction{}, 0, nil
}
func (m *MockTransactionRepository) GetTransactionStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.TransactionStats, error) {
	return &domain.TransactionStats{}, nil
}
func (m *MockTransactionRepository) GetByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Transaction, int64, error) {
	return []*domain.Transaction{}, 0, nil
}
func (m *MockTransactionRepository) GetByAgent(ctx context.Context, agentID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Transaction, int64, error) {
	return []*domain.Transaction{}, 0, nil
}
func (m *MockTransactionRepository) GetByClient(ctx context.Context, clientID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Transaction, int64, error) {
	return []*domain.Transaction{}, 0, nil
}
func (m *MockTransactionRepository) GetByType(ctx context.Context, transactionType string, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Transaction, int64, error) {
	return []*domain.Transaction{}, 0, nil
}
func (m *MockTransactionRepository) GetByDateRange(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time, limit, offset int) ([]*domain.Transaction, int64, error) {
	return []*domain.Transaction{}, 0, nil
}
func (m *MockTransactionRepository) GetCommissionTransactions(ctx context.Context, agentID, tenantID sharedDomain.ID, from, to time.Time) ([]*domain.Transaction, error) {
	return []*domain.Transaction{}, nil
}
func (m *MockTransactionRepository) GetUnpaidCommissions(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.Transaction, error) {
	return []*domain.Transaction{}, nil
}
func (m *MockTransactionRepository) GetAgentPerformance(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) ([]*domain.AgentPerformance, error) {
	return []*domain.AgentPerformance{}, nil
}
func (m *MockTransactionRepository) Delete(ctx context.Context, id sharedDomain.ID) error { return nil }
func (m *MockTransactionRepository) FindByPropertyOwnerDate(ctx context.Context, propertyID, ownerID sharedDomain.ID, date time.Time, tenantID sharedDomain.ID) (*domain.Transaction, error) {
	return nil, nil
}

type MockPaymentRepository struct{}

func (m *MockPaymentRepository) Create(ctx context.Context, payment *domain.Payment) error {
	return nil
}
func (m *MockPaymentRepository) Update(ctx context.Context, payment *domain.Payment) error {
	return nil
}
func (m *MockPaymentRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*domain.Payment, error) {
	return &domain.Payment{}, nil
}
func (m *MockPaymentRepository) GetByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Payment, int64, error) {
	return []*domain.Payment{}, 0, nil
}
func (m *MockPaymentRepository) Delete(ctx context.Context, id sharedDomain.ID) error { return nil }
func (m *MockPaymentRepository) GetByExternalReference(ctx context.Context, externalRef string) (*domain.Payment, error) {
	return &domain.Payment{}, nil
}
func (m *MockPaymentRepository) GetByPayer(ctx context.Context, payerID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Payment, int64, error) {
	return []*domain.Payment{}, 0, nil
}
func (m *MockPaymentRepository) GetByPayee(ctx context.Context, payeeID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Payment, int64, error) {
	return []*domain.Payment{}, 0, nil
}
func (m *MockPaymentRepository) GetByStatus(ctx context.Context, status domain.PaymentStatus, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Payment, int64, error) {
	return []*domain.Payment{}, 0, nil
}
func (m *MockPaymentRepository) GetByDateRange(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time, limit, offset int) ([]*domain.Payment, int64, error) {
	return []*domain.Payment{}, 0, nil
}
func (m *MockPaymentRepository) GetByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*domain.Payment, error) {
	return []*domain.Payment{}, nil
}
func (m *MockPaymentRepository) GetByContract(ctx context.Context, contractID, tenantID sharedDomain.ID) ([]*domain.Payment, error) {
	return []*domain.Payment{}, nil
}
func (m *MockPaymentRepository) GetByInvoice(ctx context.Context, invoiceID, tenantID sharedDomain.ID) ([]*domain.Payment, error) {
	return []*domain.Payment{}, nil
}
func (m *MockPaymentRepository) GetPendingPayments(ctx context.Context, tenantID sharedDomain.ID, limit int) ([]*domain.Payment, error) {
	return []*domain.Payment{}, nil
}
func (m *MockPaymentRepository) GetFailedPayments(ctx context.Context, tenantID sharedDomain.ID, limit int) ([]*domain.Payment, error) {
	return []*domain.Payment{}, nil
}
func (m *MockPaymentRepository) GetRetryablePayments(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.Payment, error) {
	return []*domain.Payment{}, nil
}
func (m *MockPaymentRepository) GetExpiredPayments(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.Payment, error) {
	return []*domain.Payment{}, nil
}
func (m *MockPaymentRepository) GetPaymentStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.PaymentStats, error) {
	return &domain.PaymentStats{}, nil
}
func (m *MockPaymentRepository) GetPaymentVolumeByPeriod(ctx context.Context, tenantID sharedDomain.ID, period string, from, to time.Time) ([]*domain.PaymentVolume, error) {
	return []*domain.PaymentVolume{}, nil
}
func (m *MockPaymentRepository) GetCommissionPayments(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) ([]*domain.Payment, error) {
	return []*domain.Payment{}, nil
}
func (m *MockPaymentRepository) BulkUpdateStatus(ctx context.Context, paymentIDs []sharedDomain.ID, status domain.PaymentStatus, reason string) error {
	return nil
}
func (m *MockPaymentRepository) BulkCancel(ctx context.Context, paymentIDs []sharedDomain.ID, reason string, cancelledBy sharedDomain.ID) error {
	return nil
}
func (m *MockPaymentRepository) DeleteOldPayments(ctx context.Context, olderThan time.Time, limit int) (int64, error) {
	return 0, nil
}

type MockCommissionRepository struct{}

func (m *MockCommissionRepository) Create(ctx context.Context, commission *domain.Commission) error {
	return nil
}
func (m *MockCommissionRepository) Update(ctx context.Context, commission *domain.Commission) error {
	return nil
}
func (m *MockCommissionRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*domain.Commission, error) {
	return &domain.Commission{}, nil
}
func (m *MockCommissionRepository) GetByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Commission, int64, error) {
	return []*domain.Commission{}, 0, nil
}
func (m *MockCommissionRepository) GetByAgent(ctx context.Context, agentID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Commission, int64, error) {
	return []*domain.Commission{}, 0, nil
}
func (m *MockCommissionRepository) GetByStatus(ctx context.Context, status domain.CommissionStatus, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Commission, int64, error) {
	return []*domain.Commission{}, 0, nil
}
func (m *MockCommissionRepository) GetUnpaidCommissions(ctx context.Context, agentID, tenantID sharedDomain.ID) ([]*domain.Commission, error) {
	return []*domain.Commission{}, nil
}
func (m *MockCommissionRepository) GetPaidCommissions(ctx context.Context, agentID, tenantID sharedDomain.ID, from, to time.Time) ([]*domain.Commission, error) {
	return []*domain.Commission{}, nil
}
func (m *MockCommissionRepository) BulkMarkAsPaid(ctx context.Context, commissionIDs []sharedDomain.ID, paymentID sharedDomain.ID) error {
	return nil
}
func (m *MockCommissionRepository) GetCommissionStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.CommissionStats, error) {
	return &domain.CommissionStats{}, nil
}
func (m *MockCommissionRepository) GetByTransaction(ctx context.Context, transactionID sharedDomain.ID) (*domain.Commission, error) {
	return &domain.Commission{}, nil
}
func (m *MockCommissionRepository) GetByDateRange(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time, limit, offset int) ([]*domain.Commission, int64, error) {
	return []*domain.Commission{}, 0, nil
}
func (m *MockCommissionRepository) GetAgentCommissionSummary(ctx context.Context, agentID, tenantID sharedDomain.ID, from, to time.Time) (*domain.AgentCommissionSummary, error) {
	return &domain.AgentCommissionSummary{}, nil
}
func (m *MockCommissionRepository) Delete(ctx context.Context, id sharedDomain.ID) error { return nil }
