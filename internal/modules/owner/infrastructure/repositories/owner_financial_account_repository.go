package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	ownerDomain "maagi/internal/modules/owner/domain"
	ownerEncryption "maagi/internal/modules/owner/infrastructure/encryption"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/encryption"
)

// owner_financial_account_repository.go — pgx implementation (owner GORM-exit
// Phase 1) with encryption support for sensitive fields. Maps to
// owner.owner_financial_accounts (no tenant_id / RLS; app-level isolation via
// owner_id). Shared query/write helpers live in financial_account_pgx.go.
type OwnerFinancialAccountRepository struct {
	pilotPool         *pgxpool.Pool
	encryptionService *ownerEncryption.OwnerEncryptionService
	fieldEncryptor    *encryption.FieldEncryptor
}

// NewOwnerFinancialAccountRepository creates a new repository.
func NewOwnerFinancialAccountRepository(
	pilotPool *pgxpool.Pool,
	encryptionService *ownerEncryption.OwnerEncryptionService,
	fieldEncryptor *encryption.FieldEncryptor,
) *OwnerFinancialAccountRepository {
	return &OwnerFinancialAccountRepository{
		pilotPool:         pilotPool,
		encryptionService: encryptionService,
		fieldEncryptor:    fieldEncryptor,
	}
}

// Create creates a new owner financial account with encrypted sensitive fields.
func (r *OwnerFinancialAccountRepository) Create(ctx context.Context, account *ownerDomain.OwnerFinancialAccount) error {
	if r.encryptionService != nil {
		if err := r.encryptionService.EncryptFinancialAccount(ctx, account); err != nil {
			return fmt.Errorf("failed to encrypt account: %w", err)
		}
	}
	if err := financialAcctTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		return insertFinancialAccount(ctx, tx, account)
	}); err != nil {
		return fmt.Errorf("failed to create financial account: %w", err)
	}
	return nil
}

// FindByID retrieves a financial account by ID, decrypting when possible.
func (r *OwnerFinancialAccountRepository) FindByID(ctx context.Context, id domain.ID) (*ownerDomain.OwnerFinancialAccount, error) {
	var account *ownerDomain.OwnerFinancialAccount
	err := financialAcctTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		a, err := getFinancialAccountByID(ctx, tx, id)
		account = a
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find financial account: %w", err)
	}
	if account == nil {
		return nil, nil
	}
	if account.IsEncrypted() && r.fieldEncryptor != nil {
		if err := r.decryptAccount(account); err != nil {
			return nil, fmt.Errorf("failed to decrypt account: %w", err)
		}
	}
	return account, nil
}

// FindByOwner retrieves all active financial accounts for an owner, decrypting each.
func (r *OwnerFinancialAccountRepository) FindByOwner(ctx context.Context, ownerID domain.ID) ([]*ownerDomain.OwnerFinancialAccount, error) {
	var accounts []*ownerDomain.OwnerFinancialAccount
	err := financialAcctTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		list, err := listFinancialAccountsByOwner(ctx, tx, ownerID)
		accounts = list
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find financial accounts: %w", err)
	}
	if r.fieldEncryptor != nil {
		for _, account := range accounts {
			if account.IsEncrypted() {
				if err := r.decryptAccount(account); err != nil {
					return nil, fmt.Errorf("failed to decrypt account %s: %w", account.ID, err)
				}
			}
		}
	}
	return accounts, nil
}

// FindPrimaryByOwner retrieves the primary financial account for an owner.
func (r *OwnerFinancialAccountRepository) FindPrimaryByOwner(ctx context.Context, ownerID domain.ID) (*ownerDomain.OwnerFinancialAccount, error) {
	var account *ownerDomain.OwnerFinancialAccount
	err := financialAcctTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		a, err := getPrimaryFinancialAccount(ctx, tx, ownerID)
		account = a
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find primary financial account: %w", err)
	}
	if account == nil {
		return nil, nil
	}
	if account.IsEncrypted() && r.fieldEncryptor != nil {
		if err := r.decryptAccount(account); err != nil {
			return nil, fmt.Errorf("failed to decrypt account: %w", err)
		}
	}
	return account, nil
}

// Update updates an existing financial account, re-encrypting sensitive fields.
func (r *OwnerFinancialAccountRepository) Update(ctx context.Context, account *ownerDomain.OwnerFinancialAccount) error {
	if r.encryptionService != nil {
		if err := r.encryptionService.EncryptFinancialAccount(ctx, account); err != nil {
			return fmt.Errorf("failed to encrypt account: %w", err)
		}
	}
	if err := financialAcctTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		return updateFinancialAccount(ctx, tx, account)
	}); err != nil {
		return fmt.Errorf("failed to update financial account: %w", err)
	}
	return nil
}

// Delete soft deletes a financial account.
func (r *OwnerFinancialAccountRepository) Delete(ctx context.Context, id domain.ID) error {
	if err := financialAcctTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		return softDeleteFinancialAccount(ctx, tx, id)
	}); err != nil {
		return fmt.Errorf("failed to delete financial account: %w", err)
	}
	return nil
}

// SetPrimary sets a financial account as primary and unsets others for the owner.
func (r *OwnerFinancialAccountRepository) SetPrimary(ctx context.Context, ownerID, accountID domain.ID) error {
	if err := financialAcctTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		return setPrimaryFinancialAccountTx(ctx, tx, ownerID, accountID)
	}); err != nil {
		return fmt.Errorf("failed to set primary account: %w", err)
	}
	return nil
}

// FindByOwnerMasked retrieves financial accounts with sensitive data masked.
// This is the preferred method for API responses.
func (r *OwnerFinancialAccountRepository) FindByOwnerMasked(
	ctx context.Context,
	tenantID, userID, ownerID domain.ID,
) ([]*ownerEncryption.MaskedFinancialAccountData, error) {
	accounts, err := r.FindByOwner(ctx, ownerID)
	if err != nil {
		return nil, err
	}

	masked := make([]*ownerEncryption.MaskedFinancialAccountData, len(accounts))
	for i, account := range accounts {
		masked[i] = r.encryptionService.GetMaskedFinancialAccount(ctx, tenantID, userID, account)
	}
	return masked, nil
}

// decryptAccount decrypts the sensitive fields of an account.
func (r *OwnerFinancialAccountRepository) decryptAccount(account *ownerDomain.OwnerFinancialAccount) error {
	if r.fieldEncryptor == nil {
		return nil
	}

	var err error
	if len(account.AccountNumberEncrypted) > 0 {
		account.AccountNumber, err = r.fieldEncryptor.DecryptFromBytes(account.AccountNumberEncrypted)
		if err != nil {
			return fmt.Errorf("failed to decrypt account_number: %w", err)
		}
	}
	if len(account.IBANEncrypted) > 0 {
		account.IBAN, err = r.fieldEncryptor.DecryptFromBytes(account.IBANEncrypted)
		if err != nil {
			return fmt.Errorf("failed to decrypt iban: %w", err)
		}
	}
	if len(account.SwiftCodeEncrypted) > 0 {
		account.SwiftCode, err = r.fieldEncryptor.DecryptFromBytes(account.SwiftCodeEncrypted)
		if err != nil {
			return fmt.Errorf("failed to decrypt swift_code: %w", err)
		}
	}
	if len(account.RoutingNumberEncrypted) > 0 {
		account.RoutingNumber, err = r.fieldEncryptor.DecryptFromBytes(account.RoutingNumberEncrypted)
		if err != nil {
			return fmt.Errorf("failed to decrypt routing_number: %w", err)
		}
	}
	return nil
}

// CountByOwner returns the count of active financial accounts for an owner.
func (r *OwnerFinancialAccountRepository) CountByOwner(ctx context.Context, ownerID domain.ID) (int64, error) {
	var count int64
	err := financialAcctTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		n, err := countActiveFinancialAccountsByOwner(ctx, tx, ownerID)
		count = n
		return err
	})
	if err != nil {
		return 0, fmt.Errorf("failed to count financial accounts: %w", err)
	}
	return count, nil
}

// ExistsByAccountNumber checks if an active account with the given number exists for the owner.
func (r *OwnerFinancialAccountRepository) ExistsByAccountNumber(
	ctx context.Context,
	ownerID domain.ID,
	accountNumber string,
) (bool, error) {
	var count int64
	err := financialAcctTx(ctx, r.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		n, err := countActiveFinancialAccountsByNumber(ctx, tx, ownerID, accountNumber)
		count = n
		return err
	})
	if err != nil {
		return false, fmt.Errorf("failed to check account existence: %w", err)
	}
	return count > 0, nil
}
