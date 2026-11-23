# Phase 1 — backend slice `rental-ops`

## Status: complete

Commit audited: `4a1761f32` (main). Static review only: nothing was run, built or migrated. Finding prefix `ROPS-`.

---

## 1. Scope covered

**Routes**
- `/api/v1/rent-payments/*` (`rental_routes.go:194-236`): list, get, events, PATCH dispatcher, deprecated `POST /:id/{process,late-fee,refund}`, create, search, overdue, pending, due-in-range, financial-summary, process-overdue. Also `GET /leases/:id/payments`.
- `/api/v1/reminders/process` (`rental_routes.go:240-245`).
- Legacy settlement `/api/v1/leases/:id/settlement*` (`rental_routes.go:151-156`).
- Move events (`move_event_routes.go`), move-out settlement and barème (`move_settlement_routes.go`), renter-portal move events (`renter_move_routes.go`, middleware **B**).

**Code read**
- Services: `payment_service.go`, `payment_lifecycle.go`, `payment_query.go`, `receipt_id.go`, `reminder_service.go`, `settlement_service.go`, `lease_settlement_service.go`, `move_event_service.go`, `move_comparison.go` (partial), `proforma_expiry_sweep.go`.
- Domain: `rent_payment.go`, `lease_credit.go`, `settlement.go`, `lease_settlement.go`, `events_lease.go`, `events_payment.go`.
- Repositories: `rent_payment_repository.go` (+ sqlc), `payment_tx_writer.go`, `lease_settlement_repository.go`, `move_event_repository.go`.
- Adapters: `adapters/documentgen/*` (assemblers; Handlebars engine `documents/infrastructure/rendering/handlebars_engine.go` for escaping) and `adapters/statements/renter_statement_source.go`.
- Wiring: `bootstrap/modules/{rental.go (RegisterRoutes, reminder wiring), rental_river.go, move_inspection_template_wiring.go, move_settlement_repair_wiring.go, maintenance_renter_scope_adapter.go, temporal.go (PaymentCycle routes and activities)}`, `internal/workflows/rental/payment_cycle.go`, `rental/infrastructure/jobs/proforma_expiry_worker.go`.
- gRPC: `internal/grpc/server/rental_*.go`, `server.go`.
- DB: baseline DDL, RLS and constraints for `rental.rent_payments`, `rent_payment_events`, `lease_settlements`, `lease_settlement_lines`, `move_events`, `condition_reports(_items|_signatures)`, `meter_readings`, `key_custody`, `bulk_import_*`.
- AuthZ inputs: `shared/presentation/middleware/data_access.go`, `shared/authz/persona/{persona.go,routes.yaml,model.conf}`, `configs/roles/real-estate-professional.yaml`.

**Skipped or shallow**
- Leases, renters, prospects, renter portal and invitations belong to the `rental-leases` agent.
- I did not audit the financial and owner consumers beyond what was needed to judge the impact of the rental events.
- `move_comparison.go` and `lease_contract_assembler.go` were only checked for tenant scoping.
- The rental bulk import is dead code (ROPS-21); the live bulk import lives in the import module.

---

## 2. Summary table

| ID | Severity | Area | Title | Confidence |
|---|---|---|---|---|
| ROPS-01 | High | AuthZ | Rent-payment writes have no effective permission check (authz never wired; deprecated aliases unchecked) | Confirmed |
| ROPS-02 | High | Concurrency/Money | Rent-payment transitions: unlocked read-modify-write, no idempotency key, no unique keys | Confirmed |
| ROPS-03 | High | Money/Events | Reverse/refund/late fee never reach financial; a reversed payment still reads "paid" | Confirmed |
| ROPS-04 | High | AuthZ/Integrity | Renter can rewrite the agency's signed exit/entry inspection | Confirmed |
| ROPS-05 | High | Money/Validation | Move-out settlement lines fully client-controlled (negative, foreign currency, forged `auto`, unchecked ids) | Confirmed |
| ROPS-06 | High | Concurrency/Events | Settlement finalize not atomic: double publish, Save can un-finalize, publish failure swallowed | Confirmed (financial double-post: Needs verification) |
| ROPS-07 | High | Correctness | Rent reminders are never delivered (nil NotificationService panic; Temporal activities run without tenant) | Confirmed |
| ROPS-08 | High | Events/Idempotency | Rental domain events return a random id from `GetEventID()`; owner inbox dedup never matches | Likely |
| ROPS-09 | Medium | Money | Settlement math double-counts late fees, silently drops deductions on currency mismatch | Confirmed |
| ROPS-10 | Medium | AuthZ/Correctness | Legacy `/leases/:id/settlement/*` is auth-only, stateless; "finalize" does nothing | Confirmed |
| ROPS-11 | Medium | Money/Concurrency | Overpayment hold-as-credit / apply-to-next non-atomic and not idempotent | Confirmed |
| ROPS-12 | Medium | AuthZ/Integrity | Staff can sign a condition report as the renter; file ids not validated | Confirmed |
| ROPS-13 | Medium | Dates/Money | Dunning: late fee on the due date itself, partial payments drop out of dunning, workflow closes on partial | Confirmed |
| ROPS-14 | Medium | Events/Tenant | Move-in/move-out events carry the renter id as `tenant_id` | Confirmed |
| ROPS-15 | Medium | Error handling | Raw error text returned to clients across the slice | Confirmed |
| ROPS-16 | Low | Money | `ApplyLateFee` accepts any amount on any status, no event | Confirmed |
| ROPS-17 | Low | Correctness | Settlement accepts a move-in; repair on finalized settlement; duplicate condition reports possible | Confirmed |
| ROPS-18 | Low | Money | Generated documents and aggregates assume exponent 0 / single currency | Confirmed |
| ROPS-19 | Low | Validation | Unbounded search limit, oversize fields → 500, barème writes lack change reason | Confirmed |
| ROPS-20 | Info | AuthZ/gRPC | Rental gRPC service unauthenticated, tenant from message — currently stubs only | Confirmed |
| ROPS-21 | Info | Maintainability | Dead code: rental BulkImportJob + tables, `*ForAllTenants` reminders, legacy settlement publisher | Confirmed |
| ROPS-22 | Info | Docs/DB | `rent_payments` comment cites a non-existent trigger; legacy numeric mirrors never written | Confirmed |

Counts: **Critical 0 · High 8 · Medium 7 · Low 4 · Info 3** (22).

---

## 3. Findings

### ROPS-01 | High | AuthZ | Rent-payment writes have no effective permission check; the PATCH per-action checks are permissive because the authz service is never wired
**Evidence:**
- `cmd/api/bootstrap/modules/rental.go:666`: `m.paymentHandler = rentalHandlers.NewPaymentHandler(m.paymentService)`. `SetAuthzService` is never called on this handler; only `leaseHandler.SetAuthzService` at :661.
- `payment_patch_handler.go:25-29`:
  ```go
  if h.authzService == nil { return true, nil }
  ```
- The deprecated `POST /rent-payments/:id/{process,late-fee,refund}`, `POST /rent-payments` and `POST /rent-payments/process-overdue` (`rental_routes.go:195-233`) call the service with no check at all.

**Impact:**
- Any staff role can record rent as received, clear or reverse cheques, refund, apply arbitrary late fees, and batch-apply late fees of up to 100 % (`late_fee_percentage` ≤ 10000 bp) to every overdue row in the agency. This includes maintenance_coordinator, leasing_agent, property_agent, agency_staff and collections_agent, none of which holds `financial:write` or `lease:payment:*` in `configs/roles/real-estate-professional.yaml`.
- The same staff can read every rent payment and the agency financial summary.
- Renter, property_owner and vendor tokens are blocked earlier by the persona default-deny (`data_access.go:191`, `persona/routes.yaml`).
- Other agencies: blocked (tenant from the JWT + FORCE RLS).

**Confidence:** Confirmed.

**Suggested direction:** Gate every rent-payment write with `RequirePermission`, including the deprecated aliases, create and process-overdue. Wire the authz service and fail closed when it is nil.

### ROPS-02 | High | Concurrency/Money | Rent-payment transitions are unlocked read-modify-write with no idempotency key: retries or concurrency double-record payments
**Evidence:**
- `payment_lifecycle.go:59-232` (`ProcessPayment`): `GetByIDWithTenant` → domain `RecordPayment` (accumulates `AmountPaid += amount`) → `txWriter.UpdatePaymentWithEvent`.
- `rent_payment_repository.go:239-286`: `UPDATE rental.rent_payments SET … WHERE id = $1` (full-row overwrite; the `version` column is ignored, repo comment :26-28).
- The baseline has no unique index on `external_transaction_id`, on `(lease_id, period_index)` for recurring rows, or on `(lease_id, due_date)` (`20261103201816_baseline_schema.sql:11276-11386, 21896-21986`).
- An empty `transaction_id` is auto-generated as `method-<unix ms>` (:68-70), so client retries never collide.

**Impact:**
- A retried partial-payment POST/PATCH adds the amount twice and emits two `rental.payment.received` events.
- Two concurrent full payments both pass the "already paid" guard. Both write an outbox event, so financial and owner process two receipts while the row shows one (lost update).
- The same pattern affects Clear (selective event clear is marked best-effort after commit, :384-390), Reverse, Refund, ApplyLateFee and ProcessOverduePayments.
- `POST /rent-payments` can create duplicate schedule rows for the same period.

**Confidence:** Confirmed (static). Financial-side dedup of the duplicate events was not verified; see ROPS-08.

**Suggested direction:** Load the row with `SELECT … FOR UPDATE` or check `version`, in the same transaction as the write. Require a client idempotency key or unique transaction reference per lease. Add a unique partial index on `(lease_id, period_index)` for recurring rows.

### ROPS-03 | High | Money/Events | Reverse, refund and late fee change `rental.rent_payments` only; a reversed payment still reads "paid"
**Evidence:**
- `payment_lifecycle.go:404-480` (`Reverse`) uses a plain `paymentRepo.Update` and publishes nothing. Comment at :457:
  ```go
  // TODO (Wave 3+): When prior == ClearanceStatusCleared, publish a PaymentReversedEvent so the handler can trigger invoice unsettle and ledger reversal
  ```
- Domain `rent_payment.go:728-752`: `Reverse` sets only `clearance_status=reversed` and leaves `AmountPaid` and `Status` (paid/overpaid) untouched.
- `RefundPayment` (:589) and `ApplyLateFee` (:559) persist the row and an audit row but emit no event.

**Impact:**
- A bounced cheque reversed in rental stays settled in `financial.invoices`, the ledger and owner payouts. It also still counts as paid in rental itself: `GetRemainingBalance`, the settlement arrears (`settlement_service.go:151`) and the dunning queries all read `AmountPaid`/`Status`.
- Refunds and late fees never reach the renter account, so there are two diverging sources of truth for the same money.

**Confidence:** Confirmed.

**Suggested direction:** Make the reversal reduce the amount actually paid and set the status back. Write reverse, refund and late-fee events to the outbox in the same transaction, and consume them in financial. Until that exists, forbid these actions on rows already posted to the ledger.

### ROPS-04 | High | AuthZ/Integrity | A renter can rewrite the agency's signed exit/entry inspection through the renter portal
**Evidence:**
- Call path: `renter_move_routes.go:29` → `renter_move_handler.go:116-131` → `move_event_service.go:804-813` (`SaveConditionReportForRenter` only forces `Sign=false`) → `SaveConditionReport` (:586-648).
- `SaveConditionReport` reuses the existing report of the same kind (:612-622).
- `move_event_repository.go:268-307` upserts the report (`signed_by/signed_at` set to NULL), then `DELETE FROM rental.condition_report_items WHERE condition_report_id = $1` and re-inserts the renter's items.
- Nothing checks the move-event status or existing signatures. Signatures live in `condition_report_signatures`, keyed by report id, so they survive the rewrite.

**Impact:**
- After the agency records move-out damage (with photos) and signs, the renter can replace every item on their own lease ("good", no photos). The agency's signature then attests to content the renter wrote, and the evidence for deposit deductions disappears.
- Agency staff can likewise edit a report after both parties signed it.
- Other renters and other agencies are blocked: `loadOwned` checks `lease.renter_id`, and RLS applies.
- Middleware B on this route also skips session revocation (map lead L2).

**Confidence:** Confirmed.

**Suggested direction:** Store the renter's input separately (their own report or comments), never over the agency's items. Lock a report once a party has signed or the move event is completed.

### ROPS-05 | High | Money/Validation | Move-out settlement lines are fully client-controlled
**Evidence:**
- `lease_settlement_service.go:305-340` (`Save`) and `:420-438` (`linesFromDTO`) copy `Amount` (value and currency), `Source`, `EvidenceFileID` and `WorkOrderID` from the request body.
- `domain/lease_settlement.go:96-112`: `ExpensesTotal` sums `l.Amount.Amount` without any currency check and labels the result with the deposit currency.
- `NormalizeLines` (:133-148) drops only zero-amount lines; negative amounts pass.

**Impact:**
- A `move:manage` holder (property_manager, leasing roles per `move_event_routes.go:12-15`) can produce a solde larger than the deposit by adding a negative "expense".
- XOF and EUR lines are summed as if they were one currency.
- Manual lines can be labelled `source=auto` (shown as system-computed).
- The request can attach file or work-order ids that are not checked against the agency.
- The finalize event carries these lines. Financial uses the `unpaid_rent` lines to split owner/commission recognition (`renter_account_service_alt_b.go:101-102`), while the refund it posts is computed from the deposit and the renter's balance only. The signed settlement PDF and the ledger therefore disagree.

**Confidence:** Confirmed on the rental side; the effect on financial is Likely.

**Suggested direction:** Validate amount > 0 and currency = deposit currency. Set `source` on the server. Verify that referenced files and work orders exist in this agency and belong to this settlement.

### ROPS-06 | High | Concurrency/Events | Settlement finalize is not atomic
**Evidence:**
- `lease_settlement_service.go:343-370`: find → `IsTerminal` → `Upsert` → `publishFinalized`. Publishing goes through the direct `EventPublisherService` (not the outbox), and a publish error is only logged (:479-484).
- `lease_settlement_repository.go:122-160`: `ON CONFLICT (id) DO UPDATE SET status = EXCLUDED.status, …` has no `WHERE status <> 'finalized'`.
- `domain/events_lease.go:506`: `GetEventID() domain.ID { return domain.NewID() }`.
- The financial handler dedups on the event id (`settlement_event_handler.go:44-55`).

**Impact:**
- Two finalize clicks produce two `rental.lease.settlement_calculated` events with different ids. Financial `ProcessSettlement` (deposit application/refund posting) can then run twice, unless the renter-account status transition rejects the second run.
- A Save that races a Finalize writes `status='draft'` back after the event was already sent, re-opening a settlement that finance has posted.
- If NATS is down, the settlement stays finalized and financial never receives it.

**Confidence:** Confirmed on the rental side. The double posting needs verification of `RenterAccount.UpdateStatus` transitions (settling→settling, awaiting_refund→settling).

**Suggested direction:** Use a conditional update (`WHERE status <> 'finalized'`, check rows affected). Write the event to the outbox in the same transaction. Use a deterministic event id (e.g. the settlement id).

### ROPS-07 | High | Correctness | Rent reminders are never delivered
**Evidence:**
- `rental.go:525-535` builds `NewReminderService(…, nil /*NotificationService*/, nil /*EmailService*/, nil, …, ReminderConfig{})`; nothing wires them later. `EnableEmailReminders` defaults to false.
- `reminder_service.go:591,658,707` (and :392) then call `s.notificationService.SendNotification` on a nil interface, which panics.
- Temporal activities (`temporal.go:819-823` → `SendRentDueReminderForPayment`/`SendOverdueReminderForPayment`, `reminder_service.go:804-840`) call `leaseRepo.GetByID(ctx, …)`. That reads the tenant from ctx (`lease_pgx_queries.go:28,244`); a Temporal activity ctx has none, so `RunInTenantTx` refuses (`pgx_tenant_context.go:54-55`) and the activity fails 5×.
- `ProcessOverdueReminders` uses the same tenant-less `GetByID` (:275, :309).
- The `*ForAllTenants` entry points are never called.

**Impact:**
- No rent-due, overdue or lease-expiry reminder is sent, by either the manual `POST /reminders/process` (it returns 500 via panic recovery) or the PaymentCycleWorkflow. Temporal is enabled by default in `configs/deployment/env.template:102`.
- Once the dependencies are wired, duplicates follow, because there is no "reminder sent" record:
  - the manual endpoint is auth-only (any staff) and re-sends on every call;
  - a Temporal retry after a notification failure re-sends the email that already went out.

**Confidence:** Confirmed.

**Suggested direction:** Wire the notification and email services. Pass the tenant explicitly (`GetByIDWithTenant`). Record sent reminders keyed by (payment, kind, checkpoint) and check that record before sending. Gate `/reminders/process`.

### ROPS-08 | High | Events/Idempotency | Rental domain events return a random id from `GetEventID()`, defeating consumer inbox dedup
**Evidence:**
- `events_payment.go:38` (`PaymentScheduledEvent`) and `:191` (`PaymentReceivedEvent`), `events_lease.go:272,318` (move events) and `:506` (settlement): each has `GetEventID() domain.ID { return domain.NewID() }`.
- `owner/infrastructure/events/rental_event_handler.go:91`: `HandlePaymentReceived` re-derives the typed event and dedups on `event.GetEventID()`, a fresh UUID per delivery.
- `nats_event_bus.go:308,336`: direct (non-outbox) publishes call `GetEventID()` twice, so the JetStream `MsgID` differs from the envelope `event_id`.

**Impact:**
- Every NATS redelivery of `rental.payment.received` reprocesses the owner draft statement and commission (`FinancialIntegrationService.OnRentPaymentReceived`).
- Combined with ROPS-02, owner balances and commissions can double.
- JetStream's duplicate window cannot drop re-publishes of directly published rental events.

**Confidence:** Likely. The owner-side effect depends on `OnRentPaymentReceived` having no natural idempotency, which is outside this slice.

**Suggested direction:** Give events a stable `EventID` field set once at construction (or the outbox row id). Consumers should dedup on the envelope id, never on a re-derived typed event.

### ROPS-09 | Medium | Money | Settlement math double-counts late fees and silently drops deductions
**Evidence:**
- `settlement_service.go:149-183`: the unpaid-rent deduction is `GetRemainingBalance()`, which already includes `LateFeeAmount`; a separate late-fee deduction is then added on top.
- `_ = calc.AddDeduction(...)` discards the `currency_mismatch` error (`domain/settlement.go:139-142`). With an empty or different deposit currency, every arrears line vanishes.
- `ownerID := lease.CreatedBy` (:78), i.e. a staff user.
- The new move-out draft auto-pulls these lines (`lease_settlement_service.go:404-421`).

**Impact:** Example: rent 100 000, late fee 10 000, nothing paid → 120 000 deducted for a 110 000 debt. With a deposit that has no currency, the renter's debt disappears from the draft.

**Confidence:** Confirmed.

**Suggested direction:** Split the rent and late-fee portions, surface AddDeduction errors, and resolve the real owner.

### ROPS-10 | Medium | AuthZ/Correctness | Legacy `/leases/:id/settlement/*` is auth-only and stateless; "finalize" does nothing
**Evidence:**
- `rental_routes.go:151-156`: no `RequirePermission`.
- `settlement_handler.go:107-146`: `AddDeduction` recomputes and adds in memory only.
- `:162-188`: `Finalize` recomputes without any manual deductions.
- `rental.go:747-751` passes a `nil` event publisher, so `FinalizeSettlement` publishes nothing yet returns 200 "Settlement finalized".
- `err.Error()` is used as the response message (:86,127,141,177,217).

**Impact:** Any staff role can call these routes. Callers believe a settlement was finalized and sent to finance when nothing was persisted or emitted. Personas are blocked by DataAccess.

**Confidence:** Confirmed.

**Suggested direction:** Retire the legacy routes (410) in favour of `/move-events/:id/settlement`.

### ROPS-11 | Medium | Money/Concurrency | Overpayment hold-as-credit / apply-to-next is non-atomic and not idempotent
**Evidence:**
- `payment_lifecycle.go:503-557` → `payment_service.go:734-760`: the first `ProcessPayment` runs in its own transaction; the lease update runs in another.
- `DeriveReceiptID(…, time.Now().UTC(), …)` mixes the current date into what its comment calls a deterministic, re-run-safe key.
- `domain/lease_credit.go:50-75`: `HoldCredit` appends without checking whether the receipt id is already present.
- When apply-to-next fails, the response is 200 with `OverflowAmount` but nothing was applied (`payment_service.go:apply…ToNextRow`).

**Impact:**
- A retry credits the excess twice.
- Concurrent lease updates can lose credit.
- After a partial failure the money is recorded on neither row while the API reports success.

**Confidence:** Confirmed.

**Suggested direction:** Do the split in one transaction with a lease row lock, and dedupe on receipt id in `HoldCredit`.

### ROPS-12 | Medium | AuthZ/Integrity | Staff can sign a condition report as the renter; signature/photo file ids are not validated
**Evidence:**
- `move_event_service.go:650-738`: `role` (`renter|agency`) comes from the body, and a typed signature needs only a name.
- `signature_file_id` and `photo_file_ids` (also meter `photo_file_id`) are only parsed as UUIDs. Nothing checks that the file exists, belongs to the agency, or relates to this handover; the renter path does the same.

**Impact:**
- Any `move:manage` holder can record a "renter" acknowledgement that names the renter.
- A renter can attach any file id they know as their signature or photo, for example a document from another lease in the same agency.

**Confidence:** Confirmed.

**Suggested direction:** Record who captured a renter signature (with an in-person flag). Verify that referenced files belong to the agency and to the move event.

### ROPS-13 | Medium | Dates/Money | Dunning logic: late fee on the due date, partial payments fall out of dunning, workflow closes on any payment
**Evidence:**
- `payment_lifecycle.go:676`: `if !payment.DueDate.Before(now) { continue }`. `DueDate` is a DATE at 00:00 UTC, so the row is marked overdue and fined on the due date itself, ignoring the lease's grace days and the agency's time zone.
- `FindPendingPayments`/`FindOverduePayments` (`rent_payment_repository.go:392-407`) select only `pending`/`overdue`, so `partial` rows are never fined or reminded.
- `temporal.go:391-411` signals "paid" on every `rental.payment.received`, including partial ones (`IsPartialPayment`), and the workflow closes as paid.
- `temporal.go:384-385` hard-codes `GracePeriodDays: 5, LateFeeAmount: 0`.
- After continue-as-new (`payment_cycle.go:197-199`) the workflow re-sends a "rent due" reminder. `MarkAsOverdue` then fails with "already marked as overdue" (`rent_payment.go:347-349`), so the workflow fails after 5 retries.

**Impact:** Renters are fined early, partially paid rent silently leaves the collections process, and late-fee policy differs between the batch path and the workflow path.

**Confidence:** Confirmed.

**Suggested direction:** Compute "late" as due date + grace days in the agency's time zone, include `partial` rows, signal only when the row is fully paid, and snapshot the lease's late-fee policy into the workflow input.

### ROPS-14 | Medium | Events/Tenant | Move-in/move-out events carry the renter id as `tenant_id`
**Evidence:**
- `move_event_service.go:564-572`: `TenantMoveInEvent{… TenantID: renterID …}` / `TenantMoveOutEvent{…}`.
- `events_lease.go:284,330`: `GetTenantID()` returns that field, so the envelope's `tenant_id` (`nats_event_bus.go:314`) is the renter's profile id.
- Wildcard consumers: realtime hub `rental.>` (`websocket_hub.go:301`), owner `rental.*` handler.

**Impact:** Any consumer that scopes by `GetTenantID()` (inbox rows, RLS, realtime routing, audit) attributes the event to a non-existent agency. Notifications are lost, and any future consumer that scopes by tenant will break.

**Confidence:** Confirmed (producer side); consumer impact Likely.

**Suggested direction:** Separate the `RenterID` and `TenantID` (agency) fields on these events.

### ROPS-15 | Medium | Error handling | Raw error text returned to clients across the slice
**Evidence:**
- `presentation.SendErrorResponse` and `SendErrorResponseWithCode` copy `err.Error()` into `details` (`shared/presentation/errors.go:59-61,74-76`).
- That helper is used on every rent-payment error path (≈40 call sites in `payment_handler.go` and `payment_patch_handler.go`, e.g. :125, :313, :422).
- The move/settlement handlers do the same on their 500 paths (`lease_settlement_handler.go:72`, `renter_move_handler.go:68`).
- The legacy settlement handler uses `err.Error()` as the message itself.
- `reminder_handler.go:77,83,89` returns `"error: "+err.Error()` inside a 200 response.
- An invalid settlement `section`/`source` or an oversized `utility` (varchar 20) becomes a DB check or length error returned as a 500 with the SQL error text.

**Impact:** Schema names, constraint names and internal messages are exposed to every staff user, and client errors come back as 500s.

**Confidence:** Confirmed.

**Suggested direction:** Log the error server-side and return a stable error code; validate enums and lengths before writing.

### ROPS-16 | Low | Money | `ApplyLateFee` accepts any non-negative amount, on any status, with no event
**Evidence:** `domain/rent_payment.go:313-338` checks only `< 0` and currency. It runs on paid, refunded or cancelled rows, which turns a paid row's remaining balance positive.

**Confidence:** Confirmed.

### ROPS-17 | Low | Correctness | Settlement/inspection edge cases
**Evidence:**
- `lease_settlement_service.go:373-387`: `loadMoveEvent` does not check `Direction == move_out`, so a settlement can be created for a move-in.
- `:190-234`: `CreateRepairForLine` checks `WorkOrderID` and then creates the work order (a concurrent double click creates two). It has no finalized check, and it re-`Upsert`s a finalized settlement.
- `condition_reports` has no unique `(move_event_id, kind)` (baseline :10592-10605, :15417-15421), so concurrent first saves (renter and agency) create two exit reports.

**Confidence:** Confirmed.

### ROPS-18 | Low | Money | Generated documents and aggregates assume exponent 0 / a single currency
**Evidence:**
- `documentgen/move_settlement_assembler.go:97,133-148`: `formatSettlementAmount` and `amountInWordsFR` always end in "francs CFA".
- `rental_invoice_assembler.go:693-701` (`formatAmountWithCurrency`) prints minor units as whole units for every currency.
- `lease_receipt_assembler.go:469,586` uses `numberToWordsFR(minor units)`.
- `rent_payment_repository.go:634-670`: `GetTotalCollected`/`GetTotalOutstanding` `SUM` amounts across currencies and label the total with `MAX(currency)`.

**Impact:** Correct for XOF only. A EUR/USD lease would print 100× the amount.

**Confidence:** Confirmed.

### ROPS-19 | Low | Validation | Assorted validation gaps
**Evidence:**
- `POST /rent-payments/search`: `criteria.Limit` is taken from the body with no cap (`rent_payment_repository.go:592-595`).
- Settlement/meter/key text fields have no length validation.
- Barème override `PUT`/`DELETE` (`move_settlement_routes.go:28-29`) lack `RequireChangeReason`, unlike the inspection-template override (`move_event_routes.go:31-32`).

**Confidence:** Confirmed.

### ROPS-20 | Info | AuthZ/gRPC | Rental gRPC service is unauthenticated and takes the tenant from the message — currently stubs only
**Evidence:**
- `grpc/server/server.go:128-141`: both interceptor chains end with `// TODO: Add authentication interceptor when ready`.
- `:195-199` registers `RenterManagementService` when `GRPC_SERVER_ENABLED` (true in `configs/features/feature_flags.json`).
- `rental_renter_service.go:93` and `rental_bulk_import_handler.go:98`: `tenantID, err := domain.ParseID(req.TenantId.Value)`.
- Every RPC ends with `// TODO: Save …` or returns Unimplemented (`rental_bulk_handlers.go:111,180,314,383`).

**Impact:** No data is read or written today. It becomes a cross-tenant write primitive the day the TODOs are filled in.

**Confidence:** Confirmed.

**Suggested direction:** Unregister the service until it has an auth interceptor and takes the tenant from the token.

### ROPS-21 | Info | Maintainability | Dead code in this slice
**Evidence:**
- `rental/domain/bulk_import_job.go` (909 lines): `BulkImportJob` has 0 references, and the `rental.bulk_import_*` tables are unused. The live import is the import module.
- `ReminderService.*ForAllTenants` is never called.
- The legacy `SettlementService` publisher is `nil`.
- The `api/handlers/document_handler.go` route is not wired (map §2.3).

**Confidence:** Confirmed.

### ROPS-22 | Info | Docs/DB | `rent_payments` schema comment cites a non-existent trigger; legacy numeric mirrors are never written
**Evidence:**
- Baseline :11397 says `paid_amount = SUM(applications…) denormalised by trigger trg_rent_payments_paid_amount`. No such trigger exists, and the repo never writes `applications` from `ProcessPayment`.
- `rent_amount`, `paid_amount` and `total_amount` (`numeric(15,2)`) keep their defaults (repo comment :26-28).

**Impact:** Any report or SQL that reads `paid_amount` sees 0.

**Confidence:** Confirmed.

---

## 4. AuthZ matrix

"Staff" means any non-persona agency role without the relevant permission (e.g. maintenance_coordinator, leasing_agent, agency_staff). Persona blocking comes from `DataAccessMiddleware` → `persona.AllowRoute` (`data_access.go:191`, `persona/routes.yaml`). Vendors cannot sign in at all (`persona.CanSignIn`).

| Route group | Route-level gate | Handler/service check | Renter | Owner | Vendor | Other tenant | Staff without perm |
|---|---|---|---|---|---|---|---|
| `GET /rent-payments*`, `GET /leases/:id/payments`, financial-summary (`rental_routes.go:148,196-230`) | Auth A + TenantContext + DataAccess | none (tenant from JWT, RLS) | ✅ blocked | ✅ | ✅ | ✅ (RLS, `GetByIDWithTenant`) | ❌ reads all |
| `POST /rent-payments`, `POST /:id/{process,late-fee,refund}`, `POST /process-overdue`, `POST /search` (:195,208-210,221,233) | same | **none** | ✅ | ✅ | ✅ | ✅ | ❌ ROPS-01 |
| `PATCH /rent-payments/:id` (:199) | same | `checkPermission` but **permissive** (authz nil) `payment_patch_handler.go:25` | ✅ | ✅ | ✅ | ✅ | ❌ ROPS-01 |
| `POST /reminders/process` (:242) | same | none | ✅ | ✅ | ✅ | ✅ (own tenant only) | ❌ (spam once wired, ROPS-07) |
| `/leases/:id/settlement*` legacy (:151-156) | same | none (stateless) | ✅ | ✅ | ✅ | ✅ | ❌ ROPS-10 |
| `/move-events*` (`move_event_routes.go:26-41`) | `move:view` / `move:manage` / `move:configure` | `load` by id + tenant | ✅ | ✅ | ✅ | ✅ | ✅ (⚠️ staff may sign as renter, ROPS-12) |
| `/move-events/:id/settlement*`, charge-schedule (`move_settlement_routes.go:25-33`) | `move:manage` / `move:configure` | move event by id + tenant | ✅ | ✅ | ✅ | ✅ | ✅ (⚠️ content unvalidated, ROPS-05) |
| `/renters/me/move-events*` (`renter_move_routes.go:25-30`) | Auth **B** + TenantContext + DataAccess (renter persona allowed) | `resolveRenter` by JWT user → `loadOwned` (`move_event_service.go:752`) | ⚠️ own leases only, but can overwrite agency report (ROPS-04) | ✅ blocked (persona) | ✅ | ✅ | n/a (needs a renter profile) |
| gRPC `RenterManagementService` (`server.go:195-199`) | **no auth** | tenant from message | ❌ (stubs) | ❌ | ❌ | ❌ (stubs, ROPS-20) | ❌ |
| Document generation `move_settlement:` / `move_inspection:` (assemblers, via documents module) | documents routes (0/33 gated per map) | assembler is tenant-scoped | ✅ (persona) | ✅ | ✅ | ✅ | ❌ any staff can render (lead) |

**Answers to the brief's questions**
- A renter **cannot** record or confirm their own rent payment as paid: all `/rent-payments` routes sit outside the renter persona grants. Any staff member can (ROPS-01).
- A renter **cannot** edit settlement deductions.
- A renter **cannot** sign as the agency on the portal path (role forced to `renter`), but **can** rewrite the content the agency signed (ROPS-04).
- A renter **cannot** read another renter's move-out deductions: there is no renter settlement route, and the move-event portal is own-scoped.

---

## 5. Cross-module leads
- **owner**: `RentalEventHandler.HandlePaymentReceived` dedups on a regenerated id (`owner/.../rental_event_handler.go:91`). Verify `OnRentPaymentReceived` idempotency (ROPS-08).
- **financial**: `PaymentReceivedEventHandler` / `SettlementEventHandler` dedup on the envelope id only. Duplicate events from ROPS-02/06 carry different ids. Verify `RenterAccount` status transitions reject a second `InitiateSettlement`.
- **financial**: there is no consumer for rent-payment reverse, refund or late fee. The invoice and ledger stay settled after a rental reversal (ROPS-03).
- **auth-user**: persona default-deny depends on the role strings in the JWT matching `personaRoleNames`. A custom role with `ui_profile=renter_portal` but a different name would reach staff routes. Also, `isFinancialManager` checks `financial_manager`/"Financial Manager" while the template slug is `finance_manager` (`data_access.go:318-324`).
- **realtime**: the hub subscribes to `rental.>` and broadcasts. Check tenant filtering, especially for move events whose `tenant_id` is a renter id (ROPS-14).
- **documents**: generation endpoints are ungated, so any staff member can render settlement, inspection and receipt documents regardless of `move:*`/financial permissions. Templates use Raymond with `{{ }}` escaping; no rental template uses `{{{ }}}`.
- **tenant-dbcontext**: `InTenantTx` enlists in an ambient tx without re-scoping the tenant (`pgx_tx_context.go:84-104`). Confirm that no ambient tx crosses tenants (e.g. in jobs).
- **Phase 2 (L9)**: the gRPC server has no auth interceptor at all (`server.go:128-141`); the other registered services (auth, payment, user, property, listing) need review.

---

## 6. Doc vs code mismatches
1. `payment_patch_handler.go:16-18` says PatchPayment does "per-action permission checks via RBAC", with permissive mode only in "tests + unwired envs". In production it is unwired, so always permissive (ROPS-01).
2. Swagger on the deprecated rent-payment POSTs says they will be "removed on 2026-07-31" and points to `/api/v1/rental/payments/{id}`. They are still registered, and the path is now `/api/v1/rent-payments/{id}` (`payment_handler.go:199-202` etc.).
3. `settlement_handler.go:149-150` says "Finalize… publish the event for financial processing"; the publisher is nil (ROPS-10).
4. `receipt_id.go` and the `applyExcessAsCredit` comment claim re-runs are no-ops, but the key includes the current date and `HoldCredit` doesn't dedupe (ROPS-11).
5. The baseline column comment cites trigger `trg_rent_payments_paid_amount`, which does not exist (ROPS-22).
6. `renter_move_routes.go:11-15` says "the same Auth … middlewares as the rest of the renter portal". True, but that is legacy middleware B (no session check), not the main auth middleware.
7. The `rental.go:526-533` comment "NotificationService — wired later if available" is never fulfilled (ROPS-07).
8. CLAUDE.md does not mention Temporal or River at all, although both drive rent-payment and proforma flows (map §9.5).

---

## 7. Not verified statically
- Whether duplicate `rental.payment.received` / `settlement_calculated` events cause double ledger postings: needs the financial/owner handlers' natural idempotency and the `RenterAccount.UpdateStatus` transition table.
- Whether the request-level `PgxUoW` (`TenantContextMiddleware`) puts a tx in ctx, which would make the read and write of ROPS-02 share one transaction. Even so there is no row lock, so the race remains.
- Gin recovery behaviour on the reminder nil-interface panic (expected 500) and the Temporal SDK's panic-to-error conversion.
- The `TEMPORAL_ENABLED` and `GRPC_SERVER_ENABLED` values actually deployed, and whether port 9090 is reachable from outside the host.
- Whether any agency uses a currency other than XOF (impact of ROPS-18).
- Realtime hub tenant filtering for `rental.>` events.
- Rental River job: `rental_proforma_expiry_sweep` takes tenants from a SECURITY DEFINER lister and sets the tenant ctx per tenant (`proforma_expiry_sweep.go:55-57`). It looked correct, and the expiry logic itself (`ExpireOverdueProformas`) belongs to the `rental-leases` slice.
- Statements adapter (`renter_statement_source.go`): tenant-scoped reads; no issue found.
