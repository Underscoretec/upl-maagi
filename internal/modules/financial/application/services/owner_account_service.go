package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	engagementDomain "maagi/internal/modules/engagement/domain"
	"maagi/internal/modules/financial/domain"
	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
	i18n "maagi/internal/shared/i18n"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// ownerAccountTxWriter is the service-local, driver-free (ctx-only) write port
// OwnerAccountService runs its pgx unit-of-work on. Its methods enlist in the
// caller's transaction via the ctx (see database.InTenantTx in the concrete
// repo), so no pgx.Tx appears here — keeping this service free of any
// persistence driver. Implemented by the concrete
// *repositories.OwnerAccountRepository (owner_account_pgx_writer.go).
//
// The colliding names (Create/Update) carry a Ctx suffix because the concrete
// repo still exposes GORM domain-interface twins under those bare names for the
// GORM-transaction callers; see the naming note in owner_account_pgx_writer.go.
// GetByIDForUpdate has no GORM twin so it keeps the bare name.
type ownerAccountTxWriter interface {
	CreateCtx(ctx context.Context, a *domain.OwnerAccount) error
	GetByIDForUpdate(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.OwnerAccount, error)
	UpdateCtx(ctx context.Context, a *domain.OwnerAccount) error
}

// ownerTransactionCreator is the driver-free port over TransactionService the
// Alt-B writers use to post their ledger transaction inside the unit-of-work.
// CreateTransactionCtx resolves the open tx from the ctx, so no pgx.Tx leaks
// into this service. Satisfied structurally by *TransactionService.
type ownerTransactionCreator interface {
	CreateTransactionCtx(ctx context.Context, req CreateTransactionRequest, tenantID, createdBy sharedDomain.ID) (*domain.Transaction, error)
}

// ownerLedgerProjector is the driver-free port over LedgerProjector the Alt-B
// writers use for inline ledger projection inside the unit-of-work.
// ProjectInlineCtx resolves the open tx from the ctx. Satisfied structurally by
// *events.LedgerProjector. (Kept separate from the shared LedgerInlineProjector,
// which ledger/adjustment still need in its OnTx form.)
type ownerLedgerProjector interface {
	ProjectInlineCtx(ctx context.Context, transaction *domain.Transaction) error
}

// OwnerAccountService handles owner account operations.
type OwnerAccountService struct {
	ownerAccountRepo domain.OwnerAccountRepository
	ledgerRepo       domain.LedgerRepository
	eventBus         sharedDomain.EventBus
	logger           sharedDomain.Logger
	outboxStore      outbox.Writer

	// Optional repos injected via setters to avoid circular dependency at construction.
	// Used by HasNoManagedProperties (P2) and consumed by P7's owner-list badge.
	engagementRepo engagementDomain.EngagementRepository // nil-safe
	ownerRepo      ownerDomain.OwnerRepository           // nil-safe

	// agencyAccountRepo is optional; injected via SetAgencyAccountRepo so that
	// PostPayout can post the paired cash-account debit entry (P5 task 5.5).
	// When nil, PostPayout falls back to single-leg mode (owner debit only).
	agencyAccountRepo domain.AgencyAccountRepository // nil-safe

	// Optional: resolves the tenant's primary language for i18n ledger descriptions.
	// Injected via SetTenantLanguageResolver; defaults to "fr" when nil.
	tenantLangResolver TenantLanguageResolver

	// Alt-B pipeline (P4.4). PostPayout / PostCredit / PostDebit route through
	// CreateTransactionCtx + ProjectInlineCtx inside a single DB transaction,
	// guaranteeing read-after-write consistency. This is the ONLY path — the
	// methods fail loud when transactionService or ledgerProjector is nil.
	transactionService ownerTransactionCreator // nil-safe
	ledgerProjector    ownerLedgerProjector    // nil-safe

	// Driver-free unit-of-work (pgx cluster): the flipped account methods
	// (OpenAccount / UpdateAccountStatus / ReopenAccount) and the Alt-B writers
	// (PostPayout / PostCredit / PostDebit) run on tx + pgxWriter. The
	// unit-of-work persists the aggregate through the ctx-only pgxWriter and the
	// outbox event via outbox.SaveEventCtx — no pgx.Tx, no GORM. Wired via
	// WithOwnerAccountPgxWriter + WithTxManager; a nil writer/manager makes those
	// methods fail closed.
	tx        persistence.TxManager
	pgxWriter ownerAccountTxWriter

	// tenantCurrency resolves the agency's currency (Settings → Localization); an
	// account opened without a currency takes it. Nil leaves the domain default.
	tenantCurrency TenantCurrencyResolver
}

// TenantCurrencyResolver returns an agency's currency (Settings → Localization,
// filled from its country).
type TenantCurrencyResolver func(ctx context.Context, tenantID sharedDomain.ID) (string, error)

// WithTenantCurrency wires the agency currency resolver. Returns the receiver.
func (s *OwnerAccountService) WithTenantCurrency(r TenantCurrencyResolver) *OwnerAccountService {
	s.tenantCurrency = r
	return s
}

// currencyFor returns the given currency, else the agency's, else "" (the domain
// default applies).
func currencyFor(ctx context.Context, r TenantCurrencyResolver, tenantID sharedDomain.ID, given string) string {
	if given != "" || r == nil {
		return given
	}
	if c, err := r(ctx, tenantID); err == nil {
		return c
	}
	return ""
}

// WithOwnerAccountPgxWriter wires the ctx-only owner-account write port. Returns
// the receiver for chaining. Required (with WithTxManager) for the driver-free
// write paths.
func (s *OwnerAccountService) WithOwnerAccountPgxWriter(w ownerAccountTxWriter) *OwnerAccountService {
	s.pgxWriter = w
	return s
}

// WithTxManager wires the driver-agnostic unit-of-work the flipped account
// methods run on. Returns the receiver for chaining.
func (s *OwnerAccountService) WithTxManager(tx persistence.TxManager) *OwnerAccountService {
	s.tx = tx
	return s
}

// SetAgencyAccountRepo wires the optional agency account repository used by
// PostPayout to post the cash-debit leg of owner payouts (P5).
// Call this from the bootstrap layer after construction.
func (s *OwnerAccountService) SetAgencyAccountRepo(repo domain.AgencyAccountRepository) {
	s.agencyAccountRepo = repo
}

// SetEngagementRepo wires the optional engagement repository used by
// HasNoManagedProperties to check whether an owner has any engagements.
// Call this from the bootstrap layer after construction.
func (s *OwnerAccountService) SetEngagementRepo(repo engagementDomain.EngagementRepository) {
	s.engagementRepo = repo
}

// SetOwnerRepo wires the optional owner repository used by
// HasNoManagedProperties to count the owner's property ownerships.
// Call this from the bootstrap layer after construction.
func (s *OwnerAccountService) SetOwnerRepo(repo ownerDomain.OwnerRepository) {
	s.ownerRepo = repo
}

// WithAltBPayoutPipeline wires the Alt-B TransactionService + LedgerProjector into
// PostPayout. Call this from the bootstrap layer after both services are
// initialised. It is a no-op when s is nil.
func (s *OwnerAccountService) WithAltBPayoutPipeline(
	svc ownerTransactionCreator,
	projector ownerLedgerProjector,
) {
	if s == nil {
		return
	}
	if svc != nil && projector != nil {
		s.transactionService = svc
		s.ledgerProjector = projector
	}
}

// WithAltBCreditDebitPipeline wires the Alt-B TransactionService + LedgerProjector for
// PostCredit (P4.4a) and PostDebit (P4.4b). It is a no-op when s is nil.
func (s *OwnerAccountService) WithAltBCreditDebitPipeline(
	svc ownerTransactionCreator,
	projector ownerLedgerProjector,
) {
	if s == nil {
		return
	}
	// Reuse the existing transactionService + ledgerProjector slots; they are set once by
	// WithAltBPayoutPipeline if that was called first, or here if this is the first setter.
	if svc != nil && projector != nil {
		s.transactionService = svc
		s.ledgerProjector = projector
	}
}

// NewOwnerAccountService creates a new owner account service.
func NewOwnerAccountService(
	ownerAccountRepo domain.OwnerAccountRepository,
	ledgerRepo domain.LedgerRepository,
	eventBus sharedDomain.EventBus,
	logger sharedDomain.Logger,
	outboxStore outbox.Writer,
) *OwnerAccountService {
	return &OwnerAccountService{
		ownerAccountRepo: ownerAccountRepo,
		ledgerRepo:       ledgerRepo,
		eventBus:         eventBus,
		logger:           logger,
		outboxStore:      outboxStore,
	}
}

// CreateOwnerAccountRequest represents the request to create an owner account.
type CreateOwnerAccountRequest struct {
	OwnerID        sharedDomain.ID `json:"owner_id" binding:"required"`
	Currency       string          `json:"currency,omitempty"`
	CommissionType string          `json:"commission_type,omitempty"`
	CommissionRate float64         `json:"commission_rate"`
	OwnerName      string          `json:"owner_name,omitempty"`
	OwnerEmail     string          `json:"owner_email,omitempty"`
	OwnerPhone     string          `json:"owner_phone,omitempty"`

	// InitialStatus overrides the default "active" status at creation time.
	// Used by the import flow (P2) when the owner has no active engagements at the
	// import snapshot date — the account is created as "closed" to reflect the real
	// portfolio state. Empty string (zero value) means "use the default (active)".
	InitialStatus domain.OwnerAccountStatus `json:"initial_status,omitempty"`
}

// OwnerAccountResponse is the service response for an owner account.
type OwnerAccountResponse struct {
	Account *domain.OwnerAccount `json:"account"`
}

// OwnerAccountListResponse is the service response for listing owner accounts.
type OwnerAccountListResponse struct {
	Accounts []*domain.OwnerAccount `json:"accounts"`
	Total    int64                  `json:"total"`
}

// OpenAccount creates a new owner account when an owner is onboarded.
func (s *OwnerAccountService) OpenAccount(ctx context.Context, req CreateOwnerAccountRequest, tenantID, userID sharedDomain.ID) (*OwnerAccountResponse, error) {
	s.logger.Info("Opening owner account",
		sharedDomain.Field{Key: "owner_id", Value: req.OwnerID},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
	)

	commissionType := req.CommissionType
	if commissionType == "" {
		commissionType = "percentage"
	}

	account, err := domain.NewOwnerAccount(
		req.OwnerID, tenantID, userID,
		currencyFor(ctx, s.tenantCurrency, tenantID, req.Currency),
		commissionType,
		req.CommissionRate,
		req.OwnerName, req.OwnerEmail, req.OwnerPhone,
	)
	if err != nil {
		return nil, err
	}

	// Apply non-default initial status if requested (e.g. "closed" for owners with
	// no active engagement at the legacy-import snapshot date — P2).
	if req.InitialStatus != "" && req.InitialStatus != domain.OwnerAccountStatusActive {
		if transitionErr := account.UpdateStatus(req.InitialStatus, "initial status set at account creation"); transitionErr != nil {
			return nil, fmt.Errorf("invalid initial_status %q: %w", req.InitialStatus, transitionErr)
		}
	}

	// Driver-free: create + outbox now run on the TxManager unit-of-work. All
	// validation and aggregate construction above is unchanged; only the
	// persistence tail is swapped — CreateCtx inserts the account, SaveEventCtx
	// writes the events on the same tx.
	err = s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		if err := s.pgxWriter.CreateCtx(txCtx, account); err != nil {
			return fmt.Errorf("failed to create owner account: %w", err)
		}

		for _, event := range account.GetEvents() {
			if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
				return fmt.Errorf("failed to save event to outbox: %w", err)
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &OwnerAccountResponse{Account: account}, nil
}

// DefaultOwnerCommissionRate is the owner account's fallback commission rate, in
// percent. The account rate is the last fallback behind the commission rules and
// the engagement's rate, so it rarely applies.
const DefaultOwnerCommissionRate = 5.0

// EnsureAccount makes sure an owner with an active engagement has an open ledger
// account: it opens one when the owner has none (in the agency's currency) and
// reopens a closed one. It is idempotent, and a concurrent open of the same owner's
// account is resolved by re-reading it. created reports whether it opened or
// reopened an account.
// EnsureAccountOptions tunes an account EnsureAccount opens: CommissionRate (percent)
// replaces DefaultOwnerCommissionRate.
type EnsureAccountOptions struct {
	CommissionRate *float64
}

func (s *OwnerAccountService) EnsureAccount(ctx context.Context, ownerID, tenantID, userID sharedDomain.ID, reason string, opts ...EnsureAccountOptions) (*domain.OwnerAccount, bool, error) {
	existing, err := s.ownerAccountRepo.GetByOwnerID(ctx, ownerID, tenantID)
	if err != nil && !sharedDomain.IsNotFoundError(err) {
		return nil, false, err
	}
	if existing != nil {
		// Closed is a status (the import closes the account of an owner without an
		// active engagement); closed_at is not set.
		if existing.Status != domain.OwnerAccountStatusClosed {
			return existing, false, nil
		}
		if err := s.ReopenAccount(ctx, existing.ID, tenantID, reason); err != nil {
			return nil, false, err
		}
		reopened, err := s.ownerAccountRepo.GetByOwnerID(ctx, ownerID, tenantID)
		return reopened, err == nil, err
	}
	req := CreateOwnerAccountRequest{OwnerID: ownerID, CommissionRate: DefaultOwnerCommissionRate}
	for _, o := range opts {
		if o.CommissionRate != nil {
			req.CommissionRate = *o.CommissionRate
		}
	}
	// The account carries the owner's name and contact details (the account lists show them).
	if s.ownerRepo != nil {
		if owner, oErr := s.ownerRepo.GetByID(ctx, tenantID, ownerID); oErr == nil && owner != nil {
			req.OwnerName = strings.TrimSpace(owner.CompanyName)
			if req.OwnerName == "" {
				req.OwnerName = strings.TrimSpace(owner.FirstName + " " + owner.LastName)
			}
			req.OwnerEmail, req.OwnerPhone = owner.Email, owner.Phone
		}
	}
	resp, err := s.OpenAccount(ctx, req, tenantID, userID)
	if err == nil {
		return resp.Account, true, nil
	}
	// Opened meanwhile by another request (one open account per owner): use it.
	if again, gErr := s.ownerAccountRepo.GetByOwnerID(ctx, ownerID, tenantID); gErr == nil && again != nil && again.Status != domain.OwnerAccountStatusClosed {
		return again, false, nil
	}
	return nil, false, err
}

// GetAccount retrieves an owner account by ID.
func (s *OwnerAccountService) GetAccount(ctx context.Context, id, tenantID sharedDomain.ID) (*OwnerAccountResponse, error) {
	account, err := s.ownerAccountRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	return &OwnerAccountResponse{Account: account}, nil
}

// GetAccountByOwner retrieves an owner account by owner ID.
func (s *OwnerAccountService) GetAccountByOwner(ctx context.Context, ownerID, tenantID sharedDomain.ID) (*OwnerAccountResponse, error) {
	account, err := s.ownerAccountRepo.GetByOwnerID(ctx, ownerID, tenantID)
	if err != nil {
		return nil, err
	}
	return &OwnerAccountResponse{Account: account}, nil
}

// ListAllAccounts lists all owner accounts for a tenant.
func (s *OwnerAccountService) ListAllAccounts(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) (*OwnerAccountListResponse, error) {
	accounts, total, err := s.ownerAccountRepo.FindAll(ctx, tenantID, limit, offset)
	if err != nil {
		return nil, err
	}
	return &OwnerAccountListResponse{Accounts: accounts, Total: total}, nil
}

// ListAccountsByStatus lists owner accounts by status.
func (s *OwnerAccountService) ListAccountsByStatus(ctx context.Context, status domain.OwnerAccountStatus, tenantID sharedDomain.ID, limit, offset int) (*OwnerAccountListResponse, error) {
	accounts, total, err := s.ownerAccountRepo.FindByStatus(ctx, status, tenantID, limit, offset)
	if err != nil {
		return nil, err
	}
	return &OwnerAccountListResponse{Accounts: accounts, Total: total}, nil
}

// ListPendingPayout lists owner accounts pending payout.
func (s *OwnerAccountService) ListPendingPayout(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) (*OwnerAccountListResponse, error) {
	accounts, total, err := s.ownerAccountRepo.FindPendingPayout(ctx, tenantID, limit, offset)
	if err != nil {
		return nil, err
	}
	return &OwnerAccountListResponse{Accounts: accounts, Total: total}, nil
}

// ListOwnerAccountsFiltered lists owner accounts applying the full P10b filter set.
// It delegates directly to OwnerAccountRepository.FindFiltered so that all conditional
// JOIN / WHERE clauses live in one place (the repository).
func (s *OwnerAccountService) ListOwnerAccountsFiltered(ctx context.Context, tenantID sharedDomain.ID, filters domain.OwnerAccountFilters, limit, offset int) (*OwnerAccountListResponse, error) {
	accounts, total, err := s.ownerAccountRepo.FindFiltered(ctx, tenantID, filters, limit, offset)
	if err != nil {
		return nil, err
	}
	return &OwnerAccountListResponse{Accounts: accounts, Total: total}, nil
}

// GetTotalOwed gets the total amount owed to all owners.
func (s *OwnerAccountService) GetTotalOwed(ctx context.Context, tenantID sharedDomain.ID) (sharedDomain.Money, error) {
	return s.ownerAccountRepo.GetTotalOwed(ctx, tenantID)
}

// CountByStatus returns status counts for owner accounts.
func (s *OwnerAccountService) CountByStatus(ctx context.Context, tenantID sharedDomain.ID) (map[domain.OwnerAccountStatus]int64, error) {
	return s.ownerAccountRepo.CountByStatus(ctx, tenantID)
}

// CountAll returns the total number of owner accounts for a tenant.
func (s *OwnerAccountService) CountAll(ctx context.Context, tenantID sharedDomain.ID) (int64, error) {
	return s.ownerAccountRepo.CountAll(ctx, tenantID)
}

// PostCreditRequest represents a request to post a credit to an owner account.
type PostCreditRequest struct {
	AccountID   sharedDomain.ID    `json:"account_id"`
	Amount      sharedDomain.Money `json:"amount"`
	Category    string             `json:"category"`
	Description string             `json:"description"`
	OccurredAt  time.Time          `json:"occurred_at"`
	PropertyID  *sharedDomain.ID   `json:"property_id,omitempty"`
	SourceType  string             `json:"source_type,omitempty"`
	SourceID    *sharedDomain.ID   `json:"source_id,omitempty"`
	Notes       string             `json:"notes,omitempty"`
	// Double-entry link
	CounterpartyAccountID   *sharedDomain.ID    `json:"counterparty_account_id,omitempty"`
	CounterpartyAccountType *domain.AccountType `json:"counterparty_account_type,omitempty"`
	TransactionID           *sharedDomain.ID    `json:"transaction_id,omitempty"`
}

// PostCredit posts a credit entry to an owner account (increases what agency owes owner).
//
// The write routes through TransactionService.CreateTransactionCtx (category:
// manual_adjustment) + LedgerProjector.ProjectInlineCtx in the same DB transaction
// (sync-projection mode) — the only path; fails loud if unwired.
func (s *OwnerAccountService) PostCredit(ctx context.Context, req PostCreditRequest, tenantID, postedBy sharedDomain.ID) (*domain.LedgerEntry, error) {
	s.logger.Info("Posting credit to owner account",
		sharedDomain.Field{Key: "account_id", Value: req.AccountID},
		sharedDomain.Field{Key: "amount", Value: req.Amount},
	)

	if s.transactionService == nil || s.ledgerProjector == nil {
		return nil, sharedDomain.NewDomainError("ledger_pipeline_unwired",
			"Alt-B ledger pipeline is not wired (transaction service or projector is nil)")
	}
	return s.postCreditAltB(ctx, req, tenantID, postedBy)
}

// postCreditAltB is the Alt-B path for PostCredit (P4.4a). Creates a Transaction with
// category manual_adjustment, stamps DebitAccount/CreditAccount hints so the projector
// can materialise the correct ledger shape, then projects synchronously.
//
// Driver-free (pgx cluster): the unit-of-work now runs on the TxManager
// (WithinTenantTx) instead of GORM — CreateTransactionCtx + ProjectInlineCtx +
// the owner-account ctx-only writer port (row-locked GetByIDForUpdate →
// UpdateCtx) + outbox.SaveEventCtx.
// The transaction's category is manual_adjustment, which resolveAccountIDs does NOT
// resolve (only rent_collection / owner_period_payout are) — the projector inserts the
// legs with placeholder account ids and skips balance updates, so the caller here is
// the SOLE balance authority. Balance math, the DebitAccount/CreditAccount stamping,
// event order, and the synthetic-entry return are preserved exactly.
func (s *OwnerAccountService) postCreditAltB(ctx context.Context, req PostCreditRequest, tenantID, postedBy sharedDomain.ID) (*domain.LedgerEntry, error) {
	var entry *domain.LedgerEntry

	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		account, err := s.pgxWriter.GetByIDForUpdate(txCtx, req.AccountID, tenantID)
		if err != nil {
			return fmt.Errorf("failed to get owner account: %w", err)
		}
		if account.IsClosed() {
			return sharedDomain.NewDomainError("account_closed", "Cannot post to a closed account")
		}

		sourceID := req.AccountID
		if req.SourceID != nil {
			sourceID = *req.SourceID
		}
		sourceType := req.SourceType
		if sourceType == "" {
			sourceType = "owner_account_manual"
		}

		txReq := CreateTransactionRequest{
			TransactionType: "owner_account_credit",
			Category:        domain.CategoryManualAdjustment,
			Description:     req.Description,
			Amount:          req.Amount,
			ClientID:        account.OwnerID,
			ClientName:      account.OwnerID.String(),
			AgentID:         postedBy,
			AgentName:       postedBy.String(),
			PropertyID:      tenantID,
			PropertyTitle:   "owner_account_credit",
			SourceType:      sourceType,
			SourceID:        &sourceID,
		}

		backdateTransaction(&txReq, req.OccurredAt)
		createdTx, txErr := s.transactionService.CreateTransactionCtx(txCtx, txReq, tenantID, postedBy)
		if txErr != nil {
			return fmt.Errorf("failed to create credit transaction: %w", txErr)
		}

		// Stamp DebitAccount/CreditAccount so deriveManualAdjustment can produce the correct shape.
		// An owner credit raises the owner's balance: the owner is the credited
		// account (the agency side is debited).
		createdTx.DebitAccount = "agency_cash"
		createdTx.CreditAccount = string(domain.AccountTypeOwner)

		if projErr := s.ledgerProjector.ProjectInlineCtx(txCtx, createdTx); projErr != nil {
			return fmt.Errorf("failed to project credit transaction to ledger: %w", projErr)
		}

		// Update account balance (mirrors legacy path — keep for account balance tracking).
		newBalance, balErr := account.Balance.Add(req.Amount)
		if balErr != nil {
			return fmt.Errorf("failed to calculate new balance: %w", balErr)
		}
		account.UpdateBalance(newBalance)
		if err := s.pgxWriter.UpdateCtx(txCtx, account); err != nil {
			return fmt.Errorf("failed to update owner account: %w", err)
		}

		for _, event := range account.GetEvents() {
			if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
				return fmt.Errorf("failed to save event to outbox: %w", err)
			}
		}

		// Return a synthetic LedgerEntry for API compatibility (the real entries are
		// created by ProjectInlineCtx inside the same tx).
		entry, err = domain.NewLedgerEntry(
			req.AccountID,
			domain.AccountTypeOwner,
			domain.LedgerEntryTypeCredit,
			req.Category,
			req.Description,
			req.Amount,
			newBalance,
			createdTx.ID,
			tenantID,
			postedBy,
			req.OccurredAt,
		)
		if err != nil {
			return fmt.Errorf("failed to build synthetic ledger entry: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return entry, nil
}

// PostDebitRequest represents a request to post a debit to an owner account.
type PostDebitRequest struct {
	AccountID   sharedDomain.ID    `json:"account_id"`
	Amount      sharedDomain.Money `json:"amount"`
	Category    string             `json:"category"`
	Description string             `json:"description"`
	OccurredAt  time.Time          `json:"occurred_at"`
	PropertyID  *sharedDomain.ID   `json:"property_id,omitempty"`
	SourceType  string             `json:"source_type,omitempty"`
	SourceID    *sharedDomain.ID   `json:"source_id,omitempty"`
	Notes       string             `json:"notes,omitempty"`
}

// PostDebit posts a debit entry to an owner account (reduces what agency owes owner).
//
// The write routes through TransactionService.CreateTransactionCtx (category:
// manual_adjustment) + LedgerProjector.ProjectInlineCtx in the same DB transaction
// (sync-projection mode) — the only path; fails loud if unwired.
func (s *OwnerAccountService) PostDebit(ctx context.Context, req PostDebitRequest, tenantID, postedBy sharedDomain.ID) (*domain.LedgerEntry, error) {
	s.logger.Info("Posting debit to owner account",
		sharedDomain.Field{Key: "account_id", Value: req.AccountID},
		sharedDomain.Field{Key: "amount", Value: req.Amount},
	)

	if s.transactionService == nil || s.ledgerProjector == nil {
		return nil, sharedDomain.NewDomainError("ledger_pipeline_unwired",
			"Alt-B ledger pipeline is not wired (transaction service or projector is nil)")
	}
	return s.postDebitAltB(ctx, req, tenantID, postedBy)
}

// postDebitAltB is the Alt-B path for PostDebit (P4.4b). Creates a Transaction with
// category manual_adjustment, stamps DebitAccount/CreditAccount hints, then projects
// synchronously within the same transaction.
//
// Driver-free (pgx cluster): the unit-of-work now runs on the TxManager
// (WithinTenantTx) instead of GORM — CreateTransactionCtx + ProjectInlineCtx +
// the owner-account ctx-only writer port (row-locked GetByIDForUpdate →
// UpdateCtx) + outbox.SaveEventCtx.
// manual_adjustment is not resolved by resolveAccountIDs, so the projector inserts
// placeholder-id legs and skips balances — the caller is the SOLE balance authority.
// Balance math (Subtract), the DebitAccount/CreditAccount stamping, event order, and
// the synthetic-entry return are preserved exactly.
func (s *OwnerAccountService) postDebitAltB(ctx context.Context, req PostDebitRequest, tenantID, postedBy sharedDomain.ID) (*domain.LedgerEntry, error) {
	var entry *domain.LedgerEntry

	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		account, err := s.pgxWriter.GetByIDForUpdate(txCtx, req.AccountID, tenantID)
		if err != nil {
			return fmt.Errorf("failed to get owner account: %w", err)
		}
		if account.IsClosed() {
			return sharedDomain.NewDomainError("account_closed", "Cannot post to a closed account")
		}

		sourceID := req.AccountID
		if req.SourceID != nil {
			sourceID = *req.SourceID
		}
		sourceType := req.SourceType
		if sourceType == "" {
			sourceType = "owner_account_manual"
		}

		txReq := CreateTransactionRequest{
			TransactionType: "owner_account_debit",
			Category:        domain.CategoryManualAdjustment,
			Description:     req.Description,
			Amount:          req.Amount,
			ClientID:        account.OwnerID,
			ClientName:      account.OwnerID.String(),
			AgentID:         postedBy,
			AgentName:       postedBy.String(),
			PropertyID:      tenantID,
			PropertyTitle:   "owner_account_debit",
			SourceType:      sourceType,
			SourceID:        &sourceID,
		}

		backdateTransaction(&txReq, req.OccurredAt)
		createdTx, txErr := s.transactionService.CreateTransactionCtx(txCtx, txReq, tenantID, postedBy)
		if txErr != nil {
			return fmt.Errorf("failed to create debit transaction: %w", txErr)
		}

		// Stamp account hints: debit reduces owner balance, credit goes to agency cash.
		// An owner debit lowers the owner's balance: the owner is the debited account.
		createdTx.DebitAccount = string(domain.AccountTypeOwner)
		createdTx.CreditAccount = "agency_cash"

		if projErr := s.ledgerProjector.ProjectInlineCtx(txCtx, createdTx); projErr != nil {
			return fmt.Errorf("failed to project debit transaction to ledger: %w", projErr)
		}

		// Update account balance.
		newBalance, balErr := account.Balance.Subtract(req.Amount)
		if balErr != nil {
			return fmt.Errorf("failed to calculate new balance: %w", balErr)
		}
		account.UpdateBalance(newBalance)
		if err := s.pgxWriter.UpdateCtx(txCtx, account); err != nil {
			return fmt.Errorf("failed to update owner account: %w", err)
		}

		for _, event := range account.GetEvents() {
			if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
				return fmt.Errorf("failed to save event to outbox: %w", err)
			}
		}

		// Return a synthetic LedgerEntry for API compatibility.
		entry, err = domain.NewLedgerEntry(
			req.AccountID,
			domain.AccountTypeOwner,
			domain.LedgerEntryTypeDebit,
			req.Category,
			req.Description,
			req.Amount.Negate(),
			newBalance,
			createdTx.ID,
			tenantID,
			postedBy,
			req.OccurredAt,
		)
		if err != nil {
			return fmt.Errorf("failed to build synthetic ledger entry: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return entry, nil
}

// PostPayoutRequest represents a request to record a payout to an owner.
type PostPayoutRequest struct {
	AccountID       sharedDomain.ID    `json:"account_id"`
	Amount          sharedDomain.Money `json:"amount"`
	PayoutReference string             `json:"payout_reference,omitempty"`
	StatementID     *sharedDomain.ID   `json:"statement_id,omitempty"`
	Notes           string             `json:"notes,omitempty"`
}

// PostPayout records a payout to an owner, reducing the account balance.
//
// The payout routes through TransactionService.CreateTransactionCtx +
// LedgerProjector.ProjectInlineCtx within a single DB transaction — guaranteeing
// that ledger entries are visible before the HTTP response returns (sync-projection
// mode, §4.3 of the proposal). This is the only path; fails loud if unwired.
func (s *OwnerAccountService) PostPayout(ctx context.Context, req PostPayoutRequest, tenantID, postedBy sharedDomain.ID) (*OwnerAccountResponse, error) {
	s.logger.Info("Recording payout to owner account",
		sharedDomain.Field{Key: "account_id", Value: req.AccountID},
		sharedDomain.Field{Key: "amount", Value: req.Amount},
	)

	if s.transactionService == nil || s.ledgerProjector == nil {
		return nil, sharedDomain.NewDomainError("ledger_pipeline_unwired",
			"Alt-B ledger pipeline is not wired (transaction service or projector is nil)")
	}
	return s.postPayoutAltB(ctx, req, tenantID, postedBy)
}

// postPayoutAltB is the Alt-B path. Creates a Transaction + emits outbox event +
// projects the ledger inline — all inside a single pgx TX. By the time this
// returns the owner ledger entry is already committed and visible to subsequent
// reads.
//
// Driver-free (pgx cluster): the unit-of-work now runs on the TxManager
// (WithinTenantTx) instead of GORM — CreateTransactionCtx + ProjectInlineCtx +
// the owner-account ctx-only writer port + outbox.SaveEventCtx. The GORM
// byte-parity is preserved exactly: this is a DOUBLE-WRITE method. The
// transaction's category is owner_period_payout, which
// resolveOwnerPeriodPayoutAccounts DOES resolve (ClientID is the owner USER id →
// GetByOwnerID succeeds), so ProjectInlineCtx resolves owner + agency, locks
// BOTH FOR UPDATE in the global sorted order (agency < owner), and writes both
// balances. The caller here is then the SOLE authority for the OWNER balance +
// status: it computes the new owner balance from the PRE-projector in-memory
// snapshot and its UpdateCtx OVERWRITES the projector's owner write — exactly as
// the GORM body did. The AGENCY balance is left as the projector wrote it.
//
// Deadlock safety: the ONLY FOR-UPDATE locks are the projector's (sorted). The
// pre-read below is deliberately NON-LOCKING and the caller's UpdateCtx runs on
// the owner row the projector already locked (same tx → no new lock). We must
// NOT pre-lock the owner here (GetByIDForUpdate): locking owner before the
// projector locks agency would invert the global order and risk a cross-tx
// deadlock with agency-first operations (e.g. adjustments).
func (s *OwnerAccountService) postPayoutAltB(ctx context.Context, req PostPayoutRequest, tenantID, postedBy sharedDomain.ID) (*OwnerAccountResponse, error) {
	var account *domain.OwnerAccount

	lang := resolveLang(ctx, s.tenantLangResolver, tenantID)
	description := i18n.T(lang, "LedgerOwnerPayout", nil)

	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		// Pre-read NON-LOCKING to capture the PRE-projector owner balance +
		// status. Runs before any tx write, so it observes the same committed
		// balance the GORM non-locking tx-read observed. Do NOT row-lock here
		// (see the deadlock-safety note above).
		var err error
		account, err = s.ownerAccountRepo.GetByID(txCtx, req.AccountID, tenantID)
		if err != nil {
			return fmt.Errorf("failed to get owner account: %w", err)
		}
		if account.IsClosed() {
			return sharedDomain.NewDomainError("account_closed", "Cannot process payout on a closed account")
		}

		notes := description
		if req.PayoutReference != "" {
			notes = fmt.Sprintf("%s | Ref: %s", notes, req.PayoutReference)
		}
		if req.Notes != "" {
			notes = fmt.Sprintf("%s | %s", notes, req.Notes)
		}

		txReq := CreateTransactionRequest{
			TransactionType: "owner_payout",
			Category:        domain.CategoryOwnerPeriodPayout,
			Description:     description,
			Amount:          req.Amount,
			ClientID:        account.OwnerID,
			ClientName:      account.OwnerID.String(),
			AgentID:         postedBy,
			AgentName:       postedBy.String(),
			PropertyID:      tenantID,
			PropertyTitle:   "owner_payout",
			SourceType:      "manual_payout",
			Notes:           notes,
		}

		createdTx, txErr := s.transactionService.CreateTransactionCtx(txCtx, txReq, tenantID, postedBy)
		if txErr != nil {
			return fmt.Errorf("failed to create payout transaction: %w", txErr)
		}

		// Sync projection: resolves owner + agency, locks both FOR UPDATE (sorted),
		// derives + inserts ledger entries, and writes both balances within this tx.
		if projErr := s.ledgerProjector.ProjectInlineCtx(txCtx, createdTx); projErr != nil {
			return fmt.Errorf("failed to project payout transaction to ledger: %w", projErr)
		}

		// Caller is the owner-balance authority: compute newBalance from the
		// captured PRE-projector in-memory balance (NOT a re-read — a re-read
		// would observe the post-projector value and break parity), then UpdateCtx
		// OVERWRITES the projector's owner write on the already-locked owner row.
		now := time.Now().UTC()
		newBalance, err := account.Balance.Subtract(req.Amount)
		if err != nil {
			return fmt.Errorf("failed to calculate new balance: %w", err)
		}
		account.UpdateBalance(newBalance)
		account.RecordPayout(now, req.StatementID)

		if account.Status == domain.OwnerAccountStatusPayoutProcessing {
			if newBalance.IsNegative() {
				if err := account.UpdateStatus(domain.OwnerAccountStatusOverpaid, "Payout exceeded balance"); err != nil {
					return fmt.Errorf("failed to update status to overpaid: %w", err)
				}
			} else {
				if err := account.UpdateStatus(domain.OwnerAccountStatusActive, "Payout completed"); err != nil {
					return fmt.Errorf("failed to update status to active: %w", err)
				}
			}
		}

		if err := s.pgxWriter.UpdateCtx(txCtx, account); err != nil {
			return fmt.Errorf("failed to update owner account: %w", err)
		}

		for _, event := range account.GetEvents() {
			if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
				return fmt.Errorf("failed to save event to outbox: %w", err)
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}
	return &OwnerAccountResponse{Account: account}, nil
}

// GetEntries retrieves paginated ledger entries for an owner account.
func (s *OwnerAccountService) GetEntries(ctx context.Context, accountID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	return s.ledgerRepo.GetEntries(ctx, accountID, tenantID, limit, offset)
}

// UpdateAccountStatus transitions an owner account to a new status and persists
// the change. The transition must be allowed by validOwnerAccountTransitions;
// callers should check before calling or handle the returned error.
//
// The function runs inside a database transaction and publishes domain events via
// the outbox store so the status change is durable even if the event bus is
// temporarily unavailable.
func (s *OwnerAccountService) UpdateAccountStatus(
	ctx context.Context,
	accountID, tenantID, updatedBy sharedDomain.ID,
	newStatus domain.OwnerAccountStatus,
	reason string,
) error {
	// Driver-free (pgx cluster): read-modify-write now runs on the TxManager
	// (WithinTenantTx). The account is re-fetched with a SELECT ... FOR UPDATE row
	// lock inside the tx (GetByIDForUpdate) — a strengthening over the GORM path's
	// plain unlocked read — then the exact status transition + outbox event are
	// preserved.
	return s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		account, err := s.pgxWriter.GetByIDForUpdate(txCtx, accountID, tenantID)
		if err != nil {
			return fmt.Errorf("failed to load owner account for status update: %w", err)
		}

		if err := account.UpdateStatus(newStatus, reason); err != nil {
			return fmt.Errorf("invalid status transition: %w", err)
		}

		if err := s.pgxWriter.UpdateCtx(txCtx, account); err != nil {
			return fmt.Errorf("failed to persist owner account status: %w", err)
		}

		for _, event := range account.GetEvents() {
			if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
				return fmt.Errorf("failed to save status-change event to outbox: %w", err)
			}
		}

		return nil
	})
}

// ReopenAccount transitions a closed owner account back to active. It is used by
// the legacy-import PostProcess reconciliation sweep (Bug E) and by EnsureAccount
// when an owner's engagement activates; it must not be used for arbitrary status
// changes. It calls the dedicated domain
// Reopen method which enforces the closed-only precondition.
func (s *OwnerAccountService) ReopenAccount(
	ctx context.Context,
	accountID, tenantID sharedDomain.ID,
	reason string,
) error {
	// Driver-free (pgx cluster): read-modify-write now runs on the TxManager
	// (WithinTenantTx), with a row-locked in-tx re-fetch (GetByIDForUpdate). The
	// closed-only Reopen precondition + outbox event are preserved exactly.
	return s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		account, err := s.pgxWriter.GetByIDForUpdate(txCtx, accountID, tenantID)
		if err != nil {
			return fmt.Errorf("failed to load owner account for reopen: %w", err)
		}

		if err := account.Reopen(reason); err != nil {
			return fmt.Errorf("cannot reopen owner account: %w", err)
		}

		if err := s.pgxWriter.UpdateCtx(txCtx, account); err != nil {
			return fmt.Errorf("failed to persist reopened owner account: %w", err)
		}

		for _, event := range account.GetEvents() {
			if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
				return fmt.Errorf("failed to save reopen event to outbox: %w", err)
			}
		}

		return nil
	})
}

// HasNoManagedProperties returns true when all three conditions hold simultaneously:
//  1. The owner has zero property ownerships recorded in the owner module.
//  2. The owner has zero engagements (active or otherwise) in the engagement module.
//  3. The owner's ledger account has zero ledger entries.
//
// Any count > 0 in any of the three dimensions returns false.
//
// This helper is consumed by P7's owner-list "no portfolio" badge. It is safe to
// call even when the optional repos are not wired (returns false with a warning log
// so the badge is conservatively hidden rather than incorrectly shown).
//
// Signature is additive — the method did not exist before P2.
func (s *OwnerAccountService) HasNoManagedProperties(ctx context.Context, ownerID, tenantID sharedDomain.ID) (bool, error) {
	// ---- 1. Property ownerships ----
	if s.ownerRepo == nil {
		s.logger.Warn("HasNoManagedProperties: ownerRepo not wired — returning false (conservative)",
			sharedDomain.Field{Key: "owner_id", Value: ownerID},
		)
		return false, nil
	}
	ownerships, err := s.ownerRepo.GetPropertyOwnerships(ctx, tenantID, ownerID)
	if err != nil {
		return false, fmt.Errorf("HasNoManagedProperties: failed to count property ownerships: %w", err)
	}
	if len(ownerships) > 0 {
		return false, nil
	}

	// ---- 2. Engagement count ----
	if s.engagementRepo == nil {
		s.logger.Warn("HasNoManagedProperties: engagementRepo not wired — returning false (conservative)",
			sharedDomain.Field{Key: "owner_id", Value: ownerID},
		)
		return false, nil
	}
	engagements, err := s.engagementRepo.FindByOwnerID(ctx, ownerID, tenantID)
	if err != nil {
		return false, fmt.Errorf("HasNoManagedProperties: failed to count engagements: %w", err)
	}
	if len(engagements) > 0 {
		return false, nil
	}

	// ---- 3. Ledger entries ----
	ownerAccount, err := s.ownerAccountRepo.GetByOwnerID(ctx, ownerID, tenantID)
	if err != nil {
		// If there is no owner account at all, there can be no ledger entries.
		// This is not an error condition for HasNoManagedProperties.
		return true, nil
	}
	_, entryCount, err := s.ledgerRepo.GetEntries(ctx, ownerAccount.GetID(), tenantID, 1, 0)
	if err != nil {
		return false, fmt.Errorf("HasNoManagedProperties: failed to count ledger entries: %w", err)
	}
	if entryCount > 0 {
		return false, nil
	}

	return true, nil
}

// GetOwnerLifecycle projects the owner's relationship lifecycle
// (draft/active/dormant/inactive) from their engagement portfolio — the single
// source of truth shared with the dashboard "active owners" KPI, so the two
// cannot disagree (see the 92-vs-91 drift in the status-model design note).
// Nil-safe: an unwired engagement repo yields OwnerLifecycleDraft (no evidence
// of an active relationship).
func (s *OwnerAccountService) GetOwnerLifecycle(ctx context.Context, ownerID, tenantID sharedDomain.ID) (domain.OwnerLifecycle, error) {
	if s.engagementRepo == nil {
		return domain.OwnerLifecycleDraft, nil
	}
	engagements, err := s.engagementRepo.FindByOwnerID(ctx, ownerID, tenantID)
	if err != nil {
		return "", fmt.Errorf("GetOwnerLifecycle: failed to load engagements: %w", err)
	}
	var counts domain.EngagementPortfolioCounts
	for _, e := range engagements {
		switch e.Status {
		case engagementDomain.EngagementStatusActive:
			counts.Active++
		case engagementDomain.EngagementStatusPaused:
			counts.Paused++
		case engagementDomain.EngagementStatusDraft:
			counts.Draft++
		case engagementDomain.EngagementStatusClosed:
			counts.Closed++
		}
	}
	return domain.ProjectOwnerLifecycle(counts), nil
}

// TenantOwner names an owner within their agency.
type TenantOwner struct {
	TenantID sharedDomain.ID
	OwnerID  sharedDomain.ID
}

// OwnersWithoutAccountLister lists owners with an active engagement and no open
// ledger account, across agencies.
type OwnersWithoutAccountLister interface {
	OwnersWithoutAccount(ctx context.Context, limit int) ([]TenantOwner, error)
}

// OpenMissingAccounts opens the ledger account of every owner who has an active
// engagement and none (owners created in the app before an engagement activation
// opened their account). It runs at startup, is idempotent, and returns how many it
// opened; an owner whose account cannot be opened is logged and skipped.
func (s *OwnerAccountService) OpenMissingAccounts(ctx context.Context, lister OwnersWithoutAccountLister) (int, error) {
	const page = 200
	opened := 0
	seen := map[TenantOwner]bool{}
	for {
		owners, err := lister.OwnersWithoutAccount(ctx, page)
		if err != nil {
			return opened, err
		}
		progress := false
		for _, o := range owners {
			if seen[o] {
				continue // failed earlier in this pass
			}
			seen[o] = true
			progress = true
			if _, created, err := s.EnsureAccount(ctx, o.OwnerID, o.TenantID, o.TenantID, "owner with an active engagement had no account"); err != nil {
				s.logger.Warn("could not open a missing owner account",
					sharedDomain.Field{Key: "tenant_id", Value: o.TenantID.String()},
					sharedDomain.Field{Key: "owner_id", Value: o.OwnerID.String()},
					sharedDomain.Field{Key: "error", Value: err.Error()})
			} else if created {
				opened++
			}
		}
		if len(owners) < page || !progress {
			return opened, nil
		}
	}
}
