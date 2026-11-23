package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/reporting/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// PgxKPISnapshotStore is the production services.KPISnapshotStore: it persists
// and reads reporting.agency_kpi_snapshots through database.InTenantTx so the
// tenant RLS GUC is set (the table is FORCE RLS; a bare query/DML would return
// no rows / be rejected) — enlisting in the caller's tx when present, else
// opening its own tenant-scoped tx.
type PgxKPISnapshotStore struct {
	pool *pgxpool.Pool
}

// NewPgxKPISnapshotStore constructs a snapshot store backed by the RLS-fenced pool.
func NewPgxKPISnapshotStore(pool *pgxpool.Pool) *PgxKPISnapshotStore {
	return &PgxKPISnapshotStore{pool: pool}
}

// UpsertDaily records today's snapshot, one row per (tenant_id, captured_on).
func (s *PgxKPISnapshotStore) UpsertDaily(ctx context.Context, tenantID domain.ID, snap services.AgencyKPISnapshot) error {
	if s == nil || s.pool == nil || tenantID.IsEmpty() {
		return nil
	}
	metrics := snap.Metrics
	if metrics == nil {
		metrics = map[string]float64{}
	}
	metricsJSON, err := json.Marshal(metrics)
	if err != nil {
		return err
	}
	return database.InTenantTx(ctx, s.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `
				INSERT INTO reporting.agency_kpi_snapshots
					(tenant_id, captured_on, metrics)
				VALUES ($1::uuid, $2::date, $3::jsonb)
				ON CONFLICT (tenant_id, captured_on) DO UPDATE SET
					metrics    = EXCLUDED.metrics,
					updated_at = NOW()`,
				tenantID.String(), snap.CapturedOn, metricsJSON)
			return err
		})
}

// Baseline returns the most recent snapshot captured on or before onOrBefore,
// or (nil, nil) when the tenant has no snapshot that old yet.
func (s *PgxKPISnapshotStore) Baseline(ctx context.Context, tenantID domain.ID, onOrBefore time.Time) (*services.AgencyKPISnapshot, error) {
	if s == nil || s.pool == nil || tenantID.IsEmpty() {
		return nil, nil
	}
	var snap services.AgencyKPISnapshot
	var metricsJSON []byte
	err := database.InTenantTx(ctx, s.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, `
				SELECT captured_on, metrics
				FROM reporting.agency_kpi_snapshots
				WHERE tenant_id = $1::uuid AND captured_on <= $2::date
				ORDER BY captured_on DESC
				LIMIT 1`,
				tenantID.String(), onOrBefore,
			).Scan(&snap.CapturedOn, &metricsJSON)
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	snap.Metrics = map[string]float64{}
	if len(metricsJSON) > 0 {
		if err := json.Unmarshal(metricsJSON, &snap.Metrics); err != nil {
			return nil, err
		}
	}
	return &snap, nil
}
