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
	// RecoupFromPayment is called by PaymentService.RecordRentPayment to drain open advances.
	// It returns the total amount recouped across all open advances for this owner.
	// The caller must subtract this from the owner-credit leg before posting the ledger entry.
	RecoupFromPayment(ctx context.Context, ownerID, paymentID sharedDomain.ID, netRentAmount sharedDomain.Money, tenantID sharedDomain.ID) (sharedDomain.Money, error)
	// GetExposureSummary composes the aging report with the top-owner breakdown.
	// Phase 11 — dashboard read-model.
	GetExposureSummary(ctx context.Context, tenantID sharedDomain.ID, asOf time.Time) (*AdvanceExposureSummary, error)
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
	outboxStore outbox.Writer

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

		if err := advance.Approve(actorID); err != nil {
			return err
		}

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
		}
		if advance.PropertyID != nil {
			req.PropertyID = *advance.PropertyID
		}

		createdTx, err := s.transactionService.CreateTransactionCtx(txCtx, req, tenantID, actorID)
		if err != nil {
			return fmt.Errorf("failed to create transaction for advance disbursement: %w", err)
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

		for _, event := range advance.GetEvents() {
			if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
				return fmt.Errorf("failed to save advance event to outbox: %w", err)
			}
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

// --- RecoupFromPayment ---

// RecoupFromPayment drains open advances for the given owner against a net rent receipt.
// IMPORTANT: This method is designed to be called INSIDE an existing transaction managed
// by PaymentService.RecordRentPayment. It does NOT start its own transaction.
//
// Returns the total amount recouped across all open advances so the caller can
// subtract it from the owner-credit ledger leg.
func (s *OwnerAdvanceService) RecoupFromPayment(
	ctx context.Context,
	ownerID, paymentID sharedDomain.ID,
	netRentAmount sharedDomain.Money,
	tenantID sharedDomain.ID,
) (sharedDomain.Money, error) {
	zero := sharedDomain.NewMoneyFromMinorUnits(0, netRentAmount.Currency)

	// Load all open advances for this owner (FIFO — oldest first)
	advances, err := s.advanceRepo.GetOpenByOwner(ctx, ownerID, tenantID)
	if err != nil {
		return zero, fmt.Errorf("failed to load open advances for owner %s: %w", ownerID, err)
	}
	if len(advances) == 0 {
		return zero, nil
	}

	totalRecouped := zero
	remainingRent := netRentAmount

	for _, advance := range advances {
		if remainingRent.IsZero() || remainingRent.IsNegative() {
			break
		}

		// Currency guard
		if advance.Currency != netRentAmount.Currency {
			s.logger.Info("Skipping advance due to currency mismatch",
				sharedDomain.Field{Key: "advance_id", Value: advance.ID},
				sharedDomain.Field{Key: "advance_currency", Value: advance.Currency},
				sharedDomain.Field{Key: "rent_currency", Value: netRentAmount.Currency},
			)
			continue
		}

		// Compute how much to recoup from this advance given the remaining rent
		recoupAmount := advance.ComputeRecoupmentForRent(remainingRent)
		if recoupAmount.IsZero() {
			continue
		}

		// Apply recoupment to the advance aggregate (updates status + outstanding)
		applied, err := advance.ApplyRecoupment(recoupAmount)
		if err != nil {
			// already_fully_recouped or currency mismatch — skip
			s.logger.Info("Skipping advance recoupment",
				sharedDomain.Field{Key: "advance_id", Value: advance.ID},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
			continue
		}
		if applied.IsZero() {
			continue
		}

		// Persist the updated advance
		advance.UpdatedBy = ownerID
		if err := s.advanceRepo.Update(ctx, advance); err != nil {
			return zero, fmt.Errorf("failed to update advance %s after recoupment: %w", advance.ID, err)
		}

		// Record recoupment entry (linked to a placeholder transaction ID —
		// the caller's PaymentService will use the actual payment transaction ID)
		placeholderTxID := sharedDomain.NewID()
		entry := domain.NewAdvanceRecoupmentEntry(
			advance.ID,
			paymentID,
			placeholderTxID,
			applied,
			advance.OutstandingAmount,
			time.Now().UTC(),
			tenantID,
			ownerID,
		)
		if err := s.recoupmentRepo.Create(ctx, entry); err != nil {
			return zero, fmt.Errorf("failed to create recoupment entry for advance %s: %w", advance.ID, err)
		}

		// Accumulate and reduce remaining rent
		totalRecouped, _ = totalRecouped.Add(applied)
		remainingRent, _ = remainingRent.Subtract(applied)
	}

	s.logger.Info("Recoupment from rent payment complete",
		sharedDomain.Field{Key: "owner_id", Value: ownerID},
		sharedDomain.Field{Key: "payment_id", Value: paymentID},
		sharedDomain.Field{Key: "total_recouped", Value: totalRecouped},
	)
	return totalRecouped, nil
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
