package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	domain "maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// ReviewItemRepository stores review items on sqlc/pgx. Every method runs
// through database.InTenantTx, so it joins the caller's unit of work when the
// ctx carries one (a review hold or decision writes the item with its ledger
// posting) and opens its own tenant-scoped tx otherwise.
type ReviewItemRepository struct {
	pilotPool *pgxpool.Pool
}

// NewReviewItemRepository constructs the repository over the pilot pool.
func NewReviewItemRepository(pool *pgxpool.Pool) *ReviewItemRepository {
	return &ReviewItemRepository{pilotPool: pool}
}

var _ domain.ReviewItemRepository = (*ReviewItemRepository)(nil)

func (r *ReviewItemRepository) run(ctx context.Context, tenantID sharedDomain.ID, fn func(q *financialdb.Queries) error) error {
	return database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error { return fn(financialsqlc.NewQuerier(tx)) })
}

// Create inserts a review item.
func (r *ReviewItemRepository) Create(ctx context.Context, it *domain.ReviewItem) error {
	err := r.run(ctx, it.TenantID, func(q *financialdb.Queries) error {
		return q.CreateReviewItem(ctx, financialdb.CreateReviewItemParams{
			ID:                   idToPgUUID(it.ID),
			TenantID:             idToPgUUID(it.TenantID),
			Reason:               string(it.Reason),
			Status:               string(it.Status),
			SourceType:           it.SourceType,
			SourceRef:            it.SourceRef,
			OwnerID:              optionalPgUUID(it.OwnerID),
			PropertyID:           optionalPgUUID(it.PropertyID),
			Amount:               it.Amount,
			OccurredOn:           pgDateFromTime(it.OccurredOn),
			Description:          it.Description,
			ReasonDetail:         it.ReasonDetail,
			Proposed:             jsonMapOrEmpty(it.Proposed),
			Decision:             jsonMapOrEmpty(it.Decision),
			DecidedBy:            optionalPgUUID(it.DecidedBy),
			DecidedAt:            pgTimestamptzFromPtr(it.DecidedAt),
			HoldTransactionID:    optionalPgUUID(it.HoldTransactionID),
			ReleaseTransactionID: optionalPgUUID(it.ReleaseTransactionID),
			CreatedAt:            pgTimestamptzFromTime(it.CreatedAt),
			CreatedBy:            idToPgUUID(it.CreatedBy),
			UpdatedAt:            pgTimestamptzFromTime(it.UpdatedAt),
		})
	})
	if database.IsUniqueViolation(err, "uq_review_items_source") {
		return sharedDomain.NewDomainError("review_item_exists", "this line is already in review")
	}
	if err != nil {
		return fmt.Errorf("failed to create review item: %w", err)
	}
	return nil
}

// Update persists a review item's mutable fields.
func (r *ReviewItemRepository) Update(ctx context.Context, it *domain.ReviewItem) error {
	var rows int64
	err := r.run(ctx, it.TenantID, func(q *financialdb.Queries) error {
		n, err := q.UpdateReviewItem(ctx, financialdb.UpdateReviewItemParams{
			ID:                   idToPgUUID(it.ID),
			TenantID:             idToPgUUID(it.TenantID),
			Status:               string(it.Status),
			OwnerID:              optionalPgUUID(it.OwnerID),
			PropertyID:           optionalPgUUID(it.PropertyID),
			Proposed:             jsonMapOrEmpty(it.Proposed),
			Decision:             jsonMapOrEmpty(it.Decision),
			DecidedBy:            optionalPgUUID(it.DecidedBy),
			DecidedAt:            pgTimestamptzFromPtr(it.DecidedAt),
			HoldTransactionID:    optionalPgUUID(it.HoldTransactionID),
			ReleaseTransactionID: optionalPgUUID(it.ReleaseTransactionID),
			UpdatedAt:            pgTimestamptzFromTime(it.UpdatedAt),
		})
		rows = n
		return err
	})
	if err != nil {
		return fmt.Errorf("failed to update review item: %w", err)
	}
	if rows == 0 {
		return sharedDomain.NewDomainError("review_item_not_found", "review item not found")
	}
	return nil
}

// GetByID loads one review item.
func (r *ReviewItemRepository) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.ReviewItem, error) {
	var out *domain.ReviewItem
	err := r.run(ctx, tenantID, func(q *financialdb.Queries) error {
		row, err := q.GetReviewItem(ctx, financialdb.GetReviewItemParams{ID: idToPgUUID(id), TenantID: idToPgUUID(tenantID)})
		if errors.Is(err, pgx.ErrNoRows) {
			return sharedDomain.NewDomainError("review_item_not_found", "review item not found")
		}
		if err != nil {
			return err
		}
		out = reviewItemRowToDomain(row)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// List returns a page of review items, oldest line first. Never nil.
func (r *ReviewItemRepository) List(ctx context.Context, tenantID sharedDomain.ID, f domain.ReviewItemFilter) ([]*domain.ReviewItem, int64, error) {
	page, limit := f.Page, f.Limit
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 200 {
		limit = 50
	}
	var status, reason pgtype.Text
	if f.Status != nil {
		status = pgtype.Text{String: string(*f.Status), Valid: true}
	}
	if f.Reason != nil {
		reason = pgtype.Text{String: string(*f.Reason), Valid: true}
	}
	owner := optionalPgUUID(f.OwnerID)
	out := []*domain.ReviewItem{}
	var total int64
	err := r.run(ctx, tenantID, func(q *financialdb.Queries) error {
		rows, err := q.ListReviewItems(ctx, financialdb.ListReviewItemsParams{
			TenantID: idToPgUUID(tenantID), Status: status, Reason: reason, OwnerID: owner,
			RowLimit: int32(limit), RowOffset: int32((page - 1) * limit),
		})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, reviewItemRowToDomain(row))
		}
		total, err = q.CountReviewItems(ctx, financialdb.CountReviewItemsParams{
			TenantID: idToPgUUID(tenantID), Status: status, Reason: reason, OwnerID: owner,
		})
		return err
	})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list review items: %w", err)
	}
	return out, total, nil
}

// SummaryOpen counts open items and their total per reason. Never nil.
func (r *ReviewItemRepository) SummaryOpen(ctx context.Context, tenantID sharedDomain.ID, currency string) ([]domain.ReviewItemSummary, error) {
	out := []domain.ReviewItemSummary{}
	err := r.run(ctx, tenantID, func(q *financialdb.Queries) error {
		rows, err := q.SummarizeOpenReviewItems(ctx, idToPgUUID(tenantID))
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, domain.ReviewItemSummary{
				Reason: domain.ReviewReason(row.Reason), Count: row.ItemCount,
				Total: sharedDomain.NewMoneyFromMinorUnits(row.Total, currency),
			})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to summarize review items: %w", err)
	}
	return out, nil
}

// OpenTotalForOwner sums an owner's open review items.
func (r *ReviewItemRepository) OpenTotalForOwner(ctx context.Context, tenantID, ownerID sharedDomain.ID) (int64, int64, error) {
	var count, total int64
	err := r.run(ctx, tenantID, func(q *financialdb.Queries) error {
		row, err := q.OpenReviewTotalForOwner(ctx, financialdb.OpenReviewTotalForOwnerParams{
			TenantID: idToPgUUID(tenantID), OwnerID: idToPgUUID(ownerID),
		})
		count, total = row.ItemCount, row.Total
		return err
	})
	if err != nil {
		return 0, 0, fmt.Errorf("failed to total open review items: %w", err)
	}
	return count, total, nil
}

func reviewItemRowToDomain(row financialdb.FinancialReviewItem) *domain.ReviewItem {
	it := &domain.ReviewItem{
		ID:                   pgUUIDToID(row.ID),
		TenantID:             pgUUIDToID(row.TenantID),
		Reason:               domain.ReviewReason(row.Reason),
		ReasonDetail:         row.ReasonDetail,
		Status:               domain.ReviewStatus(row.Status),
		SourceType:           row.SourceType,
		SourceRef:            row.SourceRef,
		OwnerID:              pgUUIDToIDPtr(row.OwnerID),
		PropertyID:           pgUUIDToIDPtr(row.PropertyID),
		Amount:               row.Amount,
		Description:          row.Description,
		Proposed:             jsonMapOrEmpty(row.Proposed),
		Decision:             jsonMapOrEmpty(row.Decision),
		DecidedBy:            pgUUIDToIDPtr(row.DecidedBy),
		DecidedAt:            pgTimestamptzPtr(row.DecidedAt),
		HoldTransactionID:    pgUUIDToIDPtr(row.HoldTransactionID),
		ReleaseTransactionID: pgUUIDToIDPtr(row.ReleaseTransactionID),
		CreatedBy:            pgUUIDToID(row.CreatedBy),
	}
	if row.OccurredOn.Valid {
		it.OccurredOn = row.OccurredOn.Time
	}
	if row.CreatedAt.Valid {
		it.CreatedAt = row.CreatedAt.Time
	}
	if row.UpdatedAt.Valid {
		it.UpdatedAt = row.UpdatedAt.Time
	}
	return it
}

func jsonMapOrEmpty(m sharedDomain.JSONMap) sharedDomain.JSONMap {
	if m == nil {
		return sharedDomain.JSONMap{}
	}
	return m
}
