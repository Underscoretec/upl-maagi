# Prospect-to-Renter — Architecture

**Status:** Code-grounded AS-IS review + gap log (2026-11-11). The **target architecture** has moved to [`docs/architecture/prospect-to-renter-onboarding-architecture.md`](../../../../architecture/prospect-to-renter-onboarding-architecture.md) (decisions confirmed); this proposal is now its **AS-IS / migration companion** — what exists today, where the docs are stale, and the gaps to close. Open decisions in [§9](#9-gaps-and-open-decisions) are **resolved** (answers folded into the architecture doc).
**Scope:** The end-to-end journey that turns an inbound enquiry into an active renter on an active, invoiced lease — the state machine, the entities it creates and *when*, and how it must align with the invoice-first billing model so the **first invoice is a first-class citizen**.
**Grounding:** AS-IS statements are traced to code (file:line). Where a companion proposal disagrees with the code, **the code wins** and the staleness is flagged — several proposal docs have drifted on exactly these points.
**Companion docs:**
- [`prospect-onboarding-workflow-revised.md`](./prospect-onboarding-workflow-revised.md) — the *business* workflow (stages, documents, notifications). **Stale on the financial mechanics** (see [§3.5](#35-where-the-companion-docs-are-stale)); this doc is the technical counterpart it lacked.
- [`../../../../architecture/invoice-first-architecture.md`](../../../../architecture/invoice-first-architecture.md) — the authoritative billing model this flow must follow.
- [`../../home-and-leasing/lease-activation-flow-design.md`](../../home-and-leasing/lease-activation-flow-design.md) — the canonical lease lifecycle (Draft → Sign → Initial Payment → Activate). **Partly implemented** (first-invoice-at-sign landed; the prospect flow does not drive activation — see [§3.3](#33-where-the-renter-the-lease-and-the-first-invoice-come-into-existence)).

---

## Revision History

| Date | Change |
|------|--------|
| 2026-11-11 | Initial draft. Code-traced AS-IS (two independent read-only investigations + live KCRA inspection), the invoice-first alignment, the target model, and the UI-simplification principle. First invoice promoted to a first-class citizen. Stale proposal-doc claims flagged against the implementation. |

---

## Table of Contents

1. [Purpose and Thesis](#1-purpose-and-thesis)
2. [The Three Separated Concerns](#2-the-three-separated-concerns)
3. [AS-IS: What Is Actually Implemented](#3-as-is-what-is-actually-implemented)
4. [The Core Architectural Gap](#4-the-core-architectural-gap)
5. [Invoice-First Alignment](#5-invoice-first-alignment)
6. [Target Architecture](#6-target-architecture)
7. [The UI Model — Many Steps, Few Decisions](#7-the-ui-model--many-steps-few-decisions)
8. [Workflow Configuration](#8-workflow-configuration)
9. [Gaps and Open Decisions](#9-gaps-and-open-decisions)
10. [References](#10-references)

---

## 1. Purpose and Thesis

A prospect becomes a renter by **moving a lease from Draft to Active and collecting the first obligation against it**. Everything else in the journey — visits, vetting, owner approval, inspection, key handover — is operational context around that financial spine.

**The thesis, in one line:**

> The prospect-to-renter workflow is a *presentation and orchestration layer* over the canonical **lease-activation** lifecycle; the **first invoice** is the obligation that gates activation; and "convert to renter" should be the **completion of lease activation** — the renter promoted from *Upcoming* to *Active* when `rental.lease.activated` fires — not a late, all-at-once creation of the lease's financial reality.

Two consequences follow, and both are violated today:

1. **The first invoice must be a real `financial.invoices` row** composed by the invoice-first engine, materialized **before** payment is collected, so it can be **settled** via invoice-settlement.
2. **There is one lease lifecycle.** The prospect flow must *drive* it (sign → initial payment → **activate**), not run a parallel copy that signs the lease but never activates it.

---

## 2. The Three Separated Concerns

Most of the current confusion comes from conflating three distinct things. The architecture keeps them separate:

| Concern | What it is | Owner | Lifecycle artefact |
|---|---|---|---|
| **Workflow stage** | Where the prospect is in the operational journey (`visiting`, `approved`, `lease_created`, `renter`, …) | `rental` (prospect aggregate) | prospect `status` + `status_history` |
| **Document** | A *rendered artefact* for humans — a proforma, a receipt, a lease agreement PDF, a vetting report | `documents` module | a `documents` row (`document_type`, `document_number`) |
| **Financial obligation** | The *settleable* money record — the first invoice, allocations, the ledger | `financial` module | `financial.invoices` + `payment_allocations` + ledger |

A **proforma** is a *document* (`document_type = proposal_invoice`, produced by `ProformaAssembler` from **prospect** data — budget-derived, CIV fee defaults hard-coded): regenerable, ledger-neutral, informational — a quote. The **first invoice** is a *financial obligation* (`financial.invoices`, `invoice_type = rental, billing_role = first`): composed from resolved config, immutable once issued, posts the ledger, and is what a payment settles. Different subsystems, different stages — they must not be conflated. See [invoice-first §5.2](../../../../architecture/invoice-first-architecture.md).

> The current UI blurs this: the prospect "Record Payment" modal reads a *document* ("Invoices (1)") and a *fabricated* amount, with no `financial.invoices` row behind it. That is the root of the payment failure in [§4](#4-the-core-architectural-gap).

---

## 3. AS-IS: What Is Actually Implemented

> **Grounding.** Code-traced (file:line below) and cross-checked against a live KCRA prospect mid-flow (status `lease_created`, lease `a2511391`, `billing_mode=invoice`): `financial.invoices` for that lease = **0 rows**; `rental.renters` = **0 rows**; one `documents` row (an `INV-…` PDF).

### 3.1 Two independent allow-lists

A transition must pass **both** gates:
- the platform **workflow definition** — `configs/reference/workflow_definitions.json:187-295` (`prospect_to_renter`): stages, order, per-stage `document_outputs`, transitions; and
- the domain **state machine** `ProspectStatus.CanTransitionTo` — `prospect.go:136-214`, which additionally allows shortcuts (`approved → renter`, `payment_received → renter`) past the delivery stages.

Stage document outputs ship **disabled by default**, except `receipt` on `payment_received`; **no template is pinned** at the platform level. KCRA appears to generate a proforma and an invoice document only because it has **tenant overrides** enabling `proposal_invoice` on `approved` and `invoice` on `lease_created`.

### 3.2 What each transition actually does

| Action → target | Status change | Entities created / mutated | Events | Documents (default) | file:line |
|---|---|---|---|---|---|
| `submit_application` → `applicant` | + application fields, `ApplicationSubmittedAt` | prospect row only | `ApplicationSubmittedEvent` | — | `prospect_service.go:367`; `prospect.go:525` |
| `start_vetting` → `in_vetting` | `VettingStartedAt` | prospect row; vetting workflow row created by the **async** handler of `ApplicationSubmittedEvent` | — | — | `prospect.go:594`; dispatch `prospect_service.go:793` |
| `approve` → `approved` | `ApprovedAt` | prospect row only | `ProspectApprovedEvent` | sync `GenerateStageDocuments("approved", prospect:<id>)` — `proposal_invoice` **disabled by default → nothing** | `prospect_service.go:416,439-447` |
| `create_lease` → `lease_created` | sets `prospect.LeaseID`, `LeaseCreatedAt` | **`rental.leases` DRAFT** via `createDraftLeaseForProspect`→`LeaseService.CreateLease`; `RenterID=nil`, `billing_mode=invoice`, **rent = budget max, deposit = 2×rent**. **No invoice, no renter, no payment row.** | `LeaseCreatedForProspectEvent` | sync gen for `lease_created` — all 3 outputs disabled by default → nothing | `prospect_service.go:842-987`; `lease_crud.go:160-390` |
| `record_payment` → `payment_received` | `PaymentReceivedAt` | **prospect row only — a status flip, nothing financial** | `PaymentReceivedForProspectEvent` | `receipt` output has **no wired trigger** → never fires | `prospect_service.go:849-855,888-889` |
| `convert_to_renter` → `renter` | sets `prospect.RenterProfileID`, `ConvertedToRenterAt` | **`rental.renters` (status Upcoming)**; **`LinkRenter` signs the draft lease (draft→pending)**, which **materializes the first settleable `financial.invoices` row** | `RenterActivatedEvent` | — | `prospect_service.go:480,508-557`; `LinkRenter` `lease_lifecycle.go:23-61` |

### 3.3 Where the renter, the lease, and the first invoice come into existence

- **Draft lease** (`rental.leases`, `billing_mode=invoice`): at **`create_lease`** (`lease_crud.go:188-192` sets invoice-mode because the flag defaults ON). Rent = **budget max**, deposit = **2×rent** — placeholder economics, not resolved lease terms. No renter, no invoice, no payment row.
- **Renter profile** (`rental.renters`, status **Upcoming**): at **`convert_to_renter`** (`prospect_service.go:508-525`).
- **First settleable `financial.invoices` row**: at **`convert_to_renter`** too — inside `LinkRenter`, which signs the draft lease and fires `triggerFirstInvoiceOnSign → FirstInvoiceOnSign.OnLeaseSigned → FirstInvoiceGenerator.Generate` (`lease_lifecycle.go:37-58`; `first_invoice_generator.go:146-198`). This invoice **is** composed correctly (L0→L3; deposit + prepaid + fees) and is idempotent on `(lease_id, first, period_start)`.
- **Lease activation** (`rental.lease.activated` → renter **Active**, unit occupancy, portal invite): **never happens in the prospect flow.** `LinkRenter` deliberately stops at "ready to activate" — activation is a separate `ActivateLease` call the prospect flow does not make. **After convert, the renter is Upcoming and the lease pending, indefinitely.**

### 3.4 The `record_payment` step and the observed failure

The `record_payment` transition is a **pure status flip** (`lease_created → payment_received`) that creates nothing financial — and it sits **before** `convert_to_renter` in the stage order, i.e. **before the first invoice exists**. Meanwhile the FE "Record Payment" modal opens the leases `RecordPaymentModal` in ad-hoc mode (`id:''`, **no `invoice_id`, no `client_id`**, amount = `budget.max × 5.1 + 5000`) and POSTs a legacy `rent_payments` write, which the backend correctly rejects:

- `payment_lifecycle.go:35-37` → `ErrRentPaymentsDeprecatedForInvoiceMode` → `payment_handler.go:116-120` → **409 `RENT_PAYMENTS_DEPRECATED_FOR_INVOICE_MODE`**: *"This lease is invoice-mode; rent_payments writes are deprecated. Use POST /api/v1/payments/invoice-settlement instead."*

Invoice-settlement cannot run either: it needs a `client_id` (renter profile id) and ideally an `invoice_id`, and **at this stage neither exists** — the renter and the invoice are not created until `convert_to_renter`, which is *after* this step. **There is genuinely nothing to settle.**

### 3.5 Where the companion docs are stale

The user's caution is borne out — cross-checking against code:

| Claim in a proposal doc | Reality in code |
|---|---|
| *"Lease & proforma invoice generated upon approval"* / *"lease + invoice created upon approval"* (`prospect-onboarding-workflow-revised.md` §Summary, Phase 5) | At `approve`: **nothing** is created (proforma output disabled by default). The **draft lease** is created at `create_lease`; the **financial invoice** only at `convert_to_renter`. |
| *"`lease_created` → Lease and proforma invoice generated. Awaiting payment."* (same doc, state table) | Draft lease yes; **proforma/invoice disabled by default**; no settleable invoice; the "payment" step has nothing to pay. |
| *"Payment confirmed. Statement sent."* (`payment_received`) | `record_payment` is a status flip; **no financial record, no statement wired.** |
| lease-activation design: *"renter born Upcoming, promoted Active on `lease.activated`"*; *"first invoice pre-activation"* | **First-invoice-at-sign and renter-Upcoming ARE implemented.** But the **prospect flow never calls activate**, so the promotion to Active never happens via this path. |

---

## 4. The Core Architectural Gap

```
AS-IS ordering (inverted):

approved ─▶ lease_created ─▶ [record_payment] ─▶ payment_received ─▶ … ─▶ convert_to_renter
            draft lease,         status flip,        status flip         renter (Upcoming)
            invoice-mode,        ✗ FE rent_payments                      + lease SIGNED (pending)
            budget-derived,      write → 409;                            + FIRST INVOICE created HERE
            NO invoice,          nothing to settle                      ✗ lease NEVER activated
            NO renter                                                   ✗ renter stays Upcoming
```

Three things are wrong with the ordering:

1. **The settleable invoice is born at the *last* step** (`convert_to_renter`/sign), but payment is meant to be collected at `record_payment`, **earlier**. The obligation doesn't exist when the operator is asked to collect it.
2. **The lease is signed but never activated.** `convert_to_renter` conflates renter-creation + lease-sign + first-invoice generation, then stops. No `rental.lease.activated` ever fires from this path, so the renter is permanently **Upcoming**, the unit is not marked occupied, and no portal invite goes out.
3. **The economics are placeholder, twice.** The draft lease uses `budget.max`/`2×rent`; the FE payment modal guesses `×5.1`. Only the sign-time first invoice is composed correctly — and it appears too late for the operator to act on.

The invoice-first spine (compose → settle → activate) and the renter promotion both hinge on **activation**, and activation never happens inside the prospect flow.

---

## 5. Invoice-First Alignment

The billing model is authoritative and must not be re-implemented inside the prospect flow. From [invoice-first-architecture.md](../../../../architecture/invoice-first-architecture.md) and the code trace:

- **First invoice = `invoice_type=rental, billing_role=first`** — one Invoice shape, composed by the assembly engine; not a document, not a subclass.
- Materialized by **`FirstInvoiceGenerator.Generate`**, triggered **at lease SIGN** (`triggerFirstInvoiceOnSign`; a redundant idempotent `rental.lease.activated` handler is also wired). Flag-gated by `financial.invoice_generation_enabled` (default ON; prod may override OFF → schedule-mode).
- Composed from the **L0→L3** resolution — platform default → country pack → tenant lease-defaults → per-lease override — of the payment profile (deposit months, prepaid months, fee codes) + fee catalog. Lines: prepaid rent, security deposit, each catalog fee; total = Σ lines. `period_start = due_date = lease.StartDate`.
- Persisted issued `draft→sent`, idempotent on `(lease_id, first, period_start)`, emitting `invoice.created` → ledger poster (Dr renter AR / Cr owner / Cr agency) + PDF renderer.
- **`client_id` = renter profile id** (`rental.renters.id`) — a soft reference, exists before any portal login.
- **Settlement** = `POST /api/v1/payments/invoice-settlement` (`client_id` required, `invoice_id` optional, amount, method) → `InvoicePaymentService` → `PaymentCorrelationService`: payment + allocation + ledger legs **synchronously** in one tx. `invoice_id` set → settles that invoice; nil → client-FIFO.
- **Feeder exclusivity**: `billing_mode = schedule | invoice`, set once at creation; exactly one feeder posts. Invoice-mode rejects `rent_payments` writes (the 409 above).

The lease-activation design confirms the pre-activation posture (**implemented**): first invoice at sign, renter born Upcoming. The missing half is driving **activation** from the prospect flow.

---

## 6. Target Architecture

> **Authoritative target is the [architecture doc](../../../../architecture/prospect-to-renter-onboarding-architecture.md).** It refines the sketch below per the confirmed decisions — in particular the **first invoice is created *with the lease* at `create_lease`** (not at `sign`), and **signature + payment both gate activation**. The sketch here is kept for AS-IS→target contrast.

**Drive the one lease lifecycle; don't fork it.** The post-approval prospect stages become a *view* over the lease's own sub-states (`ready_for_signature → awaiting_initial_payment → ready_to_activate → active`), and the prospect flow invokes the lease's `sign` / record-initial-payment / **`activate`** actions.

### 6.1 Target ordering

```
approved
  └─▶ create_lease
        • rental.leases (billing_mode=invoice, Draft) — real terms, not budget-derived
        • renter profile — status "Upcoming"  (client_id now exists)
        • proforma DOCUMENT (quote) + lease agreement PDF (unsigned)
  └─▶ sign                 (lease draft→pending)
        • materialize FIRST INVOICE (financial.invoices, billing_role=first, L0→L3)   ← first-class, pre-activation
  └─▶ record_payment       → POST /payments/invoice-settlement (client_id + invoice_id)  ← settles the real invoice
  └─▶ activate             (gated: first invoice paid/overpaid + signed)
        • rental.lease.activated → renter Upcoming→Active, unit occupancy, portal invite, receipt
  └─▶ (optional) pre_delivery → delivering → keys_handed_over
  └─▶ renter   (terminal — the prospect record closes out; the renter is the live entity)
```

### 6.2 Where the renter and invoice are born — today vs target

| Entity | Today | Target |
|---|---|---|
| `rental.leases` (Draft, invoice-mode) | `create_lease` (budget-derived) | `create_lease` (resolved terms) |
| Renter profile (`rental.renters`, Upcoming) | `convert_to_renter` | **`create_lease`** (so `client_id` exists for the invoice + settlement) |
| First `financial.invoices` row | `convert_to_renter` (at sign) | **at `sign`**, before payment is collected |
| Payment settled against the invoice | — (step fails) | **`record_payment`** via invoice-settlement |
| Lease activated / renter → Active | **never** | **`activate`** (gated on first invoice paid) |
| Meaning of `convert_to_renter` | creates renter + signs lease + makes invoice, no activation | **completion of activation** (renter already exists; this finalizes), or merged into `activate` |

### 6.3 Target sequence (happy path)

```mermaid
sequenceDiagram
  autonumber
  participant OP as Agency operator
  participant PR as rental (prospect + lease)
  participant REN as rental (renter profile)
  participant FIN as financial (invoice-first)
  participant SET as invoice-settlement
  OP->>PR: approve
  PR-->>OP: proforma DOCUMENT (quote)
  OP->>PR: create_lease
  PR->>PR: lease (Draft, invoice-mode) + agreement PDF
  PR->>REN: renter profile — Upcoming (client_id)
  OP->>PR: sign
  PR->>FIN: materialize first invoice (billing_role=first, L0..L3)
  FIN-->>OP: first invoice (settleable)
  OP->>SET: record payment (client_id + invoice_id)
  SET->>FIN: payment + allocation + ledger legs
  OP->>PR: activate (gated on first invoice paid)
  PR->>REN: rental.lease.activated → renter Active, occupancy, portal invite
```

---

## 7. The UI Model — Many Steps, Few Decisions

Internally the flow has many steps; the operator must not face all of them. **Collapse the internal lifecycle into a few operator-facing milestones, each with one clear primary action.**

- **One decision per screen.** The prospect detail shows the *current* milestone and its single primary CTA (e.g. "Record payment", "Activate lease"), not every possible transition as a button.
- **Milestones, not engine states.** Surface ~5 milestones — *Visit → Apply → Approve → Lease & payment → Handover* — and fold `sign` / first-invoice / settlement / `activate` into one guided **"Lease & payment"** step (reuse the `LeaseActivationPanel` stepper), instead of exposing `lease_created`, `payment_received`, `activate` as separate buttons.
- **Documents are shown, not configured, here.** The per-stage document/template *mapping* lives in Configuration ▸ Workflows ([§8](#8-workflow-configuration)); the prospect screen just lists what was produced.
- **Optional stages stay out of the way.** Agency-disabled stages never appear as steps for that tenant.

This keeps the rich internal model intact while the operator sees a short, legible path.

---

## 8. Workflow Configuration

Which stages apply and which documents each stage generates are tenant-configurable, resolved from the platform definition plus tenant overrides:

- **Platform definition (L0)** — `StageConfig` per stage incl. `DocumentOutputs` (type, template, enabled, auto_send). Runtime source is the GLOBAL table **`tenant.workflow_definitions`** (no RLS, platform-level), read via sqlc/pgx (`postgres_workflow_definition_repository.go`); **seeded** at startup from `configs/reference/workflow_definitions.json` by `internal/infrastructure/seed/workflow_definitions.go` (idempotent upsert) — *the JSON is the seed, not the runtime source*. All outputs disabled by default except `receipt`/`payment_received`.
- **Tenant overrides** — `TenantWorkflowOverrides{ EnabledStages, DocumentOutputOverrides }`, overlaid by `ResolveWorkflow`.
- **UI** — Configuration ▸ Workflows (`ConfigWorkflowsPanel.vue`): stage toggles **and** a per-stage "Generated documents" editor (enable, template, auto-send), saved on the single `PUT /settings/workflows/:type/overrides` endpoint; the backend preserves document outputs when a request omits them.
- **Auto-generation** — on a transition, the stage's **enabled** outputs are generated **synchronously** (`GenerateStageDocuments`, wired for `approved` and `lease_created` only), against `entity_type=prospect`. This is the *document* pipeline — **not** the financial-invoice pipeline (§2, §5). The `lease_created` "invoice" output is a prospect-scoped PDF off budget data, **not** a `financial.invoices` row.

---

## 9. Gaps and Open Decisions

**All decisions below are RESOLVED** (2026-11-11) and encoded in the [architecture doc](../../../../architecture/prospect-to-renter-onboarding-architecture.md) — notably: the lease, the first invoice, and the renter (*Upcoming*) are created **together at `create_lease`**; **signature and first-invoice payment both gate activation**; a **formal first-invoice document** is rendered from the actual invoice at signature; template pins resolve to a **sensible default**; the flow is **mode-agnostic**. This section now reads as the **implementation checklist** to close the AS-IS → target gap.

1. **Drive activation from the prospect flow (the central gap).** Today the lease is signed but never activated → renter stuck *Upcoming*, lease *pending*, no occupancy/portal invite. *Decision: make `activate` part of the post-approval spine (recommended), gated on first-invoice-paid.*
2. **Create the renter at `create_lease` (Upcoming), not `convert_to_renter`.** So `client_id` exists for the first invoice and settlement. *Confirm, and redefine `convert_to_renter` as activation-completion (or merge it into `activate`).*
3. **First invoice before payment.** The sign-time first invoice must exist (and be visible) *before* `record_payment`. *Confirm the sequence: `create_lease → sign (invoice) → record_payment (settle) → activate`.*
4. **Replace placeholder economics.** Draft lease uses `budget.max`/`2×rent`; FE modal guesses `×5.1`. Use resolved lease terms + the composed first invoice. *Confirm where lease terms are captured (a lease form at `create_lease`).*
5. **Record-payment wiring (FE).** `ProspectDetailView` must pass `invoice_id` + `client_id` to `RecordPaymentModal` (reuse `LeaseActivationPanel`'s initial-obligation flow) so it routes to invoice-settlement with the real amount. Drop the `×5.1` prefill.
6. **Proforma vs first invoice (documents).** Keep the proforma *document* at `approved` (quote); stop emitting an "invoice" *document* at `lease_created` — or re-source it from the real `financial.invoices` row once it exists.
7. **Dangling template pins.** Several tenant doc-output overrides pin template ids absent from the catalog ("Pinned template (unavailable)"). *Data cleanup + default-resolution behaviour.*
8. **Schedule-mode parity.** Confirm the unified flow also works for `billing_mode=schedule` leases (first-payment `rent_payments` row), so the prospect flow is mode-agnostic.
9. **UI milestone set.** Confirm the ~5 operator-facing milestones and which internal steps fold into "Lease & payment" (§7).
10. **E2E / Bruno coverage.** Current smoke validates transitions only. Add coverage asserting the first `financial.invoices` row exists, is settled, and the lease is activated before `renter`.
11. **Doc hygiene.** Update `prospect-onboarding-workflow-revised.md` for the stale claims in [§3.5](#35-where-the-companion-docs-are-stale), or supersede it with this doc for the financial mechanics.

### 9.1 Phased migration (AS-IS → target)

Dependency-ordered, each phase independently shippable and live-verifiable. The design **reuses the existing lease lifecycle** (lease `sign`/`activate` PATCH actions, `invoice-settlement`, `FirstInvoiceGenerator`) rather than building prospect-specific money logic — so most phases are *re-ordering and wiring*, not new subsystems.

| Phase | Scope | Change | Verify |
|---|---|---|---|
| **0 — Guardrails** | docs + tests | Fix stale claims in the business doc; add an E2E (initially red) encoding the target invariants (first invoice exists → settled → lease activated → renter Active). | E2E names the target; business doc matches code. |
| **1 — Renter at `create_lease`** | backend | Create the renter profile **Upcoming** in `create_lease`; make `convert_to_renter` idempotent (don't recreate). | After `create_lease`: `rental.renters` row (Upcoming) exists; `client_id` available; convert doesn't duplicate. |
| **2 — First invoice at `create_lease` (DRAFT)** | backend | Compose the first invoice at `create_lease` as a **draft/proforma** (ledger-neutral, editable) from **resolved terms**, not `budget×…`; schedule-mode writes the `first_payment` row. **Issue it at `sign`** (freeze + post charge). Idempotent `(lease, first, period_start)`. Replace the hardcoded-CIV `ProformaAssembler` with the first-invoice composition (proforma = draft preview). | After `create_lease`: a **draft** `financial.invoices` (`billing_role=first`) with real economics and **no ledger effect**; after `sign`: issued + charge posted. |
| **3 — Settle at `record_payment`** | backend + FE | `record_payment` routes to `invoice-settlement` against the **issued** invoice; `ProspectDetailView` passes `invoice_id` + `client_id` to `RecordPaymentModal`; drop the `×5.1` prefill. | Recording the first payment settles the first invoice; no 409; amount is the real invoice total. |
| **4 — Sign + Activate in the spine** | backend + FE | Introduce explicit `sign` (lease Draft→pending) and `activate` (gated: signed **and** first invoice paid → `rental.lease.activated`) into the prospect flow, reusing the lease PATCH actions; `convert_to_renter` = activation-completion. | Renter → **Active**, lease active, unit occupied, portal invite sent, only after sign + payment. |
| **5 — Documents: formal invoice + lease agreement** | documents | At `sign`, render the **formal first-invoice document** from the issued invoice; keep the proforma as the earlier quote. **Fix the lease document**: align the orphan `lease_agreement` type to `lease` (or alias) and register a lease-agreement template whose tokens come from the lease form (seeded from a real agency contract). | Formal invoice references the real invoice id; a lease contract generates from the form at `create_lease` and attaches signed at `sign`. |
| **6 — UI milestones** | FE | Collapse to ~5 operator milestones; fold sign/invoice/settlement/activate into one guided **"Lease & payment"** step (reuse `LeaseActivationPanel`). | Operator sees one decision per screen; disabled stages hidden. |
| **7 — Defaults + parity + cleanup** | backend + data | Sensible default template resolution for dangling pins; data cleanup of stale pins; abandonment/cleanup path (close → cancel draft lease + draft invoice, archive Upcoming renter); confirm schedule-mode parity end-to-end. | Pickers never blank; abandoned onboarding leaves no trace; schedule-mode lease onboards identically. |

Sequencing notes: Phases **1–2** are the foundation (entity timing) and unblock everything; **3–4** fix the flow the operator hit; **5–7** complete and polish. Each phase holds behind the invoice-first flag posture (invoice-mode leases only get the new path; schedule-mode stays byte-identical until Phase 7 confirms parity).

---

## 10. References

- **Billing model (authoritative):** [`docs/architecture/invoice-first-architecture.md`](../../../../architecture/invoice-first-architecture.md).
- **Lease lifecycle:** [`docs/proposals/agency/home-and-leasing/lease-activation-flow-design.md`](../../home-and-leasing/lease-activation-flow-design.md) (partly implemented — see §3.5).
- **Business workflow:** [`prospect-onboarding-workflow-revised.md`](./prospect-onboarding-workflow-revised.md) (stale on financial mechanics).
- **First-invoice config ladder:** `docs/proposals/architecture/config-schema-consolidation/`.
- **Code — invoice-first:** `first_invoice_generator.go`, `first_invoice_on_activation.go`, `cmd/api/bootstrap/modules/first_invoice_wiring.go`; settlement `invoice_payment_service.go`, `payment_correlation_service.go`, `invoice_settlement_handler.go`; billing mode `rental/domain/billing_mode.go` (`lease_crud.go:188`); guard `payment_lifecycle.go:35-37` + `payment_handler.go:116`.
- **Code — prospect:** `prospect_service.go` (transitions, `createDraftLeaseForProspect` ~:905, `ConvertToRenter` :480), `prospect.go` (state machine :136, `ConvertToRenter` :662), `lease_lifecycle.go` (`LinkRenter` :23, sign trigger :37); workflow def `configs/reference/workflow_definitions.json:187-295`.
- **Code — docs pipeline:** `workflow_document_output_service.go` (`ProcessStageOutputs` :46), `stage_document_generator_adapter.go`, `proforma_assembler.go`.

---

**Document status:** Initial draft for iteration. The AS-IS is code-grounded; the target model and gaps are the substance to review and refine together.
