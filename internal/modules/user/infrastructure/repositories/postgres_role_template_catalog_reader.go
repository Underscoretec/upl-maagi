package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/user/application/services"
	"maagi/internal/shared/infrastructure/database"
	rolecatalogdb "maagi/internal/shared/infrastructure/sqlc/rolecatalog/gen"
)

// PostgresRoleTemplateCatalogReader implements services.RoleTemplateCatalogReader over the DB-first
// role-template catalog (config.role_template_*). The catalog is GLOBAL reference data (no tenant_id,
// no RLS, SELECT to app_user), so reads run in a system tx. All sqlc access lives here — the
// application layer stays driver-free.
type PostgresRoleTemplateCatalogReader struct {
	pool *pgxpool.Pool
}

// NewPostgresRoleTemplateCatalogReader constructs the reader over the pilot pgx pool.
func NewPostgresRoleTemplateCatalogReader(pool *pgxpool.Pool) *PostgresRoleTemplateCatalogReader {
	return &PostgresRoleTemplateCatalogReader{pool: pool}
}

// compile-time assertion that the impl satisfies the port.
var _ services.RoleTemplateCatalogReader = (*PostgresRoleTemplateCatalogReader)(nil)

func (r *PostgresRoleTemplateCatalogReader) withQuerier(ctx context.Context, fn func(ctx context.Context, q *rolecatalogdb.Queries) error) error {
	if r == nil || r.pool == nil {
		return fmt.Errorf("role template catalog reader: nil pool")
	}
	return database.RunInSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, rolecatalogdb.New(tx))
	})
}

// CatalogCount returns the number of active catalog rows (0 ⇒ not seeded).
func (r *PostgresRoleTemplateCatalogReader) CatalogCount(ctx context.Context) (int64, error) {
	var n int64
	err := r.withQuerier(ctx, func(ctx context.Context, q *rolecatalogdb.Queries) error {
		v, e := q.CountActiveRoleTemplateCatalogs(ctx)
		n = v
		return e
	})
	return n, err
}

// LoadTemplate assembles the *services.RoleTemplate for (templateType, planType) from the catalog,
// mirroring the shape the YAML loader produced. Returns services.ErrCatalogTemplateNotFound when no
// active catalog matches.
func (r *PostgresRoleTemplateCatalogReader) LoadTemplate(ctx context.Context, templateType, planType string) (*services.RoleTemplate, error) {
	var out *services.RoleTemplate
	err := r.withQuerier(ctx, func(ctx context.Context, q *rolecatalogdb.Queries) error {
		cat, e := q.GetRoleTemplateCatalog(ctx, rolecatalogdb.GetRoleTemplateCatalogParams{
			TemplateType: templateType,
			PlanType:     planType,
		})
		if errors.Is(e, pgx.ErrNoRows) {
			return services.ErrCatalogTemplateNotFound
		}
		if e != nil {
			return fmt.Errorf("get role template catalog: %w", e)
		}

		roles, e := q.ListRoleTemplateRoles(ctx, cat.ID)
		if e != nil {
			return fmt.Errorf("list role template roles: %w", e)
		}
		perms, e := q.ListRoleTemplateRolePermissions(ctx, cat.ID)
		if e != nil {
			return fmt.Errorf("list role template role permissions: %w", e)
		}
		assigns, e := q.ListRoleTemplateAssignments(ctx, cat.ID)
		if e != nil {
			return fmt.Errorf("list role template assignments: %w", e)
		}

		// Group allow-permissions by role (pgtype.UUID is comparable). deny-override entries are not
		// represented in RoleDefinition.Permissions (an allow-list); today's templates carry none.
		permsByRole := make(map[pgtype.UUID][]string, len(roles))
		for _, p := range perms {
			if p.Denied {
				continue
			}
			permsByRole[p.RoleTemplateRoleID] = append(permsByRole[p.RoleTemplateRoleID], p.PermissionSlug)
		}

		tmpl := &services.RoleTemplate{}
		tmpl.Template.Name = cat.Name
		tmpl.Template.PlanType = cat.PlanType
		tmpl.Template.TemplateType = cat.TemplateType
		tmpl.Template.Description = cat.Description.String
		tmpl.Template.Version = strconv.Itoa(int(cat.Version))

		tmpl.Roles = make([]services.RoleDefinition, 0, len(roles))
		for _, role := range roles {
			def := services.RoleDefinition{
				Name:              role.Name,
				Slug:              role.Slug,
				Description:       role.Description.String,
				IsSystemRole:      role.IsSystemRole,
				Category:          role.Category,
				UIProfile:         role.UiProfile,
				OrganizationLevel: int(role.OrganizationLevel.Int32),
				Department:        role.Department.String,
				Permissions:       permsByRole[role.ID],
			}
			if len(role.Metadata) > 0 {
				var md map[string]interface{}
				if e := json.Unmarshal(role.Metadata, &md); e != nil {
					return fmt.Errorf("unmarshal metadata for role %q: %w", role.Slug, e)
				}
				def.Metadata = md
			}
			tmpl.Roles = append(tmpl.Roles, def)
		}

		for _, a := range assigns {
			switch a.AssignmentKey {
			case "tenant_creator_role":
				tmpl.DefaultAssignments.TenantCreatorRole = a.RoleSlug
			case "default_internal_role":
				tmpl.DefaultAssignments.DefaultInternalRole = a.RoleSlug
			case "default_manager_role":
				tmpl.DefaultAssignments.DefaultManagerRole = a.RoleSlug
			case "default_finance_role":
				tmpl.DefaultAssignments.DefaultFinanceRole = a.RoleSlug
			case "default_owner_role":
				tmpl.DefaultAssignments.DefaultOwnerRole = a.RoleSlug
			case "default_vendor_role":
				tmpl.DefaultAssignments.DefaultVendorRole = a.RoleSlug
			case "default_tenant_role":
				tmpl.DefaultAssignments.DefaultTenantRole = a.RoleSlug
			case "default_compliance_role":
				tmpl.DefaultAssignments.DefaultComplianceRole = a.RoleSlug
			}
		}

		out = tmpl
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
