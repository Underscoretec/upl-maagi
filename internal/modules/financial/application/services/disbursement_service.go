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
	Notes                string
	// PayeeNameHint is a free-text display name provided by the caller for
	// synthetic payees (tax_authority / other) where the resolver cannot
	// look up an entity record. The PayeeResolver uses it as the snapshot
	// name when no real entity is found, preventing the list cell from
	// falling back to the raw UUID.
	PayeeNameHint string
}

// TransitionAction enumerates the allowed action strings for Transition.
type TransitionAction string

const (
	ActionRequestSignature TransitionAction = "request_signature"
	ActionMarkDeposited    TransitionAction = "mark_deposited"
	ActionConfirm          TransitionAction = "confirm"
	ActionValidate         TransitionAction = "validate"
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

		snapshotMap := map[string]interface{}{
			"id":         dest.ID.String(),
			"kind":       string(dest.Kind),
			"label":      dest.Label,
			"currency":   dest.Currency,
			"is_primary": dest.IsPrimary,
		}
		destinationSnapshotJSON, err = json.Marshal(snapshotMap)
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
		s.clearedFundsReader != nil &&
		s.effectiveClearanceGateEnabled(ctx, tenantID)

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

// ─── GetKPIAggregate (Financial Control Center, Build 2) ─────────────────────

// DisbursementKPIAggregate is the service-level aggregate backing the
// Financial Control Center's AmountToPay/Payables blocks (reporting's
// DisbursementKPIReader port). It mirrors the four "awaiting action" buckets
// disbursement_handler.go's GetKPIs computes handler-side (Pending Signature/
// Deposit/Confirmation/Validation), plus a Blocked bucket (status=failed)
// the handler route does not surface today.
//
// Phase 1 note (same caveat as the handler): computed by calling List once
// per status bucket with a page cap, not a single aggregate SQL query. A
// Phase-2 optimisation should push this into one query when the endpoint
// becomes a hot path (see disbursement_handler.go's GetKPIs comment).
type DisbursementKPIAggregate struct {
	PendingSignatureCount    int64
	PendingSignatureTotal    int64
	PendingDepositCount      int64
	PendingDepositTotal      int64
	PendingConfirmationCount int64
	PendingConfirmationTotal int64
	PendingValidationCount   int64
	PendingValidationTotal   int64
	BlockedCount             int64
	BlockedTotal             int64
	Currency                 string

	// Financial Control Center Payables panel sub-counts (mockup page 31).
	// OwnersReadyCount/SuppliersReadyCount are the payee_type=owner/vendor
	// subsets of the SAME four "ready" buckets above (Draft/
	// PendingSignature/Deposited/Confirmed) — tallied from the rows already
	// fetched per bucket below, no extra List calls.
	// BatchesAwaitingApprovalCount is just PendingDepositCount by another
	// name: per this file's statusBuckets comment, each field counts rows
	// AWAITING the named action, so "PendingDepositCount" is the count of
	// rows currently in status=pending_signature — i.e. awaiting the next
	// approval/deposit step, which is what the mockup's "batches awaiting
	// approval" panel means (see disbursement_handler.go's GetKPIs bucket-
	// naming comment for the same awaiting-the-named-action convention).
	OwnersReadyCount             int64
	SuppliersReadyCount          int64
	BatchesAwaitingApprovalCount int64
}

// GetKPIAggregate computes the disbursement-pipeline KPI buckets for
// tenantID, UNBOUNDED by date (dateFrom/dateTo nil) — the pre-Control-Center-
// month-navigation behaviour every existing caller keeps. Delegates to
// GetKPIAggregateForPeriod; kept as its own method so callers outside the
// Financial Control Center (and existing tests) are unaffected by the period
// parameter added below.
func (s *DisbursementService) GetKPIAggregate(ctx context.Context, tenantID sharedDomain.ID) (*DisbursementKPIAggregate, error) {
	return s.GetKPIAggregateForPeriod(ctx, tenantID, nil, nil)
}

// GetKPIAggregateForPeriod is GetKPIAggregate, optionally bounded to
// [dateFrom, dateTo] (both nil = unbounded, identical to GetKPIAggregate).
// Added for the Financial Control Center's month-scoping fix (Fix 1,
// docs/proposals/agency/finance-control-center-and-clearance.md): the
// AmountToPay/Payables blocks need to reflect disbursements relevant to the
// SELECTED month, not an always-unbounded current queue. dateFrom/dateTo map
// onto domain.DisbursementFilters.DateFrom/DateTo — i.e. created_at, the
// disbursement's OWN creation date, which this increment treats as the
// "relevant date" (reference_period_start/end would be the other reading the
// task note allows; created_at is simpler and consistent with how List's
// existing filters already work — no new filter field needed).
func (s *DisbursementService) GetKPIAggregateForPeriod(ctx context.Context, tenantID sharedDomain.ID, dateFrom, dateTo *time.Time) (*DisbursementKPIAggregate, error) {
	agg := &DisbursementKPIAggregate{Currency: "XOF"}

	// The four "ready" statuses — disbursements awaiting any pending-action
	// stage, the same population AmountToPay/Payables.Ready is built from
	// (reporting's control_center_service.go). Used below to decide which
	// bucket's rows count toward Owners/SuppliersReadyCount.
	readyStatus := map[domain.DisbursementStatus]bool{
		domain.DisbursementStatusDraft:            true,
		domain.DisbursementStatusPendingSignature: true,
		domain.DisbursementStatusDeposited:        true,
		domain.DisbursementStatusConfirmed:        true,
	}

	statusBuckets := []struct {
		status domain.DisbursementStatus
		setFn  func(count, total int64)
	}{
		{domain.DisbursementStatusDraft, func(n, t int64) { agg.PendingSignatureCount, agg.PendingSignatureTotal = n, t }},
		{domain.DisbursementStatusPendingSignature, func(n, t int64) { agg.PendingDepositCount, agg.PendingDepositTotal = n, t }},
		{domain.DisbursementStatusDeposited, func(n, t int64) { agg.PendingConfirmationCount, agg.PendingConfirmationTotal = n, t }},
		{domain.DisbursementStatusConfirmed, func(n, t int64) { agg.PendingValidationCount, agg.PendingValidationTotal = n, t }},
		{domain.DisbursementStatusFailed, func(n, t int64) { agg.BlockedCount, agg.BlockedTotal = n, t }},
	}

	var maxTotal int64
	for _, bucket := range statusBuckets {
		st := bucket.status
		filters := domain.DisbursementFilters{Status: &st, Page: 1, PageSize: 100, DateFrom: dateFrom, DateTo: dateTo}
		items, total, err := s.List(ctx, filters, tenantID)
		if err != nil {
			return nil, fmt.Errorf("disbursement KPI aggregate (status=%s): %w", st, err)
		}
		var bucketTotal int64
		for _, d := range items {
			bucketTotal += d.Amount.Amount
			if d.Amount.Amount > maxTotal {
				maxTotal = d.Amount.Amount
				if d.Amount.Currency != "" {
					agg.Currency = d.Amount.Currency
				}
			}
			if readyStatus[st] {
				switch d.PayeeType {
				case domain.PayeeTypeOwner:
					agg.OwnersReadyCount++
				case domain.PayeeTypeVendor:
					agg.SuppliersReadyCount++
				}
			}
		}
		bucket.setFn(total, bucketTotal)
	}
	agg.BatchesAwaitingApprovalCount = agg.PendingDepositCount

	return agg, nil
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
			transitionErr = d.RequestSignature(userID)

		case ActionMarkDeposited:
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

		case ActionValidate:
			transitionErr = d.Validate(userID)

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
				fmt.Sprintf("unknown action %q; valid actions are: request_signature, mark_deposited, confirm, validate, cancel, fail", string(action)))
		}

		if transitionErr != nil {
			return transitionErr
		}

		if updateErr := s.disbursementPgx.Update(txCtx, d); updateErr != nil {
			return fmt.Errorf("failed to persist disbursement state change: %w", updateErr)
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

		snapshotMap := map[string]interface{}{
			"id":         dest.ID.String(),
			"kind":       string(dest.Kind),
			"label":      dest.Label,
			"currency":   dest.Currency,
			"is_primary": dest.IsPrimary,
		}
		snapJSON, marshErr := json.Marshal(snapshotMap)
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

// ─── Payments ─────────────────────────────────────────────────────────────────

// RecordPayment records one payment against a signed disbursement and posts
// its ledger transaction, atomically. A payout can be paid in several
// payments; the disbursement is marked deposited when they add up to its
// amount.
func (s *DisbursementService) RecordPayment(
	ctx context.Context,
	id sharedDomain.ID,
	in domain.PaymentInput,
	tenantID, userID sharedDomain.ID,
) (*domain.Disbursement, *domain.DisbursementPayment, error) {
	if s.paymentRepo == nil {
		return nil, nil, sharedDomain.NewDomainError("disbursement_payments_unavailable",
			"disbursement payments cannot be recorded right now")
	}
	if s.channelValidator == nil {
		return nil, nil, sharedDomain.NewDomainError("channel_validation_unavailable",
			"payment channels cannot be checked right now")
	}
	if !s.channelValidator(ctx, tenantID, in.Channel) {
		return nil, nil, sharedDomain.NewDomainError("invalid_channel",
			"payment channel is not one of the agency's payment methods")
	}

	var (
		result  *domain.Disbursement
		payment *domain.DisbursementPayment
	)
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		d, err := s.disbursementPgx.GetByIDForUpdate(txCtx, id, tenantID)
		if err != nil {
			return err
		}
		existing, err := s.paymentRepo.ListByDisbursement(txCtx, d.ID, tenantID)
		if err != nil {
			return err
		}
		p, err := s.recordPaymentInTx(ctx, txCtx, d, in, domain.SumPayments(existing), tenantID, userID)
		if err != nil {
			return err
		}
		if err := s.disbursementPgx.Update(txCtx, d); err != nil {
			return fmt.Errorf("failed to persist disbursement payment state: %w", err)
		}
		result, payment = d, p
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return result, payment, nil
}

// ListPayments returns a disbursement's payments, oldest first.
func (s *DisbursementService) ListPayments(ctx context.Context, id, tenantID sharedDomain.ID) ([]*domain.DisbursementPayment, error) {
	if s.paymentRepo == nil {
		return nil, sharedDomain.NewDomainError("disbursement_payments_unavailable",
			"disbursement payments cannot be read right now")
	}
	return s.paymentRepo.ListByDisbursement(ctx, id, tenantID)
}

// recordPaymentInTx validates the payment against what is still owed, posts its
// ledger transaction (keyed on the payment, so a retry posts once) and stores
// it. The caller persists the disbursement.
func (s *DisbursementService) recordPaymentInTx(
	ctx, txCtx context.Context,
	d *domain.Disbursement,
	in domain.PaymentInput,
	paidSoFar int64,
	tenantID, userID sharedDomain.ID,
) (*domain.DisbursementPayment, error) {
	p, err := d.NewPayment(in, paidSoFar, userID)
	if err != nil {
		return nil, err
	}
	key := fmt.Sprintf("disbursement:%s:%s:payment:%s", tenantID.String(), d.ID.String(), p.ID.String())
	meta := map[string]interface{}{
		"disbursement_payment_id": p.ID.String(),
		"payment_channel":         p.Channel,
		"recipient_type":          string(p.RecipientType),
	}
	if p.ChannelDetail != "" {
		meta["payment_channel_detail"] = p.ChannelDetail
	}
	if p.RecipientName != "" {
		meta["recipient_name"] = p.RecipientName
	}
	txID, err := s.postDisbursementLedger(ctx, txCtx, d, p.Amount, key, meta, tenantID, userID)
	if err != nil {
		return nil, err
	}
	p.TransactionID = txID
	if d.LedgerTransactionID == nil {
		d.LedgerTransactionID = txID
	}
	if err := s.paymentRepo.Create(txCtx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *DisbursementService) hasPayments(ctx context.Context, id, tenantID sharedDomain.ID) (bool, error) {
	if s.paymentRepo == nil {
		return false, nil
	}
	ps, err := s.paymentRepo.ListByDisbursement(ctx, id, tenantID)
	if err != nil {
		return false, err
	}
	return len(ps) > 0, nil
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
