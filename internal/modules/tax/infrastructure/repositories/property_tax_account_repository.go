package repositories

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	taxsqlc "maagi/internal/modules/tax/infrastructure/sqlc"
	taxdb "maagi/internal/modules/tax/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/encryption"
)

// property_tax_account_repository.go — sqlc/pgx implementation of
// interfaces.PropertyTaxAccountRepository (owner-level property-tax registration
// accounts). Replaces the retired GORM implementation. Writes run ctx-only via
// database.InTenantTx so they stand alone AND enlist in a service's
// WithinTenantTx unit-of-work; reads run tenant-scoped on the explicit tenant id.
// The account number is AES-encrypted at rest (bytea account_number_encrypted).

// SqlcPropertyTaxAccountRepository implements interfaces.PropertyTaxAccountRepository.
type SqlcPropertyTaxAccountRepository struct {
	pool      *pgxpool.Pool
	encryptor *encryption.FieldEncryptor
}

// NewSqlcPropertyTaxAccountRepository creates a new sqlc/pgx property tax account
// repository. Kept behind the domain interface; the concrete type additionally
// exposes DecryptAccountNumber for the service's masked/full response paths.
func NewSqlcPropertyTaxAccountRepository(pool *pgxpool.Pool, encryptor *encryption.FieldEncryptor) *SqlcPropertyTaxAccountRepository {
	return &SqlcPropertyTaxAccountRepository{pool: pool, encryptor: encryptor}
}

var _ interfaces.PropertyTaxAccountRepository = (*SqlcPropertyTaxAccountRepository)(nil)

// Create creates a new property tax account (account number encrypted first).
func (r *SqlcPropertyTaxAccountRepository) Create(ctx context.Context, account *domain.PropertyTaxAccount) error {
	if err := r.encryptAccountNumber(account); err != nil {
		return err
	}
	role := database.UserRoleFromContext(ctx)
	return database.InTenantTx(ctx, r.pool, account.TenantID.String(), role, func(ctx context.Context, tx pgx.Tx) error {
		return taxsqlc.NewQuerier(tx).CreatePropertyTaxAccount(ctx, taxdb.CreatePropertyTaxAccountParams{
			ID:                            idToPgUUID(account.ID),
			TenantID:                      idToPgUUID(account.TenantID),
			OwnerID:                       idToPgUUID(account.OwnerID),
			OwnerCode:                     pgTextFromPtr(account.OwnerCode),
			AccountNumberEncrypted:        account.AccountNumberEncrypted,
			TaxCenter:                     pgTextFromPtr(account.TaxCenter),
			AccountingPost:                pgTextFromPtr(account.AccountingPost),
			JurisdictionCode:              pgText(account.JurisdictionCode),
			Status:                        pgText(string(account.Status)),
			RegistrationDate:              pgDateFromPtr(account.RegistrationDate),
			CurrentManagementType:         pgText(string(account.CurrentManagementType)),
			CreatedAt:                     pgTimestamptz(account.CreatedAt),
			UpdatedAt:                     pgTimestamptz(account.UpdatedAt),
			CreatedBy:                     idToPgUUID(account.CreatedBy),
			UpdatedBy:                     idToPgUUID(account.UpdatedBy),
			TaxpayerType:                  taxpayerTypeText(account.TaxpayerType),
			TaxRegime:                     pgTextFromPtr(account.TaxRegime),
			Origin:                        originOrDefault(account.Origin),
			DeclarationFeePolicy:          feePolicyText(account.DeclarationFeePolicy),
			DeclarationFeeDiscountPercent: pgInt2FromIntPtr(account.DeclarationFeeDiscountPercent),
			TaxpayerSubcategory:           optText(account.TaxpayerSubcategory),
		})
	})
}

// GetByID retrieves a property tax account by ID with tenant isolation.
func (r *SqlcPropertyTaxAccountRepository) GetByID(ctx context.Context, tenantID, id sharedDomain.ID) (*domain.PropertyTaxAccount, error) {
	var account *domain.PropertyTaxAccount
	role := database.UserRoleFromContext(ctx)
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role, func(ctx context.Context, tx pgx.Tx) error {
		row, err := taxsqlc.NewQuerier(tx).GetPropertyTaxAccountByID(ctx, taxdb.GetPropertyTaxAccountByIDParams{
			ID:       idToPgUUID(id),
			TenantID: idToPgUUID(tenantID),
		})
		if err != nil {
			return err
		}
		account = rowToPropertyTaxAccount(row)
		return nil
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, sharedDomain.NewNotFoundError("PropertyTaxAccount", id.String())
		}
		return nil, err
	}
	return account, nil
}

// Update updates an existing property tax account (account number encrypted first).
func (r *SqlcPropertyTaxAccountRepository) Update(ctx context.Context, account *domain.PropertyTaxAccount) error {
	if err := r.encryptAccountNumber(account); err != nil {
		return err
	}
	role := database.UserRoleFromContext(ctx)
	return database.InTenantTx(ctx, r.pool, account.TenantID.String(), role, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := taxsqlc.NewQuerier(tx).UpdatePropertyTaxAccount(ctx, taxdb.UpdatePropertyTaxAccountParams{
			ID:                            idToPgUUID(account.ID),
			TenantID:                      idToPgUUID(account.TenantID),
			OwnerCode:                     pgTextFromPtr(account.OwnerCode),
			AccountNumberEncrypted:        account.AccountNumberEncrypted,
			TaxCenter:                     pgTextFromPtr(account.TaxCenter),
			AccountingPost:                pgTextFromPtr(account.AccountingPost),
			JurisdictionCode:              pgText(account.JurisdictionCode),
			Status:                        pgText(string(account.Status)),
			RegistrationDate:              pgDateFromPtr(account.RegistrationDate),
			CurrentManagementType:         pgText(string(account.CurrentManagementType)),
			UpdatedAt:                     pgTimestamptz(account.UpdatedAt),
			UpdatedBy:                     idToPgUUID(account.UpdatedBy),
			TaxpayerType:                  taxpayerTypeText(account.TaxpayerType),
			TaxRegime:                     pgTextFromPtr(account.TaxRegime),
			Origin:                        originOrDefault(account.Origin),
			DeclarationFeePolicy:          feePolicyText(account.DeclarationFeePolicy),
			DeclarationFeeDiscountPercent: pgInt2FromIntPtr(account.DeclarationFeeDiscountPercent),
			TaxpayerSubcategory:           optText(account.TaxpayerSubcategory),
		})
		if err != nil {
			return err
		}
		if rows == 0 {
			return sharedDomain.NewNotFoundError("PropertyTaxAccount", account.ID.String())
		}
		return nil
	})
}

// Delete hard-deletes a property tax account (the table has no deleted_at column).
func (r *SqlcPropertyTaxAccountRepository) Delete(ctx context.Context, tenantID, id sharedDomain.ID) error {
	role := database.UserRoleFromContext(ctx)
	return database.InTenantTx(ctx, r.pool, tenantID.String(), role, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := taxsqlc.NewQuerier(tx).DeletePropertyTaxAccount(ctx, taxdb.DeletePropertyTaxAccountParams{
			ID:       idToPgUUID(id),
			TenantID: idToPgUUID(tenantID),
		})
		if err != nil {
			return err
		}
		if rows == 0 {
			return sharedDomain.NewNotFoundError("PropertyTaxAccount", id.String())
		}
		return nil
	})
}

// GetByOwnerAndJurisdiction finds a property tax account by owner and jurisdiction.
// A missing row is not an error for this lookup (returns nil, nil), matching GORM.
func (r *SqlcPropertyTaxAccountRepository) GetByOwnerAndJurisdiction(ctx context.Context, tenantID, ownerID sharedDomain.ID, jurisdictionCode string) (*domain.PropertyTaxAccount, error) {
	var account *domain.PropertyTaxAccount
	role := database.UserRoleFromContext(ctx)
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role, func(ctx context.Context, tx pgx.Tx) error {
		row, err := taxsqlc.NewQuerier(tx).GetPropertyTaxAccountByOwnerAndJurisdiction(ctx, taxdb.GetPropertyTaxAccountByOwnerAndJurisdictionParams{
			TenantID:         idToPgUUID(tenantID),
			OwnerID:          idToPgUUID(ownerID),
			JurisdictionCode: pgText(jurisdictionCode),
		})
		if err != nil {
			return err
		}
		account = rowToPropertyTaxAccount(row)
		return nil
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return account, nil
}

// GetByOwnerCode finds a property tax account by owner code. A missing row is not
// an error for this lookup (returns nil, nil), matching GORM.
func (r *SqlcPropertyTaxAccountRepository) GetByOwnerCode(ctx context.Context, tenantID sharedDomain.ID, ownerCode string) (*domain.PropertyTaxAccount, error) {
	var account *domain.PropertyTaxAccount
	role := database.UserRoleFromContext(ctx)
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role, func(ctx context.Context, tx pgx.Tx) error {
		row, err := taxsqlc.NewQuerier(tx).GetPropertyTaxAccountByOwnerCode(ctx, taxdb.GetPropertyTaxAccountByOwnerCodeParams{
			TenantID:  idToPgUUID(tenantID),
			OwnerCode: pgText(ownerCode),
		})
		if err != nil {
			return err
		}
		account = rowToPropertyTaxAccount(row)
		return nil
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return account, nil
}

// ListByOwner lists all property tax accounts for an owner.
func (r *SqlcPropertyTaxAccountRepository) ListByOwner(ctx context.Context, tenantID, ownerID sharedDomain.ID) ([]*domain.PropertyTaxAccount, error) {
	var accounts []*domain.PropertyTaxAccount
	role := database.UserRoleFromContext(ctx)
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := taxsqlc.NewQuerier(tx).ListPropertyTaxAccountsByOwner(ctx, taxdb.ListPropertyTaxAccountsByOwnerParams{
			TenantID: idToPgUUID(tenantID),
			OwnerID:  idToPgUUID(ownerID),
		})
		if err != nil {
			return err
		}
		accounts = rowsToPropertyTaxAccounts(rows)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return accounts, nil
}

// ListByTenant lists property tax accounts for a tenant with pagination + total. A non-empty search keeps the
// profiles whose owner's name or code matches it.
func (r *SqlcPropertyTaxAccountRepository) ListByTenant(ctx context.Context, tenantID sharedDomain.ID, search string, offset, limit int) ([]*domain.PropertyTaxAccount, int64, error) {
	var accounts []*domain.PropertyTaxAccount
	var total int64
	role := database.UserRoleFromContext(ctx)
	search = strings.TrimSpace(search)
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role, func(ctx context.Context, tx pgx.Tx) error {
		q := taxsqlc.NewQuerier(tx)
		if search != "" {
			count, err := q.CountPropertyTaxAccountsBySearch(ctx, taxdb.CountPropertyTaxAccountsBySearchParams{TenantID: idToPgUUID(tenantID), Search: search})
			if err != nil {
				return err
			}
			total = count
			rows, err := q.ListPropertyTaxAccountsBySearch(ctx, taxdb.ListPropertyTaxAccountsBySearchParams{
				TenantID: idToPgUUID(tenantID), Search: search, PageOffset: int32(offset), PageLimit: int32(limit),
			})
			if err != nil {
				return err
			}
			accounts = rowsToPropertyTaxAccounts(rows)
			return nil
		}
		count, err := q.CountPropertyTaxAccountsByTenant(ctx, idToPgUUID(tenantID))
		if err != nil {
			return err
		}
		total = count
		rows, err := q.ListPropertyTaxAccountsByTenant(ctx, taxdb.ListPropertyTaxAccountsByTenantParams{
			TenantID: idToPgUUID(tenantID),
			Limit:    int32(limit),
			Offset:   int32(offset),
		})
		if err != nil {
			return err
		}
		accounts = rowsToPropertyTaxAccounts(rows)
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return accounts, total, nil
}

// ListByStatus lists property tax accounts with a specific status.
func (r *SqlcPropertyTaxAccountRepository) ListByStatus(ctx context.Context, tenantID sharedDomain.ID, status domain.PropertyTaxAccountStatus) ([]*domain.PropertyTaxAccount, error) {
	var accounts []*domain.PropertyTaxAccount
	role := database.UserRoleFromContext(ctx)
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := taxsqlc.NewQuerier(tx).ListPropertyTaxAccountsByStatus(ctx, taxdb.ListPropertyTaxAccountsByStatusParams{
			TenantID: idToPgUUID(tenantID),
			Status:   pgText(string(status)),
		})
		if err != nil {
			return err
		}
		accounts = rowsToPropertyTaxAccounts(rows)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return accounts, nil
}

// ListByJurisdiction lists property tax accounts for a jurisdiction.
func (r *SqlcPropertyTaxAccountRepository) ListByJurisdiction(ctx context.Context, tenantID sharedDomain.ID, jurisdictionCode string) ([]*domain.PropertyTaxAccount, error) {
	var accounts []*domain.PropertyTaxAccount
	role := database.UserRoleFromContext(ctx)
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := taxsqlc.NewQuerier(tx).ListPropertyTaxAccountsByJurisdiction(ctx, taxdb.ListPropertyTaxAccountsByJurisdictionParams{
			TenantID:         idToPgUUID(tenantID),
			JurisdictionCode: pgText(jurisdictionCode),
		})
		if err != nil {
			return err
		}
		accounts = rowsToPropertyTaxAccounts(rows)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return accounts, nil
}

// DecryptAccountNumber decrypts the account number for a property tax account.
// Called by the service only when full/masked data access is needed.
func (r *SqlcPropertyTaxAccountRepository) DecryptAccountNumber(account *domain.PropertyTaxAccount) error {
	if account == nil || len(account.AccountNumberEncrypted) == 0 {
		return nil
	}
	if r.encryptor == nil {
		return errors.New("encryptor not configured")
	}
	decrypted, err := r.encryptor.DecryptFromBytes(account.AccountNumberEncrypted)
	if err != nil {
		return err
	}
	account.AccountNumber = decrypted
	return nil
}

// encryptAccountNumber encrypts the plaintext account number if set, clearing the
// plaintext afterwards (matching the retired GORM repository's behaviour).
func (r *SqlcPropertyTaxAccountRepository) encryptAccountNumber(account *domain.PropertyTaxAccount) error {
	if account == nil || account.AccountNumber == "" {
		return nil
	}
	if r.encryptor == nil {
		return errors.New("encryptor not configured")
	}
	encrypted, err := r.encryptor.EncryptToBytes(account.AccountNumber)
	if err != nil {
		return err
	}
	account.AccountNumberEncrypted = encrypted
	account.AccountNumber = ""
	return nil
}

// --- mappers ----------------------------------------------------------------

func rowToPropertyTaxAccount(r taxdb.TaxPropertyTaxAccount) *domain.PropertyTaxAccount {
	acct := &domain.PropertyTaxAccount{
		OwnerID:                pgUUIDToID(r.OwnerID),
		OwnerCode:              textPtr(r.OwnerCode),
		AccountNumberEncrypted: r.AccountNumberEncrypted,
		TaxCenter:              textPtr(r.TaxCenter),
		AccountingPost:         textPtr(r.AccountingPost),
		JurisdictionCode:       textVal(r.JurisdictionCode),
		Status:                 domain.PropertyTaxAccountStatus(textVal(r.Status)),
		RegistrationDate:       dateToTimePtr(r.RegistrationDate),
		CurrentManagementType:  domain.ManagementType(textVal(r.CurrentManagementType)),
		TaxpayerType:           domain.TaxpayerType(r.TaxpayerType.String),
		TaxRegime:              textPtr(r.TaxRegime),
		TaxpayerSubcategory:    r.TaxpayerSubcategory.String,
		Origin:                 domain.ProfileOrigin(r.Origin),
	}
	if r.DeclarationFeePolicy.Valid {
		kind := domain.FeePolicyKind(r.DeclarationFeePolicy.String)
		acct.DeclarationFeePolicy = &kind
	}
	if r.DeclarationFeeDiscountPercent.Valid {
		pct := int(r.DeclarationFeeDiscountPercent.Int16)
		acct.DeclarationFeeDiscountPercent = &pct
	}
	acct.ID = pgUUIDToID(r.ID)
	acct.TenantID = pgUUIDToID(r.TenantID)
	acct.CreatedAt = tstzToTime(r.CreatedAt)
	acct.UpdatedAt = tstzToTime(r.UpdatedAt)
	acct.CreatedBy = pgUUIDToID(r.CreatedBy)
	acct.UpdatedBy = pgUUIDToID(r.UpdatedBy)
	if r.Version.Valid {
		acct.Version = int(r.Version.Int32)
	}
	return acct
}

func rowsToPropertyTaxAccounts(rows []taxdb.TaxPropertyTaxAccount) []*domain.PropertyTaxAccount {
	out := make([]*domain.PropertyTaxAccount, len(rows))
	for i := range rows {
		out[i] = rowToPropertyTaxAccount(rows[i])
	}
	return out
}

// taxpayerTypeText maps the taxpayer type to its nullable column: an unknown type is stored as NULL.
func taxpayerTypeText(t domain.TaxpayerType) pgtype.Text {
	if t == domain.TaxpayerTypeUnknown {
		return pgtype.Text{}
	}
	return pgText(string(t))
}

// feePolicyText maps the owner's fee policy override to its nullable column.
func feePolicyText(k *domain.FeePolicyKind) pgtype.Text {
	if k == nil {
		return pgtype.Text{}
	}
	return pgText(string(*k))
}

func pgInt2FromIntPtr(v *int) pgtype.Int2 {
	if v == nil {
		return pgtype.Int2{}
	}
	return pgtype.Int2{Int16: int16(*v), Valid: true}
}

// originOrDefault keeps NOT NULL origin writes valid for callers that build an account without setting
// it (the column default is manual).
func originOrDefault(o domain.ProfileOrigin) string {
	if o == "" {
		return string(domain.ProfileOriginManual)
	}
	return string(o)
}
