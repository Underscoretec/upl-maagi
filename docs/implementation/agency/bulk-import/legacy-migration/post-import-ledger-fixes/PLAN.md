# Post-Import Ledger Fixes — Implementation Plan

**Status:** Awaiting approval
**Date created:** 2026-05-17
**Source proposal:** [`docs/proposals/agency/bulk-import/legacy-migration/post-import-findings-and-fixes.md`](../../../../../proposals/agency/bulk-import/legacy-migration/post-import-findings-and-fixes.md)
**Sister doc:** [`docs/proposals/agency/bulk-import/legacy-migration/opening-balance-semantics.md`](../../../../../proposals/agency/bulk-import/legacy-migration/opening-balance-semantics.md)
**Live progress:** [`PROGRESS_TRACKER.md`](./PROGRESS_TRACKER.md)
**API guidelines:** [`/CLAUDE-API-GUIDELINES.md`](../../../../../../CLAUDE-API-GUIDELINES.md)

---

## 1. Scope

Implement the 7-phase fix programme in the proposal (§8). All five product decisions (D1-D5) are resolved; no further sign-off required on direction. This plan describes:

- Concrete task breakdown per phase
- File-level touch list, test scope, migration scripts
- Cross-cutting requirements (i18n, API standards, test gates)
- Fan-out strategy when work goes parallel
- Definition of Done and rollback per phase

This is the implementation companion to the proposal — it does not re-argue the design; it only describes how to land it.

---

## 2. Phase Sequencing and Parallelism

```
P1 ──┐                                                       ┌── P7 (parallel any time)
     ├── P2 (after P1) ──┬── P3 (independent, parallel) ─────┤
                         ├── P4 (independent, parallel) ─────┤
                         └── P5 (independent, parallel) ──── P6 (after P5)
```

| Phase | Bundle | Blocking next prod import? | Depends on | Effort |
|:-----:|--------|:--:|------------|:------:|
| **P1** | Commission rate from owner + matching renter charge | **Yes** | — | ~1d |
| **P2** | Owner-account engagement state + opening-balance posting + zero-activity badge | **Yes** | P1 (touches same file region) | ~1d |
| **P3** | i18n: 4 keys + replace 4 `fmt.Sprintf` sites | No | — | ~½d |
| **P4** | Engagement-termination event handler | No | — | ~½d |
| **P5** | `AgencyAccount.kind` + cash row + payout cash leg | No | — | ~2d |
| **P6** | Disbursement CSV adapter + processor + commission lookup | No | P5 | ~2-3d |
| **P7** | Ledger UI filters (backend params + Vue component) | No | — | ~1d |

Total: ~8-9 dev-days end-to-end. Blocking pair (P1+P2) = ~2d.

**Sequencing rule:** P1 must merge before P2 (same file region, would conflict). P3, P4, P5, P7 can all start after P2 merges. P6 needs P5 merged.

---

## 3. Cross-Cutting Requirements

All phases must satisfy these before merging:

| Requirement | Verification |
|-------------|--------------|
| **Tests cover new code** | New unit tests for every new branch + table-driven regression tests where applicable. |
| **Existing patterns preserved** | Match `internal/modules/financial` and `internal/modules/import` conventions. Reference handlers/services already cited in the API guidelines. |
| **Database changes via Goose** | All schema work is a new file under `internal/infrastructure/database/migrations/`. No DDL via psql or fixtures. Plain SQL only (no `DO $$` blocks per `feedback_goose_migrations`). |
| **API compliance** | Follow `CLAUDE-API-GUIDELINES.md`: `presentation.SendSuccessResponse` / `SendErrorResponse`, snake_case JSON tags, tenant context extraction at every handler, Swagger annotations. |
| **i18n on frontend changes** | Any new UI string lands in both `frontend/maagi-ui/src/locales/enhanced/en/*.json` and `…/fr/*.json` with role-aware keys where applicable. |
| **i18n on backend descriptions** | All new ledger entry descriptions go through `internal/shared/i18n` with both EN and FR TOML keys. |
| **Test gates** | After every backend change: `make test-unit` then `make test-integration` — both must pass. Capture output in the phase's tracker row. |
| **No bare DB calls** | All repositories use `database.GetDB(ctx, r.db)` pattern, not `r.db.WithContext(ctx)`. Static analysis test `rls_bypass_lint_test.go` will fail otherwise. |
| **Money handling** | Use `NewMoney(amount, currency)` — never hardcode ×100. XOF exponent 0 means no conversion. |

---

## 4. Per-Phase Detail

### Phase P1 — Posting Correctness (BLOCKING)

**Files touched (write):**
- `internal/modules/import/application/services/ledger_posting_service.go`

**Files touched (test):**
- `internal/modules/import/application/services/ledger_posting_service_test.go` (new or extended)

**Tasks:**
| # | Task | Owner | Notes |
|:-:|------|-------|-------|
| 1.1 | **Scope clarification:** the change is on the **import path only**. `internal/modules/import/application/services/ledger_posting_service.go` is the only file. Live/operational flow (`internal/modules/financial/application/services/payment_service.go:670 + :751`) already reads `ownerAccount.CommissionRate` correctly and is **not touched**. | backend | Read-only confirmation. |
| 1.2 | Implement `resolveCommissionRate(ctx, payment, ownerAccount, engagement, owner)` helper with fallback chain (see "Commission resolution chain" below). Replace the hardcoded `commissionRate := float64(0)` with a call to this helper. | backend | The chain handles the case where `OwnerAccount.CommissionRate == 0` (which is common because the legacy combo CSV does not always carry a `rental_commission_rate` column). |
| 1.3 | When the chain falls back to the last-resort 0%, log a structured warning and surface the count in `PostToLedgerResult` as `FellBackToZeroCommission int`. The import-job report must show this count so the operator can re-run after seeding rates. | backend | Per-row logging would be too noisy for full-tenant runs; aggregate count + sample row IDs in the result. |
| 1.4 | Fixed-fee owners (`Owner.DefaultCommissionType == 'fixed'`) are out of scope for P1. The helper detects this and logs a distinct warning (`"fixed-fee owner — percentage posting not supported, posting at 0%"`); count surfaced as `FixedFeeOwners int` on the result. Fixed-fee posting support is tracked separately. | backend | Document this limitation in the import-job report and proposal. |
| 1.5 | For each rent_payment row, call `LedgerService.PostChargeToRenter` with `Amount = payment.TotalAmount`, `OccurredAt = payment.DueDate`, `Category = "rent"`, `SourceType = "rent_payment"`, `SourceID = &payment.ID`, `PropertyID = &renterAccountResp.Account.PropertyID` BEFORE the existing `PostRentPaymentDoubleEntry` credit. | backend | Skip when `TotalAmount == 0` (defensive). Stamp `ImportJobID` semantics for the new charge entry. |
| 1.6 | Update `PostToLedgerResult` to count posted charges as well. Recommend keeping `Posted` as rows (backwards-compat); add `ChargesPosted`, `FellBackToZeroCommission`, `FixedFeeOwners` fields. | backend | |
| 1.7 | Regression tests for commission resolution: rate on OwnerAccount, rate on Engagement, rate from Owner default, fixed-fee owner, fall-back to zero. Plus charge-posting tests: zero/5% commission, partial payment, payment > charge, idempotent re-run. | backend | Use existing test fixtures and `sqlmock`/`testify` patterns already established in the file. |
| 1.8 | Run `make test-unit && make test-integration`. Paste short summary into tracker. | backend | |

#### Commission resolution chain (used in task 1.2)

The helper walks this chain in order and returns the **first non-zero, non-nil percentage rate**. The chain is scoped to historical posting only — live flow is unchanged.

| Order | Source | Condition | When it wins |
|:----:|--------|-----------|--------------|
| 1 | `CommissionLookupService.GetRateAt(ownerID, payment.DueDate, tenantID)` (P6 — not yet wired in P1) | Returns a rate covering the payment's period | P6 ships; per-statement lookup populated by disbursement CSV |
| 2 | `ownerAccountResp.Account.CommissionRate` | `> 0` | Owner-account was seeded from CSV / API |
| 3 | `engagement.CommissionRate` (loaded by owner+property at posting time) | not nil | Per-mandate override exists |
| 4 | `owner.DefaultCommissionValue` | `Owner.DefaultCommissionType == 'percentage'` and value `> 0` | Owner has a default percentage |
| 5 | **Last resort: `0.0`** | All above empty/zero | Logs warning; increments `FellBackToZeroCommission` |

For P1, step 1 is a stub (always returns nil — P6 will wire it). Implementing the stub now means P6 is a one-line plumb-in instead of a refactor.

**Fixed-fee detection:** if step 4 finds `DefaultCommissionType == 'fixed'`, the helper short-circuits, returns `0.0`, and increments `FixedFeeOwners` instead of `FellBackToZeroCommission`. This keeps the two failure modes distinguishable in the report.

**Definition of Done:**
- Both new charge entry and existing payment entry are visible on the renter ledger for each imported row.
- Owner-side rent_income shows `(net of X.X% commission)` with the resolved (not hardcoded) rate.
- Agency commission account receives commission credit for every paid row whose chain resolves to a non-zero rate.
- Commission resolution chain implemented per task 1.2; CommissionLookupService stub returns nil (wired live in P6).
- `PostToLedgerResult` reports `ChargesPosted`, `FellBackToZeroCommission`, and `FixedFeeOwners`.
- Existing test suite stays green; new resolution + posting tests added.

**Rollback:** Revert PR. No schema changes; safe to roll back. Note: `PostToLedgerResult` gains additive fields — frontend consumers ignore unknown fields per the project's API conventions.

---

### Phase P2 — Lifecycle and Opening Balance (BLOCKING)

**Files touched (write):**
- `internal/modules/import/application/services/ledger_posting_service.go` (opening-balance branch)
- `internal/modules/import/infrastructure/processors/renter_payment_import_processor.go` (owner-account creation path)
- `internal/modules/financial/application/services/owner_account_service.go` (helper for `CountManagedProperties` if not present)
- `internal/modules/owner/...` (or wherever engagement state is exposed) — read-only call

**Files touched (test):**
- Service-level tests for both branches.
- Integration tests: mixed-shape CSV (some leases opening-balance only, some full history).

**Tasks:**
| # | Task | Owner | Notes |
|:-:|------|-------|-------|
| 2.1 | Add branch in `PostToLedger` loop: when `payment.PaymentType == rentalDomain.PaymentTypeOpeningBalance`, post a one-shot debit on the renter account (`PostChargeToRenter` with `Category = "opening_balance"`, `OccurredAt = payment.DueDate`, description from i18n key `LedgerOpeningBalance`), then set `payment.LedgerStatus = "posted"` and update via `paymentRepo.Update`. Do NOT mirror on owner. | backend | This implements §2 Approach C / D1. Idempotency: skip rows already `posted`. |
| 2.2 | At owner-account creation time in the import flow, look up the owner's engagement state at the import snapshot date. Use existing engagement repository (find or add `FindByOwnerID(ctx, ownerID, asOf)`). | backend | If no active engagement: create with `status = closed` (per D1). With one or more: `active`. |
| 2.3 | Helper: `OwnerAccountService.HasNoManagedProperties(ctx, ownerID, tenantID) bool` — combined check (zero properties + zero active engagements + zero ledger entries). | backend | Used by P7 UI badge; landing in P2 because the data layer is owned here. |
| 2.4 | Tests: opening-balance posts exactly one debit per lease per re-run (idempotent). Engagement-state lookup returns correct status. `HasNoManagedProperties` returns expected boolean. | backend | |
| 2.5 | Test mixed-shape CSV in integration: lease A has only opening_balance, lease B has full history, lease C has both. Verify final balances. | backend | |
| 2.6 | Run `make test-unit && make test-integration`. | backend | |

**Definition of Done:**
- Opening-balance rows produce a renter debit; balance reflects pre-MAAGI net position.
- Owner accounts created via import have correct status based on engagement state.
- `HasNoManagedProperties` helper available for P7 to consume.

**Rollback:** Revert PR. No schema changes. Opening-balance rows revert to "annotation only" behaviour.

---

### Phase P3 — i18n for Ledger Entry Descriptions

**Files touched (write):**
- `internal/shared/i18n/messages/en.toml`
- `internal/shared/i18n/messages/fr.toml`
- `internal/modules/import/application/services/ledger_posting_service.go` (line ~143)
- `internal/modules/financial/application/services/ledger_service.go` (lines ~369, ~411)
- `internal/modules/financial/application/services/owner_account_service.go` (line ~404)
- Any caller that constructs `description` and needs to thread `lang`

**Files touched (test):**
- Locale-rendering tests for each message.

**Tasks:**
| # | Task | Owner | Notes |
|:-:|------|-------|-------|
| 3.1 | Add 5 keys to both `en.toml` and `fr.toml`: `LedgerHistoricalRentPayment`, `LedgerNetOfCommission`, `LedgerCommissionOnRent`, `LedgerOwnerPayout`, `LedgerOpeningBalance` (added in P2; key shared). | backend | French wording reviewed against `reminder_service` / `invoice_preview_service` conventions. |
| 3.2 | Resolve `lang` from `Tenant.PrimaryLanguage`. Add a small helper if not already present (`tenantService.GetPrimaryLanguage(ctx, tenantID)`). | backend | Per D2. |
| 3.3 | Replace the 4 hardcoded `fmt.Sprintf` calls with `i18n.T(lang, key, data)`. | backend | |
| 3.4 | Tests for both EN and FR rendering of each key. | backend | Follow `reminder_service_test.go` pattern. |
| 3.5 | Run `make test-unit && make test-integration`. | backend | |

**Definition of Done:**
- New ledger entries write the localised description.
- Both EN and FR strings render correctly under unit test.
- Historical entries are unchanged (no backfill).

**Rollback:** Revert PR. New entries revert to hardcoded English; old localised entries keep their text (immutable).

---

### Phase P4 — Engagement-Termination Event Handler

**Files touched (write):**
- New file: `internal/modules/financial/application/handlers/engagement_terminated_handler.go`
- Event-bus wiring (where other handlers are registered, e.g. `cmd/api/main.go` or a bootstrap file).

**Files touched (test):**
- Handler-level unit tests.

**Tasks:**
| # | Task | Owner | Notes |
|:-:|------|-------|-------|
| 4.1 | Identify the publisher of `engagement.terminated` (probably `internal/modules/engagement/...`). Note the event payload shape. | backend | Read-only investigation. |
| 4.2 | Implement handler: load OwnerAccount by owner ID; based on balance, `UpdateStatus(closed | pending_payout | overpaid)`. | backend | Reuse `validOwnerAccountTransitions`. |
| 4.3 | Register handler in event bus alongside existing financial handlers. | backend | |
| 4.4 | Tests: each of the three balance branches; idempotency on duplicate events; transition rejection if owner-account already closed. | backend | |
| 4.5 | Run `make test-unit && make test-integration`. | backend | |

**Definition of Done:**
- Terminating an engagement updates the corresponding OwnerAccount status.
- Re-firing the event is safe (no-op).

**Rollback:** Disable handler registration. No schema changes.

---

### Phase P5 — Agency Cash Account and Payout Cash Leg

**Files touched (write):**
- New Goose migration: `internal/infrastructure/database/migrations/YYYYMMDDHHMMSS_add_agency_account_kind.sql`
- `internal/modules/financial/domain/agency_account.go` (add `Kind` field, validation)
- `internal/modules/financial/application/services/agency_account_service.go` (or equivalent — provisioning of `cash` row)
- `internal/modules/financial/application/services/owner_account_service.go` (extend `PostPayout` to write paired entry)
- `internal/modules/tenant/...` onboarding path (insert both rows on new tenant)

**Files touched (test):**
- Migration tested via `make test-integration` (Goose applies in fresh container).
- Unit tests for `PostPayout` double-entry; `AgencyAccount.Kind` validation; tenant onboarding creates both rows.

**Tasks:**
| # | Task | Owner | Notes |
|:-:|------|-------|-------|
| 5.1 | Write migration: `ALTER TABLE financial.agency_accounts ADD COLUMN kind VARCHAR(32) NOT NULL DEFAULT 'commission_revenue'`. Plain SQL — no `DO $$`. | backend | Default backfills existing rows. |
| 5.2 | Migration step 2: for each tenant, `INSERT INTO financial.agency_accounts (..., kind, balance, status, ...) VALUES (..., 'cash', 0, 'active', ...)`. Idempotent via `WHERE NOT EXISTS`. | backend | |
| 5.3 | Add `Kind AgencyAccountKind` field to `AgencyAccount` struct + GORM tag + enum (`commission_revenue` \| `cash`). | backend | |
| 5.4 | Tenant onboarding: in `tenant_service.go` (or equivalent), create both kinds when provisioning a new tenant. | backend | |
| 5.5 | Extend `OwnerAccountService.PostPayout` to look up the tenant's `cash` `AgencyAccount` and post a paired ledger entry (debit cash) sharing the same `TransactionID`. | backend | |
| 5.6 | Tests: migration idempotency; onboarding creates both rows; payout writes both legs; sum of balances preserved. | backend | |
| 5.7 | Run `make test-unit && make test-integration`. | backend | |

**Definition of Done:**
- `agency_accounts` table has `kind` column; every existing tenant has one `commission_revenue` row and one `cash` row.
- New owner payouts produce two ledger entries linked by `TransactionID`.

**Rollback:** Reverse Goose migration. The new column has a default and is non-breaking to remove, but rolling back requires care if any `cash`-kind entries already exist. Plan: deploy migration first, validate, then deploy the code that writes to cash. If code change is reverted, schema stays (existing rows are harmless).

---

### Phase P6 — Historical Disbursement Import

**Depends on P5.**

**Files touched (write):**
- New script: `scripts/legacy-migrate/transform_owner_disbursements.py` (or `.gs` if matching the GAS pattern used by Migration_Tool_Transform.gs).
- New processor: `internal/modules/import/infrastructure/processors/owner_disbursement_import_processor.go`
- Repository methods for commission-lookup table (new table via Goose).
- `internal/modules/import/application/services/ledger_posting_service.go` (consult commission lookup when posting historical renter payments).
- New Goose migration: `…_create_commission_rate_lookup.sql`.

**Files touched (test):**
- Adapter unit tests (sample legacy CSV → canonical CSV).
- Processor tests (parsing, validation, dedup).
- Lookup service tests.
- Coverage-report tests.

**Tasks:**
| # | Task | Owner | Notes |
|:-:|------|-------|-------|
| 6.1 | Migration: create `financial.historical_commission_rates` table (owner_id, period_start, period_end, rate, source_statement_id, tenant_id, indexes). | backend | RLS aligned with other financial tables. |
| 6.2 | Legacy-to-canonical adapter: `Paiement_Proprietaire_*.csv` → spec-compliant `owner_disbursements.csv` per `owner-disbursements-import.md`. Computes `commission_amount` per D4 formula. | data/backend | Same pattern as `scripts/Migration_Tool_Transform.gs`. |
| 6.3 | `OwnerDisbursementImportProcessor` implementation per the existing spec. | backend | Reuse the renter-payments processor as scaffold. |
| 6.4 | Per-row: write OwnerPayout ledger entry pair (owner debit + agency-cash debit from P5). Populate `historical_commission_rates` row. | backend | Same `TransactionID` for both legs. |
| 6.5 | `CommissionLookupService.GetRateAt(ownerID, asOf, tenantID)` → returns matching rate or falls back to `OwnerAccount.CommissionRate`. | backend | Used by `LedgerPostingService` when posting renter payments. |
| 6.6 | Modify `LedgerPostingService` to call lookup instead of always reading owner default. | backend | Implements D4 Approach 3. |
| 6.7 | Coverage report: log per import job: rows with statement-driven rate vs. fallback. Threshold-based warning. | backend | |
| 6.8 | Tests: adapter, processor, lookup, coverage report. | backend | |
| 6.9 | Run `make test-unit && make test-integration`. | backend | |

**Definition of Done:**
- Legacy disbursement CSV imports cleanly and posts owner-payout double-entries.
- Renter-payment imports apply per-statement commission where data exists.
- Coverage report logs visible in import job report.

**Rollback:** Revert PR + reverse migration. Lookup table dropped; processor stops being callable.

---

### Phase P7 — Ledger UI Filters

**Files touched (write):**
- `internal/modules/financial/application/services/ledger_service.go` (filter param on `ListEntries`)
- `internal/modules/financial/presentation/handlers/account_handler.go` (parse query params, follow API guidelines)
- `frontend/maagi-ui/src/views/financial/AccountLedger.vue` (or whichever component renders the grand livre)
- `frontend/maagi-ui/src/services/api/financialApi.ts` (filter param plumbing)
- `frontend/maagi-ui/src/locales/enhanced/en/*.json` + `fr/*.json` (filter labels)

**Files touched (test):**
- Backend handler test for filter params (per API guidelines test pattern).
- Frontend unit test for filter component.
- Playwright E2E covering at least the year + property filters.

**Tasks:**
| # | Task | Owner | Notes |
|:-:|------|-------|-------|
| 7.1 | Add filter params to `ListEntries`: `date_from`, `date_to`, `property_id`, `entry_type`, `source`, `counterparty`. | backend | All optional; default = unfiltered. Repository builds dynamic WHERE. |
| 7.2 | Update handler to parse + validate query params; return paginated response per API guidelines. | backend | Snake_case JSON tags; tenant extraction; pagination metadata in `data`. |
| 7.3 | "No managed properties" badge: surface `HasNoManagedProperties` (from P2) in the owner list response. | backend | Small additive field. |
| 7.4 | Vue filter component above the ledger table: date range picker, property select, entry-type select, source toggle. | frontend | Match existing filter UX in property list / lease list. |
| 7.5 | Wire filter state to API; reset/clear UX; preserve filter state in URL query string for shareability. | frontend | |
| 7.6 | i18n: every label, placeholder, and helper text in both EN and FR. Use role-aware keys if needed. | frontend | Per project i18n convention. |
| 7.7 | Render "no managed properties" badge on owner list cells. i18n the badge label. | frontend | |
| 7.8 | Playwright E2E: filter by year, filter by property, combined filter, clear filters. | frontend | |
| 7.9 | Run `make test-unit && make test-integration` (backend); `npm run test:unit` and `npx playwright test` for the new specs (frontend). | both | |

**Definition of Done:**
- Filters work end-to-end against a real import.
- Both EN and FR locales render correctly.
- Owner list shows the badge for owners with no portfolio.

**Rollback:** Revert PR. Backend filter params are additive (no breaking change). Frontend reverts to unfiltered view.

---

## 5. Agent Fan-Out Strategy

The user will trigger fan-out after approval. Recommended assignment:

| Phase | Agent type | Why |
|-------|-----------|-----|
| **P1** | `backend-api-architect` | Single backend file, DDD-aware. |
| **P2** | `backend-api-architect` | Same file region as P1 + cross-module engagement lookup. **Run sequentially after P1 merges.** |
| **P3** | `backend-api-architect` | Backend i18n only, low-risk. |
| **P4** | `backend-api-architect` | New event handler in financial module. |
| **P5** | `backend-api-architect` | Schema migration + service changes. **Test-heavy.** |
| **P6** | `backend-api-architect` (1) + `general-purpose` (1, for adapter script) in parallel | Processor and adapter are independent surfaces. |
| **P7** | `backend-api-architect` (1) + `vue-frontend-architect` (1) in parallel | Clear FE/BE split. |

### Coordination rules

1. **One PR per phase.** Never bundle phases across the dependency boundary.
2. **Each agent updates `PROGRESS_TRACKER.md`** on starting and on completion. Status values: `Not started`, `In progress`, `Blocked`, `In review`, `Done`.
3. **Each agent reports** in their final message: list of files changed, migration files added, test output summary (`make test-unit` + `make test-integration` lines), and Definition-of-Done checklist with ✅/❌.
4. **If a phase's DoD fails**, the agent does NOT mark the phase Done. They flip to `Blocked` and note the blocker in the tracker.
5. **Parallel agents must not share files.** If two phases touch the same file, they go sequentially. P3 touches `ledger_service.go` lines 369/411, which P1 also modifies — schedule P3 after P1+P2 merge.
6. **All branches off `main`** (or current integration branch). No long-lived feature branches.
7. **Conventional commit style** consistent with recent history (`fix:`, `feat:`, `refactor:`).

### What I (the coordinator) verify after each agent reports

- Tracker row updated with completion date + test output excerpt.
- The actual files claimed to be changed match the diff.
- Test commands ran (not just claimed). For backend, look for `ok   maagi/...` lines.
- For frontend, look for Playwright/Vitest pass summaries.
- Any new migration file matches the Goose timestamp convention.

---

## 6. Pre-Implementation Checklist

These are the prerequisites called out in the proposal's "What's needed to start P1" section.

| # | Item | Status | Owner |
|:-:|------|:------:|-------|
| 1 | Baseline reconciliation snapshot from KCRA legacy system (per-renter outstanding, per-owner cumulative, per-year commission). | ☐ | Agency |
| 2 | Clean test tenant available for re-import between phases. | ☐ | DevOps |
| 3 | Backend capacity allocation (~2 days for P1+P2 blocking, ~7 more for P3-P7). | ☐ | Eng manager |
| 4 | Proposal sign-off. | ☐ | Product |
| 5 | This plan approved. | ☐ | Reviewer |

---

## 7. Risk and Mitigation

| Risk | Mitigation |
|------|-----------|
| P1 changes alter every imported renter's balance — could destabilise existing dashboards. | Pre-merge: run on test tenant, compare aggregate balances to legacy. Post-merge: keep KCRA reconciliation report handy. |
| P5 migration runs on production with existing data. | Migration is additive (default-backfilled column + new rows). Tested in fresh-DB integration suite first. |
| P6 adapter formula edge cases (negative implied commission) lose data. | Per D4, fallback to default rate. Coverage report surfaces the count of fallbacks per job. |
| Two agents touch the same file in parallel. | Sequencing rules in §5 explicitly prevent this. Coordinator validates the dependency graph before fanning out. |
| Frontend changes ship without French translations. | DoD checklist enforces both locales. Reviewer rejects PR if FR is missing. |
| New tests pass but break unrelated tests. | `make test-unit && make test-integration` mandatory before merging each phase. Tracker captures output excerpt. |

---

## 8. Definition of Done — Programme-Level

The whole programme is Done when:

- All 7 phases marked Done in the tracker.
- A full KCRA re-import produces ledger totals matching the agency's legacy baseline within reconciliation tolerance.
- A second test tenant (mixed-shape CSV) imports cleanly using both Approach A and Approach C in the same job.
- French and English UI render all new strings.
- `make test-unit` and `make test-integration` green on `main` after the last phase merges.
- Production go-live checklist signed off.

---

## 9. Related

- Proposal: [`docs/proposals/agency/bulk-import/legacy-migration/post-import-findings-and-fixes.md`](../../../../../proposals/agency/bulk-import/legacy-migration/post-import-findings-and-fixes.md)
- Opening balance: [`docs/proposals/agency/bulk-import/legacy-migration/opening-balance-semantics.md`](../../../../../proposals/agency/bulk-import/legacy-migration/opening-balance-semantics.md)
- Renter payments CSV spec: [`docs/proposals/agency/bulk-import/legacy-migration/renter-payments-import.md`](../../../../../proposals/agency/bulk-import/legacy-migration/renter-payments-import.md)
- Owner disbursements CSV spec: [`docs/proposals/agency/bulk-import/legacy-migration/owner-disbursements-import.md`](../../../../../proposals/agency/bulk-import/legacy-migration/owner-disbursements-import.md)
- API guidelines: [`/CLAUDE-API-GUIDELINES.md`](../../../../../../CLAUDE-API-GUIDELINES.md)
- Pre-existing legacy-migration tracker (ETL workstream): [`../PROGRESS_TRACKER.md`](../PROGRESS_TRACKER.md)
