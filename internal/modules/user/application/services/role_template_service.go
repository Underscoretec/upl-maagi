package services

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	userdomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"

	"gopkg.in/yaml.v3"
)

// RoleTemplateService handles role provisioning from templates
type RoleTemplateService struct {
	roleRepo        userdomain.RoleRepository
	permissionRepo  userdomain.PermissionRepository
	logger          domain.Logger
	templateBaseDir string
	catalog         RoleTemplateCatalogReader // DB-first catalog (S4); nil = YAML-only (legacy)
}

// NewRoleTemplateService creates a new role template service
func NewRoleTemplateService(
	roleRepo userdomain.RoleRepository,
	permissionRepo userdomain.PermissionRepository,
	logger domain.Logger,
) *RoleTemplateService {
	return &RoleTemplateService{
		roleRepo:        roleRepo,
		permissionRepo:  permissionRepo,
		logger:          logger,
		templateBaseDir: "configs/roles",
	}
}

// SetTemplateBaseDir overrides the default template base directory
func (s *RoleTemplateService) SetTemplateBaseDir(dir string) {
	s.templateBaseDir = dir
}

// SetCatalogReader wires the DB-first role-template catalog (S4). Optional / nil-safe: when set and the
// catalog is seeded, LoadTemplate reads it; otherwise it falls back to the YAML files (logged loudly).
func (s *RoleTemplateService) SetCatalogReader(r RoleTemplateCatalogReader) {
	s.catalog = r
}

// RoleTemplate represents the structure of a role template YAML file
type RoleTemplate struct {
	Template struct {
		Name         string `yaml:"name"`
		PlanType     string `yaml:"plan_type"`
		TemplateType string `yaml:"template_type"`
		Description  string `yaml:"description"`
		Version      string `yaml:"version"`
	} `yaml:"template"`
	Roles              []RoleDefinition `yaml:"roles"`
	DefaultAssignments struct {
		TenantCreatorRole     string `yaml:"tenant_creator_role"`
		DefaultInternalRole   string `yaml:"default_internal_role"`
		DefaultManagerRole    string `yaml:"default_manager_role,omitempty"`
		DefaultFinanceRole    string `yaml:"default_finance_role,omitempty"`
		DefaultOwnerRole      string `yaml:"default_owner_role,omitempty"`
		DefaultVendorRole     string `yaml:"default_vendor_role,omitempty"`
		DefaultTenantRole     string `yaml:"default_tenant_role,omitempty"`
		DefaultComplianceRole string `yaml:"default_compliance_role,omitempty"`
	} `yaml:"default_assignments"`
}

// RoleDefinition represents a role defined in the template
type RoleDefinition struct {
	Name              string                 `yaml:"name"`
	Slug              string                 `yaml:"slug"`
	Description       string                 `yaml:"description"`
	IsSystemRole      bool                   `yaml:"is_system_role"`
	Category          string                 `yaml:"category"`
	UIProfile         string                 `yaml:"ui_profile"`
	OrganizationLevel int                    `yaml:"organization_level"`
	Department        string                 `yaml:"department"`
	Permissions       []string               `yaml:"permissions"`
	Metadata          map[string]interface{} `yaml:"metadata"`
}

// ProvisionRoles provisions roles for a new tenant based on template
func (s *RoleTemplateService) ProvisionRoles(
	ctx context.Context,
	tenantID domain.ID,
	templateType string, // "real-estate", "property-management"
	planType string, // "starter", "professional", "enterprise"
) error {
	// Scope every repository call to the new agency. Without the tenant in ctx,
	// the permission attaches ran in a separate system transaction that could not
	// see the roles just inserted in the ambient one (foreign key violation), and
	// every agency got roles without permissions.
	ctx = database.ContextWithTenant(ctx, tenantID.String())

	s.logger.Info("Starting role provisioning",
		domain.Field{Key: "tenant_id", Value: tenantID.String()},
		domain.Field{Key: "template_type", Value: templateType},
		domain.Field{Key: "plan_type", Value: planType})

	// Load template
	template, err := s.LoadTemplate(templateType, planType)
	if err != nil {
		s.logger.Error("Failed to load role template",
			domain.Field{Key: "template_type", Value: templateType},
			domain.Field{Key: "plan_type", Value: planType},
			domain.Field{Key: "error", Value: err.Error()})
		return fmt.Errorf("failed to load template: %w", err)
	}

	// Create roles from template. Any failure fails the provisioning: the caller's
	// transaction rolls back and the tenant.created event is retried, instead of
	// leaving the agency with some roles missing or without their permissions.
	createdRoles := make([]*userdomain.Role, 0, len(template.Roles))
	for _, roleDef := range template.Roles {
		role, err := s.createRoleFromDefinition(ctx, tenantID, roleDef)
		if err != nil {
			s.logger.Error("Failed to create role from template",
				domain.Field{Key: "role_slug", Value: roleDef.Slug},
				domain.Field{Key: "tenant_id", Value: tenantID.String()},
				domain.Field{Key: "error", Value: err.Error()})
			return fmt.Errorf("provision role %s: %w", roleDef.Slug, err)
		}
		createdRoles = append(createdRoles, role)
	}

	if len(createdRoles) == 0 {
		return fmt.Errorf("no roles were successfully created from template")
	}

	s.logger.Info("Successfully provisioned roles",
		domain.Field{Key: "tenant_id", Value: tenantID.String()},
		domain.Field{Key: "roles_created", Value: len(createdRoles)},
		domain.Field{Key: "template", Value: template.Template.Name})

	return nil
}

// normalizePlanType maps API plan type shorthands to template file names
func normalizePlanType(planType string) string {
	switch planType {
	case "pro":
		return "professional"
	default:
		return planType
	}
}

// LoadTemplate loads a role template. DB-first (S4): when the catalog is wired and seeded it is the
// source of truth; otherwise (and on any catalog miss during the transition) it falls back to the YAML
// files, logged loudly. The returned shape is identical for both sources, so callers are unchanged.
func (s *RoleTemplateService) LoadTemplate(templateType, planType string) (*RoleTemplate, error) {
	// Normalize plan type (e.g., "pro" -> "professional") once, for both sources.
	normalizedPlanType := normalizePlanType(planType)

	if s.catalog != nil {
		// Global-reference read on its own system tx; a background ctx is fine (provisioning already
		// runs in the background and the catalog carries no tenant scope).
		ctx := context.Background()
		if n, err := s.catalog.CatalogCount(ctx); err != nil {
			s.logger.Error("Role template catalog count failed; falling back to YAML",
				domain.Field{Key: "error", Value: err.Error()})
		} else if n > 0 {
			tmpl, err := s.catalog.LoadTemplate(ctx, templateType, normalizedPlanType)
			switch {
			case err == nil:
				if verr := s.validateTemplate(tmpl); verr != nil {
					return nil, fmt.Errorf("catalog template validation failed: %w", verr)
				}
				return tmpl, nil
			case errors.Is(err, ErrCatalogTemplateNotFound):
				s.logger.Error("Role template not found in catalog; falling back to YAML",
					domain.Field{Key: "template_type", Value: templateType},
					domain.Field{Key: "plan_type", Value: normalizedPlanType})
			default:
				return nil, fmt.Errorf("load template from catalog: %w", err)
			}
		} else {
			s.logger.Error("Role template catalog is empty; falling back to YAML (transition)",
				domain.Field{Key: "template_type", Value: templateType},
				domain.Field{Key: "plan_type", Value: normalizedPlanType})
		}
	}

	return s.loadTemplateFromYAML(templateType, normalizedPlanType)
}

// loadTemplateFromYAML reads a role template from the configs/roles/*.yaml files (the legacy source,
// retained as the transition fallback until the catalog is authoritative on all envs — S4.8).
func (s *RoleTemplateService) loadTemplateFromYAML(templateType, normalizedPlanType string) (*RoleTemplate, error) {
	filename := fmt.Sprintf("%s-%s.yaml", templateType, normalizedPlanType)
	filepath := filepath.Join(s.templateBaseDir, filename)

	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to read template file %s: %w", filepath, err)
	}

	var template RoleTemplate
	if err := yaml.Unmarshal(data, &template); err != nil {
		return nil, fmt.Errorf("failed to parse template YAML: %w", err)
	}

	// Validate template
	if err := s.validateTemplate(&template); err != nil {
		return nil, fmt.Errorf("template validation failed: %w", err)
	}

	return &template, nil
}

// validateTemplate validates the template structure
func (s *RoleTemplateService) validateTemplate(template *RoleTemplate) error {
	if template.Template.Name == "" {
		return fmt.Errorf("template name is required")
	}
	if template.Template.PlanType == "" {
		return fmt.Errorf("plan type is required")
	}
	if template.Template.TemplateType == "" {
		return fmt.Errorf("template type is required")
	}
	if len(template.Roles) == 0 {
		return fmt.Errorf("template must define at least one role")
	}

	// Validate each role definition
	for i, role := range template.Roles {
		if role.Name == "" {
			return fmt.Errorf("role %d: name is required", i)
		}
		if role.Slug == "" {
			return fmt.Errorf("role %d (%s): slug is required", i, role.Name)
		}
		if role.Category == "" {
			return fmt.Errorf("role %d (%s): category is required", i, role.Name)
		}
		if role.UIProfile == "" {
			return fmt.Errorf("role %d (%s): ui_profile is required", i, role.Name)
		}
	}

	return nil
}

// createRoleFromDefinition creates or updates a Role from a template definition.
// Idempotent — when called against a tenant that already has the role:
//   - the role row itself is left untouched
//   - any YAML permission slugs not already attached are INSERTed via direct
//     role_permissions writes (avoids GORM many2many UPSERT triggering an RLS
//     WITH CHECK violation on the global permissions catalog — see Bug #461).
//
// Permission catalog entries are looked up via the bypass-RLS function so
// global rows (tenant_id IS NULL) are visible from inside any tenant context.
// If a YAML slug is missing from the global catalog the row is logged at
// Error severity and skipped — silent skips were what hid Bug #461 originally.
func (s *RoleTemplateService) createRoleFromDefinition(
	ctx context.Context,
	tenantID domain.ID,
	roleDef RoleDefinition,
) (*userdomain.Role, error) {
	// Get-or-create the role (without attaching permissions in-memory).
	role, err := s.roleRepo.FindBySlug(ctx, tenantID, roleDef.Slug)
	if err != nil || role == nil {
		role, err = userdomain.NewRole(roleDef.Name, roleDef.Description, tenantID)
		if err != nil {
			return nil, fmt.Errorf("failed to create role: %w", err)
		}
		role.Slug = roleDef.Slug
		role.IsSystem = roleDef.IsSystemRole
		role.Category = roleDef.Category
		role.UIProfile = roleDef.UIProfile
		role.OrganizationLevel = roleDef.OrganizationLevel
		role.Department = roleDef.Department
		if roleDef.Metadata != nil {
			role.Metadata = domain.JSONMap(roleDef.Metadata)
		}
		// Permissions left intentionally empty — attached via direct
		// role_permissions inserts below.

		if createErr := s.roleRepo.Create(ctx, role); createErr != nil {
			// Race recovery: another process created the role concurrently.
			if strings.Contains(createErr.Error(), "duplicate key") ||
				strings.Contains(createErr.Error(), "unique constraint") {
				s.logger.Warn("Role already exists (race detected), refetching",
					domain.Field{Key: "role_slug", Value: roleDef.Slug},
					domain.Field{Key: "tenant_id", Value: tenantID.String()})
				role, err = s.roleRepo.FindBySlug(ctx, tenantID, roleDef.Slug)
				if err != nil || role == nil {
					return nil, fmt.Errorf("race recovery failed: %w", createErr)
				}
			} else {
				return nil, fmt.Errorf("failed to save role: %w", createErr)
			}
		}
	}

	// Diff YAML permission slugs against role_permissions; INSERT missing.
	existingIDs, err := s.roleRepo.ListAttachedPermissionIDs(ctx, role.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to list role permissions: %w", err)
	}
	existingSet := make(map[string]struct{}, len(existingIDs))
	for _, id := range existingIDs {
		existingSet[id.String()] = struct{}{}
	}

	var attached, missing int
	for _, permSlug := range roleDef.Permissions {
		permission, lookupErr := s.permissionRepo.FindBySlugBypassRLS(ctx, permSlug)
		if lookupErr != nil {
			missing++
			s.logger.Error("Permission missing from global catalog — cannot attach to role",
				domain.Field{Key: "permission_slug", Value: permSlug},
				domain.Field{Key: "role_slug", Value: roleDef.Slug},
				domain.Field{Key: "tenant_id", Value: tenantID.String()},
				domain.Field{Key: "error", Value: lookupErr.Error()})
			continue
		}
		if _, present := existingSet[permission.ID.String()]; present {
			continue
		}
		if attachErr := s.roleRepo.AttachPermissionByID(ctx, role.ID, permission.ID); attachErr != nil {
			// Fatal: a role without its permissions locks its users out of features
			// silently. The caller (tenant.created handler) is retried, and the sync
			// above only inserts what is missing.
			return nil, fmt.Errorf("attach permission %s to role %s: %w", permSlug, roleDef.Slug, attachErr)
		}
		attached++
	}

	if attached > 0 || missing > 0 {
		s.logger.Info("Role permission sync complete",
			domain.Field{Key: "role_slug", Value: roleDef.Slug},
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "attached_count", Value: attached},
			domain.Field{Key: "missing_from_catalog", Value: missing})
	}

	return role, nil
}

// categorizePermission categorizes a permission based on resource
func (s *RoleTemplateService) categorizePermission(resource string) string {
	categoryMap := map[string]string{
		"users":       "user_management",
		"roles":       "user_management",
		"permissions": "user_management",
		"properties":  "property_management",
		"listings":    "property_management",
		"financial":   "financial_management",
		"invoices":    "financial_management",
		"payments":    "financial_management",
		"commissions": "financial_management",
		"revenues":    "financial_management",
		"maintenance": "maintenance",
		"reports":     "reporting",
		"analytics":   "reporting",
		"settings":    "system_admin",
		"audit":       "system_admin",
		"compliance":  "system_admin",
	}

	if category, exists := categoryMap[resource]; exists {
		return category
	}

	return "general"
}

// GetTenantCreatorRole returns the default role slug for tenant creator
func (s *RoleTemplateService) GetTenantCreatorRole(templateType, planType string) (string, error) {
	template, err := s.LoadTemplate(templateType, planType)
	if err != nil {
		return "", err
	}
	return template.DefaultAssignments.TenantCreatorRole, nil
}

// CountRolesForTenant returns the number of roles for a tenant
func (s *RoleTemplateService) CountRolesForTenant(ctx context.Context, tenantID domain.ID) (int, error) {
	roles, err := s.roleRepo.FindByTenantID(ctx, tenantID)
	if err != nil {
		return 0, err
	}
	return len(roles), nil
}
