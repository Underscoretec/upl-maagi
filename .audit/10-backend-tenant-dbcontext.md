# Phase 1 — backend slice `tenant-dbcontext`

## Status: complete

Commit audited: `4a1761f32`. Static audit only. Finding prefix `TEN-`. Scratch: `.audit/scratch/tenant-dbcontext/` (`policies.tsv` = every RLS policy, `uniq.py` = global-unique scan, `secdef.py`).

## 1. Scope covered
- `internal/shared/infrastructure/database/**` — every non-test file read (`pgx_unit_of_work.go`, `pgx_tenant_context.go`, `pgx_tx_context.go`, `pgx_tx_manager.go`, `pgx_pilot_pool.go`, `pgx_dynamic_creds.go`, `tenant_context.go`, `postgres.go`, `errors.go`).
- Middleware: `shared/presentation/middleware/{tenant_context,tenant_status,data_access,plan_module,ip_rate_limit,change_reason,auth}.go`; middleware A `RequireAuth` (`auth/interfaces/http/middleware/auth_middleware.go:70-152`) for how tenant/role reach the context.
- Pools/roles: `cmd/api/main.go:170-225`, `cmd/api/bootstrap/application.go`, `cmd/api/bootstrap/router.go`, `internal/shared/config/config.go` (DSN/role selection), `.env*.example`, `configs/deployment/env.template`, `docker-compose.{dev,vps,production-app}.yml`, `deploy-production-hetzner.yml` (role variables only), `scripts/dev-bootstrap-db.sh` (role attributes), River pool (`financial/infrastructure/jobs/river_runtime.go`, `river_host.go`).
- Repo-wide greps for session-level GUC/role (`set_config(…,false)`, `SET ROLE` without LOCAL, `SET SESSION`), GORM / lib-pq pools, `RunInBackgroundRLSContext`, every `SuperPgxPool` / `RunInSuperTx` / `GetMigrationDSN` consumer.
- RLS schema: baseline `20261103201816_baseline_schema.sql` + 15 later migrations — all 185 policies extracted, the 4 non-FORCE tables, `USING (true)` tables, no-RLS tenant tables, global UNIQUE constraints on tenant tables, grants, trigger `identity.validate_user_role_assignment`.
- SECURITY DEFINER: all 32 functions (31 baseline + `financial.lookup_payment_link_by_hash`), `search_path`, EXECUTE grants, Go callers of the by-ID / by-email / by-token lookups.
- Tenant module: all route files, `tenant_handler.go`, `onboarding_handler.go`, `tenant_settings_{catalogs,config,generation,versions}_handler.go`, `customizations_entity_write_handler.go`, tenant services (lifecycle, query, onboarding, status cache), `tenant_repository.go`, `helpers_sqlc.go`, bootstrap `cmd/api/bootstrap/modules/tenant.go`; `internal/shared/numbering/**`; event path `tenant.created` → `user/infrastructure/events/user_event_handlers.go` → `UserProvisioningService`.
- Skipped: `registration_handler.go` / `system_admin_handler.go` in `tenant/interfaces/http` (not wired to any route — grep for constructors finds none), Swagger annotations, resolver internals (read-only L0/L1 merge), `config_knob_apply.go` value semantics.

## 2. Summary table

| ID | Severity | Area | Title | Confidence |
|---|---|---|---|---|
| TEN-01 | Critical | Tenant isolation / AuthZ | Platform-admin power (RLS `platform_admin_*`, `SystemAdminOnlyMiddleware`, status-check skip) keyed on the role *display name* "Platform Administrator", which agency admins can create or rename to | Likely |
| TEN-02 | High | DB / RLS | `financial.payment_batches` / `payment_batch_rows` policies read the never-set GUC `app.current_tenant` → owner payment batches broken under the prod role | Confirmed |
| TEN-03 | High | AuthZ | `POST /tenants` and `/tenants/express` open to every authenticated persona: bypass the self-signup kill switch, free choice of plan, enrol any existing user as owner | Confirmed |
| TEN-04 | High | AuthZ | Agency settings, agency profile, onboarding, lease numbering and per-entity config writes are open to renter / owner / vendor tokens; bypasses the agency-admin gate on `PATCH /settings/config` | Confirmed |
| TEN-05 | Medium | DB config | RLS silently off when `DB_APP_USER` / `DB_EXECUTION_ROLE` are unset; no startup guard | Confirmed (code) |
| TEN-06 | Medium | Tx consistency | Per-request `PgxUoW` committed after the response is written: 4xx after partial writes commit; commit failure after a 2xx is invisible | Confirmed |
| TEN-07 | Medium | DB / RLS | `identity.user_roles` / `identity.role_permissions` are `FOR ALL USING (true)`; the tenant-alignment trigger only warns | Confirmed |
| TEN-08 | Medium | DB schema | Global UNIQUE on tenant-scoped business numbers (lease_number, payment_number/reference, renter_code, property_code, statement_number, expense_categories.code, …) → cross-tenant collisions and existence oracle | Confirmed |
| TEN-09 | Medium | Info disclosure | `GET /tenants/current` returns the whole agency aggregate (integrations[].config, payment_methods[].details, billing info) to renter / owner / vendor | Confirmed (exposure) / Needs verification (content) |
| TEN-10 | Medium | Error handling | Raw `err.Error()` (DB errors) in `details` of 41 tenant-module 500s; `handleError` type-switch turns wrapped validation errors into 500 | Confirmed |
| TEN-11 | Medium | AuthZ | `DataAccessMiddleware` role-name lists don't match the seeded role names (`Finance Manager` / `finance_manager` never matched) → finance-manager restrictions never apply | Confirmed |
| TEN-12 | Low | Tenant status | Suspension check fails open on lookup error, is skipped for any role *named* like a platform admin, per-process 30 s cache | Confirmed |
| TEN-13 | Low | DB / GUC | Session-scoped `audit.set_tenant_context` on pinned SuperPgxPool connections, cleared best-effort with the request ctx | Confirmed |
| TEN-14 | Low | DB / RLS | 4 tables RLS-enabled without FORCE (no current bypass) | Confirmed |
| TEN-15 | Low | DB | 29 of 32 SECURITY DEFINER functions keep the default PUBLIC EXECUTE (search_path is pinned on all 32) | Confirmed |
| TEN-16 | Low | Tenant isolation design | "No tenant in ctx ⇒ cross-tenant/system read" fallbacks (`inCtxRLSTx`, tenant-schedule `FindByID`) | Confirmed |
| TEN-17 | Low | Concurrency | Numbering `UpdateScheme` archive/save/counter-reset are separate transactions; `StartingNumber` can rewind counters | Confirmed |
| TEN-18 | Info | DB context | No session-level GUC/role on shared pools; GORM and `RunInBackgroundRLSContext` gone; River pool's session `SET ROLE` is safe | Confirmed |
| TEN-19 | Info | Docs/comments | Stale comments in the DB-context layer (pilot pool "not wired", GORM coexistence, `PgxTxManager.role` = SET LOCAL ROLE) | Confirmed |

## 3. Findings

### TEN-01 | Critical | Tenant isolation / AuthZ | Platform-admin power keyed on the role display name "Platform Administrator", which agency admins control
**Evidence:**
- RLS: baseline `:27977,27983,27989` (`tenant.organizations` SELECT/UPDATE/DELETE) and SELECT on `identity.users`, `identity.roles`, `audit.audit_events`: `USING ((app.current_user_role() = 'Platform Administrator'::text))`.
- The GUC is `claims.Roles[0]` (`auth_middleware.go:126-133` → `tenant_context.go:55-58,122` → `pgx_unit_of_work.go:44`), and `Roles` is built from each role's **Name** then Slug (`auth/application/services/authentication_service.go:568-580`).
- `SystemAdminOnlyMiddleware` / `isSystemAdmin` (`data_access.go:296-305,451-493`) accept any role string "Platform Administrator" / "System Admin" / "system_admin" / … anywhere in the list; `TenantContextMiddleware` skips the suspension check for them (`tenant_context.go:70-93`).
- Nothing reserves those names: `RoleManagementService.CreateRole` checks slug uniqueness only (`user/application/services/role_management_service.go:100-160`); `ValidateUserRoleAssignment` guards `Slug == "platform_admin"` and `IsSystem && Category=="system"` only (`user/domain/user_role_validator.go:20-72`); `PUT /roles/:id` (rename) and `POST /roles` are gated by `roles:update` / `roles:create`, which agency owners/admins hold.
**Impact:** An agency administrator creates (or renames an own role to) "Platform Administrator" and assigns it to a user of their own agency. That user then (a) passes every `SystemAdminOnly` route — `/admin/tenants/*` (list/update/suspend/delete/**reset data** of any tenant), `/admin/config/platform` (L0 config for all tenants), outbox DLQ, platform health — and (b) if it is the user's first role, gets the `platform_admin_*` RLS policies: read every tenant's users and roles, audit events, and update/delete any organization. Chained with TEN-03, any renter of any agency can mint their own agency (and thus be its owner) first. Cross-tenant read + destructive write across the whole platform.
**Confidence:** Likely — the DB policy, GUC source, middleware and the missing reservation are confirmed; not traced: the exact Casbin grant of `roles:create|update|assign` to `agency_owner`/`agency_admin` in each template, and the ordering of `user.Roles` (only matters for the RLS half; the middleware half needs the role anywhere in the list). Overlaps lead L1 (auth-user slice).
**Suggested direction:** Key platform-admin status on an immutable server-side attribute (system-tenant membership + system role id/slug), never on a display name; reserve system role names/slugs at create/rename; set a dedicated boolean GUC from that attribute instead of the role name.

### TEN-02 | High | DB / RLS | `financial.payment_batches` / `payment_batch_rows` RLS keyed on a GUC the app never sets
**Evidence:** baseline `:26223,26235`
```sql
CREATE POLICY payment_batches_tenant_isolation ON financial.payment_batches
  USING ((tenant_id = (current_setting('app.current_tenant'::text, true))::uuid));
```
The app only sets `app.current_tenant_id` (`pgx_unit_of_work.go:44`). Repos run on the pilot pool via `InTenantTx` (`financial/infrastructure/repositories/payment_batch_repository.go:73,112,137,154,206`; `owner/infrastructure/repositories/owner_payment_batch_writer.go:56,81`). Grants: `app_user` SELECT/INSERT/UPDATE/DELETE (`:29611,29618`).
**Impact:** Under `SET LOCAL ROLE app_user` (prod/staging: NOBYPASSRLS, not the table owner) every SELECT returns zero rows and every INSERT/UPDATE fails "new row violates row-level security policy". Dev (superuser login, empty `DB_EXECUTION_ROLE`) hides it. The identical bug on `disbursement` / `payment_destination` was fixed in archived `20260525000004_fix_disbursement_rls_setting_name.sql`; these two tables were missed. Fail-closed (no leak) but the owner payment-batch flow is broken; both tables also lack FORCE.
**Confidence:** Confirmed (policy text + GUC name + call path); the runtime symptom needs a prod-role DB to observe.
**Suggested direction:** Recreate both policies on `app.current_tenant()` with FORCE RLS, as the disbursement fix did.

### TEN-03 | High | AuthZ | Tenant creation open to every authenticated persona
**Evidence:** `tenant/presentation/routes/tenant_routes.go:77-83` (RequireAuth + TenantContext only). `RegisterTenant` checks `IsSelfSignupEnabled()` (`tenant_handler.go:61-67`, default off) but `CreateTenant` / `CreateTenantExpress` (`:70-117`) don't. Plan from body → `NewTenantWithOptions` (`domain/tenant.go:540-557`) → `plan_code` (`tenant_repository.go` `planCodeOrDefault`). `admin_email` from body → `tenant.created` outbox event (`tenant_service_lifecycle.go:84-150,249-270`) → `UserProvisioningService` gives an **existing active user** an owner membership (`user/application/services/user_provisioning_service.go:148-160,484-545`).
**Impact:** A renter, vendor or property_owner token (or any other agency's user) can create unlimited agencies on `enterprise` (unlimited users/properties, white-label) while self-signup is disabled platform-wide (`/tenants/register` returns 403). Using their own email as `admin_email` they become the new agency's owner (the stepping stone for TEN-01). Using a victim's email silently enrols that user as owner of an attacker agency and emails them (phishing, tenant-switcher pollution). Domain-uniqueness pre-check `ExistsByDomain` runs RLS-scoped to the caller's tenant (`inCtxRLSTx`, `helpers_sqlc.go:139-150`), so a taken domain surfaces as a 500 with the raw unique-violation text (TEN-10).
**Confidence:** Confirmed (route → handler → service → repo/outbox → provisioning handler).
**Suggested direction:** Restrict tenant creation to platform admins (or the same self-signup flag with email-ownership proof), ignore client-chosen plans, and never auto-enrol an existing user without their acceptance.

### TEN-04 | High | AuthZ | Agency configuration and profile writes reachable by renter / property_owner / vendor tokens
**Evidence:** Route groups use only `RequireAuth` + `TenantContextMiddleware` (+ `RequireChangeReason`), no `DataAccessMiddleware` (persona default-deny lives there, `data_access.go:191`) and no permission gate; no global authz middleware on the engine (`bootstrap/router.go:49-79`, `register_routes.go:340-341`):
- `tenant_routes.go:152-180` — `PATCH /settings/accounting-settings`, `/lease-defaults`, `/renter-payment-policy`, `/control-center-close`, `/generation-schedules`, `PUT /settings/fee-catalog`, `PUT /settings/payment-method-catalog`. Handlers (`tenant_settings_config.go:19-80,83-205,288-365,366+`, `tenant_settings_catalogs.go:113-273`) take tenant from the JWT and write with no role check (the comment at `tenant_settings_catalogs.go:195-199` says so deliberately).
- `tenant_routes.go:99-107` — `PUT /tenants/current/basics` (agency name, legal name, tax ID, phone, email, address used on documents), `PUT /current/setup-preferences`, `POST /current/complete-onboarding` (sets `Status = active` unconditionally, `onboarding_service.go:594-640`). Only `/current/subscription` has `AgencyAdminOnlyMiddleware`.
- `tenant_routes.go:117-126` — deprecated `PUT /tenants/current/lease-numbering` + `/confirm` (rental `LeaseNumberingHandler`, no gate) can rewind the lease counter; the canonical `/numbering/:type` PUT is gated `financial:update` (`numbering_routes.go:38,41`).
- `config_routes.go:61-66` — `PATCH /settings/config?entity_type=&entity_id=` → `PatchEntityConfig` (`customizations_entity_write_handler.go`) checks the entity belongs to the tenant and blocks only `RolePlatformAdmin` knobs; knobs whose registry `MinRole` is `agency_admin` (`shared/customizations/registry.go:67,94-146`) are writable per lease/unit/property by anyone.
- Contrast: the generic tenant-level `PATCH /settings/config` requires `CallerIsAgencyAdmin` (`config_routes.go:63-66`), and history/rollback are `AgencyAdminOnly` — the typed endpoints write the same keys without that gate.
**Impact:** Inside one agency, a renter can zero or reshape the fee catalog and first-payment composition, enable/disable payment methods (or add custom codes), allow partial/over-payments, change due day/grace days on their own lease via L3 config, switch owner-statement attribution, rename the agency and change its tax ID / contact details printed on invoices and receipts, and reset lease numbering. Owners and vendors can do the same. Money-affecting configuration integrity is lost.
**Confidence:** Confirmed (routes → handlers → repo writes traced; no check in between).
**Suggested direction:** Put `AgencyAdminOnlyMiddleware` (or the Casbin `settings:*` permission) on every `/settings/*` and `/tenants/current/*` write and enforce registry `MinRole` on the L3 path; apply persona default-deny to these groups.

### TEN-05 | Medium | DB config | RLS silently off when `DB_APP_USER` / `DB_EXECUTION_ROLE` are unset; no startup guard
**Evidence:** `config.go:143-147` default both to `""`; `GetAppDatabaseDSN` falls back to `DB_USER` (`config.go:285-300`); `docker-compose.production-app.yml:46-48` and `docker-compose.vps.yml:79-81` default to empty; `DB_USER` is the container's `POSTGRES_USER` (superuser). `beginTenantTx` skips `SET LOCAL ROLE` when empty (`pgx_unit_of_work.go:37`). No boot check of `rolsuper` / `rolbypassrls` on the pilot pool's login (grep finds none outside archived migrations).
**Impact:** A host that omits the two variables runs every request as a superuser: every RLS policy is ignored, and every no-tenant fallback (TEN-16) returns all tenants' rows. Prod workflow sets them (`deploy-production-hetzner.yml:706-707`), `configs/deployment/env.template:13-19` and the `.env*.example` files set them; the risk is the fail-open default and the absence of a guard. When `executionRole` is empty and the login is `maagi_app` (no superuser, owns nothing) RLS still holds — `maagi_app` is a member of `app_user` with `INHERIT FALSE` (`scripts/dev-bootstrap-db.sh:35`), so queries would fail on privileges rather than bypass.
**Confidence:** Confirmed (code); each host's real env Needs verification.
**Suggested direction:** Refuse to start outside development when the app pool's login is superuser/BYPASSRLS or `DB_EXECUTION_ROLE` is empty.

### TEN-06 | Medium | Tx consistency | `PgxUoW` committed after the response is written
**Evidence:** `shared/presentation/middleware/tenant_context.go:139-153`
```go
c.Next()
if c.Writer.Status() >= http.StatusInternalServerError || len(c.Errors) > 0 { _ = uow.Rollback(...) }
else if uow != nil { if err := uow.Commit(...); err != nil { log.Printf(...); _ = uow.Rollback(...) } }
```
**Impact:** A handler that writes through `RequestTx` and then returns 400/404/409 commits the partial work. A commit failure (serialization, deferred FK, lost connection) after a 200/201 body has gone out leaves the client believing the write succeeded. Only handlers using `RequestTx` are affected (others use self-contained `RunInTenantTx`).
**Confidence:** Confirmed (middleware); which handlers write then 4xx Needs verification per module.
**Suggested direction:** Roll back on any non-2xx, and commit before writing the body (or buffer the response) so commit errors become 5xx.

### TEN-07 | Medium | DB / RLS | `identity.user_roles` and `identity.role_permissions` are `FOR ALL USING (true)`; alignment trigger only warns
**Evidence:** baseline `:26757,26811`. Trigger `identity.validate_user_role_assignment()` (`:1335-1369`) only `RAISE WARNING`, and as SECURITY INVOKER it cannot see another tenant's role under RLS (NULL comparison → no warning either).
**Impact:** The database does not stop a tenant-scoped transaction from reading every user↔role mapping of every tenant, deleting them, or linking a user to another tenant's role (incl. the system tenant's roles). Protection rests entirely on the user module loading the role under RLS before assigning. Amplifies TEN-01.
**Confidence:** Confirmed (schema); exploitability in the role-assign / role-permission endpoints Needs verification (auth-user slice).
**Suggested direction:** Make the trigger raise (SECURITY DEFINER lookup of both tenant ids) and key the policies on the parent user's / role's tenant.

### TEN-08 | Medium | DB schema | Global UNIQUE constraints on tenant-scoped business numbers
**Evidence:** `.audit/scratch/tenant-dbcontext/uniq.py` output, e.g. `rental.leases leases_lease_number_key UNIQUE (lease_number)` (baseline `:15491`), `financial.payments` `payment_number` / `payment_reference`, `rental.renters idx_renters_renter_code`, `property.properties idx_property_code_unique_non_null`, `owner.owner_statements statement_number`, `financial.{commissions,revenues,transactions}` numbers, `maintenance.work_orders work_order_number`, `financial.expense_categories code`, `tax.tax_notices notice_number`, `storage.files file_name`. Numbering is tenant-configurable (`shared/numbering`, e.g. `{PREFIX}-{YYYY}-{SEQ}`).
**Impact:** Two agencies on the same template collide: the second agency's create fails (500, see TEN-10) — a cross-tenant denial of service — and the unique-violation detail ("Key (lease_number)=(…) already exists") is an existence oracle for another tenant's numbers. `expense_categories.code` globally unique blocks every other agency from reusing a code.
**Confidence:** Confirmed (schema); collision frequency depends on templates in use.
**Suggested direction:** Make these constraints `(tenant_id, …)`; keep global uniqueness only where a public lookup needs it (e.g. payment reference) and generate those with enough entropy.

### TEN-09 | Medium | Info disclosure | `GET /tenants/current` returns the whole agency aggregate to every persona
**Evidence:** `tenant_routes.go:94` (auth-only) → `GetCurrentTenant` (`tenant_handler.go:217-249`) → `tenantToDTO` (`tenant_service.go:449-483`) includes `Settings`, `BillingInfo`, `PaymentMethods` (`Details map[string]interface{}`), `Integrations` (`Config map[string]interface{}`) (`domain/tenant.go:313-372,410-416`).
**Impact:** Renter / owner / vendor tokens read the agency's billing contact, saved payment-method details and integration configs (payment-gateway / portal / accounting configs are designed to live in `Integration.Config`). If any secret is stored there it is exposed to every external user of the agency. `BillingInfo.TaxRate` is a `float64`.
**Confidence:** Confirmed exposure; whether those maps hold secrets in practice Needs verification (data).
**Suggested direction:** Return a persona-appropriate projection (name, branding, locale) to non-staff and never serialize integration/payment-method configs.

### TEN-10 | Medium | Error handling | Raw DB errors in client responses; wrapped domain errors become 500
**Evidence:** `presentation.SendErrorResponse` copies `err.Error()` into `details` (`shared/presentation/errors.go:53-64`); 41 call sites in the tenant module pass the raw error on 500s (e.g. `tenant_settings_catalogs.go:132,165,175,236`). `TenantHandler.handleError` (`tenant_handler.go:641-652`) uses a type switch, so `fmt.Errorf("transaction failed: %w", domain.ValidationError)` falls to 500 with the full chain.
**Impact:** Clients see SQL text, constraint names and key values (feeds TEN-08's oracle); client errors surface as 500.
**Confidence:** Confirmed.
**Suggested direction:** Map with `errors.As`, log the cause, return a stable code without `details` for 5xx.

### TEN-11 | Medium | AuthZ | `DataAccessMiddleware` role lists don't match the seeded role names
**Evidence:** `data_access.go:318-325` `isFinancialManager` accepts "Agency Financial Manager" / "Financial Manager" / "financial_manager"; the seeded role is name "Finance Manager", slug "finance_manager" (`configs/roles/real-estate-professional.yaml:327-328`).
**Impact:** The finance-manager confinement (financial paths only, read-only owners, `data_access.go:135-168`) never applies on any route using `DataAccessMiddleware`; the finance manager falls through to the generic path. Within-tenant privilege broader than designed (Casbin may still restrict where enabled).
**Confidence:** Confirmed (string mismatch); net effect depends on Casbin grants for that role.
**Suggested direction:** Drive these checks from slugs in one shared definition (as done for agency admin in `domain.IsAgencyAdminRole`).

### TEN-12 | Low | Tenant status | Suspension enforcement gaps
**Evidence:** `tenant_context.go:94-111` — lookup error ⇒ "allowing request"; platform-admin skip by role name (see TEN-01); `tenant_status_cache.go` per-process map, TTL 30 s, invalidated by NATS subscribers (`register_routes.go:604-611`) — with several replicas only the consuming replica evicts. Middleware B tokens without `tenant_id` skip the check entirely (`tenant_context.go:61-66`).
**Impact:** A suspended agency keeps working during DB hiccups and for up to 30 s per replica after suspension; `complete-onboarding` (TEN-04) re-sets `status = active` if reached.
**Confidence:** Confirmed.
**Suggested direction:** Fail closed on lookup errors (or serve stale-but-known status), and stop `CompleteOnboarding` from overwriting non-onboarding statuses.

### TEN-13 | Low | DB / GUC | Session-scoped `audit.set_tenant_context` on pooled super-pool connections
**Evidence:** `audit/infrastructure/repositories/postgres_audit_repository.go:57,74,186-189,385-388,510-513`; SQL functions use `set_config(…, false)` (baseline `:696-698,754`) and are granted to `app_user`/`maagi_app`.
**Impact:** If the request ctx is cancelled, the deferred `clear_tenant_context` fails and the connection returns to SuperPgxPool still carrying `app.current_tenant_id`. Low impact because SuperPgxPool bypasses RLS (the comment "for RLS policies" is misleading — audit reads rely only on explicit `tenant_id` predicates). Any future use on the pilot pool would leak tenant context to the next borrower.
**Confidence:** Confirmed.
**Suggested direction:** Use tx-local `set_config(…, true)` inside a tx and REVOKE the session-scoped functions from app roles.

### TEN-14 | Low | DB / RLS | 4 tables RLS-enabled but not FORCE
**Evidence:** `financial.historical_commission_rates`, `financial.payment_batch_rows`, `financial.payment_batches`, `owner.renter_payment_status`. The baseline has no `OWNER TO` and runs as `migration_role` (BYPASSRLS) → owner is `migration_role` (or the `DB_USER` superuser on the fallback path).
**Impact:** FORCE only matters when the querying role owns the table; `maagi_app`/`app_user` never does in any documented topology, so no current bypass. `historical_commission_rates` casts the raw GUC without `NULLIF`, so an empty-string GUC raises instead of returning no rows. (`renter_payment_status` has a correct `USING … WITH CHECK` on `app.current_tenant()`.)
**Confidence:** Confirmed.
**Suggested direction:** Add FORCE and use `app.current_tenant()` everywhere.

### TEN-15 | Low | DB | SECURITY DEFINER functions keep PUBLIC EXECUTE
**Evidence:** Only `app.find_permission_by_slug`, `app.list_role_permissions` (baseline `:28267,28275`) and `financial.lookup_payment_link_by_hash` (`20261115113810_payment_links.sql:106`) `REVOKE … FROM PUBLIC`; the other 29 rely on default PUBLIC EXECUTE. All 32 pin `search_path` (`pg_catalog` + own schema). 
**Impact:** Any DB role with schema USAGE (incl. `app_readonly`) can call cross-tenant lookups such as `identity.find_user_memberships_by_email`, `tenant.lookup_tenant_by_id`, `tax.get_tax_account_by_id`. Today every Go caller passes server-derived ids (see §5), so exposure is limited to DB-role compromise.
**Confidence:** Confirmed.
**Suggested direction:** `REVOKE EXECUTE … FROM PUBLIC` on all of them and grant only to `app_user`.

### TEN-16 | Low | Tenant isolation design | "No tenant in ctx ⇒ cross-tenant read" fallbacks
**Evidence:** `tenant/infrastructure/repositories/helpers_sqlc.go:139-150` (`inCtxRLSTx` → `RunInSystemTx` when ctx has no tenant); `shared/infrastructure/repositories/postgres_tenant_schedule_repository.go:72-90` (`FindByID` → SECURITY DEFINER `messaging.get_tenant_schedule_by_id` when ctx has no tenant). Under `app_user` + FORCE RLS a system tx returns nothing, but under a superuser login (TEN-05) it returns every tenant's rows, and the schedule path is cross-tenant in every environment.
**Impact:** Isolation depends on every HTTP path keeping the tenant in ctx. Today HTTP routes reach these with a tenant (middleware A always sets it; `RunNow` uses `FindByIDAndTenant`), so no exploitable path found.
**Confidence:** Confirmed (pattern); no reachable request path found.
**Suggested direction:** Split explicit `…System` methods for workers and make request-path methods fail closed on a missing tenant.

### TEN-17 | Low | Concurrency | Numbering scheme update is not atomic; counters can be rewound
**Evidence:** `shared/numbering/service.go:50-82` — `GetActiveScheme`, `ArchiveScheme`, `SaveScheme`, `SetSequenceValue` each run their own `InTenantTx` (`pgx_pool_repository.go:43-157`) unless the request opened a UoW tx. `SetSequenceValue` does `ON CONFLICT … DO UPDATE SET next_value = EXCLUDED.next_value` (can lower it). `NextSequenceValue` itself is a race-safe UPSERT…RETURNING.
**Impact:** A failure between archive and save leaves no active scheme (silent fallback to default); concurrent updates can both pass the partial unique index check order and one fails 500. Rewinding the counter produces duplicate invoice numbers that `uq_invoices_tenant_number` rejects (invoice creation 500s) — reachable by any persona through the deprecated lease-numbering route (TEN-04).
**Confidence:** Confirmed.
**Suggested direction:** Run the update in one tenant tx and refuse a starting number below the current counter.

### TEN-18 | Info | DB context | What holds at the DB-context layer
- No session-level GUC or role on any shared pool: the only `set_config` calls in Go are tx-local (`pgx_unit_of_work.go:44`, `reporting/.../rls_aggregation_runner.go:55`); the only non-LOCAL `SET ROLE` is the River pool `AfterConnect` (`river_runtime.go:73-81`), which is a dedicated pool where every borrower wants `app_user` and no tenant GUC is ever set — safe. Session-scoped GUCs exist only in the audit SQL functions (TEN-13).
- No GORM or lib/pq app pool remains (`gorm.io` absent from `go.mod`; `sql.Open` only in migrate/seed CLIs and test factories). `RunInBackgroundRLSContext` / `RunInSystemContext` exist only in comments.
- `RunInTenantTx` / `PgxUoW.Tx` fail closed on an empty tenant (`pgx_tenant_context.go:55-57`, `pgx_unit_of_work.go:78-80`).
- Event / job handlers take the tenant from the event envelope or job args written by the app itself and run `RunInTenantTx` with it (e.g. `user/infrastructure/events/user_event_handlers.go:86-96` via `BackgroundRLSRunner`); outbox writes enlist in the ambient pgx tx (`outbox/store.go:97-102`). NATS is bound to 127.0.0.1 in prod/vps compose. Trust in tenant ids therefore equals trust in the app's own writers.
- RLS correctness depends on the tenant id *argument*: repos accept `tenantID` parameters and scope the tx to whatever is passed (e.g. `tenant_repository_settings.go:52,73`). Every tenant-module request path passes the JWT tenant; admin paths pass `:id` behind `SystemAdminOnly` (see TEN-01).
- `IPRateLimit` uses `c.ClientIP()` with trusted proxies limited to private ranges (`bootstrap/router.go:25`) — not spoofable from outside; per-process only. `RequireChangeReason` reads at most 2 MiB and truncates reasons at 500 bytes (may split a UTF-8 rune). `RequireModule` (plan gating) is intentionally fail-open when unwired.

### TEN-19 | Info | Docs/comments | Stale or misleading comments in the DB-context layer
- `pgx_pilot_pool.go:62-67` TODO says the pool is "intentionally NOT wired yet"; it is the only app pool (`cmd/api/main.go:192`).
- `pgx_unit_of_work.go:15-25` and `RequestTx` doc describe coexistence with a GORM/lib-pq request tx and point jobs to `RunInBackgroundRLSContext`, which no longer exist.
- `pgx_tx_manager.go:19-21` calls `role` "the SET LOCAL ROLE applied to each tx"; it is passed as the `app.current_user_role` GUC (`InTenantTx(..., m.role, ...)`), and is empty for the tenant services, so service transactions carry an empty role GUC.

## 4. AuthZ matrix (tenant module + settings/config route groups)

All groups use middleware A `RequireAuth` (`register_routes.go:151`) + `TenantContextMiddleware`; none uses `DataAccessMiddleware`, so the persona route policy never runs. ✅ blocked / ❌ reachable / ⚠️ partial.

| Route group | Route-level gate | Handler/service check | renter | owner | vendor | other tenant |
|---|---|---|---|---|---|---|
| `POST /tenants/register` (`tenant_routes.go:20`) | public | `self_signup_enabled` flag (default off) | n/a | n/a | n/a | n/a (creates new tenant) |
| `POST /tenants`, `/tenants/express` (`:82-83`) | auth only | none (TEN-03) | ❌ | ❌ | ❌ | n/a — creates a new tenant |
| `GET /tenants/templates` (`:86`) | auth only | static data | ✅ harmless | ✅ | ✅ | ✅ |
| `GET /tenants/current` (`:94`) | auth only | tenant from JWT | ❌ full aggregate (TEN-09) | ❌ | ❌ | ✅ own tenant only |
| `PUT /tenants/current/{basics,setup-preferences}`, `POST /current/complete-onboarding` (`:99-107`) | auth only | tenant from JWT, no role check | ❌ | ❌ | ❌ | ✅ |
| `PUT /tenants/current/subscription` (`:105`) | `AgencyAdminOnly` | — | ✅ | ✅ | ✅ | ✅ |
| `GET /tenants/current/onboarding-state` (`:106`) | auth only | tenant from JWT | ⚠️ read | ⚠️ | ⚠️ | ✅ |
| `/tenants/current/lease-numbering*` (deprecated, `:122-126`) | auth only | none | ❌ (PUT/confirm) | ❌ | ❌ | ✅ |
| `/settings/{accounting-settings,lease-defaults,renter-payment-policy,control-center-close,generation-schedules}` PATCH, `/settings/{fee-catalog,payment-method-catalog}` PUT (`:152-180`) | auth + `RequireChangeReason` | none (TEN-04) | ❌ | ❌ | ❌ | ✅ |
| `GET /settings/{generation-schedules,payment-method-catalog,renter-document-culture,financial/effective,ui-schemas*,dial-code}` | auth only | tenant from JWT | ⚠️ reads agency config | ⚠️ | ⚠️ | ✅ |
| `PATCH /settings/config` (tenant L2) (`config_routes.go:61-66`) | auth + reason | `CallerIsAgencyAdmin` | ✅ | ✅ | ✅ | ✅ |
| `PATCH /settings/config?entity_type=&entity_id=` (L3) | auth + reason | entity ∈ tenant; only platform-admin knobs blocked | ❌ any lease/unit/property of the agency | ❌ | ❌ | ✅ (`ownership.Exists` with JWT tenant) |
| `GET/POST /settings/config/{history,rollback}` | `AgencyAdminOnly` | — | ✅ | ✅ | ✅ | ✅ |
| `GET /settings/config/{schema,effective}` | auth only | tenant from JWT | ⚠️ read | ⚠️ | ⚠️ | ✅ |
| `/admin/tenants/*` (`tenant_routes.go:27-74`), `/admin/config/*` (`config_routes.go:78-99`) | `SystemAdminOnly` (role-name based) | RLS `platform_admin_*` for reads/writes on `tenant.organizations` | ✅ unless role forged (TEN-01) | ✅ (TEN-01) | ✅ (TEN-01) | ❌ via TEN-01 |
| `/numbering/:documentType` (`financial/presentation/routes/numbering_routes.go:27-41`) | auth + DataAccess; PUT/confirm `financial:update` | tenant from JWT | ✅ (persona deny + perm) | ✅ | ✅ | ✅ |

## 5. SuperPgxPool and SECURITY DEFINER caller inventory

**SuperPgxPool** (login = migration DSN, no `SET ROLE` → RLS bypassed; `cmd/api/main.go:209-213`):
| Consumer | Wiring | Tenant data on behalf of a request? |
|---|---|---|
| Auth user repo (bypass mode) + role repo, session, policy, magic-link, password-reset repos | `bootstrap/modules/auth.go:97-102` | Yes — login/refresh/OTP/passkey and `AuthorizationService` reads by **token** user id; tenant-less by design. Passkey `DELETE/PUT /auth/passkey/credentials/:id` re-check `credential.UserID == caller` (`passkey_service.go:787-828`) ✅. Rest → auth slice. |
| Tenant login reader, tenant switch reader | `auth.go:151`, `register_routes.go:477,488` | Yes — SECURITY DEFINER lookups by caller email / token user; switch requires a user row or membership for the caller's email in the target tenant (`tenant_switching_service.go:127-200`). |
| Permission cache (`RunInSuperTx`) | `auth.go:164-168` | Per-user permission cache keyed by token user. |
| OTP / passkey credential / passkey session / session repos | `register_routes.go:440-493` | Pre-auth flows. |
| Audit repository | `register_routes.go:505` | Writes every audit event; reads filter by explicit `tenant_id` predicate (`postgres_audit_repository.go:264,410,520`) — the caller-supplied tenant must come from the token (audit/reporting slice). |
| Outbox store | `bootstrap/application.go:163` | Publisher/cleanup only; request writes enlist in the ambient pilot tx (`outbox/store.go:97-102`). |
| Health telemetry writers (api_call_logs, security_events) | `main.go:219-221` | Writes only. |
| Tenant-health / platform-analytics repos | `health/interfaces/http/routes/health_routes.go:39` | Cross-tenant aggregates behind `SystemAdminOnly` → exposed by TEN-01. |
| Role-permission self-heal | `bootstrap/modules/user.go:428` | Startup goroutine. |
| Ledger invariant count | `cmd/api/init_modules.go:258` | Startup, count only. |

**SECURITY DEFINER callers** — all 32 pin `search_path`; none found taking a request-supplied id that returns another tenant's data:
- `tax.get_tax_account_by_id` → only `MarkInstallmentsDue` (River `installment_due_worker.go:57`) ✅; `tax.list_property_tax_accounts_by_ids` → `tax_reminder_reader.go:90` (worker) ✅.
- `messaging.get_tenant_schedule_by_id` → `FindByID` only when ctx has no tenant (TEN-16); HTTP `RunNow` uses `FindByIDAndTenant` ✅.
- `identity.lookup_role_with_permissions` → switch-tenant with the membership's own `role_id` ✅. `identity.find_user_memberships_by_email` / `find_user_tenant_ids_by_email` → login discovery / switch with caller's or submitted email (enumeration question → auth slice).
- `tenant.lookup_tenant_by_id` / `lookup_tenant_name` → switch-tenant after membership resolution, Temporal reconciler, login ✅.
- `financial.lookup_payment_tenant_by_reference` → public webhook, reference from provider payload, before signature check (L7, financial slice). `financial.lookup_payment_link_by_hash` → public link token hash ✅.
- `identity/rental.lookup_invitation_tenant`, `identity.lookup_activation_code` → secret tokens/hashes ✅.
- `audit.set_tenant_context` / `clear_tenant_context` → TEN-13. `audit.validate_tenant_access`, `identity.lookup_session_by_refresh_token` → no Go caller.

## 6. Cross-module leads
1. **TEN-01 chain (auth-user slice):** confirm `roles:create|update|assign` grants for `agency_owner`/`agency_admin`, that `PUT /roles/:id` can rename baseline roles, and `user.Roles` ordering; also `tenant_memberships.role_id` writes (can a membership point at a system-tenant role?).
2. **user/auth:** `identity.user_roles`/`role_permissions` writes with body `role_id`/`permission_id` — DB won't stop cross-tenant links (TEN-07).
3. **financial-payments (L7):** `lookup_payment_tenant_by_reference` relies on globally unique `payments.payment_reference` (TEN-08) and runs before signature verification.
4. **owner slice:** payment batches non-functional under prod role (TEN-02) — check whether owner payout flows silently skip batches.
5. **audit/reporting slice:** audit read APIs on SuperPgxPool depend entirely on the caller-supplied `tenantID` argument; verify it is the token tenant for every route.
6. **rental:** deprecated `/tenants/current/lease-numbering` handler (rental package) is ungated; `leases.lease_number` is globally unique.
7. **All modules:** any handler using `RequestTx` that writes then returns 4xx commits (TEN-06); `SendErrorResponse` leaks `err.Error()` platform-wide (TEN-10).
8. **user module logging:** `TenantCreatedHandler` logs full event payload incl. admin email/names at INFO (`user_event_handlers.go:139-152`, "DEBUG" lines).

## 7. Doc vs code mismatches
1. `00-map.md` §3 says 36 SECURITY DEFINER functions; there are 32 (31 baseline + `financial.lookup_payment_link_by_hash`) — the 36 count includes COMMENT lines.
2. `pgx_pilot_pool.go:62-67` says the pool is not wired; it is the only app pool (`main.go:192`).
3. `pgx_unit_of_work.go` / `RequestTx` docs reference a coexisting GORM request tx and `RunInBackgroundRLSContext`; both are gone.
4. `pgx_tx_manager.go:19-21` documents `role` as SET LOCAL ROLE; it is the role GUC.
5. `postgres_audit_repository.go:23-31` says the session GUC is "for RLS policies"; the repo runs on SuperPgxPool, which bypasses RLS.
6. `tenant_routes.go:81` comment "authenticated users can create new tenants" vs the self-signup flag (default off) that gates only `/tenants/register`.
7. `tenant_settings_catalogs.go:195-199` states fee/payment-method catalog writes are intentionally "authenticated + tenant-context only", contradicting `config_routes.go:56-66` ("Agency-level settings are the agency administrator's").
8. Swagger `@Router` paths in `tenant_settings_*` still say `/tenants/current/...` while routes are `/settings/...`.
9. CLAUDE.md / `.env.production.example` describe `DB_EXECUTION_ROLE` as "forces SET ROLE on every query"; it is skipped entirely when empty, and the prod/vps compose files default it to empty.

## 8. Not verified statically
- Real values of `DB_APP_USER` / `DB_EXECUTION_ROLE` / `DB_MIGRATION_USER` on staging and prod hosts, and live role attributes (`rolsuper`, `rolbypassrls`, ownership) — needs `\du` and `pg_tables.tableowner` on each DB.
- Whether `manual/20260520000001_revoke_app_user_ledger_writes.sql` was applied anywhere.
- Runtime confirmation that payment-batch inserts fail under `app_user` (TEN-02) — needs a prod-role DB.
- Casbin policy contents for `roles:*` per template and role ordering in the JWT (TEN-01 confidence).
- Whether `organizations.integrations[].config` / `payment_methods[].details` contain secrets in real data (TEN-09).
- Which `RequestTx` handlers write before returning 4xx (TEN-06).
- Multi-replica behaviour of the status-cache invalidation consumers (TEN-12).
