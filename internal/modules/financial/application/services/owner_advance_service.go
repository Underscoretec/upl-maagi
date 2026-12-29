package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// OwnerAdvancePgxWriter is the narrow pgx write port the self-contained
// (Tier-A) owner-advance write methods use after the Bundle 5b-3 flip:
// Request (CreateOnTx), Approve / Reject (existing pgx read → mutate →
// UpdateOnTx). Implemented by the concrete *repositories.OwnerAdvanceRepository
// (owner_advance_pgx_writer.go). Kept in the services package (not the domain
// repository interface) so pgx stays out of the domain layer and services never
// imports repositories — mirroring TransactionPgxWriter in transaction_service.go
// and OwnerAccountPgxWriter in owner_account_service.go.
type OwnerAdvancePgxWriter interface {
	// Ctx-only writers that enlist in the transaction carried by ctx (the
	// TxManager unit-of-work). Implemented by *repositories.OwnerAdvanceRepository.
	CreateCtx(ctx context.Context, advance *domain.OwnerAdvance) error
	UpdateCtx(ctx context.Context, advance *domain.OwnerAdvance) error
}

// advanceWriteOffLedger is the ctx-only ledger write port WriteOff uses to post
// the forgiveness entry, enlisting in the ambient tx. Implemented by
// *repositories.LedgerRepository (PostEntriesCtx).
type advanceWriteOffLedger interface {
	PostEntriesCtx(ctx context.Context, entries []*domain.LedgerEntry) error
}

// advanceOwnerAccountWriter is the ctx-only owner-account write port WriteOff
// uses to credit the owner balance back, enlisting in the ambient tx.
// Implemented by *repositories.OwnerAccountRepository (UpdateCtx).
type advanceOwnerAccountWriter interface {
	UpdateCtx(ctx context.Context, a *domain.OwnerAccount) error
}

// OwnerAdvanceServiceInterface defines the mockable surface for OwnerAdvanceService.
// Handlers and integration tests depend on this interface.
type OwnerAdvanceServiceInterface interface {
	Request(ctx context.Context, req CreateOwnerAdvanceRequest, tenantID, actorID sharedDomain.ID) (*domain.OwnerAdvance, error)
	Approve(ctx context.Context, id, tenantID, actorID sharedDomain.ID) (*domain.OwnerAdvance, error)
	Reject(ctx context.Context, id sharedDomain.ID, req RejectOwnerAdvanceRequest, tenantID, actorID sharedDomain.ID) (*domain.OwnerAdvance, error)
	ApproveAndDisburse(ctx context.Context, id, tenantID, actorID sharedDomain.ID) (*domain.OwnerAdvance, error)
	WriteOff(ctx context.Context, id sharedDomain.ID, req WriteOffRequest, tenantID, actorID sharedDomain.ID) (*domain.OwnerAdvance, error)
	GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.OwnerAdvance, error)
	List(ctx context.Context, tenantID sharedDomain.ID, filter domain.OwnerAdvanceFilter, page, limit int) ([]*domain.OwnerAdvance, int64, error)
	GetByOwner(ctx context.Context, ownerID, tenantID sharedDomain.ID, page, limit int) ([]*domain.OwnerAdvance, int64, error)
	GetAgingReport(ctx context.Context, tenantID sharedDomain.ID, asOf time.Time) (*domain.AdvanceAgingReport, error)
	GetRecoupmentHistory(ctx context.Context, advanceID, tenantID sharedDomain.ID) ([]*domain.AdvanceRecoupmentEntry, error)
	// RecoverFromCollection recovers open advances from rent credited to an owner.
	RecoverFromCollection(ctx context.Context, ownerID sharedDomain.ID, credited sharedDomain.Money, sourceID sharedDomain.ID, collectedAt time.Time, tenantID, actorID sharedDomain.ID) (sharedDomain.Money, error)
	// GetExposureSummary composes the aging report with the top-owner breakdown.
	// Phase 11 — dashboard read-model.
	GetExposureSummary(ctx context.Context, tenantID sharedDomain.ID, asOf time.Time) (*AdvanceExposureSummary, error)
	CheckFunds(ctx context.Context, ownerID sharedDomain.ID, requested sharedDomain.Money, tenantID sharedDomain.ID) (domain.FundsCheck, error)
}

// AdvanceExposureSummary is the Phase 11 dashboard read-model for advance exposure.
type AdvanceExposureSummary struct {
	TotalOutstanding   sharedDomain.Money                 `json:"total_outstanding"`
	AdvanceCount       int64                              `json:"advance_count"`
	AgingBuckets       domain.AdvanceAgingReport          `json:"aging_buckets"`
	TopOwnersByBalance []domain.OwnerAdvanceExposureEntry `json:"top_owners_by_balance"`
}

// CreateOwnerAdvanceRequest carries all data needed to create a new advance request.
type CreateOwnerAdvanceRequest struct {
	OwnerID           sharedDomain.ID
	PropertyID        *sharedDomain.ID
	PrincipalAmount   sharedDomain.Money
	FeeAmount         *sharedDomain.Money
	RecoupmentMode    domain.RecoupmentMode
	RecoupmentRate    *int
	RecoupmentFixed   *sharedDomain.Money
	Reason            string
	Notes             string
	AttachmentFileIDs []sharedDomain.ID
	// Terms: funding source (default: the agency policy's), recovery start
	// month (nil = next settlement) and a note of what was agreed.
	Terms domain.AdvanceTerms
}

// RejectOwnerAdvanceRequest carries the mandatory rejection reason.
type RejectOwnerAdvanceRequest struct {
	Reason string
}

// WriteOffRequest carries the mandatory write-off reason.
type WriteOffRequest struct {
	Reason string
}

// AdvanceTransactionCreator is a narrow interface over the subset of
// TransactionService that ApproveAndDisburse needs. Using an interface (rather
// than the concrete *TransactionService) lets unit tests substitute a
// lightweight mock without wiring a real database.
type AdvanceTransactionCreator interface {
	// CreateTransactionCtx creates a transaction enlisting in the transaction
	// carried by ctx (the ambient WithinTenantTx unit-of-work). The concrete
	// *TransactionService implements it.
	CreateTransactionCtx(ctx context.Context, req CreateTransactionRequest, tenantID, createdBy sharedDomain.ID) (*domain.Transaction, error)
}

// advanceAgencyAccountPgxWriter is the narrow pgx write port
// approveAndDisburseAltB uses to ensure the tenant's agency account exists
// within the pgx unit-of-work (create-on-first-use, mirroring the legacy
// GetOrCreate). Implemented by the concrete *repositories.AgencyAccountRepository
// (agency_account_pgx_writer.go). Kept unexported and narrow here (the exported
// AgencyAccountPgxWriter in agency_account_service.go is wider) so the advance
// disburse path depends only on GetOrCreateOnTx.
type advanceAgencyAccountPgxWriter interface {
	GetOrCreateCtx(ctx context.Context, tenantID, createdBy sharedDomain.ID, currency string) (*domain.AgencyAccount, error)
}

// OwnerAdvanceService handles the lifecycle of owner advances and their recoupment
// from future rent receipts.
type OwnerAdvanceService struct {
	advanceRepo       domain.OwnerAdvanceRepository
	recoupmentRepo    domain.AdvanceRecoupmentEntryRepository
	ownerAccountRepo  domain.OwnerAccountRepository
	agencyAccountRepo domain.AgencyAccountRepository
	ledgerRepo        domain.LedgerRepository
	eventBus          sharedDomain.EventBus
	logger            sharedDomain.Logger
	outboxStore       outbox.Writer

	// tx is the unit-of-work boundary all write methods run on
	// (TxManager.WithinTenantTx opens a tenant-scoped tx and stashes it in ctx;
	// the ctx-only writers below enlist in it). Wired via WithTxManager.
	tx persistence.TxManager

	// transactionService creates the disbursement Transaction inside the ctx tx
	// (approveAndDisburseAltB). nil-safe; ApproveAndDisburse fails loud if unwired.
	// The Alt-B pgx path is the only path — dispatch does not branch on a flag.
	transactionService AdvanceTransactionCreator

	// Ctx-only write ports the advance methods use, all enlisting in the ambient
	// WithinTenantTx: pgxWriter (advance Create/Update), agencyPgxWriter
	// (GetOrCreate for disburse), and the WriteOff ledger + owner-account writers.
	// Wired via the setters below.
	pgxWriter         OwnerAdvancePgxWriter
	agencyPgxWriter   advanceAgencyAccountPgxWriter
	writeOffLedger    advanceWriteOffLedger
	writeOffOwnerAcct advanceOwnerAccountWriter

	// Register (increment 4). policy resolves the agency's advance policy
	// (DefaultAdvancePolicy until the settings screen exists); reserve reads an
	// owner's funds in reserve for the funds check; ledgerProjector projects
	// the payout's ledger legs inline, in the same unit of work. Whether the
	// actor may approve above the threshold arrives on the context
	// (WithAdvanceApprover), decided by the HTTP layer's permission check.
	policy  func(ctx context.Context, tenantID sharedDomain.ID) domain.AdvancePolicy
	reserve OwnerReserveReader

	// agencyFunds checks agency funds before an agency-funded advance is approved
	// and tells batch advances apart (those are paid when their batch is sent).
	agencyFunds     AdvanceAgencyFundsGuard
	ledgerProjector disbursementLedgerProjector
}

// OwnerReserveReader returns an owner's funds in reserve: what has been
// collected and settled for them and not yet paid out or committed.
type OwnerReserveReader func(ctx context.Context, ownerID, tenantID sharedDomain.ID, currency string) (sharedDomain.Money, error)

// WithAdvancePolicy wires the agency advance-policy resolver.
func (s *OwnerAdvanceService) WithAdvancePolicy(p func(ctx context.Context, tenantID sharedDomain.ID) domain.AdvancePolicy) *OwnerAdvanceService {
	s.policy = p
	return s
}

// WithReserveReader wires the owner reserve reader used by the funds check.
func (s *OwnerAdvanceService) WithReserveReader(r OwnerReserveReader) *OwnerAdvanceService {
	s.reserve = r
	return s
}

type advanceApproverKey struct{}

// WithAdvanceApprover records on ctx whether the caller holds
// financial:advance_approve. Without it, advances above the threshold are refused.
func WithAdvanceApprover(ctx context.Context, canApprove bool) context.Context {
	return context.WithValue(ctx, advanceApproverKey{}, canApprove)
}

func canApproveAdvances(ctx context.Context) bool {
	v, _ := ctx.Value(advanceApproverKey{}).(bool)
	return v
}

// WithLedgerProjector wires inline projection of the advance payout.
func (s *OwnerAdvanceService) WithLedgerProjector(p disbursementLedgerProjector) *OwnerAdvanceService {
	s.ledgerProjector = p
	return s
}

func (s *OwnerAdvanceService) policyFor(ctx context.Context, tenantID sharedDomain.ID) domain.AdvancePolicy {
	if s.policy != nil {
		return s.policy(ctx, tenantID)
	}
	return domain.DefaultAdvancePolicy()
}

// CheckFunds splits a request between the owner's reserve and an advance: an
// advance is only for what the reserve can't cover.
func (s *OwnerAdvanceService) CheckFunds(ctx context.Context, ownerID sharedDomain.ID, requested sharedDomain.Money, tenantID sharedDomain.ID) (domain.FundsCheck, error) {
	if s.reserve == nil {
		return domain.FundsCheck{}, sharedDomain.NewDomainError("funds_check_unavailable", "the owner's funds cannot be checked right now")
	}
	if requested.Amount <= 0 {
		return domain.FundsCheck{}, sharedDomain.NewDomainError("invalid_principal", "requested amount must be greater than zero")
	}
	reserve, err := s.reserve(ctx, ownerID, tenantID, requested.Currency)
	if err != nil {
		return domain.FundsCheck{}, fmt.Errorf("failed to read owner reserve: %w", err)
	}
	return domain.NewFundsCheck(requested, reserve), nil
}

// WithTxManager wires the unit-of-work boundary the write methods run on.
func (s *OwnerAdvanceService) WithTxManager(tx persistence.TxManager) *OwnerAdvanceService {
	s.tx = tx
	return s
}

// WithAgencyAccountPgxWriter wires the ctx-only agency-account write port the
// disburse path uses (GetOrCreateCtx). Returns the receiver for chaining.
func (s *OwnerAdvanceService) WithAgencyAccountPgxWriter(w advanceAgencyAccountPgxWriter) *OwnerAdvanceService {
	s.agencyPgxWriter = w
	return s
}

// WithOwnerAdvancePgxWriter wires the ctx-only advance write port. Returns the receiver.
func (s *OwnerAdvanceService) WithOwnerAdvancePgxWriter(w OwnerAdvancePgxWriter) *OwnerAdvanceService {
	s.pgxWriter = w
	return s
}

// WithWriteOffPgxWriters wires the ctx-only ledger + owner-account write ports
// WriteOff uses to post the forgiveness entry and credit the owner balance.
func (s *OwnerAdvanceService) WithWriteOffPgxWriters(ledger advanceWriteOffLedger, ownerAcct advanceOwnerAccountWriter) *OwnerAdvanceService {
	s.writeOffLedger = ledger
	s.writeOffOwnerAcct = ownerAcct
	return s
}

// NewOwnerAdvanceService creates a new OwnerAdvanceService.
func NewOwnerAdvanceService(
	advanceRepo domain.OwnerAdvanceRepository,
	recoupmentRepo domain.AdvanceRecoupmentEntryRepository,
	ownerAccountRepo domain.OwnerAccountRepository,
	agencyAccountRepo domain.AgencyAccountRepository,
	ledgerRepo domain.LedgerRepository,
	eventBus sharedDomain.EventBus,
	logger sharedDomain.Logger,
	outboxStore outbox.Writer,
) *OwnerAdvanceService {
	return &OwnerAdvanceService{
		advanceRepo:       advanceRepo,
		recoupmentRepo:    recoupmentRepo,
		ownerAccountRepo:  ownerAccountRepo,
		agencyAccountRepo: agencyAccountRepo,
		ledgerRepo:        ledgerRepo,
		eventBus:          eventBus,
		logger:            logger,
		outboxStore:       outboxStore,
	}
}

// WithTransactionService wires the canonical TransactionService used by the Alt-B
// path for ApproveAndDisburse. Call this from the bootstrap layer after both
// services are initialised. It is a no-op when s is nil.
func (s *OwnerAdvanceService) WithTransactionService(svc *TransactionService) *OwnerAdvanceService {
	if s == nil {
		return s
	}
	if svc != nil {
		s.transactionService = svc
	}
	return s
}

// AdvanceAgencyFundsGuard is what advance approval needs from the batches store:
// a lock on the tenant's agency funds, the funds figures, and whether an advance
// belongs to a batch. Implemented by *repositories.DisbursementBatchRepository;
// every call joins the caller's transaction.
type AdvanceAgencyFundsGuard interface {
	LockAgencyFunds(ctx context.Context, tenantID sharedDomain.ID) error
	AgencyAdvanceFunds(ctx context.Context, tenantID sharedDomain.ID) (AgencyAdvanceFundsRaw, error)
	IsBatchAdvance(ctx context.Context, tenantID, advanceID sharedDomain.ID) (bool, error)
}

// WithAgencyFundsGuard wires the agency funds check on approval.
func (s *OwnerAdvanceService) WithAgencyFundsGuard(g AdvanceAgencyFundsGuard) *OwnerAdvanceService {
	if s != nil {
		s.agencyFunds = g
	}
	return s
}

// --- Request ---

// Request creates a new advance in "requested" state.
func (s *OwnerAdvanceService) Request(
	ctx context.Context,
	req CreateOwnerAdvanceRequest,
	tenantID, actorID sharedDomain.ID,
) (*domain.OwnerAdvance, error) {
	s.logger.Info("Creating owner advance request",
		sharedDomain.Field{Key: "owner_id", Value: req.OwnerID},
		sharedDomain.Field{Key: "principal", Value: req.PrincipalAmount},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
	)

	advance, err := domain.NewOwnerAdvance(
		req.OwnerID,
		req.PropertyID,
		req.PrincipalAmount,
		req.FeeAmount,
		req.RecoupmentMode,
		req.RecoupmentRate,
		req.RecoupmentFixed,
		req.Reason,
		req.Notes,
		req.AttachmentFileIDs,
		tenantID,
		actorID,
	)
	if err != nil {
		return nil, err
	}

	policy := s.policyFor(ctx, tenantID)
	terms := req.Terms
	if terms.FundingSource == "" {
		terms.FundingSource = policy.DefaultFundingSource
	}
	if terms.FundingSource == domain.FundingTrust && !policy.TrustFundingAllowed {
		return nil, sharedDomain.NewDomainError("trust_funding_not_allowed",
			"this agency does not pay advances from trust cash")
	}
	if err := advance.SetTerms(terms); err != nil {
		return nil, err
	}

	// Phase B (Bundle 5b-3): the create now runs on pgx
	// (database.RunInTenantTx over s.pilotPool), not GORM. All validation and
	// aggregate construction above is unchanged; only the persistence tail is
	// swapped — CreateOnTx inserts the advance. The eventBus publish stays outside
	// the tx exactly as before (best-effort; this method never used the outbox).
	if err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		return s.pgxWriter.CreateCtx(txCtx, advance)
	}); err != nil {
		return nil, fmt.Errorf("failed to persist owner advance: %w", err)
	}

	s.publishEvents(ctx, advance)
	return advance, nil
}

// --- Approve (without disburse) ---

// Approve transitions the advance from requested → approved without disbursing.
// In most UI flows, use ApproveAndDisburse instead.
func (s *OwnerAdvanceService) Approve(
	ctx context.Context,
	id, tenantID, actorID sharedDomain.ID,
) (*domain.OwnerAdvance, error) {
	advance, err := s.advanceRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	if err := advance.Approve(actorID); err != nil {
		return nil, err
	}
	advance.UpdatedBy = actorID
	advance.UpdatedAt = time.Now().UTC()
	// Phase B (Bundle 5b-3): the existing pgx read stays; the persistence tail
	// now runs on pgx (database.RunInTenantTx over s.pilotPool) via UpdateOnTx —
	// rows == 0 (row absent for tenant) surfaces advance_not_found_or_stale.
	if err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		return s.pgxWriter.UpdateCtx(txCtx, advance)
	}); err != nil {
		return nil, fmt.Errorf("failed to update owner advance after approval: %w", err)
	}
	s.publishEvents(ctx, advance)
	return advance, nil
}

// --- Reject ---

// Reject transitions the advance from requested → rejected.
func (s *OwnerAdvanceService) Reject(
	ctx context.Context,
	id sharedDomain.ID,
	req RejectOwnerAdvanceRequest,
	tenantID, actorID sharedDomain.ID,
) (*domain.OwnerAdvance, error) {
	advance, err := s.advanceRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	if err := advance.Reject(actorID, req.Reason); err != nil {
		return nil, err
	}
	advance.UpdatedBy = actorID
	advance.UpdatedAt = time.Now().UTC()
	// Phase B (Bundle 5b-3): the existing pgx read stays; the persistence tail
	// now runs on pgx (database.RunInTenantTx over s.pilotPool) via UpdateOnTx.
	if err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		return s.pgxWriter.UpdateCtx(txCtx, advance)
	}); err != nil {
		return nil, fmt.Errorf("failed to update owner advance after rejection: %w", err)
	}
	s.publishEvents(ctx, advance)
	return advance, nil
}

// --- ApproveAndDisburse (primary admin action) ---

// ApproveAndDisburse atomically:
//  1. Transitions requested → approved → disbursed
//  2. Creates a Transaction via TransactionService (the only path); the P3
//     LedgerProjector derives the paired entries asynchronously via the outbox.
//  3. Links the resulting Transaction.ID to the advance via
//     DisbursementTransactionID.
func (s *OwnerAdvanceService) ApproveAndDisburse(
	ctx context.Context,
	id, tenantID, actorID sharedDomain.ID,
) (*domain.OwnerAdvance, error) {
	s.logger.Info("ApproveAndDisburse owner advance",
		sharedDomain.Field{Key: "advance_id", Value: id},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		sharedDomain.Field{Key: "actor_id", Value: actorID},
	)

	if s.transactionService == nil {
		return nil, sharedDomain.NewDomainError("ledger_pipeline_unwired",
			"Alt-B ledger pipeline is not wired (transaction service is nil)")
	}
	return s.approveAndDisburseAltB(ctx, id, tenantID, actorID)
}

// approveAndDisburseAltB routes through TransactionService.CreateTransaction.
// The P3 LedgerProjector materialises the paired ledger entries asynchronously.
// DisbursementTransactionID now stores a real Transaction.ID (P4.5 semantic fix).
//
// Phase B (Bundle 5b-5d): the unit-of-work now runs on pgx (database.RunInTenantTx
// over s.pilotPool) instead of GORM — CreateTransactionOnTx + the agency-account
// pgx writer port (GetOrCreateOnTx) + the advance pgx writer (UpdateOnTx) +
// outbox.SaveEventOnTx. This method does NOT project inline and writes NO account
// balances: the disbursement Transaction's ledger legs materialise asynchronously
// via the projector's Handle path (still GORM, out of scope), and the owner
// account read + agency GetOrCreate are validation/ensure-only. The advance load
// (advanceRepo.GetByID) and the owner-account guard (ownerAccountRepo.GetByOwnerID)
// stay as reads.
func (s *OwnerAdvanceService) approveAndDisburseAltB(
	ctx context.Context,
	id, tenantID, actorID sharedDomain.ID,
) (*domain.OwnerAdvance, error) {
	var result *domain.OwnerAdvance

	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		advance, err := s.advanceRepo.GetByID(txCtx, id, tenantID)
		if err != nil {
			return err
		}

		policy := s.policyFor(txCtx, tenantID)
		if policy.NeedsApprover(advance.PrincipalAmount) && !canApproveAdvances(ctx) {
			return sharedDomain.NewDomainError("advance_approval_required",
				"this advance needs approval from someone allowed to approve advances")
		}
		if advance.FundingSource == domain.FundingTrust && !policy.TrustFundingAllowed {
			return sharedDomain.NewDomainError("trust_funding_not_allowed",
				"this agency does not pay advances from trust cash")
		}

		if err := s.checkAgencyFunds(txCtx, tenantID, advance); err != nil {
			return err
		}
		if err := advance.Approve(actorID); err != nil {
			return err
		}

		// An advance prepared in a batch is paid with the owner's disbursement when
		// the batch is sent, as one payment, and an advance for a tax payment's
		// shortfall when that payment is sent: approval only commits the agency funds.
		if s.agencyFunds != nil || advance.PaidWithTaxPayment() {
			inBatch := advance.PaidWithTaxPayment()
			if !inBatch {
				var err error
				if inBatch, err = s.agencyFunds.IsBatchAdvance(txCtx, tenantID, advance.ID); err != nil {
					return err
				}
			}
			if inBatch {
				advance.UpdatedBy = actorID
				advance.UpdatedAt = time.Now().UTC()
				if err := s.pgxWriter.UpdateCtx(txCtx, advance); err != nil {
					return fmt.Errorf("failed to update owner advance after approval: %w", err)
				}
				if err := s.saveEventsTx(txCtx, advance); err != nil {
					return err
				}
				result = advance
				return nil
			}
		}

		if err := s.disburseApprovedTx(txCtx, advance, tenantID, actorID); err != nil {
			return err
		}
		result = advance
		return nil
	})
	if err != nil {
		return nil, err
	}

	s.logger.Info("Owner advance approved and disbursed (event-driven-ledger)",
		sharedDomain.Field{Key: "advance_id", Value: result.ID},
		sharedDomain.Field{Key: "transaction_id", Value: result.DisbursementTransactionID},
	)
	return result, nil
}

// disburseApprovedTx pays an approved advance inside the caller's transaction:
// an agency-funded advance posts nothing (recovery from rent posts), a
// trust-funded one posts the payout transaction and projects it inline.
func (s *OwnerAdvanceService) disburseApprovedTx(txCtx context.Context, advance *domain.OwnerAdvance, tenantID, actorID sharedDomain.ID) error {
	// Validate accounts are not closed — same guards as legacy path (read only).
	ownerAccount, err := s.ownerAccountRepo.GetByOwnerID(txCtx, advance.OwnerID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to load owner account for advance disbursement: %w", err)
	}
	if ownerAccount.IsClosed() {
		return sharedDomain.NewDomainError("owner_account_closed", "Cannot disburse to a closed owner account")
	}

	// Ensure the agency account exists (create-on-first-use). This is a write
	// that must join the pgx tx; the returned account is discarded like the
	// GORM code did — no balance is touched (async legs).
	_, err = s.agencyPgxWriter.GetOrCreateCtx(txCtx, tenantID, actorID, advance.Currency)
	if err != nil {
		return fmt.Errorf("failed to load agency account for advance disbursement: %w", err)
	}

	// Paid from the agency's own money: trust cash does not move, so nothing
	// posts now; recovery from rent is what posts (and repays the agency).
	if advance.FundingSource == domain.FundingAgencyFunds {
		if err := advance.DisburseFromAgencyFunds(time.Now().UTC()); err != nil {
			return err
		}
		advance.UpdatedBy = actorID
		if err := s.pgxWriter.UpdateCtx(txCtx, advance); err != nil {
			return fmt.Errorf("failed to update advance after agency-funded disbursement: %w", err)
		}
		return s.saveEventsTx(txCtx, advance)
	}

	description := fmt.Sprintf("Owner advance disbursement — %s", advance.Reason[:min(len(advance.Reason), 60)])

	req := CreateTransactionRequest{
		TransactionType: "owner_advance",
		Category:        domain.CategoryOwnerAdvanceDisburse,
		Description:     description,
		Amount:          advance.PrincipalAmount,
		ClientID:        advance.OwnerID,
		ClientName:      advance.OwnerID.String(),
		AgentID:         actorID,
		AgentName:       actorID.String(),
		PropertyID:      tenantID, // no dedicated property field on OwnerAdvance
		PropertyTitle:   "owner_advance",
		SourceType:      "owner_advance",
		SourceID:        &advance.ID,
		Notes:           description,
		// Trust-funded: cash moves into the owner_advances bucket; the
		// owner's balance is untouched until rent recovers the advance.
		Metadata: map[string]interface{}{"funding_source": string(advance.FundingSource)},
	}
	if advance.PropertyID != nil {
		req.PropertyID = *advance.PropertyID
	}

	createdTx, err := s.transactionService.CreateTransactionCtx(txCtx, req, tenantID, actorID)
	if err != nil {
		return fmt.Errorf("failed to create transaction for advance disbursement: %w", err)
	}
	// Project inline so the payout reaches the ledger with the advance; the
	// async path drops events while its consumer is down.
	if s.ledgerProjector != nil {
		if err := s.ledgerProjector.ProjectInlineCtx(txCtx, createdTx); err != nil {
			return fmt.Errorf("failed to project advance disbursement: %w", err)
		}
	}

	now := time.Now().UTC()
	// P4.5 semantic fix: DisbursementTransactionID now stores the real Transaction.ID.
	if err := advance.Disburse(createdTx.ID, now); err != nil {
		return err
	}
	advance.UpdatedBy = actorID

	if err := s.pgxWriter.UpdateCtx(txCtx, advance); err != nil {
		return fmt.Errorf("failed to update advance after event-driven-ledger disbursement: %w", err)
	}

	return s.saveEventsTx(txCtx, advance)
}

func (s *OwnerAdvanceService) saveEventsTx(txCtx context.Context, advance *domain.OwnerAdvance) error {
	for _, event := range advance.GetEvents() {
		if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
			return fmt.Errorf("failed to save advance event to outbox: %w", err)
		}
	}
	return nil
}

// checkAgencyFunds refuses to approve an agency-funded advance that would take
// the agency funds available below zero. The lock holds until the approval
// commits, so two approvals cannot both use the same money.
func (s *OwnerAdvanceService) checkAgencyFunds(txCtx context.Context, tenantID sharedDomain.ID, advance *domain.OwnerAdvance) error {
	if s.agencyFunds == nil || advance.FundingSource != domain.FundingAgencyFunds {
		return nil
	}
	if err := s.agencyFunds.LockAgencyFunds(txCtx, tenantID); err != nil {
		return err
	}
	raw, err := s.agencyFunds.AgencyAdvanceFunds(txCtx, tenantID)
	if err != nil {
		return err
	}
	available := raw.Commission - raw.Outstanding - raw.ApprovedUnpaid
	if advance.PrincipalAmount.Amount > available {
		return sharedDomain.NewDomainError("agency_funds_insufficient",
			fmt.Sprintf("the agency has %d available for advances", available))
	}
	return nil
}

// SendApproved pays an advance that was approved without being paid (a batch
// advance), inside the caller's transaction when there is one.
func (s *OwnerAdvanceService) SendApproved(ctx context.Context, id, tenantID, actorID sharedDomain.ID) (*domain.OwnerAdvance, error) {
	var result *domain.OwnerAdvance
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		advance, err := s.advanceRepo.GetByID(txCtx, id, tenantID)
		if err != nil {
			return err
		}
		if advance.PaidWithTaxPayment() {
			return ErrTaxAdvancePaidWithPayment
		}
		if err := s.disburseApprovedTx(txCtx, advance, tenantID, actorID); err != nil {
			return err
		}
		result = advance
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// --- WriteOff ---

// WriteOff clears the outstanding balance and posts a reversing ledger entry.
func (s *OwnerAdvanceService) WriteOff(
	ctx context.Context,
	id sharedDomain.ID,
	req WriteOffRequest,
	tenantID, actorID sharedDomain.ID,
) (*domain.OwnerAdvance, error) {
	var result *domain.OwnerAdvance

	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		advance, err := s.advanceRepo.GetByID(txCtx, id, tenantID)
		if err != nil {
			return err
		}

		// Capture outstanding before zeroing
		outstandingBeforeWriteOff := advance.OutstandingAmount

		if err := advance.WriteOff(req.Reason, actorID); err != nil {
			return err
		}
		advance.UpdatedBy = actorID

		// Post a write-off reversal entry on the owner account if there is anything to clear
		if !outstandingBeforeWriteOff.IsZero() {
			ownerAccount, err := s.ownerAccountRepo.GetByOwnerID(txCtx, advance.OwnerID, tenantID)
			if err != nil {
				return fmt.Errorf("failed to load owner account for write-off: %w", err)
			}

			// Write-off credits the owner account back (forgives the outstanding balance)
			ownerNewBalance, err := ownerAccount.Balance.Add(outstandingBeforeWriteOff)
			if err != nil {
				return fmt.Errorf("failed to calculate owner balance after write-off: %w", err)
			}

			transactionID := sharedDomain.NewID()
			writeOffEntry, err := domain.NewLedgerEntry(
				ownerAccount.GetID(),
				domain.AccountTypeOwner,
				domain.LedgerEntryTypeCredit,
				"owner_advance_write_off",
				fmt.Sprintf("Advance write-off: %s", req.Reason),
				outstandingBeforeWriteOff,
				ownerNewBalance,
				transactionID,
				tenantID,
				actorID,
				time.Now().UTC(),
			)
			if err != nil {
				return fmt.Errorf("failed to create write-off ledger entry: %w", err)
			}
			writeOffEntry.WithSource("owner_advance_write_off", advance.ID)

			if err := s.writeOffLedger.PostEntriesCtx(txCtx, []*domain.LedgerEntry{writeOffEntry}); err != nil {
				return fmt.Errorf("failed to post write-off ledger entry: %w", err)
			}

			ownerAccount.UpdateBalance(ownerNewBalance)
			if err := s.writeOffOwnerAcct.UpdateCtx(txCtx, ownerAccount); err != nil {
				return fmt.Errorf("failed to update owner account balance after write-off: %w", err)
			}
		}

		if err := s.pgxWriter.UpdateCtx(txCtx, advance); err != nil {
			return fmt.Errorf("failed to update advance after write-off: %w", err)
		}

		for _, event := range advance.GetEvents() {
			if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
				return fmt.Errorf("failed to save write-off event to outbox: %w", err)
			}
		}

		result = advance
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// --- Query methods ---

// GetByID retrieves a single advance by primary key within the tenant.
func (s *OwnerAdvanceService) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.OwnerAdvance, error) {
	return s.advanceRepo.GetByID(ctx, id, tenantID)
}

// List returns a filtered, paginated list of advances.
func (s *OwnerAdvanceService) List(
	ctx context.Context,
	tenantID sharedDomain.ID,
	filter domain.OwnerAdvanceFilter,
	page, limit int,
) ([]*domain.OwnerAdvance, int64, error) {
	return s.advanceRepo.List(ctx, tenantID, filter, page, limit)
}

// GetByOwner returns advances for a specific owner with pagination.
func (s *OwnerAdvanceService) GetByOwner(
	ctx context.Context,
	ownerID, tenantID sharedDomain.ID,
	page, limit int,
) ([]*domain.OwnerAdvance, int64, error) {
	filter := domain.OwnerAdvanceFilter{OwnerID: &ownerID}
	return s.advanceRepo.List(ctx, tenantID, filter, page, limit)
}

// GetAgingReport computes the advance aging summary.
func (s *OwnerAdvanceService) GetAgingReport(
	ctx context.Context,
	tenantID sharedDomain.ID,
	asOf time.Time,
) (*domain.AdvanceAgingReport, error) {
	return s.advanceRepo.GetAgingReport(ctx, tenantID, asOf)
}

// GetRecoupmentHistory returns the recoupment timeline for a single advance.
func (s *OwnerAdvanceService) GetRecoupmentHistory(
	ctx context.Context,
	advanceID, tenantID sharedDomain.ID,
) ([]*domain.AdvanceRecoupmentEntry, error) {
	return s.recoupmentRepo.ListByAdvance(ctx, advanceID, tenantID)
}

// GetExposureSummary composes the aging report with top-owner breakdown for the dashboard.
// Phase 11 — read-only, no mutations.
func (s *OwnerAdvanceService) GetExposureSummary(
	ctx context.Context,
	tenantID sharedDomain.ID,
	asOf time.Time,
) (*AdvanceExposureSummary, error) {
	aging, err := s.advanceRepo.GetAgingReport(ctx, tenantID, asOf)
	if err != nil {
		return nil, fmt.Errorf("failed to get advance aging report: %w", err)
	}

	topOwners, err := s.advanceRepo.GetTopOwnersByOutstanding(ctx, tenantID, 10)
	if err != nil {
		return nil, fmt.Errorf("failed to get top owners by outstanding: %w", err)
	}

	// Sum advance count from top-owners list (best-effort approximation for dashboard).
	var advanceCount int64
	for _, o := range topOwners {
		advanceCount += o.Count
	}

	return &AdvanceExposureSummary{
		TotalOutstanding:   aging.TotalOutstanding,
		AdvanceCount:       advanceCount,
		AgingBuckets:       *aging,
		TopOwnersByBalance: topOwners,
	}, nil
}

// --- Internal helpers ---

// publishEvents publishes domain events via the event bus (best-effort, non-blocking).
func (s *OwnerAdvanceService) publishEvents(ctx context.Context, advance *domain.OwnerAdvance) {
	for _, event := range advance.GetEvents() {
		if err := s.eventBus.Publish(ctx, event); err != nil {
			s.logger.Info("Failed to publish advance event",
				sharedDomain.Field{Key: "event_type", Value: event.GetEventType()},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
		}
	}
}

// min returns the smaller of two ints (Go 1.21+ has a built-in, use ternary for compat).
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// CostAdvanceInput describes an owner cost the agency paid on the owner's
// behalf because their funds could not cover it.
type CostAdvanceInput struct {
	OwnerID           sharedDomain.ID
	PropertyID        *sharedDomain.ID
	Amount            sharedDomain.Money
	ExpenseID         sharedDomain.ID
	Description       string
	CostTransactionID sharedDomain.ID
}

// RecordCostAdvance records the advance behind an owner cost funded by the
// agency. It posts nothing: the cost's own posting already moved the money.
func (s *OwnerAdvanceService) RecordCostAdvance(ctx context.Context, in CostAdvanceInput, tenantID, actorID sharedDomain.ID) (*domain.OwnerAdvance, error) {
	a, err := domain.NewCostAdvance(in.OwnerID, in.PropertyID, in.Amount, in.ExpenseID, in.Description,
		in.CostTransactionID, tenantID, actorID)
	if err != nil {
		return nil, err
	}
	if err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		if err := s.pgxWriter.CreateCtx(txCtx, a); err != nil {
			return err
		}
		for _, event := range a.GetEvents() {
			if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
				return fmt.Errorf("failed to save advance event to outbox: %w", err)
			}
		}
		return nil
	}); err != nil {
		return nil, fmt.Errorf("failed to record cost advance: %w", err)
	}
	return a, nil
}

// ─── Recovery from rent ───────────────────────────────────────────────────────

// RecoverFromCollection recovers open advances from rent just credited to an
// owner. credited is the owner's share of this collection (after commission);
// what is actually recoverable is capped by the owner's balance, so the
// period's owner costs come first and whatever is not covered carries over to
// the next collection. Advances are taken oldest first, each from its agreed
// start month and following its plan (all of it, a percentage or a fixed
// amount of the share). Each recovery posts an owner_advance_recoupment
// transaction (owner −r; trust receivable −r, or agency repaid +r for
// agency-funded advances) and a recoupment entry, in one unit of work.
// sourceID identifies the collection (e.g. the payment allocation) and makes
// the call idempotent: an advance already recovered from it is skipped.
func (s *OwnerAdvanceService) RecoverFromCollection(
	ctx context.Context,
	ownerID sharedDomain.ID,
	credited sharedDomain.Money,
	sourceID sharedDomain.ID,
	collectedAt time.Time,
	tenantID, actorID sharedDomain.ID,
) (sharedDomain.Money, error) {
	total := sharedDomain.NewMoneyFromMinorUnits(0, credited.Currency)
	if credited.Amount <= 0 {
		return total, nil
	}
	if s.transactionService == nil {
		return total, sharedDomain.NewDomainError("ledger_pipeline_unwired", "advance recovery needs the transaction service")
	}

	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		advances, err := s.advanceRepo.GetOpenByOwner(txCtx, ownerID, tenantID)
		if err != nil {
			return fmt.Errorf("failed to load open advances: %w", err)
		}
		if len(advances) == 0 {
			return nil
		}
		available := credited.Amount
		if acct, aErr := s.ownerAccountRepo.GetByOwnerID(txCtx, ownerID, tenantID); aErr == nil && acct.Balance.Amount < available {
			available = acct.Balance.Amount
		}
		share := credited

		for _, advance := range advances {
			if available <= 0 || share.Amount <= 0 {
				break
			}
			if advance.Currency != credited.Currency || !advance.RecoveryDueOn(collectedAt) {
				continue
			}
			done, err := s.alreadyRecoveredFrom(txCtx, advance.ID, sourceID, tenantID)
			if err != nil {
				return err
			}
			if done {
				continue
			}
			planned := advance.ComputeRecoupmentForRent(share)
			amount := planned.Amount
			if amount > available {
				amount = available
			}
			if amount <= 0 {
				continue
			}
			applied, err := s.recoverAdvanceInTx(ctx, txCtx, advance, amount, sourceID, collectedAt, tenantID, actorID)
			if err != nil {
				return err
			}
			if applied.Amount <= 0 {
				continue
			}

			available -= applied.Amount
			share = sharedDomain.NewMoneyFromMinorUnits(share.Amount-applied.Amount, share.Currency)
			total = sharedDomain.NewMoneyFromMinorUnits(total.Amount+applied.Amount, total.Currency)
		}
		return nil
	})
	if err != nil {
		return sharedDomain.NewMoneyFromMinorUnits(0, credited.Currency), err
	}
	return total, nil
}

func (s *OwnerAdvanceService) alreadyRecoveredFrom(ctx context.Context, advanceID, sourceID, tenantID sharedDomain.ID) (bool, error) {
	entries, err := s.recoupmentRepo.ListByAdvance(ctx, advanceID, tenantID)
	if err != nil {
		return false, fmt.Errorf("failed to read advance recoveries: %w", err)
	}
	for _, e := range entries {
		if e.PaymentID == sourceID {
			return true, nil
		}
	}
	return false, nil
}

// PaidAdvanceInput describes an advance that was already paid from trust cash
// and is only now being recorded (a reviewed line decided as an advance).
type PaidAdvanceInput struct {
	OwnerID     sharedDomain.ID
	PropertyID  *sharedDomain.ID
	Amount      sharedDomain.Money
	Description string
	PaidOn      time.Time
	SourceRef   string
}

// RecordPaidAdvance records an advance the trust already paid: approved and
// disbursed on its date, posting the trust payout (cash into owner_advances)
// dated as it, and recovered from later rent like any other. The money already
// left trust, so the agency's trust-funding setting does not apply.
func (s *OwnerAdvanceService) RecordPaidAdvance(ctx context.Context, in PaidAdvanceInput, tenantID, actorID sharedDomain.ID) (*domain.OwnerAdvance, error) {
	if s.transactionService == nil {
		return nil, sharedDomain.NewDomainError("ledger_pipeline_unwired", "recording an advance needs the transaction service")
	}
	reason := "Advance recorded from review: " + strings.TrimSpace(in.Description)
	a, err := domain.NewOwnerAdvance(in.OwnerID, in.PropertyID, in.Amount, nil, domain.RecoupmentFull, nil, nil,
		reason, "", nil, tenantID, actorID)
	if err != nil {
		return nil, err
	}
	a.FundingSource = domain.FundingTrust
	if in.SourceRef != "" {
		a.Metadata["source_ref"] = in.SourceRef
	}
	if err := a.Approve(actorID); err != nil {
		return nil, err
	}
	paidOn := in.PaidOn.UTC()
	err = s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		req := CreateTransactionRequest{
			TransactionType: "owner_advance",
			Category:        domain.CategoryOwnerAdvanceDisburse,
			Description:     fmt.Sprintf("Owner advance disbursement — %s", reason[:min(len(reason), 60)]),
			Amount:          a.PrincipalAmount,
			ClientID:        a.OwnerID,
			ClientName:      a.OwnerID.String(),
			AgentID:         actorID,
			AgentName:       actorID.String(),
			PropertyID:      tenantID,
			PropertyTitle:   "owner_advance",
			SourceType:      "owner_advance",
			SourceID:        &a.ID,
			TransactionDate: &paidOn,
			Metadata:        map[string]interface{}{"funding_source": string(domain.FundingTrust)},
		}
		if a.PropertyID != nil {
			req.PropertyID = *a.PropertyID
		}
		createdTx, err := s.transactionService.CreateTransactionCtx(txCtx, req, tenantID, actorID)
		if err != nil {
			return fmt.Errorf("failed to post the advance payout: %w", err)
		}
		if s.ledgerProjector != nil {
			if err := s.ledgerProjector.ProjectInlineCtx(txCtx, createdTx); err != nil {
				return fmt.Errorf("failed to project the advance payout: %w", err)
			}
		}
		if err := a.Disburse(createdTx.ID, paidOn); err != nil {
			return err
		}
		if err := s.pgxWriter.CreateCtx(txCtx, a); err != nil {
			return err
		}
		for _, event := range a.GetEvents() {
			if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
				return fmt.Errorf("failed to save advance event to outbox: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return a, nil
}

// recoverAdvanceInTx applies a recovery of amount (minor units) to one advance
// and posts it on the caller's unit of work: the advance update, an
// owner_advance_recoupment transaction dated at, and the recoupment entry.
// Returns the amount actually applied (capped by what is outstanding).
func (s *OwnerAdvanceService) recoverAdvanceInTx(
	ctx, txCtx context.Context,
	advance *domain.OwnerAdvance,
	amount int64,
	sourceID sharedDomain.ID,
	at time.Time,
	tenantID, actorID sharedDomain.ID,
) (sharedDomain.Money, error) {
	zero := sharedDomain.NewMoneyFromMinorUnits(0, advance.Currency)
	applied, err := advance.ApplyRecoupment(sharedDomain.NewMoneyFromMinorUnits(amount, advance.Currency))
	if err != nil || applied.Amount <= 0 {
		return zero, nil
	}
	advance.UpdatedBy = actorID
	if err := s.pgxWriter.UpdateCtx(txCtx, advance); err != nil {
		return zero, fmt.Errorf("failed to update advance %s after recovery: %w", advance.ID, err)
	}
	when := at.UTC()
	req := CreateTransactionRequest{
		TransactionType: "owner_advance",
		Category:        domain.CategoryOwnerAdvanceRecoup,
		Description:     fmt.Sprintf("Advance recovered — %s", advance.Reason[:min(len(advance.Reason), 60)]),
		Amount:          applied,
		ClientID:        advance.OwnerID,
		ClientName:      advance.OwnerID.String(),
		AgentID:         actorID,
		AgentName:       actorID.String(),
		PropertyID:      tenantID,
		PropertyTitle:   "owner_advance",
		SourceType:      "owner_advance",
		SourceID:        &advance.ID,
		TransactionDate: &when,
		IdempotencyKey:  fmt.Sprintf("advance_recovery:%s:%s:%s", tenantID, advance.ID, sourceID),
		Metadata: map[string]interface{}{
			"funding_source":  string(advance.FundingSource),
			"recovery_source": sourceID.String(),
			"advance_id":      advance.ID.String(),
		},
	}
	if advance.PropertyID != nil {
		req.PropertyID = *advance.PropertyID
	}
	createdTx, err := s.transactionService.CreateTransactionCtx(txCtx, req, tenantID, actorID)
	if err != nil {
		return zero, fmt.Errorf("failed to post advance recovery: %w", err)
	}
	if s.ledgerProjector != nil {
		if err := s.ledgerProjector.ProjectInlineCtx(txCtx, createdTx); err != nil {
			return zero, fmt.Errorf("failed to project advance recovery: %w", err)
		}
	}
	entry := domain.NewAdvanceRecoupmentEntry(advance.ID, sourceID, createdTx.ID, applied,
		advance.OutstandingAmount, when, tenantID, actorID)
	if err := s.recoupmentRepo.Create(txCtx, entry); err != nil {
		return zero, fmt.Errorf("failed to record advance recovery: %w", err)
	}
	for _, event := range advance.GetEvents() {
		if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
			return zero, fmt.Errorf("failed to save advance event to outbox: %w", err)
		}
	}
	return applied, nil
}

// LoanPaybackInput describes a historical loan paid outside any statement and
// the statement line that paid it back.
type LoanPaybackInput struct {
	OwnerID     sharedDomain.ID
	Amount      sharedDomain.Money
	PaidOn      *time.Time // the loan's date when known (often named in the line)
	RecoveredOn time.Time  // the statement that paid it back
	Description string
	SourceRef   string // the legacy line; a re-import of the same line is a no-op
}

// ImportLoanPayback records a historical loan and its payback: the loan as an
// advance paid from trust on its date (or the payback's date when the line
// doesn't say), then recovered in full on the payback's statement. Returns
// created=false when the line was already imported.
func (s *OwnerAdvanceService) ImportLoanPayback(ctx context.Context, in LoanPaybackInput, tenantID, actorID sharedDomain.ID) (*domain.OwnerAdvance, bool, error) {
	if in.SourceRef == "" {
		return nil, false, sharedDomain.NewDomainError("source_ref_required", "a historical loan needs its source line")
	}
	existing, _, err := s.advanceRepo.List(ctx, tenantID, domain.OwnerAdvanceFilter{OwnerID: &in.OwnerID}, 1, 500)
	if err != nil {
		return nil, false, err
	}
	for _, a := range existing {
		if ref, _ := a.Metadata["source_ref"].(string); ref == in.SourceRef {
			return a, false, nil
		}
	}
	paidOn := in.RecoveredOn
	if in.PaidOn != nil {
		paidOn = *in.PaidOn
	}
	desc := in.Description
	if in.PaidOn == nil {
		desc += " (loan date not given; recorded on the payback date)"
	}
	a, err := s.RecordPaidAdvance(ctx, PaidAdvanceInput{
		OwnerID: in.OwnerID, Amount: in.Amount, Description: desc, PaidOn: paidOn, SourceRef: in.SourceRef,
	}, tenantID, actorID)
	if err != nil {
		return nil, false, err
	}
	sourceID := sharedDomain.IDFromName("maagi:legacy-line:" + in.SourceRef)
	err = s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		_, err := s.recoverAdvanceInTx(ctx, txCtx, a, a.OutstandingAmount.Amount, sourceID, in.RecoveredOn, tenantID, actorID)
		return err
	})
	if err != nil {
		return nil, false, fmt.Errorf("the loan was recorded but its payback was not: %w", err)
	}
	return a, true, nil
}
