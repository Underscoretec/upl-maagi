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

// PostgresPlatformConfigStore reads/writes L0 platform-default overrides in config.platform_configs and
// records Go-baseline versions in config.platform_baseline_versions. GLOBAL reference data (no RLS) — all
// access binds to database.RunInSystemTx. Satisfies customizations.PlatformConfigStore (read) + the CFG.6
// write/baseline surface.
type PostgresPlatformConfigStore struct {
	pilotPool *pgxpool.Pool
}

// NewPostgresPlatformConfigStore constructs the store over the pilot pgx pool.
func NewPostgresPlatformConfigStore(pilotPool *pgxpool.Pool) *PostgresPlatformConfigStore {
	return &PostgresPlatformConfigStore{pilotPool: pilotPool}
}

// Compile-time assertion: satisfies the driver-free provider port.
var _ customizations.PlatformConfigStore = (*PostgresPlatformConfigStore)(nil)

// GetOverride returns the JSON override for key, found=false when no row exists.
func (s *PostgresPlatformConfigStore) GetOverride(ctx context.Context, key string) (json.RawMessage, bool, error) {
	if s == nil || s.pilotPool == nil {
		return nil, false, fmt.Errorf("platform config store: nil pool")
	}
	var value json.RawMessage
	found := false
	err := database.RunInSystemTx(ctx, s.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		v, e := sharedcfgdb.New(tx).GetPlatformConfig(ctx, key)
		if errors.Is(e, pgx.ErrNoRows) {
			return nil
		}
		if e != nil {
			return e
		}
		value = v
		found = true
		return nil
	})
	if err != nil {
		return nil, false, fmt.Errorf("get platform config %q: %w", key, err)
	}
	return value, found, nil
}

// ListOverrides returns every L0 override row as key→value — used by the admin platform read to overlay
// live overrides on top of the registry defaults. GLOBAL; binds to RunInSystemTx.
func (s *PostgresPlatformConfigStore) ListOverrides(ctx context.Context) (map[string]json.RawMessage, error) {
	if s == nil || s.pilotPool == nil {
		return nil, fmt.Errorf("platform config store: nil pool")
	}
	out := map[string]json.RawMessage{}
	err := database.RunInSystemTx(ctx, s.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := sharedcfgdb.New(tx).ListPlatformConfigs(ctx)
		if e != nil {
			return e
		}
		for _, r := range rows {
			out[r.Key] = r.Value
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("list platform overrides: %w", err)
	}
	return out, nil
}

// SetOverride upserts a platform-admin L0 override for key and appends a 'set' version row (CFG.6 — the
// runtime write path for L0 defaults). GLOBAL (no RLS); binds to RunInSystemTx. actor is the platform
// admin's id (nil → NULL). An empty table stays behaviour-neutral — only an explicit override row changes
// a resolver's L0 floor (see ResolveL0).
func (s *PostgresPlatformConfigStore) SetOverride(ctx context.Context, key string, value json.RawMessage, actor *sharedDomain.ID, reason string) error {
	if s == nil || s.pilotPool == nil {
		return fmt.Errorf("platform config store: nil pool")
	}
	if key == "" {
		return fmt.Errorf("platform config: empty key")
	}
	if len(value) == 0 {
		return fmt.Errorf("platform config: empty value for %q", key)
	}
	return database.RunInSystemTx(ctx, s.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		q := sharedcfgdb.New(tx)
		if e := q.UpsertPlatformConfig(ctx, sharedcfgdb.UpsertPlatformConfigParams{
			Key: key, Value: value, UpdatedBy: idPtrToPgUUID(actor),
		}); e != nil {
			return fmt.Errorf("upsert platform config %q: %w", key, e)
		}
		// CFG.5: version row via the shared helper (in-SQL bump). platform_configs has no
		// version column, so the returned version is not reused here.
		if _, e := AppendVersion(ctx, tx, platformConfigVersionSpec, []any{key}, value, actor, reason, "set", nil); e != nil {
			return fmt.Errorf("version platform config %q: %w", key, e)
		}
		return nil
	})
}

// DeleteOverride removes the L0 override for key (reverting that key to the resolver's Go floor) and, when
// a row existed, appends a 'rollback' version recording the removed value. Returns whether a row was
// removed. GLOBAL; binds to RunInSystemTx.
func (s *PostgresPlatformConfigStore) DeleteOverride(ctx context.Context, key string, actor *sharedDomain.ID, reason string) (bool, error) {
	if s == nil || s.pilotPool == nil {
		return false, fmt.Errorf("platform config store: nil pool")
	}
	existed := false
	err := database.RunInSystemTx(ctx, s.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		q := sharedcfgdb.New(tx)
		prev, e := q.DeletePlatformConfig(ctx, key)
		if errors.Is(e, pgx.ErrNoRows) {
			return nil // nothing to revert
		}
		if e != nil {
			return fmt.Errorf("delete platform config %q: %w", key, e)
		}
		existed = true
		// CFG.5: version row via the shared helper (in-SQL bump). This is a clear-to-floor delete, not a
		// restore-to-version, so rolled_back_from stays NULL; the 'rollback' kind records the removed value.
		if _, e := AppendVersion(ctx, tx, platformConfigVersionSpec, []any{key}, prev, actor, reason, "rollback", nil); e != nil {
			return fmt.Errorf("version platform config rollback %q: %w", key, e)
		}
		return nil
	})
	return existed, err
}

// ListPlatformConfigVersions returns the L0 version history for a key, newest first (CFG.5b). Empty when
// the key has never had an override written. GLOBAL (no RLS); binds to RunInSystemTx.
func (s *PostgresPlatformConfigStore) ListPlatformConfigVersions(ctx context.Context, key string) ([]VersionRow, error) {
	if s == nil || s.pilotPool == nil {
		return nil, fmt.Errorf("platform config store: nil pool")
	}
	if key == "" {
		return nil, fmt.Errorf("platform config: empty key")
	}
	var out []VersionRow
	err := database.RunInSystemTx(ctx, s.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		vs, e := ListVersions(ctx, tx, platformConfigVersionSpec, []any{key})
		out = vs
		return e
	})
	if err != nil {
		return nil, fmt.Errorf("list platform config versions %q: %w", key, err)
	}
	return out, nil
}

// RollbackPlatformConfig restores the L0 override for key to the value stored at toVersion, appending a new
// 'rollback' version and upserting the live platform_configs row in one tx (CFG.5b). platform_configs has
// no version column, so the live row just takes the restored value. Returns the new version number;
// ErrConfigVersionNotFound when toVersion doesn't exist. GLOBAL (no RLS); binds to RunInSystemTx.
func (s *PostgresPlatformConfigStore) RollbackPlatformConfig(ctx context.Context, key string, toVersion int, actor *sharedDomain.ID, reason string) (int, error) {
	if s == nil || s.pilotPool == nil {
		return 0, fmt.Errorf("platform config store: nil pool")
	}
	if key == "" {
		return 0, fmt.Errorf("platform config: empty key")
	}
	var newVersion int
	err := database.RunInSystemTx(ctx, s.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		q := sharedcfgdb.New(tx)
		v, e := Rollback(ctx, tx, platformConfigVersionSpec, []any{key}, toVersion, actor, reason,
			func(snapshot []byte, _ int) error {
				return q.UpsertPlatformConfig(ctx, sharedcfgdb.UpsertPlatformConfigParams{
					Key: key, Value: snapshot, UpdatedBy: idPtrToPgUUID(actor),
				})
			})
		newVersion = v
		return e
	})
	if err != nil {
		return 0, fmt.Errorf("rollback platform config %q to v%d: %w", key, toVersion, err)
	}
	return newVersion, nil
}

// RecordBaselineIfChanged records a new Go-baseline version when the current fingerprint differs from the
// latest recorded one (or none exists). An xact advisory lock serializes concurrent startups (blue/green)
// so two boots can't both claim the same version number. Returns the effective version + whether a new row
// was written.
func (s *PostgresPlatformConfigStore) RecordBaselineIfChanged(ctx context.Context, fingerprint string, snapshot json.RawMessage) (version int, recorded bool, err error) {
	if s == nil || s.pilotPool == nil {
		return 0, false, fmt.Errorf("platform config store: nil pool")
	}
	err = database.RunInSystemTx(ctx, s.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		q := sharedcfgdb.New(tx)
		if e := q.LockPlatformBaseline(ctx); e != nil { // serialize baseline recording for the tx
			return e
		}
		var maxV int32
		latest, e := q.LatestPlatformBaseline(ctx)
		switch {
		case errors.Is(e, pgx.ErrNoRows):
			maxV = 0
		case e != nil:
			return e
		default:
			if latest.Fingerprint == fingerprint {
				version = int(latest.Version)
				return nil // unchanged — nothing to record
			}
			maxV = latest.Version
		}
		next := maxV + 1
		if e := q.InsertPlatformBaseline(ctx, sharedcfgdb.InsertPlatformBaselineParams{
			Version: next, Fingerprint: fingerprint, Snapshot: snapshot,
		}); e != nil {
			return e
		}
		version = int(next)
		recorded = true
		return nil
	})
	if err != nil {
		return 0, false, fmt.Errorf("record baseline: %w", err)
	}
	return version, recorded, nil
}

// LatestBaseline returns the most recent recorded baseline (found=false when none has been recorded yet).
// Snapshot is omitted here (callers that need it use ListBaselines) — this is the cheap version header for
// the admin platform read.
func (s *PostgresPlatformConfigStore) LatestBaseline(ctx context.Context) (customizations.BaselineVersion, bool, error) {
	if s == nil || s.pilotPool == nil {
		return customizations.BaselineVersion{}, false, fmt.Errorf("platform config store: nil pool")
	}
	var bv customizations.BaselineVersion
	found := false
	err := database.RunInSystemTx(ctx, s.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		row, e := sharedcfgdb.New(tx).LatestPlatformBaseline(ctx)
		if errors.Is(e, pgx.ErrNoRows) {
			return nil
		}
		if e != nil {
			return e
		}
		bv = customizations.BaselineVersion{Version: int(row.Version), Fingerprint: row.Fingerprint, CreatedAt: row.CreatedAt.Time}
		found = true
		return nil
	})
	if err != nil {
		return customizations.BaselineVersion{}, false, fmt.Errorf("latest baseline: %w", err)
	}
	return bv, found, nil
}

// ListBaselines returns all recorded baseline versions (newest first), including each snapshot (for diff /
// rollback).
func (s *PostgresPlatformConfigStore) ListBaselines(ctx context.Context) ([]customizations.BaselineVersion, error) {
	if s == nil || s.pilotPool == nil {
		return nil, fmt.Errorf("platform config store: nil pool")
	}
	var out []customizations.BaselineVersion
	err := database.RunInSystemTx(ctx, s.pilotPool, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := sharedcfgdb.New(tx).ListPlatformBaselines(ctx)
		if e != nil {
			return e
		}
		for _, r := range rows {
			out = append(out, customizations.BaselineVersion{
				Version: int(r.Version), Fingerprint: r.Fingerprint, Snapshot: r.Snapshot, CreatedAt: r.CreatedAt.Time,
			})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("list baselines: %w", err)
	}
	return out, nil
}
