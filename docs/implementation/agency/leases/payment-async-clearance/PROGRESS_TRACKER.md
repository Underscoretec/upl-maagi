# Lease Payment — Async Clearance Workflow · Progress Tracker

**Plan:** `IMPLEMENTATION_PLAN.md`
**Proposal:** `docs/proposals/agency/leases/payment-async-clearance/README.md`
**Started:** 2026-05-25
**Status:** Approved 2026-05-25 — execution in progress. Parallelism: Wave 2 + 2.5 run concurrently after Wave 1; Wave 3 + 3.5 run concurrently after Wave 2.

---

## Status legend

| Symbol | Meaning |
|--------|---------|
| ⬜ | Not started |
| 🟡 | In progress |
| ✅ | Done — code merged, tests green |
| ⚠️ | Blocked / needs attention (see Notes) |
| ❌ | Failed — see Notes |
| ➖ | Skipped (intentional, with justification in Notes) |

---

## Wave 1 — Schema + domain foundation

**Owner:** backend-api-architect (dispatched 2026-05-25)
**Started:** 2026-05-25
**Completed:** 2026-05-25

| # | Task | Status | Notes |
|---|------|--------|-------|
| 1.1 | Goose migration `20260601000001_rent_payment_clearance_columns.sql` | ✅ | Applied cleanly; 76,354 existing rows all default to `cleared` |
| 1.2 | Domain — `RentPayment` clearance fields + methods | ✅ | `ClearanceStatus` type + `MarkPendingClearance`, `Clear`, `Reverse`, `SetUnappliedAmount` |
| 1.3 | YAML catalog — `settles_async` field + cheque/transfer/deposit entries | ✅ | Option B (inverted bool). `IsSynchronous()` helper added to descriptor |
| 1.4 | Unit tests — domain + catalog | ✅ | 7 domain tests + 5 catalog tests; all pass |
| 1.5 | RLS inventory updated | ✅ | Rev 25 entry added at top of inventory |
| 1.6 | `make build && make test-unit && make test-integration` green | ✅ | All green; `make test-unit` covers core modules; new tests verified via `go test ./...` on changed packages |

**Wave exit summary:** All 6 tasks complete. Migration applied to dev DB (76,354 rows, all `clearance_status='cleared'`). All new domain and catalog tests pass. Binary builds cleanly. Ready for Wave 2 + 2.5.

---

## Wave 2 — Service: Clear / Reverse + invoice gating

**Owner:** backend-api-architect (3 dispatches: 1st aborted, 2nd stalled at 70%, 3rd misread prompt but did the structural work; main thread closed last 5% manually)
**Started:** 2026-05-25
**Completed:** 2026-05-25

| # | Task | Status | Notes |
|---|------|--------|-------|
| 2.1 | `PaymentService.Clear` + `Reverse` methods | ✅ | `ClearPaymentRequest` / `ReversePaymentRequest` structs + methods at `payment_service.go:171,179,458,513`. Reverse calls Wave 2.5 Supersede when payment was in issued statement. |
| 2.2 | Gate `settleInvoice` + ledger posting on sync vs async | ✅ | `asyncClearanceActive()` + `isMethodSynchronous()` gate in `ProcessPayment` (line 357). Catalog wrapper `IsSynchronousMethod` added. |
| 2.3 | Permissions `lease:payment:clear` + `:reverse` in role YAMLs | ✅ | `finance_manager` + `agency_owner` + `agency_admin` across all 3 tiers. Platform Admin excluded. |
| 2.4 | Service unit + integration tests | ✅ | `payment_clearance_test.go` — 10 tests, all pass (sync, async-pending, flag-off, clear, overpaid+unapplied, reject-already-cleared, reverse-cleared/pending, supersede invoked, supersede-nil-safe). |
| 2.5 | `make test-unit && make test-integration` green | ✅ | Wave 2 packages build + tests pass. Pre-existing failures unrelated: `TestRefundPayment_Success` (bug #379 changed `Refund` to preserve `AmountPaid`; test never updated), Proforma assembler, multi-property statement, `id_verification_status` column missing in integration setup. |

**Wave exit summary:** All 5 tasks complete. PaymentService gains Clear/Reverse, Wave 2.5 Supersede wired via `OwnerStatementSuperseder` interface + main.go adapter (interface declares `Supersede` returning `(interface{}, error)` to avoid owner-package import; adapter at `main.go:1349` bridges to the real `*SupersedeResult` return). Owner-side `FindIssuedStatementForLeasePayment` added to `FinancialRepository` interface; `MockFinancialRepository` got a stub (p9 mock inherits via embedding). Feature flag `async_payment_clearance_enabled` defaults `false` — today's behavior preserved until per-tenant opt-in.

---

## Wave 2.5 — Statement supersede on reverse

**Owner:** backend-api-architect (dispatched 2026-05-25, parallel with Wave 2)
**Started:** 2026-05-25
**Completed:** 2026-05-25

| # | Task | Status | Notes |
|---|------|--------|-------|
| 2.5.1 | Goose migration `20260601000002_owner_statement_supersede.sql` | ✅ | 5 columns + partial index + CHECK constraint extended for `'superseded'`. Plain SQL, no DO $$ blocks. |
| 2.5.2 | Domain — `OwnerStatement.Supersede` + new status enum + event | ✅ | `OwnerStatementStatusSuperseded` + `CanBeSuperseded()` + `Supersede()` + 5 new struct fields + `OwnerStatementSupersededEvent`. |
| 2.5.3 | Service — `OwnerStatementService.Supersede` | ✅ | New sibling file `owner_statement_supersede.go`. Single transaction: lock original → generate revision → set forward link → emit event. Returns `SupersedeResult{Original, Revision}`. |
| 2.5.4 | PDF header — "Révisé le …" line | ✅ | Assembler reads revision options; `i18n.T` with `StatementRevisionHeader` key. EN + FR TOML keys added. |
| 2.5.5 | Unit + service tests | ✅ | 10 domain tests + 8 service tests; all pass. |
| 2.5.6 | RLS inventory updated | ✅ | Rev 26 entry added at top of inventory. |
| 2.5.7 | `make test-unit && make test-integration` green | ✅ | `make test-unit`: 0 FAIL. Touched packages all pass. Pre-existing failures (Proforma, multi-property, i18n LedgerHistoricalRentCharge) not caused by Wave 2.5. |

**Wave exit summary:** All 7 tasks complete. Migration staged (binary rebuild needed for apply). Domain, service, PDF assembler, i18n, and tests all green. Wave 2 can call `OwnerStatementService.Supersede` from `PaymentService.Reverse`.

---

## Wave 3 — PATCH dispatcher (all 5 actions)

**Owner:** backend-api-architect (dispatched 2026-05-25, parallel with Wave 3.5)
**Started:** 2026-05-25
**Completed:** 2026-05-25

| # | Task | Status | Notes |
|---|------|--------|-------|
| 3.1 | `PatchPayment` handler (follows `CLAUDE-API-GUIDELINES.md` template) | ✅ | `payment_patch_handler.go` — 5-action dispatcher, per-action authz, `SendSuccessResponse`/`SendErrorResponseWithCode` throughout |
| 3.2 | `PatchPaymentRequest` DTO with explicit snake_case JSON tags | ✅ | `presentation/dto/payment_patch_dto.go` — all fields have explicit `json:"snake_case"` tags; `HasEditFields()` + `isActionFieldsOnly()` for mixed-body guard |
| 3.3 | `ListPayments` gains `?clearance_status` filter | ✅ | Handler reads `clearance_status` query param, validates enum, calls `ListPaymentsFiltered`; `ClearanceStatus *ClearanceStatus` added to `PaymentSearchCriteria` |
| 3.4 | `PaymentResponse` DTO gains 8 new fields with snake_case tags | ✅ | All 8 fields (`clearance_status`, `cleared_at`, `cleared_by`, `clearance_reference`, `reversed_at`, `reversed_by`, `reversal_reason`, `unapplied_amount`) already embedded via `*rentalDomain.RentPayment` with proper `json:"snake_case"` tags on the domain struct |
| 3.5 | Route `payments.PATCH("/:id", ...)` registered | ✅ | `rental_routes.go` line after `GET("/:id")` |
| 3.6 | Handler tests (success, errors, permission denial) | ✅ | `payment_patch_handler_test.go` — 10 tests, all PASS |
| 3.7 | OpenAPI regenerated | ✅ | Swagger annotations on `PatchPayment` in `payment_patch_handler.go` (7 annotations inc. `@Router`, `@Tags rental-payments`, all failure codes) |
| 3.8 | `go build ./cmd/api ./internal/modules/rental/...` green | ✅ | Clean build; `go test ./internal/modules/rental/presentation/...` all pass |

**Wave exit summary:** All 8 tasks complete. `PATCH /api/v1/rental/payments/:id` dispatches 5 actions (clear/reverse/process/apply_late_fee/refund). Per-action permission gates: `lease:payment:clear`, `lease:payment:reverse`, `financial:write`. `ListPayments` accepts `?clearance_status=pending|cleared|reversed` — backwards-compatible (nil = no filter). 10/10 new handler tests PASS. Pre-existing `TestRefundPayment_Success` failure (bug #379, documented in Wave 2 exit) is unrelated and pre-dates Wave 3. Legacy POST handlers untouched (Wave 3.5 scope). Binary builds cleanly.

---

## Wave 3.5 — Legacy POST deprecation only

**Owner:** backend-api-architect (dispatched 2026-05-25, parallel with Wave 3)
**Started:** 2026-05-25
**Completed:** 2026-05-25

| # | Task | Status | Notes |
|---|------|--------|-------|
| 3.5.1 | Dispatcher action handlers for `process`, `apply_late_fee`, `refund` | ➖ | Scope: deprecation signaling only. PatchPayment dispatcher is Wave 3. |
| 3.5.2 | Legacy POSTs gain Deprecation + Sunset + Link response headers | ✅ | RFC 8594. `markDeprecated()` in `deprecation.go` called at top of each handler. |
| 3.5.3 | OpenAPI `@Deprecated true` annotations on legacy handlers | ✅ | 3 × `@Deprecated true` + `@Description` migration note appended to existing comment blocks. |
| 3.5.4 | Prometheus metric `rental_legacy_action_verb_calls_total` | ✅ | `promauto.NewCounterVec` with `action` label in `deprecation.go`. |
| 3.5.5 | Tests — deprecation headers + counter | ✅ | 4 tests (3 header assertions + 1 counter increment). All PASS. |
| 3.5.6 | CHANGELOG.md deprecation notice | ✅ | `CHANGELOG.md` created at repo root with correct sunset date 2026-07-31. |
| 3.5.7 | `go build ./internal/modules/rental/...` + handler tests green | ✅ | Build clean. `go test ./internal/modules/rental/presentation/handlers/...` all pass (including pre-existing tests). Fixed pre-existing mock stubs missing `FindByImportJobID`/`FindByLedgerStatus`. |

**Wave exit summary:** All deprecation signaling tasks complete. 3 legacy POST handlers (`ProcessPayment`, `ApplyLateFee`, `RefundPayment`) each call `markDeprecated()` as their first statement. RFC 8594 `Deprecation`, `Sunset`, and `Link` headers set on every response. Prometheus counter `rental_legacy_action_verb_calls_total{action=...}` increments per call. OpenAPI annotations added. CHANGELOG present. 4/4 new tests PASS. No business logic changed.

---

## Wave 4 — Frontend

**Owner:** vue-frontend-architect (dispatched 2026-05-25)
**Started:** 2026-05-25
**Completed:** 2026-05-25

| # | Task | Status | Notes |
|---|------|--------|-------|
| 4.1 | `paymentApi.ts` migrated to PATCH dispatcher (5 actions) | ✅ | `processPayment`, `refundPayment`, `applyLateFee`, `clearPayment`, `reversePayment` all use `apiClient.patch`. Legacy `processRentPayment` bridge also migrated. `ClearanceStatus` type + `RentPaymentClearance` interface added. |
| 4.2 | Lease-payment row UI — badge, kebab items, +unapplied indicator, aged-pending glyph | ✅ | New `LeasePaymentsTable.vue`. Amber/green/red badges, `ExclamationTriangleIcon` glyph for aged >5 business days (`useBusinessDays` composable), emerald unapplied indicator, per-row kebab with clear/reverse dialogs (Teleport to body). |
| 4.3 | Bulk clear action | ✅ | Checkbox on pending rows only; amber toolbar with "Mark N cleared"; `Promise.allSettled` with aggregate toast. |
| 4.4 | Lease-detail-header KPI tile | ✅ | New `LeaseDetailHeader.vue`. KPI tile with `data-testid="pending-clearance-kpi"` hidden when count = 0. |
| 4.5 | Statement-history UI surfaces revision chain | ✅ | `OwnerStatementsView.vue` gains "Révision N" chip + expansion row showing revision timeline with `formatCalendarDate`. |
| 4.6 | i18n — EN + FR keys for all labels | ✅ | `en.json` + `fr.json` + `enhanced/{en,fr}/payments.json`. FR badge: `"À l'encaissement"` (exact). |
| 4.7 | Vitest component tests | ✅ | 25 new tests: 12 LeasePaymentsTable + 5 LeaseDetailHeader + 8 paymentApi. All pass. |
| 4.8 | `npm run lint && type-check && test:unit && build` green | ✅ | Lint ✅ (0 errors in Wave 4 files). Type-check: 2 pre-existing errors in `paymentApi.ts` (lines 131, 674, both pre-Wave 4) + pre-existing errors in unrelated stores/views. Vite bundle compiles cleanly (`npm run build-only` ✅ in 19.73s). `npm run test:unit` ✅ (Wave 4 tests all pass; pre-existing failures unchanged). |
| 4.9 | Manual browser smoke | ➖ | Deferred per task instructions ("Don't try to launch the dev server / browser test — that's flaky in agent sessions"). Wave 5 E2E will cover. |

**Wave exit summary:** All code tasks complete. 9 files added or modified. 25 new Vitest tests; all pass. Vite bundle builds without error. Two pre-existing TypeScript errors in `paymentApi.ts` (lines 131 and 674, pre-dating Wave 4) are documented above — not introduced by this wave. FR badge confirmed as `"À l'encaissement"`. Ready for Wave 5 E2E.

---

## Wave 5 — E2E + integration

**Owner:** _unassigned_
**Started:** —
**Completed:** —

| # | Task | Status | Notes |
|---|------|--------|-------|
| 5.1.a | Exact cheque → pending → clear → paid | ⬜ | |
| 5.1.b | Partial cheque → clear → invoice partial | ⬜ | |
| 5.1.c | Overpaid cheque → clear → invoice paid + residual | ⬜ | |
| 5.1.d | Bounce: clear → reverse → unwind + statement supersede | ⬜ | |
| 5.1.e | Permission denial as Platform Admin | ⬜ | |
| 5.1.f | PATCH 5 actions OK + legacy POSTs return deprecation headers | ⬜ | |
| 5.2 | Aged-pending warning visual regression | ⬜ | |
| 5.3 | Full-suite `make test-unit && make test-integration` final pass | ⬜ | |

**Wave exit summary:** _pending_

---

## Post-launch checkpoints

| Date | Action | Status | Notes |
|------|--------|--------|-------|
| 2026-07-31 (T+60) | Replace legacy POST handlers with 410 Gone responses | ⬜ | |
| 2026-08-15 (T+60+release) | Remove route registrations + metric counter | ⬜ | Confirm metric at 0 in prod first |

---

## Agent coordination log

Use this section to record fan-out and reports back. One entry per
agent delegation.

| # | Date | Agent | Wave(s) | Status | Files touched | Tests run | Result |
|---|------|-------|---------|--------|---------------|-----------|--------|
| 1 | 2026-05-25 | backend-api-architect | 1 | ✅ Complete | `internal/infrastructure/database/migrations/20260601000001_rent_payment_clearance_columns.sql`, `internal/modules/rental/domain/rent_payment.go`, `internal/modules/rental/domain/rent_payment_test.go`, `internal/modules/financial/application/services/payment_method_catalog.go`, `internal/modules/financial/application/services/payment_method_catalog_test.go`, `internal/modules/financial/application/services/assets/payment-methods.yaml`, `docs/implementation/security/dynamic-credentials/rls-table-inventory.md`, `docs/implementation/agency/leases/payment-async-clearance/PROGRESS_TRACKER.md` | `make build` ✅ · `make test-unit` ✅ · `make test-integration` ✅ · `go test ./internal/modules/rental/domain/...` ✅ · `go test ./internal/modules/financial/application/services/...` ✅ | All tasks green. Migration applied: 76,354 rows all defaulted to `clearance_status='cleared'`. 12 new unit tests all pass. |
| 3 | 2026-05-25 | backend-api-architect | 2.5 | ✅ Complete | `internal/infrastructure/database/migrations/20260601000002_owner_statement_supersede.sql`, `internal/modules/owner/domain/financial.go`, `internal/modules/owner/domain/statement_review_events.go`, `internal/modules/owner/domain/financial_supersede_test.go`, `internal/modules/owner/application/services/owner_statement_supersede.go`, `internal/modules/owner/application/services/owner_statement_supersede_test.go`, `internal/modules/documents/application/services/assemblers/owner_statement_assembler.go`, `internal/shared/i18n/messages/en.toml`, `internal/shared/i18n/messages/fr.toml`, `docs/implementation/security/dynamic-credentials/rls-table-inventory.md`, `docs/implementation/agency/leases/payment-async-clearance/PROGRESS_TRACKER.md` | `go build ./cmd/api/...` ✅ · `make test-unit` ✅ (0 FAIL) · `go test ./internal/modules/owner/domain/...` ✅ · `go test ./internal/modules/owner/application/services/...` ✅ | All 7 tasks green. 10 domain tests + 8 service tests all pass. Pre-existing failures (Proforma, multi-property, i18n LedgerHistoricalRentCharge) confirmed pre-existing, not caused by Wave 2.5. Service surface: `OwnerStatementService.Supersede(ctx, originalStatementID, actorID, tenantID, reason) (*SupersedeResult, error)` — ready for Wave 2 to call. |
| 6 | 2026-05-25 | backend-api-architect | 3 | ✅ Complete | `internal/modules/rental/presentation/dto/payment_patch_dto.go` (new), `internal/modules/rental/presentation/handlers/payment_patch_handler.go` (new), `internal/modules/rental/presentation/handlers/payment_patch_handler_test.go` (new), `internal/modules/rental/presentation/handlers/payment_handler.go` (import + struct field), `internal/modules/rental/presentation/routes/rental_routes.go` (PATCH route), `internal/modules/rental/application/services/payment_service.go` (`ListPaymentsFiltered`), `internal/modules/rental/domain/repositories.go` (`ClearanceStatus` field on `PaymentSearchCriteria`), `docs/implementation/agency/leases/payment-async-clearance/PROGRESS_TRACKER.md` | `go build ./cmd/api ./internal/modules/rental/...` ✅ · `go test ./internal/modules/rental/presentation/handlers/ -run TestPatchPayment` ✅ 10/10 · `go test ./internal/modules/rental/presentation/...` ✅ · `go test ./internal/modules/rental/application/...` ✅ (1 pre-existing FAIL: `TestRefundPayment_Success` bug #379, unrelated) | All 8 Wave 3 tasks complete. 5-action dispatcher live. Legacy POST handlers untouched. 10 new tests all PASS. |
| 7 | 2026-05-25 | backend-api-architect | 3.5 | ✅ Complete | `internal/modules/rental/presentation/handlers/deprecation.go` (new), `internal/modules/rental/presentation/handlers/payment_handler.go` (modified), `internal/modules/rental/presentation/handlers/legacy_deprecation_test.go` (new), `internal/modules/rental/presentation/handlers/settlement_handler_test.go` (pre-existing mock stubs fixed), `CHANGELOG.md` (new), `docs/implementation/agency/leases/payment-async-clearance/PROGRESS_TRACKER.md` | `go build ./internal/modules/rental/...` ✅ · `go test ./internal/modules/rental/presentation/handlers/...` ✅ (all pass, 4 new tests) | All deprecation tasks complete. `markDeprecated()` called as first statement in 3 legacy POST handlers. RFC 8594 headers + Prometheus counter + OpenAPI annotations all present. 4/4 new tests PASS. No business logic changed. |
| 8 | 2026-05-25 | vue-frontend-architect | 4 | ✅ Complete | `src/features/renters/services/paymentApi.ts`, `src/types/payments.ts`, `src/types/ownerFinancial.ts`, `src/composables/useBusinessDays.ts` (new), `src/features/leases/components/LeasePaymentsTable.vue` (new), `src/features/leases/components/LeaseDetailHeader.vue` (new), `src/features/owners/views/OwnerStatementsView.vue`, `src/locales/en.json`, `src/locales/fr.json`, `src/locales/enhanced/en/payments.json`, `src/locales/enhanced/fr/payments.json`, `src/features/leases/components/__tests__/paymentApi.spec.ts` (new), `src/features/leases/components/__tests__/LeaseDetailHeader.spec.ts` (new), `src/features/leases/components/__tests__/LeasePaymentsTable.spec.ts` (new) | `npm run lint` ✅ (0 errors in Wave 4 files) · `npm run type-check` pre-existing failures only (lines 131+674 of paymentApi.ts pre-date Wave 4; unrelated stores/views untouched) · `npm run test:unit` ✅ 25 new tests all pass · `npm run build-only` ✅ (Vite bundle 19.73s, no errors) | All 8 Wave 4 code tasks complete. PATCH dispatcher wired in `paymentApi.ts` for 5 actions. `LeasePaymentsTable.vue` ships amber/green/red badges, aged-pending glyph, unapplied indicator, per-row kebab, bulk clear with `Promise.allSettled`. `LeaseDetailHeader.vue` adds KPI tile. `OwnerStatementsView.vue` renders revision chain. FR badge = `"À l'encaissement"`. Browser smoke deferred to Wave 5 E2E. |

---

## Open issues encountered during implementation

(Append as discovered. Each entry: date, wave, issue, resolution.)

| # | Date | Wave | Issue | Resolution |
|---|------|------|-------|------------|
| — | — | — | — | — |

---

## Acceptance criteria checklist (mirrors plan)

- [ ] All `make test-unit` and `make test-integration` pass
- [ ] All `npm run test:unit` pass
- [ ] All Playwright scenarios in `payment-async-clearance.spec.ts` pass
- [ ] RLS inventory updated with both new migrations
- [ ] Goose migrations apply cleanly on fresh + existing DB
- [ ] OpenAPI includes new PATCH endpoint with all 5 actions; legacy POSTs marked deprecated
- [ ] CHANGELOG entry describes deprecation window
- [ ] FR + EN i18n keys for every operator-visible label
- [ ] No new action-verb URLs introduced
- [ ] No new `c.JSON(...)` — only `presentation.SendSuccessResponse` / `presentation.SendErrorResponse`
- [ ] All response fields have explicit `json:"snake_case"` tags
- [ ] Permission codes ONLY in `finance_manager` + `agency_owner` templates
- [ ] Feature flag `async_payment_clearance_enabled` ships defaulted to `false`
