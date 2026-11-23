package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	sharedcfgdb "maagi/internal/shared/infrastructure/sqlc/sharedcfg/gen"
)

// PostgresTenantConfigStore is the L2 (tenant) override store over config.tenant_settings — the
// per-tenant override table keyed by the canonical registry key (config consolidation CFG.3). The L2
// analogue of PostgresEntityConfigStore. TENANT-SCOPED (forced RLS) — every read/write binds to a tenant
// tx on the given tenant. Satisfies customizations.TenantConfigReader + TenantConfigWriter.
type PostgresTenantConfigStore struct {
	pilotPool *pgxpool.Pool
}

// NewPostgresTenantConfigStore constructs the store over the pilot pgx pool.
func NewPostgresTenantConfigStore(pilotPool *pgxpool.Pool) *PostgresTenantConfigStore {
	return &PostgresTenantConfigStore{pilotPool: pilotPool}
}

var (
	_ customizations.TenantConfigReader = (*PostgresTenantConfigStore)(nil)
	_ customizations.TenantConfigWriter = (*PostgresTenantConfigStore)(nil)
)

// GetTenantOverrides returns the tenant's L2 override map + version (empty, not error, when no row).
func (s *PostgresTenantConfigStore) GetTenantOverrides(ctx context.Context, tenantID sharedDomain.ID) (customizations.TenantOverrides, error) {
	if s == nil || s.pilotPool == nil {
		return customizations.TenantOverrides{}, fmt.Errorf("tenant config store: nil pool")
	}
	if tenantID.IsZero() {
		return customizations.TenantOverrides{}, fmt.Errorf("tenant config: empty tenant id")
	}

	var out customizations.TenantOverrides
	err := database.RunInTenantTx(ctx, s.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, e := sharedcfgdb.New(tx).GetTenantConfig(ctx, idToPgUUID(tenantID))
			if errors.Is(e, pgx.ErrNoRows) {
				return nil // no overrides — empty result
			}
			if e != nil {
				return e
			}
			m, de := decodeOverrides(row.Overrides)
			if de != nil {
				return de
			}
			out = customizations.TenantOverrides{Overrides: m, Version: int(row.Version)}
			return nil
		})
	if err != nil {
		return customizations.TenantOverrides{}, fmt.Errorf("get tenant overrides %s: %w", tenantID, err)
	}
	return out, nil
}

// ApplyTenantOverrides merges writes into the tenant's map and appends a version row, in one tx. A write
// whose value is JSON null clears that key (re-inherit L0→L1). Version bumps by 1 (starts at 1).
func (s *PostgresTenantConfigStore) ApplyTenantOverrides(ctx context.Context, tenantID sharedDomain.ID, actor *sharedDomain.ID, reason string, writes []customizations.ConfigKnobWrite) error {
	if s == nil || s.pilotPool == nil {
		return fmt.Errorf("tenant config store: nil pool")
	}
	if tenantID.IsZero() {
		return fmt.Errorf("tenant config: empty tenant id")
	}
	if len(writes) == 0 {
		return nil
	}

	// InTenantTx (enlist-or-open), not RunInTenantTx (always-open): a standalone caller (the admin
	// PATCH /config write, tests) opens+commits a fresh tenant tx, but a caller already holding an
	// ambient tenant tx enlists here (savepoint) so the override write commits/rolls back atomically
	// with it — mirroring PostgresEntityConfigStore.ApplyEntityOverrides.
	return database.InTenantTx(ctx, s.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := sharedcfgdb.New(tx)
			tid := idToPgUUID(tenantID)
			current := map[string]json.RawMessage{}
			hadRow := false
			row, e := q.GetTenantConfig(ctx, tid)
			switch {
			case errors.Is(e, pgx.ErrNoRows):
				// first write for this tenant
			case e != nil:
				return e
			default:
				m, de := decodeOverrides(row.Overrides)
				if de != nil {
					return de
				}
				current = m
				hadRow = true
			}

			merged := customizations.MergeOverrides(current, writes)
			// Don't create a spurious empty row/version when a write reduces to nothing
			// — e.g. an all-echo write (CFG.3b-2 clears) against a tenant with no row yet.
			if len(merged) == 0 && !hadRow {
				return nil
			}
			encoded, me := json.Marshal(merged)
			if me != nil {
				return fmt.Errorf("encode merged overrides: %w", me)
			}
			// CFG.5: version row via the shared helper (in-SQL bump); reuse it for the main row.
			newVersion, ve := AppendVersion(ctx, tx, tenantConfigVersionSpec,
				[]any{tid}, encoded, actor, reason, "set", nil)
			if ve != nil {
				return ve
			}
			return q.UpsertTenantConfig(ctx, sharedcfgdb.UpsertTenantConfigParams{
				TenantID:  tid,
				Overrides: encoded,
				Version:   int32(newVersion),
				UpdatedBy: idPtrToPgUUID(actor),
			})
		})
}

// ListTenantConfigVersions returns the L2 version history for a tenant, newest first (CFG.5b). Empty when
// the tenant has no overrides. TENANT-SCOPED (forced RLS) — binds to a tenant tx on that tenant.
func (s *PostgresTenantConfigStore) ListTenantConfigVersions(ctx context.Context, tenantID sharedDomain.ID) ([]VersionRow, error) {
	if s == nil || s.pilotPool == nil {
		return nil, fmt.Errorf("tenant config store: nil pool")
	}
	if tenantID.IsZero() {
		return nil, fmt.Errorf("tenant config: empty tenant id")
	}
	var out []VersionRow
	err := database.RunInTenantTx(ctx, s.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			vs, e := ListVersions(ctx, tx, tenantConfigVersionSpec, []any{idToPgUUID(tenantID)})
			out = vs
			return e
		})
	if err != nil {
		return nil, fmt.Errorf("list tenant config versions %s: %w", tenantID, err)
	}
	return out, nil
}

// RollbackTenantConfig restores the tenant's overrides to the snapshot stored at toVersion, appending a new
// 'rollback' version and writing the live row in one tx (CFG.5b). Returns the new version number;
// ErrConfigVersionNotFound when toVersion doesn't exist.
func (s *PostgresTenantConfigStore) RollbackTenantConfig(ctx context.Context, tenantID sharedDomain.ID, toVersion int, actor *sharedDomain.ID, reason string) (int, error) {
	if s == nil || s.pilotPool == nil {
		return 0, fmt.Errorf("tenant config store: nil pool")
	}
	if tenantID.IsZero() {
		return 0, fmt.Errorf("tenant config: empty tenant id")
	}
	var newVersion int
	err := database.InTenantTx(ctx, s.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := sharedcfgdb.New(tx)
			tid := idToPgUUID(tenantID)
			v, e := Rollback(ctx, tx, tenantConfigVersionSpec, []any{tid}, toVersion, actor, reason,
				func(snapshot []byte, newV int) error {
					return q.UpsertTenantConfig(ctx, sharedcfgdb.UpsertTenantConfigParams{
						TenantID:  tid,
						Overrides: snapshot,
						Version:   int32(newV),
						UpdatedBy: idPtrToPgUUID(actor),
					})
				})
			newVersion = v
			return e
		})
	if err != nil {
		return 0, fmt.Errorf("rollback tenant config %s to v%d: %w", tenantID, toVersion, err)
	}
	return newVersion, nil
}
