# MAAGI Database Table Inventory — RLS Status

Rev 53 (2026-12-28, **PENDING APPLY**: verified by the tax repository integration tests; applies with the deploy of branch `feat/tax-p04-catchup` and its follow-up `feat/tax-p13-declarations`): four new tables. `tax.tax_arrears_plans` and `tax.tax_arrears_plan_dates` (`20261226172132_tax_arrears_plans.sql`): payment plans agreed with the tax office for a taxpayer's arrears, and their dates (property tax redesign P0.4g). `tax.tax_expense_links` (`20261226191223_tax_expense_links.sql`): what a property tax owner expense paid, a tax file or an earlier year (P0.4e). `tax.property_declarations` (`20261228070248_tax_property_declarations.sql`): the property declarations the agency prepares and files on its owners' behalf, tied to the tax file (P1.3). Each has `tenant_id NOT NULL`, RLS enabled + FORCE, policy `tenant_isolation` on `tenant_id = app.current_tenant()` (USING and WITH CHECK), grants `app_user` (read, write) and `app_readonly` (read). Accessed only through the pilot pool inside `InTenantTx`. **No new SECURITY DEFINER functions** (the batch drops one: `tax.list_pending_installments_due_within`, see the SECURITY DEFINER inventory).

Rev 52 (2026-12-22, **PENDING APPLY**: verified by the tax integration test and the migration down/up test; applies with the deploy of this branch): new table `tax.owner_tax_notices` (`20261222174746_tax_owner_tax_notices.sql`): the messages sent to an owner about their property tax (kind `tax_payment_notice` when the agency pays from the reserve, `tax_receipt_notice` when a DGI receipt is verified; one row per tenant, kind, owner, subject and channel, inserted before the send so a message goes out once) (property tax redesign P0.4d). `tenant_id NOT NULL`, RLS enabled + FORCE, policy `tenant_isolation` on `tenant_id = app.current_tenant()` (USING and WITH CHECK), grants `app_user` (read, write) and `app_readonly` (read). Accessed only through the pilot pool inside `InTenantTx`. **No new SECURITY DEFINER functions.**

Rev 51 (2026-12-22, **PENDING APPLY**: verified by the tax integration test and the migration down/up test; applies with the deploy of this branch): two new tables (`20261222171937_tax_receipts.sql`): `tax.tax_receipts` (a DGI receipt: number, post, payer, amount, file, status) and `tax.tax_receipt_lines` (one row per payment a receipt proves) (property tax redesign P0.4d). Each has `tenant_id NOT NULL`, RLS enabled + FORCE, policy `tenant_isolation` on `tenant_id = app.current_tenant()` (USING and WITH CHECK), grants `app_user` (read, write) and `app_readonly` (read). The same migration adds `receipt_id` to `tax.tax_payment_allocations` and `tax.tax_payments` (already under RLS) and drops the allocation's duplicated receipt columns. **No new SECURITY DEFINER functions.**

Rev 50 (2026-12-22, **PENDING APPLY**: verified by the tax integration test and the migration down/up test; applies with the deploy of this branch): two new tables (`20261222121643_tax_dgi_account_statements_and_direct_payments.sql`): `tax.dgi_account_statements` (a DGI account statement of one taxpayer, typed by hand: draft, then recorded once) and `tax.dgi_account_statement_rows` (one notice row with what recording did to it) (property tax redesign P0.4f). Each has `tenant_id NOT NULL`, RLS enabled + FORCE, policy `tenant_isolation` on `tenant_id = app.current_tenant()` (USING and WITH CHECK), grants `app_user` (read, write) and `app_readonly` (read). The same migration adds columns to existing tax tables (`tax.tax_payments`: source, dossier, statement, payment group, receipt status; `tax.tax_installments.kind`; `tax.tax_notices.accounting_post`), already under RLS. **No new SECURITY DEFINER functions.**

Rev 49 (2026-12-22, **PENDING APPLY**: verified by the tax repository integration test and the migration down/up test; applies with the deploy of this branch): new table `tax.tax_payment_allocations` (`20261222000200_tax_payment_allocations.sql`): the instalments a Payment Center payment to the tax authority pays, on the owners' behalf (property tax redesign P0.4b). `tenant_id NOT NULL`, RLS enabled + FORCE, policy `tenant_isolation` on `tenant_id = app.current_tenant()`, grants `app_user` (read, write) and `app_readonly` (read). No foreign key to `financial.disbursement` (the financial module reaches the table through its port). **No new SECURITY DEFINER functions.**

Rev 48 (2026-12-21, **PENDING APPLY**: verified by the tax repository integration test; applies with the deploy of this branch): new table `tax.funding_plan_set_asides` (`20261221065300_tax_funding_plan_set_asides.sql`): the decisions of the tax set-aside run, missed months and reserve releases of a funding plan. `tenant_id NOT NULL`, RLS enabled + FORCE, policy `tenant_isolation` on `tenant_id = app.current_tenant()`, grants `app_user` (read, write) and `app_readonly` (read). **No new SECURITY DEFINER functions.** (`tax.funding_plans` and `tax.funding_plan_versions`, `20261219085129`, follow the same pattern.)

Rev 47 (2026-12-19, **PENDING APPLY**: verified by the tax repository integration test and the RLS coverage test; applies with the deploy of this branch): new table `tax.tax_notice_lines` (`20261219105831_tax_notice_lines.sql`): one amount line per tax of a DGI notice. `tenant_id NOT NULL`, RLS enabled + FORCE, policy `tenant_isolation` on `tenant_id = app.current_tenant()`, grants from the schema defaults. `tax.tax_notices` loses its fixed `irf_amount`, `ipf_amount`, `tvha_amount` and `penalties_amount` columns (moved into lines). **No new SECURITY DEFINER functions.**

Rev 46 (2026-12-19, **PENDING APPLY**: verified by the tax repository integration test under the testbed role; applies with the deploy of this branch): two new tax tables (`20261219072036_tax_fiscal_years_and_dossiers.sql`): `tax.fiscal_years` (one per tenant, country and year) and `tax.annual_dossiers` (the yearly tax file of a taxable asset for its 1 January taxpayer). Each has `tenant_id NOT NULL`, RLS enabled + FORCE, policy `tenant_isolation` on `tenant_id = app.current_tenant()`, grants from the schema defaults as for Rev 45. `tax.tax_notices` (DGI notices: `dossier_id`, amounts per tax, `currency`, `source`, `verification`), `tax.tax_installments` (`dossier_id`, `assessment_id`, `source`) and `tax.tax_declarations` (`dossier_id`) gain columns; their policies are unchanged. **No new SECURITY DEFINER functions.**

Rev 45 (2026-12-14, **PENDING APPLY**: verified by the integration lane under `app_user`; applies with the deploy of this branch): three new tax tables (`20261214001632_tax_fiscal_profiles_and_rule_sets.sql`): `tax.property_fiscal_profiles` (effective-dated fiscal facts per property or unit), `tax.taxable_assets` (what the tax authority taxes) and `tax.taxable_asset_properties` (links an asset to MAAGI properties or units). Each has `tenant_id NOT NULL`, RLS enabled + FORCE, policy `tenant_isolation` on `tenant_id = app.current_tenant()`, `GRANT SELECT, INSERT, UPDATE, DELETE → app_user`, `SELECT → app_readonly`. `tax.property_tax_accounts` gains `taxpayer_type`, `tax_regime` and `origin` (existing policy unchanged). **No new SECURITY DEFINER functions.**

Rev 44 (2026-12-04, **PENDING APPLY**: verified by the integration lane under `app_user`; applies with the deploy of this branch): + `documents.document_revisions` (`20261204192411_document_revisions.sql`), one row per render of a document. `tenant_id NOT NULL`, RLS enabled + FORCE, policy `tenant_isolation` USING + WITH CHECK `tenant_id = app.current_tenant()`, `GRANT SELECT, INSERT, UPDATE, DELETE → app_user`, `SELECT → app_readonly`, FK to `documents.documents` ON DELETE CASCADE. Accessed only through the pilot pool inside `InTenantTx`. `documents.documents` gains `current_revision` (existing policy unchanged). Also listed below: `documents.render_failures` (`20261129133100`, same posture), which was missing from this inventory. **No new SECURITY DEFINER functions.**

Rev 43 (2026-11-30): `financial.payment_destination` renamed **`financial.party_accounts`** (`20261130125001_party_accounts.sql`) — the one store of the agency's, owners', vendors' and renters' accounts; RLS FORCE and `tenant_isolation` carried over by the rename. **Dropped:** `owner.owner_financial_accounts` (it had **no `tenant_id` and no RLS**, and its routes never checked the owner's agency — its rows moved to `party_accounts`; isolation is now RLS plus an owner check on every `/owners/{id}/bank-accounts` route) and `financial.bank_accounts` (never used). `financial.vendors.bank_details` column dropped (now the vendor's primary account in `party_accounts`). `owner.payment_schedules.bank_account_id` now references `financial.party_accounts`.

Rev 35 (2026-11-15): + `financial.payment_links`, `financial.renter_payment_preferences` (RLS FORCE, `tenant_isolation`), `20261115113810`; `payment_provider_credentials` gained `settings` + `encrypted_extra_secrets` and accepts provider `pispi` (`20261115095129`).

Last updated: 2026-11-23 (Rev 42 — **PENDING APPLY** (verified by the integration lane; applies to dev with the next deploy of this branch): `20261123180112_close_rls_gaps.sql` closes the coverage gaps listed below. **FORCE** added to `financial.historical_commission_rates`, `financial.payment_batches`, `financial.payment_batch_rows` and `owner.renter_payment_status` (`financial.disbursement` and `financial.payment_destination` were already forced). **Policies corrected** to `tenant_isolation` USING + WITH CHECK `tenant_id = app.current_tenant()`: the payment batch policies read the GUC `app.current_tenant`, which nothing sets, so under `app_user` no batch could be read or written; `historical_commission_rates` cast the GUC without NULLIF and had no WITH CHECK. `reporting.report_executions` now has RLS enabled + FORCE + `tenant_isolation`; its cross-agency result cleanup reads through the new SECURITY DEFINER `reporting.find_expired_report_results` and clears each result under its own agency. A new integration test (`migrations/rls_coverage_test.go`) fails on any table with `tenant_id` that is not RLS-enabled, forced and policied, except the audit partitions and the event inbox/outbox. Remaining exemptions: 15 audit partitions (inherit the parent's policy) and the 2 event-bus tables.)

Last updated: 2026-11-21 (Rev 41 — **PENDING APPLY** (verified by the integration lane; applies to dev with the next deploy of this branch): one new FORCE-RLS table, `financial.review_items` (`20261121201140_review_bucket.sql`) — paid lines held in the review bucket until decided. `tenant_id NOT NULL`, RLS enabled + FORCE, policy `tenant_isolation` USING + WITH CHECK `tenant_id = app.current_tenant()`, `GRANT SELECT, INSERT, UPDATE → app_user`, `SELECT → app_readonly`. Accessed only through the pilot pool inside `InTenantTx`. **No new SECURITY DEFINER functions.**)

Last updated: 2026-11-21 (Rev 40 — **PENDING APPLY** (verified on a throwaway database; applies to dev with the next deploy of this branch): one new FORCE-RLS table, `financial.disbursement_payments` (`20261121183527_disbursement_payments.sql`) — the payments that settle a payout (one or several, each with its own channel, recipient, date, reference and ledger transaction). `tenant_id NOT NULL`, RLS enabled + FORCE, policy `tenant_isolation` USING + WITH CHECK `tenant_id = app.current_tenant()`, `GRANT SELECT, INSERT → app_user` (append-only), `SELECT → app_readonly`, FK to `financial.disbursement` ON DELETE CASCADE. Accessed only through the pilot pool inside `InTenantTx`. Also additive columns on `financial.expenses` (`20261121181140`, statement-line attributes; existing policy unchanged). **No new SECURITY DEFINER functions.**)

Last updated: 2026-11-14 (Rev 39 — **APPLIED (local dev DB)**: one new FORCE-RLS table, `rental.prospect_proformas` (`20261114121105_prospect_proformas.sql`) — the versioned proforma of the prospect-to-renter flow (draft / issued / pending_approval / agreed / superseded / expired / withdrawn, snapshot of the composed lines). `tenant_id NOT NULL`, RLS enabled + FORCE, policy `tenant_isolation` USING + WITH CHECK `tenant_id = app.current_tenant()`, `GRANT SELECT, INSERT, UPDATE, DELETE → app_user`, `SELECT → app_readonly`. Accessed only through the pilot pool inside `InTenantTx`; isolation covered by an integration test. **No new SECURITY DEFINER functions.**)

Last updated: 2026-11-05 (Rev 38 — **APPLIED (dev / staging / prod)**: the config-schema-consolidation track + the **migration-baseline cutover**. Counts & schema names below are regenerated from the live cut-over DB. (1) **Schema renames** (drop the `_management` suffix; merge auth→identity): `user_management` **+** `auth` → **`identity`** (merged into one schema); `audit_management` → `audit`; `documents_management` → `documents`; `import_management` → `import`; `health_management` → `health`; `files` → `storage`. (2) **public hygiene** (`scripts/ops/baseline-public-hygiene.sql`): dropped dead `public.set_tenant_context(uuid,text)` + `public.clear_tenant_context()`; relocated `public.notify_outbox_event()` → `messaging` and `public.update_updated_at_column()` → `financial` (both trigger fns, NOT SECDEF; triggers follow by OID); `public` now holds only the goose table + extension fns. (3) **Dropped dead tables** before the identity merge (`auth.password_reset_tokens` + 3 `user_management` backups) + the regulatory-profiles / tenant-settings-blob tables. (4) New schemas since Rev 37: `jobs` (River — no RLS), `task`, `engagement`, `ocr`, plus `storage` (renamed from `files`). (5) The schema is now shipped as a single **baseline** (`20261103201816_baseline_schema.sql`); the 543 pre-baseline migrations are archived. **Authoritative current counts (live cut-over dev DB): 22 app schemas (excl. `public`), 233 tables (incl. 15 `audit` partitions; 218 excl.), 185 with `tenant_id`, 167 RLS-enabled, 161 FORCE-RLS + policy (fully protected), 181 policies.** The Summary + "RLS Coverage by Schema" tables below are refreshed to match. **Newly-surfaced coverage gaps** (flagged honestly, carried to `docs/BACKLOG.md`): 5 `financial` tables (`disbursement`, `historical_commission_rates`, `payment_batch_rows`, `payment_batches`, `payment_destination`) + 1 `owner` table (`renter_payment_status`) are RLS-enabled **with a policy but WITHOUT `FORCE`** — the table owner silently bypasses isolation (see the FORCE anti-pattern below); and `reporting.report_executions` carries `tenant_id` but has **RLS not enabled at all**. These are mostly newer ledger/payout tables added after Rev 22 that missed the `FORCE` line; a follow-up migration should close them. The older "Detailed Inventory by Schema" section headers were updated to the new schema names; their per-table rows are historical (table **names** are unchanged — only the schema prefix moved). SECDEF companion refreshed too — see security-definer-function-inventory.md.)

Last updated: 2026-10-03 (Rev 37 — **APPLIED** (local dev DB): messaging announcement scheduler → sqlc/pgx + River. Two new cross-tenant `SECURITY DEFINER` functions (`20261003214221`) — `messaging.list_scheduled_announcements_due(timestamptz)` + `messaging.list_expired_published_announcements(timestamptz)`: the announcement publish (~1m) / expire (~5m) jobs moved from robfig/cron+GORM `RunInSystemContext` to River periodic jobs; `messaging.announcements` is FORCE RLS so the cross-tenant reads go through these SECDEFs under `RunInSystemTx`, and the publish/expire write-back runs per-tenant under `RunInTenantTx` (scoped to each announcement's `tenant_id`). Both `RETURNS SETOF messaging.announcements`, `search_path` pinned `pg_catalog, messaging`, `EXECUTE → app_user`. See security-definer-function-inventory.md #29–30. **No new tables, no new RLS policies** — announcements already FORCE-RLS. Completes the messaging module's GORM removal (messaging now fully sqlc/pgx + River).)
Last updated: 2026-10-03 (Rev 36 — **APPLIED** (local dev DB): tax store GORM-exit (PR-5). One new cross-tenant `SECURITY DEFINER` function `tax.get_tax_account_by_id(uuid)` (`20261003182016`) — the installment-due sweeper loads each due installment's tax account (`tax.tax_accounts`, FORCE RLS) to populate the `TaxInstallmentDueEvent` payload with no tenant in scope; replaces the GORM read on `consolidated_tax_store.go`. `RETURNS SETOF tax.tax_accounts`, `search_path` pinned `pg_catalog, tax`, `EXECUTE → app_user`, called via `RunInSystemTx`. See security-definer-function-inventory.md #28. **No new tables, no new RLS policies** — `tax.tax_accounts` already FORCE-RLS. This completes the tax module's GORM removal (tax is now fully sqlc/pgx).)
Last updated: 2026-10-03 (Rev 35 — **APPLIED** (local dev DB): tax module GORM→sqlc/pgx finish. (1) New table **`tax.tax_notices`** — the `TaxNotice` domain relied on GORM AutoMigrate, so no migration ever created the table (verified absent on prod, 0 rows). Created to match the domain: timestamptz instants, nullable jsonb `amount` (Money), audit fields. RLS follows the project convention: `app.current_tenant()` helper + `FORCE ROW LEVEL SECURITY` + `tenant_isolation FOR ALL USING (tenant_id = app.current_tenant())` + explicit `GRANT … TO app_user`. Goose: `20261003101659_create_tax_notices.sql`. Tax schema: +1 table (13 → 14), all RLS-protected. (2) Two tables got their jsonb Money columns reconciled (AutoMigrate gaps, 0 prod rows): `tax.tax_declarations` (#1108) + `tax.tax_installments` jsonb amount/paid_amount/penalty_amount (#1110) — additive columns, no RLS change. (3) `date → timestamptz` conversions on `tax_declarations`, `tax_installments`, `tax_accounts`, `property_assessments` (dates stored UTC) — type changes only, no RLS change. (4) THREE new cross-tenant `SECURITY DEFINER` functions for the tax schedulers (see the SECURITY DEFINER section below + security-definer-function-inventory.md #25–27): `tax.list_pending_installments_due_within`, `tax.list_installments_for_reminders`, `tax.list_property_tax_accounts_by_ids`. No new RLS policies beyond tax_notices.)

Last updated: 2026-09-23 (Rev 34 — **APPLIED** (mobile-money Phase 0, P0-1): new table `financial.payment_provider_credentials` — per-tenant, per-provider mobile-money gateway credentials (BYO model). Columns: `id`, `tenant_id`, `provider` (CHECK: orange_money/wave/mtn_momo/mock_momo), `environment` (CHECK: sandbox/live), `merchant_id`, `base_url`, three `encrypted_*` BYTEA secret columns (AES-256-GCM via FieldEncryptor — never plaintext), `enabled`, `rotated_at`, audit fields; `UNIQUE (tenant_id, provider, environment)`. RLS follows the project convention: `app.current_tenant()` helper + `FORCE ROW LEVEL SECURITY` + `tenant_isolation FOR ALL USING (tenant_id = app.current_tenant())`. Goose: `20260923233315_create_payment_provider_credentials.sql`. Persisted via sqlc/pgx on the RLS-fenced financial pool (no GORM). Financial schema: +1 table (26 → 27), all RLS-protected. See docs/proposals/architecture/mobile-money/mobile-money-phase0-design.md §3A.)

Last updated: 2026-06-05 (Rev 33 — **APPLIED** (grace-period branch, local dev DB): Phase 1 of the lease-payment grace-period + period-matching feature. Six additive migrations on the rental schema; **no new tables, no new policies** — all changes inherit the existing `tenant_isolation` policy + `FORCE ROW LEVEL SECURITY` on the parent tables. (1) `ALTER TABLE rental.rent_payments ADD COLUMN period_index INT` (nullable; tightened to NOT NULL in a follow-up after backfill verification). Partial index `idx_rent_payments_lease_period ON (lease_id, period_index) WHERE payment_kind='recurring'`. Goose: `20260605162701_add_period_index_to_rent_payments.sql`. (2) New PL/pgSQL function `rental.period_index(d, anchor, freq, basis)` (IMMUTABLE) — single source of truth for lease-anchored period derivation, mirrors Go `DerivePeriodIndex` byte-for-byte. Goose: `20260605162702_create_period_index_function.sql`. (3) One-shot idempotent UPDATE backfilling `period_index` from `due_date + lease.start_date + cadence`. Runs as `maagi_user` (BYPASSRLS) at Goose startup. Goose: `20260605162703_backfill_period_index_on_rent_payments.sql`. (4) `ALTER TABLE rental.rent_payments ADD COLUMN applications JSONB NOT NULL DEFAULT '[]'` + GIN index `idx_rent_payments_applications_gin USING gin (applications jsonb_path_ops)` for the FindApplicationByReceiptID containment query. Goose: `20260605162704_add_applications_to_rent_payments.sql`. (5) BEFORE INSERT OR UPDATE OF applications trigger `trg_rent_payments_paid_amount` calling `rental.recompute_paid_amount_from_applications()` — denormalises both `amount_paid` (JSONB, authoritative) and `paid_amount` (NUMERIC, legacy mirror) from SUM(applications[].amount.amount). Goose: `20260605162705_paid_amount_trigger_from_applications.sql`. (6) `ALTER TABLE rental.leases ADD COLUMN credit_balance JSONB` (nullable; NULL = no credit held). Goose: `20260605162706_add_credit_balance_to_leases.sql`. Schema counts unchanged. Function verification: `SELECT rental.period_index(...)` returns expected values for all 6 boundary cases (monthly+advance anchor-day boundary, quarterly+advance with mid-year anchor, monthly+arrears early clamp, pre-anchor clamp, bi-monthly P2, quadrimonthly arrears P1).)

Last updated: 2026-06-01 (Rev 32 — **PENDING APPLY** (cadence branch, local dev DB): Design A consolidation of the first-payment artefact. (1) `DROP TABLE rental.lease_first_payments CASCADE` — the standalone aggregate is removed; its `tenant_isolation` RLS policy + partial index + `ON DELETE CASCADE` FK all drop with the table. Rental schema: -1 table (back to where it was after Rev 30). (2) `ALTER TABLE rental.rent_payments ADD COLUMN payment_kind VARCHAR(32) NOT NULL DEFAULT 'recurring'` + `ADD COLUMN line_items JSONB` + `ADD CHECK (payment_kind IN ('recurring','first_payment'))`. Existing `tenant_isolation` policy on `rental.rent_payments` continues to cover the new columns unchanged. Partial index `idx_rent_payments_pending_first ON (tenant_id, status) WHERE payment_kind='first_payment' AND status NOT IN ('paid','overpaid')` replaces the dropped `idx_lease_first_payments_tenant_status` with semantically equivalent coverage on the consolidated row. Goose: `20260601064416_consolidate_first_payment_into_rent_payments.sql`. Will flip PENDING → APPLIED when this migration runs on the cadence branch's local dev DB.)

Last updated: 2026-05-31 (Rev 31 — **APPLIED** (cadence branch, local dev DB): lease-payment-cadence + first-payment Phase 1A. (1) New table `rental.lease_first_payments` (1:1 with `rental.leases`, ON DELETE CASCADE) holding the first-payment lifecycle (`pending_collection | collected | waived`). Columns: `id`, `tenant_id`, `lease_id` (UNIQUE FK), `snapshot JSONB` (frozen first-payment composition incl. resolved fees), `total_amount JSONB`, `status` + completeness CHECK (collected status requires `collected_at` / `collected_by` / `payment_method`), `payment_reference`, `notes`, audit fields, `version`. Partial index `idx_lease_first_payments_tenant_status WHERE status='pending_collection'`. RLS follows the project convention: `app.current_tenant()` helper + `FORCE ROW LEVEL SECURITY` + `tenant_isolation FOR ALL USING (tenant_id = app.current_tenant())`. Goose: `20260531170902_create_lease_first_payments.sql`. (2) Additive nullable column `settings JSONB` on `rental.leases` — sparse per-lease overrides for `payment_profile`; existing `tenant_isolation` policy continues to cover the new column unchanged. Goose: `20260531170901_add_settings_to_leases.sql`. Rental schema: +1 table. Migrations 20260531170901 + 20260531170902 successfully applied on the cadence branch's local dev DB on 2026-05-31.)

Last updated: 2026-05-28 (Rev 30 — **APPLIED**: additive column `owner_statement_attribution_mode VARCHAR(20) NOT NULL DEFAULT 'clearance'` on `tenant.organizations`. Existing multi-policy set (`tenant_creation`, `tenant_isolation`, `tenant_update`, `tenant_delete`, `platform_admin_readonly`, `platform_admin_update`, `platform_admin_delete`) and `FORCE ROW LEVEL SECURITY` unchanged — additive column only. No new table. Introduced by Phase A.5 of the owner-statements-unification plan (decisions.md Q2). Goose: `20260528122332_add_owner_statement_attribution_mode.sql`.)

Last updated: 2026-05-26 (Rev 29 — **APPLIED**: `rental.rent_payment_events` gained 2 columns (`cleared_at`, `cleared_by_event_id`) + partial index `idx_rent_payment_events_pending_unsettled` for per-cheque selective clearance. `cleared_by_event_id` is a self-reference FK to the `cleared` event that consumed the pending one (ON DELETE SET NULL). Existing `tenant_isolation` policy unchanged — additive columns only. Goose: `20260601000005_rent_payment_event_clearance_link.sql`.)

Last updated: 2026-05-26 (Rev 28 — **APPLIED**: new table `rental.rent_payment_events` for per-transition audit (drives the timeline drawer UI). One row inserted at every state change — payment_recorded, pending_recorded, cleared, reversed, refunded, late_fee_applied. Columns: id, tenant_id, rent_payment_id (FK ON DELETE CASCADE), event_type (CHECK constraint), amount, currency, payment_method, transaction_id, cheque_bank, cheque_number, clearance_reference, reversal_reason, notes, actor_id, occurred_at. Two indexes (payment+occurred, tenant+occurred). RLS follows the project convention: `app.current_tenant()` helper + `FORCE`. Rental schema count: 17 → 18 tables. Goose: `20260601000004_create_rent_payment_events.sql`.)

Last updated: 2026-05-25 (Rev 27 — **APPLIED**: `rental.rent_payments` gained 3 pending-intent columns (`pending_amount`, `pending_payment_method`, `pending_transaction_id`) to support Option B of the async-clearance workflow. ProcessPayment's async path now stashes the cheque amount + method in these columns instead of flipping `Status=paid` / `AmountPaid=<amount>` prematurely; `Clear()` moves the staged intent into the real columns and publishes `PaymentReceivedEvent`. Existing `tenant_isolation` policy unchanged — additive columns only. All existing rows default to `pending_amount=0` and empty strings — backwards-compatible. Rental schema table count unchanged. Goose: `20260601000003_rent_payment_pending_intent_columns.sql`.)

Last updated: 2026-05-25 (Rev 26 — **APPLIED**: `owner.owner_statements` gained 5 supersede-tracking columns (`revision_number`, `supersedes_statement_id`, `superseded_by_statement_id`, `superseded_at`, `supersede_reason`) + partial index `idx_owner_statements_supersedes` on `supersedes_statement_id WHERE NOT NULL`. Status CHECK constraint extended to include `'superseded'`. Existing `tenant_isolation` policy unchanged — additive columns only; no new table, no policy modification needed. All existing rows default to `revision_number=1`, NULL links, and `supersede_reason=''` — backwards-compatible. Owner schema table count unchanged. Goose: `20260601000002_owner_statement_supersede.sql`.)

Last updated: 2026-05-25 (Rev 25 — **APPLIED**: `rental.rent_payments` gained 8 clearance-tracking columns (`clearance_status`, `cleared_at`, `cleared_by`, `clearance_reference`, `reversed_at`, `reversed_by`, `reversal_reason`, `unapplied_amount`) + partial index `idx_rent_payments_clearance_status` on `(tenant_id, clearance_status) WHERE clearance_status = 'pending'`. Existing `tenant_isolation` policy unchanged — this is an additive column change only; no new table, no policy modification needed. All existing rows default to `clearance_status='cleared'` and `unapplied_amount=0` — backwards-compatible. Rental schema table count unchanged. Goose: `20260601000001_rent_payment_clearance_columns.sql`.)

Last updated: 2026-05-24 (Rev 24 — **APPLIED**: Fixed RLS policy regression on the two Phase 1 Payment Center tables. Migration `20260525000004_fix_disbursement_rls_setting_name.sql` drops and recreates `tenant_isolation` on `financial.disbursement` + `financial.payment_destination` using the project convention: `app.current_tenant()` helper + `FORCE ROW LEVEL SECURITY`. Discovered when KCRA's owner-disbursement import created 2207 `financial.transactions` rows successfully but the per-row mirror into `financial.disbursement` failed every time with `pq: new row violates row-level security policy for table "disbursement"`. Root cause: the original Phase 1 policies used `current_setting('app.current_tenant', ...)` — wrong setting name (codebase sets `app.current_tenant_id`) AND missing `FORCE` (table owner `maagi_user` would otherwise silently bypass isolation). Source migrations `20260525000001` + `20260525000002` also rewritten to match the convention so a fresh DB doesn't reintroduce the bug. See "Policy Convention" section below — agents bringing up new RLS-enabled tables MUST follow it.)

Last updated: 2026-05-24 (Rev 23 — **APPLIED**: Payment Center revamp Phase 1 added two new tables to `financial` — `payment_destination` (polymorphic by `payee_type` + `destination_kind`) and `disbursement` (polymorphic by `payee_type`, with the 7-state lifecycle: draft → pending_signature → deposited → confirmed → validated + cancelled/failed terminal). ⚠️ The originally-shipped policies on both tables were broken — fixed in Rev 24. Goose migrations: `20260525000001_create_payment_destination.sql` + `20260525000002_create_disbursement.sql`. Migration 1 also backfills owner bank accounts from `owner.owner_financial_accounts` (the actual owner-bank link table; `financial.bank_accounts` is a separate catalog with no owner_id and was NOT a viable backfill source — corrected during Wave 3). Financial schema: **28 tables / 27 RLS-enabled / 27 fully protected**.)

Last updated: 2026-05-22 (Rev 22: P7 auto-statement — migration `20260522200000` adds 6 columns to `financial.payment_batches` (`auto_deliver_statements`, `completed_at`, `payment_method`, `external_reference`, `statements_generated`, `statements_delivered`). No new table; all columns inherit the existing `payment_batches_tenant_isolation` RLS policy. financial schema count unchanged: 26 tables / 25 RLS-enabled / 25 fully protected.)

## Summary

> **As of Rev 38 (2026-11-05, post schema-rename + migration-baseline cutover).** Counts regenerated from the live cut-over dev DB — schema names are the NEW names (see the rename map in the Rev 38 header). The "Detailed Inventory by Schema" section further down still narrates per-table rows under the OLD schema names (table **names** are unchanged; only the schema prefix moved) — read it with the rename map.

| Metric | Count |
|--------|-------|
| Total schemas (excl. `public`) | 22 |
| Total tables | 233 (incl. 15 `audit` partitions; **218** excl.) |
| Tables with `tenant_id` column | 185 |
| Tables RLS-enabled | 167 |
| Tables with RLS + FORCE + policy (fully protected) | **161** |
| Tables with `tenant_id` but RLS not enabled | 18 (15 audit partitions + 2 messaging bus + 1 gap — see below) |
| Tables RLS-enabled but **missing `FORCE`** | **6 (coverage gap — see below)** |
| Total policies | 181 |
| Policies using inline `current_setting(...)` instead of `app.current_tenant()` | legacy set remains (see "Known-broken policies") |

### Tables with `tenant_id` but RLS not enabled (18)

| Table(s) | Count | Reason |
|----------|:-----:|--------|
| `audit.audit_events_2025_10` … `_2026_12` | 15 | Partitions — inherit RLS from parent `audit.audit_events` |
| `messaging.event_inbox`, `messaging.event_outbox` | 2 | Cross-tenant event bus (outbox pattern), accessed outside RLS |
| `reporting.report_executions` | 1 | ✅ **Closed in Rev 42** (`20261123180112`): RLS enabled + FORCE + `tenant_isolation` |

### Tables RLS-enabled but missing `FORCE` (6 — coverage gap)

Policy exists and RLS is on, but without `FORCE` the table **owner** (`maagi_user`) silently bypasses isolation. Mostly newer ledger/payout tables added after Rev 22 that omitted the `FORCE` line. ✅ **Closed in Rev 42** (`20261123180112_close_rls_gaps.sql`): all six are now forced (two had been forced earlier).

| Table | Schema |
|-------|--------|
| `disbursement` | financial |
| `historical_commission_rates` | financial |
| `payment_batch_rows` | financial |
| `payment_batches` | financial |
| `party_accounts` (was `payment_destination`) | financial |
| `renter_payment_status` | owner |

### RLS Coverage by Schema

Columns: Total tables (incl. partitions) · with `tenant_id` · RLS-enabled · fully protected (RLS+FORCE+policy) · policies.

| Schema | Tables | tenant_id | RLS-Enabled | Fully Protected | Policies |
|--------|:------:|:---------:|:-----------:|:---------------:|:--------:|
| audit | 17 | 17 | 2 | 2 | 3 |
| config | 16 | 4 | 4 | 4 | 4 |
| documents | 7 | 5 | 5 | 5 | 5 |
| engagement | 1 | 1 | 1 | 1 | 1 |
| financial | 36 | 34 | 34 | **29** | 34 |
| health | 6 | 5 | 5 | 5 | 5 |
| identity | 32 | 21 | 21 | 21 | 25 |
| import | 2 | 2 | 2 | 2 | 2 |
| jobs | 5 | 0 | 0 | 0 | 0 |
| maintenance | 4 | 4 | 4 | 4 | 4 |
| messaging | 11 | 6 | 4 | 4 | 4 |
| notifications | 2 | 2 | 2 | 2 | 2 |
| ocr | 2 | 2 | 2 | 2 | 2 |
| owner | 24 | 17 | 17 | **16** | 17 |
| property | 10 | 10 | 10 | 10 | 10 |
| rental | 26 | 25 | 25 | 25 | 28 |
| reporting | 5 | 4 | 3 | 3 | 3 |
| sales | 4 | 4 | 4 | 4 | 4 |
| storage | 2 | 2 | 2 | 2 | 2 |
| task | 1 | 1 | 1 | 1 | 1 |
| tax | 13 | 13 | 13 | 13 | 13 |
| tenant | 7 | 6 | 6 | 6 | 12 |
| **Total** | **233** | **185** | **167** | **161** | **181** |

**Schemas with no RLS by design:** `jobs` (River background-queue tables — no `tenant_id`, operated by the worker role, not tenant-scoped). Tables without `tenant_id` (junction tables, global/L0 catalogs in `config`, FK-only tables) do not require RLS policies. The **bold** Fully-Protected figures (financial, owner) reflect the `FORCE` gap listed above.

---

## Policy Convention — REQUIRED for every new RLS-enabled table

Set by Wave 1 (`20260318000001_rls_wave1_owner_financial_docs.sql`). All new tables MUST follow this exact pattern:

```sql
ALTER TABLE <schema>.<table> ENABLE ROW LEVEL SECURITY;
ALTER TABLE <schema>.<table> FORCE  ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON <schema>.<table>
    FOR ALL USING (tenant_id = app.current_tenant());
```

### Why each piece matters

| Piece | Why |
|-------|-----|
| `app.current_tenant()` (helper, defined in `20260312000001_create_app_helper_functions.sql`) | Reads `app.current_tenant_id` and runs it through `NULLIF + ::UUID` so empty/unset settings yield NULL instead of an `invalid input syntax for type uuid` error. Single point of change if the setting ever evolves. `STABLE SECURITY DEFINER` with locked `search_path` is hardened against schema shenanigans. |
| `ENABLE ROW LEVEL SECURITY` | Activates policy enforcement for non-owner roles. |
| `FORCE ROW LEVEL SECURITY` | Closes the silent escape hatch — without `FORCE`, the table OWNER (`maagi_user`) bypasses RLS even when policies exist. Any code path that doesn't `SET ROLE` away gets unfiltered cross-tenant access. |
| `tenant_isolation` policy name | Conventional name used by every other table. Operators look for this name when auditing. |
| `FOR ALL USING (...)` — no explicit `WITH CHECK` | When only `USING` is given, Postgres reuses it as `WITH CHECK` for INSERT/UPDATE. Idiomatic in this codebase; do not duplicate. |

### Anti-patterns — DO NOT do this

```sql
-- ❌ Raw current_setting — bypasses the helper, easy to typo the name
USING (tenant_id = current_setting('app.current_tenant', TRUE)::UUID)

-- ❌ Missing FORCE — table owner silently bypasses isolation
ALTER TABLE foo ENABLE ROW LEVEL SECURITY;  -- without the FORCE line right after

-- ❌ Wrong setting name (THE recurring bug — codebase uses _id suffix)
USING (tenant_id = current_setting('app.current_tenant', TRUE)::UUID)
--                                  ^^^^^^^^^^^^^^^^^^^ missing _id
```

The Phase 1 Payment Center tables shipped with both anti-patterns above (wrong name + no FORCE) and the runtime importer hit `pq: new row violates row-level security policy` on every single INSERT. Goose-time inserts succeeded because Goose runs as the table owner, masking the bug from migration tests.

### Verification checklist

Before merging a migration that creates an RLS-enabled table:

1. `grep -n "app.current_tenant()" <new-migration>.sql` — confirm the helper is used
2. `grep -n "FORCE ROW LEVEL SECURITY" <new-migration>.sql` — confirm `FORCE` is present
3. After local apply: `SELECT polname, qual::text FROM pg_policies WHERE schemaname='<schema>' AND tablename='<table>'` and confirm `qual` is `(tenant_id = app.current_tenant())`
4. Smoke test: as a tenant-scoped role (NOT as `maagi_user`), attempt an INSERT into the new table — it must succeed when `app.current_tenant_id` matches and fail otherwise

### Known-broken policies (legacy, not yet migrated)

A `grep` over `pg_policies` reveals **~128 policies still using raw `current_setting('app.current_tenant', ...)`** (no helper, often the wrong setting name). These are latent bugs — they only manifest when something tries to INSERT/UPDATE under a role that doesn't bypass RLS. Migrating them is its own cleanup wave (not yet scheduled). When you touch a table whose policy is in this set, take the opportunity to fix it in the same migration.

---

## Application RLS Configuration

### Flow: HTTP Request → PostgreSQL RLS

```
HTTP Request
  → AuthMiddleware: extract JWT → tenant_id + role
  → TenantContextMiddleware:
      1. BEGIN transaction
      2. SET ROLE app_user
      3. set_config('app.current_tenant_id', tenantID, true)  -- LOCAL scope
         set_config('app.current_user_role', role, true)
      4. Wrap in SavepointConnPool → store in context
  → GORM callbacks redirect all queries to RLS transaction
  → PostgreSQL policies evaluate: tenant_id = app.current_tenant()
  → COMMIT / ROLLBACK
```

### Key components

| Component | File | Purpose |
|-----------|------|---------|
| Auth middleware | `internal/modules/auth/interfaces/http/middleware/auth_middleware.go` | Extracts JWT, sets `tenant_id` and `role` in context |
| Tenant context middleware | `internal/shared/presentation/middleware/tenant_context.go` | Opens per-request transaction, `SET ROLE`, `SET LOCAL` |
| GORM callbacks | `internal/shared/infrastructure/database/tenant_context.go` | Redirects queries to RLS transaction |
| Background RLS | `database.RunInBackgroundRLSContext()` | Same flow for async/event-driven operations |
| System context | `database.RunInSystemContext()` | `SET ROLE` only (no tenant) for cross-tenant batch jobs |
| Startup config | `cmd/api/main.go` (lines 156-164) | `SetRLSDatabase()`, `SetExecutionRole("app_user")` |

### PostgreSQL role chain

```
maagi_app (LOGIN, NOINHERIT)
  └─ SET ROLE → app_user (NOLOGIN, INHERIT)
                  └─ has CRUD grants on all application tables

migration_role (LOGIN, NOINHERIT, BYPASSRLS)
  └─ Goose schema migrations
  └─ Pre-auth lookups via app.SuperDB = migrationDB (login, audit, session create)
```

`DB_EXECUTION_ROLE=app_user` in `.env.local` and production `.env`.

**Role-attribute invariants (required for the runtime to function):**

| Role | Required attributes | Why |
|---|---|---|
| `maagi_app` | LOGIN, NOINHERIT, `BYPASSRLS=f` | Runtime app pool. NOINHERIT forces explicit SET ROLE; not having BYPASSRLS is what makes the RLS policies actually enforce. |
| `app_user` | NOLOGIN, INHERIT, `BYPASSRLS=f` | Execution role the runtime SET-ROLEs into. Has the table grants; RLS still applies. |
| `migration_role` | LOGIN, NOINHERIT, **`BYPASSRLS=t`** | Schema migrations + pre-auth lookup path. **The BYPASSRLS attribute is load-bearing** — without it, login fails for every user in the env because the pre-auth lookup can't see any rows. See `docs/operations/migration-role-bypassrls-fix.md` for the one-time operator fix when drift is observed. |
| `maagi_user` | LOGIN, SUPERUSER | DB owner, runs `docker exec psql` operator commands. NOT used by the runtime app after Phase 5; reserved for break-glass + initial bootstrap. |

The original migration `20260614231327_create_migration_role_and_transfer_ownership.sql`
intended `BYPASSRLS NOINHERIT` for `migration_role` but the `CREATE
ROLE` is guarded by `IF NOT EXISTS`. Any env where the role pre-existed
without those attributes silently drifts. Symptoms + fix are
documented in `docs/operations/migration-role-bypassrls-fix.md`.

---

## Detailed Inventory by Schema

> **⚠ Historical section — schema names below predate the Rev 38 rename.** The per-table rows are kept for their table-level detail (table **names** are unchanged), but the schema headers use the OLD names. Apply the rename map to read them against the current DB:
> `user_management` **+** `auth` → **`identity`** (merged) · `audit_management` → `audit` · `documents_management` → `documents` · `import_management` → `import` · `health_management` → `health` · `files` → `storage`.
> For authoritative current per-schema counts, use the **RLS Coverage by Schema** table in the Summary above (regenerated from the live DB), not the "(N tables)" figures in these historical headers. Schemas added after this section was written — `config`, `jobs`, `task`, `engagement`, `ocr`, `sales` — have no narrative below; see the Summary table.

### tenant (5 tables) — FULLY COVERED

| Table | tenant_id | RLS | FORCE | Policies | Notes |
|-------|:---------:|:---:|:-----:|----------|-------|
| organizations | Yes (`id`) | Yes | Yes | tenant_creation (INSERT), tenant_isolation (ALL), tenant_update (UPDATE), tenant_delete (DELETE), platform_admin_readonly (SELECT), platform_admin_update (UPDATE), platform_admin_delete (DELETE) | |
| tenant_settings | Yes | Yes | Yes | tenant_isolation, platform_admin_readonly | |
| registrations | Yes | Yes | Yes | tenant_isolation | |
| lease_numbering_schemes | Yes | Yes | Yes | tenant_isolation | Added `20260417000002`; versioned lease numbering config per tenant |
| lease_sequence_counters | Yes | Yes | Yes | tenant_isolation | Added `20260417000002`; atomic sequence counters for lease number generation |

### user_management (20 tables)

| Table | tenant_id | RLS | FORCE | Policies | Notes |
|-------|:---------:|:---:|:-----:|----------|-------|
| users | Yes | Yes | Yes | tenant_isolation, platform_admin_readonly | |
| roles | Yes | Yes | Yes | tenant_isolation, platform_admin_readonly | |
| role_permissions | No | Yes | No | tenant_isolation (`USING (true)`) | Junction table — permissive |
| user_roles | No | Yes | No | tenant_isolation (`USING (true)`) | Junction table — permissive |
| permissions | Yes | Yes | Yes | tenant_isolation | |
| permission_cache | Yes | Yes | Yes | tenant_isolation | |
| activation_codes | Yes | Yes | Yes | tenant_isolation | SuperDB for pre-auth |
| departments | Yes | Yes | Yes | tenant_isolation | |
| magic_links | Yes | Yes | Yes | tenant_isolation | SuperDB for pre-auth |
| onboarding_progress | Yes | Yes | Yes | tenant_isolation | |
| otp_codes | Yes | Yes | Yes | tenant_isolation | SuperDB for pre-auth |
| password_reset_tokens | Yes | Yes | Yes | tenant_isolation | SuperDB for pre-auth |
| role_audit_log | Yes | Yes | Yes | tenant_isolation | |
| role_hierarchy | No | — | — | — | No tenant_id — FK to roles |
| team_invitations | Yes | Yes | Yes | tenant_isolation | |
| tenant_policy_overrides | Yes | Yes | Yes | tenant_isolation | |
| tenant_memberships | Yes | Yes | Yes | tenant_isolation | Added `20260428000001`; links users to tenants with per-tenant role and language. SECURITY DEFINER `find_user_memberships_by_email()` for pre-auth lookup. |
| cross_tenant_access | No | — | — | — | System table, no tenant_id |
| cross_tenant_audit_log | No | — | — | — | System table, no tenant_id |
| users_usertype_backup | No | — | — | — | Migration backup table |

### auth (12 tables)

| Table | tenant_id | RLS | FORCE | Policies | Notes |
|-------|:---------:|:---:|:-----:|----------|-------|
| sessions | Yes | Yes | Yes | tenant_isolation | |
| api_keys | Yes | Yes | Yes | tenant_isolation | |
| passkey_credentials | Yes | Yes | Yes | tenant_isolation | SuperDB for pre-auth |
| passkey_sessions | Yes | Yes | Yes | tenant_isolation | SuperDB for pre-auth |
| refresh_tokens | No | — | — | — | No tenant_id |
| password_reset_tokens | No | — | — | — | No tenant_id |
| email_verification_tokens | No | — | — | — | No tenant_id |
| two_factor_auth | No | — | — | — | No tenant_id |
| login_attempts | No | — | — | — | No tenant_id |
| oauth_providers | No | — | — | — | Global catalog |
| oauth_accounts | No | — | — | — | No tenant_id |

### property (10 tables) — FULLY COVERED

| Table | tenant_id | RLS | FORCE | Policies |
|-------|:---------:|:---:|:-----:|----------|
| properties | Yes | Yes | Yes | tenant_isolation |
| units | Yes | Yes | Yes | tenant_isolation |
| sales_listings | Yes | Yes | Yes | tenant_isolation |
| rental_listings | Yes | Yes | Yes | tenant_isolation |
| sales_offers | Yes | Yes | Yes | tenant_isolation |
| rental_applications | Yes | Yes | Yes | tenant_isolation |
| property_viewings | Yes | Yes | Yes | tenant_isolation |
| property_code_audit | Yes | Yes | Yes | tenant_isolation |
| property_documents | Yes | Yes | Yes | tenant_isolation |
| property_images | Yes | Yes | Yes | tenant_isolation |

### owner (17 tables)

| Table | tenant_id | RLS | FORCE | Policies | Notes |
|-------|:---------:|:---:|:-----:|----------|-------|
| owners | Yes | Yes | Yes | tenant_isolation | |
| owner_groups | Yes | Yes | Yes | tenant_isolation | |
| owner_group_members | Yes | Yes | Yes | tenant_isolation | |
| management_agreements | Yes | Yes | Yes | tenant_isolation | |
| agreement_templates | Yes | Yes | Yes | tenant_isolation | |
| owner_statements | Yes | Yes | Yes | tenant_isolation | |
| owner_rental_incomes | Yes | Yes | Yes | tenant_isolation | |
| owner_adjustments | Yes | Yes | Yes | tenant_isolation | |
| payment_schedules | Yes | Yes | Yes | tenant_isolation | |
| encryption_audit | Yes | Yes | Yes | tenant_isolation | |
| legal_documents | Yes | Yes | Yes | tenant_isolation | |
| owner_messages | Yes | Yes | Yes | tenant_isolation | |
| owner_activities | Yes | Yes | Yes | tenant_isolation | |
| owner_documents | Yes | Yes | Yes | tenant_isolation | |
| property_owners | Yes | Yes | Yes | tenant_isolation | |
| renter_payment_status | Yes | Yes | Yes | renter_payment_status_tenant_isolation | Added via migration `20260327000002`; uses `app.current_tenant()` |
| agreement_amendments | No | — | — | — | FK to management_agreements |
| agreement_metrics | No | — | — | — | FK to management_agreements |
| agreement_notifications | No | — | — | — | FK to management_agreements |
| owner_communications | No | — | — | — | FK to owners |
| owner_expenses | No | — | — | — | FK to owners |
| owner_payments | No | — | — | — | FK to owners |
| revenue_sharing_rules | No | — | — | — | FK to owners |

### rental (18 tables) — FULLY COVERED

| Table | tenant_id | RLS | FORCE | Policies |
|-------|:---------:|:---:|:-----:|----------|
| leases | Yes | Yes | Yes | tenant_isolation |
| renters | Yes | Yes | Yes | tenant_isolation |
| prospects | Yes | Yes | Yes | tenant_isolation |
| lease_amendments | Yes | Yes | Yes | tenant_isolation |
| lease_transfers | Yes | Yes | Yes | tenant_isolation |
| lease_party_events | Yes | Yes | Yes | tenant_isolation |
| lease_parties | Yes | Yes | Yes | tenant_isolation |
| rent_payments | Yes | Yes | Yes | tenant_isolation |
| renter_activations | Yes | Yes | Yes | tenant_isolation |
| renter_activation_attempts | Yes | Yes | Yes | tenant_isolation |
| renter_activation_notifications | Yes | Yes | Yes | tenant_isolation |
| bulk_import_jobs | Yes | Yes | Yes | tenant_isolation |
| bulk_import_records | Yes | Yes | Yes | tenant_isolation |
| bulk_import_validation_reports | Yes | Yes | Yes | tenant_isolation |
| prospect_lifecycle_events | Yes | Yes | Yes | tenant_isolation |
| prospect_proformas | Yes | Yes | Yes | tenant_isolation |
| vetting_workflows | Yes | Yes | Yes | tenant_isolation (ALL), tenant_insert (INSERT), tenant_update (UPDATE), tenant_delete (DELETE) |
| lease_renewals | No | — | — | — | FK to leases |

### financial (22 tables) — FULLY COVERED

| Table | tenant_id | RLS | FORCE | Policies | Notes |
|-------|:---------:|:---:|:-----:|----------|-------|
| invoices | Yes | Yes | Yes | tenant_isolation | |
| payments | Yes | Yes | Yes | tenant_isolation | |
| transactions | Yes | Yes | Yes | tenant_isolation | |
| expense_categories | Yes | Yes | Yes | tenant_isolation | |
| budgets | Yes | Yes | Yes | tenant_isolation | |
| renter_accounts | Yes | Yes | Yes | tenant_isolation | |
| owner_accounts | Yes | Yes | Yes | tenant_isolation | |
| ledger_entries | Yes | Yes | Yes | tenant_isolation | |
| agency_accounts | Yes | Yes | Yes | tenant_isolation | |
| commissions | Yes | Yes | Yes | tenant_isolation | |
| recurring_invoice_schedules | Yes | Yes | Yes | tenant_isolation | |
| invoice_html_templates | Yes | Yes | Yes | tenant_isolation | |
| revenues | Yes | Yes | Yes | tenant_isolation | |
| invoice_items | Yes | Yes | Yes | tenant_isolation | |
| vendors | Yes | Yes | Yes | tenant_isolation | Added `20260411000009`; expense module Phase 1. Policy uses `NULLIF(current_setting(...), '')::UUID`. |
| vendor_accounts | Yes | Yes | Yes | tenant_isolation | Added `20260411000011`; expense module Phase 1. One account per vendor per tenant (unique index). |
| expenses | Yes | Yes | Yes | tenant_isolation | Added `20260411000012`; expense module Phase 1. Replaces `owner.owner_expenses` as first-class resource. |
| ledger_adjustments | Yes | Yes | Yes | tenant_isolation | Added `20260411000015`; Phase 2b. The approvable, reversible escape hatch for corrective writes to `ledger_entries`. |
| recurring_expense_schedules | Yes | Yes | Yes | tenant_isolation | Added `20260411000013`; Phase 5. Templates for auto-generating Expense rows on a cron cadence. Scheduler uses SystemContext for cross-tenant sweep. |
| owner_advances | Yes | Yes | Yes | tenant_isolation | Added `20260411000014`; Phase 8. OwnerAdvance aggregate — lifecycle: requested → approved → disbursed → partially_recouped → fully_recouped. FIFO recoupment from rent payments. |
| owner_advance_recoupments | Yes | Yes | Yes | tenant_isolation | Added `20260411000014`; Phase 8. AdvanceRecoupmentEntry — FK to owner_advances ON DELETE CASCADE. Audit trail of each recoupment event. |
| payment_provider_credentials | Yes | Yes | Yes | tenant_isolation | Added `20260923233315`; mobile-money Phase 0 (P0-1). Per-tenant BYO gateway credentials; `encrypted_*` secret columns are AES-256-GCM (FieldEncryptor), never plaintext. `UNIQUE (tenant_id, provider, environment)`. sqlc/pgx, no GORM. |
| disbursement_payments | Yes | Yes | Yes | tenant_isolation | Added `20261121183527`. Payments that settle a payout; append-only (`SELECT, INSERT` for app_user). FK to `financial.disbursement` ON DELETE CASCADE. |
| review_items | Yes | Yes | Yes | tenant_isolation | Added `20261121201140`. Paid lines held in the review bucket until decided (`SELECT, INSERT, UPDATE` for app_user). |
| payment_links | Yes | Yes | Yes | tenant_isolation | Added `20261115113810`. Links that let a renter pay without signing in; only the SHA-256 of the token is stored (`UNIQUE (token_hash)`). Public requests resolve the tenant via SECURITY DEFINER `financial.lookup_payment_link_by_hash`, then read under RLS. |
| renter_payment_preferences | Yes | Yes | Yes | tenant_isolation | Added `20261115113810`. How a renter last paid (provider, phone, PI-SPI alias), keyed `(tenant_id, renter_id)`; prefills the portal and payment links. |
| budget_items | No | — | — | — | FK to budgets |
| bank_catalog | No | — | — | — | No tenant_id, no RLS needed. Global read-only catalog of banks for cheque payment capture. Added `20260418000001`. SELECT granted to `app_user`. |

### maintenance (4 tables) — FULLY COVERED

| Table | tenant_id | RLS | FORCE | Policies |
|-------|:---------:|:---:|:-----:|----------|
| work_orders | Yes | Yes | Yes | tenant_isolation |
| maintenance_requests | Yes | Yes | Yes | tenant_isolation |
| contractors | Yes | Yes | Yes | tenant_isolation |
| preventive_schedules | Yes | Yes | Yes | tenant_isolation |

### tax (14 tables)

| Table | tenant_id | RLS | FORCE | Policies | Notes |
|-------|:---------:|:---:|:-----:|----------|-------|
| property_tax_accounts | Yes | Yes | Yes | tenant_isolation | FK-based policy via owner_id |
| tax_notices | Yes | Yes | Yes | tenant_isolation | Created 2026-10-03 (`20261003101659`) — AutoMigrate gap; see Rev 35 |
| tax_accounts | Yes | Yes | Yes | tenant_isolation | |
| tax_account_management_periods | Yes | Yes | Yes | tenant_isolation | |
| property_assessments | Yes | Yes | Yes | tenant_isolation | |
| tax_declarations | Yes | Yes | Yes | tenant_isolation | |
| tax_documents | Yes | Yes | Yes | tenant_isolation | |
| tax_exemptions | Yes | Yes | Yes | tenant_isolation | |
| tax_installments | Yes | Yes | Yes | tenant_isolation | |
| tax_legal_proceedings | Yes | Yes | Yes | tenant_isolation | |
| tax_payment_schedules | Yes | Yes | Yes | tenant_isolation | |
| tax_payments | Yes | Yes | Yes | tenant_isolation | |
| tax_reminders | Yes | Yes | Yes | tenant_isolation | |
| country_configs | No | — | — | — | Global catalog |

### files (1 table) — FULLY COVERED

| Table | tenant_id | RLS | FORCE | Policies |
|-------|:---------:|:---:|:-----:|----------|
| files | Yes | Yes | Yes | tenant_isolation |

### audit_management (2 tables + 15 partitions) — FULLY COVERED

| Table | tenant_id | RLS | FORCE | Policies | Notes |
|-------|:---------:|:---:|:-----:|----------|-------|
| audit_events (parent) | Yes | Yes | Yes | tenant_isolation, platform_admin_readonly | Partitions inherit RLS |
| audit_events_2025_10 … 2026_12 | Yes | — | — | (inherited) | 15 monthly partitions |
| authorization_decisions | Yes | Yes | Yes | tenant_isolation | |

### documents_management (7 tables)

| Table | tenant_id | RLS | FORCE | Policies | Notes |
|-------|:---------:|:---:|:-----:|----------|-------|
| documents | Yes | Yes | Yes | tenant_isolation | |
| document_revisions | Yes | Yes | Yes | tenant_isolation | One row per render (Rev 44); FK to documents, cascade |
| render_failures | Yes | Yes | Yes | tenant_isolation | Documents whose last render failed (2026-11-29) |
| templates | Yes | Yes | Yes | tenant_isolation | |
| brand_settings | Yes | Yes | Yes | tenant_isolation | |
| document_automation_settings | Yes | Yes | Yes | tenant_isolation | |
| document_sequences | Yes | Yes | Yes | tenant_isolation | |
| template_variables | No | — | — | — | FK to templates |
| template_versions | No | — | — | — | FK to templates |

### import_management (1 table) — FULLY COVERED

| Table | tenant_id | RLS | FORCE | Policies |
|-------|:---------:|:---:|:-----:|----------|
| import_jobs | Yes | Yes | Yes | tenant_isolation |

### health_management (4 tables)

| Table | tenant_id | RLS | FORCE | Policies | Notes |
|-------|:---------:|:---:|:-----:|----------|-------|
| health_metrics | Yes | Yes | Yes | tenant_isolation | |
| service_health_snapshots | Yes | Yes | Yes | tenant_isolation | |
| tenant_health_scores | Yes | Yes | Yes | tenant_isolation | |
| platform_health_aggregates | No | — | — | — | System-wide, no tenant_id |

### notifications (2 tables) — FULLY COVERED

| Table | tenant_id | RLS | FORCE | Policies | Notes |
|-------|:---------:|:---:|:-----:|----------|-------|
| notifications | Yes | Yes | Yes | tenant_isolation | |
| notification_preferences | Yes | Yes | Yes | tenant_isolation | Added via migration `20260404000001`; per-user prefs with `UNIQUE(user_id, tenant_id)` |

### messaging (9 tables)

| Table | tenant_id | RLS | FORCE | Policies | Notes |
|-------|:---------:|:---:|:-----:|----------|-------|
| announcements | Yes | Yes | Yes | tenant_isolation | |
| conversations | Yes | Yes | Yes | tenant_isolation | |
| message_templates | Yes | Yes | Yes | tenant_isolation | |
| tenant_schedules | Yes | Yes | Yes | tenant_isolation | |
| event_inbox | Yes | No | No | — | Cross-tenant event bus, SuperDB |
| event_outbox | Yes | No | No | — | Cross-tenant event bus, SuperDB |
| announcement_acknowledgments | No | — | — | — | No tenant_id |
| conversation_participants | No | — | — | — | No tenant_id |
| messages | No | — | — | — | No tenant_id |
| schedule_definitions | No | — | — | — | No tenant_id |
| schedule_execution_history | No | — | — | — | No tenant_id |

### engagement (1 table) — FULLY COVERED

| Table | tenant_id | RLS | FORCE | Policies |
|-------|:---------:|:---:|:-----:|----------|
| engagements | Yes | Yes | Yes | tenant_isolation |

### sales (4 tables) — FULLY COVERED

| Table | tenant_id | RLS | FORCE | Policies |
|-------|:---------:|:---:|:-----:|----------|
| listings | Yes | Yes | Yes | tenant_isolation |
| offers | Yes | Yes | Yes | tenant_isolation |
| viewings | Yes | Yes | Yes | tenant_isolation |
| transactions | Yes | Yes | Yes | tenant_isolation |

### reporting (2 tables)

| Table | tenant_id | RLS | FORCE | Policies | Notes |
|-------|:---------:|:---:|:-----:|----------|-------|
| tenant_usage_analytics | Yes | Yes | Yes | tenant_isolation | |
| platform_analytics_snapshots | No | — | — | — | Platform-wide aggregate, no tenant_id |

---

## Tables Without `tenant_id` (No RLS Needed)

These tables have no `tenant_id` column. They are either global catalogs, junction tables, FK-only child tables, or system tables:

| Schema | Table | Category |
|--------|-------|----------|
| auth | email_verification_tokens, login_attempts, oauth_accounts, oauth_providers, password_reset_tokens, refresh_tokens, two_factor_auth | Global auth / no tenant scope |
| documents_management | template_variables, template_versions | FK to templates |
| financial | budget_items | FK to budgets |
| health_management | platform_health_aggregates | Platform-wide |
| messaging | announcement_acknowledgments, conversation_participants, messages, schedule_definitions, schedule_execution_history | FK to tenant-scoped parents |
| owner | agreement_amendments, agreement_metrics, agreement_notifications, owner_communications, owner_expenses, owner_payments, revenue_sharing_rules | FK to tenant-scoped parents |
| rental | lease_renewals | FK to leases |
| reporting | platform_analytics_snapshots | Platform-wide |
| tax | country_configs | Global catalog |
| user_management | cross_tenant_access, cross_tenant_audit_log, role_hierarchy, role_permissions, user_roles, users_usertype_backup | System / junction tables |

---

## Migration History

| Migration | Wave | Tables | Description |
|-----------|------|--------|-------------|
| `20260201160000` | — | 35 | Original RLS (ENABLE + policy, no FORCE) |
| `20260312000004` | 8.4.2 | 5 | Migrate policies to `app.current_tenant()` (high-traffic) |
| `20260318000001` | Wave 1 | 15 | P0 sensitive: owner financial, financial, docs, notifications |
| `20260318000002` | Wave 2 | 23 | P1 business: rental, messaging, user_mgmt, owner, docs |
| `20260318000003` | Wave 3 | 33 | P2 remaining: auth, tax, property, health, reporting, audit |
| `20260318000004` | Wave 4 | 10 FORCE + 35 policy | Add missing FORCE; migrate all remaining `NULLIF` → `app.current_tenant()` |
| `20260327000001` | — | 0 | Backfill `owner.owners.user_id` for seed accounts |
| `20260327000002` | — | 1 | Add `tenant_id`, `created_by`, `updated_by` to `owner.renter_payment_status` + RLS policy |
| `20260328000002` | — | 0 | Add `SECURITY DEFINER` function `tenant.lookup_tenant_name(UUID)` for RLS-bypassing tenant name lookup during multi-tenant login |
| `20260328000003` | — | 0 | Fix `tenant.organizations.tenant_id = id` (self-referential) + backfill `owner.owners.user_id` by email+tenant match |
| `20260404000001` | — | 1 | Create `notifications.notification_preferences` with RLS + FORCE + tenant_isolation policy |
| `20260404000003` | — | 0 | Add `SECURITY DEFINER` function `user_management.lookup_activation_code(VARCHAR)` for pre-auth activation code lookup |
| `20260417000002` | — | 2 | Create `tenant.lease_numbering_schemes` + `tenant.lease_sequence_counters` with RLS + FORCE + tenant_isolation policy; add `lease_numbering_confirmed` column to `tenant.organizations` |
| `20260425000001` | — | 3 | Align `rental.vetting_workflows` schema with domain model; add tenant_insert, tenant_update, tenant_delete RLS policies |
| `20260428000001` | — | 1 | Create `user_management.tenant_memberships` with RLS + FORCE + tenant_isolation policy; Tenant Membership Phase 3a |
| `20260428000002` | — | 0 | Backfill tenant_memberships from existing users (one membership per user record) |
| `20260428000003` | — | 0 | Add `SECURITY DEFINER` function `user_management.find_user_memberships_by_email(TEXT)` for pre-auth membership lookup |
| `20260428000004` | — | 0 | Add `SECURITY DEFINER` function `auth.lookup_session_by_refresh_token(TEXT)` for pre-auth session lookup on public `/auth/refresh` endpoint |
| `20260430000001` | — | 0 | Merge duplicate user records (backup + dedup). Data migration only, no schema changes. |
| `20260430000002` | — | 0 | Add `SECURITY DEFINER` function `user_management.lookup_role_with_permissions(UUID)` for cross-tenant role lookup during membership-based tenant switch |
| `20260510000001` | — | 0 | Legacy-ID persistence: `ALTER TABLE rental.renters ADD COLUMN metadata JSONB` (was missing entirely) + `ALTER TABLE property.units ADD COLUMN import_metadata JSONB` (was missing). Adds 5 partial JSONB indexes (`idx_renters_legacy_id`, `idx_units_legacy_id`, `idx_properties_legacy_id`, `idx_leases_legacy_id`, `idx_leases_legacy_lease_number`) keyed on `metadata->>'legacy_*_id'`. RLS coverage unchanged — both tables already had FORCE RLS via earlier waves. |

---

## SECURITY DEFINER Functions (Controlled RLS Bypass)

These functions run with the privileges of the function owner (superuser), allowing narrow, safe bypasses of RLS for specific pre-authentication operations.

| Function | Schema | Reads From | Purpose | Migration | Used By |
|----------|--------|------------|---------|-----------|---------|
| `rental.lookup_invitation_tenant(UUID)` | rental | `tenant.organizations` | Look up tenant name for invitation acceptance (pre-auth) | `20260328000001` | `TeamInvitationService` |
| `tenant.lookup_tenant_name(UUID)` | tenant | `tenant.organizations` | Look up tenant name during multi-tenant login (pre-auth) | `20260328000002` | `AuthenticationService.lookupTenantNameBypassRLS()` |
| `user_management.lookup_activation_code(VARCHAR)` | user_management | `user_management.activation_codes` | Look up activation code by hash for account activation (pre-auth) | `20260404000003` | `ActivationCodeRepository.FindByCodeHash()` |
| `user_management.find_user_memberships_by_email(TEXT)` | user_management | `user_management.tenant_memberships`, `user_management.users` | Look up active tenant memberships by email for multi-tenant login (pre-auth) | `20260428000003` | `TenantMembershipRepository.FindActiveByEmail()` |
| `auth.lookup_session_by_refresh_token(TEXT)` | auth | `auth.sessions` | Look up session by refresh token for token refresh (pre-auth, public endpoint) | `20260428000004` | `SessionRepository.FindByToken()` |
| `user_management.lookup_role_with_permissions(UUID)` | user_management | `user_management.roles`, `user_management.role_permissions`, `user_management.permissions` | Look up role + permissions by ID for cross-tenant membership switch (FORCE RLS on roles blocks cross-tenant lookup) | `20260430000002` | `TenantSwitchingService.applyMembershipRole()` |
| ~~`tax.list_pending_installments_due_within(TIMESTAMPTZ)`~~ | tax | `tax.tax_installments` | Dropped 2026-12-27 (`20261227065057`) with the retired installment-due sweep (property tax P0.4e) | `20261003074810` | — |
| `tax.list_installments_for_reminders(TEXT[], TIMESTAMPTZ, TIMESTAMPTZ)` | tax | `tax.tax_installments` | Cross-tenant: installments by status + due-date window for the reminder scheduler | `20261003165402` | `TaxReminderReader` (upcoming/overdue/escalation) |
| `tax.list_property_tax_accounts_by_ids(UUID[])` | tax | `tax.property_tax_accounts` | Cross-tenant: batch account lookup so the reminder reader attaches owner_id to each installment, and the installment-due sweep resolves tenant/owner/tax centre for the due event | `20261003165402` | `TaxReminderReader`, `ConsolidatedTaxStore.FindPropertyTaxAccountsByIDsCrossTenant()` |
| `tax.get_tax_account_by_id(UUID)` | tax | `tax.tax_accounts` | Cross-tenant single account lookup — **no production caller since 2026-12-13**: installments reference `tax.property_tax_accounts`, so the sweep now uses `list_property_tax_accounts_by_ids` | `20261003182016` | `ConsolidatedTaxRepository.GetTaxAccountByIDCrossTenant()` (test only) |
| `messaging.list_scheduled_announcements_due(TIMESTAMPTZ)` | messaging | `messaging.announcements` | Cross-tenant: scheduled announcements due to publish, for the River publish job (no tenant in scope); write-back per-tenant | `20261003214221` | `AnnouncementRepository.GetScheduledForPublishing()` |
| `messaging.list_expired_published_announcements(TIMESTAMPTZ)` | messaging | `messaging.announcements` | Cross-tenant: published announcements past expiry, for the River expiration job | `20261003214221` | `AnnouncementRepository.GetExpiredPublished()` |

---

## Background Workers Reading RLS-Protected Tables

Async workers that handle NATS messages, scheduled jobs, or other off-request flows do not benefit from the per-request `TenantContextMiddleware`. They MUST wrap every read of an RLS-protected table in `database.RunInBackgroundRLSContext(ctx, db, tenantID, role, fn)` (or `RunInSystemContext` for explicit cross-tenant batch jobs). Without the wrapper the connection runs as `app_user` with no `app.current_tenant_id` set, RLS evaluates `tenant_id = app.current_tenant()` against `NULL`, and **every row is silently filtered out** — there is no error, just empty results.

| Worker | File | RLS Tables Read | Wrapper |
|--------|------|-----------------|---------|
| Agency rollup event handler (renter_balances, owner_disbursements, expenses_by_bearer aggregators) | `internal/modules/reporting/application/handlers/agency_rollup_event_handler.go` | `rental.rent_payments`, `rental.leases`, `rental.renters`, `financial.owner_advances`, `financial.owner_accounts`, `financial.ledger_entries`, `financial.expenses`, `owner.owners` | `RunInBackgroundRLSContext` (added 2026-05-09 — fix for empty-result regression) |
| KPI maintenance subscriber | `internal/modules/reporting/infrastructure/subscribers/kpi_maintenance_subscriber.go` | `reporting.tenant_usage_analytics`, `maintenance.work_orders`, `maintenance.maintenance_requests` | `RunInBackgroundRLSContext` |
| Recurring expense scheduler | `internal/modules/financial/...` (cross-tenant sweep) | `financial.recurring_expense_schedules`, `financial.expenses` | `RunInSystemContext` (cross-tenant by design) |

### Aggregator pattern: `queryRunner` interface

The agency-rollup aggregators (`internal/modules/reporting/application/services/aggregators/`) use a small `queryRunner` interface implemented by both `*sql.DB` and `*sql.Tx`. The `resolveRunner(ctx, db)` helper in `runner.go` returns the RLS-bound `*sql.Tx` from `database.RLSConnFromContext(ctx)` when present and falls back to the raw `*sql.DB` only when the caller is outside an RLS context (tests or schemas without RLS). New aggregators added to this package must use the same helper — directly grabbing `db.DB()` re-introduces the bug.

### Adding a new background worker

When you add a new async worker that touches an RLS-protected table:

1. Pick the right wrapper:
   - **Tenant-scoped** (the work is for a single tenant): `RunInBackgroundRLSContext(ctx, db, tenantID, role, fn)`.
   - **Cross-tenant by design** (platform-wide cron, system snapshot): `RunInSystemContext(ctx, db, fn)`. Document why in code.
2. Add a row to the table above naming the worker, file, and tables it reads.
3. Test with the `app_user` role enabled (`DB_EXECUTION_ROLE=app_user`, set in `.env.local` and prod `.env`). RLS bugs are invisible under `maagi_user`/superuser psql sessions because those roles bypass RLS — empty-result regressions will only surface in app-bound integration tests or live runs.

---

## HTTP Handlers Reading RLS-Protected Tables

HTTP handlers DO have an RLS transaction available — `TenantContextMiddleware` opens it before the handler runs and stashes a per-request `*gorm.DB` in the context. The handler MUST pull that DB out via `database.GetDB(ctx, defaultDB)` to use it. The trap: `h.db.WithContext(c.Request.Context()).Raw(...)` *looks* tenant-aware (the context is propagated) but the GORM session itself is the default pool — it never reads the per-request transaction. Same silent-zero-rows symptom as the background-worker bug, different root cause.

The canonical pattern for any handler that issues raw SQL or GORM queries against RLS-protected tables:

```go
import sharedDB "maagi/internal/shared/infrastructure/database"

func (h *MyHandler) MyAction(c *gin.Context) {
    db := sharedDB.GetDB(c.Request.Context(), h.db)  // ← per-request RLS tx if present, h.db fallback
    if err := db.Raw(querySQL, args...).Rows(); err != nil { ... }
}
```

**Wrong** (silent zero rows under RLS):

```go
h.db.WithContext(c.Request.Context()).Raw(querySQL, args...)
```

`GetDB` is defined at `internal/shared/infrastructure/database/transaction_context.go`. It returns `TxFromContext(ctx)` if present, else the supplied default `*gorm.DB`.

| Handler | File | RLS Tables Read | Pattern |
|---------|------|-----------------|---------|
| `LeaseHandler.ExportLeasesCSV` | `internal/modules/rental/presentation/handlers/lease_handler.go` | `rental.leases`, `rental.renters`, `property.properties`, `property.units`, `owner.owners` | `sharedDB.GetDB(ctx, h.db).Raw(...)` (added 2026-05-10 — fix for empty-result regression). Source-guard test `TestExportLeasesCSV_UsesRLSTransaction_SourceGuard` parses the handler file and asserts `sharedDB.GetDB(` present and `h.db.WithContext(c.Request.Context()).Raw(` absent. |

### Adding a new HTTP handler that reads RLS-protected tables

1. Use `sharedDB.GetDB(c.Request.Context(), h.db)` for every query — never `h.db.WithContext(ctx)`.
2. Add a row to the table above.
3. If the handler is added to a module that already has lots of similar handlers, consider promoting `GetDB` to a base helper to avoid drift.
4. Test against `app_user` (same caveat as the background workers — `maagi_user` and superuser bypass RLS).
5. Consider a source-guard test (parse the handler file, assert the right symbol is present and the wrong one is absent) so a future refactor can't silently regress.
