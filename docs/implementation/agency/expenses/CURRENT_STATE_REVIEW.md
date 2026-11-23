# Expenses — Current Implementation Review

**Date**: 2026-04-10
**Branch**: `fix/agency-bugs`
**Scope**: Review of how expenses are currently handled across backend domain, database, API, document assembly, and frontend.

---

## Backend — Domain & Storage

**Domain entity**: `OwnerExpense` at `internal/modules/owner/domain/financial.go:109-136`

- Fields: `StatementID`, `PropertyID`, `Amount` (`domain.Money` JSONB), `ExpenseType`, `Category`, `InvoiceReference`, `InvoiceDate`, `VendorName`, `VendorID`, `IsApproved`, `ApprovedBy`, `ApprovedAt`, `Notes`, `Metadata`
- Enum `OwnerExpenseType` (`financial.go:216-227`): `maintenance, repair, insurance, utility, tax, fee, commission, other`
- Expenses are **children of owner statements** — `OwnerStatement.Expenses []OwnerExpense` with `AddExpense()` / `RecalculateAmounts()` helpers (only approved expenses count toward totals)

**Database**: `owner.owner_expenses` (`20250828120005_owner_tables.sql:133-155`, extended by `20260318000007` + `20260318000008`)

- Columns include status workflow (`pending/approved/paid/rejected`), `receipt_url`, `is_recurring`, `recurrence_pattern`, approval audit fields, `tenant_id` with RLS policy
- FK `statement_id → owner.owner_statements(id) ON DELETE SET NULL`

---

## Backend — Application & API

**Service**: `FinancialIntegrationService` (`internal/modules/owner/application/services/financial_integration_service.go`)

- `RecordExpense()` (line 249): creates expense, auto-approves if `RequiresApproval=false`, then calls `statement.RecalculateAmounts()`
- `ApproveExpense()` (line 319): flips `IsApproved` — **TODO at line 332: event publishing not implemented**

**HTTP endpoints** (`owner_routes.go:185-186`, handlers at `owner_financial_handler.go:461-590`):

- `POST /api/v1/owners/:id/statements/:statement_id/expenses` — record expense
- `PUT /api/v1/owners/expenses/:expense_id/approve` — approve

**Events declared but unpublished**: `ExpenseRecordedEventType`, `ExpenseApprovedEventType` in `financial_events.go:27-28`

---

## Integration Points

- **Owner statements (PDF)**: `owner_statement_assembler.go:158-182` calls `financialRepo.GetExpensesByPeriod()`, renders line items with date/description/amount and a `totalExpenses` aggregate. Controlled by `IncludeExpenseBreakdown` flag on `OwnerStatementService`.
- **Account ledger**: **No connection.** See [Account Ledger — No Connection](#account-ledger--no-connection) below.
- **Maintenance**: No link. `work_order_id` is not stored on expenses; work order completion does not auto-create an expense.
- **Vendors**: `VendorID` FK column exists but there's no Vendor domain entity — only `VendorName` string is populated in practice.
- **Reporting**: Aggregation happens only through statement rendering; no dedicated analytics endpoint.

---

## Account Ledger — No Connection

The ledger module (`internal/modules/financial/`) is fully functional and wired for other flows, but **owner expenses never post to it**. Expenses and the ledger operate as two independent sub-systems.

### Ledger module overview

- **Location**: `internal/modules/financial/` (not a separate top-level module; lives inside the existing financial module)
- **Domain entities**: `LedgerEntry`, `RenterAccount`, `OwnerAccount`, `AgencyAccount`
- **Tables** (`financial` schema):
  - `financial.ledger_entries` — unified double/triple-entry ledger
  - `financial.renter_accounts`, `financial.owner_accounts`, `financial.agency_accounts`
- **Services**: `LedgerService` (posting), `OwnerAccountService`, `AgencyAccountService`

### What the ledger *is* wired for

| Flow | Auto-posted? | Mechanism |
|------|--------------|-----------|
| Invoice created | ✅ Yes | `InvoiceService` posts charge entry to renter account |
| Payment recorded | ✅ Yes | `PaymentService` triple-entry: renter credit + owner credit + agency credit |
| Owner credits/debits/payouts | ⚠️ Manual only | REST endpoints + `PostLedgerEntryModal.vue` |
| Agency income/expenses | ⚠️ Manual only | REST endpoints |
| **Owner expenses** | ❌ **Not wired** | — |

### Evidence of the missing link

1. **No ledger calls from the owner module** — `FinancialIntegrationService.RecordExpense()` (`financial_integration_service.go:249`) and `ApproveExpense()` (line 319) never import or call `LedgerService.PostEntry()`. Expense recording stops at `statement.RecalculateAmounts()`.
2. **No event handler subscribes to expense events** — grep for `ExpenseRecorded` / `ExpenseApproved` in `internal/modules/financial/` returns zero results.
3. **Events are declared but not published** — `ExpenseRecordedEventType` / `ExpenseApprovedEventType` in `financial_events.go:27-28` are never dispatched (see gap #4 in the main gaps list). `ApproveExpense()` has a literal `// TODO: Publish expense approved event` at line 332.
4. **No `SourceType='expense'` entries** — `ledger_entries` has `source_type`/`source_id` columns used for audit traceability (invoice, payment, manual), but no code path ever writes an entry with an expense source.
5. **Ledger docs omit expenses** — `docs/implementation/agency/ledger/IMPLEMENTATION_PLAN.md` Phases 1–4 cover inline actions, agency account, invoice/payment integration, and batch wizard. Expenses are not mentioned. `PROGRESS_TRACKER.md:471` explicitly notes "agency income/expense handlers were not affected".

### Consequence

Owner expenses are summed into the **owner statement total** (affecting the net payout figure shown on PDFs) but leave **no accounting trail** in the ledger. There is no GL-style record of:

- A debit against the owner's account when an expense is recorded against their property
- A corresponding credit to the agency (for commission/fee expenses) or to a vendor payable account
- Double-entry reconciliation between the statement total and the owner account balance

In practice this means the `financial.owner_accounts` balance and the net payable on the owner statement can diverge, and expenses cannot be audited through the ledger.

---

## Frontend

Components under `frontend/maagi-ui-final/src`: `components/properties/ExpenseList.vue`, `RecordExpenseModal.vue`, `views/RecordExpensePage.vue`, plus `services/expenseApi.ts` and `types/expense.ts`.

**Frontend is ahead of the backend**: `expenseApi.ts` calls endpoints that don't exist on the server:

- `GET /expenses`
- `GET /expenses/statistics`
- `GET /expenses/tax-deductible?year=`
- `GET /expenses/budgets`
- `POST /expenses/:id/reject`
- Receipt upload endpoints

The service falls back to mock data when these 404, masking the gap.

---

## Gaps

1. **No standalone expense resource** — expenses can only be created *under a statement*. No `GET /expenses`, no list/filter/search on the backend.
2. **Receipt attachments**: schema has a single `receipt_url` column; no upload handler, no multi-document support (frontend `ExpenseDocument[]` has no backend counterpart).
3. **Approval workflow incomplete**: no reject endpoint, no authorization check on who can approve, no rejection reason, no state machine — just an `IsApproved` bool. DB supports `pending/paid/rejected` statuses but domain ignores them.
4. **Events not published** — `RecordExpense` / `ApproveExpense` never publish their declared event types, so downstream modules (notifications, reporting) can't react.
5. **Recurring expenses**: `is_recurring` / `recurrence_pattern` columns exist but the domain struct has no fields for them and no scheduler generates them.
6. **Tax deductibility**: frontend has a `getTaxDeductibleExpenses()` view; backend has no `IsTaxDeductible` field.
7. **Budgets**: entirely frontend-only, no backend persistence.
8. **No maintenance → expense pipeline**: completed work orders don't surface as expenses against the owner statement.
9. **No vendor entity**: `VendorID` is dead weight without a `vendors` table/domain.
10. **Category is a free-form string** on the backend while the frontend enumerates 12 categories — no validation or i18n mapping.

---

## Summary

The backend has a **minimal but working** expense module scoped tightly to owner statements: record → approve → include in statement PDF. The domain model, RLS, and statement roll-up are solid. Everything beyond that (standalone listing, receipts, rejection, recurring, tax, vendor linkage, maintenance integration, events, budgets, **and ledger posting**) is either stubbed, frontend-only with mock fallbacks, or missing entirely.

The most structurally significant gap is the **absence of any link to the account ledger** — expenses affect statement totals without producing accounting entries, so the `financial.owner_accounts` balance and the owner statement net payout can drift apart and expenses cannot be audited through the GL.

---

## Key File References

| Layer | File | Lines |
|-------|------|-------|
| Domain entity | `internal/modules/owner/domain/financial.go` | 109-136 |
| Expense type enum | `internal/modules/owner/domain/financial.go` | 216-227 |
| Statement roll-up | `internal/modules/owner/domain/financial.go` | 406-413 |
| Events (declared) | `internal/modules/owner/domain/financial_events.go` | 27-28 |
| Repository interface | `internal/modules/owner/domain/repository.go` | 70-74 |
| Service — RecordExpense | `internal/modules/owner/application/services/financial_integration_service.go` | 249 |
| Service — ApproveExpense | `internal/modules/owner/application/services/financial_integration_service.go` | 319-332 |
| HTTP handlers | `internal/modules/owner/interfaces/http/handlers/owner_financial_handler.go` | 461-590 |
| Routes | `internal/modules/owner/presentation/routes/owner_routes.go` | 185-186 |
| Statement assembler | `internal/modules/documents/application/services/assemblers/owner_statement_assembler.go` | 158-182 |
| Migration (base) | `internal/infrastructure/database/migrations/20250828120005_owner_tables.sql` | 133-155 |
| Migration (statement link) | `internal/infrastructure/database/migrations/20251021000002_create_owner_financial_tables.sql` | 269-295 |
| Migration (tenant_id + RLS) | `internal/infrastructure/database/migrations/20260318000007_*.sql` | — |
| Migration (missing columns) | `internal/infrastructure/database/migrations/20260318000008_*.sql` | — |
