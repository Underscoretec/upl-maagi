package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	salesDomain "maagi/internal/modules/sales/domain"
	salessqlc "maagi/internal/modules/sales/infrastructure/sqlc"
	salesdb "maagi/internal/modules/sales/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
)

// SalesViewingRepository is the sqlc/pgx implementation of the sales viewing
// repo. sales.viewings is FORCE row-level security, so every query runs inside
// database.InTenantTx bound to salessqlc.NewQuerier(tx).
type SalesViewingRepository struct {
	pool *pgxpool.Pool
}

// NewSalesViewingRepository creates a sqlc-backed sales viewing repository.
func NewSalesViewingRepository(pool *pgxpool.Pool) *SalesViewingRepository {
	return &SalesViewingRepository{pool: pool}
}

func (r *SalesViewingRepository) Create(ctx context.Context, v *salesDomain.SalesViewing) error {
	return runInTenantTx(ctx, r.pool, v.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return salessqlc.NewQuerier(tx).CreateSalesViewing(ctx, viewingCreateParams(v))
	})
}

func (r *SalesViewingRepository) Update(ctx context.Context, v *salesDomain.SalesViewing) error {
	return runInTenantTx(ctx, r.pool, v.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		_, e := salessqlc.NewQuerier(tx).UpdateSalesViewing(ctx, viewingUpdateParams(v))
		return e
	})
}

func (r *SalesViewingRepository) FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*salesDomain.SalesViewing, error) {
	var out *salesDomain.SalesViewing
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		row, e := salessqlc.NewQuerier(tx).GetSalesViewingByID(ctx, salesdb.GetSalesViewingByIDParams{
			ID: idToPgUUID(id), TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		out = viewingRowToDomain(row)
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("viewing not found")
	}
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *SalesViewingRepository) FindByListingID(ctx context.Context, listingID, tenantID sharedDomain.ID) ([]*salesDomain.SalesViewing, error) {
	return r.collect(ctx, tenantID, func(q *salesdb.Queries) ([]salesdb.SalesViewing, error) {
		return q.ListSalesViewingsByListing(ctx, salesdb.ListSalesViewingsByListingParams{
			ListingID: idToPgUUID(listingID), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *SalesViewingRepository) FindByEngagementID(ctx context.Context, engagementID, tenantID sharedDomain.ID) ([]*salesDomain.SalesViewing, error) {
	return r.collect(ctx, tenantID, func(q *salesdb.Queries) ([]salesdb.SalesViewing, error) {
		return q.ListSalesViewingsByEngagement(ctx, salesdb.ListSalesViewingsByEngagementParams{
			EngagementID: idToPgUUID(engagementID), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *SalesViewingRepository) FindUpcomingViewings(ctx context.Context, listingID, tenantID sharedDomain.ID, afterTime time.Time) ([]*salesDomain.SalesViewing, error) {
	return r.collect(ctx, tenantID, func(q *salesdb.Queries) ([]salesdb.SalesViewing, error) {
		return q.ListUpcomingSalesViewings(ctx, salesdb.ListUpcomingSalesViewingsParams{
			ListingID: idToPgUUID(listingID), TenantID: idToPgUUID(tenantID), ScheduledAt: pgTimestamptz(afterTime),
		})
	})
}

func (r *SalesViewingRepository) FindViewingsByDateRange(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time) ([]*salesDomain.SalesViewing, error) {
	return r.collect(ctx, tenantID, func(q *salesdb.Queries) ([]salesdb.SalesViewing, error) {
		return q.ListSalesViewingsByDateRange(ctx, salesdb.ListSalesViewingsByDateRangeParams{
			TenantID: idToPgUUID(tenantID), ScheduledAt: pgTimestamptz(startDate), ScheduledAt_2: pgTimestamptz(endDate),
		})
	})
}

func (r *SalesViewingRepository) List(ctx context.Context, tenantID sharedDomain.ID, filters *salesDomain.ViewingFilters, limit, offset int) ([]*salesDomain.SalesViewing, int64, error) {
	listParams := salesdb.ListSalesViewingsParams{
		TenantID: idToPgUUID(tenantID),
		Lim:      int32(limit),
		Off:      int32(offset),
	}
	countParams := salesdb.CountSalesViewingsParams{TenantID: idToPgUUID(tenantID)}
	if filters != nil {
		if filters.Status != nil {
			listParams.Status = pgText(string(*filters.Status))
			countParams.Status = pgText(string(*filters.Status))
		}
		if filters.ViewingType != nil {
			listParams.ViewingType = pgText(string(*filters.ViewingType))
			countParams.ViewingType = pgText(string(*filters.ViewingType))
		}
		if filters.ListingID != nil {
			listParams.ListingID = idToPgUUID(*filters.ListingID)
			countParams.ListingID = idToPgUUID(*filters.ListingID)
		}
		if filters.EngagementID != nil {
			listParams.EngagementID = idToPgUUID(*filters.EngagementID)
			countParams.EngagementID = idToPgUUID(*filters.EngagementID)
		}
		if filters.ViewerID != nil {
			listParams.ViewerID = idToPgUUID(*filters.ViewerID)
			countParams.ViewerID = idToPgUUID(*filters.ViewerID)
		}
		if filters.StartDate != nil {
			listParams.StartDate = pgTimestamptz(*filters.StartDate)
			countParams.StartDate = pgTimestamptz(*filters.StartDate)
		}
		if filters.EndDate != nil {
			listParams.EndDate = pgTimestamptz(*filters.EndDate)
			countParams.EndDate = pgTimestamptz(*filters.EndDate)
		}
	}

	var items []*salesDomain.SalesViewing
	var total int64
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		q := salessqlc.NewQuerier(tx)
		n, e := q.CountSalesViewings(ctx, countParams)
		if e != nil {
			return e
		}
		total = n
		rows, e := q.ListSalesViewings(ctx, listParams)
		if e != nil {
			return e
		}
		items = viewingRowsToDomain(rows)
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *SalesViewingRepository) Delete(ctx context.Context, id, tenantID sharedDomain.ID) error {
	return runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		_, e := salessqlc.NewQuerier(tx).DeleteSalesViewing(ctx, salesdb.DeleteSalesViewingParams{
			ID: idToPgUUID(id), TenantID: idToPgUUID(tenantID),
		})
		return e
	})
}

func (r *SalesViewingRepository) collect(ctx context.Context, tenantID sharedDomain.ID, fn func(*salesdb.Queries) ([]salesdb.SalesViewing, error)) ([]*salesDomain.SalesViewing, error) {
	var out []*salesDomain.SalesViewing
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := fn(salessqlc.NewQuerier(tx))
		if e != nil {
			return e
		}
		out = viewingRowsToDomain(rows)
		return nil
	})
	return out, err
}

// --- mappers ----------------------------------------------------------------

func viewingCreateParams(v *salesDomain.SalesViewing) salesdb.CreateSalesViewingParams {
	createdAt := v.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	updatedAt := v.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = createdAt
	}
	return salesdb.CreateSalesViewingParams{
		ID:              idToPgUUID(v.ID),
		TenantID:        idToPgUUID(v.TenantID),
		ListingID:       idToPgUUID(v.ListingID),
		EngagementID:    idOrNull(v.EngagementID),
		ViewerName:      v.ViewerName,
		ViewerPhone:     pgTextPtrEmpty(v.ViewerPhone),
		ViewerEmail:     pgTextPtrEmpty(v.ViewerEmail),
		ViewerID:        idPtrToPgUUID(v.ViewerID),
		ScheduledAt:     pgTimestamptz(v.ScheduledAt),
		DurationMinutes: pgInt4(v.DurationMinutes),
		ViewingType:     pgText(string(v.ViewingType)),
		Status:          string(v.Status),
		Feedback:        pgTextPtrEmpty(v.Feedback),
		Rating:          pgInt4Ptr(v.Rating),
		AgentNotes:      pgTextPtrEmpty(v.AgentNotes),
		CreatedBy:       idToPgUUID(v.CreatedBy),
		UpdatedBy:       idToPgUUID(v.UpdatedBy),
		CreatedAt:       pgTimestamptz(createdAt),
		UpdatedAt:       pgTimestamptz(updatedAt),
		Version:         pgInt4(v.Version),
	}
}

func viewingUpdateParams(v *salesDomain.SalesViewing) salesdb.UpdateSalesViewingParams {
	return salesdb.UpdateSalesViewingParams{
		ID:              idToPgUUID(v.ID),
		ListingID:       idToPgUUID(v.ListingID),
		EngagementID:    idOrNull(v.EngagementID),
		ViewerName:      v.ViewerName,
		ViewerPhone:     pgTextPtrEmpty(v.ViewerPhone),
		ViewerEmail:     pgTextPtrEmpty(v.ViewerEmail),
		ViewerID:        idPtrToPgUUID(v.ViewerID),
		ScheduledAt:     pgTimestamptz(v.ScheduledAt),
		DurationMinutes: pgInt4(v.DurationMinutes),
		ViewingType:     pgText(string(v.ViewingType)),
		Status:          string(v.Status),
		Feedback:        pgTextPtrEmpty(v.Feedback),
		Rating:          pgInt4Ptr(v.Rating),
		AgentNotes:      pgTextPtrEmpty(v.AgentNotes),
		UpdatedBy:       idToPgUUID(v.UpdatedBy),
		UpdatedAt:       pgTimestamptz(time.Now().UTC()),
		Version:         pgInt4(v.Version),
	}
}

func viewingRowToDomain(r salesdb.SalesViewing) *salesDomain.SalesViewing {
	v := &salesDomain.SalesViewing{
		ListingID:       pgUUIDToID(r.ListingID),
		EngagementID:    pgUUIDToID(r.EngagementID),
		ViewerID:        pgUUIDToIDPtr(r.ViewerID),
		ViewerName:      r.ViewerName,
		ViewerPhone:     pgTextVal(r.ViewerPhone),
		ViewerEmail:     pgTextVal(r.ViewerEmail),
		ScheduledAt:     timeFromTz(r.ScheduledAt),
		DurationMinutes: pgInt4Val(r.DurationMinutes),
		ViewingType:     salesDomain.ViewingType(pgTextVal(r.ViewingType)),
		Status:          salesDomain.ViewingStatus(r.Status),
		Feedback:        pgTextVal(r.Feedback),
		Rating:          intPtrFromPg(r.Rating),
		AgentNotes:      pgTextVal(r.AgentNotes),
		Version:         pgInt4Val(r.Version),
	}
	v.ID = pgUUIDToID(r.ID)
	v.TenantID = pgUUIDToID(r.TenantID)
	v.CreatedBy = pgUUIDToID(r.CreatedBy)
	v.UpdatedBy = pgUUIDToID(r.UpdatedBy)
	v.CreatedAt = timeFromTz(r.CreatedAt)
	v.UpdatedAt = timeFromTz(r.UpdatedAt)
	return v
}

func viewingRowsToDomain(rows []salesdb.SalesViewing) []*salesDomain.SalesViewing {
	out := make([]*salesDomain.SalesViewing, 0, len(rows))
	for i := range rows {
		out = append(out, viewingRowToDomain(rows[i]))
	}
	return out
}
