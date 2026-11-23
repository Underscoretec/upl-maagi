# Three-Account-Tabs Navigation & Cross-Links — Implementation Plan

**Date**: 2026-05-22
**Status**: Awaiting approval
**Branch**: `fix/agency-bugs` (current working branch)
**Proposal**: `docs/proposals/agency/ledger/three-account-tabs-navigation-proposal.md` (v1.5)
**Model**: Alternative B — audit-ledger (the three tabs are read/explore surfaces; write actions live on entity surfaces)

---

## Revision History

| Date       | Version | Change |
|------------|---------|--------|
| 2026-05-22 | 1.0     | Initial implementation plan derived from proposal v1.5 §6 sequencing. Maps each proposal phase to concrete tasks, files, tests, RLS preservation steps, and the agent fan-out plan. |

---

## Table of Contents

1. [Scope & Guiding Principles](#1-scope--guiding-principles)
2. [Architecture Summary](#2-architecture-summary)
3. [Cross-Cutting Conventions](#3-cross-cutting-conventions)
4. [Phase-by-Phase Plan](#4-phase-by-phase-plan)
5. [Agent Fan-Out Plan](#5-agent-fan-out-plan)
6. [Test Strategy](#6-test-strategy)
7. [RLS Preservation](#7-rls-preservation)
8. [Acceptance Criteria](#8-acceptance-criteria)
9. [Risks & Mitigations](#9-risks--mitigations)

---

## 1. Scope & Guiding Principles

The proposal lays out 13 phases (P0a, P0b, P0c, P1–P10) totalling ~16 days of work. This plan organises them into shippable slices, identifies dependencies, and prescribes the test + RLS + i18n discipline.

**Hard rules** (per project memory + CLAUDE-API-GUIDELINES.md):

- Every new code path or modification ships with passing tests. Backend changes run `make test-unit` and `make test-integration` before sign-off.
- DDD layering preserved: domain → application → infrastructure → presentation. No leaks.
- Database schema changes go through **Goose migrations** under `internal/infrastructure/database/migrations/` with `+goose Up` / `+goose Down` markers and idempotent SQL (`IF NOT EXISTS` / `IF EXISTS`). Plain SQL only — no `DO $$` blocks (per `feedback_goose_migrations.md`).
- RLS preserved on every new column / table; the inventory doc (`docs/implementation/security/dynamic-credentials/rls-table-inventory.md`) is updated in the same PR as any RLS-touching change.
- All HTTP endpoints follow `CLAUDE-API-GUIDELINES.md`: `SendSuccessResponse` / `SendErrorResponse` / `SendErrorResponseWithCode`, snake_case JSON tags, tenant context extracted and used to scope queries.
- Error codes lowercase_snake (per `feedback_backend_error_codes_not_i18n.md`).
- Frontend i18n: every user-visible string lands in both `en/*.json` and `fr/*.json` enhanced locales.
- Don't push or open PRs without explicit user sign-off (per `feedback_no_push_before_user_tests.md`).
- Commits use plain subject + body, no `Co-Authored-By` / `Generated with Claude Code` trailers (per `feedback_no_coauthor_footer.md`).

**Non-goals** (deliberate per proposal §8):

- Expanding Payment Center to host rent collection (Alt-A path, rejected).
- Changing receipt / invoice templates.
- Mobile-first layout (deferred to v2).
- Negative-ledger-sum / `deriveOwnerPayout` sign-convention investigation (separate thread).

---

## 2. Architecture Summary

The audit-ledger model:

```
   Lease / Renter      Owner detail          Expenses
   detail              "Initiate payout"    "Log expense"
   "Record rent              │                "Pay vendor"
    payment"           Payment Center                │
        │              "Batch payouts"               │
        │              "Vendor batch"                │
        │              "Refund renter"               │
        ▼                     ▼                      ▼
   ────────────────────── writes ──────────────────────
                            │
                            ▼
   ┌──────────────────────────────────────────────────┐
   │  Grand livre des comptes  (READ-ONLY audit)      │
   │  ┌────────────┐  ┌────────────┐  ┌────────────┐  │
   │  │  Renter    │  │   Owner    │  │  Agency    │  │
   │  │  ledgers   │  │  trust     │  │  cash+P&L  │  │
   │  └─────┬──────┘  └─────┬──────┘  └─────┬──────┘  │
   │        │ one-way deep-link             │         │
   └────────┼───────────────┼───────────────┼─────────┘
            ▼               ▼               ▼
       (Renter         (Owner Statement   (Expense
        / Lease         PDF, Owner          detail,
        detail)         detail)             Lease detail)
```

Reference: proposal §3 + §3.1.

**Surfaces touched:**

- **Backend**: `internal/modules/financial/{domain,application,infrastructure,presentation}/`, `internal/modules/owner/application/services/owner_statement_service.go`, `internal/infrastructure/database/migrations/`
- **Frontend**: `frontend/maagi-ui/src/features/financial/{views,components}/`, `frontend/maagi-ui/src/stores/accountStore.ts`, `frontend/maagi-ui/src/services/accountApi.ts`, `frontend/maagi-ui/src/router/index.ts`, `frontend/maagi-ui/src/locales/enhanced/{en,fr}/`

---

## 3. Cross-Cutting Conventions

### 3.1 Migration template

Every schema change goes through Goose. Plain SQL only:

```sql
-- +goose Up
-- Migration: <short title>
-- Purpose: <why we're doing this>
-- Date: YYYY-MM-DD

ALTER TABLE schema.table
    ADD COLUMN IF NOT EXISTS new_col data_type NULL;

-- New tables: enable + force RLS + tenant_isolation policy in same migration.

-- +goose Down
ALTER TABLE schema.table
    DROP COLUMN IF EXISTS new_col;
```

Verify with `make build` (Goose runs on startup) and confirm `goose_db_version` row was added.

### 3.2 API handler template

Per `CLAUDE-API-GUIDELINES.md` §Handler Template — extract `tenant_id` + `user_id`, validate input, delegate to service, return via `SendSuccessResponse` / `SendErrorResponse(WithCode)`. Snake_case JSON tags on every response struct.

### 3.3 Error codes

Lowercase snake_case, mapped on the frontend to localized messages. Examples for this work:

- `invalid_status` / `status_not_applicable`
- `invalid_category` / `invalid_entry_type` / `invalid_source_type`
- `invalid_amount_range` / `invalid_date_range`
- `invalid_code_format`

### 3.4 Frontend i18n

- New keys land under the namespaces already declared in proposal §5.5 (extended in v1.5).
- Both `en/` and `fr/` enhanced locales updated in the same PR.
- French wording for tab headers / subtitles is fixed in proposal §4.1.
- Format: never embed dynamic content in keys; use ICU-style placeholders.

### 3.5 Test coverage expectations

| Layer | Required coverage |
|-------|------------------|
| Domain | Unit tests for any new entity behavior, value-object validation, state transitions |
| Application service | Unit tests for orchestration + integration tests for end-to-end flows that touch the database |
| Infrastructure / repository | Integration tests (real Postgres) for new query shapes; verify RLS isolation |
| HTTP handler | Integration tests asserting standard response envelope, error codes, snake_case fields, tenant scoping |
| Frontend store / composable | Vitest unit tests for state transitions |
| Frontend view | Playwright e2e for the user-visible flows (renter/owner/agency tab navigation, filter state, cross-links) |

Backend gate: `make test-unit && make test-integration` must pass before a phase is marked complete.

### 3.6 RLS preservation

- New columns on existing RLS-enabled tables inherit the table policy automatically — no migration needed beyond the column add.
- New tables MUST add `tenant_id` column + `ENABLE` + `FORCE ROW LEVEL SECURITY` + `tenant_isolation` policy in the same migration.
- Update `docs/implementation/security/dynamic-credentials/rls-table-inventory.md` in the same PR; bump the "Last updated" header revision number.

---

## 4. Phase-by-Phase Plan

Phases mirror proposal §6. Each phase has: scope, dependencies, files, tasks, tests, validation.

### P0a — Payment Center hookup (1.5 d) — pre-requisite

**Scope**: re-point Payment Center KPI queries at the post-Alt-B `financial.transactions` + `financial.ledger_entries`; sensible period defaults; per-tenant verification.

**Dependencies**: none. Can run in parallel with P0b.

**Files**:
- `internal/modules/financial/application/services/payment_batch_service.go` (KPI aggregation queries)
- `internal/modules/financial/presentation/handlers/payment_handler.go` or equivalent dashboard handler
- `frontend/maagi-ui/src/features/financial/components/OwnerPaymentDashboard.vue`
- `frontend/maagi-ui/src/stores/paymentStore.ts` (if any period state lives there)

**Tasks**:
1. Inventory the four KPI queries (`Loyers totaux perçus`, `Commissions Totales`, `Dépenses totales`, `Revenu net`). For each, identify the data source today and confirm it should read from the post-Alt-B canonical tables.
2. Re-implement queries against the canonical tables, scoped by tenant.
3. Default the period filter to **last completed month + month-to-date** (composite header showing both). Allow manual override.
4. Add fallback: when current period is empty, show all-time view with a banner explaining why.
5. Update Swagger annotations on any touched endpoints.

**Tests**:
- Integration test for each KPI query: seed transactions/ledger entries across two tenants, assert tenant isolation + correct sum.
- Frontend Vitest: dashboard renders non-zero values when store has data; renders empty state with all-time banner when period is empty.

**Validation**:
- KCRA tenant test: navigate to Payment Center, confirm the 4 KPIs reflect the 7,207 imported rent payments and 2,266 disbursements.
- `make test-unit && make test-integration` clean.

---

### P0b — Aperçu Financier hookup (1 d) — pre-requisite

**Scope**: same pattern as P0a applied to `FinancialDashboardView.vue`.

**Dependencies**: none. Parallel with P0a.

**Files**:
- `internal/modules/financial/presentation/handlers/financial_dashboard_handler.go` (or equivalent)
- `frontend/maagi-ui/src/features/financial/views/FinancialDashboardView.vue`

**Tasks**:
1. Inventory current KPIs on the page (start with a screenshot from the running app).
2. For each broken KPI: identify intended data source, re-point at canonical tables.
3. Period default same as P0a.

**Tests**: same pattern as P0a.

**Validation**: KCRA tenant — Aperçu Financier shows real numbers.

---

### P0c — Surface title disambiguation (0.25 d) — pre-requisite

**Scope**: split the Payment Center title from the Financial Overview title.

**Dependencies**: none.

**Files**:
- `frontend/maagi-ui/src/features/financial/components/OwnerPaymentDashboard.vue` (lines 7–11)
- `frontend/maagi-ui/src/locales/enhanced/{en,fr}/paymentCenter.json` (add `title`, `subtitle`)
- `frontend/maagi-ui/src/locales/enhanced/{en,fr}/financial.json` (rename `dashboard.title` value)

**Tasks**:
1. Add new i18n keys:
   - en: `paymentCenter.title="Payment Center"`, `paymentCenter.subtitle="Owner payout batches, expenses, and refunds"`
   - fr: `paymentCenter.title="Centre de Paiement"`, `paymentCenter.subtitle="Lots de versements aux propriétaires, dépenses et remboursements"`
2. Rename `financial.dashboard.title`: en `"Financial Overview"`, fr `"Aperçu Financier"`.
3. Switch `OwnerPaymentDashboard.vue:7–11` to use `paymentCenter.title` / `paymentCenter.subtitle`.

**Tests**: Vitest snapshot covering both pages renders distinct titles in both locales.

**Validation**: open both `/financial/dashboard` and `/financial/payments`, confirm titles differ.

---

### P1 — Tab naming + subtitles (0.5 d)

**Scope**: rename the three tab headers per proposal §4.1; add subtitles; new i18n keys for both languages.

**Dependencies**: none.

**Files**:
- `frontend/maagi-ui/src/features/financial/views/AccountsListView.vue` (tab labels + subtitles)
- `frontend/maagi-ui/src/locales/enhanced/{en,fr}/accounts.json` (`accounts.tabs.*`)

**Tasks**:
1. Add `accounts.tabs.{renterLedgers,renterLedgersSubtitle,ownerTrustLedgers,ownerTrustLedgersSubtitle,agencyCashAndPnl,agencyCashAndPnlSubtitle}` to both locales — text per proposal §4.1.
2. Replace the existing `accounts.tabs.{renter,owner,agency}` references in `AccountsListView.vue` with the new keys; render the subtitle under the tab header when that tab is active.
3. URL slugs (`?tab=renter|owner|agency`) unchanged.

**Tests**: Vitest snapshot covering tab labels in both locales; Playwright sanity that `?tab=owner` still selects the owner tab.

**Validation**: KCRA tenant — visit each tab, confirm new labels in FR (default) + EN.

---

### P2 — Agency summary header (0.5 d)

**Scope**: 3 cards on top of the agency tab (Commission earned, Operating outflow, Net position) parameterised by period; default **month-to-date**.

**Dependencies**: P0c (preferred, for title clarity).

**Files**:
- `internal/modules/financial/presentation/handlers/account_handler.go` — extend `GetAgencyStats` or add a `GetAgencyPeriodSummary` endpoint returning the 3 metrics.
- `frontend/maagi-ui/src/features/financial/views/AccountsListView.vue` (agency-tab section)
- `frontend/maagi-ui/src/services/accountApi.ts` (new fetch method)
- `frontend/maagi-ui/src/stores/accountStore.ts` (state + fetch action)
- `frontend/maagi-ui/src/locales/enhanced/{en,fr}/accounts.json` (`accounts.agencySummary.{commissionEarned,operatingOutflow,netPosition}`)

**Tasks**:
1. Backend: add `GET /api/v1/accounts/agency/period-summary?date_from=…&date_to=…` returning `{ commission_earned, operating_outflow, net_position, period_start, period_end }`. Defaults: MTD. Snake_case JSON tags throughout. Tenant-scoped. Per `CLAUDE-API-GUIDELINES.md`.
2. Frontend: fetch on tab mount + on period filter change; render 3 cards with localized labels; show period range as a sub-line.
3. Integration test asserting cross-tenant isolation of the period summary.

**Tests**:
- Integration test for the new endpoint (success path + tenant isolation + invalid date range → `invalid_date_range`).
- Vitest for the 3-card component.

**Validation**: KCRA tenant — agency tab shows non-zero values consistent with the underlying ledger.

---

### P3 — Owner row → statement deep link (0.5 d)

**Scope**: per-row "Generate statement" button on each Owner card → `Relevés` (`financial-statements`) with `ownerId` and `period` pre-applied.

**Dependencies**: P1 (for the renamed tab); independent of P0a/P0b.

**Files**:
- `frontend/maagi-ui/src/features/financial/views/AccountsListView.vue` (owner tab row)
- `frontend/maagi-ui/src/features/financial/views/StatementsView.vue` (`?ownerId&period` honor — verify partial support)
- `frontend/maagi-ui/src/router/index.ts` (route already exists; ensure query params pass through)
- `frontend/maagi-ui/src/locales/enhanced/{en,fr}/accounts.json` (`accounts.actions.generateStatement`)

**Tasks**:
1. Verify `StatementsView` already supports `?ownerId=…&period=…`. If partial, add the missing wiring (`onMounted` reads `route.query`, seeds the owner selector + period).
2. Add the button on the Owner row → `router.push({ name: 'financial-statements', query: { ownerId, period } })`.
3. Add i18n key.

**Tests**: Playwright — click button on owner row, land on Statements page with selector pre-filled.

**Validation**: KCRA tenant — click "Generate statement" on a random owner, confirm the right owner is pre-selected.

---

### P4 — Row cross-links (2 d)

**Scope**: wire the cross-link matrix in proposal §4.2 — renter↔owner, owner→agency, agency→expense — plus the backend filter additions in §5.3.

**Dependencies**: **P10 must land first** (P10 builds the filter API contract these cross-links rely on; if P10 isn't ready, cross-links will produce ungated URLs that the API rejects).

**Files (backend)**:
- `internal/modules/financial/presentation/handlers/account_handler.go` — add `counterparty_owner_id`, `counterparty_account_id`, `source_type`, `source_id` to the three ledger endpoints.
- `internal/modules/financial/domain/ledger_repository.go` / repo impl — extend `LedgerEntryFilters` struct and query builder.

**Files (frontend)**:
- `frontend/maagi-ui/src/features/financial/views/AccountsListView.vue` — clickable rows / inline link buttons per proposal §4.2 matrix.
- `frontend/maagi-ui/src/features/financial/views/AccountDetailView.vue` — back-to-{tab} breadcrumb + inline link buttons.
- `frontend/maagi-ui/src/stores/accountStore.ts` — `LedgerFilters` gains the new fields; `applyDeepLinkFilters(route.query)` helper.
- `frontend/maagi-ui/src/services/accountApi.ts` — forward new filters as query params.
- `frontend/maagi-ui/src/router/index.ts` — accept new query params on `accounts-list` route.
- `frontend/maagi-ui/src/locales/enhanced/{en,fr}/accounts.json` — `accounts.actions.{viewOwnerSide,viewOwnerCredit,viewCommissions,openLease,openOwnerProfile,openExpense}`.

**Tasks**:
1. Backend filter additions + integration tests (success path + tenant isolation per filter dimension).
2. Frontend `applyDeepLinkFilters` helper + store updates.
3. Render the inline link buttons per the §4.2 matrix; each is a `router.push` with the appropriate query params.
4. Update API spec (OpenAPI / Swagger annotations).

**Tests**:
- Backend integration tests per new filter dimension.
- Vitest store tests for `applyDeepLinkFilters`.
- Playwright: from a renter row, click "View owner side" → land on Owner tab filtered to that owner.

**Validation**: KCRA tenant — exercise each cross-link in the §4.2 matrix; URL reflects the filter; the back button restores prior state.

---

### P5 — Transaction legs modal (1 d)

**Scope**: "View transaction" on any ledger row opens a read-only modal showing all 2/4 legs of the originating transaction (grouped by `transaction_id`).

**Dependencies**: P4 (cross-link infrastructure).

**Files**:
- `frontend/maagi-ui/src/features/financial/components/TransactionLegsModal.vue` (new)
- `frontend/maagi-ui/src/features/financial/views/AccountsListView.vue` / `AccountDetailView.vue` (wire the action)
- `frontend/maagi-ui/src/services/accountApi.ts` — new fetch by `transaction_id`
- Backend: `GET /api/v1/transactions/{id}/legs` returning all ledger entries with that `transaction_id`. New handler in `account_handler.go` or `transaction_handler.go`.
- `frontend/maagi-ui/src/locales/enhanced/{en,fr}/accounts.json` — `accounts.actions.viewTransaction`, modal copy.

**Tests**:
- Backend integration test for the new endpoint (404 on unknown ID, tenant isolation, snake_case response).
- Playwright: click "View transaction" on a rent_collection row, confirm 4 legs render.

**Validation**: KCRA tenant — rent_collection rows show 4 legs (renter charge, renter payment, owner credit, agency commission); owner_period_payout shows 2 legs.

---

### P6 — Batch payouts UX (2 d)

**Scope**: preview, live status, partial-retry on the existing batch-payout flow (proposal §4.6.1–4.6.3).

**Dependencies**: P0a (Payment Center must be functional first).

**Files**:
- `frontend/maagi-ui/src/features/financial/components/OwnerPaymentDashboard.vue`
- `frontend/maagi-ui/src/features/financial/components/BatchPayoutPreview.vue` (new)
- `frontend/maagi-ui/src/features/financial/components/BatchPayoutStatus.vue` (new)
- `internal/modules/financial/application/services/payment_batch_service.go` — verify partial-retry semantics; add if missing.
- Backend: `POST /api/v1/payment-batches/{id}/retry-failed` (new, if not present).

**Tasks**:
1. **Preview**: new component listing `(owner, period, amount, statement-period-covered)` rows before the batch runs. Confirm-to-run button.
2. **Live status**: poll batch state every 3 s; render progress bar + per-owner status table.
3. **Partial retry**: new endpoint + button that retries only rows in `failed` state.
4. i18n: `paymentCenter.batch.{previewTitle,previewConfirm,runStatus,retryFailed}`.

**Tests**:
- Backend integration test for partial-retry (mixed-result batch → retry succeeds for retriable rows, leaves succeeded rows untouched, marks permanent failures).
- Playwright: full batch flow from preview through completion.

**Validation**: KCRA tenant — run a small batch (2–3 owners), exercise all three new affordances.

---

### P7 — Auto-statement on batch completion (1.5 d)

**Scope**: when a batch transitions to `completed`, automatically call `OwnerStatementService.BulkGenerate` for the (owner, period) tuples paid; optional auto-deliver toggle (proposal §4.6.4–4.6.5). Thread batch metadata (method/bank/reference/date) into the statement remittance block (also closes §4.9.2).

**Dependencies**: P6 (batch UX) and P9 (remittance block + actively-managed filter must be ready so generated statements are correct).

**Files**:
- `internal/modules/financial/application/services/payment_batch_service.go` — post-completion hook
- `internal/modules/owner/application/services/owner_statement_service.go` — accept batch metadata in `GenerateStatement` / `BulkGenerate`; populate `PaymentMethod`, `PaymentReference`, link to batch via a new `PaymentBatchID *domain.ID` field on `OwnerStatement` (column may or may not exist — verify; add via Goose migration if not).
- `internal/modules/owner/domain/financial.go` — add `PaymentBatchID` column (if needed)
- New Goose migration if column needed: `internal/infrastructure/database/migrations/YYYYMMDDHHMMSS_add_payment_batch_id_to_owner_statements.sql`
- Frontend: batch summary screen → "27 statements generated, 25 delivered, 2 awaiting review"; toggle for auto-deliver.

**Tasks**:
1. Verify `OwnerStatement` has linkage to batch payout; add `PaymentBatchID` + RLS-inherited column if missing.
2. Implement the post-completion hook (`payment_batch_service.go` → on state transition to `completed`, fan out to `OwnerStatementService.BulkGenerate`). Idempotent via batch-id deduplication.
3. Thread batch's `PaymentMethod`, agency bank-account reference, `ExternalReference`, completion timestamp into the statement's remittance block.
4. Optional auto-deliver toggle on the batch — when set, statements are sent on generation (uses existing statement-sent path).
5. Frontend summary shows the generated-statement counts.

**Tests**:
- Integration test for the post-completion hook: simulate batch completion, assert N statements created with correct period + remittance fields populated.
- Integration test for idempotency: re-trigger hook on same batch → no duplicate statements.
- Vitest for the toggle.

**Validation**: KCRA tenant — small batch end-to-end produces statements with the remittance block filled.

---

### P8 — Expense ↔ statement disambiguation (1.5 d)

**Scope**: approval pill on the owner-tab ledger row + owner-borne filter on statement generation + statement-period hint on each owner-tab row (proposal §4.7).

**Dependencies**: P9 (the statement-period composer is the natural place to pull the period hint from).

**Files**:
- `internal/modules/financial/infrastructure/events/ledger_projector.go` — surface approval status in entry metadata for `vendor_payment` rows (joined from `owner_expenses.IsApproved`).
- `internal/modules/owner/application/services/owner_statement_service.go` — `SumOwnerExpensesByPeriod` + `GetExpensesByPeriod` filter strictly on entries whose debit hits an owner trust account.
- `frontend/maagi-ui/src/features/financial/views/AccountDetailView.vue` — render "Awaiting approval" / "Approved" pill on relevant rows + statement-period hint.
- `frontend/maagi-ui/src/locales/enhanced/{en,fr}/accounts.json` — `accounts.entryMeta.{statementPeriod,approvalAwaiting,approvalApproved}`.

**Tests**:
- Integration test asserting agency-borne expenses do NOT appear on owner statements.
- Vitest for the pill render logic.

**Validation**: log an owner-borne expense + an agency-borne expense; confirm only the owner-borne one lands on the next statement; pill states reflect approval.

---

### P9 — Statement: actively-managed filter + remittance block (1.5 d)

**Scope**: filter the statement composer to include only properties with at least one `Lease.Status='active'` lease; add optional `include_empty=false` sub-filter; thread remittance block fields from the batch payout (proposal §4.9.1 + §4.9.2).

**Dependencies**: none (P7 will wire the batch-side of the remittance block).

**Files**:
- `internal/modules/owner/application/services/owner_statement_service.go` — add the active-lease `EXISTS` predicate to the property selection in `GenerateStatement` / `BulkGenerate`; accept `IncludeEmpty bool` in the request.
- `internal/modules/owner/application/services/owner_statement_review_service.go` — verify nothing else needs to change for the freeze-on-finalize path (`SnapshotLineItems` already exists).
- Backend handler accepting `?include_empty=false` (or wherever the manual statement-generation endpoint lives).
- Frontend: checkbox on manual generation form for `include_empty`.

**Tasks**:
1. Add the `EXISTS` predicate filter; verify the `BIENS GÉRÉS` count at the top of the PDF reflects the filtered count.
2. Add `IncludeEmpty bool` to the generate-statement request (default true).
3. Surface the toggle on the UI.
4. Tests cover: 3 properties (1 with active lease + activity, 1 with active lease + no activity, 1 with no active lease) → assert correct subset rendered for each combination of `include_empty`.

**Tests**:
- Integration test exercising all 4 combinations of (active-lease, period-activity) × `include_empty`.
- Golden-file test asserting BIENS GÉRÉS count matches the filtered property count.

**Validation**: Re-render the PDF for owner P-M9K3Y and confirm CONCESSION - Riviera M'Badon no longer appears (or appears only when `include_empty=true`).

---

### P10 — Shared `LedgerFilterBar` + unified filter API contract (2.5 d)

**Scope**: build one filter bar component used by all three tabs; rename `entry_type`→`category` and add a true `entry_type` param (one-release deprecation alias); extend the agency endpoint with the full filter set; URL ↔ API mirroring (proposal §4.8 + §5.6). Adds new filter dimensions: `status`, `property_code`, `renter_code`.

**Dependencies**: P0a + P0b (agency / dashboard queries must be hooked up first so the filters have something real to filter against).

**Files (backend)**:
- `internal/modules/financial/presentation/handlers/account_handler.go` — extend filters per proposal §5.6.
- `internal/modules/financial/domain/ledger_repository.go` — `LedgerEntryFilters` struct gains all new fields.
- `internal/modules/financial/infrastructure/repositories/ledger_repository_impl.go` — query builder.
- Deprecation alias: accept the old `entry_type` parameter for movement-category meaning for one release, log a deprecation warning header (`Deprecation: …` and `Sunset: …`).

**Files (frontend)**:
- `frontend/maagi-ui/src/features/financial/components/LedgerFilterBar.vue` (new)
- `frontend/maagi-ui/src/features/financial/views/AccountsListView.vue` (mount the bar; thread filter state)
- `frontend/maagi-ui/src/stores/accountStore.ts` — `LedgerFilters` superset
- `frontend/maagi-ui/src/services/accountApi.ts` — forward all filters as query params
- `frontend/maagi-ui/src/router/index.ts` — accept all filter query params on `accounts-list`
- `frontend/maagi-ui/src/locales/enhanced/{en,fr}/accounts.json` — `accounts.filters.*`, `accounts.status.renter.*`, `accounts.status.owner.*`

**Tasks**:
1. Backend: extend `LedgerEntryFilters` + query builder + handler param parsing + allow-list validation (return lowercase_snake error codes per §3.3 of this plan).
2. Indexing check (proposal §5.6 indexing block) — verify EXPLAIN against KCRA before shipping. Add trigram index migration only if EXPLAIN shows a regression.
3. Frontend filter bar component (collapsible on small screens, applied-count badge).
4. `applyDeepLinkFilters(route.query)` helper.
5. Ensure `router.replace({ query: … })` on every filter change so URL reflects state.
6. Deprecation alias for legacy `entry_type` (category-meaning) for one release — covered by a feature flag or simple compatibility branch.

**Tests**:
- Backend integration test per new filter dimension + per error-code path.
- Integration test for the legacy alias (still parsed, deprecation header sent).
- Vitest for filter-bar component state transitions.
- Playwright e2e: apply 3 filters from URL → page renders the filtered view; clear-all resets URL.

**Validation**: KCRA tenant — exercise every filter dimension on each of the 3 tabs.

---

## 5. Agent Fan-Out Plan

Phases are grouped into **6 waves** based on dependency edges. Each wave is parallel-safe internally; each agent owns one phase and reports completion via the progress tracker.

```
Wave 1 (parallel):   P0a    P0b    P0c
                       \    |    /
Wave 2 (parallel):     P1   P2
                          |
Wave 3 (sequential):   P10  ──────── (filter bar + API contract)
                          |
Wave 4 (parallel):     P3   P4   P5
                          |
Wave 5 (parallel):     P6   P9
                            |
Wave 6 (parallel):     P7   P8
```

### Agent assignments

| Wave | Phase | Suggested agent | Scope keyword |
|------|-------|----------------|---------------|
| 1 | P0a | `backend-api-architect` | Payment Center KPI re-point |
| 1 | P0b | `backend-api-architect` | Aperçu Financier KPI re-point |
| 1 | P0c | `vue-frontend-architect` | Title disambiguation |
| 2 | P1 | `vue-frontend-architect` | Tab naming + i18n |
| 2 | P2 | `backend-api-architect` + `vue-frontend-architect` | Agency summary header (full-stack pair) |
| 3 | P10 | `backend-api-architect` + `vue-frontend-architect` | Filter bar + contract (large; tight coupling, single coordinator agent recommended) |
| 4 | P3 | `vue-frontend-architect` | Owner row → statement deep link |
| 4 | P4 | `backend-api-architect` + `vue-frontend-architect` | Row cross-links (full-stack pair) |
| 4 | P5 | `backend-api-architect` + `vue-frontend-architect` | Transaction legs modal |
| 5 | P6 | `vue-frontend-architect` + `backend-api-architect` | Batch payouts UX |
| 5 | P9 | `backend-api-architect` | Statement filter + remittance |
| 6 | P7 | `backend-api-architect` | Auto-statement on batch completion |
| 6 | P8 | `backend-api-architect` + `vue-frontend-architect` | Expense disambiguation |

### Coordination rules

- **One phase per agent task**: every agent invocation maps to exactly one phase. Crosscutting concerns (i18n / RLS / tests) are owned inside the phase, not handed off.
- **Progress tracker is the single source of truth**: each agent updates the relevant rows when starting (`[~]`) and completing (`[x]`). Blocked → `[!]` with a one-line reason.
- **Self-contained prompts**: each agent task brief includes the phase scope, file list, test requirements, RLS step, i18n step, and links to the proposal + this plan. Agents do not see prior conversation context.
- **Verification gate per phase**: the coordinator (this thread) runs `make test-unit && make test-integration` after the backend pieces of each phase ship; frontend changes get a `npm run type-check && npm run test:unit` pass. Playwright is a per-phase acceptance step where listed.
- **No commits without user sign-off**: agents commit on their working branch but never push or open PRs (per project memory).

---

## 6. Test Strategy

### 6.1 Backend

- **Unit tests** for new domain methods, value-object validation, and any new service orchestration logic.
- **Integration tests** (`make test-integration`) for every new endpoint, asserting:
  - Standard response envelope (`success`, `message`, `data`)
  - snake_case field names
  - Tenant isolation (cross-tenant request returns no data / 404)
  - Error codes for each failure mode
  - Pagination contract (`page`, `page_size`, `total_count`, `total_pages`)
- **Repository tests** for new query shapes — assert RLS isolation by running the same query under two tenant contexts.
- Gate: `make test-unit && make test-integration` must pass before phase is marked complete.

### 6.2 Frontend

- **Vitest** for new components (`LedgerFilterBar`, `BatchPayoutPreview`, `BatchPayoutStatus`, `TransactionLegsModal`) and store actions.
- **Playwright** acceptance scenarios per phase (each phase lists the specific scenario above).
- Coverage gate: type-check + unit test before phase complete; e2e at the wave boundary.

### 6.3 KCRA smoke-test checklist (run at every wave boundary)

1. Login `king@kcra.com` (real-tenant user, per project memory).
2. Visit Account Ledger — all 3 tabs render with non-zero values.
3. Visit Payment Center — KPIs non-zero.
4. Visit Aperçu Financier — KPIs non-zero.
5. Generate a statement for an owner — opens correctly.
6. Apply a filter — URL updates; results filtered; clear-all resets.
7. Switch language (fr/en) — every new string is translated.

---

## 7. RLS Preservation

Affected tables and current RLS status (per `rls-table-inventory.md` rev 19):

| Table | RLS status | This work's impact |
|-------|-----------|--------------------|
| `financial.ledger_entries` | RLS + FORCE + policy ✅ | New `metadata` column inherits policy. No change. |
| `financial.transactions` | RLS + FORCE + policy ✅ | No schema change here. |
| `financial.renter_accounts` | RLS + FORCE + policy ✅ | New query filter dimensions only. No change. |
| `financial.owner_accounts` | RLS + FORCE + policy ✅ | Same. |
| `financial.agency_accounts` | RLS + FORCE + policy ✅ | New period-summary endpoint reads via tenant context. No change. |
| `owner.owner_statements` | RLS + FORCE + policy ✅ | P7 may add `PaymentBatchID` column — inherits policy. |
| `financial.payment_batches` (or equivalent) | Verify in P6 | If not RLS-protected, this work adds the policy in the P6 / P7 migration. |

**Inventory update**: bump the `Last updated` header in `docs/implementation/security/dynamic-credentials/rls-table-inventory.md` in any PR that adds a new column, table, or policy. Each phase's tasks include this step explicitly.

**Test gate**: per-phase integration tests must assert tenant isolation — query under tenant A, then under tenant B, confirm no leakage.

---

## 8. Acceptance Criteria

A phase is **complete** when ALL of the following are true:

- [ ] All listed files updated
- [ ] All listed tests written and passing
- [ ] `make test-unit && make test-integration` clean (backend)
- [ ] `npm run type-check && npm run test:unit` clean (frontend)
- [ ] Playwright scenario (where listed) passes
- [ ] i18n: every user-visible string in both `en/` and `fr/`
- [ ] RLS inventory updated (when applicable)
- [ ] OpenAPI / Swagger annotations updated (when applicable)
- [ ] KCRA smoke-test checklist (§6.3) passes for affected surfaces
- [ ] Progress tracker row marked `[x]`

The **project** is complete when:

- [ ] All 13 phases marked `[x]`
- [ ] End-to-end KCRA test: clear → import payments → import disbursements → run batch payout → statements generated with remittance block → review on all 3 tabs with filters applied
- [ ] Proposal v1.5 §6 sequence acceptance: ledger tabs feel like an audit surface; cross-links work; Payment Center reliable; filter bar consistent across tabs

---

## 9. Risks & Mitigations

| Risk | Likelihood | Impact | Mitigation |
|------|-----------|--------|------------|
| P10 backend filter rename breaks an undiscovered caller of the old `entry_type` meaning | M | M | Compatibility alias for one release + deprecation header. Grep for all callers before renaming. |
| Auto-statement on batch (P7) generates duplicate statements on re-trigger | M | H | Idempotent hook keyed on `(batch_id, owner_id, period)`; integration test for re-trigger. |
| Active-lease filter (P9) silently drops properties operators expected to see | L | M | Default `include_empty=true` (current behavior preserved). Toggle is opt-in. |
| KPI re-hookup (P0a/P0b) produces different numbers than the old (broken) dashboards — operators question correctness | M | L | Show a "what changed" banner during rollout; document the new aggregation source. |
| Filter bar UX feels heavy on tabs with few entries | L | L | Collapsible bar with applied-count badge already in the design. |
| RLS policy regression on new query shapes | L | H | Per-phase integration test asserts tenant isolation; bump inventory in same PR. |

---

## 10. References

- Proposal: `docs/proposals/agency/ledger/three-account-tabs-navigation-proposal.md` (v1.5)
- API guidelines: `CLAUDE-API-GUIDELINES.md`, `docs/api/API_GUIDELINES.md`
- RLS inventory: `docs/implementation/security/dynamic-credentials/rls-table-inventory.md`
- Statement template: `docs/proposals/agency/templates/owner_account_statement_modern.hbs`
- Existing implementation siblings (style reference): `docs/implementation/agency/ledger/IMPLEMENTATION_PLAN.md`, `docs/implementation/agency/ledger/PROGRESS_TRACKER.md`
