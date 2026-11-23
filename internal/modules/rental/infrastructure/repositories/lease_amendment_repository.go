package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	rentalDomain "maagi/internal/modules/rental/domain"
	rentalsqlc "maagi/internal/modules/rental/infrastructure/sqlc"
	rentaldb "maagi/internal/modules/rental/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// LeaseAmendmentRepositoryImpl implements LeaseAmendmentRepository on sqlc/pgx over
// the pilot pool. rental.lease_amendments is FORCE row-level security; reads/writes
// run inside runInTenantTx (enlist-or-open). Money columns (previous_rent, new_rent)
// and term_changes are jsonb; effective_date/*_end_date are DATE columns.
type LeaseAmendmentRepositoryImpl struct {
	pool *pgxpool.Pool
}

// NewLeaseAmendmentRepository creates a new sqlc-backed lease amendment repository.
func NewLeaseAmendmentRepository(pool *pgxpool.Pool) rentalDomain.LeaseAmendmentRepository {
	return &LeaseAmendmentRepositoryImpl{pool: pool}
}

func leaseAmendmentToDomain(m rentaldb.RentalLeaseAmendment) (*rentalDomain.LeaseAmendment, error) {
	prevRent, err := moneyFromJSON(m.PreviousRent)
	if err != nil {
		return nil, fmt.Errorf("previous_rent: %w", err)
	}
	newRent, err := moneyFromJSON(m.NewRent)
	if err != nil {
		return nil, fmt.Errorf("new_rent: %w", err)
	}
	a := &rentalDomain.LeaseAmendment{
		LeaseID:           pgUUIDToID(m.LeaseID),
		AmendmentNumber:   m.AmendmentNumber,
		EffectiveDate:     dateFromPg(m.EffectiveDate),
		Description:       m.Description,
		AmendmentType:     rentalDomain.AmendmentType(m.AmendmentType),
		PreviousRent:      prevRent,
		NewRent:           newRent,
		PreviousEndDate:   datePtrFromPg(m.PreviousEndDate),
		NewEndDate:        datePtrFromPg(m.NewEndDate),
		Status:            rentalDomain.AmendmentStatus(m.Status),
		ApprovedBy:        pgUUIDToIDPtr(m.ApprovedBy),
		ApprovedAt:        timePtrFromTz(m.ApprovedAt),
		RejectedBy:        pgUUIDToIDPtr(m.RejectedBy),
		RejectedAt:        timePtrFromTz(m.RejectedAt),
		RejectionReason:   pgTextVal(m.RejectionReason),
		SignedContractURL: pgTextToPtr(m.SignedContractUrl),
		CreatedBy:         pgUUIDToID(m.CreatedBy),
		UpdatedBy:         pgUUIDToID(m.UpdatedBy),
	}
	if err := unmarshalJSON(m.TermChanges, &a.TermChanges); err != nil {
		return nil, fmt.Errorf("term_changes: %w", err)
	}
	// AggregateRoot / Entity promoted fields.
	a.ID = pgUUIDToID(m.ID)
	a.TenantID = pgUUIDToID(m.TenantID)
	a.CreatedAt = timeFromTz(m.CreatedAt)
	a.UpdatedAt = timeFromTz(m.UpdatedAt)
	if m.Version.Valid {
		a.Version = int(m.Version.Int32)
	}
	return a, nil
}

func (r *LeaseAmendmentRepositoryImpl) createParams(a *rentalDomain.LeaseAmendment) (rentaldb.CreateLeaseAmendmentParams, error) {
	prevRent, err := moneyToJSON(a.PreviousRent)
	if err != nil {
		return rentaldb.CreateLeaseAmendmentParams{}, fmt.Errorf("previous_rent: %w", err)
	}
	newRent, err := moneyToJSON(a.NewRent)
	if err != nil {
		return rentaldb.CreateLeaseAmendmentParams{}, fmt.Errorf("new_rent: %w", err)
	}
	var termChanges []byte
	if len(a.TermChanges) > 0 {
		if termChanges, err = marshalJSON(a.TermChanges); err != nil {
			return rentaldb.CreateLeaseAmendmentParams{}, fmt.Errorf("term_changes: %w", err)
		}
	}
	return rentaldb.CreateLeaseAmendmentParams{
		ID:                idToPgUUID(a.ID),
		TenantID:          idToPgUUID(a.TenantID),
		LeaseID:           idToPgUUID(a.LeaseID),
		AmendmentNumber:   a.AmendmentNumber,
		EffectiveDate:     pgDate(a.EffectiveDate),
		Description:       a.Description,
		AmendmentType:     string(a.AmendmentType),
		PreviousRent:      prevRent,
		NewRent:           newRent,
		PreviousEndDate:   pgDatePtr(a.PreviousEndDate),
		NewEndDate:        pgDatePtr(a.NewEndDate),
		TermChanges:       termChanges,
		Status:            string(a.Status),
		ApprovedBy:        idPtrToPgUUID(a.ApprovedBy),
		ApprovedAt:        pgTimestamptzPtr(a.ApprovedAt),
		RejectedBy:        idPtrToPgUUID(a.RejectedBy),
		RejectedAt:        pgTimestamptzPtr(a.RejectedAt),
		RejectionReason:   pgText(a.RejectionReason),
		SignedContractUrl: pgTextPtr(a.SignedContractURL),
		CreatedBy:         idToPgUUID(a.CreatedBy),
		UpdatedBy:         idToPgUUID(a.UpdatedBy),
		CreatedAt:         pgTimestamptzOrNow(a.CreatedAt),
		UpdatedAt:         pgTimestamptzOrNow(a.UpdatedAt),
	}, nil
}

func (r *LeaseAmendmentRepositoryImpl) Create(ctx context.Context, a *rentalDomain.LeaseAmendment) error {
	params, err := r.createParams(a)
	if err != nil {
		return err
	}
	return runInTenantTx(ctx, r.pool, a.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return rentalsqlc.NewQuerier(tx).CreateLeaseAmendment(ctx, params)
	})
}

func (r *LeaseAmendmentRepositoryImpl) findOne(ctx context.Context, tenant string, fn func(*rentaldb.Queries) ([]rentaldb.RentalLeaseAmendment, error)) (*rentalDomain.LeaseAmendment, error) {
	var out *rentalDomain.LeaseAmendment
	err := runInTenantTx(ctx, r.pool, tenant, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := fn(rentalsqlc.NewQuerier(tx))
		if e != nil {
			return e
		}
		if len(rows) == 0 {
			return nil
		}
		a, e := leaseAmendmentToDomain(rows[0])
		if e != nil {
			return e
		}
		out = a
		return nil
	})
	if err != nil {
		return nil, err
	}
	if out == nil {
		return nil, fmt.Errorf("amendment not found")
	}
	return out, nil
}

func (r *LeaseAmendmentRepositoryImpl) findMany(ctx context.Context, tenant string, fn func(*rentaldb.Queries) ([]rentaldb.RentalLeaseAmendment, error)) ([]*rentalDomain.LeaseAmendment, error) {
	var out []*rentalDomain.LeaseAmendment
	err := runInTenantTx(ctx, r.pool, tenant, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := fn(rentalsqlc.NewQuerier(tx))
		if e != nil {
			return e
		}
		for i := range rows {
			a, e := leaseAmendmentToDomain(rows[i])
			if e != nil {
				return e
			}
			out = append(out, a)
		}
		return nil
	})
	return out, err
}

func (r *LeaseAmendmentRepositoryImpl) GetByID(ctx context.Context, id domain.ID) (*rentalDomain.LeaseAmendment, error) {
	return r.findOne(ctx, database.TenantFromContext(ctx), func(q *rentaldb.Queries) ([]rentaldb.RentalLeaseAmendment, error) {
		return q.GetLeaseAmendmentByID(ctx, idToPgUUID(id))
	})
}

func (r *LeaseAmendmentRepositoryImpl) GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*rentalDomain.LeaseAmendment, error) {
	return r.findOne(ctx, tenantID.String(), func(q *rentaldb.Queries) ([]rentaldb.RentalLeaseAmendment, error) {
		return q.GetLeaseAmendmentByIDTenant(ctx, rentaldb.GetLeaseAmendmentByIDTenantParams{ID: idToPgUUID(id), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *LeaseAmendmentRepositoryImpl) Update(ctx context.Context, a *rentalDomain.LeaseAmendment) error {
	prevRent, err := moneyToJSON(a.PreviousRent)
	if err != nil {
		return fmt.Errorf("previous_rent: %w", err)
	}
	newRent, err := moneyToJSON(a.NewRent)
	if err != nil {
		return fmt.Errorf("new_rent: %w", err)
	}
	var termChanges []byte
	if len(a.TermChanges) > 0 {
		if termChanges, err = marshalJSON(a.TermChanges); err != nil {
			return fmt.Errorf("term_changes: %w", err)
		}
	}
	return runInTenantTx(ctx, r.pool, a.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return rentalsqlc.NewQuerier(tx).UpdateLeaseAmendment(ctx, rentaldb.UpdateLeaseAmendmentParams{
			ID:                idToPgUUID(a.ID),
			AmendmentNumber:   a.AmendmentNumber,
			EffectiveDate:     pgDate(a.EffectiveDate),
			Description:       a.Description,
			AmendmentType:     string(a.AmendmentType),
			PreviousRent:      prevRent,
			NewRent:           newRent,
			PreviousEndDate:   pgDatePtr(a.PreviousEndDate),
			NewEndDate:        pgDatePtr(a.NewEndDate),
			TermChanges:       termChanges,
			Status:            string(a.Status),
			ApprovedBy:        idPtrToPgUUID(a.ApprovedBy),
			ApprovedAt:        pgTimestamptzPtr(a.ApprovedAt),
			RejectedBy:        idPtrToPgUUID(a.RejectedBy),
			RejectedAt:        pgTimestamptzPtr(a.RejectedAt),
			RejectionReason:   pgText(a.RejectionReason),
			SignedContractUrl: pgTextPtr(a.SignedContractURL),
			UpdatedBy:         idToPgUUID(a.UpdatedBy),
		})
	})
}

func (r *LeaseAmendmentRepositoryImpl) FindByLeaseID(ctx context.Context, leaseID, tenantID domain.ID) ([]*rentalDomain.LeaseAmendment, error) {
	return r.findMany(ctx, tenantID.String(), func(q *rentaldb.Queries) ([]rentaldb.RentalLeaseAmendment, error) {
		return q.ListLeaseAmendmentsByLease(ctx, rentaldb.ListLeaseAmendmentsByLeaseParams{LeaseID: idToPgUUID(leaseID), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *LeaseAmendmentRepositoryImpl) FindByStatus(ctx context.Context, status rentalDomain.AmendmentStatus, tenantID domain.ID) ([]*rentalDomain.LeaseAmendment, error) {
	return r.findMany(ctx, tenantID.String(), func(q *rentaldb.Queries) ([]rentaldb.RentalLeaseAmendment, error) {
		return q.ListLeaseAmendmentsByStatus(ctx, rentaldb.ListLeaseAmendmentsByStatusParams{Status: string(status), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *LeaseAmendmentRepositoryImpl) CountByLeaseID(ctx context.Context, leaseID, tenantID domain.ID) (int64, error) {
	var count int64
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		c, e := rentalsqlc.NewQuerier(tx).CountLeaseAmendmentsByLease(ctx, rentaldb.CountLeaseAmendmentsByLeaseParams{LeaseID: idToPgUUID(leaseID), TenantID: idToPgUUID(tenantID)})
		if e != nil {
			return e
		}
		count = c
		return nil
	})
	return count, err
}
