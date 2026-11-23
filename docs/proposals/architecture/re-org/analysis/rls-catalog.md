# MAAGI — Row-Level Security (RLS) Catalog

Purpose: a single, authoritative catalog of the PostgreSQL Row-Level Security posture — which
tables have RLS enabled/forced, the policy patterns in use, and the helper functions policies rely
on. RLS is MAAGI's **primary tenant-isolation control** (defense in depth below the application
layer), so this catalog is the basis for a full, maintained inventory and periodic audit.

Scope & method: counts and table lists are extracted from
`internal/infrastructure/database/migrations/*.sql`. Pair this with
[`security-definer-catalog.md`](./security-definer-catalog.md) (the functions that *bypass* RLS)
and [`database-schema.md`](./database-schema.md) (schema-level overview).

---

## 1. Posture at a glance

| Metric | Count |
|---|---|
| Tables with `ENABLE ROW LEVEL SECURITY` | **151** |
| Tables with `FORCE ROW LEVEL SECURITY` | **141** |
| `CREATE POLICY` statements | **319** |
| Application role subject to RLS | `maagi_app` (+ `app_user`, `app_readonly`) |
| Table-owning role (bypasses RLS by design) | dedicated **migration role** |

`FORCE ROW LEVEL SECURITY` matters: without it, the **table owner** bypasses RLS. Because a
migration role owns the tables and the app connects as the non-owner `maagi_app`, most tenant
tables are additionally `FORCE`d so even an accidental owner-connection is still constrained.
(151 enabled vs 141 forced ⇒ ~10 tables are enabled-but-not-forced — see §5 audit item A2.)

---

## 2. The tenant-isolation model

- **Session context.** Middleware opens a transaction and sets `app.current_tenant_id` (and
  `app.current_user_role`) as transaction-local GUCs via `public.set_tenant_context(...)`, then
  `SET ROLE maagi_app`.
- **Canonical policy shape** (Tier-1 tables carrying a direct `tenant_id`):

```sql
ALTER TABLE <schema>.<table> ENABLE ROW LEVEL SECURITY;
ALTER TABLE <schema>.<table> FORCE  ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON <schema>.<table>
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);
```

- **Helper-function form (current standard).** Migration
  `20260312000004_migrate_rls_policies_to_helpers.sql` migrated policies to the centralized helper
  so the expression is uniform and indexable:

```sql
CREATE POLICY tenant_isolation ON <t> FOR ALL USING (tenant_id = app.current_tenant());
```

- **Platform-admin read variants.** Some tables add a policy allowing
  `current_setting('app.current_user_role', true) = 'platform_administrator'` (or
  `tenant.is_platform_admin()`) to read across tenants — see migrations
  `20260201200000_fix_platform_admin_rls_role_check.sql`,
  `20260225000003_fix_platform_admin_rls_all_variants.sql`,
  `20260225000004_platform_admin_update_delete_policies.sql`.
- **Special cases.** `tenant.organizations` has a bespoke policy allowing tenant *creation*
  (`20260225000002_fix_organizations_rls_for_tenant_creation.sql`) — the self-referential bootstrap
  where `tenant_id == id`. `documents_management.templates` allows reading system templates
  (`20260318000006`). Join tables (`user_roles`, `role_permissions`) got policies in
  `20260306000001`.

---

## 3. Rollout waves

RLS was enabled progressively to de-risk a live cutover (each wave is a migration):

| Wave | Migration | Scope |
|---|---|---|
| Initial | `20260201160000_enable_rls_tenant_isolation.sql` | First tier of tenant tables + `set/clear_tenant_context` |
| Accounts/ledger | `20260211000003_enable_rls_account_ledger_tables.sql` | financial account/ledger tables |
| Wave 1 | `20260318000001_rls_wave1_owner_financial_docs.sql` | owner, financial, documents |
| Wave 2 | `20260318000002_rls_wave2_rental_messaging.sql` | rental, messaging |
| Wave 3 | `20260318000003_rls_wave3_auth_tax_health.sql` | auth, tax, health |
| Wave 4 | `20260318000004_rls_wave4_force_and_policy_migration.sql` | `FORCE` + migrate policies to helpers |

---

## 4. Coverage by schema

RLS-enabled tables span all tenant-scoped schemas. Approximate counts (from the enabled-table list):

| Schema | RLS tables (examples) |
|---|---|
| `financial` (largest) | `invoices`, `payments`, `payment_allocations`, `ledger_entries`, `ledger_adjustments`, `transactions`, `disbursement`, `expenses`, `owner_accounts`, `renter_accounts`, `agency_accounts`, `vendor_accounts`, `owner_advances`, `receipts`, `recurring_*`, `payment_provider_credentials`, … |
| `owner` | `owners`, `owner_groups`, `management_agreements`, `owner_statements`, `owner_expenses`, `legal_documents`, `renter_payment_status`, `payment_schedules`, `property_owners`, … |
| `rental` | `leases`, `renters`, `prospects`, `rent_payments`, `vetting_workflows`, `lease_amendments`, `lease_transfers`, `lease_parties`, `bulk_import_*`, `renter_activations`, … |
| `property` | `properties`, `units`, `sales_listings`, `rental_listings`, `sales_offers`, `property_documents`, `property_images`, `property_viewings`, `rental_applications`, … |
| `tax` | `tax_accounts`, `property_tax_accounts`, `property_assessments`, `tax_declarations`, `tax_installments`, `tax_payments`, `tax_reminders`, `tax_legal_proceedings`, … |
| `user_management` | `users`, `roles`, `permissions`, `role_permissions`, `user_roles`, `tenant_memberships`, `team_invitations`, `activation_codes`, `magic_links`, `otp_codes`, `password_reset_tokens`, `user_activities`, `user_preferences`, `permission_cache`, … |
| `auth` | `sessions`, `api_keys`, `passkey_credentials`, `passkey_sessions` |
| `tenant` | `organizations`, `tenant_settings`, `registrations`, `regulatory_profiles`, numbering schemes/counters |
| `messaging` | `conversations`, `announcements`, `message_templates`, `tenant_schedules` |
| `documents_management` | `documents`, `templates`, `brand_settings`, `document_automation_settings`, `document_sequences` |
| `files` | `files` |
| `maintenance` | `maintenance_requests`, `work_orders`, `contractors`, `preventive_schedules` |
| `notifications` | `notifications`, `notification_preferences` |
| `health_management` | `health_metrics`, `service_health_snapshots`, `tenant_health_scores` |
| `import_management` | `import_jobs`, `import_skipped_rows` |
| `reporting` | `tenant_usage_analytics` |
| `sales` | `listings`, `offers`, `transactions`, `viewings` |
| `engagement` | `engagements` |
| `ocr` | `ocr_jobs`, `ocr_cache` |
| `audit_management` | `audit_events`, `authorization_decisions` |

(The complete 151-row list is derivable from `grep "ENABLE ROW LEVEL SECURITY" migrations/*.sql`;
this catalog groups it for review.)

---

## 5. Audit checklist & findings

Run these when adding a tenant-scoped table or reviewing isolation:

- **A1 — Every tenant-scoped table has RLS enabled AND a `tenant_isolation` policy.** Missing
  either = a silent cross-tenant leak. Add a test (below).
- **A2 — Enabled ⇒ forced.** 151 enabled vs 141 forced means ~10 tables are enabled-but-not-forced;
  confirm each is intentional (e.g. genuinely global/reference tables) or add `FORCE`.
- **A3 — Policies use `app.current_tenant()`**, not raw `current_setting(...)` (uniform, indexable,
  centrally hardened). Reconcile any stragglers post-`20260312000004`.
- **A4 — Platform-admin variants are read-scoped** unless a specific write is required; audit the
  update/delete admin policies (`20260225000004`).
- **A5 — Indexes lead with `tenant_id`** on RLS-filtered hot tables (ties to
  [`database-schema.md`](./database-schema.md) R7 and [`api-surface.md`](./api-surface.md) §10
  keyset pagination).
- **A6 — RLS is *relied upon*, so app queries must not bypass it.** Note: the rental module already
  has an `rls_bypass_lint_test.go` guard against raw-SQL bypasses — generalize that pattern.

### Suggested automated guard

```sql
-- tenant-scoped tables (have a tenant_id column) that are MISSING RLS — should return 0 rows
SELECT c.relnamespace::regnamespace AS schema, c.relname AS table
FROM pg_class c
JOIN pg_attribute a ON a.attrelid = c.oid AND a.attname = 'tenant_id' AND NOT a.attisdropped
WHERE c.relkind = 'r'
  AND c.relnamespace::regnamespace::text NOT IN ('pg_catalog','information_schema')
  AND NOT c.relrowsecurity;   -- RLS not enabled
```

Add a companion check for `relforcerowsecurity` (A2) and a policy-existence check.

---

## 6. Maintenance

- **Source of truth:** the RLS migrations listed in §3 plus any per-table `enable_rls`/policy
  migrations.
- **Update trigger:** any migration creating a tenant-scoped table must enable+force RLS and add
  the `tenant_isolation` policy in the same migration, and update the §4 grouping here.
- **Cross-references:** [`security-definer-catalog.md`](./security-definer-catalog.md) (the
  functions that intentionally bypass these policies), [`security.md`](./security.md),
  [`architecture-overview.md`](./architecture-overview.md) §5.1.
