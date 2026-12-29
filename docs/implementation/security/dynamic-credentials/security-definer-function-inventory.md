# MAAGI Database SECURITY DEFINER Function Inventory

Rev 46 (2026-12-27): one function dropped. `tax.list_pending_installments_due_within` (#25) is removed with the installment-due sweep it served (property tax P0.4e, `20261227065057`): instalments belong to yearly tax files, so the sweep that drafted owner expenses for instalments without one is retired. `tax.list_property_tax_accounts_by_ids` stays (tax reminders).

Rev 45 (2026-12-28): + `financial.find_owners_without_account` (owners with an active engagement and no open ledger account across agencies, for the startup pass that opens their accounts, `20261229055134`).

Rev 44 (2026-12-19): no new function. `tax.list_pending_installments_due_within` (#25) now leaves out instalments that belong to a yearly tax file (`dossier_id IS NOT NULL`, property tax P0.2, `20261219084249`): the installment-due sweep no longer drafts owner expenses for them. Signature, owner, `search_path` and grant unchanged.

Rev 43 (2026-12-13): no new function. The installment-due sweep (`ConsolidatedTaxService.MarkInstallmentsDue`) now resolves each installment's account through `tax.list_property_tax_accounts_by_ids` (#27) — `tax.tax_installments.tax_account_id` references `tax.property_tax_accounts`, so its old lookup through `tax.get_tax_account_by_id` (#28, over the legacy `tax.tax_accounts`) never matched. #28 has no production caller left (only its own integration test). Also corrected: #27 was never renamed to `list_property_tax_account_owners` — the live name is still `list_property_tax_accounts_by_ids`.

Rev 42 (2026-11-27): + `engagement.find_due_tax_fees` (yearly tax management fee across agencies, `20261127112424`).

Rev 41 (2026-11-27): + `engagement.find_due_scheduled_engagements` (daily engagement handover across agencies, `20261127105922`).

Rev 40 (2026-11-23): + `reporting.find_expired_report_results` (report result cleanup across agencies after `reporting.report_executions` came under RLS, `20261123180112`).

Rev 39 (2026-11-15): + `financial.lookup_payment_link_by_hash` (public payment links, `20261115113810`).

Last updated: 2026-11-05 (Rev 38 — refreshed for the config-schema-consolidation **schema renames** + the **migration-baseline cutover**. The current authoritative function set is regenerated from the live cut-over dev DB (`SELECT … FROM pg_proc WHERE prosecdef`). **Schema-rename map** applied to every function below: `user_management.*` **+** `auth.*` → **`identity.*`** (the two schemas were merged into one); `audit_management.*` → `audit.*`. (`financial`, `messaging`, `rental`, `tax`, `tenant`, `app` unchanged.) **Count moved 30 → 31:** +1 new `financial.list_tenants_with_open_promises()`; the former `tax.list_property_tax_accounts_by_ids(uuid[])` is now `tax.list_property_tax_account_owners(uuid[])` (renamed, same role). The **"Authoritative current function set"** table immediately below is the source of truth; the historical "Master table" + "Per-function detail" further down retain their rich per-function notes but use the PRE-rename schema names — read them with the rename map via the banner there. Companion refreshed too — see rls-table-inventory.md Rev 38.)

Last updated: 2026-10-03

> **How this was generated:** by scanning every Goose migration in
> `internal/infrastructure/database/migrations/*.sql`, the consolidated
> `internal/infrastructure/database/sqlc/schema.sql` (the sqlc / pg_dump-style
> snapshot that reflects the *applied* state of all migrations), and every Go
> caller (`git grep -i "security definer"` + per-function name greps). Where a
> function was later `CREATE OR REPLACE`d, the **latest** definition (as it
> appears in `schema.sql`) is the one documented here. `schema.sql` is current
> through the newest function-defining migration (`20260924012715`), so it is
> authoritative for the live shape of each function.
>
> Companion document: [`rls-table-inventory.md`](./rls-table-inventory.md) —
> the table-level RLS inventory. The "SECURITY DEFINER Functions (Controlled
> RLS Bypass)" section there is a subset of this document; this file is the
> exhaustive superset (31 functions vs. the 6 highlighted there).

## Overview

A `SECURITY DEFINER` function executes with the privileges of the function
**owner** rather than the calling role. In MAAGI that matters because the
runtime app role (`app_user`, reached via `SET ROLE` from `maagi_app`) is
`NOBYPASSRLS`, and every tenant-scoped table has `FORCE ROW LEVEL SECURITY`.
A plain query issued by `app_user` with no `app.current_tenant_id` set (or set
to the wrong tenant) sees **zero rows** — silently. `SECURITY DEFINER`
functions are the codebase's sanctioned, narrow escape hatch for the handful of
operations that legitimately must cross (or precede) the tenant boundary:

- **Pre-auth lookups** — login, token refresh, invitation/activation
  acceptance. No `app.current_tenant_id` exists yet because the user is not
  authenticated, so RLS would filter everything.
- **Cross-tenant reads by design** — the Temporal statement-schedule
  reconciler, the recurring-expense sweep, and the tenant-schedule cron all
  iterate over *all* tenants from a single system context.
- **Multi-tenant switching** — resolving a user's memberships/roles in a
  *target* tenant before the RLS context for that tenant is established.
- **Global-catalog reads under FORCE RLS** — permission catalog rows and
  effective role permissions, which FORCE RLS on `user_management` would
  otherwise hide.
- **RLS plumbing helpers** — `app.current_tenant()` / `app.current_user_role()`
  are themselves `SECURITY DEFINER` so the policy predicates can read the
  session GUCs through a single hardened accessor.

After migration `20260614231327_create_migration_role_and_transfer_ownership.sql`
these functions are owned by `migration_role` (LOGIN, NOINHERIT, **BYPASSRLS**).
`SECURITY DEFINER` semantics survive the ownership transfer, so the definer's
`BYPASSRLS` attribute is what actually makes the bypass effective at call time.

### Count

**31 `SECURITY DEFINER` functions** across 8 schemas (`app`, `audit`,
`financial`, `identity`, `messaging`, `rental`, `tax`, `tenant`). Post-rename the
count of distinct schemas dropped from 9 to 8 because `auth` + `user_management`
merged into **`identity`**.

> Not counted (deliberately `SECURITY INVOKER` — the default — despite living
> next to the definer set): `tenant.is_platform_admin()` and all the
> `*_updated_at` / trigger / partition / cleanup helpers. They read only session
> GUCs or operate on the caller's own rows, so they do not need definer rights.
> (The old `public.set_tenant_context()` / `public.clear_tenant_context()` were
> **dropped** in the baseline-cutover public-hygiene step; the audit path's
> `audit.set_tenant_context` / `clear_tenant_context` are the live ones and ARE
> counted. `public.revoke_expired_cross_tenant_access()` was relocated to
> `identity` and is `SECURITY INVOKER`, still not counted.)
>
> Also not counted: `CREATE OR REPLACE FUNCTION app.current_tenant()` statements
> found in `internal/shared/integration_tests/**/*_test.go` — these are
> test-harness redefinitions that stand up the helper inside an ephemeral
> testcontainer, not production objects.

---

## Authoritative current function set (Rev 38 — live DB)

Source of truth, regenerated from `pg_proc WHERE prosecdef` on the cut-over dev DB. Schema names are the NEW (post-rename) names. The Master table + Per-function detail below carry the richer per-function narrative under the pre-rename names — map with the rename table in the Rev 38 header.

| # | Function | Args | Group |
|---|----------|------|-------|
| 1 | `app.current_tenant` | `()` | RLS accessor |
| 2 | `app.current_user_role` | `()` | RLS accessor |
| 3 | `app.find_permission_by_slug` | `(p_slug text)` | Global-catalog read |
| 4 | `app.list_role_permissions` | `(p_role_id uuid)` | Global-catalog read |
| 5 | `audit.set_tenant_context` | `(tenant_uuid uuid)` | Audit session GUC |
| 6 | `audit.clear_tenant_context` | `()` | Audit session GUC |
| 7 | `audit.validate_tenant_access` | `(check_tenant_id uuid)` | Audit guard |
| 8 | `financial.list_due_recurring_expense_schedules` | `(p_as_of timestamptz, p_limit int)` | Cross-tenant sweep |
| 9 | `financial.list_stuck_pending_payments` | `(p_before timestamptz, p_limit int)` | Cross-tenant sweep |
| 10 | `financial.list_tenants_with_open_promises` | `()` | Cross-tenant sweep **(NEW since Rev 37)** |
| 11 | `financial.lookup_payment_tenant_by_reference` | `(p_reference text)` | Pre-tenant webhook |
| 12 | `identity.find_user_auth_context` | `(p_user_id uuid)` | Multi-tenant switch *(was user_management)* |
| 13 | `identity.find_user_memberships_by_email` | `(p_email text)` | Pre-auth *(was user_management)* |
| 14 | `identity.find_user_tenant_ids_by_email` | `(p_email text)` | Pre-auth *(was user_management)* |
| 15 | `identity.lookup_activation_code` | `(p_code_hash varchar)` | Pre-auth *(was user_management)* |
| 16 | `identity.lookup_invitation_tenant` | `(p_token text)` | Pre-auth *(was user_management)* |
| 17 | `identity.lookup_role_with_permissions` | `(p_role_id uuid)` | Multi-tenant switch *(was user_management)* |
| 18 | `identity.lookup_session_by_refresh_token` | `(p_token text)` | Pre-auth token refresh *(was `auth`)* |
| 19 | `messaging.get_tenant_schedule_by_id` | `(p_id uuid)` | Cross-tenant scheduler |
| 20 | `messaging.list_active_tenant_schedules` | `()` | Cross-tenant scheduler |
| 21 | `messaging.list_due_tenant_schedules` | `(p_before timestamptz)` | Cross-tenant scheduler |
| 22 | `messaging.list_expired_published_announcements` | `(p_now timestamptz)` | Cross-tenant River job |
| 23 | `messaging.list_scheduled_announcements_due` | `(p_now timestamptz)` | Cross-tenant River job |
| 24 | `rental.lookup_invitation_tenant` | `(p_token text)` | Pre-auth renter invite |
| 25 | `tax.get_tax_account_by_id` | `(p_id uuid)` | Cross-tenant sweep — **no production caller since 2026-12-13** (sweep moved to #28) |
| 26 | `tax.list_installments_for_reminders` | `(p_statuses text[], p_due_from timestamptz, p_due_to timestamptz)` | Cross-tenant reminder |
| 27 | ~~`tax.list_pending_installments_due_within`~~ (dropped Rev 46) | `(p_cutoff timestamptz)` | Cross-tenant sweep (retired) |
| 28 | `tax.list_property_tax_accounts_by_ids` | `(p_ids uuid[])` | Cross-tenant reminder + installment-due sweep (never renamed — an earlier revision of this table listed it as `list_property_tax_account_owners`) |
| 29 | `tenant.list_tenants_for_workflow_reconciler` | `()` | Broadest bypass (reconciler) |
| 30 | `tenant.lookup_tenant_by_id` | `(p_tenant_id uuid)` | Multi-tenant switch |
| 31 | `financial.lookup_payment_link_by_hash` | `(p_token_hash text)` | Pre-tenant public payment link **(NEW 2026-11-15)** |
| 32 | `reporting.find_expired_report_results` | `(p_now timestamptz, p_limit int)` | System job: report result cleanup across agencies **(NEW 2026-11-23)** |
| 33 | `engagement.find_due_scheduled_engagements` | `(p_as_of date, p_limit int)` | System job: daily engagement handover across agencies **(NEW 2026-11-27)** |
| 34 | `engagement.find_due_tax_fees` | `(p_as_of date, p_limit int)` | System job: yearly tax management fee across agencies **(NEW 2026-11-27)** |
| 35 | `financial.find_owners_without_account` | `(p_limit int)` | Startup pass: owners with an active engagement and no open ledger account, across agencies **(NEW 2026-12-28)** |
| 31 | `tenant.lookup_tenant_name` | `(p_tenant_id uuid)` | Pre-auth login |

---

## Master table

> **⚠ Historical — schema names below predate the Rev 38 rename.** Rows retained for their rich per-function notes (migration, body, callers, posture). Apply the rename map to read them against the current DB: `user_management.*` **+** `auth.*` → **`identity.*`** · `audit_management.*` → `audit.*`. This table lists the 30 functions as of Rev 37; the 31st (`financial.list_tenants_with_open_promises()`) and the `tax.list_property_tax_accounts_by_ids` → `list_property_tax_account_owners` rename are captured in the "Authoritative current function set" table above.

| # | Function (schema.fn) | Args → Returns | Defining migration (latest) | Purpose / RLS boundary crossed | Go callers | `search_path` pinned? |
|---|----------------------|----------------|-----------------------------|--------------------------------|-----------|:---------------------:|
| 1 | `app.current_tenant()` | `() → uuid` | `20260312000001` | RLS policy accessor: reads `app.current_tenant_id` GUC via `NULLIF+::uuid`. Called by every `tenant_isolation` policy. | RLS policies (SQL); no direct Go caller | ✅ `pg_catalog` |
| 2 | `app.current_user_role()` | `() → text` | `20260312000001` | RLS policy accessor: reads `app.current_user_role` GUC. | RLS policies / `tenant.is_platform_admin` | ✅ `pg_catalog` |
| 3 | `app.find_permission_by_slug(text)` | `(p_slug) → user_management.permissions` | `20260512000001` | Reads the global permission catalog under FORCE RLS on `user_management.permissions`. | `permission_repository_impl.go` `FindBySlugBypassRLS` | ✅ `pg_catalog, public` |
| 4 | `app.list_role_permissions(uuid)` | `(p_role_id) → SETOF user_management.permissions` | `20260512000004` | Cross-tenant read of a role's **effective** permissions (walks `parent_role_id` chain + global catalog rows) under FORCE RLS. | `role_repository.go` `ListRolePermissionsBypassRLS`; `shared/authz/repo_loader.go`; `role_management_service.go` | ✅ `pg_catalog, public` |
| 5 | `audit_management.set_tenant_context(uuid)` | `(tenant_uuid) → void` | `20250912000002`, hardened `20260923182947` | Sets `app.current_tenant_id` session GUC for the audit write path (session-scoped, not LOCAL). | `postgres_audit_repository.go` | ✅ `pg_catalog` |
| 6 | `audit_management.clear_tenant_context()` | `() → void` | `20250912000002`, hardened `20260923182947` | Clears the audit session GUCs. | `postgres_audit_repository.go` | ✅ `pg_catalog` |
| 7 | `audit_management.validate_tenant_access(uuid)` | `(check_tenant_id) → boolean` | `20250912000002`, hardened `20260923182947` | Guard: raises unless session tenant matches (or role is system_admin / bypass flag set). | `postgres_audit_repository.go` | ✅ `pg_catalog` |
| 8 | `auth.lookup_session_by_refresh_token(text)` | `(p_token) → TABLE(...)` | `20260428000004` | Pre-auth: resolve a session on the **public** `/auth/refresh` endpoint (no tenant context yet). | `SessionRepository.FindByToken` (auth) | ✅ `pg_catalog, auth` |
| 9 | `financial.list_due_recurring_expense_schedules(timestamptz, int)` | `(p_as_of, p_limit) → SETOF financial.recurring_expense_schedules` | `20260907185609` | Cross-tenant sweep: active schedules due for generation, oldest first, for the recurring-expense scheduler running as NOBYPASSRLS `app_user`. | `recurring_expense_schedule_sqlc_reader.go` / `recurring_expense_schedule_repository.go` | ✅ `pg_catalog, financial` |
| 10 | `messaging.get_tenant_schedule_by_id(uuid)` | `(p_id) → SETOF messaging.tenant_schedules` | `20260916185544` | Cross-tenant single-schedule fetch for the scheduler. | `postgres_tenant_schedule_repository.go` (via scheduling sqlc) | ✅ `pg_catalog, messaging` |
| 11 | `messaging.list_active_tenant_schedules()` | `() → SETOF messaging.tenant_schedules` | `20260916185544` | Cross-tenant: all active schedules at startup cron registration. | `postgres_tenant_schedule_repository.go` `FindAllActive` | ✅ `pg_catalog, messaging` |
| 12 | `messaging.list_due_tenant_schedules(timestamptz)` | `(p_before) → SETOF messaging.tenant_schedules` | `20260916185544` | Cross-tenant: schedules whose `next_run_at <= p_before` on each cron tick. | `postgres_tenant_schedule_repository.go` `FindActiveSchedulesDueForExecution` | ✅ `pg_catalog, messaging` |
| 13 | `rental.lookup_invitation_tenant(text)` | `(p_token) → TABLE(tenant_id, renter_id)` | `20260328000001` | Pre-auth: resolve tenant from a renter invitation token (public endpoint). | `renter_pgx_queries.go` `LookupInvitationTenant`; `renter_handler.go` | ✅ `pg_catalog, rental` |
| 14 | `tenant.list_tenants_for_workflow_reconciler()` | `() → TABLE(id, status, tenant_type, temporal_enabled, statement_day_of_month)` | `20260614202042` (created `20260614192416`) | **Broadest bypass:** reads *all* rows of `tenant.organizations` for the Temporal statement-schedule reconciler. | `bootstrap/modules/recurring_invoice_wiring.go`; `bootstrap/modules/temporal.go` | ✅ `pg_catalog, tenant` |
| 15 | `tenant.lookup_tenant_by_id(uuid)` | `(p_tenant_id) → TABLE(id, name, agency_type, status)` | `20260330000001` | Multi-tenant switch: resolve a target tenant's summary before its RLS context exists. | `tenant_switching_service.go` via `TenantSwitchReader` (`tenant_switch_reader.go`) | ✅ `pg_catalog, tenant` |
| 16 | `tenant.lookup_tenant_name(uuid)` | `(p_tenant_id) → text` | `20260328000002` | Pre-auth: tenant name during multi-tenant login; filters out inactive/suspended. | `authentication_service.lookupTenantNameBypassRLS`; `discovery_service.go`; `tenant_login_reader.go` | ✅ `pg_catalog, tenant` |
| 17 | `user_management.find_user_auth_context(uuid)` | `(p_user_id) → TABLE(...)` | `20260330000003` | Multi-tenant switch: load a target-tenant user's full auth context (user + role + permissions) under FORCE RLS. | `tenant_switching_service.go` `loadTargetTenantUser` | ✅ `pg_catalog, user_management` |
| 18 | `user_management.find_user_memberships_by_email(text)` | `(p_email) → TABLE(user_id, tenant_id, role_id, membership_status)` | `20260428000003` | Pre-auth: active tenant memberships for an email across tenants (multi-tenant login). | `tenant_membership_repository.go` `FindActiveByEmail` | ✅ `pg_catalog, user_management` |
| 19 | `user_management.find_user_tenant_ids_by_email(text)` | `(p_email) → TABLE(user_id, tenant_id, primary_role_id, status)` | `20260330000002` | Pre-auth: all tenant IDs owning an active user record for an email. | `user_repository.go` `emailRefs` | ✅ `pg_catalog, user_management` |
| 20 | `user_management.lookup_activation_code(varchar)` | `(p_code_hash) → TABLE(...)` | `20260404000003` | Pre-auth: resolve an activation code by hash for account activation. | `activation_code_repository.go` `FindByCodeHash` | ✅ `pg_catalog, user_management` |
| 21 | `user_management.lookup_invitation_tenant(text)` | `(p_token) → TABLE(tenant_id, invitation_id)` | `20260328000001` | Pre-auth: resolve tenant from a team-invitation token (public endpoint). | `team_invitation_repository.go` `LookupInvitationTenant` | ✅ `pg_catalog, user_management` |
| 22 | `user_management.lookup_role_with_permissions(uuid)` | `(p_role_id) → TABLE(...)` | `20260430000002` | Multi-tenant switch: role + permission slugs by ID; bypasses FORCE RLS on `user_management.roles`. | `tenant_switching_service.go` `applyMembershipRole` | ✅ `pg_catalog, user_management` |
| 23 | `financial.lookup_payment_tenant_by_reference(text)` | `(p_reference) → TABLE(tenant_id, payment_id)` | `20260924001024` | Pre-tenant: resolve the owning tenant + payment id from a payment_number for an UNAUTHENTICATED mobile-money webhook (no tenant context yet); caller then sets RLS context and re-reads. Returns only two ids. | `payment_webhook_tenant_resolver.go` `TenantForPaymentReference` (financial) | ✅ `pg_catalog, financial` |
| 24 | `financial.list_stuck_pending_payments(timestamptz, int)` | `(p_before, p_limit) → TABLE(id, tenant_id, provider)` | `20260924012715` | Cross-tenant: pending/processing payments older than p_before, for the reconciliation sweeper (P0-4) running on the background scheduler with no tenant in scope. Returns only ids + provider (no payment data). | `payment_reconciliation_reader.go` `ListStuckPending` (financial) | ✅ `pg_catalog, financial` |
| 25 | ~~`tax.list_pending_installments_due_within(timestamptz)`~~ dropped `20261227065057` | `(p_cutoff) → SETOF tax.tax_installments` | `20261003074810`, `20261219084249` | Cross-tenant: pending installments without a yearly tax file due on/before p_cutoff for the Phase-6 installment-due sweeper (TaxInstallmentDueScheduler) running as NOBYPASSRLS `app_user` with no tenant GUC. `tax.tax_installments` is FORCE RLS. | `tax_installment_repository.go` `FindPendingDueWithin` (tax) | ✅ `pg_catalog, tax` |
| 26 | `tax.list_installments_for_reminders(text[], timestamptz, timestamptz)` | `(p_statuses, p_due_from, p_due_to) → SETOF tax.tax_installments` | `20261003165402` | Cross-tenant: installments filtered by `payment_status = ANY(p_statuses)` + nullable due-date window, for the tax reminder scheduler (upcoming/overdue/escalation) running cross-tenant. | `tax_reminder_reader.go` `findForReminders` (tax) | ✅ `pg_catalog, tax` |
| 27 | `tax.list_property_tax_accounts_by_ids(uuid[])` | `(p_ids) → SETOF tax.property_tax_accounts` | `20261003165402` | Cross-tenant: resolve a batch of property tax accounts by id so the reminder reader can attach each installment's owner_id to the reminder event. Reader reads only id + owner_id. | `tax_reminder_reader.go` `findForReminders` (tax) | ✅ `pg_catalog, tax` |
| 28 | `tax.get_tax_account_by_id(uuid)` | `(p_id) → SETOF tax.tax_accounts` | `20261003182016` | Cross-tenant: load a single tax account (`deleted_at IS NULL`) so the installment-due sweeper can populate the TaxInstallmentDueEvent payload (property/owner/jurisdiction/tenant). `tax.tax_accounts` is FORCE RLS. Replaces the GORM read on `consolidated_tax_store.go`. | `consolidated_tax_repository.go` `GetTaxAccountByIDCrossTenant` (tax) | ✅ `pg_catalog, tax` |
| 29 | `messaging.list_scheduled_announcements_due(timestamptz)` | `(p_now) → SETOF messaging.announcements` | `20261003214221` | Cross-tenant: scheduled announcements due to publish, for the River publish job (no tenant in scope). messaging.announcements is FORCE RLS. Write-back per-tenant via RunInTenantTx. | `announcement_repository.go` `GetScheduledForPublishing` (messaging) | ✅ `pg_catalog, messaging` |
| 30 | `messaging.list_expired_published_announcements(timestamptz)` | `(p_now) → SETOF messaging.announcements` | `20261003214221` | Cross-tenant: published announcements past expiry, for the River expiration job. | `announcement_repository.go` `GetExpiredPublished` (messaging) | ✅ `pg_catalog, messaging` |
| 31 | `financial.lookup_payment_link_by_hash(text)` | `(p_token_hash) → TABLE(tenant_id, link_id)` | `20261115113810` | Pre-tenant: resolve the owning tenant + link id from the SHA-256 of a payment-link token for an UNAUTHENTICATED public request (renter paying without signing in); caller then sets RLS context and re-reads the link. Returns only two ids. | `payment_link_repository.go` `FindByTokenHash` (financial) | ✅ `pg_catalog, financial` |
| 32 | `reporting.find_expired_report_results(timestamptz, integer)` | `(p_now, p_limit) → TABLE(id, tenant_id, output_path)` | `20261123180112` | System job with no agency set: list report executions whose stored result has expired, oldest first, so the blob can be deleted; the caller then clears each row's pointers under that row's agency (RLS). Returns only the id, agency and file path. | `result_cleanup_store.go` `FindExpiredResults` (reporting) | ✅ `pg_catalog, reporting` |
| 33 | `engagement.find_due_scheduled_engagements(date, integer)` | `(p_as_of, p_limit) → TABLE(id, tenant_id)` | `20261127105922` | System job with no agency set: list scheduled engagements whose start date is on or before p_as_of, earliest first, for the daily handover; the caller then activates each one under its agency (RLS). Returns only the id and agency. | `engagement_repository.go` `FindDueScheduled` (engagement) | ✅ `pg_catalog, engagement` |
| 34 | `engagement.find_due_tax_fees(date, integer)` | `(p_as_of, p_limit) → TABLE(id, tenant_id)` | `20261127112424` | System job with no agency set: list active fixed-fee tax engagements whose fee for p_as_of's year is due (started on or before p_as_of, not ended before 1 January) and not yet charged (no agency_fee transaction for the engagement and year); the caller then charges each one under its agency (RLS). Returns only the id and agency. | `engagement_repository.go` `FindDueTaxFees` (engagement) | ✅ `pg_catalog, engagement, financial` |

---

## Per-function detail

### 1–2. `app.current_tenant()` / `app.current_user_role()`
- **Migration:** `20260312000001_create_app_helper_functions.sql`
- **Body:** `SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID` (and the role variant reads `app.current_user_role`).
- **Why definer:** these are the single accessors the `tenant_isolation` policies call. Making them `SECURITY DEFINER STABLE` with a locked `search_path TO pg_catalog` means the policy predicate is immune to a caller re-pointing `search_path` at a malicious `current_setting` shadow. The `NULLIF` collapses empty/unset GUCs to `NULL` (so no `invalid input syntax for type uuid`).
- **Boundary:** none crossed directly — they *read session state* that the policies compare against `tenant_id`. Foundational to the whole RLS scheme (see `rls-table-inventory.md` → "Policy Convention").
- **Security posture:** tightest possible; no table access, `search_path` pinned. Low risk.

### 3. `app.find_permission_by_slug(text)`
- **Migration:** `20260512000001_add_find_permission_by_slug_function.sql` (Bug #461).
- **Boundary:** `user_management.permissions` has FORCE RLS; the global catalog rows (tenant_id NULL / scope='all') would be invisible to a tenant-scoped read. Definer + `WHERE slug = p_slug LIMIT 1` returns exactly one catalog row.
- **Posture:** tight single-slug lookup, `search_path` pinned. Low risk.

### 4. `app.list_role_permissions(uuid)`
- **Migration:** `20260512000004_add_list_role_permissions_function.sql` (Bug #461 follow-up).
- **Body:** `WITH RECURSIVE role_chain` walks `parent_role_id` (UNION dedupes / breaks cycles), then joins `role_permissions → permissions`.
- **Boundary:** effective-permission resolution needs to read `roles`, `role_permissions`, and `permissions` — all under FORCE RLS on `user_management` — and to include parent-role and global catalog rows that a tenant read cannot see.
- **Posture:** scoped to a single `p_role_id`; recursion is cycle-safe; `search_path` pinned. Has a dedicated integration guard test (`list_role_permissions_function_test.go`) asserting it stays `SECURITY DEFINER` and returns cross-tenant rows. Low–medium risk (it exposes the full permission set of any role id passed in, but callers only pass the authenticated user's own role ids).

### 5–7. `audit_management.set_tenant_context` / `clear_tenant_context` / `validate_tenant_access`
- **Migration:** `20250912000002_audit_tenant_isolation.sql` — the **oldest** definer set, predating the `app.*` helper convention.
- **Bodies:** `set_tenant_context` does `set_config('app.current_tenant_id', tenant_uuid, false)` (**session** scope, not `LOCAL`); `clear_tenant_context` blanks the GUCs; `validate_tenant_access` compares session tenant to the argument and short-circuits for `system_admin` / a `app.bypass_tenant_isolation` flag.
- **Callers:** `internal/modules/audit/infrastructure/repositories/postgres_audit_repository.go`.
- **Hardening:** originally shipped with **no `SET search_path`** — the last definer functions missing it. Fixed in two steps: `20260923161706_harden_audit_securitydefiner_search_path.sql` pinned `search_path = pg_catalog, pg_temp`, then `20260923182947_audit_searchpath_align_to_convention.sql` dropped `pg_temp` to match the codebase convention (`pg_catalog[, <schema>]`, never `pg_temp`). All three now carry `search_path = pg_catalog`.
- **Posture / RISK:** the search_path escalation vector is now closed. The remaining attention item is behavioural, not search_path: `set_tenant_context` accepts an arbitrary `tenant_uuid` and writes it to a **session-lifetime** GUC (scope `false`, so it persists past the statement unless explicitly cleared). See Risk notes below.

### 8. `auth.lookup_session_by_refresh_token(text)`
- **Migration:** `20260428000004_session_lookup_bypass_rls.sql`.
- **Boundary:** the public `/auth/refresh` endpoint has no tenant context; `auth.sessions` is FORCE-RLS. `WHERE s.refresh_token = p_token` returns the single matching session.
- **Posture:** tight token lookup, `search_path` pinned. The refresh token is a high-value secret but is opaquely matched (no enumeration beyond exact match). Low–medium risk.

### 9. `financial.list_due_recurring_expense_schedules(timestamptz, int)`
- **Migration:** `20260907185609_add_list_due_recurring_expense_schedules_function.sql`.
- **Boundary:** cross-tenant sweep of `financial.recurring_expense_schedules` (FORCE RLS) by the scheduler running as NOBYPASSRLS `app_user`. `WHERE status='active' AND next_generation_date <= p_as_of ORDER BY ... LIMIT p_limit`.
- **Posture:** read-only, bounded by `p_limit`, `search_path` pinned, filtered to active+due rows. Low risk. (Mirrors the `RunInSystemContext` sweep pattern in `rls-table-inventory.md`.)

### 23. `financial.lookup_payment_tenant_by_reference(text)`
- **Migration:** `20260924001024_add_payment_tenant_lookup_function.sql` (mobile-money Phase 0, P0-2).
- **Boundary:** mobile-money webhooks hit a **public, unauthenticated** endpoint with no `app.current_tenant_id`, so a direct read of `financial.payments` (FORCE RLS) returns zero rows. This function resolves the owning `tenant_id` + `payment_id` from the unique `payment_number` (the reference we send the provider at initiation and it echoes back). The caller (`PaymentWebhookTenantResolver`, run via `RunInSystemTx`) then sets the tenant RLS context and re-reads the payment under normal isolation, and validates the webhook signature against that tenant's credentials before any write.
- **Posture:** returns **only** two ids (no payment data), keyed by a single reference; `LANGUAGE sql STABLE`, `search_path` pinned to `pg_catalog, financial`; `EXECUTE` granted to `app_user`. Low risk — the reference is an opaque, unguessable id and the function leaks nothing beyond tenant/payment ids for a reference the caller already possesses. Mirrors the pre-auth lookup pattern (`rental.lookup_invitation_tenant`, `tenant.lookup_tenant_by_id`).

### 24. `financial.list_stuck_pending_payments(timestamptz, int)`
- **Migration:** `20260924012715_add_list_stuck_pending_payments_function.sql` (mobile-money Phase 0, P0-4).
- **Boundary:** the reconciliation sweeper runs on the background scheduler with no tenant in scope and must find payments stuck in `pending`/`processing` across **all** tenants to poll the provider and drive them terminal. `financial.payments` is FORCE RLS, so a direct NOBYPASSRLS read returns zero rows. This function returns only the id + tenant_id + provider for stuck rows older than `p_before`, bounded by `p_limit`; the sweeper then reconciles each under its own tenant.
- **Posture:** read-only, bounded by `p_limit`, filtered to `status IN ('pending','processing') AND created_at < p_before`, `search_path` pinned to `pg_catalog, financial`, `EXECUTE` granted to `app_user`. Returns no payment data beyond the ids + provider. Low risk. Mirrors `financial.list_due_recurring_expense_schedules`.

### 25. `tax.list_pending_installments_due_within(timestamptz)` — DROPPED (Rev 46, `20261227065057`)
- **Dropped** with the retired installment-due sweep (property tax P0.4e). The entry is kept for history.
- **Migration:** `20261003074810_add_list_pending_installments_due_within_function.sql` (GORM-exit, tax installment slice).
- **Boundary:** the Phase-6 `TaxInstallmentDueScheduler` runs on the background scheduler with no tenant in scope and must find pending installments due within a window across **all** tenants to transition them to `due` and emit `TaxInstallmentDueEvent`. `tax.tax_installments` is FORCE RLS → a direct NOBYPASSRLS read returns zero rows. Replaces the prior GORM path that only worked because it ran as a Bypass-RLS superuser.
- **Posture:** `LANGUAGE sql STABLE`, filtered to `payment_status = 'pending' AND due_date <= p_cutoff`, `search_path` pinned to `pg_catalog, tax`, `EXECUTE` granted to `app_user`. Called via `RunInSystemTx`. Low risk. Mirrors `financial.list_stuck_pending_payments`.

### 26. `tax.list_installments_for_reminders(text[], timestamptz, timestamptz)`
- **Migration:** `20261003165402_add_tax_reminder_reader_functions.sql` (GORM-exit, tax reminder-reader slice).
- **Boundary:** the tax reminder scheduler (`TaxReminderService`: upcoming/overdue/escalation) runs cross-tenant with no tenant GUC; `tax.tax_installments` is FORCE RLS. Returns `SETOF tax.tax_installments` filtered by `payment_status = ANY(p_statuses)` and a nullable `[p_due_from, p_due_to]` window (NULL bound = open). Returning the table type lets the repo reuse its existing row→domain mapper.
- **Posture:** `LANGUAGE sql STABLE`, `search_path` pinned to `pg_catalog, tax`, `EXECUTE` granted to `app_user`. Called via `RunInSystemTx` (`tax_reminder_reader.go`). Low risk (read-only; returns installment rows the scheduler already processes).

### 27. `tax.list_property_tax_accounts_by_ids(uuid[])`
- **Migration:** `20261003165402_add_tax_reminder_reader_functions.sql`.
- **Boundary:** after the reminder scan returns cross-tenant installments, the reader must attach each one's owner_id (on the parent `tax.property_tax_accounts`, FORCE RLS) to the reminder event — still with no tenant GUC. Returns `SETOF tax.property_tax_accounts` for a batch of ids; the reader reads **only** `id` + `owner_id`.
- **Posture:** `LANGUAGE sql STABLE`, `search_path` pinned to `pg_catalog, tax`, `EXECUTE` granted to `app_user`. Called via `RunInSystemTx` (same system tx as #26). Low–medium risk: it returns full account rows (incl. the encrypted account-number bytea) cross-tenant, though the only consumer reads the owner id and the encrypted field stays encrypted. Narrowing it to `TABLE(id, owner_id)` is a possible follow-up (a `RETURNS TABLE` form made sqlc emit `[]interface{}`, hence the SETOF-table shape).
- **Second caller (2026-12-13):** the installment-due sweep (`ConsolidatedTaxStore.FindPropertyTaxAccountsByIDsCrossTenant`, `RunInSystemTx`) resolves each due installment's registration for the `TaxInstallmentDueEvent` payload — reads `tenant_id`, `owner_id` and `tax_center`. Installments whose registration does not resolve (or whose tenant differs) are skipped, never emitted with an empty tenant.

### 28. `tax.get_tax_account_by_id(uuid)`
- **Migration:** `20261003182016_add_get_tax_account_by_id_function.sql` (GORM-exit, tax store slice — PR-5).
- **Boundary:** the installment-due sweeper (`ConsolidatedTaxService`) loads each due installment's tax account to populate the `TaxInstallmentDueEvent` payload (property_id / owner_id / tax_authority / tenant_id) — cross-tenant, no tenant GUC. `tax.tax_accounts` is FORCE RLS → a direct NOBYPASSRLS read returns zero rows. Returns `SETOF tax.tax_accounts` for a single id (`deleted_at IS NULL`) so the repo reuses `taxAccountToDomain`. Replaces the prior GORM path on `consolidated_tax_store.go`, which only worked in prod because `maagi_user` is a Bypass-RLS superuser.
- **Status (2026-12-13):** no production caller. The sweep never resolved through it — installments reference `tax.property_tax_accounts`, not `tax.tax_accounts` — and now uses #27. Candidate for removal when the legacy `tax.tax_accounts` model is retired.
- **Posture:** `LANGUAGE sql STABLE`, `search_path` pinned to `pg_catalog, tax`, `EXECUTE` granted to `app_user`. Called via `RunInSystemTx` (`ConsolidatedTaxRepository.GetTaxAccountByIDCrossTenant`). Low–medium risk: returns a full account row cross-tenant (incl. any sensitive scalar columns), but the sole consumer reads only property/owner/jurisdiction/tenant for the event. Narrowing to a projection is a possible follow-up.

### 29. `messaging.list_scheduled_announcements_due(timestamptz)`
- **Migration:** `20261003214221_add_announcement_scheduler_functions.sql` (GORM-exit, messaging announcement scheduler → River).
- **Boundary:** the announcement publish job (River periodic, ~1m) runs on the background scheduler with no tenant in scope and must find scheduled announcements due to publish across **all** tenants. `messaging.announcements` is FORCE RLS → a direct NOBYPASSRLS read returns zero rows. Returns `SETOF messaging.announcements` filtered by `status='scheduled' AND scheduled_at <= p_now`. Replaces the prior GORM `RunInSystemContext` path, which only worked in prod because `maagi_user` bypasses RLS.
- **Posture:** `LANGUAGE sql STABLE`, `search_path` pinned `pg_catalog, messaging`, `EXECUTE` granted to `app_user`. Called via `RunInSystemTx` (`AnnouncementRepository.GetScheduledForPublishing`); the publish write-back then runs under `RunInTenantTx` scoped to each announcement's own tenant. Low risk.

### 30. `messaging.list_expired_published_announcements(timestamptz)`
- **Migration:** `20261003214221_add_announcement_scheduler_functions.sql`.
- **Boundary:** the announcement expiration job (River periodic, ~5m) runs cross-tenant with no tenant GUC; same FORCE-RLS reasoning as #29. Returns `SETOF messaging.announcements` filtered by `status='published' AND expires_at IS NOT NULL AND expires_at <= p_now`.
- **Posture:** `LANGUAGE sql STABLE`, `search_path` pinned `pg_catalog, messaging`, `EXECUTE` granted to `app_user`. Called via `RunInSystemTx` (`AnnouncementRepository.GetExpiredPublished`); the expire write-back runs per-tenant under `RunInTenantTx`. Low risk.

### 10–12. `messaging.get_tenant_schedule_by_id` / `list_active_tenant_schedules` / `list_due_tenant_schedules`
- **Migration:** `20260916185544_tenant_schedule_cross_tenant_lookup_functions.sql` (issue #914 — the scheduler runs outside a tenant context, so a direct read returned zero rows).
- **Boundary:** cross-tenant reads of `messaging.tenant_schedules` (FORCE RLS) for the shared scheduler (`postgres_tenant_schedule_repository.go` + `internal/shared/infrastructure/sqlc/scheduling/gen`).
- **Posture:** read-only; `list_active` / `list_due` filter to `is_active AND status='active' AND deleted_at IS NULL`; `search_path` pinned. `list_active_tenant_schedules()` returns **all** active schedules across tenants (startup registration) — broad but read-only and by design. Low–medium risk.

### 13. `rental.lookup_invitation_tenant(text)`
- **Migration:** `20260328000001_add_invitation_token_lookup_function.sql` (this migration also created #21).
- **Boundary:** pre-auth resolve of tenant + renter from a renter invitation token; `rental.renters` is FORCE-RLS. `WHERE invitation_token = p_token AND invitation_status='pending' LIMIT 1`.
- **Posture:** tight, status-guarded, `search_path` pinned. Low risk.

### 14. `tenant.list_tenants_for_workflow_reconciler()`
- **Migrations:** created `20260614192416`, replaced `20260614202042_workflow_reconciler_return_tenant_type.sql` (added `tenant_type` so the reconciler can exclude system/service tenants). Latest definition documented.
- **Boundary:** reads **every** row of `tenant.organizations` (the org table is `id`-as-tenant with a multi-policy RLS set — see `rls-table-inventory.md`). No `WHERE` filter — the Temporal statement-schedule reconciler needs the whole tenant list.
- **Posture / RISK:** the **widest** bypass in the inventory (returns all tenants). It is read-only and returns only 5 non-sensitive columns, and callers are trusted bootstrap wiring, but any future caller inherits a full-tenant enumeration. `search_path` pinned. Medium risk — keep callers audited.

### 15. `tenant.lookup_tenant_by_id(uuid)`
- **Migration:** `20260330000001_add_tenant_lookup_function.sql`.
- **Boundary:** target-tenant summary during a membership-based tenant switch, before that tenant's RLS context exists. `WHERE o.id = p_tenant_id LIMIT 1`.
- **Posture:** single-id lookup, `search_path` pinned. Low risk.

### 16. `tenant.lookup_tenant_name(uuid)`
- **Migration:** `20260328000002_add_tenant_name_lookup_function.sql`.
- **Boundary:** pre-auth tenant name during multi-tenant login. `WHERE o.id = p_tenant_id AND o.status NOT IN ('inactive','suspended') LIMIT 1`.
- **Posture:** single-id, status-guarded, `search_path` pinned. Low risk.

### 17. `user_management.find_user_auth_context(uuid)`
- **Migration:** `20260330000003_add_find_user_auth_context_function.sql`.
- **Boundary:** loads a target-tenant user's full auth context (user + role + permissions) under FORCE RLS during a tenant switch. `WHERE u.id = p_user_id AND u.status='active'`.
- **Posture:** scoped to a single active user id; returns role + permission rows (fan-out via LEFT JOINs); `search_path` pinned. Medium risk — exposes a user's complete permission set; callers pass only the resolved target user id.

### 18. `user_management.find_user_memberships_by_email(text)`
- **Migration:** `20260428000003_membership_lookup_function.sql`.
- **Boundary:** pre-auth active memberships across tenants for an email (multi-tenant login discovery). `WHERE u.email = p_email AND tm.status='active'`.
- **Posture / RISK:** email is an **enumerable** argument — returns the tenant footprint of any email passed in. Guarded to active memberships only and required for login. `search_path` pinned. Medium risk (information disclosure by email enumeration; mitigate at the endpoint / rate-limit layer).

### 19. `user_management.find_user_tenant_ids_by_email(text)`
- **Migration:** `20260330000002_add_user_tenants_by_email_function.sql`.
- **Boundary:** pre-auth: all tenant ids owning an active user record for an email. `WHERE u.email = p_email AND u.status='active'`.
- **Posture / RISK:** same email-enumeration consideration as #18. `search_path` pinned. Medium risk.

### 20. `user_management.lookup_activation_code(varchar)`
- **Migration:** `20260404000003_add_activation_code_lookup_function.sql`.
- **Boundary:** pre-auth resolve of an activation code by hash; `user_management.activation_codes` is FORCE-RLS. `WHERE code_hash = p_code_hash AND status='active' LIMIT 1`.
- **Posture:** hash-matched (not guessable), status-guarded, `search_path` pinned. Low risk.

### 21. `user_management.lookup_invitation_tenant(text)`
- **Migration:** `20260328000001_add_invitation_token_lookup_function.sql`.
- **Boundary:** pre-auth resolve of tenant from a team-invitation token (public endpoint). `WHERE i.token = p_token LIMIT 1`.
- **Posture:** token-matched, `search_path` pinned. Note: no explicit status/expiry filter in the SQL (unlike the renter variant #13) — expiry is enforced in the Go caller (`team_invitation_repository.go`). Low–medium risk.

### 22. `user_management.lookup_role_with_permissions(uuid)`
- **Migration:** `20260430000002_role_lookup_function.sql`.
- **Boundary:** role + permission slugs by id during a cross-tenant membership switch; bypasses FORCE RLS on `user_management.roles`. `WHERE r.id = p_role_id`.
- **Posture:** single role-id, `search_path` pinned. Medium risk (exposes a role's permission slugs); callers pass the resolved target-tenant role id.

---

## Risk notes / follow-ups

1. **✅ RESOLVED (2026-09-23) — `search_path` pinned on the three `audit_management.*` functions (#5–#7).**
   `set_tenant_context`, `clear_tenant_context`, and `validate_tenant_access`
   (migration `20250912000002`, predating the hardening convention) were the
   only definer functions without `SET search_path` — the classic `SECURITY
   DEFINER` privilege-escalation vector. Fixed in two steps: migration
   `20260923161706` first pinned them, then `20260923182947_audit_searchpath_align_to_convention.sql`
   set the final value **`SET search_path = pg_catalog`** — matching the codebase
   convention (`pg_catalog[, <needed-schema>]`; `pg_temp` is used nowhere else).
   `pg_temp` is unnecessary here: Postgres does not search `pg_temp` for
   function/operator resolution unless it is explicitly listed, and these
   functions only call `pg_catalog` built-ins (`set_config`/`current_setting`)
   and touch no tables, so `pg_catalog` alone is both safe against temp-schema
   shadowing and consistent. All 30 definer functions now pin `search_path`.

2. **`set_tenant_context` writes a session-scoped GUC (`scope=false`).** Unlike
   the request middleware which uses `SET LOCAL` (transaction scope), this
   definer sets `app.current_tenant_id` for the **whole session**. On a pooled
   connection a missing `clear_tenant_context` could leak tenant context into a
   later borrower of the same connection. Confirm the audit repository always
   pairs set/clear (or migrate it onto the standard `RunInBackgroundRLSContext`
   path).

3. **`tenant.list_tenants_for_workflow_reconciler()` is the widest bypass** —
   it returns *all* tenants with no `WHERE`. It is read-only, returns only
   non-sensitive columns, and today has exactly two trusted bootstrap callers,
   but it is the one function where a careless new caller gains full-tenant
   enumeration. Keep its caller list audited; do not widen its column set.

4. **Email-argument enumeration (#18, #19) and role/permission disclosure
   (#4, #17, #22).** These are inherent to pre-auth multi-tenant login and
   tenant switching and are correctly scoped, but every one trusts its
   argument. Enforcement of "who may pass which email/role/user id" lives in
   the Go callers and endpoint guards, **not** in the functions. Rate-limit /
   authorize the public login + refresh + invitation endpoints accordingly.

5. **Otherwise healthy.** All 30 functions now pin `search_path` (item 1 fixed
   2026-09-23); the read-only lookups are `STABLE` with tight `WHERE` guards
   (single id / token / hash, plus active-status filters), owned by
   `migration_role` (BYPASSRLS) so the definer bypass is real. The pattern is
   consistent and well-tested (see the `list_role_permissions_function_test.go`
   guard test). Remaining follow-ups are items 2–4 (the `set_tenant_context`
   session-GUC scope, the wide reconciler bypass, and email/role argument
   trust) — audit/monitoring posture rather than defects.

### 31. `financial.lookup_payment_link_by_hash(text)`
- **Migration:** `20261115113810_payment_links.sql`
- **Purpose:** the public payment-link endpoints (`/api/v1/public/payment-links/:token`) carry no tenant. The function maps the hash of the token to `(tenant_id, link_id)`; the caller then runs everything else inside the tenant's RLS scope.
- **Exposure:** only the SHA-256 hash is accepted, never the token; the token is 32 random bytes, so guessing a hash is infeasible. `REVOKE ALL FROM PUBLIC`, `GRANT EXECUTE TO app_user`.
- **search_path:** `pg_catalog, financial`.

---

## Cross-references

- [`rls-table-inventory.md`](./rls-table-inventory.md) — table-level RLS status,
  the policy convention (`app.current_tenant()` + `FORCE`), the PostgreSQL role
  chain (`maagi_app → app_user`, `migration_role`), and the background-worker /
  HTTP-handler RLS wrappers that these functions complement.
- Guard test: `internal/infrastructure/database/migrations/list_role_permissions_function_test.go`.
- RLS-bypass lint tests (assert callers use `RunInSystemTx` for cross-tenant
  definer reads): `internal/modules/{user,rental,property}/infrastructure/sqlc/rls_bypass_lint_test.go`.
