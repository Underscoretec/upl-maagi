# Bounded-Contexts Review — applicability to MAAGI

**Status:** Proposal / assessment (no code changes proposed here; recommends how to steer existing invoice-first work)
**Reviews:** an external "PMS SaaS — Proposed Bounded Contexts" draft (Portfolio → Engagement → Leasing → Billing → Payments → Ledger, with Owner Settlement + an Initial-vs-Recurring billing split).
**Related:** `docs/implementation/agency/financial/invoice/05-invoice-first-target-model.md`, `10-target-accounting-model.md`, `go-forward-readiness.md`; `docs/BACKLOG.md §A` (IF-series).

## Revision History

| Date | Change |
|------|--------|
| 2026-08-09 | Initial review + applicability assessment. |

## TL;DR

The reviewed model is a clean, greenfield DDD context map — and it is **substantially the same direction MAAGI's invoice-first work is already taking**, restated more cleanly. Its most valuable contribution is the **Initial-Billing-Plan vs Recurring-Billing-Schedule split**, which is exactly the biggest gap we've parked (IF-5 recurring generator). **Recommendation: adopt the *concepts* incrementally within the existing module structure (the strangler approach that's been working) — do NOT do a big-bang bounded-context reorg.** MAAGI is a running, multi-tenant, RLS-heavy system mid-migration; a full re-architecture would be high-risk and mostly re-derive what's already in flight.

## How the model maps to what MAAGI actually has

| Proposed context | MAAGI today | Gap |
|---|---|---|
| **Portfolio** (Owner/Property/Unit) | `owner` + `property` modules (`owner.owners`, `property.properties/units`) | Aligned; split across two modules (fine) |
| **Engagement** (mandate + commission + settlement policy) | `engagement` module **exists** (`EngagementTypeRental/Sales/Tax`) | **Partial** — commission lives on `owner_account.CommissionRate` + `historical_commission_rates`, **not** the engagement |
| **Leasing** (Lease/Terms/Renter, rent, cadence, deposit) | `rental` module (`rental.leases`, `LeaseTerms`, `rental.renters`, `PaymentProfile`/`FirstPaymentConfig`, `billing_mode`) | Aligned — **except** rental still *generates the schedule* (`lease_service.generatePaymentSchedule`), which the model (correctly) says belongs to Billing |
| **Billing** (InitialBillingPlan, RecurringBillingSchedule, Charge, Invoice, Credit, Receivable) | **Split**: legacy `rental.rent_payments` (schedule/receivable) + `financial` (invoices, allocations, credit entries, `invoice_composition`, `feecalc`, `FirstInvoiceGenerator`) | **Biggest gap** — no unified billing; **no RecurringBillingSchedule (IF-5)**; initial-billing exists (`FirstInvoiceGenerator`) |
| **Payments** (method/clearing/reversal + Allocation) | `financial.payments` + `payment_allocations` + `PaymentCorrelationService`; payment-method catalog; cheque/OCR clearing | **Largely done** (invoice-first) — legacy `rent_payments` still conflates payment with the schedule row |
| **Accounting / Ledger** (immutable source of truth) | `financial`: `transactions` → `LedgerProjector` → `ledger_entries` + `owner/renter/agency_accounts` | **Partial** — balances are *stored + mutated*, not a pure append-only projection; source-stamping was a real gap (fixed for charges in IF-14) |
| **Owner Settlement** (engagement-driven; separate from renter AR) | `owner` module: `owner_accounts`, owner statements, disbursements (payment-center) | Aligned in spirit — commission split lives in the rent 4-leg, not engagement-owned |
| **Queue/Workflow** (NATS / River / Temporal) | NATS JetStream ✓; recurring = `robfig/cron` today; **Temporal** pilot (gated); **River** *planned* for the rolling generator (doc 05) | Matches MAAGI's stated direction |

## Pros — what the model gets right (and validates)

1. **Billing ≠ Leasing.** The clean split — Lease owns the *plan* (terms/cadence/deposit), Billing owns the *obligations* (schedules/invoices) — is exactly the coupling the invoice-first close-out is unwinding. MAAGI's `generatePaymentSchedule` living in `rental` is the concrete violation; the model confirms it should move to the financial/billing side (IF-10 cutover direction).
2. **Initial vs Recurring billing as distinct aggregates.** MAAGI has the *initial* half (`FirstInvoiceGenerator`) and is **missing the recurring half** (IF-5/G3). Modelling `RecurringBillingSchedule` as its own aggregate — not bolted onto first-invoice — is the right shape for the single biggest remaining gap.
3. **Coverage Periods on each charge.** Recording the period a charge covers (`2026-09-01 → 09-30`) to prevent duplicate billing under advance rent. MAAGI already carries `period_start/period_end` on invoices and `coverage_periods` in the import matcher; formalizing it as an idempotency key for recurring generation directly addresses the *class* of bug we just fixed (the IF-14 double-charge).
4. **Payments separate from Invoices + Allocation.** Already MAAGI's invoice-first design (`payment_allocations`, `PaymentCorrelationService`). The model validates it.
5. **Ledger as the immutable source of truth.** Aligns with the clean-slate accounting principles already written (doc 10): accounts as projections of balanced entries.
6. **Queue/workflow split.** NATS for events, River for background/materialization, Temporal for long-running workflows — matches MAAGI's actual stack + the doc-05 decision to use River for the rolling generator.

## Cons / cautions — why NOT to adopt wholesale

1. **It's greenfield; MAAGI is a live strangler migration.** A full context reorg would re-do, big-bang, what the IF-series is delivering incrementally and safely. High risk, low marginal value.
2. **Under-specifies the accounting nuance MAAGI already got right.** "Immutable ledger" glosses over trust-accounting: owner-payable/agency-commission are realized on **collection** (cash-basis), not at invoice issue — a decision MAAGI deliberately made (doc 11, Option A). Blindly making Billing post owner/agency at issue would break "disburse only collected."
3. **Omits MAAGI's real complexity:** multi-tenancy + `FORCE` RLS, the L0–L3 customizations framework, country packs/regulatory profiles. The model is idealized; any billing move must respect these (the live smoke showed RLS + country-pack resolution are exactly where go-forward breaks).
4. **"Billing" as a top-level context vs the `financial` module** (which also owns expenses, disbursements, revenue, tax). Carving a pure Billing context out of `financial` is a large restructure with little near-term payoff.
5. **Engagement-owned commission is a data migration.** Commission is currently `owner_account`-based (+ historical rates). Moving policy to `engagement` is desirable long-term but not free.
6. **Minor seam ambiguity:** the doc puts "billing frequency/day" on *Leasing* and recurrence rules on *Billing*. MAAGI keeps cadence on `PaymentProfile` (lease). Keep cadence as lease *input*; let Billing *consume* it — don't duplicate it.

## Recommendation — apply the concepts incrementally

Ordered, each maps to existing backlog rather than a rewrite:

1. **Shape IF-5 as a `RecurringBillingSchedule`** distinct from `FirstInvoiceGenerator` (initial), living on the financial/billing side, consuming the lease's cadence. *This is the single most actionable takeaway* — it's the biggest go-forward gap and the model gives it a clean shape.
2. **Make Coverage Period a first-class idempotency key** for recurring generation: one invoice per `(lease, period)`, enforced by a unique constraint (same pattern as IF-14). Prevents duplicate/advance-rent double-billing by construction.
3. **Keep moving billing generation out of `rental` into financial/billing** (IF-10) — the model validates retiring `generatePaymentSchedule`. Treat "Billing" as a *subsystem within `financial`*, not a new top-level module.
4. **Preserve the cash-basis owner/agency timing** (doc 11) — do not adopt an "accrue at issue" reading of the model.
5. **Aspirational / record-only:** engagement-owned commission policy; strictly append-only ledger (doc 10). Future, not near-term.
6. **Confirm River** for the rolling generator (already the doc-05 plan; the review agrees).

## What NOT to do
- No big-bang bounded-context reorg. No new top-level "Billing"/"Payments" modules. No moving commission to engagement as a prerequisite. Continue the strangler: apply these *concepts* inside the existing modules, behind the existing flag, verified with full-live-path tests (the lesson from the go-forward smoke).
