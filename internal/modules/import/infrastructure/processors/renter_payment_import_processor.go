package processors

import (
	"context"
	"fmt"
	"strings"
	"time"

	financialServices "maagi/internal/modules/financial/application/services"
	importServices "maagi/internal/modules/import/application/services"
	"maagi/internal/modules/import/infrastructure/resolvers"
	propertyDomain "maagi/internal/modules/property/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// RenterPaymentImportProcessor implements ImportProcessor for renter payment imports
type RenterPaymentImportProcessor struct {
	paymentRepo      rentalDomain.RentPaymentRepository
	leaseRepo        rentalDomain.LeaseRepository
	renterRepo       rentalDomain.RenterProfileRepository // nil-safe: used for renter_code lookup
	propertyRepo     propertyDomain.PropertyRepository    // nil-safe: used for property code lookup
	unitRepo         propertyDomain.UnitRepository        // nil-safe: used for unit number disambiguation
	ledgerService    *financialServices.LedgerService
	renterAccountSvc *financialServices.RenterAccountService
	ownerAccountSvc  *financialServices.OwnerAccountService
	fileService      DocumentFileService
	zipExtractor     *importServices.ZipExtractor
	zipArchive       *importServices.ZipArchive

	// catalog is used to validate payment_method CSV values against the
	// platform-default catalog (replacing the hardcoded validMethods map).
	// Nil-safe: when nil the processor accepts any non-empty payment_method
	// string without catalog validation (preserves legacy behaviour).
	catalog *financialServices.PaymentMethodCatalog

	// profileFetcher resolves a tenant ID to its regulatory profile string
	// (e.g. "west_africa"). Called once in PreProcess so ValidateRecord can
	// perform catalog-filtered validation without a per-row DB lookup.
	// Nil-safe: when nil the profile defaults to "" (universal-only methods).
	profileFetcher func(ctx context.Context, tenantID domain.ID) string

	// tenantRegulatoryProfile is populated by PreProcess via profileFetcher.
	tenantRegulatoryProfile string

	// seenLeases tracks leases for which at least one row has been processed in this job.
	// Used to ensure opening_balance is only applied on the first row per lease.
	seenLeases map[string]bool

	// currentImportJobID is the ID of the job currently being processed, set by
	// PreProcess. Stamped onto every rent_payment row so the end-of-job auto
	// ledger-posting (LedgerPostingService.getPaymentsByImportJob) can find
	// them. Without this, payments are created with ImportJobID=nil and the
	// auto-post finds 0 payments to post.
	currentImportJobID string

	// agencyAccountService is used in PreProcess to idempotently ensure both
	// agency account kinds (commission_revenue + cash) exist before rows are
	// processed. Nil-safe: when not wired the self-heal step is skipped.
	agencyAccountService *financialServices.AgencyAccountService

	// installmentPoster is the Bug B Phase 2 inline poster. When wired, the
	// processor emits ONE financial.transactions row per CSV installment
	// (per-installment audit) and marks the rent_payment ledger_status='posted'
	// so the end-of-job drain skips it. When nil, falls back to the legacy
	// behaviour (drain emits one cumulative transaction per (lease, due_date)).
	installmentPoster InstallmentPoster

	// invoiceBridge (optional, Phase D) upserts + correlates a legacy invoice
	// when a payment row carries an invoice_* block. Nil → payment-only rows.
	invoiceBridge *InvoicePaymentBridge

	// Inline-invoice diagnostics, tallied per job in maybeSettleInlineInvoice and
	// logged in PostProcess so operators can see created / skipped / failed at a
	// glance (e.g. to catch a file that carries no legacy_invoice_id column).
	invCreated int
	invSkipped int
	invFailed  int
	// invUnlinked counts invoice-mode payments recorded but not tied to an
	// invoice (IF-10 record+flag) — flagged ledger_status='unlinked' for the
	// reconciliation worklist.
	invUnlinked int
	// invNoStableRef counts invoice-mode payments that settled an invoice with
	// no transaction_reference (proposal 18 slice 3). Their allocation carries an
	// empty receipt_ref, so the slices-1/2 idempotency cannot dedup them — the row
	// is NOT re-import-safe (a re-run would double-settle it).
	invNoStableRef int

	// installmentSeq tracks the 1-based ordinal of each installment processed
	// for a given (lease, due_date) within the current import job. Used as a
	// fallback for the per-installment idempotency key when the CSV doesn't
	// carry a unique transaction_reference. Without per-row distinct keys,
	// subsequent installments collide with the first one on the unique index
	// and silently dedupe — defeating Phase 2's per-installment audit goal.
	installmentSeq map[string]int

	// Phase 4b — matcher hook. When wired AND the row carries any of the 4
	// new optional columns (payment_kind, line_items, coverage_periods,
	// bundle_id), ProcessRecord routes the row through the hook instead of
	// the legacy code path. Old-format CSVs (no new columns) keep using the
	// legacy logic unchanged — backwards-compatible.
	matcherHook *importServices.MatcherImportHook

	// matcherCounters tallies the §9.7 outcome counters for the current
	// import job. Keyed by HookAction.String() — clean_match, drift,
	// already_imported, first_payment_clean, etc. Read via
	// GetMatcherCounters after the job finishes.
	matcherCounters map[string]int

	// Phase 4b — event log. Required for the matcher hook apply path to
	// write a payment-recorded RentPaymentEvent (drives the per-payment
	// timeline drawer). Nil-safe: when unset, the apply still completes
	// but no event row is inserted — the timeline drawer will only show
	// the synthesized "Paiement créé" entry from row creation.
	eventLog rentalDomain.RentPaymentEventRepository

	// legacyResolver + legacyMaps provide server-side legacy-id resolution (no export/bundle). When wired,
	// a row carrying legacy_lease_id / legacy_lease_number / (legacy_renter_id + legacy_unit_id) resolves
	// to the MAAGI lease via the per-job prefetch (PreProcess); the lease_id / renter_code business-key
	// paths stay as the fallback. Optional; nil = legacy-id resolution disabled (pre-existing behaviour).
	legacyResolver legacyEntityPrefetcher
	legacyMaps     *resolvers.LegacyEntityMaps
}

// WithLegacyResolver wires server-side legacy-id resolution. Nil-safe; returns the receiver.
func (p *RenterPaymentImportProcessor) WithLegacyResolver(r legacyEntityPrefetcher) *RenterPaymentImportProcessor {
	p.legacyResolver = r
	return p
}

// InstallmentPoster is the narrow surface the processor needs from
// LedgerPostingService to post per-CSV-row installments inline. Defined here
// (not in the import application layer) so the processor doesn't depend on
// the full LedgerPostingService type.
type InstallmentPoster interface {
	PostInstallment(
		ctx context.Context,
		payment *rentalDomain.RentPayment,
		spec importServices.InstallmentSpec,
		importJobID string,
		tenantID, userID domain.ID,
	) error
}

// NewRenterPaymentImportProcessor creates a new renter payment import processor.
// fileService and zipExtractor are nil-safe — when nil, ZIP attachment features are silently skipped.
// renterRepo, propertyRepo, and unitRepo are optional (nil-safe): when nil the corresponding
// renter_code / property code / unit number lookups are skipped with a descriptive error.
func NewRenterPaymentImportProcessor(
	paymentRepo rentalDomain.RentPaymentRepository,
	leaseRepo rentalDomain.LeaseRepository,
	ledgerService *financialServices.LedgerService,
	renterAccountSvc *financialServices.RenterAccountService,
	ownerAccountSvc *financialServices.OwnerAccountService,
	fileService DocumentFileService,
	zipExtractor *importServices.ZipExtractor,
) *RenterPaymentImportProcessor {
	return &RenterPaymentImportProcessor{
		paymentRepo:      paymentRepo,
		leaseRepo:        leaseRepo,
		ledgerService:    ledgerService,
		renterAccountSvc: renterAccountSvc,
		ownerAccountSvc:  ownerAccountSvc,
		fileService:      fileService,
		zipExtractor:     zipExtractor,
	}
}

// WithAgencyAccountService wires the agency account service so that PreProcess can
// idempotently ensure both agency account kinds exist before processing starts.
// Nil-safe: when not set the self-heal step is silently skipped.
func (p *RenterPaymentImportProcessor) WithAgencyAccountService(svc *financialServices.AgencyAccountService) *RenterPaymentImportProcessor {
	p.agencyAccountService = svc
	return p
}

// WithInstallmentPoster wires the Bug B Phase 2 per-installment ledger poster.
// When set, each CSV row triggers its own financial.transactions row (audit
// trail per installment) and the rent_payment's ledger_status is marked
// "posted" inline so the end-of-job drain skips it. When nil, the processor
// falls back to the legacy behaviour (cumulative posting at end-of-job).
func (p *RenterPaymentImportProcessor) WithInstallmentPoster(poster InstallmentPoster) *RenterPaymentImportProcessor {
	p.installmentPoster = poster
	return p
}

// WithRenterRepo attaches the renter profile repository, enabling renter_code → renter lookup.
func (p *RenterPaymentImportProcessor) WithRenterRepo(repo rentalDomain.RenterProfileRepository) *RenterPaymentImportProcessor {
	p.renterRepo = repo
	return p
}

// WithPropertyRepo attaches the property repository, enabling property code lookup during lease disambiguation.
func (p *RenterPaymentImportProcessor) WithPropertyRepo(repo propertyDomain.PropertyRepository) *RenterPaymentImportProcessor {
	p.propertyRepo = repo
	return p
}

// WithUnitRepo attaches the unit repository, enabling unit number lookup during lease disambiguation.
func (p *RenterPaymentImportProcessor) WithUnitRepo(repo propertyDomain.UnitRepository) *RenterPaymentImportProcessor {
	p.unitRepo = repo
	return p
}

// WithCatalog attaches the payment method catalog and a tenant profile resolver
// function. The catalog replaces the hardcoded validMethods map in
// ValidateRecord; the profileFetcher is called once in PreProcess to determine
// the regulatory profile that governs which regional methods are accepted.
//
// Both arguments are nil-safe: passing nil catalog disables catalog validation
// (any non-empty method string is accepted); passing nil profileFetcher means
// the profile defaults to "" (only universal methods allowed).
func (p *RenterPaymentImportProcessor) WithCatalog(
	catalog *financialServices.PaymentMethodCatalog,
	profileFetcher func(ctx context.Context, tenantID domain.ID) string,
) *RenterPaymentImportProcessor {
	p.catalog = catalog
	p.profileFetcher = profileFetcher
	return p
}

// WithMatcherHook wires the Phase 4b matcher import hook. When set AND a
// CSV row carries any of the 4 new optional columns (payment_kind,
// line_items, coverage_periods, bundle_id), ProcessRecord routes through
// the hook instead of the legacy code path. Backward-compatible: when not
// wired OR when the row has no new columns, the legacy path runs unchanged.
//
// The processor reuses a single hook instance per import job so the
// classifier's per-batch state ("this lease's first chronological row")
// is consistent across all rows.
func (p *RenterPaymentImportProcessor) WithMatcherHook(
	hook *importServices.MatcherImportHook,
) *RenterPaymentImportProcessor {
	p.matcherHook = hook
	if p.matcherCounters == nil {
		p.matcherCounters = map[string]int{}
	}
	return p
}

// WithEventLog wires the rent_payment_events repository. When set, the
// matcher hook apply path writes a payment_recorded event per receipt so
// the timeline drawer renders the full audit trail (date, method, amount,
// transaction ref). Nil-safe — see struct comment.
func (p *RenterPaymentImportProcessor) WithEventLog(
	repo rentalDomain.RentPaymentEventRepository,
) *RenterPaymentImportProcessor {
	p.eventLog = repo
	return p
}

// GetMatcherCounters returns the §9.7 outcome counters tallied during the
// current import job. Empty map when the hook was not invoked. Read after
// PostProcess; the orchestrator typically surfaces these in the import
// summary report.
func (p *RenterPaymentImportProcessor) GetMatcherCounters() map[string]int {
	out := make(map[string]int, len(p.matcherCounters))
	for k, v := range p.matcherCounters {
		out[k] = v
	}
	return out
}

// hasMatcherColumns returns true when the CSV row carries any of the 4
// new optional matcher columns. Triggers the matcher path when the hook
// is wired; old-format rows fall through to the legacy logic.
func hasMatcherColumns(record map[string]string) bool {
	return strings.TrimSpace(record["payment_kind"]) != "" ||
		strings.TrimSpace(record["line_items"]) != "" ||
		strings.TrimSpace(record["coverage_periods"]) != "" ||
		strings.TrimSpace(record["bundle_id"]) != ""
}

// bumpMatcherCounter increments the counter for the given action.
// Defensive: tolerates a nil map.
func (p *RenterPaymentImportProcessor) bumpMatcherCounter(action importServices.HookAction, rejectionReason string) {
	if p.matcherCounters == nil {
		p.matcherCounters = map[string]int{}
	}
	key := action.String()
	// Refine the generic "rejected" bucket into specific summary keys.
	if action == importServices.ActionRecurringRejected && rejectionReason != "" {
		switch {
		case strings.Contains(rejectionReason, "lease not found"):
			key = "lease_not_found"
		case strings.Contains(rejectionReason, "before lease start"),
			strings.Contains(rejectionReason, "after lease end"):
			key = "outside_lease_term"
		case strings.Contains(rejectionReason, "currency mismatch"):
			key = "currency_mismatch"
		case strings.Contains(rejectionReason, "already fully paid"):
			key = "duplicate_period_conflict"
		}
	}
	p.matcherCounters[key]++
}

// normalizeRecord trims whitespace and sets defaults
func (p *RenterPaymentImportProcessor) normalizeRecord(record map[string]string) map[string]string {
	normalized := make(map[string]string, len(record))
	for k, v := range record {
		normalized[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}

	// Set default currency if not provided
	if normalized["currency"] == "" {
		normalized["currency"] = "XOF"
	}

	// Set default skip_ledger if not provided
	if normalized["skip_ledger"] == "" {
		normalized["skip_ledger"] = "true"
	}

	return normalized
}

// SetZipData validates and opens the ZIP archive for attachment extraction.
// When zipExtractor is nil (non-ZIP uploads), the data is silently ignored.
func (p *RenterPaymentImportProcessor) SetZipData(data []byte) error {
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

// Helper functions

// Helper functions parseAmount, parseDate, parseBool are in validation_utils.go

// buildApplicationFromRecord constructs a rentalDomain.Application from a
// CSV row, using the deterministic receipt_id computed by the hook. Keeps
// the matcher path's audit trail consistent with the interactive flow.
func buildApplicationFromRecord(
	receiptID string,
	paidAt time.Time,
	amount domain.Money,
	record map[string]string,
	recordedBy domain.ID,
) rentalDomain.Application {
	return rentalDomain.Application{
		ReceiptID:                  receiptID,
		ReceivedAt:                 paidAt,
		Amount:                     amount,
		Method:                     strings.TrimSpace(record["payment_method"]),
		TransactionRef:             strings.TrimSpace(record["transaction_reference"]),
		ChequeBank:                 strings.TrimSpace(record["cheque_bank"]),
		ChequeNumber:               strings.TrimSpace(record["cheque_number"]),
		Notes:                      strings.TrimSpace(record["notes"]),
		RecordedBy:                 recordedBy,
		RecordedAt:                 time.Now().UTC(),
		AppliedPeriodIndexChosenBy: "import",
	}
}
