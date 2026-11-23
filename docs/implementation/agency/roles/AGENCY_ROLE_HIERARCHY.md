# Agency Role Hierarchy

## Overview

This document defines the role hierarchy for agency-level users in the MAAGI platform. The hierarchy determines privilege levels, access control, and the default roles assigned during tenant provisioning.

## Role Hierarchy (Organization Levels)

| Level | Role | Slug | Category | UI Profile | Department | Description |
|-------|------|------|----------|------------|------------|-------------|
| 0 | System Administrator | `system_admin` | SYSTEM | ADMIN_DASHBOARD | Platform | Platform-wide administration |
| 1 | **Agency Owner** | `agency_owner` | AGENCY | AGENCY_DASHBOARD | Executive | Strategic oversight, full agency control |
| 2 | Agency Administrator | `agency_admin` | AGENCY | AGENCY_DASHBOARD | Administration | Operational management, user management |
| 3 | Agency Manager | `agency_manager` | AGENCY | AGENCY_DASHBOARD | Management | Team and department management |
| 4 | Property Agent | `property_agent` | AGENCY | PROPERTY_DASHBOARD | Operations | Individual contributor, property operations |
| 5 | Property Owner | `property_owner` | EXTERNAL | OWNER_PORTAL | External | Property owners (external users) |
| 6 | Renter | `renter` | EXTERNAL | RENTER_PORTAL | External | Tenants (external users) |

## Agency Owner vs Agency Admin

### Agency Owner (`agency_owner`)
- **Organization Level**: 1 (highest agency-level role)
- **Department**: Executive
- **Purpose**: Strategic oversight and full agency control
- **Typical User**: Founding member, business owner, CEO
- **Key Privileges**:
  - Full control over agency settings
  - Can create/modify all roles
  - Strategic decision-making access
  - Billing and subscription management
  - Can delegate to agency_admin

### Agency Administrator (`agency_admin`)
- **Organization Level**: 2
- **Department**: Administration
- **Purpose**: Day-to-day operational management
- **Typical User**: Office manager, operations lead, admin staff
- **Key Privileges**:
  - User management (invite, assign roles)
  - Operational settings management
  - Cannot modify agency_owner privileges
  - Cannot access billing/subscription settings (configurable)

## Tenant Creator Role Assignment

When a new tenant is created via `POST /api/v1/tenants`, the admin user is assigned a role based on the template and plan type.

### Current Configuration

| Template | Plan | Role Assigned | Notes |
|----------|------|---------------|-------|
| `real-estate-starter` | starter | `agency_owner` | Founding user gets highest agency role |
| `real-estate-professional` | starter | `agency_owner` | Founding user gets highest agency role |
| `real-estate-professional` | professional | `agency_owner` | Founding user gets highest agency role |
| `real-estate-enterprise` | enterprise | `agency_owner` | Founding user gets highest agency role |

**Note**: As of January 2026, all tenant creators are assigned the `agency_owner` role instead of `agency_admin`. This recognizes that the founding user of a tenant is the business owner with strategic oversight responsibilities.

### Role Assignment Flow

1. System looks up `tenant_creator_role` from template configuration (`configs/roles/*.yaml`)
2. Falls back to standard admin roles if not found:
   - `agency_owner` (preferred for tenant creators)
   - `agency_admin`
   - `system_admin`
   - `admin`
   - `administrator`
3. Provisions roles synchronously if none exist

### Configuration Location

Role templates are defined in:
- `configs/roles/real-estate-starter.yaml`
- `configs/roles/real-estate-professional.yaml`
- `configs/roles/real-estate-enterprise.yaml`

## Department-Specific Roles

### Financial Department
| Role | Slug | UI Profile |
|------|------|------------|
| Finance Manager | `finance_manager` | FINANCIAL_DASHBOARD |
| Accountant | `accountant` | FINANCIAL_DASHBOARD |
| Billing Specialist | `billing_specialist` | FINANCIAL_DASHBOARD |

### Property Management Department
| Role | Slug | UI Profile |
|------|------|------------|
| Property Manager | `property_manager` | PROPERTY_DASHBOARD |
| Assistant Property Manager | `assistant_property_manager` | PROPERTY_DASHBOARD |
| Leasing Agent | `leasing_agent` | PROPERTY_DASHBOARD |

### Maintenance Department
| Role | Slug | UI Profile |
|------|------|------------|
| Works Manager | `works_manager` | PROPERTY_DASHBOARD |
| Maintenance Supervisor | `maintenance_supervisor` | PROPERTY_DASHBOARD |
| Vendor Coordinator | `vendor_coordinator` | PROPERTY_DASHBOARD |

## Permission Checks in Code

The role hierarchy is enforced in several places:

```go
// internal/modules/user/application/services/role_management_service.go
if !user.HasRoleCategory("system") && !user.HasRole("agency_owner") && !user.HasRole("agency_admin") {
    // Deny access to role management operations
}
```

## Migration History

- **20250910000007**: Added `agency_owner` role with organization_level=1
- **20250910000007**: Updated role hierarchy to reflect proper organization levels
- **20251128000002**: Enhanced authorization with role-based permission checks

## Future Considerations

1. ~~**Tenant Creator Role**: Consider whether founding users should get `agency_owner` instead of `agency_admin` since they own the agency~~ *(Implemented - January 2026)*
2. **Role Delegation**: Implement delegation chains where `agency_owner` can delegate specific permissions to `agency_admin`
3. **Custom Roles**: Allow agencies to create custom roles within their organization level constraints
4. **Role Transfer**: Implement capability for `agency_owner` to transfer ownership to another user

---

*Last Updated: January 2026*
*Related Documents*:
- `docs/proposals/UNIFIED_ROLE_SYSTEM_PROPOSAL.md`
- `docs/migration/UNIFIED_ROLE_MIGRATION_PLAN.md`
