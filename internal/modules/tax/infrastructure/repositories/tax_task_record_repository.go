package repositories

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	taxsqlc "maagi/internal/modules/tax/infrastructure/sqlc"
	taxdb "maagi/internal/modules/tax/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// tax_task_record_repository.go — the records that need a task (property tax redesign P0.5a), read under the
// agency's row-level security.

// SqlcTaxTaskRecordRepository implements interfaces.TaxTaskRecordRepository.
type SqlcTaxTaskRecordRepository struct{ pool *pgxpool.Pool }

// NewSqlcTaxTaskRecordRepository builds the repository.
func NewSqlcTaxTaskRecordRepository(pool *pgxpool.Pool) *SqlcTaxTaskRecordRepository {
	return &SqlcTaxTaskRecordRepository{pool: pool}
}

func (r *SqlcTaxTaskRecordRepository) inTx(ctx context.Context, tenantID sharedDomain.ID, fn func(ctx context.Context, q *taxdb.Queries) error) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, taxsqlc.NewQuerier(tx))
	})
}

// StatementsWithoutFile returns the recorded statements whose file is not attached.
func (r *SqlcTaxTaskRecordRepository) StatementsWithoutFile(ctx context.Context, tenantID sharedDomain.ID) ([]interfaces.StatementNeedingFile, error) {
	out := []interfaces.StatementNeedingFile{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListStatementsWithoutFile(ctx, idToPgUUID(tenantID))
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, interfaces.StatementNeedingFile{StatementID: pgUUIDToID(row.ID), OwnerID: pgUUIDToID(row.OwnerID),
				TaxpayerProfileID: pgUUIDToID(row.TaxpayerProfileID), OwnerName: row.OwnerName, OwnerSalutation: row.OwnerSalutation, OwnerCode: row.OwnerCode,
				StatementAt: row.StatementAt.Time.UTC()})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("list statements without file: %w", err)
	}
	return out, nil
}

// OpenStatementDifferences returns the recorded statement rows whose differences are not resolved.
func (r *SqlcTaxTaskRecordRepository) OpenStatementDifferences(ctx context.Context, tenantID sharedDomain.ID) ([]interfaces.OpenStatementDifference, error) {
	out := []interfaces.OpenStatementDifference{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListOpenStatementDifferences(ctx, idToPgUUID(tenantID))
		if err != nil {
			return err
		}
		for _, row := range rows {
			var diffs []domain.StatementDifference
			if len(row.Differences) > 0 {
				if err := json.Unmarshal(row.Differences, &diffs); err != nil {
					return fmt.Errorf("decode statement row differences: %w", err)
				}
			}
			codes := make([]string, 0, len(diffs))
			for _, d := range diffs {
				codes = append(codes, d.Code)
			}
			out = append(out, interfaces.OpenStatementDifference{RowID: pgUUIDToID(row.ID), StatementID: pgUUIDToID(row.StatementID),
				Position: int(row.Position), FiscalYear: int(row.FiscalYear), ArticleNumber: row.ArticleNumber,
				DossierID: pgUUIDToIDPtr(row.DossierID), Codes: codes, OwnerID: pgUUIDToID(row.OwnerID), OwnerName: row.OwnerName, OwnerSalutation: row.OwnerSalutation,
				OwnerCode: row.OwnerCode, StatementAt: row.StatementAt.Time.UTC(), FileMissing: row.FileMissing})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("list open statement differences: %w", err)
	}
	return out, nil
}

// PaymentsWithoutReceipt returns the Payment Center payments sent without a receipt and the owner's payments that
// count without one.
func (r *SqlcTaxTaskRecordRepository) PaymentsWithoutReceipt(ctx context.Context, tenantID sharedDomain.ID) ([]interfaces.PaymentAwaitingReceipt, error) {
	out := []interfaces.PaymentAwaitingReceipt{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		center, err := q.ListPaymentCenterPaymentsWithoutReceipt(ctx, idToPgUUID(tenantID))
		if err != nil {
			return err
		}
		for _, row := range center {
			out = append(out, interfaces.PaymentAwaitingReceipt{Kind: "payment_center", Key: pgUUIDToID(row.DisbursementID),
				PaidAt: row.SentAt.Time.UTC(), PaymentCount: row.PaymentCount, Amount: row.Amount, Currency: row.Currency,
				AccountingPost: row.AccountingPost, OwnerCount: row.OwnerCount, OwnerName: row.FirstOwnerName, OwnerSalutation: row.FirstOwnerSalutation})
		}
		owner, err := q.ListOwnerPaymentsWithoutReceipt(ctx, idToPgUUID(tenantID))
		if err != nil {
			return err
		}
		for _, row := range owner {
			p := interfaces.PaymentAwaitingReceipt{Kind: "owner", Key: pgUUIDToID(row.PaymentKey), PaymentCount: row.PaymentCount,
				Amount: row.Amount, Currency: row.Currency, OwnerCount: 1, OwnerName: row.OwnerName, OwnerSalutation: row.OwnerSalutation}
			if row.PaymentDate.Valid {
				p.PaidAt = row.PaymentDate.Time.UTC()
			}
			if id, err := sharedDomain.ParseID(row.OwnerID); err == nil {
				p.OwnerID = &id
			}
			if id, err := sharedDomain.ParseID(row.DossierID); err == nil {
				p.DossierID = &id
			}
			out = append(out, p)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("list payments without receipt: %w", err)
	}
	return out, nil
}

// TaxpayersWithoutAccountNumber returns the taxpayer profiles with a tax file in the year and no account number.
func (r *SqlcTaxTaskRecordRepository) TaxpayersWithoutAccountNumber(ctx context.Context, tenantID sharedDomain.ID, fiscalYear int) ([]interfaces.TaxpayerWithoutAccountNumber, error) {
	out := []interfaces.TaxpayerWithoutAccountNumber{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListTaxpayersWithoutAccountNumber(ctx, taxdb.ListTaxpayersWithoutAccountNumberParams{
			TenantID: idToPgUUID(tenantID), FiscalYear: int32(fiscalYear),
		})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, interfaces.TaxpayerWithoutAccountNumber{TaxpayerProfileID: pgUUIDToID(row.ID), OwnerID: pgUUIDToID(row.OwnerID),
				OwnerName: row.OwnerName, OwnerSalutation: row.OwnerSalutation, OwnerCode: row.OwnerCode, DossierCount: row.DossierCount})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("list taxpayers without account number: %w", err)
	}
	return out, nil
}

var _ interfaces.TaxTaskRecordRepository = (*SqlcTaxTaskRecordRepository)(nil)
