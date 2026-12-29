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

// agencyAccountTxWriter is the service-local, driver-free (ctx-only) write port
// AgencyAccountService runs its pgx unit-of-work on. Its methods enlist in the
// caller's transaction via the ctx (see database.InTenantTx in the concrete
// repo), so no pgx.Tx appears here — keeping this service free of any
// persistence driver. Implemented by the concrete
// *repositories.AgencyAccountRepository (agency_account_pgx_writer.go).
//
// The colliding names (GetOrCreate/Update/Create) carry a Ctx suffix because the
// concrete repo still exposes GORM twins under those bare names for the
// GORM-transaction callers (LedgerService / LedgerAdjustmentService); see the
// naming note in agency_account_pgx_writer.go.
type agencyAccountTxWriter interface {
	GetOrCreateCtx(ctx context.Context, tenantID, createdBy sharedDomain.ID, currency string) (*domain.AgencyAccount, error)
	GetByIDForUpdate(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.AgencyAccount, error)
	UpdateCtx(ctx context.Context, a *domain.AgencyAccount) error
	// CreateCashIfAbsentCtx inserts inside a savepoint, swallowing the
	// (tenant_id, kind) unique violation as an idempotent no-op and reporting
	// whether the row was actually created.
	CreateCashIfAbsentCtx(ctx context.Context, a *domain.AgencyAccount) (bool, error)
}

// agencyTransactionCreator is the driver-free port over TransactionService the
// Alt-B writers use to post their ledger transaction inside the unit-of-work.
// CreateTransactionCtx resolves the open tx from the ctx, so no pgx.Tx leaks
// into this service. Satisfied structurally by *TransactionService.
type agencyTransactionCreator interface {
	CreateTransactionCtx(ctx context.Context, req CreateTransactionRequest, tenantID, createdBy sharedDomain.ID) (*domain.Transaction, error)
}

// agencyLedgerProjector is the driver-free port over LedgerProjector the Alt-B
// writers use for inline ledger projection inside the unit-of-work.
// ProjectInlineCtx resolves the open tx from the ctx. Satisfied structurally by
// *events.LedgerProjector. (Kept separate from the shared LedgerInlineProjector,
// which owner/renter still need in its OnTx form.)
type agencyLedgerProjector interface {
	ProjectInlineCtx(ctx context.Context, transaction *domain.Transaction) error
}

// AgencyAccountService handles agency account operations.
type AgencyAccountService struct {
	agencyAccountRepo domain.AgencyAccountRepository
	ledgerRepo        domain.LedgerRepository
	eventBus          sharedDomain.EventBus
	logger            sharedDomain.Logger
	outboxStore       outbox.Writer

	// Wave 5 Alt-B pipeline (P4.12 PostIncome / P4.13 PostExpense). The Alt-B path
	// is the only path — PostIncome / PostExpense fail loud when these are nil.
	transactionService agencyTransactionCreator // nil-safe
	ledgerProjector    agencyLedgerProjector    // nil-safe

	// Driver-free unit-of-work (Phase B): the flipped account methods
	// (GetOrCreateAccount / EnsureAccountsProvisioned) and the Alt-B writers run
	// on tx + pgxWriter. Wired via WithTxManager + WithAgencyAccountPgxWriter; a
	// nil writer/manager makes those methods fail closed.
	tx        persistence.TxManager
	pgxWriter agencyAccountTxWriter

	// tenantCurrency resolves the agency's currency for an account opened on first use.
	tenantCurrency TenantCurrencyResolver

	// M2: per-bucket balance projection (cash / commission / deposit_liability).
	// When wired, GetStats reads NetBalance (commission) and TrustCash (cash)
	// from the ledger projection instead of the per-kind row scalars — the
	// source of truth once the three agency rows collapse to one. Nil-safe:
	// GetStats falls back to the scalar balances when unset.
	bucketReader agencyBucketBalanceReader
}

// agencyBucketBalanceReader projects a tenant's agency balances per bucket from
// the ledger. Implemented by *repositories.AgencyBucketBalanceReader.
type agencyBucketBalanceReader interface {
	BucketBalances(ctx context.Context, tenantID sharedDomain.ID, currency string) (domain.AgencyBalances, error)
	TrustTotals(ctx context.Context, tenantID sharedDomain.ID) (domain.AgencyTrustTotals, error)
}

// WithBucketBalanceReader wires the M2 per-bucket projection reader used by
// GetStats. Returns the receiver for chaining.
func (s *AgencyAccountService) WithBucketBalanceReader(r agencyBucketBalanceReader) *AgencyAccountService {
	s.bucketReader = r
	return s
}

// WithAgencyAccountPgxWriter wires the ctx-only agency-account write port.
// Returns the receiver for chaining. Required (with WithTxManager) for the
// driver-free write paths.
func (s *AgencyAccountService) WithAgencyAccountPgxWriter(w agencyAccountTxWriter) *AgencyAccountService {
	s.pgxWriter = w
	return s
}

// WithTenantCurrency wires the agency currency resolver: the agency account is
// opened in the agency's currency. Returns the receiver for chaining.
func (s *AgencyAccountService) WithTenantCurrency(r TenantCurrencyResolver) *AgencyAccountService {
	s.tenantCurrency = r
	return s
}

// WithTxManager wires the driver-agnostic unit-of-work the multi-step account
// methods (EnsureAccountsProvisioned, PostIncome, PostExpense) run on. Returns
// the receiver for chaining.
func (s *AgencyAccountService) WithTxManager(tx persistence.TxManager) *AgencyAccountService {
	s.tx = tx
	return s
}

// NewAgencyAccountService creates a new agency account service.
func NewAgencyAccountService(
	agencyAccountRepo domain.AgencyAccountRepository,
	ledgerRepo domain.LedgerRepository,
	eventBus sharedDomain.EventBus,
	logger sharedDomain.Logger,
	outboxStore outbox.Writer,
) *AgencyAccountService {
	return &AgencyAccountService{
		agencyAccountRepo: agencyAccountRepo,
		ledgerRepo:        ledgerRepo,
		eventBus:          eventBus,
		logger:            logger,
		outboxStore:       outboxStore,
	}
}

// AgencyAccountResponse is the service response for an agency account.
type AgencyAccountResponse struct {
	Account *domain.AgencyAccount `json:"account"`
}

// AgencyStatsResponse contains summary statistics for the agency account.
type AgencyStatsResponse struct {
	Account     *domain.AgencyAccount `json:"account"`
	NetBalance  sharedDomain.Money    `json:"net_balance"`
	MTDIncome   sharedDomain.Money    `json:"mtd_income"`
	MTDExpenses sharedDomain.Money    `json:"mtd_expenses"`
	// TrustCash is the balance of the agency CASH account (AgencyAccount
	// kind=cash) — client money the agency holds = collections − disbursements
	// (Model B). Distinct from NetBalance, which is the commission/P&L position.
	// A negative value is a data-integrity signal (disbursed more than collected
	// in the recorded data), not an error.
	TrustCash sharedDomain.Money `json:"trust_cash"`
	// TrustBreakdown explains TrustCash: where the cash came from and who it is
	// held for. Absent when the bucket projection is not wired or fails.
	TrustBreakdown *AgencyTrustBreakdown `json:"trust_breakdown,omitempty"`
}

// AgencyTrustBreakdown explains the trust cash held, to date.
//
//	Collected - PaidToOwners - OtherPaidOut = trust cash
//	OwnersInCredit + OwnersOwing + AgencyEarnings + RenterCredit + DepositsHeld
//	  + OtherHeld - OwnerOpeningBalances + Unexplained = trust cash
//
// Owner opening balances are owed to owners from before the import, with no cash
// behind them in the ledger, so they are taken back out. Unexplained is zero
// when the ledger balances.
type AgencyTrustBreakdown struct {
	Collected            sharedDomain.Money `json:"collected"`
	PaidToOwners         sharedDomain.Money `json:"paid_to_owners"`
	OtherPaidOut         sharedDomain.Money `json:"other_paid_out"`
	OwnersInCredit       sharedDomain.Money `json:"owners_in_credit"`
	OwnersOwing          sharedDomain.Money `json:"owners_owing"`
	AgencyEarnings       sharedDomain.Money `json:"agency_earnings"`
	RenterCredit         sharedDomain.Money `json:"renter_credit"`
	DepositsHeld         sharedDomain.Money `json:"deposits_held"`
	OtherHeld            sharedDomain.Money `json:"other_held"`
	OwnerOpeningBalances sharedDomain.Money `json:"owner_opening_balances"`
	// LentToOwners is trust cash advanced to owners, not yet recovered.
	LentToOwners sharedDomain.Money `json:"lent_to_owners"`
	// UnderReview is trust cash paid on lines that are not placed yet.
	UnderReview sharedDomain.Money `json:"under_review"`
	Unexplained sharedDomain.Money `json:"unexplained"`
}

// newAgencyTrustBreakdown combines the bucket balances and the to-date totals.
func newAgencyTrustBreakdown(bal domain.AgencyBalances, t domain.AgencyTrustTotals, currency string) *AgencyTrustBreakdown {
	m := func(v int64) sharedDomain.Money { return sharedDomain.NewMoneyFromMinorUnits(v, currency) }
	// Cash lent to owners and cash paid on lines under review left the till but
	// are still trust money, so they reduce what the cash must cover.
	heldFor := t.OwnersInCredit + t.OwnersOwing + bal.Commission.Amount + bal.RenterCredit.Amount +
		bal.DepositLiability.Amount + bal.Other.Amount - t.OwnerOpeningBalances -
		bal.OwnerAdvances.Amount - bal.UnderReview.Amount
	return &AgencyTrustBreakdown{
		Collected:            m(t.Collected),
		PaidToOwners:         m(t.PaidToOwners),
		OtherPaidOut:         m(t.OtherPaidOut),
		OwnersInCredit:       m(t.OwnersInCredit),
		OwnersOwing:          m(t.OwnersOwing),
		AgencyEarnings:       bal.Commission,
		RenterCredit:         bal.RenterCredit,
		DepositsHeld:         bal.DepositLiability,
		OtherHeld:            bal.Other,
		OwnerOpeningBalances: m(t.OwnerOpeningBalances),
		LentToOwners:         bal.OwnerAdvances,
		UnderReview:          bal.UnderReview,
		Unexplained:          m(bal.Cash.Amount - heldFor),
	}
}

// WithAltBPipeline wires the Alt-B TransactionService + LedgerProjector for
// PostIncome (P4.12) and PostExpense (P4.13). It is a no-op when s is nil.
func (s *AgencyAccountService) WithAltBPipeline(
	svc agencyTransactionCreator,
	projector agencyLedgerProjector,
) {
	if s == nil {
		return
	}
	if svc != nil && projector != nil {
		s.transactionService = svc
		s.ledgerProjector = projector
	}
}

// GetOrCreateAccount retrieves or creates the commission_revenue agency account
// for a tenant.  It does NOT create the cash account — call
// EnsureAccountsProvisioned to guarantee both kinds exist.
func (s *AgencyAccountService) GetOrCreateAccount(ctx context.Context, tenantID, userID sharedDomain.ID) (*AgencyAccountResponse, error) {
	s.logger.Info("Getting or creating agency account",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
	)

	// Driver-free: the get-or-create runs on pgx through the ctx-only writer,
	// whose own savepoint-based race guard mirrors the GORM GetOrCreate. A single
	// self-contained operation, so it opens its own tenant-scoped tx (no
	// WithinTenantTx wrapper needed).
	account, err := s.pgxWriter.GetOrCreateCtx(ctx, tenantID, userID, currencyFor(ctx, s.tenantCurrency, tenantID, ""))
	if err != nil {
		return nil, fmt.Errorf("failed to get or create agency account: %w", err)
	}

	return &AgencyAccountResponse{Account: account}, nil
}

// EnsureAccountsProvisioned creates both the commission_revenue and cash
// agency accounts for a tenant when they do not yet exist.  It is idempotent:
// calling it multiple times for the same tenant is safe (existing rows are
// left unchanged).  This should be called from the tenant-onboarding path so
// that every new tenant starts with both account kinds available.
func (s *AgencyAccountService) EnsureAccountsProvisioned(ctx context.Context, tenantID, userID sharedDomain.ID, currency string) error {
	s.logger.Info("Ensuring agency accounts are provisioned",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
	)

	currency = currencyFor(ctx, s.tenantCurrency, tenantID, currency)

	// Driver-free: provisioning runs on the TxManager unit-of-work. The
	// commission_revenue row uses GetOrCreateCtx (idempotent by design). The cash
	// row is inserted via CreateCashIfAbsentCtx, which contains the
	// (tenant_id, kind) unique violation in a savepoint and treats it as an
	// idempotent no-op — replacing the GORM path's FindByTenantAndKind
	// check-then-create. Outbox events + the log line fire only when the cash row
	// is actually created, matching the GORM behaviour.
	return s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		// M2: a tenant has ONE agency account (the commission_revenue row is the
		// canonical aggregate). Cash and deposit_liability are no longer separate
		// rows — they are buckets on the ledger legs. Existing tenants keep their
		// extra rows until the M2 collapse migration removes them; new tenants get
		// exactly one row here.
		if _, err := s.pgxWriter.GetOrCreateCtx(txCtx, tenantID, userID, currency); err != nil {
			return fmt.Errorf("failed to provision agency account: %w", err)
		}
		return nil
	})
}

// (M2) provisionKindIfAbsent and the per-kind cash/deposit provisioning were
// removed: a tenant now has a single agency account; cash and deposit_liability
// are buckets on the ledger legs, not separate rows.

// GetAccount retrieves the agency account by ID.
func (s *AgencyAccountService) GetAccount(ctx context.Context, id, tenantID sharedDomain.ID) (*AgencyAccountResponse, error) {
	account, err := s.agencyAccountRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	return &AgencyAccountResponse{Account: account}, nil
}

// PostIncomeRequest represents a request to post income to the agency account.
type PostIncomeRequest struct {
	Amount      sharedDomain.Money `json:"amount"`
	Category    string             `json:"category"`
	Description string             `json:"description"`
	OccurredAt  time.Time          `json:"occurred_at"`
	PropertyID  *sharedDomain.ID   `json:"property_id,omitempty"`
	SourceType  string             `json:"source_type,omitempty"`
	SourceID    *sharedDomain.ID   `json:"source_id,omitempty"`
	Notes       string             `json:"notes,omitempty"`
	// Optional: link to the same transaction as a double/triple-entry
	TransactionID           *sharedDomain.ID    `json:"transaction_id,omitempty"`
	CounterpartyAccountID   *sharedDomain.ID    `json:"counterparty_account_id,omitempty"`
	CounterpartyAccountType *domain.AccountType `json:"counterparty_account_type,omitempty"`
	EngagementID            *sharedDomain.ID    `json:"engagement_id,omitempty"`
}

// PostIncome posts an income entry to the agency account.
//
// The write routes through TransactionService.CreateTransactionInTx (category:
// agency_commission_earned) + LedgerProjector.ProjectInline in the same DB
// transaction (sync-projection mode) — the only path; fails loud if unwired.
func (s *AgencyAccountService) PostIncome(ctx context.Context, req PostIncomeRequest, tenantID, postedBy sharedDomain.ID) (*domain.LedgerEntry, error) {
	s.logger.Info("Posting income to agency account",
		sharedDomain.Field{Key: "amount", Value: req.Amount},
		sharedDomain.Field{Key: "category", Value: req.Category},
	)

	if s.transactionService == nil || s.ledgerProjector == nil {
		return nil, sharedDomain.NewDomainError("ledger_pipeline_unwired",
			"Alt-B ledger pipeline is not wired (transaction service or projector is nil)")
	}
	return s.postIncomeAltB(ctx, req, tenantID, postedBy)
}

// PostExpenseRequest represents a request to post an expense to the agency account.
type PostExpenseRequest struct {
	Amount      sharedDomain.Money `json:"amount"`
	Category    string             `json:"category"`
	Description string             `json:"description"`
	OccurredAt  time.Time          `json:"occurred_at"`
	PropertyID  *sharedDomain.ID   `json:"property_id,omitempty"`
	SourceType  string             `json:"source_type,omitempty"`
	SourceID    *sharedDomain.ID   `json:"source_id,omitempty"`
	Notes       string             `json:"notes,omitempty"`
}

// PostExpense posts an expense entry to the agency account.
//
// The write routes through TransactionService.CreateTransactionInTx (category:
// vendor_payment, source_type: "agency_expense") + LedgerProjector.ProjectInline —
// the only path; fails loud if unwired. The projector's default vendor_payment
// accrual shape applies: debit expense_account / credit vendor_account.
func (s *AgencyAccountService) PostExpense(ctx context.Context, req PostExpenseRequest, tenantID, postedBy sharedDomain.ID) (*domain.LedgerEntry, error) {
	s.logger.Info("Posting expense to agency account",
		sharedDomain.Field{Key: "amount", Value: req.Amount},
		sharedDomain.Field{Key: "category", Value: req.Category},
	)

	if s.transactionService == nil || s.ledgerProjector == nil {
		return nil, sharedDomain.NewDomainError("ledger_pipeline_unwired",
			"Alt-B ledger pipeline is not wired (transaction service or projector is nil)")
	}
	return s.postExpenseAltB(ctx, req, tenantID, postedBy)
}

// GetLedgerEntries retrieves paginated ledger entries for the agency account.
func (s *AgencyAccountService) GetLedgerEntries(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	account, err := s.agencyAccountRepo.GetByTenantID(ctx, tenantID)
	if err != nil {
		// If no agency account exists yet, return empty results
		if _, ok := err.(*sharedDomain.NotFoundError); ok {
			return []*domain.LedgerEntry{}, 0, nil
		}
		return nil, 0, err
	}
	return s.ledgerRepo.GetEntries(ctx, account.GetID(), tenantID, limit, offset)
}

// GetLedgerEntriesFiltered retrieves paginated, multi-dimensionally filtered ledger entries
// for the agency account (P10). All filter dimensions are optional and AND-ed.
func (s *AgencyAccountService) GetLedgerEntriesFiltered(ctx context.Context, tenantID sharedDomain.ID, filters domain.LedgerEntryFilters, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	account, err := s.agencyAccountRepo.GetByTenantID(ctx, tenantID)
	if err != nil {
		if _, ok := err.(*sharedDomain.NotFoundError); ok {
			return []*domain.LedgerEntry{}, 0, nil
		}
		return nil, 0, err
	}
	return s.ledgerRepo.GetEntriesFiltered(ctx, account.GetID(), tenantID, filters, limit, offset)
}

// GetLedgerEntriesByDateRange retrieves ledger entries within a date range.
func (s *AgencyAccountService) GetLedgerEntriesByDateRange(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	account, err := s.agencyAccountRepo.GetByTenantID(ctx, tenantID)
	if err != nil {
		return nil, 0, err
	}
	return s.ledgerRepo.GetEntriesByDateRange(ctx, account.GetID(), tenantID, from, to, limit, offset)
}

// GetStats retrieves summary statistics for the agency account.
func (s *AgencyAccountService) GetStats(ctx context.Context, tenantID sharedDomain.ID) (*AgencyStatsResponse, error) {
	account, err := s.agencyAccountRepo.GetByTenantID(ctx, tenantID)
	if err != nil {
		// If no account yet, return zero stats
		if _, ok := err.(*sharedDomain.NotFoundError); ok {
			zeroCurrency := currencyFor(ctx, s.tenantCurrency, tenantID, "")
			if zeroCurrency == "" {
				zeroCurrency = "XOF"
			}
			return &AgencyStatsResponse{
				NetBalance:  sharedDomain.NewMoneyFromMinorUnits(0, zeroCurrency),
				MTDIncome:   sharedDomain.NewMoneyFromMinorUnits(0, zeroCurrency),
				MTDExpenses: sharedDomain.NewMoneyFromMinorUnits(0, zeroCurrency),
				TrustCash:   sharedDomain.NewMoneyFromMinorUnits(0, zeroCurrency),
			}, nil
		}
		return nil, err
	}

	// Calculate MTD income and expenses from ledger entries
	now := time.Now().UTC()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)

	entries, _, err := s.ledgerRepo.GetEntriesByDateRange(ctx, account.GetID(), tenantID, monthStart, now, 10000, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get MTD entries: %w", err)
	}

	mtdIncome := int64(0)
	mtdExpenses := int64(0)
	currency := account.Currency

	for _, e := range entries {
		if e.Amount.Amount > 0 {
			mtdIncome += e.Amount.Amount
		} else {
			mtdExpenses += -e.Amount.Amount // Store as positive for display
		}
	}

	// Model B: NetBalance is the commission/P&L position; TrustCash is the
	// client cash held. M2 reads both from the per-bucket ledger projection (the
	// source of truth once the three agency rows collapse to one). When the
	// projection reader is not wired, fall back to the legacy per-kind scalars:
	// NetBalance = the (commission_revenue) row balance, TrustCash = the cash row.
	netBalance := account.Balance
	trustCash := sharedDomain.NewMoneyFromMinorUnits(0, currency)
	var breakdown *AgencyTrustBreakdown
	if s.bucketReader != nil {
		if bal, bErr := s.bucketReader.BucketBalances(ctx, tenantID, currency); bErr == nil {
			netBalance = bal.Commission
			trustCash = bal.Cash
			if totals, tErr := s.bucketReader.TrustTotals(ctx, tenantID); tErr == nil {
				breakdown = newAgencyTrustBreakdown(bal, totals, currency)
			} else {
				s.logger.Warn("GetStats: trust totals failed, leaving out the trust breakdown",
					sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
					sharedDomain.Field{Key: "error", Value: tErr.Error()})
			}
		} else {
			s.logger.Warn("GetStats: bucket projection failed, falling back to scalar balances",
				sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
				sharedDomain.Field{Key: "error", Value: bErr.Error()})
		}
	} else if cashAcct, cashErr := s.agencyAccountRepo.FindByTenantAndKind(ctx, tenantID, domain.AgencyAccountKindCash); cashErr == nil && cashAcct != nil {
		trustCash = cashAcct.Balance
	}

	return &AgencyStatsResponse{
		Account:        account,
		NetBalance:     netBalance,
		MTDIncome:      sharedDomain.NewMoneyFromMinorUnits(mtdIncome, currency),
		MTDExpenses:    sharedDomain.NewMoneyFromMinorUnits(mtdExpenses, currency),
		TrustCash:      trustCash,
		TrustBreakdown: breakdown,
	}, nil
}
