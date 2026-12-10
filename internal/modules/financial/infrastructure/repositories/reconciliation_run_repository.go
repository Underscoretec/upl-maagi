package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// ReconciliationRunRepository persists financial.reconciliation_runs on the pgx
// pilot pool. Tenant-isolated (FORCE RLS); every method runs inside
// database.InTenantTx which sets the tenant GUC.
type ReconciliationRunRepository struct {
	pilotPool *pgxpool.Pool
}

// NewReconciliationRunRepository wires the repo.
func NewReconciliationRunRepository(pilotPool *pgxpool.Pool) financialDomain.ReconciliationRunRepository {
	return &ReconciliationRunRepository{pilotPool: pilotPool}
}

func (r *ReconciliationRunRepository) Create(ctx context.Context, run *financialDomain.ReconciliationRun) error {
	return database.InTenantTx(ctx, r.pilotPool, run.TenantID.String(), database.RoleAppUser,
		func(ctx context.Context, tx pgx.Tx) error {
			var createdBy interface{}
			if run.CreatedBy != nil && !run.CreatedBy.IsEmpty() {
				createdBy = run.CreatedBy.String()
			}
			status := run.Status
			if status == "" {
				status = financialDomain.ReconciliationRunRunning
			}
			_, err := tx.Exec(ctx, `
				INSERT INTO financial.reconciliation_runs (id, tenant_id, status, created_by)
				VALUES ($1, $2, $3, $4)`,
				run.ID.String(), run.TenantID.String(), string(status), createdBy)
			return err
		})
}

func (r *ReconciliationRunRepository) GetByID(ctx context.Context, tenantID, id sharedDomain.ID) (*financialDomain.ReconciliationRun, error) {
	var out *financialDomain.ReconciliationRun
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.RoleAppUser,
		func(ctx context.Context, tx pgx.Tx) error {
			var (
				idStr, tenantIDStr, status string
				report                     []byte
				errMsg                     string
				startedAt, createdAt       time.Time
				completedAt                *time.Time
				createdBy                  *string
			)
			scanErr := tx.QueryRow(ctx, `
				SELECT id::text, tenant_id::text, status, report, COALESCE(error,''),
				       started_at, completed_at, created_by::text, created_at
				FROM financial.reconciliation_runs
				WHERE id = $1 AND tenant_id = $2`,
				id.String(), tenantID.String()).
				Scan(&idStr, &tenantIDStr, &status, &report, &errMsg, &startedAt, &completedAt, &createdBy, &createdAt)
			if scanErr != nil {
				if errors.Is(scanErr, pgx.ErrNoRows) {
					return nil
				}
				return scanErr
			}
			run := &financialDomain.ReconciliationRun{
				Status:      financialDomain.ReconciliationRunStatus(status),
				Report:      json.RawMessage(report),
				Error:       errMsg,
				StartedAt:   startedAt,
				CompletedAt: completedAt,
				CreatedAt:   createdAt,
			}
			var perr error
			if run.ID, perr = sharedDomain.ParseID(idStr); perr != nil {
				return perr
			}
			if run.TenantID, perr = sharedDomain.ParseID(tenantIDStr); perr != nil {
				return perr
			}
			if createdBy != nil && *createdBy != "" {
				if cb, cerr := sharedDomain.ParseID(*createdBy); cerr == nil {
					run.CreatedBy = &cb
				}
			}
			out = run
			return nil
		})
	return out, err
}

func (r *ReconciliationRunRepository) MarkCompleted(ctx context.Context, tenantID, id sharedDomain.ID, report json.RawMessage) error {
	return database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.RoleAppUser,
		func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `
				UPDATE financial.reconciliation_runs
				SET status = 'completed', report = $3, completed_at = now(), updated_at = now()
				WHERE id = $1 AND tenant_id = $2`,
				id.String(), tenantID.String(), []byte(report))
			return err
		})
}

func (r *ReconciliationRunRepository) MarkFailed(ctx context.Context, tenantID, id sharedDomain.ID, errMsg string) error {
	return database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.RoleAppUser,
		func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `
				UPDATE financial.reconciliation_runs
				SET status = 'failed', error = $3, completed_at = now(), updated_at = now()
				WHERE id = $1 AND tenant_id = $2`,
				id.String(), tenantID.String(), errMsg)
			return err
		})
}

// GoLiveForTenant returns the go-live the tenant's latest completed import
// reconciliation recorded: its billing_starts ("YYYY-MM"), or a hold when it
// had none (billing_hold). The zero GoLive when no reconciliation recorded one.
func (r *ReconciliationRunRepository) GoLiveForTenant(ctx context.Context, tenantID sharedDomain.ID) (services.GoLive, error) {
	var month string
	var hold bool
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.RoleAppUser,
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, `
				SELECT COALESCE(report->>'billing_starts', ''), COALESCE((report->>'billing_hold')::boolean, false)
				FROM financial.reconciliation_runs
				WHERE tenant_id = $1 AND status = 'completed'
				  AND (COALESCE(report->>'billing_starts', '') <> '' OR COALESCE((report->>'billing_hold')::boolean, false))
				ORDER BY completed_at DESC
				LIMIT 1`, tenantID.String()).Scan(&month, &hold)
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return services.GoLive{}, nil
	}
	if err != nil {
		return services.GoLive{}, err
	}
	if hold {
		return services.GoLive{Hold: true}, nil
	}
	t, perr := time.Parse("2006-01", month)
	if perr != nil {
		return services.GoLive{}, nil
	}
	return services.GoLive{Month: t}, nil
}
