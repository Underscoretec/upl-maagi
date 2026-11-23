# System Admin Cross-Tenant Architecture

**Date**: 2025-09-29
**Status**: Draft
**Author**: System Analysis
**Related**: `tenant_role_provisioning_strategy.md`

## Problem Statement

The current tenant architecture has a fundamental design flaw: **System Admin users are incorrectly scoped to individual agency tenants**. System administrators should have cross-tenant access capabilities and should not belong to any specific agency tenant, as this creates several architectural and security issues.

### Current Issues

1. **Incorrect Tenant Scoping**: System admins are created within agency tenants, making them appear as "agency employees"
2. **Limited Cross-Tenant Access**: System admins cannot manage multiple tenants effectively
3. **Role Confusion**: System admin roles are mixed with agency-specific roles in the same tenant scope
4. **Security Concerns**: Agency tenants can potentially modify system admin accounts
5. **Scalability Problems**: Each agency tenant gets its own system admin, leading to management overhead

### Current Architecture Problems

```sql
-- Current problematic state
SELECT name, slug, tenant_id, category FROM user_management.roles
WHERE slug = 'system_admin';

-- Results show system_admin roles in multiple agency tenants
-- This is architecturally wrong
```

## Proposed Architecture: System Tenant + Cross-Tenant Access

### Concept: Multi-Tier Tenant Architecture

Introduce a **hierarchical tenant system** with distinct tenant types:

1. **System Tenant** (`tenant_type: 'system'`)
   - Houses all system administrators
   - Has cross-tenant access capabilities
   - Manages platform-wide operations
   - Single instance per MAAGI deployment

2. **Agency Tenants** (`tenant_type: 'agency'`)
   - Houses agency-specific users and data
   - Isolated from other agencies
   - Cannot access system-level operations

3. **Cross-Tenant Service Accounts** (future)
   - For inter-tenant integrations
   - Limited scope access patterns

### Database Schema Changes

#### Enhanced Tenant Model
```sql
-- Add tenant type and hierarchy
ALTER TABLE tenant.organizations
ADD COLUMN tenant_type VARCHAR(20) DEFAULT 'agency' CHECK (tenant_type IN ('system', 'agency', 'service')),
ADD COLUMN parent_tenant_id UUID REFERENCES tenant.organizations(id),
ADD COLUMN is_system_tenant BOOLEAN DEFAULT false,
ADD COLUMN cross_tenant_access_enabled BOOLEAN DEFAULT false;

-- Create system tenant
INSERT INTO tenant.organizations (
    id, name, slug, tenant_type, is_system_tenant, cross_tenant_access_enabled, status
) VALUES (
    '00000000-0000-0000-0000-000000000001',
    'MAAGI System Administration',
    'maagi-system',
    'system',
    true,
    true,
    'active'
);
```

#### Cross-Tenant Access Control
```sql
-- New table for cross-tenant permissions
CREATE TABLE user_management.cross_tenant_access (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    user_id UUID NOT NULL REFERENCES user_management.users(id),
    source_tenant_id UUID NOT NULL REFERENCES tenant.organizations(id),
    target_tenant_id UUID NOT NULL REFERENCES tenant.organizations(id),
    access_type VARCHAR(50) NOT NULL, -- 'full_admin', 'read_only', 'specific_permissions'
    permissions JSONB, -- Specific permissions for granular access
    granted_by UUID NOT NULL REFERENCES user_management.users(id),
    granted_at TIMESTAMP DEFAULT NOW(),
    expires_at TIMESTAMP,
    is_active BOOLEAN DEFAULT true,

    UNIQUE(user_id, source_tenant_id, target_tenant_id)
);

-- Index for performance
CREATE INDEX idx_cross_tenant_access_user_source ON user_management.cross_tenant_access(user_id, source_tenant_id);
CREATE INDEX idx_cross_tenant_access_target ON user_management.cross_tenant_access(target_tenant_id);
```

#### System Roles Architecture
```sql
-- System roles belong only to system tenant
INSERT INTO user_management.roles (
    id, tenant_id, name, slug, category, ui_profile, organization_level, permissions
) VALUES
(
    gen_random_uuid(),
    '00000000-0000-0000-0000-000000000001', -- System tenant
    'Platform Administrator',
    'platform_admin',
    'system',
    'admin_dashboard',
    1,
    '["system:full_access", "tenants:manage", "users:cross_tenant_manage", "system:configure"]'::jsonb
),
(
    gen_random_uuid(),
    '00000000-0000-0000-0000-000000000001',
    'Support Administrator',
    'support_admin',
    'system',
    'admin_dashboard',
    2,
    '["tenants:read", "users:cross_tenant_read", "support:manage"]'::jsonb
);
```

### Implementation Architecture

#### Enhanced User Context Service
```go
type UserContext struct {
    User              *User
    PrimaryTenant     *Tenant
    CurrentTenant     *Tenant           // Tenant user is currently operating in
    CrossTenantAccess []CrossTenantAccess
    EffectivePermissions []string
    IsSystemUser      bool
}

type CrossTenantAccess struct {
    TargetTenantID   domain.ID
    AccessType       string
    Permissions      []string
    ExpiresAt        *time.Time
}

type CrossTenantService interface {
    GetUserCrossTenantAccess(ctx context.Context, userID domain.ID) ([]CrossTenantAccess, error)
    GrantCrossTenantAccess(ctx context.Context, req GrantAccessRequest) error
    RevokeCrossTenantAccess(ctx context.Context, userID, targetTenantID domain.ID) error
    SwitchTenantContext(ctx context.Context, userID, targetTenantID domain.ID) (*UserContext, error)
}
```

#### Authentication Flow Changes
```go
type AuthenticationService struct {
    userRepo          UserRepository
    crossTenantService CrossTenantService
    tenantRepo        TenantRepository
}

func (s *AuthenticationService) Authenticate(email, password string) (*AuthResponse, error) {
    user, err := s.userRepo.FindByEmail(email)
    if err != nil {
        return nil, err
    }

    // Validate password...

    // Build user context
    userContext := &UserContext{
        User:           user,
        PrimaryTenant:  user.Tenant,
        CurrentTenant:  user.Tenant,
        IsSystemUser:   user.Tenant.IsSystemTenant,
    }

    // If system user, get cross-tenant access
    if userContext.IsSystemUser {
        crossAccess, err := s.crossTenantService.GetUserCrossTenantAccess(ctx, user.ID)
        if err != nil {
            return nil, err
        }
        userContext.CrossTenantAccess = crossAccess
    }

    return &AuthResponse{
        User:           user,
        UserContext:    userContext,
        AccessToken:    generateToken(userContext),
        AvailableTenants: getAvailableTenants(userContext),
    }, nil
}
```

#### JWT Token Structure
```go
type JWTClaims struct {
    UserID              string   `json:"user_id"`
    PrimaryTenantID     string   `json:"primary_tenant_id"`
    CurrentTenantID     string   `json:"current_tenant_id"`
    IsSystemUser        bool     `json:"is_system_user"`
    CrossTenantAccess   []string `json:"cross_tenant_access,omitempty"` // Encoded tenant IDs
    Permissions         []string `json:"permissions"`

    jwt.StandardClaims
}
```

### API Changes

#### Tenant Context Switching
```go
// New endpoint for system users to switch tenant context
POST /api/v1/auth/switch-tenant
{
    "target_tenant_id": "550e8400-e29b-41d4-a716-446655440001"
}

// Response includes new token with updated context
{
    "success": true,
    "data": {
        "access_token": "new_jwt_with_target_tenant_context",
        "current_tenant": {
            "id": "550e8400-e29b-41d4-a716-446655440001",
            "name": "Demo Real Estate Agency"
        },
        "available_permissions": ["users:manage", "properties:read"]
    }
}
```

#### Cross-Tenant User Management
```go
// System admins can manage users across tenants
GET /api/v1/system/tenants/{tenant_id}/users
POST /api/v1/system/tenants/{tenant_id}/users
PUT /api/v1/system/tenants/{tenant_id}/users/{user_id}

// Cross-tenant access management
POST /api/v1/system/users/{user_id}/cross-tenant-access
{
    "target_tenant_id": "550e8400-e29b-41d4-a716-446655440001",
    "access_type": "read_only",
    "permissions": ["users:read", "properties:read"],
    "expires_at": "2025-12-31T23:59:59Z"
}
```

### Updated Tenant Creation Flow

#### Express Tenant Creation with System Admin
```go
func (s *ExpressTenantService) CreateTenant(ctx context.Context, req CreateTenantRequest) (*Tenant, error) {
    // 1. Create agency tenant (no system roles)
    tenant, err := s.createAgencyTenant(req)
    if err != nil {
        return nil, err
    }

    // 2. Provision agency-specific roles only
    err = s.roleProvisioningService.ProvisionAgencyRoles(tenant.ID, req.Template, req.PlanType)
    if err != nil {
        return nil, err
    }

    // 3. Create agency admin user (not system admin)
    agencyAdmin, err := s.createAgencyAdminUser(tenant.ID, req.AdminEmail)
    if err != nil {
        return nil, err
    }

    // 4. Optionally grant system admin cross-tenant access to this tenant
    if req.GrantSystemAccess {
        err = s.grantSystemAdminAccess(tenant.ID)
        if err != nil {
            s.logger.Warn("Failed to grant system admin access", err)
            // Don't fail tenant creation for this
        }
    }

    return tenant, nil
}

func (s *ExpressTenantService) createAgencyAdminUser(tenantID domain.ID, email string) (*User, error) {
    // Find agency_admin role (NOT system_admin)
    role, err := s.roleRepo.FindBySlugAndTenant(tenantID, "agency_admin")
    if err != nil {
        return nil, fmt.Errorf("agency_admin role not found for tenant %s: %w", tenantID, err)
    }

    // Create user with agency admin role
    user := &User{
        TenantID:     tenantID,
        Email:        email,
        Status:       UserStatusPending,
        PrimaryRole:  role,
        Roles:        []Role{*role},
    }

    return s.userRepo.Save(user)
}
```

### Migration Strategy

#### Phase 1: Create System Tenant and Migrate System Users
```go
type SystemTenantMigration struct {
    tenantRepo TenantRepository
    userRepo   UserRepository
    roleRepo   RoleRepository
}

func (m *SystemTenantMigration) Execute() error {
    // 1. Create system tenant
    systemTenant := &Tenant{
        ID:                        domain.MustParseID("00000000-0000-0000-0000-000000000001"),
        Name:                      "MAAGI System Administration",
        Slug:                      "maagi-system",
        TenantType:               "system",
        IsSystemTenant:           true,
        CrossTenantAccessEnabled: true,
        Status:                   "active",
    }

    err := m.tenantRepo.Save(systemTenant)
    if err != nil {
        return err
    }

    // 2. Create system roles in system tenant
    err = m.createSystemRoles(systemTenant.ID)
    if err != nil {
        return err
    }

    // 3. Migrate existing system admin users
    return m.migrateSystemAdminUsers(systemTenant.ID)
}

func (m *SystemTenantMigration) migrateSystemAdminUsers(systemTenantID domain.ID) error {
    // Find all users with system_admin role across all tenants
    systemAdminUsers, err := m.userRepo.FindUsersWithRole("system_admin")
    if err != nil {
        return err
    }

    systemAdminRole, err := m.roleRepo.FindBySlugAndTenant(systemTenantID, "platform_admin")
    if err != nil {
        return err
    }

    for _, user := range systemAdminUsers {
        originalTenantID := user.TenantID

        // Move user to system tenant
        user.TenantID = systemTenantID
        user.PrimaryRole = systemAdminRole
        user.Roles = []Role{*systemAdminRole}

        err := m.userRepo.Save(user)
        if err != nil {
            return err
        }

        // Grant cross-tenant access to their original tenant
        err = m.grantCrossTenantAccess(user.ID, systemTenantID, originalTenantID, "full_admin")
        if err != nil {
            return err
        }
    }

    return nil
}
```

#### Phase 2: Update Frontend for Tenant Switching
```typescript
// Frontend service for tenant context switching
export class TenantContextService {
  private currentTenant: Tenant | null = null;
  private availableTenants: Tenant[] = [];
  private isSystemUser = false;

  async switchTenant(targetTenantId: string): Promise<void> {
    if (!this.isSystemUser) {
      throw new Error('Only system users can switch tenant context');
    }

    const response = await api.post('/api/v1/auth/switch-tenant', {
      target_tenant_id: targetTenantId
    });

    // Update auth token and user context
    this.updateAuthToken(response.data.access_token);
    this.currentTenant = response.data.current_tenant;

    // Refresh UI permissions and navigation
    await this.refreshUserPermissions();
  }

  getAvailableTenants(): Tenant[] {
    return this.isSystemUser ? this.availableTenants : [this.currentTenant];
  }
}
```

#### Phase 3: UI Updates for System Admins
```vue
<!-- Tenant Switcher Component for System Admins -->
<template>
  <div v-if="isSystemUser" class="tenant-switcher">
    <label>Operating Tenant:</label>
    <select v-model="currentTenantId" @change="switchTenant">
      <option value="">Select Tenant</option>
      <option
        v-for="tenant in availableTenants"
        :key="tenant.id"
        :value="tenant.id"
      >
        {{ tenant.name }}
      </option>
    </select>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue';
import { useUserContext } from '@/composables/useUserContext';
import { useTenantContext } from '@/composables/useTenantContext';

const { user, isSystemUser } = useUserContext();
const { currentTenant, availableTenants, switchTenant } = useTenantContext();

const currentTenantId = computed({
  get: () => currentTenant.value?.id || '',
  set: (tenantId) => switchTenant(tenantId)
});
</script>
```

### Security Considerations

#### Access Control Matrix
```
Role Type        | Tenant Scope | Cross-Tenant Access | Permissions
===============================================================================
Platform Admin   | System       | All Tenants (Full)  | System config, all tenant management
Support Admin    | System       | All Tenants (Read)  | Support, limited tenant access
Agency Admin     | Agency       | None                | Full agency management
Agency Manager   | Agency       | None                | Limited agency operations
Agent            | Agency       | None                | Property and client management
Property Owner   | Agency       | None                | Own property access only
Renter           | Agency       | None                | Own rental access only
```

#### Audit Logging for Cross-Tenant Operations
```go
type CrossTenantAuditLog struct {
    ID                domain.ID
    UserID            domain.ID
    SourceTenantID    domain.ID
    TargetTenantID    domain.ID
    Action            string
    Resource          string
    ResourceID        string
    Timestamp         time.Time
    IPAddress         string
    UserAgent         string
    Success           bool
    ErrorMessage      string
}

func (s *CrossTenantService) AuditCrossTenantAction(ctx context.Context, entry CrossTenantAuditLog) error {
    // Log all cross-tenant operations for security monitoring
    return s.auditRepo.Save(entry)
}
```

### Benefits of This Architecture

1. **Clear Separation of Concerns**: System operations vs agency operations
2. **Enhanced Security**: Proper isolation and access control
3. **Scalability**: Single system tenant vs multiple system admins per agency
4. **Compliance**: Better audit trails for cross-tenant access
5. **User Experience**: Clear context switching for system administrators
6. **Maintainability**: Cleaner role and permission model

### Impact on Original Role Provisioning

This architecture change **complements** the template-based role provisioning strategy:

- **Agency Tenants**: Get agency-specific roles only (no system_admin)
- **System Tenant**: Gets system-level roles only (platform_admin, support_admin)
- **Role Templates**: Focus purely on agency operations
- **Cross-Tenant Access**: Handled separately from role provisioning

### Implementation Timeline

1. **Week 1-2**: Database schema changes and system tenant creation
2. **Week 3-4**: Core cross-tenant service implementation
3. **Week 5-6**: Authentication and JWT updates
4. **Week 7-8**: API endpoint updates and middleware
5. **Week 9-10**: Frontend tenant switching functionality
6. **Week 11-12**: Migration tools and testing
7. **Week 13-14**: Documentation and deployment

This architecture provides a robust foundation for true multi-tenant system administration while maintaining security and scalability.