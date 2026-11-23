package repositories

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
)

// ErrConfigVersionNotFound is returned by Rollback when the requested target version does not exist for
// the scope (so a bad rollback request is a clean not-found, not an opaque scan error). Aliases the neutral
// customizations sentinel so presentation handlers can match it without importing infrastructure.
var ErrConfigVersionNotFound = customizations.ErrConfigVersionNotFound

// VersionRow is one row of a config `_versions` table as returned by ListVersions — the generic shape all
// four layers share (the snapshot payload stays opaque []byte; the caller decodes it per layer).
type VersionRow struct {
	Version        int
	Snapshot       []byte
	ChangedBy      *sharedDomain.ID
	Reason         string
	ChangeKind     string
	RolledBackFrom *int
	CreatedAt      time.Time
}

// config_version_store.go — the one generic append-on-write + rollback-provenance helper for the config
// ladder's `_versions` tables (CFG.5). It owns the invariant skeleton — the monotonic in-SQL version
// bump (COALESCE(MAX(version),0)+1 over the scope, the proven template idiom), the immutable insert, and
// the standard columns (version, <snapshot>, changed_by, reason, change_kind, rolled_back_from) — and is
// parameterized by the per-layer shape (table, scope-key columns, snapshot column). It runs INSIDE the
// caller's tx, so RLS / system-vs-tenant binding stays the caller's concern. Replaces the per-store
// hand-rolled version inserts (platform / tenant / entity). See
// docs/proposals/architecture/config-versioning-unification.md.

// VersionSpec describes one layer's version table: its name, scope-key columns (in order), and the JSONB
// snapshot column (value / overrides / config).
type VersionSpec struct {
	Table       string
	ScopeCols   []string
	SnapshotCol string
}

// Per-layer specs for the config.* version tables (CFG.5). The old tenant.* template tables
// (regulatory_profile_versions, tenant_settings_versions) keep their own append until they drop at 3c.
var (
	platformConfigVersionSpec = VersionSpec{Table: "config.platform_config_versions", ScopeCols: []string{"key"}, SnapshotCol: "value"}
	tenantConfigVersionSpec   = VersionSpec{Table: "config.tenant_settings_versions", ScopeCols: []string{"tenant_id"}, SnapshotCol: "overrides"}
	entityConfigVersionSpec   = VersionSpec{Table: "config.entity_config_versions", ScopeCols: []string{"tenant_id", "entity_type", "entity_id"}, SnapshotCol: "overrides"}
)

// AppendVersion inserts the next monotonic version row for a scope and returns the new version number.
// The version is COALESCE(MAX(version),0)+1 over the scope (computed in-SQL, concurrency-safe against the
// UNIQUE(scope, version) constraint — no caller pre-read). snapshot is the layer's JSONB payload; a nil
// rolledBackFrom is stored NULL (set `&toVersion` only for a rollback row). changeKind ∈ set|rollback|backfill.
func AppendVersion(
	ctx context.Context,
	tx pgx.Tx,
	spec VersionSpec,
	scopeVals []any,
	snapshot []byte,
	changedBy *sharedDomain.ID,
	reason, changeKind string,
	rolledBackFrom *int,
) (int, error) {
	if len(spec.ScopeCols) != len(scopeVals) {
		return 0, fmt.Errorf("config version: %d scope cols but %d values for %s", len(spec.ScopeCols), len(scopeVals), spec.Table)
	}
	n := len(spec.ScopeCols)

	cols := append(append([]string{}, spec.ScopeCols...), "version", spec.SnapshotCol, "changed_by", "reason", "change_kind", "rolled_back_from")

	// SELECT projection: scope values as $1..$n (reused in the WHERE), then the computed version, snapshot
	// (cast to jsonb — pgx would otherwise send []byte as bytea), and the metadata columns.
	sel := make([]string, 0, len(cols))
	args := make([]any, 0, n+5)
	for i, v := range scopeVals {
		sel = append(sel, fmt.Sprintf("$%d", i+1))
		args = append(args, v)
	}
	sel = append(sel, "COALESCE(MAX(version), 0) + 1")
	sel = append(sel, fmt.Sprintf("$%d::jsonb", len(args)+1))
	args = append(args, string(snapshot))
	sel = append(sel, fmt.Sprintf("$%d", len(args)+1))
	args = append(args, idPtrToPgUUID(changedBy))
	sel = append(sel, fmt.Sprintf("$%d", len(args)+1))
	args = append(args, pgTextNullable(reason))
	sel = append(sel, fmt.Sprintf("$%d", len(args)+1))
	args = append(args, changeKind)
	sel = append(sel, fmt.Sprintf("$%d", len(args)+1))
	args = append(args, rolledBackFrom)

	where := make([]string, n)
	for i, c := range spec.ScopeCols {
		where[i] = fmt.Sprintf("%s = $%d", c, i+1)
	}

	sql := fmt.Sprintf(
		"INSERT INTO %s (%s) SELECT %s FROM %s WHERE %s RETURNING version",
		spec.Table, strings.Join(cols, ", "), strings.Join(sel, ", "), spec.Table, strings.Join(where, " AND "),
	)

	var version int
	if err := tx.QueryRow(ctx, sql, args...).Scan(&version); err != nil {
		return 0, fmt.Errorf("append version to %s: %w", spec.Table, err)
	}
	return version, nil
}

// scopeWhere builds the "col = $1 AND ..." predicate over a spec's scope columns (ordinals $1..$n).
func scopeWhere(cols []string) string {
	where := make([]string, len(cols))
	for i, c := range cols {
		where[i] = fmt.Sprintf("%s = $%d", c, i+1)
	}
	return strings.Join(where, " AND ")
}

// ListVersions returns a scope's version history, newest first — the one generic read across all four
// layers (CFG.5b). The snapshot payload is returned opaque ([]byte); the caller decodes it per layer.
func ListVersions(ctx context.Context, tx pgx.Tx, spec VersionSpec, scopeVals []any) ([]VersionRow, error) {
	if len(spec.ScopeCols) != len(scopeVals) {
		return nil, fmt.Errorf("config version: %d scope cols but %d values for %s", len(spec.ScopeCols), len(scopeVals), spec.Table)
	}
	sql := fmt.Sprintf(
		"SELECT version, %s, changed_by, reason, change_kind, rolled_back_from, created_at FROM %s WHERE %s ORDER BY version DESC",
		spec.SnapshotCol, spec.Table, scopeWhere(spec.ScopeCols),
	)
	rows, err := tx.Query(ctx, sql, scopeVals...)
	if err != nil {
		return nil, fmt.Errorf("list versions from %s: %w", spec.Table, err)
	}
	defer rows.Close()

	var out []VersionRow
	for rows.Next() {
		var (
			r         VersionRow
			snap      []byte
			changedBy pgtype.UUID
			reason    *string
			createdAt time.Time
		)
		if e := rows.Scan(&r.Version, &snap, &changedBy, &reason, &r.ChangeKind, &r.RolledBackFrom, &createdAt); e != nil {
			return nil, fmt.Errorf("scan version from %s: %w", spec.Table, e)
		}
		r.Snapshot = snap
		r.ChangedBy = pgUUIDToIDPtr(changedBy)
		if reason != nil {
			r.Reason = *reason
		}
		r.CreatedAt = createdAt
		out = append(out, r)
	}
	if e := rows.Err(); e != nil {
		return nil, fmt.Errorf("list versions from %s: %w", spec.Table, e)
	}
	return out, nil
}

// readVersionSnapshot returns the snapshot payload stored at a specific version for a scope, or
// ErrConfigVersionNotFound when no such version exists.
func readVersionSnapshot(ctx context.Context, tx pgx.Tx, spec VersionSpec, scopeVals []any, version int) ([]byte, error) {
	if len(spec.ScopeCols) != len(scopeVals) {
		return nil, fmt.Errorf("config version: %d scope cols but %d values for %s", len(spec.ScopeCols), len(scopeVals), spec.Table)
	}
	args := append(append([]any{}, scopeVals...), version)
	sql := fmt.Sprintf(
		"SELECT %s FROM %s WHERE %s AND version = $%d",
		spec.SnapshotCol, spec.Table, scopeWhere(spec.ScopeCols), len(args),
	)
	var snap []byte
	if e := tx.QueryRow(ctx, sql, args...).Scan(&snap); e != nil {
		if errors.Is(e, pgx.ErrNoRows) {
			return nil, ErrConfigVersionNotFound
		}
		return nil, fmt.Errorf("read version %d from %s: %w", version, spec.Table, e)
	}
	return snap, nil
}

// Rollback restores a scope to the snapshot stored at toVersion: it reads that version's snapshot, appends
// a NEW 'rollback' version (rolled_back_from = toVersion — history is never mutated), then invokes
// applyCurrent to write the snapshot onto the layer's live row under the new version number. All three run
// in the caller's tx, so they commit or roll back atomically. Returns the new version number.
// ErrConfigVersionNotFound when toVersion doesn't exist. The template's exact algorithm, now shared.
func Rollback(
	ctx context.Context,
	tx pgx.Tx,
	spec VersionSpec,
	scopeVals []any,
	toVersion int,
	changedBy *sharedDomain.ID,
	reason string,
	applyCurrent func(snapshot []byte, newVersion int) error,
) (int, error) {
	snap, err := readVersionSnapshot(ctx, tx, spec, scopeVals, toVersion)
	if err != nil {
		return 0, err
	}
	newVersion, err := AppendVersion(ctx, tx, spec, scopeVals, snap, changedBy, reason, "rollback", &toVersion)
	if err != nil {
		return 0, err
	}
	if applyCurrent != nil {
		if err := applyCurrent(snap, newVersion); err != nil {
			return 0, err
		}
	}
	return newVersion, nil
}
