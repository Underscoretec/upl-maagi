# Reconciling imported invoices with the recurring sweeper (historical backfill + prepaid consumption)

## Revision History

| Date | Version | Change |
|------|---------|--------|
| 2026-10-13 | 0.8 | **Framing correction + double-count check.** Consuming renter credit does NOT reduce "Trust cash held" — it reclassifies a liability (renter_credit → owner payable + agency commission); the cash stays in trust and only leaves at **owner payout**. The reconcile wrote zero agency `cash`-bucket legs, so trust cash held was unchanged (230,624,039 before/after). Verified **no double-count**: `trust_cash_in` (allocated portion, 529,055,550) and `overpayment_cash_held` (overpaid+opening, 116,941,200) are disjoint; total cash in (645,996,750) = payments (629,519,530) + opening-seeded cash (16,477,220); trust cash held = total − owner_period_payout (415,372,711) = 230,624,039. Residual watch-item (a #496 opening-import question, not P0.3): 16,477,220 of opening-seeded `overpayment_cash_held` may overstate held cash if that pre-window prepayment was already disbursed. |
| 2026-10-13 | 0.7 | **Shipped + live-verified on KCRA dev.** Agency-admin `POST /api/v1/invoices/reconcile` (+ `GET .../:id`) → River `ReconcileWorker` runs `InvoiceScheduleReconciliationService` (backfill active invoice-mode leases via `RunForTenant`, then drain prepaid credit per active-lease renter via `ApplyAvailableCredit`), status/report in `financial.reconciliation_runs`. KCRA run: 272 clients considered, **150 drained, 391 credit applications, 0 errors, 0 backfill** (rolling generator had already caught periods up to today). Standing credit **116,941,200 → 6,094,000 XOF** (145/150 renters to zero; 5 residual = credit > their open invoices). Trust identity holds: agency `renter_credit` bucket nets to 6,094,000 (held 116,941,200 − `credit_application` debit 110,847,200); consumed credit split owner-payable 102,378,874 + agency-commission 8,468,326; stored agency balance reconciles to the bucket sum. Re-run idempotent (0 drained / 0 applications). See the "Live verification" section. Wiring gotcha fixed: `wireRecurringInvoiceGeneration` must run **after** the renter credit applier is registered. |
| 2026-10-12 | 0.6 | **Terminated leases get NO invoices** (user): backfill is **active-only** — a terminated lease is a closed relationship (move-out/deposit settlement already applied), so no fills are generated for it; its residual is a refund. Also: the Jan–Aug import carries **only active renters' payments**, so the overpayment credit is entirely on active leases and the refund-classification stage is a guard, not an expected outcome. |
| 2026-10-12 | 0.5 | **Implementation design added** (grounded against the codebase + KCRA dev). Confirmed the two primitives already exist (`RecurringSweeper.RunForTenant` backfill; `RenterCreditApplicationService.ApplyAvailableCredit` drain) and that imported appels are `billing_role='recurring'` with `external_id=numero_appel`, so the sweeper's `(lease, recurring, period_start)` idempotency already dedupes appels vs fills. Added the **active-window bound** (backfill `start → min(now, termination)`; terminated-lease residual is a refund, NOT a backfill) and the orchestration/command spec. Moved into `docs/proposals/agency/invoice-first/`. |
| 2026-10-11 | 0.4 | Generation-timing gap resolved: `lead_time_days` is resolver-backed (L0→L3) + tenant-API but has no UI and is relative-only. Add a resolver-backed generation-timing config supporting absolute (`statement_schedule_day`, default 25) + relative (`lead_time_days`) modes, surfaced in the Financial settings UI. |
| 2026-10-11 | 0.3 | Correction: statement generation ≠ due date. Add a configurable **statement-schedule day** (default 25th) that generates the invoice + renter statement and sends them to the renter before the due date — replacing the relative LeadTimeDays model for generation timing. |
| 2026-10-11 | 0.2 | Resolved the 6 open questions (profile = cadence source of truth; flag-only on divergence; pure schedule for zero-appel leases; separate proration policy; background execution w/ completion signal; data-fix prerequisite). Added proration-policy section + follow-on decisions: billing-day config (DueDay, default→25), invoice-generation flag (safe default-ON at go-live; per-lease billing_mode is the orthogonal selector), and per-lease cadence anchor for the backfill. |
| 2026-10-11 | 0.1 | Initial scope: backfill the historical cadence schedule for imported leases, merge with legacy appels (keep legacy_invoice_id), consume prepaid credit, hand off to the live sweeper. Constraints: preserve legacy reference; never pre-create future invoices. |

## What already exists (confirmed)

- **Automated, scheduled generation:** `RecurringSweeper` + a River periodic worker
  (`recurring_sweep_worker`) sweep on a cadence (default hourly; `INVOICE_SWEEP_INTERVAL`)
  and issue each lease's next invoice a configurable **lead time** before its due date.
  **Gated on `IsInvoiceGenerationEnabled` (OFF today)** — enabling + restart turns on
  go-forward auto-generation.
- **Cadence-aware:** the schedule keys off each lease's `PaymentFrequency`
  (monthly / bimonthly / quarterly …) via `MonthsPerPeriod()` + `AdvanceCanonicalMonth`,
  so non-monthly leases get **one invoice per cadence period** (`rent × MonthsPerPeriod`),
  never monthly.
- **Idempotent + anchor-aware:** `EffectiveSchedule.DuePeriodsToIssue(start, end, now,
  leadDays, alreadyIssued, billingAnchor)` skips periods already issued
  (`ListRecurringInvoicePeriodStarts`) and periods before the onboarding anchor.

So go-forward is solved by enabling the flag. This doc is about the **import gap**.

## Problem

Imported leases only have invoices for the **legacy appels** present in the source
(sparse — e.g. Amadou Gon Coulibaly has 3 appels for a full prepaid year). For
cadence periods in the historical window that had **no appel**, there is **no invoice**,
so:
- a renter's **prepayment can't draw down** (it sits as standing credit — the
  100M+ "invoice overpayment" seen on KCRA), and
- the **owner is never recognized/paid** for those un-invoiced periods.

## Goal

For each imported lease, make the historical active window **complete and consistent**:
every cadence period from the billing anchor **up to now** has exactly one invoice
(legacy appel OR generated fill), payments + prepaid credit settle them chronologically
(correct owner/commission recognition, residual credit only), and the **live sweeper
takes over from now** with no duplication and **no future invoices pre-created**.

## Design

### 1. Cadence source
Each lease's `PaymentFrequency` drives the period walk (reuse `EffectiveSchedule`). The
import MUST set the lease's frequency from the legacy data (`periode` / payment profile)
so bimonthly/quarterly leases don't get monthly fills. Leases with ambiguous/missing
cadence are flagged, not guessed.

### 2. Backfill window — historical only, NEVER future
Generate fill invoices for cadence periods from the billing anchor **up to the current
period only** (`period_start <= now`). **Do not pre-create future periods.** The live
sweeper issues the next period at its normal `due_date − leadTime`; backfill stops at the
present. (So the merged set = past + current; future stays the sweeper's job.)

### 3. Merge with legacy appels — keep the reference, don't duplicate
- Canonicalize each appel to its `(lease, period_start)` (the sweeper's idempotency key).
- For each cadence period in the window:
  - **If a legacy appel already covers it → keep the appel as-is.** It retains its
    `external_id = numero_appel` (**legacy_invoice_id preserved for reference**) and its
    `billing_role`. No fill is generated for that period.
  - **If no appel covers it → generate a recurring fill invoice** (`billing_role=recurring`,
    amount = `rent × MonthsPerPeriod`, period = the cadence period). Fill invoices have
    **no** legacy_invoice_id (they never existed in the legacy system) and are tagged as
    reconciliation-generated so the two origins are distinguishable.
- The reconciliation reuses the same idempotency the sweeper uses
  (`ListRecurringInvoicePeriodStarts` / `FindByLeasePeriod`), so re-running it never
  duplicates appels or fills, and the live sweeper later sees BOTH as "already issued."

### 4. Amount reconciliation (appel vs cadence)
A period's cadence amount is `monthly_rent × MonthsPerPeriod`. A legacy appel's amount is
`mntloyer × periode`. For the same period these should match. On divergence (a data issue),
**flag for review — do not silently overwrite the appel.** (This is also how we catch the
inflated-`amount_paid` data problems surfaced in `renter_overpayment_credit_review.csv`.)

### 5. Settlement + prepaid consumption order
1. Payments settle **their tagged appel first** (per-payment fidelity — unchanged).
2. Remaining **prepaid credit auto-consumes** against the still-open fill/appel invoices
   **chronologically (FIFO, penalty-last)** via the existing
   `RenterCreditApplicationService.ApplyAvailableCredit` — which recognizes the owner's
   share + agency commission per consumed period. Credit drains to its true residual.
This converts "prepaid sitting as credit" into recognized rent + owner payouts per period,
and corrects the overstated trust-cash / renter-credit picture.

### 6. Handoff to the live sweeper
After backfill (periods ≤ now exist as appels or fills), the sweeper's already-issued set
includes both origins, so it only issues **new future periods when due** (lead-time), never
re-issues a backfilled period and never pre-creates beyond its lead window. Enabling
`IsInvoiceGenerationEnabled` completes the cutover.

### 7. Execution model
Reconciliation runs as a **dedicated step after the payment/credit import** (not inside
per-row processing), per tenant, idempotent and re-runnable. Likely a command / import
phase rather than the hourly sweep, so it can process the whole historical window in one
pass. (Open question below on sync vs background for large books.)

## Constraints (explicit)
- **Preserve `legacy_invoice_id`** (= `numero_appel`) on every appel-sourced invoice; fills
  are clearly marked as generated with no legacy id.
- **Never pre-create future invoices** — backfill ends at the current period; the sweeper
  owns the future at its normal lead time.
- **Never overwrite a legacy appel's amount** — reconcile/flag only.
- **Idempotent** — re-running reconciliation or starting the sweeper must not duplicate.

## Resolved open questions (user, 2026-10-11)
1. **Cadence source:** the **lease's payment profile is the single source of truth**
   for `PaymentFrequency`. Legacy `periode` is only a cross-check — if it doesn't match
   the profile, **flag for correction**. A single lease must not have mixed `periode`.
2. **Amount divergence (appel ≠ cadence):** **flag only**, never adjust.
3. **Leases with zero appels:** **pure schedule from the anchor** (rent from the payment
   profile).
4. **Proration:** handled by a **separate, configurable proration policy** (it's more
   involved). Proration generally applies only to the **first recurring period after the
   prepaid rent** — see "Proration policy" below; out of scope for v1 of this backfill.
5. **Execution:** **background** job, with a **completion indicator** (progress/done
   signal the agent can see).
6. **Prerequisite:** agreed — the inflated-`amount_paid` **data fix + re-import must land
   first**.

## Proration policy (separate, configurable — not in v1)
Mid-period lease start/end proration is its own policy, configurable per tenant (and
overridable per lease). It is generally only relevant to the **first recurring invoice
after the prepaid-rent window** (the handoff from prepaid to recurring). v1 of this
reconciliation generates **whole-period** fills; proration of that first recurring period
is a follow-on once the policy is defined. Tracked separately.

## Scheduling, enablement & cadence anchor (follow-on decisions, 2026-10-11)

### Statement schedule (generation + send day) vs due day — TWO distinct dates
These are separate and must not be conflated:
- **`DueDay`** — when rent is **due** (payment profile; `DueDayOverflow`, `GraceDays`).
  This is NOT the generation date.
- **Statement schedule day (NEW)** — the day each cycle when the system **generates the
  period's invoice + the renter statement (avis) and sends them to the renter**, *ahead
  of* the due date. **Configurable, default the 25th.**

**Where generation timing lives today (the gap).** Generation timing is
`PaymentProfile.LeadTimeDays` — a **relative** "days before the due date" value (L0 default
**14**). It is already a **resolver-backed knob** cascading **L0→L1→L2→L3** (same nil-cascade
as `grace_days`; `rental/domain/payment_profile.go` → `LeaseSettingsResolver` →
`recurring_schedule.DuePeriodsToIssue`) and is **patchable via the tenant-settings API**
(`payment_profile.lead_time_days`, 0..90). But it is **not surfaced in the Financial
settings UI**, which is why it isn't visible as a knob, and it is **relative only** — there
is no absolute "generate on the 25th" option. Its sole consumer is the rolling sweep worker.

**Prior art — an absolute statement-day already exists (for OWNER statements).**
`LeaseDefaults.StatementDayOfMonth` (1..28, **default 5**, tenant-settings API
`statement_day_of_month`, `EffectiveStatementDayOfMonth()`) already drives a **per-tenant
Temporal Schedule** that fires the monthly **owner** StatementWorkflow
(`internal/workflows/owner/statement.go`). So the platform has TWO generation schedulers:
- **Owner statements:** absolute `statement_day_of_month` (default 5) via **Temporal**.
- **Renter invoices:** relative `lead_time_days` (default 14) via the **River** sweeper.
The renter side (invoice + avis) is what lacks an absolute day + a UI. The resolution below
should **reuse the existing absolute-day pattern** (the Temporal statement-day mechanism)
rather than invent a parallel one — ideally unifying "when renter invoices + statements are
generated and sent" onto one absolute, resolver-backed day (default 25), consistent with how
owner statements already work.

**Proposed resolution — support BOTH, default ABSOLUTE @ 25th.** Add generation-timing as a
first-class resolver-backed config (L0→L1→L2→L3, per the framework contract table), with a
mode:
- **`statement_schedule_mode`** = `absolute` (default) | `relative`.
- **`statement_schedule_day`** (1..28, default **25**) — used when mode=absolute: the day
  each cycle the invoice + statement are generated and sent.
- Keep **`lead_time_days`** — used when mode=relative (days before due).
- **L0 default:** mode=absolute, day=25. Overridable at L1 (country pack), L2 (tenant
  settings — **and surface it in the Financial settings UI**, closing the existing
  lead-time UI gap too), L3 (lease).
- **Invariant:** the resolved generation date must precede the period's due date (validate).
- **On the generation date**, the sweeper: (1) generates the period invoice, (2) generates
  the renter statement (avis) with the arrears snapshot, (3) **submits both to the renter**.
  For non-monthly cadence it applies **per cadence period** (e.g. the 25th of the month
  before each quarter).
- `DueDay` stays a separate, agency-configurable setting (default to be moved to 25 as well
  if that's the agency norm) — it is NOT the generation trigger.

This is a clean addition to the existing resolver: one new knob group in the contract table +
the resolver merge + the tenant-settings field + UI. (Implementation is a go-live step.)

### Invoice-generation flag — safe to default ON (but gated on prerequisites)
- `IsInvoiceGenerationEnabled` is the **global master switch for the invoice-first model**
  (it activates: charge-on-issue, the recurring sweeper, statement issuing, credit
  auto-apply, invoice-mode feeders). It is NOT orthogonal to schedule-first — it **selects**
  invoice-first; schedule-first is what runs when it's off.
- **Per-lease `billing_mode` IS the orthogonal selector** (default `schedule`). With the
  flag ON, each lease uses its own mode — **existing schedule-mode leases are unaffected**
  (the sweeper and invoice feeders explicitly skip them, `recurring_invoice_wiring.go:138`).
  So defaulting the flag ON is **safe** for the legacy book.
- It is staged OFF only for a cautious rollout; **dev already runs it ON** (`.env.local`).
- **Plan:** flip the committed default to ON as the **invoice-first go-live step**, AFTER
  the data fix + reconciliation land (per resolved Q6). Requires an app restart. Prod
  enablement continues to flow via env/GHA. (Deliberately not flipped during design.)

### Cadence anchor for the backfill (bimonthly/quarterly phase per renter)
- The cadence **phase** (which months a bimonthly/quarterly renter is billed) is anchored
  on the **lease start date** (+ any prepaid offset): `FirstCanonicalMonth(leaseStart,
  prepaidMonths)` then `AdvanceCanonicalMonth` by `MonthsPerPeriod()`. So the "first period
  to generate" for the Jan–Aug 2026 backfill is **derived per lease** from its start +
  profile frequency — it is already per-renter, not a global calendar.
- The legacy appel dates (`date_appel` / `moisappel`) are used only to **validate** that
  phase; if the appels don't align with the profile-derived cadence, **flag** (per Q1) —
  the profile wins.
- If a lease's real billing phase differs from its start month, use the payment profile's
  **billing anchor** override (the schedule already accepts a `billingAnchor`).

## Verification (when built)
- Prepaid renter (Amadou Gon): after backfill, the full year of periods exists (3 appels +
  generated fills), prepaid credit consumed → ~0 residual, owner recognized for every
  period, trust cash reflects truly-held cash.
- Idempotency: re-running backfill + starting the sweeper creates no duplicates.
- Future-safety: no invoice exists with `period_start > current period` after backfill.
- Reference: every appel invoice still carries its `legacy_invoice_id`.
- Non-monthly: a quarterly lease gets one fill per quarter (`rent × 3`), not monthly.

## Implementation design (P0.3) — grounded against the codebase + KCRA dev (v0.5)

### What already exists (reuse, don't rebuild)
- **Backfill primitive:** `RecurringSweeper.RunForTenant(ctx, tenantID, asOf, renterID)`
  (`recurring_sweeper.go`) — the admin force-run: plans each invoice-mode lease's due
  recurring periods via `TenantRecurringPlanner.PlanForTenant` → `EffectiveSchedule.DuePeriodsToIssue`
  and issues each through the idempotent generator. Idempotent on
  `(lease_id, billing_role='recurring', period_start)`.
- **Drain primitive:** `RenterCreditApplicationService.ApplyAvailableCredit(ctx, tenantID, clientID, by, at)`
  — applies a renter's standing credit to ALL their open invoices, oldest-first / penalty-last
  (`domain.AllocateFromCredit`), recognizing the owner share + agency commission per consumed
  period. Re-entrant (only ever applies the current balance to the current outstanding).
- **Appel dedup is automatic:** imported appels are `billing_role='recurring'` (value-map
  `loyer→recurring`) with `external_id = numero_appel`. So the sweeper's recurring idempotency
  already treats an imported appel's period as "issued" — a backfill fills only the GAPS and
  never duplicates an appel. (A recurring invoice with `external_id` = imported appel; without =
  generated fill.)

So P0.3 is **orchestration + two corrections**, not new generation/consumption machinery.

### Correction 1 — backfill ACTIVE leases only; never invoice a terminated lease
The backfill generates fills **only for active leases** (`status='active'`), walking
`anchor → now`. A **terminated lease gets NO generated invoices** — not even for gaps inside its
former active window. A terminated lease is a closed relationship (move-out / deposit-return /
final settlement already applied); retroactively issuing invoices on it would reopen a settled
lease, re-recognize owner payouts for a closed engagement, and collide with the termination
settlement. So:
- **Active lease** → walk `anchor → now`; fill gaps; prepaid credit then consumes. *This is the
  only path that creates invoices.*
- **Terminated lease** → **no invoice generation**; any standing credit on the renter is a
  **residual/refund** handled by the move-out / deposit-return / credit-refund path. Classify +
  flag for refund; leave it to that process.

Implementation: the backfill planner MUST enumerate only `status='active'` invoice-mode leases
(verify/ensure `PlanForTenant`'s lease query filters status). Terminated leases are excluded
outright — there is no "cap at termination date" because no fills are generated for them at all.

Readiness note (KCRA dev): 283 active invoice leases (271 already have recurring invoices, **12
do not**) + 360 terminated (excluded). So the active-lease backfill target is small (the 12
zero-invoice active leases + any per-period gaps in the 271).

**Import scope (stated):** for the Jan–Aug period **only active renters' payments were imported**
(`02-Paiements_Locataires_Jan01_Aout31.csv`). Therefore the overpayment credit is **entirely on
active leases** — the active-only backfill + drain fully resolves it, and **terminated-lease
residual does not arise from this source** (terminated renters' payments were never imported). The
refund-classification stage below is kept as a **guard** (for other sources / edge cases), not an
expected outcome for this dataset.

### Correction 2 — drain is a post-backfill sweep, not issue-time
Issue-time auto-apply (#492) only draws credit available **at the moment** an invoice is issued.
Standing credit recorded after an invoice was issued (or on a lease that had no invoice) never
gets re-swept. P0.3 therefore runs an **explicit drain pass** after the backfill.

### Orchestration — `ReconcileInvoiceSchedule(tenantID, asOf)`
A dedicated reconciliation step (command / import phase), per tenant, **idempotent + re-runnable**,
**background with a completion signal**. Stages:
1. **Backfill (active window).** For each active invoice-mode lease, generate recurring fills for
   cadence gaps `anchor → min(now, end)` (reuses `RunForTenant`'s planner+issuer; the planner must
   pass the lease-end bound to `DuePeriodsToIssue`). Appels are skipped by idempotency.
2. **Drain.** For each renter with standing credit (`net renter_credit_entries > 0`), call
   `ApplyAvailableCredit` → credit consumes FIFO/penalty-last against the now-complete open
   invoices; owner/commission recognized per period; residual = true credit.
3. **Classify residual (guard).** Any remaining credit on terminated-only renters → flag as
   **refund candidates**, not an error. Not expected to fire for the Jan–Aug KCRA import (only
   active renters' payments were imported), but kept as a safety net for other sources.
4. **Flag divergences.** Appel amount ≠ cadence amount (`mntloyer×periode` vs
   `monthly_rent×MonthsPerPeriod`) → report, never overwrite the appel (design §4).

### Components to build
- `InvoiceScheduleReconciliationService` orchestrating the two primitives (financial app layer).
- **Planner lease-end bound** — ensure `PlanForTenant`/`DuePeriodsToIssue` caps the walk at the
  lease's termination/end (the one real generation-path change).
- **"Renters with standing credit" reader** — net `renter_credit_entries` balance > 0 per client.
- **Completion report** — `{leasesBackfilled, fillsGenerated, rentersDrained, creditApplied,
  residualCredit, terminatedResidual, flaggedDivergences}`.
- **Entry point** — a `cmd/api` subcommand (e.g. `reconcile-invoice-schedule --tenant <id>`) or an
  admin endpoint; background execution with the completion signal (resolved Q5).

### Verification (KCRA dev)
- Active prepaid renter (e.g. Amadou Gon): full active window of periods exists (appels + fills);
  prepaid credit consumed → ~0 residual; owner recognized per period.
- Terminated-lease prepayment beyond end surfaces as a **refund candidate**, not drained.
- Trust identity balances (credit consumed == owner payable + commission recognized). Note: trust
  cash **held** is unchanged by consumption — it falls at owner payout (see Live verification).
- Idempotent re-run + sweeper start → no duplicates; no invoice with `period_start > current period`.
- Every appel invoice still carries its `external_id` (= `numero_appel`).

## Live verification (KCRA dev — 2026-10-13)

Ran against KCRA Homes (`d0cfb0c3-9498-415b-8e66-dfafc5a6c0bd`, 283 active invoice-mode
leases) as `admin@kcra.com` (agency_admin) via `POST /api/v1/invoices/reconcile`, polled
`GET /api/v1/invoices/reconcile/:id` to completion.

**Report:** `{clients_considered: 272, clients_drained: 150, credit_applications: 391,
backfill_issued: 0, backfill_skipped: 0, backfill_errored: 0, drain_errored: 0}`.
Backfill issued 0 because the rolling generator (flag ON) had already issued every recurring
period up to today — the drain is what moved the needle.

**Credit consumed (un-sticking stuck overpayment):**

| Measure | Pre | Post |
|---|--:|--:|
| Net standing credit (`renter_credit_entries`) | 116,941,200 | **6,094,000** |
| Active-lease renters holding credit | 150 | **5** (residual = credit > their open invoices) |
| Open recurring invoices / outstanding | 1,313 / 418,046,450 | 1,035 / 321,759,744 |

> **This does NOT reduce "Trust cash held."** Consuming a renter's overpayment credit against a
> rent invoice is **not a cash movement** — it reclassifies a liability from "owed to the renter"
> (renter_credit 116.9M → 6.09M) into "owed to the owner" (+102.4M owner payable) + "agency
> commission" (+8.47M). The cash stays physically in the trust account. **Trust cash held only
> drops when the recognized owner payables are disbursed** (an owner payout run). The reconcile is
> the *prerequisite* that recognizes whose money the held cash is; the payout is what shrinks the
> trust balance. On KCRA the reconcile wrote **zero** entries to the agency `cash` bucket, so trust
> cash held was unchanged (230,624,039 before and after).

**Trust identity holds (no double-count).** The drain posts a `credit_application` entry that
**debits** the agency `renter_credit` bucket rather than mutating the immutable
`renter_credit_held` / `overpayment_cash_held` event records:
- agency `renter_credit` bucket = 116,941,200 (held) − 110,847,200 (`credit_application` debit)
  = **6,094,000** — matches the residual standing credit exactly.
- consumed credit split into **owner payable 102,378,874 + agency commission 8,468,326**
  (= 110,847,200) — balanced double entry.
- stored `agency_accounts.balance` = 292,833,779 = cash 230,624,039 + commission 49,765,740 +
  deposit 6,350,000 + renter_credit 6,094,000 — reconciles to the bucket sum.

**Idempotent re-run:** second `POST` returned `{clients_drained: 0, credit_applications: 0,
backfill_issued: 0}`; standing credit unchanged at 6,094,000 — no double-application.

**No terminated-lease invoices:** the active-lease client lister only enumerates
`status='active' AND billing_mode='invoice'` leases, and backfill issued 0 — terminated leases
are untouched (their residual is a refund, out of scope here).

**Trust cash held is not double-counted (verified).** `trust_cash_in` and `overpayment_cash_held`
are **disjoint** partitions of received cash — `trust_cash_in` books only the portion of a payment
*allocated to an invoice*; the *overpaid* portion is booked once, separately, as
`overpayment_cash_held`:

```
payments received (financial.payments)  = 629,519,530
trust_cash_in (allocated portion only)  = 529,055,550
  payments − trust_cash_in              = 100,463,980   ← exactly the "invoice overpayment" credit
overpayment_cash_held                   = 116,941,200
  = invoice overpayment 100,463,980 + Dec-opening credit 16,477,220
total cash in = trust_cash_in + overpayment_cash_held = 645,996,750
            = payments 629,519,530 + opening-seeded cash 16,477,220        ✓
trust cash held = 645,996,750 − owner_period_payout 415,372,711 = 230,624,039   ✓ (matches UI)
```

Residual watch-item (NOT this change; a `#496` opening-import question): the Dec-opening seeded
16,477,220 of `overpayment_cash_held` as if the agency still physically holds that pre-window
prepayment. If any of it was received-and-disbursed before migration, trust cash is overstated by
up to that amount. Not a double-count.

## Out of scope
- The async-bus durability fix (task #498) and the on-demand renter-statement work
  (`renter-statement-on-demand-generation.md`) — related but separate.
- The inflated-payment **data** correction (source-side; prerequisite).
