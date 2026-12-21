package routes

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	authMiddleware "maagi/internal/modules/auth/interfaces/http/middleware"
	"maagi/internal/modules/tax/application/services"
	"maagi/internal/modules/tax/infrastructure/repositories"
	"maagi/internal/modules/tax/presentation/handlers"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/encryption"
	"maagi/internal/shared/infrastructure/messaging/outbox"
	"maagi/internal/shared/presentation"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// taxAccountActionSunset is the Sunset advertised on the deprecated tax-account
// action-verb POSTs, superseded by PATCH /tax/accounts/:id { action } (API item 6).
const taxAccountActionSunset = "Mon, 15 Mar 2027 00:00:00 GMT"

// taxAccountActionDeprecation is a thin adapter over the shared
// presentation.Deprecated middleware for the tax-account action-verb POSTs.
func taxAccountActionDeprecation(action string) gin.HandlerFunc {
	return presentation.Deprecated(presentation.DeprecationInfo{
		Successor: "/api/v1/tax/accounts/:id",
		Sunset:    taxAccountActionSunset,
		Message:   `Use PATCH /api/v1/tax/accounts/:id with {"action":"` + action + `"} instead.`,
	})
}

// requirePermissionFunc builds a middleware enforcing resource:action
// (AuthMiddleware.RequirePermission in production).
type requirePermissionFunc func(resource, action string) gin.HandlerFunc

// taxPermissionGate gates the tax route group by HTTP method: reads (GET, HEAD,
// OPTIONS) require tax:view, everything else — every create, change or delete
// of tax data — requires tax:manage. Choosing by method rather than per route
// means a write route added later cannot silently fall back to tax:view.
func taxPermissionGate(require requirePermissionFunc) gin.HandlerFunc {
	view := require("tax", "view")
	manage := require("tax", "manage")
	planPropose := require("tax", "plan_propose")
	return func(c *gin.Context) {
		if isTaxReadMethod(c.Request.Method) {
			view(c)
			return
		}
		// Funding plans have their own write permission (docs/proposals/owner/tax, section 7.3).
		if isFundingPlanPath(c.FullPath()) {
			planPropose(c)
			return
		}
		manage(c)
	}
}

// fundingPlanPathPrefix is the agency funding plan route group, whose writes need tax:plan_propose.
const fundingPlanPathPrefix = "/api/v1/tax/funding-plans"

func isFundingPlanPath(path string) bool {
	return path == fundingPlanPathPrefix || strings.HasPrefix(path, fundingPlanPathPrefix+"/")
}

func isTaxReadMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	}
	return false
}

// SetupTaxRoutes sets up all tax routes with tenant isolation
// This is the backward-compatible version that creates its own PropertyTaxAccountService.
// pool is the RLS-fenced pgx pool the sqlc property-tax-account repository runs on.
func SetupTaxRoutes(r *gin.Engine, pool *pgxpool.Pool, encryptor *encryption.FieldEncryptor, outboxStore *outbox.OutboxStore) {
	// Create the service internally (sqlc/pgx repo + pgx TxManager)
	ptaRepo := repositories.NewSqlcPropertyTaxAccountRepository(pool, encryptor)
	propertyTaxAccountService := services.NewPropertyTaxAccountService(ptaRepo, database.NewPgxTxManager(pool), nil, outboxStore)
	propertyTaxAccountService.SetOwnerTypeReader(repositories.NewSqlcDeclarationFeeReader(pool))
	SetupTaxRoutesWithService(r, pool, encryptor, outboxStore, propertyTaxAccountService)
}

// SetupTaxRoutesWithService sets up all tax routes with a pre-created PropertyTaxAccountService
// This allows the service to be shared with other modules (like Import)
// Deprecated: Use SetupTaxRoutesWithServices instead for full control over services
func SetupTaxRoutesWithService(r *gin.Engine, pool *pgxpool.Pool, encryptor *encryption.FieldEncryptor, outboxStore *outbox.OutboxStore, propertyTaxAccountService *services.PropertyTaxAccountService) {
	reportsService := services.NewTaxReportsService(repositories.NewTaxReportsReader(pool))
	SetupTaxRoutesWithServices(r, pool, encryptor, outboxStore, propertyTaxAccountService, reportsService, nil, nil)
}

// TaxRoutesOption customizes SetupTaxRoutesWithServices.
type TaxRoutesOption func(*taxRoutesConfig)

type taxRoutesConfig struct {
	tenantCountry handlers.TenantCountryFunc
	agencyPolicy  services.AgencyFeePolicyReader
	declaration   services.AgencyDeclarationSettings
	ownerResolver handlers.OwnerResolver
	planNotifier  services.FundingPlanNotifier
	proofs        *services.WithholdingProofService
}

// WithWithholdingProofs supplies the renter withholding proof service (built by the bootstrap with its
// readers, credits and official request channels) behind /tax/withholding-proofs. Without it those routes
// are not registered.
func WithWithholdingProofs(svc *services.WithholdingProofService) TaxRoutesOption {
	return func(c *taxRoutesConfig) { c.proofs = svc }
}

// WithOwnerResolver supplies the lookup from the authenticated portal user to the owner record, which scopes
// the owner portal funding plan endpoints (/owners/me/tax/funding-plans). Without it they answer with
// tax.funding_plan.owner_not_resolved.
func WithOwnerResolver(fn handlers.OwnerResolver) TaxRoutesOption {
	return func(c *taxRoutesConfig) { c.ownerResolver = fn }
}

// WithFundingPlanNotifier supplies the notifier that tells an owner a plan version waits for sign-off.
func WithFundingPlanNotifier(n services.FundingPlanNotifier) TaxRoutesOption {
	return func(c *taxRoutesConfig) { c.planNotifier = n }
}

// WithAgencyDeclarationSettings supplies the agency's overrides of the internal declaration calendar.
func WithAgencyDeclarationSettings(r services.AgencyDeclarationSettings) TaxRoutesOption {
	return func(c *taxRoutesConfig) { c.declaration = r }
}

// WithAgencyFeePolicy supplies the agency's declaration fee policy (the tax.declaration_fee.* settings).
// Without it the fee preview and the forgone fees report use the scale.
func WithAgencyFeePolicy(r services.AgencyFeePolicyReader) TaxRoutesOption {
	return func(c *taxRoutesConfig) { c.agencyPolicy = r }
}

// WithTenantCountry supplies the tenant's ISO country lookup used by the rule-set endpoints (rules are
// per tenant country, not per regulatory profile). Without it the rule-set endpoints answer with
// tax.country_unknown.
func WithTenantCountry(fn handlers.TenantCountryFunc) TaxRoutesOption {
	return func(c *taxRoutesConfig) { c.tenantCountry = fn }
}

// SetupTaxRoutesWithServices sets up all tax routes with pre-created services
// This is the preferred method as it allows full control over service initialization
// Pass nil for statementService if document generation is not yet available;
// call SetupTaxStatementRoutes separately once it is.
func SetupTaxRoutesWithServices(
	r *gin.Engine,
	pool *pgxpool.Pool,
	encryptor *encryption.FieldEncryptor,
	outboxStore *outbox.OutboxStore,
	propertyTaxAccountService *services.PropertyTaxAccountService,
	reportsService *services.TaxReportsService,
	statementService *services.TaxStatementService,
	authMw *authMiddleware.AuthMiddleware,
	opts ...TaxRoutesOption,
) {
	cfg := &taxRoutesConfig{}
	for _, o := range opts {
		o(cfg)
	}
	// Public health endpoint (no auth required)
	r.GET("/api/v1/tax/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"success": true,
			"message": "Tax module is healthy",
			"data": gin.H{
				"status":  "healthy",
				"module":  "tax",
				"version": "2.0.0",
			},
		})
	})

	// Initialize consolidated repository and service for assessments
	consolidatedRepo := repositories.NewConsolidatedTaxRepository(pool, encryptor)
	consolidatedService := services.NewConsolidatedTaxService(repositories.NewConsolidatedTaxStore(pool, consolidatedRepo, outboxStore))
	consolidatedHandler := handlers.NewConsolidatedTaxHandler(consolidatedService)

	// Use the provided property tax account service
	propertyTaxAccountHandler := handlers.NewPropertyTaxAccountHandler(propertyTaxAccountService)

	// Apply authentication and data access control middleware to all tax routes
	api := r.Group("/api/v1")
	api.Use(sharedMiddleware.AuthMiddleware())
	api.Use(sharedMiddleware.TenantContextMiddleware())
	api.Use(sharedMiddleware.DataAccessMiddleware())
	// Financial access matrix: reads need tax:view; every write (POST/PUT/PATCH/
	// DELETE) needs tax:manage. Guarded so the deprecated nil-authMw wrappers
	// still function (production always passes a real authMw).
	if authMw != nil {
		api.Use(taxPermissionGate(authMw.RequirePermission))
	}

	// Property Tax Account Routes (/api/v1/tax/accounts)
	// Owner-level tax registration accounts (NCC/Tax ID per jurisdiction)
	taxAccounts := api.Group("/tax/accounts")
	{
		// List all property tax accounts (paginated)
		taxAccounts.GET("", propertyTaxAccountHandler.ListAccounts)

		// Create a new property tax account
		taxAccounts.POST("", propertyTaxAccountHandler.CreateAccount)

		// Lookup or create by owner code (for imports)
		taxAccounts.POST("/lookup", propertyTaxAccountHandler.LookupOrCreate)

		// Get property tax account by ID (masked response)
		taxAccounts.GET("/:id", propertyTaxAccountHandler.GetAccount)

		// Get property tax account with full unmasked data (audited)
		taxAccounts.GET("/:id/full", propertyTaxAccountHandler.GetAccountFull)

		// Update property tax account
		// PATCH dispatches partial update + actions (suspend/activate) via {action}.
		taxAccounts.PATCH("/:id", propertyTaxAccountHandler.PatchAccount)

		// Delete property tax account
		taxAccounts.DELETE("/:id", propertyTaxAccountHandler.DeleteAccount)

		// Set/update account number (encrypted)
		taxAccounts.PUT("/:id/account-number", propertyTaxAccountHandler.SetAccountNumber)

		// Status transitions (API item 6): deprecated action-verb POSTs — use
		// PATCH /tax/accounts/:id { "action": "suspend|activate" }.
		taxAccounts.POST("/:id/suspend", taxAccountActionDeprecation("suspend"), propertyTaxAccountHandler.SuspendAccount)
		taxAccounts.POST("/:id/activate", taxAccountActionDeprecation("activate"), propertyTaxAccountHandler.ActivateAccount)

		// List by owner
		taxAccounts.GET("/owner/:owner_id", propertyTaxAccountHandler.ListByOwner)
	}

	// Fiscal profiles, taxable assets and rule sets (property tax redesign P0.1). Reads are tax:view and
	// writes tax:manage through the method gate above.
	country := cfg.tenantCountry
	if country == nil {
		country = func(*gin.Context, sharedDomain.ID) string { return "" }
	}
	fiscalHandler := handlers.NewFiscalHandler(services.NewFiscalService(
		repositories.NewSqlcPropertyFiscalProfileRepository(pool),
		repositories.NewSqlcTaxableAssetRepository(pool),
		database.NewPgxTxManager(pool),
		nil,
	).WithFeePolicy(cfg.agencyPolicy, repositories.NewSqlcDeclarationFeeReader(pool), repositories.NewSqlcPropertyTaxAccountRepository(pool, nil)).WithDeclarationSettings(cfg.declaration), country)

	fiscalProfiles := api.Group("/tax/fiscal-profiles")
	{
		fiscalProfiles.GET("", fiscalHandler.ListFiscalProfiles)
		fiscalProfiles.POST("", fiscalHandler.CreateFiscalProfile)
		fiscalProfiles.GET("/:id", fiscalHandler.GetFiscalProfile)
	}

	taxableAssets := api.Group("/tax/taxable-assets")
	{
		taxableAssets.GET("", fiscalHandler.ListTaxableAssets)
		taxableAssets.POST("", fiscalHandler.CreateTaxableAsset)
		taxableAssets.GET("/:id", fiscalHandler.GetTaxableAsset)
		taxableAssets.PATCH("/:id", fiscalHandler.UpdateTaxableAsset)
		taxableAssets.DELETE("/:id", fiscalHandler.DeleteTaxableAsset)
		taxableAssets.POST("/:id/properties", fiscalHandler.LinkProperty)
		taxableAssets.DELETE("/:id/properties/:link_id", fiscalHandler.UnlinkProperty)
	}

	api.GET("/tax/rules-catalog", fiscalHandler.ListRulesCatalog)
	api.GET("/tax/authority", fiscalHandler.GetTaxAuthority)

	// Owner-approved tax funding plans (P0.3): reads tax:view, writes tax:plan_propose (see taxPermissionGate).
	fundingRepo := repositories.NewSqlcFundingPlanRepository(pool)
	var planEvents services.EventSaver
	if outboxStore != nil {
		planEvents = outboxStore
	}
	fundingService := services.NewFundingPlanService(fundingRepo, fundingRepo, database.NewPgxTxManager(pool), planEvents)
	if cfg.planNotifier != nil {
		fundingService.WithNotifier(cfg.planNotifier)
	}
	fundingHandler := handlers.NewFundingPlanHandler(fundingService, cfg.ownerResolver)
	fundingPlans := api.Group("/tax/funding-plans")
	{
		fundingPlans.GET("", fundingHandler.ListPlans)
		fundingPlans.POST("", fundingHandler.CreateVersion)
		fundingPlans.GET("/:id", fundingHandler.GetPlan)
		fundingPlans.PATCH("/versions/:id", fundingHandler.PatchVersion)
	}

	// Owner portal: the authenticated owner lists their plans and approves or rejects a proposed version.
	// No tax permission: the owner resolves from the portal user and only their own plans are visible.
	portal := r.Group("/api/v1")
	portal.Use(sharedMiddleware.AuthMiddleware())
	portal.Use(sharedMiddleware.TenantContextMiddleware())
	portal.Use(sharedMiddleware.DataAccessMiddleware())
	ownerPlans := portal.Group("/owners/me/tax/funding-plans")
	{
		ownerPlans.GET("", fundingHandler.ListMyPlans)
		ownerPlans.PATCH("/versions/:id", fundingHandler.DecideMyVersion)
	}

	// Renter withholding proofs (property tax redesign §6.2 part 5, P1.1 WH-c).
	if cfg.proofs != nil {
		proofHandler := handlers.NewWithholdingProofHandler(cfg.proofs)
		proofs := api.Group("/tax/withholding-proofs")
		proofs.GET("", proofHandler.List)
		proofs.GET("/:id", proofHandler.Get)
		proofs.PATCH("/:id", proofHandler.Update)
		proofs.POST("/:id/documents", proofHandler.AddDocument)
		proofs.DELETE("/:id/documents/:document_id", proofHandler.RemoveDocument)
	}

	ruleSets := api.Group("/tax/rule-sets")
	{
		ruleSets.GET("", fiscalHandler.ListRuleSets)
		ruleSets.GET("/:id", fiscalHandler.GetRuleSet)
		ruleSets.GET("/:id/fee-preview", fiscalHandler.FeePreview)
	}

	// Fiscal years, yearly tax files, DGI notices and instalments (property tax redesign P0.2). Reads are
	// tax:view and writes tax:manage through the method gate above.
	dossierHandler := handlers.NewDossierHandler(services.NewDossierService(
		repositories.NewSqlcDossierRepository(pool),
		repositories.NewSqlcTaxableAssetRepository(pool),
		propertyTaxAccountService,
		nil,
	), country)
	api.GET("/tax/fiscal-years", dossierHandler.ListFiscalYears)
	api.POST("/tax/fiscal-years", dossierHandler.OpenFiscalYear)
	api.GET("/tax/dossiers", dossierHandler.ListDossiers)
	api.GET("/tax/dossiers/:id", dossierHandler.GetDossier)
	api.POST("/tax/notices", dossierHandler.RecordNotice)
	api.GET("/tax/notices/:id", dossierHandler.GetNotice)
	api.PATCH("/tax/notices/:id", dossierHandler.UpdateNotice)
	api.GET("/tax/obligations", dossierHandler.ListObligations)

	// Property Tax Assessment Routes (/api/v1/tax/assessments)
	taxAssessments := api.Group("/tax/assessments")
	{
		// Core assessment operations
		taxAssessments.POST("", consolidatedHandler.CreatePropertyTaxAssessment)
		taxAssessments.GET("/:id", consolidatedHandler.GetPropertyTaxAssessment)

		// Owner-specific assessment access
		taxAssessments.GET("/owner/:owner_id", consolidatedHandler.ListPropertyTaxAssessmentsByOwner)
	}

	// Property Manager Dashboard Routes (/api/v1/tax/property-manager)
	propertyManagerRoutes := api.Group("/tax/property-manager")
	{
		// Property manager dashboard
		propertyManagerRoutes.GET("/:property_manager_id/dashboard", consolidatedHandler.GetPropertyManagerTaxDashboard)

		// Owner tax summary for property managers
		propertyManagerRoutes.GET("/:property_manager_id/owner/:owner_id/summary", consolidatedHandler.GetOwnerTaxSummaryForPropertyManager)
	}

	// Tax Dashboard & Declarations Routes (/api/v1/tax)
	// Agency-wide tax management with quarterly tracking
	taxRoutes := api.Group("/tax")
	{
		// Dashboard summary with quarterly collection status
		taxRoutes.GET("/dashboard", consolidatedHandler.GetTaxDashboard)

		// List all tax declarations with installment status
		taxRoutes.GET("/declarations", consolidatedHandler.ListTaxDeclarations)

		// Create a new tax declaration (form-based creation)
		taxRoutes.POST("/declarations", consolidatedHandler.CreateTaxDeclaration)

		// Bulk delete tax declarations (must be before :id route)
		taxRoutes.POST("/declarations/bulk-delete", consolidatedHandler.BulkDeleteTaxDeclarations)

		// Get tax declaration by ID
		taxRoutes.GET("/declarations/:id", consolidatedHandler.GetTaxDeclaration)

		// Delete tax declaration by ID
		taxRoutes.DELETE("/declarations/:id", consolidatedHandler.DeleteTaxDeclaration)

		// Tax payments
		taxRoutes.GET("/payments", consolidatedHandler.ListTaxPayments)
		taxRoutes.POST("/payments", consolidatedHandler.RecordTaxPayment)
	}

	// Legal Proceedings Routes (/api/v1/tax/legal-proceedings)
	// Tax-related legal actions: summons, opposition, closure, seizure
	legalProceedingsRoutes := api.Group("/tax/legal-proceedings")
	{
		// List all legal proceedings (with filters)
		legalProceedingsRoutes.GET("", consolidatedHandler.ListLegalProceedings)

		// Get legal proceedings statistics
		legalProceedingsRoutes.GET("/stats", consolidatedHandler.GetLegalProceedingStats)

		// Create a new legal proceeding
		legalProceedingsRoutes.POST("", consolidatedHandler.CreateLegalProceeding)

		// Get legal proceeding by ID
		legalProceedingsRoutes.GET("/:id", consolidatedHandler.GetLegalProceeding)

		// Update legal proceeding
		legalProceedingsRoutes.PATCH("/:id", consolidatedHandler.UpdateLegalProceeding)

		// Delete legal proceeding
		legalProceedingsRoutes.DELETE("/:id", consolidatedHandler.DeleteLegalProceeding)
	}

	// Add legal proceedings route to tax accounts
	taxAccounts.GET("/:id/legal-proceedings", consolidatedHandler.GetLegalProceedingsByTaxAccount)

	// Tax Reports Routes (/api/v1/tax/reports)
	// Analytics and reporting for tax collections
	reportsHandler := handlers.NewTaxReportsHandler(reportsService, statementService)

	reportsRoutes := api.Group("/tax/reports")
	{
		// Collection summary report
		reportsRoutes.GET("/collection-summary", reportsHandler.GetCollectionSummary)

		// Delinquency report
		reportsRoutes.GET("/delinquency", reportsHandler.GetDelinquencyReport)

		// Payment trends report
		reportsRoutes.GET("/payment-trends", reportsHandler.GetPaymentTrends)

		// Owner status report
		reportsRoutes.GET("/owner-status", reportsHandler.GetOwnerStatusReport)

		// Declaration fees the agency forgoes for a fiscal year (tax:view)
		reportsRoutes.GET("/declaration-fees", fiscalHandler.ForgoneFees)
	}

	// Note: Tax Statement routes (/api/v1/tax/statements) are registered separately
	// via SetupTaxStatementRoutes after the Documents module is initialized.
	// This allows the TaxStatementService to have access to DocumentGenerationService.
}

// SetupTaxStatementRoutes sets up tax statement PDF generation routes
// This MUST be called after the Documents module is initialized
// so that TaxStatementService has access to DocumentGenerationService
func SetupTaxStatementRoutes(
	r *gin.Engine,
	reportsService *services.TaxReportsService,
	statementService *services.TaxStatementService,
	authMw *authMiddleware.AuthMiddleware,
) {
	// Create handler with both services
	reportsHandler := handlers.NewTaxReportsHandler(reportsService, statementService)

	// Apply authentication and data access control middleware
	api := r.Group("/api/v1")
	api.Use(sharedMiddleware.AuthMiddleware())
	api.Use(sharedMiddleware.TenantContextMiddleware())
	api.Use(sharedMiddleware.DataAccessMiddleware())
	// Financial access matrix: gate tax statement routes on tax:view (see
	// SetupTaxRoutesWithServices). These POSTs only render PDFs from existing
	// tax data — they change nothing — so they stay on tax:view, not tax:manage.
	if authMw != nil {
		api.Use(authMw.RequirePermission("tax", "view"))
	}

	// Register statement routes for PDF generation
	statementsRoutes := api.Group("/tax/statements")
	{
		// Generate owner tax statement PDF
		statementsRoutes.POST("/owner", reportsHandler.GenerateOwnerStatement)

		// Generate yearly summary PDF
		statementsRoutes.POST("/yearly-summary", reportsHandler.GenerateYearlySummary)
	}
}

// SetupConsolidatedTaxRoutes is deprecated - use SetupTaxRoutes instead
// Kept for backward compatibility during migration. pool is the RLS-fenced pgx pool
// the sqlc property-tax-account repository runs on.
func SetupConsolidatedTaxRoutes(r *gin.Engine, pool *pgxpool.Pool, outboxStore *outbox.OutboxStore) {
	// Call new setup with nil encryptor (will work but encryption features disabled)
	SetupTaxRoutes(r, pool, nil, outboxStore)
}
