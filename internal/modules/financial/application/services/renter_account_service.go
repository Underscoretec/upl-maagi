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

// renterAccountTxWriter is the service-local, driver-free (ctx-only) write port
// RenterAccountService runs its pgx unit-of-work on. Its methods enlist in the
// caller's transaction via the ctx (see database.InTenantTx in the concrete
// repo), so no pgx.Tx appears here — keeping this service free of any
// persistence driver. Implemented by the concrete
// *repositories.RenterAccountRepository (renter_account_pgx_writer.go).
//
// The colliding names (Create/Update) carry a Ctx suffix because the concrete
// repo still exposes GORM domain-interface twins under those bare names for the
// GORM-transaction callers; see the naming note in renter_account_pgx_writer.go.
// GetByIDForUpdate has no GORM twin so it keeps the bare name.
type renterAccountTxWriter interface {
	CreateCtx(ctx context.Context, a *domain.RenterAccount) error
	GetByIDForUpdate(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.RenterAccount, error)
	UpdateCtx(ctx context.Context, a *domain.RenterAccount) error
}

// renterTransactionCreator is the driver-free port over TransactionService the
// Alt-B writers use to post their ledger transaction inside the unit-of-work.
// CreateTransactionCtx resolves the open tx from the ctx, so no pgx.Tx leaks
// into this service. Satisfied structurally by *TransactionService.
type renterTransactionCreator interface {
	CreateTransactionCtx(ctx context.Context, req CreateTransactionRequest, tenantID, createdBy sharedDomain.ID) (*domain.Transaction, error)
}

// renterLedgerProjector is the driver-free port over LedgerProjector the Alt-B
// writers use for inline ledger projection inside the unit-of-work.
// ProjectInlineCtx resolves the open tx from the ctx. Satisfied structurally by
// *events.LedgerProjector. (Kept separate from the shared LedgerInlineProjector,
// which owner/ledger still need in its OnTx form.)
type renterLedgerProjector interface {
	ProjectInlineCtx(ctx context.Context, transaction *domain.Transaction) error
}

// ownerAccountReader is the narrow read port the deposit-application settlement
// (processSettlementAltB, Increment 2) uses to resolve the owner account for a
// renter's lease — both to recognise the management-agreement commission rate on
// the settled arrears and to stamp the owner ACCOUNT id into the transaction
// metadata so the projector can route the owner leg. nil-safe: when unwired,
// commission falls back to 0 and no owner/commission legs are posted (fail-open
// on recognition, never on the balance). Satisfied by
// *repositories.OwnerAccountRepository.
type ownerAccountReader interface {
	GetByOwnerID(ctx context.Context, ownerID, tenantID sharedDomain.ID) (*domain.OwnerAccount, error)
}

// leaseBillingModeResolver is the narrow port over the pgx LeaseBillingModeReader
// used to copy a lease's billing_mode onto a new renter account. It replaces the
// former raw GORM read of rental.leases.billing_mode, keeping this service
// driver-free. Satisfied by *repositories.LeaseBillingModeReader.
type leaseBillingModeResolver interface {
	BillingModeForLease(ctx context.Context, leaseID, tenantID sharedDomain.ID) (string, error)
}

// renterLanguageResolver is the narrow port over the pgx RenterLanguageReader
// used to pick an i18n language for settlement/refund descriptions. It replaces
// the former raw GORM cross-schema reads, keeping this service driver-free.
// Satisfied by *repositories.RenterLanguageReader.
type renterLanguageResolver interface {
	LanguageForRenter(ctx context.Context, renterID, tenantID sharedDomain.ID) (string, error)
	LanguageForAccount(ctx context.Context, accountID, tenantID sharedDomain.ID) (string, error)
}

// settlementPolicyResolver resolves the effective per-tenant SettlementPolicy
// (L0 platform default merged with the tenant's organizations.settings override).
// nil-safe: a nil resolver (or any error) yields domain.DefaultSettlementPolicy(),
// so the AGIRE default behaviour is preserved when unwired. Satisfied by
// *SettlementPolicyResolver.
type settlementPolicyResolver interface {
	SettlementPolicyForTenant(ctx context.Context, tenantID sharedDomain.ID) (domain.SettlementPolicy, error)
}

// RenterAccountService handles renter account operations.
type RenterAccountService struct {
	renterAccountRepo domain.RenterAccountRepository
	ledgerRepo        domain.LedgerRepository
	eventBus          sharedDomain.EventBus
	logger            sharedDomain.Logger
	outboxStore       outbox.Writer

	// settlementPolicy resolves the per-tenant move-out settlement policy
	// (commission-on-arrears, deposit-application priority). nil → AGIRE default.
	settlementPolicy settlementPolicyResolver

	// Wave 5 Alt-B pipeline (P4.10 / P4.11). The Alt-B path is the only path —
	// ProcessSettlement / RecordRefund fail loud when these are nil.
	transactionService renterTransactionCreator // nil-safe
	ledgerProjector    renterLedgerProjector    // nil-safe

	// Driver-free unit-of-work (pgx cluster): the flipped account methods
	// (CreateRenterAccount, InitiateSettlement, CompleteSettlement,
	// WriteOffAccount, EscalateToCollections, EnsureRenterAccount's billing-mode
	// flip) and the Alt-B writers run on tx + pgxWriter. Wired via
	// WithRenterAccountPgxWriter + WithTxManager; a nil writer/manager makes those
	// methods fail closed.
	tx        persistence.TxManager
	pgxWriter renterAccountTxWriter

	// Cross-schema readers (pgx). nil-safe: a nil billingModeReader resolves to
	// BillingModeSchedule (the safe default); a nil langReader resolves to "" so
	// i18n falls back — both matching the prior GORM reads' miss/error behaviour.
	billingModeReader leaseBillingModeResolver
	langReader        renterLanguageResolver

	// ownerReader resolves the owner account (commission rate + owner account id)
	// for the deposit-application settlement. nil-safe (see ownerAccountReader).
	ownerReader ownerAccountReader

	// commissionResolver, when wired, lets an authored commission_rules row drive
	// the arrears commission (% or fixed, incl. overrides) instead of the owner-
	// account rate. Strangler-safe: nil, or no rule for the chain, keeps the legacy
	// rate path. See commission-resolution.md §14.
	commissionResolver *CommissionResolver
}

// WithOwnerAccountReader wires the owner-account read port used by the
// deposit-application settlement to resolve the owner account (commission rate +
// owner account id). Returns the receiver for chaining. Optional — nil-safe.
func (s *RenterAccountService) WithOwnerAccountReader(r ownerAccountReader) *RenterAccountService {
	s.ownerReader = r
	return s
}

// WithCommissionResolver wires the optional commission resolver used by the
// deposit-application settlement's arrears commission. Returns the receiver for
// chaining. nil-safe — unset keeps the legacy owner-account-rate path.
func (s *RenterAccountService) WithCommissionResolver(r *CommissionResolver) *RenterAccountService {
	s.commissionResolver = r
	return s
}

// WithSettlementPolicyResolver wires the per-tenant move-out settlement policy
// resolver (commission-on-arrears, deposit-application priority). Returns the
// receiver for chaining. Optional — nil-safe (unwired → AGIRE default).
func (s *RenterAccountService) WithSettlementPolicyResolver(r settlementPolicyResolver) *RenterAccountService {
	s.settlementPolicy = r
	return s
}

// resolveSettlementPolicy returns the effective policy for the tenant, falling
// back to the AGIRE platform default when the resolver is unwired or errors
// (fail-open on policy; never block the settlement).
func (s *RenterAccountService) resolveSettlementPolicy(ctx context.Context, tenantID sharedDomain.ID) domain.SettlementPolicy {
	if s.settlementPolicy == nil {
		return domain.DefaultSettlementPolicy()
	}
	p, err := s.settlementPolicy.SettlementPolicyForTenant(ctx, tenantID)
	if err != nil {
		if s.logger != nil {
			s.logger.Warn("settlement: failed to resolve tenant settlement policy; using default",
				sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
		return domain.DefaultSettlementPolicy()
	}
	return p.Normalized()
}

// WithRenterAccountPgxWriter wires the ctx-only renter-account write port.
// Returns the receiver for chaining. Required (with WithTxManager) for the
// driver-free write paths.
func (s *RenterAccountService) WithRenterAccountPgxWriter(w renterAccountTxWriter) *RenterAccountService {
	s.pgxWriter = w
	return s
}

// WithTxManager wires the driver-agnostic unit-of-work the flipped account
// methods run on. Returns the receiver for chaining.
func (s *RenterAccountService) WithTxManager(tx persistence.TxManager) *RenterAccountService {
	s.tx = tx
	return s
}

// WithLeaseBillingModeReader wires the pgx lease-billing-mode reader. Returns the
// receiver for chaining.
func (s *RenterAccountService) WithLeaseBillingModeReader(r leaseBillingModeResolver) *RenterAccountService {
	s.billingModeReader = r
	return s
}

// WithRenterLanguageReader wires the pgx renter-language reader. Returns the
// receiver for chaining.
func (s *RenterAccountService) WithRenterLanguageReader(r renterLanguageResolver) *RenterAccountService {
	s.langReader = r
	return s
}

// NewRenterAccountService creates a new renter account service.
func NewRenterAccountService(
	renterAccountRepo domain.RenterAccountRepository,
	ledgerRepo domain.LedgerRepository,
	eventBus sharedDomain.EventBus,
	logger sharedDomain.Logger,
	outboxStore outbox.Writer,
) *RenterAccountService {
	return &RenterAccountService{
		renterAccountRepo: renterAccountRepo,
		ledgerRepo:        ledgerRepo,
		eventBus:          eventBus,
		logger:            logger,
		outboxStore:       outboxStore,
	}
}

// WithAltBPipeline wires the Alt-B TransactionService + LedgerProjector into
// ProcessSettlement (P4.10) and RecordRefund (P4.11).  Flags are independent.
// It is a no-op when s is nil.
func (s *RenterAccountService) WithAltBPipeline(
	svc renterTransactionCreator,
	projector renterLedgerProjector,
) {
	if s == nil {
		return
	}
	if svc != nil && projector != nil {
		s.transactionService = svc
		s.ledgerProjector = projector
	}
}

// CreateRenterAccountRequest represents the request to create a renter account.
type CreateRenterAccountRequest struct {
	RenterID        sharedDomain.ID    `json:"renter_id" binding:"required"`
	LeaseID         sharedDomain.ID    `json:"lease_id" binding:"required"`
	PropertyID      sharedDomain.ID    `json:"property_id" binding:"required"`
	OwnerID         sharedDomain.ID    `json:"owner_id" binding:"required"`
	UnitID          *sharedDomain.ID   `json:"unit_id,omitempty"`
	EngagementID    *sharedDomain.ID   `json:"engagement_id,omitempty"`
	SecurityDeposit sharedDomain.Money `json:"security_deposit"`
	Currency        string             `json:"currency,omitempty"`
	RenterName      string             `json:"renter_name,omitempty"`
	RenterEmail     string             `json:"renter_email,omitempty"`
	RenterPhone     string             `json:"renter_phone,omitempty"`

	// BillingModeHint is an INTERNAL-ONLY override for the account's billing_mode,
	// used by the legacy import where the lease is created in a GORM transaction
	// the pgx billing-mode reader cannot see (so resolveLeaseBillingMode would
	// wrongly fall back to schedule). Deliberately NOT JSON-bound (`json:"-"`) so
	// HTTP clients cannot set it — the anti-spoof property of resolving from the
	// lease row is preserved for every external caller. Honored only when the
	// reader itself resolved to schedule (i.e. couldn't see an invoice lease).
	BillingModeHint string `json:"-"`
}

// RenterAccountResponse is the service response for a renter account.
type RenterAccountResponse struct {
	Account *domain.RenterAccount `json:"account"`
}

// RenterAccountListResponse is the service response for listing renter accounts.
type RenterAccountListResponse struct {
	Accounts []*domain.RenterAccount `json:"accounts"`
	Total    int64                   `json:"total"`
}

// CreateRenterAccount creates a new renter account.
func (s *RenterAccountService) CreateRenterAccount(ctx context.Context, req CreateRenterAccountRequest, tenantID, userID sharedDomain.ID) (*RenterAccountResponse, error) {
	s.logger.Info("Creating renter account",
		sharedDomain.Field{Key: "renter_id", Value: req.RenterID},
		sharedDomain.Field{Key: "lease_id", Value: req.LeaseID},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
	)

	account, err := domain.NewRenterAccount(
		req.RenterID, req.LeaseID, req.PropertyID, req.OwnerID, tenantID, userID,
		req.UnitID, req.SecurityDeposit, req.Currency,
		req.RenterName, req.RenterEmail, req.RenterPhone,
	)
	if err != nil {
		return nil, err
	}

	// Set engagement context if provided
	if req.EngagementID != nil {
		account.EngagementID = req.EngagementID
	}

	// IF-9 — copy the lease's billing_mode onto the account so the ledger
	// feeders can read it locally (no cross-module hop). Resolved here
	// (rather than trusting caller input) so every creation path — the HTTP
	// endpoint, the legacy import processor — gets a value that actually
	// matches the lease row, not a value a client could spoof. Falls back to
	// the safe default (BillingModeSchedule, already set by NewRenterAccount)
	// on any lookup failure.
	//
	// NOTE: this cross-schema read of rental.leases.billing_mode stays OUTSIDE
	// the write tx below (it reads a different schema via its own reader tx); the
	// pgx unit-of-work only persists the renter account + its outbox events.
	account.BillingMode = s.resolveLeaseBillingMode(ctx, req.LeaseID, tenantID)

	// Import path: the lease was created in a GORM tx the pgx reader can't see, so
	// the resolver fell back to schedule. Honor the internal caller's hint in that
	// case only. BillingModeHint is not JSON-bound, so no external caller can reach
	// this — anti-spoof holds for HTTP.
	if req.BillingModeHint != "" && account.BillingMode == domain.BillingModeSchedule {
		if hint := domain.BillingMode(req.BillingModeHint); hint.IsValid() {
			account.BillingMode = hint
		}
	}

	// Driver-free: create + outbox run on the TxManager unit-of-work. Validation
	// and aggregate construction above are unchanged; only the persistence tail
	// is swapped.
	err = s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		if err := s.pgxWriter.CreateCtx(txCtx, account); err != nil {
			return fmt.Errorf("failed to create renter account: %w", err)
		}

		// Save events to outbox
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

	return &RenterAccountResponse{Account: account}, nil
}

// GetRenterAccount retrieves a renter account by ID.
func (s *RenterAccountService) GetRenterAccount(ctx context.Context, id, tenantID sharedDomain.ID) (*RenterAccountResponse, error) {
	account, err := s.renterAccountRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	return &RenterAccountResponse{Account: account}, nil
}

// GetRenterAccountByLease retrieves a renter account by lease ID.
func (s *RenterAccountService) GetRenterAccountByLease(ctx context.Context, leaseID, tenantID sharedDomain.ID) (*RenterAccountResponse, error) {
	account, err := s.renterAccountRepo.GetByLeaseID(ctx, leaseID, tenantID)
	if err != nil {
		return nil, err
	}
	return &RenterAccountResponse{Account: account}, nil
}

// EnsureRenterAccount is an idempotent get-or-create for a lease's renter
// account (IF-11 P1): returns nil if one already exists, otherwise creates it.
// Decouples account creation from the first invoice so any invoice-mode lease —
// including an inherited/mid-lease renter with no billable first invoice — gets
// an account for the ledger charge to post against and for reconciliation.
func (s *RenterAccountService) EnsureRenterAccount(ctx context.Context, req CreateRenterAccountRequest, tenantID, userID sharedDomain.ID) error {
	existing, err := s.GetRenterAccountByLease(ctx, req.LeaseID, tenantID)
	if err == nil && existing != nil && existing.Account != nil {
		// IF-11: an inherited lease's legacy account is schedule-mode. When the
		// lease is converted to invoice billing, flip the account too, else the
		// invoice feeder (InvoiceLedgerPoster) no-ops on its IF-9 gate (which
		// reads the account's denormalized billing_mode) and charges never post.
		acct := existing.Account
		if acct.BillingMode != domain.BillingModeInvoice {
			acct.BillingMode = domain.BillingModeInvoice
			// Driver-free: single-column billing_mode flip persists on the
			// TxManager unit-of-work. The aggregate was already fetched above via
			// GetRenterAccountByLease (there is no by-lease row-locked pgx read),
			// so the fetch is kept and only the write moves onto pgx via UpdateCtx.
			// Still no outbox event — this is a denormalized-column reconciliation,
			// not a domain state change.
			if uErr := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
				return s.pgxWriter.UpdateCtx(txCtx, acct)
			}); uErr != nil {
				return fmt.Errorf("flip renter account for lease %s to invoice billing: %w", req.LeaseID, uErr)
			}
		}
		return nil // exists (now invoice-mode) — idempotent
	}
	if err != nil && !sharedDomain.IsNotFoundError(err) {
		return fmt.Errorf("look up renter account for lease %s: %w", req.LeaseID, err)
	}
	if req.RenterID.IsEmpty() || req.PropertyID.IsEmpty() || req.OwnerID.IsEmpty() {
		return fmt.Errorf("cannot create renter account for lease %s: missing renter (%s), property (%s), or owner (%s)",
			req.LeaseID, req.RenterID, req.PropertyID, req.OwnerID)
	}
	if _, err := s.CreateRenterAccount(ctx, req, tenantID, userID); err != nil {
		return fmt.Errorf("create renter account for lease %s: %w", req.LeaseID, err)
	}
	return nil
}

// ListAllRenterAccounts lists all renter accounts for a tenant.
func (s *RenterAccountService) ListAllRenterAccounts(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) (*RenterAccountListResponse, error) {
	accounts, total, err := s.renterAccountRepo.FindAll(ctx, tenantID, limit, offset)
	if err != nil {
		return nil, err
	}
	return &RenterAccountListResponse{Accounts: accounts, Total: total}, nil
}

// ListRenterAccountsByStatus lists renter accounts by status.
func (s *RenterAccountService) ListRenterAccountsByStatus(ctx context.Context, status domain.RenterAccountStatus, tenantID sharedDomain.ID, limit, offset int) (*RenterAccountListResponse, error) {
	accounts, total, err := s.renterAccountRepo.FindByStatus(ctx, status, tenantID, limit, offset)
	if err != nil {
		return nil, err
	}
	return &RenterAccountListResponse{Accounts: accounts, Total: total}, nil
}

// ListRenterAccountsByProperty lists renter accounts by property.
func (s *RenterAccountService) ListRenterAccountsByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID, limit, offset int) (*RenterAccountListResponse, error) {
	accounts, total, err := s.renterAccountRepo.FindByProperty(ctx, propertyID, tenantID, limit, offset)
	if err != nil {
		return nil, err
	}
	return &RenterAccountListResponse{Accounts: accounts, Total: total}, nil
}

// ListRenterAccountsFiltered lists renter accounts applying the full P10b filter set.
// It delegates directly to RenterAccountRepository.FindFiltered so that all conditional
// JOIN / WHERE clauses live in one place (the repository).
func (s *RenterAccountService) ListRenterAccountsFiltered(ctx context.Context, tenantID sharedDomain.ID, filters domain.RenterAccountFilters, limit, offset int) (*RenterAccountListResponse, error) {
	accounts, total, err := s.renterAccountRepo.FindFiltered(ctx, tenantID, filters, limit, offset)
	if err != nil {
		return nil, err
	}
	return &RenterAccountListResponse{Accounts: accounts, Total: total}, nil
}

// ListInArrears lists renter accounts that are in arrears.
func (s *RenterAccountService) ListInArrears(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) (*RenterAccountListResponse, error) {
	accounts, total, err := s.renterAccountRepo.FindInArrears(ctx, tenantID, limit, offset)
	if err != nil {
		return nil, err
	}
	return &RenterAccountListResponse{Accounts: accounts, Total: total}, nil
}

// ListAwaitingRefund lists renter accounts awaiting refund.
func (s *RenterAccountService) ListAwaitingRefund(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) (*RenterAccountListResponse, error) {
	accounts, total, err := s.renterAccountRepo.FindAwaitingRefund(ctx, tenantID, limit, offset)
	if err != nil {
		return nil, err
	}
	return &RenterAccountListResponse{Accounts: accounts, Total: total}, nil
}

// ListOverdueRefunds lists renter accounts with overdue refunds.
func (s *RenterAccountService) ListOverdueRefunds(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) (*RenterAccountListResponse, error) {
	accounts, total, err := s.renterAccountRepo.FindOverdueRefunds(ctx, tenantID, limit, offset)
	if err != nil {
		return nil, err
	}
	return &RenterAccountListResponse{Accounts: accounts, Total: total}, nil
}

// GetTotalOutstanding gets the total outstanding amount across all renter accounts.
func (s *RenterAccountService) GetTotalOutstanding(ctx context.Context, tenantID sharedDomain.ID) (sharedDomain.Money, error) {
	return s.renterAccountRepo.GetTotalOutstanding(ctx, tenantID)
}

// CountByStatus returns status counts for renter accounts.
func (s *RenterAccountService) CountByStatus(ctx context.Context, tenantID sharedDomain.ID) (map[domain.RenterAccountStatus]int64, error) {
	return s.renterAccountRepo.CountByStatus(ctx, tenantID)
}

// CountAll returns the total number of renter accounts for a tenant.
func (s *RenterAccountService) CountAll(ctx context.Context, tenantID sharedDomain.ID) (int64, error) {
	return s.renterAccountRepo.CountAll(ctx, tenantID)
}

// InitiateSettlement moves a renter account into the settling phase.
func (s *RenterAccountService) InitiateSettlement(ctx context.Context, accountID, tenantID sharedDomain.ID, settlementDueDate time.Time) (*RenterAccountResponse, error) {
	s.logger.Info("Initiating settlement for renter account",
		sharedDomain.Field{Key: "account_id", Value: accountID},
	)

	var account *domain.RenterAccount

	// Phase B (Bundle 5b-2): read-modify-write now runs on pgx with a row-locked
	// in-tx re-fetch (GetByIDForUpdateOnTx); the exact state transition + outbox
	// event are preserved.
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		var err error
		account, err = s.pgxWriter.GetByIDForUpdate(txCtx, accountID, tenantID)
		if err != nil {
			return fmt.Errorf("failed to get renter account: %w", err)
		}

		if err := account.InitiateSettlement(settlementDueDate); err != nil {
			return err
		}

		if err := s.pgxWriter.UpdateCtx(txCtx, account); err != nil {
			return fmt.Errorf("failed to update renter account: %w", err)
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

	return &RenterAccountResponse{Account: account}, nil
}

// CompleteSettlement finalizes a settlement based on the current balance.
func (s *RenterAccountService) CompleteSettlement(ctx context.Context, accountID, tenantID sharedDomain.ID) (*RenterAccountResponse, error) {
	s.logger.Info("Completing settlement for renter account",
		sharedDomain.Field{Key: "account_id", Value: accountID},
	)

	var account *domain.RenterAccount

	// Phase B (Bundle 5b-2): read-modify-write now runs on pgx with a row-locked
	// in-tx re-fetch (GetByIDForUpdateOnTx); the exact state transition + outbox
	// event are preserved.
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		var err error
		account, err = s.pgxWriter.GetByIDForUpdate(txCtx, accountID, tenantID)
		if err != nil {
			return fmt.Errorf("failed to get renter account: %w", err)
		}

		if err := account.CompleteSettlement(); err != nil {
			return err
		}

		if err := s.pgxWriter.UpdateCtx(txCtx, account); err != nil {
			return fmt.Errorf("failed to update renter account: %w", err)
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

	return &RenterAccountResponse{Account: account}, nil
}

// WriteOffAccount writes off an outstanding balance.
func (s *RenterAccountService) WriteOffAccount(ctx context.Context, accountID, tenantID, approvedBy sharedDomain.ID, reason string) (*RenterAccountResponse, error) {
	s.logger.Info("Writing off renter account",
		sharedDomain.Field{Key: "account_id", Value: accountID},
		sharedDomain.Field{Key: "reason", Value: reason},
	)

	var account *domain.RenterAccount

	// Phase B (Bundle 5b-2): read-modify-write now runs on pgx with a row-locked
	// in-tx re-fetch (GetByIDForUpdateOnTx); the exact write-off transition +
	// outbox event are preserved.
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		var err error
		account, err = s.pgxWriter.GetByIDForUpdate(txCtx, accountID, tenantID)
		if err != nil {
			return fmt.Errorf("failed to get renter account: %w", err)
		}

		if err := account.WriteOff(approvedBy, reason); err != nil {
			return err
		}

		if err := s.pgxWriter.UpdateCtx(txCtx, account); err != nil {
			return fmt.Errorf("failed to update renter account: %w", err)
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

	return &RenterAccountResponse{Account: account}, nil
}

// EscalateToCollections escalates a renter account to collections.
func (s *RenterAccountService) EscalateToCollections(ctx context.Context, accountID, tenantID sharedDomain.ID, reason string) (*RenterAccountResponse, error) {
	s.logger.Info("Escalating renter account to collections",
		sharedDomain.Field{Key: "account_id", Value: accountID},
		sharedDomain.Field{Key: "reason", Value: reason},
	)

	var account *domain.RenterAccount

	// Phase B (Bundle 5b-2): read-modify-write now runs on pgx with a row-locked
	// in-tx re-fetch (GetByIDForUpdateOnTx); the escalation transition, the
	// AccountSentToCollections event, and the outbox write are preserved.
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		var err error
		account, err = s.pgxWriter.GetByIDForUpdate(txCtx, accountID, tenantID)
		if err != nil {
			return fmt.Errorf("failed to get renter account: %w", err)
		}

		if err := account.EscalateToCollections(reason); err != nil {
			return err
		}

		account.AddEvent(domain.NewAccountSentToCollectionsEvent(
			account.GetID(), tenantID, account.RenterID, account.LeaseID,
			account.Balance, reason,
		))

		if err := s.pgxWriter.UpdateCtx(txCtx, account); err != nil {
			return fmt.Errorf("failed to update renter account: %w", err)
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

	return &RenterAccountResponse{Account: account}, nil
}

// ProcessSettlementRequest contains the settlement data from the rental module.
type ProcessSettlementRequest struct {
	LeaseID             sharedDomain.ID           `json:"lease_id"`
	RenterID            sharedDomain.ID           `json:"renter_id"`
	OwnerID             sharedDomain.ID           `json:"owner_id"`
	PropertyID          sharedDomain.ID           `json:"property_id"`
	UnitID              *sharedDomain.ID          `json:"unit_id,omitempty"`
	TenantID            sharedDomain.ID           `json:"tenant_id"`
	TerminationDate     time.Time                 `json:"termination_date"`
	SecurityDepositHeld sharedDomain.Money        `json:"security_deposit_held"`
	Deductions          []SettlementDeductionItem `json:"deductions"`
	DeductionsTotal     sharedDomain.Money        `json:"deductions_total"`
	NetBalance          sharedDomain.Money        `json:"net_balance"`
	CalculatedBy        sharedDomain.ID           `json:"calculated_by"`
	Notes               string                    `json:"notes,omitempty"`
}

// SettlementDeductionItem represents a single deduction from the settlement.
type SettlementDeductionItem struct {
	Type        string             `json:"type"`
	Description string             `json:"description"`
	Amount      sharedDomain.Money `json:"amount"`
	Reference   string             `json:"reference,omitempty"`
}

// resolveLeaseBillingMode looks up rental.leases.billing_mode for a lease via the
// pgx LeaseBillingModeReader (keeping this service driver-free). Returns
// domain.BillingModeSchedule (the safe default) if the reader is unwired, the
// lease can't be found, the column is empty/unrecognized, or the query fails —
// this is a one-time copy at account-creation time, not a hot path, so a
// conservative fallback here can never cause the two schedule-driven feeders to
// wrongly go dormant.
func (s *RenterAccountService) resolveLeaseBillingMode(ctx context.Context, leaseID, tenantID sharedDomain.ID) domain.BillingMode {
	if s.billingModeReader == nil {
		return domain.BillingModeSchedule
	}
	mode, err := s.billingModeReader.BillingModeForLease(ctx, leaseID, tenantID)
	if err != nil {
		if s.logger != nil {
			s.logger.Warn("failed to resolve lease billing_mode, defaulting to schedule",
				sharedDomain.Field{Key: "lease_id", Value: leaseID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
		return domain.BillingModeSchedule
	}
	if domain.BillingMode(mode) == domain.BillingModeInvoice {
		return domain.BillingModeInvoice
	}
	return domain.BillingModeSchedule
}

// resolveRenterLang looks up the preferred_language of the user linked to a
// renter profile via the pgx RenterLanguageReader (rental.renters →
// identity.users). Returns "" if the reader is unwired, the lookup fails,
// or the renter has no linked user, so callers can fall back via ResolveLanguage.
func (s *RenterAccountService) resolveRenterLang(ctx context.Context, renterID, tenantID sharedDomain.ID) string {
	if s.langReader == nil {
		return ""
	}
	lang, _ := s.langReader.LanguageForRenter(ctx, renterID, tenantID)
	return lang
}

// resolveRenterLangFromAccount looks up the preferred_language via a renter
// account ID through the pgx RenterLanguageReader (financial.renter_accounts →
// rental.renters → identity.users). Returns "" if the reader is unwired
// or the lookup fails, so callers can fall back via ResolveLanguage.
func (s *RenterAccountService) resolveRenterLangFromAccount(ctx context.Context, accountID, tenantID sharedDomain.ID) string {
	if s.langReader == nil {
		return ""
	}
	lang, _ := s.langReader.LanguageForAccount(ctx, accountID, tenantID)
	return lang
}

// ProcessSettlement orchestrates the full settlement flow for a terminated lease.
// It posts deduction entries and security deposit credit to the renter's ledger,
// then transitions the account through settling → final status.
//
// The two ledger legs are created as TWO separate Transaction rows (one per
// category) within the same outer DB transaction so they remain atomically
// consistent with the account state (the only path; fails loud if unwired):
//   - Deduction leg:            category manual_adjustment
//   - Security deposit leg:     category renter_refund
func (s *RenterAccountService) ProcessSettlement(ctx context.Context, req ProcessSettlementRequest) (*RenterAccountResponse, error) {
	s.logger.Info("Processing settlement for lease",
		sharedDomain.Field{Key: "lease_id", Value: req.LeaseID},
		sharedDomain.Field{Key: "tenant_id", Value: req.TenantID},
	)

	if s.transactionService == nil || s.ledgerProjector == nil {
		return nil, sharedDomain.NewDomainError("ledger_pipeline_unwired",
			"Alt-B ledger pipeline is not wired (transaction service or projector is nil)")
	}
	return s.processSettlementAltB(ctx, req)
}

// RecordRefund records a refund issued to the renter and closes the account if balance reaches zero.
//
// The write routes through TransactionService.CreateTransactionInTx (category:
// renter_refund) + LedgerProjector.ProjectInline in the same DB transaction
// (sync-projection mode) — the only path; fails loud if unwired.
func (s *RenterAccountService) RecordRefund(ctx context.Context, accountID, tenantID sharedDomain.ID, amount sharedDomain.Money, refundReference string) (*RenterAccountResponse, error) {
	s.logger.Info("Recording refund for renter account",
		sharedDomain.Field{Key: "account_id", Value: accountID},
		sharedDomain.Field{Key: "amount", Value: amount},
	)

	if s.transactionService == nil || s.ledgerProjector == nil {
		return nil, sharedDomain.NewDomainError("ledger_pipeline_unwired",
			"Alt-B ledger pipeline is not wired (transaction service or projector is nil)")
	}
	return s.recordRefundAltB(ctx, accountID, tenantID, amount, refundReference)
}
