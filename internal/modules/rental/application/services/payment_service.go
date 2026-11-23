package services

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"maagi/internal/modules/rental/application/interfaces"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/config"
	"maagi/internal/shared/domain"
)

var (
	ErrPaymentNotFound           = errors.New("payment not found")
	ErrInvalidPaymentData        = errors.New("invalid payment data")
	ErrUnauthorizedPaymentAccess = errors.New("unauthorized access to payment")
	ErrPaymentAlreadyPaid        = errors.New("payment is already paid")
	ErrPaymentCannotBeProcessed  = errors.New("payment cannot be processed")
	ErrInvalidPaymentAmount      = errors.New("invalid payment amount")
	ErrPaymentOverdue            = errors.New("payment is overdue")

	// Clearance-specific errors (Wave 2). HTTP 409 Conflict is the expected status
	// for these when surfaced by the handler in Wave 3.
	ErrPaymentNotPendingClearance = errors.New("payment is not pending clearance")
	ErrPaymentAlreadyReversed     = errors.New("payment is already reversed")

	// ErrRentPaymentsDeprecatedForInvoiceMode is returned when the manual
	// rent-payments API (POST /api/v1/rent-payments) is called for a lease
	// whose BillingMode is "invoice". rental.rent_payments is deprecated on
	// the invoice-first path — all financial data for invoice-mode leases
	// lives under financial.* (invoices, settlements, the ledger) and is
	// written exclusively via InvoicePaymentService.RecordInvoicePayment.
	// Schedule-mode (legacy) leases are unaffected and keep using this path.
	// HTTP 409 Conflict is the expected status when surfaced by the handler.
	ErrRentPaymentsDeprecatedForInvoiceMode = errors.New("rent_payments writes are deprecated for invoice-mode leases; use POST /api/v1/payments/invoice-settlement")
)

// PaymentMethodCatalogLookup is the minimal interface the PaymentService needs from
// the payment-method catalog. It reports whether a given payment-method code settles
// synchronously. Unknown codes are treated as synchronous (safe default — existing
// payments already recorded with unknown methods are not disturbed).
// The concrete implementation is financialServices.PaymentMethodCatalog; tests inject
// a simple stub.
type PaymentMethodCatalogLookup interface {
	// IsSynchronousMethod returns true when the method code settles synchronously
	// (cash, mobile money, card). Returns true for unknown codes (safe default).
	IsSynchronousMethod(code string) bool
}

// OwnerStatementSuperseder is the minimal interface the PaymentService needs from
// the owner statement module to supersede a published statement when a payment is
// reversed. The concrete implementation is owner/application/services.OwnerStatementService.
// Injected via SetOwnerStatementSuperseder to avoid an import cycle.
type OwnerStatementSuperseder interface {
	// FindIssuedStatementForPayment returns the ID of the first issued (or sent/viewed/finalized)
	// owner statement whose period covers the given paidDate for the lease's owner.
	// Returns nil, nil when no such statement exists — the caller treats this as
	// "payment was not included in a published statement, nothing to supersede."
	FindIssuedStatementForPayment(ctx context.Context, paidDate time.Time, leaseID, tenantID domain.ID) (*domain.ID, error)

	// Supersede locks the original statement and generates a corrected revision.
	// Returns the SupersedeResult; errors are propagated to the caller.
	Supersede(ctx context.Context, originalStatementID, actorID, tenantID domain.ID, reason string) (interface{}, error)
}

// paymentTxWriter persists a payment update together with a domain event to the
// outbox in a single transaction. The transaction boundary lives in
// infrastructure (repositories.PaymentTxWriter), keeping this service free of a
// persistence driver. Nil selects the direct event-bus fallback path.
type paymentTxWriter interface {
	UpdatePaymentWithEvent(ctx context.Context, payment *rentalDomain.RentPayment, event domain.DomainEvent) error
}

type PaymentService struct {
	paymentRepo      rentalDomain.RentPaymentRepository
	leaseRepo        rentalDomain.LeaseRepository
	eventBus         domain.EventBus
	txWriter         paymentTxWriter
	userLookup       interfaces.UserLookupService
	receiptGenerator interfaces.ReceiptGenerator

	// Wave 2 — async clearance
	methodCatalog            PaymentMethodCatalogLookup // nil → all methods treated as sync
	featureFlags             *config.FeatureFlags       // nil → clearance flag defaults to false
	ownerStatementSuperseder OwnerStatementSuperseder   // nil → supersede step skipped (Wave 2.5 not wired)

	// Per-transition audit log for the timeline drawer. nil → events not
	// recorded (degrades gracefully; the row's clearance fields still drive a
	// minimal timeline).
	eventLog rentalDomain.RentPaymentEventRepository

	// Phase 3 — period label rendering + payment-profile resolver for the
	// lease detail response enrichment (Period, LateAfter, Applications).
	// Both nil → enrichment is skipped and the new DTO fields are not
	// populated (backwards-compatible for callers that haven't wired this).
	periodLabel           *PeriodLabelService
	leaseSettingsResolver *LeaseSettingsResolver
	// effProfileResolver resolves a lease's FULL L0→L1→L2→L3 effective profile (C3.5-safe). Preferred over
	// the raw leaseSettingsResolver so a default-matching lease (nil Settings post-column-drop) still
	// resolves L1/L2. Optional; nil → the legacy L0+L3 short-circuit (behaviour-identical while
	// lease.Settings is populated).
	effProfileResolver *LeaseEffectiveProfileResolver

	// Phase 4 — schedule bootstrapper for the overpayment apply-to-next
	// orchestration. nil → the bootstrap path is disabled; an apply-to-next
	// overpayment with no existing next-period row falls back to hold-as-
	// credit (with the documented ReviewReason).
	bootstrapper ScheduleBootstrapper

	// invoiceModeFinancials (IF-11 G3) adds the invoice-mode leases' rent totals
	// to the agency financial summary (the rent_payments totals cover only
	// schedule-mode leases, which have rows). Optional; nil → schedule-only
	// summary (legacy).
	invoiceModeFinancials InvoiceModeFinancialsReader

	// invoiceLeasePayments (IF-11 G5) lists an invoice-mode lease's invoices as
	// payment rows for the agency per-lease payment view (invoice-mode leases have
	// no rent_payments). Optional; nil → rent_payments path (legacy).
	invoiceLeasePayments LeaseInvoicePaymentsReader

	// invoiceTenantPayments (IF-11 G5b) sources the agency tenant-wide payment
	// lists from invoices when the tenant has no schedule-mode leases (the
	// re-import case). Optional; nil → rent_payments path (legacy).
	invoiceTenantPayments TenantInvoicePaymentsReader
}

// LeaseInvoicePaymentsReader returns an invoice-mode lease's invoices mapped to
// rent-payment rows (the agency per-lease payment ledger view, IF-11 G5). Wired
// in bootstrap to the financial invoice repo so this module stays free of a
// financial import.
type LeaseInvoicePaymentsReader interface {
	PaymentsForLease(ctx context.Context, leaseID, tenantID domain.ID) ([]*rentalDomain.RentPayment, error)
}

// WithInvoiceLeasePayments wires the invoice-native per-lease payment list reader
// (IF-11 G5). Nil-safe.
func (s *PaymentService) WithInvoiceLeasePayments(r LeaseInvoicePaymentsReader) *PaymentService {
	s.invoiceLeasePayments = r
	return s
}

// TenantInvoicePaymentsReader lists an invoice-mode tenant's invoices as
// payment rows for the agency tenant-wide lists (IF-11 G5b). Each method is
// paginated and returns the total row count. Wired in bootstrap to the financial
// invoice repo so this module stays free of a financial import.
type TenantInvoicePaymentsReader interface {
	AllForTenant(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*rentalDomain.RentPayment, int64, error)
	OverdueForTenant(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*rentalDomain.RentPayment, int64, error)
	PendingForTenant(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*rentalDomain.RentPayment, int64, error)
	DueInRangeForTenant(ctx context.Context, tenantID domain.ID, from, to time.Time, offset, limit int) ([]*rentalDomain.RentPayment, int64, error)
}

// WithInvoiceTenantPayments wires the invoice-native tenant-wide payment list
// reader (IF-11 G5b). Nil-safe.
func (s *PaymentService) WithInvoiceTenantPayments(r TenantInvoicePaymentsReader) *PaymentService {
	s.invoiceTenantPayments = r
	return s
}

// useInvoiceTenantSource reports whether the tenant-wide payment lists should be
// served from invoices instead of rent_payments. Per doc-20's default, this is
// the "no schedule-mode leases" (re-imported, all-invoice) case — detected as
// the tenant having zero rent_payments rows, so the schedule source contributes
// nothing and no schedule-mode shadow invoices exist to double-list. A mixed
// tenant (any rent_payments rows) keeps today's schedule-only lists; the
// schedule+invoice merge for mixed tenants is the deferred G5b fast-follow.
func (s *PaymentService) useInvoiceTenantSource(ctx context.Context, tenantID domain.ID) bool {
	if s.invoiceTenantPayments == nil {
		return false
	}
	count, err := s.paymentRepo.Count(ctx, tenantID)
	if err != nil {
		log.Printf("WARNING: payment list source check failed for tenant %s, using rent_payments: %v", tenantID, err)
		return false
	}
	return count == 0
}

// InvoiceModeFinancialsReader returns a tenant's collected / billed / outstanding
// rent for INVOICE-MODE leases only, over a period (IF-11 G3). Invoice-mode-only
// so it never double-counts schedule-mode leases' dual-run shadow invoices.
type InvoiceModeFinancialsReader interface {
	InvoiceModeTotals(ctx context.Context, tenantID domain.ID, from, to time.Time) (collected, billed, outstanding int64, err error)
}

// WithInvoiceModeFinancials wires the invoice-mode financial-totals reader for
// the agency financial summary (IF-11 G3). Nil-safe.
func (s *PaymentService) WithInvoiceModeFinancials(r InvoiceModeFinancialsReader) *PaymentService {
	s.invoiceModeFinancials = r
	return s
}

// SetEventBus sets the event bus for publishing payment events.
func (s *PaymentService) SetEventBus(bus domain.EventBus) {
	s.eventBus = bus
}

// SetMethodCatalog wires the payment-method catalog so ProcessPayment can
// distinguish synchronous (cash/mobile/card) from async (cheque/transfer/deposit)
// methods. When not set, all methods are treated as synchronous — preserving the
// pre-Wave-1 behaviour. Called by the integration config at startup.
func (s *PaymentService) SetMethodCatalog(catalog PaymentMethodCatalogLookup) {
	s.methodCatalog = catalog
}

// SetFeatureFlags wires the feature-flag snapshot. Required for the
// async_payment_clearance_enabled gate in ProcessPayment. When not set, the flag
// defaults to false (sync-only mode).
func (s *PaymentService) SetFeatureFlags(flags *config.FeatureFlags) {
	s.featureFlags = flags
}

// SetEventLog wires the per-transition audit log. When set, every payment
// transition (record, pending stage, clear, reverse, refund, late fee)
// inserts a row into rental.rent_payment_events. When nil, the timeline
// drawer falls back to row-derived events (collapses multiple payments).
func (s *PaymentService) SetEventLog(repo rentalDomain.RentPaymentEventRepository) {
	s.eventLog = repo
}

// recordEvent inserts an audit event when the log is wired. Best-effort:
// a logging failure does NOT roll back the surrounding business transition
// (the row update already succeeded by the time we get here). Loud-log so
// missing events surface in monitoring.
//
// Assigns NewID() and OccurredAt when the caller didn't pre-fill them, so
// downstream code (e.g. cleared→pending back-link) can reference the event ID
// immediately without relying on GORM's RETURNING-into-wrapper-type behavior.
func (s *PaymentService) recordEvent(ctx context.Context, event *rentalDomain.RentPaymentEvent) {
	if s.eventLog == nil {
		return
	}
	if event.ID == (domain.ID{}) {
		event.ID = domain.NewID()
	}
	if event.OccurredAt.IsZero() {
		event.OccurredAt = time.Now().UTC()
	}
	if err := s.eventLog.Create(ctx, event); err != nil {
		log.Printf("WARNING: failed to record %s event for payment %s: %v", event.EventType, event.RentPaymentID, err)
	}
}

// SetOwnerStatementSuperseder wires the owner statement superseder. When set,
// Reverse will check whether the reversed payment was included in a published
// owner statement and call Supersede if so. When not set, the supersede step is
// silently skipped (safe degradation for environments where the owner module is
// not available).
func (s *PaymentService) SetOwnerStatementSuperseder(superseder OwnerStatementSuperseder) {
	s.ownerStatementSuperseder = superseder
}

// SetUserLookup sets the user lookup service for resolving author display names.
func (s *PaymentService) SetUserLookup(lookup interfaces.UserLookupService) {
	s.userLookup = lookup
}

// SetPaymentTxWriter wires the transactional writer for atomic payment update +
// outbox event publishing. Nil selects the direct event-bus fallback path.
func (s *PaymentService) SetPaymentTxWriter(w paymentTxWriter) {
	s.txWriter = w
}

// SetReceiptGenerator sets the receipt generator for synchronous receipt generation after payment.
func (s *PaymentService) SetReceiptGenerator(gen interfaces.ReceiptGenerator) {
	s.receiptGenerator = gen
}

// PaymentWithAuthor wraps a RentPayment with resolved author display names
// and Phase-3 computed fields (Period, LateAfter, decoded Applications).
type PaymentWithAuthor struct {
	*rentalDomain.RentPayment
	CreatedByName string `json:"created_by_name"`
	UpdatedByName string `json:"updated_by_name"`

	// Period is the lease-relative period this row covers, with a locale-
	// aware label rendered by PeriodLabelService. Nil for first-payment rows
	// (which use period_index=0 as a sentinel) and for legacy rows that
	// haven't been backfilled yet.
	Period *PaymentPeriodDTO `json:"period,omitempty"`

	// LateAfter is the date after which this period is overdue —
	// due_date + grace_days from the lease's effective PaymentProfile. Nil
	// for rows whose lease has grace_days = 0 (legacy "due day == late day"
	// semantics — the existing DueDate field already conveys the threshold).
	LateAfter *time.Time `json:"late_after,omitempty"`

	// Applications is the decoded receipt journal — one entry per receipt
	// applied to this period. Empty for never-paid rows. Read-only on the
	// wire; mutations go through the matcher / handler write path.
	Applications []rentalDomain.Application `json:"applications,omitempty"`
}

// PaymentPeriodDTO is the wire shape for the lease-relative period.
// Index is the 1-based ordinal; Label is the locale-rendered name
// (e.g. "Jan 2025", "Feb–Apr 2026", "janv. 2025", "févr.–avr. 2026").
type PaymentPeriodDTO struct {
	Index int    `json:"index"`
	Label string `json:"label"`
}

// Request/Response DTOs
type ProcessPaymentRequest struct {
	// PaymentID is set by the handler from the URL parameter (:id); it must NOT
	// carry a binding:"required" tag because it is not present in the request body.
	PaymentID     domain.ID    `json:"payment_id"`
	AmountPaid    domain.Money `json:"amount_paid" binding:"required"`
	PaymentMethod string       `json:"payment_method" binding:"required"`
	// TransactionID is optional in the request body — the handler auto-generates a
	// reference if the client sends an empty string. Removing binding:"required"
	// prevents a spurious 400 when the frontend omits the field (it now always sends
	// one, but the binding check ran before the auto-generation guard could apply).
	TransactionID     string  `json:"transaction_id"`
	ProcessorResponse *string `json:"processor_response,omitempty"`
	Notes             *string `json:"notes,omitempty"`
	AgentName         string  `json:"agent_name,omitempty"`
	// Cheque-specific fields (populated when payment_method == "check")
	ChequeBank   string `json:"cheque_bank,omitempty"`
	ChequeNumber string `json:"cheque_number,omitempty"`
	ChequeScanID string `json:"cheque_scan_id,omitempty"`

	// Phase 4 — overpayment-policy field. Consulted only by
	// ProcessPaymentWithOverpayment, not by the legacy ProcessPayment path.
	// Empty string means "use legacy 'mark this row overpaid' behaviour".
	OverpaymentPolicy rentalDomain.OverpaymentPolicy `json:"overpayment_policy,omitempty"`

	// AutoGenerateReceipt controls whether a PDF receipt is generated after
	// this payment is recorded. nil → default ON (tenant-level
	// AutoReceiptOnPayment toggle is the secondary gate). false → skip
	// generation for this single call. true → same as nil.
	AutoGenerateReceipt *bool `json:"auto_generate_receipt,omitempty"`
}

type ApplyLateFeeRequest struct {
	PaymentID     domain.ID    `json:"payment_id" binding:"required"`
	LateFeeAmount domain.Money `json:"late_fee_amount" binding:"required"`
}

type RefundPaymentRequest struct {
	PaymentID    domain.ID    `json:"payment_id" binding:"required"`
	RefundAmount domain.Money `json:"refund_amount" binding:"required"`
	Reason       string       `json:"reason" binding:"required"`
}

type CreatePaymentRequest struct {
	LeaseID   domain.ID    `json:"lease_id" binding:"required"`
	AmountDue domain.Money `json:"amount_due" binding:"required"`
	DueDate   time.Time    `json:"due_date" binding:"required"`
}

// ClearPaymentRequest carries the inputs for PaymentService.Clear.
// PaymentID is set by the handler from the URL parameter — it must NOT carry
// binding:"required" because it is not present in the request body.
//
// EventID is optional. When set, only the pending_recorded event with that
// ID is cleared (selective per-cheque clearance). When nil, every unsettled
// pending_recorded event on the row is cleared in one operation.
type ClearPaymentRequest struct {
	PaymentID          domain.ID  `json:"payment_id"`
	EventID            *domain.ID `json:"event_id,omitempty"`
	ClearanceReference string     `json:"clearance_reference"`
	Notes              string     `json:"notes,omitempty"`
}

// ReversePaymentRequest carries the inputs for PaymentService.Reverse.
// PaymentID is set by the handler from the URL parameter.
type ReversePaymentRequest struct {
	PaymentID domain.ID `json:"payment_id"`
	Reason    string    `json:"reason" binding:"required"`
	Notes     string    `json:"notes,omitempty"`
}

type PaymentResponse struct {
	Payment *PaymentWithAuthor `json:"payment"`
}

type PaymentsResponse struct {
	Payments   []*PaymentWithAuthor `json:"payments"`
	Total      int64                `json:"total"`
	TotalCount int64                `json:"total_count"`
	Page       int                  `json:"page"`
	PageSize   int                  `json:"page_size"`
}

type PaymentStatisticsResponse struct {
	Statistics *rentalDomain.PaymentStatistics `json:"statistics"`
}

func NewPaymentService(
	paymentRepo rentalDomain.RentPaymentRepository,
	leaseRepo rentalDomain.LeaseRepository,
) *PaymentService {
	return &PaymentService{
		paymentRepo: paymentRepo,
		leaseRepo:   leaseRepo,
	}
}

// WithPeriodLabel wires the PeriodLabelService used by enrichWithAuthors to
// populate PaymentWithAuthor.Period. When not wired, Period stays nil and
// the wire-shape is unchanged from pre-Phase-3 — clients that don't yet
// know about Period simply see it absent. Phase 3b feature.
func (s *PaymentService) WithPeriodLabel(labelSvc *PeriodLabelService) *PaymentService {
	s.periodLabel = labelSvc
	return s
}

// WithLeaseSettingsResolver wires the LeaseSettingsResolver used to merge
// platform → tenant → lease payment profiles for the LateAfter computation.
// When not wired, LateAfter stays nil. Phase 3b feature.
func (s *PaymentService) WithLeaseSettingsResolver(r *LeaseSettingsResolver) *PaymentService {
	s.leaseSettingsResolver = r
	return s
}

// WithEffectiveProfileResolver wires the C3.5-safe full-ladder resolver (L0→L1→L2→L3). Nil-safe.
func (s *PaymentService) WithEffectiveProfileResolver(r *LeaseEffectiveProfileResolver) *PaymentService {
	s.effProfileResolver = r
	return s
}

// WithBootstrapper wires the ScheduleBootstrapper used by the overpayment
// apply-to-next orchestration. When not wired, the bootstrap path is
// disabled and apply-to-next falls back to hold-as-credit when no next
// scheduled row exists. Phase 4 feature.
func (s *PaymentService) WithBootstrapper(b ScheduleBootstrapper) *PaymentService {
	s.bootstrapper = b
	return s
}

// enrichWithAuthors resolves CreatedBy/UpdatedBy UUIDs to display names, and
// (when wired) populates the Phase 3 fields Period, LateAfter, Applications
// on each row.
//
// Locale comes from the request's Accept-Language header where available;
// callers from non-HTTP paths pass "" and fall back to "en".
//
// The period/late_after enrichment groups payments by lease_id and looks up
// each lease once. For lease-detail responses this is at most one lookup per
// response; for cross-lease list endpoints it costs O(distinct leases).
func (s *PaymentService) enrichWithAuthors(ctx context.Context, payments []*rentalDomain.RentPayment) []*PaymentWithAuthor {
	result := make([]*PaymentWithAuthor, len(payments))

	var ids []domain.ID
	for _, p := range payments {
		ids = append(ids, p.CreatedBy, p.UpdatedBy)
	}

	names := map[domain.ID]string{}
	if s.userLookup != nil && len(ids) > 0 {
		if resolved, err := s.userLookup.GetUserDisplayNames(ctx, ids); err == nil {
			names = resolved
		}
	}

	for i, p := range payments {
		result[i] = &PaymentWithAuthor{
			RentPayment:   p,
			CreatedByName: names[p.CreatedBy],
			UpdatedByName: names[p.UpdatedBy],
		}
		// Phase 3: decode applications from JSONB. Always safe — empty for
		// rows that have never received a payment.
		if apps, err := p.DecodeApplications(); err == nil && len(apps) > 0 {
			result[i].Applications = apps
		}
	}

	// Phase 3: enrich with period + late_after when the optional deps are wired.
	s.enrichPeriodAndLateAfter(ctx, result, localeFromCtx(ctx))

	return result
}

// enrichPeriodAndLateAfter populates result[i].Period and result[i].LateAfter
// when periodLabel + leaseSettingsResolver are wired. Groups by lease so each
// lease is looked up at most once per response.
//
// Errors during lookup are silently swallowed — enrichment is best-effort;
// the wire shape stays valid (Period stays nil; LateAfter stays nil).
func (s *PaymentService) enrichPeriodAndLateAfter(
	ctx context.Context,
	rows []*PaymentWithAuthor,
	locale string,
) {
	if s.periodLabel == nil || s.leaseSettingsResolver == nil {
		return
	}

	// Group by lease_id; one lookup per distinct lease.
	byLease := map[domain.ID][]int{}
	for i, row := range rows {
		if row.RentPayment == nil || row.LeaseID == (domain.ID{}) {
			continue
		}
		byLease[row.LeaseID] = append(byLease[row.LeaseID], i)
	}

	platformDefault := rentalDomain.DefaultPaymentProfile()

	for leaseID, indexes := range byLease {
		// Tenant comes from the row (all rows share the same tenant in a
		// single response — handler enforces that).
		tenantID := rows[indexes[0]].RentPayment.TenantID
		lease, err := s.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
		if err != nil || lease == nil {
			continue
		}

		// Full-ladder resolution (L0→L1→L2→L3): a default-matching lease (nil Settings post-C3.5) still
		// resolves its tenant's L1/L2 default. While lease.Settings is populated this is identical to the
		// prior L0+L3 resolve (the lease layer wins). Falls back to the legacy short-circuit if the
		// full-ladder resolver isn't wired (unit tests).
		var profile rentalDomain.PaymentProfile
		if s.effProfileResolver != nil {
			profile = s.effProfileResolver.ResolveForLease(ctx, lease)
		} else {
			var leaseOverride *rentalDomain.PaymentProfile
			if lease.Settings != nil {
				leaseOverride = lease.Settings.PaymentProfile
			}
			profile = s.leaseSettingsResolver.Resolve(platformDefault, nil, nil, leaseOverride)
		}
		grace := profile.EffectiveGraceDays()

		for _, i := range indexes {
			row := rows[i]
			// Late-after when grace_days > 0.
			if grace > 0 && !row.DueDate.IsZero() {
				late := row.DueDate.AddDate(0, 0, grace)
				row.LateAfter = &late
			}
			// Period for recurring rows with a populated period_index.
			if row.PaymentKind == rentalDomain.PaymentKindRecurring &&
				row.PeriodIndex != nil && *row.PeriodIndex > 0 {
				row.Period = &PaymentPeriodDTO{
					Index: *row.PeriodIndex,
					Label: s.periodLabel.Render(lease.StartDate, profile.Frequency, *row.PeriodIndex, locale),
				}
			}
		}
	}
}

// localeFromCtx extracts the locale from the request context. Falls back to
// "en" when no locale is present. Recognises both Vue-i18n style values
// ("en", "fr") and full Accept-Language tags ("en-US", "fr-CI") by taking
// the leading 2-character code.
func localeFromCtx(ctx context.Context) string {
	if ctx == nil {
		return "en"
	}
	if v := ctx.Value(localeContextKey{}); v != nil {
		if s, ok := v.(string); ok && len(s) >= 2 {
			lc := strings.ToLower(s[:2])
			if lc == "fr" {
				return "fr"
			}
		}
	}
	return "en"
}

// localeContextKey is the context key under which the request's locale is
// stored by the locale-extracting middleware (or by handlers that read
// Accept-Language directly). Unexported — set via WithLocale below.
type localeContextKey struct{}

// WithLocale returns a new context carrying the given locale tag, used by
// the lease-detail handler to plumb Accept-Language into enrichment. Callers
// from non-HTTP paths can skip it; the enrichment defaults to "en".
func WithLocale(ctx context.Context, locale string) context.Context {
	if locale == "" {
		return ctx
	}
	return context.WithValue(ctx, localeContextKey{}, locale)
}

// enrichSingle is a convenience wrapper for a single payment.
func (s *PaymentService) enrichSingle(ctx context.Context, payment *rentalDomain.RentPayment) *PaymentWithAuthor {
	return s.enrichWithAuthors(ctx, []*rentalDomain.RentPayment{payment})[0]
}

// asyncClearanceActive returns true when the feature flag is enabled AND a
// payment-method catalog is wired. When either is absent the service falls back
// to the synchronous (pre-Wave-1) path.
func (s *PaymentService) asyncClearanceActive() bool {
	if s.featureFlags == nil || s.methodCatalog == nil {
		return false
	}
	return s.featureFlags.IsAsyncPaymentClearanceEnabled()
}

// isMethodSynchronous checks the catalog (when wired) to see whether the
// payment method settles synchronously. Returns true when the catalog is absent,
// the code is unknown, or the feature flag is off — all of which keep the
// existing synchronous behaviour.
func (s *PaymentService) isMethodSynchronous(code string) bool {
	if s.methodCatalog == nil {
		return true
	}
	return s.methodCatalog.IsSynchronousMethod(code)
}

// maybeGenerateReceiptAsync fires off a background receipt-generation job
// unless the caller explicitly opted out via auto_generate_receipt=false.
// nil means "use default" which is ON; the ReceiptGeneratorAdapter still
// applies the tenant-level AutoReceiptOnPayment toggle as a secondary gate.
func (s *PaymentService) maybeGenerateReceiptAsync(optOut *bool, paymentID, leaseID, tenantID domain.ID) {
	if optOut != nil && !*optOut {
		log.Printf("INFO: receipt generation skipped for payment %s (auto_generate_receipt=false)", paymentID.String())
		return
	}
	if s.receiptGenerator == nil {
		return
	}
	receiptGen := s.receiptGenerator
	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("PANIC: receipt generation panicked for payment %s: %v", paymentID.String(), r)
			}
		}()
		log.Printf("INFO: generating receipt for payment %s (lease %s, tenant %s)", paymentID.String(), leaseID.String(), tenantID.String())
		if err := receiptGen.GenerateReceipt(context.Background(), tenantID, leaseID, paymentID); err != nil {
			log.Printf("ERROR: failed to generate receipt for payment %s: %v", paymentID.String(), err)
		} else {
			log.Printf("INFO: receipt generated successfully for payment %s", paymentID.String())
		}
	}()
}

// ProcessPaymentSplitResponse is the response shape for
// ProcessPaymentWithOverpayment when the receipt is split across periods
// or held as credit. Returned in place of PaymentResponse so the caller
// can render the split summary (Apr paid in full; May partial X F).
type ProcessPaymentSplitResponse struct {
	// BoundPayment is the row the request originally targeted (the same
	// PaymentResponse shape returned by the legacy ProcessPayment path).
	BoundPayment *PaymentWithAuthor `json:"bound_payment"`

	// OverflowPayment is non-nil when the policy was apply-to-next AND a
	// next-period row existed (or could be bootstrapped) AND the receipt
	// amount exceeded the bound row's remaining balance.
	OverflowPayment *PaymentWithAuthor `json:"overflow_payment,omitempty"`

	// OverflowAmount is the money that landed on OverflowPayment (when
	// apply-to-next) or was held as credit on the lease (when
	// hold-as-credit). Zero when no split happened.
	OverflowAmount domain.Money `json:"overflow_amount"`

	// CreditBalanceAfter reflects the lease's credit_balance after the
	// operation. nil when no credit is held.
	CreditBalanceAfter *rentalDomain.LeaseCredit `json:"credit_balance_after,omitempty"`

	// Policy is the policy that was applied (echoes the request value, or
	// "apply-to-next" → "hold-as-credit" when fallback fired). Lets the FE
	// render the correct success toast even when fallback happens.
	Policy rentalDomain.OverpaymentPolicy `json:"policy"`
}

// applyExcessToNextRow handles the apply-to-next branch — looks up or
// bootstraps the next-period row, processes the excess against it, returns
// the split response. Falls back to hold-as-credit when no next-period row
// can be obtained (lease ending or bootstrapper not wired).
func (s *PaymentService) applyExcessToNextRow(
	ctx context.Context,
	boundRow *rentalDomain.RentPayment,
	firstResp *PaymentResponse,
	req ProcessPaymentRequest,
	excess domain.Money,
	tenantID, processedBy domain.ID,
) (*ProcessPaymentSplitResponse, error) {
	currentIdx := 0
	if boundRow.PeriodIndex != nil {
		currentIdx = *boundRow.PeriodIndex
	}

	var nextRow *rentalDomain.RentPayment
	if currentIdx > 0 {
		// Look up the next-period row, then bootstrap if missing.
		nextRow, _ = s.paymentRepo.FindRecurringByIndex(
			ctx, boundRow.LeaseID, currentIdx+1,
			req.AmountPaid.Currency,
			nil, // any status — we want to apply even to existing partial/paid rows in a future round
			tenantID,
		)
	}
	if nextRow == nil && s.bootstrapper != nil && currentIdx > 0 {
		lease, lookupErr := s.leaseRepo.GetByIDWithTenant(ctx, boundRow.LeaseID, tenantID)
		if lookupErr == nil && lease != nil {
			nextRow, _ = s.bootstrapper.EnsurePeriodGenerated(ctx, lease, currentIdx+1)
		}
	}
	if nextRow == nil {
		// Fall back to hold-as-credit — no next period to bind the excess to.
		return s.applyExcessAsCredit(ctx, boundRow.LeaseID, firstResp, req, excess, tenantID, processedBy)
	}

	// Process the excess against the next row. New transaction reference so
	// the per-row event log distinguishes the two halves of the split.
	nextReq := req
	nextReq.PaymentID = nextRow.ID
	nextReq.AmountPaid = excess
	nextReq.TransactionID = req.TransactionID + "/next"
	nextResp, err := s.ProcessPayment(ctx, nextReq, tenantID, processedBy)
	if err != nil {
		// Best-effort recovery: return what we have. The bound row is paid;
		// the overflow application failed and the operator must reconcile.
		log.Printf("WARNING: apply-to-next excess processing failed: %v", err)
		return &ProcessPaymentSplitResponse{
			BoundPayment:   firstResp.Payment,
			OverflowAmount: excess,
			Policy:         rentalDomain.PolicyApplyToNext,
		}, nil
	}

	return &ProcessPaymentSplitResponse{
		BoundPayment:    firstResp.Payment,
		OverflowPayment: nextResp.Payment,
		OverflowAmount:  excess,
		Policy:          rentalDomain.PolicyApplyToNext,
	}, nil
}

// applyExcessAsCredit handles the hold-as-credit branch — calls
// lease.HoldCredit + persists the lease. Receipt ID is derived
// deterministically from the receipt's content so re-runs are no-ops
// (DeriveReceiptID, Phase 2).
func (s *PaymentService) applyExcessAsCredit(
	ctx context.Context,
	leaseID domain.ID,
	firstResp *PaymentResponse,
	req ProcessPaymentRequest,
	excess domain.Money,
	tenantID, processedBy domain.ID,
) (*ProcessPaymentSplitResponse, error) {
	lease, err := s.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil || lease == nil {
		return nil, fmt.Errorf("hold-as-credit: load lease: %w", err)
	}

	receiptID := DeriveReceiptID(tenantID, leaseID, time.Now().UTC(), excess,
		req.TransactionID, req.ChequeNumber)
	if err := lease.HoldCredit(excess, receiptID); err != nil {
		return nil, fmt.Errorf("hold-as-credit: %w", err)
	}
	if err := s.leaseRepo.Update(ctx, lease); err != nil {
		return nil, fmt.Errorf("hold-as-credit: persist lease: %w", err)
	}

	return &ProcessPaymentSplitResponse{
		BoundPayment:       firstResp.Payment,
		OverflowAmount:     excess,
		CreditBalanceAfter: lease.CreditBalance,
		Policy:             rentalDomain.PolicyHoldAsCredit,
	}, nil
}

// derefString returns the string value of a pointer or empty string when nil.
// Small helper for converting *string request fields into the events table's
// non-null TEXT columns.
func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
