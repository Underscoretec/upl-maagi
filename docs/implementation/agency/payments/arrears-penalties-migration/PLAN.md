# Arrears, Penalties & Legacy Migration — Implementation Plan

**Status**: Ready to start (awaiting approval)
**Date created**: 2026-05-02
**Source proposal**: [`docs/proposals/agency/payments/payment-migration-arrears-penalties.md`](../../../../proposals/agency/payments/payment-migration-arrears-penalties.md)
**Live progress**: [`PROGRESS_TRACKER.md`](./PROGRESS_TRACKER.md)
**API guidelines**: [`docs/api/API_GUIDELINES.md`](../../../../api/API_GUIDELINES.md)

---

## 1. Overview

This plan operationalizes the arrears/penalties display and legacy migration proposal into shippable, testable phases. It covers:

- **Part B** (Phases 1-6): Renter portal arrears & penalties display
- **Part C** (Phase 7): Agency-side inline balance card with date range (Alternative A)
- **Part D** (Phases 8-9): Renter payment import — `opening_balance` handling
- **Part E** (Phase 10): Owner disbursement import — `opening_balance` handling
- **Part F** (Phase 11): Expense import enhancements & ledger reconciliation

Each phase is independently testable and deployable. The progress tracker is updated after each phase lands.

---

## 2. Engineering Principles (Non-Negotiable)

These apply to **every** phase. Deviations require an explicit decision-log entry in the progress tracker.

### 2.1 Test-backed code
- Every new domain type, service method, repository method, and handler ships with tests.
- Minimum coverage: unit tests for domain logic (happy path + error branches), integration tests for repositories, handler tests for HTTP layer.
- No PR merges with failing tests. `make test` must pass.
- Frontend: Vitest unit tests for composables/stores.

### 2.2 Existing patterns
- Follow DDD layering: domain → application → infrastructure → interfaces.
- Use `presentation.SendSuccessResponse()` / `SendErrorResponse()` / `SendPaginatedResponse()` for all HTTP responses.
- Use `database.GetDB(ctx, db)` for RLS-scoped queries.
- Use `PaginationParams` with `Defaults()` and `Offset()` for pagination.
- Use `domain.NewMoney(amount, currency)` — never hardcode `*100` conversions.

### 2.3 Database migrations
- All schema changes via Goose migration SQL files in `internal/infrastructure/database/migrations/`.
- Use `IF NOT EXISTS` / `IF EXISTS` for idempotency.
- No `DO $$` blocks — use plain SQL or wrap with `-- +goose StatementBegin` / `-- +goose StatementEnd`.
- Rebuild binary after adding/editing `.sql` files (embedded via `//go:embed`).

### 2.4 API guidelines
- Follow `CLAUDE-API-GUIDELINES.md` for all new endpoints.
- Extract and validate tenant context.
- Follow RESTful URL design.
- Include proper error handling and status codes.

### 2.5 i18n
- All user-facing strings via go-i18n (backend) or vue-i18n (frontend).
- Both English and French translations required.
- Frontend: update files under `src/locales/enhanced/en/` and `src/locales/enhanced/fr/`.

---

## 3. Dependency Graph

```
Phase 1 (Account Summary API) ──┐
Phase 2 (Payment History API) ───┤
Phase 3 (Urgency Banner API) ────┼──→ Phase 4 (Frontend Summary Card) ──┐
                                 │                                       ├──→ Phase 6 (i18n)
                                 └──→ Phase 5 (Frontend Payment Table) ──┘

Phase 7 (Agency Balance Card) — independent, can run in parallel with B

Phase 8 (Import: opening_balance processor logic) ──→ Phase 9 (Import: validation + dedup)

Phase 10 (Owner disbursement opening_balance) — depends on Phase 8 pattern

Phase 11 (Expense import + ledger reconciliation) — independent
```

**Parallelizable groups:**
- Group A: Phases 1+2+3 (backend APIs, no dependencies between them)
- Group B: Phases 4+5 (frontend, depend on Group A)
- Group C: Phase 7 (independent)
- Group D: Phases 8+9 (import processors)
- Group E: Phase 10 (follows Phase 8 pattern)
- Group F: Phase 11 (independent)

---

## 4. Phase Details

### Phase 1: Renter Account Summary API (2h)

**Goal:** Add `RenterAccountSummary` to the renter portal dashboard response.

| Task | File | Action |
|------|------|--------|
| 1.1 Define `RenterAccountSummary` struct | `internal/modules/rental/domain/renter_portal.go` | Add struct with fields: `CurrentMonthDue`, `CurrentMonthPaid`, `TotalArrears`, `ArrearsCount`, `OldestArrearsDate`, `TotalPenalties`, `PenaltiesCount`, `TotalOutstanding`, `Currency`, `BaseRent`, `RecurringCharges`, `ChargesBreakdown` |
| 1.2 Add `GetAccountSummary` to repository interface | `internal/modules/rental/domain/repositories.go` | Add method to `RenterPortalRepository` |
| 1.3 Implement `GetAccountSummary` SQL query | `internal/modules/rental/infrastructure/repositories/renter_portal_repository.go` | Aggregate from `rental.rent_payments` — sum overdue `amount_due - amount_paid`, count arrears, sum penalties. Use `database.GetDB(ctx, db)` for RLS. |
| 1.4 Add `GetAccountSummary` to service layer | `internal/modules/rental/application/services/renter_portal_service.go` | Pass-through to repository |
| 1.5 Wire into dashboard handler response | `internal/modules/rental/presentation/handlers/renter_portal_handler.go` | Call service, include in dashboard JSON |
| 1.6 Unit tests for repository query | `internal/modules/rental/infrastructure/repositories/renter_portal_repository_test.go` | Test with various payment states: all paid, partial arrears, penalties |
| 1.7 Handler test | `internal/modules/rental/presentation/handlers/renter_portal_handler_test.go` | Test dashboard response includes account_summary |

**Acceptance criteria:**
- `GET /api/v1/rental/me/dashboard` returns `account_summary` object
- Arrears correctly aggregated from overdue payments
- Penalties summed from `late_fee_amount` fields
- Zero-state handled (no arrears = all zeros)

---

### Phase 2: Payment History with Fee Breakdown (1.5h)

**Goal:** Add late fee and charge breakdown to renter payment history.

| Task | File | Action |
|------|------|--------|
| 2.1 Extend `RenterPaymentDetail` struct | `internal/modules/rental/domain/renter_portal.go` | Add `LateFeeAmount`, `LateFeeApplied`, `TotalWithFees`, `ChargesBreakdown` |
| 2.2 Update payment history SQL | `internal/modules/rental/infrastructure/repositories/renter_portal_repository.go` | Include `late_fee_amount`, `late_fee_applied` from `rent_payments`, compute `total_with_fees` |
| 2.3 Update service mapper | `internal/modules/rental/application/services/renter_portal_service.go` | Map new fields |
| 2.4 Unit tests | `internal/modules/rental/infrastructure/repositories/renter_portal_repository_test.go` | Test payment with/without late fees |

**Acceptance criteria:**
- Payment history endpoint returns fee details per payment
- `total_with_fees = amount_due + late_fee_amount`
- Payments without fees show `late_fee_amount: 0`, `late_fee_applied: false`

---

### Phase 3: Enhanced Urgency Banner (1h)

**Goal:** Show total outstanding (arrears + current) in urgency banner, not just next payment.

| Task | File | Action |
|------|------|--------|
| 3.1 Update urgency banner data | `internal/modules/rental/infrastructure/repositories/renter_portal_repository.go` | Modify dashboard query to include total outstanding in banner data |
| 3.2 Update banner struct | `internal/modules/rental/domain/renter_portal.go` | Add `TotalOutstanding`, `ArrearsMonths` to banner struct |
| 3.3 Unit test | Test banner shows total when arrears exist vs. single payment when no arrears |

**Acceptance criteria:**
- Banner shows "Total outstanding: X" when arrears exist (multiple months)
- Banner shows "Next payment: X" when no arrears (single month due)

---

### Phase 4: Frontend — Account Summary Card (2h)

**Goal:** Display account summary on renter dashboard.

| Task | File | Action |
|------|------|--------|
| 4.1 Create `AccountSummaryCard.vue` | `frontend/maagi-ui/src/features/rental/components/AccountSummaryCard.vue` | Card with total outstanding, arrears count, penalties, charge breakdown. Color-coded (green/yellow/red by severity) |
| 4.2 Update renter dashboard view | `frontend/maagi-ui/src/features/rental/views/RenterDashboardView.vue` | Include `AccountSummaryCard` consuming `account_summary` from API |
| 4.3 Update API service types | `frontend/maagi-ui/src/services/renterApi.ts` (or equivalent) | Add `AccountSummary` TypeScript interface |
| 4.4 Vitest unit test | `frontend/maagi-ui/src/features/rental/components/__tests__/AccountSummaryCard.spec.ts` | Test rendering with zero arrears, with arrears, with penalties |

**Acceptance criteria:**
- Summary card renders on renter dashboard
- Shows breakdown: current month, arrears, penalties, total
- Color transitions: green (no arrears) → yellow (1 month) → red (2+ months)
- Responsive on mobile

---

### Phase 5: Frontend — Payment History with Fees (1.5h)

**Goal:** Show fee breakdown in renter payment history table.

| Task | File | Action |
|------|------|--------|
| 5.1 Update payment history component | `frontend/maagi-ui/src/features/rental/components/PaymentHistory.vue` (or equivalent) | Add columns: `Late Fee`, `Total With Fees`. Show fee badge on rows with penalties |
| 5.2 Update TypeScript types | Update `RenterPayment` type with `late_fee_amount`, `late_fee_applied`, `total_with_fees` |
| 5.3 Vitest test | Test table renders fee columns, hides when no fees exist |

**Acceptance criteria:**
- Fee columns visible when any payment has fees
- Late fee badge (e.g., red pill) on affected rows
- Tooltip with fee explanation

---

### Phase 6: i18n — Arrears & Penalties (30min)

**Goal:** Add EN + FR translations for all new UI elements.

| Task | File | Action |
|------|------|--------|
| 6.1 Add English translations | `frontend/maagi-ui/src/locales/enhanced/en/` | Keys for account summary, arrears labels, penalty labels, urgency messages |
| 6.2 Add French translations | `frontend/maagi-ui/src/locales/enhanced/fr/` | French equivalents |
| 6.3 Backend i18n (if needed) | `internal/shared/i18n/messages/` | Any backend-generated strings (e.g., opening balance note) |

**Acceptance criteria:**
- All visible strings translated in both languages
- No hardcoded text in Vue templates
- Language switch reflects immediately

---

### Phase 7: Agency — Inline Balance Card with Date Range (3h)

**Goal:** Add payment summary card to lease detail view (Alternative A from proposal).

| Task | File | Action |
|------|------|--------|
| 7.1 Create `GetLeasePaymentSummary` repository method | `internal/modules/rental/infrastructure/repositories/` | SQL aggregation: total_due, total_paid, total_arrears, total_penalties, collection_rate, payments expected/received/overdue. Accept `from`/`to` date params. |
| 7.2 Add domain struct | `internal/modules/rental/domain/` | `LeasePaymentSummary` with period, totals, collection rate, breakdown |
| 7.3 Add service method | `internal/modules/rental/application/services/lease_service.go` | `GetLeasePaymentSummary(ctx, leaseID, from, to)` |
| 7.4 Create HTTP handler | `internal/modules/rental/presentation/handlers/` | `GET /api/v1/rental/leases/:id/payment-summary?from=&to=` |
| 7.5 Register route | `internal/modules/rental/presentation/routes/rental_routes.go` | Add route under lease group |
| 7.6 Handler + repository tests | | Test with full period, partial period, no payments |
| 7.7 Frontend: `LeasePaymentSummaryCard.vue` | `frontend/maagi-ui/src/features/rental/components/LeasePaymentSummaryCard.vue` | Card with totals, collection rate bar, date range picker |
| 7.8 Wire into lease detail view | Integrate above existing payment table in lease detail |
| 7.9 i18n (EN + FR) | Add translation keys for balance card labels |
| 7.10 Vitest test | Test card rendering, date range interaction |

**Acceptance criteria:**
- `GET /rental/leases/:id/payment-summary` returns summary with date range support
- Defaults: `from` = lease start, `to` = today
- Collection rate bar renders (green ≥90%, yellow ≥70%, red <70%)
- Date range picker updates the card

---

### Phase 8: Import — Opening Balance Processor Logic (2h)

**Goal:** Add `opening_balance` column handling to `RenterPaymentImportProcessor`.

| Task | File | Action |
|------|------|--------|
| 8.1 Add `opening_balance` column parsing | `internal/modules/import/infrastructure/processors/renter_payment_import_processor.go` | Parse `opening_balance` from CSV row, track first-row-per-renter |
| 8.2 Create synthetic opening balance record | Same file | When `opening_balance > 0` on first row per renter: create `RentPayment` with `PaymentType: "opening_balance"`, `Status: "overdue"`, `AmountDue: opening_balance`, `AmountPaid: 0` |
| 8.3 Add `payment_type` field to domain | `internal/modules/rental/domain/rent_payment.go` | Add `PaymentType string` field (values: `""` for regular, `"opening_balance"` for migration carry-forward) |
| 8.4 Add migration for `payment_type` column | `internal/infrastructure/database/migrations/` | `ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS payment_type VARCHAR(50) DEFAULT ''` |
| 8.5 Unit tests for opening balance logic | `internal/modules/import/infrastructure/processors/renter_payment_import_processor_test.go` | Test: first row with balance creates synthetic record, subsequent rows ignore balance, zero balance creates no record |
| 8.6 Update renter account summary query | `internal/modules/rental/infrastructure/repositories/renter_portal_repository.go` | Include `opening_balance` records in arrears total |

**Acceptance criteria:**
- CSV with `opening_balance` column processed correctly
- Synthetic record created with `payment_type = 'opening_balance'`
- Only first row per renter's opening balance is read
- Renter portal shows opening balance in arrears
- Existing imports without `opening_balance` column still work (backward compatible)

---

### Phase 9: Import — Validation & Duplicate Prevention (2h)

**Goal:** Add data validation rules and duplicate prevention to payment import.

| Task | File | Action |
|------|------|--------|
| 9.1 Add validation rules | `internal/modules/import/infrastructure/processors/renter_payment_import_processor.go` | Implement checks from proposal: status/amount contradictions, missing paid_date, date range vs lease, amount mismatch warnings |
| 9.2 Add duplicate detection | Same file | Match by `lease_id + due_date`. Support `skip_duplicates` (default true) and `update_existing` options |
| 9.3 Add `PaymentImportOptions` to import job | `internal/modules/import/domain/` | `SkipScheduleGeneration`, `SkipDuplicates`, `UpdateExisting` options |
| 9.4 Unit tests for validation | Test all validation checks from proposal table |
| 9.5 Unit tests for dedup | Test skip, update, and error modes |

**Acceptance criteria:**
- Invalid rows produce clear error messages with row numbers
- Duplicate payments handled per options (skip/update/error)
- Validation warnings don't block import (only errors do)
- Import report shows warnings and errors separately

---

### Phase 10: Owner Disbursement — Opening Balance (2.5h)

**Goal:** Add `opening_balance` handling to `OwnerDisbursementImportProcessor` (same pattern as Phase 8).

| Task | File | Action |
|------|------|--------|
| 10.1 Add `opening_balance` column parsing | `internal/modules/import/infrastructure/processors/owner_disbursement_import_processor.go` | Parse `opening_balance`, track first-row-per-owner |
| 10.2 Create synthetic opening balance record | Same file | Create transaction with `Type: "opening_balance"`, representing agency's debt to owner |
| 10.3 Add `type` field to transaction domain (if not exists) | `internal/modules/financial/domain/` | Verify `Type` field exists on transaction entity |
| 10.4 Add migration if needed | `internal/infrastructure/database/migrations/` | Add `type` column to `financial.transactions` if not present |
| 10.5 Add validation rules | Same processor | Date checks, amount consistency, owner email resolution |
| 10.6 Add duplicate detection | Match by `property_id + owner_email + disbursement_date` |
| 10.7 Unit tests | `internal/modules/import/infrastructure/processors/owner_disbursement_import_processor_test.go` | Test opening balance, validation, dedup |

**Acceptance criteria:**
- Owner opening balance creates synthetic transaction record
- Positive balance = agency owes owner, negative = owner advance
- Owner portal reflects opening balance in account
- Backward compatible with existing imports

---

### Phase 11: Expense Import Enhancements & Ledger Reconciliation (3h)

**Goal:** Ensure expense import handles owner-bearer linking and optional ledger posting.

| Task | File | Action |
|------|------|--------|
| 11.1 Verify owner-bearer linking | `internal/modules/import/infrastructure/processors/expense_import_processor.go` | Ensure `bearer_type: owner` + `owner_email` properly resolves owner and links expense |
| 11.2 Add expense opening balance concept | Same file | When importing historical expenses, allow per-owner expense totals to feed into owner opening balance calculation |
| 11.3 Verify `post-ledger` endpoint for expenses | `internal/modules/import/` | Ensure the existing `post-ledger` endpoint handles expense records (creates `PostExpenseAccrual` entries) |
| 11.4 Add ledger reconciliation validation | New or existing service | After posting, compare ledger balances against expected values from imported records |
| 11.5 Unit tests for expense import with owner linking | `internal/modules/import/infrastructure/processors/expense_import_processor_test.go` | Test owner resolution, vendor auto-creation, attachment linking |
| 11.6 Integration test for post-ledger flow | Test full cycle: import expenses → post-ledger → verify ledger entries |

**Acceptance criteria:**
- Expenses with `bearer_type: owner` correctly debit owner account on ledger posting
- Vendor auto-creation works for unknown vendor names
- `post-ledger` creates correct double-entry records for all imported types
- Reconciliation reports any balance mismatches

---

## 5. Key Files

| File | Action | Phase(s) |
|------|--------|----------|
| `internal/modules/rental/domain/renter_portal.go` | Modify — add `RenterAccountSummary`, extend `RenterPaymentDetail` | 1, 2, 3 |
| `internal/modules/rental/domain/rent_payment.go` | Modify — add `PaymentType` field | 8 |
| `internal/modules/rental/domain/repositories.go` | Modify — add `GetAccountSummary` | 1 |
| `internal/modules/rental/infrastructure/repositories/renter_portal_repository.go` | Modify — account summary SQL, fee breakdown, opening balance inclusion | 1, 2, 3, 8 |
| `internal/modules/rental/application/services/renter_portal_service.go` | Modify — pass-through new methods | 1, 2, 3 |
| `internal/modules/rental/presentation/handlers/renter_portal_handler.go` | Modify — wire account summary into dashboard | 1, 3 |
| `internal/modules/rental/application/services/lease_service.go` | Modify — add `GetLeasePaymentSummary` | 7 |
| `internal/modules/rental/presentation/routes/rental_routes.go` | Modify — add payment-summary route | 7 |
| `internal/modules/import/infrastructure/processors/renter_payment_import_processor.go` | Modify — opening balance, validation, dedup | 8, 9 |
| `internal/modules/import/infrastructure/processors/owner_disbursement_import_processor.go` | Modify — opening balance, validation, dedup | 10 |
| `internal/modules/import/infrastructure/processors/expense_import_processor.go` | Modify/verify — owner linking, ledger | 11 |
| `internal/infrastructure/database/migrations/YYYYMMDD_*.sql` | New — `payment_type` column, `type` column | 8, 10 |
| `frontend/maagi-ui/src/features/rental/components/AccountSummaryCard.vue` | New | 4 |
| `frontend/maagi-ui/src/features/rental/components/LeasePaymentSummaryCard.vue` | New | 7 |
| `frontend/maagi-ui/src/locales/enhanced/en/` | Modify — arrears/penalty translations | 6, 7 |
| `frontend/maagi-ui/src/locales/enhanced/fr/` | Modify — French translations | 6, 7 |
| `test/fixtures/sample-imports/` | Modify — update sample ZIPs with opening_balance column | 8, 10 |

---

## 6. Estimated Effort

| Phase | Description | Effort | Parallelizable with |
|:-----:|-------------|:------:|:-------------------:|
| 1 | Renter account summary API | 2h | 2, 3, 7 |
| 2 | Payment history with fees | 1.5h | 1, 3, 7 |
| 3 | Enhanced urgency banner | 1h | 1, 2, 7 |
| 4 | Frontend summary card | 2h | 5, 7 |
| 5 | Frontend payment table with fees | 1.5h | 4, 7 |
| 6 | i18n (EN + FR) | 30min | — |
| 7 | Agency inline balance card | 3h | 1-6, 8-11 |
| 8 | Import: opening_balance processor | 2h | 7, 11 |
| 9 | Import: validation + dedup | 2h | 7, 11 |
| 10 | Owner disbursement opening_balance | 2.5h | 7, 11 |
| 11 | Expense import + ledger reconciliation | 3h | 7, 8-10 |
| **Total** | | **~21h** | |

---

## 7. Risk Mitigation

| Risk | Mitigation |
|------|-----------|
| Opening balance records distort existing reports | Filter by `payment_type` in report queries; display distinctly in UI |
| Duplicate import on retry | Dedup by `lease_id + due_date` with configurable behavior |
| Large CSV imports timeout | Existing async processing handles this; no change needed |
| Ledger posting after import creates inconsistencies | Reconciliation validation step; `skip_ledger=true` is safe default |
| `payment_type` column migration on large table | `ADD COLUMN ... DEFAULT ''` is fast in PostgreSQL (no table rewrite) |

---

## 8. Verification Plan

1. **Phase 1-3 (backend):** cURL smoke tests against local dev server; unit tests pass
2. **Phase 4-6 (frontend):** Manual testing in browser across both languages; Vitest passes
3. **Phase 7 (agency card):** Manual test on lease detail view with various payment states
4. **Phase 8-9 (import):** Upload test ZIP from `test/fixtures/sample-imports/` with opening balances; verify records created
5. **Phase 10 (owner import):** Same as 8-9 with owner disbursements ZIP
6. **Phase 11 (expenses):** Import expenses → post-ledger → verify ledger entries balance
7. **Full E2E:** Import all three types in order → verify renter portal shows arrears including opening balance → verify agency lease detail card shows correct totals → verify owner account reflects disbursement balance
