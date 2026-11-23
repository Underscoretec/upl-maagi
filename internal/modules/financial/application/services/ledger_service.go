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

// LedgerService handles double-entry and triple-entry ledger operations.
// It coordinates posting entries to the ledger and updating account balances.
type LedgerService struct {
	ledgerRepo        domain.LedgerRepository
	renterAccountRepo domain.RenterAccountRepository
	ownerAccountRepo  domain.OwnerAccountRepository
	agencyAccountRepo domain.AgencyAccountRepository
	vendorAccountRepo domain.VendorAccountRepository
	eventBus          sharedDomain.EventBus
	logger            sharedDomain.Logger
	outboxStore outbox.Writer

	// tx is the unit-of-work boundary every write method runs on:
	// WithinTenantTx opens a tenant-scoped pgx tx, stashes it in ctx, and the
	// ctx-only ports below enlist in it. Wired via WithTxManager.
	tx persistence.TxManager

	// Optional: resolves the tenant's primary language for i18n ledger descriptions.
	// Injected via SetTenantLanguageResolver; defaults to "fr" when nil.
	tenantLangResolver TenantLanguageResolver

	// Alt-B pipeline (P4.5–P4.9 Wave 4). Every write is routed through
	// TransactionService.CreateTransactionCtx + LedgerProjector.ProjectInlineCtx
	// inside the same ctx tx so ledger entries are visible before the response
	// returns. This is the only path — the writers fail loud when unwired.
	transactionService PayoutTransactionCreator // nil-safe (reuse narrow interface from P4.4)
	ledgerProjector    ledgerInlineProjector    // nil-safe

	// Ctx-only write ports the Alt-B writers use, all enlisting in the ambient
	// WithinTenantTx unit-of-work: the transaction is created with
	// CreateTransactionCtx, the ledger legs projected with ProjectInlineCtx, the
	// affected account rows row-locked + updated via the account ports
	// (GetByIDForUpdate + UpdateCtx), and the outbox event written via
	// outboxStore.SaveEventCtx — no driver in this layer. Wired via
	// WithRenterAccountPgxWriter / WithOwnerAccountPgxWriter / WithLedgerPgxWriter /
	// WithAgencyAccountPgxWriter / WithVendorAccountPgxWriter; a nil port makes the
	// corresponding writer fail closed.
	renterAcctPgx RenterAccountPgxWriter
	ownerAcctPgx  OwnerAccountPgxWriter
	ledgerPgx     LedgerPgxWriter
	agencyAcctPgx AgencyAccountPgxWriter
	vendorAcctPgx VendorAccountPgxWriter
}

// LedgerPgxWriter is the narrow pgx write/read port postExpenseVoidLegacy uses to
// run its reversal unit-of-work on the caller's pgx tx: read the original legs of
// a transaction (GetEntriesByTransactionIDOnTx) and batch-insert the mirror legs
// (PostEntriesOnTx). Implemented by the concrete *repositories.LedgerRepository
// (ledger_pgx_writer.go + ledger_sqlc_reader.go). Kept in the services package so
// pgx stays out of the domain layer — mirroring the other *PgxWriter ports.
type LedgerPgxWriter interface {
	GetEntriesByTransactionID(ctx context.Context, transactionID, tenantID sharedDomain.ID) ([]*domain.LedgerEntry, error)
	PostEntriesCtx(ctx context.Context, entries []*domain.LedgerEntry) error

	// RecomputeOwnerBalanceFromLedger returns the ledger-derived projection of
	// an owner account's balance (the unconditional sum of every posted leg
	// for that account), enlisting in the ambient ctx tx so it sees writes the
	// caller has already made but not yet committed. Used by
	// applyRentCollectionSplit (ledger_service_rent.go) to make
	// financial.owner_accounts.balance a faithful, read-isolation-independent
	// projection of financial.ledger_entries.
	RecomputeOwnerBalanceFromLedger(ctx context.Context, ownerAccountID, tenantID sharedDomain.ID) (sharedDomain.Money, error)
}

// WithTxManager wires the unit-of-work boundary every write method runs on
// (WithinTenantTx opens a tenant-scoped tx and stashes it in ctx; the ctx-only
// ports enlist in it). Returns the receiver for chaining. A nil manager makes
// the write methods fail closed.
func (s *LedgerService) WithTxManager(tx persistence.TxManager) *LedgerService {
	if s == nil {
		return s
	}
	s.tx = tx
	return s
}

// WithRenterAccountPgxWriter wires the renter-account pgx write port used by the
// flipped renter Alt-B writers (GetByIDForUpdateOnTx + UpdateOnTx). Returns the
// receiver for chaining.
func (s *LedgerService) WithRenterAccountPgxWriter(w RenterAccountPgxWriter) *LedgerService {
	if s == nil {
		return s
	}
	s.renterAcctPgx = w
	return s
}

// WithOwnerAccountPgxWriter wires the owner-account pgx write port used by the
// flipped owner Alt-B writers (GetByIDForUpdateOnTx + UpdateOnTx). Returns the
// receiver for chaining.
func (s *LedgerService) WithOwnerAccountPgxWriter(w OwnerAccountPgxWriter) *LedgerService {
	if s == nil {
		return s
	}
	s.ownerAcctPgx = w
	return s
}

// WithLedgerPgxWriter wires the ledger pgx read/write port used by the flipped
// expense-void writer (GetEntriesByTransactionIDOnTx + PostEntriesOnTx). Returns
// the receiver for chaining.
func (s *LedgerService) WithLedgerPgxWriter(w LedgerPgxWriter) *LedgerService {
	if s == nil {
		return s
	}
	s.ledgerPgx = w
	return s
}

// AgencyAccountPgxWriter is the narrow pgx (OnTx) write port over
// *repositories.AgencyAccountRepository shared by the GORM/pgx callers that post
// the agency balance leg inside a caller-supplied pgx tx — LedgerService
// (expense-void) and LedgerAdjustmentService. Kept here (not in
// agency_account_service.go, which is driver-free) so the exported symbol stays
// available to those callers without dragging pgx.Tx back into
// AgencyAccountService. (AgencyAccountService itself uses its own ctx-only
// agencyAccountTxWriter port.)
type AgencyAccountPgxWriter interface {
	GetOrCreateCtx(ctx context.Context, tenantID, createdBy sharedDomain.ID, currency string) (*domain.AgencyAccount, error)
	GetByIDForUpdate(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.AgencyAccount, error)
	UpdateCtx(ctx context.Context, a *domain.AgencyAccount) error
}

// RenterAccountPgxWriter is the narrow pgx (OnTx) write port over
// *repositories.RenterAccountRepository shared by the GORM/pgx callers that post
// the renter balance leg inside a caller-supplied pgx tx — LedgerService (Alt-B
// single-account charge/payment) and LedgerAdjustmentService. Kept here (not in
// renter_account_service.go, which is driver-free) so the exported symbol stays
// available to those callers without dragging pgx.Tx back into
// RenterAccountService. (RenterAccountService itself uses its own ctx-only
// renterAccountTxWriter port.)
type RenterAccountPgxWriter interface {
	GetByIDForUpdate(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.RenterAccount, error)
	UpdateCtx(ctx context.Context, a *domain.RenterAccount) error
}

// OwnerAccountPgxWriter is the narrow pgx (OnTx) write port over
// *repositories.OwnerAccountRepository shared by the GORM/pgx callers that post
// the owner balance leg inside a caller-supplied pgx tx — LedgerService (Alt-B
// single-account charge/payment + expense-void) and LedgerAdjustmentService.
// Kept here (not in owner_account_service.go, which is driver-free) so the
// exported symbol stays available to those callers without dragging pgx.Tx back
// into OwnerAccountService. (OwnerAccountService itself uses its own ctx-only
// ownerAccountTxWriter port.)
type OwnerAccountPgxWriter interface {
	GetByIDForUpdate(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.OwnerAccount, error)
	UpdateCtx(ctx context.Context, a *domain.OwnerAccount) error
}

// VendorAccountPgxWriter is the narrow pgx (OnTx) write port over
// *repositories.VendorAccountRepository shared by the GORM/pgx callers that post
// a vendor balance leg inside a caller-supplied pgx tx — LedgerService
// (expense-void). Supplies the row-locked read + balance write pair, plus the
// vendor-id fallback lookup (GetByID then GetByVendorID). Kept here (not in a
// driver-free account service) so the exported symbol stays available to those
// callers without dragging pgx.Tx into an account service.
type VendorAccountPgxWriter interface {
	GetByIDForUpdate(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.VendorAccount, error)
	GetByVendorIDForUpdate(ctx context.Context, vendorID, tenantID sharedDomain.ID) (*domain.VendorAccount, error)
	UpdateCtx(ctx context.Context, a *domain.VendorAccount) error
}

// ledgerInlineProjector is the ctx-only inline-projection port LedgerService
// uses: it derives + writes the paired ledger legs for a transaction, enlisting
// in the ambient WithinTenantTx unit-of-work (ProjectInlineCtx). Implemented by
// *events.LedgerProjector. Unexported — this is LedgerService's own narrow port;
// the pgx-tx variant (LedgerInlineProjector) lives with its remaining consumer,
// PaymentCenterService.
type ledgerInlineProjector interface {
	ProjectInlineCtx(ctx context.Context, transaction *domain.Transaction) error
}

// PayoutTransactionCreator is a narrow ctx-only interface over TransactionService
// used by LedgerService's Alt-B writers to create a transaction inside the
// ambient WithinTenantTx unit-of-work (CreateTransactionCtx enlists in the ctx
// tx). Implemented by *TransactionService.
type PayoutTransactionCreator interface {
	CreateTransactionCtx(ctx context.Context, req CreateTransactionRequest, tenantID, createdBy sharedDomain.ID) (*domain.Transaction, error)
}

// WithAgencyAccountPgxWriter wires the agency-account pgx write port used by the
// flipped expense-void writer (GetOrCreateOnTx + GetByIDForUpdateOnTx +
// UpdateOnTx). Returns the receiver for chaining.
func (s *LedgerService) WithAgencyAccountPgxWriter(w AgencyAccountPgxWriter) *LedgerService {
	if s == nil {
		return s
	}
	s.agencyAcctPgx = w
	return s
}

// WithVendorAccountPgxWriter wires the vendor-account pgx write port used by the
// flipped expense-void writer (GetByIDForUpdateOnTx + UpdateOnTx). Returns the
// receiver for chaining.
func (s *LedgerService) WithVendorAccountPgxWriter(w VendorAccountPgxWriter) *LedgerService {
	if s == nil {
		return s
	}
	s.vendorAcctPgx = w
	return s
}

// NewLedgerService creates a new ledger service.
func NewLedgerService(
	ledgerRepo domain.LedgerRepository,
	renterAccountRepo domain.RenterAccountRepository,
	ownerAccountRepo domain.OwnerAccountRepository,
	agencyAccountRepo domain.AgencyAccountRepository,
	vendorAccountRepo domain.VendorAccountRepository,
	eventBus sharedDomain.EventBus,
	logger sharedDomain.Logger,
	outboxStore outbox.Writer,
) *LedgerService {
	return &LedgerService{
		ledgerRepo:        ledgerRepo,
		renterAccountRepo: renterAccountRepo,
		ownerAccountRepo:  ownerAccountRepo,
		agencyAccountRepo: agencyAccountRepo,
		vendorAccountRepo: vendorAccountRepo,
		eventBus:          eventBus,
		logger:            logger,
		outboxStore:       outboxStore,
	}
}

// WithAltBPipeline wires the Alt-B TransactionService + LedgerProjector into
// LedgerService. Call this from the bootstrap layer after both services are
// initialised. It is a no-op when s, svc, or projector is nil.
func (s *LedgerService) WithAltBPipeline(
	svc PayoutTransactionCreator,
	projector ledgerInlineProjector,
) {
	if s == nil || svc == nil || projector == nil {
		return
	}
	s.transactionService = svc
	s.ledgerProjector = projector
}

// categoryFromString maps a free-form category string to a typed
// FinancialMovementCategory. When unrecognised, logs a Warn and returns
// CategoryManualAdjustment so the write is still auditable.
func categoryFromString(s string, logger sharedDomain.Logger) domain.FinancialMovementCategory {
	cat := domain.FinancialMovementCategory(s)
	if domain.IsValidFinancialMovementCategory(s) {
		return cat
	}
	if logger != nil {
		logger.Warn("categoryFromString: unrecognised category string — defaulting to manual_adjustment",
			sharedDomain.Field{Key: "category", Value: s},
		)
	}
	return domain.CategoryManualAdjustment
}

// PostChargeToRenterRequest represents a request to post a charge to a renter account.
type PostChargeToRenterRequest struct {
	AccountID   sharedDomain.ID    `json:"account_id"`
	Amount      sharedDomain.Money `json:"amount"`
	Category    string             `json:"category"`
	Description string             `json:"description"`
	OccurredAt  time.Time          `json:"occurred_at"`
	SourceType  string             `json:"source_type,omitempty"`
	SourceID    *sharedDomain.ID   `json:"source_id,omitempty"`
	PropertyID  *sharedDomain.ID   `json:"property_id,omitempty"`
	Notes       string             `json:"notes,omitempty"`
}

// PostPaymentToRenterRequest represents a request to post a payment to a renter account.
type PostPaymentToRenterRequest struct {
	AccountID   sharedDomain.ID    `json:"account_id"`
	Amount      sharedDomain.Money `json:"amount"`
	Category    string             `json:"category"`
	Description string             `json:"description"`
	OccurredAt  time.Time          `json:"occurred_at"`
	SourceType  string             `json:"source_type,omitempty"`
	SourceID    *sharedDomain.ID   `json:"source_id,omitempty"`
	PropertyID  *sharedDomain.ID   `json:"property_id,omitempty"`
	Notes       string             `json:"notes,omitempty"`
}

// PostChargeToRenter posts a charge entry to a renter account and updates the balance.
func (s *LedgerService) PostChargeToRenter(ctx context.Context, req PostChargeToRenterRequest, tenantID, postedBy sharedDomain.ID) (*domain.LedgerEntry, error) {
	s.logger.Info("Posting charge to renter account",
		sharedDomain.Field{Key: "account_id", Value: req.AccountID},
		sharedDomain.Field{Key: "amount", Value: req.Amount},
	)

	if s.transactionService == nil || s.ledgerProjector == nil {
		return nil, sharedDomain.NewDomainError("ledger_pipeline_unwired",
			"Alt-B ledger pipeline is not wired (transaction service or projector is nil)")
	}
	return s.postChargeToRenterAltB(ctx, req, tenantID, postedBy)
}

// postChargeToRenterAltB is the P4.5 Alt-B path for PostChargeToRenter.
// Creates a Transaction + emits the outbox event + projects ledger entries
// synchronously, all within a single DB transaction.
func (s *LedgerService) postChargeToRenterAltB(ctx context.Context, req PostChargeToRenterRequest, tenantID, postedBy sharedDomain.ID) (*domain.LedgerEntry, error) {
	// Resolve category — map caller's string to a typed FinancialMovementCategory.
	category := categoryFromString(req.Category, s.logger)

	var syntheticEntry *domain.LedgerEntry

	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		propertyID := tenantID // sensible fallback; overridden below when known
		if req.PropertyID != nil {
			propertyID = *req.PropertyID
		}

		txReq := CreateTransactionRequest{
			TransactionType: "renter_charge",
			Category:        category,
			Description:     req.Description,
			Amount:          req.Amount,
			ClientID:        req.AccountID,
			ClientName:      req.AccountID.String(),
			AgentID:         postedBy,
			AgentName:       postedBy.String(),
			PropertyID:      propertyID,
			PropertyTitle:   "renter_charge",
			SourceType:      req.SourceType,
			SourceID:        req.SourceID,
		}
		// Backdate the ledger leg to when the charge actually occurred (the invoice
		// issue date for imports) — without this the projector's eventOccurredAtOrNow
		// falls back to now(), so historical imports stamped every renter_charge with
		// the import date. OccurredAt zero → omit (live flows inherit now()).
		if !req.OccurredAt.IsZero() {
			occurredAt := req.OccurredAt
			txReq.TransactionDate = &occurredAt
			txReq.EffectiveDate = &occurredAt
		}

		createdTx, err := s.transactionService.CreateTransactionCtx(txCtx, txReq, tenantID, postedBy)
		if err != nil {
			// IF-14: a duplicate here means this exact charge (source_type=
			// invoice/payment_allocation) was already posted — propagate
			// unwrapped so nothing else in this closure runs (no second
			// balance update, no re-projection) and the tx rolls back cleanly.
			if domain.IsDuplicateSourcePosting(err) {
				return err
			}
			return fmt.Errorf("failed to create charge transaction: %w", err)
		}

		if err := s.ledgerProjector.ProjectInlineCtx(txCtx, createdTx); err != nil {
			return fmt.Errorf("failed to project charge transaction to ledger: %w", err)
		}

		// Update renter account balance so callers reading balance see the new value.
		// Row-locked in-tx read (SELECT ... FOR UPDATE) — the caller is the sole
		// balance authority for this category (the projector's resolveAccountIDs
		// does not resolve/update balances for renter charge categories), so the
		// balance math + arrears check + write below stay exactly as before.
		account, err := s.renterAcctPgx.GetByIDForUpdate(txCtx, req.AccountID, tenantID)
		if err != nil {
			return fmt.Errorf("failed to get renter account for balance update: %w", err)
		}
		newBalance, err := account.Balance.Add(req.Amount)
		if err != nil {
			return fmt.Errorf("failed to calculate new balance: %w", err)
		}
		account.UpdateBalance(newBalance)
		if err := account.CheckArrearsStatus(); err != nil {
			return fmt.Errorf("failed to check arrears status: %w", err)
		}
		if err := s.renterAcctPgx.UpdateCtx(txCtx, account); err != nil {
			return fmt.Errorf("failed to update renter account balance: %w", err)
		}
		for _, event := range account.GetEvents() {
			if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
				return fmt.Errorf("failed to save account event to outbox: %w", err)
			}
		}

		// Build a synthetic LedgerEntry so callers that read the return value still work.
		transactionID := createdTx.ID
		syntheticEntry, err = domain.NewLedgerEntry(
			req.AccountID, domain.AccountTypeRenter, domain.LedgerEntryTypeCharge,
			string(category), req.Description, req.Amount, newBalance,
			transactionID, tenantID, postedBy, req.OccurredAt,
		)
		if err != nil {
			return fmt.Errorf("failed to build synthetic ledger entry: %w", err)
		}
		return nil
	})
	// IF-14: duplicate-source rollback is an idempotent no-op — the charge
	// was already posted by a concurrent or redelivered call.
	if domain.IsDuplicateSourcePosting(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return syntheticEntry, nil
}

// PostPaymentToRenter posts a payment entry to a renter account and updates the balance.
func (s *LedgerService) PostPaymentToRenter(ctx context.Context, req PostPaymentToRenterRequest, tenantID, postedBy sharedDomain.ID) (*domain.LedgerEntry, error) {
	s.logger.Info("Posting payment to renter account",
		sharedDomain.Field{Key: "account_id", Value: req.AccountID},
		sharedDomain.Field{Key: "amount", Value: req.Amount},
	)

	if s.transactionService == nil || s.ledgerProjector == nil {
		return nil, sharedDomain.NewDomainError("ledger_pipeline_unwired",
			"Alt-B ledger pipeline is not wired (transaction service or projector is nil)")
	}
	return s.postPaymentToRenterAltB(ctx, req, tenantID, postedBy)
}

// postPaymentToRenterAltB is the P4.6 Alt-B path for PostPaymentToRenter.
func (s *LedgerService) postPaymentToRenterAltB(ctx context.Context, req PostPaymentToRenterRequest, tenantID, postedBy sharedDomain.ID) (*domain.LedgerEntry, error) {
	category := categoryFromString(req.Category, s.logger)

	var syntheticEntry *domain.LedgerEntry

	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		propertyID := tenantID
		if req.PropertyID != nil {
			propertyID = *req.PropertyID
		}

		txReq := CreateTransactionRequest{
			TransactionType: "renter_payment",
			Category:        category,
			Description:     req.Description,
			Amount:          req.Amount,
			ClientID:        req.AccountID,
			ClientName:      req.AccountID.String(),
			AgentID:         postedBy,
			AgentName:       postedBy.String(),
			PropertyID:      propertyID,
			PropertyTitle:   "renter_payment",
			SourceType:      req.SourceType,
			SourceID:        req.SourceID,
		}
		// Backdate the renter-AR payment leg to when the payment was actually received
		// (alloc.AppliedAt = the import's paid_date) — otherwise the projector defaults
		// to now() and historical payments show the import date in the renter ledger.
		// Matches the trust-cash / owner legs, which already carry OccurredAt. Zero →
		// omit (live flows inherit now()).
		if !req.OccurredAt.IsZero() {
			occurredAt := req.OccurredAt
			txReq.TransactionDate = &occurredAt
			txReq.EffectiveDate = &occurredAt
		}

		createdTx, err := s.transactionService.CreateTransactionCtx(txCtx, txReq, tenantID, postedBy)
		if err != nil {
			// IF-14: see postChargeToRenterAltB — propagate the duplicate
			// sentinel unwrapped so the caller treats this as a no-op.
			if domain.IsDuplicateSourcePosting(err) {
				return err
			}
			return fmt.Errorf("failed to create payment transaction: %w", err)
		}

		if err := s.ledgerProjector.ProjectInlineCtx(txCtx, createdTx); err != nil {
			return fmt.Errorf("failed to project payment transaction to ledger: %w", err)
		}

		// Row-locked in-tx read — caller is the sole balance authority for this
		// category (projector skips balances for renter payment categories).
		account, err := s.renterAcctPgx.GetByIDForUpdate(txCtx, req.AccountID, tenantID)
		if err != nil {
			return fmt.Errorf("failed to get renter account for balance update: %w", err)
		}
		newBalance, err := account.Balance.Subtract(req.Amount)
		if err != nil {
			return fmt.Errorf("failed to calculate new balance: %w", err)
		}
		account.UpdateBalance(newBalance)
		if err := account.CheckArrearsStatus(); err != nil {
			return fmt.Errorf("failed to check arrears status: %w", err)
		}
		if err := s.renterAcctPgx.UpdateCtx(txCtx, account); err != nil {
			return fmt.Errorf("failed to update renter account balance: %w", err)
		}
		for _, event := range account.GetEvents() {
			if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
				return fmt.Errorf("failed to save account event to outbox: %w", err)
			}
		}

		transactionID := createdTx.ID
		syntheticEntry, err = domain.NewLedgerEntry(
			req.AccountID, domain.AccountTypeRenter, domain.LedgerEntryTypePayment,
			string(category), req.Description, req.Amount.Negate(), newBalance,
			transactionID, tenantID, postedBy, req.OccurredAt,
		)
		if err != nil {
			return fmt.Errorf("failed to build synthetic ledger entry: %w", err)
		}
		return nil
	})
	// IF-14: duplicate-source rollback is an idempotent no-op — the charge
	// was already posted by a concurrent or redelivered call.
	if domain.IsDuplicateSourcePosting(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return syntheticEntry, nil
}

// PostChargeToOwner posts a charge entry to an owner account and updates the balance.
func (s *LedgerService) PostChargeToOwner(ctx context.Context, accountID sharedDomain.ID, amount sharedDomain.Money, category, description string, propertyID *sharedDomain.ID, occurredAt time.Time, tenantID, postedBy sharedDomain.ID) (*domain.LedgerEntry, error) {
	s.logger.Info("Posting charge to owner account",
		sharedDomain.Field{Key: "account_id", Value: accountID},
		sharedDomain.Field{Key: "amount", Value: amount},
	)

	if s.transactionService == nil || s.ledgerProjector == nil {
		return nil, sharedDomain.NewDomainError("ledger_pipeline_unwired",
			"Alt-B ledger pipeline is not wired (transaction service or projector is nil)")
	}
	return s.postChargeToOwnerAltB(ctx, accountID, amount, category, description, propertyID, occurredAt, tenantID, postedBy)
}

// postChargeToOwnerAltB is the P4.8 Alt-B path for PostChargeToOwner.
// The category is caller-determined (string). We map it to the typed enum with a
// Warn + fallback to manual_adjustment when the string is unrecognised.
func (s *LedgerService) postChargeToOwnerAltB(ctx context.Context, accountID sharedDomain.ID, amount sharedDomain.Money, category, description string, propertyID *sharedDomain.ID, occurredAt time.Time, tenantID, postedBy sharedDomain.ID) (*domain.LedgerEntry, error) {
	typedCategory := categoryFromString(category, s.logger)

	var syntheticEntry *domain.LedgerEntry

	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		resolvedPropertyID := tenantID
		if propertyID != nil {
			resolvedPropertyID = *propertyID
		}

		txReq := CreateTransactionRequest{
			TransactionType: "owner_charge",
			Category:        typedCategory,
			Description:     description,
			Amount:          amount,
			ClientID:        accountID,
			ClientName:      accountID.String(),
			AgentID:         postedBy,
			AgentName:       postedBy.String(),
			PropertyID:      resolvedPropertyID,
			PropertyTitle:   "owner_charge",
		}

		createdTx, err := s.transactionService.CreateTransactionCtx(txCtx, txReq, tenantID, postedBy)
		if err != nil {
			return fmt.Errorf("failed to create owner charge transaction: %w", err)
		}

		if err := s.ledgerProjector.ProjectInlineCtx(txCtx, createdTx); err != nil {
			return fmt.Errorf("failed to project owner charge to ledger: %w", err)
		}

		// Row-locked in-tx read — caller is the sole balance authority for this
		// category (projector skips balances for owner charge categories).
		account, err := s.ownerAcctPgx.GetByIDForUpdate(txCtx, accountID, tenantID)
		if err != nil {
			return fmt.Errorf("failed to get owner account for balance update: %w", err)
		}
		newBalance, err := account.Balance.Add(amount)
		if err != nil {
			return fmt.Errorf("failed to calculate new balance: %w", err)
		}
		account.UpdateBalance(newBalance)
		if err := s.ownerAcctPgx.UpdateCtx(txCtx, account); err != nil {
			return fmt.Errorf("failed to update owner account balance: %w", err)
		}
		for _, event := range account.GetEvents() {
			if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
				return fmt.Errorf("failed to save account event to outbox: %w", err)
			}
		}

		transactionID := createdTx.ID
		syntheticEntry, err = domain.NewLedgerEntry(
			accountID, domain.AccountTypeOwner, domain.LedgerEntryTypeCredit,
			string(typedCategory), description, amount, newBalance,
			transactionID, tenantID, postedBy, occurredAt,
		)
		if err != nil {
			return fmt.Errorf("failed to build synthetic ledger entry: %w", err)
		}
		if propertyID != nil {
			syntheticEntry.WithProperty(*propertyID)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return syntheticEntry, nil
}

// PostPaymentToOwner posts a payment (payout) entry to an owner account and updates the balance.
func (s *LedgerService) PostPaymentToOwner(ctx context.Context, accountID sharedDomain.ID, amount sharedDomain.Money, description string, occurredAt time.Time, tenantID, postedBy sharedDomain.ID) (*domain.LedgerEntry, error) {
	s.logger.Info("Posting payment to owner account",
		sharedDomain.Field{Key: "account_id", Value: accountID},
		sharedDomain.Field{Key: "amount", Value: amount},
	)

	if s.transactionService == nil || s.ledgerProjector == nil {
		return nil, sharedDomain.NewDomainError("ledger_pipeline_unwired",
			"Alt-B ledger pipeline is not wired (transaction service or projector is nil)")
	}
	return s.postPaymentToOwnerAltB(ctx, accountID, amount, description, occurredAt, tenantID, postedBy)
}

// postPaymentToOwnerAltB is the P4.9 Alt-B path for PostPaymentToOwner.
func (s *LedgerService) postPaymentToOwnerAltB(ctx context.Context, accountID sharedDomain.ID, amount sharedDomain.Money, description string, occurredAt time.Time, tenantID, postedBy sharedDomain.ID) (*domain.LedgerEntry, error) {
	var syntheticEntry *domain.LedgerEntry

	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		txReq := CreateTransactionRequest{
			TransactionType: "owner_payment",
			Category:        domain.CategoryOwnerPeriodPayout,
			Description:     description,
			Amount:          amount,
			ClientID:        accountID,
			ClientName:      accountID.String(),
			AgentID:         postedBy,
			AgentName:       postedBy.String(),
			PropertyID:      tenantID,
			PropertyTitle:   "owner_payment",
		}

		createdTx, err := s.transactionService.CreateTransactionCtx(txCtx, txReq, tenantID, postedBy)
		if err != nil {
			return fmt.Errorf("failed to create owner payment transaction: %w", err)
		}

		// NOTE on balance authority: although this transaction's category is
		// owner_period_payout — one of the two categories the projector's
		// resolveAccountIDs handles — resolution here reads t.ClientID as the
		// owner USER id (GetByOwnerID). This method passes the owner ACCOUNT id
		// as ClientID, so GetByOwnerID returns not-found, resolveAccountIDs
		// returns false, and the projector inserts the ledger legs with
		// placeholder account ids WITHOUT touching any balance. The caller's own
		// UpdateBalance + UpdateOnTx below is therefore the SOLE balance
		// authority — no double-write. This preserves the pre-flip GORM behaviour
		// exactly (ProjectInlineOnTx shares resolveAccountIDs with ProjectInline).
		if err := s.ledgerProjector.ProjectInlineCtx(txCtx, createdTx); err != nil {
			return fmt.Errorf("failed to project owner payment to ledger: %w", err)
		}

		// Row-locked in-tx read — caller is the sole balance authority (see NOTE).
		account, err := s.ownerAcctPgx.GetByIDForUpdate(txCtx, accountID, tenantID)
		if err != nil {
			return fmt.Errorf("failed to get owner account for balance update: %w", err)
		}
		newBalance, err := account.Balance.Subtract(amount)
		if err != nil {
			return fmt.Errorf("failed to calculate new balance: %w", err)
		}
		account.UpdateBalance(newBalance)
		if err := s.ownerAcctPgx.UpdateCtx(txCtx, account); err != nil {
			return fmt.Errorf("failed to update owner account balance: %w", err)
		}
		for _, event := range account.GetEvents() {
			if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
				return fmt.Errorf("failed to save account event to outbox: %w", err)
			}
		}

		transactionID := createdTx.ID
		syntheticEntry, err = domain.NewLedgerEntry(
			accountID, domain.AccountTypeOwner, domain.LedgerEntryTypePayment,
			"payout", description, amount.Negate(), newBalance,
			transactionID, tenantID, postedBy, occurredAt,
		)
		if err != nil {
			return fmt.Errorf("failed to build synthetic ledger entry: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return syntheticEntry, nil
}

// --- Batch Operations ---

// GetAccountLedger retrieves paginated ledger entries for an account.
func (s *LedgerService) GetAccountLedger(ctx context.Context, accountID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	return s.ledgerRepo.GetEntries(ctx, accountID, tenantID, limit, offset)
}

// GetAccountLedgerByDateRange retrieves ledger entries for an account within a date range.
func (s *LedgerService) GetAccountLedgerByDateRange(ctx context.Context, accountID, tenantID sharedDomain.ID, from, to time.Time, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	return s.ledgerRepo.GetEntriesByDateRange(ctx, accountID, tenantID, from, to, limit, offset)
}

// ListEntries retrieves paginated ledger entries for an account with optional filters.
// All filter fields are optional — missing/zero values produce an unfiltered query.
// This is the primary read path exposed by the P7 ledger-UI-filters feature.
func (s *LedgerService) ListEntries(ctx context.Context, accountID, tenantID sharedDomain.ID, filters domain.LedgerEntryFilters, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	return s.ledgerRepo.GetEntriesFiltered(ctx, accountID, tenantID, filters, limit, offset)
}

// GetTransactionEntries retrieves all entries for a transaction (for reconciliation).
func (s *LedgerService) GetTransactionEntries(ctx context.Context, transactionID, tenantID sharedDomain.ID) ([]*domain.LedgerEntry, error) {
	return s.ledgerRepo.GetEntriesByTransactionID(ctx, transactionID, tenantID)
}

// GetUnbalancedTransactions retrieves transactions that don't net to zero.
func (s *LedgerService) GetUnbalancedTransactions(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]domain.UnbalancedTransaction, int64, error) {
	return s.ledgerRepo.GetUnbalancedTransactions(ctx, tenantID, limit, offset)
}

// GetLatestEntryForAccount returns the most recent ledger entry for an account.
// Returns nil, nil when no entries exist yet (brand-new account).
func (s *LedgerService) GetLatestEntryForAccount(ctx context.Context, accountID, tenantID sharedDomain.ID) (*domain.LedgerEntry, error) {
	return s.ledgerRepo.GetLatestEntry(ctx, accountID, tenantID)
}

// =============================================================================
// Phase 2 — Expense Ledger Posting (T2.3)
// =============================================================================
//
// Sign convention (confirmed from financial.transaction_reconciliation view and
// from PostRentPaymentDoubleEntry pattern):
//
//   The view asserts: SUM((amount->>'amount')::NUMERIC) = 0 per transaction_id.
//   In a 2-leg double-entry the debit leg carries the NEGATED amount and the
//   credit leg carries the POSITIVE amount so they sum to zero.
//
//   Mapping to this module's account semantics:
//     OwnerAccount  (positive = agency owes owner):
//       expense accrual is a DEBIT on owner → amount.Negate() (reduces what agency owes)
//       if renter-bearer, owner receives → CREDIT → positive amount
//     VendorAccount (positive = agency owes vendor):
//       accrual CREDIT → positive amount (agency now owes vendor)
//       payment DEBIT  → amount.Negate() (payable cleared)
//     AgencyAccount (positive = net income):
//       expense debit → amount.Negate() (reduces net income)
//       payment debit → amount.Negate() (cash outflow)
//     RenterAccount (positive = renter owes):
//       expense charge → positive amount (debt increases)
//       matching owner credit → amount.Negate() so SUM=0
//
// =============================================================================
