# Row-Level Security (RLS) Tenant Isolation Audit

**Date**: 2026-02-01
**Last revised**: 2026-03-12
**Status**: Implemented and actively maintained
**Triggered by**: Cross-tenant data leak found in `owner.owners` via unparenthesized OR in GORM search queries

---

## Revision History

### Rev 3 — 2026-03-12: Security Posture Review & Credential Hardening

**Trigger**: Production deployment failures caused by `cut -d= -f2` truncating the
`maagi_app` password (which contained `=`). Investigation revealed broader issues with
static credential management and secrets at rest on the DB server.

**Changes deployed or pending deploy:**

| Change | Status |
|--------|--------|
| Fixed doubled bucket prefix in file storage paths (`file_service.go:257`) | Deployed |
| Vault S3 key name mismatch fixed (bucket env vars added to `config.go`) | Deployed |
| Storage path tests added (7 new tests covering S3, MinIO, local backends) | Deployed |
| CI/CD password extraction: `cut -d= -f2` → `sed 's/^[^=]*=//' \| tr -d '[:space:]'` | Pending |
| CI/CD `ALTER ROLE` made conditional (only on first role creation) | Pending |
| DB secrets volume changed to tmpfs (secrets never on persistent disk) | Pending |
| PostgreSQL switched to `POSTGRES_PASSWORD_FILE` (reads from tmpfs volume) | Pending |
| Vault Agent healthcheck verifies both `db-secrets.env` and `postgres-password` files | Pending |
| CI/CD secret checks read from Vault Agent container instead of host filesystem | Pending |

**Future plan**: Dynamic PostgreSQL credentials via Vault database secrets engine,
GitHub Actions OIDC authentication, and auth/execution role separation.
See `docs/implementation/security/vault-dynamic-credentials-plan.md` (phases 5-8).

### Rev 2 — 2026-02-25 to 2026-03-10: RLS Expansion & Fixes

**New schemas and tables brought under RLS:**

| Migration | Schema | Tables | Change |
|-----------|--------|--------|--------|
| `20260211000003` | financial | `renter_accounts`, `owner_accounts`, `ledger_entries` | RLS + tenant isolation policies |
| `20260213000002` | engagement | All tables | `maagi_app` grants (USAGE, CRUD, sequences) |
| `20260220000002` | engagement | `engagements` | Fixed policy targeting `maagi_user` → `maagi_app` |
| `20260221000002` | sales | All tables | `maagi_app` grants |
| `20260223000002` | financial | `agency_accounts` | `maagi_app` grants |
| `20260303000002` | rental | `lease_amendments` | `maagi_app` grants |
| `20260303000004` | rental | `lease_transfers` | `maagi_app` grants |
| `20260303000006` | rental | `lease_party_events` | `maagi_app` grants |

**RLS policy fixes:**

| Migration | Change |
|-----------|--------|
| `20260201200000` | Fixed platform admin role check: slug `'platform_administrator'` → actual JWT claim `'Platform Administrator'` |
| `20260225000002` | Fixed `tenant.organizations` INSERT blocking: split into 4 operation-specific policies + self-referential bootstrap policy |
| `20260225000003` | Created `tenant.is_platform_admin()` helper supporting 7 role name variants; updated all platform admin policies |
| `20260225000004` | Added `platform_admin_update` and `platform_admin_delete` policies on `tenant.organizations` |
| `20260306000001` | Added permissive `USING (true)` policies to `user_roles` and `role_permissions` (RLS was enabled but no policy existed → blocked all access) |

**Infrastructure improvements:**

| Change | Impact |
|--------|--------|
| `SavepointConnPool` added to `tenant_context.go` | GORM's transaction wrapping creates SAVEPOINTs instead of nested transactions. Per-operation error isolation — a failed INSERT doesn't poison the outer RLS transaction. Critical for bulk imports. |
| `RunInBackgroundRLSContext()` added | Background jobs (NATS event handlers, scheduled tasks) get proper tenant-scoped RLS transactions without going through HTTP middleware. |
| Import orchestrator uses `SavepointConnPool` | Bulk CSV imports process rows individually with savepoint rollback on error, keeping the RLS transaction intact. |

**Current RLS coverage (as of 2026-03-12):**

| Metric | Value |
|--------|-------|
| RLS-enabled tables | 34+ (was 31) |
| Schemas with RLS | 12 (added: engagement, sales, financial ledger) |
| Tenant isolation policies | 34+ |
| Platform admin policies | 7 (5 readonly + 2 update/delete on organizations) |
| Helper functions | `tenant.is_platform_admin()` |
| New schemas granted to `maagi_app` | engagement, sales |

### Rev 1 — 2026-02-01: Initial RLS Implementation

Original implementation documented below. Created `maagi_app` role, enabled RLS on
31 tables across 10 schemas, implemented per-request transaction pattern with `SET LOCAL`,
dual database connections, GORM callback redirection, and comprehensive route coverage.

---

## 1. Background

### Problem Discovered

A multi-tenant data leak was found where GORM `WHERE` clauses with `OR` conditions lacked parentheses, causing SQL operator precedence to bypass the `tenant_id` filter:

```sql
-- Generated (broken): OR conditions match across ALL tenants
WHERE tenant_id = ? AND status != 'deleted' AND LOWER(first_name) LIKE ? OR LOWER(company_name) LIKE ?

-- Correct: OR group is parenthesized
WHERE tenant_id = ? AND status != 'deleted' AND (LOWER(first_name) LIKE ? OR LOWER(company_name) LIKE ?)
```

**Files fixed** (application-level):
- `internal/modules/owner/infrastructure/repositories/owner_repository.go` — `List()` and `Search()`
- `internal/modules/maintenance/infrastructure/repositories/maintenance_request_repository.go` — 2 locations
- `internal/modules/maintenance/infrastructure/repositories/work_order_repository.go` — 1 location
- `internal/modules/maintenance/infrastructure/repositories/contractor_repository.go` — specialty OR chain rewritten

### Defense in Depth: RLS

Application-level `WHERE tenant_id = ?` is the primary defense, but RLS provides a **database-level safety net** that prevents cross-tenant access even if the application has bugs (as demonstrated above).

---

## 2. Pre-Implementation State (Before Migration)

### Tables WITH RLS Enabled (8 tables, only 3 had working policies)

| Schema | Table | RLS Enabled | Policy | Status |
|--------|-------|:-----------:|--------|--------|
| tenant | organizations | ✅ | `tenant_isolation_organizations` | ⚠️ Non-functional (app never set `app.current_tenant_id`) |
| tenant | tenant_settings | ✅ | `tenant_isolation_settings` | ⚠️ Non-functional |
| user_management | users | ✅ | ❌ None | 🔴 RLS enabled but no policy = **blocks all access** unless superuser |
| user_management | roles | ✅ | ❌ None | 🔴 Same |
| user_management | role_permissions | ✅ | ❌ None | 🔴 Same |
| user_management | user_roles | ✅ | ❌ None | 🔴 Same |
| audit_management | audit_events | ✅ | `tenant_isolation_audit_events` + `system_admin_audit_access` | ⚠️ Non-functional |
| files | files | ✅ | `tenant_isolation_files` (COALESCE fallback) | ⚠️ No-op (falls back to `tenant_id = tenant_id` which is always true) |

### Critical Findings

1. The Go application **never called** `SET app.current_tenant_id = ...` on the PostgreSQL session. All existing RLS policies that relied on `current_setting('app.current_tenant_id')` were **non-functional**.
2. The `files.files` policy used a COALESCE fallback that made it a no-op.
3. The database user (`maagi_user`) is both a **superuser** and **table owner**, which bypasses RLS entirely — even with `FORCE ROW LEVEL SECURITY`.

---

## 3. Tables Requiring RLS

### Tier 1: CRITICAL — Direct tenant-scoped business data

These tables have `tenant_id` and contain sensitive multi-tenant data:

| Schema | Table | Priority | Notes |
|--------|-------|----------|-------|
| **owner** | owners | P0 | **Confirmed leak found** — owner data visible across tenants |
| **owner** | owner_groups | P0 | Group management |
| **property** | properties | P0 | Core asset data |
| **property** | units | P0 | Unit data |
| **property** | sales_listings | P0 | Business-sensitive listings |
| **property** | rental_listings | P0 | Active rental listings |
| **property** | sales_offers | P0 | Financial offers |
| **property** | rental_applications | P0 | Applicant PII |
| **property** | property_viewings | P1 | Viewing schedules |
| **rental** | leases | P0 | Contract data |
| **rental** | renters | P0 | Renter PII |
| **rental** | prospects | P1 | Prospect PII |
| **financial** | invoices | P0 | Financial records |
| **financial** | payments | P0 | Payment data |
| **financial** | transactions | P0 | Transaction records |
| **financial** | bank_accounts | P0 | Sensitive financial data |
| **financial** | expense_categories | P1 | Business configuration |
| **financial** | budgets | P1 | Financial planning |
| **maintenance** | maintenance_requests | P0 | Service requests |
| **maintenance** | work_orders | P0 | Work order data |
| **maintenance** | contractors | P0 | Vendor data |
| **maintenance** | preventive_schedules | P1 | Maintenance schedules |
| **tax** | property_tax_accounts | P0 | Tax account data (FK-based via `owner_id`) |

### Tier 2: IMPORTANT — Auth and system tables

| Schema | Table | Priority | Notes |
|--------|-------|----------|-------|
| auth | sessions | P1 | Session isolation |
| auth | api_keys | P1 | API key isolation |
| user_management | users | P0 | User data per tenant |
| user_management | roles | P1 | Tenant-specific roles |

### Tier 3: SUPPORTING — Owner sub-tables (tenant_id via FK to owners)

These tables don't have a direct `tenant_id` column but are accessible via joins to tenant-scoped parent tables. RLS on the parent table protects these indirectly, but direct queries would bypass the protection.

| Schema | Table | Parent FK | Notes |
|--------|-------|-----------|-------|
| owner | property_owners | owner.owners | Ownership links |
| owner | owner_documents | owner.owners | Documents |
| owner | owner_financial_accounts | owner.owners | Financial accounts — sensitive |
| owner | owner_payments | owner.owners | Payment records |
| owner | owner_expenses | owner.owners | Expense records |
| owner | owner_statements | owner.owners | Financial statements |
| owner | owner_rental_incomes | owner.owner_statements | Income records |
| owner | owner_adjustments | owner.owner_statements | Adjustments |
| owner | owner_communications | owner.owners | Communications |
| owner | owner_messages | owner.owners | Messages |
| owner | owner_activities | owner.owners | Activity log |
| owner | owner_group_members | owner.owner_groups | Group membership |
| owner | management_agreements | owner.owners | Legal agreements |
| owner | agreement_amendments | owner.management_agreements | Agreement changes |
| owner | agreement_notifications | owner.management_agreements | Notifications |
| owner | agreement_metrics | owner.management_agreements | Metrics |
| owner | legal_documents | owner.owners | Legal docs |
| owner | payment_schedules | owner.owners | Payment schedules |
| owner | revenue_sharing_rules | owner.owners | Revenue rules |
| owner | tenant_payment_status | owner.owners | Payment status |

### Tier 4: System-wide tables (NO RLS needed)

| Schema | Table | Reason |
|--------|-------|--------|
| user_management | permissions | Global permission catalog |
| user_management | role_permissions | Junction table (no tenant_id, RLS disabled) |
| user_management | user_roles | Junction table (no tenant_id, RLS disabled) |
| tax | country_configs | System-wide tax config |
| auth | oauth_providers | Global OAuth config |
| reporting | * | Generated reports (already tenant-scoped by query) |
| messaging | event_outbox | Internal event bus |
| messaging | event_inbox | Internal event bus |

---

## 4. Platform Administrator Cross-Tenant Access

### Current Application-Level Behavior

From `data_access.go`, the Platform Administrator (system_admin) role:

**CAN access (cross-tenant):**
- `GET /api/v1/tenants` — List tenant names
- `GET /api/v1/tenants/stats` — Aggregate statistics
- `GET /api/v1/tenants/search` — Search across tenants
- `GET /api/v1/tenants/onboarding` — Onboarding oversight
- `/api/v1/system/*` — System endpoints
- `/api/v1/users/*` — User management
- `/api/v1/roles/*` — Role management
- `/api/v1/permissions/*` — Permission management
- `/api/v1/platform/*` — Platform operations
- `/api/v1/security/*` — Security management
- `/api/v1/tenant-analytics/*` — Aggregated analytics
- `/api/v1/admin/tenant-metrics/*` — Cross-tenant metrics

**CANNOT access (blocked):**
- `/api/v1/tenants/{id}/properties` — Individual tenant business data
- `/api/v1/tenants/{id}/leases` — Individual tenant lease data
- `/api/v1/tenants/{id}/payments` — Individual tenant payment data
- `/api/v1/tenants/{id}/financial` — Individual tenant financial data
- `/api/v1/tenants/{id}/maintenance` — Individual tenant maintenance data
- `/api/v1/tenants/{id}/reports` — Individual tenant reports

### RLS Policy Design for Platform Admin

The Platform Administrator has **read-only cross-tenant access** at the database level to these tables only:

| Dataset | Access Level | RLS Policy |
|---------|-------------|------------|
| tenant.organizations | SELECT all | `platform_admin_readonly` |
| tenant.tenant_settings | SELECT all | `platform_admin_readonly` |
| user_management.users | SELECT all | `platform_admin_readonly` |
| user_management.roles | SELECT all | `platform_admin_readonly` |
| audit_management.audit_events | SELECT all | `platform_admin_readonly` |

The Platform Administrator does **NOT** have database-level access to:
- Individual owner records, financial data, or documents
- Individual property details, lease terms, or payment amounts
- Any WRITE operations on tenant business data

---

## 5. Implementation

### 5.1 Database Roles

| Role | Type | Purpose |
|------|------|---------|
| `maagi_user` | Superuser, table owner | Container setup (`POSTGRES_USER`), Goose migrations |
| `maagi_app` | Non-superuser (`NOSUPERUSER NOCREATEDB NOCREATEROLE`) | Application runtime queries, subject to RLS |

**Why two roles**: PostgreSQL superusers bypass RLS entirely, even with `FORCE ROW LEVEL SECURITY`. The application must connect as a non-superuser for RLS to be enforced.

### 5.2 Environment Variables

| Variable | Default | Purpose |
|----------|---------|---------|
| `DB_USER` | `maagi_user` | Superuser for container init + migrations |
| `DB_PASSWORD` | `maagi_password` | Superuser password |
| `DB_APP_USER` | _(empty, falls back to DB_USER)_ | App runtime user (non-superuser, RLS-enforced) |
| `DB_APP_PASSWORD` | _(empty, falls back to DB_PASSWORD)_ | App user password |

When `DB_APP_USER` is empty, the app falls back to `DB_USER` for backward compatibility.

### 5.3 Dual Database Connection (main.go)

```
Startup sequence:
1. Connect as DB_USER (maagi_user) → migrationDB — Run Goose migrations (needs superuser for DDL)
2. Connect as DB_APP_USER (maagi_app) → db (app.DB) — All runtime queries, subject to RLS
3. Store migrationDB as app.SuperDB — Used by auth/audit repos that run before authentication
4. Call sharedMiddleware.SetRLSDatabase(db) — Register app DB for per-request transaction middleware
```

**Three connection roles:**

| Connection | Variable | Used By | RLS Enforced |
|------------|----------|---------|:------------:|
| `migrationDB` / `app.SuperDB` | `DB_USER` (superuser) | Goose migrations, auth repos (login, sessions, passkeys, OTP, magic links), audit repo | ❌ Bypasses RLS |
| `db` / `app.DB` | `DB_APP_USER` (non-superuser) | All business module repositories | ✅ Subject to RLS |
| `rlsDB` (package-level) | Same as `app.DB` | `TenantContextMiddleware` opens per-request transactions from this | ✅ Subject to RLS |

**Why auth/audit repos use SuperDB:** Login, session creation, and audit writes happen before the user is authenticated, so no tenant context exists yet. These operations must bypass RLS. The `SuperDB` (superuser connection) is explicitly passed to auth module repos and the audit repository during bootstrap.

**Key bootstrap files:**
- `cmd/api/main.go` — Sets `app.SuperDB = migrationDB`, calls `SetRLSDatabase(db)`, creates auth/audit repos with SuperDB
- `cmd/api/bootstrap/modules/auth.go` — Auth module repos use `app.SuperDB` for pre-auth operations
- `cmd/api/bootstrap/application.go` — `SuperDB` field on Application struct

### 5.4 Tenant Context Propagation (Per-Request Transaction Pattern)

The tenant context flows from JWT → Gin → per-request `*sql.Tx` with `SET LOCAL` → GORM callback redirects all queries to that transaction:

```
JWT token (tenant_id, role claims)
  → AuthMiddleware / RequireAuth() extracts claims, sets in gin.Context
    → TenantContextMiddleware():
      1. Reads tenant_id and role from gin.Context
      2. Stores in context.Context via database.ContextWithTenant() / ContextWithUserRole()
      3. Opens a raw *sql.Tx from rlsDB
      4. Executes: SELECT set_config('app.current_tenant_id', $1, true),
                          set_config('app.current_user_role', $2, true)
         (SET LOCAL — scoped to this transaction only)
      5. Stores raw *sql.Tx in context via database.ContextWithRLSConn()
      6. Wraps as GORM DB and stores via database.WithTx() (for repos using GetDB())
      7. Sets c.Request context
    → Repository calls r.db.WithContext(ctx)
      → GORM callback (redirectToRLSConn) reads RLSConnFromContext(ctx)
        → Swaps db.Statement.ConnPool to the stored *sql.Tx
          → Query executes on the same connection as SET LOCAL
    → After handler completes:
      - HTTP status >= 500 or errors: rawTx.Rollback()
      - Otherwise: rawTx.Commit()
```

**Why per-request transactions (not session-scoped `set_config`):**

The initial implementation used `set_config('app.current_tenant_id', $1, false)` (session-scoped) in a GORM callback. This failed because PostgreSQL connection pooling means `set_config` and the actual query can execute on different physical connections. `SET LOCAL` with an explicit transaction guarantees the config and query share the same connection.

This pattern was derived from the existing outbox/inbox transaction pattern (`database.WithTx()` / `TxFromContext()` / `GetDB()`).

**Key files:**
- `internal/shared/infrastructure/database/tenant_context.go` — Context helpers, GORM callback (`redirectToRLSConn`), callback registration
- `internal/shared/presentation/middleware/tenant_context.go` — Per-request transaction middleware, `SetRLSDatabase()`
- `internal/shared/infrastructure/database/transaction_context.go` — `WithTx()`, `TxFromContext()`, `GetDB()` (shared with outbox/inbox)
- `internal/shared/infrastructure/database/postgres.go` — `RegisterTenantContextCallbacks()` called in `NewAppPostgresConnection()`
- `internal/modules/auth/interfaces/http/middleware/auth_middleware.go` — JWT claim extraction in RequireAuth()
- `internal/shared/presentation/middleware/auth.go` — JWT claim extraction in shared AuthMiddleware()

**GORM callback details:**
- Registered on all operations: `Query`, `Create`, `Update`, `Delete`, `Raw`
- Registered in `NewAppPostgresConnection()` (postgres.go) — must be on the same `*gorm.DB` instance that repos receive
- The callback reads `RLSConnFromContext(ctx)` and swaps `db.Statement.ConnPool` to the raw `*sql.Tx`
- No `set_config` in the callback — the middleware already called `SET LOCAL` on the transaction
- Repos using `database.GetDB(ctx, r.db)` get the GORM tx directly from context (no callback needed)
- Repos using `r.db.WithContext(ctx)` rely on the callback to redirect to the RLS transaction

### 5.5 TenantContextMiddleware Route Coverage

Every authenticated route group **must** include `TenantContextMiddleware()` after `RequireAuth()` / `AuthMiddleware()`. Without it, the request context has no RLS transaction, and the GORM callback has nothing to redirect to — queries execute on the default connection pool without tenant isolation.

**Exceptions:** Auth module routes (login, passkey, session) intentionally skip `TenantContextMiddleware` because they use `SuperDB` (superuser connection) for pre-auth operations.

| Module | Route File | Auth Middleware | TenantContext | Status |
|--------|-----------|-----------------|:-------------:|:------:|
| **Property** | `property/presentation/routes/property_routes.go` | `sharedMiddleware.AuthMiddleware()` | ✅ | ✅ |
| **Owner** | `owner/presentation/routes/owner_routes.go` | `sharedMiddleware.AuthMiddleware()` | ✅ | ✅ |
| **Tax** | `tax/presentation/routes/tax_routes.go` (2 groups) | `sharedMiddleware.AuthMiddleware()` | ✅ | ✅ |
| **Rental** | `rental/presentation/routes/rental_routes.go` | `authMiddleware.RequireAuth()` | ✅ | ✅ |
| **Financial** | `financial/presentation/routes/financial_routes.go` | `authMiddle.RequireAuth()` | ✅ | ✅ |
| **Maintenance** | `maintenance/presentation/routes/maintenance_routes.go` | `authMiddleware.RequireAuth()` | ✅ | ✅ |
| **Notifications** | `notifications/presentation/routes/notification_routes.go` | `authMiddle.RequireAuth()` | ✅ | ✅ |
| **Files** | `files/presentation/routes/file_routes.go` (2 groups) | `authMiddleware.RequireAuth()` | ✅ | ✅ |
| **Reporting** | `reporting/api/routes/reporting_routes.go` | `authMiddleware.RequireAuth()` | ✅ | ✅ |
| **Invoice** | `invoice/interfaces/http/routes/html_template_routes.go` | `authMiddleware.RequireAuth()` | ✅ | ✅ |
| **Documents** | `bootstrap/modules/documents.go` | `authMiddleware.RequireAuth()` | ✅ | ✅ |
| **Import** | `bootstrap/modules/import.go` | `authMiddleware.RequireAuth()` | ✅ | ✅ |
| **Messaging** | `bootstrap/modules/messaging.go` | `authMw.RequireAuth()` | ✅ | ✅ |
| **Scheduling** | `bootstrap/modules/scheduling.go` | `authMiddleware.RequireAuth()` | ✅ | ✅ |
| **User** | `bootstrap/modules/user.go` (3 groups) | `authMw.RequireAuth()` | ✅ | ✅ |
| **Auth** | `auth/interfaces/http/routes.go` (3 groups) | `authMiddleware.RequireAuth()` | ❌ (intentional) | ✅ SuperDB |

### 5.6 Migration File

**File**: `internal/infrastructure/database/migrations/20260201160000_enable_rls_tenant_isolation.sql`

Executed automatically via Goose on app startup. Steps:

1. **Create `maagi_app` role** (idempotent with `IF NOT EXISTS`)
2. **Grant permissions** on all 17 schemas — `SELECT, INSERT, UPDATE, DELETE` on all existing tables + `ALTER DEFAULT PRIVILEGES` for future tables
3. **Create `set_tenant_context()` / `clear_tenant_context()` functions** in public schema
4. **Enable RLS + FORCE RLS** on 25 Tier 1 business tables + create `tenant_isolation` policies
5. **Platform admin read-only policies** on 5 administrative tables
6. **Fix broken existing policies**: user_management (add missing policies), files (fix no-op COALESCE)
7. **Disable RLS on junction tables** without tenant_id (`role_permissions`, `user_roles`)

**Goose compatibility**: All `DO $$...$$` and `CREATE FUNCTION...$$...$$` blocks wrapped with `-- +goose StatementBegin` / `-- +goose StatementEnd` to prevent Goose from splitting on semicolons inside dollar-quoted strings.

### 5.7 RLS Policy Template

All Tier 1 tables use the same policy:

```sql
ALTER TABLE {schema}.{table} ENABLE ROW LEVEL SECURITY;
ALTER TABLE {schema}.{table} FORCE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON {schema}.{table}
    FOR ALL USING (
        tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID
    );
```

- `FORCE ROW LEVEL SECURITY` — Enforces RLS even for the table owner (but NOT superusers)
- `current_setting('app.current_tenant_id', true)` — The `true` returns empty string instead of error when not set
- `NULLIF(..., '')::UUID` — Converts empty string to NULL, which fails the equality check → returns 0 rows (safe default)

---

## 6. Verification Results (2026-02-01)

### Database State After Migration

**`maagi_app` role:**
| Attribute | Value |
|-----------|-------|
| `rolsuper` | `false` |
| `rolcanlogin` | `true` |
| `rolcreatedb` | `false` |

**RLS-enabled tables**: 31

**RLS policies**: 36 (31 `tenant_isolation` + 5 `platform_admin_readonly`)

### Tenant Isolation Tests (as `maagi_app`)

| Test | Expected | Actual | Status |
|------|----------|--------|--------|
| `SELECT COUNT(*) FROM owner.owners` (no context) | 0 rows | **0 rows** | ✅ |
| Set context to UAT LLC → `SELECT COUNT(*)` | UAT LLC only | **109 rows** | ✅ |
| Set context to Demo Company → `SELECT COUNT(*)` | Demo Company only | **118 rows** | ✅ |
| Celcap search with UAT LLC context | 1 row (UAT LLC only) | **1 row** | ✅ |

### Cross-Tenant Leak Regression Test

The original bug: searching for "celcap" returned 3 entries from 3 different tenants (MAAGI Demo Company, AGIRE Group SARL, UAT LLC) due to unparenthesized OR.

**Before fix**: 3 rows (cross-tenant leak)
**After application-level fix** (parenthesized OR): 1 row
**After RLS enforcement**: Even if the OR fix were reverted, RLS would block cross-tenant rows → 1 row

---

## 7. Risk Assessment

| Risk | Severity | Mitigation | Status |
|------|----------|------------|--------|
| App connects as superuser (bypasses RLS) | HIGH | Dual-connection: migrations as `maagi_user`, app as `maagi_app` | ✅ Resolved |
| App doesn't set `app.current_tenant_id` | HIGH | `TenantContextMiddleware` opens per-request transaction with `SET LOCAL` | ✅ Resolved |
| Connection pool reuses sessions with stale context | HIGH | Per-request `*sql.Tx` with `SET LOCAL` (transaction-scoped, not session-scoped). GORM callback redirects all queries to the transaction. | ✅ Resolved |
| Pre-auth routes need DB access without tenant | HIGH | Auth/audit repos use `SuperDB` (superuser), bypassing RLS intentionally | ✅ Resolved |
| Route group missing `TenantContextMiddleware` | HIGH | Comprehensive audit of all route groups — every authenticated group has middleware. See Section 5.5. | ✅ Resolved |
| GORM callbacks not registered on app DB | MEDIUM | `RegisterTenantContextCallbacks()` called in `NewAppPostgresConnection()`, same instance repos receive | ✅ Resolved |
| RLS breaks existing queries | MEDIUM | Tested core flows; fallback to `DB_USER` if `DB_APP_USER` empty | ✅ Mitigated |
| Performance impact of RLS + per-request transactions | LOW | UUID equality checks are fast; `set_config` is in-memory; transaction overhead minimal | ✅ Acceptable |
| Future migrations need superuser | LOW | Migration connection uses `DB_USER` (superuser), separate from app | ✅ Resolved |
| Future tables missing grants | LOW | `ALTER DEFAULT PRIVILEGES` auto-grants to `maagi_app` | ✅ Resolved |
| Future route groups missing `TenantContextMiddleware` | MEDIUM | Document pattern in this audit; consider lint rule to detect `RequireAuth()` without `TenantContextMiddleware()` | ⚠️ Manual review |

---

## 8. Action Items

### Completed
- ✅ Fixed unparenthesized OR clauses in 5 repository files
- ✅ Documented all tables requiring RLS
- ✅ Verified `maagi_user` is superuser + table owner (bypasses RLS)
- ✅ Created `maagi_app` non-superuser role via migration
- ✅ Created RLS migration with 31 tables, 36 policies
- ✅ Added dual-connection setup (`DB_USER` for migrations, `DB_APP_USER` for app)
- ✅ Added `SuperDB` (superuser connection) for auth/audit repos that run before authentication
- ✅ Implemented per-request transaction pattern with `SET LOCAL` in `TenantContextMiddleware`
- ✅ Added GORM callback (`redirectToRLSConn`) to swap `ConnPool` to the per-request `*sql.Tx`
- ✅ Registered callbacks in `NewAppPostgresConnection()` (same DB instance repos use)
- ✅ Added `TenantContextMiddleware()` to all authenticated route groups (16 modules, see Section 5.5)
- ✅ Verified RLS enforcement with tenant isolation tests
- ✅ Verified cross-tenant leak is blocked at database level
- ✅ Verified dashboard KPIs (units, renters, leases, owners, properties) return correct tenant-scoped data

### Issues Encountered During Implementation

1. **Login failure** — Auth repos queried RLS-protected tables without tenant context. Fixed by using `SuperDB` for auth/audit repos.
2. **Empty dashboard (0 results)** — Initial `set_config(..., false)` approach failed because connection pooling dispatched `set_config` and the actual query to different connections. Fixed by switching to per-request `*sql.Tx` with `SET LOCAL`.
3. **Callbacks not firing** — `RegisterTenantContextCallbacks()` was only called in `NewDatabase()` (connection.go), but `main.go` uses `NewAppPostgresConnection()` (postgres.go). Fixed by adding the registration call to `NewAppPostgresConnection()`.
4. **Partial data (some modules showing 0)** — Several route groups were missing `TenantContextMiddleware()`. Fixed by comprehensive audit and adding middleware to all authenticated routes (rental, financial, maintenance, notifications, files, reporting, invoice, documents, import, messaging, scheduling, user).

### Long-term
- [ ] Add `tenant_id` to Tier 3 sub-tables for direct RLS protection
- [ ] Add RLS integration tests to CI/CD
- [ ] Audit all GORM `.Where()` calls with OR for proper parenthesization (automated lint rule)
- [ ] Add lint rule to detect `RequireAuth()` without `TenantContextMiddleware()` in route groups
- ✅ Updated production deployment with `DB_APP_USER` and `DB_APP_PASSWORD` configuration:
  - `configs/deployment/env.template` — Added `DB_APP_USER` and `DB_APP_PASSWORD` variables
  - `.github/workflows/deploy-vps.yml` — Added `DB_APP_PASSWORD` secret substitution
  - `.github/workflows/deploy-vps-self-hosted.yml` — Added `DB_APP_PASSWORD` secret substitution
- ✅ `maagi_app` password managed via Vault KV v2 (no longer in GitHub secrets)
- ✅ `SavepointConnPool` for per-operation error isolation within RLS transactions
- ✅ `RunInBackgroundRLSContext()` for async operations with proper tenant scoping
- ✅ `tenant.is_platform_admin()` helper supporting all role name variants
- [ ] Separate auth/execution roles: `maagi_app` → authenticator-only, new `app_user` (NOLOGIN) holds grants — see `vault-dynamic-credentials-plan.md` Phase 8.1
- [ ] Dedicated `migration_role` to replace superuser for DDL — see Phase 8.3
- [ ] `app_readonly` role for reporting and backup — see Phase 8.2
- [ ] `app.current_tenant()` helper function to DRY the 34+ inline `NULLIF(current_setting(...))` expressions — see Phase 8.4
- [ ] Dynamic PostgreSQL credentials via Vault database secrets engine — see Phase 5
