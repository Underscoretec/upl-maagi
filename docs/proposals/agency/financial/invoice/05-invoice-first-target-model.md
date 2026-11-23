# Invoice-First Target Model (go-forward) + Legacy Import

**Status:** Design (target model). Supersedes the "projection as the permanent flow" framing in [`04-option-a-implementation-plan.md`](./04-option-a-implementation-plan.md) — projection is now scoped as a **legacy backfill only**. This doc defines the go-forward billing model and how legacy data lands on it.
**Branch:** `feat/invoice-projection`
**Builds on:** [`02-consolidation-spike.md`](./02-consolidation-spike.md), [`03-spike-findings.md`](./03-spike-findings.md). Memory: invoice-first is the desired normal flow; the `rent_payments` schedule was a migration-era choice.

---

## Revision History

| Date | Change | Author |
|---|---|---|
| 2026-08-02 | Initial target-model design. Captures the agency-driven redesign: **invoice-first, rolling (lazy) generation** with payments correlated via **allocations** and a **credit balance** for over/under; two legacy import profiles (payments-only → projection backfill; invoices+payments → import + correlate). Confirmed decisions: (1) commit to rolling invoice-first for new leases (retire eager `rent_payments` generation); (2) repurpose the recurring-invoice service, moving it from `robfig/cron` to **River** (`riverqueue`). | Platform engineering |
| 2026-08-02 | Documented **Temporal as the alternative rolling engine** (§2b): already partly adopted (`PaymentCycleWorkflow` consumes `rental.payment.scheduled`) and a natural fit for durable per-lease timers, but its prod stack is gated. Decision criterion added — River default (no infra gate); prefer Temporal only if its prod stack is provisioned before Phase 1. | Platform engineering |
| 2026-08-08 | Added **§9 code-verified current state + close-out sequence**. Confirmed we are in Phase-1 dual-run with the invoice side dormant (flag OFF) and NOT wired into the accounting. **Corrected the `renter_accounts` framing**: the `*_accounts` tables are the double-entry foundation and stay — the open item is re-sourcing the *feeder* (charge leg on invoice issue = G4; payment leg via allocations), not retiring them. Recorded the hard gates (reconciliation-first; G4-before-cutover) and the concrete dual-write seams. Credit-balance-home open question closed (shipped in G2). | Platform engineering |

---

## Confirmed decisions

1. **Rolling invoice-first for new leases.** The lease holds the *billing plan* (cadence); obligations are materialised as **invoices** only as they come due (± a per-agency lead time). Eager `rent_payments` schedule generation is **retired for new leases** once read surfaces are re-pointed.
2. **Rolling engine = repurposed recurring-invoice service, on River (default).** Today it runs on `robfig/cron/v3` (`0 0 6 * * *`, `RecurringInvoiceGenerationService`, `cmd/api/bootstrap/modules/financial.go:509-510`). Move it to **River** (`github.com/riverqueue/river`) — Postgres-backed, in-process (no new sidecar → fits the 4 vCPU / 8 GB prod envelope), with scheduled + unique jobs and retry/backoff. **Temporal is documented as the alternative** (§2b) — reuse the existing `PaymentCycleWorkflow` — to revisit at Phase 1 depending on whether the Temporal prod stack is provisioned by then.

---

## 1. Go-forward normal flow (invoice-first, rolling)

```mermaid
flowchart TB
  PLAN["Lease billing plan<br/>(cadence, due day, amount,<br/>first-payment composition, lead_time)"]
  ACT["Lease activation"]
  FIRST["First Invoice issued<br/>(deposit + prepaid + fees)"]
  ROLL["Rolling generator (River)<br/>issue NEXT invoice, lead_time days<br/>before its due date"]
  INV["financial.Invoice<br/>(the obligation, one per period)"]
  PAY["Payment"]
  ALLOC["Allocation<br/>(payment -> invoice)"]
  CREDIT["Renter credit balance<br/>(overpayment / hold / apply-to-next)"]

  ACT --> FIRST --> INV
  PLAN --> ROLL --> INV
  PAY --> ALLOC --> INV
  ALLOC -->|excess| CREDIT
  CREDIT -->|apply-to-next| ALLOC
```

- **The lease stores the plan, not the schedule.** Cadence, due day, amount, first-payment composition, and a new **`lead_time_days`** (per-agency default in Accounting/Financial Settings; per-lease override). No future obligations are materialised up front.
- **First Invoice** is issued at lease activation (deposit + prepaid rent + fees composition) — issued immediately, not on the rolling cadence.
- **Recurring invoices** are issued by the rolling generator **`lead_time_days` before** each period's due date (the agency's "~2 weeks ahead"). Only the *next* obligation is materialised; the future is not.
- **Arrears are preserved** — a past-due invoice exists because it was issued when it came due. "Only next scheduled" drops the speculative *future*, never the *past*. Missed periods stay as open invoices.
- **Payments correlate to invoices** by invoice ID (allocations — §3). 1:1 settlement works via the existing `financial.payments.invoice_id` FK; partial/over/multi needs allocations.

**Why this addresses the agency feedback:** no wall of speculative future rows; term changes and terminations just stop the next-invoice job (nothing to clean up); billing matches reality (you don't invoice 12 months ahead).

## 2. Rolling engine — repurpose the recurring service, on River

Today: `RecurringInvoiceGenerationService` runs a daily `robfig/cron` sweep, reads `GetSchedulesDueForGeneration`, calls `CreateInvoice`. The spike found it demo-only (0 KCRA schedules) — but its *shape* is exactly what we want. Repurpose it:

- **Driver = the lease cadence**, not a hand-created `recurring_invoice_schedules` row. The generator finds leases whose next unissued period's due date falls within `lead_time_days` and issues that invoice.
- **Mechanism = River.** Pattern: a **periodic sweeper job** (self-healing, closest to today's cron) that scans for due-soon periods and enqueues one **"issue invoice (lease, period)"** job each. Prefer the sweeper over per-lease chained jobs (a broken chain silently stops billing; a sweeper always recovers).
- **Idempotency, two layers:** River **unique jobs** keyed on `(lease_id, period)` + a DB **unique index on `invoices(lease_id, period)`**. Redelivery / double-sweep → still one invoice.
- **Transactional enqueue:** River enqueues in the same Postgres tx as the write, so "issue invoice → schedule next" is atomic (better than the fire-and-forget cron).
- **Ops:** River adds its own migrations (`river_*` tables) and in-process workers — **no sidecar**, fits the prod envelope. New go.mod dependency (`riverqueue/river` + `riverpgxv5`).

> Note: the current `robfig/cron` recurring path is retired for rent (or narrowed to genuinely ad-hoc non-rent recurring AR). Rent recurrence comes from the lease cadence via River.

### 2b. Alternatives considered — Temporal vs River vs cron

The rolling engine is a **replaceable mechanism** behind one stable contract: *"materialise the next invoice for a lease/period, `lead_time_days` before its due date, exactly once."* Three candidates:

| Engine | Pros | Cons | When it wins |
|---|---|---|---|
| **River** *(chosen default)* | Postgres-backed, **in-process, no sidecar** → fits the 4 vCPU/8 GB envelope; transactional enqueue; unique jobs (idempotency); simple mental model; **no infra gate** | net-new dependency + its own migrations; a *second* job system if Temporal also lands | invoicing must ship independent of the Temporal prod rollout |
| **Temporal** *(alternative, partly adopted)* | Durable per-lease timers are **textbook Temporal** ("sleep until due − lead_time → issue → loop"); **already in the stack** — `PaymentCycleWorkflow` (`internal/workflows/rental/payment_cycle.go`) already consumes `rental.payment.scheduled`; aligns with the **universal-scheduler → Temporal-dispatcher** direction; one scheduler for the whole app | heavier ops (server/cluster); **prod stack is gated** (not yet provisioned) → coupling core billing to it is a risk; platform-admin-only operational surface; more moving parts | Temporal is going to prod on the invoicing timeline anyway |
| **cron** *(today, `robfig/cron`)* | simplest; already present | no durability / uniqueness / retry finesse; the current demo-only path | interim only; too weak for correctness-critical billing |

**The real question is not "River or Temporal" but "is Temporal committed to prod on the invoicing timeline?"** The operator's hesitation about Temporal's *added complexity* is well-founded **if** Temporal is not already headed to prod — then River is clearly lighter. But **if** the Temporal pilot is being provisioned anyway, the *marginal* cost of using it for invoicing is low, because the per-lease workflow and the event consumer **already exist** — rolling invoice issuance is a natural extension of `PaymentCycleWorkflow`, and it gives one scheduling system instead of two.

**Recommendation:** default to **River** (chosen decision) so invoicing carries **no dependency on the un-provisioned Temporal stack**; re-evaluate at the start of Phase 1. Decision criterion:
- Temporal committed to prod before Phase 1 lands → **prefer Temporal** (reuse `PaymentCycleWorkflow`, avoid a second job system).
- Otherwise → **River** (no infra gate, in-process, ship now).

Keeping the generator behind the "issue next invoice (lease, period)" contract means either engine drops in without touching the invoice/allocation model.

## 3. Settlement model — allocations + credit balance (now core, not deferred)

Partial / overpayment / previous-balance make **`financial.payment_allocations`** (proposal #12, `01-framework-proposal.md:2608`) part of the **core** go-forward model:

- **`financial.payment_allocations`** — append-only `payment_id, invoice_id, amount (Money), applied_at, method, receipt_ref`. One payment can allocate across invoices; one invoice can receive many allocations. `invoice.paid_amount = SUM(allocations)`, recomputed in app (the rent_payments trigger was retired — findings Q2). This table is the normalised form the spike proved is lossless (15,258/15,262 KCRA rows reconciled from the append-only journal).
- **Partial payment:** allocate `< invoice total` → `outstanding = total − allocated`, status `partial`; further payments allocate until settled.
- **Overpayment:** excess → **renter credit balance**, governed by the existing `OverpaymentPolicy` (*apply-to-next* / *hold-as-credit*). Apply-to-next auto-allocates the credit to the next issued invoice.
- **Previous balance:** invoices stay **atomic (one period each)**. Arrears = Σ outstanding on prior open invoices, surfaced as a **derived rollup** on the statement / dunning / Facture view — **never folded into the next invoice's amount** (that double-counts). Legacy **opening balance** = an initial "carried-forward" invoice that seeds the arrears.

## 4. Legacy import — two profiles, one target

| Profile | Data | Import path |
|---|---|---|
| **1 — payments-only** (most, e.g. KCRA) | historical payments only | **projection backfill**: synthesise invoices from imported `rent_payments`, marked "reconstructed". One-time. (Option A mechanics — see `04`.) |
| **2 — invoices + payments** (some) | real historical invoices | **import invoices as first-class obligations**, then import payments and **correlate** |

- **New import activity "Invoices"** slots into the taxonomy (Legacy System Import → **Invoices** → Renter Payments → Owner Disbursements → Expenses) and runs **before** payments so they can correlate.
- **Correlation:** explicit invoice ref on the payment row → deterministic allocation (best); else the existing `(lease, period/due-date, amount)` matcher, re-pointed at invoices.
- Both profiles converge on **invoices + allocations**; projection is only the fallback when real invoices don't exist.

## 5. Transition — strangler, not big-bang

`rent_payments` is read by many shipped surfaces (the CI rental invoice assembler `rental_invoice_assembler.go`, arrears views, the payment-application UI, owner statements). Retire it safely:

1. **Dual-run:** new leases (flag on) generate **invoices** as the obligation; `rent_payments` continues to be written (derived/linked) so existing reads keep working. Invoices are validated in parallel.
2. **Re-point reads:** move the rental invoice assembler, arrears, payment-application UI, and statements onto **invoices + allocations**.
3. **Cutover:** stop writing `rent_payments` for new leases; invoices are authoritative.
4. **Backfill old leases** (Profile 1 projection) so the whole portfolio is invoice-native, then old and new converge.

Old leases keep working on `rent_payments` until backfilled; new leases are invoice-first from day one. No flag-day.

## 6. Phased, test-first sequence

| Phase | Scope | Notes |
|---|---|---|
| **0 — Model + settlement foundation** | **Flexible Invoice domain model + assembly contract ([`06`](./06-invoice-domain-model.md))**; a first `feecalc` slice (2 shipped calc kinds, un-stub fees); `payment_allocations` table + credit-balance policy | The container+composition model makes first/recurring/business/residential/country consistent; allocations enable partial/over/prev-balance; prerequisite for everything |
| **1 — Go-forward generation** | First Invoice at activation; rolling recurring generator on **River**; `lead_time_days` setting; payments correlate via allocations. Behind default-OFF flag, new leases; **dual-run** (rent_payments still written) | River dependency + migrations; robfig/cron recurring path retired for rent |
| **2 — Re-point reads** | rental invoice assembler, arrears, payment-application UI, statements → invoices+allocations | Keeps old leases working via fallback |
| **3 — Cutover** | New leases stop writing `rent_payments`; invoices authoritative | After reads re-pointed |
| **4 — Legacy import** | Profile 2 (Invoices activity + correlation); Profile 1 (projection backfill of old leases) | Converges the whole portfolio |

Test-first throughout (RED→GREEN); testcontainers via `SetupTestDatabase`; end-to-end on KCRA; never push without explicit instruction.

## 7. Open questions / risks

- **`lead_time_days`** default (2 weeks?) and whether it's per-agency, per-lease, or both. → Accounting/Financial Settings.
- **Rolling engine — River vs Temporal** (§2b). Hinges on whether the Temporal prod stack is provisioned before Phase 1: if yes, prefer Temporal (reuse `PaymentCycleWorkflow`, one scheduler); if not, River (no infra gate). Plus: whether to migrate *other* cron/scheduled work to the chosen engine or keep it scoped to invoicing first.
- **Dual-run consistency** (Phase 1) — invoice vs `rent_payments` must agree while both are written; needs a reconciliation check. **This is the gate on cutover** — see §9.
- **Credit-balance home** — RESOLVED: a `financial` credit balance (`financial.renter_credit_entries` + `RenterCreditRepository`) shipped in G2.
- **Read-surface breadth** — enumerate every `rent_payments` reader before cutover (the router-regression lesson: count before/after). Known readers in §9.
- **What feeds `renter_accounts`** (was mis-framed as "retire renter_accounts") — the three `*_accounts` tables are the double-entry accounting foundation and **stay**. The open item is re-sourcing what *feeds* them: today the renter charge leg is posted at payment time by the 4-leg projection (schedule-driven); invoice-first must post the **charge leg on invoice issue (G4)** and the payment leg via allocations, so the invoice lifecycle becomes the single feeder. See §9.

## 9. Code-verified current state + close-out sequence (2026-08-08)

Verified against code (not headers). **We are in Phase-1 dual-run, and the invoice side is a shadow that is not yet wired into the accounting.**

### 9.1 What actually fires today
- **New-lease activation:** the `rent_payments` schedule **always** generates (`lease_service.go:generatePaymentSchedule`, called at `:843`/`:1388`, not flag-gated). The First-Invoice generator is built but **dormant** — `IsInvoiceGenerationEnabled()` (`shared/config/feature_flags.go:504`) is **default OFF**, absent from `configs/features/feature_flags.json`, unparsed in `LoadFromEnv`; it gates `first_invoice_on_activation.go:54`. So no invoice is issued on activation.
- **Import (per payment row):** writes a `rent_payments` row **and** posts the 4-leg → `renter_accounts` (`PostInstallment`, `ledger_posting_service.go:194`) **and** best-effort inline invoice+allocation (`maybeSettleInlineInvoice`, `renter_payment_invoice_bridge.go:73`; comment `:110` "dual-run — rent_payments authoritative").
- **New payment (not import):** the operational path is `rental payment_service.ProcessPayment` → `rental.payment.received` → `PaymentReceivedEventHandler` posts the 4-leg to `renter_accounts` (`payment_received_event_handler.go:225`) + a `financial.payments` bridge row. The G2 `POST /payments/invoice-settlement` endpoint exists but the operational flow does not use it.

### 9.2 The key correction — accounts stay; the *feeder* moves
`owner_accounts` / `renter_accounts` / `agency_accounts` are the accounting substrate and are **kept**. The dual is the *source of the postings*:
- **`renter_accounts` is fed only by the 4-leg projection** (`LedgerProjector` ← `transaction.created`), which is driven by `rent_payments`. The renter **charge leg is posted at payment time**.
- **The invoice-first artifacts do not post to the accounts at all** — `payment_allocations`/`renter_credit_entries` (`CorrelatePayment`) are a parallel record with no ledger posting.

Target: **invoice issue posts the charge leg (G4)** and **allocation posts the payment leg**, so the invoice lifecycle is the single feeder and ledger balance ≡ invoice outstanding by construction. `renter_accounts` is **re-pointed, not retired**.

### 9.3 Close-out sequence (with the hard gates)
- **Phase 0 — trust:** build the **invoice↔renter_accounts reconciliation check** (per lease/period). *Cutover gates on this being green.* Enumerate every `rent_payments` reader (known: rental invoice assembler `rental_invoice_assembler.go`; arrears; payment-application UI; owner statements `owner_statement_service.go:938`; reporting aggregators + `kpi_tracker_service.go`).
- **Phase 1 — feeder online (dual-run):** flip `invoice_generation_enabled` ON per-env; build **G4 (charge-leg on issue)** — *critical: must land before the schedule stops or `renter_accounts` loses its charge source* — plus **G3** (rolling generator, River) and **G5** (full fee composition). Keep `rent_payments` dual-written.
- **Phase 2 — re-point reads** onto invoices+allocations (incl. owner statements — mechanism undesigned); **converge payment endpoints** onto G2, retiring `payment_service.ProcessPayment`→4-leg (both already write `financial.payments` — the join point).
- **Phase 3 — cutover:** stop `generatePaymentSchedule` + the schedule-driven 4-leg for new leases; import `write_rent_payments=false`; promote the inline invoice bridge to authoritative.
- **Phase 4 — backfill + decommission:** Profile-1 projection for legacy leases; retire `rent_payments` writes; remove dual-run scaffolding.

### 9.4 Concrete dual-write seams (removal/redirect targets)
`generatePaymentSchedule` (`lease_service.go:1648`) · `LedgerPostingService.PostInstallment` (`ledger_posting_service.go:194`) · `PaymentReceivedEventHandler`→`PostRentPaymentDoubleEntry` (`payment_received_event_handler.go:225`) · `LedgerProjector` renter_accounts write · inline bridge `maybeSettleInlineInvoice` (best-effort→authoritative) · `rental payment_service.ProcessPayment` (→ converge on G2). Flags: `invoice_generation_enabled` (OFF→on), import `write_rent_payments` (true→false).

## 8. Grounding

Recurring service: `cmd/api/bootstrap/modules/financial.go:509-510` (`robfig/cron` `0 0 6 * * *`); `financial/application/services/recurring_invoice_generation_service.go`. Invoice: `financial/application/services/invoice_service.go:293` (`CreateInvoice`), `domain/invoice.go`. Rolling event today: `rental/application/services/lease_service.go:1720` (`rental.payment.scheduled`), bound `configs/events/event_streams.json:200`. Allocations: proposal #12 `01-framework-proposal.md:2608` (does not exist yet). rental invoice assembler: `documents/application/services/assemblers/rental_invoice_assembler.go`. River: `github.com/riverqueue/river` (not yet in go.mod; repo currently uses `robfig/cron/v3`). Temporal alternative: `internal/workflows/rental/payment_cycle.go` (`PaymentCycleWorkflow` already consumes `rental.payment.scheduled`); the universal-scheduler → Temporal-dispatcher proposal; Temporal pilot gated on prod-infra provisioning. Prod envelope: 4 vCPU / 8 GB.
