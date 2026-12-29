package repositories

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/tax/application/interfaces"
	taxsqlc "maagi/internal/modules/tax/infrastructure/sqlc"
	taxdb "maagi/internal/modules/tax/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// owner_tax_notice_repository.go — the log of the messages to the owner about their property tax, and the reads behind
// them (owner_tax_notices.sql).

// SqlcOwnerTaxNoticeRepository implements interfaces.OwnerTaxNoticeRepository over the RLS-fenced pgx pool.
type SqlcOwnerTaxNoticeRepository struct {
	pool *pgxpool.Pool
}

// NewSqlcOwnerTaxNoticeRepository creates the repository.
func NewSqlcOwnerTaxNoticeRepository(pool *pgxpool.Pool) *SqlcOwnerTaxNoticeRepository {
	return &SqlcOwnerTaxNoticeRepository{pool: pool}
}

var _ interfaces.OwnerTaxNoticeRepository = (*SqlcOwnerTaxNoticeRepository)(nil)

func (r *SqlcOwnerTaxNoticeRepository) run(ctx context.Context, tenantID sharedDomain.ID, fn func(q *taxdb.Queries) error) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return fn(taxsqlc.NewQuerier(tx))
	})
}

// Claim implements interfaces.OwnerTaxNoticeRepository.
func (r *SqlcOwnerTaxNoticeRepository) Claim(ctx context.Context, rec interfaces.OwnerTaxNoticeRecord) (bool, error) {
	var claimed bool
	err := r.run(ctx, rec.TenantID, func(q *taxdb.Queries) error {
		n, err := q.ClaimOwnerTaxNotice(ctx, taxdb.ClaimOwnerTaxNoticeParams{
			TenantID: idToPgUUID(rec.TenantID), Kind: rec.Kind, OwnerID: idToPgUUID(rec.OwnerID), SubjectID: idToPgUUID(rec.SubjectID),
			Channel: rec.Channel, SentTo: rec.SentTo,
		})
		claimed = n == 1
		return err
	})
	return claimed, err
}

// Finish implements interfaces.OwnerTaxNoticeRepository.
func (r *SqlcOwnerTaxNoticeRepository) Finish(ctx context.Context, rec interfaces.OwnerTaxNoticeRecord) error {
	status := "sent"
	if rec.Failed {
		status = "failed"
	}
	return r.run(ctx, rec.TenantID, func(q *taxdb.Queries) error {
		return q.FinishOwnerTaxNotice(ctx, taxdb.FinishOwnerTaxNoticeParams{
			Status: status, Text: rec.Text, Error: pgtype.Text{String: rec.Error, Valid: rec.Error != ""},
			TenantID: idToPgUUID(rec.TenantID), Kind: rec.Kind, OwnerID: idToPgUUID(rec.OwnerID), SubjectID: idToPgUUID(rec.SubjectID),
			Channel: rec.Channel,
		})
	})
}

// DisbursementAllocations implements interfaces.OwnerTaxNoticeRepository.
func (r *SqlcOwnerTaxNoticeRepository) DisbursementAllocations(ctx context.Context, tenantID, disbursementID, ownerID sharedDomain.ID) ([]interfaces.OwnerTaxNoticeAllocation, error) {
	var out []interfaces.OwnerTaxNoticeAllocation
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		rows, err := q.ListOwnerDisbursementAllocations(ctx, taxdb.ListOwnerDisbursementAllocationsParams{
			TenantID: idToPgUUID(tenantID), DisbursementID: idToPgUUID(disbursementID), OwnerID: idToPgUUID(ownerID),
		})
		if err != nil {
			return err
		}
		for _, row := range rows {
			a := interfaces.OwnerTaxNoticeAllocation{
				ID: pgUUIDToID(row.ID), DossierID: pgUUIDToID(row.DossierID), Amount: row.Amount, FromReserve: row.FromReserveAmount,
				Advance: row.AdvanceAmount, Currency: row.Currency, InstalmentNumber: int(row.InstallmentNumber),
				InstalmentCount: int(row.InstallmentCount), FiscalYear: int(row.FiscalYear), PropertyLabel: row.PropertyLabel,
			}
			if row.SentAt.Valid {
				a.PaidAt = row.SentAt.Time.UTC()
			}
			out = append(out, a)
		}
		return nil
	})
	return out, err
}

// ReceiptLines implements interfaces.OwnerTaxNoticeRepository.
func (r *SqlcOwnerTaxNoticeRepository) ReceiptLines(ctx context.Context, tenantID, receiptID, ownerID sharedDomain.ID) ([]interfaces.OwnerTaxNoticeReceiptLine, error) {
	var out []interfaces.OwnerTaxNoticeReceiptLine
	err := r.run(ctx, tenantID, func(q *taxdb.Queries) error {
		rows, err := q.ListReceiptOwnerLines(ctx, taxdb.ListReceiptOwnerLinesParams{
			TenantID: idToPgUUID(tenantID), ReceiptID: idToPgUUID(receiptID), OwnerID: idToPgUUID(ownerID),
		})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, interfaces.OwnerTaxNoticeReceiptLine{
				DossierID: pgUUIDToID(row.DossierID), Amount: row.Amount, ArticleNumber: row.ArticleNumber,
				InstalmentNumber: int(row.InstallmentNumber), InstalmentCount: int(row.InstallmentCount),
				FiscalYear: int(row.FiscalYear), PropertyLabel: row.PropertyLabel,
			})
		}
		return nil
	})
	return out, err
}
