package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/rental/domain"
	rentalsqlc "maagi/internal/modules/rental/infrastructure/sqlc"
	rentaldb "maagi/internal/modules/rental/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// LeaseTransferRepositoryImpl implements LeaseTransferRepository on sqlc/pgx over
// the pilot pool. rental.lease_transfers is FORCE row-level security, so
// reads/writes run inside runInTenantTx (enlist-or-open). Money columns
// (new_monthly_rent, transfer_fee) are jsonb → the mapper (un)marshals *domain.Money.
type LeaseTransferRepositoryImpl struct {
	pool *pgxpool.Pool
}

// NewLeaseTransferRepository creates a new sqlc-backed lease transfer repository.
func NewLeaseTransferRepository(pool *pgxpool.Pool) domain.LeaseTransferRepository {
	return &LeaseTransferRepositoryImpl{pool: pool}
}

func leaseTransferToDomain(m rentaldb.RentalLeaseTransfer) (*domain.LeaseTransfer, error) {
	newRent, err := moneyFromJSON(m.NewMonthlyRent)
	if err != nil {
		return nil, fmt.Errorf("new_monthly_rent: %w", err)
	}
	fee, err := moneyFromJSON(m.TransferFee)
	if err != nil {
		return nil, fmt.Errorf("transfer_fee: %w", err)
	}
	return &domain.LeaseTransfer{
		ID:                pgUUIDToID(m.ID),
		TenantID:          pgUUIDToID(m.TenantID),
		LeaseID:           pgUUIDToID(m.LeaseID),
		FromRenterID:      pgUUIDToID(m.FromRenterID),
		ToRenterID:        pgUUIDToID(m.ToRenterID),
		TransferNumber:    int(m.TransferNumber),
		TransferType:      domain.TransferType(m.TransferType),
		Status:            domain.TransferStatus(m.Status),
		EffectiveDate:     dateFromPg(m.EffectiveDate),
		Description:       m.Description,
		DepositAction:     domain.DepositAction(m.DepositAction),
		NewMonthlyRent:    newRent,
		TransferFee:       fee,
		ApprovedBy:        pgUUIDToIDPtr(m.ApprovedBy),
		ApprovedAt:        timePtrFromTz(m.ApprovedAt),
		RejectedBy:        pgUUIDToIDPtr(m.RejectedBy),
		RejectedAt:        timePtrFromTz(m.RejectedAt),
		RejectionReason:   pgTextVal(m.RejectionReason),
		CompletedAt:       timePtrFromTz(m.CompletedAt),
		SignedContractURL: pgTextToPtr(m.SignedContractUrl),
		CreatedBy:         pgUUIDToID(m.CreatedBy),
		UpdatedBy:         pgUUIDToID(m.UpdatedBy),
		CreatedAt:         timeFromTz(m.CreatedAt),
		UpdatedAt:         timeFromTz(m.UpdatedAt),
		Version:           int(m.Version),
	}, nil
}

func (r *LeaseTransferRepositoryImpl) Create(ctx context.Context, transfer *domain.LeaseTransfer) error {
	newRent, err := moneyToJSON(transfer.NewMonthlyRent)
	if err != nil {
		return fmt.Errorf("new_monthly_rent: %w", err)
	}
	fee, err := moneyToJSON(transfer.TransferFee)
	if err != nil {
		return fmt.Errorf("transfer_fee: %w", err)
	}
	return runInTenantTx(ctx, r.pool, transfer.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		q := rentalsqlc.NewQuerier(tx)
		// Auto-generate the per-lease transfer number (MAX+1), matching the retired
		// GORM path — inside the same tx so it is consistent under concurrency.
		maxNum, e := q.GetMaxTransferNumber(ctx, rentaldb.GetMaxTransferNumberParams{
			TenantID: idToPgUUID(transfer.TenantID),
			LeaseID:  idToPgUUID(transfer.LeaseID),
		})
		if e != nil {
			return fmt.Errorf("failed to compute transfer number: %w", e)
		}
		transfer.TransferNumber = int(maxNum) + 1
		if e := q.CreateLeaseTransfer(ctx, rentaldb.CreateLeaseTransferParams{
			ID:                idToPgUUID(transfer.ID),
			TenantID:          idToPgUUID(transfer.TenantID),
			LeaseID:           idToPgUUID(transfer.LeaseID),
			TransferNumber:    int32(transfer.TransferNumber),
			FromRenterID:      idToPgUUID(transfer.FromRenterID),
			ToRenterID:        idToPgUUID(transfer.ToRenterID),
			TransferType:      string(transfer.TransferType),
			Status:            string(transfer.Status),
			EffectiveDate:     pgDate(transfer.EffectiveDate),
			Description:       transfer.Description,
			DepositAction:     string(transfer.DepositAction),
			NewMonthlyRent:    newRent,
			TransferFee:       fee,
			ApprovedBy:        idPtrToPgUUID(transfer.ApprovedBy),
			ApprovedAt:        pgTimestamptzPtr(transfer.ApprovedAt),
			RejectedBy:        idPtrToPgUUID(transfer.RejectedBy),
			RejectedAt:        pgTimestamptzPtr(transfer.RejectedAt),
			RejectionReason:   pgText(transfer.RejectionReason),
			CompletedAt:       pgTimestamptzPtr(transfer.CompletedAt),
			SignedContractUrl: pgTextPtr(transfer.SignedContractURL),
			CreatedBy:         idToPgUUID(transfer.CreatedBy),
			UpdatedBy:         idToPgUUID(transfer.UpdatedBy),
			CreatedAt:         pgTimestamptzOrNow(transfer.CreatedAt),
			UpdatedAt:         pgTimestamptzOrNow(transfer.UpdatedAt),
			Version:           int32(transfer.Version),
		}); e != nil {
			return fmt.Errorf("failed to create lease transfer: %w", e)
		}
		return nil
	})
}

func (r *LeaseTransferRepositoryImpl) findOne(ctx context.Context, tenant string, fn func(*rentaldb.Queries) ([]rentaldb.RentalLeaseTransfer, error)) (*domain.LeaseTransfer, error) {
	var out *domain.LeaseTransfer
	err := runInTenantTx(ctx, r.pool, tenant, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := fn(rentalsqlc.NewQuerier(tx))
		if e != nil {
			return e
		}
		if len(rows) == 0 {
			return nil
		}
		t, e := leaseTransferToDomain(rows[0])
		if e != nil {
			return e
		}
		out = t
		return nil
	})
	if err != nil {
		return nil, err
	}
	if out == nil {
		return nil, fmt.Errorf("lease transfer not found")
	}
	return out, nil
}

func (r *LeaseTransferRepositoryImpl) findMany(ctx context.Context, tenant string, fn func(*rentaldb.Queries) ([]rentaldb.RentalLeaseTransfer, error)) ([]*domain.LeaseTransfer, error) {
	var out []*domain.LeaseTransfer
	err := runInTenantTx(ctx, r.pool, tenant, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := fn(rentalsqlc.NewQuerier(tx))
		if e != nil {
			return e
		}
		for i := range rows {
			t, e := leaseTransferToDomain(rows[i])
			if e != nil {
				return e
			}
			out = append(out, t)
		}
		return nil
	})
	return out, err
}

func (r *LeaseTransferRepositoryImpl) GetByID(ctx context.Context, id sharedDomain.ID) (*domain.LeaseTransfer, error) {
	return r.findOne(ctx, database.TenantFromContext(ctx), func(q *rentaldb.Queries) ([]rentaldb.RentalLeaseTransfer, error) {
		return q.GetLeaseTransferByID(ctx, idToPgUUID(id))
	})
}

func (r *LeaseTransferRepositoryImpl) GetByIDWithTenant(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.LeaseTransfer, error) {
	return r.findOne(ctx, tenantID.String(), func(q *rentaldb.Queries) ([]rentaldb.RentalLeaseTransfer, error) {
		return q.GetLeaseTransferByIDTenant(ctx, rentaldb.GetLeaseTransferByIDTenantParams{ID: idToPgUUID(id), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *LeaseTransferRepositoryImpl) Update(ctx context.Context, transfer *domain.LeaseTransfer) error {
	newRent, err := moneyToJSON(transfer.NewMonthlyRent)
	if err != nil {
		return fmt.Errorf("new_monthly_rent: %w", err)
	}
	fee, err := moneyToJSON(transfer.TransferFee)
	if err != nil {
		return fmt.Errorf("transfer_fee: %w", err)
	}
	return runInTenantTx(ctx, r.pool, transfer.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		if e := rentalsqlc.NewQuerier(tx).UpdateLeaseTransfer(ctx, rentaldb.UpdateLeaseTransferParams{
			ID:                idToPgUUID(transfer.ID),
			TransferType:      string(transfer.TransferType),
			Status:            string(transfer.Status),
			EffectiveDate:     pgDate(transfer.EffectiveDate),
			Description:       transfer.Description,
			DepositAction:     string(transfer.DepositAction),
			NewMonthlyRent:    newRent,
			TransferFee:       fee,
			ApprovedBy:        idPtrToPgUUID(transfer.ApprovedBy),
			ApprovedAt:        pgTimestamptzPtr(transfer.ApprovedAt),
			RejectedBy:        idPtrToPgUUID(transfer.RejectedBy),
			RejectedAt:        pgTimestamptzPtr(transfer.RejectedAt),
			RejectionReason:   pgText(transfer.RejectionReason),
			CompletedAt:       pgTimestamptzPtr(transfer.CompletedAt),
			SignedContractUrl: pgTextPtr(transfer.SignedContractURL),
			UpdatedBy:         idToPgUUID(transfer.UpdatedBy),
			Version:           int32(transfer.Version),
		}); e != nil {
			return fmt.Errorf("failed to update lease transfer: %w", e)
		}
		return nil
	})
}

func (r *LeaseTransferRepositoryImpl) FindByLeaseID(ctx context.Context, leaseID, tenantID sharedDomain.ID) ([]*domain.LeaseTransfer, error) {
	return r.findMany(ctx, tenantID.String(), func(q *rentaldb.Queries) ([]rentaldb.RentalLeaseTransfer, error) {
		return q.ListLeaseTransfersByLease(ctx, rentaldb.ListLeaseTransfersByLeaseParams{LeaseID: idToPgUUID(leaseID), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *LeaseTransferRepositoryImpl) FindByStatus(ctx context.Context, status domain.TransferStatus, tenantID sharedDomain.ID) ([]*domain.LeaseTransfer, error) {
	return r.findMany(ctx, tenantID.String(), func(q *rentaldb.Queries) ([]rentaldb.RentalLeaseTransfer, error) {
		return q.ListLeaseTransfersByStatus(ctx, rentaldb.ListLeaseTransfersByStatusParams{Status: string(status), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *LeaseTransferRepositoryImpl) FindByRenterID(ctx context.Context, renterID, tenantID sharedDomain.ID) ([]*domain.LeaseTransfer, error) {
	return r.findMany(ctx, tenantID.String(), func(q *rentaldb.Queries) ([]rentaldb.RentalLeaseTransfer, error) {
		return q.ListLeaseTransfersByRenter(ctx, rentaldb.ListLeaseTransfersByRenterParams{FromRenterID: idToPgUUID(renterID), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *LeaseTransferRepositoryImpl) CountByLeaseID(ctx context.Context, leaseID, tenantID sharedDomain.ID) (int64, error) {
	var count int64
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		c, e := rentalsqlc.NewQuerier(tx).CountLeaseTransfersByLease(ctx, rentaldb.CountLeaseTransfersByLeaseParams{LeaseID: idToPgUUID(leaseID), TenantID: idToPgUUID(tenantID)})
		if e != nil {
			return e
		}
		count = c
		return nil
	})
	return count, err
}
