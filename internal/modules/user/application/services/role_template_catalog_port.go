package services

import (
	"context"
	"errors"
)

// RoleTemplateCatalogReader is the driver-free port for reading the DB-first role-template
// catalog (config.role_template_*), which replaces the configs/roles/*.yaml disk reads (plans/RBAC
// S4). It returns the same *RoleTemplate shape the YAML loader produced, so the rest of
// ProvisionRoles (createRoleFromDefinition) is unchanged. The infrastructure implementation owns all
// pgx/sqlc access; this package stays driver-free.
type RoleTemplateCatalogReader interface {
	// LoadTemplate returns the active template for (templateType, planType). It returns
	// ErrCatalogTemplateNotFound when no active catalog row matches.
	LoadTemplate(ctx context.Context, templateType, planType string) (*RoleTemplate, error)
	// CatalogCount returns the number of active catalog rows. Zero means the catalog is not yet
	// seeded, so the caller may fall back to the YAML loader during the transition (logged loudly).
	CatalogCount(ctx context.Context) (int64, error)
}

// ErrCatalogTemplateNotFound is returned by RoleTemplateCatalogReader.LoadTemplate when no active
// catalog matches (template_type, plan_type).
var ErrCatalogTemplateNotFound = errors.New("role template catalog: template not found")
