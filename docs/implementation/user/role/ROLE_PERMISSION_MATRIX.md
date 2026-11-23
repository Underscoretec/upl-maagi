# MAAGI Role-Permission Matrix

> Comprehensive mapping of roles, permissions, and API endpoint access.
> Last updated: 2026-02-11

---

## Table of Contents

1. [System Overview](#system-overview)
2. [Roles Reference](#roles-reference)
3. [Permission Slug Format](#permission-slug-format)
4. [API Endpoint Permission Map](#api-endpoint-permission-map)
5. [Role-Permission Matrix](#role-permission-matrix)
6. [Known Issues](#known-issues)
7. [Recommendations](#recommendations)

---

## System Overview

### Authorization Flow

```
HTTP Request
  -> AuthMiddleware.RequireAuth()        (extracts JWT, sets user_id in context)
  -> AuthMiddleware.RequirePermission()  (checks resource:action permission)
     -> AuthorizationService.CanAccessResource()
        -> AuthorizationService.CheckPermission()
           -> userRepo.FindByID()              (loads user with Roles + Permissions via GORM Preload)
           -> for each role:
              -> roleHasPermission(role, resource, action)
                 -> iterates role.Permissions
                 -> matches: permission.Resource == resource AND (permission.Action == action OR permission.Action == "*")
              -> if match: checkPolicies() (evaluates deny policies)
           -> returns true/false
```

### Permission Resolution

Permissions are stored in `user_management.permissions` as slugs (e.g., `financial:read`).
When loaded via GORM, the `AfterFind` hook parses the slug:

```go
// role.go:293-301
parts := strings.Split(p.Slug, ":")
if len(parts) == 2 {
    p.Resource = parts[0]  // e.g., "financial"
    p.Action = parts[1]    // e.g., "read" or "*"
}
```

**Critical limitation**: Only 2-part slugs are parsed. Slugs with 3 parts (e.g., `financial:read:own`) result in empty Resource and Action fields, making them **silently ignored** during permission checks.

---

## Roles Reference

### Role Hierarchy

| Level | Slug | Name | Category | UI Profile | Scope |
|-------|------|------|----------|------------|-------|
| 0 | `platform_admin` | Platform Administrator | system | admin_dashboard | Cross-tenant |
| 0 | `system_admin` | System Administrator | system | admin_dashboard | Tenant-wide |
| 1 | `agency_owner` | Agency Owner | agency | agency_dashboard | Tenant-wide |
| 2 | `agency_admin` | Agency Administrator | agency | agency_dashboard | Tenant-wide |
| 3 | `agency_manager` | Agency Manager | agency | agency_dashboard | Department/Team |
| 3 | `finance_manager` | Finance Manager | agency | financial_dashboard | Financial scope |
| 4 | `property_agent` | Property Agent | agency | property_dashboard | Assigned properties |
| 5 | `leasing_agent` | Leasing Agent | agency | property_dashboard | Assigned listings |
| 5 | `maintenance_coordinator` | Maintenance Coordinator | agency | property_dashboard | Maintenance scope |
| 5 | `property_owner` | Property Owner | external | owner_portal | Own properties |
| 6 | `vendor` | Vendor | external | vendor_portal | Assigned work orders |
| 6 | `renter` | Renter/Tenant | external | renter_portal | Own lease/unit |

### Role Sources

- **Seed Data** (`20250828120011`): Creates `system_admin`, `property_manager`, `property_owner`, `agent` for demo tenant
- **Migration** (`20250910000005`): Creates `system_administrator`, `agency_administrator`, `agency_manager`, `property_agent`, `property_owner`, `tenant`
- **Migration** (`20250910000007`): Standardizes names, adds `agency_owner`, `finance_manager`
- **Migration** (`20251012000002`): Adds `maintenance_coordinator`, `leasing_agent`
- **Migration** (`20250930000004`): Creates `platform_admin` (system tenant)
- **Migration** (`20251021000001`): Assigns permissions to `agency_admin`
- **YAML Templates** (`configs/roles/`): Define roles for new tenant provisioning

---

## Permission Slug Format

```
{resource}:{action}             -> 2-part (WORKS with current code)
{resource}:{action}:{scope}     -> 3-part (BROKEN - AfterFind ignores)
{resource}:*                    -> Wildcard action (WORKS)
```

### Resources Used in API Endpoints

| Resource | Module | Description |
|----------|--------|-------------|
| `financial` | Financial | Invoices, payments, revenues, accounts, commissions |
| `reports` | Financial/Reporting | Reports and analytics |
| `system` | System | System administration |
| `notifications` | Notifications | Notification management |
| `rental.document.generate` | Rental | Document generation |

### Actions Used in API Endpoints

| Action | Description |
|--------|-------------|
| `create` | Create new resources |
| `read` | View/list resources |
| `update` | Modify existing resources |
| `view` | View reports (legacy alias for `read`) |
| `admin` | System administration operations |

---

## API Endpoint Permission Map

### Financial Module (`/api/v1/`)

#### Invoices (`/invoices`)

| Method | Endpoint | Permission | Description |
|--------|----------|------------|-------------|
| POST | `/invoices` | `financial:create` | Create invoice |
| GET | `/invoices` | `financial:read` | List invoices |
| GET | `/invoices/:id` | `financial:read` | Get invoice |
| PUT | `/invoices/:id/status` | `financial:update` | Update invoice status |
| POST | `/invoices/:id/send` | `financial:update` | Send invoice |
| POST | `/invoices/:id/mark-paid` | `financial:update` | Mark invoice paid |
| POST | `/invoices/:id/cancel` | `financial:update` | Cancel invoice |
| GET | `/invoices/stats` | `financial:read` | Invoice statistics |
| POST | `/invoices/process-overdue` | `system:admin` | Process overdue (system) |

#### Payments (`/payments`)

| Method | Endpoint | Permission | Description |
|--------|----------|------------|-------------|
| POST | `/payments` | `financial:create` | Initiate payment |
| GET | `/payments` | `financial:read` | List payments |
| GET | `/payments/:id` | `financial:read` | Get payment |
| POST | `/payments/:id/refund` | `financial:update` | Refund payment |
| GET | `/payments/stats` | `financial:read` | Payment statistics |
| GET | `/payments/method-analytics` | `reports:view` | Payment analytics |

#### Revenue (`/revenues`)

| Method | Endpoint | Permission | Description |
|--------|----------|------------|-------------|
| POST | `/revenues` | `financial:create` | Create revenue |
| GET | `/revenues/stats` | `financial:read` | Revenue statistics |
| GET | `/revenues/growth-analysis` | `reports:view` | Growth analysis |
| GET | `/revenues/category-report` | `reports:view` | Category report |
| GET | `/revenues/projections` | `reports:view` | Revenue projections |
| GET | `/revenues/report` | `financial:read` | Revenue report |
| GET | `/revenues/time-series` | `financial:read` | Time series data |

#### Renter Accounts (`/accounts/renters`)

| Method | Endpoint | Permission | Description |
|--------|----------|------------|-------------|
| POST | `/accounts/renters` | `financial:create` | Create renter account |
| GET | `/accounts/renters` | `financial:read` | List renter accounts |
| GET | `/accounts/renters/stats` | `financial:read` | Renter account stats |
| GET | `/accounts/renters/:id` | `financial:read` | Get renter account |
| POST | `/accounts/renters/:id/initiate-settlement` | `financial:update` | Initiate settlement |
| POST | `/accounts/renters/:id/complete-settlement` | `financial:update` | Complete settlement |
| POST | `/accounts/renters/:id/write-off` | `financial:update` | Write off account |
| POST | `/accounts/renters/:id/escalate` | `financial:update` | Escalate to collections |
| GET | `/accounts/renters/:id/ledger` | `financial:read` | Get renter ledger |
| POST | `/accounts/renters/:id/ledger/charges` | `financial:create` | Post charge |
| POST | `/accounts/renters/:id/ledger/payments` | `financial:create` | Post payment |

#### Owner Accounts (`/accounts/owners`)

| Method | Endpoint | Permission | Description |
|--------|----------|------------|-------------|
| POST | `/accounts/owners` | `financial:create` | Create owner account |
| GET | `/accounts/owners` | `financial:read` | List owner accounts |
| GET | `/accounts/owners/stats` | `financial:read` | Owner account stats |
| GET | `/accounts/owners/pending-payout` | `financial:read` | Pending payout list |
| GET | `/accounts/owners/:id` | `financial:read` | Get owner account |
| GET | `/accounts/owners/:id/ledger` | `financial:read` | Get owner ledger |

#### Recurring Schedules (`/recurring-invoices`)

| Method | Endpoint | Permission | Description |
|--------|----------|------------|-------------|
| POST | `/recurring-invoices` | `financial:create` | Create schedule |
| GET | `/recurring-invoices` | `financial:read` | List schedules |
| GET | `/recurring-invoices/:id` | `financial:read` | Get schedule |
| PUT | `/recurring-invoices/:id` | `financial:update` | Update schedule |
| POST | `/recurring-invoices/:id/pause` | `financial:update` | Pause schedule |
| POST | `/recurring-invoices/:id/resume` | `financial:update` | Resume schedule |
| POST | `/recurring-invoices/:id/cancel` | `financial:update` | Cancel schedule |
| GET | `/recurring-invoices/:id/preview` | `financial:read` | Preview invoice |
| GET | `/recurring-invoices/stats` | `financial:read` | Schedule stats |
| POST | `/recurring-invoices/trigger-generation` | `financial:read` | Trigger generation |

#### Reporting (`/reporting`)

| Method | Endpoint | Permission | Description |
|--------|----------|------------|-------------|
| GET | `/reporting/financial-summary` | `financial:read` | Financial summary |
| GET | `/reporting/financial-report` | `reports:view` | Financial report |
| GET | `/reporting/agent-performance` | `reports:view` | Agent performance |
| GET | `/reporting/anomalies` | `system:admin` | Anomaly detection |
| GET | `/reporting/transaction-stats` | `financial:read` | Transaction stats |
| GET | `/reporting/commission-stats` | `financial:read` | Commission stats |

### Notification Module (`/api/v1/notifications`)

| Method | Endpoint | Permission | Description |
|--------|----------|------------|-------------|
| POST | `/notifications` | `notifications:create` | Send notification |
| POST | `/notifications/bulk` | `notifications:create` | Bulk send |
| GET | `/notifications/stats` | `reports:view` | Notification stats |
| * | `/notifications/templates/*` | `system:admin` | Template management |

### Rental Module (`/api/v1/documents`)

| Method | Endpoint | Permission | Description |
|--------|----------|------------|-------------|
| POST | `/documents/lease-agreement/:id` | `rental.document.generate` | Generate lease |
| POST | `/documents/rent-receipt/:id` | `rental.document.generate` | Generate receipt |
| POST | `/documents/termination-notice/:id` | `rental.document.generate` | Generate termination |
| POST | `/documents/renewal-offer/:id` | `rental.document.generate` | Generate renewal |
| POST | `/documents/bulk/rent-receipts` | `rental.document.generate` | Bulk receipts |
| POST | `/documents/bulk/lease-renewals` | `rental.document.generate` | Bulk renewals |

> **Note**: Property, maintenance, and user management modules currently use only `RequireAuth()` without `RequirePermission()`. They should be evaluated for permission-based access in the future.

---

## Role-Permission Matrix

### Legend

- **F** = Full access (create, read, update, delete)
- **R** = Read only
- **RW** = Read + Write (create, update)
- **-** = No access
- **(own)** = Scoped to own resources only

### Financial Endpoints Access

| Permission | Platform Admin | Agency Owner | Agency Admin | Agency Manager | Finance Manager | Property Agent | Property Owner | Renter |
|-----------|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|
| `financial:create` | F | F | F | RW | F | - | - | - |
| `financial:read` | F | F | F | R | F | - | R(own) | - |
| `financial:update` | F | F | F | RW | F | - | - | - |
| `financial:delete` | F | F | F | - | - | - | - | - |
| `reports:view` | F | F | F | F | F | R | R(own) | - |
| `system:admin` | F | - | - | - | - | - | - | - |

### Recommended Endpoint Access by Role

| Endpoint Group | Platform Admin | Agency Owner | Agency Admin | Agency Manager | Finance Manager | Property Agent | Property Owner | Vendor | Renter |
|---------------|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|
| Invoices (CRUD) | F | F | F | RW | F | R | R(own) | R(own) | R(own) |
| Payments (CRUD) | F | F | F | RW | F | - | R(own) | R(own) | R(own) |
| Revenue | F | F | F | R | F | - | - | - | - |
| Renter Accounts | F | F | F | R | F | R | - | - | R(own) |
| Owner Accounts | F | F | F | R | F | R | R(own) | - | - |
| Settlement Actions | F | F | F | - | F | - | - | - | - |
| Recurring Invoices | F | F | F | RW | F | - | - | - | - |
| Financial Reports | F | F | F | R | F | R | R(own) | - | - |

---

## Known Issues

### Issue 1: 3-Part Permission Slugs Are Silently Ignored

**Severity**: High
**File**: `internal/modules/user/domain/role.go:293-301`

The `AfterFind` GORM hook only parses 2-part slugs (`resource:action`). Permissions with 3-part slugs like `financial:read:own` have empty Resource and Action fields, making them invisible to `roleHasPermission()`.

**Impact**: Any role relying solely on scoped permissions (e.g., `property_owner` with `financial:read:own`) will be denied access even when permissions exist in the database.

**Affected roles**:
- `property_owner` (has `financial:read:own`, `properties:read:own`, etc.)
- `renter` (has `lease:read:own`, `payments:read:own`, etc.)
- `vendor` (has `maintenance:read:assigned`, `invoices:create:own`, etc.)

### Issue 2: Existing Tenant Roles May Lack Updated Permissions

**Severity**: High
**File**: `internal/modules/user/application/services/role_template_service.go:200-206`

The `createRoleFromDefinition` is idempotent: if a role already exists, it returns the existing role **without updating its permissions**. This means:

1. Tenant created before a YAML template update -> roles have old permissions
2. `financial:*` wildcard permission may not exist in DB for early tenants
3. Roles created by migrations don't always get permission assignments

**Impact**: Users like `admin@uatllc.com` may have the `agency_admin` role but that role may lack `financial:read` or `financial:*` permission in the `role_permissions` junction table.

### Issue 3: `financial:*` Wildcard Not in Seed Permissions

**Severity**: Medium
**File**: `internal/infrastructure/database/migrations/20250828120011_seed_comprehensive_data.sql`

The seed data creates individual financial permissions (`financial:create`, `financial:read`, `financial:update`, `financial:delete`) but never creates a `financial:*` wildcard permission. The YAML templates reference `financial:*` for agency-level roles. If `getOrCreatePermission` fails to create it (due to unique constraint or error), the role won't have wildcard financial access.

### Issue 4: No Superadmin Bypass in Permission Check

**Severity**: Medium
**File**: `internal/modules/auth/application/services/authorization_service.go:42-65`

The `CheckPermission` function iterates through all user roles checking permissions, but there is no bypass for system/platform administrators. Even `platform_admin` must have every individual permission explicitly assigned. The `IsAgencyAdmin` check exists but is only used in `CanManageUser`, not in the general permission flow.

### Issue 5: Policy Layer Can Block Valid Access

**Severity**: Low
**File**: `internal/modules/auth/application/services/authorization_service.go:274-293`

After finding a matching role permission, `checkPolicies()` evaluates policies. If any policy for the resource has `effect = "deny"`, access is blocked regardless of role permissions. The evaluation is simplistic (`policy.Effect == PolicyEffectAllow`) and doesn't consider conditions or user context.

---

## Recommendations

### Immediate Fix: Migration to Grant Financial Permissions

Create a database migration that:

1. **Ensures `financial:*` permission exists** in the `user_management.permissions` table
2. **Assigns financial permissions** to all agency-level roles (`agency_owner`, `agency_admin`, `agency_manager`, `finance_manager`) across ALL tenants
3. **Assigns `reports:view`** to `agency_manager` and `finance_manager` roles

```sql
-- See migration: YYYYMMDDHHMMSS_fix_role_financial_permissions.sql
```

### Short-Term: Fix AfterFind for 3-Part Slugs

Update the `AfterFind` hook to handle 3-part slugs:

```go
func (p *Permission) AfterFind(tx *gorm.DB) error {
    if p.Slug != "" {
        parts := strings.Split(p.Slug, ":")
        if len(parts) >= 2 {
            p.Resource = parts[0]
            p.Action = parts[1]
            // Scope is already in p.Scope field from DB
        }
    }
    return nil
}
```

### Medium-Term: Add Superadmin Bypass

Add a check in `CheckPermission` for platform/system admin roles:

```go
func (s *AuthorizationService) CheckPermission(ctx context.Context, check PermissionCheck) (bool, error) {
    user, err := s.userRepo.FindByID(ctx, check.UserID)
    if err != nil {
        return false, fmt.Errorf("user not found: %w", err)
    }
    if !user.IsActive() {
        return false, fmt.Errorf("user is not active")
    }

    // Superadmin bypass
    for _, role := range user.Roles {
        if role.Slug == "platform_admin" || role.Category == "system" {
            return true, nil
        }
    }

    // ... existing permission check logic
}
```

### Long-Term: Role Permission Sync

Implement a mechanism to sync role permissions when YAML templates change:

1. Add version tracking to role templates
2. On application startup, compare template version with stored version
3. If template is newer, update role permissions (additive only - never remove)
4. Log all changes for audit trail

### Additional: Add Permission Guards to Missing Modules

The following modules currently lack `RequirePermission` middleware:

- **Property module** - Should use `properties:read`, `properties:create`, `properties:update`, `properties:delete`
- **Maintenance module** - Should use `maintenance:read`, `maintenance:create`, `maintenance:update`
- **User management module** - Should use `users:read`, `users:create`, `users:update`, `users:delete`

These modules only use `RequireAuth()`, allowing any authenticated user full access regardless of role.
