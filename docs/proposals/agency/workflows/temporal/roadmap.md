# Temporal Workflow Roadmap

**Date:** 2026-06-07
**Status:** Approved — Owner Monthly Statement + Rent Payment Cycle land in the KCRA pilot
**Author:** Claude / sdeby

## Revision History

| Date | Change |
|---|---|
| 2026-06-07 | Initial draft. Tier 1 (Owner Statement + Rent Payment Cycle) moved up from "post-pilot Phase 1" to "ship with the KCRA pilot". |

## TL;DR

After the lease-activation pilot, the next two highest-ROI workflows are
the **Owner Monthly Statement** and the **Rent Payment Cycle with grace
period**. Both will ship as part of the KCRA pilot (not post-pilot). The
remaining roadmap items stay in Tier 2/3 until concrete triggers fire.

## When to Temporalize

A workflow earns a Temporal home when at least two of these are true:

| Signal | Why it matters |
|---|---|
| Multi-step with state that must survive a crash | Crash-resume is Temporal's core; fire-and-forget loses mid-flight state |
| Long-running (hours → months) | Native timers + sleeps; an event handler can't park for 30 days |
| Saga semantics (compensation if a later step fails) | Temporal makes rollback first-class; manual compensation is brittle |
| Human-in-the-loop (signals, approvals) | Signals + queries are built-in; pollable HTTP endpoints are not |
| You need to see "where is this stuck" | Web UI history is free; event-bus state dashboards are bespoke |
| Scheduled / recurring with per-instance audit | Schedules + history beat cron + log-grep |

When none of these fire — webhook receivers, audit logs, search-index
updates, single-step notifications, KPI aggregation — stay on
fire-and-forget event handlers or cron.

## Roadmap

### Pilot (KCRA, now)

| Order | Workflow | Why first |
|---|---|---|
| 1 | **Lease Activation** (shipped) | Smallest viable workflow; proves outbox → JetStream → starter → worker chain |
| 2 | **Owner Monthly Statement** | Recurring/scheduled; proves Temporal Schedules; lower stakes since output is reviewable before sending |
| 3 | **Rent Payment Cycle + Grace Period** | Long-running timers + signal-driven escalation; highest user-facing impact; replaces today's cron + handler patchwork |

### Tier 2 — post-pilot, high-value but bigger lift

| Workflow | Trigger to start | Why it's hard |
|---|---|---|
| Lease termination / move-out | First customer asks for it after KCRA proves out | Weeks-long saga: inspection → deposit calc → refund → unit vacate; tight coupling with maintenance + financial |
| Renter onboarding / vetting | When external credit / background-check integrations land | External-API retry policies, comp on rejection (refund app fee), audit-grade history |
| Property sale / transfer | When the sale module is built | Multi-party / multi-document / months-long; would inform the modeling, not wrap existing code |
| Maintenance request lifecycle | When ops complains about "stuck-at-vendor-accepts" requests | Multi-actor (renter / agency / vendor / owner), frequent stalls today, prime UI-visibility win |

### Tier 3 — useful but lower priority

Vendor onboarding · Tax remittance · Insurance/compliance renewals · DocuSign signature flow · Data imports (resume-on-failure) · Bank reconciliation.

### Stay on fire-and-forget / cron — don't Temporalize

Webhook receivers · Audit log writes · Search-index updates · One-off email/SMS notifications · KPI / analytics aggregation.

## Pilot expansion — Workflows 2 + 3

### Workflow 2 — Owner Monthly Statement

**Trigger.** Temporal Schedule, one per tenant, fires on
`tenant_lease_defaults.statement_day_of_month` (existing field) at
06:00 tenant local time. Spawns one child workflow per active owner.

**Workflow shape (sketch).**

```
StatementWorkflow(tenant_id, owner_id, period_start, period_end)
  ├── GatherOwnerRents          → existing OwnerStatementService.GatherLineItems
  ├── ComputeFeesAndCommission  → existing OwnerStatementService.ComputeFees
  ├── PersistDraftStatement     → existing OwnerStatementService.SaveDraft
  ├── (Schedule a signal channel `review_decision` w/ 3-day timer)
  ├── select:
  │     ├── signal review_decision = "approve" → GeneratePDF + DeliverStatement
  │     ├── signal review_decision = "edit"    → return to caller (workflow keeps state)
  │     └── timer fires (3d, no human review)  → auto-approve per tenant policy
  ├── RecordPayout              → existing PaymentBatchService
  └── return StatementResult
```

**Activities reuse the existing `OwnerStatementService`** — the workflow
is the orchestrator, not a re-implementation. The service stays the
source of truth for amounts, line items, and document content.

**Parallel-run during pilot.** Existing batch scheduling
(`batch_schedule_handler.ScheduleTypeMonthlyOwnerStatements`) stays
enabled. The Temporal workflow runs alongside it, gated by the per-tenant
`temporal_enabled` flag — when on, the workflow is authoritative AND the
batch job skips that tenant. Cutover (disable batch path for graduated
tenants) is a Phase 1 cleanup after a clean 4-week observation window.

### Workflow 3 — Rent Payment Cycle with Grace Period

**Trigger.** Domain event `rental.payment.scheduled` — **this event
needs to be ADDED** (does not exist today). Fires from the existing
payment-schedule generator when a `rent_payment` row is inserted
during lease activation. One workflow per rent_payment row, lives from
creation through paid / escalated. Workflow ID: `rent-payment:<payment_id>`.

**Existing payment events — don't confuse them with the trigger above:**

| Event | Already fires? | When | Role in the workflow |
|---|---|---|---|
| `rental.payment.scheduled` | **No — to add** | At rent_payment row insertion | Workflow START (Workflow Starter Consumer route) |
| `rental.payment.due` | Yes | Reminder cron tick when due_date approaches | Not used by the workflow — the workflow's own timer drives the due-date wait |
| `rental.payment.overdue` | Yes | `PaymentService.MarkPaymentAsOverdue` is called | Not used — the workflow calls the same service from inside |
| `rental.payment.received` | Yes | `PaymentService.RecordPayment` commits + publishes via outbox | **`paid` signal source** (Workflow Starter bridges the event into a signal to `rent-payment:<payment_id>`) |

**Receipt generation today (independent of Temporal, but flagged for cleanup):**
`PaymentService.RecordPayment` triggers receipt generation through TWO
parallel paths — an inline `go func()` (`maybeGenerateReceiptAsync`)
that calls `receiptGen.GenerateReceipt(...)` directly, AND the
`rental.payment.received` event whose `documents/infrastructure/events/
rental_event_handlers.go` consumer also calls `receiptGen.GenerateReceipt(...)`.
The document layer dedups by `(lease|prospect)+receipt` so end users
don't see duplicates, but two code paths racing for the same artefact
is a code smell to tidy up after the pilot stabilises (separate
follow-up; the Temporal payment-cycle workflow does NOT touch receipts).

**Workflow shape (sketch).**

```
PaymentCycleWorkflow(tenant_id, lease_id, payment_id, due_date,
                    grace_period_days, late_fee_policy)
  ├── (timer) wait until due_date
  ├── select:
  │     ├── signal "paid"  → close workflow with status="paid"
  │     └── timer expires  → continue
  ├── SendRentDueReminder   → existing ReminderService.sendRentDueReminder
  ├── (timer) wait grace_period_days
  ├── select:
  │     ├── signal "paid"  → close with status="paid"
  │     └── timer expires  → continue
  ├── MarkOverdue           → existing PaymentService.MarkPaymentAsOverdue
  ├── ApplyLateFee          → existing PaymentService.ApplyLateFee
  ├── loop {3, 7, 14, 30 days}:
  │     ├── SendOverdueReminder → existing ReminderService.sendOverdueReminder
  │     └── select { signal "paid" → close; timer → next iteration }
  └── TriggerEvictionWorkflow → spawn child workflow (post-pilot)
```

**`paid` signal source.** A new Workflow Starter route on
`rental.payment.received` (already published via outbox today) signals
the matching `rent-payment:<payment_id>` workflow with a `paid` signal
when the rent_payment row transitions to status='paid' or 'overpaid'.
PaymentService stays untouched — the bridge lives in the starter
consumer, which already owns "domain event → workflow action" routing.

**Activities reuse the existing `ReminderService` and `PaymentService`** —
same pattern as the statement workflow. Cron path
(`reminder_scheduler.ProcessOverdueRemindersForAllTenants`) stays
enabled in parallel for non-Temporal tenants.

**`continue-as-new` budget.** Workflow histories grow with reminder
iterations. After 12 months of overdue (rare but possible), the history
gets long; use `workflow.NewContinueAsNewError` at the start of each
reminder iteration to roll history. Default Temporal practice; not
controversial.

## Decision points (asked + answered)

| Question | Answer |
|---|---|
| Parallel-run or full cutover? | **Parallel.** Existing cron + batch paths stay enabled; Temporal workflow is authoritative only for tenants with `temporal_enabled=true`. Cutover after 4-week clean observation. |
| Activities — full integration or Phase-0 stubs? | **Full.** Activities call the real `OwnerStatementService` / `ReminderService` / `PaymentService` methods. Phase-0 stubs were only because those services were already wired to fire-and-forget handlers covering the lease-activation domain; here the workflow IS the orchestrator. |
| Owner Statement trigger — Schedule vs event? | **Schedule.** Temporal Schedule (one per tenant) on `tenant_lease_defaults.statement_day_of_month`. Event-triggered would race the batch path. |
| Payment Cycle trigger — per-payment vs per-lease? | **Per-payment.** One workflow per `rent_payment` row. Simpler state machine; auto-completes; aligns with Workflow ID = `rent-payment:<payment_id>`. |
| What if `grace_period_days` changes mid-cycle? | Workflow re-reads via signal `update_grace_period` (rare; ops manual). Default behavior: snapshot grace at workflow start. |

## Pilot success criteria (additive)

The pilot's existing criteria (lease activation, KCRA tenant, 4-week
observation) extend with:

- **Owner Statement.** At least one full monthly cycle completes via
  Temporal for KCRA. Web UI shows the workflow per owner, with the
  review-signal step visible. No double-statements (Temporal + batch).
- **Payment Cycle.** At least one rent_payment row goes through the
  full {created → due reminder → paid signal → close} path via Temporal.
  At least one goes through {created → due → grace → overdue → late fee
  → reminder loop → paid signal} to exercise the long path.
- **Cron coexistence.** The batch scheduler and reminder scheduler do
  not double-fire for KCRA. Verified by structured-log counters
  (`workflow_path` vs `cron_path` per tenant).

## Out of scope (still)

- Eviction workflow (spawn at end of Payment Cycle's reminder loop) —
  domain logic doesn't exist yet; Tier 2.
- Multi-currency owner statements with FX conversion — not needed for
  KCRA (XOF only).
- Per-statement DocuSign signature collection — owners don't sign
  statements; tenants don't sign rent receipts; nothing to wire today.
- Tenant-facing UI showing payment workflow state — internal-ops only
  during pilot.
