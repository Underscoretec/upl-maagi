package repositories

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	ownerDomain "maagi/internal/modules/owner/domain"
	ownerdb "maagi/internal/modules/owner/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/database/pgconv"
)

// financial_account_pgx.go — shared sqlc query/write helpers for the
// owner.owner_financial_accounts table, used by both bankAccountRepository and
// OwnerFinancialAccountRepository (owner GORM-exit). The table has no
// tenant_id / RLS; isolation is application-level via owner_id. Writes still run
// through database.InTenantTx so they SET ROLE app_user and compose into a
// caller's pgx unit-of-work when one is present. Static CRUD → sqlc (ownerdb).

// faFromRow maps a sqlc financial-account row to the domain aggregate. All three
// read queries share the same (COALESCEd) projection, so their Row types are
// converted to GetFinancialAccountByIDRow before mapping.
func faFromRow(r ownerdb.GetFinancialAccountByIDRow) *ownerDomain.OwnerFinancialAccount {
	a := &ownerDomain.OwnerFinancialAccount{
		AccountName:            r.AccountName,
		AccountType:            r.AccountType,
		BankName:               r.BankName,
		AccountNumber:          r.AccountNumber,
		IBAN:                   r.Iban,
		SwiftCode:              r.SwiftCode,
		RoutingNumber:          r.RoutingNumber,
		IsPrimary:              r.IsPrimary,
		IsActive:               r.IsActive,
		Currency:               r.Currency,
		Notes:                  r.Notes,
		CreatedAt:              pgconv.TimeFromTz(r.CreatedAt),
		UpdatedAt:              pgconv.TimeFromTz(r.UpdatedAt),
		AccountNumberEncrypted: r.AccountNumberEncrypted,
		IBANEncrypted:          r.IbanEncrypted,
		SwiftCodeEncrypted:     r.SwiftCodeEncrypted,
		RoutingNumberEncrypted: r.RoutingNumberEncrypted,
		EncryptionKeyVersion:   pgconv.IntPtrFromPg(r.EncryptionKeyVersion),
		DataEncryptionStatus:   r.DataEncryptionStatus,
	}
	a.ID = pgconv.PgUUIDToID(r.ID)
	a.OwnerID = pgconv.PgUUIDToID(r.OwnerID)
	return a
}

// textForce always writes a text column (empty string → ”, never SQL NULL),
// matching the prior raw-pgx behaviour for currency / data_encryption_status.
func textForce(s string) pgtype.Text { return pgtype.Text{String: s, Valid: true} }

// getFinancialAccountByID returns the account or (nil, nil) when absent.
func getFinancialAccountByID(ctx context.Context, tx pgx.Tx, id domain.ID) (*ownerDomain.OwnerFinancialAccount, error) {
	row, err := ownerdb.New(tx).GetFinancialAccountByID(ctx, pgconv.IDToPgUUID(id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return faFromRow(row), nil
}

// getPrimaryFinancialAccount returns the owner's primary active account or (nil, nil).
func getPrimaryFinancialAccount(ctx context.Context, tx pgx.Tx, ownerID domain.ID) (*ownerDomain.OwnerFinancialAccount, error) {
	row, err := ownerdb.New(tx).GetPrimaryFinancialAccountByOwner(ctx, pgconv.IDToPgUUID(ownerID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return faFromRow(ownerdb.GetFinancialAccountByIDRow(row)), nil
}

// insertFinancialAccount persists a new row (all 21 columns).
func insertFinancialAccount(ctx context.Context, tx pgx.Tx, a *ownerDomain.OwnerFinancialAccount) error {
	if a.CreatedAt.IsZero() {
		a.CreatedAt = time.Now().UTC()
	}
	a.UpdatedAt = time.Now().UTC()
	return ownerdb.New(tx).CreateFinancialAccount(ctx, ownerdb.CreateFinancialAccountParams{
		ID:                     pgconv.IDToPgUUID(a.ID),
		OwnerID:                pgconv.IDToPgUUID(a.OwnerID),
		AccountName:            a.AccountName,
		AccountType:            a.AccountType,
		BankName:               pgconv.PgText(a.BankName),
		AccountNumber:          pgconv.PgText(a.AccountNumber),
		Iban:                   pgconv.PgText(a.IBAN),
		SwiftCode:              pgconv.PgText(a.SwiftCode),
		RoutingNumber:          pgconv.PgText(a.RoutingNumber),
		IsPrimary:              pgconv.PgBool(a.IsPrimary),
		IsActive:               pgconv.PgBool(a.IsActive),
		Currency:               textForce(a.Currency),
		Notes:                  pgconv.PgText(a.Notes),
		CreatedAt:              pgconv.PgTimestamptz(a.CreatedAt),
		UpdatedAt:              pgconv.PgTimestamptz(a.UpdatedAt),
		AccountNumberEncrypted: a.AccountNumberEncrypted,
		IbanEncrypted:          a.IBANEncrypted,
		SwiftCodeEncrypted:     a.SwiftCodeEncrypted,
		RoutingNumberEncrypted: a.RoutingNumberEncrypted,
		EncryptionKeyVersion:   pgconv.PgInt4Ptr(a.EncryptionKeyVersion),
		DataEncryptionStatus:   textForce(a.DataEncryptionStatus),
	})
}

// updateFinancialAccount overwrites a row by id (GORM Save semantics).
func updateFinancialAccount(ctx context.Context, tx pgx.Tx, a *ownerDomain.OwnerFinancialAccount) error {
	a.UpdatedAt = time.Now().UTC()
	return ownerdb.New(tx).UpdateFinancialAccount(ctx, ownerdb.UpdateFinancialAccountParams{
		ID:                     pgconv.IDToPgUUID(a.ID),
		OwnerID:                pgconv.IDToPgUUID(a.OwnerID),
		AccountName:            a.AccountName,
		AccountType:            a.AccountType,
		BankName:               pgconv.PgText(a.BankName),
		AccountNumber:          pgconv.PgText(a.AccountNumber),
		Iban:                   pgconv.PgText(a.IBAN),
		SwiftCode:              pgconv.PgText(a.SwiftCode),
		RoutingNumber:          pgconv.PgText(a.RoutingNumber),
		IsPrimary:              pgconv.PgBool(a.IsPrimary),
		IsActive:               pgconv.PgBool(a.IsActive),
		Currency:               textForce(a.Currency),
		Notes:                  pgconv.PgText(a.Notes),
		UpdatedAt:              pgconv.PgTimestamptz(a.UpdatedAt),
		AccountNumberEncrypted: a.AccountNumberEncrypted,
		IbanEncrypted:          a.IBANEncrypted,
		SwiftCodeEncrypted:     a.SwiftCodeEncrypted,
		RoutingNumberEncrypted: a.RoutingNumberEncrypted,
		EncryptionKeyVersion:   pgconv.PgInt4Ptr(a.EncryptionKeyVersion),
		DataEncryptionStatus:   textForce(a.DataEncryptionStatus),
	})
}

// softDeleteFinancialAccount sets is_active=false.
func softDeleteFinancialAccount(ctx context.Context, tx pgx.Tx, id domain.ID) error {
	return ownerdb.New(tx).SoftDeleteFinancialAccount(ctx, pgconv.IDToPgUUID(id))
}

// setPrimaryFinancialAccountTx unsets any existing primary for the owner and
// promotes accountID, within the given tx.
func setPrimaryFinancialAccountTx(ctx context.Context, tx pgx.Tx, ownerID, accountID domain.ID) error {
	q := ownerdb.New(tx)
	if err := q.UnsetPrimaryFinancialAccountsByOwner(ctx, pgconv.IDToPgUUID(ownerID)); err != nil {
		return err
	}
	return q.SetPrimaryFinancialAccount(ctx, ownerdb.SetPrimaryFinancialAccountParams{
		ID: pgconv.IDToPgUUID(accountID), OwnerID: pgconv.IDToPgUUID(ownerID),
	})
}

// listFinancialAccountsByOwner returns active accounts for an owner (primary first).
func listFinancialAccountsByOwner(ctx context.Context, tx pgx.Tx, ownerID domain.ID) ([]*ownerDomain.OwnerFinancialAccount, error) {
	rows, err := ownerdb.New(tx).ListFinancialAccountsByOwner(ctx, pgconv.IDToPgUUID(ownerID))
	if err != nil {
		return nil, err
	}
	out := make([]*ownerDomain.OwnerFinancialAccount, 0, len(rows))
	for _, row := range rows {
		out = append(out, faFromRow(ownerdb.GetFinancialAccountByIDRow(row)))
	}
	return out, nil
}

// countActiveFinancialAccountsByOwner returns the count of active accounts.
func countActiveFinancialAccountsByOwner(ctx context.Context, tx pgx.Tx, ownerID domain.ID) (int64, error) {
	return ownerdb.New(tx).CountActiveFinancialAccountsByOwner(ctx, pgconv.IDToPgUUID(ownerID))
}

// countActiveFinancialAccountsByNumber counts active accounts with a given number.
func countActiveFinancialAccountsByNumber(ctx context.Context, tx pgx.Tx, ownerID domain.ID, accountNumber string) (int64, error) {
	return ownerdb.New(tx).CountActiveFinancialAccountsByNumber(ctx, ownerdb.CountActiveFinancialAccountsByNumberParams{
		OwnerID: pgconv.IDToPgUUID(ownerID), AccountNumber: pgconv.PgText(accountNumber),
	})
}

// financialAcctTx runs fn in a tenant-scoped tx (or the ctx's existing pgx tx).
// The table has no RLS, but InTenantTx still applies SET ROLE app_user and lets
// the write enlist in a caller's unit-of-work.
func financialAcctTx(ctx context.Context, pool *pgxpool.Pool, fn func(ctx context.Context, tx pgx.Tx) error) error {
	return database.InTenantTx(ctx, pool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx), fn)
}
