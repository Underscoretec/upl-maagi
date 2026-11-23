package repositories

import (
	"encoding/json"
	"time"

	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/reporting/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// PgxPeriodCloseStore is the production services.PeriodCloseStore: it
// persists/reads reporting.period_close through database.InTenantTx so the
// tenant RLS GUC is set (the table is FORCE RLS) — enlisting in the caller's
// tx when present, else opening its own tenant-scoped tx. Mirrors
// PgxKPISnapshotStore's ctx-only, driver-free shape (kpi_snapshot_store.go).
type PgxPeriodCloseStore struct {
	pool *pgxpool.Pool
}

// NewPgxPeriodCloseStore constructs a close-checklist store backed by the
// RLS-fenced pool.
func NewPgxPeriodCloseStore(pool *pgxpool.Pool) *PgxPeriodCloseStore {
	return &PgxPeriodCloseStore{pool: pool}
}

// periodCloseTaskStateJSON is the on-the-wire shape of one task_states entry.
// A plain struct (not services.PeriodCloseTaskState) because DoneBy is
// persisted as a string, not a domain.ID — keeping the JSON <-> domain.ID
// conversion local to this file.
type periodCloseTaskStateJSON struct {
	Done   bool       `json:"done"`
	DoneBy string     `json:"done_by,omitempty"`
	DoneAt *time.Time `json:"done_at,omitempty"`
}

func decodeTaskStates(raw []byte) (map[string]services.PeriodCloseTaskState, error) {
	states := map[string]services.PeriodCloseTaskState{}
	if len(raw) == 0 {
		return states, nil
	}
	var wire map[string]periodCloseTaskStateJSON
	if err := json.Unmarshal(raw, &wire); err != nil {
		return nil, err
	}
	for k, v := range wire {
		state := services.PeriodCloseTaskState{Done: v.Done, DoneAt: v.DoneAt}
		if v.DoneBy != "" {
			if id, err := domain.ParseID(v.DoneBy); err == nil {
				state.DoneBy = &id
			}
		}
		states[k] = state
	}
	return states, nil
}

// GetOrCreate returns the tenant's close row for periodMonth, creating an
// empty one if it does not exist yet. The INSERT ... ON CONFLICT DO UPDATE
// (a no-op touch of updated_at) makes this idempotent and race-free in one
// round trip — no separate SELECT-then-INSERT.
func (s *PgxPeriodCloseStore) GetOrCreate(ctx context.Context, tenantID domain.ID, periodMonth time.Time) (services.PeriodCloseRecord, error) {
	var record services.PeriodCloseRecord
	var taskStatesJSON []byte

	err := database.InTenantTx(ctx, s.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, `
				INSERT INTO reporting.period_close (id, tenant_id, period_month, task_states)
				VALUES (gen_random_uuid(), $1::uuid, $2::date, '{}'::jsonb)
				ON CONFLICT (tenant_id, period_month) DO UPDATE SET
					updated_at = reporting.period_close.updated_at
				RETURNING period_month, task_states, version`,
				tenantID.String(), periodMonth,
			).Scan(&record.PeriodMonth, &taskStatesJSON, &record.Version)
		})
	if err != nil {
		return services.PeriodCloseRecord{}, err
	}

	states, err := decodeTaskStates(taskStatesJSON)
	if err != nil {
		return services.PeriodCloseRecord{}, err
	}
	record.TenantID = tenantID
	record.TaskStates = states
	return record, nil
}

// ToggleTask upserts one task's persisted state. The `||` jsonb-concat
// operator merges just this one key into the existing task_states object
// (overwriting it if present, adding it if not), atomically — no read-modify-
// write round trip, no lost-update race between concurrent toggles of
// DIFFERENT tasks. The INSERT branch covers the never-read-yet case (no prior
// GetOrCreate call).
func (s *PgxPeriodCloseStore) ToggleTask(ctx context.Context, tenantID domain.ID, periodMonth time.Time, taskKey string, done bool, doneBy domain.ID) (services.PeriodCloseRecord, error) {
	entry := periodCloseTaskStateJSON{Done: done}
	if done {
		now := time.Now().UTC()
		entry.DoneBy = doneBy.String()
		entry.DoneAt = &now
	}
	patch, err := json.Marshal(map[string]periodCloseTaskStateJSON{taskKey: entry})
	if err != nil {
		return services.PeriodCloseRecord{}, err
	}

	var record services.PeriodCloseRecord
	var taskStatesJSON []byte

	err = database.InTenantTx(ctx, s.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, `
				INSERT INTO reporting.period_close (id, tenant_id, period_month, task_states)
				VALUES (gen_random_uuid(), $1::uuid, $2::date, $3::jsonb)
				ON CONFLICT (tenant_id, period_month) DO UPDATE SET
					task_states = reporting.period_close.task_states || $3::jsonb,
					version     = reporting.period_close.version + 1,
					updated_at  = now()
				RETURNING period_month, task_states, version`,
				tenantID.String(), periodMonth, patch,
			).Scan(&record.PeriodMonth, &taskStatesJSON, &record.Version)
		})
	if err != nil {
		return services.PeriodCloseRecord{}, err
	}

	states, err := decodeTaskStates(taskStatesJSON)
	if err != nil {
		return services.PeriodCloseRecord{}, err
	}
	record.TenantID = tenantID
	record.TaskStates = states
	return record, nil
}
