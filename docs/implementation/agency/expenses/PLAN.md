# Expenses Module — Implementation Plan

**Status**: Ready to start (Phase 1 kickoff pending approval)
**Date created**: 2026-04-11
**Source proposal**: [`docs/proposals/agency/expenses/holistic-expense-handling-proposal.md`](../../../proposals/agency/expenses/holistic-expense-handling-proposal.md)
**Live progress**: [`PROGRESS_TRACKER.md`](./PROGRESS_TRACKER.md)
**API guidelines**: [`docs/api/API_GUIDELINES.md`](../../../api/API_GUIDELINES.md)
**RLS inventory**: [`docs/implementation/security/dynamic-credentials/rls-table-inventory.md`](../../security/dynamic-credentials/rls-table-inventory.md)

---

## 1. Overview

This plan operationalizes the holistic expense handling proposal into shippable, testable, independently reviewable phases. Every phase has concrete tasks, deliverables, test requirements, and acceptance criteria. Every phase updates the progress tracker when it lands.

The proposal defines **11 phases** (1, 2, 2b, 3, 4, 5, 6, 7, 8, 9, 10, 11). This plan preserves that numbering so references stay stable across documents.

---

## 2. Engineering Principles (Non-Negotiable)

These apply to **every** phase. Deviations require an explicit decision-log entry in the progress tracker.

### 2.1 Test-backed code
- **Every** new domain type, service method, repository method, and handler ships with tests.
- Minimum coverage: unit tests for domain logic (100% of happy path + error branches), integration tests for repositories (real PostgreSQL via test container), handler tests for HTTP layer (success + 4xx + 5xx branches).
- E2E tests for every user-visible flow added to `internal/testing/e2e/api/`.
- No PR merges with failing or skipped tests. `make test-unit` and `make test-integration` must pass.
- Frontend: Vitest unit tests for composables/stores, Playwright E2E for role-based journeys.

### 2.2 API compliance
All HTTP endpoints **MUST** comply with `docs/api/API_GUIDELINES.md`:
- `presentation.SendSuccessResponse()` / `presentation.SendErrorResponse()` / `presentation.SendErrorResponseWithCode()` — no `c.JSON()`, no `gin.H{}` response construction.
- Standard response wrapper (`{success, message, data}`) for success, `{error, message, details, code}` for errors.
- Tenant extraction + user extraction from JWT context at the top of every handler (per handler template in guidelines §Appendix B).
- Tenant-scoped service calls — never `service.GetAll(ctx, filters)` without tenant ID.
- Pagination via `presentation.PaginatedData` wrapper with `total`, `page`, `limit`, `total_pages`, `has_next`, `has_previous`. Empty arrays, not null.
- Domain errors → mapped via `presentation.SendErrorResponseWithCode(c, 400, string(domainErr.Type), domainErr.Message, nil)`.
- Kebab-case URLs, plural resource nouns, no action verbs in URLs (except workflow transitions per guidelines §Action-Based URLs).
- Swagger/OpenAPI annotations on every handler.
- Every PR touching API code runs through the guideline's §Code Review Checklist.

### 2.3 Goose migrations
- **All** schema changes go through Goose migrations in `internal/infrastructure/database/migrations/`.
- Timestamp-prefixed filenames: `YYYYMMDDHHMMSS_description.sql`.
- Idempotent SQL (`IF NOT EXISTS` / `IF EXISTS`).
- Header comment: `-- Migration: <description>`, `-- Purpose: <business reason>`, `-- Date: YYYY-MM-DD`.
- No direct `psql` or `ALTER TABLE` outside migrations, no SQL inside Go code at startup.
- Every migration is reviewed for reversibility and RLS impact before merging.

### 2.4 Row-Level Security
- **Every** new table with `tenant_id` gets RLS enabled and a `tenant_isolation` policy in the same migration that creates the table.
- Pattern: `USING (tenant_id = app.current_tenant())`.
- **RLS inventory update is required**: every phase that adds or changes RLS policies MUST update `docs/implementation/security/dynamic-credentials/rls-table-inventory.md` in the same PR.
- Pre-auth lookups (if any) use SECURITY DEFINER functions, never disable RLS.

### 2.5 i18n
- Every customer-facing string is translated to **both** English and French in `src/locales/enhanced/{en,fr}/`.
- No hardcoded English in `.vue` files, composables, services, or notification templates.
- Category/status enums have translation keys (e.g. `expenses.category.maintenance`, `expenses.status.pending_approval`).

### 2.6 Agent delegation with oversight
- Research and targeted searches → `Explore` agent.
- Standalone code implementation tasks with clear boundaries → `backend-api-architect` or `vue-frontend-architect`.
- Multi-file coordinated work → `general-purpose` agent with a self-contained prompt.
- **Oversight rule**: after every fanned-out agent run, the main thread verifies the work by running tests, reading critical files, and updating the progress tracker. No agent result is accepted without verification.
- Parallel fan-out is allowed when tasks are truly independent (e.g. domain types + DB migration + HTTP routes). Sequential when one output feeds another.

---

## 3. Phase Dependency Graph

```
Phase 1 (Foundations)
    │
    ├──► Phase 2 (Ledger posting)
    │        │
    │        ├──► Phase 2b (Read-only ledger refactor)
    │        ├──► Phase 3 (Frontend — expenses)
    │        ├──► Phase 4 (Maintenance integration)
    │        ├──► Phase 5 (Recurring expenses)
    │        ├──► Phase 7 (Bulk import)
    │        │
    │        └──► Phase 6 (Tax module link) ◄── requires Phase 5
    │
    └──► Phase 8 (Owner advances)        ◄── requires Phase 1, 2, 2b, 3
            │
            └──► Phase 9 (Statement review & finalize)  ◄── requires Phase 2, 2b, 3, 8

Phase 10 (OCR)              ◄── requires Phase 3 (UI integration targets)
Phase 11 (Reporting)        ◄── requires all prior phases
```

Phases with no dependencies on each other can ship in any order after their prerequisites land. Every phase is feature-flagged behind `expenses_v2_enabled` so it can be rolled back independently.

---

## 4. Phase 1 — Foundations

### 4.1 Scope

Establish the `Expense`, `Vendor`, `VendorAccount` aggregates inside `internal/modules/financial/`. Reconcile with the existing `maintenance.contractors` concept per §4.4 of the proposal. Ship manual expense entry end-to-end (create → draft → submit → approve → mark-paid → void) without yet wiring ledger posting (that's Phase 2).

### 4.2 Tasks

**T1.1 — Research & alignment** (Explore agent, then manual review)
- Read the existing financial module layout to find the established patterns for domain/application/infrastructure/interfaces split.
- Identify `LedgerService` method signatures we'll extend in Phase 2 (no calls yet).
- Confirm the RLS policy pattern used by existing financial tables.
- Deliverable: a short research note appended to the progress tracker (≤300 words) documenting file paths and patterns to match.

**T1.2 — Domain types**
Files (new) under `internal/modules/financial/domain/`:
- `expense.go` — `Expense` aggregate per proposal §4.1 + status machine methods (`Submit`, `Approve`, `Reject`, `MarkPaid`, `Void`).
- `expense_category.go` — `ExpenseCategory` enum (22 values) + `BearerTypeForCategory()` helper.
- `expense_bearer.go` — `ExpenseBearerType` enum.
- `expense_status.go` — `ExpenseStatus` enum + valid-transition map.
- `expense_source.go` — `ExpenseSourceType` enum.
- `expense_events.go` — domain events: `ExpenseCreatedEvent`, `ExpenseSubmittedEvent`, `ExpenseApprovedEvent`, `ExpenseRejectedEvent`, `ExpensePaidEvent`, `ExpenseVoidedEvent`.
- `vendor.go` — `Vendor` aggregate + `VendorKind` enum + `VendorBankDetails` value object.
- `vendor_events.go` — `VendorCreatedEvent`, `VendorUpdatedEvent`, `VendorStatusChangedEvent`.
- `vendor_account.go` — `VendorAccount` aggregate + `VendorAccountStatus` enum + balance mutation methods.
- `expense_repository.go`, `vendor_repository.go`, `vendor_account_repository.go` — repository interfaces.

**T1.3 — Contractor reconciliation wiring**
- Modify `internal/modules/maintenance/application/services/contractor_service.go` → `CreateContractor` now also creates the `financial.vendors` row in the same DB transaction (UUID shared).
- Modify `internal/modules/maintenance/application/services/contractor_service.go` → `UpdateContractor` updates the vendor's identity fields in the same transaction.
- Modify `internal/modules/maintenance/application/services/contractor_service.go` → status transitions (`Activate`, `Deactivate`, `Suspend`, `Blacklist`) propagate to the vendor status.
- Add a repository method `ContractorRepository.GetContractorWithVendor` that joins both tables for the existing DTO shape.
- Every legacy endpoint under `/api/v1/maintenance/contractors` must return the same DTO as before (no breakage).

**T1.4 — Goose migrations**
In `internal/infrastructure/database/migrations/`:
- `20260411000009_create_financial_vendors_from_contractors.sql` — create `financial.vendors` with RLS, backfill from `maintenance.contractors` preserving UUIDs, set `vendor_kind='contractor'`.
- `20260411000010_add_vendor_kind_filter_indexes.sql` — composite indexes.
- `20260411000011_create_financial_vendor_accounts_table.sql` — `financial.vendor_accounts` with RLS.
- `20260411000012_create_financial_expenses_table.sql` — `financial.expenses` with RLS.
- `20260411000018_backfill_expenses_from_owner_expenses.sql` — copy `owner.owner_expenses` rows into `financial.expenses`, preserve IDs, idempotent.

Each migration includes header comment (purpose, date), `CREATE TABLE IF NOT EXISTS`, `ENABLE ROW LEVEL SECURITY`, `CREATE POLICY tenant_isolation`, indexes, and documentation comments.

**T1.5 — Repository implementations**
Files (new) under `internal/modules/financial/infrastructure/repositories/`:
- `expense_repository.go` — GORM implementation.
- `vendor_repository.go` — GORM implementation.
- `vendor_account_repository.go` — GORM implementation.

All queries scoped by tenant ID. Pagination uses `presentation.PaginationParams` from `internal/shared/presentation/pagination.go`.

**T1.6 — Application services**
Files (new) under `internal/modules/financial/application/services/`:
- `expense_service.go` — `Create`, `Update`, `Submit`, `Approve`, `Reject`, `MarkPaid`, `Void`, `AttachReceipt`, `RemoveReceipt`, `GetByID`, `List` (with filters per proposal §7.2).
- `vendor_service.go` — `Create` (rejects `vendor_kind=contractor`), `Update`, `GetByID`, `List`, `GetAccount`, `GetExpenses`.

Services emit domain events via the existing event bus. Services never call the ledger directly in Phase 1 (wiring happens in Phase 2). All methods take `tenantID domain.ID` as first arg after `ctx`.

**T1.7 — HTTP handlers + routes**
Files (new) under `internal/modules/financial/interfaces/http/handlers/`:
- `expense_handler.go` — complies with API_GUIDELINES Appendix B template. Routes:
  - `GET /api/v1/expenses` (paginated list, filters from §7.2)
  - `GET /api/v1/expenses/:id`
  - `POST /api/v1/expenses`
  - `PATCH /api/v1/expenses/:id`
  - `DELETE /api/v1/expenses/:id` (draft only → 204)
  - `POST /api/v1/expenses/:id/submit`
  - `POST /api/v1/expenses/:id/approve`
  - `POST /api/v1/expenses/:id/reject`
  - `POST /api/v1/expenses/:id/mark-paid`
  - `POST /api/v1/expenses/:id/void`
  - `POST /api/v1/expenses/:id/receipts`
  - `DELETE /api/v1/expenses/:id/receipts/:file_id`
  - `GET /api/v1/expenses/statistics`
- `vendor_handler.go`:
  - `GET /api/v1/vendors`
  - `GET /api/v1/vendors/:id`
  - `POST /api/v1/vendors`
  - `PATCH /api/v1/vendors/:id`
  - `GET /api/v1/vendors/:id/account`
  - `GET /api/v1/vendors/:id/expenses`

Route registration in `internal/modules/financial/presentation/routes/financial_routes.go` (or equivalent existing file).

Every handler:
- Extracts `tenant_id` + `user_id` from JWT context.
- Calls the tenant-scoped service method.
- Maps domain errors via `SendErrorResponseWithCode`.
- Returns the standard wrapper with appropriate HTTP code (201 for create, 204 for delete, 200 otherwise).
- Carries Swagger annotations.

**T1.8 — Tests**
- `expense_test.go`, `expense_category_test.go`, `expense_status_test.go`, `vendor_test.go`, `vendor_account_test.go` — unit tests for domain logic, status transitions, invariants.
- `expense_repository_integration_test.go`, `vendor_repository_integration_test.go` — against a test PostgreSQL container, verify tenant isolation.
- `expense_service_test.go`, `vendor_service_test.go` — service-level tests with mocked repositories.
- `expense_handler_test.go`, `vendor_handler_test.go` — handler tests with mocked services, covering success + 400 + 401 + 403 + 404 + 409 + 500.
- `contractor_service_vendor_sync_test.go` — verifies that `CreateContractor` atomically creates both rows and they share an ID.
- E2E: `internal/testing/e2e/api/expenses_e2e_test.go` with the draft → submit → approve → mark-paid → void happy path plus filter and pagination cases.

**T1.9 — Documentation updates**
- Update `docs/implementation/security/dynamic-credentials/rls-table-inventory.md` to list the three new tables (`financial.vendors`, `financial.vendor_accounts`, `financial.expenses`) with their policies.
- Update `docs/api/openapi.yaml` with the new endpoints (or leave a Swagger-generation task for the end of the phase).
- Append the T1.1 research note to the progress tracker.
- Update progress tracker with Phase 1 status → completed.

### 4.3 Acceptance criteria

- [ ] `make test-unit` passes with the new domain + service tests
- [ ] `make test-integration` passes with the new repository tests
- [ ] `make test-api` passes with the new handler tests
- [ ] E2E test `expenses_e2e_test.go` passes against a fresh migrated DB
- [ ] Every new table has RLS enabled and appears in the RLS inventory document
- [ ] Every new endpoint uses `presentation.SendSuccessResponse/SendErrorResponse` helpers — zero `c.JSON(...)` calls in the new handlers
- [ ] `POST /api/v1/maintenance/contractors` still returns the same DTO shape it returned before (contractor endpoint is non-breaking)
- [ ] Existing `owner.owner_expenses` rows appear in `financial.expenses` after the backfill migration runs on a seeded DB
- [ ] Linter clean (`make lint`)
- [ ] Progress tracker updated with the completion date and test result summary

### 4.4 Agent delegation for Phase 1

| Agent | Task | Parallel? |
|---|---|---|
| `Explore` | T1.1 research note | — |
| `backend-api-architect` | T1.2 domain types + T1.8 domain unit tests | Yes, fan out with T1.4 |
| `backend-api-architect` | T1.4 Goose migrations + backfill | Yes, fan out with T1.2 |
| `backend-api-architect` | T1.5 repositories + integration tests | After T1.2 + T1.4 land |
| `backend-api-architect` | T1.6 services + service tests | After T1.5 |
| `backend-api-architect` | T1.7 handlers + routes + handler tests | After T1.6 |
| `backend-api-architect` | T1.3 contractor reconciliation wiring + tests | After T1.6 |
| `general-purpose` | E2E test suite + T1.9 doc updates | After T1.7 + T1.3 |

Main thread responsibilities between agent runs:
- Read every file the agent created or modified, verify alignment with plan.
- Run `make test-unit` and `make build` locally before moving to the next agent task.
- Update progress tracker incrementally, not only at phase end.

---

## 5. Phase 2 — Ledger Posting

### 5.1 Scope
Wire accrual, payment, and void postings for expenses into `LedgerService`. Extend the ledger `account_type` CHECK to include `'vendor'`. Backfill ledger entries for historic approved expenses.

### 5.2 Tasks (summary — expanded when Phase 1 completes)
- Add ledger posting methods: `PostExpenseAccrual`, `PostExpensePayment`, `PostExpenseVoid`. Each produces a balanced transaction grouped under a single `TransactionID`.
- Add new `source_type` values: `expense_accrual`, `expense_payment`, `expense_void`.
- Migration `20260411000016_extend_ledger_entries_for_vendor.sql` — CHECK extension + indexes.
- Migration `20260411000019_backfill_ledger_entries_from_expenses.sql` — replay accruals for historically-approved expenses, idempotent via `accrual_transaction_id` column on `financial.expenses`.
- Wire `ExpenseService.Approve` → `LedgerService.PostExpenseAccrual`.
- Wire `ExpenseService.MarkPaid` → `LedgerService.PostExpensePayment`.
- Wire `ExpenseService.Void` → `LedgerService.PostExpenseVoid`.
- Wire `VendorAccount.Balance` updates as part of each posting.
- Update `OwnerStatementService` to read expense totals from the ledger (query by source_type).

### 5.3 Tests
- Unit tests on the new ledger methods with mocked repositories verifying balanced-transaction invariants (sum of legs = 0 within the transaction).
- Integration tests verifying that the ledger entries, vendor account balance, and owner account balance all agree after each operation.
- Regression test: the existing `PostRentPaymentDoubleEntry` test suite still passes unchanged.
- E2E test: create expense → approve → verify ledger + vendor balance → mark-paid → verify cash out leg → void → verify reversal.

### 5.4 Acceptance criteria
- Every approved expense produces a matching ledger transaction with 0 net sum.
- Every paid expense clears the vendor payable.
- Every voided expense posts a mirror transaction with `source_type='expense_void'`.
- Backfill runs idempotently on a seeded DB.
- `financial.owner_accounts` balance matches net-of-expenses on synthetic owner statements within 1 XOF (rounding tolerance).

---

## 6. Phase 2b — Read-Only Ledger Refactor

### 6.1 Scope
Introduce `LedgerAdjustment` aggregate + service. Retire `PostLedgerEntryModal.vue` and all manual ledger-post endpoints. Route former manual credit/debit/payout endpoints through `LedgerAdjustmentService` or `OwnerPayout`. Ledger detail view becomes read-only with drill-down.

### 6.2 Tasks (summary — expanded when Phase 2 completes)
- `LedgerAdjustment` domain type + repository + service + handler + routes.
- Approval workflow (draft → pending → approved → posted, with reversal).
- Four-eyes threshold from tenant config.
- Migration `20260411000015_create_financial_ledger_adjustments_table.sql` with RLS.
- Delete `PostLedgerEntryModal.vue`. Replace with `RecordAdjustmentView.vue`.
- Reroute existing manual owner-credit/debit/payout endpoints through the adjustment service (non-breaking DTO, but internal pathway changes).
- Enforce the invariant `COUNT(*) FROM ledger_entries WHERE source_id IS NULL = 0` in a runtime health check.

### 6.3 Tests
- Unit tests for `LedgerAdjustment` domain logic (balanced invariant, approval flow, reversal).
- Integration test proving that no ledger entry can be written with `source_id IS NULL` after this phase.
- Regression: existing invoice/payment flows unchanged.

---

## 7. Phase 3 — Frontend (Expenses)

### 7.1 Scope
Vue feature module under `frontend/maagi-ui/src/features/expenses/`. List + detail + create views, tabs on owner/property/lease, document-hub integration, notifications, role gates, mobile-first record form.

### 7.2 Tasks (summary)
- Feature module scaffolding per proposal §9.1.
- Views: `ExpenseListView`, `ExpenseDetailView`, `RecordExpenseView`, `VendorListView`, `VendorDetailView`.
- Components: `ExpenseCard`, `ExpenseStatusBadge`, `ExpenseBearerPicker`, `ExpenseCategoryPicker`, `ExpenseFilterBar`, `ExpenseApprovalActions`, `ExpenseTimeline`, `ReceiptDropzone`, `ReceiptThumbnailGrid`, `VendorAutocomplete`, `VendorAccountBalance`.
- Composables: `useExpenseFilters`, `useExpensePermissions`, `useExpenseTotals`.
- Services: `expenseApi.ts`, `vendorApi.ts` (no mock fallbacks — real endpoints only).
- Stores: `expensesStore.ts` (Pinia).
- Cross-feature integration tabs on owner/property/lease detail views.
- Document Hub entity-type filter `expense`.
- i18n: `locales/enhanced/{en,fr}/expenses.json`, `vendors.json`.
- Role-based visibility matrix from proposal §9.5.
- Notification templates from proposal §9.6.
- Mobile-first record form with camera capture.
- Accessibility: WCAG 2.1 AA via Playwright suite.

### 7.3 Tests
- Vitest unit tests for every composable and store action.
- Component tests for forms (validation, bearer picker, category picker).
- Playwright E2E per role for the full draft → approved → paid flow.
- Accessibility suite passes.

---

## 8. Phase 4 — Maintenance Integration

### 8.1 Scope
Add `WorkOrderCompletedEvent` emitted from `WorkOrder.Complete()`. Event handler in the financial module creates an `Expense` with `source_type=work_order`, `bearer_type=owner` (configurable), `amount=work_order.ActualCost`, `vendor_id=work_order.ContractorID`. Auto-generated-expense card on work order detail view.

### 8.2 Tasks (summary)
- Domain event `WorkOrderCompletedEvent` in maintenance module.
- Handler `WorkOrderCompletedExpenseCreator` in financial module subscribing to the event.
- Per-tenant config for auto-approval threshold and default bearer.
- UI: expense link card on work order detail page.
- Tests: unit (handler), integration (event propagation end-to-end), E2E (complete work order → verify expense appears).

---

## 9. Phase 5 — Recurring Expenses

### 9.1 Scope
`RecurringExpenseSchedule` domain aggregate + repository + service. New cron job `RecurringExpenseGenerationCron` in `FinancialScheduler`. UI for managing schedules, failure notifications, auto-pause after 5 failures.

### 9.2 Tasks (summary)
- Domain + migration `20260411000013_create_financial_recurring_expense_schedules.sql`.
- Scheduler job added to `FinancialScheduler` with default cron `0 30 6 * * *`.
- Failure handling + auto-pause per recurring-invoice pattern.
- Service + handler + routes:
  - `GET /api/v1/expenses/schedules`
  - `POST /api/v1/expenses/schedules`
  - `PATCH /api/v1/expenses/schedules/:id`
  - `POST /api/v1/expenses/schedules/:id/pause`
  - `POST /api/v1/expenses/schedules/:id/resume`
- UI: `RecurringSchedulesView`, `RecurringScheduleForm`.
- Tests include a fast-clock test that advances time to trigger the job.

---

## 10. Phase 6 — Tax Module Link

### 10.1 Scope
Tax installment due event → expense creation handler. Tax payment → mark expense paid.

### 10.2 Tasks (summary)
- Domain event `TaxInstallmentDueEvent` from tax module.
- Handler creates `Expense{category=property_tax, bearer=owner, source_type=tax}`.
- Reverse link: marking the tax installment as paid marks the linked expense as paid.
- Tests: unit + integration covering both directions.

---

## 11. Phase 7 — Bulk Import

### 11.1 Scope
`ExpenseImportProcessor` alongside the existing three import processors. CSV schema with validation.

### 11.2 Tasks (summary)
- New processor in `internal/modules/import/infrastructure/processors/`.
- CSV columns per proposal §6.5.
- Idempotent: skips rows matching an existing `(tenant_id, vendor_id, reference, incurred_date)` tuple.
- Validation using the same domain rules as manual entry.
- Tests cover happy path, duplicates, validation failures, and partial-failure rollback.

---

## 12. Phase 8 — Owner Advances

### 12.1 Scope
`OwnerAdvance` aggregate, disbursement + recoupment wiring in `PaymentService.RecordRentPayment`, owner-portal request flow, admin approval screen, exposure report, notifications.

### 12.2 Tasks (summary)
- Domain: `OwnerAdvance`, `AdvanceRecoupmentEntry`, `RecoupmentMode` enum, status machine.
- Migration `20260411000014_create_financial_owner_advances_table.sql`.
- `OwnerAdvanceService` with `Request`, `Approve` (disburses + posts ledger), `Reject`, `WriteOff`.
- Modify `PaymentService.RecordRentPayment` to check for open advances and split the owner-credit leg accordingly (FIFO drain for multiple open advances).
- Endpoints:
  - Agency (nested): `GET/POST/PATCH/...  /api/v1/owners/:owner_id/advances[/:id][/approve|/reject|/write-off|/ledger]`
  - Agency aggregate: `GET /api/v1/owners/advances`, `/statistics`, `/aging`
  - Owner portal: `GET/POST /api/v1/owners/me/financial/advances[/:id[/recoupments]]`
- UI: owner portal advance request form, agency admin review screen, advance list/detail views, exposure dashboard card.
- Notifications: requested, approved, recouped, fully_recouped.
- Tests include payment-with-recoupment scenarios (full, percentage, fixed modes; commission handling preserved).

---

## 13. Phase 9 — Statement Review & Finalize

### 13.1 Scope
Statement lifecycle (`draft → pending_review → finalized → sent`), review-and-edit UI, ledger-sourced statement generation, deferral/annotation/dispute actions.

### 13.2 Tasks (summary)
- Migration `20260411000020_add_owner_statement_review_fields.sql` — status, snapshot columns, deferral linkage.
- `OwnerStatementService.GenerateStatement` reads from the ledger, not from `owner.owner_expenses`.
- Review actions: `Defer`, `Annotate`, `Split`, `Dispute`, `AddAdjustment` (via `LedgerAdjustmentService`).
- UI: `StatementReviewView` with per-line actions, refresh-from-ledger button, preview.
- Event `OwnerStatementFinalizedEvent`.
- Tests: full review flow, finalization snapshot immutability, ledger-source consistency.

---

## 14. Phase 10 — Generic OCR Capability

### 14.1 Scope
Shared OCR service at `internal/shared/infrastructure/ocr/`. Self-hosted PaddleOCR + TrOCR sidecar. `ocr.ocr_jobs` + `ocr.ocr_cache` tables. `OCRUploader.vue` shared component. Initial wiring into expenses, payments, and maintenance.

### 14.2 Tasks (summary)
- Go package with provider interface, extractors, cache.
- Sidecar container under `docker/ocr/` (Dockerfile + docker-compose).
- Migrations: `create_ocr_schema.sql`, `create_ocr_jobs_table.sql`, `create_ocr_cache_table.sql`.
- WebSocket push on `ocr.job.completed`.
- Shared Vue component `OCRUploader.vue`.
- Wire into expense recording, cheque payment capture, maintenance estimate/invoice upload.
- Prometheus metrics from the sidecar wired into Grafana.
- Feature flag per tenant.
- Tests: Go unit tests for the cache and extractors, integration tests against a running sidecar (marked `//go:build integration`).

---

## 15. Phase 11 — Reporting & Dashboards

### 15.1 Scope
Expense statistics endpoint, dashboard KPIs, advance exposure dashboards, OCR cost reporting, vendor payables aging.

### 15.2 Tasks (summary)
- Read models for dashboards (materialized views or computed-on-demand with caching).
- New endpoints under `/api/v1/expenses/statistics`, `/api/v1/owners/advances/statistics`, `/api/v1/vendors/:id/account/aging`.
- Dashboard cards for agency, financial, and property-manager profiles.
- Tests: query correctness, aggregation edge cases, timezone handling.

---

## 16. Cross-Cutting Concerns

### 16.1 Security checklist per phase
- [ ] Tenant extraction at the top of every new handler
- [ ] Service methods take `tenantID` as first arg after context
- [ ] RLS enabled on every new table with `tenant_id`
- [ ] RLS inventory updated
- [ ] Permission checks on mutating operations
- [ ] No SQL string concatenation
- [ ] No sensitive data (bank details, tax IDs) in logs

### 16.2 Observability
- Structured logs (zap) for every service method with tenant/user/operation fields
- Prometheus metrics for expense creation rate, approval latency, advance exposure
- Traces propagated through the OCR sidecar

### 16.3 Feature flags
`expenses_v2_enabled` in `configs/features/feature_flags.json`. Default off in existing tenants, on for new tenants after Phase 3 ships.

### 16.4 Rollback strategy
Every phase is independently rollback-able:
- Phase 1 is non-breaking (new tables, new endpoints, contractor endpoints unchanged)
- Phase 2 is the first ledger-touching phase; rollback means reverting the posting calls and leaving expenses unchanged in `financial.expenses`
- Later phases can be disabled by flipping the feature flag off

---

## 17. Risk Register

| ID | Risk | Likelihood | Impact | Mitigation |
|---|---|---|---|---|
| R1 | Contractor backfill leaves orphaned records | Low | Medium | Idempotent migration, dry-run on staging first, verify row counts match |
| R2 | Ledger backfill produces unbalanced transactions | Medium | High | Test on seeded DB first, health check post-migration verifies 0-sum per transaction |
| R3 | Phase 2 wiring breaks existing rent-payment flow | Low | Very High | Regression suite on `PostRentPaymentDoubleEntry`, feature-flag gate for new posting methods |
| R4 | Statement ledger-query performance regression | Medium | Medium | Add indexes on `(account_id, account_type, occurred_at, source_type)`, benchmark before/after |
| R5 | OCR sidecar container memory leak | Medium | Low | Restart policy + Prometheus alert on RSS |
| R6 | Owner advance recoupment math edge cases (multiple open, partial, with commission) | High | High | Extensive table-driven tests, property-based tests for FIFO drain invariants |
| R7 | Frontend i18n drift (EN ahead of FR) | Medium | Low | CI check: every key in `en/*.json` must exist in `fr/*.json` |
| R8 | RLS inventory drift | Medium | Medium | PR template reminder, CI check that every new `tenant_id` column triggers an RLS policy and inventory update |

---

## 18. Definition of Done (Phase-level)

A phase is done when:
1. All tasks in the phase's task list are complete
2. All acceptance criteria are met
3. Tests pass locally and in CI (`make test-unit`, `make test-integration`, `make test-api`, frontend `npm run test:unit`, `npm run test:e2e`)
4. `make lint` and `npm run lint` are clean
5. RLS inventory is updated if the phase added tables
6. OpenAPI spec is updated if the phase added endpoints
7. Progress tracker reflects completion with date, test summary, and any deviations logged
8. A brief phase retrospective is appended to the progress tracker (what went well, what surprised us, what we'd do differently)

---

## 19. Glossary

- **Accrual** — the ledger entry posted when an expense is approved (recognizes the liability)
- **Bearer** — who bears the cost of an expense (owner, renter, agency, pass-through)
- **Counterparty** — the other side of a balanced ledger transaction
- **Recoupment** — automatic deduction of an outstanding owner advance from a future rent receipt
- **Source type** — the origin of a ledger entry (invoice, payment, expense_accrual, etc.)
- **Transaction ID** — the UUID grouping all legs of a balanced ledger transaction
- **Void** — a reversing ledger transaction for a previously-approved expense
