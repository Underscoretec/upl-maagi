package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	tenantDomain "maagi/internal/modules/tenant/domain"
	tenantsqlc "maagi/internal/modules/tenant/infrastructure/sqlc"
	tenantdb "maagi/internal/modules/tenant/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// onboarding_repository.go — sqlc/pgx implementation of
// tenantDomain.OnboardingRepository. Reads are cross-tenant analytics (platform
// admin dashboards) and so run under the request's ambient RLS GUCs via
// inCtxRLSTx; the single write (UpdateOnboardingState) is scoped to its explicit
// tenant id.

// SqlcOnboardingRepository implements tenantDomain.OnboardingRepository.
type SqlcOnboardingRepository struct {
	pool *pgxpool.Pool
}

// NewSqlcOnboardingRepository creates a new sqlc/pgx onboarding repository.
func NewSqlcOnboardingRepository(pool *pgxpool.Pool) *SqlcOnboardingRepository {
	return &SqlcOnboardingRepository{pool: pool}
}

var _ tenantDomain.OnboardingRepository = (*SqlcOnboardingRepository)(nil)

// UpdateOnboardingState updates the onboarding state of a tenant.
func (r *SqlcOnboardingRepository) UpdateOnboardingState(ctx context.Context, tenantID domain.ID, state tenantDomain.OnboardingState) error {
	role := database.UserRoleFromContext(ctx)
	encoded := mustJSONB(state)
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role, func(ctx context.Context, tx pgx.Tx) error {
		return tenantsqlc.NewQuerier(tx).UpdateTenantOnboardingState(ctx, tenantdb.UpdateTenantOnboardingStateParams{
			ID:              idToPgUUID(tenantID),
			OnboardingState: encoded,
		})
	})
	if err != nil {
		return fmt.Errorf("failed to update onboarding state: %w", err)
	}
	return nil
}

// FindTenantsInOnboarding finds all tenants currently in onboarding.
func (r *SqlcOnboardingRepository) FindTenantsInOnboarding(ctx context.Context) ([]*tenantDomain.Tenant, error) {
	var tenants []*tenantDomain.Tenant
	err := inCtxRLSTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tenantsqlc.NewQuerier(tx).FindTenantsInOnboarding(ctx, tenantdb.FindTenantsInOnboardingParams{
			Status:  pgText(string(tenantDomain.TenantStatusOnboarding)),
			Column2: string(tenantDomain.OnboardingStageCompleted),
		})
		if err != nil {
			return err
		}
		tenants, err = tenantRowsToDomain(rows)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find tenants in onboarding: %w", err)
	}
	return tenants, nil
}

// FindStuckOnboarding finds tenants stuck in onboarding for more than hoursStuck.
func (r *SqlcOnboardingRepository) FindStuckOnboarding(ctx context.Context, hoursStuck int) ([]*tenantDomain.Tenant, error) {
	stuckTime := time.Now().Add(-time.Duration(hoursStuck) * time.Hour)
	var tenants []*tenantDomain.Tenant
	err := inCtxRLSTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tenantsqlc.NewQuerier(tx).FindStuckOnboarding(ctx, tenantdb.FindStuckOnboardingParams{
			Status:  pgText(string(tenantDomain.TenantStatusOnboarding)),
			Column2: string(tenantDomain.OnboardingStageCompleted),
			Column3: pgTimestamp(stuckTime),
		})
		if err != nil {
			return err
		}
		tenants, err = tenantRowsToDomain(rows)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find stuck onboarding: %w", err)
	}
	return tenants, nil
}

// GetOnboardingMetrics gets onboarding analytics.
func (r *SqlcOnboardingRepository) GetOnboardingMetrics(ctx context.Context) (*tenantDomain.OnboardingMetrics, error) {
	metrics := &tenantDomain.OnboardingMetrics{
		StageDistribution: make(map[tenantDomain.OnboardingStage]int64),
	}
	stages := []tenantDomain.OnboardingStage{
		tenantDomain.OnboardingStageCompanyInfo,
		tenantDomain.OnboardingStageAdminUser,
		tenantDomain.OnboardingStagePayment,
		tenantDomain.OnboardingStageConfiguration,
		tenantDomain.OnboardingStageCompleted,
	}
	stuckTime := time.Now().Add(-24 * time.Hour)

	err := inCtxRLSTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		q := tenantsqlc.NewQuerier(tx)

		started, err := q.CountTenantsWithOnboardingState(ctx)
		if err != nil {
			return fmt.Errorf("failed to count total started: %w", err)
		}
		metrics.TotalStarted = started

		completed, err := q.CountTenantsByOnboardingStage(ctx, string(tenantDomain.OnboardingStageCompleted))
		if err != nil {
			return fmt.Errorf("failed to count total completed: %w", err)
		}
		metrics.TotalCompleted = completed

		if metrics.TotalStarted > 0 {
			metrics.CompletionRate = float64(metrics.TotalCompleted) / float64(metrics.TotalStarted) * 100.0
		}

		for _, stage := range stages {
			count, err := q.CountTenantsByOnboardingStage(ctx, string(stage))
			if err != nil {
				return fmt.Errorf("failed to count stage %s: %w", stage, err)
			}
			metrics.StageDistribution[stage] = count
		}

		stuck, err := q.CountStuckOnboarding(ctx, tenantdb.CountStuckOnboardingParams{
			Status:  pgText(string(tenantDomain.TenantStatusOnboarding)),
			Column2: string(tenantDomain.OnboardingStageCompleted),
			Column3: pgTimestamp(stuckTime),
		})
		if err != nil {
			return fmt.Errorf("failed to count stuck tenants: %w", err)
		}
		metrics.StuckTenants = stuck
		return nil
	})
	if err != nil {
		return nil, err
	}
	return metrics, nil
}

// GetAverageOnboardingTime calculates the average time to complete onboarding.
func (r *SqlcOnboardingRepository) GetAverageOnboardingTime(ctx context.Context) (float64, error) {
	var avg float64
	err := inCtxRLSTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		v, e := tenantsqlc.NewQuerier(tx).GetAverageOnboardingTime(ctx, string(tenantDomain.OnboardingStageCompleted))
		avg = v
		return e
	})
	if err != nil {
		return 0, fmt.Errorf("failed to calculate average onboarding time: %w", err)
	}
	return avg, nil
}
