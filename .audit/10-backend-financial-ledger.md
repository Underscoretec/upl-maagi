# 10 — Backend: financial ledger / accounts / payouts (prefix FLED-)

## Status: complete

Commit audited: `4a1761f32`. Static review only (no build/run). Slice: ledger, accounts (agency/owner/renter/batch), ledger adjustments, disbursements and owner payouts, owner advances and recoupments, expenses and recurring expenses, vendors, revenue/dashboards (route level), LedgerProjector, ledger rebuild and owner-balance reconcile (outbox admin), the P5 lock-down, and gRPC owner services (one paragraph).

## 1. Scope covered

- Routes: `internal/modules/financial/presentation/routes/financial_routes.go` (accounts, ledger-adjustments, transactions legs, owner advances incl. `/owners/me/financial/advances`, expenses + `/expenses/schedules`, vendors, revenue, disbursements, dashboards, `/outbox/*` admin).
- Handlers: `account_handler*.go`, `owner_advance_handler.go`, `ledger_adjustment_handler.go` (routing), `disbursement_handler.go` (money conversion), `recurring_expense_schedule_handler.go`, `expense_handler.go` (money conversion), `admin_handler.go`.
- Services: `ledger_service*.go`, `owner_account_service.go`, `owner_advance_service.go`, `ledger_adjustment_service*.go`, `disbursement_service.go`, `recurring_expense_schedule_service.go`, `ledger_rebuild_service.go`, `owner_balance_reconciliation_service.go`.
- Infra: `infrastructure/events/ledger_projector*.go`, `repositories/ledger_*`, sqlc `queries/ledger_entry.sql`, `disbursement.sql`, `ledger_adjustment.sql`.
- AuthZ plumbing: `auth/interfaces/http/middleware/auth_middleware.go` (RequirePermission), `shared/authz` (Casbin scope handling), `shared/authz/persona/{persona.go,routes.yaml}`, `shared/presentation/middleware/data_access.go`.
- DB: baseline `20261103201816_baseline_schema.sql` (ledger_entries, transactions, accounts, disbursement, owner_advances, recoupments, grants, indexes, triggers, `transaction_reconciliation` view); `migrations/manual/20260520000001_revoke_app_user_ledger_writes.sql`; `docs/operations/p5-lockdown-runbook.md`.
- **Only partially reviewed**: revenue/reporting/dashboard handlers (route gates and money DTOs only, not query logic); vendor handler (route gates only); `cmd/api/bootstrap/modules/{owner_opening_balance_wiring,owner_revenue_adapter,lease_commission_adapter,legacy_combo_commission_adapter,engagement_commission_*}.go`: only the `*100` / `/100` grep hits, which are percent ↔ basis-point conversions; I did not read the rest of these files.

## 2. Summary table

| ID | Sev | Area | Title | Confidence |
|---|---|---|---|---|
| FLED-01 | Critical | Money | Owner-advance amounts ×100 regardless of currency | Confirmed |
| FLED-02 | Critical | Money | Recurring-expense schedules store ×100; generated expenses hit the ledger ×100 for XOF | Confirmed |
| FLED-03 | Critical | Ledger/Payout | Owner balance is recomputed from the ledger with the wrong sign convention and silently drops adjustments/credits on every invoice-first rent collection | Confirmed (code path), Likely (payout impact) |
| FLED-04 | High | AuthZ/IDOR | Owner portal returns any owner's advance/recoupments in the tenant; "me" resolves to the user id, not the owner id | Confirmed |
| FLED-05 | High | Ledger integrity | No double-entry invariant: legs don't net to zero, several categories write placeholder account ids or no legs, nothing enforces balance | Confirmed |
| FLED-06 | High | Ledger integrity / Docs | P5 lock-down is ineffective: baseline re-grants DML to app_user, the projector itself writes as app_user, ledger is not append-only | Confirmed (code) / Needs verification (deployed state) |
| FLED-07 | High | Ledger integrity | Ledger rebuild double-applies account balances and loses adjustment / owner-expense legs | Confirmed |
| FLED-08 | High | Payout | `fail` on a deposited disbursement leaves the payout legs in the ledger | Confirmed |
| FLED-09 | High | AuthZ/Payout | One-call owner payout (`disbursements:prepare`) and batch "payment" entries skip the signature/approval workflow; no idempotency key | Confirmed |
| FLED-10 | High | Concurrency | Ledger-adjustment post and owner-advance approve can post twice (no lock, no idempotency key, no unique source) | Likely |
| FLED-11 | High | Tenant isolation | `POST /expenses/schedules/run-now` lets any agency's finance user trigger the cross-tenant expense sweep | Likely |
| FLED-12 | Medium | Payout | Clearance gate off by default; when on, it ignores expenses and advances; a draft amount edit bypasses it; UpdateDraft has a lost-update race | Confirmed |
| FLED-13 | Medium | AuthZ | No maker-checker: `disbursements:approve` unused; an adjustment's creator can approve it; four-eyes threshold ignores currency | Confirmed |
| FLED-14 | Medium | Events | Projector double-applies balances on concurrent redelivery | Likely |
| FLED-15 | Medium | Payout | Advance recoupment: no lock, not idempotent per payment, errors swallowed, no ledger transaction | Likely |
| FLED-16 | Medium | Money | Inconsistent rounding (truncation vs `math.Round`) in commission/payout paths; float conversions truncate | Confirmed |
| FLED-17 | Medium | Concurrency | Recurring expense generation is not idempotent (two txs, no unique per schedule/period) | Confirmed |
| FLED-18 | Medium | Concurrency | No unique constraint on the per-tenant agency account; GetOrCreate race | Likely |
| FLED-19 | Medium | Errors | 101 raw `err.Error()` echoes on 500s in slice handlers | Confirmed |
| FLED-20 | Low | Validation | Batch ledger endpoints: unbounded, non-atomic partial success | Confirmed |
| FLED-21 | Low | Data quality | `property_id` set to the tenant id as a placeholder on payout/advance/adjustment transactions | Confirmed |
| FLED-22 | Low | Robustness | `advance.Reason[:60]` byte-slices UTF-8 (French text) | Confirmed |
| FLED-23 | Info | gRPC | Owner payout/financial gRPC servers are not registered; the server has no auth interceptor | Confirmed |
| FLED-24 | Info | Payout | Disbursement transitions are correctly row-locked and idempotency-keyed | Confirmed |

Counts: **Critical 3 · High 8 · Medium 8 · Low 3 · Info 2**.

## 3. Findings

### FLED-01 | Critical | Money | Owner-advance amounts multiplied by 100 regardless of currency
**Evidence:** `internal/modules/financial/presentation/handlers/owner_advance_handler.go:610-621`
```go
principal := sharedDomain.NewMoneyFromMinorUnits(int64(req.PrincipalAmount.Amount*100), req.PrincipalAmount.Currency)
... NewMoneyFromMinorUnits(int64(req.FeeAmount.Amount*100), ...)
... NewMoneyFromMinorUnits(int64(req.RecoupmentFixed.Amount*100), ...)
```
`dto.MoneyDTO.Amount` is major units (`float64`, `dto/expense_dto.go:12-15`). XOF has exponent 0 (`internal/shared/domain/value_objects.go:410`). The response side divides by the real exponent (`dto/expense_dto.go:29-37`), so the UI shows the ×100 value as is. Approval disburses `advance.PrincipalAmount` (`owner_advance_service.go:357-440`) → owner ledger leg and agency cash leg ×100.
**Impact:** For XOF/XAF tenants (the main market), a 100 000 XOF advance is recorded and disbursed as 10 000 000 XOF; recoupment and outstanding amounts are inflated by the same factor. In 2-decimal currencies, `int64(19.99*100)` truncates to 1998. Both the agency route (`POST /owners/:id/advances`) and the owner portal (`POST /owners/me/financial/advances`) are affected.
**Confidence:** Confirmed (handler → service → transaction amount).
**Suggested direction:** Use the exponent-aware converter (`sharedDomain.NewMoney` / `moneyDTOToMoney`) with rounding, and add a test per exponent (0/2/3).

### FLED-02 | Critical | Money | Recurring expense schedules store ×100; every generated expense is ×100 for XOF
**Evidence:** `recurring_expense_schedule_handler.go:289,296,423,427` — `sharedDomain.Money{Amount: int64(req.Amount.Amount * 100), ...} //nolint:gosec`; response `:111-117` `AmountMajor: float64(m.Amount) / 100.0`; generator copies `sched.Amount` into the expense (`recurring_expense_schedule_service.go:452`). One-off expenses use exponent-aware `NewMoney` (`expense_handler.go:804-811`).
**Impact:** The schedule UI round-trips correctly (×100 then /100), which hides the bug. Each generated XOF expense is 100× too large and is posted to the owner, agency or vendor ledger (owner-bearer expenses reduce owner payouts 100×). The River job `financial_recurring_expense_generation` runs this automatically for all tenants.
**Confidence:** Confirmed.
**Suggested direction:** Same converter as FLED-01. Run a one-time data fix for existing schedules and expenses generated from them.

### FLED-03 | Critical | Ledger / Payout | Owner balance recomputed from the ledger with the wrong sign convention, dropping adjustments
**Evidence:**
- `ledger_service_rent.go:689-692` — on every invoice-first rent collection (`applyRentCollectionSplit`), `owner_accounts.balance` is **overwritten** by `RecomputeOwnerBalanceFromLedger`.
- `queries/ledger_entry.sql:151-157` (`SumOwnerLedgerBalance`): `SUM((amount->>'amount')::bigint) ... WHERE account_id = $2 AND account_type = 'owner'` — raw stored sign.
- The projector stores many owner legs as **positive amount + entry_type debit** and relies on `balanceDelta` (`ledger_projector.go:604-625`: owner `debit` → `-amt`) for direction: owner-bearer expense accrual (`ledger_projector_derive.go` `inferExpenseAccrualLegs`, owner `LedgerEntryTypeDebit`, `t.Amount`), and owner advance disbursement (`ledger_projector_derive.go:175-191`, owner debit `t.Amount`). The SUM adds these instead of subtracting.
- Manual adjustments, owner credits/debits (`owner_account_service.go:379-424`, category `manual_adjustment`) and any `categoryFromString` fallback (`ledger_service.go:256-267`) produce legs with **placeholder `account_id = transaction_id`** (`ledger_projector.go:711-717`, `resolveAccountIDs` default `:228-232`), or no legs at all (`postChargeToOwnerAltB` with an unrecognized category → `deriveManualAdjustment` without Debit/CreditAccount → `return nil`). Their balance effect is written directly to `owner_accounts.balance`, which the SUM then ignores.
- The SQL comment (`ledger_entry.sql:136-141`) claims the sum includes "manual adjustments", which is not the case.

**Impact:** After any invoice-first rent collection for an owner, that owner's balance is reset to Σ(raw ledger amounts). Expenses and advances charged to the owner are **added** (2× swing), and owner credits/debits and ledger adjustments are **erased**. Pending payouts (`FindPendingPayout`, owner statements, cleared funds) then overpay owners or reverse corrections. `POST /outbox/reconcile-owner-balances` applies the same recompute tenant-wide.
**Confidence:** Confirmed for the code path. Likely that payouts are affected (they read `owner_accounts.balance`; not verified with data).
**Suggested direction:** Pick one sign convention: either store signed amounts on every leg or make the recompute apply `balanceDelta` semantics. Resolve real account ids for every owner-affecting category, then rebuild and verify against `balanceDelta`.

### FLED-04 | High | AuthZ / IDOR | Owner portal reads any owner's advance in the tenant; "me" is the user id
**Evidence:** `financial_routes.go:455-458` (no RequirePermission; persona policy allows `/api/v1/owners/me/*`, `persona/routes.yaml`). `owner_advance_handler.go:560-606`:
```go
advance, err := h.advanceService.GetByID(c.Request.Context(), advanceID, tenantID)   // no owner check
entries, err := h.advanceService.GetRecoupmentHistory(c.Request.Context(), advanceID, tenantID)
```
The service passes straight through (`owner_advance_service.go:635-674`). RLS on `financial.owner_advances` is tenant-only (baseline `:26403`). The same object is also reachable at `GET /api/v1/owners/me/advances/<advance_id>`: Gin matches `/owners/:id/advances/:advance_id` with `id=me`, the persona allows `/owners/me/*`, and `financial:read:own` passes `RequirePermission("financial","read")` because Casbin scope is non-deciding (`shared/authz/enforcer.go:92-99`, `policy.go:64-79`). `GetAdvanceForOwner` ignores `:id` (`owner_advance_handler.go:215-236`).
Separately, `ListMyAdvances` and `RequestMyAdvance` use `userID` as `OwnerID` ("userID = ownerID for owners", `:505`, `:540`), whereas the owner module resolves owners by `GetByUserID` (`owner/interfaces/http/handlers/owner_portal_handler.go:62`). `owner_advances.owner_id` has no FK.
**Impact:** A `property_owner` token can read another owner's advance amounts, reasons, notes, attachments and recoupment history in the same agency (UUID needed). Real owners see an empty list, and their advance requests are stored against a non-owner id, which agency staff may then approve.
Other agency: blocked (tenant from JWT + RLS). Renter: blocked (persona). Vendor: blocked (cannot sign in).
**Confidence:** Confirmed.
**Suggested direction:** Resolve the owner via `GetByUserID` from the token, scope GetByID and recoupments by owner id, and make the scope column deciding (or check ownership in handlers) for `:own` grants.

### FLED-05 | High | Ledger integrity | No enforceable double-entry invariant
**Evidence:**
- `financial.ledger_entries` (baseline `:4235-4267`) has `amount jsonb` and no balance constraint. The only financial trigger is an `updated_at` trigger on invoice templates (`:24194`).
- Owner payout legs are **both** `-X` (`ledger_projector_derive.go:66-130`: owner payment `-X`, agency payment `-X`), so the sum is `-2X`.
- Rent collection legs `+C, -P, +(P-comm), +comm` sum to `+C`. Expense and advance legs are positive on both sides.
- The `financial.transaction_reconciliation` view (`:5083-5100`, "verifies that all entries for a transaction net to zero") therefore flags normal postings as unbalanced and cannot detect real errors.
- Categories with no derivation: `CategoryTaxPayment` (tax-authority disbursements, `domain/disbursement.go:414`) falls to the `default` branch with **no ledger legs** (`ledger_projector_derive.go:51-56`). Manual adjustment, sales commission, renter refund and agency commission keep **placeholder account ids** (`ledger_projector.go:228-232`).
- Partial-failure: Alt-B writers do run transaction + legs + balances in one tx, which is good. The exceptions are recoupment (FLED-15) and recurring generation (FLED-17).

**Impact:** Money can be created or destroyed with nothing detecting it. The ledger is a set of per-account signed sub-ledgers whose consistency with `*_accounts.balance` is not maintained (see FLED-03 and FLED-07).
**Confidence:** Confirmed.
**Suggested direction:** Define one signed debit/credit convention where Σ legs = 0, enforce it in `PostEntriesOnTx` (reject an unbalanced batch) and with a deferred constraint trigger per `transaction_id`. Resolve account ids for every category.

### FLED-06 | High | Ledger integrity / Docs | P5 "revoke app_user ledger writes" is ineffective; the ledger is not append-only
**Evidence:**
- The manual migration (`migrations/manual/20260520000001_revoke_app_user_ledger_writes.sql`) is not embedded. The later baseline grants `SELECT,INSERT,DELETE,UPDATE ON financial.ledger_entries TO app_user` (`baseline:29576`), so any database built from the baseline has full DML.
- The runbook says the projector "runs under the migration_role permissions via the projector wrapper". In code it writes through the RLS pilot pool (`ledger_projector_pgx.go:111-122`, `ledger_repository.go:40-51`), and the execution role is `DB_EXECUTION_ROLE=app_user` (`configs/deployment/env.template:19`, `.env.production.example:23`). Applying the REVOKE would break every ledger write, so it cannot have been applied in a working environment.
- The 20 `use_alt_b_*` flags listed as prerequisites no longer exist in code.
- `DELETE FROM financial.ledger_entries` exists (`queries/ledger_entry.sql:362`, rebuild). The table comment "Immutable after creation" is not enforced.

**Impact:** Any SQL injection or code bug running as app_user can UPDATE or DELETE ledger history, and nothing at the DB level protects the audit trail.
**Confidence:** Confirmed (code and grants). Needs verification: actual grants in staging/production (`\dp financial.ledger_entries`).
**Suggested direction:** Give the ledger writer a dedicated role (or a SECURITY DEFINER insert function), revoke UPDATE/DELETE from app_user in an embedded migration, and add a BEFORE UPDATE/DELETE trigger that raises an error. Fix the runbook.

### FLED-07 | High | Ledger integrity | Ledger rebuild double-applies balances and loses legs
**Evidence:** `ledger_rebuild_service.go:155-210` deletes all projector legs (`transaction_id IS NOT NULL`) and then calls `projector.ProjectInlineCtx` for every transaction. `ProjectInlineOnTx` skips only when legs exist (just deleted) and then **re-applies balance deltas** onto the current, non-reset `*_accounts.balance` (`ledger_projector_pgx.go:196-224`). Manual-adjustment/owner-credit routing (`DebitAccount`/`CreditAccount`) and expense `BearerType`/`HasVendor` are transient, non-persisted fields (`domain/transaction.go:99-111`). On replay, adjustments yield no legs and owner-bearer expenses are re-derived as the legacy agency/vendor shape.
**Impact:** The documented recovery tool (`POST /api/v1/outbox/replay-transactions-to-ledger`, system admin) doubles owner/agency/renter balances for resolved categories and permanently drops adjustment and owner-expense legs. The runbook calls it idempotent.
**Confidence:** Confirmed.
**Suggested direction:** Persist routing hints on the transaction, reset or recompute balances in the same tx before replay, and add a dry-run/diff mode.

### FLED-08 | High | Payout | Failing a deposited disbursement does not reverse its ledger legs
**Evidence:** `mark_deposited` posts the payout transaction and legs (`disbursement_service.go:760-842`). `ActionFail` (`:868-869`) calls `d.Fail`, which accepts any non-terminal status including `deposited` and `confirmed` (`domain/disbursement.go:386-400`, terminal = validated/cancelled/failed `:88-92`). The cancel guard even tells users "use the fail action instead". No compensating transaction is created.
**Impact:** A bounced or failed bank or mobile-money payout stays recorded as paid: the owner balance is understated and agency cash is wrong. Re-paying requires a manual adjustment, which itself lacks account resolution (FLED-05) and is erased by FLED-03.
**Confidence:** Confirmed.
**Suggested direction:** For `fail` after deposit, post a reversing transaction (source `disbursement_reversal`, idempotency key) in the same tx, or forbid it and add an explicit `reverse` action.

### FLED-09 | High | AuthZ / Payout | Owner payouts skip the approval workflow; no idempotency
**Evidence:**
- `financial_routes.go:286`: `POST /accounts/owners/:id/ledger/payouts` is gated by `disbursements:prepare`. `postOwnerPayoutViaShim` (`account_handler.go:579-668`) creates the disbursement, transitions it to `pending_signature`, then to `deposited` (with a random "sentinel" document id), all in one request. The normal path needs `financial:update` on `PATCH /disbursements/:id` (`financial_routes.go:536`).
- `disbursements:prepare` is held by agency_manager, accountant and finance_manager (`configs/roles/real-estate-professional.yaml:166,345,567`).
- `POST /accounts/owners/ledger/batch` (`financial:create`, `:278`): item types `debit`/`payment` call `PostPaymentToOwner` → `CategoryOwnerPeriodPayout` (`ledger_service_batch.go:135-140`, `ledger_service.go:628-660`). This posts payout legs (agency cash out) with no disbursement record at all.
- Neither path takes a client idempotency key. The disbursement's key is per-disbursement id, so a retried HTTP call creates a second disbursement and pays again. The clearance gate is off by default (FLED-12).

**Impact:** An accountant or agency manager can record a completed owner payout of any amount without the sign/deposit/confirm segregation. Network retries double-pay. Owner "debits" for fees are booked as cash payouts.
**Confidence:** Confirmed.
**Suggested direction:** Make the shim stop at `draft`/`pending_signature` (or require `disbursements:approve`), map batch debits to a non-payout category, and accept an `Idempotency-Key` header on payout-creating endpoints.

### FLED-10 | High | Concurrency | Ledger-adjustment post and owner-advance approve can double-post
**Evidence:**
- `LedgerAdjustmentService.Post` reads with `adjustmentRepo.GetByID` (no lock) and checks `Status == approved` in memory (`ledger_adjustment_service.go:530-571`). `postAltB` creates a transaction with `SourceType "ledger_adjustment"` and no `IdempotencyKey` (`ledger_adjustment_service_alt_b.go:72-90`), then applies both balance deltas and saves with `UPDATE ... WHERE id AND tenant_id` (no status/version predicate, `queries/ledger_adjustment.sql:84-116`).
- `approveAndDisburseAltB` does the same (`owner_advance_service.go:357-440`: `GetByID`, `advance.Approve`, `CreateTransactionCtx` with source `owner_advance`, no key).
- The only source-unique indexes cover `invoice`/`payment_allocation` (transactions) and four ledger source types (baseline `:18207,:18279`).

**Impact:** Two concurrent `PATCH {action:post}` (or double-click / retry) post the adjustment twice: two transactions and balances moved twice. Two concurrent approvals disburse an advance twice.
**Confidence:** Likely (race window; READ COMMITTED, no locks).
**Suggested direction:** `SELECT … FOR UPDATE` the aggregate inside the tx, add `idempotency_key = adjustment:<id>` / `advance:<id>`, and use conditional updates (`WHERE status = 'approved'`).

### FLED-11 | High | Tenant isolation | Tenant user can trigger the cross-tenant expense generation sweep
**Evidence:** `financial_routes.go:470` `POST /expenses/schedules/run-now` gated by `financial:update`. The handler calls `h.svc.GenerateDueExpenses(ctx, now)` (`recurring_expense_schedule_handler.go:587-600`), which reads due schedules for **all tenants** (`recurring_expense_schedule_service.go:399-430`, comment "cross-tenant generation sweep"; `financial.list_due_recurring_expense_schedules`) and creates expenses with each schedule's tenant. The response returns cross-tenant `generated`/`failed` counts.
**Impact:** An agency_owner, agency_admin or finance_manager of any agency can force generation for other agencies at arbitrary times, racing the River cron (duplicates, FLED-17). They also learn platform-wide counts. If the request's ambient tenant tx is enlisted, other tenants' writes fail under RLS and are recorded as `MarkFailed` on their schedules instead.
**Confidence:** Likely (which of the two outcomes occurs depends on the lazy request UoW; both are wrong).
**Suggested direction:** Scope run-now to the caller's tenant (a tenant-filtered query) or restrict it to `system:admin`.

### FLED-12 | Medium | Payout | Clearance gate: default off, incomplete, bypassable, and UpdateDraft lost-update
**Evidence:**
- `DisbursementClearanceGateEnabled: false` (`internal/shared/config/feature_flags.go:118`). When on, "available" counts only rent credits minus payouts (`queries/ledger_entry.sql:93-130`), not owner expenses or outstanding advances.
- `UpdateDraft` (`disbursement_service.go:905-960`) changes `Amount` without re-running the gate, reads with `FindByID` (no lock), and writes the whole row including `status` (`queries/disbursement.sql:124-160`, WHERE id+tenant only; the comment admits the optimistic lock is dead).
- Disbursement currency is not compared with the owner account currency.

**Impact:** A payout can exceed the owner's net available funds (rent − commission − expenses − advances). A small draft can be created and then raised. A concurrent `UpdateDraft` can revert a `pending_signature`/`deposited` row to `draft`, reopening it.
**Confidence:** Confirmed.
**Suggested direction:** Enable the gate, include expenses and advances, re-check on amount edits, lock the row and add a `status='draft'` predicate.

### FLED-13 | Medium | AuthZ | No maker-checker on disbursements and adjustments
**Evidence:** The approve/mark-paid transitions use `financial:update` (`financial_routes.go:526-536`, comment "pending the approval-authority capability"), and `disbursements:approve` is granted but never checked. `LedgerAdjustment.FirstApprove` does not compare the approver with `CreatedBy` (`domain/ledger_adjustment.go:197-211`). Below 500 000 minor units (`ledger_adjustment_service.go:66`, the same number for XOF and EUR), one user can create, attach a document, submit, approve and post. Document ids are not validated (`AttachDocument` `:367-395`).
**Impact:** A single financial:* holder can write arbitrary ledger corrections up to the threshold with no second person.
**Confidence:** Confirmed.
**Suggested direction:** Enforce approver ≠ creator, check `disbursements:approve` on approve transitions, make the threshold per currency, and validate document ids belong to the tenant.

### FLED-14 | Medium | Events | Projector double-applies balances on concurrent redelivery
**Evidence:** `ledger_projector_pgx.go:180-224`: an existence check, then `computeAndApplyBalancesOnTx`, then `PostEntriesOnTx`, which **silently skips** `(transaction_id, leg_index)` duplicates (`ledger_pgx_writer.go:71-100`), then `persistAccountBalancesOnTx` regardless. Two concurrent deliveries of the same `transaction.created` both pass the existence check. The second blocks on the account row lock, then re-reads the committed balance, applies the delta again, and its legs are all skipped.
**Impact:** Owner/agency balances double-counted on JetStream redelivery overlapping inline projection (advance disbursements use the async path).
**Confidence:** Likely.
**Suggested direction:** Take `pg_advisory_xact_lock(transaction_id)` before the existence check, or persist balances only if at least one leg was inserted.

### FLED-15 | Medium | Payout | Advance recoupment is not idempotent or atomic
**Evidence:** `owner_advance_service.go:541-634`: `GetOpenByOwner` without lock; per-advance `advanceRepo.Update` then `recoupmentRepo.Create` with a **random** `placeholderTxID`. There is no unique `(advance_id, payment_id)` (baseline `:4384-4398`). The caller swallows errors ("Non-fatal", `payment_service.go:916-925`). No `CategoryOwnerAdvanceRecoup` transaction is ever created (no caller).
**Impact:** Redelivered or retried rent payments recoup twice. A partial failure reduces the outstanding advance with no recoupment row, and recoupments have no ledger trace.
**Confidence:** Likely.
**Suggested direction:** Lock open advances, add a unique `(advance_id, payment_id)`, run inside the payment posting tx, and post a real recoup transaction.

### FLED-16 | Medium | Money | Inconsistent rounding and float math in commission and payout paths
**Evidence:**
- Truncation: `ledger_service_rent.go:178` `int64(float64(req.PaymentAmount.Amount)*req.CommissionRate/100)`, `transaction_service.go:286,474`, `domain/transaction.go:354,512`, `payment_service.go:890`.
- `math.Round`: `renter_account_service_alt_b.go:128`, `renter_credit_application_service.go:314`.
- `Money.Multiply` truncates (`value_objects.go:578-583`; used for percentage recoupment, `domain/owner_advance.go:285`).
- `moneyDTOToMoney` truncates `m.Amount*multiplier` (`disbursement_handler.go:669-677`).
- `rent_charge_amount` metadata is read as float64 (`ledger_projector_derive.go:252-258`).

**Impact:** The same rent split gives different commission/owner amounts (±1 minor unit) depending on the path, so owner statements and agency commission don't reconcile. Float truncation loses a unit on 2-decimal currencies.
**Confidence:** Confirmed.
**Suggested direction:** One integer basis-point helper with explicit half-up (or banker's) rounding and remainder assigned to one leg. Parse major units as decimal strings.

### FLED-17 | Medium | Concurrency | Recurring expense generation is not idempotent
**Evidence:** `generateOne` (`recurring_expense_schedule_service.go:438-500`) creates the expense (its own tx) and then `scheduleRepo.Update(MarkGenerated)` separately. A failed update is only logged ("we'll retry the date-advance next tick"). There is no row lock on due schedules and no unique `(recurring_schedule_id, period)` on expenses. Run-now (FLED-11) and cron can overlap.
**Impact:** Duplicate expenses, which are owner-charged when the bearer is the owner.
**Confidence:** Confirmed.
**Suggested direction:** Use one tx per schedule with `FOR UPDATE SKIP LOCKED`, and add a unique key on the generated period.

### FLED-18 | Medium | Concurrency | Per-tenant agency account has no unique constraint
**Evidence:** `financial.agency_accounts` (baseline `:3440-3462`) has only non-unique `idx_agency_accounts_tenant_id`, although the table comment says "One agency account per tenant". It is created lazily via `GetOrCreateCtx` (e.g. `owner_advance_service.go:390`).
**Impact:** Concurrent first postings can create two agency accounts. Legs and balances then split between them (resolution uses `GetByTenantID`).
**Confidence:** Likely.
**Suggested direction:** Unique `(tenant_id, kind)` plus `ON CONFLICT DO NOTHING` / re-read.

### FLED-19 | Medium | Errors | Raw error text returned on 500s
**Evidence:** `presentation.SendErrorResponse` always sets `Details = err.Error()` (`internal/shared/presentation/errors.go:53-77`). There are 101 `StatusInternalServerError, ..., err)` call sites in this slice's handlers, e.g. `owner_advance_handler.go:156`, `account_handler.go:594`, `recurring_expense_schedule_handler.go:594`.
**Impact:** SQL/pgx error text (table and constraint names, sometimes values) reaches clients.
**Confidence:** Confirmed.
**Suggested direction:** Log internally and return a code only for 5xx.

### FLED-20 | Low | Validation | Batch ledger endpoints are unbounded and non-atomic
**Evidence:** `BatchLedgerRequest.Entries` has no max (`ledger_service_batch.go:26`); each item is a separate tx with partial success (`:59-110`, `:127-165`).
**Impact:** Large requests hold connections; a partial batch leaves half-posted business operations.
**Confidence:** Confirmed.
**Suggested direction:** Cap the size and offer an all-or-nothing mode.

### FLED-21 | Low | Data quality | Tenant id used as a placeholder property id
**Evidence:** `PropertyID: tenantID` in `disbursement_service.go:803`, `ledger_adjustment_service_alt_b.go:83`, `owner_advance_service.go:410`, `ledger_service.go:318`.
**Impact:** Property-level reports pick up fake property ids.
**Confidence:** Confirmed.
**Suggested direction:** Make `property_id` nullable on these transactions.

### FLED-22 | Low | Robustness | Byte slicing of UTF-8 reason text
**Evidence:** `owner_advance_service.go:396` `advance.Reason[:min(len(advance.Reason), 60)]`.
**Impact:** Invalid UTF-8 in descriptions shown in French ledgers.
**Confidence:** Confirmed.
**Suggested direction:** Truncate by rune.

### FLED-23 | Info | gRPC | Owner gRPC services unregistered; server has no auth
**Evidence:** `internal/grpc/server/server.go:129-142`: the interceptor chain is recovery + prometheus + logging only ("TODO: Add authentication interceptor"). `RegisterServices` (`:170-215`) registers Payment, Auth, Authorization, UserManagement, Notification, RenterManagement, Property and Listing, plus reflection. `owner_payout_service.go`, `owner_financial_service.go` and `owner_statement_service.go` in `internal/grpc/server` are **never registered** (dead code), so the owner payout path is not reachable over gRPC.
**Impact:** Nothing in this slice is reachable over gRPC. The registered services are a lead (see §5).
**Confidence:** Confirmed.
**Suggested direction:** Delete the dead servers or register them only behind an auth interceptor.

### FLED-24 | Info | Payout | Disbursement transitions are well guarded (positive)
**Evidence:** `disbursement_service.go:748` `GetByIDForUpdate` inside `WithinTenantTx`; idempotency key `disbursement:<tenant>:<id>` on the payout transaction (`:775`, unique `uq_transactions_tenant_idempotency_key`); status machine (`domain/disbursement.go:295-364`).
**Impact:** None. The same request cannot post a payout twice; the remaining gaps are FLED-08, FLED-09 and FLED-12.
**Confidence:** Confirmed.
**Suggested direction:** Apply the same pattern to adjustments and advances (FLED-10).

## 4. AuthZ matrix

Personas are decided by `DataAccessMiddleware` → `persona.AllowRoute` (`shared/presentation/middleware/data_access.go:186-201`, `shared/authz/persona/routes.yaml`): renter = `/renters/me/*`; owner = `/owners/me/*` (+ notifications, files); vendor has no grants and cannot sign in. Casbin `:own` scope is non-deciding, so `financial:read:own` (property_owner) passes `RequirePermission("financial","read")`. Other-tenant: tenant comes from the JWT and RLS `tenant_isolation` applies on every table below (by-id lookups are tenant-scoped).

| Route group | Route gate | Handler/service check | Renter | Owner | Vendor | Other tenant |
|---|---|---|---|---|---|---|
| `/accounts/renters/*` (`financial_routes.go:243-268`) | financial:read/create/update | tenant only | ✅ persona | ✅ persona | ✅ no login | ✅ RLS |
| `/accounts/owners/*` (`:271-287`) incl. `/:id/ledger/payouts` (disbursements:prepare) | financial:*, disbursements:prepare | tenant only; payout bypasses approval (FLED-09) | ✅ | ✅ | ✅ | ✅ |
| `/accounts/agency/*` (`:290-301`) | financial:read/create | tenant only | ✅ | ✅ | ✅ | ✅ |
| `/transactions/:id/legs` (`:418-421`) | financial:read | tenant only | ✅ | ✅ | ✅ | ✅ |
| `/ledger-adjustments/*` (`:378-411`) | financial:read/create/update | no maker-checker (FLED-13), no lock (FLED-10) | ✅ | ✅ | ✅ | ✅ |
| `/disbursements/*` (`:512-537`) | disbursements:prepare / agency_financials:view / financial:read/update | FOR UPDATE + idempotency (FLED-24) | ✅ | ✅ | ✅ | ✅ |
| `/owners/advances*` (`:428-433`, `:715-718`) | financial:read | tenant only | ✅ | ✅ | ✅ | ✅ |
| `/owners/:id/advances/*` (`:436-449`) | financial:read/create/update | `:id` ignored on get/approve/reject/recoupments | ✅ | ⚠️ `GET /owners/me/advances/:advance_id(/recoupments)` reaches any advance (FLED-04); writes need financial:update/create, which owners lack | ✅ | ✅ |
| `/owners/me/financial/advances*` (`:452-459`) | **none** | userID used as owner id; GetByID tenant-only | ✅ persona | ❌ reads other owners' advances (FLED-04) | ✅ | ✅ |
| `/expenses/*` (`:327-343`) | financial:* | tenant only | ✅ | ✅ | ✅ | ✅ |
| `/expenses/schedules/run-now` (`:470`) | financial:update | none, cross-tenant sweep | ✅ | ✅ | ✅ | ❌ triggers other tenants' generation (FLED-11) |
| `/expenses/schedules/*` CRUD (`:472-478`) | financial:* | tenant only | ✅ | ✅ | ✅ | ✅ |
| `/vendors/*` (`:349-356`, `:710`) | module gate + financial:* | tenant only | ✅ | ✅ | ✅ | ✅ (Likely) |
| `/revenue/*` (`:131-145`) | financial:read/create, reports:view | not reviewed in depth | ✅ | ✅ | ✅ | ✅ (Likely) |
| `/financial/dashboard-kpi`, `/dashboards/*`, `/financial/reconciliation/invoice-ledger` | financial:read | tenant only | ✅ | ✅ | ✅ | ✅ (Likely) |
| `/outbox/replay-transactions-to-ledger`, `/outbox/reconcile-owner-balances` (`:885-893`) | RequireAuth + SystemAdminOnly (role-name match, `data_access.go:451`) | `?tenant_id=` from query, by design | ✅ | ✅ | ✅ | system admin only; destructive (FLED-07, FLED-03) |

Within-tenant staff: `financial:read` (property_manager, collections_agent, accountant, agency_manager) reads every owner/renter/agency ledger; `disbursements:prepare` (accountant, agency_manager) can complete owner payouts (FLED-09).

## 5. Cross-module leads

1. **gRPC** (`internal/grpc/server/server.go:129-142,170-215`): no auth interceptor; `PaymentService` is registered and takes `tenant_id` from the request (`financial_server.go:64,123,161`); reflection is on; flags enable the server at 100 %. Unauthenticated cross-tenant payment/invoice RPCs if `:9090` is reachable (financial-payments / Phase 2, L9).
2. `POST /recurring-schedules/trigger-generation` is gated by `financial:read` (`financial_routes.go:323`), and `/generate-and-schedule` is ungated (`:307`) (financial-billing).
3. Casbin scope column non-deciding (`shared/authz/enforcer.go:92-99`): every `x:y:own` grant equals `x:y`. Together with the persona grant `/api/v1/owners/me/*`, any `/owners/:id/...` route becomes owner-reachable with `id=me` (owner, auth-user slices).
4. `payment_service.go:886-925`: commission truncation and swallowed `RecoupFromPayment` errors on the rent-payment path (financial-payments).
5. `SystemAdminOnlyMiddleware` / `isSystemAdmin` trust JWT role-name strings (same root as L1) (auth-user).
6. `presentation.SendErrorResponse` echoes `err.Error()` platform-wide (Phase 2).
7. `SumOwnerLedgerBalance` / `SumOwnerClearedFunds` are reused by owner statements (Temporal StatementWorkflow), so FLED-03 also affects owner statements (owner slice).

## 6. Doc vs code mismatches

1. `docs/operations/p5-lockdown-runbook.md`: "LedgerProjector … runs under the migration_role permissions". In code it writes via the RLS pool as `DB_EXECUTION_ROLE=app_user`, so applying the REVOKE would break all ledger writes.
2. Same runbook: "The rebuild is idempotent". Ledger rows are, but balances are re-applied and hint-dependent legs are lost (FLED-07).
3. Same runbook: the 20 `use_alt_b_*` flag prerequisites no longer exist in code.
4. Baseline comments on `financial.ledger_entries` ("Immutable after creation", "SUM(amount) for a transaction should net to zero") and on `transaction_reconciliation` (double-entry check) are contradicted by the grants, the rebuild DELETE and the leg sign conventions (FLED-05, FLED-06).
5. `queries/ledger_entry.sql:136-141` says the owner sum includes "manual adjustments". Those legs carry placeholder account ids (FLED-03).
6. Route comment `financial_routes.go:405` says ledger-adjustment post is "the only UI path to write to financial.ledger_entries". Owner credits/debits/payouts/batches, agency income/expense, renter charges/payments and disbursements also write.
7. `owner_advance_handler.go:505` says "userID = ownerID for owners". The owner module resolves owners via `GetByUserID`.
8. Map §2.1 lists `/owners/me/financial/advances` as ungated. That is correct at route level; the persona policy confines it to owners, but there is no per-owner scoping (FLED-04).

## 7. Not verified statically

- Whether the manual REVOKE was ever applied, and the actual grants on `financial.ledger_entries` in staging/production. Needs `\dp`.
- Whether `TenantContextMiddleware`'s lazy UoW puts a live pgx tx in the request ctx before `RunNow` executes, which decides the FLED-11 outcome.
- Whether the outbox relay sets a JetStream `Nats-Msg-Id` (dedup window 120 s), which bounds FLED-14.
- Production data: magnitude of FLED-01/02 (existing XOF advances and schedules) and how far `owner_accounts.balance` has drifted from intent (FLED-03). Suggested check: compare `balance` against Σ `balanceDelta` per owner account.
- `FindPendingPayout` SQL (assumed to read `owner_accounts.balance`).
- Revenue, reporting and dashboard query logic (only route gates and money DTOs reviewed).
