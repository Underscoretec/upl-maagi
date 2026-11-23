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

// SalesListingRepository is the sqlc/pgx implementation of the sales listing
// repo. sales.listings is FORCE row-level security, so every query runs inside
// database.InTenantTx bound to salessqlc.NewQuerier(tx). Money/price and
// marketing blobs are jsonb (json.RawMessage passthrough); features/photos are
// jsonb string arrays (the domain types them as pq.StringArray — mapped via
// encoding/json); commission_rate/area_sqm are numeric (pgtype.Numeric ⇄
// float64). engagement_id is a nullable FK, so an empty value ID is written as
// SQL NULL.
type SalesListingRepository struct {
	pool *pgxpool.Pool
}

// NewSalesListingRepository creates a sqlc-backed sales listing repository.
func NewSalesListingRepository(pool *pgxpool.Pool) *SalesListingRepository {
	return &SalesListingRepository{pool: pool}
}

func (r *SalesListingRepository) Create(ctx context.Context, listing *salesDomain.SalesListing) error {
	params, err := listingCreateParams(listing)
	if err != nil {
		return err
	}
	return runInTenantTx(ctx, r.pool, listing.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return salessqlc.NewQuerier(tx).CreateSalesListing(ctx, params)
	})
}

func (r *SalesListingRepository) Update(ctx context.Context, listing *salesDomain.SalesListing) error {
	params, err := listingUpdateParams(listing)
	if err != nil {
		return err
	}
	return runInTenantTx(ctx, r.pool, listing.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		_, e := salessqlc.NewQuerier(tx).UpdateSalesListing(ctx, params)
		return e
	})
}

func (r *SalesListingRepository) FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*salesDomain.SalesListing, error) {
	var out *salesDomain.SalesListing
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		row, e := salessqlc.NewQuerier(tx).GetSalesListingByID(ctx, salesdb.GetSalesListingByIDParams{
			ID: idToPgUUID(id), TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		m, me := listingRowToDomain(row)
		if me != nil {
			return me
		}
		out = m
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("listing not found")
	}
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *SalesListingRepository) FindByEngagementID(ctx context.Context, engagementID, tenantID sharedDomain.ID) ([]*salesDomain.SalesListing, error) {
	return r.collect(ctx, tenantID, func(q *salesdb.Queries) ([]salesdb.SalesListing, error) {
		return q.ListSalesListingsByEngagement(ctx, salesdb.ListSalesListingsByEngagementParams{
			EngagementID: idToPgUUID(engagementID), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *SalesListingRepository) FindByPropertyID(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*salesDomain.SalesListing, error) {
	return r.collect(ctx, tenantID, func(q *salesdb.Queries) ([]salesdb.SalesListing, error) {
		return q.ListSalesListingsByProperty(ctx, salesdb.ListSalesListingsByPropertyParams{
			PropertyID: idToPgUUID(propertyID), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *SalesListingRepository) FindActiveListings(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*salesDomain.SalesListing, int64, error) {
	var items []*salesDomain.SalesListing
	var total int64
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		q := salessqlc.NewQuerier(tx)
		n, e := q.CountActiveSalesListings(ctx, idToPgUUID(tenantID))
		if e != nil {
			return e
		}
		total = n
		rows, e := q.ListActiveSalesListings(ctx, salesdb.ListActiveSalesListingsParams{
			TenantID: idToPgUUID(tenantID), Limit: int32(limit), Offset: int32(offset),
		})
		if e != nil {
			return e
		}
		items, e = listingRowsToDomain(rows)
		return e
	})
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *SalesListingRepository) List(ctx context.Context, tenantID sharedDomain.ID, filters *salesDomain.ListingFilters, limit, offset int) ([]*salesDomain.SalesListing, int64, error) {
	listParams := salesdb.ListSalesListingsParams{
		TenantID: idToPgUUID(tenantID),
		Lim:      int32(limit),
		Off:      int32(offset),
	}
	countParams := salesdb.CountSalesListingsParams{TenantID: idToPgUUID(tenantID)}
	if filters != nil {
		if filters.Status != nil {
			listParams.Status = pgText(string(*filters.Status))
			countParams.Status = pgText(string(*filters.Status))
		}
		if filters.PropertyID != nil {
			listParams.PropertyID = idToPgUUID(*filters.PropertyID)
			countParams.PropertyID = idToPgUUID(*filters.PropertyID)
		}
		if filters.EngagementID != nil {
			listParams.EngagementID = idToPgUUID(*filters.EngagementID)
			countParams.EngagementID = idToPgUUID(*filters.EngagementID)
		}
		if filters.Published != nil {
			listParams.Published = pgBool(*filters.Published)
			countParams.Published = pgBool(*filters.Published)
		}
		if filters.Bedrooms != nil {
			listParams.Bedrooms = pgInt4(*filters.Bedrooms)
			countParams.Bedrooms = pgInt4(*filters.Bedrooms)
		}
		if filters.Bathrooms != nil {
			listParams.Bathrooms = pgInt4(*filters.Bathrooms)
			countParams.Bathrooms = pgInt4(*filters.Bathrooms)
		}
		// MinPrice/MaxPrice skipped: price lives in the asking_price jsonb — the
		// retired repo also skipped these.
	}

	var items []*salesDomain.SalesListing
	var total int64
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		q := salessqlc.NewQuerier(tx)
		n, e := q.CountSalesListings(ctx, countParams)
		if e != nil {
			return e
		}
		total = n
		rows, e := q.ListSalesListings(ctx, listParams)
		if e != nil {
			return e
		}
		items, e = listingRowsToDomain(rows)
		return e
	})
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *SalesListingRepository) Delete(ctx context.Context, id, tenantID sharedDomain.ID) error {
	return runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		_, e := salessqlc.NewQuerier(tx).DeleteSalesListing(ctx, salesdb.DeleteSalesListingParams{
			ID: idToPgUUID(id), TenantID: idToPgUUID(tenantID),
		})
		return e
	})
}

func (r *SalesListingRepository) collect(ctx context.Context, tenantID sharedDomain.ID, fn func(*salesdb.Queries) ([]salesdb.SalesListing, error)) ([]*salesDomain.SalesListing, error) {
	var out []*salesDomain.SalesListing
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := fn(salessqlc.NewQuerier(tx))
		if e != nil {
			return e
		}
		out, e = listingRowsToDomain(rows)
		return e
	})
	return out, err
}

// --- mappers ----------------------------------------------------------------

func listingCreateParams(l *salesDomain.SalesListing) (salesdb.CreateSalesListingParams, error) {
	createdAt := l.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	updatedAt := l.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = createdAt
	}
	features, err := marshalStringArray(l.Features)
	if err != nil {
		return salesdb.CreateSalesListingParams{}, fmt.Errorf("features: %w", err)
	}
	photos, err := marshalStringArray(l.Photos)
	if err != nil {
		return salesdb.CreateSalesListingParams{}, fmt.Errorf("photos: %w", err)
	}
	return salesdb.CreateSalesListingParams{
		ID:                idToPgUUID(l.ID),
		TenantID:          idToPgUUID(l.TenantID),
		PropertyID:        idToPgUUID(l.PropertyID),
		EngagementID:      idOrNull(l.EngagementID),
		ListingType:       l.ListingType,
		Status:            string(l.Status),
		Title:             pgTextPtrEmpty(l.Title),
		Description:       pgTextPtrEmpty(l.Description),
		AskingPrice:       jsonbOrNull(l.AskingPrice),
		MinimumOffer:      jsonbOrNull(l.MinimumOffer),
		CommissionRate:    pgNumeric(l.CommissionRate),
		CommissionType:    pgTextPtrEmpty(l.CommissionType),
		Bedrooms:          pgInt4(l.Bedrooms),
		Bathrooms:         pgInt4(l.Bathrooms),
		AreaSqm:           pgNumeric(l.AreaSqm),
		YearBuilt:         pgInt4(l.YearBuilt),
		Features:          features,
		Photos:            photos,
		Published:         pgBool(l.Published),
		PublishedAt:       pgTimestamptzPtr(l.PublishedAt),
		ContactInfo:       jsonbOrNull(l.ContactInfo),
		ViewingRules:      jsonbOrNull(l.ViewingRules),
		MarketingChannels: jsonbOrNull(l.MarketingChannels),
		FeaturedUntil:     pgTimestamptzPtr(l.FeaturedUntil),
		ViewCount:         pgInt4(l.ViewCount),
		InquiryCount:      pgInt4(l.InquiryCount),
		ViewingCount:      pgInt4(l.ViewingCount),
		CreatedBy:         idToPgUUID(l.CreatedBy),
		UpdatedBy:         idToPgUUID(l.UpdatedBy),
		CreatedAt:         pgTimestamptz(createdAt),
		UpdatedAt:         pgTimestamptz(updatedAt),
		Version:           pgInt4(l.Version),
	}, nil
}

func listingUpdateParams(l *salesDomain.SalesListing) (salesdb.UpdateSalesListingParams, error) {
	features, err := marshalStringArray(l.Features)
	if err != nil {
		return salesdb.UpdateSalesListingParams{}, fmt.Errorf("features: %w", err)
	}
	photos, err := marshalStringArray(l.Photos)
	if err != nil {
		return salesdb.UpdateSalesListingParams{}, fmt.Errorf("photos: %w", err)
	}
	return salesdb.UpdateSalesListingParams{
		ID:                idToPgUUID(l.ID),
		PropertyID:        idToPgUUID(l.PropertyID),
		EngagementID:      idOrNull(l.EngagementID),
		ListingType:       l.ListingType,
		Status:            string(l.Status),
		Title:             pgTextPtrEmpty(l.Title),
		Description:       pgTextPtrEmpty(l.Description),
		AskingPrice:       jsonbOrNull(l.AskingPrice),
		MinimumOffer:      jsonbOrNull(l.MinimumOffer),
		CommissionRate:    pgNumeric(l.CommissionRate),
		CommissionType:    pgTextPtrEmpty(l.CommissionType),
		Bedrooms:          pgInt4(l.Bedrooms),
		Bathrooms:         pgInt4(l.Bathrooms),
		AreaSqm:           pgNumeric(l.AreaSqm),
		YearBuilt:         pgInt4(l.YearBuilt),
		Features:          features,
		Photos:            photos,
		Published:         pgBool(l.Published),
		PublishedAt:       pgTimestamptzPtr(l.PublishedAt),
		ContactInfo:       jsonbOrNull(l.ContactInfo),
		ViewingRules:      jsonbOrNull(l.ViewingRules),
		MarketingChannels: jsonbOrNull(l.MarketingChannels),
		FeaturedUntil:     pgTimestamptzPtr(l.FeaturedUntil),
		ViewCount:         pgInt4(l.ViewCount),
		InquiryCount:      pgInt4(l.InquiryCount),
		ViewingCount:      pgInt4(l.ViewingCount),
		UpdatedBy:         idToPgUUID(l.UpdatedBy),
		UpdatedAt:         pgTimestamptz(time.Now().UTC()),
		Version:           pgInt4(l.Version),
	}, nil
}

func listingRowToDomain(r salesdb.SalesListing) (*salesDomain.SalesListing, error) {
	l := &salesDomain.SalesListing{
		PropertyID:        pgUUIDToID(r.PropertyID),
		EngagementID:      pgUUIDToID(r.EngagementID),
		ListingType:       r.ListingType,
		Status:            salesDomain.ListingStatus(r.Status),
		Title:             pgTextVal(r.Title),
		Description:       pgTextVal(r.Description),
		AskingPrice:       rawOrNil(r.AskingPrice),
		MinimumOffer:      rawOrNil(r.MinimumOffer),
		CommissionRate:    numericToFloat(r.CommissionRate),
		CommissionType:    pgTextVal(r.CommissionType),
		Bedrooms:          pgInt4Val(r.Bedrooms),
		Bathrooms:         pgInt4Val(r.Bathrooms),
		AreaSqm:           numericToFloat(r.AreaSqm),
		YearBuilt:         pgInt4Val(r.YearBuilt),
		ContactInfo:       rawOrNil(r.ContactInfo),
		ViewingRules:      rawOrNil(r.ViewingRules),
		MarketingChannels: rawOrNil(r.MarketingChannels),
		Published:         pgBoolVal(r.Published),
		PublishedAt:       timePtrFromTz(r.PublishedAt),
		FeaturedUntil:     timePtrFromTz(r.FeaturedUntil),
		ViewCount:         pgInt4Val(r.ViewCount),
		InquiryCount:      pgInt4Val(r.InquiryCount),
		ViewingCount:      pgInt4Val(r.ViewingCount),
		Version:           pgInt4Val(r.Version),
	}
	l.ID = pgUUIDToID(r.ID)
	l.TenantID = pgUUIDToID(r.TenantID)
	l.CreatedBy = pgUUIDToID(r.CreatedBy)
	l.UpdatedBy = pgUUIDToID(r.UpdatedBy)
	l.CreatedAt = timeFromTz(r.CreatedAt)
	l.UpdatedAt = timeFromTz(r.UpdatedAt)
	if err := unmarshalStringArray(r.Features, &l.Features); err != nil {
		return nil, fmt.Errorf("features: %w", err)
	}
	if err := unmarshalStringArray(r.Photos, &l.Photos); err != nil {
		return nil, fmt.Errorf("photos: %w", err)
	}
	return l, nil
}

func listingRowsToDomain(rows []salesdb.SalesListing) ([]*salesDomain.SalesListing, error) {
	out := make([]*salesDomain.SalesListing, 0, len(rows))
	for i := range rows {
		m, err := listingRowToDomain(rows[i])
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}
