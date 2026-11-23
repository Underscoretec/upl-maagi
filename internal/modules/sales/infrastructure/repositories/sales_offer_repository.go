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

// SalesOfferRepository is the sqlc/pgx implementation of the sales offer repo.
// sales.offers is FORCE row-level security, so every query runs inside
// database.InTenantTx bound to salessqlc.NewQuerier(tx).
type SalesOfferRepository struct {
	pool *pgxpool.Pool
}

// NewSalesOfferRepository creates a sqlc-backed sales offer repository.
func NewSalesOfferRepository(pool *pgxpool.Pool) *SalesOfferRepository {
	return &SalesOfferRepository{pool: pool}
}

func (r *SalesOfferRepository) Create(ctx context.Context, offer *salesDomain.SalesOffer) error {
	return runInTenantTx(ctx, r.pool, offer.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return salessqlc.NewQuerier(tx).CreateSalesOffer(ctx, offerCreateParams(offer))
	})
}

func (r *SalesOfferRepository) Update(ctx context.Context, offer *salesDomain.SalesOffer) error {
	return runInTenantTx(ctx, r.pool, offer.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		_, err := salessqlc.NewQuerier(tx).UpdateSalesOffer(ctx, offerUpdateParams(offer))
		return err
	})
}

func (r *SalesOfferRepository) FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*salesDomain.SalesOffer, error) {
	var out *salesDomain.SalesOffer
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		row, e := salessqlc.NewQuerier(tx).GetSalesOfferByID(ctx, salesdb.GetSalesOfferByIDParams{
			ID: idToPgUUID(id), TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		out = offerRowToDomain(row)
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("offer not found")
	}
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *SalesOfferRepository) FindByListingID(ctx context.Context, listingID, tenantID sharedDomain.ID) ([]*salesDomain.SalesOffer, error) {
	return r.collect(ctx, tenantID, func(q *salesdb.Queries) ([]salesdb.SalesOffer, error) {
		return q.ListSalesOffersByListing(ctx, salesdb.ListSalesOffersByListingParams{
			ListingID: idToPgUUID(listingID), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *SalesOfferRepository) FindByEngagementID(ctx context.Context, engagementID, tenantID sharedDomain.ID) ([]*salesDomain.SalesOffer, error) {
	return r.collect(ctx, tenantID, func(q *salesdb.Queries) ([]salesdb.SalesOffer, error) {
		return q.ListSalesOffersByEngagement(ctx, salesdb.ListSalesOffersByEngagementParams{
			EngagementID: idToPgUUID(engagementID), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *SalesOfferRepository) FindPendingOffers(ctx context.Context, listingID, tenantID sharedDomain.ID) ([]*salesDomain.SalesOffer, error) {
	return r.collect(ctx, tenantID, func(q *salesdb.Queries) ([]salesdb.SalesOffer, error) {
		return q.ListPendingSalesOffers(ctx, salesdb.ListPendingSalesOffersParams{
			ListingID: idToPgUUID(listingID), TenantID: idToPgUUID(tenantID),
		})
	})
}

// FindAcceptedOffer returns (nil, nil) when there is no accepted offer (faithful
// to the retired repo).
func (r *SalesOfferRepository) FindAcceptedOffer(ctx context.Context, listingID, tenantID sharedDomain.ID) (*salesDomain.SalesOffer, error) {
	var out *salesDomain.SalesOffer
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		row, e := salessqlc.NewQuerier(tx).GetAcceptedSalesOffer(ctx, salesdb.GetAcceptedSalesOfferParams{
			ListingID: idToPgUUID(listingID), TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		out = offerRowToDomain(row)
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *SalesOfferRepository) List(ctx context.Context, tenantID sharedDomain.ID, filters *salesDomain.OfferFilters, limit, offset int) ([]*salesDomain.SalesOffer, int64, error) {
	listParams := salesdb.ListSalesOffersParams{
		TenantID: idToPgUUID(tenantID),
		Lim:      int32(limit),
		Off:      int32(offset),
	}
	countParams := salesdb.CountSalesOffersParams{TenantID: idToPgUUID(tenantID)}
	if filters != nil {
		if filters.Status != nil {
			listParams.Status = pgText(string(*filters.Status))
			countParams.Status = pgText(string(*filters.Status))
		}
		if filters.ListingID != nil {
			listParams.ListingID = idToPgUUID(*filters.ListingID)
			countParams.ListingID = idToPgUUID(*filters.ListingID)
		}
		if filters.EngagementID != nil {
			listParams.EngagementID = idToPgUUID(*filters.EngagementID)
			countParams.EngagementID = idToPgUUID(*filters.EngagementID)
		}
		if filters.BuyerID != nil {
			listParams.BuyerID = idToPgUUID(*filters.BuyerID)
			countParams.BuyerID = idToPgUUID(*filters.BuyerID)
		}
		if filters.CashOffer != nil {
			listParams.CashOffer = pgBool(*filters.CashOffer)
			countParams.CashOffer = pgBool(*filters.CashOffer)
		}
		// MinAmount/MaxAmount skipped: amount lives in the offer_amount jsonb —
		// the retired repo also skipped these.
	}

	var items []*salesDomain.SalesOffer
	var total int64
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		q := salessqlc.NewQuerier(tx)
		n, e := q.CountSalesOffers(ctx, countParams)
		if e != nil {
			return e
		}
		total = n
		rows, e := q.ListSalesOffers(ctx, listParams)
		if e != nil {
			return e
		}
		items = offerRowsToDomain(rows)
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *SalesOfferRepository) Delete(ctx context.Context, id, tenantID sharedDomain.ID) error {
	return runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		_, e := salessqlc.NewQuerier(tx).DeleteSalesOffer(ctx, salesdb.DeleteSalesOfferParams{
			ID: idToPgUUID(id), TenantID: idToPgUUID(tenantID),
		})
		return e
	})
}

// collect runs a :many offer query and maps the rows to domain aggregates.
func (r *SalesOfferRepository) collect(ctx context.Context, tenantID sharedDomain.ID, fn func(*salesdb.Queries) ([]salesdb.SalesOffer, error)) ([]*salesDomain.SalesOffer, error) {
	var out []*salesDomain.SalesOffer
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := fn(salessqlc.NewQuerier(tx))
		if e != nil {
			return e
		}
		out = offerRowsToDomain(rows)
		return nil
	})
	return out, err
}

// --- mappers ----------------------------------------------------------------

func offerCreateParams(o *salesDomain.SalesOffer) salesdb.CreateSalesOfferParams {
	createdAt := o.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	updatedAt := o.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = createdAt
	}
	return salesdb.CreateSalesOfferParams{
		ID:            idToPgUUID(o.ID),
		TenantID:      idToPgUUID(o.TenantID),
		ListingID:     idToPgUUID(o.ListingID),
		EngagementID:  idOrNull(o.EngagementID),
		BuyerName:     o.BuyerName,
		BuyerPhone:    pgTextPtrEmpty(o.BuyerPhone),
		BuyerEmail:    pgTextPtrEmpty(o.BuyerEmail),
		BuyerID:       idPtrToPgUUID(o.BuyerID),
		OfferAmount:   jsonbOrNull(o.OfferAmount),
		Status:        string(o.Status),
		Conditions:    pgTextPtrEmpty(o.Conditions),
		CashOffer:     pgBool(o.CashOffer),
		FinancingType: pgTextPtrEmpty(o.FinancingType),
		DownPayment:   jsonbOrNull(o.DownPayment),
		CounterAmount: jsonbOrNull(o.CounterAmount),
		SubmittedAt:   pgTimestamptzPtr(o.SubmittedAt),
		ExpiresAt:     pgTimestamptzPtr(o.ExpiresAt),
		RespondedAt:   pgTimestamptzPtr(o.RespondedAt),
		AgentNotes:    pgTextPtrEmpty(o.AgentNotes),
		CreatedBy:     idToPgUUID(o.CreatedBy),
		UpdatedBy:     idToPgUUID(o.UpdatedBy),
		CreatedAt:     pgTimestamptz(createdAt),
		UpdatedAt:     pgTimestamptz(updatedAt),
		Version:       pgInt4(o.Version),
	}
}

func offerUpdateParams(o *salesDomain.SalesOffer) salesdb.UpdateSalesOfferParams {
	return salesdb.UpdateSalesOfferParams{
		ID:            idToPgUUID(o.ID),
		ListingID:     idToPgUUID(o.ListingID),
		EngagementID:  idOrNull(o.EngagementID),
		BuyerName:     o.BuyerName,
		BuyerPhone:    pgTextPtrEmpty(o.BuyerPhone),
		BuyerEmail:    pgTextPtrEmpty(o.BuyerEmail),
		BuyerID:       idPtrToPgUUID(o.BuyerID),
		OfferAmount:   jsonbOrNull(o.OfferAmount),
		Status:        string(o.Status),
		Conditions:    pgTextPtrEmpty(o.Conditions),
		CashOffer:     pgBool(o.CashOffer),
		FinancingType: pgTextPtrEmpty(o.FinancingType),
		DownPayment:   jsonbOrNull(o.DownPayment),
		CounterAmount: jsonbOrNull(o.CounterAmount),
		SubmittedAt:   pgTimestamptzPtr(o.SubmittedAt),
		ExpiresAt:     pgTimestamptzPtr(o.ExpiresAt),
		RespondedAt:   pgTimestamptzPtr(o.RespondedAt),
		AgentNotes:    pgTextPtrEmpty(o.AgentNotes),
		UpdatedBy:     idToPgUUID(o.UpdatedBy),
		UpdatedAt:     pgTimestamptz(time.Now().UTC()),
		Version:       pgInt4(o.Version),
	}
}

func offerRowToDomain(r salesdb.SalesOffer) *salesDomain.SalesOffer {
	o := &salesDomain.SalesOffer{
		ListingID:     pgUUIDToID(r.ListingID),
		EngagementID:  pgUUIDToID(r.EngagementID),
		BuyerID:       pgUUIDToIDPtr(r.BuyerID),
		BuyerName:     r.BuyerName,
		BuyerPhone:    pgTextVal(r.BuyerPhone),
		BuyerEmail:    pgTextVal(r.BuyerEmail),
		OfferAmount:   rawOrNil(r.OfferAmount),
		Status:        salesDomain.OfferStatus(r.Status),
		Conditions:    pgTextVal(r.Conditions),
		CashOffer:     pgBoolVal(r.CashOffer),
		FinancingType: pgTextVal(r.FinancingType),
		DownPayment:   rawOrNil(r.DownPayment),
		CounterAmount: rawOrNil(r.CounterAmount),
		SubmittedAt:   timePtrFromTz(r.SubmittedAt),
		ExpiresAt:     timePtrFromTz(r.ExpiresAt),
		RespondedAt:   timePtrFromTz(r.RespondedAt),
		AgentNotes:    pgTextVal(r.AgentNotes),
		Version:       pgInt4Val(r.Version),
	}
	o.ID = pgUUIDToID(r.ID)
	o.TenantID = pgUUIDToID(r.TenantID)
	o.CreatedBy = pgUUIDToID(r.CreatedBy)
	o.UpdatedBy = pgUUIDToID(r.UpdatedBy)
	o.CreatedAt = timeFromTz(r.CreatedAt)
	o.UpdatedAt = timeFromTz(r.UpdatedAt)
	return o
}

func offerRowsToDomain(rows []salesdb.SalesOffer) []*salesDomain.SalesOffer {
	out := make([]*salesDomain.SalesOffer, 0, len(rows))
	for i := range rows {
		out = append(out, offerRowToDomain(rows[i]))
	}
	return out
}
