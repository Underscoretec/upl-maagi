package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	domain "maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	"maagi/internal/shared/infrastructure/database"
)

// bank_catalog_sqlc_reader.go holds the sqlc/pgx READ implementations for
// BankCatalogRepository — kept separate from the GORM implementation in
// bank_catalog_repo.go so the GORM path can be deleted as one file when the reads
// flag is retired (Track C — Phase 1).
//
// bank_catalog is a GLOBAL reference table: no tenant_id column and no RLS
// policy. So — unlike the tenant-scoped readers — these reads run through
// database.RunInSystemTx (SET LOCAL ROLE only, no app.current_tenant_id GUC),
// mirroring the GORM path, which deliberately reads this global table outside the
// RLS-scoped per-request transaction. Both queries carry no tenant predicate by
// design, and the empty-result semantics match the GORM path exactly (an empty,
// non-nil slice — never an error — when nothing matches).

// listByCountrySQLC mirrors ListByCountry over the pilot pool.
func (r *BankCatalogRepository) listByCountrySQLC(ctx context.Context, country string) ([]*domain.BankCatalogEntry, error) {
	var result []*domain.BankCatalogEntry
	err := database.RunInSystemTx(ctx, r.pilotPool,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListBankCatalogByCountry(ctx, country)
			if err != nil {
				return err
			}
			result = make([]*domain.BankCatalogEntry, 0, len(rows))
			for i := range rows {
				result = append(result, bankCatalogRowToDomain(rows[i]))
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("bank_catalog: list by country %q: %w", country, err)
	}
	return result, nil
}

// searchSQLC mirrors Search over the pilot pool. An empty country searches across
// all countries (the query's country predicate is a no-op when country == "").
func (r *BankCatalogRepository) searchSQLC(ctx context.Context, query string, country string) ([]*domain.BankCatalogEntry, error) {
	var result []*domain.BankCatalogEntry
	err := database.RunInSystemTx(ctx, r.pilotPool,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).SearchBankCatalog(ctx,
				financialdb.SearchBankCatalogParams{
					Query:   query,
					Country: country,
				})
			if err != nil {
				return err
			}
			result = make([]*domain.BankCatalogEntry, 0, len(rows))
			for i := range rows {
				result = append(result, bankCatalogRowToDomain(rows[i]))
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("bank_catalog: search %q country %q: %w", query, country, err)
	}
	return result, nil
}

// bankCatalogRowToDomain maps a generated sqlc row onto the domain entity,
// producing the same shape the GORM path returns.
func bankCatalogRowToDomain(row financialdb.FinancialBankCatalog) *domain.BankCatalogEntry {
	entry := &domain.BankCatalogEntry{
		Country:   row.Country,
		ShortName: row.ShortName,
		FullName:  row.FullName,
		SwiftCode: pgTextPtr(row.SwiftCode), // NULL ⇒ nil, matching the GORM read
		Active:    row.Active,
	}
	entry.ID = pgUUIDToID(row.ID)
	if row.CreatedAt.Valid {
		entry.CreatedAt = row.CreatedAt.Time
	}
	return entry
}

// pgTextPtr converts a nullable pgtype.Text to *string (SQL NULL ⇒ nil).
func pgTextPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	s := t.String
	return &s
}
