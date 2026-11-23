package seed

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

// permissionsFile is the reference file holding the GLOBAL permission catalog —
// the 180 permissions a fresh migration replay seeds with tenant_id NULL (incl.
// the `*:*` super-wildcard). The 5 permissions scoped to the system tenant
// (…001) are NOT here — they belong to the system-tenant seeder (see
// system_tenant.go). There are no tenant/demo permissions in the canonical set.
// (The TenantID field below is carried for generality — a future platform-sentinel
// permission could set it — but every row in the canonical catalog is global/NULL.)
const permissionsFile = "permissions.json"

// permissionRow mirrors one entry in configs/reference/permissions.json. The file
// is generated from a fresh migration replay; see the baseline plan's seed section.
// TenantID is NULL for the global catalog (the canonical case).
type permissionRow struct {
	Name        string  `json:"name"`
	Slug        string  `json:"slug"`
	Scope       string  `json:"scope"`
	Category    string  `json:"category"`
	Description string  `json:"description"`
	TenantID    *string `json:"tenant_id"`
}

// upsertPermissionSQL inserts or refreshes one catalog permission, keyed on the
// unique slug (identity.permissions.permissions_slug_key). tenant_id is set from
// the row (NULL for global, the zero sentinel for wildcards) on INSERT only — it
// is part of the row's identity and never rewritten on conflict. The other
// columns (name/description/category/scope) are kept in sync so a reference-file
// change propagates. The WHERE guard makes the UPDATE (and the updated_at bump)
// fire ONLY when a value actually differs, so a no-op reseed leaves rows untouched.
const upsertPermissionSQL = `
INSERT INTO identity.permissions (name, slug, description, category, scope, tenant_id)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (slug) DO UPDATE SET
    name        = EXCLUDED.name,
    description = EXCLUDED.description,
    category    = EXCLUDED.category,
    scope       = EXCLUDED.scope,
    updated_at  = now()
WHERE identity.permissions.name        IS DISTINCT FROM EXCLUDED.name
   OR identity.permissions.description IS DISTINCT FROM EXCLUDED.description
   OR identity.permissions.category    IS DISTINCT FROM EXCLUDED.category
   OR identity.permissions.scope       IS DISTINCT FROM EXCLUDED.scope`

// seedPermissions loads the global permission catalog and upserts it. Returns
// the number of rows processed. If the file is absent the domain is skipped
// (returns 0, nil) — the migrations still carry this data until the baseline
// cutover archives them.
func (s *ReferenceSeeder) seedPermissions(ctx context.Context) (int, error) {
	path := filepath.Join(s.dir, permissionsFile)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			log.Printf("⚠️ reference seed: %s absent — skipping permissions catalog", path)
			return 0, nil
		}
		return 0, fmt.Errorf("read %s: %w", path, err)
	}

	var rows []permissionRow
	if err := json.Unmarshal(data, &rows); err != nil {
		return 0, fmt.Errorf("parse %s: %w", path, err)
	}
	if len(rows) == 0 {
		return 0, fmt.Errorf("%s contains no permissions", path)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }() // no-op after Commit

	stmt, err := tx.PrepareContext(ctx, upsertPermissionSQL)
	if err != nil {
		return 0, fmt.Errorf("prepare upsert: %w", err)
	}
	defer stmt.Close()

	for _, r := range rows {
		if r.Slug == "" || r.Name == "" {
			return 0, fmt.Errorf("permission row missing slug or name: %+v", r)
		}
		if _, err := stmt.ExecContext(ctx, r.Name, r.Slug, nullIfEmpty(r.Description), nullIfEmpty(r.Category), r.Scope, r.TenantID); err != nil {
			return 0, fmt.Errorf("upsert permission %q: %w", r.Slug, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}
	return len(rows), nil
}

// nullIfEmpty maps "" to a SQL NULL so an empty description/category is stored
// as NULL (matching the nullable columns) rather than an empty string.
func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return sql.NullString{String: s, Valid: true}
}
