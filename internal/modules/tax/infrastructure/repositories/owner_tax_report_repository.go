package repositories

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/tax/application/interfaces"
	taxsqlc "maagi/internal/modules/tax/infrastructure/sqlc"
	taxdb "maagi/internal/modules/tax/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// owner_tax_report_repository.go — the owner's tax reports (property tax redesign P0.5c), under the agency's
// row-level security.

// SqlcOwnerTaxReportRepository implements interfaces.OwnerTaxReportRepository.
type SqlcOwnerTaxReportRepository struct{ pool *pgxpool.Pool }

// NewSqlcOwnerTaxReportRepository builds the repository.
func NewSqlcOwnerTaxReportRepository(pool *pgxpool.Pool) *SqlcOwnerTaxReportRepository {
	return &SqlcOwnerTaxReportRepository{pool: pool}
}

var _ interfaces.OwnerTaxReportRepository = (*SqlcOwnerTaxReportRepository)(nil)

func (r *SqlcOwnerTaxReportRepository) inTx(ctx context.Context, tenantID sharedDomain.ID, fn func(ctx context.Context, q *taxdb.Queries) error) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, taxsqlc.NewQuerier(tx))
	})
}

func reportFrom(row taxdb.TaxOwnerTaxReport) interfaces.OwnerTaxReportRecord {
	return interfaces.OwnerTaxReportRecord{ID: pgUUIDToID(row.ID), TenantID: pgUUIDToID(row.TenantID), OwnerID: pgUUIDToID(row.OwnerID),
		FiscalYear: int(row.FiscalYear), PeriodKey: row.PeriodKey, Trigger: row.Trigger, DocumentID: pgUUIDToIDPtr(row.DocumentID),
		SentAt: tstzToTimePtr(row.SentAt), SentTo: row.SentTo, CreatedBy: pgUUIDToIDPtr(row.CreatedBy), CreatedAt: row.CreatedAt.Time.UTC()}
}

// SetAsidesByMonth returns what the owner's plans set aside each month of the fiscal year.
func (r *SqlcOwnerTaxReportRepository) SetAsidesByMonth(ctx context.Context, tenantID, ownerID sharedDomain.ID, fiscalYear int) ([]interfaces.ReportSetAside, error) {
	out := []interfaces.ReportSetAside{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListOwnerSetAsidesByMonth(ctx, taxdb.ListOwnerSetAsidesByMonthParams{TenantID: idToPgUUID(tenantID), OwnerID: idToPgUUID(ownerID),
			FiscalYear: int32(fiscalYear)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, interfaces.ReportSetAside{Month: row.Month.Time.UTC(), Amount: row.Amount, Shortfall: row.Shortfall, Currency: row.Currency})
		}
		return nil
	})
	return out, err
}

// OwnersWithTaxFiles returns the owners with a tax file in the fiscal year.
func (r *SqlcOwnerTaxReportRepository) OwnersWithTaxFiles(ctx context.Context, tenantID sharedDomain.ID, fiscalYear int, periodKeys []string) ([]interfaces.ReportOwner, error) {
	out := []interfaces.ReportOwner{}
	if periodKeys == nil {
		periodKeys = []string{}
	}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListOwnersWithTaxFiles(ctx, taxdb.ListOwnersWithTaxFilesParams{PeriodKeys: periodKeys, TenantID: idToPgUUID(tenantID),
			FiscalYear: int32(fiscalYear)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, interfaces.ReportOwner{OwnerID: pgUUIDToID(row.OwnerID), LegalEntity: row.LegalEntity, Reported: row.Reported})
		}
		return nil
	})
	return out, err
}

// Claim records a report; false when the owner's report of that period exists.
func (r *SqlcOwnerTaxReportRepository) Claim(ctx context.Context, rec interfaces.OwnerTaxReportRecord) (bool, error) {
	var n int64
	err := r.inTx(ctx, rec.TenantID, func(ctx context.Context, q *taxdb.Queries) error {
		var err error
		n, err = q.InsertOwnerTaxReport(ctx, taxdb.InsertOwnerTaxReportParams{ID: idToPgUUID(rec.ID), TenantID: idToPgUUID(rec.TenantID),
			OwnerID: idToPgUUID(rec.OwnerID), FiscalYear: int32(rec.FiscalYear), PeriodKey: rec.PeriodKey, Trigger: rec.Trigger,
			CreatedBy: idPtrToPgUUID(rec.CreatedBy), CreatedAt: pgTimestamptz(rec.CreatedAt)})
		return err
	})
	return n > 0, err
}

// SetDocument records the report's document and when it was sent.
func (r *SqlcOwnerTaxReportRepository) SetDocument(ctx context.Context, tenantID, id sharedDomain.ID, documentID *sharedDomain.ID, sentAt *time.Time, sentTo string) error {
	return r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		return q.SetOwnerTaxReportDocument(ctx, taxdb.SetOwnerTaxReportDocumentParams{DocumentID: idPtrToPgUUID(documentID), SentAt: pgTimestamptzFromPtr(sentAt),
			SentTo: sentTo, TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id)})
	})
}

// Release frees a period whose report could not be generated.
func (r *SqlcOwnerTaxReportRepository) Release(ctx context.Context, tenantID, id sharedDomain.ID) error {
	return r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		return q.DeleteOwnerTaxReport(ctx, taxdb.DeleteOwnerTaxReportParams{TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id)})
	})
}

// Get returns a report record, nil when not found.
func (r *SqlcOwnerTaxReportRepository) Get(ctx context.Context, tenantID, id sharedDomain.ID) (*interfaces.OwnerTaxReportRecord, error) {
	var out *interfaces.OwnerTaxReportRecord
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		row, err := q.GetOwnerTaxReport(ctx, taxdb.GetOwnerTaxReportParams{TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id)})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		rec := reportFrom(row)
		out = &rec
		return nil
	})
	return out, err
}

// List returns the owner's reports, newest first.
func (r *SqlcOwnerTaxReportRepository) List(ctx context.Context, tenantID, ownerID sharedDomain.ID) ([]interfaces.OwnerTaxReportRecord, error) {
	out := []interfaces.OwnerTaxReportRecord{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListOwnerTaxReports(ctx, taxdb.ListOwnerTaxReportsParams{TenantID: idToPgUUID(tenantID), OwnerID: idToPgUUID(ownerID)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, reportFrom(row))
		}
		return nil
	})
	return out, err
}

// ReceiptNumbers returns the numbers of receipts.
func (r *SqlcOwnerTaxReportRepository) ReceiptNumbers(ctx context.Context, tenantID sharedDomain.ID, ids []sharedDomain.ID) (map[sharedDomain.ID]string, error) {
	out := map[sharedDomain.ID]string{}
	if len(ids) == 0 {
		return out, nil
	}
	pg := make([]pgtype.UUID, 0, len(ids))
	for _, id := range ids {
		pg = append(pg, idToPgUUID(id))
	}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListReceiptNumbers(ctx, taxdb.ListReceiptNumbersParams{TenantID: idToPgUUID(tenantID), Ids: pg})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out[pgUUIDToID(row.ID)] = row.Number
		}
		return nil
	})
	return out, err
}

// LatestTaxFileYear returns the latest fiscal year up to maxYear with a tax file, 0 when none.
func (r *SqlcOwnerTaxReportRepository) LatestTaxFileYear(ctx context.Context, tenantID sharedDomain.ID, ownerID *sharedDomain.ID, maxYear int) (int, error) {
	var out int
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		y, err := q.GetLatestTaxFileYear(ctx, taxdb.GetLatestTaxFileYearParams{TenantID: idToPgUUID(tenantID), MaxYear: int32(maxYear), OwnerID: idPtrToPgUUID(ownerID)})
		out = int(y)
		return err
	})
	return out, err
}
