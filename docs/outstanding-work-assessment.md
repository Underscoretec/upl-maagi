# Outstanding-Work Assessment

Point-in-time, prioritized roll-up of remaining work across the major efforts, for
planning. **Not a new source of truth** — the authoritative trackers remain
[`release-readiness.md`](./release-readiness.md), [`BACKLOG.md`](./BACKLOG.md), and
[`re-org/IMPLEMENTATION-PROGRESS.md`](./proposals/architecture/re-org/IMPLEMENTATION-PROGRESS.md).
This doc reconciles them and ranks what's left; where it disagrees with those, they win
(re-verify against code).

Legend: ✅ done · 🟡 partial · 🔴 open · ⏸️ deferred-by-decision. Effort: S/M/L.

## Revision History

| Date | Change |
|------|--------|
| 2026-10-16 | Initial. Reconciles the major-effort trackers after a code re-audit that corrected three stale assumptions: **GORM exit COMPLETE**, **Casbin enforcing by default**, **invoice-first is the go-forward default** (not a flag-OFF dual-run). Clarifies the two most-misunderstood open items (`migration_role` CREATE grant; ledger `source_id`). |
| 2026-10-25 | Status re-sync after the invitation/rental-collapse PRs (#1207–#1209) and two held fixes. **Closed:** ledger `source_id` write-path (now stamped in `newEntry` + backfill); `work_orders.status` CHECK (migration `20261024121613` + smoke re-enabled); `renter_statement`/`renter_account_statement` template seed (held); maintenance cross-module suite (greened + CI-enabled; the "$1" error was the pre-sqlc query, now gone). **New Tier-2 bug:** owner-statement provisioner `23503` — `SystemUserID` has no `users` row (it was the system *tenant* id). |

---

## Closed (verified this audit — remove from "open")
- **GORM exit** — complete, baseline 0, `gorm.io/*` out of `go.mod`/`go.sum` (PR #1155). *Residual follow-ups only: audit module `database/sql`→sqlc; a couple of pre-existing non-compilers (`bulk_import_job_adapter.go`, grpc renter converters).*
- **Casbin authz** — enforcing by default (`AUTHZ_CASBIN_ENFORCE_ENABLED`/`_SHADOW_ENABLED` default ON; `RequirePermission`→`authz.DecideGlobal` authoritative with fail-safe fallback). The startup log that read `(non-enforcing)` was a stale string, now corrected.
- **Invoice-first** — the go-forward default: flag defaults ON, new leases are `BillingModeInvoice`, `generatePaymentSchedule` early-returns for invoice-mode (IF-10 cutover), dual-run bridge deleted. See the 2026-10-16 re-audit note in `BACKLOG.md` §Invoice-first.

---

## Tier 1 — Pre-prod blockers (gate go-live)

| Item | Effort | Detail |
|---|---|---|
| 🔴 **`migration_role` CREATE-on-database grant** | S (ops) | **See clarification below** — this is NOT the ownership work (that's done); it's a separate, narrow out-of-band grant. Still an **ops verification** (confirm applied on prod). |
| 🟡 **Schedule-mode ledger feeder gap (LATENT)** | M | pgx renter-account insert FK-references a GORM-uncommitted engagement → `23503` (`engagement_pgx_writer.go`); the import caller isn't flipped. Mostly resolved by the GORM exit (enlist-or-open `InTenantTx`, PR #1159); **only a prod schedule-mode re-import smoke remains** before the first prod pgx import. |
| ✅ **Ledger `source_id` orphans** | M | **DONE.** The write-path fix is in: `LedgerProjector.newEntry` now stamps `source_type`/`source_id` via `entry.WithSource(...)` (with the documented IF-14 exception), and the backfill migration landed in PR #1209. Clarification below retained for history. |

### Clarification — `migration_role` (what's actually pending)
The migration_role effort is mostly done; two distinct pieces have been conflated:
- ✅ **Ownership transfer** — reassigning superuser-owned schemas/types/jobs (incl. `pg_type`, `jobs`/`river_*`) to `migration_role`. Delivered as a one-time out-of-band superuser step (`PHASE5-RUNBOOK.md`), **applied + verified on dev + staging + prod** (2026-10-06). *This is the part that's resolved.*
- 🔴 **`GRANT CREATE ON DATABASE <db> TO migration_role`** — a **separate** grant that lets the role create new schemas. It **cannot be a Goose migration** (the role can't self-grant; it's superuser-only) and it is **dropped on dev-volume recreation**. Discovered via a staging incident (2026-09-23): without it, the first schema-creating migration (`CREATE SCHEMA jobs`) fails `permission denied for database` and crash-loops the API → Traefik drops `/api` → login 405. Prod escaped only because `jobs`/`river_*` were applied out-of-band by a superuser; prod's `migration_role` was measured as `has_database_privilege(…,'CREATE')=f`.
  - It's documented (`PHASE5-RUNBOOK.md`, `make dev-bootstrap-roles`, the Vault bootstrap script) and guarded by `TestMigrationsAfterPhaseOneAreMigrationRoleRunnable` (blocks migrations needing superuser / writing to `public`).
  - **What's open:** *confirm the grant is actually applied to prod* (and staging) — it's out-of-band, so nothing in the repo guarantees it. **Without it, the next schema-creating migration crash-loops prod on deploy.** Dev needs `make dev-bootstrap-roles` re-run after any volume recreation.

### Clarification — ledger `source_id` backfill vs re-import
Re-import does **not** resolve the orphaned `source_id` entries, because the orphans come from the **write path**, not from stale import data:
- The Alt-B `LedgerProjector.newEntry` (`ledger_projector.go:687`) builds each derived `ledger_entries` row **without** stamping `source_type`/`source_id` — even though the event payload carries them (`buildPayloadFromTransaction` copies `tx.SourceType`/`tx.SourceID` into the event at `:859`, but `newEntry` never passes them to `NewLedgerEntry`). So derived entries land with empty source.
- Consequence: **re-importing a tenant re-runs this same projector → produces fresh orphaned entries.** Re-import re-creates the problem rather than fixing it; running a backfill before the write-path fix would be overwritten by the next activity.
- **Correct sequence:** (1) fix the write path so `newEntry` stamps `source_type`/`source_id` from the event; (2) then re-import produces clean, traceable entries; (3) a backfill then only needs to cover pre-fix historical entries on tenants that are *not* re-imported. If every tenant is eventually re-imported *after* the write-path fix, the backfill becomes largely unnecessary — but **the write-path fix is required regardless**, since without it neither new activity nor re-imports carry `source_id`, and the startup ledger invariant keeps WARN-ing.
- Impact is traceability/reconciliation metadata (no amounts affected), so it's not a correctness blocker for balances — but it undermines the IF-1 reconciliation and the invariant check.

## Tier 2 — Real bugs (shipped but broken; independent of launch timing)

| Item | Effort | Detail |
|---|---|---|
| ✅ **`work_orders.status` CHECK omits `scheduled`** | S | **DONE.** Migration `20261024121613_widen_work_orders_status_check.sql` widens the CHECK to include `scheduled`/`rejected`; the smoke assertion in `scripts/ops/smoke-e2e-maintenance-transitions.sh` is re-enabled. |
| ✅ **Seed a platform-default `rent_notice`/`renter_account_statement` PDF template** | S | **DONE (held** on `fix/seed-default-rent-notice-template`). Seeds system-default `rent_notice` + `renter_account_statement` templates (is_default, is_active, is_system_template) so a tenant with no uploaded template still renders the avis. Note: `renter_statement` was renamed to `rent_notice`. |
| ✅ **Maintenance cross-module suite** | M | **DONE (held** on `fix/maintenance-cross-module-query-and-workflow`). Greened all three service-workflow tests (state-machine alignment) + CI-enabled (added to `INTEGRATION_TEST_PACKAGES`). The "$1" error was the pre-sqlc query — resolved by the repositories' sqlc conversion. |
| ✅ **Owner-statement provisioner `23503` (missing system user)** | S | **DONE (held** on `fix/system-user-seed-and-backlog-sync`; live-verified: `created=13`). `SystemUserID` (`00000000-…-001`) was the system **tenant** id — no `users` row existed → FK `fk_tenant_schedules_created_by` violation for every tenant at startup (never provisioned). Same constant is the actor in `payment_service`, `receipt_issuer`, import drain. Fix: de-conflated `SystemUserID` to a distinct id + seeded a non-login system user. |
| 🔴 **Soft-delete default (hard-delete gap)** | M–L | Renter delete hard-deletes; sweep main entities to `deleted_at`/`deleted_by` + exclude from reads. **API note (user):** deprecate the `rental` namespace — the endpoint should be `DELETE /renters/:id`, not `DELETE /rental/renters/:id` (do the namespace move as part of this work). |
| 🔴 **Feature→role access matrix doc + `agency_staff` access gap** | M | **Reported (user):** `agency_staff` appears to lack proper access. Need a **comprehensive feature→role access matrix** doc (which role can reach which feature/endpoint) to govern RBAC, extending the existing `project_financial_access_matrix_rbac` (financial-only) to all modules. Deliverable: the matrix doc + a reconciliation of `agency_staff` (and peers) against it, fixing missing grants. See `project_authz_enforcement_gaps`. |

## Tier 3 — Structural: resume or keep frozen (a decision, not a bug)

- 🟡 **Re-org WS F** — coupling burn-down, ~104 files, **frozen by the ratchet** (not growing). Opportunistic; cheap wins ≈20 files; `import` (31) + identity (~28) deferred.
- 🟡 **WS A-gRPC** — retire loopback gRPC. **De-risked:** the bridges are dead code, `grpc_server_enabled:true` has no live consumer. Low-risk: flags-off + fix the `use_grpc_notify`→`use_grpc_notification` key + delete the ~82-file surface.
- 🔴 **WS D / G / H** (HTTP structure / per-module wiring / `identity` grouping) — not started; paused since 2026-09-28.
- **Invoice-first coexistence tail** — IF-8 (retire the legacy 4-leg `PostRentPaymentDoubleEntry`), IF-11 (in-place projection backfill / stop `rent_payments` writes). Both only matter once no schedule-mode leases remain; per-tenant **re-import** is the shipped alternative. IF-7 mixed-tenant merge; IF-5b catalog-fee depth.

## Tier 4 — Product / in-flight

| Item | Effort | Detail |
|---|---|---|
| 🟡 **Statements generalization** | M–L | Cumulative renter statement (relevé) + invoice-page standing-credit line + rename per-period doc to "Avis d'échéance". `BACKLOG` §B-statements-generalization (Option B read-layer recommended). *Awaiting: per-lease vs whole-account; screen vs PDF.* |
| 🔴 **API PATCH-on-action sunsets → 410** | S each | tenant-admin, outbox dead-letter, job aliases (Sunset dates passed); retire `POST /:id/transition` verbs; migrate to the shared deprecation utility. |
| 🟡 **i18n FE sweep** (batches 3–6) | M | ~remaining untranslated Vue views. |
| 🟡 **OpenAPI ↔ code drift** | M | ~304 live-but-undocumented ops; high-risk subset fixed, bulk triage pending. |
| 🔴 **Owner-revenue data-flow** (#254) · **owner disbursements** Phase 3/4 | M each | `monthly_revenue` hardcoded 0; disbursements property-optional + owner-portal realtime + bank recon. |
| 🟡 **Scheduling code-dedup** | M | River migration done; invoice vs expense schedule logic still duplicated (fold onto the shared engine). |

## Tier 5 — Deferred-by-decision (no action unless reprioritized)
First-invoice CIV template; post-clearance reversal of a cleared payment; Home & Leasing Phase 6; recurring-fees *schedule* management view; UTC schema retro-conversion (~15 migrations); Party master; Temporal pilot push; #504 encryption residuals (Vault dev path, ZIP plaintext temp, encrypt-all-user-files, `is_encrypted` flag).

- 🟡 **Import date parsing is tz-naive (latent; non-UTC+0 tenants only)** — import processors parse file dates with bare `time.Parse("2006-01-02", …)` → **midnight UTC** (the tenant timezone / `"timezone"` config knob is never consulted). Harmless today: nearly all imported dates land in **`date`** columns (lease dates, invoice due/issue/paid/period, `payments.payment_date`, `transactions.transaction_date`) which store only the calendar day, so they're tz-independent; and the few `timestamptz` fields fed from a parsed date (`transactions.effective_date`, owner-disbursement instants) are correct for the current agency tenants (CI/SN = `Africa/Abidjan`/`Africa/Dakar`, **UTC+0, no DST**). **Latent risk:** a tenant in a **negative-offset** zone would see those `timestamptz` fields render one calendar day **earlier** in local time. Fix when such a tenant is onboarded: `ParseInLocation` in the tenant tz for date-only values destined for `timestamptz` columns (the `date` columns need no change).

---

## Recommended sequence
1. **Tier 1** before any prod cutover — ledger `source_id` is now **done** (write-path + backfill). Remaining: the migration_role item is an **ops verification** (confirm the CREATE grant is applied to prod), and the schedule-mode feeder gap needs a **prod re-import smoke** before the first prod pgx import.
2. **Tier 2 bugs** — the `rent_notice` template seed, `work_orders.scheduled` CHECK, the maintenance suite, and the owner-statement provisioner `23503` are **done** (held for the batched PR). **Only `soft-delete default` (M–L) remains open in Tier 2.**
3. **One structural decision:** keep re-org frozen (the ratchet protects it) vs. resume; cheapest resumption is WS A-gRPC (near-pure deletion).
4. **Tier 4** as product priorities dictate — statements is the active thread.
