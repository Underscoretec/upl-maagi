package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	userDomain "maagi/internal/modules/user/domain"
	usersqlc "maagi/internal/modules/user/infrastructure/sqlc"
	userdb "maagi/internal/modules/user/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
)

// OnboardingProgressRepository is the sqlc-on-pgx implementation over the pilot
// pool. identity.onboarding_progress is FORCE row-level security, so every
// query runs inside runInTenantTx via usersqlc.NewQuerier(tx). version is
// gorm:"-" on the domain aggregate (not persisted) and is left at its column
// default.
type OnboardingProgressRepository struct {
	pool *pgxpool.Pool
}

// NewOnboardingProgressRepository creates a sqlc-on-pgx onboarding progress repository.
func NewOnboardingProgressRepository(pool *pgxpool.Pool) *OnboardingProgressRepository {
	return &OnboardingProgressRepository{pool: pool}
}

func onboardingFromParts(
	id, userID, tenantID pgtype.UUID,
	completed pgtype.Bool,
	currentStep, teamSize string,
	hasMigrationData pgtype.Bool,
	milestones []byte,
	createdBy, updatedBy pgtype.UUID,
	dismissedAt, completedAt, createdAt, updatedAt pgtype.Timestamptz,
) (*userDomain.OnboardingProgress, error) {
	p := &userDomain.OnboardingProgress{
		UserID:           pgUUIDToID(userID),
		Completed:        pgBoolVal(completed),
		CurrentStep:      userDomain.OnboardingStep(currentStep),
		TeamSize:         userDomain.TeamSize(teamSize),
		HasMigrationData: pgBoolVal(hasMigrationData),
		DismissedAt:      timePtrFromTz(dismissedAt),
		CompletedAt:      timePtrFromTz(completedAt),
	}
	p.ID = pgUUIDToID(id)
	p.TenantID = pgUUIDToID(tenantID)
	p.CreatedBy = pgUUIDToID(createdBy)
	p.UpdatedBy = pgUUIDToID(updatedBy)
	p.CreatedAt = timeFromPg(createdAt)
	p.UpdatedAt = timeFromPg(updatedAt)
	if err := unmarshalJSON(milestones, &p.Milestones); err != nil {
		return nil, fmt.Errorf("failed to unmarshal milestones: %w", err)
	}
	return p, nil
}

func (r *OnboardingProgressRepository) Create(ctx context.Context, p *userDomain.OnboardingProgress) error {
	milestones, err := marshalJSON(p.Milestones)
	if err != nil {
		return fmt.Errorf("failed to marshal milestones: %w", err)
	}
	createdAt := p.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	updatedAt := p.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = createdAt
	}
	params := userdb.CreateOnboardingProgressParams{
		ID:               idToPgUUID(p.ID),
		UserID:           idToPgUUID(p.UserID),
		TenantID:         idToPgUUID(p.TenantID),
		Completed:        pgBool(p.Completed),
		CurrentStep:      string(p.CurrentStep),
		TeamSize:         string(p.TeamSize),
		HasMigrationData: pgBool(p.HasMigrationData),
		Milestones:       milestones,
		CreatedBy:        idToPgUUID(p.CreatedBy),
		UpdatedBy:        idToPgUUID(p.UpdatedBy),
		DismissedAt:      pgTimestamptzPtr(p.DismissedAt),
		CompletedAt:      pgTimestamptzPtr(p.CompletedAt),
		CreatedAt:        pgTimestamptz(createdAt),
		UpdatedAt:        pgTimestamptz(updatedAt),
	}
	err = runInTenantTx(ctx, r.pool, p.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return usersqlc.NewQuerier(tx).CreateOnboardingProgress(ctx, params)
	})
	if err != nil {
		return fmt.Errorf("failed to create onboarding progress: %w", err)
	}
	return nil
}

func (r *OnboardingProgressRepository) GetByUserID(ctx context.Context, userID, tenantID domain.ID) (*userDomain.OnboardingProgress, error) {
	var out *userDomain.OnboardingProgress
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetOnboardingByUserID(ctx, userdb.GetOnboardingByUserIDParams{
			UserID:   idToPgUUID(userID),
			TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		if len(rows) > 0 {
			row := rows[0]
			out, e = onboardingFromParts(row.ID, row.UserID, row.TenantID, row.Completed, row.CurrentStep, row.TeamSize, row.HasMigrationData, row.Milestones, row.CreatedBy, row.UpdatedBy, row.DismissedAt, row.CompletedAt, row.CreatedAt, row.UpdatedAt)
		}
		return e
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get onboarding progress: %w", err)
	}
	if out == nil {
		return nil, fmt.Errorf("onboarding progress not found")
	}
	return out, nil
}

func (r *OnboardingProgressRepository) Update(ctx context.Context, p *userDomain.OnboardingProgress) error {
	milestones, err := marshalJSON(p.Milestones)
	if err != nil {
		return fmt.Errorf("failed to marshal milestones: %w", err)
	}
	params := userdb.UpdateOnboardingParams{
		UserID:           idToPgUUID(p.UserID),
		TenantID:         idToPgUUID(p.TenantID),
		Completed:        pgBool(p.Completed),
		CurrentStep:      string(p.CurrentStep),
		TeamSize:         string(p.TeamSize),
		HasMigrationData: pgBool(p.HasMigrationData),
		Milestones:       milestones,
		UpdatedBy:        idToPgUUID(p.UpdatedBy),
		DismissedAt:      pgTimestamptzPtr(p.DismissedAt),
		CompletedAt:      pgTimestamptzPtr(p.CompletedAt),
	}
	var affected int64
	err = runInTenantTx(ctx, r.pool, p.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		n, e := usersqlc.NewQuerier(tx).UpdateOnboarding(ctx, params)
		affected = n
		return e
	})
	if err != nil {
		return fmt.Errorf("failed to update onboarding progress: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("onboarding progress not found")
	}
	return nil
}

func (r *OnboardingProgressRepository) Delete(ctx context.Context, userID, tenantID domain.ID) error {
	var affected int64
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		n, e := usersqlc.NewQuerier(tx).DeleteOnboarding(ctx, userdb.DeleteOnboardingParams{
			UserID:   idToPgUUID(userID),
			TenantID: idToPgUUID(tenantID),
		})
		affected = n
		return e
	})
	if err != nil {
		return fmt.Errorf("failed to delete onboarding progress: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("onboarding progress not found")
	}
	return nil
}

func (r *OnboardingProgressRepository) GetByTenant(ctx context.Context, tenantID domain.ID) ([]*userDomain.OnboardingProgress, error) {
	var out []*userDomain.OnboardingProgress
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetOnboardingByTenant(ctx, idToPgUUID(tenantID))
		if e != nil {
			return e
		}
		out = make([]*userDomain.OnboardingProgress, 0, len(rows))
		for _, row := range rows {
			m, me := onboardingFromParts(row.ID, row.UserID, row.TenantID, row.Completed, row.CurrentStep, row.TeamSize, row.HasMigrationData, row.Milestones, row.CreatedBy, row.UpdatedBy, row.DismissedAt, row.CompletedAt, row.CreatedAt, row.UpdatedAt)
			if me != nil {
				return me
			}
			out = append(out, m)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get onboarding progress by tenant: %w", err)
	}
	return out, nil
}

func (r *OnboardingProgressRepository) GetIncompleteByTenant(ctx context.Context, tenantID domain.ID) ([]*userDomain.OnboardingProgress, error) {
	var out []*userDomain.OnboardingProgress
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetIncompleteOnboardingByTenant(ctx, idToPgUUID(tenantID))
		if e != nil {
			return e
		}
		out = make([]*userDomain.OnboardingProgress, 0, len(rows))
		for _, row := range rows {
			m, me := onboardingFromParts(row.ID, row.UserID, row.TenantID, row.Completed, row.CurrentStep, row.TeamSize, row.HasMigrationData, row.Milestones, row.CreatedBy, row.UpdatedBy, row.DismissedAt, row.CompletedAt, row.CreatedAt, row.UpdatedAt)
			if me != nil {
				return me
			}
			out = append(out, m)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get incomplete onboarding progress: %w", err)
	}
	return out, nil
}

func (r *OnboardingProgressRepository) GetByCurrentStep(ctx context.Context, step userDomain.OnboardingStep, tenantID domain.ID) ([]*userDomain.OnboardingProgress, error) {
	var out []*userDomain.OnboardingProgress
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetOnboardingByCurrentStep(ctx, userdb.GetOnboardingByCurrentStepParams{
			CurrentStep: string(step),
			TenantID:    idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		out = make([]*userDomain.OnboardingProgress, 0, len(rows))
		for _, row := range rows {
			m, me := onboardingFromParts(row.ID, row.UserID, row.TenantID, row.Completed, row.CurrentStep, row.TeamSize, row.HasMigrationData, row.Milestones, row.CreatedBy, row.UpdatedBy, row.DismissedAt, row.CompletedAt, row.CreatedAt, row.UpdatedAt)
			if me != nil {
				return me
			}
			out = append(out, m)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get onboarding progress by step: %w", err)
	}
	return out, nil
}

func (r *OnboardingProgressRepository) GetCompletionStats(ctx context.Context, tenantID domain.ID) (map[string]interface{}, error) {
	stats := make(map[string]interface{})
	pgTenant := idToPgUUID(tenantID)
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		q := usersqlc.NewQuerier(tx)
		total, e := q.CountOnboardingTotal(ctx, pgTenant)
		if e != nil {
			return e
		}
		completed, e := q.CountOnboardingCompleted(ctx, pgTenant)
		if e != nil {
			return e
		}
		inProgress, e := q.CountOnboardingInProgress(ctx, pgTenant)
		if e != nil {
			return e
		}
		dismissed, e := q.CountOnboardingDismissed(ctx, pgTenant)
		if e != nil {
			return e
		}
		stats["total"] = total
		stats["completed"] = completed
		stats["in_progress"] = inProgress
		stats["dismissed"] = dismissed
		if total > 0 {
			stats["completion_rate"] = float64(completed) / float64(total) * 100
		} else {
			stats["completion_rate"] = 0.0
		}

		byStep := make(map[string]int64)
		stepRows, e := q.CountOnboardingByStep(ctx, pgTenant)
		if e != nil {
			return e
		}
		for _, row := range stepRows {
			byStep[row.CurrentStep] = row.Count
		}
		stats["by_step"] = byStep

		byTeamSize := make(map[string]int64)
		tsRows, e := q.CountOnboardingByTeamSize(ctx, pgTenant)
		if e != nil {
			return e
		}
		for _, row := range tsRows {
			byTeamSize[row.TeamSize] = row.Count
		}
		stats["by_team_size"] = byTeamSize
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get completion stats: %w", err)
	}
	return stats, nil
}
