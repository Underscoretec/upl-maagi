# Owner Statements Unification — Follow-up Backlog

**Date created:** 2026-05-28
**Phase D deliverable:** D.7
**Companion:** `progress-tracker.md`, `decisions.md`, `implementation-plan.md`

## Revision History

| Date       | Change |
|------------|--------|
| 2026-05-28 | Initial entry created by Phase D verification agent. |
| 2026-05-28 | F7 added — FE PDF-download consolidation. Same-day fix shipped: the two Owner views (`OwnerStatementsView.vue`, `OwnerStatementDetailView.vue`) now use the same `GET /owners/:id/statements/:id/pdf` blob-fetch pattern as `StatementsView.vue`, mirroring the Finance flow. Eliminated the `window.open(document_path)` mechanism that 404'd on stale URLs. Status-gated download button (`issued`/`finalized`/`sent`) replaces the `v-if="document_path"` gate. |
| 2026-05-28 | F8 added — Owner statement detail page now embeds the canonical PDF inline instead of the structured HTML cards that hid the obligation side (rent due / unpaid). Same-day fix shipped. Side benefit: removed 21 pre-existing TS errors. |
| 2026-05-28 | F9 added — Move attribution mode to JSONB + grouped endpoint. Shipped same day. See entry below. |
| 2026-05-28 | F10 shipped — Dropped `owner.owner_rental_incomes` cache-aside write paths. `GetStatement` now projects rental incomes from the aggregator on demand; `OnRentPaymentReceived` no longer calls `CreateRentalIncome`. Table and repo interface left in place (pruned with F11). |
| 2026-05-28 | F11 added — Deferred prune of `owner.owner_rental_incomes` table and dead repo methods, gated on F10 being live one billing cycle. |
| 2026-05-28 | F3 promoted to bug and shipped — root cause: `financial/domain/expense.go` published `"expense.approved"` but `event_subscribers.go` subscribed to `"owner.financial.expense_approved"` (type mismatch). `OnExpenseApproved` bridge never fired in production. Fix: deleted the bridge, added `ExpenseReader` interface to aggregator, implemented `OwnerExpenseReader` in financial infrastructure layer. All three read paths (GenerateStatement, GetStatement, GetAnnualStatement) now project expenses from `financial.expenses` directly. |
| 2026-05-28 | F12 added — Deferred drop of `owner.owner_expenses` table (write path removed by F3; table safe to prune after one billing cycle). |
| 2026-05-28 | F1 scope updated — inline fallback path now covers both rental-income and expense projections since both have moved into the aggregator. |
| 2026-05-29 | F4 backend shipped — Phase 1 (`GET /api/v1/owners/me/statements`) + Phase 2 (`GET /api/v1/owners/me/statements/preview`) implemented. FE pending. |

---

These items were intentionally deferred during Phases A–D. They are not bugs — the system is correct and consistent in its current state. Each item below represents a planned cleanup or feature extension.

---

## F1 — Delete the assembler's inline fallback path

**Origin:** Phase A deviation — the 8 original assembler-package tests were NOT deleted when the aggregator was extracted. The agent kept them as fallback-path regression coverage.

**Current state:** `OwnerStatementAssembler.AssembleData` has two code paths:
1. Aggregator-driven (production): `projectSnapshotToTemplateData(...)` — the correct path. Both rental incomes (F10) and expenses (F3) now flow through this path.
2. Inline fallback (safety net + legacy tests): the original per-payment loop still runs when the aggregator is nil.

**Scope update (F3):** the assembler's inline fallback now covers both rental-income and expense projections since both have moved to the aggregator. The fallback is only reached when `SetAggregator` has not been called, which cannot happen in production (bootstrap always calls it at both call sites).

**Effort:** small. Once a production deploy confirms the aggregator-driven path is stable (Phase B / C / F3 have been live for at least one billing cycle), delete the inline fallback and the 8 fallback-path tests in `owner_statement_aggregation_test.go`.

**Risk:** low — the inline path is only reachable when `SetAggregator` hasn't been called. Bootstrap always calls `SetAggregator`.

---

## F2 — Wire `GetOwnerStatementAttributionMode` into Phase B + C call sites

**Origin:** Phase A.5 added `AttributionMode` to `AggregateOptions` and `GetOwnerStatementAttributionMode` to `TenantRepository`, but Phase B and C call `aggregator.Aggregate(ctx, tenantID, ownerID, period, AggregateOptions{})` with a zero-value `AggregateOptions`. Zero value maps to `clearance` mode (correct default), but tenant-configured `deposit` mode is silently ignored.

**What to wire:**
- `OwnerStatementService.populateStatementData` — read the attribution mode from `tenantRepo.GetOwnerStatementAttributionMode(ctx, tenantID)` before calling the aggregator.
- `OwnerPortalService.populateRecoveryFromAggregator` — same: read and pass the mode once per `GetAnnualStatement` call (not per-month loop iteration).
- The `TenantRepository` interface is already implemented (`GormTenantRepository.GetOwnerStatementAttributionMode` returns `"clearance"` on error — safe default).

**Effort:** small. Two call sites to update, no schema changes.

**Prerequisite:** the admin-UI setting (F6 below) should ship first, or the tenant must be updated directly in DB, or a migration must set a non-clearance default for test purposes.

---

## F3 — Move expense aggregation into the aggregator  ✅ DONE 2026-05-28

**Origin:** Phase B kept the `TotalExpenses` ledger override because expenses weren't aggregator-owned yet. Additionally confirmed as a **production bug**: `financial/domain/expense.go` published `"expense.approved"` while `event_subscribers.go` subscribed to `"owner.financial.expense_approved"` — a permanent type mismatch meaning `OnExpenseApproved` never fired and `financial.expenses` rows never reached owner statements.

**Root cause confirmed via DB:** tenant `d0cfb0c3-9498-415b-8e66-dfafc5a6c0bd`, owner `87385b41-722e-4662-a135-fdc71cc477e3`, expense `63c4af2c-07e5-44a4-93d3-5c331bdd42ed` (44 000 XOF, status=approved) existed in `financial.expenses` but was absent from all owner statements.

**What shipped:**

1. **`ExpenseReader` interface + aggregator integration** (`aggregator/owner_statement_aggregator.go`): `ExpenseLine` struct extended with `ID`, `Category`, `VendorName` fields. `FinancialExpenseRow` projection struct and `ExpenseReader` interface added. `NewOwnerStatementAggregator` now accepts `expenseReader ExpenseReader` as the 6th parameter (before logger). `Aggregate` calls `expenseReader.ListByOwnerInPeriod` and populates `snap.Expenses` and `snap.Totals.TotalExpenses`. Nil-safe: aggregator skips expense projection when the reader is nil (backward-compat for unit tests).

2. **`OwnerExpenseReader` implementation** (`financial/infrastructure/repositories/owner_expense_reader.go`): queries `financial.expenses` with RLS-preserving `database.GetDB(ctx, db)`. Status filter: `approved` and `paid` only. Date anchor: `incurred_date BETWEEN period.Start AND period.End`. Attribution: `bearer_type='owner' AND bearer_id=ownerID` OR `property_id IN (SELECT id FROM property.properties WHERE owner_id=ownerID AND tenant_id=tenantID)`. Uses `TO_CHAR` for pre-formatted dates and `(total_amount->>'amount')::BIGINT` for JSONB money extraction.

3. **Three read paths updated** (`owner_statement_service.go`): `populateStatementData` (Path B: GenerateStatement) now makes a single aggregator call that populates both income and expense rows; `GetStatement` (Path C) projects expenses from the aggregator snapshot via `projectExpensesFromSnapshot`. `owner_portal_service.go` (Path D: GetAnnualStatement) accumulates expense rows from each monthly aggregator snapshot with deduplication and builds `statement.Expenses []ExpenseCategory` and `statement.ExpenseTotals`.

4. **Dead bridge deleted**: `OnExpenseApproved` method (84 lines) removed from `FinancialIntegrationService`. Helpers `mapToOwnerExpenseType` and `publishExpenseRecordedEvent` also removed (only called by the bridge). `ExpenseRecordedEventType` and `ExpenseApprovedEventType` subscriptions removed from `EventSubscriberRegistry.registerFinancialEventHandlers`.

5. **Bootstrap wired** (`cmd/api/bootstrap/modules/owner.go`, `documents.go`): `financialRepos.NewOwnerExpenseReader(app.DB)` passed to `NewOwnerStatementAggregator` at both call sites.

6. **Dead tests removed**: `TestExpenseApprovalWorkflow` and `TestExpenseTypeMappingIntegration` (integration_tests), `TestFinancialIntegrationService_OnExpenseApproved` and `TestFinancialIntegrationService_OnExpenseApproved_ExpenseTypeMapping` (services unit tests) — all tested the dead bridge.

**Table preserved:** `owner.owner_expenses` DDL is unchanged. Existing rows remain; the write path (via the dead bridge) is removed. Pruned with F12.

**Wire format:** unchanged. `GET /owners/:id/statements/:id` response `expenses[]` field is now aggregator-projected instead of DB-loaded from `owner.owner_expenses`, but field names and types are identical.

---

## F4 — Owner-portal monthly statement view (Q5)  ✅ DONE 2026-05-29 (backend)

**Origin:** decisions.md Q5 ("Owner-portal monthly view") was deferred with the note: "Phase 2 (future, out of scope): a live preview monthly view in the portal — run the aggregator on demand for the current period, no DB write."

**Backend shipped:**

- **Phase 1** `GET /api/v1/owners/me/statements` — paginated list of persisted `owner.owner_statements` rows, scoped to the authenticated owner via `getOwnerIDFromUserContext`. Supports `page`, `limit` (max 100), `period_start`/`period_end` (ISO date), `payment_status`, `sort_by`/`sort_order`. Draft and superseded statements are hidden by default (owner-visible only on `?payment_status=draft`). Routes through `OwnerStatementService.GetOwnerStatements` → `FinancialRepository.GetStatementsByOwner` with the new `ExcludePaymentStatuses []string` filter field.

- **Phase 2** `GET /api/v1/owners/me/statements/preview?period=YYYY-MM` — read-only live snapshot for the requested calendar month. No DB write. Calls `OwnerPortalService.GetMyStatementPreview` which resolves the attribution mode from `AttributionModeProvider` then delegates to the canonical aggregator. Returns `is_preview: true` wire flag so the FE can render an "unfinalized" banner. Returns 200 with zero totals on empty data, never 404.

**Auth model:** both endpoints enforce self-attribution via `getOwnerIDFromUserContext` (JWT `user_id` → owner lookup via `OwnerRepository.GetByUserID`). No URL-param owner ID accepted.

**FE pending:** list view component and preview component in `OwnerStatementsView.vue` not yet built.

**Prerequisite Phase 2:** the assembler's inline fallback (F1) should be removed so the aggregator is the single, well-tested path.

---

## F5 — Drop `owner.owner_rental_incomes` rows entirely (Q3)  ✅ DONE 2026-05-28

**Origin:** decisions.md Q3. Once the aggregator is the source of truth, persisting `OwnerRentalIncome` child rows is redundant cache.

**Audit result:** single consumer confirmed — `GetStatement` (owner financial handler). FE `StatementsView.vue` iterates income rows only for display after `GetStatement` returns them; no report job queries `owner.owner_rental_incomes` directly. `OnRentPaymentReceived` was the sole cache-aside writer.

**What shipped (F10):** see F10 entry below for implementation details. Table and dead repo interface methods left in place; pruned with F11.

**Risk:** low — aggregator projection in `GetStatement` is non-fatal (falls back to empty slice on error, logged as Warn). The aggregator has been live since Phase B.

---

## F6 — Admin-UI exposure of `AttributionMode` setting

**Origin:** Phase A.5 shipped the `owner_statement_attribution_mode` column on `tenant.organizations` and the repo getter, but no UI or API endpoint exposes it. The setting can only be changed via direct DB update.

**What to build:**
- `PATCH /api/v1/tenants/:tenant_id/settings` — update `owner_statement_attribution_mode` (value: `clearance` | `deposit`).
- Admin dashboard settings panel to toggle the mode per tenant.
- FR + EN translation strings for the setting label and description.

**Effort:** small backend (one PATCH field on an existing settings endpoint), medium frontend (new settings UI).

**Prerequisite:** F2 (wire the lookup into the aggregator call sites) should land first, otherwise the setting has no effect.

---

## F8 — Owner statement detail page: embed canonical PDF inline  ✅ DONE 2026-05-28

**Origin:** user reported that `OwnerStatementDetailView` was a "useless HTML view" — all 0 F CFA, no obligation context, no PDF inline. Investigation: the underlying data was correct (no rent collected for the period because the lease was created after the statement period started), but the detail page only displayed the *recovered* side of the ledger (gross / commission / net), hiding the obligation side (rent due / unpaid). The PDF assembler always rendered these correctly; the HTML view was a parallel, less-complete projection of the same data.

**Fix shipped:** replaced the structured HTML cards (financial summary + rental income table + expenses table) with an **inline PDF iframe** that loads `GET /owners/:id/statements/:id/pdf?inline=true`. The PDF is now the canonical visual on the detail page — same thing the owner receives by email/download.

**Why this is the right consolidation:**
- The PDF is the deliverable. Showing it inline = WYSIWYG for the agent.
- Eliminates HTML/PDF drift risk — there's only one rendered representation.
- The PDF surfaces obligation context (`Loyer Mensuel`, `Arriéré Loyer`, `Loyer Dû`, `Montant Recouvré`, `Impayés`, `Charges`) that the HTML cards never did.
- Backend regenerates the PDF on demand for old statements whose stored URL is missing/stale — no broken state.

**Files modified:**
- `frontend/maagi-ui/src/features/owners/views/OwnerStatementDetailView.vue` — replaced ~260 lines of structured cards with an iframe + loading/error states; wired `loadStatementPdf()` to the page lifecycle and the existing WebSocket `document.generated` notification; revoke blob URL on unmount.
- `frontend/maagi-ui/src/locales/enhanced/{en,fr}/owner.json` — added `owner.financial.pdfPreviewFailed` (EN + FR).

**Side benefit:** deleting the dead structured-card markup removed **21 pre-existing TypeScript errors** in this view (`statement.total_expenses` vs `totalExpenses`, etc.). `vue-tsc` is now clean for both `OwnerStatementDetailView` and `OwnerStatementsView`.

**Phase A's `OwnerStatementsView` (list page) was not touched** — only the detail page. The list still shows the row summary table; clicking through goes to the iframe-only detail view.

---

## F7 — FE PDF-download consolidation  ✅ DONE 2026-05-28

**Origin:** user reported that the Owner → "Voir les Relevés" path shows "no PDF" for some statements, while the Finance → Statements path always works for the same statement.

**Root cause:** three FE call sites for downloading a statement PDF used two different mechanisms:
- `StatementsView.vue:769-803` (Finance) — `apiClient.get('/owners/:id/statements/:id/pdf', { responseType: 'blob' })`. Hits the dedicated backend endpoint at `owner_financial_handler.go:287` which **regenerates the PDF on demand** if the stored URL is missing or stale.
- `OwnerStatementsView.vue:629` (Owner list) — `window.open(statement.document_path)`. Silently failed when `document_path` was null (e.g. statements generated before today's fixes never had a successful PDF generation).
- `OwnerStatementDetailView.vue:512` (Owner detail) — same `window.open` mechanism.

**Fix shipped:** switched both Owner views to the blob-fetch pattern. Now all three views use the same on-demand-regenerating endpoint. Stale or missing `document_path` no longer matters.

**Additional change:** the download-button `v-if` gate changed from `statement.document_path` to `status IN ('issued', 'finalized', 'sent')`. This makes the button visible for every issued statement; the backend regenerates the PDF if it doesn't already exist on storage.

**Files modified:**
- `frontend/maagi-ui/src/features/owners/views/OwnerStatementsView.vue`
- `frontend/maagi-ui/src/features/owners/views/OwnerStatementDetailView.vue`

**Verification:** no new TS errors (21 pre-existing camelCase/snake_case mismatches in those views are unchanged). Manual re-test after refresh.

---

## F9 — Move attribution mode to JSONB + grouped endpoint  ✅ DONE 2026-05-28

**Origin:** F6 shipped `owner_statement_attribution_mode` as a dedicated TEXT column on `tenant.organizations` and exposed it at `PATCH /tenants/current/owner-statement-settings`. Both choices diverged from platform conventions: every other tenant-tunable knob lives in the `settings` JSONB blob, and single-purpose URL segments block future accounting knobs from sharing the same route.

**Storage change:** `AccountingSettings` sub-struct added to `TenantSettings` (domain layer). `GetOwnerStatementAttributionMode` and `UpdateOwnerStatementAttributionMode` on `GormTenantRepository` now read/write `settings->accounting->owner_statement_attribution_mode` in JSONB, mirroring the `TenantWorkflowSettingsProvider.SaveWorkflowOverrides` pattern exactly. Migration `20260528130000_move_attribution_mode_to_settings.sql` backfills existing rows and drops the dedicated column.

**Endpoint rename:** `PATCH /tenants/current/owner-statement-settings` → `PATCH /tenants/current/accounting-settings`. Response shape gains an `accounting` wrapper key so future fields (fiscal-year start, default tax treatment, statement frequency) can join without a breaking change: `{"data": {"accounting": {"attribution_mode": "deposit"}}}`.

**Files modified:** `internal/modules/tenant/domain/tenant.go`, `internal/modules/tenant/infrastructure/repositories/tenant_repository.go`, `internal/modules/tenant/infrastructure/repositories/tenant_repository_test.go`, `internal/modules/tenant/presentation/handlers/tenant_settings_handler.go`, `internal/modules/tenant/presentation/handlers/tenant_settings_handler_test.go`, `internal/modules/tenant/presentation/routes/tenant_routes.go`. New file: `internal/infrastructure/database/migrations/20260528130000_move_attribution_mode_to_settings.sql`.

**No consumer changes required:** `AttributionModeProvider` interface and owner-module wiring consume `GetOwnerStatementAttributionMode`, which is unchanged in signature — only the storage layer behind it changed.

---

## F10 — Dropped `owner_rental_incomes` cache-aside write paths  ✅ DONE 2026-05-28

**Origin:** F5 audit (see above). Two write paths were identified:
1. `OnRentPaymentReceived` in `financial_integration_service.go` — called `RecordRentalIncome` after finding/creating a draft statement.
2. `populateRentalIncomesFromAggregator` in `owner_statement_service.go` (GenerateStatement path) — called `statement.AddRentalIncome(income)`, which the DTO skip mechanism already prevented from reaching the DB; this path was confirmed safe and left untouched.

**Changes made:**

*`owner_statement_service.go`*
- `GetStatement` now calls the new `projectRentalIncomesFromAggregator` helper after loading the statement from DB. The helper runs `stmtAggregator.Aggregate(...)`, walks `snap.Properties[].Tenants[]`, and builds `[]OwnerRentalIncome` with the same field mapping as `populateRentalIncomesFromAggregator`. Falls back gracefully (logs Warn, returns DB slice) if the aggregator returns an error or is nil.
- Attribution mode is read from `attributionModeProvider` before calling the aggregator — consistent with the `GenerateStatement` path.

*`financial_integration_service.go`*
- `OnRentPaymentReceived` for-loop body: removed `RecordRentalIncomeRequest` construction and `RecordRentalIncome` call. Draft statement creation and `publishRentalIncomeRecordedEvent` are preserved.

**Table left in place:** `owner.owner_rental_incomes` DDL is unchanged. Existing rows (written before F10) remain; the `GetStatementByID` repo method still queries the table but the result is now overwritten by the aggregator projection. Prune with F11.

**Repo interface unchanged:** `CreateRentalIncome`, `AddRentalIncome`, `GetRentalIncomes`, `GetRentalIncomesByPeriod` remain in the interface — dead but harmless. Pruned with F11.

**Tests:**
- `owner_statement_f10_test.go` — 4 new tests: `TestF10_GetStatement_RentalIncomesFromAggregator`, `TestF10_GetStatement_AggregatorFails_FallsBackToDBIncomes`, `TestF10_GenerateStatement_DoesNotWriteRentalIncomeRows`, `TestF10_OnRentPaymentReceived_DoesNotWriteRentalIncomeRows`.
- `financial_integration_service_test.go` — `TestFinancialIntegrationService_OnRentPaymentReceived` assertion flipped from `len == 1` to `len == 0` with explanatory comment.
- All owner-services tests pass.

**Wire format:** unchanged. `GET /owners/:id/statements/:id` response shape is identical — `rental_incomes[]` is now aggregator-projected instead of DB-loaded, but the field names and types are the same.

---

## F11 — Prune `owner.owner_rental_incomes` table and dead repo methods (deferred)

**Origin:** F10 removed the write paths but left the table and repo interface intact to allow safe rollback within the first billing cycle.

**Gating condition:** F10 has been live for at least one full billing cycle (one statement generation + reconciliation round) with no incidents. Confirm via monitoring that `owner.owner_rental_incomes` row counts are not growing.

**What to do when ready:**
1. Write a Goose migration to `DROP TABLE owner.owner_rental_incomes` (with `-- +goose StatementBegin` / `-- +goose StatementEnd` if needed).
2. Remove `GetRentalIncomesByPeriod`, `GetRentalIncomes`, `CreateRentalIncome`, `AddRentalIncome` from `OwnerFinancialRepository` interface and its `GormOwnerFinancialRepository` implementation.
3. Remove the `GetStatementByID` sub-query that loads `RentalIncomes` from the table (the field will always be populated by the aggregator projection from this point on).
4. Remove F11 placeholder from this file.

**Effort:** small — mechanical deletion with one migration.

**Risk:** low — the write paths were removed in F10; the table is already frozen (no new rows).

---

## F12 — Prune `owner.owner_expenses` table and dead repo methods (deferred)

**Origin:** F3 removed the write paths that populated `owner.owner_expenses` (the dead `OnExpenseApproved` bridge). The table and repo interface are left intact to allow safe rollback within the first billing cycle.

**Gating condition:** F3 has been live for at least one full billing cycle (one statement generation + reconciliation round) with no incidents. Confirm via monitoring that `owner.owner_expenses` row counts are not growing.

**What to do when ready:**
1. Write a Goose migration to `DROP TABLE owner.owner_expenses` (with `-- +goose StatementBegin` / `-- +goose StatementEnd` if needed).
2. Remove `CreateExpense`, `GetExpenses`, `GetExpensesByPeriod`, `ApproveExpense` from `OwnerFinancialRepository` interface and its `GormOwnerFinancialRepository` implementation.
3. Remove `RecordExpense` from `FinancialIntegrationService` only if the `POST /:owner_id/statements/:statement_id/expenses` HTTP handler is also removed or rewritten to write to `financial.expenses` directly (discuss with product first — manual expense entry is a feature).
4. Remove F12 placeholder from this file.

**Effort:** small — mechanical deletion with one migration.

**Risk:** low — the write paths were removed in F3; the table is already frozen (no new rows).

---

## Note on what the user actually saw

Two separate issues collapsed into one symptom:

1. **The 0-amount statement is stale data.** The `STMT-mon-202601_...` row in the user's screenshot was generated **before Phase B landed today**. Phase B only fixes statements generated *after* the fix — it does not backfill historical rows (intentional, per source proposal §7). Regenerating any old statement now produces correct numbers.

2. **The "no PDF" was the FE inconsistency** above (F7). Fixed.

There is no remaining backend code-path divergence. Cross-path consistency is enforced by `cross_path_consistency_test.go` (Phase D) which proves Path A persisted row == Path B aggregator snapshot == Path C annual view month-cell for the same fixture.
