package seed

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

// roleCatalogFile holds the DB-first role-template catalog: each catalog
// (template_type, plan_type) with its roles, each role's permissions, and the
// catalog's role assignments (config.role_template_catalog / _roles /
// _role_permissions / _assignments — all global).
//
// These templates are DB-first and editable (the provisioning source of truth;
// they also RETIRE configs/roles/*.yaml once the DB-first-role-templates
// initiative lands — coordinate there, this seeder does not remove the YAML
// loader). So the seeder is **seed-once at the catalog grain**: if a catalog's
// (template_type, plan_type) already exists it skips that whole subtree, never
// touching roles/permissions/assignments that may have been edited.
//
// Depends on the plans catalog (role_template_catalog.plan_type FK → plans.code)
// — SeedAll seeds plans first.
const roleCatalogFile = "role_catalog.json"

type roleCatalogRow struct {
	TemplateType string                      `json:"template_type"`
	PlanType     string                      `json:"plan_type"`
	Name         string                      `json:"name"`
	Description  *string                     `json:"description"`
	Version      int                         `json:"version"`
	IsActive     bool                        `json:"is_active"`
	Roles        []roleTemplateRoleRow       `json:"roles"`
	Assignments  []roleTemplateAssignmentRow `json:"assignments"`
}

type roleTemplateRoleRow struct {
	Slug              string                          `json:"slug"`
	Name              string                          `json:"name"`
	Description       *string                         `json:"description"`
	Category          string                          `json:"category"`
	UIProfile         string                          `json:"ui_profile"`
	OrganizationLevel *int                            `json:"organization_level"`
	Department        *string                         `json:"department"`
	IsSystemRole      bool                            `json:"is_system_role"`
	Metadata          json.RawMessage                 `json:"metadata"`
	Permissions       []roleTemplateRolePermissionRow `json:"permissions"`
}

type roleTemplateRolePermissionRow struct {
	PermissionSlug string `json:"permission_slug"`
	Denied         bool   `json:"denied"`
}

type roleTemplateAssignmentRow struct {
	AssignmentKey string `json:"assignment_key"`
	RoleSlug      string `json:"role_slug"`
}

// seedRoleCatalog seed-once-inserts any missing role-template catalog subtree.
// Returns the number of catalogs in the file; absent file → (0, nil).
func (s *ReferenceSeeder) seedRoleCatalog(ctx context.Context) (int, error) {
	path := filepath.Join(s.dir, roleCatalogFile)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			log.Printf("⚠️ reference seed: %s absent — skipping role catalog", path)
			return 0, nil
		}
		return 0, fmt.Errorf("read %s: %w", path, err)
	}

	var catalogs []roleCatalogRow
	if err := json.Unmarshal(data, &catalogs); err != nil {
		return 0, fmt.Errorf("parse %s: %w", path, err)
	}
	if len(catalogs) == 0 {
		return 0, fmt.Errorf("%s contains no role catalogs", path)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	insertedCatalogs := 0
	for _, c := range catalogs {
		if c.TemplateType == "" || c.PlanType == "" {
			return 0, fmt.Errorf("role catalog row missing template_type or plan_type: %+v", c)
		}

		// Seed-once: skip the whole subtree if the catalog already exists.
		var exists bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS(SELECT 1 FROM config.role_template_catalog WHERE template_type=$1 AND plan_type=$2)`,
			c.TemplateType, c.PlanType).Scan(&exists); err != nil {
			return 0, fmt.Errorf("catalog existence check (%s/%s): %w", c.TemplateType, c.PlanType, err)
		}
		if exists {
			continue
		}

		var catalogID string
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO config.role_template_catalog (id, template_type, plan_type, name, description, version, is_active)
			 VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6) RETURNING id`,
			c.TemplateType, c.PlanType, c.Name, c.Description, c.Version, c.IsActive).Scan(&catalogID); err != nil {
			return 0, fmt.Errorf("insert catalog (%s/%s): %w", c.TemplateType, c.PlanType, err)
		}

		for _, r := range c.Roles {
			if r.Slug == "" {
				return 0, fmt.Errorf("catalog %s/%s has a role with no slug", c.TemplateType, c.PlanType)
			}
			var roleID string
			if err := tx.QueryRowContext(ctx,
				`INSERT INTO config.role_template_roles
				   (id, catalog_id, slug, name, description, category, ui_profile, organization_level, department, is_system_role, metadata)
				 VALUES (gen_random_uuid(), $1,$2,$3,$4,$5,$6,$7,$8,$9,$10::jsonb) RETURNING id`,
				catalogID, r.Slug, r.Name, r.Description, r.Category, r.UIProfile,
				r.OrganizationLevel, r.Department, r.IsSystemRole, jsonOr(r.Metadata, "{}")).Scan(&roleID); err != nil {
				return 0, fmt.Errorf("insert role %q (%s/%s): %w", r.Slug, c.TemplateType, c.PlanType, err)
			}
			for _, p := range r.Permissions {
				if p.PermissionSlug == "" {
					return 0, fmt.Errorf("role %q has a permission with no slug", r.Slug)
				}
				if _, err := tx.ExecContext(ctx,
					`INSERT INTO config.role_template_role_permissions (role_template_role_id, permission_slug, denied) VALUES ($1,$2,$3)`,
					roleID, p.PermissionSlug, p.Denied); err != nil {
					return 0, fmt.Errorf("insert role permission %q/%q: %w", r.Slug, p.PermissionSlug, err)
				}
			}
		}

		for _, a := range c.Assignments {
			if a.AssignmentKey == "" || a.RoleSlug == "" {
				return 0, fmt.Errorf("catalog %s/%s has an assignment missing key or role_slug", c.TemplateType, c.PlanType)
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO config.role_template_assignments (catalog_id, assignment_key, role_slug) VALUES ($1,$2,$3)`,
				catalogID, a.AssignmentKey, a.RoleSlug); err != nil {
				return 0, fmt.Errorf("insert assignment %q (%s/%s): %w", a.AssignmentKey, c.TemplateType, c.PlanType, err)
			}
		}
		insertedCatalogs++
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}
	log.Printf("🌱 reference seed: role_catalog — %d catalogs inserted, %d already present (seed-once)", insertedCatalogs, len(catalogs)-insertedCatalogs)
	return len(catalogs), nil
}
