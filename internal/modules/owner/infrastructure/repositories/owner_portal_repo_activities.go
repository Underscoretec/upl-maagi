package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"maagi/internal/modules/owner/domain"
	ownerdb "maagi/internal/modules/owner/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/database/pgconv"
)

// CreateActivity creates a new owner activity.
func (r *OwnerPortalRepository) CreateActivity(ctx context.Context, activity *domain.OwnerActivity) error {
	if err := activity.Validate(); err != nil {
		return fmt.Errorf("invalid activity: %w", err)
	}
	if activity.CreatedAt.IsZero() {
		activity.CreatedAt = time.Now().UTC()
	}
	createdBy := activity.CreatedBy
	if activity.CreatedByUser != nil {
		createdBy = *activity.CreatedByUser
	}
	return database.InTenantTx(ctx, r.pilotPool, activity.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if err := ownerdb.New(tx).CreateActivity(ctx, ownerdb.CreateActivityParams{
				ID:                  pgconv.IDToPgUUID(activity.ID),
				OwnerID:             pgconv.IDToPgUUID(activity.OwnerID),
				ActivityType:        string(activity.ActivityType),
				ActivityDescription: activity.ActivityDescription,
				ActivityTitle:       pgconv.PgText(activity.ActivityTitle),
				RelatedEntityType:   pgconv.PgText(activity.RelatedEntityType),
				RelatedEntityID:     pgconv.IDPtrToPgUUID(activity.RelatedEntityID),
				RelatedPropertyID:   pgconv.IDPtrToPgUUID(activity.RelatedPropertyID),
				Metadata:            jsonOrEmpty(activity.Metadata, "{}"),
				Severity:            pgconv.PgText(string(activity.Severity)),
				CreatedAt:           pgconv.PgTimestamptz(activity.CreatedAt),
				CreatedBy:           pgconv.IDOrNull(createdBy),
				TenantID:            pgconv.IDToPgUUID(activity.TenantID),
			}); err != nil {
				return fmt.Errorf("failed to create activity: %w", err)
			}
			return nil
		})
}

// GetActivityByID retrieves an activity by ID.
func (r *OwnerPortalRepository) GetActivityByID(ctx context.Context, tenantID, activityID sharedDomain.ID) (*domain.OwnerActivity, error) {
	var result *domain.OwnerActivity
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, e := ownerdb.New(tx).GetActivityByID(ctx, ownerdb.GetActivityByIDParams{
				ID: pgconv.IDToPgUUID(activityID), TenantID: pgconv.IDToPgUUID(tenantID),
			})
			if errors.Is(e, pgx.ErrNoRows) {
				return sharedDomain.NewDomainError("activity_not_found", "Activity not found")
			}
			if e != nil {
				return e
			}
			a := activityFromRow(row)
			result = &a
			return nil
		})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetActivitiesByOwner retrieves activities for an owner with filtering.
func (r *OwnerPortalRepository) GetActivitiesByOwner(ctx context.Context, tenantID, ownerID sharedDomain.ID, filters domain.ActivityFilters) (*domain.PaginatedActivities, error) {
	page, limit, offset := calculatePagination(filters.Page, filters.Limit)
	sortBy := filters.SortBy
	if sortBy == "" {
		sortBy = "created_at"
	}
	sortDesc := filters.SortOrder != "asc"

	var activityType pgtype.Text
	if filters.ActivityType.IsValid() {
		activityType = pgconv.PgText(string(filters.ActivityType))
	}
	var severity pgtype.Text
	if filters.Severity.IsValid() {
		severity = pgconv.PgText(string(filters.Severity))
	}
	var propertyID pgtype.UUID
	if filters.PropertyID != nil && !filters.PropertyID.IsEmpty() {
		propertyID = pgconv.IDToPgUUID(*filters.PropertyID)
	}

	var total int64
	var out []domain.OwnerActivity
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := ownerdb.New(tx)
			n, e := q.CountActivitiesByOwner(ctx, ownerdb.CountActivitiesByOwnerParams{
				TenantID:          pgconv.IDToPgUUID(tenantID),
				OwnerID:           pgconv.IDToPgUUID(ownerID),
				ActivityType:      activityType,
				Severity:          severity,
				RelatedPropertyID: propertyID,
				DateFrom:          pgconv.PgTimestamptzPtr(filters.DateFrom),
				DateTo:            pgconv.PgTimestamptzPtr(filters.DateTo),
			})
			if e != nil {
				return fmt.Errorf("failed to count activities: %w", e)
			}
			total = n
			rows, e := q.ListActivitiesByOwner(ctx, ownerdb.ListActivitiesByOwnerParams{
				TenantID:          pgconv.IDToPgUUID(tenantID),
				OwnerID:           pgconv.IDToPgUUID(ownerID),
				ActivityType:      activityType,
				Severity:          severity,
				RelatedPropertyID: propertyID,
				DateFrom:          pgconv.PgTimestamptzPtr(filters.DateFrom),
				DateTo:            pgconv.PgTimestamptzPtr(filters.DateTo),
				SortBy:            sortBy,
				SortDesc:          sortDesc,
				Lim:               int32(limit),
				Off:               int32(offset),
			})
			if e != nil {
				return fmt.Errorf("failed to get activities: %w", e)
			}
			for _, row := range rows {
				out = append(out, activityFromRow(ownerdb.GetActivityByIDRow(row)))
			}
			return nil
		})
	if err != nil {
		return nil, err
	}
	return buildPaginatedActivities(out, total, page, limit), nil
}

// DeleteActivity deletes an activity by ID.
func (r *OwnerPortalRepository) DeleteActivity(ctx context.Context, tenantID, activityID sharedDomain.ID) error {
	return database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			n, err := ownerdb.New(tx).DeleteActivity(ctx, ownerdb.DeleteActivityParams{
				ID: pgconv.IDToPgUUID(activityID), TenantID: pgconv.IDToPgUUID(tenantID),
			})
			if err != nil {
				return fmt.Errorf("failed to delete activity: %w", err)
			}
			if n == 0 {
				return sharedDomain.NewDomainError("activity_not_found", "Activity not found")
			}
			return nil
		})
}

// GetRecentActivities retrieves the most recent activities for an owner.
func (r *OwnerPortalRepository) GetRecentActivities(ctx context.Context, tenantID, ownerID sharedDomain.ID, limit int) ([]domain.OwnerActivity, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	var activities []domain.OwnerActivity
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, e := ownerdb.New(tx).GetRecentActivities(ctx, ownerdb.GetRecentActivitiesParams{
				TenantID: pgconv.IDToPgUUID(tenantID), OwnerID: pgconv.IDToPgUUID(ownerID), Limit: int32(limit),
			})
			if e != nil {
				return e
			}
			for _, row := range rows {
				activities = append(activities, activityFromRow(ownerdb.GetActivityByIDRow(row)))
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get recent activities: %w", err)
	}
	return activities, nil
}

// GetUrgentActivities retrieves urgent activities (warnings and errors) for an owner.
func (r *OwnerPortalRepository) GetUrgentActivities(ctx context.Context, tenantID, ownerID sharedDomain.ID) ([]domain.OwnerActivity, error) {
	var activities []domain.OwnerActivity
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, e := ownerdb.New(tx).GetUrgentActivities(ctx, ownerdb.GetUrgentActivitiesParams{
				TenantID: pgconv.IDToPgUUID(tenantID), OwnerID: pgconv.IDToPgUUID(ownerID),
			})
			if e != nil {
				return e
			}
			for _, row := range rows {
				activities = append(activities, activityFromRow(ownerdb.GetActivityByIDRow(row)))
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get urgent activities: %w", err)
	}
	return activities, nil
}
