package modules

import (
	"context"
	"sync/atomic"

	financialServices "maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	financialDomain "maagi/internal/modules/financial/domain"
	financialEvents "maagi/internal/modules/financial/infrastructure/events"
	"maagi/internal/modules/financial/infrastructure/repositories"
	financialHandlers "maagi/internal/modules/financial/presentation/handlers"
	ownerServices "maagi/internal/modules/owner/application/services"
	ownerDomain "maagi/internal/modules/owner/domain"
	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
	"strings"
)

// parseMockProviders parses a comma-separated MOMO_MOCK_PROVIDERS list (e.g.
// "wave,orange_money") into the set of providers that should use their mock adapter.
func parseMockProviders(v string) map[financialDomain.PaymentProvider]bool {
	out := map[financialDomain.PaymentProvider]bool{}
	for _, p := range strings.Split(v, ",") {
		p = strings.ToLower(strings.TrimSpace(p))
		if p != "" {
			out[financialDomain.PaymentProvider(p)] = true
		}
	}
	return out
}

// paymentMethodPackCountryReader is the narrow slice of
// tenantResolvers.CountryPackReader the payment-method resolver needs (Payment
// Method Catalog Phase 2, Stage B): just the L1 country-pack payment-methods
// lookup. Declared locally (mirrors paymentProfileReader in
// first_invoice_wiring.go) so this file doesn't need to import the resolvers
// package just for the interface type, and so the financial module itself
// never imports internal/modules/tenant/... — the method set here is
// identical to financialServices.PaymentMethodPackReader, so a value typed as
// this interface satisfies that one too (Go interface satisfaction is
// structural).
type paymentMethodPackCountryReader interface {
	GetPaymentMethodsForTenant(ctx context.Context, tenantID sharedDomain.ID) (customizations.PaymentMethodSet, error)
}

// taxLinePackCountryReader is the narrow slice of the tenant country-pack reader
// the tax-line resolver needs (#499). The registered "tenant.countryPackReader"
// satisfies it structurally (GetInvoiceTaxLineForTenant).
type taxLinePackCountryReader interface {
	GetInvoiceTaxLineForTenant(ctx context.Context, tenantID sharedDomain.ID) (string, error)
}

// paymentMethodTenantOverrideAdapter implements
// financialServices.PaymentMethodTenantOverrideReader (Stage B's L2 port) by
// reading TenantSettings.PaymentMethodCatalog off the tenant record. Declared
// here at the composition root — not inside the financial module — because
// reading a tenantDomain.Tenant requires importing tenant/domain, which the
// financial module must not do (see
// docs/proposals/customizations/01-framework-proposal.md
// §"Payment Method Catalog Phase 2 alignment").
type paymentMethodTenantOverrideAdapter struct {
	tenants tenantDomain.TenantRepository
}

func (a paymentMethodTenantOverrideAdapter) GetPaymentMethodOverrides(ctx context.Context, tenantID sharedDomain.ID) (customizations.PaymentMethodSet, error) {
	if a.tenants == nil {
		return nil, nil
	}
	// Prefer the overlay-aware reader (CFG.3 #4) so the config.tenant_settings store wins
	// and the override survives the organizations.settings drop (3c). Falls back to the raw
	// FindByID read (e.g. test mocks that don't implement it) during the dual-write window.
	if ov, ok := a.tenants.(interface {
		GetPaymentMethodCatalogOverride(ctx context.Context, tenantID sharedDomain.ID) ([]customizations.PaymentMethodDef, error)
	}); ok {
		cat, err := ov.GetPaymentMethodCatalogOverride(ctx, tenantID)
		if err != nil {
			return nil, err
		}
		if len(cat) == 0 {
			return nil, nil
		}
		return customizations.PaymentMethodSet(cat), nil
	}
	tnt, err := a.tenants.FindByID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	if tnt == nil || len(tnt.Settings.PaymentMethodCatalog) == 0 {
		return nil, nil
	}
	return customizations.PaymentMethodSet(tnt.Settings.PaymentMethodCatalog), nil
}

// FinancialModule handles financial management initialization
// Following the Hybrid Modular Bootstrapping pattern (Alternative 1+)
//
// Responsibilities:
// - Initialize financial repositories using repository factory pattern
// - Create financial services (invoice, payment, transaction, commission, revenue, tracking, recurring)
// - Register HTTP routes for financial endpoints
// - Manage financial-related event handlers
type FinancialModule struct {
	// Repository Factory
	repoFactory *repositories.RepositoryFactory

	// Repositories
	invoiceRepo           domain.InvoiceRepository
	paymentRepo           domain.PaymentRepository
	transactionRepo       domain.TransactionRepository
	commissionRepo        domain.CommissionRepository
	revenueRepo           domain.RevenueRepository
	recurringScheduleRepo domain.RecurringInvoiceScheduleRepository
	renterAccountRepo     domain.RenterAccountRepository
	ownerAccountRepo      domain.OwnerAccountRepository
	agencyAccountRepo     domain.AgencyAccountRepository
	ledgerRepo            domain.LedgerRepository
	expenseRepo           domain.ExpenseRepository
	vendorRepo            domain.VendorRepository
	vendorAccountRepo     domain.VendorAccountRepository
	ledgerAdjustmentRepo  domain.LedgerAdjustmentRepository
	// Phase 5: recurring expense schedule repository
	recurringExpenseScheduleRepo domain.RecurringExpenseScheduleRepository
	// Phase 8 — Owner Advances: repositories
	ownerAdvanceRepo      domain.OwnerAdvanceRepository
	advanceRecoupmentRepo domain.AdvanceRecoupmentEntryRepository

	// Phase 1 (Cheque): global bank catalog repository (no tenant_id, no RLS)
	bankCatalogRepo domain.BankCatalogRepository

	// P1 Wave 4 — Disbursement + PaymentDestination repositories.
	disbursementRepo       domain.DisbursementRepository
	paymentDestinationRepo domain.PaymentDestinationRepository

	// Services
	expenseService                    *financialServices.ExpenseService
	vendorService                     *financialServices.VendorService
	baseInvoiceService                *financialServices.InvoiceService
	invoiceNumberer                   *financialServices.InvoiceNumberer
	openingBalanceGenerator           *financialServices.OpeningBalanceGenerator
	legacyInvoiceWriter               *financialServices.LegacyInvoiceImportService
	paymentCorrelation                *financialServices.PaymentCorrelationService
	invoiceService                    *financialServices.AuditedInvoiceService
	paymentService                    *financialServices.PaymentService
	transactionService                *financialServices.TransactionService
	commissionService                 *financialServices.CommissionService
	revenueService                    *financialServices.RevenueService
	trackingService                   *financialServices.FinancialTrackingService
	recurringScheduleService          *financialServices.RecurringScheduleService
	recurringInvoiceGenerationService *financialServices.RecurringInvoiceGenerationService
	renterAccountService              *financialServices.RenterAccountService
	ownerAccountService               *financialServices.OwnerAccountService
	agencyAccountService              *financialServices.AgencyAccountService
	ledgerService                     *financialServices.LedgerService
	ledgerAdjustmentService           *financialServices.LedgerAdjustmentService
	// G4 — invoice-first close-out: posts renter AR legs (charge on issue,
	// payment on settlement); flag-gated, dormant by default.
	invoiceLedgerPoster *financialServices.InvoiceLedgerPoster
	// commissionResolver — the single commission seam shared by every converted
	// consumer (poster, deposit-settlement, credit-application) so the rate/amount
	// resolves once from financial.commission_rules. See commission-resolution.md §14.
	commissionResolver *financialServices.CommissionResolver
	// Renter statement (avis d'échéance) issuance: mints the official numbered
	// statement per period invoice; flag-gated, dormant by default.
	statementNumberer     *financialServices.StatementNumberer
	renterStatementRepo   domain.RenterStatementRepository
	renterStatementIssuer *financialServices.RenterStatementIssuer
	// Payment receipt issuance: mints the official numbered receipt for every
	// completed payment (NOT flag-gated, unlike the statement above — see
	// receipt_issuer.go). Backs GET /renters/me/payments/:id/receipt*.
	receiptNumberer *financialServices.ReceiptNumberer
	receiptRepo     *repositories.ReceiptRepository
	receiptIssuer   *financialServices.ReceiptIssuer
	// rentNoticeLinks sends a payment link with each new rent notice (route phase).
	rentNoticeLinks     atomic.Pointer[financialServices.RentNoticePaymentLinks]
	receiptPDFGenerator financialHandlers.ReceiptPDFResolver
	// Eager avis d'échéance generation: after a legacy import completes,
	// persists the avis PDF for the LATEST period invoice of every
	// invoice-mode lease in the tenant (historical periods stay lazy).
	// Flag-gated, dormant by default.
	avisEagerGenerationService *financialServices.AvisEagerGenerationService
	// Phase 5: recurring expense schedule service
	recurringExpenseScheduleService *financialServices.RecurringExpenseScheduleService
	// Phase 8 — Owner Advances: service
	ownerAdvanceService *financialServices.OwnerAdvanceService

	// P3 — LedgerProjector instance; shared with OwnerAccountService for sync projection
	// (P4.4 PostPayout). Must be created before RegisterEventHandlers is called.
	ledgerProjector *financialEvents.LedgerProjector

	// invoiceJobsWired: the IF-5a rolling invoice generator (and its on-demand reconcile worker) is
	// registered on the shared River client (flag ON at startup).
	invoiceJobsWired bool

	// Handlers (created during RegisterRoutes)
	invoiceHandler           interface{}
	revenueHandler           interface{}
	paymentHandler           interface{}
	reportingHandler         interface{}
	recurringScheduleHandler interface{}
	expenseHandler           *financialHandlers.ExpenseHandler
	vendorHandler            *financialHandlers.VendorHandler
	ledgerAdjustmentHandler  *financialHandlers.LedgerAdjustmentHandler
	// Renter Statements (avis d'échéance) — agency Statements UI: list /
	// generate-PDF / download.
	renterStatementHandler *financialHandlers.RenterStatementHandler
	// Phase 5: recurring expense schedule handler
	recurringExpenseScheduleHandler *financialHandlers.RecurringExpenseScheduleHandler
	// Phase 8 — Owner Advances: handler
	ownerAdvanceHandler *financialHandlers.OwnerAdvanceHandler
	// Phase 11 — Dashboard: handler
	dashboardHandler *financialHandlers.DashboardHandler

	// P0b — Financial Dashboard KPI handler
	financialDashboardService *financialServices.FinancialDashboardService
	financialDashboardHandler *financialHandlers.FinancialDashboardHandler

	// F2a — Collections workspace (read-only incoming payments + derived clearance_state)
	collectionsService *financialServices.CollectionsService
	collectionsHandler *financialHandlers.CollectionsHandler
	arrearsService     *financialServices.ArrearsService
	arrearsHandler     *financialHandlers.ArrearsHandler

	paymentPromiseService *financialServices.PaymentPromiseService
	paymentPromiseHandler *financialHandlers.PaymentPromiseHandler

	// Phase 1 (Cheque): bank catalog handler
	bankCatalogHandler *financialHandlers.BankCatalogHandler

	// Mobile-money: tenant-facing BYO credential-management API (nil when the
	// field encryptor is unavailable). The handler is built later, once tenantRepo
	// is resolved (it needs the tenant country for the supported-gateways check).
	paymentProviderCredentialService *financialServices.PaymentProviderCredentialService
	paymentProviderCredentialHandler *financialHandlers.PaymentProviderCredentialHandler

	// P5 — Ledger rebuild service + admin handler
	ledgerRebuildService *financialServices.LedgerRebuildService
	adminHandler         *financialHandlers.AdminHandler

	// Owner-balance-non-accumulation remediation — operator-invoked only (see
	// AdminHandler.ReconcileOwnerBalances), never run automatically on startup.
	ownerBalanceReconciliationService *financialServices.OwnerBalanceReconciliationService

	// Payment method catalog: embedded YAML-backed singleton instantiated at
	// startup. Later phases (1C, 1D) inject it into the payment handler and
	// receipt assembler. Phase 2 will swap the backing store to the DB.
	paymentMethodCatalog *financialServices.PaymentMethodCatalog

	// P6c — Payment Center ad-hoc endpoints (vendor payment + renter refund).
	paymentCenterService     *financialServices.PaymentCenterService
	paymentCenterHandler     *financialHandlers.PaymentCenterHandler
	invoiceSettlementHandler *financialHandlers.InvoiceSettlementHandler
	invoicePaymentService    *financialServices.InvoicePaymentService // shared by the settlement handler + the invoice-native importer (IF-11)

	// P6 — Batch payout UX: status polling + partial retry.
	paymentBatchService *financialServices.PaymentBatchService
	paymentBatchHandler *financialHandlers.PaymentBatchHandler

	// P1 Wave 4 — Disbursement + PaymentDestination services and handlers.
	disbursementService       *financialServices.DisbursementService
	paymentDestinationService *financialServices.PaymentDestinationService
	disbursementHandler       *financialHandlers.DisbursementHandler
	paymentDestinationHandler *financialHandlers.PaymentDestinationHandler
}

// NewFinancialModule creates a new financial module
func NewFinancialModule() *FinancialModule {
	return &FinancialModule{}
}

// Name returns the module name for logging
func (m *FinancialModule) Name() string {
	return "Financial"
}

// GetPaymentService returns the payment service for use by gRPC server
func (m *FinancialModule) GetPaymentService() *financialServices.PaymentService {
	return m.paymentService
}

// GetBaseInvoiceService returns the base invoice service for use by gRPC server
// Note: Returns base service (not audited) for gRPC integration
// GetLegacyInvoiceImportService returns the legacy-invoice import writer for the
// import module (nil if the invoice repo isn't the concrete type).
func (m *FinancialModule) GetLegacyInvoiceImportService() *financialServices.LegacyInvoiceImportService {
	return m.legacyInvoiceWriter
}

// GetPaymentCorrelationService returns the payment↔invoice correlation service
// for the import inline-invoice bridge (nil if not wired).
func (m *FinancialModule) GetPaymentCorrelationService() *financialServices.PaymentCorrelationService {
	return m.paymentCorrelation
}

// GetInvoicePaymentService returns the invoice-first payment-recording service
// (financial.payments + correlation) shared by the settlement endpoint and the
// invoice-native importer (IF-11). Nil if the correlation path wasn't wired.
func (m *FinancialModule) GetInvoicePaymentService() *financialServices.InvoicePaymentService {
	return m.invoicePaymentService
}

func (m *FinancialModule) GetBaseInvoiceService() *financialServices.InvoiceService {
	return m.baseInvoiceService
}

// GetPaymentMethodCatalog returns the catalog singleton so other modules
// (e.g. documents for receipt assembly in Phase 1D) can resolve payment
// method labels without importing the financial service package directly.
func (m *FinancialModule) GetPaymentMethodCatalog() *financialServices.PaymentMethodCatalog {
	return m.paymentMethodCatalog
}

// GetRenterAccountService returns the renter account service for cross-module use.
func (m *FinancialModule) GetRenterAccountService() *financialServices.RenterAccountService {
	return m.renterAccountService
}

// GetCommissionResolver returns the shared commission resolver (commission-
// resolution.md §14) for cross-module use (e.g. the import ledger-posting chain).
// May be nil when the pilot pool is unavailable.
func (m *FinancialModule) GetCommissionResolver() *financialServices.CommissionResolver {
	return m.commissionResolver
}

// GetOwnerAccountService returns the owner account service for cross-module use.
func (m *FinancialModule) GetOwnerAccountService() *financialServices.OwnerAccountService {
	return m.ownerAccountService
}

// GetAgencyAccountService returns the agency account service for cross-module use.
func (m *FinancialModule) GetAgencyAccountService() *financialServices.AgencyAccountService {
	return m.agencyAccountService
}

// GetLedgerService returns the ledger service for cross-module use.
func (m *FinancialModule) GetLedgerService() *financialServices.LedgerService {
	return m.ledgerService
}

// GetLedgerRepo returns the raw ledger repository for cross-module use.
// Used by OwnerStatementService (Phase 2) to query expense totals from the ledger.
func (m *FinancialModule) GetLedgerRepo() domain.LedgerRepository {
	return m.ledgerRepo
}

// GetInvoiceLedgerPoster returns the invoice-first ledger poster. Used by the
// import module's opening-balance processor to seed a renter's pre-window credit
// on the trust ledger (PostOverpaymentCredit). Nil until Startup wires it.
func (m *FinancialModule) GetInvoiceLedgerPoster() *financialServices.InvoiceLedgerPoster {
	return m.invoiceLedgerPoster
}

// GetOwnerAccountRepo returns the owner account repository for cross-module use.
// Used by OwnerStatementService (Phase 2) to resolve ownerID → account ID for
// the ledger expense-sum query.
func (m *FinancialModule) GetOwnerAccountRepo() domain.OwnerAccountRepository {
	return m.ownerAccountRepo
}

// GetTransactionRepo returns the transaction repository for cross-module use.
func (m *FinancialModule) GetTransactionRepo() domain.TransactionRepository {
	return m.transactionRepo
}

// GetDisbursementRepo returns the disbursement repository for cross-module use.
// Used by the import module so OwnerDisbursementImportProcessor can mirror each
// imported owner_period_payout transaction into financial.disbursement, which
// is what the Payment Center reads.
func (m *FinancialModule) GetDisbursementRepo() domain.DisbursementRepository {
	return m.disbursementRepo
}

// GetDisbursementService returns the disbursement service so main.go can swap
// the Phase 1 stub PayeeResolver for a real one once owner / vendor / rental
// modules have published their lookup services.
func (m *FinancialModule) GetDisbursementService() *financialServices.DisbursementService {
	return m.disbursementService
}

// GetPaymentDestinationService returns the payment destination service, used
// by the owner module's bank-account flow to mirror new bank accounts into
// financial.payment_destination.
func (m *FinancialModule) GetPaymentDestinationService() *financialServices.PaymentDestinationService {
	return m.paymentDestinationService
}

// GetLedgerProjector returns the projector that derives ledger entries from
// transaction.created events. Exposed so main.go can wire it onto the
// disbursement service after RegisterEventHandlers has built it (the service
// itself is built earlier in RegisterRoutes, before the projector exists).
func (m *FinancialModule) GetLedgerProjector() *financialEvents.LedgerProjector {
	return m.ledgerProjector
}

// GetReportingHandler returns the financial reporting-read handler
// (*financialHandlers.ReportingHandler). It is built in RegisterRoutes, so the
// FinancialReportsProvider wiring into the reporting module must happen AFTER
// routes are registered — not in Startup, where it is still nil.
func (m *FinancialModule) GetReportingHandler() interface{} {
	return m.reportingHandler
}

// GetExpenseService returns the expense service for cross-module use.
// Used by the import module to wire the ExpenseImportProcessor.
func (m *FinancialModule) GetExpenseService() *financialServices.ExpenseService {
	return m.expenseService
}

// GetTransactionService returns the transaction service for cross-module use.
// Used by SalesModule (P4.2) to route AcceptOffer through TransactionService.
func (m *FinancialModule) GetTransactionService() *financialServices.TransactionService {
	return m.transactionService
}

// GetExpenseRepo returns the expense repository for cross-module use.
// Used by the document assembler to read expenses from financial.expenses.
func (m *FinancialModule) GetExpenseRepo() domain.ExpenseRepository {
	return m.expenseRepo
}

// GetVendorService returns the vendor service for cross-module use.
// Used by the import module to wire the ExpenseImportProcessor.
func (m *FinancialModule) GetVendorService() *financialServices.VendorService {
	return m.vendorService
}

// GetPaymentBatchService returns the P6/P7 payment batch service for cross-module
// use. The Owner bootstrap uses this to inject OwnerStatementService (P7 hook).
func (m *FinancialModule) GetPaymentBatchService() *financialServices.PaymentBatchService {
	return m.paymentBatchService
}

// GetCollectionsService returns the F2a Collections workspace read service
// for cross-module use. Used to wire the Financial Control Center's
// CollectionsKPIReader port (cmd/api/init_modules.go) — built in
// RegisterRoutes (financial_routes.go), so, like GetReportingHandler, callers
// must read this AFTER registerModuleRoutes runs.
func (m *FinancialModule) GetCollectionsService() *financialServices.CollectionsService {
	return m.collectionsService
}

// ─── P1 Wave 4: stub PayeeResolver ───────────────────────────────────────────

// stubPayeeResolverImpl is the Phase 1 fallback used at financial.Startup time
// — before main.go has had a chance to swap in the owner-aware resolver. It
// produces an empty snapshot so the disbursement-create call still succeeds.
// The empty snapshot is harmless: main.go's cross-module wiring step replaces
// this with NewOwnerAwarePayeeResolver before any user-facing traffic lands.
type stubPayeeResolverImpl struct{}

func (s *stubPayeeResolverImpl) Resolve(
	_ context.Context,
	_ financialDomain.PayeeType,
	_ sharedDomain.ID,
	_ sharedDomain.ID,
) (map[string]interface{}, error) {
	return map[string]interface{}{}, nil
}

// ─── Real owner-aware PayeeResolver ──────────────────────────────────────────

// OwnerAwarePayeeResolver looks up the owner record for owner-type disbursements
// and produces a snapshot with the owner's display name + code. For non-owner
// payee types (vendor / renter / tax_authority / other) it returns an empty
// map for now — vendor + renter lookup are Phase-3 work; tax_authority + other
// only ever carry the free-text name the operator typed in the wizard (which
// the FE will eventually pass through as a `payee_name_hint` on the create
// request — TODO).
type OwnerAwarePayeeResolver struct {
	ownerSvc *ownerServices.OwnerService
}

// NewOwnerAwarePayeeResolver constructs the resolver. Exported so main.go
// can wire it once both financial and owner modules have started.
func NewOwnerAwarePayeeResolver(ownerSvc *ownerServices.OwnerService) *OwnerAwarePayeeResolver {
	return &OwnerAwarePayeeResolver{ownerSvc: ownerSvc}
}

// Resolve implements financialServices.PayeeResolver.
func (r *OwnerAwarePayeeResolver) Resolve(
	ctx context.Context,
	payeeType financialDomain.PayeeType,
	payeeID sharedDomain.ID,
	tenantID sharedDomain.ID,
) (map[string]interface{}, error) {
	if payeeType != financialDomain.PayeeTypeOwner || r.ownerSvc == nil {
		return map[string]interface{}{}, nil
	}
	o, err := r.ownerSvc.GetOwner(ctx, tenantID, payeeID)
	if err != nil || o == nil {
		// Caller logs and falls through to an empty snapshot — never a UUID.
		return map[string]interface{}{}, nil
	}
	snap := map[string]interface{}{
		"name": o.GetFullName(),
	}
	if o.OwnerCode != nil {
		snap["code"] = *o.OwnerCode
	}
	return snap, nil
}

// ─── BankAccount → PaymentDestination syncer ─────────────────────────────────

// BankAccountDestinationSyncer mirrors every owner bank account creation into
// financial.payment_destination. This is the bridge that closes the gap
// between the owner-create flow (which captures bank accounts in
// owner.owner_financial_accounts) and the Payment Center (which reads from
// financial.payment_destination). Without it, bank accounts captured at
// owner-create time stay invisible to the Payment Destinations tab and to
// the disbursement modal.
type BankAccountDestinationSyncer struct {
	svc *financialServices.PaymentDestinationService
}

// NewBankAccountDestinationSyncer constructs the syncer. Exported so main.go
// can wire it once the financial module's PaymentDestinationService exists.
func NewBankAccountDestinationSyncer(svc *financialServices.PaymentDestinationService) *BankAccountDestinationSyncer {
	return &BankAccountDestinationSyncer{svc: svc}
}

// SyncBankAccountToDestination implements ownerServices.DestinationSyncer.
// Creates a matching financial.payment_destination row with kind=bank_transfer
// and the bank details copied into the destination's `details` JSONB.
func (s *BankAccountDestinationSyncer) SyncBankAccountToDestination(
	ctx context.Context,
	account *ownerDomain.OwnerFinancialAccount,
	ownerID, tenantID, userID sharedDomain.ID,
	ownerName string,
) error {
	if s.svc == nil || account == nil {
		return nil
	}
	label := account.BankName
	if account.AccountName != "" {
		label = account.BankName + " • " + account.AccountName
	}
	details := map[string]interface{}{
		"bank_name":      account.BankName,
		"account_number": account.AccountNumber,
		"account_name":   account.AccountName,
	}
	if account.IBAN != "" {
		details["iban"] = account.IBAN
	}
	if account.SwiftCode != "" {
		details["swift_code"] = account.SwiftCode
	}
	if account.RoutingNumber != "" {
		details["routing_number"] = account.RoutingNumber
	}
	req := financialServices.CreatePaymentDestinationRequest{
		PayeeType:       string(financialDomain.PayeeTypeOwner),
		PayeeID:         ownerID,
		PayeeName:       ownerName,
		DestinationKind: "bank_transfer",
		DisplayLabel:    label,
		IsPrimary:       account.IsPrimary,
		Currency:        account.Currency,
		Details:         details,
	}
	if _, err := s.svc.Create(ctx, req, tenantID, userID); err != nil {
		return err
	}
	return nil
}
