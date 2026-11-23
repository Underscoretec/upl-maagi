# Payment Center Disbursements — Progress

**Proposal:** [payment-center-disbursements.md](../../../../proposals/agency/payments/payment-center-disbursements.md)
**Plan:** [PLAN.md](./PLAN.md)
**Started:** 2026-05-24
**Status:** **Phase 1 + Phase 2 complete (2026-05-24)** — full backend foundation + REST + compat shim + integration test (Phase 1), and the operator UI surface + 5-step disbursement modal + lifecycle transitions + i18n EN/FR + Playwright E2E (Phase 2). Phase 3 (owner-portal real-time) and Phase 4 (bank reconciliation feed) not started.

---

## Phase 0 — Pre-Phase 1 prep ✅

Foundation work that landed before Phase 1 kicks off.

| Task | Status | Notes |
|------|--------|-------|
| 0.1 Proposal moved + Option B locked + API endpoint simplified to `PATCH /disbursements/:id` (single endpoint, body switches transition vs draft edit) | ✅ Done | `docs/proposals/agency/payments/payment-center-disbursements.md` |
| 0.2 Owner banking-details capture gap fixed on `OwnerCreateView` (0..N accounts at setup; persists via existing `POST /owners/:id/bank-accounts`) | ✅ Done | `OwnerCreateView.vue` + `ownerService.ts` + EN/FR i18n + 3 new unit tests (23/23 suite green) |
| 0.3 API spec bumped to v1.16.0 + CHANGELOG entry documenting new disbursement / destinations endpoints | ✅ Done | `docs/api/openapi.yaml` + `docs/api/CHANGELOG.md`. Zero formally-deprecated items to remove; formal markers introduced this release. |
| 0.4 RLS inventory PREVIEW entry (Rev 23) for new `financial.disbursement` + `financial.payment_destination` tables | ✅ Done | `docs/implementation/security/dynamic-credentials/rls-table-inventory.md`. Will flip from PREVIEW → APPLIED when migrations land. |
| 0.5 Implementation plan + progress tracker created | ✅ Done | This file + `PLAN.md` |

---

## Phase 1 — Backend foundation (schema + domain + service + REST)

**Status:** ☐ Not started — awaiting user approval to dispatch.

| Task | Status | Owner | Commit |
|------|--------|-------|--------|
| 1.1  `financial.payment_destination` migration + backfill | ✅ | Wave 1 | `15bd620c` (worktree) → copied + verified in main |
| 1.2  `financial.disbursement` migration | ✅ | Wave 1 | `15bd620c` (worktree) → copied + verified in main |
| 1.3  `Disbursement` domain aggregate + transition methods | ✅ | Wave 1 | 12 test funcs + 19 subtable entries, all pass |
| 1.4  `PaymentDestination` domain aggregate + kind validation | ✅ | Wave 1 | All kinds + verify + soft-delete tested |
| 1.5  `DisbursementRepository` (GORM, RLS-honouring) | ✅ | Wave 2 | `f1c8c610` (worktree) — sqlmock-backed RLS test passes; integration test scaffold ready for Postgres-on test run |
| 1.6  `PaymentDestinationRepository` | ✅ | Wave 2 | `f1c8c610` (worktree) — same |
| 1.7  `DisbursementService` (Create + Transition + ledger fire at `deposited`) | ✅ | Wave 3 | `88385c51` (worktree); 17 tests pass; deposit emits exactly 1 txn (proof in test output) |
| 1.8  `PaymentDestinationService` | ✅ | Wave 3 | `88385c51` (worktree); 16 tests pass; primary-swap tx-wrapped |
| 1.9  Extend `MovementCategory` with `tax_payment` (renter_refund already existed) | ✅ | Wave 3 | typed constant; `LedgerCategoryForPayee()` updated to use it |
| **Wave 3 fix** — migration 1.1 backfill was targeting wrong table | ✅ | Wave 3 follow-up | Source corrected to `owner.owner_financial_accounts` (the real owner bank-account table); the `DO $$` band-aid removed; plain SQL throughout |
| 1.10 `DisbursementHandler` REST | ✅ | Wave 4 | `90e66156` (worktree); 5 endpoints incl. PATCH-on-action dispatcher; 39 handler tests covering success + each error code |
| 1.11 `PaymentDestinationHandler` REST | ✅ | Wave 4 | `90e66156`; 6 endpoints incl. `POST :id/verify`; CRUD + soft-delete |
| 1.12 Routes wired | ✅ | Wave 4 | +11 routes in `financial_routes.go` (5 disbursement + 6 destination); no route deletions |
| 1.13 Bootstrap wiring | ✅ | Wave 4 | Stub `PayeeResolver` (TODO Phase 3 for real resolvers); repos + services + handlers + route registration |
| 1.14 Compatibility shim on old `POST /accounts/owners/{id}/ledger/payouts` | ✅ | Wave 5 | `ebd5e69a` (worktree); 5 handler tests; sentinel deposit_document_id for legacy path; documented removal v1.18.0 |
| 1.15 Handler tests (one per endpoint × success + each error code) | ✅ | Wave 4 (included) | 39 handler tests covering all paths |
| 1.16 End-to-end integration test (create → all transitions → ledger assertion) | ✅ | Wave 5 | 8 integration tests; "exactly one transaction at mark_deposited" assertion confirmed |
| 1.17 `make test-unit` + `make test-integration` clean on touched packages | ✅ | Wave 6 | All financial + import modules green. One pre-existing failure: `TestPaymentServiceTestSuite/TestRefundPayment_Success` in rental — already documented earlier as not caused by Phase 1 (Refund domain method sets status to `refunded` not `partial` — test expectation drift, predates this work). |
| 1.18 OpenAPI path + schema definitions added (changelog entry already in place) | ✅ | Wave 6 | `docs/api/paths/disbursements.yaml` created with all 6 path groups + inline schemas; 6 `$ref` entries registered in `openapi.yaml` |
| 1.19 Flip RLS inventory entry PREVIEW → APPLIED | ✅ | Wave 6 | `rls-table-inventory.md` Rev 23 flipped; financial schema confirmed 28 tables / 27 RLS-enabled / 27 fully protected |

**Phase 1 acceptance gate**: all 19 tasks ✅, both `make` targets green, integration test passes, RLS inventory updated.

---

## Phase 2 — UI

**Status:** ☐ Not started — blocked on Phase 1.

| Task | Status | Owner | Commit |
|------|--------|-------|--------|
| 2.1  `disbursementApi.ts` (typed FE client) | ✅ | P2 W1 | `b6b80ef3` (worktree); 14 tests; snake_case wire mapping; transition vs draft-edit body shapes |
| 2.2  `paymentDestinationApi.ts` | ✅ | P2 W1 | 10 tests; polymorphic `details` round-trip per kind |
| 2.3  `disbursements.ts` Pinia store | ✅ | P2 W1 | 20 tests; error codes preserved in `error.value` |
| 2.4  `paymentDestinations.ts` Pinia store | ✅ | P2 W1 | 16 tests; keyed-by-payee Map cache |
| **Wave 1 fix** — FE `DisbursementMethod` type union had 10 values vs backend's 6 (granular mobile_money providers belong on destination, not disbursement) | ✅ | post-W1 | Type aligned to 6 backend values; OpenAPI spec also aligned; 60/60 FE tests still green |
| 2.5  `RecordDisbursementModal.vue` (5-step) | ✅ | P2 W2 | `950cd3b4` (worktree); 13 tests; prefill support; 5 payee types × 6 methods × 6 destination kinds |
| 2.6  `OwnerPaymentDestinations.vue` panel | ✅ | P2 W2 | 9 tests; embedded as 4th tab in `OwnerDetailView` |
| 2.7  `PaymentCenterView.vue` (replaces noisy dashboard) | ✅ | P2 W2 | 10 tests; KPI strip + type/status chips + table + pagination; router 309→310 (no deletions) |
| 2.8  Lifecycle transition UI (bulk + per-row) | ✅ | P2 W2 | 21 tests; `DisbursementTransitionMenu` with 6 status-gated actions |
| 2.9  EN + FR i18n | ✅ | P2 W2 | New `disbursement.json` namespace (80+ keys each lang); extended `paymentCenter.json`; loader updated |
| 2.10 Vitest + Playwright coverage | ✅ | P2 W2 (unit) + P2 W3 (E2E) | 121 unit tests pass; 6 Playwright specs landed (3 active + 3 `test.skip` with TODO PHASE-3 for vendor/renter typeahead) |
| 2.11 `RecordOwnerPayoutModal` → delegate to `RecordDisbursementModal` | ✅ | P2 W3 | `43c21a38` (worktree); facade reduced from 274→53 lines; single call site at `OwnerPaymentDashboard.vue:650` unchanged |
| 2.12 PROGRESS.md updated at phase end | ✅ | P2 W3 | this row |

---

## Phase 3 — Owner-portal real-time visibility

**Status:** ☐ Not started — blocked on Phase 2.

| Task | Status |
|------|--------|
| 3.1 Owner portal lists own disbursements (status timeline) | ☐ |
| 3.2 Bank-confirmation document download | ☐ |
| 3.3 State-transition push notifications (opt-in) | ☐ |
| 3.4 Backfill historical owner-payout ledger entries → disbursement rows | ✅ 2026-05-24 |
| 3.5 "Prepare a wave" — real workspace (owner-balance-driven candidate selection, bulk draft creation). Transfer-order document generation deferred to Phase 4. | ✅ 2026-05-25 |

### Backlog — discovered during Phase 2 polish (2026-05-24)

| Item | Status |
|------|--------|
| Owner bank-account UX — visibility after create | ✅ 2026-05-25 — OwnerBankAccountsSummary card on the detail Overview + Bank Accounts tab + section on Edit view all show masked entries. BE-side syncer mirrors each owner bank account into `financial.payment_destination` so the disbursement modal picks them up automatically. |
| Owner bank-account UX — add-to-existing-owner missing | ✅ 2026-05-25 — OwnerBankAccounts component embedded on OwnerEditView + as Bank Accounts tab on OwnerDetailView. Per-row inline editing (bank name dropdown w/ catalog + "Other", sensitive fields with masked-value placeholders + padlock icons + leave-blank-to-keep). |
| Vendor / renter destination capture | ☐ Still open — vendors and renters have no destination capture UI. Phase 3 must add it before the disbursement modal's destination step is meaningful for those payee types. |
| Disbursement payee_name_hint for tax_authority / other | ✅ 2026-05-25 — CreateDisbursementRequest now accepts PayeeNameHint; service uses it when resolver returns no name. Wizard generates a real UUID for synthetic payees and forwards `freeTextPayeeName` / `payeeName` as `payee_name_hint`. List cell no longer falls back to bare UUID for tax_authority/other. |
| Bank-account role-gated reveal endpoint | ✅ 2026-05-25 — Backend GET `/owners/:id/bank-accounts/full` already existed (permission check + audit log via `SensitiveDataService.GetFinancialAccountsFull`). FE adds "Show full values" / "Hide full values" toggle on the OwnerBankAccounts card; on success splices unmasked values into the existing rows; on 403 shows localized "permission denied" copy. Audit notice rendered while revealed. |

---

## Phase 4 — Bank reconciliation feed (long-term)

**Status:** ☐ Not started.

| Task | Status |
|------|--------|
| 4.1 File-feed ingestion (CSV/XML) | ☐ |
| 4.2 Auto-match → auto-transition `deposited` → `confirmed` | ☐ |
| 4.3 Exception queue | ☐ |

---

## Log

| Date | Event |
|------|-------|
| 2026-05-24 | Phase 0 prep complete. Awaiting user go-ahead to dispatch Phase 1 agents. |
| 2026-05-24 | **Phase 1 Wave 1 completed.** Migrations (1.1, 1.2) + domain aggregates (1.3, 1.4) landed. 31 new test cases pass; full domain suite green (no regressions). Agent flagged: `CategoryRenterRefund` already exists in `movement_category.go` — Wave 3's enum extension reduces to just `CategoryTaxPayment`. Backfill index `uq_payment_destination_bank_account_origin` is partial (tenant, payee, kind=`bank_account` for `payee_type='owner'`) — collapses multiple bank accounts at the same bank into one destination during backfill; Wave 2 repository doesn't rely on uniqueness. |
| 2026-05-24 | **Phase 1 Wave 2 completed.** Repositories (1.5, 1.6) — GORM with `database.GetDB(ctx, r.db)` RLS-honouring; optimistic concurrency via `updated_at` on `DisbursementRepository.Update`. sqlmock-backed unit tests pass; integration test scaffold ready for testcontainer run. |
| 2026-05-24 | **Phase 1 Wave 3 completed.** Services (1.7, 1.8) + enum (1.9). `DisbursementService.Transition` to `deposited` emits exactly one `financial.transactions` row via `transactionService.CreateTransactionInTx` + `ledgerProjector.ProjectInline`; idempotency key `disbursement:{tenantID}:{disbursementID}`. `PaymentDestinationService` wraps primary-account swap in `database.RunInTransaction`. 33 new service tests pass. **Wave 3 follow-up**: Wave 1's backfill targeted `financial.bank_accounts.owner_id` which doesn't exist — corrected to source from `owner.owner_financial_accounts` (the real owner-bank link); agent's `DO $$` band-aid removed; plain SQL throughout (project memory `feedback_goose_migrations`). |
| 2026-05-24 | **Phase 1 Wave 4 completed.** Handlers (1.10, 1.11) + routes (1.12) + bootstrap (1.13). DisbursementHandler's PATCH-on-`action` dispatcher (transition vs draft edit; mixed body → 400). 6 endpoints for destinations including `POST :id/verify` (verification is a stateful event, not a field edit — RESTful). +11 routes registered; 0 routes deleted. 39 new handler tests cover success + each error code per endpoint. Stub `PayeeResolver` wired with TODO Phase 3 to inject real owner/vendor/rental resolvers. Build clean. |
| 2026-05-24 | **Phase 1 Wave 5 completed.** Compat shim (1.14) on `POST /accounts/owners/{id}/ledger/payouts` — rewired to create + atomic transition through `deposited`; sentinel `deposit_document_id` documented as legacy shim trade-off; removal target v1.18.0. End-to-end integration test (1.16) — full lifecycle (draft → … → validated), illegal transition rejection, mixed-body rejection, mobile-money polymorphism, "exactly 1 transaction at mark_deposited" assertion confirmed. 8 integration tests + 5 new handler tests pass. |
| 2026-05-24 | **Phase 1 Wave 6 completed — Phase 1 done.** OpenAPI v1.16.0 path definitions (`docs/api/paths/disbursements.yaml`) for 6 path groups; 6 `$ref` entries registered. RLS inventory Rev 23 flipped from PREVIEW → APPLIED (financial schema: 28 tables / 27 RLS-enabled). Final test sweep: all financial + import + financial integration_tests green; one pre-existing unrelated rental test (`TestRefundPayment_Success`) still fails — predates Phase 1, already documented. |
| 2026-05-24 | **Phase 2 Wave 1 completed.** FE foundation: `disbursementApi.ts` + `paymentDestinationApi.ts` (typed, snake_case wire mapping at the boundary, transition vs draft-edit body shapes) + `disbursements.ts` + `paymentDestinations.ts` Pinia stores (keyed-by-payee Map cache; `error.value` carries backend error codes). 60 unit tests pass. **Drift fix**: FE `DisbursementMethod` type had 10 values (granular mobile_money providers per the original OpenAPI spec) but the backend domain only has 6 (`bank_transfer | mobile_money | cash | check | wire_swift | other`); provider granularity belongs on the destination's `details.provider`. FE type + OpenAPI spec both re-aligned to the 6 backend values; 60/60 tests still green. |
| 2026-05-24 | **Phase 2 Wave 2 completed.** Components + view + i18n: `RecordDisbursementModal.vue` (5-step) + `DestinationKindForm.vue` (extracted shared sub-component) + `OwnerPaymentDestinations.vue` (embedded as 4th tab in `OwnerDetailView`) + `PaymentCenterView.vue` (replaces noisy `OwnerPaymentDashboard` for the Payment Center route) + `DisbursementTransitionMenu.vue` (per-row + bulk). New `disbursement.json` i18n namespace (80+ keys EN + FR) + extended `paymentCenter.json`. 53 new unit tests pass. Router 309→310 (no deletions). **Deferred to later phases**: vendor/renter typeahead (only owner store wired), tax_authority/other generate synthetic payee IDs, linked-artefact picker is TODO PHASE-3. |
| 2026-05-24 | **Phase 2 Wave 3 completed — Phase 2 done.** Compat facade: `RecordOwnerPayoutModal` rewritten as thin wrapper over `RecordDisbursementModal` (53 lines vs 274; single call site in `OwnerPaymentDashboard.vue:650` works unchanged). Playwright E2E spec covering all 5 payee types + lifecycle-progression smoke (3 active, 3 `test.skip` with TODO PHASE-3 for vendor/renter). 121/121 unit tests green (60 W1 + 53 W2 + 8 W3 wrapper); type-check clean; no router regression. Agent's `@tsconfig/node22` package.json downgrade not applied (env-specific to the worktree; main env has node24 working). |
| 2026-05-24 | **Importer → Payment Center mirroring (Phase 3 task 3.4).** `OwnerDisbursementImportProcessor` now mirrors each successful import into `financial.disbursement` via the new `NewImportedDisbursement` constructor (status=`validated`, audit timestamps stamped to the historical disbursement date, `LedgerTransactionID` linked, `source_type='import_job'`). Mirroring is nil-safe (`WithDisbursementRepository` opt-in), and failures are non-fatal (logged into transaction metadata). One-shot Goose migration `20260525000003_backfill_disbursements_from_owner_payouts.sql` covers tenants that imported before the wiring landed — idempotent `NOT EXISTS` guard on `ledger_transaction_id`. Backlog updated with three owner/vendor/renter destination-capture UX gaps that block the Payment Center's destination step. |
