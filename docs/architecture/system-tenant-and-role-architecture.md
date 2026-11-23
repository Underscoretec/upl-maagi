# MAAGI System Tenant and Role Architecture

## Table of Contents
- [Overview](#overview)
- [System Tenant Architecture](#system-tenant-architecture)
- [Tenant-Role Relationship](#tenant-role-relationship)
- [Current Implementation Analysis](#current-implementation-analysis)
- [Identified Issues](#identified-issues)
- [Recommended Fixes](#recommended-fixes)
- [Implementation Guide](#implementation-guide)

## Overview

MAAGI implements a **two-tier tenant architecture** with a special system tenant that owns platform-level roles and resources. This document details the relationship between tenants and roles, explains the current implementation, and identifies issues with the current user-role assignments.

## System Tenant Architecture

### The Two-Tier Tenant Model

MAAGI distinguishes between two types of tenants:

#### 1. System Tenant (Platform Tenant)
```
ID:   00000000-0000-0000-0000-000000000001
Name: MAAGI System Administration
Slug: maagi-system
Type: System/Platform Tenant
```

**Purpose:**
- Owns platform-level roles that apply across all customer tenants
- Manages system-wide resources and configurations
- Houses MAAGI staff and platform administrators
- Defines shared role templates that can be assigned to users in any tenant

**Characteristics:**
- Fixed UUID (well-known identifier)
- Cannot be deleted or modified by regular operations
- Source of truth for system-level roles
- Contains users who manage the MAAGI platform itself

#### 2. Regular Tenants (Customer Tenants)
```
Example:
ID:   550e8400-e29b-41d4-a716-446655440001
Name: MAAGI Demo Company
Slug: maagi-demo
Type: Customer/Agency Tenant
```

**Purpose:**
- Represents individual customer organizations (real estate agencies)
- Contains organization-specific users and data
- Isolated from other customer tenants
- Can have custom roles in addition to system roles

**Characteristics:**
- Dynamically created during agency onboarding
- Can be suspended, archived, or deleted
- Complete data isolation from other regular tenants
- Users belong to one regular tenant at a time

### Architectural Diagram

```
┌─────────────────────────────────────────────────────────────────────┐
│ System Tenant (00000000-0000-0000-0000-000000000001)               │
│ "MAAGI System Administration"                                       │
├─────────────────────────────────────────────────────────────────────┤
│ OWNS:                                                                │
│ • Platform Administrator role (system category)                     │
│ • System-level permissions                                          │
│ • Shared role templates                                             │
│                                                                      │
│ CONTAINS:                                                            │
│ • MAAGI platform administrators                                     │
│ • System operators                                                  │
│ • Platform support staff                                            │
└─────────────────────────────────────────────────────────────────────┘
                                 │
                                 │ Roles can be assigned to
                                 │ users in any tenant
                                 ▼
┌─────────────────────────────────────────────────────────────────────┐
│ Regular Tenants (Customer Organizations)                            │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│ ┌─────────────────────────────────────────────────────────────────┐ │
│ │ Tenant: MAAGI Demo Company (550e8400-...-446655440001)        │ │
│ │                                                                 │ │
│ │ USERS:                                                          │ │
│ │ • agency@maagi-demo.com → Agency Administrator role           │ │
│ │ • manager@maagi-demo.com → Property Manager role              │ │
│ │ • agent@maagi-demo.com → Real Estate Agent role               │ │
│ │                                                                 │ │
│ │ ROLES (tenant-specific):                                        │ │
│ │ • Custom agency roles                                          │ │
│ │ • Department-specific roles                                    │ │
│ └─────────────────────────────────────────────────────────────────┘ │
│                                                                      │
│ ┌─────────────────────────────────────────────────────────────────┐ │
│ │ Tenant: ABC Real Estate (03fd93de-...-903775c610f2)           │ │
│ │                                                                 │ │
│ │ USERS:                                                          │ │
│ │ • admin@abcrealestate.com → Agency Administrator role         │ │
│ │ • sales@abcrealestate.com → Sales Agent role                  │ │
│ └─────────────────────────────────────────────────────────────────┘ │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘

ISSUE IDENTIFIED:
┌─────────────────────────────────────────────────────────────────────┐
│ ⚠️ CURRENT PROBLEM                                                   │
├─────────────────────────────────────────────────────────────────────┤
│ admin@maagi-demo.com                                                │
│ • User tenant_id: 550e8400-e29b-41d4-a716-446655440001            │
│ • Assigned role: Platform Administrator (system role)              │
│ • Role tenant_id: 00000000-0000-0000-0000-000000000001            │
│                                                                      │
│ INCONSISTENCY:                                                      │
│ User belongs to regular tenant but has system-level role           │
│ Should be either:                                                   │
│ 1. User in system tenant with Platform Administrator role, OR      │
│ 2. User in regular tenant with Agency Administrator role           │
└─────────────────────────────────────────────────────────────────────┘
```

## Tenant-Role Relationship

### Database Schema

#### Users Table
```sql
-- user_management.users
CREATE TABLE user_management.users (
    id UUID PRIMARY KEY,
    email VARCHAR(255) NOT NULL,
    tenant_id UUID NOT NULL,  -- Which organization this user belongs to
    primary_role_id UUID,
    -- ... other fields
);
```

#### Roles Table
```sql
-- user_management.roles
CREATE TABLE user_management.roles (
    id UUID PRIMARY KEY,
    tenant_id UUID,           -- Which tenant OWNS this role definition
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(255) NOT NULL,
    category VARCHAR(50),     -- 'system', 'agency', 'external', 'service'
    is_system_role BOOLEAN,   -- TRUE if owned by system tenant
    ui_profile VARCHAR(50),
    organization_level INT,
    -- ... other fields
    UNIQUE (tenant_id, slug)
);
```

#### User-Role Assignment Junction Table
```sql
-- user_management.user_roles
CREATE TABLE user_management.user_roles (
    user_id UUID NOT NULL REFERENCES user_management.users(id),
    role_id UUID NOT NULL REFERENCES user_management.roles(id),
    assigned_at TIMESTAMP,
    assigned_by UUID,
    PRIMARY KEY (user_id, role_id)
);
```

### Role Categories and Ownership

#### Database Analysis Results

```sql
-- Role Distribution by Category and System Flag
 is_system_role | category | count | tenant_type
----------------+----------+-------+----------------
 TRUE           | system   |     1 | SYSTEM_TENANT   -- Platform Administrator
 TRUE           | agency   |     2 | REGULAR_TENANT  -- Shared agency templates
 FALSE          | agency   |   228 | REGULAR_TENANT  -- Custom agency roles
 FALSE          | agency   |     2 | SYSTEM_TENANT   -- Base templates
 FALSE          | external |   109 | REGULAR_TENANT  -- Custom external roles
```

#### Role Categories Explained

**1. System Category Roles (is_system_role = TRUE, tenant_id = system_tenant)**
```go
Example: Platform Administrator
{
    ID:                 "a0000000-0000-0000-0000-000000000001",
    TenantID:           "00000000-0000-0000-0000-000000000001",
    Name:               "Platform Administrator",
    Slug:               "platform_admin",
    Category:           "system",
    IsSystemRole:       true,
    UIProfile:          "admin_dashboard",
    OrganizationLevel:  1,
}
```

**Purpose:** Platform-level administration across all tenants
**Who Should Have It:** MAAGI staff, platform administrators
**User Tenant:** Should belong to system tenant (00000000-0000-0000-0000-000000000001)

**2. Agency Category Roles (category = 'agency')**
```go
Example: Agency Administrator
{
    ID:                 "a0000000-0000-0000-0000-000000000002",
    TenantID:           "550e8400-e29b-41d4-a716-446655440001",
    Name:               "Agency Administrator",
    Slug:               "agency_admin",
    Category:           "agency",
    IsSystemRole:       false,
    UIProfile:          "agency_dashboard",
    OrganizationLevel:  2,
}
```

**Purpose:** Full administrative access within a single agency/tenant
**Who Should Have It:** Agency owners, agency administrators
**User Tenant:** Should belong to the same regular tenant as the role

**3. External Category Roles (category = 'external')**
```go
Example: Property Owner
{
    ID:                 "...",
    TenantID:           "550e8400-e29b-41d4-a716-446655440001",
    Name:               "Property Owner",
    Slug:               "property_owner",
    Category:           "external",
    UIProfile:          "owner_portal",
    OrganizationLevel:  7,
}
```

**Purpose:** External users (owners, vendors, renters) who interact with the agency
**Who Should Have It:** External stakeholders managed by the agency
**User Tenant:** Should belong to the agency tenant they work with

### User-Role Assignment Rules

#### Correct Assignment Patterns

**Pattern 1: System Administrator**
```
User:
  email: sysadmin@maagi.com
  tenant_id: 00000000-0000-0000-0000-000000000001  ✓ System Tenant

Role:
  name: Platform Administrator
  tenant_id: 00000000-0000-0000-0000-000000000001  ✓ System Tenant
  category: system
  is_system_role: TRUE

Result: ✅ CORRECT - System admin in system tenant with system role
```

**Pattern 2: Agency Administrator**
```
User:
  email: admin@abcrealestate.com
  tenant_id: 550e8400-e29b-41d4-a716-446655440001  ✓ Regular Tenant

Role:
  name: Agency Administrator
  tenant_id: 550e8400-e29b-41d4-a716-446655440001  ✓ Same Tenant
  category: agency
  is_system_role: FALSE

Result: ✅ CORRECT - Agency admin in their tenant with agency role
```

**Pattern 3: External User (Property Owner)**
```
User:
  email: owner@example.com
  tenant_id: 550e8400-e29b-41d4-a716-446655440001  ✓ Agency Tenant

Role:
  name: Property Owner
  tenant_id: 550e8400-e29b-41d4-a716-446655440001  ✓ Same Tenant
  category: external
  is_system_role: FALSE

Result: ✅ CORRECT - External user managed by agency
```

#### Incorrect Assignment Pattern (Current Issue)

**Pattern 4: Regular Tenant User with System Role**
```
User:
  email: admin@maagi-demo.com
  tenant_id: 550e8400-e29b-41d4-a716-446655440001  ❌ Regular Tenant

Role:
  name: Platform Administrator
  tenant_id: 00000000-0000-0000-0000-000000000001  ❌ System Tenant
  category: system
  is_system_role: TRUE

Result: ❌ INCORRECT - Regular tenant user with system-level role
Issue: Semantic mismatch - user appears to be customer but has platform admin rights
```

## Current Implementation Analysis

### Authentication Service Behavior

From `internal/modules/auth/application/services/authentication_service.go:85-103`:

```go
// Fetch tenant/organization information and add to user metadata
if user.GetTenantID() != (domain.ID{}) {
    tenant, err := s.tenantRepo.FindByID(ctx, user.GetTenantID())
    if err == nil && tenant != nil {
        // Initialize metadata if nil
        if user.Metadata == nil {
            user.Metadata = make(domain.JSONMap)
        }
        // Add organization name to metadata for frontend access
        user.Metadata["organization_name"] = tenant.Name
        s.logger.Info("Added organization name to user metadata",
            domain.Field{Key: "organization", Value: tenant.Name},
            domain.Field{Key: "user_id", Value: user.GetID().String()})
    }
}
```

**Behavior:**
- Fetches organization name from the user's `tenant_id`
- For admin@maagi-demo.com: Adds "MAAGI Demo Company" to metadata
- Creates confusion: Platform administrator appearing to belong to a customer organization

### Database State for admin@maagi-demo.com

```sql
-- User Record
SELECT id, email, tenant_id, primary_role_id
FROM user_management.users
WHERE email = 'admin@maagi-demo.com';

Result:
  id:              550e8400-e29b-41d4-a716-446655440300
  email:           admin@maagi-demo.com
  tenant_id:       550e8400-e29b-41d4-a716-446655440001  -- MAAGI Demo Company
  primary_role_id: NULL

-- Role Assignment
SELECT r.name, r.slug, r.tenant_id, r.category, r.is_system_role
FROM user_management.user_roles ur
JOIN user_management.roles r ON ur.role_id = r.id
WHERE ur.user_id = '550e8400-e29b-41d4-a716-446655440300';

Result:
  name:           Platform Administrator
  slug:           platform_admin
  tenant_id:      00000000-0000-0000-0000-000000000001  -- System Tenant
  category:       system
  is_system_role: TRUE

-- Tenant Information
SELECT id, name, slug FROM tenant.organizations
WHERE id IN (
    '550e8400-e29b-41d4-a716-446655440001',
    '00000000-0000-0000-0000-000000000001'
);

Results:
  00000000-0000-0000-0000-000000000001 | MAAGI System Administration
  550e8400-e29b-41d4-a716-446655440001 | MAAGI Demo Company
```

### API Response Analysis

When admin@maagi-demo.com logs in:

```json
{
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440300",
    "email": "admin@maagi-demo.com",
    "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
    "roles": [{
      "id": "a0000000-0000-0000-0000-000000000001",
      "name": "Platform Administrator",
      "slug": "platform_admin",
      "category": "system",
      "tenant_id": "00000000-0000-0000-0000-000000000001",
      "is_system_role": true,
      "ui_profile": "admin_dashboard"
    }],
    "metadata": {
      "organization_name": "MAAGI Demo Company"
    }
  }
}
```

**Confusion Points:**
1. `tenant_id` says user belongs to "MAAGI Demo Company"
2. `organization_name` in metadata confirms "MAAGI Demo Company"
3. But role says "Platform Administrator" from system tenant
4. UI shows "admin_dashboard" which is for system admins

## Identified Issues

### Issue 1: Semantic Confusion

**Problem:** admin@maagi-demo.com presents as belonging to a customer organization but has platform-level administrative rights.

**Impact:**
- Unclear user intent: Is this a platform admin or customer admin?
- Frontend displays customer organization name for platform administrator
- Confusing for new developers understanding the system
- Potential security confusion in permission checks

### Issue 2: Inconsistent Data Model

**Problem:** User's `tenant_id` points to one tenant, but assigned role belongs to a different tenant.

**Expected Pattern:**
- System admins should belong to system tenant
- Customer admins should belong to their customer tenant
- Role tenant ownership should match user tenant ownership (with rare exceptions)

### Issue 3: Missing Agency Administrator Role

**Problem:** There's no clear "Agency Administrator" role for managing MAAGI Demo Company.

**Current State:**
- Platform Administrator role used for demo company admin
- Should have separate "Agency Administrator" role for tenant-level admin

### Issue 4: Potential Permission Scope Confusion

**Problem:** Platform Administrator role may grant cross-tenant access, but user belongs to a specific tenant.

**Questions:**
- Can admin@maagi-demo.com access other tenants' data?
- Is the intent to have a demo account with platform access?
- Should there be role scoping based on user's tenant?

## Recommended Fixes

### Option 1: Move admin@maagi-demo.com to System Tenant (Recommended)

**If admin@maagi-demo.com is meant to be a platform administrator:**

```sql
-- Update user to belong to system tenant
UPDATE user_management.users
SET
    tenant_id = '00000000-0000-0000-0000-000000000001',
    updated_at = NOW()
WHERE email = 'admin@maagi-demo.com';
```

**Result:**
```
User:
  email: admin@maagi-demo.com
  tenant_id: 00000000-0000-0000-0000-000000000001  ✓ System Tenant

Role:
  name: Platform Administrator
  tenant_id: 00000000-0000-0000-0000-000000000001  ✓ System Tenant

Metadata:
  organization_name: "MAAGI System Administration"  ✓ Correct

Status: ✅ Semantically correct - Platform admin in system tenant
```

**Pros:**
- Semantically correct alignment
- Clear indication of platform administrator status
- Consistent with role category and permissions
- Organization name correctly shows "MAAGI System Administration"

**Cons:**
- admin@maagi-demo.com will no longer appear to belong to demo company
- May affect demo scenarios if demo company admin is needed

### Option 2: Create Agency Administrator Role for MAAGI Demo Company

**If admin@maagi-demo.com is meant to manage demo company only:**

```sql
-- Create Agency Administrator role for MAAGI Demo Company
INSERT INTO user_management.roles (
    id, tenant_id, name, slug, description,
    category, ui_profile, organization_level,
    is_system_role, created_at, updated_at
) VALUES (
    'a0000001-0000-0000-0000-000000000001',
    '550e8400-e29b-41d4-a716-446655440001',
    'Agency Administrator',
    'agency_admin',
    'Full administrative access for agency operations and user management',
    'agency',
    'agency_dashboard',
    2,
    FALSE,
    NOW(),
    NOW()
);

-- Remove Platform Administrator role from user
DELETE FROM user_management.user_roles
WHERE user_id = '550e8400-e29b-41d4-a716-446655440300'
  AND role_id = 'a0000000-0000-0000-0000-000000000001';

-- Assign Agency Administrator role
INSERT INTO user_management.user_roles (user_id, role_id, assigned_at)
VALUES (
    '550e8400-e29b-41d4-a716-446655440300',
    'a0000001-0000-0000-0000-000000000001',
    NOW()
);
```

**Result:**
```
User:
  email: admin@maagi-demo.com
  tenant_id: 550e8400-e29b-41d4-a716-446655440001  ✓ Regular Tenant

Role:
  name: Agency Administrator
  tenant_id: 550e8400-e29b-41d4-a716-446655440001  ✓ Same Tenant

Metadata:
  organization_name: "MAAGI Demo Company"  ✓ Correct

Status: ✅ Semantically correct - Agency admin in their tenant
```

**Pros:**
- User correctly positioned as customer admin
- Organization name matches user intent
- Clear tenant boundaries
- Appropriate for demo company administrator

**Cons:**
- Need to define Agency Administrator permissions
- Need to ensure Agency Administrator has sufficient permissions for demos
- May need UI profile adjustment if admin_dashboard is system-specific

### Option 3: Dual Approach (Recommended for Demo Environment)

**Create both system admin and agency admin:**

```sql
-- 1. Create new system admin user
INSERT INTO user_management.users (
    id, tenant_id, email, password_hash,
    first_name, last_name, status,
    preferred_language, created_at, updated_at
) VALUES (
    gen_random_uuid(),
    '00000000-0000-0000-0000-000000000001',
    'sysadmin@maagi.com',
    '$2a$10$...', -- hash for password123
    'System',
    'Administrator',
    'active',
    'en',
    NOW(),
    NOW()
);

-- 2. Assign Platform Administrator role to system admin
INSERT INTO user_management.user_roles (user_id, role_id, assigned_at)
SELECT id, 'a0000000-0000-0000-0000-000000000001', NOW()
FROM user_management.users
WHERE email = 'sysadmin@maagi.com';

-- 3. Change admin@maagi-demo.com to Agency Administrator (Option 2 steps)
```

**Result:**
- `sysadmin@maagi.com`: Platform admin in system tenant
- `admin@maagi-demo.com`: Agency admin in demo company tenant

**Pros:**
- Clear separation of concerns
- Demonstrates both use cases
- Semantically correct for both roles
- Good for documentation and demos

**Cons:**
- Requires creating new user
- Need to document both credentials

## Implementation Guide

### Step 1: Assess Current Usage

Before making changes, determine the intent:

**Questions to Answer:**
1. Is admin@maagi-demo.com used for platform administration demos?
2. Is it used for agency administration demos?
3. Do we need cross-tenant access for this user?
4. Are there dependencies on this user having platform admin rights?

### Step 2: Choose Fix Strategy

Based on answers above:

| Use Case | Recommended Fix |
|----------|-----------------|
| Platform admin demos | Option 1: Move to system tenant |
| Agency admin demos | Option 2: Create agency admin role |
| Both demo scenarios | Option 3: Dual approach |
| Production deployment | Option 2: Agency admin (prevent platform access) |

### Step 3: Execute Database Migration

Create migration script:

```sql
-- File: internal/infrastructure/database/migrations/20251021000001_fix_admin_user_tenant.sql

-- Migration: Fix admin user tenant assignment
-- Purpose: Align user tenant with role semantics
-- Date: 2025-10-21

-- Option 1: Move to system tenant (if platform admin)
UPDATE user_management.users
SET
    tenant_id = '00000000-0000-0000-0000-000000000001',
    updated_at = NOW(),
    updated_by = '00000000-0000-0000-0000-000000000000'
WHERE email = 'admin@maagi-demo.com';

-- Option 2: Create agency admin role and reassign (if agency admin)
-- See Option 2 SQL above

-- Option 3: Create new sysadmin user
-- See Option 3 SQL above
```

### Step 4: Update Seed Data

Update test data generation to follow correct patterns:

```go
// internal/infrastructure/database/seeders/user_seeder.go

func (s *UserSeeder) SeedSystemAdmin() error {
    // System administrator - belongs to system tenant
    systemAdmin := &domain.User{
        Email:      domain.NewEmail("sysadmin@maagi.com"),
        TenantID:   domain.MustParseID("00000000-0000-0000-0000-000000000001"),
        FirstName:  "System",
        LastName:   "Administrator",
        // ... other fields
    }

    // Assign Platform Administrator role
    systemAdminRole := domain.MustParseID("a0000000-0000-0000-0000-000000000001")
    // ... assign role
}

func (s *UserSeeder) SeedAgencyAdmin() error {
    // Agency administrator - belongs to demo company tenant
    agencyAdmin := &domain.User{
        Email:      domain.NewEmail("admin@maagi-demo.com"),
        TenantID:   domain.MustParseID("550e8400-e29b-41d4-a716-446655440001"),
        FirstName:  "Admin",
        LastName:   "User",
        // ... other fields
    }

    // Assign Agency Administrator role
    agencyAdminRole := domain.MustParseID("a0000001-0000-0000-0000-000000000001")
    // ... assign role
}
```

### Step 5: Update Documentation

Update the following files:
- `CLAUDE.md`: Add section on system tenant vs regular tenant
- `docs/architecture/multi-tenancy-architecture.md`: Reference this document
- `README.md`: Update test credentials section

### Step 6: Update Frontend

If UI shows organization name based on user tenant:

```typescript
// frontend/maagi-ui/src/stores/tenant.ts

// Current behavior: Shows user's tenant name
const displayOrganization = computed(() => {
  if (user.tenant_id === SYSTEM_TENANT_ID) {
    return 'MAAGI System Administration'
  }
  return tenantStore.tenantName
})

// Define system tenant constant
const SYSTEM_TENANT_ID = '00000000-0000-0000-0000-000000000001'
```

### Step 7: Add Validation

Add runtime validation to prevent future misconfigurations:

```go
// internal/modules/auth/domain/user_role_validator.go

func ValidateUserRoleAssignment(user *User, role *Role) error {
    // System roles should only be assigned to system tenant users
    if role.IsSystemRole && user.TenantID != SYSTEM_TENANT_ID {
        return fmt.Errorf(
            "system role '%s' cannot be assigned to user in regular tenant '%s'",
            role.Name,
            user.TenantID,
        )
    }

    // Regular tenant roles should match user's tenant
    if !role.IsSystemRole && role.TenantID != user.TenantID {
        return fmt.Errorf(
            "role from tenant '%s' cannot be assigned to user from different tenant '%s'",
            role.TenantID,
            user.TenantID,
        )
    }

    return nil
}
```

### Step 8: Test Changes

```bash
# 1. Run database migration
podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db < migration_file.sql

# 2. Test login with updated user
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@maagi-demo.com","password":"password123"}'

# 3. Verify organization name in response
# Should show correct tenant based on chosen option

# 4. Run integration tests
make test-integration

# 5. Run E2E tests
cd frontend/maagi-ui && npm run test:e2e
```

## Conclusion

The current assignment of admin@maagi-demo.com (belonging to regular tenant) with Platform Administrator role (from system tenant) creates semantic confusion and violates the principle of tenant-role alignment.

**Recommendation:** Implement **Option 3 (Dual Approach)** for demo environment:
1. Move admin@maagi-demo.com to system tenant with Platform Administrator role
2. Create agency@maagi-demo.com for demo company with Agency Administrator role
3. Add validation to prevent future misconfigurations

This provides clear examples of both patterns while maintaining semantic correctness.
