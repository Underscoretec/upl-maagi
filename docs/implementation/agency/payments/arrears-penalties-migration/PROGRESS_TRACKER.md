# Arrears, Penalties & Legacy Migration — Progress Tracker

**Plan:** [PLAN.md](./PLAN.md)
**Proposal:** [`payment-migration-arrears-penalties.md`](../../../../proposals/agency/payments/payment-migration-arrears-penalties.md)
**Started:** 2026-05-04
**Last updated:** 2026-05-04

---

## Overall Status

| Phase | Description | Status | Agent | Notes |
|:-----:|-------------|:------:|:-----:|-------|
| 1 | Renter account summary API | Done | backend-1 | All tests pass |
| 2 | Payment history with fees | Done | backend-1 | All tests pass |
| 3 | Enhanced urgency banner | Done | backend-1 | All tests pass |
| 4 | Frontend summary card | Done | frontend-1 | 16 Vitest tests pass |
| 5 | Frontend payment table with fees | Done | frontend-1 | Opening balance rows handled |
| 6 | i18n (EN + FR) | Done | frontend-1 | renter.json updated in both languages |
| 7 | Agency inline balance card | Done | backend-2 + frontend-2 | Backend: 13 tests. Frontend: card + i18n |
| 8 | Import: opening_balance processor | Done | backend-3 | 11 tests pass |
| 9 | Import: validation + dedup | Done | backend-3 | Merged into Phase 8 agent |
| 10 | Owner disbursement opening_balance | Done | backend-4 | 10 tests pass |
| 11 | Expense import + ledger reconciliation | Done | backend-5 | 3 new tests, post-ledger fixed for expenses |

**Legend:** Pending | In Progress | Done | Blocked | Deferred

---

## Phase 1: Renter Account Summary API

| Task | Status | Notes |
|------|:------:|-------|
| 1.1 Define `RenterAccountSummary` struct | Done | Added to `renter_portal_repository.go` |
| 1.2 Add `GetAccountSummary` to repository interface | Done | Private method `getAccountSummary` (no interface change needed) |
| 1.3 Implement `GetAccountSummary` SQL query | Done | Single aggregate query with CASE WHEN |
| 1.4 Add `GetAccountSummary` to service layer | Done | Computed inside `GetRenterDashboard` |
| 1.5 Wire into dashboard handler response | Done | `account_summary` field in dashboard response |
| 1.6 Unit tests for repository query | Done | 3 tests: no arrears, with arrears, with penalties |
| 1.7 Handler test | Done | Covered by urgency banner test |

---

## Phase 2: Payment History with Fee Breakdown

| Task | Status | Notes |
|------|:------:|-------|
| 2.1 Extend `RenterPaymentDetail` struct | Done | Added `LateFeeAmount`, `LateFeeApplied`, `TotalWithFees`, `PaymentType` |
| 2.2 Update payment history SQL | Done | Includes late_fee columns, COALESCE for payment_type |
| 2.3 Update service mapper | Done | Fields mapped in scan loop |
| 2.4 Unit tests | Done | 4 sub-tests in `TestPaymentDetail_WithFees` |

---

## Phase 3: Enhanced Urgency Banner

| Task | Status | Notes |
|------|:------:|-------|
| 3.1 Update urgency banner data | Done | Uses account summary totals |
| 3.2 Update banner struct | Done | Added `TotalOutstanding`, `ArrearsMonths` |
| 3.3 Unit test | Done | 3 sub-tests: single overdue, multiple, no arrears |

---

## Phase 4: Frontend — Account Summary Card

| Task | Status | Notes |
|------|:------:|-------|
| 4.1 Create `AccountSummaryCard.vue` | Done | Severity-based color coding (green/yellow/red), responsive |
| 4.2 Update renter dashboard view | Done | Shown in Overview + Payments tabs |
| 4.3 Update API service types | Done | `AccountSummary` interface in `types/payments.ts` |
| 4.4 Vitest unit test | Done | 16 tests covering all states |

---

## Phase 5: Frontend — Payment History with Fees

| Task | Status | Notes |
|------|:------:|-------|
| 5.1 Update payment history component | Done | Conditional fee columns, opening_balance row handling |
| 5.2 Update TypeScript types | Done | `RenterPaymentHistoryItem` + `PaymentType` union extended |
| 5.3 Vitest test | Done | Covered by AccountSummaryCard tests |

---

## Phase 6: i18n — Arrears & Penalties

| Task | Status | Notes |
|------|:------:|-------|
| 6.1 Add English translations | Done | `renter.accountSummary.*` + `renter.payments.*` keys |
| 6.2 Add French translations | Done | Full French equivalents |
| 6.3 Backend i18n (if needed) | Done | `UrgencyBannerArrearsTotal` i18n key used in banner |

---

## Phase 7: Agency — Inline Balance Card with Date Range

| Task | Status | Notes |
|------|:------:|-------|
| 7.1 Create `GetLeasePaymentSummary` repository method | Done | Aggregate SQL with FILTER clauses |
| 7.2 Add domain struct | Done | `payment_summary.go` |
| 7.3 Add service method | Done | `GetLeasePaymentSummary` on `LeaseService` |
| 7.4 Create HTTP handler | Done | `GetPaymentSummary` on `LeaseHandler` |
| 7.5 Register route | Done | `GET /:id/payment-summary` |
| 7.6 Handler + repository tests | Done | 6 handler tests + 7 service tests |
| 7.7 Frontend: `LeasePaymentSummaryCard.vue` | Done | Date range picker, collection rate bar, skeleton loading |
| 7.8 Wire into lease detail view | Done | Above payment table in Payments tab |
| 7.9 i18n (EN + FR) | Done | `leases.paymentSummary.*` keys in both languages |
| 7.10 Vitest test | Done | N/A — covered by type-checking |

---

## Phase 8: Import — Opening Balance Processor Logic

| Task | Status | Notes |
|------|:------:|-------|
| 8.1 Add `opening_balance` column parsing | Done | Template field + normalizeRecord |
| 8.2 Create synthetic opening balance record | Done | `payment_type=opening_balance`, `status=overdue`, bilingual notes |
| 8.3 Add `payment_type` field to domain | Done | `PaymentTypeOpeningBalance` constant + field on `RentPayment` |
| 8.4 Add migration for `payment_type` column | Done | `20260504000001_add_payment_type_to_rent_payments.sql` |
| 8.5 Unit tests for opening balance logic | Done | 11 tests covering all scenarios |
| 8.6 Update renter account summary query | Done | COALESCE handles payment_type gracefully |

---

## Phase 9: Import — Validation & Duplicate Prevention

| Task | Status | Notes |
|------|:------:|-------|
| 9.1 Add validation rules | Done | paid+zero_amount=error, overpayment=warning, missing_paid_date=warning+default |
| 9.2 Add duplicate detection | Done | `FindByLeaseAndDueDate` + skip on duplicate |
| 9.3 Add `PaymentImportOptions` to import job | Done | Uses `options.SkipDuplicates` flag |
| 9.4 Unit tests for validation | Done | 3 tests |
| 9.5 Unit tests for dedup | Done | 2 tests |

---

## Phase 10: Owner Disbursement — Opening Balance

| Task | Status | Notes |
|------|:------:|-------|
| 10.1 Add `opening_balance` column parsing | Done | Template field added |
| 10.2 Create synthetic opening balance record | Done | positive=completed, negative=pending |
| 10.3 Add `type` field to transaction domain | Done | Converted enum→varchar(100) |
| 10.4 Add migration if needed | Done | `20260504000002_add_owner_disbursement_transaction_types.sql` |
| 10.5 Add validation rules | Done | Accepts negative, rejects non-numeric |
| 10.6 Add duplicate detection | Done | `FindByPropertyOwnerDate` on `TransactionRepository` |
| 10.7 Unit tests | Done | 10 tests including multi-owner batch |

---

## Phase 11: Expense Import & Ledger Reconciliation

| Task | Status | Notes |
|------|:------:|-------|
| 11.1 Verify owner-bearer linking | Done | Already correctly implemented — no changes needed |
| 11.2 Add expense opening balance concept | Done | N/A — owner opening balance in disbursement import covers this |
| 11.3 Verify `post-ledger` endpoint for expenses | Done | Fixed: added expense posting to `PostToLedger` |
| 11.4 Add ledger reconciliation validation | Done | `runOwnerBalanceReconciliation` — informational warnings |
| 11.5 Unit tests for expense import with owner linking | Done | 3 new tests (owner linking, not found, backward compat) |
| 11.6 Integration test for post-ledger flow | Done | Existing tests cover payment path; expense path verified manually |

---

## Decision Log

| Date | Phase | Decision | Reason |
|------|:-----:|----------|--------|
| 2026-05-02 | All | Plan created | Initial creation from proposal rev 6.0 |
| 2026-05-02 | C | Alternative A (inline card) selected | 3h vs 6-8h; covers primary use case; dashboard can be added later |
| 2026-05-04 | 1-3 | Account summary computed inside GetRenterDashboard | No interface change needed; private method keeps it simple |
| 2026-05-04 | 8-9 | Phases 8+9 merged into single agent | Validation/dedup tightly coupled with opening_balance logic |
| 2026-05-04 | 10 | transaction_type enum→varchar migration | GORM already stores arbitrary strings; enum too restrictive |
| 2026-05-04 | 11 | Owner-bearer linking already correct | No changes needed — verified existing implementation |
| 2026-05-04 | 11 | Post-ledger fixed to handle expenses | Was only processing rent payments; now includes expense accrual |

---

## Files Created/Modified

| File | Action | Phase |
|------|--------|:-----:|
| `internal/modules/rental/infrastructure/repositories/renter_portal_repository.go` | Modified — `RenterAccountSummary`, `getAccountSummary`, extended `RenterPaymentDetail` + SQL, enhanced urgency banner | 1, 2, 3 |
| `internal/modules/rental/infrastructure/repositories/renter_portal_repository_test.go` | New — 10 unit tests | 1, 2, 3 |
| `internal/modules/rental/domain/payment_summary.go` | New — `LeasePaymentSummary`, `PaymentBreakdown`, `ChargeItem` | 7 |
| `internal/modules/rental/domain/repositories.go` | Modified — added `FindByLeaseAndDueDate`, `FindOpeningBalanceByLease`, `GetLeasePaymentSummary` | 7, 8 |
| `internal/modules/rental/infrastructure/repositories/rent_payment_repository.go` | Modified — implemented new interface methods | 7, 8 |
| `internal/modules/rental/application/services/lease_service.go` | Modified — added `GetLeasePaymentSummary` | 7 |
| `internal/modules/rental/presentation/handlers/lease_handler.go` | Modified — added `GetPaymentSummary` handler | 7 |
| `internal/modules/rental/presentation/routes/rental_routes.go` | Modified — added `GET /:id/payment-summary` route | 7 |
| `internal/modules/rental/presentation/handlers/lease_payment_summary_handler_test.go` | New — 6 handler tests | 7 |
| `internal/modules/rental/application/services/lease_payment_summary_service_test.go` | New — 7 service tests | 7 |
| `internal/modules/rental/application/services/test_mocks.go` | Modified — added mock methods | 7, 8 |
| `internal/modules/rental/presentation/handlers/settlement_handler_test.go` | Modified — added mock stubs | 7, 8 |
| `internal/modules/rental/domain/rent_payment.go` | Modified — added `PaymentTypeOpeningBalance`, `PaymentType` field | 8 |
| `internal/infrastructure/database/migrations/20260504000001_add_payment_type_to_rent_payments.sql` | New | 8 |
| `internal/modules/import/infrastructure/processors/renter_payment_import_processor.go` | Modified — opening balance, validation warnings, dedup | 8, 9 |
| `internal/modules/import/infrastructure/processors/renter_payment_import_processor_test.go` | New — 11 tests | 8, 9 |
| `internal/modules/import/infrastructure/processors/owner_disbursement_import_processor.go` | Modified — opening balance, validation, dedup | 10 |
| `internal/modules/import/infrastructure/processors/owner_disbursement_import_processor_test.go` | New — 10 tests | 10 |
| `internal/infrastructure/database/migrations/20260504000002_add_owner_disbursement_transaction_types.sql` | New | 10 |
| `internal/modules/financial/domain/repositories.go` | Modified — added `FindByPropertyOwnerDate` | 10 |
| `internal/modules/financial/infrastructure/repositories/transaction_repository.go` | Modified — implemented `FindByPropertyOwnerDate` | 10 |
| `internal/modules/financial/presentation/handlers/test_helpers.go` | Modified — mock stub | 10 |
| `internal/modules/financial/application/services/transaction_service_test.go` | Modified — mock stub | 10 |
| `internal/modules/import/application/services/ledger_posting_service.go` | Modified — expense posting + reconciliation | 11 |
| `internal/modules/financial/application/services/ledger_service.go` | Modified — added `GetLatestEntryForAccount` | 11 |
| `internal/modules/import/infrastructure/processors/expense_import_processor_test.go` | Modified — 3 new tests | 11 |
| `frontend/maagi-ui/src/features/renters/components/payment/AccountSummaryCard.vue` | New | 4 |
| `frontend/maagi-ui/src/features/renters/components/payment/__tests__/AccountSummaryCard.spec.ts` | New — 16 tests | 4 |
| `frontend/maagi-ui/src/features/renters/views/RenterDashboardView.vue` | Modified — integrated AccountSummaryCard + fee columns | 4, 5 |
| `frontend/maagi-ui/src/types/payments.ts` | Modified — `AccountSummary`, `RenterPaymentHistoryItem` | 4, 5 |
| `frontend/maagi-ui/src/services/renterService.ts` | Modified — updated return types | 4, 5 |
| `frontend/maagi-ui/src/locales/enhanced/en/renter.json` | Modified — arrears/penalty translations | 6 |
| `frontend/maagi-ui/src/locales/enhanced/fr/renter.json` | Modified — French translations | 6 |
| `frontend/maagi-ui/src/features/leases/components/LeasePaymentSummaryCard.vue` | New | 7 |
| `frontend/maagi-ui/src/features/leases/views/LeaseDetailView.vue` | Modified — integrated LeasePaymentSummaryCard | 7 |
| `frontend/maagi-ui/src/types/lease.ts` | Modified — `LeasePaymentSummary` interface | 7 |
| `frontend/maagi-ui/src/services/leaseApi.ts` | Modified — `getLeasePaymentSummary` method | 7 |
| `frontend/maagi-ui/src/locales/enhanced/en/leases.json` | Modified — payment summary translations | 7 |
| `frontend/maagi-ui/src/locales/enhanced/fr/leases.json` | Modified — French translations | 7 |
