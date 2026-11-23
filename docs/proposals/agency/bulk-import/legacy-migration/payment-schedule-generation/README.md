# Payment Schedule Generation During Legacy Import

**Status:** Draft — proposal for review
**Scope:** Behavior of automatic rent payment generation triggered by lease creation, specifically as it interacts with the legacy combo importer.

## Revision History

| Date | Change |
|------|--------|
| 2026-05-15 | Initial draft. Documents current behavior, identifies issues from the V5 migration analysis, and proposes flexibility controls for the legacy import flow. |
| 2026-05-16 | Added §5 (UI surfacing of the new options). Resolved §7 open questions (was §6): opening balance handled via the existing renter-payments `opening_balance` column; `payment_day` confirmed irrelevant when schedule is skipped; renewal flow does not inherit the flag; no in-flight cleanup runbook needed (data will be re-imported). |
| 2026-05-16 | **Implemented.** Phase A (4.1) + Phase B HIGH (4.2) + 4.5 shipped together. See [`../../../../implementation/agency/bulk-import/legacy-migration/payment-schedule-generation/PROGRESS_TRACKER.md`](../../../../implementation/agency/bulk-import/legacy-migration/payment-schedule-generation/PROGRESS_TRACKER.md). Phase 4 (renter-payments) discovered the existing code path already handles opening_balance correctly under skip mode — only regression-guard tests were needed, no logic change. |
| 2026-05-16 | **§4.7 (dry-run preview) implemented** — MVP scope, legacy_combo only, plan-only mode (Option A). See [`../../../../implementation/agency/bulk-import/legacy-migration/dry-run-preview/PROGRESS_TRACKER.md`](../../../../implementation/agency/bulk-import/legacy-migration/dry-run-preview/PROGRESS_TRACKER.md). Mid-flight bug discovered + fixed: the HTTP handler and frontend FormData serializer never carried `skip_payment_schedule`/`generate_schedule_from_date` — wizard's choice was silently dropped. Patched with regression test. |

---

## 1. Background

The `LegacyComboImportProcessor` does **not** create rent payment records directly. It builds a `CreateLeaseRequest` from each CSV row and calls `LeaseService.CreateLease(...)`. Lease creation then auto-generates the full month-by-month payment schedule for the lease's lifetime.

This document captures that flow as it works today, calls out the issues observed in the Butler V5 migration (May 2026), and proposes new controls so operators can decide what to generate.

---

## 2. Current Behavior

### 2.1 Entry point

`internal/modules/import/infrastructure/processors/legacy_combo_import_processor.go:3147`

```go
response, err := p.leaseService.CreateLease(ctx, createReq, tenantID, userID)
```

The importer is unaware of payment generation. Everything that follows is owned by the rental module.

### 2.2 Auto-trigger inside `LeaseService.CreateLease`

`internal/modules/rental/application/services/lease_service.go:527-531`

```go
// Generate initial payment schedule
if err := s.generatePaymentSchedule(ctx, lease, tenantID, createdBy); err != nil {
    // Log error but don't fail the lease creation
    fmt.Printf("Failed to generate payment schedule: %v\n", err)
}
```

Failures are logged but swallowed — the lease is considered successfully created even if zero payments were generated.

### 2.3 The schedule generator

`lease_service.go:957-1005` — `generatePaymentSchedule(ctx, lease, tenantID, createdBy)`

Algorithm:

1. Start at `lease.StartDate`. Loop while `currentDate <= lease.EndDate`.
2. Compute `dueDate := time.Date(currentDate.Year(), currentDate.Month(), lease.LeaseTerms.PaymentDay, ...)`.
3. **First-month adjustment**: if month #0's `dueDate` is before the lease start (e.g., lease starts on the 15th but `PaymentDay=1`), shift it forward by one month.
4. **Hard stop**: if `dueDate.After(lease.EndDate)`, break.
5. **Dedup**: `s.paymentRepo.FindByLeaseAndDueDate(ctx, lease.ID, dueDate, tenantID)`. If a payment already exists for this `(lease_id, due_date)`, skip and advance one month. Makes re-runs idempotent.
6. Build the payment via `rentalDomain.NewRentPayment(lease.ID, lease.CalculateTotalMonthlyCharges(), dueDate, tenantID, createdBy)` and persist via `s.paymentRepo.Create(...)`.
7. Advance `currentDate` by one month; repeat.

### 2.4 The amount on each payment

`lease.go:373` — `Lease.CalculateTotalMonthlyCharges()` returns:

- `lease.MonthlyRent`
- Plus `RentalConditions.Fees.CalculateMonthlyRecurringFees(currency)` — the structured recurring fees parsed from `lease_recurring_fees` in the CSV (`legacy_combo_import_processor.go:3134-3142`).
- Plus legacy surcharges still on the model: `PetRentSurcharge`, `ParkingFee`, `StorageFee`.
- Plus any `AmenityFees` where `Frequency == "monthly"`.

So when a CSV row carries recurring fees, those flow into each generated payment's `amount_due`.

### 2.5 Initial state of each payment

`rent_payment.go:80-111` — `NewRentPayment(...)`:

```go
RentPayment{
    LeaseID:       leaseID,
    AmountDue:     <total monthly charges>,
    AmountPaid:    0,
    DueDate:       <computed>,
    Status:        PaymentStatusPending,   // always "pending"
    LateFeeAmount: 0,
}
```

Every payment is created as `pending` with `amount_paid=0` regardless of lease status. There is no lookback at the lease's status (active/terminated/expired) to decide whether to backdate, skip, or mark differently.

### 2.6 PaymentDay defaulting

`legacy_combo_import_processor.go:3079-3085` — if the CSV's `lease_payment_day` is blank or non-numeric, the importer uses `PaymentDay = 1`. The lease and all its generated payments inherit that default.

---

## 3. Issues Observed

These were identified during the Butler V5 migration analysis on 2026-05-15.

### 3.1 Terminated/expired leases generate full historical schedules

The loop ignores `lease.Status`. A lease imported as `terminated` with `start=2017-06-30, end=2020-06-30` produces **36 pending payments with past due dates**. The customer's dashboards then show massive accumulated arrears for historical tenancies that were settled long ago.

The intended workflow is for the operator to then run a `renter_payments` import to backfill actual paid amounts against those generated payments — but until that step runs, the financial dashboard is misleading. And if the customer never had the historical payment records (legitimate gap), the system has no way to know.

### 3.2 Recurring fee parse failures are silently swallowed

`legacy_combo_import_processor.go:3138-3141`:

```go
recurringFees, err := ParseRecurringFees(recurringFeeStr, currency)
if err == nil && len(recurringFees) > 0 {
    createReq.RentalConditions.Fees.RecurringFees = recurringFees
}
```

If `ParseRecurringFees` returns an error, the lease is still created — without the recurring fees. The generated payments will carry only base rent. The operator gets no signal that the fees were dropped.

### 3.3 Schedule generation failures are swallowed at the call site

`lease_service.go:528-531` logs to stdout via `fmt.Printf` and continues. If the loop fails halfway (e.g., one `paymentRepo.Create` returns a constraint error), some months are persisted and others are not. There is:
- No retry.
- No partial-state cleanup.
- No structured error in the import job's result.
- No way for the operator to discover the partial schedule without querying the DB directly.

### 3.4 `PaymentDay` defaults to 1 when absent

`legacy_combo_import_processor.go:3080` — `paymentDay := 1`. Correct for "rent due at start of month" customers (Butler-style). Wrong for customers who pay end-of-month or mid-month. There is no per-customer override and no warning when defaulting.

### 3.5 Dedup is by `(lease_id, due_date)` only

`generatePaymentSchedule` at line 977 uses `FindByLeaseAndDueDate`. It does not check whether the amount or fee composition has changed. If the operator corrects a rent value in the CSV and re-imports, the existing payment rows are kept untouched — only the rent value on the *lease* is updated (assuming lease-level upsert exists). The two will silently diverge.

---

## 4. Improvement Proposals

The unifying theme: **today, the customer has no levers to control what gets generated.** They get the full schedule from start to end, always pending, always at the default cadence. Below are the proposed levers, in order of priority.

### 4.1 Job-level option: `skip_payment_schedule`

Add a boolean option on `ImportProcessOptions` (already a struct that gets threaded through import jobs):

```go
type ImportProcessOptions struct {
    // ... existing
    SkipPaymentSchedule bool  // default false (preserves current behavior)
}
```

When set:
- The importer passes a marker to `LeaseService.CreateLease` (new field on `CreateLeaseRequest`, e.g. `SuppressPaymentGeneration bool`).
- `LeaseService.CreateLease` skips the call to `generatePaymentSchedule`.

**Use case**: customer will provide complete payment history via the `renter_payments` import. There is no value generating thousands of pending payments just to have them all immediately overridden.

**Priority**: HIGH. This is the single most-requested control for the Butler migration.

### 4.2 Job-level option: `generate_schedule_from_date`

Add a date option that bounds the lower edge of generated payments:

```go
GenerateScheduleFromDate *time.Time  // nil = use lease.StartDate (current behavior)
```

When set:
- The loop's `currentDate` initializes to `max(lease.StartDate, GenerateScheduleFromDate)`.
- Past payments are skipped entirely.

**Use case**: customer's cutoff date for migration is, say, 2024-01-01. They have authoritative payment history for 2017-2023 in their legacy system and want to backfill it via the `renter_payments` flow. For 2024 onward they want MAAGI to manage the schedule. With this option, only 2024-onward payments are generated, and the renter-payments import provides the pre-2024 settled state via opening balance.

**Priority**: HIGH. Combines well with proposal 4.1 (customer might want neither full schedule nor opening balance if they have full history).

### 4.3 Per-row CSV control: `lease_skip_payment_schedule`

Add a new column to the legacy combo template:

```
lease_skip_payment_schedule = true | false (default false)
```

Allows mixed behavior per lease in the same import — e.g., terminated leases skip generation; active leases get the schedule from today forward.

**Use case**: Butler has ~115 terminated leases. The operator wants them imported (so the historical relationships exist in MAAGI) but doesn't want phantom arrears generated. Active leases continue to use the standard generator.

**Priority**: MEDIUM. Doable independently of 4.1/4.2 but most powerful when combined with both as the default-override mechanism.

### 4.4 Status-aware default: skip generation for terminated/expired/cancelled leases

Change `generatePaymentSchedule` to check `lease.Status` before running:

```go
if lease.Status == LeaseStatusTerminated ||
   lease.Status == LeaseStatusExpired ||
   lease.Status == LeaseStatusCancelled {
    return nil  // historical leases don't get a synthesized schedule
}
```

This is the most opinionated proposal. It changes default behavior, which could surprise existing customers. Recommend gating behind a feature flag (e.g., `payment_schedule.skip_terminated_leases`) that defaults to `false` for compatibility, with a migration note suggesting customers opt in.

**Use case**: addresses issue 3.1 at the root rather than via a per-import flag.

**Priority**: LOW (controversial change). Useful long-term; needs a deprecation runway.

### 4.5 Surface parse failures and schedule failures into the import job result

Stop swallowing errors:

- **Recurring fee parse errors** (`legacy_combo_import_processor.go:3138-3141`): when `ParseRecurringFees` returns an error, attach a warning to the import result row (`result.Warnings = append(result.Warnings, ...)`). Lease creation continues, but the operator sees in the import report which rows lost their fees.
- **Schedule generation errors**: lift the call out of `LeaseService.CreateLease`'s "log-and-swallow" block. Either:
  - (a) Make schedule generation failures fail the lease creation (safer; rolls back the lease via transaction).
  - (b) Or: return a partial-success indicator on the response (`response.PaymentScheduleStatus = "partial"|"failed"`) that the importer surfaces in `result.Warnings`.

**Priority**: MEDIUM. Improves observability without changing the happy-path behavior.

### 4.6 Generate with an initial status other than `pending`

Add an option for backdated payments to be created as `paid` (with `amount_paid == amount_due`) or `overdue` (still `pending` but flagged):

```go
GenerateBackdatedAsStatus PaymentStatus  // default Pending
```

This lets the customer say "anything before the migration cutoff is settled; anything after is pending." Combines naturally with 4.2: payments before `GenerateScheduleFromDate` aren't generated at all; payments after are generated as `pending`.

**Use case**: hybrid model — customer wants the full schedule for completeness but knows everything pre-cutoff was paid in full and doesn't want to drown the dashboard in fake arrears.

**Priority**: LOW. Niche; the combination of 4.1 + opening balance covers most needs.

### 4.7 Preview / dry-run mode

Add a mode to the import job that runs the full transform (lease creation, schedule planning) and reports what *would* be created without persisting payments. Output: a per-lease summary of `payments_to_generate` count, `first_due_date`, `last_due_date`, `total_amount_due`.

**Priority**: LOW. Nice-to-have; some of this can already be derived by reading the CSV and the recurring-fee parse output.

---

## 5. UI Surfacing

The existing `BulkImportWizard.vue` already supports per-import-type options (e.g., the `tax_records` flow adds `defaultJurisdiction`, `defaultTaxYear`, `updateExisting`, `skipNotFound` on the review step). The new legacy-combo options ride the same channel — no new wizard architecture is needed.

### 5.1 Where the controls appear

In the wizard's **"Review & Start Import" step** (`currentStep.id === 'review-import'`), render a conditional panel when `selectedType.value === 'legacy_combo'`:

```
┌──────────────────────────────────────────────────────────┐
│ Legacy Combo Import — Options                            │
│                                                          │
│ Payment schedule generation                              │
│   (•) Generate full schedule (default)                   │
│   ( ) Skip — I will provide payments separately          │
│   ( ) Generate from a specific date                      │
│       [ 2024-01-01 ▾ ]                                   │
│                                                          │
│   ℹ When to use:                                         │
│     - "Skip" if you will import payment history via      │
│       the Renter Payments flow afterwards.               │
│     - "Generate from date" for hybrid: legacy payments   │
│       before the date, MAAGI-managed after.              │
└──────────────────────────────────────────────────────────┘
```

This is a single radio group (mutually exclusive: generate-all / skip / generate-from-date) with an inline date picker that activates only when the third option is selected. Keeps the UI simple and forces the operator to pick exactly one strategy.

### 5.2 Wire-up in `handleStartImport`

Extend the existing options-building block in `BulkImportWizard.vue:937`:

```ts
const options: Record<string, any> = {
  skipDuplicates: true,
  continueOnError: true,
}

if (selectedType.value === 'legacy_combo') {
  if (paymentScheduleMode.value === 'skip') {
    options.skipPaymentSchedule = true
  } else if (paymentScheduleMode.value === 'fromDate') {
    options.generateScheduleFromDate = paymentScheduleFromDate.value // ISO date
  }
  // 'generateAll' is the default — emit nothing, preserves current behavior
}
```

`importStore.startImportJob` already forwards `options` as the request body's `processing_options` field, so the backend changes are confined to:

- Reading `skip_payment_schedule` / `generate_schedule_from_date` from `ImportProcessOptions`.
- Threading them into `CreateLeaseRequest` (new fields).
- Honoring them in `LeaseService.CreateLease`'s call to `generatePaymentSchedule`.

### 5.3 Per-row CSV control (Proposal 4.3)

`lease_skip_payment_schedule` is a CSV column — **no UI control** beyond documenting it in the template-download step (`currentStep.id === 'download-template'`). The legacy combo template already documents per-row columns via the processor's `GetTemplate()` method (`legacy_combo_import_processor.go:783`); the new column slots in there. Operators get the template, read the column description, populate it per row, upload.

The UI shows the column on the template preview; no form control is needed.

### 5.4 i18n

Per the project standard (English/French parity), add to both `src/locales/enhanced/{en,fr}/import.json`:

```json
{
  "wizard": {
    "legacyCombo": {
      "paymentScheduleHeading": "Payment schedule generation",
      "paymentScheduleGenerateAll": "Generate full schedule (default)",
      "paymentScheduleSkip": "Skip — I will provide payments separately",
      "paymentScheduleFromDate": "Generate from a specific date",
      "paymentScheduleFromDateLabel": "Generate payments starting from",
      "paymentScheduleHelpSkip": "Use this when you will import payment history via the Renter Payments flow afterwards.",
      "paymentScheduleHelpFromDate": "Use this for a hybrid migration: legacy payments before the date, MAAGI-managed after."
    }
  }
}
```

### 5.5 Visibility / RBAC

The legacy combo import is already gated to agency-administrator and platform-administrator roles in the existing wizard. The new controls inherit that gate — no separate permission check needed.

---

## 6. Recommendation

**Phase A (immediate, addresses Butler V5 migration):**

1. Implement **4.1** (`skip_payment_schedule` job-level option). Smallest code change, highest impact. Operator runs the legacy import with this flag, then runs the `renter_payments` import to get authoritative state.
2. Implement **4.5** (surface parse + schedule failures). Improves debuggability of the same flow.

**Phase B (next quarter):**

3. Implement **4.2** (`generate_schedule_from_date`). Enables the hybrid model where some payment history is legacy-imported and some is system-generated.
4. Implement **4.3** (`lease_skip_payment_schedule` per-row column). Final flexibility tier.

**Phase C (post-evaluation):**

5. Revisit **4.4** (status-aware default) after Phases A + B are in production. If most customers end up setting `skip_payment_schedule=true` on imports of historical data, the default change becomes safer to ship.
6. **4.6** and **4.7** are deferred until a concrete customer asks for them.

---

## 7. Resolved Questions

### 7.1 Opening balances under `skip_payment_schedule=true`

**Resolution:** Use the existing `opening_balance` column on the renter-payments import row as the anchor. No synthetic "balance brought forward" payment is required.

**Mechanics:** The renter-payments CSV already documents an `opening_balance` field (see `renter-payments-import.md` §3). Today, the import attaches that balance to the first generated payment per lease/renter. Under `skip_payment_schedule=true`, the same column on the renter-payments CSV becomes the anchor: the first payment **row in the renter-payments CSV** carries the opening balance, posted directly to the ledger. No generator-produced payment row is needed as a host.

**Implication:** The renter-payments processor needs a small adjustment so that the opening-balance posting path does not require a pre-existing generated payment to attach to. Concretely:
- Today: opening balance is written onto the matched generated payment's metadata or as a ledger adjustment keyed off it.
- Under skip mode: post the opening balance directly as a ledger entry against the lease, dated at the CSV row's `due_date` (or a dedicated `opening_balance_date` if we want to keep the two semantically separate).

This work is small and belongs in the renter-payments processor, not in the legacy combo importer. Track separately.

### 7.2 Does `payment_day` matter when the schedule is skipped?

**Resolution:** Agreed — irrelevant for the import itself, but `payment_day` should still be stored on the lease for future use.

**Why store it anyway:** Reminders (`reminder_service.go`), recurring-fee invoicing, and any future schedule regeneration (e.g., post-import "now generate from today forward" admin action) read `payment_day` from the lease. The CSV's `lease_payment_day` continues to populate `lease.LeaseTerms.PaymentDay` as it does today; the skip flag only suppresses the immediate schedule loop, not the field persistence.

### 7.3 Interaction with future lease renewals

**Resolution:** Agreed — `skip_payment_schedule` is a job-scoped flag for the import; it does NOT propagate to the lease.

**Mechanics:** The flag lives in `ImportProcessOptions`, not on the lease entity. `LeaseService.RenewLease` (`lease_service.go:880`) calls `generatePaymentSchedule` unconditionally and will continue to do so. Renewals are operator-initiated normal operations and must produce the standard schedule. No code change needed in the renewal path.

### 7.4 In-flight leases imported under the current flow

**Resolution:** Agreed — no runbook needed. The customer's data will be cleaned up and re-imported after this fix ships. The skip flag will be set on the re-import, so generated pending payments from the previous run don't need migration.

**Implied prerequisite:** The cleanup step (DELETE leases + cascade to payments) must happen before the re-import. Since `(lease_id, due_date)` dedup keeps the importer idempotent on payments, re-running without cleanup would leave stale pending payments alongside any new state. The cleanup is the customer-side responsibility for this migration; future migrations follow the same pattern.
