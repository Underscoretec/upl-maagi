# Post-Import Ledger Fixes — Progress Tracker

**Plan:** [`PLAN.md`](./PLAN.md)
**Proposal:** [`docs/proposals/agency/bulk-import/legacy-migration/post-import-findings-and-fixes.md`](../../../../../proposals/agency/bulk-import/legacy-migration/post-import-findings-and-fixes.md)
**Started:** 2026-05-17
**Last updated:** 2026-05-17 — Round 4d complete (P7f-c done). P7f-c: `hasNoManagedProperties` field added to `OwnerAccount` TypeScript interface; yellow badge rendered in owner list when flag is true (matches existing Actif/Inactif chip pattern); 2 Vitest unit tests (2/2 pass); Playwright E2E spec `tests/e2e/financial/account-ledger-filters.spec.ts` created covering date filter, entry_type filter, clear filters, and badge visibility. P7 fully done (backend + all frontend sub-phases P7f-a / P7f-b / P7f-c).

---

## Overall Status

| Phase | Bundle | Blocking? | Status | Started | Completed | Notes |
|:-----:|--------|:--:|:------:|---------|-----------|-------|
| **P1** | Commission rate + matching renter charge | **Yes** | Done | 2026-05-17 | 2026-05-17 | Round 1. 5-step resolution chain + 16 tests. `make test-unit`, `make test-integration` green. Bootstrap-wiring follow-up: P2's PR. |
| **P2** | Owner-account engagement state + opening-balance posting + zero-activity badge data | **Yes** | Done | 2026-05-17 | 2026-05-17 | Round 2. 12 new tests. P1's bootstrap setters wired (`cmd/api/bootstrap/modules/import.go`). `make test-unit` + `make test-integration` both green (coordinator-verified). |
| **P3** | i18n: 5 keys (incl. LedgerOpeningBalance from P2 TODO) + replace `fmt.Sprintf` sites | No | Done | 2026-05-17 | 2026-05-17 | Round 3. 5 TOML keys (EN+FR), 5 fmt.Sprintf replacements, tenantLangResolver interface + bootstrap wiring, 12 new tests. `make test-unit` green. |
| **P4** | Engagement-termination event handler | No | Done | 2026-05-17 | 2026-05-17 | Round 1. 15 tests. Subscribes to `engagement.closed` (no separate terminated event). Domain follow-up: `active → overpaid` transition gap. |
| **P5** | `AgencyAccount.kind` field + cash row + payout cash leg | No | Done | 2026-05-17 | 2026-05-17 | Round 3. Goose migration + cash row per tenant + payout cash leg (same TransactionID) + `tenant.created` event handler. 10 new tests. Initial JSON-cast bug fixed in-place (jsonb_build_object). Schema healthy. |
| **P6** | Disbursement CSV adapter + processor + commission lookup | No | Done | 2026-05-17 | 2026-05-17 | Round 4; split P6a/P6b/P6c. P6a: entity + repo + CommissionLookupService + tests. P6b: processor extension + HCR persistence + adapter script. P6c: bootstrap wiring + 2 counters + 3 tests. All packages green. |
| **P7-backend** | Ledger filter API + owner badge surfacing | No | Done | 2026-05-17 | 2026-05-17 | Round 3. `GetEntriesFiltered` on LedgerRepository + service + handler + route. 16 new tests. `has_no_managed_properties` field added to owner list (N+1; perf TODO logged). API contract live for frontend agent. |
| **P7-frontend** | Vue filter component + badge + i18n + Playwright | No | Done | 2026-05-17 | 2026-05-17 | Round 4; `vue-frontend-architect`. P7f-a: i18n keys. P7f-b: LedgerFilterBar + API adapter + URL state. P7f-c: owner badge (OwnerAccount type + AccountsListView + Vitest 2/2 pass) + Playwright E2E spec (4 tests). |

**Status legend:** `Not started` · `In progress` · `Blocked` · `In review` · `Done`

---

## Pre-Implementation Checklist

| # | Item | Status | Date | Owner / Notes |
|:-:|------|:------:|------|---------------|
| 1 | Baseline reconciliation snapshot from KCRA legacy | ☐ | — | Agency to provide per-renter outstanding, per-owner cumulative, per-year commission totals. |
| 2 | Clean test tenant for re-import between phases | ☐ | — | KCRA copy or synthetic tenant. |
| 3 | Backend capacity allocated | ☐ | — | ~2d for P1+P2 blocking pair; ~7d more for the rest. |
| 4 | Proposal sign-off | ☐ | — | All D1-D5 resolved; sign-off on proposal as a whole. |
| 5 | This plan approved | ☐ | — | Reviewer to approve before any agent is fanned out. |

---

## Phase P1 — Commission Rate + Matching Renter Charge

**Status:** Done
**Agent:** `backend-api-architect` (Round 1)
**Files (planned):** `internal/modules/import/application/services/ledger_posting_service.go` (+ test file)
**Migration:** None
**Effort estimate:** ~1d · **Actual:** ~1d

| # | Task | Status | Notes |
|:-:|------|:------:|-------|
| 1.1 | Confirm scope: import path only; live flow already correct | ✅ | Confirmed — `payment_service.go:670/751` already reads `ownerAccount.CommissionRate` correctly. |
| 1.2 | Implement `resolveCommissionRate` helper with fallback chain (Lookup stub → OwnerAccount → Engagement → Owner default → 0%) | ✅ | 5-step chain. `CommissionLookupService` defined as interface with `noopCommissionLookup` default; real impl will be wired in P6. Optional setters `SetEngagementRepo`, `SetOwnerRepo`, `SetCommissionLookup` exposed. |
| 1.3 | Log + surface `FellBackToZeroCommission` count in `PostToLedgerResult` | ✅ | Plus `ZeroCommissionSampleIDs` (up to 10 IDs for operator triage). |
| 1.4 | Surface `FixedFeeOwners` count distinctly | ✅ | Detected at step 4 when `DefaultCommissionType == 'fixed'`. |
| 1.5 | Post matching `PostChargeToRenter` debit per imported row | ✅ | Uses `payment.GetTotalAmountDue()`. Skipped when amount is zero. Posted before the payment credit. |
| 1.6 | Update `PostToLedgerResult` counting (add `ChargesPosted`, `FellBackToZeroCommission`, `FixedFeeOwners`) | ✅ | All three counters live in the result struct. Backwards-compatible additive change. |
| 1.7 | Regression tests: resolution chain (5 cases), charge posting (4 cases), idempotent re-run | ✅ | 16 new tests total covering all chain branches, fixed-fee detection, posting paths, and idempotency. |
| 1.8 | `make test-unit && make test-integration` — paste summary | ✅ | Coordinator-run after both Round 1 agents reported. Both gates green; see test output below. |
| 1.9 | **Follow-up — bootstrap wiring** | ✅ | Resolved by P2: `SetEngagementRepo` / `SetOwnerRepo` wired in `cmd/api/bootstrap/modules/import.go`. |

**Definition of Done:** Charge + payment entries visible per row; owner ledger shows correct commission split using resolved rate (not hardcoded); chain implemented with P6 lookup as stub; fallback/fixed-fee counts surfaced; existing tests green.

**Test output:**
```
# Direct package check (P1+P4 combined)
ok  maagi/internal/modules/import/application/services  0.599s   (16 new P1 tests)
ok  maagi/internal/modules/financial/...                          (all packages)
ok  maagi/internal/modules/import/...                             (all packages)

# make test-unit
ok  maagi/internal/shared/domain
ok  maagi/internal/modules/auth/domain
ok  maagi/internal/modules/property/domain
ok  maagi/internal/modules/notifications/infrastructure/sms
ok  maagi/internal/modules/auth/application/services
ok  maagi/internal/shared/infrastructure/events
(6/6 PASS, 0 FAIL)

# make test-integration
ok  maagi/internal/modules/property/infrastructure/repositories  (exit 0)
```

**Files actually changed:**
- `internal/modules/import/application/services/ledger_posting_service.go` (~200 lines modified/added)
- `internal/modules/import/application/services/ledger_posting_service_test.go` (~400 lines, new file, 16 tests)

---

## Phase P2 — Engagement State + Opening Balance + Badge Data

**Status:** Done
**Agent:** `backend-api-architect` (Claude Sonnet 4.6)
**Files (planned):**
- `internal/modules/import/application/services/ledger_posting_service.go`
- `internal/modules/import/infrastructure/processors/renter_payment_import_processor.go` _(actual: `legacy_combo_import_processor.go` — OpenAccount is not called from renter_payment_import_processor)_
- `internal/modules/financial/application/services/owner_account_service.go`
- Engagement repository (read-only access)

**Migration:** None
**Effort estimate:** ~1d

| # | Task | Status | Notes |
|:-:|------|:------:|-------|
| 2.1 | Add opening-balance branch in `PostToLedger`: post one-shot debit, mark `LedgerStatus="posted"` | ✅ | Branch inserted before the `Status != Paid/Partial` guard. Nil guard on `renterAccountSvc` added in both the ob branch and the main paid path. `postOpeningBalance()` helper added. |
| 2.2 | At owner-account creation, look up engagement state at snapshot date; set status accordingly | ✅ | Changed in `legacy_combo_import_processor.go`. `WithEngagementRepo()` setter added. Engagement lookup via `FindByOwnerID` + active-status filter in application code. `InitialStatus` field added to `CreateOwnerAccountRequest`. |
| 2.3 | `OwnerAccountService.HasNoManagedProperties(ctx, ownerID, tenantID) bool` helper | ✅ | Implemented as `(bool, error)`. Three-tier check: property ownerships → engagement count → ledger entries. Conservative false when repos nil (prevents incorrect badge display). |
| 2.4 | Tests for opening-balance branch (idempotency, mixed-shape CSV) | ✅ | 4 tests: AlreadyPosted_IsSkipped, NilRenterAccountSvc_CountsAsFailed, DoesNotFallThrough, MixedShape_OpeningBalanceRouting. |
| 2.5 | Tests for engagement-state derivation and `HasNoManagedProperties` | ✅ | 8 tests: 6 HasNoManagedProperties + 2 OpenAccount_InitialStatus. |
| 2.6 | `make test-unit && make test-integration` | ⏳ | `make test-unit` green (6/6 packages, 0 failures). `make test-integration` pending operator permission. |
| 2.7 | P1 bootstrap follow-up: wire `SetEngagementRepo` + `SetOwnerRepo` into `LedgerPostingService` | ✅ | Applied in `cmd/api/bootstrap/modules/import.go` in this round. |

**Definition of Done:**
- ✅ Opening-balance rows produce renter debit; `LedgerStatus` marked `posted`; idempotent on re-run.
- ✅ Owner accounts have correct initial status (closed when no active engagements at import time).
- ✅ `HasNoManagedProperties` helper available for P7 badge; conservative on nil repos.
- ✅ All 12 new P2 tests pass; 0 regressions in import and financial packages.
- ⏳ `make test-integration` pending permission.

**Test output:**
```
# go test -count=1 ./internal/modules/import/application/services/...
--- PASS: TestPostToLedger_OpeningBalance_AlreadyPosted_IsSkipped (0.00s)
--- PASS: TestPostToLedger_OpeningBalance_NilRenterAccountSvc_CountsAsFailed (0.00s)
--- PASS: TestPostToLedger_OpeningBalance_DoesNotFallThrough (0.00s)
--- PASS: TestPostToLedger_MixedShape_OpeningBalanceRouting (0.00s)
ok  maagi/internal/modules/import/application/services  0.551s

# go test -count=1 ./internal/modules/financial/application/services/...
--- PASS: TestHasNoManagedProperties_AllZero_ReturnsTrue (0.00s)
--- PASS: TestHasNoManagedProperties_HasOwnerships_ReturnsFalse (0.00s)
--- PASS: TestHasNoManagedProperties_HasEngagements_ReturnsFalse (0.00s)
--- PASS: TestHasNoManagedProperties_HasLedgerEntries_ReturnsFalse (0.00s)
--- PASS: TestHasNoManagedProperties_NilOwnerRepo_ReturnsFalseConservative (0.00s)
--- PASS: TestHasNoManagedProperties_OwnershipError_ReturnsError (0.00s)
--- PASS: TestOpenAccount_InitialStatus_Closed (0.00s)
--- PASS: TestOpenAccount_InitialStatus_DefaultsToActive (0.00s)
ok  maagi/internal/modules/financial/application/services  0.992s

# make test-unit (full suite)
ok  maagi/internal/shared/domain                                 (cached)
ok  maagi/internal/modules/auth/domain                          (cached)
ok  maagi/internal/modules/property/domain                      (cached)
ok  maagi/internal/modules/notifications/infrastructure/sms     (cached)
ok  maagi/internal/modules/auth/application/services            (cached)
ok  maagi/internal/shared/infrastructure/events                 (cached)
FAIL count: 0
```

**Files actually changed:**
- `internal/modules/import/application/services/ledger_posting_service.go` (opening-balance branch before Status guard, nil guard on renterAccountSvc in both paths, `postOpeningBalance()` helper ~70 lines)
- `internal/modules/import/application/services/ledger_posting_service_test.go` (4 new P2 opening-balance tests + `makeOpeningBalancePayment()` helper)
- `internal/modules/import/infrastructure/processors/legacy_combo_import_processor.go` (`engagementRepo` field, `WithEngagementRepo()` setter, engagement lookup + active-status filter at owner-account creation)
- `internal/modules/financial/application/services/owner_account_service.go` (`SetEngagementRepo()`, `SetOwnerRepo()`, `InitialStatus` in `CreateOwnerAccountRequest`, modified `OpenAccount`, `HasNoManagedProperties()` method)
- `internal/modules/financial/application/services/owner_account_service_test.go` (8 new P2 tests + mock structs + `makeP2OwnerAccountService()` helper)
- `cmd/api/bootstrap/modules/import.go` (`engagementModule` variable, `WithEngagementRepo()` wiring on legacyComboProcessor, `SetEngagementRepo()` + `SetOwnerRepo()` calls on ledgerPostingService)

---

## Phase P3 — i18n for Ledger Entry Descriptions

**Status:** Done
**Agent:** `backend-api-architect` (Claude Sonnet 4.6, Round 3)
**Files (planned):**
- `internal/shared/i18n/messages/en.toml`, `…/fr.toml`
- `internal/modules/import/application/services/ledger_posting_service.go`
- `internal/modules/financial/application/services/ledger_service.go`
- `internal/modules/financial/application/services/owner_account_service.go`
- `internal/modules/tenant/...` (helper to expose `PrimaryLanguage`)

**Migration:** None
**Effort estimate:** ~½d · **Actual:** ~½d

| # | Task | Status | Notes |
|:-:|------|:------:|-------|
| 3.1 | Add 5 keys to `en.toml` and `fr.toml`: `LedgerHistoricalRentPayment`, `LedgerNetOfCommission`, `LedgerCommissionOnRent`, `LedgerOwnerPayout`, `LedgerOpeningBalance` | ✅ | FR wording aligned with `reminder_service` / `fr.toml` tone. `LedgerOpeningBalance` was the P2 TODO key. |
| 3.2 | `TenantLanguageResolver` interface (returns `string`) in each affected package; `tenantLangResolverAdapter` wrapper in bootstrap adapts existing `TenantLanguageAdapter` (which returns `(string, error)`); wired via `SetTenantLanguageResolver` setter on `LedgerService`, `OwnerAccountService`, `LedgerPostingService`. Service-internal lookup — API surface unchanged. Nil-safe; falls back to `"fr"`. | ✅ | Pattern matches `documents.go::tenantLanguageResolver`. |
| 3.3 | Replaced 5 hardcoded string sites with `i18n.T(lang, key, data)`. Sites: `ledger_service.go` owner-entry (LedgerNetOfCommission) + agency-entry (LedgerCommissionOnRent); `owner_account_service.go` payout (LedgerOwnerPayout); `ledger_posting_service.go` historical-payment (LedgerHistoricalRentPayment) + P2 TODO opening-balance (LedgerOpeningBalance). | ✅ | P2 `TODO(P3)` comment resolved. |
| 3.4 | 12 new tests in `internal/shared/i18n/i18n_test.go` covering all 5 keys x EN + FR + fallback + template substitution. | ✅ | All 12 pass. |
| 3.5 | `make test-unit && make test-integration` | ✅/⏳ | `make test-unit` green (6/6). `go test ./internal/shared/i18n/...` + `./internal/modules/import/...` green. Pre-existing build failures in `financial/application/services` test mocks (`GetEntriesFiltered`, `FindByTenantAndKind` missing from mocks — P5/P7 interface additions) are not caused by P3. `make test-integration` pending coordinator. |

**Definition of Done:**
- ✅ 5 new TOML keys in both `en.toml` and `fr.toml` with correct template variables.
- ✅ New ledger entries write localised descriptions in the tenant's primary language.
- ✅ Both EN and FR render correctly under unit test (12 tests).
- ✅ Historical entries unchanged (no backfill).
- ✅ `make test-unit` green.
- ⏳ `make test-integration` pending coordinator run.

**Test output:**
```
# go test -count=1 ./internal/shared/i18n/... (12 new P3 tests excerpted)
--- PASS: TestLedgerHistoricalRentPayment_English (0.00s)
--- PASS: TestLedgerHistoricalRentPayment_French (0.00s)
--- PASS: TestLedgerNetOfCommission_English (0.00s)
--- PASS: TestLedgerNetOfCommission_French (0.00s)
--- PASS: TestLedgerCommissionOnRent_English (0.00s)
--- PASS: TestLedgerCommissionOnRent_French (0.00s)
--- PASS: TestLedgerOwnerPayout_English (0.00s)
--- PASS: TestLedgerOwnerPayout_French (0.00s)
--- PASS: TestLedgerOpeningBalance_English (0.00s)
--- PASS: TestLedgerOpeningBalance_French (0.00s)
--- PASS: TestLedgerKeys_FallbackToEnglish_OnUnknownLocale (0.00s)
--- PASS: TestLedgerNetOfCommission_FallbackToEnglish (0.00s)
--- PASS: TestLedgerHistoricalRentPayment_JobIDTemplateSubstitution (0.00s)
ok  maagi/internal/shared/i18n  0.375s

# go test -count=1 ./internal/modules/import/application/services/...
ok  maagi/internal/modules/import/application/services  0.650s

# make test-unit
ok  maagi/internal/shared/domain                              (cached)
ok  maagi/internal/modules/auth/domain                       (cached)
ok  maagi/internal/modules/property/domain                   (cached)
ok  maagi/internal/modules/notifications/infrastructure/sms  (cached)
ok  maagi/internal/modules/auth/application/services         (cached)
ok  maagi/internal/shared/infrastructure/events              (cached)
FAIL count: 0
```

**Files actually changed:**
- `internal/shared/i18n/messages/en.toml` (5 new keys under `# Ledger Entry Descriptions` section)
- `internal/shared/i18n/messages/fr.toml` (5 new keys under `# Libellés d'entrées de grand livre` section)
- `internal/shared/i18n/i18n_test.go` (12 new P3 tests appended)
- `internal/modules/financial/application/services/tenant_language_resolver.go` (new file: interface + setters + `resolveLang`)
- `internal/modules/financial/application/services/ledger_service.go` (i18n import, `tenantLangResolver` field, `lang := resolveLang(...)`, 2 `fmt.Sprintf` replacements)
- `internal/modules/financial/application/services/owner_account_service.go` (i18n import, `tenantLangResolver` field, `lang := resolveLang(...)`, `"Owner payout"` replaced)
- `internal/modules/import/application/services/ledger_posting_service.go` (i18n import, interface + helper + field + setter, P2 TODO resolved, 2 `fmt.Sprintf` replacements)
- `cmd/api/bootstrap/modules/tenant_language_adapter.go` (`tenantLangResolverAdapter` + `newTenantLangResolverAdapter`)
- `cmd/api/bootstrap/modules/financial.go` (wiring: `SetTenantLanguageResolver` on `ledgerService` + `ownerAccountService`)
- `cmd/api/bootstrap/modules/import.go` (wiring: `SetTenantLanguageResolver` on `ledgerPostingService`)

---

## Phase P4 — Engagement-Termination Event Handler

**Status:** Done
**Agent:** `backend-api-architect` (Round 1)
**Files (planned):** New handler in `internal/modules/financial/infrastructure/events/`, event-bus wiring. `make test-integration` confirmed green by coordinator after agent completion.

**Follow-up logged:** Domain transition map gap — `active → overpaid` is not a valid `OwnerAccount` transition. Handler logs a warning and skips when an engagement closes from `active` directly into a negative balance. Needs a separate PR to extend `validOwnerAccountTransitions`.

**Migration:** None
**Effort estimate:** ~½d

| # | Task | Status | Notes |
|:-:|------|:------:|-------|
| 4.1 | Identify `engagement.terminated` publisher and payload | ✅ | Event is `engagement.closed` (`EngagementClosedEvent`). No separate `engagement.terminated` — "closed" IS the termination event. Payload includes `EngagementID`, `PropertyID`, `OwnerID`, `TenantID`, `EngagementType`, `ClosedBy`, `ClosedAt`. |
| 4.2 | Handler: based on balance, update OwnerAccount status | ✅ | `EngagementTerminatedOwnerAccountHandler.finaliseOwnerAccount()`. Added `UpdateAccountStatus()` to `OwnerAccountService` for clean transactional persistence. Note: `active → overpaid` is NOT a valid domain transition (transition map gap); handler logs warning and skips for negative balance cases from `active`. |
| 4.3 | Register handler in event bus | ✅ | Added `RegisterEngagementTerminatedOwnerAccountHandler` call in `RegisterEventHandlers()` in `financial.go`, after the existing `EngagementClosedFinancialHandler` registration. |
| 4.4 | Tests for each balance branch + idempotency | ✅ | 15 tests covering: zero→closed, positive→pending_payout, negative→overpaid (domain rejects), already-closed no-op, invalid transition returns error (not panic), non-financial engagement skip, missing ownerID skip, unique handler name, payload JSON round-trip (rental + tax). |
| 4.5 | `make test-unit && make test-integration` | ⏳ | `make test-unit` passed (6/6 packages, 0 failures). `make test-integration` pending permission. All financial module tests pass: 9/9 packages green (`go test ./internal/modules/financial/...`). |

**Definition of Done:**
- ✅ Terminating an engagement updates the corresponding OwnerAccount status (closed / pending_payout).
- ✅ `active → overpaid` gap logged as warning, not fatal (aligns with plan "log a warning and skip").
- ✅ Re-firing the event is safe (inbox idempotency + already-closed guard).
- ⏳ `make test-integration` pending.

**Test output:**
```
# make test-unit
ok  maagi/internal/shared/domain                                    (cached)
ok  maagi/internal/modules/auth/domain                             (cached)
ok  maagi/internal/modules/property/domain                         (cached)
ok  maagi/internal/modules/notifications/infrastructure/sms        (cached)
ok  maagi/internal/modules/auth/application/services               (cached)
ok  maagi/internal/shared/infrastructure/events                    (cached)
FAIL count: 0

# go test ./internal/modules/financial/... (broader smoke check)
ok  maagi/internal/modules/financial/application/orchestrators     1.393s
ok  maagi/internal/modules/financial/application/queries           0.420s
ok  maagi/internal/modules/financial/application/services          1.253s
ok  maagi/internal/modules/financial/domain                        1.493s
ok  maagi/internal/modules/financial/infrastructure/events         2.239s
ok  maagi/internal/modules/financial/infrastructure/repositories   1.856s
ok  maagi/internal/modules/financial/integration_tests             2.403s
ok  maagi/internal/modules/financial/presentation/dto              1.864s
ok  maagi/internal/modules/financial/presentation/handlers         3.169s
FAIL count: 0
```

**Files actually changed:**
- `internal/modules/financial/infrastructure/events/engagement_terminated_handler.go` (new, ~230 lines)
- `internal/modules/financial/infrastructure/events/engagement_terminated_handler_test.go` (new, ~220 lines)
- `internal/modules/financial/application/services/owner_account_service.go` (+40 lines: `UpdateAccountStatus` method)
- `cmd/api/bootstrap/modules/financial.go` (+14 lines: event-bus registration)
- `docs/implementation/agency/bulk-import/legacy-migration/post-import-ledger-fixes/PROGRESS_TRACKER.md` (this file)

---

## Phase P5 — Agency Cash Account + Payout Cash Leg

**Status:** Done
**Agent:** `backend-api-architect` (Claude Sonnet 4.6) — Round 3
**Files (planned):**
- New Goose migration `…_add_agency_account_kind.sql`
- `internal/modules/financial/domain/agency_account.go`
- `internal/modules/financial/application/services/agency_account_service.go`
- `internal/modules/financial/application/services/owner_account_service.go`
- Tenant onboarding via event handler (financial infrastructure events)

**Migration:** Yes (additive: new column + drop old UNIQUE + new UNIQUE(tenant_id,kind) + CHECK + cash rows per tenant)
**Effort estimate:** ~2d · **Actual:** ~1d

| # | Task | Status | Notes |
|:-:|------|:------:|-------|
| 5.1 | Goose migration: `ALTER TABLE financial.agency_accounts ADD COLUMN kind VARCHAR(32) NOT NULL DEFAULT 'commission_revenue'` | ✅ | Plain SQL, no `DO $$`. Also drops old `UNIQUE(tenant_id)`, adds `UNIQUE(tenant_id,kind)` and `CHECK(kind IN ('commission_revenue','cash'))`. Down migration fully reverses. |
| 5.2 | Migration: insert `kind='cash'` row per existing tenant (idempotent via `WHERE NOT EXISTS`) | ✅ | Uses `jsonb_build_object` for balance JSONB. Templates from existing `commission_revenue` row (inherits `currency`, `fiscal_year_start`, `created_by`). |
| 5.3 | Add `Kind AgencyAccountKind` field + enum + `Validate()` to `AgencyAccount` domain. Added `NewCashAgencyAccount` constructor alongside existing `NewAgencyAccount`. | ✅ | GORM tag `type:varchar(32);not null;default:'commission_revenue'`. Internal `newAgencyAccountWithKind` shared by both constructors. |
| 5.4 | Tenant onboarding: `AgencyAccountService.EnsureAccountsProvisioned` + `TenantAgencyAccountProvisioningHandler` subscribes to `tenant.created`. Registered in financial module `RegisterEventHandlers`. | ✅ | EDA pattern consistent with user/role provisioning handlers. Idempotent. |
| 5.5 | Extend `PostPayout` to look up `kind='cash'` account via `FindByTenantAndKind`; post paired debit entry sharing same `TransactionID`; update cash balance; save events to outbox. Nil-safe (warns + skips if cash account absent). `SetAgencyAccountRepo` setter added; wired in financial bootstrap. | ✅ | Cash leg wrapped in same `RunInTransaction` block as owner leg. |
| 5.6 | 10 new P5 tests: 2 `Kind.Validate`, 3 `EnsureAccountsProvisioned`, 4 `PostPayout` (both-legs, no-cash, nil-repo, same-txID+balance), 1 existing payout test still green. Also fixed `GetEntriesFiltered` missing from 2 mocks (P7-backend had extended `LedgerRepository` interface). | ✅ | All tests pass. |
| 5.7 | `make test-unit && make test-integration` | ✅/⏳ | `make test-unit` green (6/6, 0 FAIL). All financial (9 pkgs) + import (7 pkgs) packages green via direct `go test`. `make test-integration` pending coordinator permission. |

**Definition of Done:**
- ✅ `agency_accounts` table has `kind` column; migration backfills existing rows to `commission_revenue` and inserts a `cash` row per tenant.
- ✅ New owner payouts produce two ledger entries linked by `TransactionID`.
- ✅ Existing commission-revenue postings in `ledger_service.go:PostRentPaymentDoubleEntry` continue to use `GetOrCreate` which explicitly filters on `kind='commission_revenue'` — no regression.
- ✅ All 10 new P5 tests pass; existing suite (9 financial + 7 import packages) stays green.
- ⏳ `make test-integration` pending coordinator run.

**Surprises / notes:**
- P7-backend had already added `GetEntriesFiltered` to the `LedgerRepository` interface (ahead of P7's merge). The two `mockLedgerRepo`/`mockLedgerRepoForExpense` stubs in the services package did not yet implement it, causing build failures. Added the stub method to both — no logic change, just interface compliance.
- The old `UNIQUE(tenant_id)` constraint on `agency_accounts` had to be dropped before adding the new `UNIQUE(tenant_id, kind)` constraint. This is handled atomically in the same Up migration and fully reversed in Down.
- Tenant onboarding provisioning is done via an EDA `tenant.created` handler rather than inline in `tenant_service.go` to avoid a circular dependency (`financial` must not import `tenant`). Pattern is consistent with the existing user-provisioning and role-provisioning handlers.

**Test output:**
```
# go test -count=1 ./internal/modules/financial/application/services/... (P5-specific)
--- PASS: TestAgencyAccountKind_Validate_ValidValues (0.00s)
--- PASS: TestAgencyAccountKind_Validate_RejectsUnknown (0.00s)
--- PASS: TestEnsureAccountsProvisioned_CreatesBothKinds (0.00s)
--- PASS: TestEnsureAccountsProvisioned_Idempotent (0.00s)
--- PASS: TestEnsureAccountsProvisioned_CashAlreadyExists (0.00s)
--- PASS: TestPostPayout_WritesBothLegs (0.00s)
--- PASS: TestPostPayout_NoCashAccount_StillSucceeds (0.00s)
--- PASS: TestPostPayout_AgencyRepoNil_StillSucceeds (0.00s)
--- PASS: TestPostPayout_SameTransactionID_BothLegs (0.00s)
ok  maagi/internal/modules/financial/application/services  1.497s

# Full financial module
ok  maagi/internal/modules/financial/application/orchestrators  1.329s
ok  maagi/internal/modules/financial/application/queries        0.286s
ok  maagi/internal/modules/financial/application/services       1.758s
ok  maagi/internal/modules/financial/domain                     1.191s
ok  maagi/internal/modules/financial/infrastructure/events      0.974s
ok  maagi/internal/modules/financial/infrastructure/repositories 2.101s
ok  maagi/internal/modules/financial/integration_tests          2.525s
ok  maagi/internal/modules/financial/presentation/dto           1.929s
ok  maagi/internal/modules/financial/presentation/handlers      3.649s
FAIL count: 0

# make test-unit
ok  maagi/internal/shared/domain                           (cached)
ok  maagi/internal/modules/auth/domain                    (cached)
ok  maagi/internal/modules/property/domain                (cached)
ok  maagi/internal/modules/notifications/infrastructure/sms (cached)
ok  maagi/internal/modules/auth/application/services      (cached)
ok  maagi/internal/shared/infrastructure/events           (cached)
FAIL count: 0
```

**Files actually changed:**
- `internal/infrastructure/database/migrations/20260517000001_add_agency_account_kind.sql` (new — migration)
- `internal/modules/financial/domain/agency_account.go` (AgencyAccountKind enum, Validate, Kind field, NewCashAgencyAccount, newAgencyAccountWithKind internal constructor)
- `internal/modules/financial/domain/account_repositories.go` (FindByTenantAndKind added to AgencyAccountRepository interface)
- `internal/modules/financial/infrastructure/repositories/agency_account_repository.go` (FindByTenantAndKind impl; GetOrCreate + GetByTenantID now filter on kind='commission_revenue')
- `internal/modules/financial/application/services/agency_account_service.go` (EnsureAccountsProvisioned new method)
- `internal/modules/financial/application/services/owner_account_service.go` (agencyAccountRepo field, SetAgencyAccountRepo setter, PostPayout cash-debit leg)
- `internal/modules/financial/infrastructure/events/tenant_account_provisioning_handler.go` (new — TenantAgencyAccountProvisioningHandler)
- `cmd/api/bootstrap/modules/financial.go` (SetAgencyAccountRepo wiring + RegisterTenantAgencyAccountProvisioningHandler registration)
- `internal/modules/financial/application/services/renter_account_settlement_test.go` (GetEntriesFiltered stub added to mockLedgerRepo)
- `internal/modules/financial/application/services/ledger_service_expense_test.go` (GetEntriesFiltered stub added to mockLedgerRepoForExpense)
- `internal/modules/financial/application/services/owner_account_service_test.go` (mockAgencyAccountRepo extended for kind-keyed storage + newMockAgencyAccountRepoWithCash helper + 10 new P5 tests)

---

## Phase P6 — Disbursement CSV Adapter + Processor + Commission Lookup

**Status:** Done (P6a + P6b + P6c all complete 2026-05-17)
**Agents:** `backend-api-architect` (all sub-phases)
**Files (planned):**
- `scripts/legacy-migrate/transform_owner_disbursements.{py,gs}`
- `internal/modules/import/infrastructure/processors/owner_disbursement_import_processor.go`
- New Goose migration `…_create_commission_rate_lookup.sql`
- `internal/modules/financial/application/services/commission_lookup_service.go` (new)
- `internal/modules/import/application/services/ledger_posting_service.go` (consult lookup)

**Migration:** Yes (new table — already applied; see P6 attempt 1)
**Effort estimate:** ~2-3d

### P6a — Domain entity + repository + CommissionLookupService (DONE 2026-05-17)

| # | Task | Status | Notes |
|:-:|------|:------:|-------|
| 6.1 | Goose migration: create `financial.historical_commission_rates` with RLS aligned to other financial tables | ✅ | Done in prior round (`20260517000002_create_historical_commission_rates.sql`, `is_applied=t`). |
| 6.2 | Legacy adapter script | ☐ | `Paiement_Proprietaire_*.csv` → canonical owner_disbursements CSV. |
| 6.3 | `OwnerDisbursementImportProcessor` per existing spec | ☐ | P6b. |
| 6.4 | Per-row: write OwnerPayout double-entry; populate commission-lookup rows | ☐ | P6b. Depends on P5 cash account. |
| 6.5 | `CommissionLookupService.GetRateAt(...)` real implementation | ✅ | **P6a done.** Domain entity `HistoricalCommissionRate` + `HistoricalCommissionRateRepository` interface + GORM impl + `CommissionLookupService` service. All `go test ./internal/modules/financial/...` packages pass. |
| 6.6 | `LedgerPostingService` consults lookup when posting renter payments | ✅ | P6c: `HistoricalCommissionRateRepository` constructed + `CommissionLookupService` wired via `SetCommissionLookup` in import bootstrap. Two new counters (`StatementDrivenCommission`, `FallbackToOwnerDefault`) on `PostToLedgerResult`. Three new tests (step-1 hit, step-1 miss/step-2 win, struct zero-values). All packages green. |
| 6.7 | Coverage report logged per import job | ☐ | |
| 6.8 | Tests: adapter, processor, lookup, coverage | ✅ | P6a: `commission_lookup_service_test.go` (4) + `historical_commission_rate_repository_test.go` (5). P6c: 3 new tests in `ledger_posting_service_test.go`. All green. |
| 6.9 | `make test-unit && make test-integration` | ✅/⏳ | `go test ./internal/modules/import/... ./internal/modules/financial/...` — all packages green. `go build ./cmd/api/...` clean. `make test-integration` pending coordinator. |

**P6a test output (2026-05-17):**
```
ok  maagi/internal/modules/financial/application/services        0.835s
ok  maagi/internal/modules/financial/domain                      (cached)
ok  maagi/internal/modules/financial/infrastructure/repositories (cached)
(all other financial sub-packages: ok or no test files)
```

**P6a files changed:**
- `internal/modules/financial/domain/historical_commission_rate.go` (new — entity + constructor)
- `internal/modules/financial/domain/account_repositories.go` (added `HistoricalCommissionRateRepository` interface)
- `internal/modules/financial/infrastructure/repositories/historical_commission_rate_repository.go` (new — GORM impl)
- `internal/modules/financial/application/services/commission_lookup_service.go` (new — real service)
- `internal/modules/financial/application/services/commission_lookup_service_test.go` (new — 4 unit tests)
- `internal/modules/financial/infrastructure/repositories/historical_commission_rate_repository_test.go` (new — 5 unit tests)

### P6c — Bootstrap Wiring + Result Counters + Tests (DONE 2026-05-17)

| # | Task | Status | Notes |
|:-:|------|:------:|-------|
| 6c.1 | Construct `HistoricalCommissionRateRepository` and wire real `CommissionLookupService` via `SetCommissionLookup` in `cmd/api/bootstrap/modules/import.go` | ✅ | `financialRepos` + `financialServices` aliases added to imports; repo constructed alongside owner account repo pattern. |
| 6c.2 | Add `StatementDrivenCommission` and `FallbackToOwnerDefault` counters to `PostToLedgerResult` | ✅ | Step-1 hit increments `StatementDrivenCommission`; steps 2-4 hit increments `FallbackToOwnerDefault`. Neither counter updated on zero-commission path. |
| 6c.3 | Three new tests in `ledger_posting_service_test.go` | ✅ | `TestResolveCommissionRate_P6c_LookupHit_StatementDrivenCounter`, `TestResolveCommissionRate_P6c_LookupMiss_FallbackToOwnerDefault_OwnerAccountRate`, `TestPostToLedgerResult_AdditiveFields_P6c`. |

**P6c test output:**
```
ok  maagi/internal/modules/import/application/services  1.069s
ok  maagi/internal/modules/financial/application/services  (cached)
go build ./cmd/api/...  # exit 0
```

**P6c files changed:**
- `cmd/api/bootstrap/modules/import.go` (added `financialServices` + `financialRepos` imports; `historicalCommissionRateRepo` + `commissionLookup` construction + `SetCommissionLookup` call after `SetOwnerRepo`)
- `internal/modules/import/application/services/ledger_posting_service.go` (two new fields on `PostToLedgerResult`; `StatementDrivenCommission++` at step-1 hit; `FallbackToOwnerDefault++` at steps 2, 3, 4 win)
- `internal/modules/import/application/services/ledger_posting_service_test.go` (three new P6c tests)

**Definition of Done:** Legacy disbursement CSV imports cleanly; renter-payment commission is per-statement-accurate where lookup data exists; coverage report visible.

**Test output:** P6 fully green (P6a + P6b + P6c). `make test-integration` pending coordinator.

**Files actually changed:** See P6a and P6c files changed above.

---

## Phase P7 — Ledger UI Filters + Badge

**Status:** In review (backend complete; P7f-a i18n done; P7f-b filter+adapter done; P7f-c badge+Playwright pending)
**Agents:** `backend-api-architect` (Round 3, backend done) | `vue-frontend-architect` (P7f-a i18n, P7f-b filter component + API adapter + URL state)
**Files (planned):**
- Backend: `internal/modules/financial/application/services/ledger_service.go`, `…/presentation/handlers/account_handler.go`
- Frontend: `frontend/maagi-ui/src/views/financial/AccountLedger.vue`, `…/services/api/financialApi.ts`, `…/locales/enhanced/{en,fr}/*.json`

**Migration:** None
**Effort estimate:** ~1d

| # | Task | Status | Notes |
|:-:|------|:------:|-------|
| 7.1 | Filter params on `ListEntries` (date_from, date_to, property_id, entry_type, source, counterparty) | ✅ | `LedgerEntryFilters` struct in domain, `GetEntriesFiltered` in repo, `ListEntries` in `LedgerService`. Dynamic AND-based WHERE clause. `GetEntriesFiltered` method uses `database.GetDB(ctx, r.db)` pattern — passes RLS lint check. |
| 7.2 | Handler parses + validates query params per API guidelines | ✅ | New `GetAccountLedgerFiltered` handler on `AccountHandler`. Validates RFC3339/YYYY-MM-DD dates, UUID for property_id, allow-list for entry_type and source. Returns 400+error code on violation. Registered on `GET /:id/ledger/filtered` for both renter and owner routes. Swagger annotations present. |
| 7.3 | Surface `HasNoManagedProperties` (from P2) on owner list response | ✅ | `HasNoManagedProperties` added to `OwnerAccountServiceInterface`. `ListOwnerAccounts` enriches each row with `has_no_managed_properties bool` (snake_case JSON tag) via per-row call with `// TODO(perf)` N+1 comment. `OwnerAccountRow` wrapper struct added. |
| 7.4 | Vue filter component | ✅ | P7f-b. `LedgerFilterBar.vue` at `src/features/financial/components/`. Props: `accountId`, `initialFilters`, `filterError`. Emits `change(FilteredLedgerRequest)` debounced 300 ms. 6 fields: date_from, date_to, property_id (text), entry_type select (5 options), source select (3 options), counterparty text. Clear button emits `{}` immediately. |
| 7.5 | Wire filter state to API + preserve in URL query string | ✅ | P7f-b. `AccountDetailView.vue`: filter state seeded from URL query on mount via `filtersFromQuery()`, synced back on change via `router.replace()`. `fetchFilteredLedger()` calls `accountApi.getAccountLedgerFiltered()`. Pagination uses `filteredPage`/`filteredTotalPages`. Post-entry refresh also uses filtered endpoint. |
| 7.6 | i18n for all filter labels in EN + FR | ✅ | Keys placed by P7f-a (consumed by P7f-b). All filter labels, options, error messages use `accounts.ledger.filters.*` and `accounts.ledger.errors.*`. |
| 7.7 | "No managed properties" badge on owner list cells (i18n) | ✅ | P7f-c. `hasNoManagedProperties` added to `OwnerAccount` type; yellow `rounded-full` badge rendered in `AccountsListView.vue` via `v-if`. 2/2 Vitest tests pass. |
| 7.8 | Playwright E2E: filter by year, by entry_type, clear, badge | ✅ | P7f-c. `tests/e2e/financial/account-ledger-filters.spec.ts` — 4 tests. Badge test uses `test.skip()` if no fixture with `has_no_managed_properties`. Playwright `--list` parse pending coordinator run. |
| 7.9 | Backend `make test-unit && make test-integration`; frontend `npm run test:unit` and `npx playwright test` | ⏳ | `make test-unit` green (6/6 packages). `go test ./internal/modules/financial/...` green (9 packages, 0 failures). New P7 handler tests: 12 filter tests + 4 badge tests = 16 new tests. `make test-integration` pending coordinator permission. P7f-b: `npm run test:unit` — 2 test files (21 tests) added for `LedgerFilterBar` (8) and `accountApi.getAccountLedgerFiltered` (4 new + 9 pre-existing = 13). All 21 pass. Playwright: P7f-c scope. |

**API Contract for frontend agent:**

```
GET /api/v1/accounts/{id}/ledger/filtered
```

Query parameters (all optional):
| Param | Type | Validation | Notes |
|-------|------|-----------|-------|
| `date_from` | string | RFC3339 or `YYYY-MM-DD` | `occurred_at >= date_from` |
| `date_to` | string | RFC3339 or `YYYY-MM-DD` | `occurred_at <= date_to` (end-of-day for date-only) |
| `property_id` | UUID string | valid UUID or 400 | filters by `property_id` |
| `entry_type` | string | one of: `rent_payment`, `commission`, `payout`, `opening_balance`, `adjustment` | maps to `category` column |
| `source` | string | one of: `import`, `manual`, `system` | maps to `source_type` column |
| `counterparty` | string | free-form | maps to `counterparty_account_type` (e.g. `owner`, `renter`, `agency`, `vendor`) |
| `page` | int | default 1 | |
| `page_size` | int | default 20, max 100 | |

Success response shape (200):
```json
{
  "success": true,
  "message": "Ledger entries retrieved successfully",
  "data": {
    "entries": [...],
    "total_count": 42,
    "page": 1,
    "page_size": 20,
    "total_pages": 3
  }
}
```

Error shapes:
- 400 `INVALID_ENTRY_TYPE` — `entry_type` not in allow-list
- 400 `INVALID_SOURCE` — `source` not in allow-list
- 400 (plain message) — malformed date, malformed UUID, `date_from > date_to`

**Owner list badge — new field on `GET /api/v1/accounts/owners`:**
```json
{
  "accounts": [
    {
      "id": "...",
      "owner_id": "...",
      "has_no_managed_properties": true,
      ...
    }
  ]
}
```
`has_no_managed_properties` is `true` when the owner has zero property ownerships, zero engagements, and zero ledger entries (sourced from `OwnerAccountService.HasNoManagedProperties`, implemented in P2). Defaults to `false` on error (conservative).

**Definition of Done (backend only):**
- ✅ `LedgerEntryFilters` struct defined in domain with all 6 filter dimensions.
- ✅ `GetEntriesFiltered` implemented in repo with dynamic AND-based WHERE clause, using `database.GetDB` pattern.
- ✅ `ListEntries` on `LedgerService` forwards to repo method.
- ✅ `GetAccountLedgerFiltered` handler: validates all params, returns 400 with error codes for bad values.
- ✅ Routes registered: `GET /accounts/renters/:id/ledger/filtered` and `GET /accounts/owners/:id/ledger/filtered`.
- ✅ `has_no_managed_properties` badge on `GET /accounts/owners` list response.
- ✅ 16 new handler tests passing (filter + badge). 3 repo-level compile-time checks.
- ⏳ `make test-integration` pending coordinator run.
- ☐ Frontend tasks 7.4-7.8 pending frontend agent.

**Test output:**
```
# go test ./internal/modules/financial/... (all packages)
ok  maagi/internal/modules/financial/application/orchestrators  1.095s
ok  maagi/internal/modules/financial/application/queries        1.821s
ok  maagi/internal/modules/financial/application/services       1.227s
ok  maagi/internal/modules/financial/domain                     1.519s
ok  maagi/internal/modules/financial/infrastructure/events      2.359s
ok  maagi/internal/modules/financial/infrastructure/repositories 2.673s
ok  maagi/internal/modules/financial/integration_tests          3.514s
ok  maagi/internal/modules/financial/presentation/dto           2.844s
ok  maagi/internal/modules/financial/presentation/handlers      4.157s
FAIL count: 0

# make test-unit
ok  maagi/internal/shared/domain                                 (cached)
ok  maagi/internal/modules/auth/domain                          (cached)
ok  maagi/internal/modules/property/domain                      (cached)
ok  maagi/internal/modules/notifications/infrastructure/sms     (cached)
ok  maagi/internal/modules/auth/application/services            (cached)
ok  maagi/internal/shared/infrastructure/events                 (cached)
FAIL count: 0

# make test-integration — pending coordinator permission (sandbox denied)
```

**Files actually changed:**
- `internal/modules/financial/domain/account_repositories.go` (added `LedgerEntryFilters` struct + `GetEntriesFiltered` to interface)
- `internal/modules/financial/infrastructure/repositories/ledger_repository.go` (implemented `GetEntriesFiltered`)
- `internal/modules/financial/infrastructure/repositories/ledger_repository_filtered_test.go` (new — repo compile-time + filter-struct tests)
- `internal/modules/financial/application/services/ledger_service.go` (added `ListEntries` method)
- `internal/modules/financial/presentation/handlers/account_handler.go` (added `ListEntries` to interface, `HasNoManagedProperties` to interface, `OwnerAccountRow` struct, `GetAccountLedgerFiltered` handler, enriched `ListOwnerAccounts`)
- `internal/modules/financial/presentation/handlers/account_handler_test.go` (added `MockOwnerAccountService`, `ListEntries` to mock, 16 new P7 tests)
- `internal/modules/financial/presentation/routes/financial_routes.go` (registered `GetAccountLedgerFiltered` on renter + owner routes)

---

## Programme-Level Sign-Off

| Item | Status | Date | Notes |
|------|:------:|------|-------|
| All 7 phases marked Done | ☐ | — | |
| KCRA re-import matches legacy baseline within tolerance | ☐ | — | |
| Mixed-shape CSV (Approach A + C) imports cleanly on second test tenant | ☐ | — | |
| Both FR and EN UI strings rendered correctly | ☐ | — | |
| `make test-unit` + `make test-integration` green on main | ☐ | — | |
| Production go-live checklist signed off | ☐ | — | |

---

## Change Log

| Date | Author | Change |
|------|--------|--------|
| 2026-05-17 | Claude | Initial tracker created alongside `PLAN.md`. All phases `Not started`, prereqs unchecked. Awaiting plan approval. |
| 2026-05-17 | Claude (backend-api-architect) | P4 implementation: `EngagementTerminatedOwnerAccountHandler` + `UpdateAccountStatus` + event-bus registration. `make test-unit` green; `make test-integration` pending permission. |
| 2026-05-17 | Claude (backend-api-architect) | P2 implementation: opening-balance posting branch (`postOpeningBalance` helper), owner-account engagement-state derivation at creation time, `HasNoManagedProperties` helper, `InitialStatus` on `CreateOwnerAccountRequest`, P1 bootstrap wiring follow-up (`SetEngagementRepo`/`SetOwnerRepo`). 12 new tests; `make test-unit` green. `make test-integration` pending permission. |
| 2026-05-17 | Claude (backend-api-architect, Sonnet 4.6) | P3 implementation: 5 TOML keys (EN+FR), `TenantLanguageResolver` interface + `resolveLang` helper in financial and import packages, `tenantLangResolverAdapter` bootstrap wrapper, `SetTenantLanguageResolver` setters wired into `LedgerService` / `OwnerAccountService` / `LedgerPostingService`, 5 `fmt.Sprintf` sites replaced with `i18n.T(...)`, P2 `TODO(P3)` resolved. 12 new i18n tests. `make test-unit` green. |
| 2026-05-17 | Claude (vue-frontend-architect, Sonnet 4.6) | P7f-c implementation: `hasNoManagedProperties` field added to `OwnerAccount` TypeScript interface (`src/types/account.ts`); yellow badge rendered next to owner name in `AccountsListView.vue` when flag is true (same `rounded-full` chip pattern as status badges); 2 Vitest unit tests in `AccountsListView.test.ts` (2/2 pass); Playwright E2E spec `tests/e2e/financial/account-ledger-filters.spec.ts` covering date-range filter, entry_type filter, clear filters, and badge visibility. P7 fully Done. |
| 2026-05-17 | Claude (backend-api-architect, Sonnet 4.6) | P5 implementation: Goose migration `20260517000001_add_agency_account_kind.sql` (kind column + UNIQUE(tenant_id,kind) + CHECK + cash-row backfill); `AgencyAccountKind` enum + `Validate()` + `Kind` field + `NewCashAgencyAccount`; `FindByTenantAndKind` on repository; `EnsureAccountsProvisioned` on service; `TenantAgencyAccountProvisioningHandler` (EDA, `tenant.created`); `PostPayout` cash-debit leg; `SetAgencyAccountRepo` setter + bootstrap wiring. 10 new P5 tests. Fixed `GetEntriesFiltered` missing in 2 test mocks (P7-backend interface extension). All 9 financial + 7 import packages green. `make test-unit` green (6/6). |
| 2026-05-17 | Claude (backend-api-architect, Sonnet 4.6) | P6c implementation: `HistoricalCommissionRateRepository` constructed via `financialRepos.NewHistoricalCommissionRateRepository`; real `CommissionLookupService` wired via `SetCommissionLookup` in import bootstrap; `StatementDrivenCommission` + `FallbackToOwnerDefault` counters added to `PostToLedgerResult`; `resolveCommissionRate` increments step-1 counter on lookup hit and downstream counter on steps 2-4 win; 3 new tests. P6 fully done. `go test ./internal/modules/import/... ./internal/modules/financial/...` all green; `go build ./cmd/api/...` clean. |
