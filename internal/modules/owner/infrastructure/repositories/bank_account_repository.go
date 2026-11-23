package repositories

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/owner/application/interfaces"
	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// bank_account_repository.go — pgx implementation (owner GORM-exit Phase 1).
// Maps to owner.owner_financial_accounts. This plain repository does NOT
// encrypt sensitive fields; the encryption-aware variant is
// OwnerFinancialAccountRepository. Shared query/write helpers live in
// financial_account_pgx.go.
type bankAccountRepository struct {
	pilotPool *pgxpool.Pool
}

// NewBankAccountRepository creates a new bank account repository.
func NewBankAccountRepository(pilotPool *pgxpool.Pool) interfaces.BankAccountRepository {
	return &bankAccountRepository{pilotPool: pilotPool}
}

// FindByID retrieves a bank account by ID (nil, nil when absent).
func (r *bankAccountRepository) FindByID(ctx context.Context, id domain.ID) (*ownerDomain.OwnerFinancialAccount, error) {
	var result *ownerDomain.OwnerFinancialAccount
	err := financialAcctTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		a, err := getFinancialAccountByID(ctx, tx, id)
		result = a
		return err
	})
	return result, err
}

// FindByOwner retrieves all active bank accounts for an owner.
func (r *bankAccountRepository) FindByOwner(ctx context.Context, ownerID domain.ID) ([]*ownerDomain.OwnerFinancialAccount, error) {
	var out []*ownerDomain.OwnerFinancialAccount
	err := financialAcctTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		accounts, err := listFinancialAccountsByOwner(ctx, tx, ownerID)
		out = accounts
		return err
	})
	return out, err
}

// FindPrimaryByOwner retrieves the primary active bank account for an owner.
func (r *bankAccountRepository) FindPrimaryByOwner(ctx context.Context, ownerID domain.ID) (*ownerDomain.OwnerFinancialAccount, error) {
	var result *ownerDomain.OwnerFinancialAccount
	err := financialAcctTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		a, err := getPrimaryFinancialAccount(ctx, tx, ownerID)
		result = a
		return err
	})
	return result, err
}

// Create creates a new bank account.
func (r *bankAccountRepository) Create(ctx context.Context, account *ownerDomain.OwnerFinancialAccount) error {
	return financialAcctTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		return insertFinancialAccount(ctx, tx, account)
	})
}

// Update updates an existing bank account.
func (r *bankAccountRepository) Update(ctx context.Context, account *ownerDomain.OwnerFinancialAccount) error {
	return financialAcctTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		return updateFinancialAccount(ctx, tx, account)
	})
}

// Delete soft-deletes a bank account (sets is_active to false).
func (r *bankAccountRepository) Delete(ctx context.Context, id domain.ID) error {
	return financialAcctTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		return softDeleteFinancialAccount(ctx, tx, id)
	})
}

// CreateWithPrimary persists a new account atomically, optionally promoting it
// to primary in a single repository-owned transaction.
func (r *bankAccountRepository) CreateWithPrimary(ctx context.Context, account *ownerDomain.OwnerFinancialAccount, makePrimary bool) error {
	return financialAcctTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		if makePrimary {
			if err := setPrimaryFinancialAccountTx(ctx, tx, account.OwnerID, account.ID); err != nil {
				return err
			}
		}
		return insertFinancialAccount(ctx, tx, account)
	})
}

// UpdateWithPrimary is the update twin of CreateWithPrimary.
func (r *bankAccountRepository) UpdateWithPrimary(ctx context.Context, account *ownerDomain.OwnerFinancialAccount, makePrimary bool) error {
	return financialAcctTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		if makePrimary {
			if err := setPrimaryFinancialAccountTx(ctx, tx, account.OwnerID, account.ID); err != nil {
				return err
			}
		}
		return updateFinancialAccount(ctx, tx, account)
	})
}

// SetPrimary sets a bank account as primary and unsets others for the same owner.
func (r *bankAccountRepository) SetPrimary(ctx context.Context, ownerID, accountID domain.ID) error {
	return financialAcctTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		return setPrimaryFinancialAccountTx(ctx, tx, ownerID, accountID)
	})
}
