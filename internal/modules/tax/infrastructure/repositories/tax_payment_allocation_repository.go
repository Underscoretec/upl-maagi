package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	taxsqlc "maagi/internal/modules/tax/infrastructure/sqlc"
	taxdb "maagi/internal/modules/tax/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// SqlcTaxPaymentAllocationRepository stores the instalments paid by payments to the tax authority (property tax
// redesign P0.4b) in tax.tax_payment_allocations (FORCE RLS). Every method joins the caller's transaction.
type SqlcTaxPaymentAllocationRepository struct {
	pool *pgxpool.Pool
}

var _ interfaces.TaxPaymentAllocationRepository = (*SqlcTaxPaymentAllocationRepository)(nil)

// NewSqlcTaxPaymentAllocationRepository builds the repository over the RLS-subject pool.
func NewSqlcTaxPaymentAllocationRepository(pool *pgxpool.Pool) *SqlcTaxPaymentAllocationRepository {
	return &SqlcTaxPaymentAllocationRepository{pool: pool}
}

func (r *SqlcTaxPaymentAllocationRepository) inTx(ctx context.Context, tenantID sharedDomain.ID, fn func(ctx context.Context, q *taxdb.Queries) error) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, taxsqlc.NewQuerier(tx))
	})
}

func pgUUIDs(ids []sharedDomain.ID) []pgtype.UUID {
	out := make([]pgtype.UUID, len(ids))
	for i, id := range ids {
		out[i] = idToPgUUID(id)
	}
	return out
}

func (r *SqlcTaxPaymentAllocationRepository) LockInstallmentsForAllocation(ctx context.Context, tenantID sharedDomain.ID, ids []sharedDomain.ID) ([]interfaces.InstallmentForAllocation, error) {
	out := []interfaces.InstallmentForAllocation{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.LockTaxInstallmentsForAllocation(ctx, taxdb.LockTaxInstallmentsForAllocationParams{TenantID: idToPgUUID(tenantID), Ids: pgUUIDs(ids)})
		if err != nil {
			return fmt.Errorf("lock instalments: %w", err)
		}
		for _, row := range rows {
			out = append(out, interfaces.InstallmentForAllocation{
				ID: pgUUIDToID(row.ID), DossierID: pgUUIDToID(row.DossierID), Number: int(row.InstallmentNumber),
				DueDate: row.DueDate.Time.UTC(), Status: row.PaymentStatus, Amount: row.Amount, Paid: row.Paid,
				Currency: row.Currency, OwnerID: pgUUIDToID(row.TaxpayerOwnerID), AssetID: pgUUIDToID(row.TaxableAssetID),
				FiscalYear: int(row.FiscalYear), AccountingPost: row.AccountingPost, PropertyID: pgUUIDToIDPtr(row.PropertyID),
			})
		}
		return nil
	})
	return out, err
}

func (r *SqlcTaxPaymentAllocationRepository) PlannedForInstallments(ctx context.Context, tenantID sharedDomain.ID, ids []sharedDomain.ID) (map[sharedDomain.ID]int64, error) {
	out := map[sharedDomain.ID]int64{}
	if len(ids) == 0 {
		return out, nil
	}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.SumPlannedAllocationsForInstallments(ctx, taxdb.SumPlannedAllocationsForInstallmentsParams{TenantID: idToPgUUID(tenantID), Ids: pgUUIDs(ids)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out[pgUUIDToID(row.InstallmentID)] = row.Allocated
		}
		return nil
	})
	return out, err
}

func (r *SqlcTaxPaymentAllocationRepository) FindPlanForAsset(ctx context.Context, tenantID, ownerID, assetID sharedDomain.ID) (*sharedDomain.ID, *sharedDomain.ID, error) {
	var plan, version *sharedDomain.ID
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		row, err := q.FindFundingPlanForAsset(ctx, taxdb.FindFundingPlanForAssetParams{
			TenantID: idToPgUUID(tenantID), OwnerID: idToPgUUID(ownerID), AssetID: idToPgUUID(assetID)})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		plan, version = pgUUIDToIDPtr(row.PlanID), pgUUIDToIDPtr(row.VersionID)
		return nil
	})
	return plan, version, err
}

func (r *SqlcTaxPaymentAllocationRepository) Insert(ctx context.Context, allocations []*domain.TaxPaymentAllocation) error {
	if len(allocations) == 0 {
		return nil
	}
	return r.inTx(ctx, allocations[0].TenantID, func(ctx context.Context, q *taxdb.Queries) error {
		for _, a := range allocations {
			if _, err := q.InsertTaxPaymentAllocation(ctx, taxdb.InsertTaxPaymentAllocationParams{
				ID: idToPgUUID(a.ID), TenantID: idToPgUUID(a.TenantID), DisbursementID: idToPgUUID(a.DisbursementID),
				DossierID: idToPgUUID(a.DossierID), InstallmentID: idToPgUUID(a.InstallmentID), OwnerID: idToPgUUID(a.OwnerID),
				TaxableAssetID: idToPgUUID(a.TaxableAssetID), PropertyID: idPtrToPgUUID(a.PropertyID), PlanID: idPtrToPgUUID(a.PlanID),
				PlanVersionID: idPtrToPgUUID(a.PlanVersionID), AccountingPost: a.AccountingPost, Amount: a.Amount,
				FromReserveAmount: a.FromReserve, AdvanceAmount: a.Advance, Currency: a.Currency, CreatedBy: idToPgUUID(a.CreatedBy),
			}); err != nil {
				return fmt.Errorf("insert tax payment allocation: %w", err)
			}
		}
		return nil
	})
}

func allocationFromRow(row taxdb.TaxTaxPaymentAllocation) *domain.TaxPaymentAllocation {
	return &domain.TaxPaymentAllocation{
		ID: pgUUIDToID(row.ID), TenantID: pgUUIDToID(row.TenantID), DisbursementID: pgUUIDToID(row.DisbursementID),
		DossierID: pgUUIDToID(row.DossierID), InstallmentID: pgUUIDToID(row.InstallmentID), OwnerID: pgUUIDToID(row.OwnerID),
		TaxableAssetID: pgUUIDToID(row.TaxableAssetID), PropertyID: pgUUIDToIDPtr(row.PropertyID), PlanID: pgUUIDToIDPtr(row.PlanID),
		PlanVersionID: pgUUIDToIDPtr(row.PlanVersionID), AccountingPost: row.AccountingPost, Amount: row.Amount,
		FromReserve: row.FromReserveAmount, Advance: row.AdvanceAmount, Currency: row.Currency,
		Status: domain.TaxPaymentAllocationStatus(row.Status), LedgerTransactionID: pgUUIDToIDPtr(row.LedgerTransactionID),
		SentAt: utcPtr(tstzToTimePtr(row.SentAt)), CreatedBy: pgUUIDToID(row.CreatedBy),
	}
}

func (r *SqlcTaxPaymentAllocationRepository) ListByDisbursement(ctx context.Context, tenantID, disbursementID sharedDomain.ID, status domain.TaxPaymentAllocationStatus) ([]*domain.TaxPaymentAllocation, error) {
	out := []*domain.TaxPaymentAllocation{}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListTaxPaymentAllocationsByDisbursement(ctx, taxdb.ListTaxPaymentAllocationsByDisbursementParams{
			TenantID: idToPgUUID(tenantID), DisbursementID: idToPgUUID(disbursementID), Status: optText(string(status))})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, allocationFromRow(row))
		}
		return nil
	})
	return out, err
}

func (r *SqlcTaxPaymentAllocationRepository) MarkSent(ctx context.Context, tenantID, id sharedDomain.ID, ledgerTransactionID *sharedDomain.ID, at time.Time) (bool, error) {
	var n int64
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		var err error
		n, err = q.MarkTaxPaymentAllocationSent(ctx, taxdb.MarkTaxPaymentAllocationSentParams{
			LedgerTransactionID: idPtrToPgUUID(ledgerTransactionID), SentAt: pgTimestamptz(at.UTC()),
			TenantID: idToPgUUID(tenantID), ID: idToPgUUID(id)})
		return err
	})
	return n > 0, err
}

func (r *SqlcTaxPaymentAllocationRepository) ReleaseByDisbursement(ctx context.Context, tenantID, disbursementID sharedDomain.ID, at time.Time) (int64, error) {
	var n int64
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		var err error
		n, err = q.ReleaseTaxPaymentAllocations(ctx, taxdb.ReleaseTaxPaymentAllocationsParams{
			ReleasedAt: pgTimestamptz(at.UTC()), TenantID: idToPgUUID(tenantID), DisbursementID: idToPgUUID(disbursementID)})
		return err
	})
	return n, err
}

func (r *SqlcTaxPaymentAllocationRepository) RecomputeInstallmentPaid(ctx context.Context, tenantID, installmentID sharedDomain.ID) error {
	return r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		_, err := recomputePaid(ctx, q, tenantID, installmentID)
		return err
	})
}

func (r *SqlcTaxPaymentAllocationRepository) PlannedFromReserve(ctx context.Context, tenantID sharedDomain.ID, exclude *sharedDomain.ID, ownerIDs []sharedDomain.ID) (map[sharedDomain.ID]int64, error) {
	out := map[sharedDomain.ID]int64{}
	if len(ownerIDs) == 0 {
		return out, nil
	}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.SumPlannedFromReserveForOwners(ctx, taxdb.SumPlannedFromReserveForOwnersParams{
			TenantID: idToPgUUID(tenantID), OwnerIds: pgUUIDs(ownerIDs), ExcludeDisbursementID: optPgUUID(exclude)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out[pgUUIDToID(row.OwnerID)] = row.FromReserve
		}
		return nil
	})
	return out, err
}

func (r *SqlcTaxPaymentAllocationRepository) ListViews(ctx context.Context, tenantID sharedDomain.ID, f interfaces.TaxPaymentAllocationViewFilter) ([]interfaces.TaxPaymentAllocationView, error) {
	out := []interfaces.TaxPaymentAllocationView{}
	if f.DossierID == nil && len(f.DisbursementIDs) == 0 {
		return out, nil
	}
	err := r.inTx(ctx, tenantID, func(ctx context.Context, q *taxdb.Queries) error {
		rows, err := q.ListTaxPaymentAllocationViews(ctx, taxdb.ListTaxPaymentAllocationViewsParams{
			TenantID: idToPgUUID(tenantID), DossierID: optPgUUID(f.DossierID), DisbursementIds: pgUUIDs(f.DisbursementIDs)})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, interfaces.TaxPaymentAllocationView{
				ID: pgUUIDToID(row.ID), DisbursementID: pgUUIDToID(row.DisbursementID), DossierID: pgUUIDToID(row.DossierID),
				InstallmentID: pgUUIDToID(row.InstallmentID), OwnerID: pgUUIDToID(row.OwnerID), OwnerName: row.OwnerName,
				OwnerSalutation: row.OwnerSalutation, AssetLabel: row.AssetLabel, FiscalYear: int(row.FiscalYear),
				InstallmentNumber: int(row.InstallmentNumber), DueDate: row.DueDate.Time.UTC(), AccountingPost: row.AccountingPost,
				Amount: row.Amount, FromReserve: row.FromReserveAmount, Advance: row.AdvanceAmount, Currency: row.Currency,
				Status: row.Status, ReceiptStatus: row.ReceiptStatus, ReceiptID: pgUUIDToIDPtr(row.ReceiptID), ReceiptNumber: textVal(row.ReceiptNumber), SentAt: utcPtr(tstzToTimePtr(row.SentAt)),
				ReleasedAt: utcPtr(tstzToTimePtr(row.ReleasedAt)), CreatedAt: row.CreatedAt.Time.UTC(),
			})
		}
		return nil
	})
	return out, err
}
