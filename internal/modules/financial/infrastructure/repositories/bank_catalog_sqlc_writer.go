package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	"maagi/internal/shared/infrastructure/database"
)

// bank_catalog_sqlc_writer.go holds the sqlc/pgx WRITE implementation for
// BankCatalogRepository (Phase B — GORM-exit, mirroring the disbursement
// pilot template). bank_catalog is a GLOBAL reference table with no tenant_id
// and no RLS policy, so — like the reads in bank_catalog_sqlc_reader.go — the
// write runs through database.RunInSystemTx (SET LOCAL ROLE only, no tenant
// GUC), NOT RunInTenantTx.

// createSQLC inserts a new BankCatalogEntry over the pilot pool. Mirrors
// BankCatalogRepository.Create's plain db.Create(entry): the only caller
// (CreateBank in presentation/handlers/bank_catalog_handler.go) leaves ID and
// CreatedAt at their Go zero values, relying on the table's
// DEFAULT gen_random_uuid() / DEFAULT now() — see CreateBankCatalogEntry in
// queries/bank_catalog.sql for the COALESCE(narg, default) parity notes. The
// generated values are read back via RETURNING and copied onto the caller's
// entry, exactly as GORM populates the struct after a Create with DB-default
// columns.
func (r *BankCatalogRepository) createSQLC(ctx context.Context, entry *domain.BankCatalogEntry) error {
	var id pgtype.UUID
	if !entry.ID.IsEmpty() {
		id = idToPgUUID(entry.ID)
	}
	var createdAt pgtype.Timestamptz
	if !entry.CreatedAt.IsZero() {
		createdAt = pgTimestamptzFromTime(entry.CreatedAt)
	}

	params := financialdb.CreateBankCatalogEntryParams{
		ID:        id,
		Country:   entry.Country,
		ShortName: entry.ShortName,
		FullName:  entry.FullName,
		SwiftCode: pgTextFromStringPtr(entry.SwiftCode),
		Active:    entry.Active,
		CreatedAt: createdAt,
	}

	var row financialdb.FinancialBankCatalog
	err := database.RunInSystemTx(ctx, r.pilotPool,
		func(ctx context.Context, tx pgx.Tx) error {
			result, err := financialsqlc.NewQuerier(tx).CreateBankCatalogEntry(ctx, params)
			if err != nil {
				return err
			}
			row = result
			return nil
		})
	if err != nil {
		return fmt.Errorf("bank_catalog: create: %w", err)
	}
	*entry = *bankCatalogRowToDomain(row)
	return nil
}

// pgTextFromStringPtr converts a nullable *string to pgtype.Text: nil ⇒ SQL
// NULL, a non-nil pointer (even to an empty string) ⇒ its value. Unlike
// optionalPgTextPtr (which also nullifies a non-nil-but-empty pointer, the
// right shape for optional filter params), this mirrors GORM's plain
// *string column write, where nil-ness alone determines NULL.
func pgTextFromStringPtr(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}
