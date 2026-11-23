package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/auth/interfaces/http/middleware"
	"maagi/internal/modules/rental/presentation/handlers"
	"maagi/internal/shared/presentation"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// leaseSearchSunset is the Sunset advertised on the deprecated POST /search
// routes (leases, rent-payments, renters), superseded by the generic-query GETs
// (API simplification item 9). Pulled in to 2026-12-31 per the v2 plan (§1) now
// that the GET successors are live and the frontend no longer POSTs to /search.
const leaseSearchSunset = "Thu, 31 Dec 2026 00:00:00 GMT"

// renterCreateSunset is the Sunset advertised on the deprecated standalone
// POST /renters — superseded by the unified New Lease flow (POST /leases with a
// new_renter block). Kept fully working until the Sunset date.
const renterCreateSunset = "Mon, 15 Mar 2027 00:00:00 GMT"

// rentalActionSunset is the Sunset advertised on the deprecated action-verb POSTs
// (API simplification item 6), superseded by PATCH /<resource>/:id {action}.
const rentalActionSunset = "Mon, 15 Mar 2027 00:00:00 GMT"

// rentalActionDeprecated builds the shared Deprecated middleware for a legacy
// action-verb POST whose canonical successor is PATCH successorPath {action}.
func rentalActionDeprecated(successorPath, action string) gin.HandlerFunc {
	return presentation.Deprecated(presentation.DeprecationInfo{
		Successor: successorPath,
		Sunset:    rentalActionSunset,
		Message:   `Use PATCH ` + successorPath + ` with {"action":"` + action + `"}.`,
	})
}

// unifiedInvitationActionSunset is the Sunset advertised on the deprecated
// per-party renter-invitation resend/cancel endpoints below, superseded by
// the unified PATCH /api/v1/invitations/:id (action=revoke|resend).
const unifiedInvitationActionSunset = "Thu, 31 Dec 2026 00:00:00 GMT"

// unifiedInvitationActionDeprecated builds the shared Deprecated middleware
// for a legacy renter-invitation resend/cancel endpoint whose canonical
// successor is PATCH /api/v1/invitations/:id (action=revoke|resend,
// party_type=renter) — see cmd/api/bootstrap/modules/user.go.
func unifiedInvitationActionDeprecated(action string) gin.HandlerFunc {
	return presentation.Deprecated(presentation.DeprecationInfo{
		Successor: "/api/v1/invitations/:id",
		Sunset:    unifiedInvitationActionSunset,
		Message:   "Use PATCH /api/v1/invitations/:id with action=revoke|resend.",
	})
}

// SetupRentalRoutes sets up all rental-related routes
// Following Pattern B: Handlers are passed as parameters (created by RentalModule)
func SetupRentalRoutes(
	r *gin.Engine,
	leaseHandler *handlers.LeaseHandler,
	paymentHandler *handlers.PaymentHandler,
	renterHandler *handlers.RenterProfileHandler,
	prospectHandler *handlers.ProspectHandler,
	identityHandler *handlers.RenterIdentityHandler,
	settlementHandler *handlers.SettlementHandler,
	amendmentHandler *handlers.LeaseAmendmentHandler,
	autoRenewalHandler *handlers.LeaseAutoRenewalHandler,
	transferHandler *handlers.LeaseTransferHandler,
	reminderHandler *handlers.ReminderHandler,
	authMiddleware *middleware.AuthMiddleware,
) {
	// Apply CORS middleware globally for rental routes
	r.Use(authMiddleware.CORS())
	// Handlers are now passed as parameters - no duplication!

	// Setup base API group (no auth for health endpoints)
	api := r.Group("/api/v1")

	// Health endpoint (no auth required)
	api.GET("/rental/health", func(c *gin.Context) {
		presentation.SendSuccessResponse(c, http.StatusOK, "Rental module is healthy", gin.H{
			"status":  "healthy",
			"service": "rental",
			"version": "1.0.0",
		})
	})

	// Apply authentication and data access middleware to authenticated rental routes
	authAPI := r.Group("/api/v1")
	authAPI.Use(authMiddleware.RequireAuth())
	authAPI.Use(sharedMiddleware.TenantContextMiddleware())
	authAPI.Use(sharedMiddleware.DataAccessMiddleware())

	// Lease routes.
	// API simplification: canonical path is now /api/v1/leases; the
	// /api/v1/rental/leases alias stays deprecated (Sunset) for one grace
	// period, then flips to 410. Registered under both prefixes via a closure.
	registerLeaseRoutes := func(leases *gin.RouterGroup) {
		leases.POST("", authMiddleware.RequirePermission("leases", "create"), leaseHandler.CreateLease)
		leases.GET("", leaseHandler.ListLeases)
		leases.GET("/export", leaseHandler.ExportLeasesCSV) // Must be before /:id to avoid conflict
		leases.GET("/stats", leaseHandler.GetLeaseStats)    // Must be before /:id to avoid conflict
		leases.GET("/:id", leaseHandler.GetLease)
		leases.GET("/:id/invoice-preview", leaseHandler.GetInvoicePreview)
		leases.GET("/:id/payment-summary", leaseHandler.GetPaymentSummary)
		// PUT /:id was removed in Phase 4 (410 Gone, past sunset 2026-08-07) and
		// its registration dropped in Phase 5 — use PATCH. It now 404s.
		leases.PATCH("/:id", authMiddleware.RequirePermission("leases", "write"), leaseHandler.PatchLease) // Partial-update with full field coverage (F6 fix).

		// Unified transition handler (preferred)
		leases.GET("/:id/transitions", leaseHandler.GetLeaseAvailableTransitions)
		leases.POST("/:id/transition", leaseHandler.TransitionLease)

		// Lease lifecycle management (API item 6): deprecated action-verb POSTs —
		// superseded by PATCH /leases/:id {"action":...} (see PatchLease).
		leases.POST("/:id/sign", rentalActionDeprecated("/api/v1/leases/:id", "sign"), leaseHandler.SignLease)
		leases.POST("/:id/activate", rentalActionDeprecated("/api/v1/leases/:id", "activate"), leaseHandler.ActivateLease)
		leases.POST("/:id/terminate", rentalActionDeprecated("/api/v1/leases/:id", "terminate"), leaseHandler.TerminateLease)
		leases.POST("/:id/cancel", rentalActionDeprecated("/api/v1/leases/:id", "cancel"), leaseHandler.CancelLease) // Cancel draft/pending leases
		leases.POST("/:id/renew", rentalActionDeprecated("/api/v1/leases/:id", "renew"), leaseHandler.RenewLease)
		leases.POST("/:id/validate", leaseHandler.ValidateLease) // no PATCH successor (validation check, not a transition)

		// Lease party management (multi-party leases)
		leases.POST("/:id/parties", leaseHandler.AddLeaseParty)
		leases.GET("/:id/parties", leaseHandler.GetLeaseParties)
		leases.PATCH("/:id/parties/:party_id", leaseHandler.UpdateLeaseParty)
		leases.DELETE("/:id/parties/:party_id", leaseHandler.RemoveLeaseParty)

		// Bulk operations
		leases.POST("/bulk/status", leaseHandler.BulkUpdateLeaseStatus)

		// Lease queries
		leases.GET("/active", leaseHandler.GetActiveLeases)
		leases.GET("/expiring", leaseHandler.GetExpiringLeases)
		// Deprecated: superseded by GET /leases?<field>=<op>:<value> (generic query
		// framework, API simplification item 9). Kept live through the sunset window;
		// the GET covers the equality filters + free-text + sort. See
		// docs/proposals/api-simplification/generic-query-filtering.md.
		leases.POST("/search",
			presentation.Deprecated(presentation.DeprecationInfo{
				Successor: "/api/v1/leases",
				Sunset:    leaseSearchSunset,
				Message:   "Use GET /api/v1/leases with query params (e.g. ?status=active&sort=start_date:desc).",
			}),
			leaseHandler.SearchLeases)

		// Lease payments (nested under lease) - moved to avoid conflict with :id
		leases.GET("/:id/payments", paymentHandler.GetPaymentsByLease)

		// Settlement routes (for terminated leases)
		if settlementHandler != nil {
			leases.POST("/:id/settlement/calculate", settlementHandler.CalculateSettlement)
			leases.GET("/:id/settlement", settlementHandler.GetSettlement)
			leases.POST("/:id/settlement/deductions", settlementHandler.AddDeduction)
			leases.POST("/:id/settlement/finalize", settlementHandler.FinalizeSettlement)
		}

		// Amendment routes (for active leases)
		if amendmentHandler != nil {
			leases.POST("/:id/amendments", amendmentHandler.CreateAmendment)
			leases.GET("/:id/amendments", amendmentHandler.ListAmendments)
			leases.GET("/:id/amendments/:amendment_id", amendmentHandler.GetAmendment)
			leases.PATCH("/:id/amendments/:amendment_id", amendmentHandler.UpdateAmendment)
			leases.POST("/:id/amendments/:amendment_id/approve", amendmentHandler.ApproveAmendment)
			leases.POST("/:id/amendments/:amendment_id/reject", amendmentHandler.RejectAmendment)
		}

		// Auto-renewal routes
		if autoRenewalHandler != nil {
			leases.POST("/:id/opt-out-renewal", autoRenewalHandler.OptOutRenewal)
		}

		// Design A: GET/PATCH /:id/first-payment removed — the first payment
		// is now a regular rent_payments row (payment_kind='first_payment')
		// surfaced and operated on via the existing rental/payments endpoints.

		// Transfer routes (for active leases)
		if transferHandler != nil {
			leases.POST("/:id/transfers", transferHandler.CreateTransfer)
			leases.GET("/:id/transfers", transferHandler.ListTransfers)
			leases.GET("/:id/transfers/:transfer_id", transferHandler.GetTransfer)
			leases.PATCH("/:id/transfers/:transfer_id", transferHandler.UpdateTransfer)
			leases.POST("/:id/transfers/:transfer_id/approve", transferHandler.ApproveTransfer)
			leases.POST("/:id/transfers/:transfer_id/reject", transferHandler.RejectTransfer)
			leases.POST("/:id/transfers/:transfer_id/cancel", transferHandler.CancelTransfer)
		}
	}
	registerLeaseRoutes(authAPI.Group("/leases"))

	// Payment routes (rent payments).
	// Canonical path is /api/v1/rent-payments — NOT /payments, which the financial
	// module owns (invoice/gateway payments); a bare /payments would collide.
	// /api/v1/rental/payments stays a deprecated alias (Sunset) for one grace period.
	registerRentPaymentRoutes := func(payments *gin.RouterGroup) {
		payments.POST("", paymentHandler.CreatePayment)
		payments.GET("", paymentHandler.ListPayments)
		payments.GET("/:id", paymentHandler.GetPayment)
		payments.GET("/:id/events", paymentHandler.GetPaymentEvents)
		payments.PATCH("/:id", paymentHandler.PatchPayment)

		// Payment processing: superseded by PATCH /rent-payments/:id {"action":...}
		// (see PatchPayment). These handlers already emit RFC 8594 deprecation
		// headers + a Prometheus counter via the module-local deprecation helper
		// (handlers/deprecation.go), so no route-level Deprecated middleware is
		// added here — that would double-emit conflicting headers. (Migrating that
		// local helper to the shared presentation.Deprecated utility is tracked
		// separately.)
		payments.POST("/:id/process", paymentHandler.ProcessPayment)
		payments.POST("/:id/late-fee", paymentHandler.ApplyLateFee)
		payments.POST("/:id/refund", paymentHandler.RefundPayment)

		// Payment queries
		payments.GET("/overdue", paymentHandler.GetOverduePayments)
		payments.GET("/pending", paymentHandler.GetPendingPayments)
		payments.GET("/due-in-range", paymentHandler.GetPaymentsDueInRange)
		// Deprecated: superseded by GET /rent-payments (+ the dedicated query
		// endpoints above) — API item 9. No client uses this POST. A fuller
		// generic-query GET for payments is deferred until the payment repo gains
		// a pilot pool + broader filter support (the list handler is bespoke:
		// lease_id + clearance_status branches).
		payments.POST("/search",
			presentation.Deprecated(presentation.DeprecationInfo{
				Successor: "/api/v1/rent-payments",
				Sunset:    leaseSearchSunset,
				Message:   "Use GET /api/v1/rent-payments (filters: lease_id, clearance_status) or the /overdue, /pending, /due-in-range query endpoints.",
			}),
			paymentHandler.SearchPayments)

		// Financial reporting
		payments.GET("/financial-summary", paymentHandler.GetFinancialSummary)

		// Batch operations
		payments.POST("/process-overdue", paymentHandler.ProcessOverduePayments)
	}
	// Canonical (flattened, distinct-from-financial) path.
	registerRentPaymentRoutes(authAPI.Group("/rent-payments"))

	// Reminder routes (manual trigger for testing / admin use).
	// Canonical /api/v1/reminders; /api/v1/rental/reminders deprecated alias.
	if reminderHandler != nil {
		registerReminderRoutes := func(reminders *gin.RouterGroup) {
			reminders.POST("/process", reminderHandler.ProcessReminders)
		}
		registerReminderRoutes(authAPI.Group("/reminders"))
	}

	// =============================================================================
	// PREFERRED ROUTES: /api/v1/rental/renters (new terminology)
	// =============================================================================
	// These are the preferred endpoints. Use these for new integrations.
	// Canonical /api/v1/renters; /api/v1/rental/renters kept as a deprecated alias.
	registerRenterRoutes := func(renters *gin.RouterGroup) {
		// Standalone renter creation is deprecated as a PRIMARY entry — the unified
		// New Lease flow (POST /leases with a new_renter block) is the successor.
		// Kept fully working (still-live 2xx) with Sunset headers until the date.
		renters.POST("", presentation.Deprecated(presentation.DeprecationInfo{
			Successor: "/api/v1/leases",
			Sunset:    renterCreateSunset,
			Message:   "Create a renter as part of a lease via POST /api/v1/leases with a new_renter block",
		}), authMiddleware.RequirePermission("renters", "create"), renterHandler.CreateRenterProfile)
		renters.GET("", renterHandler.ListRenterProfiles)
		renters.GET("/export", renterHandler.ExportRentersCSV)      // Export must be before /:id to avoid conflict
		renters.GET("/codes/:code", renterHandler.FindRenterByCode) // Lookup by renter code (e.g. R-ABCDE)
		renters.GET("/:id", renterHandler.GetRenterProfile)
		renters.PUT("/:id", authMiddleware.RequirePermission("renters", "write"), renterHandler.UpdateRenterProfile)
		// Canonical: partial update + verification transitions via {"action":...}.
		renters.PATCH("/:id", authMiddleware.RequirePermission("renters", "write"), renterHandler.PatchRenterProfile)
		renters.DELETE("/:id", authMiddleware.RequirePermission("renters", "delete"), renterHandler.DeleteRenterProfile)

		// Alternative lookup by user ID
		renters.GET("/by-user/:user_id", renterHandler.GetRenterProfileByUserID)

		// Profile data management
		renters.PUT("/:id/employment", renterHandler.SetEmploymentInfo)
		renters.PUT("/:id/financial", renterHandler.SetFinancialInfo)
		renters.PUT("/:id/preferences", renterHandler.SetRentalPreferences)
		renters.POST("/:id/rental-history", renterHandler.AddRentalHistory)
		renters.POST("/:id/references", renterHandler.AddReference)
		renters.POST("/:id/documents", renterHandler.UploadDocument)
		renters.GET("/:id/documents", renterHandler.ListDocuments)

		// Verification management (API item 6): deprecated action-verb POSTs —
		// superseded by PATCH /renters/:id {"action":"verify|reject"}.
		renters.POST("/:id/verify", rentalActionDeprecated("/api/v1/renters/:id", "verify"), renterHandler.VerifyTenant)
		renters.POST("/:id/reject", rentalActionDeprecated("/api/v1/renters/:id", "reject"), renterHandler.RejectTenant)

		// Profile queries
		renters.GET("/pending-verification", renterHandler.GetPendingVerification)
		renters.GET("/verified", renterHandler.GetVerifiedTenants)
		// Deprecated: superseded by GET /renters?<field>=<op>:<value> (generic query
		// framework, API item 9). Kept live through the sunset window.
		renters.POST("/search",
			presentation.Deprecated(presentation.DeprecationInfo{
				Successor: "/api/v1/renters",
				Sunset:    leaseSearchSunset,
				Message:   "Use GET /api/v1/renters with query params (e.g. ?status=active&type=individual&q=diallo).",
			}),
			renterHandler.SearchRenterProfiles)

		// Lease qualification
		renters.GET("/:id/verify-for-lease", renterHandler.VerifyTenantForLease)

		// Renter portal: my own invoices (self-scoped via JWT; /me is allowlisted
		// for renters). Registered before /:id — gin gives the static "me" segment
		// priority over the ":id" param.
		renters.GET("/me/invoices", renterHandler.GetMyInvoices)

		// Renter invoices (agency, by renter id)
		renters.GET("/:id/invoices", renterHandler.GetRenterInvoices)

		// Renter Account Statement (agency, by renter id) — the computed,
		// non-persisted cumulative ledger (opening → charges → payments →
		// running balance). Optional ?lease_id=/?from=/?to= query params. See
		// docs/proposals/agency/renter-statements-and-document-culture.md §4/§6
		// (build order step 2).
		renters.GET("/:id/account-statement",
			authMiddleware.RequirePermission("agency_financials", "view"),
			renterHandler.GetRenterAccountStatement)

		// HTML preview (no persist) of the Renter Account Statement, for the
		// statements workspace's review drawer — same permission as the
		// computed-statement endpoint above.
		renters.GET("/:id/account-statement/preview",
			authMiddleware.RequirePermission("agency_financials", "view"),
			renterHandler.PreviewRenterAccountStatement)

		// Renter portal invitation management.
		// Resend/cancel are deprecated — superseded by the unified
		// PATCH /api/v1/invitations/:id (action=revoke|resend, party_type=renter).
		// Send (creating the invitation) has no PATCH equivalent yet and stays
		// as-is; see the unified POST /api/v1/invitations (party_type=renter)
		// for its own canonical surface.
		renters.POST("/:id/invite", renterHandler.SendRenterInvitation)
		renters.POST("/:id/invite/resend",
			unifiedInvitationActionDeprecated("resend"),
			renterHandler.ResendRenterInvitation)
		renters.DELETE("/:id/invite",
			unifiedInvitationActionDeprecated("revoke"),
			renterHandler.CancelRenterInvitation)

		// Identity data management (encrypted/sensitive data)
		// Only register if identity handler is available (encryption infrastructure enabled)
		if identityHandler != nil {
			renters.GET("/:id/identity", identityHandler.GetRenterIdentityMasked)
			renters.GET("/:id/identity/full", identityHandler.GetRenterIdentityFull)
			renters.PUT("/:id/identity", identityHandler.UpdateRenterIdentity)
			renters.POST("/:id/identity/verify", identityHandler.VerifyRenterIdentity)
			renters.POST("/:id/identity/reject", identityHandler.RejectRenterIdentity)
		}
	}
	registerRenterRoutes(authAPI.Group("/renters"))

	// Prospect routes (prospect-to-renter workflow).
	// API simplification: the canonical path is now /api/v1/prospects (the
	// /rental namespace is being retired). /api/v1/rental/prospects stays as a
	// deprecated alias (Sunset header) for one grace period, then flips to 410.
	registerProspectRoutes := func(prospects *gin.RouterGroup) {
		// Prospect lifecycle management
		prospects.POST("", prospectHandler.CreateProspect)
		prospects.GET("", prospectHandler.ListProspects)
		prospects.GET("/:id", prospectHandler.GetProspect)
		prospects.PUT("/:id", prospectHandler.UpdateProspect)
		// Canonical: partial update + workflow transitions via {"action":...}.
		prospects.PATCH("/:id", prospectHandler.PatchProspect)
		prospects.DELETE("/:id", prospectHandler.DeleteProspect)

		// Unified transition handler (preferred)
		prospects.POST("/:id/transition", prospectHandler.TransitionProspect)
		prospects.GET("/:id/transitions", prospectHandler.GetAvailableTransitions)

		// Proforma lifecycle (create-lease UX consolidation): terms on the draft lease, versions + states.
		prospects.GET("/:id/proforma", prospectHandler.GetProforma)
		prospects.PATCH("/:id/proforma", prospectHandler.PatchProforma)
		prospects.PUT("/:id/lease-terms", prospectHandler.PutLeaseTerms)
		// Agency-owner decision on terms that differ from the agency defaults.
		prospects.PATCH("/:id/proforma/versions/:version", authMiddleware.RequirePermission("leases", "approve_terms"), prospectHandler.DecideProformaApproval)

		// Application submission and workflow (API item 6): deprecated action-verb
		// POSTs — superseded by PATCH /prospects/:id {"action":...}.
		prospects.POST("/:id/submit-application", rentalActionDeprecated("/api/v1/prospects/:id", "submit_application"), prospectHandler.SubmitApplication)
		prospects.POST("/:id/start-vetting", rentalActionDeprecated("/api/v1/prospects/:id", "start_vetting"), prospectHandler.StartVetting)
		prospects.POST("/:id/approve", rentalActionDeprecated("/api/v1/prospects/:id", "approve"), prospectHandler.ApproveProspect)
		prospects.POST("/:id/reject", rentalActionDeprecated("/api/v1/prospects/:id", "reject"), prospectHandler.RejectProspect)
		prospects.POST("/:id/convert-to-renter", rentalActionDeprecated("/api/v1/prospects/:id", "convert_to_renter"), prospectHandler.ConvertToRenter)

		// Vetting workflow status
		prospects.GET("/:id/vetting-status", prospectHandler.GetVettingStatus)
	}
	registerProspectRoutes(authAPI.Group("/prospects"))
}
