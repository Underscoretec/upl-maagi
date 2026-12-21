package repositories

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/application/services"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// DisbursementBillRepository keeps which bills each vendor disbursement pays
// (disbursement_bills.sql). Every method joins the caller's transaction. It implements
// services.DisbursementBillStore.
type DisbursementBillRepository struct {
	pilotPool *pgxpool.Pool
}

// NewDisbursementBillRepository builds the repository.
func NewDisbursementBillRepository(pilotPool *pgxpool.Pool) *DisbursementBillRepository {
	return &DisbursementBillRepository{pilotPool: pilotPool}
}

var _ services.DisbursementBillStore = (*DisbursementBillRepository)(nil)

func (r *DisbursementBillRepository) run(ctx context.Context, tenantID sharedDomain.ID, fn func(ctx context.Context, q financialdb.Querier) error) error {
	return database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return fn(ctx, financialsqlc.NewQuerier(tx))
		})
}

// LockBillsForPayment locks the bills a new vendor disbursement would pay.
func (r *DisbursementBillRepository) LockBillsForPayment(ctx context.Context, tenantID sharedDomain.ID, ids []sharedDomain.ID) ([]services.BillForPayment, error) {
	var out []services.BillForPayment
	err := r.run(ctx, tenantID, func(ctx context.Context, q financialdb.Querier) error {
		rows, err := q.LockBillsForPayment(ctx, financialdb.LockBillsForPaymentParams{
			TenantID: idToPgUUID(tenantID), Ids: idsToPgUUIDs(ids),
		})
		if err != nil {
			return err
		}
		out = make([]services.BillForPayment, 0, len(rows))
		for _, row := range rows {
			out = append(out, services.BillForPayment{
				ID: pgUUIDToID(row.ID), VendorID: pgUUIDToIDPtr(row.VendorID), Status: row.Status,
				Amount: row.Amount, Currency: row.Currency, Accrued: row.Accrued, InPayment: row.InPayment,
			})
		}
		return nil
	})
	return out, err
}

// AddBills records the bills a vendor disbursement pays.
func (r *DisbursementBillRepository) AddBills(ctx context.Context, tenantID, disbursementID sharedDomain.ID, bills []services.BillForPayment) error {
	return r.run(ctx, tenantID, func(ctx context.Context, q financialdb.Querier) error {
		for _, b := range bills {
			if err := q.InsertDisbursementBill(ctx, financialdb.InsertDisbursementBillParams{
				TenantID: idToPgUUID(tenantID), DisbursementID: idToPgUUID(disbursementID),
				ExpenseID: idToPgUUID(b.ID), Amount: b.Amount, Currency: b.Currency,
			}); err != nil {
				return err
			}
		}
		return nil
	})
}

// ListBills returns the bills of some disbursements, keyed by disbursement id.
func (r *DisbursementBillRepository) ListBills(ctx context.Context, tenantID sharedDomain.ID, disbursementIDs []sharedDomain.ID) (map[string][]services.DisbursementBill, error) {
	out := map[string][]services.DisbursementBill{}
	if len(disbursementIDs) == 0 {
		return out, nil
	}
	err := r.run(ctx, tenantID, func(ctx context.Context, q financialdb.Querier) error {
		rows, err := q.ListDisbursementBills(ctx, financialdb.ListDisbursementBillsParams{
			TenantID: idToPgUUID(tenantID), DisbursementIds: idsToPgUUIDs(disbursementIDs),
		})
		if err != nil {
			return err
		}
		for _, row := range rows {
			key := pgUUIDToID(row.DisbursementID).String()
			out[key] = append(out[key], services.DisbursementBill{
				ExpenseID: pgUUIDToID(row.ExpenseID).String(), Reference: row.Reference,
				Description: row.Description, Amount: row.Amount, Currency: row.Currency,
				ExpenseStatus: row.ExpenseStatus, Released: row.ReleasedAt.Valid,
			})
		}
		return nil
	})
	return out, err
}

// OpenPayments returns, for each bill being paid, the disbursement under way that pays it.
func (r *DisbursementBillRepository) OpenPayments(ctx context.Context, tenantID sharedDomain.ID, expenseIDs []sharedDomain.ID) (map[string]services.OpenBillPayment, error) {
	out := map[string]services.OpenBillPayment{}
	if len(expenseIDs) == 0 {
		return out, nil
	}
	err := r.run(ctx, tenantID, func(ctx context.Context, q financialdb.Querier) error {
		rows, err := q.ListOpenBillPayments(ctx, financialdb.ListOpenBillPaymentsParams{
			TenantID: idToPgUUID(tenantID), ExpenseIds: idsToPgUUIDs(expenseIDs),
		})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out[pgUUIDToID(row.ExpenseID).String()] = services.OpenBillPayment{
				DisbursementID: pgUUIDToID(row.DisbursementID).String(), DisbursementStatus: row.DisbursementStatus,
			}
		}
		return nil
	})
	return out, err
}

// Release gives a cancelled or failed disbursement's bills back.
func (r *DisbursementBillRepository) Release(ctx context.Context, tenantID, disbursementID sharedDomain.ID) error {
	return r.run(ctx, tenantID, func(ctx context.Context, q financialdb.Querier) error {
		return q.ReleaseDisbursementBills(ctx, financialdb.ReleaseDisbursementBillsParams{
			TenantID: idToPgUUID(tenantID), DisbursementID: idToPgUUID(disbursementID),
		})
	})
}
