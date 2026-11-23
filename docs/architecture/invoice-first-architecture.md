# Invoice-First Billing — Architecture

**Status:** Working architecture reference. The subsystem is mid-transition (strangler): a flag-gated invoice-first model runs alongside the legacy schedule model, which remains authoritative until cutover. See [§9 Transition Architecture](#9-transition-architecture).
**Design proposals:** [`docs/proposals/agency/financial/invoice/`](../proposals/agency/financial/invoice/) — target model (`05`), domain model (`06`), go-forward generation (`07`), accounting principles (`10`), owner/agency legs (`11`), legacy import (`08`), reconciliation (`09`).
**Live implementation status** (what is built vs pending, code-verified, time-bound): [`docs/BACKLOG.md §A`](../BACKLOG.md) (IF-1..IF-14) and [`docs/implementation/agency/financial/invoice/go-forward-readiness.md`](../implementation/agency/financial/invoice/go-forward-readiness.md). *This doc deliberately does not track status — it describes the durable structure and the decisions behind it.*
**Related architecture:** [`transactions-ledger-event-driven-architecture.md`](./transactions-ledger-event-driven-architecture.md), [`account-ledger-swad.md`](./account-ledger-swad.md), [`customizations-resolver.md`](./customizations-resolver.md), [`nats-event-driven-architecture.md`](./nats-event-driven-architecture.md).

---

## Revision History

| Date | Change |
|------|--------|
| 2026-08-16 | Initial architecture reference — principles, component boundaries, design decisions (with alternatives), invariants, data-flow, quality attributes, and the transition strategy. Status/close-out tracking deliberately delegated to `BACKLOG.md §A` and `go-forward-readiness.md`. (PR #636) |
| 2026-08-16 | Fix the settlement sequence diagram, which failed to render on GitHub — its mermaid parser treats `;` as a statement separator. Replaced `;`/`&` in diagram labels with `,`/"and". Follow-up: #636 merged before this fix landed. |
| 2026-08-25 | §10.3 event table: completed the `invoice.created` producer list — added `RecurringInvoiceGenerator` (rolling go-forward) and `LegacyInvoiceImportService` (imported invoices, `AutoGeneratePDF=false` so the PDF handler no-ops), both feeding `InvoiceLedgerPostingHandler`'s charge posting. |

---

## Table of Contents

1. [Purpose and Thesis](#1-purpose-and-thesis)
2. [Context and Forces](#2-context-and-forces)
3. [Architectural Principles](#3-architectural-principles)
4. [System Structure](#4-system-structure)
5. [Domain Model (concepts)](#5-domain-model-concepts)
6. [The Accounting Model](#6-the-accounting-model)
7. [Key Design Decisions](#7-key-design-decisions)
8. [Invariants and Contracts](#8-invariants-and-contracts)
9. [Transition Architecture](#9-transition-architecture)
10. [End-to-End: Entities, Events, and Templates](#10-end-to-end-entities-events-and-templates)
11. [Quality Attributes](#11-quality-attributes)
12. [Glossary and Entry Points](#12-glossary-and-entry-points)

---

## 1. Purpose and Thesis

The invoice-first subsystem exists to make the **invoice the primary billing obligation**, so that a single artefact lineage — *invoice → allocation → ledger* — is the source of everything the business reads: receivables, arrears, dunning, owner statements, and agency commission.

**The architectural thesis, in one line:**

> The **general ledger** is the source of truth; account balances are **projections** of it; and for the **rent-billing slice**, the **invoice lifecycle is the sole feeder** of that ledger — so `balance ≡ Σ(journal lines) ≡ Σ(invoice outstanding)` holds by construction, not by a reconciliation job.

Everything else in this document follows from that thesis: the invoice is modelled as a stable container fed by a composition engine (so variation doesn't fork the model), settlement is an append-only allocation ledger (so partial/over/multi-payment are lossless), owner/agency recognition is cash-basis (so it matches trust-accounting reality and the existing timing), and the transition is a strangler with per-lease feeder exclusivity (so the old and new models coexist without double-counting).

---

## 2. Context and Forces

The forces that shaped this architecture:

- **The legacy model was a migration-era artefact.** Agencies were onboarded by importing historical *payments*, so the system was built around an eager `rental.rent_payments` schedule (every future period materialised at activation) with the ledger posted at payment time. It works, but the obligation is a schedule, not an invoice — and `financial.invoices` was a disconnected surface.
- **Agencies bill just-in-time, not a year ahead.** A wall of speculative future rows doesn't match reality; term changes and terminations then require cleanup of those rows. Billing should materialise the *next* obligation, preserve the *past* (arrears), and drop the speculative *future*.
- **The model must absorb heavy per-jurisdiction and per-lease variation** (first vs recurring, residential vs commercial, country packs, per-line overrides) **without a combinatorial explosion** of invoice types.
- **Correctness is non-negotiable and the runtime is event-driven.** NATS delivers at-least-once; money must never double-post. Idempotency has to be a structural property, not a hopeful check.
- **The production envelope is small** (4 vCPU / 8 GB), which constrains the choice of scheduling engine for rolling generation.
- **A read-only spike proved the target model is lossless on real data.** Reconstructing the KCRA settlement journal, `SUM(allocations) == amount_paid` for **15,258 / 15,262 rows** (the 4 exceptions are pre-journal manual settlements), including 307 multi-receipt rows and 101 multi-row periods. So invoice + allocation + credit represents every real construct — the transition is an engineering/sequencing problem, not a feasibility gamble. (Measurement caveat that shaped the model: settlement truth lives in the JSONB `amount_due`/`amount_paid` family, not the numeric columns, which are zero on KCRA.)

---

## 3. Architectural Principles

These are the tenets that constrain every design decision below.

1. **The ledger is the single source of truth; `*_accounts` balances are projections.** Balances are never written directly — they are folds over immutable, balanced double-entry journal lines.
2. **One posting service; no side channels.** A balance may change only via a balanced entry through that service. The original invoice-first gap was *exactly* a side channel — invoices and allocations were written but never posted a journal, so they never reached the accounts.
3. **Append-only and idempotent.** Corrections are new entries, never balance edits. Every posting is idempotent by a natural key, so replay, re-import, and redelivery are safe.
4. **The invoice is the feeder for the rent-billing slice only — not the whole GL.** Expenses, vendor AP, sales commission, owner advances, and refunds feed the same ledger independently and must not be forced through invoices.
5. **A stable container, flexible composition.** The Invoice is a fixed shape; all variation lives in a composition/assembly engine that produces the line set. Variation axes are *inputs*, not new types.
6. **Immutability at issue.** Proformas are regenerable; issued invoices are frozen (with a resolved rule-set snapshot). Post-issue change is cancel + reissue.
7. **Strangler transition, not flag-day.** New leases move to invoice-first behind a flag; legacy leases keep working until backfilled; a per-lease mode guarantees exactly one feeder posts.
8. **Reconciliation is an observability invariant, not a batch task.** Because balance ≡ Σ lines ≡ Σ outstanding by construction, a non-zero delta is a defect signal, and it gates cutover.

---

## 4. System Structure

### 4.1 Module and schema ownership

Invoice-first is a **`financial`-module** capability that consumes events from `rental` and resolves customizations through the shared resolver. Ownership follows DDD module boundaries.

| Concern | Owner | Notes |
|---|---|---|
| Invoice, allocation, credit, ledger, accounts | **`financial`** (schema `financial`) | The obligation, settlement, and the double-entry substrate all live here. |
| Lease + billing **plan** (cadence, due day, first-payment composition) | **`rental`** (schema `rental`) | The lease holds the *plan*; it emits `rental.lease.activated`. |
| Composition inputs (country pack, payment profile, fee catalog) | **customizations resolver** (`internal/shared/customizations`, `feecalc`, `numbering`) | 4-layer L0→L3 resolution; the financial module consumes via ports. |
| Invoice rendering (PDF / HTML preview) | **`documents`** | Decoupled from the invoice lifecycle; triggered by `invoice.created`. |

The financial module never imports `rental`/`tenant` directly for composition — it depends on **narrow ports** wired by the bootstrap layer (ports-and-adapters). This keeps the module boundary clean and the composition source swappable.

### 4.2 Component view

```mermaid
flowchart TB
  subgraph rental["rental module"]
    LEASE["Lease + billing plan"]
  end
  subgraph resolver["customizations (shared)"]
    CP["CountryPackReader (L1)"]
    FC["FeeCatalog / feecalc"]
    NUM["Numbering scheme"]
  end
  subgraph financial["financial module"]
    ASM["Composition / assembly engine"]
    INV["Invoice (container)"]
    ALLOC["Payment allocations"]
    CREDIT["Renter credit"]
    POSTER["Invoice→ledger poster (G4)"]
    RECON["Reconciliation read model (IF-1)"]
    subgraph gl["Ledger (source of truth)"]
      JOURNAL["Journal lines"]
      ACCTS["renter / owner / agency accounts (projections)"]
    end
  end
  DOCS["documents module<br/>(render)"]

  LEASE -- "lease.activated" --> ASM
  CP --> ASM
  FC --> ASM
  NUM --> INV
  ASM --> INV
  INV -- "invoice.created" --> POSTER
  INV -- "invoice.created" --> DOCS
  PAY["Payment"] --> ALLOC --> INV
  ALLOC -->|excess| CREDIT
  POSTER --> JOURNAL --> ACCTS
  ALLOC --> POSTER
  JOURNAL --> RECON
  INV --> RECON
```

### 4.3 Ports (seams that keep the module boundary clean)

- **`CountryPackReader`** — supplies the L1 payment profile for composition (`GetPaymentProfileForTenant`).
- **`RenterAccountEnsurer`** — get-or-create the renter account before the first invoice posts (structurally satisfied by the account service).
- **Settlement adapters** — open-invoice repository, renter-credit port, transactor — wire the payment flow to invoice correlation.
- **Reconciliation reader ports** — deliberately *read-only* (no write methods) so the reconciliation service is structurally incapable of mutating state.

---

## 5. Domain Model (concepts)

All invoice concepts live in the `financial` schema. This section describes the model as concepts; field-level schema and migrations are in `06-invoice-domain-model.md`.

### 5.1 The container and the composition engine

The **Invoice is a stable container**; all flexibility lives in a **composition/assembly engine** that produces the invoice's line set from the variation axes. First vs recurring, residential vs commercial, and per-country are different *inputs* to the same pipeline, yielding the same output shape. This is the mechanism that prevents an invoice-type explosion (~30 customization dimensions collapse onto 7 axes).

```
Assemble(input) → Invoice
  1. resolve composition  — which fee codes + deposit/prepaid apply (applies_when: role, lease type, rent band)
  2. feecalc per line     — amount = f(calc_kind, base, rate/qty)
  3. tax                  — per-line taxable → tax lines
  4. discounts / operator — negative line items
  5. order + total        — display order; subtotal / tax / discount / total
  6. freeze snapshot      — labels, provenance, pack version, currency, amount-in-words
```

### 5.2 Three orthogonal concerns, deliberately not collapsed

| Concern | Modelled as | Values |
|---|---|---|
| What kind of thing | `invoice_type` | rental, vendor, maintenance, utility, penalty, deposit, other |
| Which composition | `billing_role` | first \| recurring \| renewal \| penalty \| adjustment \| ad_hoc |
| Proforma vs issued | lifecycle status | draft → proforma → issued/sent → paid/partial → cancelled |

"First Invoice" is simply `invoice_type=rental, billing_role=first` — not a subclass.

### 5.3 The line item carries the flexibility

The line item — not the invoice header — is the carrier of variation. Each line records **what the rule produced and why**: a stable fee `code`, a `kind` (rent / deposit / prepaid_rent / fee / discount / penalty / credit / tax / commission), a frozen label, calc provenance (`calc_kind`, base, rate, `resolved_from`), and flags (`taxable`, `commission_eligible`, `refundable`). Discounts, credits, and penalties are **line items with a kind**, never aggregate scalars — so they are visible, targeted, and auditable. Money is always `NewMoney` (ISO-4217 exponent; XOF exponent 0).

### 5.4 Settlement — allocations and credit

Settlement is an **append-only allocation ledger**, not a mutable field on the invoice:

- An **allocation** applies (part of) a payment to an invoice. One payment can span many invoices (arrears + current); one invoice can receive many allocations (installments).
- `invoice.paid_amount = Σ allocations`, `outstanding = total − paid` — recomputed, never stored authoritatively.
- **Overpayment → renter credit balance** (governed by the overpayment policy: apply-to-next / hold). Credit is a first-class `financial` concept, distinct from a discount.

This is the model the spike proved lossless: the legacy append-only settlement journal maps 1:1 onto allocations.

### 5.5 Immutability and provenance

An issued invoice freezes a **rule-set snapshot** (resolved pack id + version, policy versions, locale/label snapshot, currency-at-issue, per-line calc provenance). Proformas are regenerable and carry no ledger effect; issued invoices are immutable. This makes an issued invoice a faithful historical record independent of later config changes.

---

## 6. The Accounting Model

The ledger relationship is the architectural heart, and it corrects a tempting oversimplification ("the invoice is the single feeder of everything").

**Accounts are projections; the invoice feeds only the rent-billing legs.** The invoice lifecycle posts exactly two balanced events:

- **Invoice issued** → Dr renter AR / Cr owner rent-payable / Cr agency rent-commission.
- **Payment allocated** → Dr cash / Cr renter AR (plus the owner/agency cash-basis legs — see [§7 D3](#7-key-design-decisions)).

Every account also carries **GL-native streams that the invoice must not touch**. The reconciliation and the charge-on-issue logic are scoped to the invoice-reconcilable slice only:

| Account | Invoice-reconcilable slice | GL-native (out of scope) |
|---|---|---|
| `renter_accounts` | rent charge + payment; refunds ↔ credit | — (almost nothing) |
| `owner_accounts` | rent net income + payouts | vendor/repair charges, owner advances |
| `agency_accounts` | rent commission | expenses, vendor AP, sales commission, advances, refunds |

Reconciling a *whole* owner/agency balance would never converge, because expenses/sales/advances have no rent invoice. This slice boundary is a first-class architectural constraint, not an implementation detail.

---

## 7. Key Design Decisions

Decision records — the durable "why," with the alternatives that were weighed. (Where a decision has a shipped code footprint, live status is in `BACKLOG.md §A`.)

### D1 — Rolling invoice-first, not an eager schedule
**Decision:** the lease stores the *plan* (cadence, due day, composition, and a planned `lead_time_days`); obligations materialise as invoices only as they come due (first invoice at activation; the next invoice `lead_time_days` before its due date). *(`lead_time_days` is a planned per-agency setting; the cadence in code today is basis/frequency/due-day/overflow + grace days — see §10.6.)*
**Alternatives:** keep eager `rent_payments` (status quo); pre-generate N periods.
**Why:** matches how agencies bill; preserves arrears (a past-due invoice exists because it was issued); drops the speculative future so term changes/terminations just stop the next job. Arrears are a **derived rollup** of prior open invoices — never folded into the next invoice's amount (that double-counts).

### D2 — Append-only allocations, not in-place mutation
**Decision:** settlement is `payment_allocations` (append-only); `paid_amount` is derived.
**Alternatives:** mutate `paid_amount`/status on the obligation (the legacy in-place paths).
**Why:** partial / over / multi-receipt / cross-invoice settlement are all lossless and auditable; dissolves the immutability tension (the obligation never mutates); proven on 15,258 real rows.

### D3 — Cash-basis owner/agency legs (Option A), not accrual
**Decision:** owner-payable and agency-commission legs post **on collection** (per allocation), proportional to amount collected, rent component only.
**Alternatives:** Option B — accrue at invoice issue.
**Why:** matches trust-accounting reality (the agency owes the owner / earns commission only on money actually collected); keeps `owner_accounts.balance` the disbursable balance; preserves today's posting *timing*, so reconciliation only has to prove the *trigger* moved (rent_payment → allocation), not the timing. Accrual would break the "disburse only what's collected" invariant and need accrued-vs-collected sub-balances. Deposits (held liability) and standalone fees (agency revenue) are excluded from the owner/agency split; a *mixed* invoice conservatively skips those legs (the renter leg is unaffected).

### D4 — The invoice lifecycle is the feeder (charge-on-issue)
**Decision:** the charge leg posts at **invoice issue**, the payment leg **per allocation** — so the invoice lifecycle is the single rent feeder and `balance ≡ outstanding` by construction.
**Alternatives:** keep the schedule-driven charge-at-payment-time 4-leg.
**Why:** removes the side channel (Principle 2); makes reconciliation an invariant. This is the structural change of the whole effort; the `*_accounts` tables are **re-pointed, not retired**.

### D5 — Per-lease feeder exclusivity for coexistence
**Decision:** a per-lease `billing_mode` (`schedule` | `invoice`), denormalised onto the renter account, set once at lease creation from the flag; every feeder gates on it.
**Alternatives:** a global cutover flag; dual-write with dedup downstream.
**Why:** lets legacy and go-forward leases run side by side with **exactly one feeder** posting each — no double-counting, no flag-day, safe-by-default (flag off ⇒ every lease is `schedule` ⇒ byte-identical legacy behaviour).

### D6 — Idempotency as a database invariant, not a check-then-act
**Decision:** enforce single-posting with **partial unique indexes** on `(tenant_id, source_type, source_id)`; every writer converts the unique-violation into an idempotent no-op *before* any balance mutation.
**Alternatives:** an application-level "exists?" check before posting.
**Why:** check-then-act is racy under at-least-once delivery and was empirically broken under the event-driven projection path. The DB constraint is the race-proof guarantee; inbox dedup (keyed on the stable invoice id, because the event's own id is non-stable) is defense-in-depth. Idempotency is thus a *property of the schema*, not of a code path.

### D7 — Rolling engine: River by default, Temporal if committed to prod
**Decision:** implement rolling generation as a **River** periodic sweeper (Postgres-backed, in-process) behind the stable contract *"materialise the next invoice for (lease, period), `lead_time_days` before due, exactly once."*
**Alternatives:** Temporal (durable per-lease timers; `PaymentCycleWorkflow` already exists) or the current `robfig/cron`.
**Why:** River needs **no sidecar**, fitting the 4 vCPU / 8 GB envelope, and carries no dependency on the un-provisioned Temporal prod stack. A sweeper is self-healing (a broken per-lease chain would silently stop billing). The contract keeps the engine swappable — prefer Temporal only if its prod stack lands before this work does.

### D8 — Container + composition, not an invoice-type hierarchy
**Decision:** one Invoice shape + an assembly engine (D-covered in §5.1).
**Alternatives:** subclass per (role × lease type × country).
**Why:** variation is data (composition inputs + rule-set snapshot), not code; adding a jurisdiction or fee is a catalog/pack change, not a new type.

### D9 — Two legacy profiles converging on one target
**Decision:** agencies **with** historical invoices import them as first-class obligations then correlate (Profile 2); agencies with **only payments** get a one-time projection backfill that reconstructs invoices from `rent_payments` (Profile 1).
**Alternatives:** projection as the permanent flow (rejected — projection is backfill only); force everyone through import.
**Why:** both converge on invoice + allocation + credit, so all downstream reads are uniform regardless of an agency's history.

---

## 8. Invariants and Contracts

The properties that must always hold. A violation is a defect, and several are enforced structurally.

- **Balance ≡ Σ lines.** Account balances are folds over journal lines; nothing writes a balance directly.
- **Post-cutover: balance ≡ Σ invoice outstanding** for the rent slice — the reconciliation delta is 0 by construction.
- **Exactly one feeder per lease.** `billing_mode` guarantees the schedule feeder and the invoice feeder never both post for the same lease.
- **`paid_amount = Σ allocations`; `outstanding = total − paid`; never negative** (excess → credit).
- **Issued invoices are immutable.** Corrections are cancel + reissue; proformas are regenerable and ledger-neutral.
- **Postings are idempotent** by `(tenant_id, source_type, source_id)` — replay/redelivery/re-import collapse to one effect.
- **Arrears are derived, never folded** into the next invoice amount.
- **Invoice identity** is `(lease_id, billing_role, period_start)` — one invoice per lease-period-role (not per `rent_payment` row, which mis-grains multi-row periods).
- **The invoice feeds only the rent-billing slice** of each account; GL-native streams are untouched.
- **Reconciliation is read-only** — structurally, via reader-only ports.

---

## 9. Transition Architecture

The move from schedule-authoritative to invoice-authoritative is a **strangler**, staged so each step is reversible until the last and every step is gated on a proven invariant.

```mermaid
flowchart LR
  A["Dual-run<br/>schedule authoritative<br/>invoice = flag-OFF shadow"]
    --> B["Feeder online<br/>charge-on-issue + rolling gen<br/>reconciliation delta-0"]
    --> C["Reads re-pointed<br/>+ payment paths converged"]
    --> D["Cutover<br/>new leases stop the schedule<br/>invoice authoritative"]
    --> E["Backfill + decommission<br/>legacy leases projected<br/>dual-run scaffolding removed"]
```

- **Dual-run (current).** Legacy schedule + 4-leg is authoritative; the invoice side is a shadow behind a default-OFF flag, applying to new leases only. Feeder exclusivity (D5) keeps the two from colliding.
- **Feeder online.** Charge-on-issue (D4) and the rolling generator (D7) come up; reconciliation (§8) must be **delta-0** before anything downstream flips. Charge-on-issue *must* land before the schedule stops, or the accounts lose their charge source.
- **Reads re-pointed / writes converged.** Facture assembler, arrears, payment-application UI, and owner statements move onto invoices + allocations; payment entry points converge on the settlement path.
- **Cutover.** New leases stop generating the schedule and its 4-leg; the invoice becomes authoritative. Per-lease, no flag-day.
- **Backfill + decommission.** Legacy leases are projected to invoices (Profile 1); `rent_payments` writes and the dual-run scaffolding are retired.

**The gate discipline:** reconciliation-green gates cutover; charge-on-issue gates stopping the schedule; feeder exclusivity gates enabling the flag anywhere with existing leases. The sequenced work items and their current status are in `BACKLOG.md §A` (IF-1..IF-14) and `go-forward-readiness.md` — intentionally out of this doc, because they change as work ships while the *architecture* above does not.

---

## 10. End-to-End: Entities, Events, and Templates

This section is the "how it all fits together" view: how the entities correlate (by which keys), which templates feed which lifecycle stage, and how the events choreograph the flow from lease activation through to ledger balances.

### 10.1 Entity correlation map

Every entity references its neighbours by an explicit, stable key. The dotted edges are legacy/back-compat correlations that exist only during the transition.

```mermaid
flowchart LR
  LEASE["Lease<br/>(rental.leases)"]
  INV["Invoice<br/>(financial.invoices)"]
  ITEM["Invoice items<br/>+ rule_set_snapshot"]
  PAY["Payment<br/>(financial.payments)"]
  ALLOC["Allocation<br/>(payment_allocations)"]
  CREDIT["Renter credit"]
  LEDG["Transactions + ledger_entries"]
  ACCTS["renter / owner / agency<br/>accounts (projections)"]
  RP["Legacy rent_payments"]

  LEASE -->|"identity: lease_id + billing_role + period_start"| INV
  INV -->|"composed 1..N"| ITEM
  PAY -->|"invoice_id (1:1 direct)"| INV
  PAY -->|"m:n settlement"| ALLOC
  ALLOC -->|"invoice_id"| INV
  ALLOC -->|"excess to"| CREDIT
  INV -->|"source_type=invoice, source_id=invoice_id"| LEDG
  ALLOC -->|"source_type: payment_allocation / owner_rent_collection / agency_commission, source_id=allocation_id"| LEDG
  LEDG -->|"projected fold"| ACCTS
  RP -.->|"rent_payments.payment_id back-links to payments.id"| PAY
  INV -.->|"external_id (legacy import correlation)"| PAY
```

**The correlation keys, precisely:**

| Relationship | Key(s) | Cardinality |
|---|---|---|
| Invoice → Lease (identity) | `(lease_id, billing_role, period_start)` — unique partial index `uq_invoice_lease_role_period` | one invoice per lease-period-role |
| Payment → Invoice (direct) | `financial.payments.invoice_id` FK | 1:1 (simple settlement) |
| Payment ↔ Invoice (settlement) | `payment_allocations(payment_id, invoice_id)` — unique `uq_payment_allocation` | m:n (partial / multi / cross-invoice) |
| Allocation → credit | overpayment excess → `renter_credit_entries` | derived |
| Invoice/Allocation → Ledger | `(source_type, source_id)` — `invoice`→invoice_id; `payment_allocation`/`owner_rent_collection`/`agency_commission`→allocation_id | idempotency + provenance |
| Invoice → legacy payment | legacy import: `external_id`; dual-run bridge: `rent_payments.payment_id → payments.id` | transition-only |

> Note: there is **no** `invoice_source_rent_payments` link table — legacy correlation during dual-run is the `rent_payments.payment_id → financial.payments.id` back-link, and legacy import correlates by `external_id`.

### 10.2 Templates — four distinct notions, each consumed at a different stage

"Template" spans four unrelated concepts. Keeping them distinct is what lets one invoice shape serve every jurisdiction and billing role:

| Template | What it is | Where it lives | Consumed at |
|---|---|---|---|
| **Composition rule template** | The 4-layer resolved rule set (payment profile: deposit/prepaid months, fee codes; + fee catalog) | L0 Go default → L1 country pack (`regulatory_profiles.config`) → L2 tenant (`organizations.settings`) → L3 lease (`leases.settings`) | **Assembly** — decides the line set; frozen as `rule_set_snapshot` |
| **Numbering scheme** | Token pattern e.g. `INV-{RENTER_CODE}-{YYYY}-{SEQ}` | `tenant.numbering_schemes` (per document type) + sequence counters | **Persist** — `numbering.Assign` inside the write tx (rollback releases the sequence) |
| **Rendering template** | The Facture HTML/PDF layout for `TypeInvoice` | documents module + `buildInvoiceTemplateData` (country-aware dates/currency) | **Render** — event-driven via `invoice.created`, or on-demand HTML proforma |
| **Schedule / plan** | *Go-forward:* lease cadence (basis/frequency/due-day/grace). *Legacy:* `recurring_invoice_schedules` | `rental` lease plan; legacy `financial.recurring_invoice_schedules` | **Generation trigger** — first (activation) / rolling / legacy cron |

```mermaid
flowchart TB
  subgraph T["Templates / resolved config"]
    COMP["Composition rule template<br/>(4-layer L0..L3)"]
    NUM["Numbering scheme<br/>INV-[renter]-[year]-[seq]"]
    REND["Rendering template<br/>(documents: TypeInvoice)"]
    SCHED["Schedule / plan<br/>(cadence, legacy recurring_invoice_schedules)"]
  end
  SCHED -->|"triggers generation"| GEN["Generate invoice<br/>(first / rolling / legacy)"]
  COMP -->|"composes line set + freezes rule_set_snapshot"| GEN
  GEN --> PERSIST["Persist invoice"]
  NUM -->|"Assign number in tx"| PERSIST
  PERSIST -->|"invoice.created"| RENDER["PDF / HTML preview"]
  REND --> RENDER
```

### 10.3 Event choreography — producers, subjects, consumers

All domain events flow through the **transactional outbox** (written in the same DB tx as the aggregate, then published to JetStream); correctness-critical consumers use **inbox idempotency**. Stream binding source of truth is `configs/events/event_streams.json`.

| Subject | Producer | Consumer(s) | Stream |
|---|---|---|---|
| `rental.lease.activated` | `LeaseService.activateLease` (outbox) | First-invoice handler → `FirstInvoiceGenerator`; Temporal `ActivationWorkflow` | `rental-events` |
| `rental.payment.scheduled` | `LeaseService.generatePaymentSchedule` (one per schedule row) | Temporal `PaymentCycleWorkflow` (WorkflowID `rent-payment:<id>`, dedup by workflow id) | `rental-events` |
| `rental.payment.received` | rental `PaymentService.RecordPayment` (outbox) | `PaymentReceivedEventHandler` (legacy 4-leg / bridge); Temporal `paid` signal; owner module | `rental-events` |
| `invoice.created` | `CreateInvoice`, `FirstInvoiceGenerator`, `RecurringInvoiceGenerator`, **and** `LegacyInvoiceImportService` (imported invoices — via `BuildImportedInvoiceCreatedEvent`, `AutoGeneratePDF=false` so the PDF handler no-ops) — one shared builder, outbox | `InvoicePDFEventHandler` (render, skipped when `AutoGeneratePDF=false`); `InvoiceLedgerPostingHandler` (charge legs); documents no-op stub | `financial-events` |
| `transaction.created` | `TransactionService` (outbox) | `LedgerProjector` (derives paired `ledger_entries`) | `financial-events` |
| `schedule.invoice_generation.triggered` | legacy `robfig/cron` `RecurringInvoiceGenerationService` | legacy recurring path | `financial-events` |

**Idempotency keys differ by handler, deliberately:** `InvoiceLedgerPostingHandler` dedups on **`InvoiceID`** (the `invoice.created` event's own `GetEventID()` returns a fresh random id each call, so it cannot be used); `LedgerProjector` and `PaymentReceivedEventHandler` dedup on `GetEventID()` (stable for their event types); and the **DB unique indexes on `(tenant_id, source_type, source_id)`** are the race-proof backstop underneath all of them (D6).

### 10.4 Go-forward rent lifecycle (the happy path)

```mermaid
sequenceDiagram
  autonumber
  participant R as rental
  participant OB as Outbox → JetStream
  participant FIH as First-invoice handler
  participant GEN as FirstInvoiceGenerator
  participant PDF as InvoicePDFEventHandler
  participant LP as InvoiceLedgerPostingHandler
  participant TS as TransactionService
  participant PROJ as LedgerProjector
  participant ACC as Accounts (projection)

  R->>OB: rental.lease.activated (same tx as activation)
  OB->>FIH: deliver (rental-events)
  FIH->>GEN: OnLeaseActivated (flag + RLS gated)
  Note over GEN: resolve composition (L0..L3) + Assign number, persist invoice
  GEN->>OB: invoice.created (same tx)
  OB->>PDF: deliver (financial-events)
  OB->>LP: deliver (financial-events)
  PDF->>PDF: render PDF if AutoGeneratePDF
  LP->>LP: inbox dedup on InvoiceID
  LP->>TS: PostCharge — Dr renter AR / Cr owner / Cr agency
  TS->>OB: transaction.created
  OB->>PROJ: deliver
  PROJ->>ACC: derive ledger_entries → fold balances
```

Rendering is **decoupled** from the ledger: `invoice.created` fans out to both the PDF handler and the ledger handler independently — an invoice can be created without rendering, and previewed without persisting.

### 10.5 Settlement — two paths, a deliberate asymmetry

How a payment reaches the ledger depends on the lease's feeder:

```mermaid
sequenceDiagram
  autonumber
  participant UI as POST /payments/invoice-settlement
  participant IPS as InvoicePaymentService
  participant PCS as PaymentCorrelationService
  participant DB as single DB transaction
  UI->>IPS: RecordInvoicePayment
  IPS->>PCS: CorrelatePayment
  PCS->>DB: write payment + allocation
  PCS->>DB: PostPaymentForAllocation — Dr cash / Cr renter AR + owner and agency cash-basis legs
  Note over PCS,DB: SYNCHRONOUS — no domain event emitted, legs posted in one tx
```

- **Invoice-mode settlement is synchronous** — the settlement service writes payment + allocation + ledger legs in one transaction and emits **no** event.
- **Legacy (schedule-mode) settlement is event-driven** — `rental.payment.received` → `PaymentReceivedEventHandler` → the 4-leg. For an `invoice`-mode lease this handler records only the bridge row and **no-ops** the 4-leg (feeder exclusivity, D5).

This asymmetry is intentional: charge-on-issue is async (event-driven, resilient to redelivery via idempotency), while settlement correlation is synchronous (the operator needs the allocation result immediately).

### 10.6 Scheduled generation — "scheduled events"

Three scheduling mechanisms exist; the target consolidates rent generation onto the rolling River sweeper.

```mermaid
flowchart TB
  subgraph LEG["Legacy schedule feeder (authoritative today)"]
    ACT["Lease activation"] -->|"generatePaymentSchedule"| RP["rent_payments rows"]
    RP -->|"rental.payment.scheduled (per row)"| PCW["Temporal PaymentCycleWorkflow"]
    CRON["robfig/cron daily sweep"] -->|"schedule.invoice_generation.triggered"| REC["RecurringInvoiceGenerationService<br/>(recurring_invoice_schedules)"]
  end
  subgraph GF["Go-forward rolling generation (target — IF-5, not built)"]
    RIVER["River periodic sweeper"] -->|"find next unissued period"| ISS["issue next invoice"]
  end
```

- **Today:** activation eagerly materialises the whole `rent_payments` schedule, and each row emits `rental.payment.scheduled` to a durable Temporal `PaymentCycleWorkflow`. A separate `robfig/cron` sweep drives the legacy `recurring_invoice_schedules`.
- **Target:** a **River** periodic sweeper issues only the *next* unissued period's invoice, `lead_time_days` before it is due, behind the stable "issue next invoice (lease, period) exactly once" contract (D7).

> Accuracy note: `lead_time_days` is a **planned** per-agency setting; the cadence in code today is `basis` / `frequency` / `due_day` / `due_day_overflow` + grace days. The rolling River generator (IF-5) is the single biggest unbuilt piece — without it an `invoice`-mode lease gets its first invoice and nothing after.

### 10.7 Coexistence during dual-run

Two feeders exist; `billing_mode` selects exactly one per lease:

- **`schedule`-mode lease** → payment → `rental.payment.received` → the 4-leg posts to the accounts (legacy, authoritative).
- **`invoice`-mode lease** → invoice issue posts the charge; allocation posts the payment + owner/agency legs. The legacy 4-leg **no-ops** for this lease.

### 10.8 Reconciliation as a read model

Reconciliation is a pure read model over both sides: for each `(lease, period, account_type)` it compares the ledger balance to invoice outstanding (excluding draft/cancelled), classifies `match` / `mismatch` / `no_invoice`, and reports the delta. Because the invariant is delta-0, the report is a continuous correctness signal and the cutover gate — not a manual balancing chore.

---

## 11. Quality Attributes

- **Consistency.** Event-driven projection with transactional outbox on the write side and inbox idempotency on the read side (see `OUTBOX_TRANSACTIONAL_CONSISTENCY.md`, `nats-event-driven-architecture.md`). Balances are always re-derivable from the append-only journal.
- **Idempotency & delivery.** NATS is at-least-once; single-posting is guaranteed by DB unique constraints (D6), so redelivery, replay, and re-import are safe by design.
- **Multi-tenancy / isolation.** All invoice/ledger tables are tenant-scoped under RLS (`app.current_tenant()` + FORCE); background event handlers run inside an explicit tenant context (a missing context silently filters rows to zero — a recurring failure mode this architecture guards against).
- **Resource footprint.** The rolling engine choice (D7) is driven by the prod envelope — in-process, no sidecar.
- **Testability & observability.** Reconciliation-as-invariant (§10.3) makes correctness continuously measurable; the target is delta-0 on real tenant data. The subsystem's history shows seeded tests can mask integration gaps — full live-path verification (on a fresh DB) is the standard for go-forward changes.
- **Extensibility.** New jurisdictions/fees are composition inputs (country pack + fee catalog + `feecalc` kinds), not code branches (D8); the rolling engine sits behind a stable contract (D7); composition sources are ports (§4.3).

---

## 12. Glossary and Entry Points

**Glossary**
- **Feeder** — the source of ledger postings for the `*_accounts` projections. Invoice-first moves the *rent* feeder from schedule-driven to invoice-driven.
- **Dual-run** — the transition state where the legacy schedule feeder is authoritative and the invoice feeder is a flag-gated shadow.
- **Billing mode** — per-lease `schedule` | `invoice`; guarantees exactly one feeder posts.
- **Allocation** — an append-only application of a payment to an invoice; the normalised settlement record.
- **The four legs** — renter charge, renter payment, owner net-of-commission, agency commission.
- **Rent-billing slice** — the subset of each account's activity that the invoice feeds; the rest is GL-native.
- **Rule-set snapshot** — the resolved customization state frozen onto an issued invoice.
- **G1..G5** — go-forward generation stages (`07`). **IF-1..IF-14** — close-out work items (`BACKLOG.md §A`).

**Code entry points** (for orientation; not a maintained index — see the module for detail)
- Composition / first invoice: `cmd/api/bootstrap/modules/first_invoice_wiring.go`, `financial/application/services/first_invoice_on_activation.go`, `first_invoice_generator.go`; plan/profile resolution in `rental/application/services/lease_service.go` + `lease_settings_resolver.go`.
- Ledger feeder (charge-on-issue, owner/agency split): `financial/application/services/invoice_ledger_poster.go`, `ledger_service.go`, `ledger_projector.go`.
- Settlement: `payment_correlation_service.go`, `invoice_payment_service.go`; allocations + credit in `financial/domain`.
- Feeder exclusivity: `rental/domain/billing_mode.go`, `financial/domain/billing_mode.go`.
- Reconciliation: `financial/application/services/invoice_ledger_reconciliation_service.go`.
- Customizations: `internal/shared/customizations`, `internal/shared/feecalc` (assembly engine, to grow), `internal/shared/numbering`.
- Legacy: import path (`LegacyInvoiceImportService`, Profile 2, shipped); projection backfill (Profile 1, planned).

**For live status, design detail, and file:line grounding**, see `docs/BACKLOG.md §A`, `docs/implementation/agency/financial/invoice/go-forward-readiness.md`, and the proposal set in `docs/proposals/agency/financial/invoice/`.
</content>
