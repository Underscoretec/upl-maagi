# RBAC/PBAC Architecture Alternatives Proposal

**Document Version:** 1.5
**Date:** November 2025
**Author:** Architecture Team
**Status:** Draft for Review

---

## Executive Summary

The current MAAGI authorization system has grown organically to support multi-tenant access control with role-based permissions. As the system scales and tenants require more customization, the current implementation shows complexity pain points that warrant architectural review.

This proposal presents four alternatives for improving the authorization architecture:

1. **Casbin Integration** - Go-native policy engine with mature ecosystem
2. **Open Policy Agent (OPA)** - CNCF-graduated, industry-standard policy engine
3. **Amazon Cedar** - AWS-backed, purpose-built authorization language with formal verification
4. **Enhanced Custom Solution** - Iterative improvement of existing implementation

Each option is evaluated against security, cost, integration effort, operational complexity, and **tenant customization capabilities**.

---

## Current State Analysis

### Architecture Overview

The current implementation uses a hybrid RBAC/PBAC model with:

#### Data Model
```
user_management.users
├── roles (many-to-many via user_roles)
├── primary_role_id
├── department_id
└── tenant_id

user_management.roles
├── permissions (many-to-many via role_permissions)
├── ui_profile (7 profiles: ADMIN_DASHBOARD, AGENCY_DASHBOARD, etc.)
├── category (system, agency, external, service)
├── organization_level (1-9 hierarchy)
└── tenant_id

user_management.permissions
├── resource (users, properties, payments, etc.)
├── action (read, write, create, delete)
└── scope (tenant, own, all, global, organization, department)
```

#### Authorization Flow
1. JWT contains user_id, tenant_id, roles array
2. Go middleware extracts JWT claims
3. `AuthorizationService.AuthorizeAction()` checks:
   - Is user authenticated?
   - Does user have role with matching permission?
   - Does permission scope allow this action on this resource?
4. Multi-tenant enforcement via `tenant_id` matching

#### Frontend Integration
- `useRolePermissions()` composable with `hasPermission(resource, action)`
- `ui_profile` determines dashboard type and available navigation
- Permission guards on routes and components

### Current Pain Points

| Issue | Impact | Root Cause |
|-------|--------|------------|
| uiProfile propagation | High | Inconsistent between EnhancedUser and JWT claims |
| Scope evaluation complexity | Medium | Multiple paths for evaluating tenant/own/global |
| Permission caching | Medium | No centralized cache invalidation |
| Cross-tenant admin access | High | Ad-hoc checks for platform admins |
| Tenant customization | Medium | No per-tenant policy override capability |
| Audit trail gaps | Medium | Authorization decisions not consistently logged |

### Security Considerations

**Strengths:**
- Multi-tenant isolation at database level
- JWT expiration and refresh token rotation
- Role hierarchy with organization levels

**Weaknesses:**
- Permission checking logic duplicated (backend middleware, service layer, frontend)
- No centralized policy definition language
- Limited ability to express complex conditional access rules

---

## Alternative 1: Casbin Integration

### Overview

[Casbin](https://casbin.org/) is an open-source, Go-native authorization library supporting ACL, RBAC, ABAC, and custom models via a declarative policy language.

### Architecture Design

```
┌─────────────────────────────────────────────────────────┐
│                     MAAGI Backend                        │
├─────────────────────────────────────────────────────────┤
│  ┌──────────────────┐    ┌──────────────────────────┐  │
│  │  Gin Middleware  │───▶│  Casbin Enforcer        │  │
│  └──────────────────┘    │  (RBAC with Domains)    │  │
│                          └──────────────────────────┘  │
│                                    │                    │
│                          ┌─────────▼────────────┐      │
│                          │  PostgreSQL Adapter  │      │
│                          │  (Policy Storage)    │      │
│                          └──────────────────────┘      │
└─────────────────────────────────────────────────────────┘
```

### Policy Model (model.conf)

```ini
[request_definition]
r = sub, dom, obj, act

[policy_definition]
p = sub, dom, obj, act, eft

[role_definition]
g = _, _, _
g2 = _, _

[policy_effect]
e = some(where (p.eft == allow)) && !some(where (p.eft == deny))

[matchers]
m = g(r.sub, p.sub, r.dom) && r.dom == p.dom && keyMatch2(r.obj, p.obj) && r.act == p.act
```

### Integration Points

**1. Middleware Integration**
```go
// internal/shared/middleware/casbin_authz.go
import "maagi/internal/shared/presentation"

func CasbinAuthorizationMiddleware(enforcer *casbin.Enforcer) gin.HandlerFunc {
    return func(c *gin.Context) {
        userID := c.GetString("user_id")
        tenantID := c.GetString("tenant_id")
        resource := extractResource(c.Request.URL.Path)
        action := mapHTTPMethodToAction(c.Request.Method)

        allowed, err := enforcer.Enforce(userID, tenantID, resource, action)
        if err != nil || !allowed {
            presentation.SendErrorResponse(c, http.StatusForbidden, "Access denied", nil)
            c.Abort()
            return
        }
        c.Next()
    }
}
```

**2. Policy Sync from Existing Roles**
```go
// Sync existing role_permissions to Casbin policies
func SyncRolesToCasbin(enforcer *casbin.Enforcer, roleRepo RoleRepository) error {
    roles, _ := roleRepo.FindAll(ctx)
    for _, role := range roles {
        for _, perm := range role.Permissions {
            enforcer.AddPolicy(role.Slug, role.TenantID, perm.Resource, perm.Action)
        }
    }
    return nil
}
```

**3. Multi-Tenant Domain Support**
- Casbin domains map directly to `tenant_id`
- Platform admins get wildcard domain policies
- Per-tenant policy customization via tenant-scoped policies

---

### Tenant Customization with Casbin (Detailed)

Casbin's domain-based RBAC model is ideal for multi-tenant customization. Here's how tenants can define their own roles and permissions:

#### Architecture for Tenant-Specific Policies

```
┌─────────────────────────────────────────────────────────────────────────┐
│                     Policy Hierarchy                                     │
├─────────────────────────────────────────────────────────────────────────┤
│  ┌────────────────────────────────────────────────────────────────────┐ │
│  │ SYSTEM POLICIES (Platform-wide, immutable by tenants)              │ │
│  │  - Platform admin access                                           │ │
│  │  - Core security constraints                                       │ │
│  │  - Cross-tenant audit permissions                                  │ │
│  └────────────────────────────────────────────────────────────────────┘ │
│                              ▼                                           │
│  ┌────────────────────────────────────────────────────────────────────┐ │
│  │ TEMPLATE POLICIES (Starter templates tenants can adopt/modify)     │ │
│  │  - agency_default_template                                         │ │
│  │  - property_management_template                                    │ │
│  │  - owner_portal_template                                           │ │
│  └────────────────────────────────────────────────────────────────────┘ │
│                              ▼                                           │
│  ┌────────────────────────────────────────────────────────────────────┐ │
│  │ TENANT POLICIES (Tenant-specific overrides and custom roles)       │ │
│  │  - Custom roles per tenant                                         │ │
│  │  - Modified permissions                                            │ │
│  │  - Tenant-specific resource restrictions                           │ │
│  └────────────────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────────────────┘
```

#### Database Schema for Tenant Policies

```sql
-- Migration: Add tenant policy customization tables
-- File: internal/infrastructure/database/migrations/YYYYMMDDHHMMSS_casbin_tenant_policies.sql

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS user_management.tenant_policy_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.tenants(id),
    name VARCHAR(100) NOT NULL,
    description TEXT,
    base_template VARCHAR(50), -- 'agency_default', 'property_management', etc.
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(tenant_id, name)
);

CREATE TABLE IF NOT EXISTS user_management.tenant_custom_roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.tenants(id),
    name VARCHAR(100) NOT NULL,
    slug VARCHAR(100) NOT NULL,
    description TEXT,
    ui_profile VARCHAR(50) NOT NULL, -- Must be one of allowed UI profiles for tenant
    organization_level INT DEFAULT 5,
    is_system_role BOOLEAN DEFAULT false, -- Cannot be modified if true
    created_by UUID REFERENCES user_management.users(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(tenant_id, slug)
);

CREATE TABLE IF NOT EXISTS user_management.tenant_custom_permissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    role_id UUID NOT NULL REFERENCES user_management.tenant_custom_roles(id),
    resource VARCHAR(100) NOT NULL,
    action VARCHAR(50) NOT NULL,
    scope VARCHAR(50) DEFAULT 'tenant', -- tenant, own, department
    conditions JSONB, -- Additional conditions like time-based access
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(role_id, resource, action)
);

CREATE INDEX IF NOT EXISTS idx_tenant_policy_templates_tenant ON user_management.tenant_policy_templates(tenant_id);
CREATE INDEX IF NOT EXISTS idx_tenant_custom_roles_tenant ON user_management.tenant_custom_roles(tenant_id);
CREATE INDEX IF NOT EXISTS idx_tenant_custom_permissions_role ON user_management.tenant_custom_permissions(role_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS user_management.tenant_custom_permissions;
DROP TABLE IF EXISTS user_management.tenant_custom_roles;
DROP TABLE IF EXISTS user_management.tenant_policy_templates;
-- +goose StatementEnd
```

#### Casbin Model for Tenant Customization

```ini
[request_definition]
r = sub, dom, obj, act

[policy_definition]
p = sub, dom, obj, act, eft, priority

[role_definition]
g = _, _, _           # user, role, domain (tenant)
g2 = _, _             # role inheritance (child_role, parent_role)

[policy_effect]
e = priority(p.eft) || deny

[matchers]
m = g(r.sub, p.sub, r.dom) && (r.dom == p.dom || p.dom == "*") && keyMatch2(r.obj, p.obj) && r.act == p.act
```

#### Go Implementation for Tenant Role Management

```go
// internal/modules/auth/application/services/tenant_policy_service.go
type TenantPolicyService struct {
    enforcer    *casbin.Enforcer
    roleRepo    TenantCustomRoleRepository
    permRepo    TenantCustomPermissionRepository
    auditLog    AuditLogger
}

// CreateTenantRole allows a tenant admin to create custom roles
func (s *TenantPolicyService) CreateTenantRole(ctx context.Context, tenantID domain.ID, req CreateRoleRequest) (*TenantCustomRole, error) {
    // Validate tenant admin permissions
    if !s.canManageTenantRoles(ctx, tenantID) {
        return nil, ErrInsufficientPermissions
    }

    // Validate UI profile is allowed for this tenant
    allowedProfiles := s.getAllowedUIProfiles(tenantID)
    if !contains(allowedProfiles, req.UIProfile) {
        return nil, ErrInvalidUIProfile
    }

    // Create role in database
    role, err := s.roleRepo.Create(ctx, TenantCustomRole{
        TenantID:          tenantID,
        Name:              req.Name,
        Slug:              slugify(req.Name),
        UIProfile:         req.UIProfile,
        OrganizationLevel: req.OrganizationLevel,
    })
    if err != nil {
        return nil, err
    }

    // Sync to Casbin
    for _, perm := range req.Permissions {
        s.enforcer.AddPolicy(role.Slug, tenantID.String(), perm.Resource, perm.Action, "allow", "10")
    }

    s.auditLog.Log(ctx, "tenant_role_created", map[string]interface{}{
        "tenant_id": tenantID,
        "role":      role.Slug,
    })

    return role, nil
}

// AssignPermissionToRole adds a permission to a tenant-specific role
func (s *TenantPolicyService) AssignPermissionToRole(ctx context.Context, tenantID domain.ID, roleSlug string, perm Permission) error {
    // Validate the permission is within allowed scope for tenant
    if !s.isPermissionAllowed(tenantID, perm) {
        return ErrPermissionNotAllowed
    }

    // Add to Casbin with tenant domain
    _, err := s.enforcer.AddPolicy(roleSlug, tenantID.String(), perm.Resource, perm.Action, "allow", "10")
    if err != nil {
        return err
    }

    // Persist to database for recovery
    return s.permRepo.Create(ctx, TenantCustomPermission{
        TenantID: tenantID,
        RoleSlug: roleSlug,
        Resource: perm.Resource,
        Action:   perm.Action,
        Scope:    perm.Scope,
    })
}

// GetTenantRoles returns all roles available to a tenant (system + custom)
func (s *TenantPolicyService) GetTenantRoles(ctx context.Context, tenantID domain.ID) ([]RoleWithPermissions, error) {
    // Get system roles (available to all tenants)
    systemRoles := s.getSystemRoles()

    // Get tenant-specific custom roles
    customRoles, err := s.roleRepo.FindByTenantID(ctx, tenantID)
    if err != nil {
        return nil, err
    }

    // Merge and return
    allRoles := append(systemRoles, customRoles...)

    // Enrich with permissions from Casbin
    for i := range allRoles {
        perms := s.enforcer.GetFilteredPolicy(0, allRoles[i].Slug, tenantID.String())
        allRoles[i].Permissions = convertToPermissions(perms)
    }

    return allRoles, nil
}
```

#### Tenant Admin UI for Role Management

```typescript
// Frontend: Tenant role management composable
export function useTenantRoleManagement() {
  const createCustomRole = async (role: CreateRoleRequest) => {
    return await api.post('/api/v1/tenant/roles', role)
  }

  const updateRolePermissions = async (roleId: string, permissions: Permission[]) => {
    return await api.put(`/api/v1/tenant/roles/${roleId}/permissions`, { permissions })
  }

  const cloneFromTemplate = async (templateName: string, customizations: Partial<Role>) => {
    return await api.post('/api/v1/tenant/roles/from-template', {
      template: templateName,
      ...customizations
    })
  }

  return { createCustomRole, updateRolePermissions, cloneFromTemplate }
}
```

#### Policy Priority and Conflict Resolution

```go
// Priority levels (lower number = higher priority)
const (
    PrioritySystemDeny    = 1   // System-level deny (cannot be overridden)
    PrioritySystemAllow   = 5   // System-level allow
    PriorityTenantDeny    = 10  // Tenant-level deny
    PriorityTenantAllow   = 15  // Tenant-level allow
    PriorityDefault       = 20  // Default policies
)

// Example: Tenant cannot grant cross-tenant access
// System policy (priority 1):
// p, *, *, users:other_tenant, *, deny, 1

// Tenant tries to add (priority 15 - ignored due to system deny):
// p, super_admin, tenant_123, users:other_tenant, read, allow, 15
```

---

### Cost Analysis

| Category | Cost |
|----------|------|
| License | Free (Apache 2.0) |
| Integration Effort | 3-4 weeks development |
| Infrastructure | None (embedded library) |
| Maintenance | Low (active community, 15k+ GitHub stars) |
| Learning Curve | Medium (policy language requires learning) |

### Pros

- **Go-native**: No external service, embedded in application
- **Battle-tested**: Used by Intel, VMware, Tencent, many others
- **Flexible models**: RBAC, ABAC, ACL in single framework
- **PostgreSQL adapter**: Native integration with existing database
- **Watcher support**: Distributed cache invalidation for multi-instance
- **Management UI**: casbin-editor for policy visualization

### Cons

- **Policy language learning curve**: Team needs to learn PERM model
- **Migration complexity**: Existing permissions need conversion
- **Limited ABAC**: Attribute evaluation less powerful than OPA
- **Frontend gap**: No official JavaScript SDK (need API calls)

### Integration with Existing Architecture

| Component | Change Required |
|-----------|-----------------|
| Database | Add `casbin_rule` table via migration |
| Middleware | Replace `requirePermission` with Casbin enforcer |
| Role Service | Add sync hooks to update Casbin on role changes |
| Frontend | Expose `/api/v1/permissions/check` endpoint for bulk permission checks |
| JWT | No change - continue using tenant_id claim |

---

## Alternative 2: Open Policy Agent (OPA)

### Overview

[Open Policy Agent (OPA)](https://www.openpolicyagent.org/) is a CNCF-graduated policy engine with a powerful Rego language for expressing complex authorization rules.

### Architecture Design

```
┌──────────────────────────────────────────────────────────────┐
│                       MAAGI Backend                           │
├──────────────────────────────────────────────────────────────┤
│  ┌──────────────────┐    ┌───────────────────────────────┐  │
│  │  Gin Middleware  │───▶│  OPA Go SDK (embedded)        │  │
│  └──────────────────┘    │  or HTTP client to OPA sidecar │  │
│                          └───────────────────────────────┘  │
└──────────────────────────────────────────────────────────────┘
                                    │
                    ┌───────────────▼───────────────┐
                    │  Policy Bundle (Rego files)   │
                    │  - authz.rego                 │
                    │  - roles.rego                 │
                    │  - tenants.rego               │
                    └───────────────────────────────┘
```

### Policy Definition (Rego)

```rego
# policies/authz.rego
package maagi.authz

import future.keywords.in

default allow = false

# Platform admin has all permissions
allow {
    input.user.ui_profile == "ADMIN_DASHBOARD"
    input.user.tenant_id == "00000000-0000-0000-0000-000000000001"
}

# Agency admin has full tenant permissions
allow {
    input.user.ui_profile == "AGENCY_DASHBOARD"
    input.user.tenant_id == input.resource.tenant_id
}

# Role-based permission check
allow {
    some role in input.user.roles
    some perm in data.role_permissions[role]
    perm.resource == input.resource.type
    perm.action == input.action
    scope_check(perm.scope, input)
}

# Scope evaluation
scope_check("tenant", input) {
    input.user.tenant_id == input.resource.tenant_id
}

scope_check("own", input) {
    input.user.id == input.resource.owner_id
}

scope_check("global", _) = true
```

### Integration Points

**1. Embedded OPA SDK**
```go
// internal/shared/middleware/opa_authz.go
import (
    "github.com/open-policy-agent/opa/rego"
    "maagi/internal/shared/presentation"
)

func OPAAuthorizationMiddleware(query rego.PreparedEvalQuery) gin.HandlerFunc {
    return func(c *gin.Context) {
        input := map[string]interface{}{
            "user":     extractUserContext(c),
            "resource": extractResourceContext(c),
            "action":   mapHTTPMethodToAction(c.Request.Method),
        }

        results, err := query.Eval(c.Request.Context(), rego.EvalInput(input))
        if err != nil || !results.Allowed() {
            presentation.SendErrorResponse(c, http.StatusForbidden, "Access denied", nil)
            c.Abort()
            return
        }
        c.Next()
    }
}
```

**2. Policy Data Sync**
```go
// Sync role permissions as OPA data document
func SyncRolesToOPA(ctx context.Context, opa *sdk.OPA, roleRepo RoleRepository) error {
    roles, _ := roleRepo.FindAll(ctx)
    rolePermissions := make(map[string][]Permission)
    for _, role := range roles {
        rolePermissions[role.Slug] = role.Permissions
    }
    return opa.PatchData(ctx, "/role_permissions", rolePermissions)
}
```

**3. Tenant Policy Overrides**
```rego
# Per-tenant policy customization
allow {
    tenant_policy := data.tenant_policies[input.user.tenant_id]
    tenant_policy.custom_rules[input.resource.type][input.action]
}
```

### Cost Analysis

| Category | Cost |
|----------|------|
| License | Free (Apache 2.0) |
| Integration Effort | 4-5 weeks development |
| Infrastructure | Optional sidecar container (if not embedded) |
| Maintenance | Low-Medium (CNCF project, very active) |
| Learning Curve | High (Rego language is non-trivial) |

### Pros

- **Industry standard**: CNCF graduated, used by Netflix, Goldman Sachs, Atlassian
- **Powerful language**: Rego can express any authorization logic
- **Rich ecosystem**: Conftest, Gatekeeper, policy testing tools
- **Decision logging**: Built-in audit trail for all decisions
- **Policy testing**: First-class testing support for policies
- **Partial evaluation**: Compile policies to SQL WHERE clauses

### Cons

- **Rego learning curve**: Significant investment for team
- **Debugging complexity**: Policy errors can be cryptic
- **Operational overhead**: Sidecar deployment adds complexity
- **Overkill for RBAC**: May be more powerful than needed
- **Frontend integration**: Requires API calls for permission checks

### Integration with Existing Architecture

| Component | Change Required |
|-----------|-----------------|
| Infrastructure | Add OPA sidecar or embed SDK |
| Middleware | Replace with OPA SDK evaluation |
| Policies | Convert permissions to Rego files |
| CI/CD | Add policy testing and validation |
| Frontend | Expose permission check API |
| Monitoring | Add OPA decision metrics |

---

## Alternative 3: Amazon Cedar

### Overview

[Amazon Cedar](https://www.cedarpolicy.com/) is a policy language and evaluation engine developed by AWS, designed specifically for authorization. It powers Amazon Verified Permissions and is open-sourced under Apache 2.0. The [cedar-go](https://github.com/cedar-policy/cedar-go) library provides a native Go implementation.

### Key Differentiators

- **Purpose-built for authorization**: Unlike general-purpose policy languages, Cedar is designed exclusively for access control
- **Formal verification**: Policies can be analyzed using automated reasoning tools
- **Readable syntax**: Human-friendly policy language that non-engineers can understand
- **Bounded latency**: Guaranteed fast evaluation suitable for real-time decisions
- **Entity-based model**: Natural fit for MAAGI's user-role-tenant hierarchy

### Architecture Design

```
┌─────────────────────────────────────────────────────────────────────────┐
│                           MAAGI Backend                                  │
├─────────────────────────────────────────────────────────────────────────┤
│  ┌──────────────────┐    ┌────────────────────────────────────────────┐│
│  │  Gin Middleware  │───▶│  Cedar PolicySet (Embedded via cedar-go)  ││
│  └──────────────────┘    │  ├── System Policies                      ││
│                          │  ├── Tenant Policy Stores                 ││
│                          │  └── Entity Store (Users, Roles, Tenants) ││
│                          └────────────────────────────────────────────┘│
│                                         │                               │
│                          ┌──────────────▼──────────────┐               │
│                          │  PostgreSQL (Policy Store)  │               │
│                          │  + Redis (Entity Cache)     │               │
│                          └─────────────────────────────┘               │
└─────────────────────────────────────────────────────────────────────────┘
```

### Cedar Policy Examples

#### Basic RBAC Policies

```cedar
// System policy: Platform admins have all access
permit (
    principal in Role::"platform_admin",
    action,
    resource
) when {
    principal.tenant == Tenant::"system"
};

// Agency admin has full access within their tenant
permit (
    principal in Role::"agency_admin",
    action,
    resource
) when {
    principal.tenant == resource.tenant
};

// Property manager can read and update properties in their tenant
permit (
    principal in Role::"property_manager",
    action in [Action::"read", Action::"update"],
    resource is Property
) when {
    principal.tenant == resource.tenant
};

// Renter can only access their own lease and related resources
permit (
    principal in Role::"renter",
    action == Action::"read",
    resource is Lease
) when {
    resource.renter == principal
};
```

#### Tenant Customization Policies

```cedar
// Tenant-specific role: "senior_agent" with elevated permissions
// Stored in tenant's policy store
permit (
    principal in TenantRole::"senior_agent",
    action in [Action::"read", Action::"write", Action::"approve"],
    resource is Property
) when {
    principal.tenant == resource.tenant &&
    principal.department == resource.managing_department
};

// Time-based access for maintenance vendors
permit (
    principal in Role::"maintenance_vendor",
    action == Action::"access",
    resource is Property
) when {
    principal.tenant == resource.tenant &&
    context.current_time >= resource.access_window_start &&
    context.current_time <= resource.access_window_end
};

// Deny policy: Prevent any role from accessing archived properties
forbid (
    principal,
    action in [Action::"update", Action::"delete"],
    resource is Property
) when {
    resource.status == "archived"
};
```

### Entity Schema Definition

```cedar
// Cedar schema defining entity types and relationships
namespace MAAGI {
    entity Tenant;

    entity User in [Role, TenantRole] {
        tenant: Tenant,
        department?: Department,
        email: String,
    };

    entity Role;
    entity TenantRole;  // Tenant-specific custom roles
    entity Department in [Tenant];

    entity Property {
        tenant: Tenant,
        managing_department?: Department,
        status: String,
        owner?: User,
    };

    entity Lease {
        tenant: Tenant,
        property: Property,
        renter: User,
    };

    action read, write, create, delete, approve, access
        appliesTo { principal: [User], resource: [Property, Lease, User] };
}
```

### Go Integration with cedar-go

```go
// internal/shared/middleware/cedar_authz.go
package middleware

import (
    "github.com/cedar-policy/cedar-go"
    "github.com/gin-gonic/gin"
)

type CedarAuthorizer struct {
    policySet    *cedar.PolicySet
    entityStore  EntityStore
    tenantStore  TenantPolicyStore
}

func NewCedarAuthorizer(systemPolicies string, entityStore EntityStore, tenantStore TenantPolicyStore) (*CedarAuthorizer, error) {
    ps, err := cedar.NewPolicySet("system.cedar", []byte(systemPolicies))
    if err != nil {
        return nil, fmt.Errorf("failed to parse system policies: %w", err)
    }

    return &CedarAuthorizer{
        policySet:   ps,
        entityStore: entityStore,
        tenantStore: tenantStore,
    }, nil
}

func (a *CedarAuthorizer) Middleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        userID := c.GetString("user_id")
        tenantID := c.GetString("tenant_id")

        // Build request
        req := cedar.Request{
            Principal: cedar.NewEntityUID("User", userID),
            Action:    cedar.NewEntityUID("Action", mapHTTPMethodToAction(c.Request.Method)),
            Resource:  extractResourceEntity(c),
            Context:   buildContext(c),
        }

        // Get entities (user, roles, tenant hierarchy)
        entities := a.entityStore.GetEntitiesForUser(c.Request.Context(), userID)

        // Merge tenant-specific policies if any
        tenantPolicies := a.tenantStore.GetPolicies(tenantID)
        combinedPolicySet := a.policySet.Merge(tenantPolicies)

        // Evaluate
        decision, diagnostic := combinedPolicySet.IsAuthorized(entities, req)

        if decision != cedar.Allow {
            // Log diagnostic reasons for debugging
            presentation.SendErrorResponseWithCode(c, http.StatusForbidden,
                "ACCESS_DENIED", "Access denied", nil)
            c.Abort()
            return
        }

        c.Next()
    }
}

// EntityStore manages Cedar entities (users, roles, resources)
type EntityStore interface {
    GetEntitiesForUser(ctx context.Context, userID string) cedar.Entities
    RefreshUserEntities(ctx context.Context, userID string) error
}

// PostgreSQL-backed entity store with Redis caching
type PostgresEntityStore struct {
    db    *sql.DB
    cache *redis.Client
}

func (s *PostgresEntityStore) GetEntitiesForUser(ctx context.Context, userID string) cedar.Entities {
    // Check cache first
    if cached := s.cache.Get(ctx, "cedar:entities:"+userID); cached != nil {
        return deserializeEntities(cached)
    }

    // Build entity graph from database
    entities := cedar.Entities{}

    // Add user entity
    user := s.getUserWithRoles(ctx, userID)
    userEntity := cedar.Entity{
        UID: cedar.NewEntityUID("User", userID),
        Parents: make([]cedar.EntityUID, len(user.Roles)),
        Attrs: map[string]cedar.Value{
            "tenant":     cedar.NewEntityUID("Tenant", user.TenantID),
            "email":      cedar.String(user.Email),
            "department": cedar.NewEntityUID("Department", user.DepartmentID),
        },
    }
    for i, role := range user.Roles {
        userEntity.Parents[i] = cedar.NewEntityUID("Role", role.Slug)
    }
    entities[userEntity.UID] = userEntity

    // Cache for subsequent requests
    s.cache.Set(ctx, "cedar:entities:"+userID, serializeEntities(entities), 5*time.Minute)

    return entities
}
```

---

### Tenant Customization with Cedar (Detailed)

Cedar's entity-based model and policy namespacing make it excellent for multi-tenant customization:

#### Architecture for Tenant Policy Management

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                     Cedar Policy Hierarchy                                   │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  ┌────────────────────────────────────────────────────────────────────────┐ │
│  │ SYSTEM POLICIES (Immutable, Platform-Level)                            │ │
│  │                                                                         │ │
│  │  // Cannot be overridden by tenants                                    │ │
│  │  forbid (principal, action, resource)                                  │ │
│  │  when { principal.tenant != resource.tenant };  // Tenant isolation    │ │
│  │                                                                         │ │
│  │  permit (principal in Role::"platform_admin", action, resource);       │ │
│  └────────────────────────────────────────────────────────────────────────┘ │
│                              ▼                                               │
│  ┌────────────────────────────────────────────────────────────────────────┐ │
│  │ BASE TEMPLATES (Tenants inherit and extend)                            │ │
│  │                                                                         │ │
│  │  // templates/agency_default.cedar                                     │ │
│  │  permit (principal in Role::"agency_admin", action, resource)          │ │
│  │  when { principal.tenant == resource.tenant };                         │ │
│  │                                                                         │ │
│  │  // templates/property_management.cedar                                │ │
│  │  permit (principal in Role::"property_manager",                        │ │
│  │          action in [Action::"read", Action::"update"],                 │ │
│  │          resource is Property) ...                                     │ │
│  └────────────────────────────────────────────────────────────────────────┘ │
│                              ▼                                               │
│  ┌────────────────────────────────────────────────────────────────────────┐ │
│  │ TENANT POLICIES (Custom roles, overrides, restrictions)                │ │
│  │                                                                         │ │
│  │  // tenants/550e8400-e29b-41d4-a716-446655440001/policies.cedar       │ │
│  │  permit (principal in TenantRole::"senior_accountant",                 │ │
│  │          action in [Action::"read", Action::"approve"],                │ │
│  │          resource is Payment) ...                                      │ │
│  │                                                                         │ │
│  │  // Restrict specific actions for this tenant                          │ │
│  │  forbid (principal, action == Action::"delete", resource is Property)  │ │
│  │  unless { principal in Role::"agency_admin" };                         │ │
│  └────────────────────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────────────────────┘
```

#### Database Schema for Cedar Policies

```sql
-- Migration: Cedar policy storage
-- File: internal/infrastructure/database/migrations/YYYYMMDDHHMMSS_cedar_policy_storage.sql

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS user_management.cedar_policy_stores (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID REFERENCES tenant.tenants(id),
    name VARCHAR(100) NOT NULL,
    policy_type VARCHAR(20) NOT NULL, -- 'system', 'template', 'tenant'
    policies TEXT NOT NULL,  -- Cedar policy source
    schema TEXT,             -- Optional Cedar schema
    is_active BOOLEAN DEFAULT true,
    version INT DEFAULT 1,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_by UUID REFERENCES user_management.users(id),
    UNIQUE(tenant_id, name)
);

-- Track tenant custom roles as Cedar entities
CREATE TABLE IF NOT EXISTS user_management.cedar_tenant_roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.tenants(id),
    role_name VARCHAR(100) NOT NULL,
    cedar_entity_uid VARCHAR(255) NOT NULL,  -- e.g., "TenantRole::\"senior_accountant\""
    description TEXT,
    base_role_id UUID REFERENCES user_management.roles(id), -- Inherits from
    ui_profile VARCHAR(50) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(tenant_id, role_name)
);

-- Audit log for policy changes
CREATE TABLE IF NOT EXISTS user_management.cedar_policy_audit (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID,
    policy_store_id UUID REFERENCES user_management.cedar_policy_stores(id),
    action VARCHAR(20) NOT NULL, -- 'create', 'update', 'delete', 'validate'
    old_policies TEXT,
    new_policies TEXT,
    validation_result JSONB,
    performed_by UUID REFERENCES user_management.users(id),
    performed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_cedar_policy_stores_tenant ON user_management.cedar_policy_stores(tenant_id);
CREATE INDEX IF NOT EXISTS idx_cedar_policy_stores_type ON user_management.cedar_policy_stores(policy_type);
CREATE INDEX IF NOT EXISTS idx_cedar_tenant_roles_tenant ON user_management.cedar_tenant_roles(tenant_id);
CREATE INDEX IF NOT EXISTS idx_cedar_policy_audit_tenant ON user_management.cedar_policy_audit(tenant_id);
CREATE INDEX IF NOT EXISTS idx_cedar_policy_audit_performed_at ON user_management.cedar_policy_audit(performed_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS user_management.cedar_policy_audit;
DROP TABLE IF EXISTS user_management.cedar_tenant_roles;
DROP TABLE IF EXISTS user_management.cedar_policy_stores;
-- +goose StatementEnd
```

#### Go Implementation for Tenant Policy Management

```go
// internal/modules/auth/application/services/cedar_policy_service.go
type CedarPolicyService struct {
    db           *sql.DB
    policyCache  *redis.Client
    systemPolicy *cedar.PolicySet
    validator    *CedarPolicyValidator
    auditLog     AuditLogger
}

// TenantPolicyStore manages per-tenant Cedar policies
type TenantPolicyStore struct {
    tenantID  domain.ID
    policies  *cedar.PolicySet
    customRoles []CedarTenantRole
}

// CreateTenantRole creates a custom role with Cedar policies
func (s *CedarPolicyService) CreateTenantRole(ctx context.Context, tenantID domain.ID, req CreateCedarRoleRequest) (*CedarTenantRole, error) {
    // 1. Validate requester can manage tenant roles
    if !s.canManageTenantPolicies(ctx, tenantID) {
        return nil, ErrInsufficientPermissions
    }

    // 2. Validate the Cedar policy syntax
    policySource := s.buildRolePolicy(req)
    testPolicySet, err := cedar.NewPolicySet("test", []byte(policySource))
    if err != nil {
        return nil, fmt.Errorf("invalid policy syntax: %w", err)
    }

    // 3. Validate policy doesn't violate system constraints
    if violations := s.validator.CheckSystemConstraints(testPolicySet); len(violations) > 0 {
        return nil, &PolicyViolationError{Violations: violations}
    }

    // 4. Persist to database
    role := &CedarTenantRole{
        TenantID:       tenantID,
        RoleName:       req.Name,
        CedarEntityUID: fmt.Sprintf("TenantRole::\"%s\"", slugify(req.Name)),
        UIProfile:      req.UIProfile,
        BaseRoleID:     req.InheritsFrom,
    }

    if err := s.saveTenantRole(ctx, role, policySource); err != nil {
        return nil, err
    }

    // 5. Invalidate cache and reload
    s.policyCache.Del(ctx, fmt.Sprintf("cedar:tenant:%s:policies", tenantID))

    // 6. Audit
    s.auditLog.Log(ctx, "cedar_role_created", map[string]interface{}{
        "tenant_id": tenantID,
        "role":      role.RoleName,
        "policy":    policySource,
    })

    return role, nil
}

// buildRolePolicy generates Cedar policy from role definition
func (s *CedarPolicyService) buildRolePolicy(req CreateCedarRoleRequest) string {
    var policies strings.Builder

    for _, perm := range req.Permissions {
        policies.WriteString(fmt.Sprintf(`
permit (
    principal in TenantRole::"%s",
    action == Action::"%s",
    resource is %s
) when {
    principal.tenant == resource.tenant
};
`, slugify(req.Name), perm.Action, perm.Resource))
    }

    return policies.String()
}

// GetCombinedPolicies returns system + template + tenant policies for evaluation
func (s *CedarPolicyService) GetCombinedPolicies(ctx context.Context, tenantID domain.ID) (*cedar.PolicySet, error) {
    // Check cache
    cacheKey := fmt.Sprintf("cedar:tenant:%s:combined", tenantID)
    if cached := s.policyCache.Get(ctx, cacheKey); cached != nil {
        return deserializePolicySet(cached)
    }

    // Start with system policies (always included)
    combined := s.systemPolicy.Clone()

    // Add template policies for tenant's subscription level
    templates := s.getTemplatesForTenant(ctx, tenantID)
    for _, tmpl := range templates {
        combined = combined.Merge(tmpl.PolicySet)
    }

    // Add tenant-specific policies
    tenantPolicies := s.getTenantPolicies(ctx, tenantID)
    combined = combined.Merge(tenantPolicies)

    // Cache result
    s.policyCache.Set(ctx, cacheKey, serializePolicySet(combined), 10*time.Minute)

    return combined, nil
}

// ValidatePolicyChange validates tenant policy changes before applying
func (s *CedarPolicyService) ValidatePolicyChange(ctx context.Context, tenantID domain.ID, newPolicy string) (*ValidationResult, error) {
    result := &ValidationResult{Valid: true}

    // 1. Parse policy
    ps, err := cedar.NewPolicySet("validation", []byte(newPolicy))
    if err != nil {
        result.Valid = false
        result.Errors = append(result.Errors, fmt.Sprintf("Syntax error: %s", err))
        return result, nil
    }

    // 2. Check system constraint violations
    violations := s.validator.CheckSystemConstraints(ps)
    if len(violations) > 0 {
        result.Valid = false
        result.Violations = violations
    }

    // 3. Check for dangerous patterns
    warnings := s.validator.CheckDangerousPatterns(ps)
    result.Warnings = warnings

    // 4. Dry-run evaluation with sample requests
    testResults := s.validator.DryRunEvaluation(ctx, tenantID, ps)
    result.TestResults = testResults

    return result, nil
}
```

#### Tenant Admin Policy Editor UI

```typescript
// Frontend: Cedar policy editor for tenant admins
export function useCedarPolicyEditor() {
  const validatePolicy = async (policy: string): Promise<ValidationResult> => {
    return await api.post('/api/v1/tenant/policies/validate', { policy })
  }

  const createCustomRole = async (role: CreateCedarRoleRequest) => {
    // Pre-validate
    const validation = await validatePolicy(role.policySource)
    if (!validation.valid) {
      throw new PolicyValidationError(validation)
    }
    return await api.post('/api/v1/tenant/roles', role)
  }

  const previewPolicyEffect = async (policy: string, testCases: AuthzTestCase[]) => {
    return await api.post('/api/v1/tenant/policies/preview', {
      policy,
      test_cases: testCases
    })
  }

  const listAvailableActions = async (resourceType: string) => {
    return await api.get(`/api/v1/policies/actions?resource=${resourceType}`)
  }

  return {
    validatePolicy,
    createCustomRole,
    previewPolicyEffect,
    listAvailableActions
  }
}
```

#### Policy Templates for Common Scenarios

```cedar
// templates/agency_with_departments.cedar
// For agencies that want department-level access control

// Department managers can manage users in their department
permit (
    principal in TenantRole::"department_manager",
    action in [Action::"read", Action::"update"],
    resource is User
) when {
    principal.tenant == resource.tenant &&
    principal.department == resource.department
};

// Senior agents can approve transactions up to limit
permit (
    principal in TenantRole::"senior_agent",
    action == Action::"approve",
    resource is Transaction
) when {
    principal.tenant == resource.tenant &&
    resource.amount <= principal.approval_limit
};
```

---

### Cost Analysis

| Category | Cost |
|----------|------|
| License | Free (Apache 2.0) |
| Integration Effort | 3-4 weeks development |
| Infrastructure | None (embedded via cedar-go) |
| Maintenance | Low (AWS-backed, active development) |
| Learning Curve | Low-Medium (readable policy syntax) |

### Pros

- **Purpose-built**: Designed specifically for authorization, not general policy
- **Readable policies**: Non-engineers can understand and review policies
- **Formal verification**: Policies can be mathematically verified for correctness
- **Go-native SDK**: No external service required (cedar-go)
- **AWS backing**: Long-term support, used in Amazon Verified Permissions
- **Entity model**: Natural fit for user-role-resource relationships
- **Fast evaluation**: Bounded latency guarantees

### Cons

- **Newer ecosystem**: Smaller community than Casbin/OPA (but growing)
- **Limited tooling**: Fewer third-party integrations available
- **No policy templates yet**: Policy templating is planned but not in cedar-go
- **Entity management**: Requires building entity store infrastructure
- **Go 1.23+ required**: May need Go version upgrade

### Integration with Existing Architecture

| Component | Change Required |
|-----------|-----------------|
| Go Version | Upgrade to 1.23+ if not already |
| Database | Add policy storage tables |
| Middleware | Replace with Cedar evaluator |
| Role Service | Sync roles as Cedar entities |
| Redis | Cache entity graphs and policies |
| Frontend | Use policy validation/preview API |

---

## Alternative 4: Enhanced Custom Solution

### Overview

Iteratively improve the existing authorization implementation to address current pain points without introducing external policy engines. This approach leverages PostgreSQL for caching, standardizes the authorization flow, and properly separates JWT identity from profile/permission data.

### Problems This Solves

| Current Issue | Root Cause | Solution |
|---------------|------------|----------|
| `uiProfile` undefined in frontend | Frontend reads wrong property path | Standardize login response + fix frontend extraction |
| `hasPermission` returns false incorrectly | Checking JWT claims instead of profile data | Use profile from login response, not JWT |
| Permission checking inconsistent | Multiple code paths for authorization | Single `UnifiedAuthorizationService` |
| No permission caching | Every request hits database | PostgreSQL UNLOGGED table cache |
| Cache invalidation missing | Role changes don't propagate | `pg_notify` + NATS event propagation |
| Cross-tenant admin checks ad-hoc | Platform admin logic scattered | Centralized in authorization service |

### Architecture Design

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              MAAGI Backend                                   │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                         Login Flow                                   │   │
│  │  POST /auth/login                                                    │   │
│  │       │                                                              │   │
│  │       ▼                                                              │   │
│  │  ┌──────────────┐    ┌──────────────────────────────────────────┐  │   │
│  │  │ AuthService  │───▶│ Response: tokens + profile (NOT in JWT)  │  │   │
│  │  └──────────────┘    │  {                                        │  │   │
│  │                      │    access_token: "eyJ..." (minimal),      │  │   │
│  │                      │    user: { ui_profile, roles, ... }       │  │   │
│  │                      │  }                                         │  │   │
│  │                      └──────────────────────────────────────────────┘  │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                      Authorization Flow                              │   │
│  │                                                                      │   │
│  │  Request with JWT                                                    │   │
│  │       │                                                              │   │
│  │       ▼                                                              │   │
│  │  ┌──────────────┐     ┌─────────────────────────────────────────┐  │   │
│  │  │JWT Middleware│────▶│ Extract: user_id, tenant_id (identity)  │  │   │
│  │  └──────────────┘     └─────────────────────────────────────────┘  │   │
│  │       │                                                              │   │
│  │       ▼                                                              │   │
│  │  ┌──────────────────────────────────────────────────────────────┐  │   │
│  │  │              UnifiedAuthorizationService                      │  │   │
│  │  │  ┌────────────────────────────────────────────────────────┐  │  │   │
│  │  │  │ 1. Check PostgreSQL cache (UNLOGGED table)             │  │  │   │
│  │  │  │ 2. If miss: load user permissions from DB              │  │  │   │
│  │  │  │ 3. Evaluate: platform admin? tenant match? role check? │  │  │   │
│  │  │  │ 4. Cache result + audit log                            │  │  │   │
│  │  │  └────────────────────────────────────────────────────────┘  │  │   │
│  │  └──────────────────────────────────────────────────────────────┘  │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                    Cache Invalidation                                │   │
│  │                                                                      │   │
│  │  Role/Permission Change ──▶ pg_notify('authz_invalidate') ──▶ NATS  │   │
│  │                                      │                               │   │
│  │                                      ▼                               │   │
│  │                            All instances clear cache                 │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────────────────┘
```

### Key Improvements

**1. Unified Authorization Service**
```go
// internal/modules/auth/application/services/unified_authorization.go
type UnifiedAuthorizationService struct {
    roleRepo       RoleRepository
    permissionRepo PermissionRepository
    cache          PermissionCache
    tenantPolicies TenantPolicyStore
    auditLog       AuditLogger
}

func (s *UnifiedAuthorizationService) Authorize(ctx context.Context, req AuthorizationRequest) (*AuthorizationResult, error) {
    // 1. Check cache
    if result := s.cache.Get(req.CacheKey()); result != nil {
        return result, nil
    }

    // 2. Platform admin check (cross-tenant)
    if s.isPlatformAdmin(req.UserID) {
        return &AuthorizationResult{Allowed: true, Reason: "platform_admin"}, nil
    }

    // 3. Tenant policy override check
    if override := s.tenantPolicies.GetOverride(req.TenantID, req.Resource, req.Action); override != nil {
        return s.evaluateOverride(ctx, req, override)
    }

    // 4. Standard RBAC evaluation
    result := s.evaluateRBAC(ctx, req)

    // 5. Cache and audit
    s.cache.Set(req.CacheKey(), result)
    s.auditLog.Log(ctx, req, result)

    return result, nil
}
```

**2. Centralized Permission Cache (PostgreSQL or Redis)**

PostgreSQL can serve as the cache layer, eliminating the Redis dependency:

```go
// internal/modules/auth/infrastructure/cache/postgres_permission_cache.go
type PostgresPermissionCache struct {
    db  *sql.DB
    ttl time.Duration
}

// Uses UNLOGGED table for performance (no WAL overhead)
// Schema defined in migration: user_management.permission_cache
// See: Database Migration for Alternative 4 section below

func (c *PostgresPermissionCache) Get(ctx context.Context, userID string) (*CachedPermissions, error) {
    var perms CachedPermissions
    err := c.db.QueryRowContext(ctx, `
        SELECT permissions, ui_profile, role_slugs, is_platform_admin
        FROM user_management.permission_cache
        WHERE user_id = $1 AND expires_at > NOW()
    `, userID).Scan(&perms.Permissions, &perms.UIProfile, &perms.RoleSlugs, &perms.IsPlatformAdmin)
    if err == sql.ErrNoRows {
        return nil, nil // Cache miss
    }
    return &perms, err
}

func (c *PostgresPermissionCache) Set(ctx context.Context, userID string, tenantID string, perms *CachedPermissions) error {
    _, err := c.db.ExecContext(ctx, `
        INSERT INTO user_management.permission_cache
            (user_id, tenant_id, permissions, ui_profile, role_slugs, is_platform_admin, expires_at)
        VALUES ($1, $2, $3, $4, $5, $6, NOW() + $7::interval)
        ON CONFLICT (user_id) DO UPDATE SET
            permissions = EXCLUDED.permissions,
            ui_profile = EXCLUDED.ui_profile,
            role_slugs = EXCLUDED.role_slugs,
            is_platform_admin = EXCLUDED.is_platform_admin,
            expires_at = EXCLUDED.expires_at
    `, userID, tenantID, perms.Permissions, perms.UIProfile, perms.RoleSlugs, perms.IsPlatformAdmin, c.ttl.String())
    return err
}

func (c *PostgresPermissionCache) InvalidateUser(ctx context.Context, userID string) error {
    _, err := c.db.ExecContext(ctx, `
        DELETE FROM user_management.permission_cache WHERE user_id = $1
    `, userID)
    return err
}

// Periodic cleanup of expired entries (run via cron or pg_cron)
// DELETE FROM user_management.permission_cache WHERE expires_at < NOW();
```

**PostgreSQL vs Redis for Authorization Cache:**

| Aspect | PostgreSQL | Redis |
|--------|------------|-------|
| **Latency** | ~1-5ms (with connection pool) | ~0.1-1ms |
| **Persistence** | Optional (UNLOGGED tables) | Optional (RDB/AOF) |
| **TTL/Expiration** | Manual cleanup needed | Built-in |
| **Invalidation** | pg_notify + NATS | Pub/Sub |
| **Ops Complexity** | None (already have PG) | Additional service |
| **Memory** | Disk-backed | Memory-only |
| **Suitable for** | Low-medium traffic | High traffic |

**Recommendation:** PostgreSQL is sufficient for most use cases. Consider Redis only if:
- Sub-millisecond latency is critical
- Very high request volume (>10k auth checks/second)
- Already using Redis for other features

**3. Tenant Policy Overrides**
```go
// internal/modules/auth/domain/tenant_policy.go
type TenantPolicyOverride struct {
    TenantID   domain.ID
    Resource   string
    Action     string
    Effect     PolicyEffect // allow, deny, custom
    Conditions []PolicyCondition
}

// Allow tenants to customize permissions
type TenantPolicyStore interface {
    GetOverride(tenantID domain.ID, resource, action string) *TenantPolicyOverride
    SetOverride(override TenantPolicyOverride) error
}
```

**4. Standardized Frontend Permission API**
```go
// GET /api/v1/permissions/batch
type BatchPermissionRequest struct {
    Checks []PermissionCheck `json:"checks"`
}

type PermissionCheck struct {
    Resource   string `json:"resource"`
    Action     string `json:"action"`
    ResourceID string `json:"resource_id,omitempty"`
}

// Returns map of check -> allowed
```

**5. JWT Claims Design: Best Practices**

> **Important:** Putting `uiProfile`, roles, or permissions in JWT claims is **NOT recommended** as a best practice.

**Why NOT to include authorization data in JWTs:**

| Issue | Problem |
|-------|---------|
| **Stale data** | If user's role changes, they keep old permissions until token expires |
| **Token bloat** | More claims = larger tokens = more bandwidth on every request |
| **Security** | Authorization decisions should be server-side, not client-derivable |
| **Revocation** | Can't revoke specific permissions without invalidating entire token |
| **Complexity** | Token refresh needed for any permission change |

**Recommended approach: Minimal JWT + Profile in Login Response**

The key distinction: **profile data in the API response, NOT in the JWT itself**.

```go
// JWT contains ONLY identity claims (small, secure)
type MinimalJWTClaims struct {
    Subject   string `json:"sub"`      // user_id
    TenantID  string `json:"tenant_id"`
    IssuedAt  int64  `json:"iat"`
    ExpiresAt int64  `json:"exp"`
    Issuer    string `json:"iss"`
}

// Login response includes BOTH tokens AND profile (single API call)
type LoginResponse struct {
    // Tokens
    AccessToken  string `json:"access_token"`
    RefreshToken string `json:"refresh_token"`
    ExpiresIn    int    `json:"expires_in"`

    // Profile data (NOT in JWT, just in response body)
    User        UserDTO    `json:"user"`
    UIProfile   string     `json:"ui_profile"`
    Roles       []RoleDTO  `json:"roles"`
    Permissions []string   `json:"permissions"`
}
```

**Single API Call Flow:**
```typescript
// Login returns everything in ONE response
async function login(email: string, password: string) {
  const response = await authApi.login({ email, password })

  // Response contains tokens AND profile
  authStore.setTokens({
    accessToken: response.access_token,
    refreshToken: response.refresh_token
  })

  // Profile comes with login - no second API call needed
  authStore.setProfile({
    user: response.user,
    uiProfile: response.ui_profile,
    roles: response.roles,
    permissions: response.permissions
  })

  // Route based on uiProfile
  router.push(getDashboardRoute(response.ui_profile))
}
```

**Backend: Login returns tokens + profile in single response**
```go
func (h *AuthHandler) Login(c *gin.Context) {
    // ... authentication logic ...

    // Generate minimal JWT (no roles/permissions inside)
    accessToken := h.tokenService.GenerateAccessToken(MinimalJWTClaims{
        Subject:  user.ID.String(),
        TenantID: user.TenantID.String(),
    })

    // Return tokens AND profile in same response
    // Using presentation.SendSuccessResponse for API guideline compliance
    presentation.SendSuccessResponse(c, http.StatusOK, "Login successful", LoginResponse{
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
        ExpiresIn:    3600,
        User:         mapToDTO(user),
        UIProfile:    user.GetUIProfile(),
        Roles:        mapRolesToDTO(user.Roles),
        Permissions:  user.GetFlattenedPermissions(),
    })
}
```

**Why this is better than uiProfile IN the JWT:**

| Aspect | Profile in JWT | Profile in Response |
|--------|----------------|---------------------|
| API calls | 1 | 1 (same!) |
| JWT size | Large (bloated) | Small (~200 bytes) |
| Stale permissions | Yes, until token expires | No, refresh when needed |
| Permission revocation | Requires token invalidation | Just refresh profile |
| Every request overhead | Larger token sent | Minimal token sent |

**When to refresh profile (optional, not required):**
- On app reload/refresh
- Before permission-sensitive operations
- Via WebSocket push when admin changes permissions
- Periodic background refresh (e.g., every 15 min)

```typescript
// Optional: Refresh profile when needed (separate endpoint exists but rarely called)
async function refreshProfileIfStale() {
  if (authStore.profileAge > 15 * 60 * 1000) { // 15 minutes
    const profile = await authApi.getProfile()
    authStore.setProfile(profile)
  }
}
```

**This is exactly what your current Login handler already does!** The `ui_profile` is in the response body, not the JWT claims.

---

### Database Migration for Alternative 4

```sql
-- Migration: Enhanced authorization infrastructure
-- File: internal/infrastructure/database/migrations/YYYYMMDDHHMMSS_enhanced_authorization.sql

-- +goose Up
-- +goose StatementBegin

-- ============================================================================
-- Permission Cache (in user_management schema - where auth tables already live)
-- ============================================================================

-- Permission cache using UNLOGGED table (fast, no WAL overhead)
-- Lives in user_management alongside users, roles, permissions tables
CREATE UNLOGGED TABLE IF NOT EXISTS user_management.permission_cache (
    user_id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,
    permissions JSONB NOT NULL,  -- Flattened permission list
    ui_profile VARCHAR(50) NOT NULL,
    role_slugs TEXT[] NOT NULL,
    is_platform_admin BOOLEAN DEFAULT false,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_perm_cache_tenant ON user_management.permission_cache(tenant_id);
CREATE INDEX IF NOT EXISTS idx_perm_cache_expires ON user_management.permission_cache(expires_at);

COMMENT ON TABLE user_management.permission_cache IS
    'UNLOGGED cache for user permissions. Rebuilt on cache miss or invalidation.';

-- ============================================================================
-- Authorization Audit (in existing audit_management schema)
-- ============================================================================

-- Uses existing audit_management schema for consistency with other audit logs
CREATE TABLE IF NOT EXISTS audit_management.authorization_decisions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    tenant_id UUID NOT NULL,
    resource VARCHAR(100) NOT NULL,
    action VARCHAR(50) NOT NULL,
    resource_id UUID,
    decision VARCHAR(10) NOT NULL,  -- 'allow', 'deny'
    reason VARCHAR(100),            -- 'platform_admin', 'role_match', 'tenant_mismatch'
    request_path VARCHAR(255),
    request_method VARCHAR(10),
    duration_ms INT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_authz_decisions_user ON audit_management.authorization_decisions(user_id);
CREATE INDEX IF NOT EXISTS idx_authz_decisions_tenant ON audit_management.authorization_decisions(tenant_id);
CREATE INDEX IF NOT EXISTS idx_authz_decisions_created ON audit_management.authorization_decisions(created_at);

-- ============================================================================
-- Tenant Policy Overrides (in user_management schema)
-- ============================================================================

CREATE TABLE IF NOT EXISTS user_management.tenant_policy_overrides (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.tenants(id),
    resource VARCHAR(100) NOT NULL,
    action VARCHAR(50) NOT NULL,
    effect VARCHAR(10) NOT NULL,  -- 'allow', 'deny'
    conditions JSONB,
    priority INT DEFAULT 10,
    is_active BOOLEAN DEFAULT true,
    created_by UUID REFERENCES user_management.users(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(tenant_id, resource, action)
);

CREATE INDEX IF NOT EXISTS idx_tenant_policy_overrides_tenant ON user_management.tenant_policy_overrides(tenant_id);

-- ============================================================================
-- Outbox Pattern for Cache Invalidation Events
-- ============================================================================

-- Uses existing MAAGI outbox pattern (messaging.event_outbox table)
-- Events are written to outbox in same transaction as domain changes
-- OutboxProcessor polls and publishes to NATS JetStream

-- Function to insert invalidation event into messaging.event_outbox
CREATE OR REPLACE FUNCTION user_management.queue_cache_invalidation()
RETURNS TRIGGER AS $$
DECLARE
    affected_user_id UUID;
    affected_tenant_id UUID;
    event_payload JSONB;
BEGIN
    -- Determine affected user_id and tenant_id based on the table
    IF TG_TABLE_NAME = 'user_roles' THEN
        affected_user_id := COALESCE(NEW.user_id, OLD.user_id);
        -- Get tenant_id from user
        SELECT tenant_id INTO affected_tenant_id
        FROM user_management.users
        WHERE id = affected_user_id;
    ELSIF TG_TABLE_NAME = 'role_permissions' THEN
        -- For role_permissions changes, we need to invalidate all users with this role
        -- The event handler will expand this to affected users
        affected_user_id := NULL;
        -- Get tenant_id from role
        SELECT tenant_id INTO affected_tenant_id
        FROM user_management.roles
        WHERE id = COALESCE(NEW.role_id, OLD.role_id);
    END IF;

    -- Build event payload
    event_payload := json_build_object(
        'operation', TG_OP,
        'table', TG_TABLE_NAME,
        'user_id', affected_user_id::text,
        'role_id', CASE
            WHEN TG_TABLE_NAME = 'user_roles' THEN COALESCE(NEW.role_id, OLD.role_id)::text
            WHEN TG_TABLE_NAME = 'role_permissions' THEN COALESCE(NEW.role_id, OLD.role_id)::text
            ELSE NULL
        END,
        'timestamp', NOW()
    );

    -- Insert into messaging.event_outbox (MAAGI's standard outbox table)
    -- The OutboxProcessor will poll this table and publish to NATS JetStream
    INSERT INTO messaging.event_outbox (
        id,
        tenant_id,
        aggregate_type,
        aggregate_id,
        event_type,
        event_version,
        payload,
        metadata,
        created_at,
        published_at,
        published_attempts
    ) VALUES (
        gen_random_uuid(),
        COALESCE(affected_tenant_id, '00000000-0000-0000-0000-000000000001'::UUID), -- System tenant if unknown
        'Authorization',
        COALESCE(affected_user_id, gen_random_uuid()),
        'cache.invalidate',
        1,
        event_payload,
        json_build_object('source', 'permission_cache_trigger'),
        NOW(),
        NULL,  -- Will be set when published
        0
    );

    RETURN COALESCE(NEW, OLD);
END;
$$ LANGUAGE plpgsql;

-- Triggers use outbox pattern instead of direct pg_notify
DROP TRIGGER IF EXISTS trg_user_roles_cache_invalidate ON user_management.user_roles;
CREATE TRIGGER trg_user_roles_cache_invalidate
AFTER INSERT OR UPDATE OR DELETE ON user_management.user_roles
FOR EACH ROW EXECUTE FUNCTION user_management.queue_cache_invalidation();

DROP TRIGGER IF EXISTS trg_role_permissions_cache_invalidate ON user_management.role_permissions;
CREATE TRIGGER trg_role_permissions_cache_invalidate
AFTER INSERT OR UPDATE OR DELETE ON user_management.role_permissions
FOR EACH ROW EXECUTE FUNCTION user_management.queue_cache_invalidation();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Drop triggers first
DROP TRIGGER IF EXISTS trg_role_permissions_cache_invalidate ON user_management.role_permissions;
DROP TRIGGER IF EXISTS trg_user_roles_cache_invalidate ON user_management.user_roles;

-- Drop function
DROP FUNCTION IF EXISTS user_management.queue_cache_invalidation();

-- Drop tables
DROP TABLE IF EXISTS user_management.tenant_policy_overrides;
DROP TABLE IF EXISTS audit_management.authorization_decisions;
DROP TABLE IF EXISTS user_management.permission_cache;

-- +goose StatementEnd
```

**Cleanup Jobs (application-level or pg_cron):**

```sql
-- Periodic cleanup of expired cache entries
-- Run via application scheduler or pg_cron:
DELETE FROM user_management.permission_cache WHERE expires_at < NOW();

-- Periodic cleanup of old audit entries (retain 90 days)
DELETE FROM audit_management.authorization_decisions
WHERE created_at < NOW() - INTERVAL '90 days';
```

---

### Outbox Pattern Integration

The cache invalidation integrates with MAAGI's existing Outbox/Inbox pattern:

```go
// internal/modules/auth/infrastructure/events/cache_invalidation_handler.go

// CacheInvalidationEvent matches the outbox payload structure
type CacheInvalidationEvent struct {
    EventType  string    `json:"event_type"`
    Operation  string    `json:"operation"`
    Table      string    `json:"table"`
    UserID     *string   `json:"user_id"`
    RoleID     *string   `json:"role_id"`
    Timestamp  time.Time `json:"timestamp"`
}

// CacheInvalidationHandler processes cache invalidation events from NATS
type CacheInvalidationHandler struct {
    cache      PermissionCache
    userRepo   UserRepository
    logger     *slog.Logger
}

// HandleCacheInvalidation is called by the NATS inbox consumer
func (h *CacheInvalidationHandler) HandleCacheInvalidation(ctx context.Context, msg *nats.Msg) error {
    var event CacheInvalidationEvent
    if err := json.Unmarshal(msg.Data, &event); err != nil {
        return fmt.Errorf("failed to unmarshal event: %w", err)
    }

    h.logger.Info("processing cache invalidation",
        "operation", event.Operation,
        "table", event.Table,
        "user_id", event.UserID,
        "role_id", event.RoleID,
    )

    switch {
    case event.UserID != nil:
        // Direct user invalidation
        return h.cache.InvalidateUser(ctx, *event.UserID)

    case event.RoleID != nil:
        // Role change - invalidate all users with this role
        userIDs, err := h.userRepo.FindUserIDsByRoleID(ctx, *event.RoleID)
        if err != nil {
            return fmt.Errorf("failed to find users for role: %w", err)
        }
        for _, userID := range userIDs {
            if err := h.cache.InvalidateUser(ctx, userID); err != nil {
                h.logger.Error("failed to invalidate user cache", "user_id", userID, "error", err)
            }
        }
        return nil

    default:
        // Full cache clear (rare, e.g., schema changes)
        return h.cache.InvalidateAll(ctx)
    }
}

// Register with NATS inbox consumer
func (h *CacheInvalidationHandler) Register(consumer *inbox.Consumer) {
    consumer.Subscribe("authorization.cache.invalidate", h.HandleCacheInvalidation)
}
```

**Outbox Processor Integration:**

```go
// The existing OutboxPublisher picks up events and publishes to NATS
// Based on: internal/shared/infrastructure/events/outbox_publisher.go

// OutboxRepository interface (already exists in MAAGI)
type OutboxRepository interface {
    Create(ctx context.Context, event *OutboxEvent) error
    FindPending(ctx context.Context, limit int) ([]*OutboxEvent, error)
    MarkAsPublished(ctx context.Context, eventID domain.ID) error
    MarkAsFailed(ctx context.Context, eventID domain.ID, errorMessage string, retryCount int) error
    DeleteOlderThan(ctx context.Context, beforeDate time.Time) (int64, error)
}

// OutboxEvent matches messaging.event_outbox table structure
type OutboxEvent struct {
    ID                domain.ID
    TenantID          domain.ID
    AggregateType     string
    AggregateID       domain.ID
    EventType         string
    EventVersion      int
    Payload           []byte
    Metadata          map[string]string
    CreatedAt         time.Time
    PublishedAt       *time.Time
    PublishedAttempts int
    LastError         string
}

// The OutboxPublisher.processOutbox() method polls messaging.event_outbox
// and publishes to NATS JetStream, setting published_at on success
func (p *OutboxPublisher) processOutbox(ctx context.Context) error {
    events, err := p.outboxRepo.FindPending(ctx, p.batchSize)
    if err != nil {
        return fmt.Errorf("failed to fetch pending events: %w", err)
    }

    for _, event := range events {
        subject := fmt.Sprintf("%s.%s", event.AggregateType, event.EventType)

        err := p.natsClient.Publish(ctx, event.StreamName, subject, event.Payload)
        if err != nil {
            p.outboxRepo.MarkAsFailed(ctx, event.ID, err.Error(), event.PublishedAttempts+1)
            continue
        }

        p.outboxRepo.MarkAsPublished(ctx, event.ID)
    }
    return nil
}
```

**Flow Diagram:**

```
┌──────────────────────────────────────────────────────────────────────────┐
│                    Outbox Pattern for Cache Invalidation                  │
├──────────────────────────────────────────────────────────────────────────┤
│                                                                           │
│  1. Role/Permission Change (user_roles or role_permissions table)         │
│     │                                                                     │
│     ▼                                                                     │
│  ┌─────────────────────────────────────────────────────────────────────┐ │
│  │ PostgreSQL Trigger: queue_cache_invalidation()                      │ │
│  │ INSERT INTO messaging.event_outbox (event_type, payload, ...)       │ │
│  └─────────────────────────────────────────────────────────────────────┘ │
│     │                                                                     │
│     │ (same transaction as the change - guaranteed delivery)             │
│     ▼                                                                     │
│  ┌─────────────────────────────────────────────────────────────────────┐ │
│  │ OutboxProcessor (polls messaging.event_outbox WHERE published_at    │ │
│  │                   IS NULL)                                          │ │
│  │ - Reads unprocessed events (published_at IS NULL)                   │ │
│  │ - Publishes to NATS JetStream                                       │ │
│  │ - Sets published_at timestamp on success                            │ │
│  │ - Increments published_attempts on failure                          │ │
│  └─────────────────────────────────────────────────────────────────────┘ │
│     │                                                                     │
│     ▼                                                                     │
│  ┌─────────────────────────────────────────────────────────────────────┐ │
│  │ NATS JetStream: Authorization.cache.invalidate                      │ │
│  └─────────────────────────────────────────────────────────────────────┘ │
│     │                                                                     │
│     ▼ (all instances receive via messaging.event_inbox)                  │
│  ┌─────────────────────────────────────────────────────────────────────┐ │
│  │ Inbox Consumer: CacheInvalidationHandler                            │ │
│  │ - Records in messaging.event_inbox for idempotency                  │ │
│  │ - Invalidates local permission cache                                │ │
│  │ - Expands role changes to affected users                            │ │
│  └─────────────────────────────────────────────────────────────────────┘ │
│                                                                           │
└──────────────────────────────────────────────────────────────────────────┘
```

**Benefits of Outbox Pattern:**

| Benefit | Description |
|---------|-------------|
| **Guaranteed Delivery** | Event written in same transaction as domain change |
| **At-Least-Once** | OutboxPublisher retries failed publishes (up to 5 attempts) |
| **Ordering** | Events processed in order per aggregate via `created_at` |
| **Consistency** | No orphaned events if transaction rolls back |
| **Idempotency** | Inbox table (`messaging.event_inbox`) prevents duplicate processing |
| **Existing Infrastructure** | Reuses MAAGI's existing `messaging.event_outbox` table and `OutboxPublisher` |

**MAAGI's Existing Outbox Infrastructure:**

| Component | Location | Purpose |
|-----------|----------|---------|
| `messaging.event_outbox` table | `20251024000001_create_messaging_schema.sql` | Transactional event storage |
| `messaging.event_inbox` table | Same migration | Idempotent event processing |
| `OutboxPublisher` | `internal/shared/infrastructure/events/outbox_publisher.go` | Background worker polling/publishing |
| `outbox_events_notify` trigger | `20251025000001_outbox_listen_notify.sql` | pg_notify for immediate processing |

---

### Frontend Integration for Alternative 4

**1. Correct Login Response Handling**

```typescript
// src/services/authApi.ts - Fixed implementation

interface LoginResponse {
  access_token: string
  refresh_token: string
  expires_in: number
  user: {
    id: string
    email: string
    first_name: string
    last_name: string
    tenant_id: string
    status: string
    roles: Array<{ id: string; name: string; slug: string }>
    primary_role: string
    ui_profile: string  // <-- This comes from response, NOT JWT
    preferred_language: string
  }
}

class AuthApiService {
  private sessionData: { user: LoginResponse['user'] } | null = null

  async login(credentials: LoginCredentials): Promise<LoginResponse> {
    const response = await api.post<ApiResponse<LoginResponse>>('/auth/login', credentials)
    const data = response.data.data

    // Store tokens
    localStorage.setItem('access_token', data.access_token)
    localStorage.setItem('refresh_token', data.refresh_token)

    // Store profile from response (NOT from JWT parsing)
    this.sessionData = { user: data.user }
    localStorage.setItem('user_profile', JSON.stringify(data.user))

    return data
  }

  // Get uiProfile from stored profile, NOT from JWT
  getUIProfile(): string | undefined {
    return this.sessionData?.user?.ui_profile
  }

  // Permission check uses stored profile
  hasPermission(resource: string, action: string): boolean {
    const user = this.sessionData?.user
    if (!user) return false

    const uiProfile = user.ui_profile

    // Platform admin (system tenant)
    if (uiProfile === 'ADMIN_DASHBOARD') {
      return true
    }

    // Agency admin (full tenant access)
    if (uiProfile === 'AGENCY_DASHBOARD') {
      return true
    }

    // For other profiles, check against permission list
    // This would ideally come from a flattened permissions array
    return this.checkRolePermissions(user.roles, resource, action)
  }

  // Restore session on app load
  restoreSession(): boolean {
    const storedProfile = localStorage.getItem('user_profile')
    const accessToken = localStorage.getItem('access_token')

    if (storedProfile && accessToken) {
      this.sessionData = { user: JSON.parse(storedProfile) }
      return true
    }
    return false
  }

  // Optional: Refresh profile if stale
  async refreshProfile(): Promise<void> {
    const response = await api.get<ApiResponse<LoginResponse['user']>>('/auth/profile')
    this.sessionData = { user: response.data.data }
    localStorage.setItem('user_profile', JSON.stringify(response.data.data))
  }
}
```

**2. Auth Store (Pinia)**

```typescript
// src/stores/auth.ts
import { defineStore } from 'pinia'

interface UserProfile {
  id: string
  email: string
  ui_profile: string
  roles: Array<{ id: string; name: string; slug: string }>
  tenant_id: string
}

export const useAuthStore = defineStore('auth', {
  state: () => ({
    accessToken: null as string | null,
    refreshToken: null as string | null,
    user: null as UserProfile | null,
  }),

  getters: {
    isAuthenticated: (state) => !!state.accessToken && !!state.user,

    uiProfile: (state) => state.user?.ui_profile,

    // Permission checking - uses profile, not JWT
    hasPermission: (state) => (resource: string, action: string): boolean => {
      if (!state.user) return false

      const uiProfile = state.user.ui_profile

      // Admin profiles get full access
      if (uiProfile === 'ADMIN_DASHBOARD' || uiProfile === 'AGENCY_DASHBOARD') {
        return true
      }

      // TODO: Check against flattened permissions for other profiles
      return false
    },
  },

  actions: {
    setSession(tokens: { access: string; refresh: string }, user: UserProfile) {
      this.accessToken = tokens.access
      this.refreshToken = tokens.refresh
      this.user = user

      localStorage.setItem('access_token', tokens.access)
      localStorage.setItem('refresh_token', tokens.refresh)
      localStorage.setItem('user_profile', JSON.stringify(user))
    },

    restoreSession() {
      const accessToken = localStorage.getItem('access_token')
      const refreshToken = localStorage.getItem('refresh_token')
      const userProfile = localStorage.getItem('user_profile')

      if (accessToken && userProfile) {
        this.accessToken = accessToken
        this.refreshToken = refreshToken
        this.user = JSON.parse(userProfile)
        return true
      }
      return false
    },

    clearSession() {
      this.accessToken = null
      this.refreshToken = null
      this.user = null
      localStorage.removeItem('access_token')
      localStorage.removeItem('refresh_token')
      localStorage.removeItem('user_profile')
    },
  },
})
```

**3. Route Guard (Fixed)**

```typescript
// src/router/guards.ts
import { useAuthStore } from '@/stores/auth'

export async function requirePermission(resource: string, action: string) {
  return async (to: RouteLocationNormalized, from: RouteLocationNormalized, next: NavigationGuardNext) => {
    const authStore = useAuthStore()

    // Ensure session is restored
    if (!authStore.isAuthenticated) {
      authStore.restoreSession()
    }

    if (!authStore.isAuthenticated) {
      next({ name: 'login', query: { redirect: to.fullPath } })
      return
    }

    // Check permission using profile (NOT JWT claims)
    if (!authStore.hasPermission(resource, action)) {
      console.warn(`[Guard] Permission denied: ${resource}:${action} for uiProfile: ${authStore.uiProfile}`)
      next({ name: 'unauthorized' })
      return
    }

    next()
  }
}
```

---

### Step-by-Step Implementation Plan

**Week 1: Backend Authorization Service**

```
Day 1-2: Create UnifiedAuthorizationService
├── Define AuthorizationRequest/Result types
├── Implement permission evaluation logic
├── Add platform admin detection
└── Write unit tests

Day 3-4: PostgreSQL Cache Implementation
├── Run database migration
├── Implement PostgresPermissionCache
├── Add pg_notify listener for invalidation
└── Integrate with NATS for multi-instance

Day 5: Middleware Integration
├── Create AuthorizationMiddleware
├── Replace existing requirePermission
├── Add audit logging
└── Integration tests
```

**Week 2: Frontend Fixes**

```
Day 1-2: Fix Login Flow
├── Update authApi.ts to correctly extract ui_profile
├── Store profile in Pinia store
├── Remove JWT claim parsing for authorization
└── Test login/logout flow

Day 3-4: Fix Permission Checks
├── Update hasPermission to use stored profile
├── Fix route guards
├── Update PermissionGuard component
└── Test all role-based UI rendering

Day 5: Testing & Documentation
├── E2E tests for all 7 UI profiles
├── Update API documentation
├── Document frontend auth flow
└── Code review
```

---

### Cost Analysis

| Category | Cost |
|----------|------|
| License | N/A (internal development) |
| Integration Effort | 2-3 weeks development |
| Infrastructure | Redis (already in stack) |
| Maintenance | Medium (internal ownership) |
| Learning Curve | Low (team knows the codebase) |

### Pros

- **Minimal disruption**: Iterative improvement, no new dependencies
- **Team familiarity**: Uses existing patterns and tech stack
- **Full control**: Can tailor exactly to MAAGI requirements
- **Lower risk**: Smaller changes, easier rollback
- **No vendor lock-in**: Pure internal solution
- **Faster delivery**: Shortest development timeline

### Cons

- **Limited expressiveness**: Cannot handle complex ABAC scenarios
- **Maintenance burden**: Must maintain and evolve internally
- **No ecosystem**: No community tooling or support
- **Testing coverage**: Must build own policy testing infrastructure
- **Scalability concerns**: May hit limits as complexity grows

### Integration with Existing Architecture

| Component | Change Required |
|-----------|-----------------|
| AuthorizationService | Refactor into unified service |
| Middleware | Use new unified service |
| Redis | Add permission cache keys |
| NATS | Publish cache invalidation events |
| Frontend | Use new batch permission API |
| JWT | Add ui_profile and scopes claims |

---

## Comparison Matrix

| Criteria | Casbin | OPA | Cedar | Enhanced Custom |
|----------|--------|-----|-------|-----------------|
| **Integration Effort** | Medium (3-4 weeks) | High (4-5 weeks) | Medium (3-4 weeks) | Low (2-3 weeks) |
| **Learning Curve** | Medium | High | Low-Medium | Low |
| **Expressiveness** | High (RBAC/ABAC) | Very High | High (RBAC/ABAC) | Medium (RBAC+) |
| **Performance** | Excellent | Good | Excellent | Excellent |
| **Multi-tenant** | Native domains | Via Rego | Entity hierarchy | Custom |
| **Tenant Customization** | Domain-scoped policies | Via data docs | Policy namespaces + entities | Custom tables |
| **Tenant Role Creation** | Easy (policy rules) | Medium (Rego) | Easy (readable syntax) | Medium (DB tables) |
| **Policy Validation** | Runtime only | Testing tools | Formal verification | Custom |
| **Audit Trail** | Plugin available | Built-in | Custom (decision logs) | Custom |
| **Community Support** | Strong (15k+ stars) | Very Strong (CNCF) | Growing (AWS-backed) | None |
| **Operational Complexity** | Low | Medium | Low | Low |
| **Cost** | Free | Free | Free | Development only |
| **Frontend Integration** | API needed | API needed | API needed | API needed |
| **Go SDK Quality** | Mature | Mature | Stable (1.2.5) | N/A |
| **Risk Level** | Low-Medium | Medium | Low-Medium | Low |

### Tenant Customization Comparison

| Feature | Casbin | Cedar |
|---------|--------|-------|
| **Custom Role Creation** | Add policy rules with tenant domain | Add TenantRole entity + policies |
| **Permission Inheritance** | Role groupings (g2 definition) | Entity parent relationships |
| **Policy Isolation** | Domain-scoped policies | Separate policy stores per tenant |
| **System Constraints** | Priority-based deny rules | Forbid policies with unless clauses |
| **Policy Validation UI** | casbin-editor (external) | Custom validation API |
| **Syntax Readability** | CSV-like rules | Human-readable permit/forbid |
| **Template Support** | Import from files | Policy merging |
| **Conditional Access** | Matchers with functions | When clauses with context |

---

## Recommendation

### Short-Term (Immediate Fixes): Enhanced Custom Solution

For immediate issues (uiProfile propagation, permission caching):
1. Standardize login response to include profile with `ui_profile` (NOT in JWT claims)
2. Fix frontend to correctly extract `ui_profile` from login response
3. Implement PostgreSQL permission cache with `pg_notify` invalidation
4. Create unified `AuthorizationService` for consistent permission checks
5. Add batch permission check API for frontend

**Timeline:** 2-3 weeks
**Risk:** Low

### Medium-Term (3-6 months): Choose Between Casbin or Cedar

Once immediate issues are resolved, choose one of:

#### Option A: Casbin Integration (Recommended for simpler tenant customization)

Best if:
- You want mature, battle-tested solution
- Simple policy syntax is acceptable
- Less concern about policy readability by non-engineers

Implementation:
1. Introduce Casbin alongside existing system
2. Migrate policies incrementally by module
3. Use Casbin watcher for distributed cache invalidation
4. Add tenant policy customization via domain-scoped policies

**Timeline:** 3-4 weeks
**Risk:** Low-Medium

#### Option B: Cedar Integration (Recommended for tenant self-service)

Best if:
- Tenants will manage their own policies via UI
- Policy readability by non-engineers is important
- You want formal verification of policy correctness
- Future integration with AWS Verified Permissions is possible

Implementation:
1. Add cedar-go dependency and entity store
2. Define Cedar schema matching MAAGI domain model
3. Migrate core RBAC policies to Cedar syntax
4. Build tenant policy management UI with validation
5. Add policy templates for common tenant scenarios

**Timeline:** 3-4 weeks
**Risk:** Low-Medium

### Decision Matrix for Casbin vs Cedar

| Factor | Choose Casbin | Choose Cedar |
|--------|---------------|--------------|
| **Policy editors** | Developers only | Developers + Tenant admins |
| **Policy complexity** | Simple to moderate | Moderate to complex |
| **Validation needs** | Runtime checks sufficient | Formal verification needed |
| **AWS ecosystem** | Not using AWS services | Using/planning AWS |
| **Team familiarity** | Prefer CSV-like syntax | Prefer natural language |
| **Community size** | Larger ecosystem important | AWS backing sufficient |

### Long-Term (Optional): OPA for Complex ABAC

If requirements grow to need complex attribute-based policies:
1. Evaluate OPA for specific high-complexity modules
2. Consider hybrid: Casbin/Cedar for RBAC, OPA for ABAC edge cases

---

## Implementation Roadmap

### Phase 1: Foundation (Weeks 1-2)
- [ ] Standardize JWT claims structure
- [ ] Implement unified `AuthorizationService`
- [ ] Add Redis permission cache
- [ ] Create batch permission check API
- [ ] Fix frontend `hasPermission` to use API

### Phase 2: Cache & Events (Week 3)
- [ ] Implement cache invalidation via NATS events
- [ ] Add authorization decision audit logging
- [ ] Create permission cache warming on login

### Phase 3: Policy Engine Pilot (Weeks 4-6)

#### If choosing Casbin:
- [ ] Add Casbin with PostgreSQL adapter
- [ ] Migrate `auth` module policies to Casbin
- [ ] Run parallel validation (old vs Casbin)
- [ ] Measure performance impact

#### If choosing Cedar:
- [ ] Add cedar-go dependency (requires Go 1.23+)
- [ ] Create Cedar schema for MAAGI entities
- [ ] Build entity store with PostgreSQL + Redis cache
- [ ] Migrate `auth` module policies to Cedar
- [ ] Run parallel validation (old vs Cedar)

### Phase 4: Full Migration (Weeks 7-8)
- [ ] Migrate remaining modules to chosen engine
- [ ] Add tenant policy management tables
- [ ] Build tenant admin policy UI
- [ ] Deploy distributed cache invalidation
- [ ] Remove legacy authorization code

### Phase 5: Tenant Customization (Weeks 9-10)
- [ ] Create policy templates for common scenarios
- [ ] Build tenant role creation workflow
- [ ] Add policy validation and preview APIs
- [ ] Implement audit logging for policy changes
- [ ] Create documentation for tenant admins

---

## Appendix A: Policy Migration Examples

### Current Permission Structure
```sql
-- Current: role_permissions table
INSERT INTO user_management.role_permissions
(role_id, permission_id) VALUES
('agency_admin_role_id', 'users_read_permission_id');

-- Permission definition
INSERT INTO user_management.permissions
(id, resource, action, scope) VALUES
('users_read_permission_id', 'users', 'read', 'tenant');
```

### Migration to Casbin
```sql
-- Casbin policy rule
INSERT INTO casbin_rule
(ptype, v0, v1, v2, v3, v4, v5) VALUES
('p', 'agency_admin', 'tenant_550e8400', 'users', 'read', 'allow', '10');

-- Role assignment
INSERT INTO casbin_rule
(ptype, v0, v1, v2) VALUES
('g', 'user_123', 'agency_admin', 'tenant_550e8400');
```

### Migration to Cedar
```cedar
// Cedar policy equivalent
permit (
    principal in Role::"agency_admin",
    action == Action::"read",
    resource is User
) when {
    principal.tenant == resource.tenant
};
```

```go
// Cedar entity for user role assignment
userEntity := cedar.Entity{
    UID: cedar.NewEntityUID("User", "user_123"),
    Parents: []cedar.EntityUID{
        cedar.NewEntityUID("Role", "agency_admin"),
    },
    Attrs: map[string]cedar.Value{
        "tenant": cedar.NewEntityUID("Tenant", "550e8400-e29b-41d4-a716-446655440001"),
    },
}
```

### Migration to OPA
```rego
# OPA equivalent
data.role_permissions["agency_admin"] = [
    {"resource": "users", "action": "read", "scope": "tenant"},
    {"resource": "users", "action": "write", "scope": "tenant"}
]
```

### Tenant Custom Role Example

**Current approach (database):**
```sql
INSERT INTO user_management.roles (tenant_id, name, slug, ui_profile)
VALUES ('tenant_123', 'Senior Accountant', 'senior_accountant', 'FINANCIAL_DASHBOARD');

INSERT INTO user_management.role_permissions (role_id, permission_id)
VALUES ('senior_accountant_id', 'payments_approve_id');
```

**Casbin approach:**
```sql
-- Add tenant-specific role policies
INSERT INTO casbin_rule (ptype, v0, v1, v2, v3, v4, v5) VALUES
('p', 'senior_accountant', 'tenant_123', 'payments', 'read', 'allow', '15'),
('p', 'senior_accountant', 'tenant_123', 'payments', 'approve', 'allow', '15');
```

**Cedar approach:**
```cedar
// Tenant-specific policy (stored in tenant's policy store)
permit (
    principal in TenantRole::"senior_accountant",
    action in [Action::"read", Action::"approve"],
    resource is Payment
) when {
    principal.tenant == resource.tenant
};
```

---

## Appendix B: Performance Benchmarks

Based on published benchmarks and similar implementations:

| Operation | Casbin | OPA | Cedar | Custom |
|-----------|--------|-----|-------|--------|
| Simple RBAC check | ~1μs | ~10μs | ~1-2μs | ~1μs |
| Complex policy | ~5μs | ~50μs | ~5-10μs | ~10μs |
| With cache hit | ~0.1μs | ~0.1μs | ~0.1μs | ~0.1μs |
| Cold start | ~10ms | ~100ms | ~5ms | ~1ms |
| Entity graph load | N/A | N/A | ~2-5ms | N/A |

*Note: Actual performance will vary based on policy complexity and data volume.*

### Cedar-Specific Performance Notes

- **Bounded latency**: Cedar guarantees termination and bounded evaluation time
- **Entity caching critical**: Entity store should be cached in Redis for production
- **Policy compilation**: Policies are compiled once at load time, evaluation is fast
- **Batch evaluation**: cedar-go experimental batch API supports efficient bulk checks

---

## Appendix C: References

1. [Casbin Documentation](https://casbin.org/docs/overview)
2. [Open Policy Agent](https://www.openpolicyagent.org/docs/latest/)
3. [Amazon Cedar](https://www.cedarpolicy.com/)
4. [cedar-go GitHub](https://github.com/cedar-policy/cedar-go)
5. [Amazon Verified Permissions](https://aws.amazon.com/verified-permissions/)
6. [NIST RBAC Model](https://csrc.nist.gov/projects/role-based-access-control)
7. [Zanzibar: Google's Authorization System](https://research.google/pubs/pub48190/)
8. [AuthZed SpiceDB](https://authzed.com/) - Alternative consideration for future
9. [Cedar Language Reference](https://docs.cedarpolicy.com/policies/syntax-policy.html)

---

## Appendix D: Go Version Requirements

| Solution | Go Version | Notes |
|----------|------------|-------|
| Casbin | Go 1.18+ | Mature, stable |
| OPA | Go 1.20+ | CNCF standard |
| Cedar | Go 1.23+ | Newer requirement |
| Custom | Current | No change needed |

If using Cedar, ensure your Go version is 1.23 or higher:
```bash
go version
# go version go1.23.x darwin/arm64
```

---

## Appendix E: Future Work - Token Storage Security

### Current State: localStorage Concerns

The current frontend implementation (including Alternative 4 examples) stores tokens and profile data in `localStorage`. This approach has known security limitations:

| Risk | Description | Impact |
|------|-------------|--------|
| **XSS Vulnerability** | Any JavaScript on the page can read localStorage | Token theft via XSS attacks |
| **No Expiration** | Data persists until explicitly deleted | Stale tokens remain accessible |
| **Cross-Tab Persistence** | Tokens available to all tabs/windows | Broader attack surface |
| **No HttpOnly Protection** | Cannot be marked HttpOnly like cookies | Always accessible to scripts |

### Recommended Migration Path

**Phase 1: Immediate (Alternative 4 implementation)**
- Continue using localStorage for profile/permissions data (lower sensitivity)
- Document the security tradeoff for development velocity
- Implement strict Content Security Policy (CSP) to mitigate XSS

**Phase 2: Short-term (Post Alternative 4)**
- Migrate access tokens to **HttpOnly Secure cookies** set by backend
- Keep profile data in memory (Pinia store) only, not persisted
- Implement CSRF protection with SameSite cookies

**Phase 3: Long-term**
- Consider Backend-for-Frontend (BFF) pattern for token handling
- Evaluate secure token storage solutions (e.g., browser's Credential Management API)

### Secure Cookie-Based Token Flow

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    Secure Token Storage (Future)                         │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  POST /auth/login                                                        │
│       │                                                                  │
│       ▼                                                                  │
│  ┌────────────────────────────────────────────────────────────────────┐ │
│  │ Backend Response:                                                   │ │
│  │  - Set-Cookie: access_token=xxx; HttpOnly; Secure; SameSite=Strict │ │
│  │  - Set-Cookie: refresh_token=xxx; HttpOnly; Secure; SameSite=Strict│ │
│  │  - Body: { user: {...}, ui_profile: "...", permissions: [...] }    │ │
│  └────────────────────────────────────────────────────────────────────┘ │
│       │                                                                  │
│       ▼                                                                  │
│  ┌────────────────────────────────────────────────────────────────────┐ │
│  │ Frontend:                                                           │ │
│  │  - Store profile/permissions in memory (Pinia store)               │ │
│  │  - Tokens automatically sent via cookies (not accessible to JS)    │ │
│  │  - On refresh: call /auth/profile to restore session               │ │
│  └────────────────────────────────────────────────────────────────────┘ │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

### Backend Changes Required

```go
// Future: Set tokens as HttpOnly cookies instead of response body
func (h *AuthHandler) Login(c *gin.Context) {
    // ... authentication logic ...

    // Set access token as HttpOnly cookie
    c.SetCookie(
        "access_token",
        accessToken,
        3600,           // maxAge in seconds
        "/",            // path
        "",             // domain (use request domain)
        true,           // secure (HTTPS only)
        true,           // httpOnly (not accessible via JS)
    )
    c.SetSameSite(http.SameSiteStrictMode)

    // Set refresh token as HttpOnly cookie
    c.SetCookie(
        "refresh_token",
        refreshToken,
        7*24*3600,      // 7 days
        "/api/v1/auth", // restricted path
        "",
        true,
        true,
    )

    // Return only profile data in response body (no tokens)
    // Tokens are now in HttpOnly cookies, not accessible to JavaScript
    presentation.SendSuccessResponse(c, http.StatusOK, "Login successful", ProfileResponse{
        User:        mapToDTO(user),
        UIProfile:   user.GetUIProfile(),
        Roles:       mapRolesToDTO(user.Roles),
        Permissions: user.GetFlattenedPermissions(),
    })
}
```

### Frontend Changes Required

```typescript
// Future: Memory-only storage, no localStorage for sensitive data
export const useAuthStore = defineStore('auth', {
  state: () => ({
    // Tokens no longer stored - sent automatically via HttpOnly cookies
    user: null as UserProfile | null,
    sessionRestored: false,
  }),

  actions: {
    async login(credentials: LoginCredentials) {
      // Backend sets HttpOnly cookies automatically
      const response = await authApi.login(credentials)

      // Only store profile in memory (not localStorage)
      this.user = response.user
      this.sessionRestored = true
    },

    async restoreSession() {
      if (this.sessionRestored) return

      try {
        // Call profile endpoint - cookies sent automatically
        const profile = await authApi.getProfile()
        this.user = profile
        this.sessionRestored = true
      } catch {
        // No valid session
        this.user = null
      }
    },

    clearSession() {
      this.user = null
      this.sessionRestored = false
      // Backend clears cookies via /auth/logout
    },
  },
})
```

### Impact on Alternative 4

The localStorage usage in Alternative 4's frontend examples is a **known temporary solution**. When implementing Alternative 4:

1. **Proceed with localStorage** for initial implementation (faster delivery)
2. **Add TODO comments** in code marking localStorage usage for future migration
3. **Implement CSP headers** to reduce XSS attack surface
4. **Plan Phase 2** as immediate follow-up work after Alternative 4 ships

```typescript
// Example: Mark for future migration
// TODO: SECURITY - Migrate to HttpOnly cookies (Phase 2)
// See: RBAC_PBAC_ALTERNATIVES_PROPOSAL.md - Appendix E
localStorage.setItem('user_profile', JSON.stringify(user))
```

### Security Comparison

| Storage Method | XSS Safe | CSRF Safe | Persistence | Recommended For |
|----------------|----------|-----------|-------------|-----------------|
| localStorage | ❌ No | ✅ Yes | ✅ Yes | Non-sensitive data only |
| sessionStorage | ❌ No | ✅ Yes | ❌ No | Temporary non-sensitive |
| HttpOnly Cookie | ✅ Yes | ❌ Needs SameSite | ✅ Yes | **Tokens (recommended)** |
| Memory (Pinia) | ✅ Yes | ✅ Yes | ❌ No | **Profile data** |

---

*Document prepared for architecture review. Feedback welcome.*

**Document History:**
- v1.0 (Nov 2025): Initial proposal with Casbin, OPA, Custom options
- v1.1 (Nov 2025): Added Amazon Cedar option, expanded tenant customization details
- v1.2 (Nov 2025): Fixed outbox pattern to use existing `messaging.event_outbox` table; updated PostgreSQL cache to use `user_management.permission_cache`; aligned with existing MAAGI infrastructure
- v1.3 (Nov 2025): Added Appendix E - Future Work for token storage security (localStorage migration to HttpOnly cookies)
- v1.4 (Nov 2025): Applied MAAGI API guidelines - replaced `c.JSON()`, `c.AbortWithStatusJSON()`, and `gin.H{}` with `presentation.SendSuccessResponse()`, `presentation.SendErrorResponse()`, and `presentation.SendErrorResponseWithCode()`
- v1.5 (Nov 2025): Converted all SQL migrations to Goose format with `-- +goose Up`, `-- +goose Down`, and `-- +goose StatementBegin/End` directives
