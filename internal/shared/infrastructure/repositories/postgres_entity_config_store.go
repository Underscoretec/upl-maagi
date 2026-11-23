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

// PostgresEntityConfigStore is the L3 (entity) override store over config.entity_configs — the
// centralized, entity-generic per-entity override table (config consolidation C2). TENANT-SCOPED
// (forced RLS) — every read/write binds to database.RunInTenantTx on the ref's tenant. Satisfies
// customizations.EntityConfigReader + EntityConfigWriter.
type PostgresEntityConfigStore struct {
	pilotPool *pgxpool.Pool
}

// NewPostgresEntityConfigStore constructs the store over the pilot pgx pool.
func NewPostgresEntityConfigStore(pilotPool *pgxpool.Pool) *PostgresEntityConfigStore {
	return &PostgresEntityConfigStore{pilotPool: pilotPool}
}

var (
	_ customizations.EntityConfigReader = (*PostgresEntityConfigStore)(nil)
	_ customizations.EntityConfigWriter = (*PostgresEntityConfigStore)(nil)
)

// GetEntityOverrides returns the entity's L3 override map + version (empty, not error, when no row).
func (s *PostgresEntityConfigStore) GetEntityOverrides(ctx context.Context, ref customizations.EntityRef) (customizations.EntityOverrides, error) {
	if s == nil || s.pilotPool == nil {
		return customizations.EntityOverrides{}, fmt.Errorf("entity config store: nil pool")
	}
	if err := validateRef(ref); err != nil {
		return customizations.EntityOverrides{}, err
	}

	var out customizations.EntityOverrides
	err := database.RunInTenantTx(ctx, s.pilotPool, ref.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, e := sharedcfgdb.New(tx).GetEntityConfig(ctx, sharedcfgdb.GetEntityConfigParams{
				TenantID:   idToPgUUID(ref.TenantID),
				EntityType: ref.Type,
				EntityID:   idToPgUUID(ref.ID),
			})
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
			out = customizations.EntityOverrides{Overrides: m, Version: int(row.Version)}
			return nil
		})
	if err != nil {
		return customizations.EntityOverrides{}, fmt.Errorf("get entity overrides %s/%s: %w", ref.Type, ref.ID, err)
	}
	return out, nil
}

// ApplyEntityOverrides merges writes into the entity's map and appends a version row, in one tx. A write
// whose value is JSON null clears that key. Version bumps by 1 (starts at 1 for the first write).
func (s *PostgresEntityConfigStore) ApplyEntityOverrides(ctx context.Context, ref customizations.EntityRef, actor *sharedDomain.ID, reason string, writes []customizations.ConfigKnobWrite) error {
	if s == nil || s.pilotPool == nil {
		return fmt.Errorf("entity config store: nil pool")
	}
	if err := validateRef(ref); err != nil {
		return err
	}
	if len(writes) == 0 {
		return nil
	}

	// InTenantTx (enlist-or-open), not RunInTenantTx (always-open): a standalone
	// caller (the admin PATCH /config write, tests) still opens+commits a fresh
	// tenant tx, but a caller that already holds an ambient tenant tx — the lease
	// create/update path, which wraps persist + this sync in one unit-of-work —
	// ENLISTS here (in a savepoint), so the override write commits or rolls back
	// atomically with the lease (C3 import-safety: no lost override once the
	// leases.settings column is gone).
	return database.InTenantTx(ctx, s.pilotPool, ref.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := sharedcfgdb.New(tx)
			params := sharedcfgdb.GetEntityConfigParams{
				TenantID:   idToPgUUID(ref.TenantID),
				EntityType: ref.Type,
				EntityID:   idToPgUUID(ref.ID),
			}
			current := map[string]json.RawMessage{}
			row, e := q.GetEntityConfig(ctx, params)
			switch {
			case errors.Is(e, pgx.ErrNoRows):
				// first write for this entity
			case e != nil:
				return e
			default:
				m, de := decodeOverrides(row.Overrides)
				if de != nil {
					return de
				}
				current = m
			}

			merged := customizations.MergeOverrides(current, writes)
			encoded, me := json.Marshal(merged)
			if me != nil {
				return fmt.Errorf("encode merged overrides: %w", me)
			}
			// CFG.5: append the version row via the shared helper (in-SQL bump) and reuse the
			// returned version for the main row, so the two stay in lockstep.
			newVersion, ve := AppendVersion(ctx, tx, entityConfigVersionSpec,
				[]any{params.TenantID, ref.Type, params.EntityID}, encoded, actor, reason, "set", nil)
			if ve != nil {
				return ve
			}
			return q.UpsertEntityConfig(ctx, sharedcfgdb.UpsertEntityConfigParams{
				TenantID:   params.TenantID,
				EntityType: ref.Type,
				EntityID:   params.EntityID,
				Overrides:  encoded,
				Version:    int32(newVersion),
				UpdatedBy:  idPtrToPgUUID(actor),
			})
		})
}

// ListEntityConfigVersions returns the L3 version history for an entity, newest first (CFG.5b). Empty when
// the entity has never been written. TENANT-SCOPED (forced RLS) — binds to a tenant tx on the ref's tenant.
func (s *PostgresEntityConfigStore) ListEntityConfigVersions(ctx context.Context, ref customizations.EntityRef) ([]VersionRow, error) {
	if s == nil || s.pilotPool == nil {
		return nil, fmt.Errorf("entity config store: nil pool")
	}
	if err := validateRef(ref); err != nil {
		return nil, err
	}
	var out []VersionRow
	err := database.RunInTenantTx(ctx, s.pilotPool, ref.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			vs, e := ListVersions(ctx, tx, entityConfigVersionSpec,
				[]any{idToPgUUID(ref.TenantID), ref.Type, idToPgUUID(ref.ID)})
			out = vs
			return e
		})
	if err != nil {
		return nil, fmt.Errorf("list entity config versions %s/%s: %w", ref.Type, ref.ID, err)
	}
	return out, nil
}

// RollbackEntityConfig restores the entity's overrides to the snapshot stored at toVersion, appending a new
// 'rollback' version and writing the live row in one tx (CFG.5b). Returns the new version number;
// ErrConfigVersionNotFound when toVersion doesn't exist.
func (s *PostgresEntityConfigStore) RollbackEntityConfig(ctx context.Context, ref customizations.EntityRef, toVersion int, actor *sharedDomain.ID, reason string) (int, error) {
	if s == nil || s.pilotPool == nil {
		return 0, fmt.Errorf("entity config store: nil pool")
	}
	if err := validateRef(ref); err != nil {
		return 0, err
	}
	var newVersion int
	err := database.InTenantTx(ctx, s.pilotPool, ref.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := sharedcfgdb.New(tx)
			tid := idToPgUUID(ref.TenantID)
			eid := idToPgUUID(ref.ID)
			v, e := Rollback(ctx, tx, entityConfigVersionSpec, []any{tid, ref.Type, eid}, toVersion, actor, reason,
				func(snapshot []byte, newV int) error {
					return q.UpsertEntityConfig(ctx, sharedcfgdb.UpsertEntityConfigParams{
						TenantID:   tid,
						EntityType: ref.Type,
						EntityID:   eid,
						Overrides:  snapshot,
						Version:    int32(newV),
						UpdatedBy:  idPtrToPgUUID(actor),
					})
				})
			newVersion = v
			return e
		})
	if err != nil {
		return 0, fmt.Errorf("rollback entity config %s/%s to v%d: %w", ref.Type, ref.ID, toVersion, err)
	}
	return newVersion, nil
}

func validateRef(ref customizations.EntityRef) error {
	if ref.TenantID.IsZero() {
		return fmt.Errorf("entity config: empty tenant id")
	}
	if ref.ID.IsZero() {
		return fmt.Errorf("entity config: empty entity id")
	}
	if !customizations.KnownEntityKind(ref.Type) {
		return fmt.Errorf("entity config: unknown entity kind %q", ref.Type)
	}
	return nil
}

// NewLeaseExistsFunc builds the entity-ownership check for entity_type='lease': a tenant-scoped (RLS)
// EXISTS on rental.leases. Because the query runs in the caller's tenant context, it returns true only
// when the lease belongs to that tenant — so it doubles as the authorization check at the /config
// boundary. Register it on a customizations.EntityOwnership for the 'lease' kind.
func NewLeaseExistsFunc(pilotPool *pgxpool.Pool) customizations.EntityExistsFunc {
	return func(ctx context.Context, tenantID, id sharedDomain.ID) (bool, error) {
		if pilotPool == nil {
			return false, fmt.Errorf("lease exists: nil pool")
		}
		var exists bool
		err := database.RunInTenantTx(ctx, pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
			func(ctx context.Context, tx pgx.Tx) error {
				return tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM rental.leases WHERE id = $1)`, idToPgUUID(id)).Scan(&exists)
			})
		if err != nil {
			return false, fmt.Errorf("lease exists %s: %w", id, err)
		}
		return exists, nil
	}
}

// decodeOverrides parses the stored overrides JSONB into a key->raw map. An empty/absent blob → empty map.
func decodeOverrides(raw json.RawMessage) (map[string]json.RawMessage, error) {
	if len(raw) == 0 {
		return map[string]json.RawMessage{}, nil
	}
	m := map[string]json.RawMessage{}
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("decode overrides: %w", err)
	}
	return m, nil
}
