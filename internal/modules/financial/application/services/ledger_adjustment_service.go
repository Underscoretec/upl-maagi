package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// LedgerAdjustmentService is fully driver-free (pgx cluster): every write path —
// the self-contained (Tier-A) lifecycle methods (Create / Update / AttachDocument
// / Submit / Approve / SecondApprove / Reject), the Alt-B Post path (postAltB),
// and the direct-ledger Reverse path — runs its unit-of-work on a
// persistence.TxManager (WithinTenantTx). It persists through ctx-only writer
// ports satisfied structurally by the concrete repositories, so neither pgx nor
// GORM appears in this file. The account-writer ports below are service-local and
// ctx-only (no pgx.Tx); the exported OnTx *AccountPgxWriter interfaces live in
// ledger_service.go for the callers that still need them.

// adjustmentWriter is the ctx-only write port for the LedgerAdjustment aggregate.
// Satisfied by *repositories.LedgerAdjustmentRepository (CreateCtx / UpdateCtx).
type adjustmentWriter interface {
	CreateCtx(ctx context.Context, adj *domain.LedgerAdjustment) error
	UpdateCtx(ctx context.Context, adj *domain.LedgerAdjustment) error
}

// adjustmentLedgerWriter is the ctx-only ledger-entry batch writer Reverse uses
// to post its mirror entries. Satisfied by *repositories.LedgerRepository
// (PostEntriesCtx).
type adjustmentLedgerWriter interface {
	PostEntriesCtx(ctx context.Context, entries []*domain.LedgerEntry) error
}

// adjRenterAcctWriter / adjOwnerAcctWriter / adjAgencyAcctWriter /
// adjVendorAcctWriter are the service-local, ctx-only account balance ports the
// postAltB (row-locked) and Reverse (non-locking read via the domain repos, write
// here) paths use. Each is satisfied structurally by the concrete account repo.
type adjRenterAcctWriter interface {
	GetByIDForUpdate(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.RenterAccount, error)
	UpdateCtx(ctx context.Context, a *domain.RenterAccount) error
}

type adjOwnerAcctWriter interface {
	GetByIDForUpdate(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.OwnerAccount, error)
	UpdateCtx(ctx context.Context, a *domain.OwnerAccount) error
}

type adjAgencyAcctWriter interface {
	GetByIDForUpdate(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.AgencyAccount, error)
	UpdateCtx(ctx context.Context, a *domain.AgencyAccount) error
}

type adjVendorAcctWriter interface {
	GetByIDForUpdate(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.VendorAccount, error)
	GetByVendorIDForUpdate(ctx context.Context, vendorID, tenantID sharedDomain.ID) (*domain.VendorAccount, error)
	UpdateCtx(ctx context.Context, a *domain.VendorAccount) error
}

// secondApproverThresholdDefault is the default minor-unit threshold above which
// a second-approver sign-off is required before posting. Set to 500 000 XOF
// (XOF has 0 decimal places, so 500 000 minor units = 500 000 XOF).
const secondApproverThresholdDefault int64 = 500_000

// LedgerAdjustmentServiceInterface defines the mockable surface for handlers and tests.
type LedgerAdjustmentServiceInterface interface {
	Create(ctx context.Context, req CreateLedgerAdjustmentRequest, tenantID, actorID sharedDomain.ID) (*domain.LedgerAdjustment, error)
	Update(ctx context.Context, id sharedDomain.ID, req UpdateLedgerAdjustmentRequest, tenantID, actorID sharedDomain.ID) (*domain.LedgerAdjustment, error)
	AttachDocument(ctx context.Context, id, documentID, tenantID, actorID sharedDomain.ID) (*domain.LedgerAdjustment, error)
	Submit(ctx context.Context, id, tenantID, actorID sharedDomain.ID) (*domain.LedgerAdjustment, error)
	Approve(ctx context.Context, id, tenantID, actorID sharedDomain.ID) (*domain.LedgerAdjustment, error)
	SecondApprove(ctx context.Context, id, tenantID, actorID sharedDomain.ID) (*domain.LedgerAdjustment, error)
	Reject(ctx context.Context, id sharedDomain.ID, req RejectLedgerAdjustmentRequest, tenantID, actorID sharedDomain.ID) (*domain.LedgerAdjustment, error)
	Post(ctx context.Context, id, tenantID, actorID sharedDomain.ID) (*domain.LedgerAdjustment, error)
	Reverse(ctx context.Context, id, tenantID, actorID sharedDomain.ID) (*domain.LedgerAdjustment, error)
	GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.LedgerAdjustment, error)
	List(ctx context.Context, tenantID sharedDomain.ID, filter domain.LedgerAdjustmentFilter, page, limit int) ([]*domain.LedgerAdjustment, int64, error)
	GetPendingApprovals(ctx context.Context, tenantID sharedDomain.ID, page, limit int) ([]*domain.LedgerAdjustment, int64, error)
}

// CreateLedgerAdjustmentRequest carries the fields needed to create a new adjustment.
type CreateLedgerAdjustmentRequest struct {
	TargetAccountID         sharedDomain.ID
	TargetAccountType       string
	CounterpartyAccountID   *sharedDomain.ID
	CounterpartyAccountType *string
	Amount                  sharedDomain.Money
	EntryType               string
	Description             string
	Reason                  string
	ReferencedEntryID       *sharedDomain.ID
}

// UpdateLedgerAdjustmentRequest carries fields that may be updated on a draft adjustment.
// Nil pointer fields are treated as "no change".
type UpdateLedgerAdjustmentRequest struct {
	Description *string
	Amount      *sharedDomain.Money
}

// RejectLedgerAdjustmentRequest carries the mandatory rejection reason.
type RejectLedgerAdjustmentRequest struct {
	Reason string
}

// adjustmentTransactionCreator is the ctx-only port over TransactionService used
// by postAltB (P4.17). CreateTransactionCtx resolves the open tx from the ctx, so
// no pgx.Tx leaks into this service. Satisfied structurally by *TransactionService.
type adjustmentTransactionCreator interface {
	CreateTransactionCtx(ctx context.Context, req CreateTransactionRequest, tenantID, createdBy sharedDomain.ID) (*domain.Transaction, error)
}

// adjustmentLedgerProjector is the ctx-only port over LedgerProjector used by
// postAltB for inline projection inside the unit-of-work. ProjectInlineCtx
// resolves the open tx from the ctx. Satisfied structurally by
// *events.LedgerProjector.
type adjustmentLedgerProjector interface {
	ProjectInlineCtx(ctx context.Context, transaction *domain.Transaction) error
}

// LedgerAdjustmentService implements the lifecycle for the LedgerAdjustment aggregate.
// It is the sole UI-facing path to write to financial.ledger_entries beyond the
// automated posting performed by LedgerService.
type LedgerAdjustmentService struct {
	adjustmentRepo    domain.LedgerAdjustmentRepository
	ledgerRepo        domain.LedgerRepository
	renterAccountRepo domain.RenterAccountRepository
	ownerAccountRepo  domain.OwnerAccountRepository
	agencyAccountRepo domain.AgencyAccountRepository
	vendorAccountRepo domain.VendorAccountRepository
	eventBus          sharedDomain.EventBus
	logger            sharedDomain.Logger
	outboxStore outbox.Writer
	// secondApproverThreshold is the minimum amount (minor units) above which
	// a four-eyes second-approval is required before posting.
	secondApproverThreshold int64

	// Wave 5 Alt-B pipeline (P4.17 — Post method). Ctx-only ports. The Alt-B path
	// is the only path — Post fails loud when these are nil.
	transactionService adjustmentTransactionCreator // nil-safe
	ledgerProjector    adjustmentLedgerProjector    // nil-safe

	// Driver-free unit-of-work (pgx cluster). Every write path runs on tx
	// (WithinTenantTx) and persists through the ctx-only writer ports below:
	//   - adjWriter    — the LedgerAdjustment aggregate (CreateCtx / UpdateCtx);
	//   - ledgerWriter — the mirror ledger entries Reverse posts (PostEntriesCtx);
	//   - renterAcct / ownerAcct / agencyAcct / vendorAcct — the account balance
	//     legs postAltB (row-locked GetByIDForUpdate) and Reverse write.
	// A nil manager/writer makes the corresponding path fail closed.
	tx           persistence.TxManager
	adjWriter    adjustmentWriter
	ledgerWriter adjustmentLedgerWriter
	renterAcct   adjRenterAcctWriter
	ownerAcct    adjOwnerAcctWriter
	agencyAcct   adjAgencyAcctWriter
	vendorAcct   adjVendorAcctWriter
}

// WithRenterAccountPgxWriter wires the ctx-only renter-account balance port used
// by postAltB (GetByIDForUpdate + UpdateCtx). Returns the receiver for chaining.
func (s *LedgerAdjustmentService) WithRenterAccountPgxWriter(w adjRenterAcctWriter) *LedgerAdjustmentService {
	s.renterAcct = w
	return s
}

// WithOwnerAccountPgxWriter wires the ctx-only owner-account balance port used by
// postAltB (GetByIDForUpdate + UpdateCtx). Returns the receiver for chaining.
func (s *LedgerAdjustmentService) WithOwnerAccountPgxWriter(w adjOwnerAcctWriter) *LedgerAdjustmentService {
	s.ownerAcct = w
	return s
}

// WithAgencyAccountPgxWriter wires the ctx-only agency-account balance port used
// by postAltB (GetByIDForUpdate + UpdateCtx). Returns the receiver for chaining.
func (s *LedgerAdjustmentService) WithAgencyAccountPgxWriter(w adjAgencyAcctWriter) *LedgerAdjustmentService {
	s.agencyAcct = w
	return s
}

// WithVendorAccountPgxWriter wires the ctx-only vendor-account balance port used
// by postAltB when a target/counterparty is a vendor account (GetByIDForUpdate /
// GetByVendorIDForUpdate + UpdateCtx). Returns the receiver for chaining.
func (s *LedgerAdjustmentService) WithVendorAccountPgxWriter(w adjVendorAcctWriter) *LedgerAdjustmentService {
	s.vendorAcct = w
	return s
}

// WithLedgerAdjustmentPgxWriter wires the ctx-only LedgerAdjustment aggregate
// write port. Returns the receiver for chaining. Required (with WithTxManager).
func (s *LedgerAdjustmentService) WithLedgerAdjustmentPgxWriter(w adjustmentWriter) *LedgerAdjustmentService {
	s.adjWriter = w
	return s
}

// WithLedgerPgxWriter wires the ctx-only ledger-entry batch writer Reverse uses
// (PostEntriesCtx). Returns the receiver for chaining.
func (s *LedgerAdjustmentService) WithLedgerPgxWriter(w adjustmentLedgerWriter) *LedgerAdjustmentService {
	s.ledgerWriter = w
	return s
}

// WithTxManager wires the driver-agnostic unit-of-work every write path runs on.
// Returns the receiver for chaining. A nil manager makes those paths fail closed.
func (s *LedgerAdjustmentService) WithTxManager(tx persistence.TxManager) *LedgerAdjustmentService {
	s.tx = tx
	return s
}

// NewLedgerAdjustmentService creates a new LedgerAdjustmentService.
// secondApproverThreshold <= 0 means always require a second approver (defaults to secondApproverThresholdDefault).
func NewLedgerAdjustmentService(
	adjustmentRepo domain.LedgerAdjustmentRepository,
	ledgerRepo domain.LedgerRepository,
	renterAccountRepo domain.RenterAccountRepository,
	ownerAccountRepo domain.OwnerAccountRepository,
	agencyAccountRepo domain.AgencyAccountRepository,
	vendorAccountRepo domain.VendorAccountRepository,
	eventBus sharedDomain.EventBus,
	logger sharedDomain.Logger,
	outboxStore outbox.Writer,
) *LedgerAdjustmentService {
	return &LedgerAdjustmentService{
		adjustmentRepo:          adjustmentRepo,
		ledgerRepo:              ledgerRepo,
		renterAccountRepo:       renterAccountRepo,
		ownerAccountRepo:        ownerAccountRepo,
		agencyAccountRepo:       agencyAccountRepo,
		vendorAccountRepo:       vendorAccountRepo,
		eventBus:                eventBus,
		logger:                  logger,
		outboxStore:             outboxStore,
		secondApproverThreshold: secondApproverThresholdDefault,
	}
}

// WithAltBPipeline wires the Alt-B TransactionService + LedgerProjector into
// LedgerAdjustmentService.Post (P4.17). It is a no-op when s is nil.
func (s *LedgerAdjustmentService) WithAltBPipeline(
	svc adjustmentTransactionCreator,
	projector adjustmentLedgerProjector,
) {
	if s == nil {
		return
	}
	if svc != nil && projector != nil {
		s.transactionService = svc
		s.ledgerProjector = projector
	}
}

// requiresSecondApproval returns true when the adjustment amount exceeds the configured
// four-eyes threshold.
func (s *LedgerAdjustmentService) requiresSecondApproval(adj *domain.LedgerAdjustment) bool {
	return adj.Amount.Amount >= s.secondApproverThreshold
}

// Create creates a new LedgerAdjustment in draft status.
func (s *LedgerAdjustmentService) Create(
	ctx context.Context,
	req CreateLedgerAdjustmentRequest,
	tenantID, actorID sharedDomain.ID,
) (*domain.LedgerAdjustment, error) {
	s.logger.Info("Creating ledger adjustment",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		sharedDomain.Field{Key: "actor_id", Value: actorID},
		sharedDomain.Field{Key: "amount", Value: req.Amount},
	)

	adj, err := domain.NewLedgerAdjustment(
		tenantID,
		actorID,
		req.TargetAccountID,
		req.TargetAccountType,
		req.Amount,
		domain.LedgerEntryType(req.EntryType),
		req.Description,
		domain.AdjustmentReason(req.Reason),
	)
	if err != nil {
		return nil, err
	}

	// Optional fields settable at creation time.
	if req.CounterpartyAccountID != nil {
		adj.CounterpartyAccountID = req.CounterpartyAccountID
	}
	if req.CounterpartyAccountType != nil {
		adj.CounterpartyAccountType = req.CounterpartyAccountType
	}
	if req.ReferencedEntryID != nil {
		adj.ReferencedEntryID = req.ReferencedEntryID
	}
	// Ensure UpdatedBy is set for the migration column.
	adj.UpdatedBy = actorID

	// Driver-free: the create runs on the TxManager unit-of-work (WithinTenantTx),
	// not GORM/pgx directly. All validation and aggregate construction above is
	// unchanged; only the persistence tail is swapped — CreateCtx inserts the
	// adjustment.
	if err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		return s.adjWriter.CreateCtx(txCtx, adj)
	}); err != nil {
		return nil, fmt.Errorf("failed to persist ledger adjustment: %w", err)
	}

	s.logger.Info("Ledger adjustment created",
		sharedDomain.Field{Key: "adjustment_id", Value: adj.ID},
	)
	return adj, nil
}

// Update modifies a draft adjustment. Only description and amount may be updated.
func (s *LedgerAdjustmentService) Update(
	ctx context.Context,
	id sharedDomain.ID,
	req UpdateLedgerAdjustmentRequest,
	tenantID, actorID sharedDomain.ID,
) (*domain.LedgerAdjustment, error) {
	adj, err := s.adjustmentRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	if adj.Status != domain.AdjustmentStatusDraft {
		return nil, sharedDomain.NewDomainError(
			"invalid_state",
			"only a draft adjustment can be updated",
		)
	}

	if req.Description != nil {
		if len(*req.Description) < 20 {
			return nil, sharedDomain.NewDomainError(
				"invalid_description",
				"description must be at least 20 characters",
			)
		}
		adj.Description = *req.Description
	}
	if req.Amount != nil {
		if req.Amount.Amount <= 0 {
			return nil, sharedDomain.NewDomainError(
				"invalid_amount",
				"amount must be greater than zero",
			)
		}
		adj.Amount = *req.Amount
	}

	adj.UpdatedBy = actorID
	adj.UpdatedAt = time.Now().UTC()

	// Phase B (Bundle 5b-3): the existing pgx read stays; the persistence tail
	// now runs on pgx (database.RunInTenantTx over s.pilotPool) via UpdateOnTx —
	// rows == 0 (row absent for tenant) surfaces ledger_adjustment_not_found_or_stale.
	if err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		return s.adjWriter.UpdateCtx(txCtx, adj)
	}); err != nil {
		return nil, fmt.Errorf("failed to update ledger adjustment: %w", err)
	}
	return adj, nil
}

// AttachDocument appends a supporting document ID to the adjustment.
func (s *LedgerAdjustmentService) AttachDocument(
	ctx context.Context,
	id, documentID, tenantID, actorID sharedDomain.ID,
) (*domain.LedgerAdjustment, error) {
	adj, err := s.adjustmentRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	if adj.Status != domain.AdjustmentStatusDraft {
		return nil, sharedDomain.NewDomainError(
			"invalid_state",
			"documents can only be attached to draft adjustments",
		)
	}

	adj.AttachDocument(documentID)
	adj.UpdatedBy = actorID
	adj.UpdatedAt = time.Now().UTC()

	// Phase B (Bundle 5b-3): the existing pgx read stays; the persistence tail
	// now runs on pgx (database.RunInTenantTx over s.pilotPool) via UpdateOnTx.
	if err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		return s.adjWriter.UpdateCtx(txCtx, adj)
	}); err != nil {
		return nil, fmt.Errorf("failed to update ledger adjustment after attaching document: %w", err)
	}
	return adj, nil
}

// Submit transitions an adjustment from draft to pending_approval.
func (s *LedgerAdjustmentService) Submit(
	ctx context.Context,
	id, tenantID, actorID sharedDomain.ID,
) (*domain.LedgerAdjustment, error) {
	adj, err := s.adjustmentRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	if err := adj.Submit(actorID); err != nil {
		return nil, err
	}

	adj.UpdatedBy = actorID
	adj.UpdatedAt = time.Now().UTC()
	// Phase B (Bundle 5b-3): the existing pgx read stays; the persistence tail
	// now runs on pgx (database.RunInTenantTx over s.pilotPool) via UpdateOnTx.
	if err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		return s.adjWriter.UpdateCtx(txCtx, adj)
	}); err != nil {
		return nil, fmt.Errorf("failed to persist submitted adjustment: %w", err)
	}

	s.logger.Info("Ledger adjustment submitted for approval",
		sharedDomain.Field{Key: "adjustment_id", Value: adj.ID},
	)
	return adj, nil
}

// Approve performs the first-approver sign-off (pending_approval → approved).
func (s *LedgerAdjustmentService) Approve(
	ctx context.Context,
	id, tenantID, actorID sharedDomain.ID,
) (*domain.LedgerAdjustment, error) {
	adj, err := s.adjustmentRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	if err := adj.FirstApprove(actorID); err != nil {
		return nil, err
	}

	adj.UpdatedBy = actorID
	adj.UpdatedAt = time.Now().UTC()
	// Phase B (Bundle 5b-3): the existing pgx read stays; the persistence tail
	// now runs on pgx (database.RunInTenantTx over s.pilotPool) via UpdateOnTx.
	if err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		return s.adjWriter.UpdateCtx(txCtx, adj)
	}); err != nil {
		return nil, fmt.Errorf("failed to persist first approval: %w", err)
	}

	needsSecond := s.requiresSecondApproval(adj)
	s.logger.Info("Ledger adjustment approved (first approval)",
		sharedDomain.Field{Key: "adjustment_id", Value: adj.ID},
		sharedDomain.Field{Key: "requires_second_approval", Value: needsSecond},
	)
	return adj, nil
}

// SecondApprove records the second-approver sign-off for high-value adjustments.
func (s *LedgerAdjustmentService) SecondApprove(
	ctx context.Context,
	id, tenantID, actorID sharedDomain.ID,
) (*domain.LedgerAdjustment, error) {
	adj, err := s.adjustmentRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	if err := adj.SecondApprove(actorID); err != nil {
		return nil, err
	}

	adj.UpdatedBy = actorID
	adj.UpdatedAt = time.Now().UTC()
	// Phase B (Bundle 5b-3): the existing pgx read stays; the persistence tail
	// now runs on pgx (database.RunInTenantTx over s.pilotPool) via UpdateOnTx.
	if err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		return s.adjWriter.UpdateCtx(txCtx, adj)
	}); err != nil {
		return nil, fmt.Errorf("failed to persist second approval: %w", err)
	}

	s.logger.Info("Ledger adjustment second-approved",
		sharedDomain.Field{Key: "adjustment_id", Value: adj.ID},
		sharedDomain.Field{Key: "second_approver_id", Value: actorID},
	)
	return adj, nil
}

// Reject transitions an adjustment to rejected from any non-terminal state.
func (s *LedgerAdjustmentService) Reject(
	ctx context.Context,
	id sharedDomain.ID,
	req RejectLedgerAdjustmentRequest,
	tenantID, actorID sharedDomain.ID,
) (*domain.LedgerAdjustment, error) {
	adj, err := s.adjustmentRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	if err := adj.Reject(actorID, req.Reason); err != nil {
		return nil, err
	}

	adj.UpdatedBy = actorID
	adj.UpdatedAt = time.Now().UTC()
	// Phase B (Bundle 5b-3): the existing pgx read stays; the persistence tail
	// now runs on pgx (database.RunInTenantTx over s.pilotPool) via UpdateOnTx.
	if err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		return s.adjWriter.UpdateCtx(txCtx, adj)
	}); err != nil {
		return nil, fmt.Errorf("failed to persist rejection: %w", err)
	}

	s.logger.Info("Ledger adjustment rejected",
		sharedDomain.Field{Key: "adjustment_id", Value: adj.ID},
	)
	return adj, nil
}

// Post is the critical method: it atomically writes a balanced ledger transaction
// for an approved adjustment, then marks it as posted.
//
// Four-eyes enforcement: if the adjustment amount exceeds the second-approver threshold,
// SecondApproverID must already be set (i.e. SecondApprove was called).
//
// The transaction creates two ledger entries — one on the target account and one on the
// counterparty account — and updates both account balances within the same database
// transaction.
func (s *LedgerAdjustmentService) Post(
	ctx context.Context,
	id, tenantID, actorID sharedDomain.ID,
) (*domain.LedgerAdjustment, error) {
	adj, err := s.adjustmentRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	if adj.Status != domain.AdjustmentStatusApproved {
		return nil, sharedDomain.NewDomainError(
			"invalid_state",
			"only an approved adjustment can be posted",
		)
	}

	// Four-eyes enforcement.
	if s.requiresSecondApproval(adj) && adj.SecondApproverID == nil {
		return nil, sharedDomain.NewDomainError(
			"second_approval_required",
			fmt.Sprintf(
				"adjustments above %d minor units require a second approver before posting",
				s.secondApproverThreshold,
			),
		)
	}

	if adj.CounterpartyAccountID == nil || adj.CounterpartyAccountType == nil {
		return nil, sharedDomain.NewDomainError(
			"missing_counterparty",
			"cannot post an unbalanced adjustment — counterparty account must be set",
		)
	}

	if s.transactionService == nil || s.ledgerProjector == nil {
		return nil, sharedDomain.NewDomainError("ledger_pipeline_unwired",
			"Alt-B ledger pipeline is not wired (transaction service or projector is nil)")
	}
	return s.postAltB(ctx, adj, tenantID, actorID)
}

// Reverse reverses a posted adjustment by creating a mirror transaction and marking
// both the original and the new reversal adjustment as reversed.
func (s *LedgerAdjustmentService) Reverse(
	ctx context.Context,
	id, tenantID, actorID sharedDomain.ID,
) (*domain.LedgerAdjustment, error) {
	original, err := s.adjustmentRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	if original.Status != domain.AdjustmentStatusPosted {
		return nil, sharedDomain.NewDomainError(
			"invalid_state",
			"only a posted adjustment can be reversed",
		)
	}

	// Build the reversal adjustment as a new aggregate.
	reversalDesc := fmt.Sprintf("Reversal of adjustment %s: %s", original.ID.String(), original.Description)
	if len(reversalDesc) < 20 {
		reversalDesc = "Reversal of ledger adjustment: " + original.ID.String()
	}

	reversal, err := domain.NewLedgerAdjustment(
		tenantID,
		actorID,
		original.TargetAccountID,
		original.TargetAccountType,
		original.Amount,
		mirrorEntryType(original.EntryType), // reversed entry type
		reversalDesc,
		original.Reason,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create reversal adjustment: %w", err)
	}
	reversal.CounterpartyAccountID = original.CounterpartyAccountID
	reversal.CounterpartyAccountType = original.CounterpartyAccountType
	reversal.ReversesAdjustmentID = &original.ID
	reversal.SupportingDocumentIDs = original.SupportingDocumentIDs
	reversal.UpdatedBy = actorID

	txnID := sharedDomain.NewID()
	now := time.Now().UTC()

	// Driver-free: the reversal unit-of-work runs on the TxManager (WithinTenantTx)
	// instead of GORM. Balance reads are the same NON-locking domain-repo reads the
	// GORM path used (buildEntryForAccount → the account repos' GetByID), enlisting
	// in this tx via the ctx; writes persist through the ctx-only ports. The exact
	// reversal semantics are preserved: mirror entries (swapped types), balance
	// reversal, reversal-posted + original-reversed transitions, and the original's
	// outbox events.
	err = s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		// Persist the reversal adjustment aggregate.
		if err := s.adjWriter.CreateCtx(txCtx, reversal); err != nil {
			return fmt.Errorf("failed to create reversal adjustment record: %w", err)
		}

		// Build mirror entries (swap entry types).
		targetMirrorType := mirrorEntryType(original.EntryType)
		targetEntry, targetUpdateFn, err := s.buildEntryForAccount(
			txCtx,
			original.TargetAccountID,
			domain.AccountType(original.TargetAccountType),
			targetMirrorType,
			original.Amount,
			reversalDesc,
			txnID,
			tenantID,
			actorID,
			now,
			reversal.ID,
		)
		if err != nil {
			return fmt.Errorf("failed to build reversal target entry: %w", err)
		}
		if original.CounterpartyAccountID != nil && original.CounterpartyAccountType != nil {
			targetEntry.WithCounterparty(*original.CounterpartyAccountID, domain.AccountType(*original.CounterpartyAccountType))
		}
		targetEntry = targetEntry.WithSource("ledger_adjustment_reversal", reversal.ID)

		entries := []*domain.LedgerEntry{targetEntry}
		var counterUpdateFn func(ctx context.Context) error

		if original.CounterpartyAccountID != nil && original.CounterpartyAccountType != nil {
			counterMirrorType := original.EntryType // opposite of target mirror
			counterEntry, cfn, cErr := s.buildEntryForAccount(
				txCtx,
				*original.CounterpartyAccountID,
				domain.AccountType(*original.CounterpartyAccountType),
				counterMirrorType,
				original.Amount,
				reversalDesc,
				txnID,
				tenantID,
				actorID,
				now,
				reversal.ID,
			)
			if cErr != nil {
				return fmt.Errorf("failed to build reversal counterparty entry: %w", cErr)
			}
			counterEntry.WithCounterparty(original.TargetAccountID, domain.AccountType(original.TargetAccountType))
			counterEntry = counterEntry.WithSource("ledger_adjustment_reversal", reversal.ID)
			entries = append(entries, counterEntry)
			counterUpdateFn = cfn
		}

		if err := s.ledgerWriter.PostEntriesCtx(txCtx, entries); err != nil {
			return fmt.Errorf("failed to post reversal entries: %w", err)
		}

		if err := targetUpdateFn(txCtx); err != nil {
			return fmt.Errorf("failed to update target account for reversal: %w", err)
		}
		if counterUpdateFn != nil {
			if err := counterUpdateFn(txCtx); err != nil {
				return fmt.Errorf("failed to update counterparty account for reversal: %w", err)
			}
		}

		// Mark reversal adjustment as posted.
		reversal.Status = domain.AdjustmentStatusPosted
		reversal.PostedAt = &now
		reversal.PostedTransactionID = &txnID
		reversal.UpdatedBy = actorID
		reversal.UpdatedAt = now
		if err := s.adjWriter.UpdateCtx(txCtx, reversal); err != nil {
			return fmt.Errorf("failed to update reversal adjustment to posted: %w", err)
		}

		// Mark original as reversed.
		if err := original.Reverse(actorID); err != nil {
			return fmt.Errorf("failed to mark original adjustment reversed: %w", err)
		}
		original.UpdatedBy = actorID
		original.UpdatedAt = now
		if err := s.adjWriter.UpdateCtx(txCtx, original); err != nil {
			return fmt.Errorf("failed to update original adjustment to reversed: %w", err)
		}

		// Flush events.
		for _, event := range original.GetEvents() {
			if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
				return fmt.Errorf("failed to save reversal event to outbox: %w", err)
			}
		}
		original.ClearEvents()
		return nil
	})
	if err != nil {
		return nil, err
	}

	s.logger.Info("Ledger adjustment reversed",
		sharedDomain.Field{Key: "original_id", Value: original.ID},
		sharedDomain.Field{Key: "reversal_id", Value: reversal.ID},
		sharedDomain.Field{Key: "transaction_id", Value: txnID},
	)
	return reversal, nil
}

// GetByID retrieves a single adjustment by ID within the tenant.
func (s *LedgerAdjustmentService) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.LedgerAdjustment, error) {
	return s.adjustmentRepo.GetByID(ctx, id, tenantID)
}

// List returns a paginated, filtered list of adjustments.
func (s *LedgerAdjustmentService) List(
	ctx context.Context,
	tenantID sharedDomain.ID,
	filter domain.LedgerAdjustmentFilter,
	page, limit int,
) ([]*domain.LedgerAdjustment, int64, error) {
	return s.adjustmentRepo.List(ctx, tenantID, filter, page, limit)
}

// GetPendingApprovals returns adjustments awaiting first approval.
func (s *LedgerAdjustmentService) GetPendingApprovals(
	ctx context.Context,
	tenantID sharedDomain.ID,
	page, limit int,
) ([]*domain.LedgerAdjustment, int64, error) {
	return s.adjustmentRepo.GetPendingApprovals(ctx, tenantID, page, limit)
}

// ---------------------------------------------------------------------------
// Internal helpers
// ---------------------------------------------------------------------------

// accountBalanceUpdater is a function that persists the updated account balance
// and is returned by buildEntryForAccount alongside the entry itself.
type accountBalanceUpdater func(ctx context.Context) error

// buildEntryForAccount resolves the account balance for a given account type,
// computes the new balance after applying the entry, constructs the LedgerEntry,
// and returns a closure that, when called, persists the new balance.
//
// This function does NOT post the entry — callers batch entries and post atomically.
func (s *LedgerAdjustmentService) buildEntryForAccount(
	ctx context.Context,
	accountID sharedDomain.ID,
	accountType domain.AccountType,
	entryType domain.LedgerEntryType,
	amount sharedDomain.Money,
	description string,
	transactionID sharedDomain.ID,
	tenantID, postedBy sharedDomain.ID,
	occurredAt time.Time,
	sourceID sharedDomain.ID,
) (*domain.LedgerEntry, accountBalanceUpdater, error) {
	switch accountType {
	case domain.AccountTypeRenter:
		return s.buildRenterEntry(ctx, accountID, entryType, amount, description, transactionID, tenantID, postedBy, occurredAt, sourceID)
	case domain.AccountTypeOwner:
		return s.buildOwnerEntry(ctx, accountID, entryType, amount, description, transactionID, tenantID, postedBy, occurredAt, sourceID)
	case domain.AccountTypeAgency:
		return s.buildAgencyEntry(ctx, accountID, entryType, amount, description, transactionID, tenantID, postedBy, occurredAt, sourceID)
	case domain.AccountTypeVendor:
		return s.buildVendorEntry(ctx, accountID, entryType, amount, description, transactionID, tenantID, postedBy, occurredAt, sourceID)
	default:
		return nil, nil, sharedDomain.NewDomainError(
			"unsupported_account_type",
			fmt.Sprintf("unsupported account type: %s", accountType),
		)
	}
}

func (s *LedgerAdjustmentService) buildRenterEntry(
	ctx context.Context,
	accountID sharedDomain.ID,
	entryType domain.LedgerEntryType,
	amount sharedDomain.Money,
	description string,
	transactionID, tenantID, postedBy sharedDomain.ID,
	occurredAt time.Time,
	sourceID sharedDomain.ID,
) (*domain.LedgerEntry, accountBalanceUpdater, error) {
	acc, err := s.renterAccountRepo.GetByID(ctx, accountID, tenantID)
	if err != nil {
		return nil, nil, fmt.Errorf("renter account not found: %w", err)
	}

	signedAmount, newBalance, err := computeSignedAmountAndBalance(acc.Balance, entryType, amount)
	if err != nil {
		return nil, nil, err
	}

	entry, err := domain.NewLedgerEntry(
		acc.GetID(), domain.AccountTypeRenter, entryType, "adjustment", description,
		signedAmount, newBalance, transactionID, tenantID, postedBy, occurredAt,
	)
	if err != nil {
		return nil, nil, err
	}
	entry = entry.WithSource("ledger_adjustment", sourceID)

	updater := func(txCtx context.Context) error {
		acc.UpdateBalance(newBalance)
		return s.renterAcct.UpdateCtx(txCtx, acc)
	}
	return entry, updater, nil
}

func (s *LedgerAdjustmentService) buildOwnerEntry(
	ctx context.Context,
	accountID sharedDomain.ID,
	entryType domain.LedgerEntryType,
	amount sharedDomain.Money,
	description string,
	transactionID, tenantID, postedBy sharedDomain.ID,
	occurredAt time.Time,
	sourceID sharedDomain.ID,
) (*domain.LedgerEntry, accountBalanceUpdater, error) {
	acc, err := s.ownerAccountRepo.GetByID(ctx, accountID, tenantID)
	if err != nil {
		return nil, nil, fmt.Errorf("owner account not found: %w", err)
	}

	signedAmount, newBalance, err := computeSignedAmountAndBalance(acc.Balance, entryType, amount)
	if err != nil {
		return nil, nil, err
	}

	entry, err := domain.NewLedgerEntry(
		acc.GetID(), domain.AccountTypeOwner, entryType, "adjustment", description,
		signedAmount, newBalance, transactionID, tenantID, postedBy, occurredAt,
	)
	if err != nil {
		return nil, nil, err
	}
	entry = entry.WithSource("ledger_adjustment", sourceID)

	updater := func(txCtx context.Context) error {
		acc.UpdateBalance(newBalance)
		return s.ownerAcct.UpdateCtx(txCtx, acc)
	}
	return entry, updater, nil
}

func (s *LedgerAdjustmentService) buildAgencyEntry(
	ctx context.Context,
	accountID sharedDomain.ID,
	entryType domain.LedgerEntryType,
	amount sharedDomain.Money,
	description string,
	transactionID, tenantID, postedBy sharedDomain.ID,
	occurredAt time.Time,
	sourceID sharedDomain.ID,
) (*domain.LedgerEntry, accountBalanceUpdater, error) {
	acc, err := s.agencyAccountRepo.GetByID(ctx, accountID, tenantID)
	if err != nil {
		return nil, nil, fmt.Errorf("agency account not found: %w", err)
	}

	signedAmount, newBalance, err := computeSignedAmountAndBalance(acc.Balance, entryType, amount)
	if err != nil {
		return nil, nil, err
	}

	entry, err := domain.NewLedgerEntry(
		acc.GetID(), domain.AccountTypeAgency, entryType, "adjustment", description,
		signedAmount, newBalance, transactionID, tenantID, postedBy, occurredAt,
	)
	if err != nil {
		return nil, nil, err
	}
	entry = entry.WithSource("ledger_adjustment", sourceID)

	updater := func(txCtx context.Context) error {
		acc.UpdateBalance(newBalance)
		return s.agencyAcct.UpdateCtx(txCtx, acc)
	}
	return entry, updater, nil
}

func (s *LedgerAdjustmentService) buildVendorEntry(
	ctx context.Context,
	accountID sharedDomain.ID,
	entryType domain.LedgerEntryType,
	amount sharedDomain.Money,
	description string,
	transactionID, tenantID, postedBy sharedDomain.ID,
	occurredAt time.Time,
	sourceID sharedDomain.ID,
) (*domain.LedgerEntry, accountBalanceUpdater, error) {
	// Try lookup by account ID first; fall back to vendor ID lookup.
	acc, err := s.vendorAccountRepo.GetByID(ctx, accountID, tenantID)
	if err != nil {
		acc2, err2 := s.vendorAccountRepo.GetByVendorID(ctx, accountID, tenantID)
		if err2 != nil {
			return nil, nil, fmt.Errorf("vendor account not found (by account_id or vendor_id): %w", err)
		}
		acc = acc2
	}

	signedAmount, newBalance, err := computeSignedAmountAndBalance(acc.Balance, entryType, amount)
	if err != nil {
		return nil, nil, err
	}

	entry, err := domain.NewLedgerEntry(
		acc.GetID(), domain.AccountTypeVendor, entryType, "adjustment", description,
		signedAmount, newBalance, transactionID, tenantID, postedBy, occurredAt,
	)
	if err != nil {
		return nil, nil, err
	}
	entry = entry.WithSource("ledger_adjustment", sourceID)

	updater := func(txCtx context.Context) error {
		acc.Balance = newBalance
		return s.vendorAcct.UpdateCtx(txCtx, acc)
	}
	return entry, updater, nil
}

// computeSignedAmountAndBalance calculates the entry amount (signed by convention)
// and the resulting account balance after applying it.
//
// Convention (matching LedgerService):
//   - credit entries increase the balance  → amount stored as positive
//   - debit entries decrease the balance   → amount stored as negative
//   - charge entries increase what is owed → positive
//   - payment entries reduce what is owed  → negative
//   - refund entries reduce balance         → negative
//   - write_off entries clear balance       → negative
func computeSignedAmountAndBalance(
	currentBalance sharedDomain.Money,
	entryType domain.LedgerEntryType,
	amount sharedDomain.Money,
) (signedAmount sharedDomain.Money, newBalance sharedDomain.Money, err error) {
	switch entryType {
	case domain.LedgerEntryTypeCredit, domain.LedgerEntryTypeCharge:
		// Positive — adds to balance.
		signedAmount = amount
		newBalance, err = currentBalance.Add(amount)
	case domain.LedgerEntryTypeDebit, domain.LedgerEntryTypePayment,
		domain.LedgerEntryTypeRefund, domain.LedgerEntryTypeWriteOff:
		// Negative — subtracts from balance.
		signedAmount = amount.Negate()
		newBalance, err = currentBalance.Subtract(amount)
	default:
		err = sharedDomain.NewDomainError(
			"unsupported_entry_type",
			fmt.Sprintf("unsupported ledger entry type for adjustment: %s", entryType),
		)
	}
	return
}

// mirrorEntryType returns the opposite entry type for balanced double-entry.
func mirrorEntryType(t domain.LedgerEntryType) domain.LedgerEntryType {
	switch t {
	case domain.LedgerEntryTypeCredit:
		return domain.LedgerEntryTypeDebit
	case domain.LedgerEntryTypeDebit:
		return domain.LedgerEntryTypeCredit
	case domain.LedgerEntryTypeCharge:
		return domain.LedgerEntryTypePayment
	case domain.LedgerEntryTypePayment:
		return domain.LedgerEntryTypeCharge
	case domain.LedgerEntryTypeRefund:
		return domain.LedgerEntryTypeCharge
	case domain.LedgerEntryTypeWriteOff:
		return domain.LedgerEntryTypeCharge
	default:
		return domain.LedgerEntryTypeCredit
	}
}
