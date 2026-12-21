package processors

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	importServices "maagi/internal/modules/import/application/services"
	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/modules/import/infrastructure/resolvers"
	"maagi/internal/shared/domain"
)

// disbursementTransactionCreator is a narrow interface over the subset of
// TransactionService that the processor needs. Using an interface (rather than
// the concrete *financialServices.TransactionService) lets unit tests substitute
// a lightweight mock without wiring a real database.
type disbursementTransactionCreator interface {
	CreateTransaction(ctx context.Context, req financialServices.CreateTransactionRequest, tenantID, createdBy domain.ID) (*financialDomain.Transaction, error)
}

// disbursementInlineProjector is the narrow synchronous create+project port used
// for the disbursement ledger legs so they don't depend on the async event bus.
// Implemented by *financialServices.LedgerService (CreateAndProjectInline).
type disbursementInlineProjector interface {
	CreateAndProjectInline(ctx context.Context, req financialServices.CreateTransactionRequest, tenantID, postedBy domain.ID) (*financialDomain.Transaction, error)
}

// OwnerDisbursementImportProcessor implements ImportProcessor for importing historical owner disbursements
type OwnerDisbursementImportProcessor struct {
	transactionRepo              financialDomain.TransactionRepository
	ledgerService                *financialServices.LedgerService
	ownerAccountSvc              *financialServices.OwnerAccountService
	historicalCommissionRateRepo financialDomain.HistoricalCommissionRateRepository
	// Resolver functions for entity lookups
	resolveProperty func(ctx context.Context, tenantID domain.ID, identifier string) (*domain.ID, error)
	resolveOwner    func(ctx context.Context, tenantID domain.ID, identifier string) (*domain.ID, error)
	fileService     DocumentFileService
	zipExtractor    *importServices.ZipExtractor
	zipArchive      *importServices.ZipArchive
	// seenOwners tracks which owner emails have already had their opening balance processed.
	// It is reset in PreProcess at the start of each import job.
	seenOwners map[string]bool
	// verifyOwnership is an optional function that checks if an owner owns a property.
	// Returns the owner ID of the property. If nil, ownership verification is skipped.
	verifyOwnership func(ctx context.Context, propertyID domain.ID) (*domain.ID, error)

	// agencyAccountService is used in PreProcess to idempotently ensure both
	// agency account kinds (commission_revenue + cash) exist before rows are
	// processed. Nil-safe: when not wired the self-heal step is skipped.
	agencyAccountService *financialServices.AgencyAccountService

	// --- Alt-B migration fields (P4.1) ---
	// transactionService is the canonical (and only) ledger path. Declared as a
	// narrow interface so unit tests can substitute a lightweight mock. The
	// processing loop fails loud when it is nil.
	transactionService disbursementTransactionCreator
	// inlineProjector, when wired, creates the disbursement transaction AND projects
	// its ledger legs SYNCHRONOUSLY (LedgerService.CreateAndProjectInline) instead of
	// relying on the async LedgerProjector consuming transaction.created. The async
	// bus (financial-events) uses interest retention, which silently drops events
	// published while the consumer is momentarily down — the norm during a bulk
	// historical import — so disbursements routed through the async path produced no
	// owner-payout / agency trust-cash-out legs. Nil → fall back to the async
	// CreateTransaction path (unchanged behaviour; legs depend on the bus).
	inlineProjector disbursementInlineProjector
	// currentJobID is populated by PreProcess; used to build idempotency keys.
	// Zero value means no job context (test scenarios not passing a real job).
	currentJobID domain.ID
	// currentRowIdx is incremented atomically per ProcessRecord call so each row
	// gets a stable, unique position within the job for the idempotency key.
	// The opening-balance synthetic row shares rowIdx=0 (it is row-0 of the first
	// row that triggers it); the regular disbursement row always uses the same
	// counter value so the key pair (ob, disb) are deterministic.
	currentRowIdx int64
	// altBSuccessCount is incremented for each successful Alt-B transaction write.
	// Exposed as a counter metric for observability (§4.5 of the plan).
	altBSuccessCount int64

	// tenantLangResolver resolves the tenant's primary language so per-leg
	// descriptions can be localised at posting time. Nil-safe: when unset
	// the processor falls back to "fr" (KCRA's operational language).
	tenantLangResolver importServices.TenantLanguageResolver

	// disbursementRepo, when wired, mirrors each successfully-imported owner
	// payout into financial.disbursement so the Payment Center surfaces the
	// historical row alongside live disbursements. Nil-safe: when not wired
	// the mirroring step is silently skipped (legacy behaviour).
	disbursementRepo financialDomain.DisbursementRepository
	// disbursementPaymentRepo, when wired, records the single payment of each
	// mirrored payout so every posted payout has its payment row.
	disbursementPaymentRepo financialDomain.DisbursementPaymentRepository

	// ownerLookup, when wired, resolves an owner ID to display fields (full
	// name + owner_code) so the disbursement's payee_snapshot can show
	// something useful instead of a UUID. Nil-safe: when not wired the
	// snapshot falls back to the (often-empty) owner_email value.
	ownerLookup func(ctx context.Context, ownerID, tenantID domain.ID) (name string, code string, err error)

	// logger, when wired, receives structured warnings for disbursement-mirror
	// failures (which would otherwise only surface in the per-row result
	// metadata that the orchestrator does not persist). Nil-safe.
	logger domain.Logger

	// orphanFinder, when wired, returns owner_period_payout transactions
	// created by a given import job that do NOT have a corresponding
	// disbursement mirror row. Used by PostProcess to self-heal any
	// partial-state rows after the import completes. Nil-safe.
	orphanFinder func(ctx context.Context, tenantID, jobID domain.ID) ([]*financialDomain.Transaction, error)

	// catalog validates payment_method CSV values against the tenant's
	// resolved payment-method catalog (Payment Method Catalog Phase 2,
	// Stage C / C7). Nil-safe: when nil, ValidateRecord falls back to the
	// legacy financialDomain.IsValidPaymentMethod enum check — preserving
	// behaviour for any caller that doesn't wire the catalog. Mirrors
	// RenterPaymentImportProcessor.catalog exactly.
	catalog *financialServices.PaymentMethodCatalog

	// profileFetcher resolves a tenant ID to its regulatory profile string.
	// Called once in PreProcess so ValidateRecord doesn't need a per-row DB
	// lookup. Nil-safe: when nil the profile defaults to "".
	profileFetcher func(ctx context.Context, tenantID domain.ID) string

	// tenantRegulatoryProfile and currentTenantID are populated by
	// PreProcess via profileFetcher / job.TenantID, mirroring
	// RenterPaymentImportProcessor's tenantRegulatoryProfile field.
	tenantRegulatoryProfile string
	currentTenantID         domain.ID

	// legacyResolver + legacyMaps provide server-side legacy-id resolution (no export/bundle). When wired,
	// a row carrying legacy_owner_id / legacy_property_id resolves to the MAAGI entity via the per-job
	// prefetch (PreProcess); the owner_code/owner_email and property_id code/UUID lookups stay as the
	// fallback. Optional; nil = legacy-id resolution disabled (pre-existing behaviour).
	legacyResolver legacyEntityPrefetcher
	legacyMaps     *resolvers.LegacyEntityMaps
}

// WithLegacyResolver wires server-side legacy-id resolution. Nil-safe; returns the receiver.
func (p *OwnerDisbursementImportProcessor) WithLegacyResolver(r legacyEntityPrefetcher) *OwnerDisbursementImportProcessor {
	p.legacyResolver = r
	return p
}

// WithOwnershipVerifier sets an optional function to verify property ownership.
// When set, the processor warns (in metadata) if the owner in the CSV doesn't match the property's registered owner.
func (p *OwnerDisbursementImportProcessor) WithOwnershipVerifier(fn func(ctx context.Context, propertyID domain.ID) (*domain.ID, error)) *OwnerDisbursementImportProcessor {
	p.verifyOwnership = fn
	return p
}

// WithAgencyAccountService wires the agency account service so that PreProcess can
// idempotently ensure both agency account kinds exist before processing starts.
// Nil-safe: when not set the self-heal step is silently skipped.
func (p *OwnerDisbursementImportProcessor) WithAgencyAccountService(svc *financialServices.AgencyAccountService) *OwnerDisbursementImportProcessor {
	p.agencyAccountService = svc
	return p
}

// WithHistoricalCommissionRateRepo wires the repository used to persist
// per-period commission rates derived from the disbursement CSV (D4, P6b).
// When nil (default), the commission-rate persistence step is silently skipped
// so the processor remains usable without the financial schema table.
func (p *OwnerDisbursementImportProcessor) WithHistoricalCommissionRateRepo(repo financialDomain.HistoricalCommissionRateRepository) *OwnerDisbursementImportProcessor {
	p.historicalCommissionRateRepo = repo
	return p
}

// WithTransactionService wires the canonical TransactionService and enables the
// WithTransactionService wires the canonical TransactionService (P4.1).
// ProcessRecord routes every disbursement row through
// TransactionService.CreateTransaction; the LedgerProjector materialises the
// paired ledger entries asynchronously. The parameter is typed as the concrete
// *financialServices.TransactionService so bootstrap stays simple; the field is
// stored as the narrow disbursementTransactionCreator interface so unit tests can
// inject mocks. Nil-safe on svc (a nil leaves the processor unwired, and
// ProcessRecord then fails loud per row).
func (p *OwnerDisbursementImportProcessor) WithTransactionService(svc *financialServices.TransactionService) *OwnerDisbursementImportProcessor {
	if svc != nil {
		p.transactionService = svc
	}
	return p
}

// WithInlineLedgerProjector wires the synchronous create+project path so the
// disbursement's owner-payout + agency trust-cash-out legs post in-process rather
// than via the async event bus (which drops events published during a bulk import —
// see the inlineProjector field doc). The parameter is the concrete
// *financialServices.LedgerService (bootstrap convenience); stored as the narrow
// disbursementInlineProjector interface for test substitution. Nil-safe: a nil
// leaves ProcessRecord on the async CreateTransaction fallback.
func (p *OwnerDisbursementImportProcessor) WithInlineLedgerProjector(svc *financialServices.LedgerService) *OwnerDisbursementImportProcessor {
	if svc != nil {
		p.inlineProjector = svc
	}
	return p
}

// createDisbursementLedgerTx creates the disbursement transaction and posts its
// ledger legs. When an inline projector is wired it does so SYNCHRONOUSLY (legs land
// in the same tx); otherwise it falls back to the async CreateTransaction path (legs
// depend on the LedgerProjector consuming transaction.created — unreliable for bulk
// imports, see inlineProjector doc).
func (p *OwnerDisbursementImportProcessor) createDisbursementLedgerTx(ctx context.Context, req financialServices.CreateTransactionRequest, tenantID, userID domain.ID) (*financialDomain.Transaction, error) {
	if p.inlineProjector != nil {
		return p.inlineProjector.CreateAndProjectInline(ctx, req, tenantID, userID)
	}
	return p.transactionService.CreateTransaction(ctx, req, tenantID, userID)
}

// WithTenantLanguageResolver wires the tenant-language resolver used to localise
// per-leg ledger descriptions emitted via the Alt-B path. Nil-safe: when unset,
// resolution falls back to "fr" at call time.
func (p *OwnerDisbursementImportProcessor) WithTenantLanguageResolver(r importServices.TenantLanguageResolver) *OwnerDisbursementImportProcessor {
	p.tenantLangResolver = r
	return p
}

// WithDisbursementRepository wires the financial.disbursement repository so
// ProcessRecord can mirror each imported transaction into the Payment Center's
// aggregate. Nil-safe: when not wired the mirroring step is skipped.
func (p *OwnerDisbursementImportProcessor) WithDisbursementRepository(repo financialDomain.DisbursementRepository) *OwnerDisbursementImportProcessor {
	p.disbursementRepo = repo
	return p
}

// WithDisbursementPaymentRepository wires the payment store for mirrored
// payouts. Nil-safe: when not wired, mirrored payouts get no payment row.
func (p *OwnerDisbursementImportProcessor) WithDisbursementPaymentRepository(repo financialDomain.DisbursementPaymentRepository) *OwnerDisbursementImportProcessor {
	p.disbursementPaymentRepo = repo
	return p
}

// mirrorPayment records the one payment of an imported payout, which was paid
// in full on its date. Non-fatal like the mirror itself: the transaction is the
// accounting source of truth.
func (p *OwnerDisbursementImportProcessor) mirrorPayment(ctx context.Context, disb *financialDomain.Disbursement, channel string) {
	if p.disbursementPaymentRepo == nil {
		return
	}
	payment := disb.FullPayment(disb.CreatedBy)
	if channel != "" {
		payment.Channel = channel // the catalog code as imported (orange_money, wave…)
	}
	if err := p.disbursementPaymentRepo.Create(ctx, payment); err != nil && p.logger != nil {
		p.logger.Warn("disbursement payment mirror failed",
			domain.Field{Key: "tag", Value: "disbursement_payment_mirror_failed"},
			domain.Field{Key: "disbursement_id", Value: disb.ID.String()},
			domain.Field{Key: "error", Value: err.Error()})
	}
}

// WithOwnerLookup wires a closure that returns the owner's display name and
// code for a given ID. Used by the disbursement mirror step so payee_snapshot
// carries human-readable identity instead of a bare UUID. Nil-safe.
func (p *OwnerDisbursementImportProcessor) WithOwnerLookup(fn func(ctx context.Context, ownerID, tenantID domain.ID) (name string, code string, err error)) *OwnerDisbursementImportProcessor {
	p.ownerLookup = fn
	return p
}

// WithLogger wires a structured logger. Used today only for disbursement-mirror
// failure visibility — without it those errors only land in per-row result
// metadata that the orchestrator does not persist. Nil-safe.
func (p *OwnerDisbursementImportProcessor) WithLogger(l domain.Logger) *OwnerDisbursementImportProcessor {
	p.logger = l
	return p
}

// WithOrphanFinder wires the post-job sweep query. PostProcess uses it to find
// any owner_period_payout transactions from this job that didn't receive a
// disbursement mirror during ProcessRecord, and retries the mirror once.
// Nil-safe: when not wired, PostProcess skips the sweep.
func (p *OwnerDisbursementImportProcessor) WithOrphanFinder(fn func(ctx context.Context, tenantID, jobID domain.ID) ([]*financialDomain.Transaction, error)) *OwnerDisbursementImportProcessor {
	p.orphanFinder = fn
	return p
}

// WithCatalog attaches the payment method catalog and a tenant profile
// resolver function (Payment Method Catalog Phase 2, Stage C / C7). The
// catalog replaces the enum-based financialDomain.IsValidPaymentMethod check
// in ValidateRecord with a tenant-aware lookup (catalog.IsValidForTenant)
// that also accepts tenant-custom codes (Stage C decision #2) — codes that
// exist only in the tenant's L2 override and would be wrongly rejected by
// the static domain enum. Mirrors
// RenterPaymentImportProcessor.WithCatalog exactly.
//
// Both arguments are nil-safe: passing nil catalog preserves the legacy
// enum-based check; passing nil profileFetcher means the profile defaults
// to "".
func (p *OwnerDisbursementImportProcessor) WithCatalog(
	catalog *financialServices.PaymentMethodCatalog,
	profileFetcher func(ctx context.Context, tenantID domain.ID) string,
) *OwnerDisbursementImportProcessor {
	p.catalog = catalog
	p.profileFetcher = profileFetcher
	return p
}

// withTransactionCreator is the test-friendly variant of WithTransactionService that
// accepts the narrow disbursementTransactionCreator interface directly so unit tests
// can inject a lightweight mock without constructing a real TransactionService.
func (p *OwnerDisbursementImportProcessor) withTransactionCreator(svc disbursementTransactionCreator) *OwnerDisbursementImportProcessor {
	if svc != nil {
		p.transactionService = svc
	}
	return p
}

// withInlineProjector is the test-friendly variant of WithInlineLedgerProjector
// that accepts the narrow disbursementInlineProjector interface so unit tests can
// inject a lightweight fake without constructing a real LedgerService.
func (p *OwnerDisbursementImportProcessor) withInlineProjector(svc disbursementInlineProjector) *OwnerDisbursementImportProcessor {
	if svc != nil {
		p.inlineProjector = svc
	}
	return p
}

// NewOwnerDisbursementImportProcessor creates a new owner disbursement import processor.
// fileService and zipExtractor are nil-safe — when nil, ZIP attachment features are silently skipped.
func NewOwnerDisbursementImportProcessor(
	transactionRepo financialDomain.TransactionRepository,
	ledgerService *financialServices.LedgerService,
	ownerAccountSvc *financialServices.OwnerAccountService,
	resolveProperty func(ctx context.Context, tenantID domain.ID, identifier string) (*domain.ID, error),
	resolveOwner func(ctx context.Context, tenantID domain.ID, identifier string) (*domain.ID, error),
	fileService DocumentFileService,
	zipExtractor *importServices.ZipExtractor,
) *OwnerDisbursementImportProcessor {
	return &OwnerDisbursementImportProcessor{
		transactionRepo: transactionRepo,
		ledgerService:   ledgerService,
		ownerAccountSvc: ownerAccountSvc,
		resolveProperty: resolveProperty,
		resolveOwner:    resolveOwner,
		fileService:     fileService,
		zipExtractor:    zipExtractor,
	}
}

// normalizeRecord trims whitespace from all values
func (p *OwnerDisbursementImportProcessor) normalizeRecord(record map[string]string) map[string]string {
	normalized := make(map[string]string)
	for key, value := range record {
		normalized[key] = strings.TrimSpace(value)
	}
	return normalized
}

// GetEntityType returns the entity type this processor handles
func (p *OwnerDisbursementImportProcessor) GetEntityType() importDomain.EntityType {
	return importDomain.EntityTypeOwnerDisbursements
}

// PreProcess is called before processing starts. It resets the seenOwners map so that
// opening balances are always evaluated fresh at the start of each import job.
func (p *OwnerDisbursementImportProcessor) PreProcess(ctx context.Context, job *importDomain.ImportJob) error {
	p.seenOwners = make(map[string]bool)

	// Capture the job ID so ProcessRecord can build stable idempotency keys for
	// Alt-B (P4.1). Reset the per-row counter so keys are deterministic across reruns.
	if job != nil {
		p.currentJobID = job.ID
	} else {
		p.currentJobID = domain.ID{} // zero value — idempotency keys will be empty strings
	}
	atomic.StoreInt64(&p.currentRowIdx, 0)

	// C7 — resolve the tenant's regulatory profile once per job so
	// ValidateRecord can perform catalog-aware validation without a per-row
	// DB lookup. Mirrors RenterPaymentImportProcessor.PreProcess.
	p.currentTenantID = domain.ID{}
	p.tenantRegulatoryProfile = ""
	if job != nil {
		p.currentTenantID = job.TenantID
		if p.profileFetcher != nil {
			p.tenantRegulatoryProfile = p.profileFetcher(ctx, job.TenantID)
		}
	}

	// Self-heal: ensure both agency account kinds (commission_revenue + cash) exist
	// before processing rows. This is idempotent — existing rows are left unchanged.
	// Failure is non-fatal: a warning is logged and the import proceeds.
	if p.agencyAccountService != nil && job != nil {
		if err := p.agencyAccountService.EnsureAccountsProvisioned(ctx, job.TenantID, job.CreatedBy, "XOF"); err != nil {
			fmt.Printf("[OwnerDisbursementImport] Warning: failed to ensure agency accounts for tenant %s: %v\n", job.TenantID, err)
		}
	}

	// Prefetch the tenant's legacy-id → MAAGI maps once per job (server-side resolution; no export/bundle).
	p.legacyMaps = nil
	if p.legacyResolver != nil && job != nil {
		maps, err := p.legacyResolver.Prefetch(ctx, job.TenantID)
		if err != nil {
			return fmt.Errorf("prefetch legacy entity maps: %w", err)
		}
		p.legacyMaps = maps
		if len(maps.Duplicates) > 0 {
			fmt.Printf("WARN: owner-disbursement import — %d ambiguous legacy id(s) dropped from resolution (rows referencing them will fail): %+v\n", len(maps.Duplicates), maps.Duplicates)
		}
	}

	return nil
}

// PostProcess is called after all records have been processed.
// Two responsibilities:
//  1. Sweep for owner_period_payout transactions created by this job that
//     didn't get a disbursement mirror during ProcessRecord (e.g. a transient
//     DB error on the mirror Create that the per-row result.Metadata captured
//     but the orchestrator didn't surface).
//  2. Log a single structured summary so operators can grep
//     `tag=disbursement_mirror_sweep` and see how many gaps were healed.
//
// Failures inside the sweep are non-fatal — they're logged as Warn but do NOT
// fail the overall import job, since the transactions themselves are already
// committed and the Payment Center is a view-layer mirror.
func (p *OwnerDisbursementImportProcessor) PostProcess(ctx context.Context, job *importDomain.ImportJob, results *importDomain.BatchResults) error {
	if p.disbursementRepo == nil || p.orphanFinder == nil || job == nil {
		return nil
	}

	orphans, err := p.orphanFinder(ctx, job.TenantID, job.ID)
	if err != nil {
		if p.logger != nil {
			p.logger.Warn("disbursement mirror sweep — orphan query failed",
				domain.Field{Key: "tag", Value: "disbursement_mirror_sweep_query_failed"},
				domain.Field{Key: "job_id", Value: job.ID.String()},
				domain.Field{Key: "error", Value: err.Error()})
		}
		return nil
	}
	if len(orphans) == 0 {
		return nil
	}

	repaired := 0
	failed := 0
	for _, tx := range orphans {
		// Build payee snapshot the same way ProcessRecord does. Fall back to
		// client_name (typically the owner email) when no lookup is wired.
		ownerDisplayName := strings.TrimSpace(tx.ClientName)
		ownerDisplayCode := ""
		if p.ownerLookup != nil {
			if name, code, lookupErr := p.ownerLookup(ctx, tx.ClientID, tx.TenantID); lookupErr == nil {
				if name != "" {
					ownerDisplayName = name
				}
				ownerDisplayCode = code
			}
		}
		if ownerDisplayName == "" {
			ownerDisplayName = tx.ClientID.String()
		}
		payeeSnapshot, _ := marshalMetadata(map[string]interface{}{
			"name":           ownerDisplayName,
			"code":           ownerDisplayCode,
			"property":       tx.PropertyTitle,
			"backfilled_via": "post_process_sweep",
		})

		// Prefer net_amount; fall back to amount when net is zero/missing.
		amt := tx.NetAmount
		if amt.Amount <= 0 {
			amt = tx.Amount
		}

		disb, dErr := financialDomain.NewImportedDisbursement(
			tx.TenantID, tx.CreatedBy,
			financialDomain.PayeeTypeOwner, tx.ClientID, payeeSnapshot,
			amt, financialDomain.DisbursementMethodBankTransfer,
			tx.TransactionDate,
		)
		if dErr != nil {
			failed++
			if p.logger != nil {
				p.logger.Warn("disbursement mirror sweep — build failed",
					domain.Field{Key: "tag", Value: "disbursement_mirror_sweep_build_failed"},
					domain.Field{Key: "job_id", Value: job.ID.String()},
					domain.Field{Key: "transaction_id", Value: tx.ID.String()},
					domain.Field{Key: "owner_id", Value: tx.ClientID.String()},
					domain.Field{Key: "net_amount", Value: amt.Amount},
					domain.Field{Key: "currency", Value: amt.Currency},
					domain.Field{Key: "error", Value: dErr.Error()})
			}
			continue
		}
		disb.LedgerTransactionID = &tx.ID
		disb.SourceType = "import_job_sweep"
		sourceID := job.ID
		disb.SourceID = &sourceID

		if cErr := p.disbursementRepo.Create(ctx, disb); cErr != nil {
			failed++
			if p.logger != nil {
				p.logger.Warn("disbursement mirror sweep — create failed",
					domain.Field{Key: "tag", Value: "disbursement_mirror_sweep_create_failed"},
					domain.Field{Key: "job_id", Value: job.ID.String()},
					domain.Field{Key: "transaction_id", Value: tx.ID.String()},
					domain.Field{Key: "owner_id", Value: tx.ClientID.String()},
					domain.Field{Key: "error", Value: cErr.Error()})
			}
			continue
		}
		p.mirrorPayment(ctx, disb, "")
		repaired++
	}

	if p.logger != nil {
		p.logger.Info("disbursement mirror sweep complete",
			domain.Field{Key: "tag", Value: "disbursement_mirror_sweep"},
			domain.Field{Key: "job_id", Value: job.ID.String()},
			domain.Field{Key: "orphans_found", Value: len(orphans)},
			domain.Field{Key: "repaired", Value: repaired},
			domain.Field{Key: "failed", Value: failed})
	}
	return nil
}

// SupportsOperation returns whether this processor supports the given operation
func (p *OwnerDisbursementImportProcessor) SupportsOperation(operation importDomain.Operation) bool {
	return operation == importDomain.OperationCreate
}

// SetZipData validates and opens the ZIP archive for attachment extraction.
// When zipExtractor is nil (non-ZIP uploads), the data is silently ignored.
func (p *OwnerDisbursementImportProcessor) SetZipData(data []byte) error {
	if p.zipExtractor == nil {
		return nil
	}
	archive, err := p.zipExtractor.ValidateAndOpen(data)
	if err != nil {
		return fmt.Errorf("invalid ZIP archive: %w", err)
	}
	p.zipArchive = archive
	return nil
}

// Helper functions parseAmount, parseDate, parseBool are in validation_utils.go

// parseSignedAmount parses a possibly-negative numeric string to int64.
// Unlike parseAmount (which rejects negatives at the validator level), this variant
// allows negative values for opening balance amounts.
func parseSignedAmount(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("empty amount")
	}

	negative := false
	if strings.HasPrefix(s, "-") {
		negative = true
		s = s[1:]
	}

	abs, err := parseAmount(s)
	if err != nil {
		return 0, err
	}
	if negative {
		return -abs, nil
	}
	return abs, nil
}

// disbursementDateForOB extracts the disbursement_date from the record for use as the
// opening balance transaction date.  Falls back to today if the field is unparseable.
func disbursementDateForOB(record map[string]string) time.Time {
	if dateStr := strings.TrimSpace(record["disbursement_date"]); dateStr != "" {
		if t, err := parseDate(dateStr); err == nil {
			return t
		}
	}
	return time.Now().UTC()
}

// signString returns "positive" or "negative" for logging purposes.
func signString(n int64) string {
	if n < 0 {
		return "negative"
	}
	return "positive"
}

// marshalMetadata converts a metadata map to the JSONRaw jsonb format.
func marshalMetadata(m map[string]interface{}) (domain.JSONRaw, error) {
	b, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	return domain.JSONRaw(b), nil
}

// disbursementMethodFor maps an imported payment-method code to the payout's
// method: mobile money brands are mobile_money; unknown or empty is a bank transfer.
func disbursementMethodFor(code string) financialDomain.DisbursementMethod {
	switch strings.ToLower(strings.TrimSpace(code)) {
	case "orange_money", "wave", "mtn_momo", "moov_money", "mobile_money":
		return financialDomain.DisbursementMethodMobileMoney
	case "cash":
		return financialDomain.DisbursementMethodCash
	case "check", "cheque":
		return financialDomain.DisbursementMethodCheck
	}
	return financialDomain.DisbursementMethodBankTransfer
}
