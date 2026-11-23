package repositories

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	salesDomain "maagi/internal/modules/sales/domain"
	salessqlc "maagi/internal/modules/sales/infrastructure/sqlc"
	salesdb "maagi/internal/modules/sales/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
)

// SalesTransactionRepository is the sqlc/pgx implementation of the sales
// transaction repo. sales.transactions is FORCE row-level security, so every
// query runs inside database.InTenantTx bound to salessqlc.NewQuerier(tx).
type SalesTransactionRepository struct {
	pool *pgxpool.Pool
}

// NewSalesTransactionRepository creates a sqlc-backed sales transaction repository.
func NewSalesTransactionRepository(pool *pgxpool.Pool) *SalesTransactionRepository {
	return &SalesTransactionRepository{pool: pool}
}

func (r *SalesTransactionRepository) Create(ctx context.Context, t *salesDomain.SalesTransaction) error {
	return runInTenantTx(ctx, r.pool, t.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return salessqlc.NewQuerier(tx).CreateSalesTransaction(ctx, transactionCreateParams(t))
	})
}

func (r *SalesTransactionRepository) Update(ctx context.Context, t *salesDomain.SalesTransaction) error {
	return runInTenantTx(ctx, r.pool, t.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		_, e := salessqlc.NewQuerier(tx).UpdateSalesTransaction(ctx, transactionUpdateParams(t))
		return e
	})
}

func (r *SalesTransactionRepository) FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*salesDomain.SalesTransaction, error) {
	return r.findOne(ctx, tenantID, "transaction not found", func(q *salesdb.Queries) (salesdb.SalesTransaction, error) {
		return q.GetSalesTransactionByID(ctx, salesdb.GetSalesTransactionByIDParams{
			ID: idToPgUUID(id), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *SalesTransactionRepository) FindByListingID(ctx context.Context, listingID, tenantID sharedDomain.ID) (*salesDomain.SalesTransaction, error) {
	return r.findOne(ctx, tenantID, "transaction not found for listing", func(q *salesdb.Queries) (salesdb.SalesTransaction, error) {
		return q.GetSalesTransactionByListing(ctx, salesdb.GetSalesTransactionByListingParams{
			ListingID: idToPgUUID(listingID), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *SalesTransactionRepository) FindByOfferID(ctx context.Context, offerID, tenantID sharedDomain.ID) (*salesDomain.SalesTransaction, error) {
	return r.findOne(ctx, tenantID, "transaction not found for offer", func(q *salesdb.Queries) (salesdb.SalesTransaction, error) {
		return q.GetSalesTransactionByOffer(ctx, salesdb.GetSalesTransactionByOfferParams{
			OfferID: idToPgUUID(offerID), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *SalesTransactionRepository) findOne(ctx context.Context, tenantID sharedDomain.ID, notFound string, fn func(*salesdb.Queries) (salesdb.SalesTransaction, error)) (*salesDomain.SalesTransaction, error) {
	var out *salesDomain.SalesTransaction
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		row, e := fn(salessqlc.NewQuerier(tx))
		if e != nil {
			return e
		}
		out = transactionRowToDomain(row)
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New(notFound)
	}
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *SalesTransactionRepository) FindByEngagementID(ctx context.Context, engagementID, tenantID sharedDomain.ID) ([]*salesDomain.SalesTransaction, error) {
	var out []*salesDomain.SalesTransaction
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := salessqlc.NewQuerier(tx).ListSalesTransactionsByEngagement(ctx, salesdb.ListSalesTransactionsByEngagementParams{
			EngagementID: idToPgUUID(engagementID), TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		out = transactionRowsToDomain(rows)
		return nil
	})
	return out, err
}

func (r *SalesTransactionRepository) FindCompletedTransactions(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*salesDomain.SalesTransaction, int64, error) {
	var items []*salesDomain.SalesTransaction
	var total int64
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		q := salessqlc.NewQuerier(tx)
		n, e := q.CountCompletedSalesTransactions(ctx, idToPgUUID(tenantID))
		if e != nil {
			return e
		}
		total = n
		rows, e := q.ListCompletedSalesTransactions(ctx, salesdb.ListCompletedSalesTransactionsParams{
			TenantID: idToPgUUID(tenantID), Limit: int32(limit), Offset: int32(offset),
		})
		if e != nil {
			return e
		}
		items = transactionRowsToDomain(rows)
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *SalesTransactionRepository) List(ctx context.Context, tenantID sharedDomain.ID, filters *salesDomain.TransactionFilters, limit, offset int) ([]*salesDomain.SalesTransaction, int64, error) {
	listParams := salesdb.ListSalesTransactionsParams{
		TenantID: idToPgUUID(tenantID),
		Lim:      int32(limit),
		Off:      int32(offset),
	}
	countParams := salesdb.CountSalesTransactionsParams{TenantID: idToPgUUID(tenantID)}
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
		if filters.SellerID != nil {
			listParams.SellerID = idToPgUUID(*filters.SellerID)
			countParams.SellerID = idToPgUUID(*filters.SellerID)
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

	var items []*salesDomain.SalesTransaction
	var total int64
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		q := salessqlc.NewQuerier(tx)
		n, e := q.CountSalesTransactions(ctx, countParams)
		if e != nil {
			return e
		}
		total = n
		rows, e := q.ListSalesTransactions(ctx, listParams)
		if e != nil {
			return e
		}
		items = transactionRowsToDomain(rows)
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *SalesTransactionRepository) Delete(ctx context.Context, id, tenantID sharedDomain.ID) error {
	return runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		_, e := salessqlc.NewQuerier(tx).DeleteSalesTransaction(ctx, salesdb.DeleteSalesTransactionParams{
			ID: idToPgUUID(id), TenantID: idToPgUUID(tenantID),
		})
		return e
	})
}

func (r *SalesTransactionRepository) GetTotalCommissions(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time) (float64, error) {
	var total float64
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		n, e := salessqlc.NewQuerier(tx).SumSalesTransactionCommissions(ctx, salesdb.SumSalesTransactionCommissionsParams{
			TenantID:      idToPgUUID(tenantID),
			CompletedAt:   pgTimestamptz(startDate),
			CompletedAt_2: pgTimestamptz(endDate),
		})
		total = n
		return e
	})
	return total, err
}

// --- mappers ----------------------------------------------------------------

func transactionCreateParams(t *salesDomain.SalesTransaction) salesdb.CreateSalesTransactionParams {
	createdAt := t.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	updatedAt := t.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = createdAt
	}
	return salesdb.CreateSalesTransactionParams{
		ID:               idToPgUUID(t.ID),
		TenantID:         idToPgUUID(t.TenantID),
		ListingID:        idToPgUUID(t.ListingID),
		OfferID:          idPtrToPgUUID(t.OfferID),
		EngagementID:     idOrNull(t.EngagementID),
		SalePrice:        jsonbOrNull(t.SalePrice),
		CommissionAmount: jsonbOrNull(t.CommissionAmount),
		CommissionRate:   pgNumeric(t.CommissionRate),
		Status:           string(t.Status),
		BuyerName:        pgTextPtrEmpty(t.BuyerName),
		BuyerID:          idPtrToPgUUID(t.BuyerID),
		SellerID:         idPtrToPgUUID(t.SellerID),
		ClosingDate:      pgTimestamptzPtr(t.ClosingDate),
		CompletedAt:      pgTimestamptzPtr(t.CompletedAt),
		Notes:            pgTextPtrEmpty(t.Notes),
		CreatedBy:        idToPgUUID(t.CreatedBy),
		UpdatedBy:        idToPgUUID(t.UpdatedBy),
		CreatedAt:        pgTimestamptz(createdAt),
		UpdatedAt:        pgTimestamptz(updatedAt),
		Version:          pgInt4(t.Version),
	}
}

func transactionUpdateParams(t *salesDomain.SalesTransaction) salesdb.UpdateSalesTransactionParams {
	return salesdb.UpdateSalesTransactionParams{
		ID:               idToPgUUID(t.ID),
		ListingID:        idToPgUUID(t.ListingID),
		OfferID:          idPtrToPgUUID(t.OfferID),
		EngagementID:     idOrNull(t.EngagementID),
		SalePrice:        jsonbOrNull(t.SalePrice),
		CommissionAmount: jsonbOrNull(t.CommissionAmount),
		CommissionRate:   pgNumeric(t.CommissionRate),
		Status:           string(t.Status),
		BuyerName:        pgTextPtrEmpty(t.BuyerName),
		BuyerID:          idPtrToPgUUID(t.BuyerID),
		SellerID:         idPtrToPgUUID(t.SellerID),
		ClosingDate:      pgTimestamptzPtr(t.ClosingDate),
		CompletedAt:      pgTimestamptzPtr(t.CompletedAt),
		Notes:            pgTextPtrEmpty(t.Notes),
		UpdatedBy:        idToPgUUID(t.UpdatedBy),
		UpdatedAt:        pgTimestamptz(time.Now().UTC()),
		Version:          pgInt4(t.Version),
	}
}

func transactionRowToDomain(r salesdb.SalesTransaction) *salesDomain.SalesTransaction {
	t := &salesDomain.SalesTransaction{
		ListingID:        pgUUIDToID(r.ListingID),
		OfferID:          pgUUIDToIDPtr(r.OfferID),
		EngagementID:     pgUUIDToID(r.EngagementID),
		SalePrice:        rawOrNil(r.SalePrice),
		CommissionAmount: rawOrNil(r.CommissionAmount),
		CommissionRate:   numericToFloat(r.CommissionRate),
		Status:           salesDomain.TransactionStatus(r.Status),
		BuyerName:        pgTextVal(r.BuyerName),
		BuyerID:          pgUUIDToIDPtr(r.BuyerID),
		SellerID:         pgUUIDToIDPtr(r.SellerID),
		ClosingDate:      timePtrFromTz(r.ClosingDate),
		CompletedAt:      timePtrFromTz(r.CompletedAt),
		Notes:            pgTextVal(r.Notes),
		Version:          pgInt4Val(r.Version),
	}
	t.ID = pgUUIDToID(r.ID)
	t.TenantID = pgUUIDToID(r.TenantID)
	t.CreatedBy = pgUUIDToID(r.CreatedBy)
	t.UpdatedBy = pgUUIDToID(r.UpdatedBy)
	t.CreatedAt = timeFromTz(r.CreatedAt)
	t.UpdatedAt = timeFromTz(r.UpdatedAt)
	return t
}

func transactionRowsToDomain(rows []salesdb.SalesTransaction) []*salesDomain.SalesTransaction {
	out := make([]*salesDomain.SalesTransaction, 0, len(rows))
	for i := range rows {
		out = append(out, transactionRowToDomain(rows[i]))
	}
	return out
}
