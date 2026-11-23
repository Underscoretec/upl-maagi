# Unified Role System Proposal for MAAGI

**Date**: 2025-09-09  
**Status**: 🚧 PROPOSAL  
**Priority**: HIGH  
**Impact**: Breaking Change (with migration path)

## 📋 Executive Summary

This proposal recommends unifying the current dual system of `user_type` and `roles` into a single, flexible role-based system that supports complex organizational structures including property management agencies with multiple internal departments and roles.

## 🔴 Current Problems

1. **Redundancy**: Both `user_type` and `roles` serve similar purposes
2. **Inflexibility**: `user_type` is hardcoded in database constraints
3. **Confusion**: Developers unclear when to use which system
4. **Limited Scalability**: Can't easily add new agency internal roles
5. **Maintenance Overhead**: Two systems to maintain and synchronize

## ✅ Proposed Solution

### Single Role System with Hierarchical Structure

```typescript
interface UnifiedRole {
  id: string;
  name: string;                    // Display name
  slug: string;                     // Unique identifier
  category: RoleCategory;           // Replaces user_type
  ui_profile: UIProfile;            // Determines which UI to show
  organization_level: OrgLevel;     // Where this role sits in hierarchy
  permissions: Permission[];        // Granular permissions
  parent_role?: string;            // For role inheritance
  is_system_role: boolean;         // Protected from deletion
  metadata: {
    department?: string;           // For agency internal organization
    can_manage_roles?: string[];   // Which roles this role can assign
    max_properties?: number;       // Business rule constraints
  };
}

enum RoleCategory {
  SYSTEM = 'system',               // Platform administration
  AGENCY = 'agency',               // Agency internal roles
  EXTERNAL = 'external',           // Property owners, tenants
  SERVICE = 'service'              // Vendors, contractors
}

enum UIProfile {
  ADMIN_DASHBOARD = 'admin_dashboard',
  AGENCY_DASHBOARD = 'agency_dashboard',
  FINANCIAL_DASHBOARD = 'financial_dashboard',
  PROPERTY_DASHBOARD = 'property_dashboard',
  OWNER_PORTAL = 'owner_portal',
  RENTER_PORTAL = 'renter_portal',  // Changed from tenant_portal
  VENDOR_PORTAL = 'vendor_portal'
}

enum OrgLevel {
  PLATFORM = 0,      // System-wide
  ORGANIZATION = 1,  // Agency level
  DEPARTMENT = 2,    // Department within agency
  INDIVIDUAL = 3     // Individual contributor
}
```

## 🏢 Comprehensive Role Structure

### System Roles (Platform Level)

| Role | Slug | Category | UI Profile | Description |
|------|------|----------|------------|-------------|
| **System Administrator** | `system_admin` | SYSTEM | ADMIN_DASHBOARD | Full platform control |
| **Platform Support** | `platform_support` | SYSTEM | ADMIN_DASHBOARD | Customer support access |
| **Platform Auditor** | `platform_auditor` | SYSTEM | ADMIN_DASHBOARD | Read-only audit access |

### Agency Roles (Organization Level)

#### Executive & Management Roles

| Role | Slug | Category | UI Profile | Department | Description |
|------|------|----------|------------|------------|-------------|
| **Agency Owner** | `agency_owner` | AGENCY | AGENCY_DASHBOARD | Executive | Strategic oversight, full agency control |
| **Agency Administrator** | `agency_admin` | AGENCY | AGENCY_DASHBOARD | Administration | Operational management, user management |
| **Operations Director** | `operations_director` | AGENCY | AGENCY_DASHBOARD | Operations | Oversees all operational departments |

#### Operational Department Roles

| Role | Slug | Category | UI Profile | Department | Description |
|------|------|----------|------------|------------|-------------|
| **Property Manager** | `property_manager` | AGENCY | PROPERTY_DASHBOARD | Property Management | Manages properties and tenant relations |
| **Assistant Property Manager** | `assistant_property_manager` | AGENCY | PROPERTY_DASHBOARD | Property Management | Assists with property operations |
| **Leasing Agent** | `leasing_agent` | AGENCY | PROPERTY_DASHBOARD | Sales & Leasing | Handles new leases and showings |
| **Leasing Coordinator** | `leasing_coordinator` | AGENCY | PROPERTY_DASHBOARD | Sales & Leasing | Coordinates leasing activities |

#### Financial Department Roles

| Role | Slug | Category | UI Profile | Department | Description |
|------|------|----------|------------|------------|-------------|
| **Finance Manager** | `finance_manager` | AGENCY | FINANCIAL_DASHBOARD | Finance | Oversees all financial operations |
| **Accountant** | `accountant` | AGENCY | FINANCIAL_DASHBOARD | Finance | Handles bookkeeping and reports |
| **Billing Specialist** | `billing_specialist` | AGENCY | FINANCIAL_DASHBOARD | Finance | Manages rent collection and invoicing |
| **Payroll Administrator** | `payroll_admin` | AGENCY | FINANCIAL_DASHBOARD | Finance | Handles payroll and commissions |

#### Maintenance Department Roles

| Role | Slug | Category | UI Profile | Department | Description |
|------|------|----------|------------|------------|-------------|
| **Works Manager** | `works_manager` | AGENCY | PROPERTY_DASHBOARD | Maintenance | Oversees all maintenance operations |
| **Maintenance Supervisor** | `maintenance_supervisor` | AGENCY | PROPERTY_DASHBOARD | Maintenance | Supervises maintenance team |
| **Maintenance Technician** | `maintenance_tech` | AGENCY | PROPERTY_DASHBOARD | Maintenance | Performs maintenance tasks |
| **Vendor Coordinator** | `vendor_coordinator` | AGENCY | PROPERTY_DASHBOARD | Maintenance | Manages external contractors |

#### Legal & Compliance Department Roles

| Role | Slug | Category | UI Profile | Department | Description |
|------|------|----------|------------|------------|-------------|
| **Legal Manager** | `legal_manager` | AGENCY | AGENCY_DASHBOARD | Legal | Oversees legal matters |
| **Legal Assistant** | `legal_assistant` | AGENCY | AGENCY_DASHBOARD | Legal | Handles contracts and compliance |
| **Compliance Officer** | `compliance_officer` | AGENCY | AGENCY_DASHBOARD | Legal | Ensures regulatory compliance |
| **Eviction Specialist** | `eviction_specialist` | AGENCY | AGENCY_DASHBOARD | Legal | Manages eviction proceedings |

#### Customer Service Department Roles

| Role | Slug | Category | UI Profile | Department | Description |
|------|------|----------|------------|------------|-------------|
| **Customer Service Manager** | `cs_manager` | AGENCY | AGENCY_DASHBOARD | Customer Service | Oversees customer relations |
| **Customer Service Rep** | `cs_rep` | AGENCY | AGENCY_DASHBOARD | Customer Service | Handles tenant inquiries |
| **Community Manager** | `community_manager` | AGENCY | PROPERTY_DASHBOARD | Customer Service | Manages tenant community |

#### Marketing Department Roles

| Role | Slug | Category | UI Profile | Department | Description |
|------|------|----------|------------|------------|-------------|
| **Marketing Manager** | `marketing_manager` | AGENCY | AGENCY_DASHBOARD | Marketing | Oversees marketing efforts |
| **Marketing Coordinator** | `marketing_coordinator` | AGENCY | AGENCY_DASHBOARD | Marketing | Coordinates marketing campaigns |
| **Social Media Manager** | `social_media_manager` | AGENCY | AGENCY_DASHBOARD | Marketing | Manages online presence |

### External Roles

| Role | Slug | Category | UI Profile | Description |
|------|------|----------|------------|-------------|
| **Property Owner** | `property_owner` | EXTERNAL | OWNER_PORTAL | Individual property owner |
| **Property Owner Representative** | `owner_rep` | EXTERNAL | OWNER_PORTAL | Authorized representative |
| **Renter** | `renter` | EXTERNAL | RENTER_PORTAL | Residential renter |
| **Commercial Renter** | `commercial_renter` | EXTERNAL | RENTER_PORTAL | Business renter |
| **Prospective Renter** | `renter_applicant` | EXTERNAL | RENTER_PORTAL | Rental applicant |

### Service Provider Roles

| Role | Slug | Category | UI Profile | Description |
|------|------|----------|------------|-------------|
| **Approved Vendor** | `approved_vendor` | SERVICE | VENDOR_PORTAL | Authorized service provider |
| **Contractor** | `contractor` | SERVICE | VENDOR_PORTAL | Independent contractor |
| **Inspector** | `inspector` | SERVICE | VENDOR_PORTAL | Property inspector |

## 🔐 Permission Matrix by Department

### Property Management Department Permissions

| Permission | Property Manager | Assistant PM | Leasing Agent | Leasing Coordinator |
|------------|-----------------|--------------|---------------|---------------------|
| **Properties** |
| Create Property | ✅ | ❌ | ❌ | ❌ |
| Edit Property | ✅ | ✅ | ❌ | ❌ |
| Delete Property | ✅ | ❌ | ❌ | ❌ |
| View Property | ✅ | ✅ | ✅ | ✅ |
| **Property Owners (Client Management)** |
| Add Property Owner | ✅ | ❌ | ❌ | ❌ |
| Remove Property Owner | ✅ | ❌ | ❌ | ❌ |
| Edit Property Owner | ✅ | ✅ | ❌ | ❌ |
| View Property Owners | ✅ | ✅ | ✅ | ✅ |
| Assign Property to Owner | ✅ | ✅ | ❌ | ❌ |
| Remove Property from Owner | ✅ | ✅ | ❌ | ❌ |
| Send Owner Reports | ✅ | ✅ | ❌ | ❌ |
| **Renters & Applications** |
| Screen Applicants | ✅ | ✅ | ✅ | ✅ |
| Approve Applications | ✅ | ❌ | ❌ | ❌ |
| Create Lease | ✅ | ✅ | ✅ | ❌ |
| Create Renter Directly | ✅ | ✅ | ❌ | ❌ |
| Assign Property to Renter | ✅ | ✅ | ❌ | ❌ |
| Remove Property from Renter | ✅ | ✅ | ❌ | ❌ |
| View All Renters | ✅ | ✅ | ✅ | ✅ |
| Edit Renter Information | ✅ | ✅ | ❌ | ❌ |
| Deactivate Renter | ✅ | ❌ | ❌ | ❌ |
| Terminate Lease | ✅ | ❌ | ❌ | ❌ |
| **Maintenance** |
| Create Work Order | ✅ | ✅ | ✅ | ✅ |
| Approve Work Order | ✅ | ✅ | ❌ | ❌ |
| Assign Vendor | ✅ | ✅ | ❌ | ❌ |

### Financial Department Permissions

| Permission | Finance Manager | Accountant | Billing Specialist | Payroll Admin |
|------------|----------------|------------|-------------------|---------------|
| **Payments** |
| Process Payments | ✅ | ✅ | ✅ | ❌ |
| Issue Refunds | ✅ | ✅ | ❌ | ❌ |
| Manage Deposits | ✅ | ✅ | ✅ | ❌ |
| **Reporting** |
| Generate Financial Reports | ✅ | ✅ | ❌ | ❌ |
| View Financial Reports | ✅ | ✅ | ✅ | ✅ |
| Export Financial Data | ✅ | ✅ | ❌ | ❌ |
| **Payroll** |
| Process Payroll | ✅ | ❌ | ❌ | ✅ |
| Manage Commissions | ✅ | ❌ | ❌ | ✅ |
| View Payroll | ✅ | ✅ | ❌ | ✅ |

### Maintenance Department Permissions

| Permission | Works Manager | Maintenance Supervisor | Maintenance Tech | Vendor Coordinator |
|------------|--------------|----------------------|-----------------|-------------------|
| **Work Orders** |
| Create Work Order | ✅ | ✅ | ✅ | ✅ |
| Assign Work Order | ✅ | ✅ | ❌ | ✅ |
| Complete Work Order | ✅ | ✅ | ✅ | ❌ |
| **Vendors** |
| Approve Vendors | ✅ | ❌ | ❌ | ✅ |
| Assign to Vendor | ✅ | ✅ | ❌ | ✅ |
| Review Vendor Work | ✅ | ✅ | ❌ | ✅ |
| **Inspections** |
| Schedule Inspection | ✅ | ✅ | ❌ | ✅ |
| Perform Inspection | ✅ | ✅ | ✅ | ❌ |
| Approve Inspection | ✅ | ✅ | ❌ | ❌ |

### Legal Department Permissions

| Permission | Legal Manager | Legal Assistant | Compliance Officer | Eviction Specialist |
|------------|--------------|-----------------|-------------------|-------------------|
| **Contracts** |
| Draft Contracts | ✅ | ✅ | ❌ | ❌ |
| Review Contracts | ✅ | ✅ | ✅ | ❌ |
| Approve Contracts | ✅ | ❌ | ❌ | ❌ |
| **Compliance** |
| Audit Compliance | ✅ | ❌ | ✅ | ❌ |
| Update Policies | ✅ | ❌ | ✅ | ❌ |
| File Reports | ✅ | ✅ | ✅ | ❌ |
| **Legal Actions** |
| Initiate Eviction | ✅ | ❌ | ❌ | ✅ |
| Manage Eviction | ✅ | ✅ | ❌ | ✅ |
| Court Filings | ✅ | ✅ | ❌ | ✅ |

## 🔗 Role Hierarchy System

### How Role Hierarchy Works

The role hierarchy system enables permission inheritance and organizational structure modeling through parent-child relationships between roles. This creates a tree structure where:

1. **Permission Inheritance**: Child roles automatically inherit all permissions from their parent roles
2. **Override Capability**: Child roles can have additional permissions or explicitly deny inherited permissions
3. **Organizational Modeling**: Reflects real-world reporting structures
4. **Delegation Control**: Parent roles can manage child roles

### Hierarchy Structure

```mermaid
graph TD
    AO[Agency Owner] --> AD[Agency Administrator]
    AD --> OD[Operations Director]
    AD --> FM[Finance Manager]
    AD --> LM[Legal Manager]
    AD --> MM[Marketing Manager]
    
    OD --> PM[Property Manager]
    OD --> WM[Works Manager]
    OD --> CSM[Customer Service Manager]
    
    PM --> APM[Assistant Property Manager]
    PM --> LA[Leasing Agent]
    PM --> LC[Leasing Coordinator]
    
    FM --> ACC[Accountant]
    FM --> BS[Billing Specialist]
    FM --> PA[Payroll Administrator]
    
    WM --> MS[Maintenance Supervisor]
    MS --> MT[Maintenance Technician]
    WM --> VC[Vendor Coordinator]
    
    LM --> LAS[Legal Assistant]
    LM --> CO[Compliance Officer]
    LM --> ES[Eviction Specialist]
    
    CSM --> CSR[Customer Service Rep]
    CSM --> CM[Community Manager]
    
    MM --> MC[Marketing Coordinator]
    MM --> SMM[Social Media Manager]
```

### Permission Inheritance Rules

#### 1. **Automatic Inheritance**
```typescript
// Example: Property Manager inherits from Operations Director
const propertyManagerPermissions = [
  ...operationsDirectorPermissions,  // All parent permissions
  'properties.create',                // Additional specific permissions
  'leases.approve',
  'renters.manage'
];
```

#### 2. **Explicit Denial**
```typescript
// Example: Assistant Property Manager cannot delete properties
const assistantPMPermissions = [
  ...propertyManagerPermissions.filter(p => p !== 'properties.delete'),
  { permission: 'properties.delete', denied: true }  // Explicit denial
];
```

#### 3. **Scope Limitation**
```typescript
interface RolePermission {
  permission: string;
  scope?: {
    type: 'own' | 'department' | 'organization';
    filters?: Record<string, any>;
  };
  denied?: boolean;
}

// Example: Leasing Agent can only edit their own listings
const leasingAgentPermissions = [
  {
    permission: 'listings.edit',
    scope: {
      type: 'own',
      filters: { created_by: '${user.id}' }
    }
  }
];
```

### Hierarchy Implementation

```sql
-- Role hierarchy with metadata
CREATE TABLE user_management.role_hierarchy (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  parent_role_id UUID REFERENCES user_management.roles(id) ON DELETE CASCADE,
  child_role_id UUID REFERENCES user_management.roles(id) ON DELETE CASCADE,
  inherit_permissions BOOLEAN DEFAULT true,
  permission_overrides JSONB DEFAULT '[]',  -- Specific overrides
  can_manage_child BOOLEAN DEFAULT true,     -- Can parent manage this child role
  max_delegation_depth INTEGER DEFAULT 3,    -- How deep can delegation go
  created_at TIMESTAMP DEFAULT NOW(),
  created_by UUID,
  UNIQUE(parent_role_id, child_role_id)
);

-- Function to get all permissions for a role (including inherited)
CREATE OR REPLACE FUNCTION get_effective_permissions(role_id UUID)
RETURNS TABLE (permission_id UUID, permission_slug VARCHAR, inherited BOOLEAN, denied BOOLEAN)
AS $$
BEGIN
  RETURN QUERY
  WITH RECURSIVE role_tree AS (
    -- Base case: the role itself
    SELECT r.id, r.parent_role_id, 0 as depth
    FROM user_management.roles r
    WHERE r.id = role_id
    
    UNION ALL
    
    -- Recursive case: parent roles
    SELECT r.id, r.parent_role_id, rt.depth + 1
    FROM user_management.roles r
    INNER JOIN role_tree rt ON r.id = rt.parent_role_id
    WHERE rt.depth < 10  -- Prevent infinite recursion
  )
  SELECT DISTINCT
    p.id,
    p.slug,
    (rt.depth > 0) as inherited,
    COALESCE(rp.denied, false) as denied
  FROM role_tree rt
  JOIN user_management.role_permissions rp ON rp.role_id = rt.id
  JOIN user_management.permissions p ON p.id = rp.permission_id
  WHERE NOT EXISTS (
    -- Check for explicit denial in child roles
    SELECT 1
    FROM user_management.role_permissions rp2
    WHERE rp2.role_id = role_id
    AND rp2.permission_id = p.id
    AND rp2.denied = true
  )
  ORDER BY inherited, p.slug;
END;
$$ LANGUAGE plpgsql;
```

### Role Assignment Rules

#### 1. **Delegation Constraints**
```typescript
interface RoleDelegation {
  canAssignRoles: string[];      // Which roles this role can assign
  canRevokeRoles: string[];       // Which roles this role can revoke
  maxDelegationDepth: number;    // How many levels down they can delegate
  requiresApproval?: string;      // Higher role needed for approval
}

// Example: Property Manager can assign certain roles
const propertyManagerDelegation: RoleDelegation = {
  canAssignRoles: [
    'assistant_property_manager',
    'leasing_agent',
    'leasing_coordinator'
  ],
  canRevokeRoles: [
    'assistant_property_manager',
    'leasing_agent',
    'leasing_coordinator'
  ],
  maxDelegationDepth: 1,
  requiresApproval: 'operations_director'  // For sensitive role changes
};
```

#### 2. **Automatic Role Assignment**
```typescript
// When creating a new user in a department
const assignDefaultRole = async (user: User, department: string) => {
  const defaultRoles = {
    'property_management': 'leasing_agent',
    'finance': 'billing_specialist',
    'maintenance': 'maintenance_tech',
    'customer_service': 'cs_rep'
  };
  
  if (defaultRoles[department]) {
    await assignRole(user.id, defaultRoles[department]);
  }
};
```

### Hierarchy Validation Rules

1. **No Circular Dependencies**: A role cannot be its own parent
2. **Maximum Depth**: Hierarchy limited to 10 levels to prevent complexity
3. **Single Parent**: Each role has at most one direct parent
4. **Department Consistency**: Roles should generally stay within their department hierarchy
5. **Cross-Department Permissions**: Require explicit assignment, not inheritance

### Benefits of Role Hierarchy

1. **Simplified Management**: Assign a parent role to automatically grant all subordinate permissions
2. **Organizational Alignment**: Mirrors real-world agency structure
3. **Scalability**: Easy to add new roles at any level
4. **Flexibility**: Override inheritance where needed
5. **Audit Trail**: Clear permission lineage
6. **Delegation Control**: Managers can only assign roles they oversee

## 🔄 Migration Strategy

### Phase 1: Database Schema Updates (Week 1)

```sql
-- Add new columns to roles table
ALTER TABLE user_management.roles ADD COLUMN IF NOT EXISTS 
  category VARCHAR(50) DEFAULT 'agency',
  ui_profile VARCHAR(50) DEFAULT 'agency_dashboard',
  organization_level INTEGER DEFAULT 1,
  parent_role_id UUID REFERENCES user_management.roles(id),
  department VARCHAR(100),
  metadata JSONB DEFAULT '{}';

-- Create role hierarchy table
CREATE TABLE IF NOT EXISTS user_management.role_hierarchy (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  parent_role_id UUID REFERENCES user_management.roles(id),
  child_role_id UUID REFERENCES user_management.roles(id),
  inherit_permissions BOOLEAN DEFAULT true,
  created_at TIMESTAMP DEFAULT NOW(),
  UNIQUE(parent_role_id, child_role_id)
);

-- Create department table
CREATE TABLE IF NOT EXISTS user_management.departments (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id UUID NOT NULL,
  name VARCHAR(100) NOT NULL,
  slug VARCHAR(100) NOT NULL,
  description TEXT,
  manager_role_id UUID REFERENCES user_management.roles(id),
  created_at TIMESTAMP DEFAULT NOW(),
  UNIQUE(tenant_id, slug)
);
```

### Phase 2: Data Migration (Week 1)

```sql
-- Migrate existing user_types to roles
UPDATE user_management.users u
SET role_id = (
  CASE u.user_type
    WHEN 'system_admin' THEN (SELECT id FROM roles WHERE slug = 'system_admin')
    WHEN 'agency_admin' THEN (SELECT id FROM roles WHERE slug = 'agency_admin')
    WHEN 'property_manager' THEN (SELECT id FROM roles WHERE slug = 'property_manager')
    WHEN 'finance_manager' THEN (SELECT id FROM roles WHERE slug = 'finance_manager')
    WHEN 'owner' THEN (SELECT id FROM roles WHERE slug = 'property_owner')
    WHEN 'tenant' THEN (SELECT id FROM roles WHERE slug = 'renter')  -- Map old tenant to renter
    WHEN 'renter' THEN (SELECT id FROM roles WHERE slug = 'renter')
    WHEN 'agent' THEN (SELECT id FROM roles WHERE slug = 'leasing_agent')
  END
)
WHERE u.role_id IS NULL;
```

### Phase 3: Application Code Updates (Week 2-3)

#### Backend Changes:
```go
// User domain model update
type User struct {
    ID         uuid.UUID
    TenantID   uuid.UUID
    Email      string
    // Remove: UserType string
    Roles      []Role      // Support multiple roles
    PrimaryRole *Role      // Main role for UI determination
    Department *Department // Optional department assignment
}

// Role domain model enhancement
type Role struct {
    ID               uuid.UUID
    Name             string
    Slug             string
    Category         RoleCategory
    UIProfile        UIProfile
    OrganizationLevel int
    ParentRole       *Role
    Department       string
    Permissions      []Permission
    Metadata         map[string]interface{}
}
```

#### Frontend Changes:
```typescript
// Update auth store
interface User {
  id: string;
  email: string;
  // Remove: userType: string;
  roles: Role[];
  primaryRole: Role;
  department?: Department;
}

// Update navigation detection
const getUserUIProfile = (user: User): UIProfile => {
  return user.primaryRole.uiProfile;
};

// Update permission checks
const hasPermission = (user: User, permission: string): boolean => {
  return user.roles.some(role => 
    role.permissions.some(p => p.slug === permission)
  );
};
```

### Phase 4: UI Updates (Week 3-4)

```vue
<!-- Update NewFinalSidebar.vue -->
<script setup lang="ts">
// Replace user_type checks with role-based UI profile
const uiProfile = computed(() => {
  const user = authStore.user;
  return user?.primaryRole?.uiProfile || 'renter_portal';
});

// Update navigation selection
const navigationComponent = computed(() => {
  switch (uiProfile.value) {
    case 'admin_dashboard':
      return SystemAdminNavigation;
    case 'agency_dashboard':
      return AgencyDashboardNavigation;
    case 'financial_dashboard':
      return FinancialDashboardNavigation;
    case 'property_dashboard':
      return PropertyDashboardNavigation;
    case 'owner_portal':
      return OwnerPortalNavigation;
    case 'renter_portal':
      return RenterPortalNavigation;
    default:
      return DefaultNavigation;
  }
});
</script>
```

### Phase 5: Deprecation (Week 5-6)

```sql
-- After verification, remove user_type column
ALTER TABLE user_management.users 
  DROP COLUMN IF EXISTS user_type;

-- Remove user_type check constraint
ALTER TABLE user_management.users 
  DROP CONSTRAINT IF EXISTS users_user_type_check;
```

## 📊 Benefits of Unified System

### 1. **Flexibility**
- Add new roles without database migrations
- Create custom roles per agency
- Support role combinations

### 2. **Scalability**
- Agencies can define their own internal structure
- Support for unlimited departments
- Role hierarchy with inheritance

### 3. **Clarity**
- Single source of truth for access control
- Clear permission model
- Consistent API

### 4. **Maintenance**
- One system to maintain
- Easier debugging
- Simplified documentation

### 5. **Business Alignment**
- Matches real-world agency structures
- Supports complex organizations
- Enables granular access control

## 🎯 Success Metrics

| Metric | Current | Target | Measurement |
|--------|---------|--------|-------------|
| Code Complexity | 2 systems | 1 system | Lines of code |
| Role Creation Time | DB migration | < 1 minute | Time to add role |
| Permission Checks | 2 lookups | 1 lookup | Query count |
| Developer Confusion | High | Low | Support tickets |
| Customization | Limited | Unlimited | Roles per agency |

## 🚀 Implementation Timeline

```mermaid
gantt
    title Unified Role System Implementation
    dateFormat  YYYY-MM-DD
    section Phase 1
    Database Schema Updates    :2025-01-15, 5d
    section Phase 2
    Data Migration Scripts     :2025-01-20, 5d
    section Phase 3
    Backend Code Updates       :2025-01-25, 10d
    section Phase 4
    Frontend Updates          :2025-02-05, 10d
    section Phase 5
    Testing & Validation      :2025-02-15, 5d
    Deprecation & Cleanup     :2025-02-20, 5d
```

## 🔒 Security Considerations

1. **Role Assignment Restrictions**
   - Only agency_admin and agency_owner can create/modify roles
   - Roles can only assign roles at their level or below
   - System roles protected from modification

2. **Permission Inheritance**
   - Child roles inherit parent permissions by default
   - Explicit permission denial overrides inheritance
   - Audit trail for all permission changes

3. **Multi-Tenant Isolation**
   - Roles scoped to tenant_id (organization ID)
   - No cross-tenant role sharing
   - System roles excluded from tenant scope
   - Note: tenant_id refers to the organization, not individual renters

## 🏠 Prospective Renter Management

### Application Lifecycle

Prospective renters follow a structured onboarding process that moves them through different states before becoming actual system users:

#### 1. **Applicant Status** (No User Account)
```typescript
interface RentalApplication {
  id: string;
  tenantId: string;        // Organization ID (agency scope)
  propertyId: string;
  applicantInfo: {
    fullName: string;
    email: string;
    phone: string;
    currentAddress: string;
    employmentInfo: EmploymentInfo;
    references: Reference[];
  };
  status: 'submitted' | 'under_review' | 'approved' | 'rejected' | 'waitlisted';
  screeningResults?: {
    creditScore: number;
    backgroundCheck: 'pending' | 'clear' | 'flagged';
    incomeVerification: boolean;
    references: 'good' | 'fair' | 'poor';
  };
  submittedAt: Date;
  reviewedBy?: string; // User ID who reviewed
  createdBy?: string;  // If created by agency staff
  applicationType: 'self_submitted' | 'staff_created' | 'owner_referred';
}
```

#### 2. **Screening Process** 
Applications are managed by agency staff with appropriate permissions:

| Role | Can Review | Can Approve | Can Screen | Can Interview |
|------|-----------|-------------|------------|---------------|
| **Agency Admin** | ✅ | ✅ | ✅ | ✅ |
| **Property Manager** | ✅ | ✅ | ✅ | ✅ |
| **Leasing Agent** | ✅ | ❌ | ✅ | ✅ |
| **Leasing Coordinator** | ✅ | ❌ | ❌ | ✅ |

#### 3. **Approval & Account Creation**
Once approved, the system creates a user account:

```typescript
// Automatic account creation workflow
const createRenterAccount = async (application: RentalApplication) => {
  // Check if renter already exists by email
  const existingUser = await findUserByEmail(application.applicantInfo.email, application.tenantId);
  
  if (existingUser && existingUser.roles.includes('renter')) {
    // Existing renter - just create lease relationship
    await createLease({
      renterId: existingUser.id,
      propertyId: application.propertyId,
      status: 'pending_signature',
      tenantId: application.tenantId
    });
    
    await notifyExistingRenter(existingUser.id, application.propertyId);
    return existingUser;
  }

  // Create new user account
  const newUser = await createUser({
    email: application.applicantInfo.email,
    fullName: application.applicantInfo.fullName,
    phone: application.applicantInfo.phone,
    tenantId: application.tenantId, // Organization ID (agency)
    status: 'pending_verification'
  });

  // Assign renter role
  await assignRole(newUser.id, 'renter', {
    assignedBy: application.reviewedBy,
    reason: 'approved_application',
    applicationId: application.id
  });

  // Create lease record
  await createLease({
    renterId: newUser.id,
    propertyId: application.propertyId,
    status: 'pending_signature',
    tenantId: application.tenantId
  });

  // Send welcome email with login credentials
  await sendWelcomeEmail(newUser);
  return newUser;
};
```

### Alternative Renter Creation Methods

#### Method 1: Direct Renter Creation by Agency Staff
```typescript
const createRenterDirectly = async (renterData: CreateRenterRequest) => {
  // Validate permissions
  await validatePermission(getCurrentUserId(), 'renters:create');
  
  // Check if renter already exists
  const existingUser = await findUserByEmail(renterData.email, getCurrentTenantId());
  
  if (existingUser) {
    // Add renter role if not already assigned
    if (!existingUser.roles.includes('renter')) {
      await assignRole(existingUser.id, 'renter', {
        assignedBy: getCurrentUserId(),
        reason: 'staff_assignment'
      });
    }
    return existingUser;
  }

  // Create new renter account
  const newRenter = await createUser({
    ...renterData,
    tenantId: getCurrentTenantId(),
    status: 'active' // Staff-created users are immediately active
  });

  await assignRole(newRenter.id, 'renter', {
    assignedBy: getCurrentUserId(),
    reason: 'direct_creation'
  });

  return newRenter;
};
```

#### Method 2: Property Owner Creating Renters
```typescript
const createRenterByOwner = async (renterData: CreateRenterRequest, propertyId: string) => {
  // Validate property owner has permission for this property
  await validatePropertyOwnership(getCurrentUserId(), propertyId);
  
  // Get the managing agency's tenant ID
  const property = await getProperty(propertyId);
  const managingAgencyId = property.managedBy; // Agency tenant ID
  
  // Check if renter exists in the agency system
  const existingRenter = await findUserByEmail(renterData.email, managingAgencyId);
  
  if (existingRenter && existingRenter.roles.includes('renter')) {
    // Existing renter - create lease relationship
    await createLease({
      renterId: existingRenter.id,
      propertyId: propertyId,
      status: 'pending_signature',
      tenantId: managingAgencyId,
      requestedBy: getCurrentUserId(), // Property owner
      requestedByType: 'property_owner'
    });
    return existingRenter;
  }

  // Create new renter in the agency's system
  const newRenter = await createUser({
    ...renterData,
    tenantId: managingAgencyId, // Renter belongs to agency, not owner
    status: 'pending_verification',
    createdBy: getCurrentUserId(),
    createdByType: 'property_owner'
  });

  await assignRole(newRenter.id, 'renter', {
    assignedBy: getCurrentUserId(),
    reason: 'owner_referral'
  });

  return newRenter;
};
```

### Multi-Property Renter Management

#### Renter-Property Relationships
Renters can be assigned to multiple properties with individual lease agreements for each:

```typescript
interface RenterPropertyRelationship {
  renterId: string;
  propertyId: string;
  tenantId: string;      // Agency managing this property
  leaseId: string;       // Individual lease for this property
  status: 'active' | 'pending' | 'terminated' | 'suspended';
  startDate: Date;
  endDate?: Date;
  rentAmount: number;
  paymentSchedule: 'monthly' | 'quarterly' | 'annually';
  assignedAt: Date;
  assignedBy: string;    // Who assigned this property to renter
}

interface RenterDashboard {
  userId: string;
  properties: RenterPropertyRelationship[];
  totalMonthlyRent: number;
  upcomingPayments: Payment[];
  maintenanceRequests: MaintenanceRequest[];
  documents: Document[];
  notifications: Notification[];
}
```

#### Multi-Property Renter Permissions
```typescript
interface MultiPropertyRenterPermissions {
  // Cross-Property Permissions
  'dashboard:view:own',           // View unified dashboard
  'profile:update:own',           // Update personal information
  'notifications:view:own',       // View all notifications
  'documents:upload:own',         // Upload documents (ID, income proof)
  
  // Per-Property Permissions (scoped by lease relationship)
  'lease:view:own',              // View lease for properties they rent
  'payments:make:own',           // Make payments for their properties
  'payments:view:own',           // View payment history for their properties
  'maintenance:create:own',       // Submit maintenance requests
  'maintenance:view:own',        // View status of their maintenance requests
  'documents:view:own',          // View property-specific documents
  
  // Advanced Permissions (earned over time)
  'lease:renewal:request:own',   // Request lease renewals
  'property:improvements:suggest:own', // Suggest property improvements
  'referrals:create',            // Refer other renters
  'community:participate',       // Participate in community features
}
```

#### Renter Property Assignment Workflow
```typescript
const assignPropertyToRenter = async (
  renterId: string, 
  propertyId: string, 
  leaseTerms: LeaseTerms
) => {
  // Validate permissions
  await validatePermission(getCurrentUserId(), 'renters:assign_property');
  
  // Check if renter already rents this property
  const existingLease = await findActiveLease(renterId, propertyId);
  if (existingLease) {
    throw new Error('Renter already has active lease for this property');
  }

  // Create lease relationship
  const lease = await createLease({
    renterId: renterId,
    propertyId: propertyId,
    tenantId: getCurrentTenantId(),
    ...leaseTerms,
    status: 'pending_signature',
    createdBy: getCurrentUserId()
  });

  // Create renter-property relationship
  await createRenterPropertyRelationship({
    renterId: renterId,
    propertyId: propertyId,
    tenantId: getCurrentTenantId(),
    leaseId: lease.id,
    status: 'pending',
    assignedBy: getCurrentUserId()
  });

  // Initialize property-specific settings for renter
  await initializeRenterPropertySettings(renterId, propertyId);

  // Notify renter about new property assignment
  await notifyRenter(renterId, {
    type: 'property_assigned',
    propertyId: propertyId,
    message: 'You have been assigned a new property'
  });

  return lease;
};

// Renter can access aggregated data across all their properties
const getRenterDashboard = async (renterId: string) => {
  // Get all properties rented by this user
  const renterProperties = await getRenterProperties(renterId, getCurrentTenantId());
  
  // Aggregate data across all properties
  const dashboard: RenterDashboard = {
    userId: renterId,
    properties: renterProperties,
    totalMonthlyRent: renterProperties.reduce((sum, p) => sum + p.rentAmount, 0),
    upcomingPayments: await getUpcomingPayments(
      renterProperties.map(p => p.leaseId)
    ),
    maintenanceRequests: await getMaintenanceRequests(
      renterProperties.map(p => p.propertyId),
      { requestedBy: renterId }
    ),
    documents: await getRenterDocuments(renterId),
    notifications: await getRenterNotifications(renterId)
  };

  return dashboard;
};
```

#### Property-Scoped Data Access
```typescript
// Renter permissions are scoped to properties they actually rent
const validateRenterPropertyAccess = async (
  renterId: string, 
  propertyId: string, 
  tenantId: string
) => {
  const relationship = await findRenterPropertyRelationship(
    renterId, 
    propertyId, 
    tenantId
  );
  
  if (!relationship || relationship.status !== 'active') {
    throw new Error('Renter does not have access to this property');
  }
  
  return relationship;
};

// Example: Making payment for specific property
const makePropertyPayment = async (
  renterId: string, 
  propertyId: string, 
  paymentAmount: number
) => {
  // Validate renter has access to this property
  await validateRenterPropertyAccess(renterId, propertyId, getCurrentTenantId());
  
  // Process payment for this specific property
  const payment = await createPayment({
    renterId: renterId,
    propertyId: propertyId,
    tenantId: getCurrentTenantId(),
    amount: paymentAmount,
    type: 'rent_payment'
  });
  
  return payment;
};
```

## 👤 General User Onboarding Process

### Role-Based Onboarding Workflows

#### 1. **System Admin Onboarding**
- **Creation Method**: Manual creation by existing system admin
- **Verification**: Multi-factor authentication required
- **Initial Setup**: Must set up organization settings
- **Permissions**: Full system access immediately

```typescript
const systemAdminOnboarding = {
  createdBy: 'existing_system_admin',
  requiresMFA: true,
  mustCompleteSetup: ['organization_settings', 'security_policies'],
  accessLevel: 'immediate_full'
};
```

#### 2. **Agency Staff Onboarding** 
- **Creation Method**: Created by Agency Admin or HR
- **Department Assignment**: Required during creation
- **Training Requirements**: Role-specific training modules
- **Access Ramp-up**: Progressive permission grants

```typescript
const agencyStaffOnboarding = async (newHire: NewHireRequest) => {
  // Create user account
  const user = await createUser({
    ...newHire.personalInfo,
    department: newHire.department,
    status: 'pending_training'
  });

  // Assign initial role based on department and position
  const initialRole = determineInitialRole(newHire.department, newHire.position);
  await assignRole(user.id, initialRole);

  // Create training plan
  await createTrainingPlan(user.id, {
    modules: getRoleTrainingModules(initialRole),
    supervisor: newHire.supervisorId,
    completionDeadline: addDays(new Date(), 30)
  });

  // Restricted access until training complete
  await setPermissionRestrictions(user.id, {
    restriction: 'training_incomplete',
    allowedActions: ['view_training', 'update_profile', 'basic_navigation']
  });
};
```

#### 3. **Property Owner Onboarding**
- **Creation Method**: Agency-managed or self-registration
- **Verification**: Property ownership verification required
- **Access**: Limited to own properties only
- **Setup**: Property portfolio import

```typescript
const propertyOwnerOnboarding = {
  registrationMethod: 'agency_managed' | 'self_registration',
  verificationRequired: [
    'property_ownership_documents',
    'identity_verification',
    'contact_information'
  ],
  initialPermissions: 'view_own_properties_only',
  setupTasks: [
    'import_property_portfolio',
    'set_management_preferences',
    'configure_notifications'
  ]
};

// Property Manager creating a new property owner client
const createPropertyOwnerClient = async (ownerData: PropertyOwnerRequest) => {
  // Create the property owner user account
  const ownerUser = await createUser({
    email: ownerData.email,
    fullName: ownerData.fullName,
    phone: ownerData.phone,
    tenantId: getCurrentAgencyId(), // Same organization as the agency
    userType: 'external_client',
    status: 'pending_verification'
  });

  // Assign property owner role
  await assignRole(ownerUser.id, 'property_owner', {
    assignedBy: getCurrentPropertyManagerId(),
    reason: 'new_client_onboarding',
    clientType: 'property_owner'
  });

  // Create client relationship
  await createClientRelationship({
    clientId: ownerUser.id,
    agencyId: getCurrentAgencyId(),
    managerId: getCurrentPropertyManagerId(),
    relationshipType: 'property_management_agreement',
    status: 'pending_contract_signature'
  });

  // Assign initial properties if provided
  if (ownerData.properties?.length > 0) {
    await assignPropertiesToOwner(ownerUser.id, ownerData.properties);
  }

  return ownerUser;
};
```

### Property Owner Client Management Workflows

#### Adding New Property Owner Clients
Property managers can add new property owner clients through several methods:

1. **Direct Creation** (Most Common)
   - Property manager creates the account directly
   - Sends invitation email to property owner
   - Property owner verifies email and sets password
   - Contract terms negotiated and signed

2. **Self-Registration with Approval**
   - Property owner registers on agency portal
   - Provides property ownership documentation
   - Property manager reviews and approves
   - Contract terms established

3. **Referral-Based**
   - Existing client refers new property owner
   - Property manager reaches out with invitation
   - Streamlined onboarding with referral benefits

#### Assigning Properties to Owners
```typescript
// Property assignment workflow
const assignPropertyToOwner = async (propertyId: string, ownerId: string) => {
  // Verify property manager has permission
  await validatePermission(getCurrentUserId(), 'properties:assign_owner');
  
  // Verify property is available for assignment
  const property = await getProperty(propertyId);
  if (property.ownerId && property.ownerId !== ownerId) {
    throw new Error('Property already assigned to another owner');
  }

  // Create property-owner relationship
  await updateProperty(propertyId, {
    ownerId: ownerId,
    managementStatus: 'under_management',
    assignedAt: new Date(),
    assignedBy: getCurrentUserId()
  });

  // Create financial tracking for this property
  await initializePropertyFinancials(propertyId, ownerId);

  // Set up default management preferences
  await createDefaultManagementSettings(propertyId, ownerId);

  // Notify property owner
  await sendNotification(ownerId, {
    type: 'property_assigned',
    propertyId: propertyId,
    message: 'A new property has been added to your portfolio'
  });
};
```

#### Removing Property Owner Clients
```typescript
// Property owner removal workflow (offboarding)
const removePropertyOwnerClient = async (ownerId: string, reason: string) => {
  // Verify property manager has permission
  await validatePermission(getCurrentUserId(), 'property_owners:remove');
  
  // Get all properties managed for this owner
  const ownerProperties = await getPropertiesByOwner(ownerId);
  
  // Check for active leases
  const activeLeases = await getActiveLeasesForProperties(
    ownerProperties.map(p => p.id)
  );
  
  if (activeLeases.length > 0) {
    throw new Error('Cannot remove owner with active leases. Handle lease transfers first.');
  }

  // Unassign all properties
  for (const property of ownerProperties) {
    await unassignPropertyFromOwner(property.id, ownerId, reason);
  }

  // Finalize financial reconciliation
  await finalizeOwnerFinancials(ownerId);

  // Update client relationship status
  await updateClientRelationship(ownerId, {
    status: 'terminated',
    terminatedAt: new Date(),
    terminatedBy: getCurrentUserId(),
    terminationReason: reason
  });

  // Deactivate user account (soft delete)
  await deactivateUser(ownerId, {
    reason: 'client_relationship_terminated',
    deactivatedBy: getCurrentUserId()
  });
};
```

#### 4. **External Service Provider Onboarding**
- **Creation Method**: Agency invitation only
- **Verification**: License and insurance verification
- **Access**: Scoped to assigned properties/work orders
- **Role Types**: Vendor, contractor, inspector, appraiser

```typescript
const serviceProviderOnboarding = {
  invitationOnly: true,
  verificationRequired: [
    'business_license',
    'insurance_certificate',
    'professional_certifications'
  ],
  accessScope: 'assigned_work_only',
  permissionGrants: 'work_order_based'
};
```

### Onboarding State Machine

```mermaid
stateDiagram-v2
    [*] --> Invited
    [*] --> SelfRegistered
    
    Invited --> PendingVerification
    SelfRegistered --> PendingVerification
    
    PendingVerification --> TrainingRequired
    PendingVerification --> SetupRequired
    PendingVerification --> Active
    
    TrainingRequired --> InTraining
    InTraining --> TrainingComplete
    TrainingComplete --> Active
    
    SetupRequired --> InSetup
    InSetup --> SetupComplete
    SetupComplete --> Active
    
    Active --> Suspended
    Suspended --> Active
    Active --> Deactivated
    Deactivated --> [*]
```

### Role Assignment During Onboarding

#### Default Role Assignment Matrix
| User Category | Registration Method | Initial Role | Requires Approval |
|--------------|-------------------|-------------|------------------|
| Agency Staff | HR/Admin Creation | Department Default | No |
| Property Owner | Self Registration | `property_owner` | Yes |
| Property Owner | Agency Invitation | `property_owner` | No |
| Renter | Application Approval | `renter` | No |
| Service Provider | Agency Invitation | `vendor` | Yes |
| System Admin | Manual Creation | `system_admin` | Yes |

#### Progressive Permission Model
```typescript
interface OnboardingPhase {
  phase: 'initial' | 'training' | 'probation' | 'full_access';
  permissions: string[];
  duration?: number; // days
  requirements?: string[];
  nextPhase?: OnboardingPhase;
}

const propertyManagerOnboarding: OnboardingPhase[] = [
  {
    phase: 'initial',
    permissions: ['dashboard:view', 'profile:edit'],
    duration: 7,
    requirements: ['complete_security_training']
  },
  {
    phase: 'training',
    permissions: ['properties:view', 'tenants:view', 'reports:view'],
    duration: 30,
    requirements: ['complete_property_management_course']
  },
  {
    phase: 'probation',
    permissions: ['properties:edit', 'tenants:manage', 'maintenance:create'],
    duration: 90,
    requirements: ['supervisor_approval']
  },
  {
    phase: 'full_access',
    permissions: ['*'], // All property manager permissions
    requirements: ['performance_review_passed']
  }
];
```

### Self-Registration Capabilities

#### Who Can Self-Register
- **Property Owners**: With property verification
- **Renters**: Only if existing lease record exists
- **Vendors**: Only with agency invitation code

#### Self-Registration Workflow
```typescript
const selfRegistrationWorkflow = {
  propertyOwner: {
    allowedDirectly: true,
    requiresVerification: true,
    initialStatus: 'pending_approval',
    verificationMethods: ['property_deed', 'tax_records', 'mortgage_statement']
  },
  renter: {
    allowedDirectly: false, // Must have approved application first
    requiresVerification: true,
    initialStatus: 'pending_verification',
    verificationMethods: ['lease_agreement', 'application_number']
  },
  agencyStaff: {
    allowedDirectly: false, // Admin creation only
    requiresInvitation: true,
    invitationRequired: true
  }
};
```

## 📝 API Changes

### New Endpoints
```
POST   /api/v1/roles                 # Create custom role
GET    /api/v1/roles/templates        # Get role templates
POST   /api/v1/roles/:id/permissions  # Assign permissions
GET    /api/v1/departments            # List departments
POST   /api/v1/departments            # Create department
PUT    /api/v1/users/:id/roles        # Assign multiple roles

# Onboarding & Application Management
POST   /api/v1/applications           # Submit rental application
GET    /api/v1/applications           # List applications (role-based filter)
PUT    /api/v1/applications/:id       # Update application status
POST   /api/v1/applications/:id/approve # Approve application & create user
GET    /api/v1/onboarding/:userId     # Get onboarding status
PUT    /api/v1/onboarding/:userId/progress # Update onboarding progress
POST   /api/v1/users/self-register    # Self-registration endpoint

# Property Owner Client Management
POST   /api/v1/property-owners        # Create new property owner client
GET    /api/v1/property-owners        # List property owner clients
PUT    /api/v1/property-owners/:id    # Update property owner information
DELETE /api/v1/property-owners/:id    # Remove property owner client
POST   /api/v1/property-owners/:id/properties # Assign properties to owner
DELETE /api/v1/property-owners/:id/properties/:propertyId # Remove property from owner
GET    /api/v1/property-owners/:id/properties # List owner's properties
POST   /api/v1/property-owners/:id/invite # Send invitation to existing owner

# Renter Management (Multi-Property Support)
POST   /api/v1/renters                # Create new renter directly (staff/owner)
GET    /api/v1/renters                # List renters (tenant-scoped)
PUT    /api/v1/renters/:id            # Update renter information
DELETE /api/v1/renters/:id            # Remove renter (deactivate)
GET    /api/v1/renters/:id/properties # List properties rented by specific renter
POST   /api/v1/renters/:id/properties # Assign property to renter
DELETE /api/v1/renters/:id/properties/:propertyId # Remove property from renter
GET    /api/v1/renters/:id/dashboard  # Get renter's unified dashboard
POST   /api/v1/renters/find-or-create # Find existing renter or create new one

# Renter Self-Service (Multi-Property Dashboard)
GET    /api/v1/my/dashboard           # Renter's multi-property dashboard
GET    /api/v1/my/properties          # List all my rented properties
GET    /api/v1/my/payments            # Payment history across all properties
POST   /api/v1/my/payments            # Make payment for specific property
GET    /api/v1/my/maintenance         # Maintenance requests across all properties
POST   /api/v1/my/maintenance         # Submit maintenance request for specific property
GET    /api/v1/my/documents           # All documents across properties
POST   /api/v1/my/documents           # Upload document for specific property
```

### Deprecated Endpoints
```
PUT    /api/v1/users/:id/user-type   # Will be removed
```

## ✅ Rollback Plan

If issues arise:
1. Restore user_type column from backup
2. Re-apply user_type check constraint
3. Revert application code via git
4. Re-deploy previous version
5. Restore data from pre-migration backup

## 📋 Checklist for Implementation

- [ ] Stakeholder approval
- [ ] Database backup
- [ ] Schema migration scripts tested
- [ ] Data migration scripts tested
- [ ] Backend code updated
- [ ] Frontend code updated
- [ ] API documentation updated
- [ ] Test coverage > 80%
- [ ] Performance benchmarks met
- [ ] Security audit completed
- [ ] User documentation updated
- [ ] Training materials prepared
- [ ] Rollback plan tested
- [ ] Production deployment scheduled
- [ ] Role hierarchy validation implemented
- [ ] Permission inheritance tested
- [ ] Delegation rules configured

---

**Status**: 🚧 **PROPOSAL**  
**Review Date**: Pending  
**Approval**: Pending

*This proposal unifies the user type and role systems while adding comprehensive support for complex agency organizational structures, creating a more flexible and maintainable access control system.*