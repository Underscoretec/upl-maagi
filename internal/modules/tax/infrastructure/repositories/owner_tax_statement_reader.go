package repositories

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"time"

	"maagi/internal/modules/tax/application/interfaces"
	taxsqlc "maagi/internal/modules/tax/infrastructure/sqlc"
	taxdb "maagi/internal/modules/tax/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// owner_tax_statement_reader.go — sqlc reads behind the owner statement's Property tax section (owner_tax_statement.sql).

// SqlcOwnerTaxStatementReader reads an owner's tax payments over the RLS-fenced pgx pool.
type SqlcOwnerTaxStatementReader struct {
	pool *pgxpool.Pool
}

// NewSqlcOwnerTaxStatementReader creates the reader.
func NewSqlcOwnerTaxStatementReader(pool *pgxpool.Pool) *SqlcOwnerTaxStatementReader {
	return &SqlcOwnerTaxStatementReader{pool: pool}
}

var _ interfaces.OwnerTaxStatementReader = (*SqlcOwnerTaxStatementReader)(nil)

func (r *SqlcOwnerTaxStatementReader) run(ctx context.Context, tenantID sharedDomain.ID, fn func(q *taxdb.Queries) error) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return fn(taxsqlc.NewQuerier(tx))
	})
}

// AllocationLines implements interfaces.OwnerTaxStatementReader.
func (r *SqlcOwnerTaxStatementReader) AllocationLines(ctx context.Context, tenantID, ownerID sharedDomain.ID, allocationIDs []sharedDomain.ID) ([]interfaces.OwnerTaxStatementLine, error) {
	if len(allocationIDs) == 0 {
		return nil, nil
	}
	ids := make([]pgtype.UUID, 0, len(allocationIDs))
	for _, id := range allocationIDs {
		ids = append(ids, idToPgUUID(id))
	}
	var out []interfaces.OwnerTaxStatementLine
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		rows, err := q.ListAllocationStatementLines(ctx, taxdb.ListAllocationStatementLinesParams{
			TenantID: idToPgUUID(tenantID), OwnerID: idToPgUUID(ownerID), Ids: ids,
		})
		if err != nil {
			return err
		}
		for _, row := range rows {
			line := interfaces.OwnerTaxStatementLine{
				ID: pgUUIDToID(row.ID), Amount: row.Amount, Currency: row.Currency,
				InstalmentNumber: int(row.InstallmentNumber), InstalmentCount: int(row.InstallmentCount), FiscalYear: int(row.FiscalYear),
				PropertyLabel: row.PropertyLabel, ReceiptStatus: row.ReceiptStatus, ReceiptNumber: row.ReceiptNumber,
			}
			if row.SentAt.Valid {
				line.Date = row.SentAt.Time.UTC()
			}
			out = append(out, line)
		}
		return nil
	})
	return out, err
}

// OwnerDirectLines implements interfaces.OwnerTaxStatementReader.
func (r *SqlcOwnerTaxStatementReader) OwnerDirectLines(ctx context.Context, tenantID, ownerID sharedDomain.ID, from, to time.Time) ([]interfaces.OwnerTaxStatementLine, error) {
	var out []interfaces.OwnerTaxStatementLine
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		rows, err := q.ListOwnerDirectPaymentStatementLines(ctx, taxdb.ListOwnerDirectPaymentStatementLinesParams{
			TenantID: idToPgUUID(tenantID), OwnerID: idToPgUUID(ownerID),
			DateFrom: pgtype.Date{Time: from.UTC(), Valid: true}, DateTo: pgtype.Date{Time: to.UTC(), Valid: true},
		})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, interfaces.OwnerTaxStatementLine{
				ID: pgUUIDToID(row.ID), Date: row.PaymentDate.Time.UTC(), Amount: row.Amount, Currency: row.Currency,
				InstalmentNumber: int(row.InstallmentNumber), InstalmentCount: int(row.InstallmentCount), FiscalYear: int(row.FiscalYear),
				PropertyLabel: row.PropertyLabel, ReceiptStatus: row.ReceiptStatus, ReceiptNumber: row.ReceiptNumber,
			})
		}
		return nil
	})
	return out, err
}
