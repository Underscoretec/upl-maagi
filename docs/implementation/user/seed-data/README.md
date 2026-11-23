# Seed Data: Roles and Users

Last updated: 2026-03-08

This document tracks all seeded roles and users across all migrations, ordered by organization level.

## Tenants

| Tenant ID | Name | Purpose |
|-----------|------|---------|
| `00000000-0000-0000-0000-000000000001` | MAAGI System Administration | System-level operations, platform-wide access |
| `550e8400-e29b-41d4-a716-446655440001` | MAAGI Demo Company | Demo agency tenant for all agency-level users |

## Roles (Ordered by Organization Level)

| Org Level | Role Name | Slug | Category | UI Profile | Tenant |
|-----------|-----------|------|----------|------------|--------|
| 0 | System Administrator | `system_admin` | system | ADMIN_DASHBOARD | System (fixed in `20260307000001`) |
| 0 | Platform Administrator | `platform_admin` | system | ADMIN_DASHBOARD | System |
| 1 | Agency Owner | `agency_owner` | agency | AGENCY_DASHBOARD | Demo |
| 2 | Agency Administrator | `agency_administrator` | agency | AGENCY_DASHBOARD | Demo |
| 2 | Finance Manager | `finance_manager` | agency | FINANCIAL_DASHBOARD | Demo |
| 2 | Legal Manager | `legal_manager` | agency | AGENCY_DASHBOARD | Demo (added in `20260307000001`) |
| 3 | Agency Manager | `agency_manager` | agency | AGENCY_DASHBOARD | Demo |
| 4 | Property Agent | `property_agent` | agency | PROPERTY_DASHBOARD | Demo |
| 4 | Property Manager | `property_manager` | agency | PROPERTY_DASHBOARD | Demo (level fixed in `20260307000001`) |
| 5 | Property Owner | `property_owner` | external | OWNER_PORTAL | Demo |
| 6 | Renter | `renter` | external | RENTER_PORTAL | Demo |
| 7 | Maintenance Coordinator | `maintenance_coordinator` | agency | PROPERTY_DASHBOARD | Demo |
| 8 | Leasing Agent | `leasing_agent` | agency | AGENCY_DASHBOARD | Demo |

**Total: 13 defined roles**

## Seeded Users (All Tenants)

### System Tenant

| Email | First Name | Last Name | Role | UI Profile | Migration |
|-------|------------|-----------|------|------------|-----------|
| `sysadmin@maagi.com` | System | Administrator | Platform Administrator | ADMIN_DASHBOARD | `20251021000001` |

### Demo Tenant — @maagi-demo.com Users

| Email | First Name | Last Name | Role | UI Profile | Migration |
|-------|------------|-----------|------|------------|-----------|
| `admin@maagi-demo.com` | Admin | User | Agency Administrator | AGENCY_DASHBOARD | `20250828120011` (role updated by `20251021000001`) |
| `agencyowner@maagi-demo.com` | Moussa | Niang | Agency Owner | AGENCY_DASHBOARD | `20260307000001` |
| `agency@maagi-demo.com` | Aissatou | Fall | Agency Manager | AGENCY_DASHBOARD | `20260307000001` |
| `manager@maagi-demo.com` | Property | Manager | Property Manager | PROPERTY_DASHBOARD | `20250828120011` |
| `ibrahima.ndiaye@maagi-demo.com` | Ibrahima | Ndiaye | Property Agent | PROPERTY_DASHBOARD | `20250828120011` |
| `awa.cisse@maagi-demo.com` | Awa | Cisse | Property Agent | PROPERTY_DASHBOARD | `20250828120011` |
| `finance@maagi-demo.com` | Finance | Manager | Finance Manager | FINANCIAL_DASHBOARD | `20251003000001` |
| `legal@maagi-demo.com` | Abdoulaye | Diallo | Legal Manager | AGENCY_DASHBOARD | `20260307000001` |
| `maintenance@maagi-demo.com` | Cheikh | Mbaye | Maintenance Coordinator | PROPERTY_DASHBOARD | `20260307000001` |
| `leasing@maagi-demo.com` | Mariama | Sy | Leasing Agent | AGENCY_DASHBOARD | `20260307000001` |
| `renter01@maagi-demo.com` | John | Renter | Renter | RENTER_PORTAL | `20251003000001` |

### Demo Tenant — @example.com Users (Legacy)

| Email | First Name | Last Name | Role | UI Profile | Migration |
|-------|------------|-----------|------|------------|-----------|
| `amadou.diop@example.com` | Amadou | Diop | Property Owner | OWNER_PORTAL | `20250828120011` |
| `fatou.sall@example.com` | Fatou | Sall | Property Owner | OWNER_PORTAL | `20250828120011` |
| `ousmane.ba@example.com` | Ousmane | Ba | Property Owner | OWNER_PORTAL | `20250828120011` |

### Owner Records (owner.owners table, not user accounts)

| Email | First Name | Last Name | Owner Type | Migration |
|-------|------------|-----------|------------|-----------|
| `amadou.diop@example.com` | Amadou | Diop | individual | `20250828120011` |
| `fatou.sall@example.com` | Fatou | Sall | individual | `20250828120011` |
| `ousmane.ba@example.com` | Ousmane | Ba | individual | `20250828120011` |
| `amadou.test@example.com` | Amadou | Test Owner | individual | `20250828120011` (owner record only, no user account) |

**Total: 15 seeded users (1 system + 11 @maagi-demo.com + 3 @example.com)**

### Referenced But Never Created

| Email | Notes |
|-------|-------|
| `tenant01@maagi-demo.com` | Referenced in migrations `20250908120000` and `20250908130000` but never inserted into `user_management.users`. The migration handles this gracefully with a `RAISE NOTICE` fallback. |

## Notes

### Note 1: System Admin vs Platform Administrator

Two system-level roles exist, both at **organization level 0**:

- **System Administrator** (`system_admin`, org level 0) — Created in migration `20250910000005`. Originally placed in the Demo tenant by mistake; **fixed in `20260307000001`** to live in the System tenant. No user is currently assigned.
- **Platform Administrator** (`platform_admin`, org level 0) — Created in migration `20250930000004` in the System tenant. Assigned to `sysadmin@maagi.com`.

Both roles are synonymous in terms of access level (level 0). They coexist to support the dual-tenant architecture.

### Note 2: Property Manager and Property Agent

Both `property_manager` (level 4) and `property_agent` (level 4) are functionally equivalent roles at the same organization level. The `property_manager` level was missing and **fixed in `20260307000001`**.

### Note 3: Renter Slug History

The renter role slug has been renamed:
- Created as `tenant` in migration `20250910000005`
- Renamed to `renter` in migration `20250910000007` step 5
- Migration `20251003000001` searches for both slugs (`WHERE slug IN ('renter', 'tenant')`) for safety
- **Current slug: `renter`**

## Confirming admin@maagi-demo.com Status

**Is `admin@maagi-demo.com` currently a system admin?** No.

Migration `20251021000001` explicitly:
1. Created `sysadmin@maagi.com` in the **System** tenant with the Platform Administrator role
2. Removed Platform Administrator role from `admin@maagi-demo.com`
3. Assigned Agency Administrator role to `admin@maagi-demo.com` in the Demo tenant

`admin@maagi-demo.com` is now strictly an agency-level administrator (org level 2) within the Demo Company tenant.

## Remaining Coverage Gaps

Roles **without** seeded users:

| Role | Slug | UI Profile | Notes |
|------|------|------------|-------|
| System Administrator | `system_admin` | ADMIN_DASHBOARD | Synonymous with Platform Admin; `sysadmin@maagi.com` covers this profile |

UI Profiles **without dedicated role/user** in seed data:

| UI Profile | Status |
|------------|--------|
| VENDOR_PORTAL | No `service_provider` role or user exists yet |

## Migration History

Migrations that affect roles/users (in order):

1. `20250828120011_seed_comprehensive_data.sql` — Initial seed: 7 users + 4 roles (system_admin, property_manager, property_owner, agent)
2. `20250901100000_add_finance_manager_user_type.sql` — Added finance_manager user type
3. `20250908120000_add_tenant_role.sql` — Created tenant role, tried to assign to tenant01@ (user didn't exist)
4. `20250910000005_migrate_usertype_to_roles.sql` — Created enhanced role system: system_administrator, agency_administrator, agency_manager, property_agent, property_owner, tenant
5. `20250910000007_cleanup_and_standardize_roles.sql` — Renamed roles (tenant->renter, agent->property_agent), added Agency Owner and Finance Manager roles, set org levels
6. `20250930000004_create_system_admin_role.sql` — Created Platform Administrator role in System tenant
7. `20251003000001_add_missing_demo_users.sql` — Added finance@ and renter01@
8. `20251012000002_add_missing_agency_roles.sql` — Added maintenance_coordinator and leasing_agent
9. `20251021000001_fix_admin_user_tenant_and_roles.sql` — Created sysadmin@maagi.com, re-assigned admin@ from system_admin to agency_administrator
10. `20260307000001_add_missing_demo_users_and_roles.sql` — Fixed system_admin tenant, set property_manager level, created Legal Manager role, added 5 demo users (agency owner, agency manager, maintenance coordinator, leasing agent, legal manager)
