# Tenant Role Provisioning Strategy

**Date**: 2025-09-29
**Status**: Draft
**Author**: System Analysis

## Problem Statement

Currently, when new tenants are created through the `/api/v1/tenants/express` endpoint, the tenant creation process does not automatically provision the necessary roles for that tenant. This causes user provisioning to fail because the `UserProvisioningService` cannot find required admin roles (e.g., `agency_admin`, `system_admin`) within the tenant's scope.

### Current Issues

1. **User Provisioning Failure**: New tenants have zero roles, causing admin user creation to fail with "no suitable admin role found"
2. **Manual Intervention Required**: Roles must be manually copied from existing tenants for user provisioning to work
3. **Inconsistent Tenant State**: Some tenants have roles while others don't, leading to unpredictable behavior
4. **Integration Test Failures**: E2E tests fail because each test creates a new tenant without roles

### Impact

- **Production Risk**: New tenant onboarding fails silently
- **Development Friction**: Integration tests require manual database setup
- **User Experience**: Tenant admins cannot be created automatically
- **System Reliability**: Inconsistent tenant provisioning state

## Current Architecture Analysis

### Role Storage Pattern
Roles are stored in `user_management.roles` table with `tenant_id` foreign key, indicating a **tenant-scoped role model** where each tenant has its own copy of roles.

### Existing Role Distribution
```sql
-- Current tenant role counts
SELECT tenant_id, COUNT(*) as role_count
FROM user_management.roles
GROUP BY tenant_id;

-- Results show:
-- 550e8400-e29b-41d4-a716-446655440001: 10 roles (main tenant)
-- Other tenants: 0-1 roles each
```

### Required Roles for User Provisioning
The `UserProvisioningService` searches for roles in this priority order:
1. `agency_admin` (primary)
2. `system_admin` (fallback) - **⚠️ ARCHITECTURAL ISSUE: See system_admin_cross_tenant_architecture.md**
3. `admin` (fallback)
4. `administrator` (fallback)

**Note**: The current architecture incorrectly places `system_admin` roles within agency tenants. System administrators should belong to a separate system tenant with cross-tenant access capabilities.

## Proposed Solutions

### Option 1: Template-Based Role Provisioning (Recommended)

**Concept**: Create a role template system that automatically provisions standard roles for new tenants based on their template type and plan.

#### Implementation Details

```go
// New service: TenantRoleProvisioningService
type TenantRoleProvisioningService struct {
    roleRepo         RoleRepository
    templateRepo     RoleTemplateRepository
    logger          Logger
}

// Role template system
type RoleTemplate struct {
    ID               domain.ID
    Name             string
    TenantTemplate   string        // "real-estate", "property-management", etc.
    PlanType         string        // "starter", "professional", "enterprise"
    StandardRoles    []RoleSpec    // Roles to create for this template
    CustomizableRoles []RoleSpec   // Roles that can be customized by tenant
}

type RoleSpec struct {
    Name             string
    Slug             string
    Description      string
    Category         string
    UIProfile        string
    Permissions      []string
    OrganizationLevel int
    IsCustomizable   bool
}
```

#### Tenant Creation Workflow
```mermaid
sequenceDiagram
    participant API as Express Tenant API
    participant TS as TenantService
    participant RPS as RoleProvisioningService
    participant UPS as UserProvisioningService
    participant EB as EventBus

    API->>TS: CreateTenantExpress()
    TS->>TS: Create Organization
    TS->>RPS: ProvisionRoles(tenantId, template, plan)
    RPS->>RPS: Get role template for "real-estate" + "starter"
    RPS->>RPS: Create standard roles for tenant
    RPS->>TS: Roles provisioned
    TS->>EB: Publish TenantCreated event
    EB->>UPS: Handle user provisioning
    UPS->>UPS: Find agency_admin role (now exists)
    UPS->>UPS: Create admin user successfully
```

#### Role Template Examples

**Real Estate Starter Template**:
```json
{
  "template": "real-estate",
  "plan": "starter",
  "standard_roles": [
    {
      "name": "Agency Admin",
      "slug": "agency_admin",
      "category": "agency",
      "ui_profile": "agency_dashboard",
      "permissions": ["users:manage", "properties:manage", "reports:view"],
      "customizable": false
    },
    {
      "name": "Real Estate Agent",
      "slug": "agent",
      "category": "agency",
      "ui_profile": "agency_dashboard",
      "permissions": ["properties:create", "properties:update", "clients:manage"],
      "customizable": true
    },
    {
      "name": "Property Owner",
      "slug": "property_owner",
      "category": "external",
      "ui_profile": "owner_portal",
      "permissions": ["properties:view_own", "reports:view_own"],
      "customizable": true
    }
  ]
}
```

#### Advantages
- ✅ **Automatic provisioning** during tenant creation
- ✅ **Template-based flexibility** for different business types
- ✅ **Plan-based role sets** (starter vs enterprise features)
- ✅ **Customization support** for tenant-specific needs
- ✅ **Consistent tenant state** across all new tenants
- ✅ **Easy maintenance** through template updates

#### Implementation Steps
1. Create `RoleTemplate` and `RoleSpec` domain models
2. Create `TenantRoleProvisioningService`
3. Define role templates for existing tenant types
4. Integrate role provisioning into tenant creation workflow
5. Add template management API endpoints
6. Update integration tests

---

### Option 2: Global Roles with Tenant Inheritance

**Concept**: Maintain a set of global "system roles" that are automatically inherited by all tenants, with optional tenant-specific customizations.

#### Implementation Details

```go
// Enhanced role model
type Role struct {
    ID               domain.ID
    TenantID         *domain.ID    // nil for global roles
    ParentRoleID     *domain.ID    // Reference to global role if customized
    Name             string
    Slug             string
    IsGlobal         bool
    IsCustomized     bool
    // ... other fields
}

// Role inheritance service
type RoleInheritanceService struct {
    roleRepo RoleRepository
}

func (s *RoleInheritanceService) GetEffectiveRoles(tenantID domain.ID) ([]Role, error) {
    // Get tenant-specific roles
    tenantRoles, err := s.roleRepo.FindByTenant(tenantID)
    if err != nil {
        return nil, err
    }

    // Get global roles not overridden by tenant
    globalRoles, err := s.roleRepo.FindGlobalRolesNotOverriddenBy(tenantID)
    if err != nil {
        return nil, err
    }

    return append(tenantRoles, globalRoles...), nil
}
```

#### Database Schema Changes
```sql
-- Add columns to existing roles table
ALTER TABLE user_management.roles
ADD COLUMN is_global BOOLEAN DEFAULT false,
ADD COLUMN parent_role_id UUID REFERENCES user_management.roles(id),
ADD COLUMN is_customized BOOLEAN DEFAULT false;

-- Create index for performance
CREATE INDEX idx_roles_global_tenant ON user_management.roles(is_global, tenant_id);
```

#### Advantages
- ✅ **Backwards compatible** with existing role system
- ✅ **Shared maintenance** of common roles
- ✅ **Automatic inheritance** for all tenants
- ✅ **Customization flexibility** per tenant
- ✅ **Storage efficiency** (shared global roles)

#### Disadvantages
- ❌ **Complex query logic** for effective roles
- ❌ **Migration complexity** for existing data
- ❌ **Potential permission conflicts** between global and tenant roles

---

### Option 3: Role Seeding with Copy-on-Write

**Concept**: Automatically copy standard roles from a "master tenant" to new tenants during creation, with copy-on-write semantics for customizations.

#### Implementation Details

```go
type RoleSeedingService struct {
    roleRepo     RoleRepository
    masterTenantID domain.ID  // Fixed master tenant ID
}

func (s *RoleSeedingService) SeedRolesForNewTenant(tenantID domain.ID, template string) error {
    // Get template-appropriate roles from master tenant
    masterRoles, err := s.roleRepo.FindByTenantAndTemplate(s.masterTenantID, template)
    if err != nil {
        return err
    }

    // Copy roles to new tenant
    for _, masterRole := range masterRoles {
        newRole := masterRole.CopyForTenant(tenantID)
        newRole.MasterRoleID = &masterRole.ID  // Track source

        if err := s.roleRepo.Save(newRole); err != nil {
            return err
        }
    }

    return nil
}
```

#### Copy-on-Write Process
1. **Initial State**: Tenant gets exact copies of master roles
2. **First Modification**: Role is marked as "customized" and diverges from master
3. **Master Updates**: Only affect non-customized tenant roles
4. **Tenant Deletion**: Copied roles are automatically cleaned up

#### Advantages
- ✅ **Simple implementation** using existing infrastructure
- ✅ **Full tenant isolation** after copying
- ✅ **Easy customization** without complex inheritance
- ✅ **Master role synchronization** for non-customized roles

#### Disadvantages
- ❌ **Storage duplication** for identical roles
- ❌ **Synchronization complexity** for master role updates
- ❌ **Potential drift** between tenant roles over time

---

### Option 4: Hybrid Global + Tenant-Specific Architecture

**Concept**: Combine global base roles with tenant-specific role customization and extensions.

#### Implementation Details

```go
// Two-tier role system
type BaseRole struct {
    ID           domain.ID
    Name         string
    Slug         string
    Category     string
    UIProfile    string
    BasePermissions []string  // Core permissions that cannot be removed
    IsRequired   bool         // Must exist in all tenants
}

type TenantRole struct {
    ID                domain.ID
    TenantID          domain.ID
    BaseRoleID        *domain.ID  // Optional reference to base role
    Name              string
    Slug              string
    AdditionalPermissions []string  // Tenant-specific additions
    RemovedPermissions    []string  // Permissions disabled by tenant
    IsCustom          bool         // True if not based on base role
}

type EffectiveRole struct {
    BaseRole
    TenantRole
    ComputedPermissions []string  // BasePermissions + AdditionalPermissions - RemovedPermissions
}
```

#### Role Resolution Process
```go
func (s *HybridRoleService) GetEffectiveRoles(tenantID domain.ID) ([]EffectiveRole, error) {
    baseRoles := s.baseRoleRepo.FindRequired()
    tenantRoles := s.tenantRoleRepo.FindByTenant(tenantID)

    var effectiveRoles []EffectiveRole

    // Process base roles first
    for _, baseRole := range baseRoles {
        tenantOverride := findTenantOverride(tenantRoles, baseRole.ID)
        effective := computeEffectiveRole(baseRole, tenantOverride)
        effectiveRoles = append(effectiveRoles, effective)
    }

    // Add custom tenant-only roles
    customRoles := filterCustomRoles(tenantRoles)
    for _, customRole := range customRoles {
        effective := EffectiveRole{TenantRole: customRole}
        effectiveRoles = append(effectiveRoles, effective)
    }

    return effectiveRoles, nil
}
```

#### Advantages
- ✅ **Best of both worlds** (global consistency + tenant flexibility)
- ✅ **Guaranteed base roles** for all tenants
- ✅ **Flexible customization** options
- ✅ **Clear permission model** with base + additions - removals

#### Disadvantages
- ❌ **Complex implementation** with two role systems
- ❌ **Performance overhead** for role resolution
- ❌ **Potential confusion** about effective permissions

---

## Recommendation: Template-Based Role Provisioning (Option 1)

### Why This Approach?

1. **Addresses Root Cause**: Directly solves the "no roles on tenant creation" problem
2. **Business Alignment**: Matches existing tenant template system (`real-estate`, etc.)
3. **Plan Integration**: Naturally extends to support plan-based feature differences
4. **Future-Proof**: Supports customization without architectural changes
5. **Clean Implementation**: Uses existing patterns and doesn't require complex inheritance

### Implementation Priority

#### Phase 1: Core Role Provisioning (Immediate)
- [ ] Create `TenantRoleProvisioningService`
- [ ] Define role templates for "real-estate" template
- [ ] Integrate into tenant creation workflow
- [ ] Fix integration tests

#### Phase 2: Template Management (Short-term)
- [ ] Role template CRUD APIs
- [ ] Template versioning system
- [ ] Migration tool for existing tenants

#### Phase 3: Advanced Features (Long-term)
- [ ] Tenant role customization UI
- [ ] Permission inheritance models
- [ ] Role analytics and usage tracking

### Migration Strategy

#### For Existing Tenants
```go
// Migration service to backfill roles for existing tenants
type TenantRoleMigrationService struct {
    tenantRepo  TenantRepository
    roleService TenantRoleProvisioningService
}

func (s *TenantRoleMigrationService) BackfillRolesForExistingTenants() error {
    tenants, err := s.tenantRepo.FindTenantsWithoutRoles()
    if err != nil {
        return err
    }

    for _, tenant := range tenants {
        template := tenant.GetTemplate() // "real-estate", etc.
        plan := tenant.GetPlanType()     // "starter", etc.

        err := s.roleService.ProvisionRoles(tenant.ID, template, plan)
        if err != nil {
            log.Errorf("Failed to backfill roles for tenant %s: %v", tenant.ID, err)
            continue
        }
    }

    return nil
}
```

### Testing Strategy

```go
// Enhanced integration test
func TestTenantCreationWithRoleProvisioning(t *testing.T) {
    // Create tenant
    tenant := createTestTenant("real-estate", "starter")

    // Verify roles were created
    roles, err := roleRepo.FindByTenant(tenant.ID)
    require.NoError(t, err)
    assert.Len(t, roles, 7) // Expected roles for real-estate starter

    // Verify specific required roles exist
    assert.True(t, hasRole(roles, "agency_admin"))
    assert.True(t, hasRole(roles, "agent"))
    assert.True(t, hasRole(roles, "property_owner"))

    // Verify user provisioning works
    adminUser := provisionAdminUser(tenant.ID, "admin@test.com")
    assert.NotNil(t, adminUser)
    assert.Equal(t, "agency_admin", adminUser.PrimaryRole.Slug)
}
```

### Configuration Example

```yaml
# configs/role_templates.yml
role_templates:
  real_estate:
    starter:
      roles:
        - name: "Agency Admin"
          slug: "agency_admin"
          category: "agency"
          ui_profile: "agency_dashboard"
          organization_level: 1
          permissions:
            - "users:manage"
            - "properties:manage"
            - "reports:view"
          customizable: false

        - name: "Real Estate Agent"
          slug: "agent"
          category: "agency"
          ui_profile: "agency_dashboard"
          organization_level: 3
          permissions:
            - "properties:create"
            - "properties:update"
            - "clients:manage"
          customizable: true

    professional:
      extends: "starter"
      additional_roles:
        - name: "Finance Manager"
          slug: "finance_manager"
          category: "agency"
          ui_profile: "financial_dashboard"
          permissions:
            - "financial:manage"
            - "reports:advanced"
```

This approach provides a clean, scalable solution that addresses the immediate issue while setting up the foundation for advanced role management features in the future.

## Integration with System Admin Cross-Tenant Architecture

This template-based role provisioning strategy **complements** the proposed system admin architecture changes (see `system_admin_cross_tenant_architecture.md`):

### Updated Agency Tenant Role Provisioning
- **Agency tenants get agency-specific roles only**: `agency_admin`, `agent`, `property_owner`, `renter`, etc.
- **No system_admin roles in agency tenants**: System administrators belong to a separate system tenant
- **Template focus**: Role templates focus purely on agency business operations
- **Simplified role hierarchy**: Clear separation between system vs agency roles

### Updated User Provisioning Logic
```go
func (s *UserProvisioningService) ProvisionUserFromTenantCreation(event TenantCreatedEvent) error {
    // For agency tenants, only look for agency_admin role (no system_admin fallback)
    agencyAdminRole, err := s.roleRepo.FindBySlug(ctx, event.AggregateID, "agency_admin")
    if err != nil {
        return fmt.Errorf("agency_admin role not found for tenant %s: %w", event.AggregateID, err)
    }

    // Create agency admin user (not system admin)
    user := &User{
        TenantID:    event.AggregateID,
        Email:       adminEmail,
        Status:      UserStatusPending,
        PrimaryRole: agencyAdminRole,
        Roles:       []Role{*agencyAdminRole},
    }

    return s.userRepo.Save(user)
}
```

### Role Template Updates
Role templates will exclude system-level roles and focus on agency operations:

```yaml
# configs/role_templates.yml
role_templates:
  real_estate:
    starter:
      roles:
        - name: "Agency Admin"           # Primary admin for the agency
          slug: "agency_admin"
          category: "agency"
          ui_profile: "agency_dashboard"

        - name: "Real Estate Agent"
          slug: "agent"
          category: "agency"
          ui_profile: "agency_dashboard"

        - name: "Property Owner"
          slug: "property_owner"
          category: "external"
          ui_profile: "owner_portal"

        # NOTE: No system_admin role - that belongs to system tenant
```

This architectural approach ensures clean separation of concerns and resolves both the immediate role provisioning issue and the broader system admin multi-tenancy concerns.