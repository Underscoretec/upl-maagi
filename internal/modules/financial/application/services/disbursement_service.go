package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/application/persistence"
	"maagi/internal/shared/config"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/i18n"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// ErrInsufficientClearedFunds is returned by Create (owner disbursements
// only, and only when the clearance gate is enabled — see
// DisbursementClearanceGateEnabled) when the requested amount exceeds the
// owner's derived cleared-funds balance (OwnerClearedFundsReader). Mapped to
// HTTP 409 by the presentation layer under the INSUFFICIENT_CLEARED_FUNDS
// code; the frontend localizes from the code, not from this error's text.
var ErrInsufficientClearedFunds = errors.New("disbursement amount exceeds the owner's available cleared funds")

// disbursementTxWriter is the driver-free (ctx-only) tx-composable port
// Transition uses to run the disbursement aggregate write inside its
// unit-of-work. Its methods enlist in the caller's transaction via the ctx (see
// database.InTenantTx in the concrete repo), so no pgx.Tx appears here — keeping
// this service free of any persistence driver. Implemented by the concrete
// *repositories.DisbursementRepository.
type disbursementTxWriter interface {
	GetByIDForUpdate(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Disbursement, error)
	Update(ctx context.Context, d *domain.Disbursement) error
}

// disbursementTransactionCreator is the driver-free port over TransactionService
// Transition uses to post the disbursement's ledger transaction inside its
// unit-of-work. CreateTransactionCtx resolves the open tx from the ctx, so no
// pgx.Tx leaks into this service. Satisfied structurally by *TransactionService.
type disbursementTransactionCreator interface {
	CreateTransactionCtx(ctx context.Context, req CreateTransactionRequest, tenantID, createdBy sharedDomain.ID) (*domain.Transaction, error)
}

// disbursementLedgerProjector is the driver-free port over LedgerProjector
// Transition uses for inline ledger projection inside its unit-of-work.
// ProjectInlineCtx resolves the open tx from the ctx. Satisfied structurally by
// *events.LedgerProjector.
type disbursementLedgerProjector interface {
	ProjectInlineCtx(ctx context.Context, transaction *domain.Transaction) error
}

// ─── F2b-A: effective clearance gate + reservation ceiling + concurrency guard ─

// TenantGateFlagReader resolves a per-org (tenant) override for the owner-
// disbursement clearance gate. Returns nil when the tenant has not set an
// explicit override — the caller falls back to the global
// DisbursementClearanceGateEnabled flag. Modeled on
// cmd/api/bootstrap/modules/temporal.go's tenantFlagProvider.IsTemporalEnabled
// (a TTL-cached SQL read of tenant.organizations.settings under
// database.RunInTenantTx), but tri-state rather than default-true: temporal's
// opt-OUT model doesn't apply here since this gate defaults OFF, not ON.
// Implemented by an adapter wired in bootstrap (see
// cmd/api/bootstrap/modules/financial_routes.go).
type TenantGateFlagReader interface {
	DisbursementClearanceGateEnabled(ctx context.Context, tenantID sharedDomain.ID) (*bool, error)
}

// pendingOwnerDisbursementsReader is the narrow, driver-free port Create
// consults for the reservation-aware ceiling: the sum of this owner's
// disbursements that have NOT yet posted a ledger leg (status draft /
// pending_signature — ClearedFundsForOwner only reflects deposited+
// disbursements, since the owner_period_payout ledger leg is posted once, at
// mark_deposited; see Transition). Not part of domain.DisbursementRepository
// (same reasoning as ownerClearedFundsLedgerReader in
// owner_cleared_funds_reader.go — adding it there would force every mock of
// that wider interface to grow a method it doesn't need). Satisfied
// structurally by *repositories.DisbursementRepository.
type pendingOwnerDisbursementsReader interface {
	SumPendingOwnerDisbursements(ctx context.Context, ownerID, tenantID sharedDomain.ID) (sharedDomain.Money, error)
}

// ownerGateLocker takes a transaction-scoped Postgres advisory lock keyed on
// (tenantID, ownerID) so two concurrent Create calls for the same owner
// serialize around the cleared-funds + reservation check — closing the TOCTOU
// window between reading availableForNew and inserting the new draft. The
// lock is released automatically when the enclosing transaction ends
// (pg_advisory_xact_lock), so there is no explicit unlock method. Satisfied
// structurally by *repositories.DisbursementRepository.
type ownerGateLocker interface {
	LockOwnerGate(ctx context.Context, tenantID, ownerID sharedDomain.ID) error
}

// ─── PayeeResolver ────────────────────────────────────────────────────────────

// PayeeResolver resolves a payee's display snapshot from their UUID.
// Each payee-owning module (owner, vendor, rental) provides its own
// implementation. Wave 4 bootstrap wires real resolvers; until then the
// stub implementation in disbursement_service_stub.go is used.
type PayeeResolver interface {
	Resolve(ctx context.Context, payeeType domain.PayeeType, payeeID sharedDomain.ID, tenantID sharedDomain.ID) (snapshot map[string]interface{}, err error)
}

// ─── DisbursementService ──────────────────────────────────────────────────────

// DisbursementService manages the full lifecycle of outbound Disbursements.
// Transition to deposited atomically emits one financial.transactions row and
// projects ledger entries via LedgerProjector in the same database transaction.
type DisbursementService struct {
	disbursementRepo   domain.DisbursementRepository
	destinationRepo    domain.PartyAccountRepository
	transactionService disbursementTransactionCreator // nil-safe
	ledgerProjector    disbursementLedgerProjector    // nil-safe
	batchAdvances      batchAdvanceChecker            // nil-safe
	payoutHolds        PayoutHoldChecker              // nil-safe: payouts held for a succession owner
	summarizer         DisbursementSummarizer         // nil-safe: exact KPI totals
	logger             sharedDomain.Logger
	payeeResolver      PayeeResolver          // nil-safe stub accepted
	tenantLangResolver TenantLanguageResolver // nil-safe; defaults to "fr"

	// tx + disbursementPgx back the driver-free Transition unit-of-work
	// (WithinTenantTx → GetByIDForUpdate → CreateTransactionCtx +
	// ProjectInlineCtx → Update). Wired via WithTxManager /
	// WithDisbursementPgxWriter; must be non-nil for Transition to run.
	tx              persistence.TxManager
	disbursementPgx disbursementTxWriter

	// featureFlags + clearedFundsReader back the F2b-B clearance gate in
	// Create (owner payees only). Both nil-safe: when either is unset, or the
	// flag is off, the gate block is a complete no-op — current Create
	// behaviour is unchanged. Wired via WithFeatureFlags /
	// WithOwnerClearedFundsReader.
	featureFlags       *config.FeatureFlags
	clearedFundsReader OwnerClearedFundsReader
	// availableFundsReader backs EnforceAvailable (Payment Center batches): the owner funds read
	// model's Available, which counts expenses, advance recoveries and opening balances.
	availableFundsReader OwnerAvailableFundsReader

	// F2b-A additions, all nil-safe (each degrades independently so a
	// partially-wired deployment doesn't panic):
	//   - tenantGateFlagReader: per-org override of the clearance gate,
	//     consulted before the global featureFlags (see
	//     effectiveClearanceGateEnabled).
	//   - pendingDisbursementsReader: reservation-aware ceiling — subtracts
	//     this owner's not-yet-posted draft/pending_signature disbursements
	//     from the cleared-funds balance before comparing.
	//   - ownerGateLocker: transaction-scoped advisory lock closing the TOCTOU
	//     between the balance check and the INSERT for concurrent Creates on
	//     the same owner. Only consulted when tx is also wired (see Create) —
	//     locking without wrapping the check+insert in one tx provides no
	//     protection.
	tenantGateFlagReader       TenantGateFlagReader
	pendingDisbursementsReader pendingOwnerDisbursementsReader
	ownerGateLocker            ownerGateLocker

	// paymentRepo records the payments that settle a payout (one or several);
	// channelValidator checks a payment's channel against the tenant's payment
	// methods. Both required to record payments; without them payments are
	// refused rather than stored unchecked.
	paymentRepo      domain.DisbursementPaymentRepository
	channelValidator ExpenseChannelValidator

	// bills + billPayer: a vendor disbursement pays approved bills (disbursement_bills.go).
	bills     DisbursementBillStore
	billPayer disbursementBillPayer

	// events writes disbursement.paid (and any later events) to the outbox in the
	// transition's unit of work, so a payout notice goes out once it commits.
	events outbox.Writer

	// taxAuthorityPosts looks a tax authority accounting post up in the country pack
	// (disbursement_tax_authority.go); nil refuses a post code.
	taxAuthorityPosts TaxAuthorityPostResolver
	// taxAllocator + taxReserves: a payment to the tax authority pays instalments (disbursement_tax_allocations.go).
	taxAllocator TaxPaymentAllocator
	taxReserves  taxReserveAccess
	taxAdvances  taxAdvanceAccess
}

// WithOutbox wires the outbox the disbursement's events are written to.
func (s *DisbursementService) WithOutbox(w outbox.Writer) *DisbursementService {
	s.events = w
	return s
}

// saveEvents writes the disbursement's pending events in the caller's unit of work.
func (s *DisbursementService) saveEvents(txCtx context.Context, d *domain.Disbursement) error {
	if s.events == nil {
		return nil
	}
	for _, e := range d.GetEvents() {
		if err := s.events.SaveEventCtx(txCtx, e); err != nil {
			return fmt.Errorf("failed to save disbursement event to outbox: %w", err)
		}
	}
	d.ClearEvents()
	return nil
}

// WithPaymentRepository wires the disbursement payment store.
func (s *DisbursementService) WithPaymentRepository(r domain.DisbursementPaymentRepository) *DisbursementService {
	s.paymentRepo = r
	return s
}

// WithChannelValidator wires the payment-method check for payment channels.
func (s *DisbursementService) WithChannelValidator(v ExpenseChannelValidator) *DisbursementService {
	s.channelValidator = v
	return s
}

// WithFeatureFlags wires the global feature-flag snapshot used by the
// clearance gate in Create (DisbursementClearanceGateEnabled). Nil-safe: when
// not set, the gate defaults to off.
func (s *DisbursementService) WithFeatureFlags(flags *config.FeatureFlags) *DisbursementService {
	s.featureFlags = flags
	return s
}

// WithOwnerClearedFundsReader wires the derived cleared-funds reader the
// clearance gate in Create consults for owner payees. Nil-safe: when not
// set, the gate defaults to off.
func (s *DisbursementService) WithOwnerClearedFundsReader(r OwnerClearedFundsReader) *DisbursementService {
	s.clearedFundsReader = r
	return s
}

// WithTxManager wires the driver-agnostic unit-of-work Transition runs on.
// OwnerAvailableFundsReader returns what an owner has available to disburse now: the owner's
// balance less disbursements in progress. Implemented by *OwnerFundsService.
type OwnerAvailableFundsReader interface {
	AvailableForOwner(ctx context.Context, tenantID, ownerID sharedDomain.ID) (sharedDomain.Money, error)
}

// WithOwnerAvailableFundsReader wires the funds check used by requests with EnforceAvailable.
func (s *DisbursementService) WithOwnerAvailableFundsReader(r OwnerAvailableFundsReader) *DisbursementService {
	s.availableFundsReader = r
	return s
}

// batchAdvanceChecker tells whether a disbursement still has a batch advance to
// send with it. Implemented by *repositories.DisbursementBatchRepository.
type batchAdvanceChecker interface {
	HasPendingBatchAdvance(ctx context.Context, tenantID, disbursementID sharedDomain.ID) (bool, error)
}

// WithSummarizer makes GetKPIAggregate exact (one aggregate query instead of the first 100 rows of
// each status).
func (s *DisbursementService) WithSummarizer(r DisbursementSummarizer) *DisbursementService {
	s.summarizer = r
	return s
}

// WithBatchAdvanceChecker stops a disbursement prepared in a batch with an advance
// from being sent on its own: the batch sends both parts as one payment.
func (s *DisbursementService) WithBatchAdvanceChecker(c batchAdvanceChecker) *DisbursementService {
	s.batchAdvances = c
	return s
}

func (s *DisbursementService) WithTxManager(tx persistence.TxManager) *DisbursementService {
	s.tx = tx
	return s
}

// WithTenantGateFlagReader wires the per-org override for the clearance gate
// (F2b-A). Nil-safe: when not set, the effective decision is just the global
// DisbursementClearanceGateEnabled flag.
func (s *DisbursementService) WithTenantGateFlagReader(r TenantGateFlagReader) *DisbursementService {
	s.tenantGateFlagReader = r
	return s
}

// WithPendingOwnerDisbursementsReader wires the reservation-aware ceiling
// reader (F2b-A). Nil-safe: when not set, the gate compares against the raw
// cleared-funds balance only (the F2b-B behaviour), without reserving for
// other in-flight (draft/pending_signature) disbursements for the same owner.
func (s *DisbursementService) WithPendingOwnerDisbursementsReader(r pendingOwnerDisbursementsReader) *DisbursementService {
	s.pendingDisbursementsReader = r
	return s
}

// WithOwnerGateLocker wires the per-(tenant,owner) advisory-lock port (F2b-A).
// Nil-safe: when not set, the gate still enforces the balance check but
// without the concurrency guard — two concurrent Creates could both read the
// same cleared-funds snapshot and jointly over-commit the owner's balance.
func (s *DisbursementService) WithOwnerGateLocker(l ownerGateLocker) *DisbursementService {
	s.ownerGateLocker = l
	return s
}

// WithDisbursementPgxWriter wires the ctx-only tx-composable disbursement writer.
func (s *DisbursementService) WithDisbursementPgxWriter(w disbursementTxWriter) *DisbursementService {
	s.disbursementPgx = w
	return s
}

// SetTenantLanguageResolver wires the optional tenant-language resolver used
// to produce locale-aware ledger descriptions on the mark_deposited path.
// Nil-safe: callers without a resolver get French (KCRA's operational language).
func (s *DisbursementService) SetTenantLanguageResolver(r TenantLanguageResolver) {
	if r != nil {
		s.tenantLangResolver = r
	}
}

// SetPayeeResolver replaces the resolver after construction. Used by main.go
// to swap the Phase 1 stub for the real owner/vendor/rental-aware resolver
// once all modules have started (financial.Startup runs before owner.Startup
// is complete enough to expose its services through the registry).
func (s *DisbursementService) SetPayeeResolver(r PayeeResolver) {
	if r != nil {
		s.payeeResolver = r
	}
}

// SetLedgerProjector replaces the projector after construction. The financial
// module builds the disbursement service in RegisterRoutes but the projector
// itself isn't created until RegisterEventHandlers runs later — so main.go
// wires this once both hooks have fired, otherwise the mark_deposited
// transition panics on a nil receiver when projecting ledger entries.
func (s *DisbursementService) SetLedgerProjector(p disbursementLedgerProjector) {
	if p != nil {
		s.ledgerProjector = p
	}
}

// NewDisbursementService creates a DisbursementService.
// payeeResolver may be a stub (returns an empty map) for Phase 1; real
// resolvers are wired in Wave 4 bootstrap.
func NewDisbursementService(
	disbursementRepo domain.DisbursementRepository,
	destinationRepo domain.PartyAccountRepository,
	transactionService disbursementTransactionCreator,
	ledgerProjector disbursementLedgerProjector,
	logger sharedDomain.Logger,
	payeeResolver PayeeResolver,
) *DisbursementService {
	return &DisbursementService{
		disbursementRepo:   disbursementRepo,
		destinationRepo:    destinationRepo,
		transactionService: transactionService,
		ledgerProjector:    ledgerProjector,
		logger:             logger,
		payeeResolver:      payeeResolver,
	}
}

// ─── Request / payload types ──────────────────────────────────────────────────

// CreateDisbursementRequest carries the inputs for DisbursementService.Create.
type CreateDisbursementRequest struct {
	// PayeeType is the raw string from the API; validated to domain.PayeeType.
	PayeeType string
	PayeeID   sharedDomain.ID
	Amount    sharedDomain.Money
	// Method is the raw string; validated to domain.DisbursementMethod.
	Method               string
	DestinationID        *sharedDomain.ID
	ReferencePeriodStart *time.Time
	ReferencePeriodEnd   *time.Time
	LinkedArtefactType   string
	LinkedArtefactID     *sharedDomain.ID
	// BillIDs are the approved bills a vendor disbursement pays (required for a vendor, refused
	// for anyone else); Amount must be their total.
	BillIDs []sharedDomain.ID
	// TaxAllocations are the instalments a tax authority payment pays (required for it, refused for anyone else).
	TaxAllocations []TaxAllocationLine
	Notes          string
	// PayeeNameHint is a free-text display name provided by the caller for
	// synthetic payees (tax_authority / other) where the resolver cannot
	// look up an entity record. The PayeeResolver uses it as the snapshot
	// name when no real entity is found, preventing the list cell from
	// falling back to the raw UUID.
	PayeeNameHint string
	// AccountingPost is the tax authority's accounting post a tax_authority payment pays (country pack code).
	// The payee id is derived from it (one payee per post); refused for any other payee.
	AccountingPost string
	// EnforceAvailable applies the owner cleared-funds check (locked, in the same unit-of-work as
	// the insert) whatever the clearance-gate setting. Payment Center batches set it: a batch
	// disbursement never pays more than the owner's available funds; any excess is an advance.
	EnforceAvailable bool
}

// TransitionAction enumerates the allowed action strings for Transition.
type TransitionAction string

const (
	ActionRequestSignature TransitionAction = "request_signature"
	ActionMarkDeposited    TransitionAction = "mark_deposited"
	ActionConfirm          TransitionAction = "confirm"
	ActionCancel           TransitionAction = "cancel"
	ActionFail             TransitionAction = "fail"
)

// TransitionPayload carries optional ancillary data needed by certain actions.
// For mark_deposited and confirmed the operator can provide either a
// document UUID (when a scan is uploaded) or a free-text reference (bank slip
// number, transfer ref, etc.) — at least one is required.
type TransitionPayload struct {
	DepositDocumentID      *sharedDomain.ID
	DepositReference       string
	ConfirmationDocumentID *sharedDomain.ID
	ConfirmationReference  string
	Reason                 string
}

// UpdateDraftFields carries the fields that may be edited while the
// disbursement is still in draft status.
type UpdateDraftFields struct {
	Amount        *sharedDomain.Money
	Notes         *string
	DestinationID *sharedDomain.ID
}

// ─── Create ───────────────────────────────────────────────────────────────────

// Create validates inputs, resolves the payee snapshot, optionally validates
// and snapshots the destination, and persists a new Disbursement in draft status.
func (s *DisbursementService) Create(
	ctx context.Context,
	req CreateDisbursementRequest,
	tenantID, userID sharedDomain.ID,
) (*domain.Disbursement, error) {
	s.logger.Info("Creating disbursement",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		sharedDomain.Field{Key: "payee_type", Value: req.PayeeType},
		sharedDomain.Field{Key: "payee_id", Value: req.PayeeID},
	)

	// Validate enums.
	if !domain.IsValidPayeeType(req.PayeeType) {
		return nil, sharedDomain.NewDomainError("invalid_payee_type",
			"payee_type must be one of: owner, vendor, renter, tax_authority, other")
	}
	payeeType := domain.PayeeType(req.PayeeType)

	if !domain.IsValidDisbursementMethod(req.Method) {
		return nil, sharedDomain.NewDomainError("invalid_disbursement_method",
			"method must be one of: bank_transfer, mobile_money, cash, check, wire_swift, other")
	}
	method := domain.DisbursementMethod(req.Method)

	if payeeType == domain.PayeeTypeVendor && len(req.BillIDs) == 0 {
		return nil, sharedDomain.NewDomainError("vendor_bills_required", "a vendor payment must name the approved bills it pays")
	}
	if payeeType != domain.PayeeTypeVendor && len(req.BillIDs) > 0 {
		return nil, sharedDomain.NewDomainError("bills_only_for_vendors", "only a vendor payment can pay bills")
	}
	if len(req.BillIDs) > 0 && (s.bills == nil || s.tx == nil) {
		return nil, sharedDomain.NewDomainError("bill_payment_unavailable", "bills cannot be paid right now")
	}

	// The tax authority: one stable payee per accounting post, whatever id the caller sent.
	postSnapshot, err := s.resolveTaxAuthorityPayee(ctx, &req, tenantID)
	if err != nil {
		return nil, err
	}
	if isTax := payeeType == domain.PayeeTypeTaxAuthority; isTax != (len(req.TaxAllocations) > 0) {
		if isTax {
			return nil, ErrTaxAllocationsRequired // on the owners' behalf (product owner, 2026-12-22)
		}
		return nil, ErrTaxAllocationsOnlyForTaxAuthority
	}

	// Resolve payee snapshot.
	var payeeSnapshotMap map[string]interface{}
	if s.payeeResolver != nil {
		var resolveErr error
		payeeSnapshotMap, resolveErr = s.payeeResolver.Resolve(ctx, payeeType, req.PayeeID, tenantID)
		if resolveErr != nil {
			s.logger.Warn("DisbursementService.Create: payee resolver returned error — using empty snapshot",
				sharedDomain.Field{Key: "payee_id", Value: req.PayeeID},
				sharedDomain.Field{Key: "error", Value: resolveErr.Error()},
			)
			payeeSnapshotMap = map[string]interface{}{}
		}
	} else {
		payeeSnapshotMap = map[string]interface{}{}
	}

	// PayeeNameHint fallback — when the resolver couldn't produce a name
	// (typically synthetic tax_authority / other payees with no underlying
	// entity record), use the caller-supplied hint so the snapshot still
	// carries a human-readable name and the list cell doesn't fall back to
	// the raw UUID. The hint never overrides a resolver-supplied name.
	if req.PayeeNameHint != "" {
		if existing, _ := payeeSnapshotMap["name"].(string); existing == "" {
			payeeSnapshotMap["name"] = req.PayeeNameHint
		}
	}
	for k, v := range postSnapshot {
		if k == "default_name" {
			if existing, _ := payeeSnapshotMap["name"].(string); existing == "" {
				payeeSnapshotMap["name"] = v
			}
			continue
		}
		payeeSnapshotMap[k] = v
	}

	payeeSnapshotJSON, err := json.Marshal(payeeSnapshotMap)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payee snapshot: %w", err)
	}

	// Validate + snapshot destination (optional).
	var destinationID *sharedDomain.ID
	var destinationSnapshotJSON []byte

	if req.DestinationID != nil {
		dest, findErr := s.destinationRepo.FindByID(ctx, *req.DestinationID, tenantID)
		if findErr != nil {
			return nil, findErr // already typed (ErrPartyAccountNotFound or wrapped)
		}

		// Belt-and-braces: payee_type + payee_id must match.
		if dest.HolderType != domain.HolderTypeOf(payeeType) {
			return nil, sharedDomain.NewDomainError("destination_payee_type_mismatch",
				"destination payee_type does not match the disbursement payee_type")
		}
		if !dest.HasPurpose(domain.AccountPurposePayout) {
			return nil, sharedDomain.NewDomainError("destination_not_for_payout",
				"this account receives payments; it cannot be paid into")
		}
		if dest.HolderID != req.PayeeID {
			return nil, sharedDomain.NewDomainError("destination_payee_id_mismatch",
				"destination payee_id does not match the disbursement payee_id")
		}

		// Currency consistency check.
		if dest.Currency != "" && req.Amount.Currency != "" && dest.Currency != req.Amount.Currency {
			return nil, sharedDomain.NewDomainError("destination_currency_mismatch",
				fmt.Sprintf("destination currency %q conflicts with disbursement amount currency %q",
					dest.Currency, req.Amount.Currency))
		}

		destinationID = req.DestinationID

		destinationSnapshotJSON, err = json.Marshal(dest.Snapshot())
		if err != nil {
			return nil, fmt.Errorf("failed to marshal destination snapshot: %w", err)
		}
	}

	// Build the aggregate. Persisted below — either directly (gate not
	// applicable) or atomically with the gate check (gate applicable), so the
	// INSERT always happens before any advisory lock held by the gate check is
	// released.
	d, err := domain.NewDisbursement(
		tenantID,
		userID,
		payeeType,
		req.PayeeID,
		payeeSnapshotJSON,
		req.Amount,
		method,
		destinationID,
		destinationSnapshotJSON,
	)
	if err != nil {
		return nil, err
	}
	if err := s.fillDefaultDestination(ctx, d, tenantID); err != nil {
		return nil, err
	}

	// Carry optional linkage fields.
	if req.Notes != "" {
		d.Notes = req.Notes
	}
	if req.LinkedArtefactType != "" {
		d.SourceType = req.LinkedArtefactType
	}
	if req.LinkedArtefactID != nil {
		d.SourceID = req.LinkedArtefactID
	}

	if len(req.TaxAllocations) > 0 {
		if err := s.createWithTaxAllocations(ctx, d, req, tenantID, userID); err != nil {
			return nil, err
		}
		return d, nil
	}

	// A vendor payment: lock its bills, check them, and save it with them.
	if len(req.BillIDs) > 0 {
		billIDs := uniqueIDs(req.BillIDs)
		if len(billIDs) == 1 {
			d.SourceType, d.SourceID = "expense", &billIDs[0]
		}
		if err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
			bills, lockErr := s.bills.LockBillsForPayment(txCtx, tenantID, billIDs)
			if lockErr != nil {
				return lockErr
			}
			if checkErr := checkBills(bills, len(billIDs), req.PayeeID, req.Amount); checkErr != nil {
				return checkErr
			}
			if createErr := s.disbursementRepo.Create(txCtx, d); createErr != nil {
				return createErr
			}
			return s.bills.AddBills(txCtx, tenantID, d.ID, bills)
		}); err != nil {
			return nil, err
		}
		s.logger.Info("Vendor disbursement created",
			sharedDomain.Field{Key: "id", Value: d.ID},
			sharedDomain.Field{Key: "bills", Value: len(billIDs)},
		)
		return d, nil
	}

	// Clearance gate (F2b-B/F2b-A): an owner disbursement cannot exceed the
	// owner's derived "cleared funds" balance (rent collected but not yet
	// paid out — see OwnerClearedFundsReader) minus any already-reserved
	// (draft/pending_signature) disbursements for the same owner that
	// haven't posted a ledger leg yet. Gated on the EFFECTIVE decision — the
	// per-org override when set, else the global flag (both default OFF; see
	// effectiveClearanceGateEnabled). With the gate off (or
	// clearedFundsReader unwired), this block is a complete no-op and Create
	// behaves exactly as before this gate existed. Only payee_type=owner is
	// gated — vendor/renter/tax_authority/other disbursements are never
	// affected.
	gateApplies := payeeType == domain.PayeeTypeOwner &&
		((req.EnforceAvailable && s.availableFundsReader != nil) ||
			(s.clearedFundsReader != nil && s.effectiveClearanceGateEnabled(ctx, tenantID)))

	if gateApplies && s.tx != nil {
		// Run the balance check AND the insert on one unit-of-work so the
		// advisory lock (held for the lifetime of this tx) isn't released
		// until the new draft is durably persisted — closing the TOCTOU
		// window between reading availableForNew and inserting the row.
		if err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
			if gateErr := s.checkOwnerClearanceGate(txCtx, req, tenantID, true); gateErr != nil {
				return gateErr
			}
			return s.disbursementRepo.Create(txCtx, d)
		}); err != nil {
			return nil, err
		}
	} else {
		if gateApplies {
			// s.tx isn't wired (e.g. a test/legacy construction path) — still
			// enforce the balance check, just without the concurrency guard
			// a lock-then-insert tx would provide.
			if err := s.checkOwnerClearanceGate(ctx, req, tenantID, false); err != nil {
				return nil, err
			}
		}
		if err := s.disbursementRepo.Create(ctx, d); err != nil {
			return nil, err
		}
	}

	s.logger.Info("Disbursement created",
		sharedDomain.Field{Key: "id", Value: d.ID},
		sharedDomain.Field{Key: "status", Value: string(d.Status)},
	)

	return d, nil
}

// effectiveClearanceGateEnabled resolves the F2b-A effective clearance-gate
// decision for tenantID: the per-org override from tenantGateFlagReader when
// set (non-nil), else the global DisbursementClearanceGateEnabled flag. Both
// default OFF, so an entirely unwired/default configuration behaves exactly
// like before this flag existed. A per-org lookup error is logged and treated
// as "no override" (falls back to the global flag) rather than failing
// Create outright — an operator mistake in a per-org setting should not take
// down ALL owner disbursements for that tenant.
func (s *DisbursementService) effectiveClearanceGateEnabled(ctx context.Context, tenantID sharedDomain.ID) bool {
	if s.tenantGateFlagReader != nil {
		override, err := s.tenantGateFlagReader.DisbursementClearanceGateEnabled(ctx, tenantID)
		if err != nil {
			s.logger.Warn("DisbursementService: per-org clearance-gate lookup failed — falling back to the global flag",
				sharedDomain.Field{Key: "tenant_id", Value: tenantID},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		} else if override != nil {
			return *override
		}
	}
	if s.featureFlags == nil {
		return false
	}
	return s.featureFlags.IsDisbursementClearanceGateEnabled()
}

// checkOwnerClearanceGate enforces the F2b-A owner-disbursement clearance
// gate: reject when req.Amount exceeds the owner's cleared funds MINUS any
// already-reserved (draft/pending_signature) disbursements for the same
// owner that haven't posted a ledger leg yet (ClearedFundsForOwner only
// reflects deposited+ disbursements — the owner_period_payout leg posts once,
// at mark_deposited; see Transition). When withLock is true and
// ownerGateLocker is wired, takes the per-(tenant,owner) advisory lock FIRST
// so this check and the caller's subsequent INSERT serialize against
// concurrent Creates for the same owner (see Create).
func (s *DisbursementService) checkOwnerClearanceGate(
	ctx context.Context,
	req CreateDisbursementRequest,
	tenantID sharedDomain.ID,
	withLock bool,
) error {
	if withLock && s.ownerGateLocker != nil {
		if lockErr := s.ownerGateLocker.LockOwnerGate(ctx, tenantID, req.PayeeID); lockErr != nil {
			return fmt.Errorf("failed to acquire owner disbursement gate lock: %w", lockErr)
		}
	}

	if req.EnforceAvailable && s.availableFundsReader != nil {
		// The owner funds read model: balance less disbursements in progress, the same Available
		// the Payment Center shows. Read after the lock, so a concurrent draft is already counted.
		available, err := s.availableFundsReader.AvailableForOwner(ctx, tenantID, req.PayeeID)
		if err != nil {
			return err
		}
		if available.Currency != "" && available.Currency != req.Amount.Currency {
			return sharedDomain.NewDomainError("disbursement_cleared_funds_currency_mismatch",
				fmt.Sprintf("owner's funds currency %q does not match disbursement amount currency %q",
					available.Currency, req.Amount.Currency))
		}
		if req.Amount.Amount > available.Amount {
			return ErrInsufficientClearedFunds
		}
		return nil
	}

	cf, cfErr := s.clearedFundsReader.ClearedFundsForOwner(ctx, req.PayeeID, tenantID)
	if cfErr != nil {
		return cfErr
	}

	if cf.Available.Currency != "" && cf.Available.Currency != req.Amount.Currency {
		return sharedDomain.NewDomainError("disbursement_cleared_funds_currency_mismatch",
			fmt.Sprintf("owner's cleared-funds currency %q does not match disbursement amount currency %q",
				cf.Available.Currency, req.Amount.Currency))
	}

	// Compare in the request's currency so a zero-data owner (empty
	// Available.Currency, Available.Amount == 0) still compares correctly
	// against any positive requested amount.
	available := sharedDomain.NewMoneyFromMinorUnits(cf.Available.Amount, req.Amount.Currency)

	// Reservation-aware ceiling: subtract already-drafted/pending
	// disbursements for this owner so two concurrent Creates can't both pass
	// the check against the same cleared-funds snapshot and jointly
	// over-commit the owner's balance.
	if s.pendingDisbursementsReader != nil {
		pending, pErr := s.pendingDisbursementsReader.SumPendingOwnerDisbursements(ctx, req.PayeeID, tenantID)
		if pErr != nil {
			return pErr
		}
		pendingInReqCcy := sharedDomain.NewMoneyFromMinorUnits(pending.Amount, req.Amount.Currency)
		reduced, subErr := available.Subtract(pendingInReqCcy)
		if subErr != nil {
			return subErr
		}
		available = reduced
	}

	if req.Amount.GreaterThan(available) {
		return ErrInsufficientClearedFunds
	}
	return nil
}

// ─── GetByID ──────────────────────────────────────────────────────────────────

// GetByID retrieves a Disbursement by ID, scoped to the tenant.
func (s *DisbursementService) GetByID(
	ctx context.Context,
	id, tenantID sharedDomain.ID,
) (*domain.Disbursement, error) {
	return s.disbursementRepo.FindByID(ctx, id, tenantID)
}

// ─── List ─────────────────────────────────────────────────────────────────────

// List returns a paginated slice of Disbursements matching filters, plus the
// total pre-pagination count.
func (s *DisbursementService) List(
	ctx context.Context,
	filters domain.DisbursementFilters,
	tenantID sharedDomain.ID,
) ([]*domain.Disbursement, int64, error) {
	return s.disbursementRepo.List(ctx, filters, tenantID)
}

// ─── Transition ───────────────────────────────────────────────────────────────

// Transition applies the requested state-machine action to the Disbursement
// identified by id. All state changes are committed atomically. When the action
// is ActionMarkDeposited, one financial.transactions row is created and ledger
// entries are projected synchronously within the same database transaction
// (idempotency key: disbursement:{tenantID}:{id}).
func (s *DisbursementService) Transition(
	ctx context.Context,
	id sharedDomain.ID,
	action TransitionAction,
	payload TransitionPayload,
	tenantID, userID sharedDomain.ID,
) (*domain.Disbursement, error) {
	s.logger.Info("Transitioning disbursement",
		sharedDomain.Field{Key: "id", Value: id},
		sharedDomain.Field{Key: "action", Value: string(action)},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
	)

	var result *domain.Disbursement

	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		// Row-locked read enlisted in the unit-of-work (ctx-carried tx) so the
		// status transition + inline ledger projection + aggregate write all
		// commit atomically on one transaction.
		d, findErr := s.disbursementPgx.GetByIDForUpdate(txCtx, id, tenantID)
		if findErr != nil {
			return findErr
		}

		// Dispatch on action.
		var transitionErr error
		switch action {
		case ActionRequestSignature:
			// Bank details added after the draft was made: send to the payee's default account.
			if fillErr := s.fillDefaultDestination(txCtx, d, tenantID); fillErr != nil {
				return fillErr
			}
			transitionErr = d.RequestSignature(userID)

		case ActionMarkDeposited:
			if s.batchAdvances != nil {
				pending, checkErr := s.batchAdvances.HasPendingBatchAdvance(txCtx, tenantID, d.ID)
				if checkErr != nil {
					return checkErr
				}
				if pending {
					return sharedDomain.NewDomainError("disbursement_sent_with_batch",
						"this disbursement goes out with its batch, together with the owner's advance")
				}
			}
			if holdErr := s.checkPayoutHold(ctx, d, tenantID); holdErr != nil {
				return holdErr
			}
			if fillErr := s.fillDefaultDestination(txCtx, d, tenantID); fillErr != nil {
				return fillErr
			}
			// Accept either a document UUID (when a scan is uploaded) OR a
			// free-text reference (bank slip, transfer ref). At least one
			// must be present so the deposit is traceable.
			if payload.DepositDocumentID == nil && payload.DepositReference == "" {
				return sharedDomain.NewDomainError("missing_deposit_reference",
					"deposit_document_id or deposit_reference is required for mark_deposited")
			}
			if s.paymentRepo == nil {
				return sharedDomain.NewDomainError("disbursement_payments_unavailable",
					"disbursement payments cannot be recorded right now")
			}
			// A tax authority payment: sending it pays its instalments from the owners' reserves.
			if handled, taxErr := s.sendTaxAllocations(ctx, txCtx, d, payload, tenantID, userID); taxErr != nil || handled {
				if taxErr != nil {
					return taxErr
				}
				break
			}
			// A vendor payment: sending it pays its bills, each with its own payment posting.
			bills, billsErr := s.openBills(txCtx, tenantID, d.ID)
			if billsErr != nil {
				return billsErr
			}
			if len(bills) > 0 {
				if transitionErr = d.MarkDeposited(time.Now().UTC(), payload.DepositDocumentID, payload.DepositReference, userID); transitionErr != nil {
					return transitionErr
				}
				txID, payErr := s.payBills(txCtx, d, bills, payload.DepositReference, tenantID, userID)
				if payErr != nil {
					return payErr
				}
				d.LedgerTransactionID = txID
				if payErr := s.paymentRepo.Create(txCtx, d.FullPayment(userID)); payErr != nil {
					return payErr
				}
				break
			}
			existing, listErr := s.paymentRepo.ListByDisbursement(txCtx, d.ID, tenantID)
			if listErr != nil {
				return listErr
			}
			if len(existing) > 0 {
				// Some payments already went out: deposit the rest as one more
				// payment, by the disbursement's method.
				remaining := d.Amount.Amount - domain.SumPayments(existing)
				_, payErr := s.recordPaymentInTx(ctx, txCtx, d, domain.PaymentInput{
					Amount:     sharedDomain.Money{Amount: remaining, Currency: d.Amount.Currency},
					Channel:    string(d.Method),
					PaidAt:     time.Now().UTC(),
					Reference:  payload.DepositReference,
					DocumentID: payload.DepositDocumentID,
				}, domain.SumPayments(existing), tenantID, userID)
				if payErr != nil {
					return payErr
				}
				break
			}

			// Paid in one go: the ledger posting is exactly as before (one
			// transaction keyed on the disbursement), plus one payment row.
			transitionErr = d.MarkDeposited(time.Now().UTC(), payload.DepositDocumentID, payload.DepositReference, userID)
			if transitionErr != nil {
				return transitionErr
			}
			idempotencyKey := fmt.Sprintf("disbursement:%s:%s", tenantID.String(), d.ID.String())
			txID, postErr := s.postDisbursementLedger(ctx, txCtx, d, d.Amount, idempotencyKey, nil, tenantID, userID)
			if postErr != nil {
				return postErr
			}
			d.LedgerTransactionID = txID
			if payErr := s.paymentRepo.Create(txCtx, d.FullPayment(userID)); payErr != nil {
				return payErr
			}

		case ActionConfirm:
			if payload.ConfirmationDocumentID == nil && payload.ConfirmationReference == "" {
				return sharedDomain.NewDomainError("missing_confirmation_reference",
					"confirmation_document_id or confirmation_reference is required for confirm")
			}
			transitionErr = d.Confirm(time.Now().UTC(), payload.ConfirmationDocumentID, payload.ConfirmationReference, userID)

		case ActionCancel:
			// Application-layer guard: once funds are deposited the cancellation
			// path is closed — the disbursement must be failed or reversed
			// through a separate audit process. This is stricter than the domain
			// state machine (which only blocks terminal states) to enforce the
			// business rule that a deposited disbursement is irrevocable by the
			// standard cancel flow.
			if d.Status == domain.DisbursementStatusDeposited ||
				d.Status == domain.DisbursementStatusConfirmed {
				return sharedDomain.NewDomainError("invalid_disbursement_transition",
					"cannot cancel a disbursement that has already been deposited; use the fail action instead")
			}
			if hasPayments, pErr := s.hasPayments(txCtx, d.ID, tenantID); pErr != nil {
				return pErr
			} else if hasPayments {
				return sharedDomain.NewDomainError("disbursement_has_payments",
					"cannot cancel a disbursement that has payments recorded")
			}
			transitionErr = d.Cancel(payload.Reason, userID)

		case ActionFail:
			if hasPayments, pErr := s.hasPayments(txCtx, d.ID, tenantID); pErr != nil {
				return pErr
			} else if hasPayments {
				return sharedDomain.NewDomainError("disbursement_has_payments",
					"cannot fail a disbursement that has payments recorded")
			}
			transitionErr = d.Fail(payload.Reason, userID)

		default:
			return sharedDomain.NewDomainError("unknown_transition_action",
				fmt.Sprintf("unknown action %q; valid actions are: request_signature, mark_deposited, confirm, cancel, fail", string(action)))
		}

		if transitionErr != nil {
			return transitionErr
		}

		// A cancelled or failed vendor payment gives its bills back, to be paid another way.
		if (action == ActionCancel || action == ActionFail) && s.bills != nil {
			if relErr := s.bills.Release(txCtx, tenantID, d.ID); relErr != nil {
				return relErr
			}
		}
		if action == ActionCancel || action == ActionFail {
			if relErr := s.releaseTaxAllocations(txCtx, d, tenantID, userID); relErr != nil {
				return relErr
			}
		}

		if updateErr := s.disbursementPgx.Update(txCtx, d); updateErr != nil {
			return fmt.Errorf("failed to persist disbursement state change: %w", updateErr)
		}
		if evErr := s.saveEvents(txCtx, d); evErr != nil {
			return evErr
		}

		result = d
		return nil
	})

	if err != nil {
		return nil, err
	}

	s.logger.Info("Disbursement transitioned",
		sharedDomain.Field{Key: "id", Value: result.ID},
		sharedDomain.Field{Key: "status", Value: string(result.Status)},
	)

	return result, nil
}

// fillDefaultDestination gives a bank transfer or mobile money disbursement with no destination
// the payee's default account of that kind, when there is one for payouts. A payee with no such
// account keeps none; the Payment Center lists it under missing bank details.
func (s *DisbursementService) fillDefaultDestination(ctx context.Context, d *domain.Disbursement, tenantID sharedDomain.ID) error {
	if d.DestinationID != nil || s.destinationRepo == nil {
		return nil
	}
	var kind domain.DestinationKind
	switch d.Method {
	case domain.DisbursementMethodBankTransfer:
		kind = domain.DestinationKindBankTransfer
	case domain.DisbursementMethodMobileMoney:
		kind = domain.DestinationKindMobileMoney
	default:
		return nil
	}
	dest, err := s.destinationRepo.FindPrimaryForHolder(ctx, domain.HolderTypeOf(d.PayeeType), d.PayeeID, kind, tenantID)
	if err != nil || dest == nil || !dest.HasPurpose(domain.AccountPurposePayout) {
		return nil // no default account: the disbursement stays without one
	}
	if dest.Currency != "" && d.Amount.Currency != "" && dest.Currency != d.Amount.Currency {
		return nil
	}
	snapshot, err := json.Marshal(dest.Snapshot())
	if err != nil {
		return fmt.Errorf("failed to marshal destination snapshot: %w", err)
	}
	id := dest.ID
	d.DestinationID = &id
	d.DestinationSnapshot = snapshot
	return nil
}

// ─── UpdateDraft ──────────────────────────────────────────────────────────────

// UpdateDraft applies field edits to a disbursement that is still in draft
// status. Returns a typed error if the disbursement is past draft or if the
// new destination is invalid.
func (s *DisbursementService) UpdateDraft(
	ctx context.Context,
	id sharedDomain.ID,
	edits UpdateDraftFields,
	tenantID, userID sharedDomain.ID,
) (*domain.Disbursement, error) {
	d, err := s.disbursementRepo.FindByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	if !d.CanEditFields() {
		return nil, sharedDomain.NewDomainError("disbursement_not_editable",
			"disbursement fields can only be edited while in draft status (current: "+string(d.Status)+")")
	}

	// Apply edits.
	if edits.Amount != nil && edits.Amount.Amount != d.Amount.Amount {
		if bills, billsErr := s.openBills(ctx, tenantID, d.ID); billsErr != nil {
			return nil, billsErr
		} else if len(bills) > 0 {
			return nil, sharedDomain.NewDomainError("bill_amount_mismatch", "the amount must be the total of the bills")
		}
		if open, taxErr := s.hasOpenTaxAllocations(ctx, d, tenantID); taxErr != nil || open {
			if taxErr != nil {
				return nil, taxErr
			}
			return nil, ErrTaxPaymentAmountMismatch
		}
	}
	if edits.Amount != nil {
		if edits.Amount.Amount <= 0 {
			return nil, sharedDomain.NewDomainError("invalid_amount",
				"disbursement amount must be greater than zero")
		}
		if edits.Amount.Currency == "" {
			return nil, sharedDomain.NewDomainError("invalid_currency",
				"disbursement amount must have a non-empty currency")
		}
		d.Amount = *edits.Amount
	}

	if edits.Notes != nil {
		d.Notes = *edits.Notes
	}

	if edits.DestinationID != nil {
		dest, findErr := s.destinationRepo.FindByID(ctx, *edits.DestinationID, tenantID)
		if findErr != nil {
			return nil, findErr
		}
		if dest.HolderType != domain.HolderTypeOf(d.PayeeType) {
			return nil, sharedDomain.NewDomainError("destination_payee_type_mismatch",
				"destination payee_type does not match the disbursement payee_type")
		}
		if !dest.HasPurpose(domain.AccountPurposePayout) {
			return nil, sharedDomain.NewDomainError("destination_not_for_payout",
				"this account receives payments; it cannot be paid into")
		}
		if dest.HolderID != d.PayeeID {
			return nil, sharedDomain.NewDomainError("destination_payee_id_mismatch",
				"destination payee_id does not match the disbursement payee_id")
		}
		if dest.Currency != "" && d.Amount.Currency != "" && dest.Currency != d.Amount.Currency {
			return nil, sharedDomain.NewDomainError("destination_currency_mismatch",
				fmt.Sprintf("destination currency %q conflicts with disbursement amount currency %q",
					dest.Currency, d.Amount.Currency))
		}
		d.DestinationID = edits.DestinationID

		snapJSON, marshErr := json.Marshal(dest.Snapshot())
		if marshErr != nil {
			return nil, fmt.Errorf("failed to marshal destination snapshot: %w", marshErr)
		}
		d.DestinationSnapshot = snapJSON
	}

	now := time.Now().UTC()
	d.UpdatedAt = now
	d.UpdatedBy = userID

	if updateErr := s.disbursementRepo.Update(ctx, d); updateErr != nil {
		return nil, fmt.Errorf("failed to persist draft edits: %w", updateErr)
	}

	return d, nil
}

// postDisbursementLedger creates one financial.transactions row for amount
// and projects its ledger entries inline, on the caller's unit-of-work. The
// owner leg and the agency-cash leg get their own localised descriptions.
func (s *DisbursementService) postDisbursementLedger(
	ctx, txCtx context.Context,
	d *domain.Disbursement,
	amount sharedDomain.Money,
	idempotencyKey string,
	extraMeta map[string]interface{},
	tenantID, userID sharedDomain.ID,
) (*sharedDomain.ID, error) {
	if s.transactionService == nil {
		return nil, sharedDomain.NewDomainError("ledger_unavailable", "the ledger cannot be posted right now")
	}
	lang := "fr"
	if s.tenantLangResolver != nil {
		if l := s.tenantLangResolver.GetPrimaryLanguage(ctx, tenantID); l != "" {
			lang = l
		}
	}
	payeeName := d.PayeeID.String()
	if d.PayeeSnapshot != nil {
		var snap map[string]interface{}
		if jsonErr := json.Unmarshal(d.PayeeSnapshot, &snap); jsonErr == nil {
			if n, ok := snap["name"].(string); ok && n != "" {
				payeeName = n
			}
		}
	}
	descOwner := i18n.T(lang, "LedgerDisbursementOwner", map[string]interface{}{"Name": payeeName})
	descAgency := i18n.T(lang, "LedgerDisbursementAgency", map[string]interface{}{"Name": payeeName})

	// Per-leg descriptions consumed by ledger_projector.deriveOwnerPayout via
	// metaStringOrFallback; without them both legs show the same line.
	meta := map[string]interface{}{
		"desc_owner_payment":  descOwner,
		"desc_agency_payment": descAgency,
	}
	for k, v := range extraMeta {
		meta[k] = v
	}
	txReq := CreateTransactionRequest{
		TransactionType: "disbursement_deposit",
		Category:        d.LedgerCategoryForPayee(),
		Description:     descOwner,
		Amount:          amount,
		ClientID:        d.PayeeID,
		ClientName:      payeeName,
		AgentID:         userID,
		AgentName:       userID.String(),
		PropertyID:      tenantID, // property_id is required; use tenantID as placeholder
		PropertyTitle:   "disbursement",
		SourceType:      "disbursement",
		SourceID:        &d.ID,
		IdempotencyKey:  idempotencyKey,
		Metadata:        meta,
	}
	createdTx, err := s.transactionService.CreateTransactionCtx(txCtx, txReq, tenantID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to create disbursement transaction: %w", err)
	}
	// ledgerProjector is wired in main.go after RegisterEventHandlers; if it is
	// missing, the transaction row stands and the projector derives the legs.
	if s.ledgerProjector == nil {
		s.logger.Warn("DisbursementService: ledgerProjector not wired — skipping inline projection",
			sharedDomain.Field{Key: "disbursement_id", Value: d.ID},
			sharedDomain.Field{Key: "transaction_id", Value: createdTx.ID})
	} else if projErr := s.ledgerProjector.ProjectInlineCtx(txCtx, createdTx); projErr != nil {
		return nil, fmt.Errorf("failed to project disbursement ledger entries: %w", projErr)
	}
	id := createdTx.ID
	return &id, nil
}
