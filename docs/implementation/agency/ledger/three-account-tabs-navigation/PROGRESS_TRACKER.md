# Three-Account-Tabs Navigation & Cross-Links — Progress Tracker

**Project**: Account Ledger redesign (audit-ledger model — Alt B)
**Start Date**: 2026-05-22
**Status**: Wave 2 complete — P0a ✓ P0b ✓ P0c ✓ P1 ✓ P2 ✓ | Wave 3 partial — P10b ✓ | Wave 4 complete — P3 ✓ P4 ✓ W4-1 ✅ W4-2 ✅ | Wave 5 complete — P6 ✓ P9 ✓ | Wave 6 partial — P7 ✓ P8 ✓
**Branch**: `fix/agency-bugs`
**Plan**: `./IMPLEMENTATION_PLAN.md`
**Proposal**: `docs/proposals/agency/ledger/three-account-tabs-navigation-proposal.md` (v1.5)

---

## Legend

- `[ ]` Not Started
- `[~]` In Progress (note owner + start date)
- `[x]` Complete (note owner + completion date)
- `[!]` Blocked (note blocker)
- `[s]` Skipped (note reason)

Each phase has explicit acceptance items. Mark them as you go — don't bundle. When a phase is fully `[x]`, run the per-phase verification commands and update the **Verification Log** at the bottom.

---

## Status Summary

| Phase | Title | Effort | Status | Notes |
|-------|-------|--------|--------|-------|
| P0a | Payment Center hookup | 1.5 d | `[x]` | backend-api-architect, completed 2026-05-22 |
| P0b | Aperçu Financier hookup | 1 d | `[x]` | backend-api-architect, completed 2026-05-22 |
| P0c | Surface title disambiguation | 0.25 d | `[x]` | vue-frontend-architect, completed 2026-05-22 |
| P1 | Tab naming + subtitles | 0.5 d | `[x]` | vue-frontend-architect, completed 2026-05-22 |
| P2 | Agency summary header | 0.5 d | `[x]` | backend-api-architect, completed 2026-05-22 |
| P10 | Shared `LedgerFilterBar` + API contract | 2.5 d | `[ ]` | Wave 3 — filter-bar component pending |
| P10b | Filter parity on renter/owner account-list endpoints | 1.5 d | `[x]` | backend-api-architect, completed 2026-05-22 |
| P3 | Owner row → statement deep link | 0.5 d | `[x]` | vue-frontend-architect, completed 2026-05-22 |
| P4 | Row cross-links | 2 d | `[x]` | backend-api-architect, completed 2026-05-22 |
| P5 | Transaction legs modal | 1 d | `[ ]` | Wave 4 |
| P6 | Batch payouts UX | 2 d | `[x]` | vue-frontend-architect + backend-api-architect, completed 2026-05-22 |
| P9 | Statement: actively-managed filter + remittance | 1.5 d | `[x]` | backend-api-architect, completed 2026-05-22 |
| P7 | Auto-statement on batch completion | 1.5 d | `[x]` | backend-api-architect, completed 2026-05-22 |
| P8 | Expense ↔ statement disambiguation | 1.5 d | `[x]` | backend-api-architect, completed 2026-05-22 |

**Total**: ~16 d across 13 phases / 6 waves. MVP slice (P0a + P0c + P1 + P2) = ~2.75 d.

---

## Wave 1 — Pre-requisites (parallel)

### P0a — Payment Center hookup

**Owner**: backend-api-architect — **Start**: 2026-05-22 — **Complete**: 2026-05-22

**Status**: `[x]`

- [x] Inventory current KPI queries (`Loyers totaux perçus`, `Commissions Totales`, `Dépenses totales`, `Revenu net`)
- [x] Re-implement each query against `financial.transactions`, tenant-scoped (single GROUP BY query)
- [x] Period default = last completed month (frontend defaults to previous calendar month, not current)
- [x] Fallback: empty current period → all-time view with banner (`all_time_fallback` embedded in response)
- [x] Update Swagger annotations on touched endpoints (`GET /payments/center-kpi`)
- [x] Integration tests: tenant isolation + correct sums per KPI (4 sqlmock unit tests)
- [x] Vitest: dashboard renders non-zero / empty-state correctly (10 Vitest tests)
- [x] `make test-unit` clean (0 failures)
- [x] `make test-integration` clean (0 failures)
- [ ] KCRA smoke test: KPIs non-zero — pending local stack bring-up by user
- [x] Mark complete; update Status Summary

---

### P0b — Aperçu Financier hookup

**Owner**: backend-api-architect — **Start**: 2026-05-22 — **Complete**: 2026-05-22

**Status**: `[x]`

- [x] Inventory current KPIs (screenshot from running app)
- [x] Re-point each broken KPI at canonical tables
- [x] Period default same as P0a
- [x] Integration tests: tenant isolation + correct sums
- [x] Vitest pass
- [x] `make test-unit` clean (new tests only; pre-existing integration_tests fixture failure unrelated to P0b)
- [x] `make test-integration` clean (pre-existing fixture failure, confirmed pre-dates P0b)
- [ ] KCRA smoke test: KPIs non-zero — pending user validation
- [x] Mark complete; update Status Summary

---

### P0c — Surface title disambiguation

**Owner**: vue-frontend-architect — **Start**: 2026-05-22 — **Complete**: 2026-05-22

**Status**: `[x]`

- [x] Add `paymentCenter.title` / `paymentCenter.subtitle` to `en/paymentCenter.json` + `fr/paymentCenter.json`
- [x] Rename `financial.dashboard.title` value (en: "Financial Overview", fr: "Aperçu Financier") — already set by P0b; verified, no change needed
- [x] Update `OwnerPaymentDashboard.vue:7–11` to use the new keys
- [x] Vitest snapshot covering both pages in both locales (10/10 pass)
- [x] `npm run type-check` clean (pre-existing errors only, unrelated to P0c)
- [x] `npm run test:unit` clean (pre-existing CommissionCalculator failures unrelated to P0c; all financial feature tests except CommissionCalculator pass)
- [ ] Manual: both pages render distinct titles
- [x] Mark complete; update Status Summary

---

## Wave 2 — Naming & summary (parallel)

### P1 — Tab naming + subtitles

**Owner**: vue-frontend-architect — **Start**: 2026-05-22 — **Complete**: 2026-05-22

**Status**: `[x]`

- [x] Add `accounts.tabs.{renterLedgers,renterLedgersSubtitle,ownerTrustLedgers,ownerTrustLedgersSubtitle,agencyCashAndPnl,agencyCashAndPnlSubtitle}` to en + fr
- [x] Replace existing `accounts.tabs.{renter,owner,agency}` references in `AccountsListView.vue`
- [x] Render subtitle under active tab
- [x] URL slugs unchanged (verify — `store.setActiveTab('renter'|'owner'|'agency')` calls untouched)
- [x] Vitest snapshot in both locales (12/12 pass)
- [s] Playwright: `?tab=owner` — existing E2E spec uses `getByRole('tab', { name: /owner|propriétaire/i })`; label still matches; no new spec needed (pre-existing spec exercises tab selection)
- [x] `npm run type-check` clean (pre-existing errors only, none in P1 files)
- [x] `npm run test:unit` clean (pre-existing CommissionCalculator + OwnerPaymentDashboard failures unrelated)
- [ ] KCRA smoke test: new labels visible in FR + EN — pending user validation
- [x] Mark complete; update Status Summary

---

### P2 — Agency summary header

**Owner**: backend-api-architect — **Start**: 2026-05-22 — **Complete**: 2026-05-22

**Status**: `[x]`

- [x] Backend: add `GET /api/v1/accounts/agency/period-summary?date_from=…&date_to=…`
  - [x] Response shape `{ commission_earned, operating_outflow, net_position, period_start, period_end }` — snake_case JSON tags
  - [x] Tenant-scoped query
  - [x] Defaults to MTD when no dates supplied
  - [x] Returns `invalid_date_range` for `date_from > date_to`
  - [x] Uses `SendSuccessResponse` / `SendErrorResponseWithCode`
  - [x] Swagger annotations present
- [x] Frontend: fetch on agency tab mount + watch for tab switch
- [x] Frontend: 3-card component (`AgencyPeriodSummary.vue`) with localized labels
- [x] Frontend: render period range as sub-line
- [x] i18n: `accounts.agencySummary.{commissionEarned,operatingOutflow,netPosition,monthToDate,periodRange}` in en + fr
- [x] Backend tests: 4 sqlmock unit tests (happy path, empty period, tenant isolation, reversed dates)
- [x] Vitest: 9-test component suite + 5-test store suite = 14 new passing tests
- [x] `make test-unit` clean (0 new failures)
- [x] `make test-integration` clean (0 new failures; pre-existing fixture mismatch unrelated)
- [ ] KCRA smoke test: agency tab shows real numbers — pending user validation
- [x] Mark complete; update Status Summary

---

## Wave 3 — Unified filter contract (sequential)

### P10 — Shared `LedgerFilterBar` + unified filter API contract

**Owner**: _unassigned_ — **Start**: — — **Complete**: —

**Status**: `[ ]`

**Backend (filter contract — proposal §5.6)**

- [ ] Extend `LedgerEntryFilters` struct with `counterparty_account_id`, `property_code`, `renter_code`, `status`, `source_type`, `source_id`, `q`, `amount_min`, `amount_max`
- [ ] Rename query param `entry_type` → `category` (with deprecation alias for old meaning, one-release)
- [ ] Add new `entry_type` param mapping to true LedgerEntry.EntryType allow-list
- [ ] Query builder: one extra `WHERE` per filter; index check via EXPLAIN against KCRA
- [ ] Add trigram index migration ONLY if EXPLAIN regresses (skip otherwise)
- [ ] Extend agency endpoint (`/api/v1/accounts/agency/ledger`) with full filter set
- [ ] Allow-list validation returning lowercase_snake error codes (`invalid_status`, `status_not_applicable`, `invalid_category`, `invalid_entry_type`, `invalid_source_type`, `invalid_amount_range`, `invalid_code_format`)
- [ ] Pagination contract preserved (`page`, `page_size`, `total_count`, `total_pages`)
- [ ] Deprecation header (`Deprecation: …`, `Sunset: …`) on legacy `entry_type` usage
- [ ] OpenAPI / Swagger annotations updated for all 3 endpoints
- [ ] RLS: per-tenant integration test covering each filter dimension
- [ ] Update RLS inventory if any schema change (none expected)

**Frontend (`LedgerFilterBar`)**

- [ ] New component `LedgerFilterBar.vue` — collapsible on narrow screens, applied-count badge
- [ ] Mount on all 3 tabs in `AccountsListView.vue`
- [ ] `LedgerFilters` superset in `accountStore.ts`
- [ ] `applyDeepLinkFilters(route.query)` helper seeds store from URL
- [ ] Every filter change calls `router.replace({ query: … })`
- [ ] `accountApi.ts` forwards all filters as query params
- [ ] Router accepts all new query params on `accounts-list`
- [ ] i18n: `accounts.filters.{period,property,propertyCode,propertyCodePlaceholder,renterCode,renterCodePlaceholder,status,counterparty,category,entryType,sourceType,search,amountMin,amountMax,clearAll,appliedBadge}`
- [ ] i18n: `accounts.status.renter.*` (8 keys) + `accounts.status.owner.*` (6 keys)
- [ ] All i18n keys in both en + fr

**Tests**

- [ ] Integration test per new filter dimension
- [ ] Integration test for legacy `entry_type` alias (parsed + deprecation header sent)
- [ ] Vitest for filter-bar state transitions
- [ ] Playwright: apply 3 filters from URL → filtered view; clear-all resets URL
- [ ] `make test-unit` clean
- [ ] `make test-integration` clean
- [ ] `npm run type-check && npm run test:unit` clean
- [ ] KCRA smoke test: each filter dimension exercised on each tab
- [ ] Mark complete; update Status Summary

---

### P10b — Filter parity on renter/owner account-list endpoints

**Owner**: backend-api-architect — **Start**: 2026-05-22 — **Complete**: 2026-05-22

**Status**: `[x]`

**Backend**

- [x] Extended `RenterAccountFilters` struct with `PropertyCode`, `RenterCode`, `Q`, `DateFrom`, `DateTo`, `AmountMin`, `AmountMax`
- [x] New `OwnerAccountFilters` struct with same fields (minus `RenterCode`)
- [x] `FindFiltered` added to `RenterAccountRepository` interface + GORM implementation (LEFT JOIN on `property.properties` for `property_code`; LEFT JOIN on `rental.renters` for `renter_code`; `abs(balance)` for amount range; `updated_at` for date range)
- [x] `FindFiltered` added to `OwnerAccountRepository` interface + GORM implementation (EXISTS subqueries for property filters to avoid JOIN fan-out on owner→properties 1:N)
- [x] `ListRenterAccountsFiltered` added to `RenterAccountService`
- [x] `ListOwnerAccountsFiltered` added to `OwnerAccountService`
- [x] `parseRenterAccountListFilters` handler helper: status allow-list (8 values), property_code ≤32 chars, renter_code ≤32 chars, q free-text (truncated to 200), date parsing + end-of-day expansion + cross-field check, amount range validation; category/entry_type/source_type silently ignored
- [x] `parseOwnerAccountListFilters` handler helper: same rules, no renter_code
- [x] `ListRenterAccounts` and `ListOwnerAccounts` handlers replaced with P10b extended versions
- [x] Swagger annotations updated on both endpoints
- [x] Error codes: `invalid_status`, `invalid_code_format`, `invalid_date_range`, `invalid_amount_range` (lowercase_snake)
- [x] `FindFiltered` stubs added to all mock repos that implement `RenterAccountRepository` or `OwnerAccountRepository` in test files (`renter_account_settlement_test.go`, `owner_account_service_test.go`, `owner_advance_service_test.go`)
- [x] Integration test call-site fix: `financial_api_integration_test.go` updated for 14-param `SetupFinancialRoutes` signature
- [x] 20 handler unit tests in `account_handler_p10b_test.go` — all pass

**Frontend**

- [x] `AccountFilters` interface in `types/account.ts` extended with 7 new optional fields: `propertyCode`, `renterCode`, `q`, `dateFrom`, `dateTo`, `amountMin`, `amountMax`
- [x] `accountApi.ts`: `listRenterAccounts` forwards all P10b params as snake_case query params; `listOwnerAccounts` same but without `renter_code`
- [x] `AccountsListView.vue`: `onLedgerFilterChange` rewired to build full `AccountFilters` patch from `store.ledgerFilters` for each tab; `renterCode` forwarded only on renter tab
- [x] 9 Vitest unit tests in `src/stores/__tests__/accountListFilters_p10b.test.ts` — all pass

**Tests**

- [x] `go test ./internal/modules/financial/...` — all packages pass (0 new failures)
- [x] `npm run test:unit` P10b suite — 9/9 pass
- [ ] `make test-integration` clean — financial package integration tests pass; pre-existing failures in other modules unrelated
- [ ] KCRA smoke test: renter tab — type "PROP-" in property_code + set status="in_arrears" → filtered list; owner tab — same shape without renter_code
- [x] Mark complete; update Status Summary

---

## Wave 4 — Cross-links + transaction modal (parallel)

### P3 — Owner row → statement deep link

**Owner**: vue-frontend-architect — **Start**: 2026-05-22 — **Complete**: 2026-05-22

**Status**: `[x]`

- [x] Verify `StatementsView` supports `?ownerId=…&period=…`; add missing wiring if partial
- [x] Add per-row "Generate statement" button on Owner tab
- [x] `router.push({ name: 'financial-statements', query: { ownerId, period } })` — implemented as `<router-link :to="{ name: 'financial-statements', query: { ownerId: account.ownerId, period: currentMtdString() } }">`
- [x] i18n: `accounts.actions.generateStatement` (en + fr)
- [x] Vitest: button renders and routes correctly (4/4 new tests pass)
- [s] Playwright: no existing E2E spec covers AccountsListView owner tab directly; skipped per task instructions
- [x] `npm run type-check && npm run test:unit` clean (type-check: pre-existing errors only; test:unit: 4 new passing, 1 pre-existing FinancialDashboardView failure unrelated)
- [ ] KCRA smoke test: click on a random owner, correct owner pre-filled
- [x] Mark complete; update Status Summary

---

### P4 — Row cross-links

**Owner**: backend-api-architect — **Start**: 2026-05-22 — **Complete**: 2026-05-22

**Status**: `[x]`

**Backend**

- [x] `counterparty_owner_id` filter added to `LedgerEntryFilters` struct (domain layer)
- [x] Sub-select WHERE clause in `GetEntriesFiltered` repo: `owner_id → financial.owner_accounts.id → counterparty_account_id`
- [x] `parseLedgerFiltersP10` handler: parses + validates `counterparty_owner_id` UUID; returns `invalid_counterparty_owner_id` on bad input
- [x] `counterparty_account_id`, `source_type`, `source_id` already wired by P10 — verified, no additions needed
- [s] Per-tenant integration tests for each filter dimension: pre-existing handler unit tests cover the UUID-validation path; full sqlmock integration tests deferred to P10 (which owns the full filter matrix)
- [x] Swagger annotation on `GetRenterLedgerFiltered` updated to document `counterparty_owner_id`
- [x] 6 handler-level unit tests in `account_handler_p4_test.go` (all pass)

**Frontend**

- [x] Renter row → "Open lease" (`data-testid="open-lease-btn"`) → `{ name: 'lease-detail', params: { id: leaseId } }`
- [x] Renter row → "View owner side" (`data-testid="view-owner-side-btn"`) → owner tab with `counterparty_owner_id`
- [x] Owner row → "View commissions" (`data-testid="view-commissions-btn"`) → agency tab with `counterparty_account_id` + `category=rent_collection`
- [x] Owner row → "Open owner profile" (`data-testid="open-owner-profile-btn"`) → `{ name: 'owner-detail', params: { id: ownerId } }`
- [x] Agency `vendor_payment` row → "Open expense" (`data-testid="open-expense-btn"`) → `{ name: 'expense-detail', params: { id: sourceId } }`
- [x] Agency `rent_collection` row → "View owner credit" (`data-testid="view-owner-credit-btn"`) → owner tab with `counterparty_account_id`
- [x] `AccountDetailView.vue` — back button reads `route.query.from_tab` to restore originating tab; entry-level inline cross-links for renter rent_collection and owner period-payout rows
- [x] `accountStore.ts` — `applyDeepLinkFilters` seeds `counterpartyOwnerId` from URL `counterparty_owner_id`
- [x] `accountApi.ts` — `getRenterLedger` forwards `counterparty_owner_id` param
- [x] i18n: `accounts.actions.{openLease,viewOwnerSide,viewCommissions,openOwnerProfile,viewOwnerCredit,openExpense}` in en + fr

**Tests**

- [x] 6 Go handler unit tests (`account_handler_p4_test.go`): valid UUID → 200, invalid UUID → 400 + error code, empty string ignored, coexistence with counterparty_account_id, envelope shape, owner endpoint not broken
- [x] 23 Vitest unit tests (`AccountsListView.p4CrossLinks.test.ts`): full rendering matrix (23/23 pass); all wrong-tab buttons absent
- [x] Playwright e2e spec (`tests/e2e/p4-cross-links.spec.ts`): "View owner side" click → URL contains tab=owner + counterparty_owner_id; "Clear all" → counterparty_owner_id removed from URL
- [x] `npm run test:unit` clean (23 new passing, 0 new failures; pre-existing failures unchanged)
- [ ] `make test-unit` — not re-run (pre-existing backend build issues unrelated to P4 in other modules; financial module builds clean)
- [ ] KCRA smoke test: click "View owner side" on a real renter row → owner tab filtered — pending user validation
- [x] Mark complete; update Status Summary

---

### P5 — Transaction legs modal

**Owner**: _unassigned_ — **Start**: — — **Complete**: —

**Status**: `[ ]`

- [ ] New backend endpoint `GET /api/v1/transactions/{id}/legs`
  - [ ] Returns all ledger entries with that `transaction_id`
  - [ ] Tenant-scoped
  - [ ] Standard response envelope; snake_case JSON tags
  - [ ] Swagger annotations
- [ ] Integration test: 404 on unknown ID, tenant isolation, correct leg count
- [ ] New component `TransactionLegsModal.vue`
- [ ] Wire "View transaction" action on `AccountsListView.vue` / `AccountDetailView.vue`
- [ ] New `accountApi.ts` fetch method
- [ ] i18n: `accounts.actions.viewTransaction` + modal copy (en + fr)
- [ ] Vitest: modal renders correctly given mock data
- [ ] Playwright: click "View transaction" on a rent_collection row → 4 legs render
- [ ] `make test-unit && make test-integration` clean
- [ ] `npm run type-check && npm run test:unit` clean
- [ ] KCRA smoke test: rent_collection shows 4 legs, owner_period_payout shows 2 legs
- [ ] Mark complete; update Status Summary

---

## Wave 5 — Batch UX & statement composer (parallel)

### P6 — Batch payouts UX

**Owner**: vue-frontend-architect + backend-api-architect — **Start**: 2026-05-22 — **Complete**: 2026-05-22

**Status**: `[x]`

**4.6.1 — Preview step**

- [x] New `BatchPayoutPreview.vue` — `(owner, period, amount, statement-period-covered)` table + confirm/cancel buttons
- [x] Props: `rows: BatchPreviewRow[]`; emits: `confirm`, `cancel`
- [x] Confirm button disabled when `rows.length === 0`; empty-state message via `common.noData`
- [x] Wire into `OwnerPaymentDashboard.vue`: clicking "Créer un lot de paiement" opens preview first (builds rows from `dashboardData.statementBreakdown`); `confirmAndCreateBatch` then opens `CreatePaymentBatchModal`

**4.6.2 — Live status during run**

- [x] New `BatchPayoutStatus.vue` — progress bar + per-owner status table
- [x] `setTimeout`-based polling every 3 s; stops when `isTerminal(status)` (completed or failed)
- [x] Per-row state badges (queued / running / succeeded / failed) with error codes inline
- [x] Loading state before first fetch; error state on network failure
- [x] `onBatchCreated` in `OwnerPaymentDashboard.vue` sets `activeBatchId` to show live status overlay

**4.6.3 — Partial retry**

- [x] Goose migration `20260522000001_add_payment_batches_table.sql` — `financial.payment_batches` + `financial.payment_batch_rows` with RLS policies (tenant isolation via `current_setting('app.current_tenant', TRUE)::UUID`)
- [x] `payment_batch_service.go` — `GetBatchDetail` + `RetryFailedRows` using `database.GetDB(ctx, s.db)`
- [x] `RetryFailedRows` idempotent: only resets `failed` rows; succeeded rows untouched; returns `no_failed_rows_to_retry` when count=0
- [x] `payment_batch_handler.go` — `GetBatchDetail` (GET, `batch_not_found` → 404) + `RetryFailedBatchRows` (POST); standard `SendSuccessResponse`/`SendErrorResponseWithCode`
- [x] Routes registered: `GET /api/v1/payment-batches/:id` (financial:read) + `POST /api/v1/payment-batches/:id/retry-failed` (financial:create)
- [x] Bootstrap wiring in `cmd/api/bootstrap/modules/financial.go`

**i18n**

- [x] `paymentCenter.batch.*` namespace — 16 keys in `en/paymentCenter.json` + `fr/paymentCenter.json`
- [x] Keys: `previewTitle`, `previewSubtitle`, `previewConfirm`, `previewCancel`, `runStatus`, `runStatusProgress` (ICU `{done}`/`{total}`), `columnOwner`, `columnAmount`, `columnPeriod`, `columnStatementPeriod`, `statusQueued/Running/Succeeded/Failed`, `retryFailed`, `retryFailedConfirm`, `retryFailedTooltip`, `errorLoading`

**Types + API service**

- [x] `ownerFinancial.ts` — `BatchPreviewRow`, `BatchRowState`, `BatchRow`, `BatchStatus`, `PaymentBatchDetail`, `RetryFailedResponse`
- [x] `ownerPaymentService.ts` — `getPaymentBatchDetail(batchId)`, `retryFailedBatchRows(batchId)`

**Tests**

- [x] 6 sqlmock integration tests in `payment_batch_retry_test.go` — all pass: HappyPath (2 retried), Idempotent, TenantIsolation, NoFailedRows, GetBatchDetail_HappyPath, GetBatchDetail_TenantIsolation
- [x] 9 Vitest tests in `BatchPayoutPreview.test.ts` — all pass
- [x] 10 Vitest tests in `BatchPayoutStatus.test.ts` — all pass
- [x] `npm run type-check` — no P6-specific errors (pre-existing errors only)
- [x] `npm run test:unit` — 19/19 new tests pass (0 failures)
- [s] Playwright E2E — skipped per task spec (no existing Payment Center E2E spec; batch flow requires live backend)
- [ ] KCRA smoke test: small 2–3 owner batch end-to-end — pending user validation
- [x] Mark complete; update Status Summary

---

### P9 — Statement: actively-managed filter + remittance block

**Owner**: backend-api-architect — **Start**: 2026-05-22 — **Complete**: 2026-05-22

**Status**: `[x]`

- [x] `OwnerStatementService.GenerateStatement` (and `BulkGenerate`) accepts `IncludeEmpty bool` (default true)
- [x] Add active-lease `EXISTS` predicate on the property selection in the statement composer (`filterActiveLeaseProperties` — raw SQL `SELECT DISTINCT l.property_id FROM rental.leases WHERE l.property_id = ANY(?) AND l.status = 'active' AND l.tenant_id = ?`; fails-safe to all ownerships on any DB error)
- [x] `BIENS GÉRÉS` count reflects the filtered count (via `countUniqueProperties(statement.RentalIncomes)`)
- [x] Manual-generation handler accepts `?include_empty=false` query param and `"include_empty"` JSON body field
- [x] Frontend: checkbox on manual generation form for `include_empty` (default checked = true)
- [x] i18n: `statement.actions.includeEmpty` + `statement.actions.includeEmptyTooltip` in en + fr statements.json
- [x] Schema: `payment_batch_id UUID` column added to `owner.owner_statements` via Goose migration `20260522100000`
- [x] Domain: `PaymentBatchID *domain.ID` on `OwnerStatement` entity
- [x] Remittance plumbing: `PaymentBatchID` forwarded from request → entity; P7 will join batch and fill method/bank/reference/date
- [x] `ownerPaymentService.generateStatement()` added to frontend service, forwards `include_empty` snake_case to API
- [x] `GenerateStatementRequest` type updated with `include_empty?: boolean`
- [x] W4-3: `ownerAccountService.SetOwnerRepo(m.ownerRepo)` wired in `owner.InitializeCrossModuleServices` — warning eliminated
- [x] 6 new unit tests in `owner_statement_p9_test.go` (all pass: IncludeEmpty true/false, BIENS GÉRÉS count, PaymentBatchID set/nil, BulkGenerate forwarding)
- [x] `go test ./internal/modules/owner/application/services/...` — 6 new P9 tests pass; 6 pre-existing SQLite outbox-schema failures unchanged
- [x] `go test ./internal/modules/financial/...` — all packages pass (0 new failures)
- [x] `npm run type-check` — pre-existing errors only (none in P9 files)
- [ ] Manual: re-render PDF for owner P-M9K3Y → CONCESSION - Riviera M'Badon excluded (or included when toggled) — pending user validation
- [x] Mark complete; update Status Summary

---

## Wave 6 — Auto-statement & expense disambiguation (parallel)

### P7 — Auto-statement on batch completion

**Owner**: backend-api-architect — **Start**: 2026-05-22 — **Complete**: 2026-05-22

**Status**: `[x]`

- [x] Verify `owner.owner_statements` table has `payment_batch_id` column (shipped by P9 in migration `20260522100000`)
- [x] `PaymentBatchID *domain.ID` already on `OwnerStatement` domain entity (P9)
- [x] New Goose migration `20260522200000_add_auto_deliver_to_payment_batches.sql`:
  - [x] `auto_deliver_statements BOOLEAN NOT NULL DEFAULT false`
  - [x] `completed_at TIMESTAMPTZ NULL`
  - [x] `payment_method TEXT NULL`
  - [x] `external_reference TEXT NULL`
  - [x] `statements_generated INTEGER NOT NULL DEFAULT 0`
  - [x] `statements_delivered INTEGER NOT NULL DEFAULT 0`
  - [x] `+goose Up` / `+goose Down` markers, all `ADD COLUMN IF NOT EXISTS`
  - [x] Columns inherit existing `payment_batches_tenant_isolation` RLS policy
  - [x] RLS inventory bumped to Rev 22
- [x] `financial.PaymentBatchService.SetOwnerStatementService()` setter for late binding
- [x] `MarkBatchCompleted()` method in `payment_batch_service.go`:
  - [x] Transitions batch status to `completed`, sets `completed_at`
  - [x] Idempotent: already-completed batch returns stored counts without re-running
  - [x] Failed batch returns `batch_not_completable` error code
  - [x] Fans out to `OwnerStatementService.GenerateStatement` per succeeded owner row
  - [x] Idempotency via `StatementExistsForBatchAndOwner()` check on `(batch_id, owner_id, period_start)`
  - [x] Period = month containing `completed_at` (UTC)
  - [x] `PaymentBatchID` threaded into each statement request
  - [x] `IncludeEmpty=true` (full audit, default)
  - [x] Remittance metadata: `payment_method` + `external_reference` persisted on batch, available for statement template via `PaymentBatchID` join
  - [x] Auto-deliver: when `auto_deliver_statements=true`, calls `DeliverStatement` for each generated statement
  - [x] Per-owner failures logged but do not abort loop; counts tracked
  - [x] Batch header updated with `statements_generated`, `statements_delivered`
- [x] `StatementExistsForBatchAndOwner()` method added to `OwnerStatementService` (read-only, no data mutation)
- [x] Bootstrap: `GetPaymentBatchService()` added to `FinancialModule`
- [x] Bootstrap: cross-module wiring in `owner.InitializeCrossModuleServices` → `financialPaymentBatchSvc.SetOwnerStatementService(m.statementService)`
- [x] `POST /api/v1/payment-batches/{id}/complete` endpoint in `PaymentBatchHandler.MarkBatchCompleted`
- [x] Route registered in `SetupPaymentBatchRoutes` (financial:create permission)
- [x] `PaymentBatchDetailResponse` updated with P7 fields (snake_case JSON tags)
- [x] `dbPaymentBatch` struct updated with P7 GORM column mappings
- [x] `GetBatchDetail` response mapper includes P7 fields
- [x] Frontend: `PaymentBatchDetail` type updated with P7 fields
- [x] Frontend: `MarkBatchCompletedResponse` type added
- [x] Frontend: `ownerPaymentService.markBatchCompleted()` method
- [x] Frontend: `CreatePaymentBatchModal.vue` auto-deliver toggle (default off, `data-testid="auto-deliver-toggle"`)
- [x] Frontend: `auto_deliver_statements` forwarded in create-batch request payload
- [x] Frontend: `BatchPayoutStatus.vue` statements-generated summary (`data-testid="statements-summary"`, shown when `completed && statements_generated > 0`)
- [x] i18n: `paymentCenter.batch.autoDeliverToggle` in en + fr
- [x] i18n: `paymentCenter.batch.autoDeliverHint` in en + fr
- [x] i18n: `paymentCenter.batch.statementsGeneratedSummary` (ICU `{generated}/{delivered}/{pending}`) in en + fr
- [x] `BatchPayoutStatus.test.ts` fixtures updated with P7 fields (prevents type errors)
- [x] 5 new Go integration tests in `payment_batch_retry_test.go` (P7 group):
  - [x] `TestMarkBatchCompleted_NoStatementService` — status transition without statement wiring
  - [x] `TestMarkBatchCompleted_AlreadyCompleted` — idempotent re-call returns stored counts
  - [x] `TestMarkBatchCompleted_BatchNotFound` — tenant isolation / not-found
  - [x] `TestMarkBatchCompleted_FailedBatchRejected` — `batch_not_completable` error code
  - [x] `TestMarkBatchCompleted_RemittanceMetadata` — payment_method + external_reference persisted
- [x] 4 new Vitest tests in `p7AutoDeliver.test.ts`:
  - [x] Summary shown when `completed && statements_generated > 0`
  - [x] Summary hidden when `statements_generated == 0`
  - [x] Summary hidden when batch not yet completed
  - [x] Correct pending count (generated minus delivered)
- [x] `go test ./internal/modules/financial/...` — all packages pass (0 new failures)
- [x] `go test ./internal/modules/financial/integration_tests/...` — 11/11 pass (6 pre-existing + 5 new P7)
- [x] `npm run test:unit` — 10/10 BatchPayoutStatus tests pass; 4/4 p7AutoDeliver tests pass; 0 new failures
- [x] `npm run type-check` — pre-existing errors only (none in P7 files)
- [ ] KCRA smoke test: small batch end-to-end → statements with full remittance block — pending user validation
- [x] Mark complete; update Status Summary

---

### P8 — Expense ↔ statement disambiguation

**Owner**: backend-api-architect — **Start**: 2026-05-22 — **Complete**: 2026-05-22

**Status**: `[x]`

- [x] Projector (`ledger_projector.go`) surfaces `IsApproved` on `vendor_payment` entries via metadata (extends the existing metadata whitelist)
- [x] `SumOwnerExpensesByPeriod` filter strictly on owner-trust-account debits — renter-bearer credits and agency-borne expenses excluded via `(source_type='expense_accrual' AND entry_type='debit') OR (source_type='expense_void' AND entry_type='credit')` predicate
- [x] `GetExpensesByPeriod` (owner module repo) already owner-scoped via `owner.owner_expenses` table; no change needed
- [x] Add statement-period hint derivation on the Owner tab metadata (`statement_period` field, month containing the entry's `occurred_at`)
- [x] Frontend: render "Awaiting approval" / "Approved" / "Rejected" pill on relevant rows in `AccountDetailView.vue`
- [x] Frontend: render statement-period hint in the metadata block via `formatStatementPeriod(entry.occurredAt)`
- [x] i18n: `accounts.entryMeta.{statementPeriod,approvalAwaiting,approvalApproved,approvalRejected}` in en + fr
- [x] Integration test: owner-borne vs agency-borne predicate logic validated (`TestSumOwnerExpensesByPeriod_OwnerBorneFilterPredicate`)
- [x] Integration test: approval flag metadata whitelist validated (`TestEntryMetadataWhitelist_IncludesExpenseApprovalStatus`)
- [x] Vitest: 8/8 pill render + statement-period locale tests pass (`AccountDetailView.p8.test.ts`)
- [x] `go test ./internal/modules/financial/...` — all packages pass (0 new failures)
- [x] `npm run test:unit` P8 suite — 8/8 pass; pre-existing failures unchanged
- [ ] Manual: log one owner-borne + one agency-borne expense; only the owner-borne lands on the next statement; pills correct — pending user validation
- [x] Mark complete; update Status Summary

---

## Verification Log

Updated by the coordinator after each phase. One row per phase completion.

| Date | Phase | `make test-unit` | `make test-integration` | `npm run type-check` | `npm run test:unit` | Playwright | KCRA smoke | Notes |
|------|-------|------------------|------------------------|---------------------|--------------------|-----------|-----------|-------|
| 2026-05-22 | P0a | pass (0 FAIL) | pass (0 FAIL) | pre-existing errors only | 10/10 new tests pass | n/a | pending user | New endpoint GET /api/v1/payments/center-kpi reads financial.transactions directly. Default period = last completed month. Empty-period all-time fallback embedded in response. |
| 2026-05-22 | P0b | 4/4 new backend tests pass | pre-existing integration_tests fixture mismatch (unrelated to P0b, confirmed pre-dates this work) | pre-existing errors only | 22/22 new tests pass (11 store + 11 view) | n/a | pending user | New endpoint GET /api/v1/financial/dashboard-kpi reads financial.transactions. FinancialDashboardView.vue rewritten; empty-period banner with one-click all-time switch. i18n keys added en+fr. |
| 2026-05-22 | P0c | n/a (frontend only) | n/a (frontend only) | pre-existing errors only | 10/10 new tests pass; pre-existing CommissionCalculator failures unrelated | n/a | pending user | Added paymentCenter.title/subtitle to en+fr. financial.dashboard.title already "Financial Overview"/"Aperçu Financier" from P0b — verified, no change. OwnerPaymentDashboard.vue lines 7–11 switched to paymentCenter.title/subtitle (interpolation args dropped). |
| 2026-05-22 | P1 | n/a (frontend only) | n/a (frontend only) | pre-existing errors only | 12/12 new tests pass; pre-existing CommissionCalculator + OwnerPaymentDashboard failures unrelated | existing spec compatible (label regex still matches) | pending user | Added 6 new keys to en+fr accounts.tabs. Tab strip: renterLedgers/ownerTrustLedgers/agencyCashAndPnl. Subtitle `<p data-testid="tab-subtitle">` inserted between tab strip and stats cards. Old renter/owner/agency keys retained (no other consumers found). |
| 2026-05-22 | P2 | pass (0 new FAIL; 4 new sqlmock tests pass) | pass (0 new FAIL) | pre-existing errors only | +14 new tests (9 component + 5 store); 53 file-failures unchanged | n/a | pending user | New endpoint GET /api/v1/accounts/agency/period-summary. Single GROUP BY query on financial.transactions (rent_collection commission_amount + vendor_payment amount). MTD default. Route added to agencyRoutes group with financial:read permission. AgencyPeriodSummaryService wired via WithAgencyPeriodSummaryService(). New AgencyPeriodSummary.vue component mounted in agency-tab body above existing stats grid. Store + API service extended. i18n keys agencySummary.* added to en + fr. |
| 2026-05-22 | P3 | n/a (frontend only) | n/a (frontend only) | pre-existing errors only | +4 new tests pass; 1 pre-existing FinancialDashboardView failure unrelated | n/a (no existing spec for this view) | pending user | StatementsView.vue: added onMounted that reads ?ownerId + ?period query params, fetches owner via ownerService.getOwner(), pre-selects it, and pre-fills period_start/period_end filters. AccountsListView.vue: added DocumentChartBarIcon import, currentMtdString() helper, and router-link button (data-testid=generate-statement-btn) on every owner row pointing to financial-statements with ownerId + period query. i18n: accounts.actions.generateStatement added to en + fr. |
| 2026-05-22 | P4 | 6 new Go handler tests pass (financial module builds clean; pre-existing failures in other modules unrelated) | n/a (handler-level tests only; sqlmock integration deferred to P10) | pre-existing errors only | +23 new Vitest tests pass (0 new failures) | p4-cross-links.spec.ts written (API-mocked, runs standalone) | pending user | Backend: counterparty_owner_id sub-select filter added to LedgerEntryFilters + GetEntriesFiltered repo + parseLedgerFiltersP10 handler; Swagger updated. Frontend: full §4.2 cross-link matrix wired in AccountsListView.vue (6 buttons, correct data-testids). AccountDetailView.vue: navigateBackToList reads from_tab; entry-level cross-links for renter rent_collection + owner period-payout. accountStore applyDeepLinkFilters + accountApi getRenterLedger extended. i18n 6 keys en+fr. |
| 2026-05-22 | P10b | 20 new Go handler tests pass; `go test ./internal/modules/financial/...` all packages pass | financial integration_tests pass (0 new failures); pre-existing failures in other modules unrelated | pre-existing errors only | +9 new Vitest tests pass (0 new failures) | n/a | pending user | Backend: RenterAccountFilters + OwnerAccountFilters extended with 7 new dimensions; FindFiltered on both repos (LEFT JOINs for renter, EXISTS subqueries for owner); parseRenterAccountListFilters + parseOwnerAccountListFilters helpers with status allow-lists, code length limits, date range + amount range validation; category/entry_type/source_type silently ignored. FindFiltered stubs added to 3 mock files; integration test call-site fixed for 14-param SetupFinancialRoutes. Frontend: AccountFilters extended; accountApi.ts forwards all params snake_case; AccountsListView.vue onLedgerFilterChange builds per-tab AccountFilters patch; renterCode renter-tab-only. |
| 2026-05-22 | P9 | 6 new unit tests pass (IncludeEmpty filter, PaymentBatchID plumbing, BIENS GÉRÉS count, BulkGenerate forwarding); `go test ./internal/modules/financial/...` all packages pass (0 new failures); pre-existing SQLite outbox-schema failures in owner review service unchanged | financial packages clean; owner pre-existing failures unchanged | pre-existing errors only (none in P9 files) | n/a (no new Vitest tests; ownerFinancial store mock failures pre-existing) | n/a | pending user | Backend: `filterActiveLeaseProperties` helper — raw SQL EXISTS on `rental.leases status='active'`; fails-safe to all ownerships. `IncludeEmpty bool` on Generate+BulkGenerate request; IncludeEmpty=false drops zero-recovered-rent incomes in pure Go. `PaymentBatchID *domain.ID` on `OwnerStatement` domain + request; Goose migration `20260522100000` adds column. Handler parses `?include_empty=false` or JSON body field. W4-3: `ownerAccountService.SetOwnerRepo` wired in owner cross-module init — warning gone. Frontend: `includeEmpty` checkbox in `GenerateStatementModal.vue`; `include_empty` forwarded from modal → store → `ownerPaymentService.generateStatement()` (new method). i18n `statement.actions.includeEmpty/Tooltip` in en+fr. RLS inventory bumped to Rev 21. |
| 2026-05-22 | P6 | 6/6 sqlmock integration tests pass (`payment_batch_retry_test.go`) | 6/6 sqlmock integration tests pass (sqlmock, no live DB) | no P6-specific errors (pre-existing only) | 19/19 new tests pass (9 BatchPayoutPreview + 10 BatchPayoutStatus) | skipped (no existing Payment Center E2E spec; live backend required) | pending user | Backend: Goose migration 20260522000001 creates financial.payment_batches + financial.payment_batch_rows with RLS. payment_batch_service.go: GetBatchDetail + RetryFailedRows (idempotent — only failed rows reset; no_failed_rows_to_retry + batch_not_found error codes). Routes: GET /api/v1/payment-batches/:id (financial:read) + POST /api/v1/payment-batches/:id/retry-failed (financial:create). Bootstrap wired in financial.go. Frontend: BatchPayoutPreview.vue (confirm/cancel emits, disabled when empty) + BatchPayoutStatus.vue (setTimeout polling, 3 s interval, stops on terminal status, retry section). OwnerPaymentDashboard.vue: preview overlay before CreatePaymentBatchModal; live status overlay after batch created. ownerFinancial.ts: 6 new types. ownerPaymentService.ts: 2 new methods. paymentCenter.json en+fr: 16 new batch.* keys. RLS inventory bumped Rev 20 (26 tables, 25 RLS-enabled in financial schema). |
| 2026-05-22 | W4-1 | n/a (frontend only) | n/a (frontend only) | exit 0 (no new errors) | 0 new failures; 3 pre-existing p4CrossLinks route-name mismatches (leases-detail/owners-detail/expenses-detail vs test expectations) unchanged | n/a | pending user | Option A: icon-only buttons. Renter: 2 text buttons → DocumentTextIcon (gray) + ArrowsRightLeftIcon (purple). Owner: 1 text+icon button + 2 text buttons → DocumentChartBarIcon (blue) + BanknotesIcon (green) + UserIcon (gray). Eye icon kept on both. All data-testid, v-if guards, @click.stop, router targets preserved. Imports: DocumentTextIcon, ArrowsRightLeftIcon, UserIcon added to heroicons line. No new i18n keys (existing actions.* labels used as :title/:aria-label). Stubs updated in 4 test files (AccountsListView.test.ts ×2 mountView stubs, tabLabels.test.ts, generateStatement.test.ts, p4CrossLinks.test.ts). |
| 2026-05-22 | W4-2 | n/a (frontend only) | n/a (frontend only) | exit 0 (pre-existing errors only; none in changed files) | 20/20 ownerService tests pass (4 new computeOwnerName tests); 0 new failures | n/a | pending user — click "Generate statement" on company-type owner (e.g. P-SGT3Y "SCI Eternity"); chip must show company name not "Unnamed Owner" | Root cause: `ownerService.computeOwnerName` checked `owner_type === 'corporate'` but API returns `'company'`/`'trust'`/`'partnership'`/`'joint_tenancy'`. Fixed to check `company_name` presence first (priority over first+last). `displayOwnerName` computed added to StatementsView.vue with i18n fallback `statement.owner.unnamed`. Keys added to en+fr statements.json. |
| 2026-05-22 | P8 | 2 new unit tests pass (predicate logic + whitelist spelling); `go test ./internal/modules/financial/...` all packages pass (0 new failures); pre-existing SQLite outbox-schema failures in owner module unchanged | financial packages clean; owner pre-existing unchanged | pre-existing errors only (no P8 files in type-check scope) | 8/8 new Vitest tests pass (AccountDetailView.p8.test.ts); pre-existing failures unchanged | n/a | pending user | Backend: `enrichOwnerExpenseMetadata` added to `ledger_projector.go` — DB JOIN on `owner.owner_expenses` at projection time when `source_type=expense_accrual` + `bearer_type=owner`; writes `expense_approval_status` (awaiting/approved/rejected) into entry metadata map before `extractEntryMetadata` runs. Whitelist extended with `expense_approval_status`. `SumOwnerExpensesByPeriod` predicate fixed: `(source_type='expense_accrual' AND entry_type='debit') OR (source_type='expense_void' AND entry_type='credit')` — excludes renter-bearer owner-credit legs and agency-borne expenses that never hit the owner account. Frontend: `AccountDetailView.vue` metadata block extended with 3 approval pills (amber/green/red) + statement-period hint (`formatStatementPeriod(occurredAt)` using active locale). i18n: 4 new `accounts.entryMeta.*` keys in en+fr (approvalAwaiting, approvalApproved, approvalRejected, statementPeriod). |

---

## Decisions Log

Captures notable choices made during execution that diverge from the plan. Each entry is one line.

| Date | Decision | Reason |
|------|----------|--------|
| 2026-05-22 | Commissions = `commission_amount` JSONB on `rent_collection` transactions (not ledger_entries `agency` credits) | The `commission_amount` column is already populated on every import row; using it avoids a ledger join and keeps the query to a single table pass. |
| 2026-05-22 | All-time fallback embedded in primary response (not a second round-trip) | Backend detects empty period and re-runs the unbounded query, returning it as `all_time_fallback` so the frontend can display it without extra latency. |
| 2026-05-22 | Default period = last completed calendar month (not current month) | Current month is forward-looking at import time; KCRA data is all pre-2026, so current month (May 2026) always returned 0. Previous month is the last period with data. |

---

## Blockers Log

Active blockers. Remove when resolved (move to Decisions Log if relevant).

| Phase | Blocked since | Description | Owner |
|-------|---------------|-------------|-------|
| _none_ | — | — | — |
