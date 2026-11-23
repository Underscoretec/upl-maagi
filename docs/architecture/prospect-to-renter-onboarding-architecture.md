# Prospect-to-Renter Onboarding — Architecture

**Status:** Working architecture reference for the **target** design. The confirmed decisions below are the durable structure; the AS-IS review, the gap list, and the migration sequencing live in the companion proposal (so this doc, like `invoice-first-architecture.md`, does not track status).
**Companion proposal:** [`docs/proposals/agency/portal/prospect-to-renter/prospect-to-renter-architecture.md`](../proposals/agency/portal/prospect-to-renter/prospect-to-renter-architecture.md) — code-grounded AS-IS, stale-doc flags, and the open-decision log this doc resolves.
**Related architecture:** [`invoice-first-architecture.md`](./invoice-first-architecture.md) (the billing spine this flow drives), [`workflow-engine-architecture.md`](./workflow-engine-architecture.md), [`rental-management-architecture.md`](./rental-management-architecture.md), [`unified-documents-module-architecture.md`](./unified-documents-module-architecture.md), [`customizations-resolver.md`](./customizations-resolver.md).
**Business workflow:** [`prospect-onboarding-workflow-revised.md`](../proposals/agency/portal/prospect-to-renter/prospect-onboarding-workflow-revised.md) (stages, documents, notifications — stale on financial mechanics).

---

## Revision History

| Date | Change |
|------|--------|
| 2026-11-11 | Initial architecture reference for the target design. Encodes the confirmed decisions: onboarding is an orchestration over the one lease lifecycle; lease + first invoice + renter (Upcoming) created together at `create_lease`; signature and first-invoice payment gate activation; a formal first-invoice document is rendered at signature; workflow definitions are L0 (`tenant.workflow_definitions`, seeded) with L2 tenant overrides. |

---

## Table of Contents

1. [Purpose and Thesis](#1-purpose-and-thesis)
2. [Context and Forces](#2-context-and-forces)
3. [Architectural Principles](#3-architectural-principles)
4. [System Structure](#4-system-structure)
5. [Domain Model](#5-domain-model)
6. [The Onboarding Spine](#6-the-onboarding-spine)
7. [Key Design Decisions](#7-key-design-decisions)
8. [Documents and the Invoice Lifecycle](#8-documents-and-the-invoice-lifecycle)
9. [Configuration](#9-configuration)
10. [Invariants and Contracts](#10-invariants-and-contracts)
11. [End-to-End: Events and Sequence](#11-end-to-end-events-and-sequence)
12. [The UI Model](#12-the-ui-model)
13. [Quality Attributes, Glossary, Entry Points](#13-quality-attributes-glossary-entry-points)

---

## 1. Purpose and Thesis

Onboarding turns an inbound enquiry into an **active renter on an active, invoiced lease**. The operational journey (visit, vetting, owner approval, inspection, handover) wraps a financial spine: **sign a lease, bill the first obligation, collect it, activate.**

**The architectural thesis, in one line:**

> The prospect-to-renter workflow is an **orchestration and presentation layer over the one lease-activation lifecycle**; the **first invoice is the obligation that, together with the signature, gates activation**; and "convert to renter" is the **completion of activation** (the renter, created *Upcoming* when the lease is created, is promoted to *Active* on `rental.lease.activated`) — not a late, all-at-once creation of the lease's financial reality.

Everything below follows: the lease, its first invoice, and the renter are born **together and early** (so a `client_id` and a settleable obligation exist before anyone is asked to pay); the first invoice is the invoice-first `billing_role=first` artefact (so one billing model serves every jurisdiction and mode); and the renter's three documents — proforma, invoice, formal invoice — are distinct artefacts at distinct stages (so a quote is never mistaken for a legal obligation).

---

## 2. Context and Forces

- **There is exactly one lease lifecycle.** `Lease.ComputeSubState` already models `ready_for_signature → awaiting_initial_payment → ready_to_activate → active`, with canonical `sign` / `activate` actions and a `409 LEASE_FIRST_PAYMENT_NOT_COLLECTED` activation gate. The onboarding flow must **drive** it, not fork a parallel copy (the AS-IS forks it and never activates — see the proposal).
- **The billing model is authoritative and must not be re-implemented.** The first invoice is an invoice-first `financial.invoices` row (`billing_role=first`), composed by the assembly engine from L0→L3 config and settled via the allocation ledger. Onboarding consumes it; it does not compute its own economics.
- **A `client_id` is needed early.** Settlement and the ledger key on the renter **profile** id (`rental.renters.id`). If the renter is not created until the end, there is nothing to bill or settle against mid-flow — the exact AS-IS defect.
- **Variation is heavy and per-tenant.** Which stages apply, which documents each stage emits, and which template each uses are agency-configurable; the model must absorb that without per-tenant code.
- **The operator must not see the machine.** The internal lifecycle has many steps; the UI must present a few milestones with one decision each.
- **Two billing modes coexist.** `billing_mode ∈ {schedule, invoice}` (feeder exclusivity). The onboarding spine must be **mode-agnostic**: the same milestones, with the initial obligation being a first invoice (invoice-mode) or a `first_payment` `rent_payments` row (schedule-mode).

---

## 3. Architectural Principles

1. **One lifecycle, driven not duplicated.** Onboarding invokes the lease's `sign` / `activate` and the invoice-first settlement path; it owns orchestration and presentation, not a second state machine.
2. **Born together, born early.** Lease, first invoice, and renter (*Upcoming*) are created in one step (`create_lease`), so a `client_id` and a settleable obligation exist before collection.
3. **The first invoice is a first-class financial obligation** — `invoice_type=rental, billing_role=first`, not a document and not a fabricated amount.
4. **Signature and payment gate activation; activation is the single promotion point.** `rental.lease.activated` is the one event that makes a renter *Active*, marks occupancy, and sends the portal invite.
5. **Three distinct renter artefacts.** Proforma (quote) → first invoice (obligation) → formal invoice document (rendered from the obligation at signature). Never collapsed.
6. **Config is data, resolved in layers.** Workflow shape is L0 platform definition + L2 tenant overrides; invoice economics are L0→L3. Adding a stage, a document, or a jurisdiction is a config change, not code.
7. **Mode-agnostic onboarding.** The milestones are identical for `invoice` and `schedule` leases; only the initial-obligation artefact differs.
8. **Few decisions in the UI.** Collapse internal steps into ~5 operator milestones; one primary action per screen.

---

## 4. System Structure

### 4.1 Module ownership

| Concern | Owner module | Artefact |
|---|---|---|
| Prospect journey + lease aggregate + lease lifecycle | **`rental`** | prospect `status`; `rental.leases` (+ `ComputeSubState`); `rental.renters` |
| First invoice, settlement, allocations, ledger | **`financial`** | `financial.invoices` (`billing_role=first`), `payment_allocations`, ledger |
| Composition inputs (country pack, payment profile, fee catalog) | **customizations resolver** (`internal/shared/customizations`, `feecalc`, `numbering`) | L0→L3 resolved rule set |
| Document rendering (proforma, formal invoice, lease PDF, receipt, vetting report) | **`documents`** | `documents` rows |
| Workflow definition + tenant overrides | **`shared` config** | `tenant.workflow_definitions` (L0) + `TenantWorkflowOverrides` (L2) |

`rental` orchestrates; `financial` owns the money; neither re-implements the other. The first invoice is produced by the invoice-first engine (`FirstInvoiceGenerator`) and consumed by onboarding through events and the settlement API.

### 4.2 The spine the flow drives

```mermaid
flowchart LR
  subgraph prospect["rental — prospect orchestration"]
    APPROVE["approve"] --> CREATE["create_lease"]
    CREATE --> SIGN["sign"]
    SIGN --> PAY["record_payment"]
    PAY --> ACT["activate"]
  end
  subgraph lease["rental — lease lifecycle (one machine)"]
    DRAFT["Draft"] --> PENDING["pending (signed)"]
    PENDING --> ACTIVE["active"]
  end
  subgraph fin["financial — invoice-first"]
    FI["first invoice (billing_role=first)"]
    SETTLE["invoice-settlement"]
  end
  CREATE -. "lease + renter(Upcoming) + first invoice" .-> DRAFT
  CREATE --> FI
  SIGN --> PENDING
  PAY --> SETTLE
  SETTLE --> FI
  ACT -. "gate: signed AND first invoice paid" .-> ACTIVE
  ACTIVE -- "rental.lease.activated" --> PROMOTE["renter Upcoming→Active, occupancy, portal invite"]
```

---

## 5. Domain Model

### 5.1 The three correlated entities

- **Prospect** (`rental`, prospect aggregate) — the operational journey; `status` + `status_history`. Holds `LeaseID` and `RenterProfileID` once those exist.
- **Lease** (`rental.leases`) — created `Draft`, `billing_mode` resolved from the flag; carries the computed sub-state (`ready_for_signature → awaiting_initial_payment → ready_to_activate → active`).
- **Renter profile** (`rental.renters`) — created **Upcoming** with the lease; its id is the **`client_id`** on the first invoice and the ledger. Promoted **Active** on `rental.lease.activated`.

### 5.2 The initial obligation (mode-agnostic)

| Mode | Initial obligation artefact | Settled via | Gate reads |
|---|---|---|---|
| `invoice` | `financial.invoices`, `billing_role=first` (deposit + prepaid + fees, composed L0→L3) | `POST /payments/invoice-settlement` (`client_id` + `invoice_id`) | `FirstInvoiceStatusReader.FirstInvoiceSettled` |
| `schedule` | `rent_payments` row `payment_kind=first_payment` | legacy record-payment path | first-payment row `paid`/`overpaid` |

Onboarding treats both as "the initial obligation": create it with the lease, show its breakdown, collect it, gate activation on it.

### 5.3 Prospect and renter coexist — distinct records, 1:1 linked (Q3)

The prospect and the renter are **different records with different lifecycles**, linked 1:1 once a lease exists:

- The **prospect** is the *acquisition journey* (how this tenancy was won) — source, visits, vetting, approval, status history. It is never deleted; at terminal `renter` it becomes the historical audit trail.
- The **renter** is the *tenancy entity* (the party on the lease, the `client_id` for billing). Created **Upcoming** at `create_lease`, it appears in the Renters list flagged *Upcoming* (not yet Active), editable from prospect data until it goes Active.
- `prospect.RenterProfileID` is set at `create_lease` (not at convert); `renter → prospect` is traceable both ways.
- One converted prospect yields **one** renter + lease (even if the prospect expressed interest in several properties — the chosen unit wins). `convert_to_renter` no longer *creates* the renter; it marks the prospect journey complete against the already-live renter.

So after onboarding there are two linked records: a closed prospect (history) and a live renter (tenancy). Abandonment (§8.4) leaves a closed prospect and an archived Upcoming renter.

---

## 6. The Onboarding Spine

The confirmed target sequence. Each arrow is an operator action that drives the lease lifecycle and the invoice-first engine.

```
approve
  • proforma DOCUMENT emitted (the quote) — editable, ledger-neutral

create_lease           (lease + obligation + renter, together)
  • rental.leases (Draft) with REAL terms, pre-filled from the proforma (streamlined — not re-entered, not budget-derived)
  • renter profile — status "Upcoming"  ⇒ client_id now exists
  • FIRST INVOICE as DRAFT/proforma (financial.invoices, billing_role=first), composed L0→L3 — editable, LEDGER-NEUTRAL   [invoice-mode]
      — or a first_payment rent_payments row                                                                            [schedule-mode]
  • lease agreement document (unsigned) generated from the lease form against the `lease` template

  (operator may adjust terms / the draft invoice here — still a proforma)

sign                   (gate input #1)
  • capture signature → lease Draft→pending
  • ISSUE the first invoice (freeze snapshot, POST ledger charge) and render the FORMAL first-invoice DOCUMENT
  • attach the signed lease agreement

record_payment         (gate input #2)
  • settle the first invoice: POST /payments/invoice-settlement (client_id + invoice_id)

activate               (GATED: signed AND first invoice paid/overpaid)
  • rental.lease.activated → renter Upcoming→Active, unit occupancy, portal invite, receipt

(optional) pre_delivery → delivering → keys_handed_over

convert_to_renter = completion of activation (renter already exists; finalize/close the prospect record)
```

Key shifts from AS-IS (detail in the proposal):
- The first invoice moves from **sign-time** to **`create_lease`** — created *with* the lease, so it can be reviewed/edited before signature.
- The renter moves from **convert-time** to **`create_lease`** (born *Upcoming*).
- **Activation** is introduced into the flow and **gated on signature + payment**; it is the sole promotion to *Active*.
- `convert_to_renter` stops creating things; it **completes** an already-activated lease.

### 6.4 One form, two artefacts — the lockstep mechanism

The contract and the first invoice stay consistent **because neither is entered directly** — both are **derived from the lease**:

```
create_lease form  (rent, charges, deposit months, prepaid months, dates, usage,
                    registration track, special conditions)
        |  writes
        v
   rental.leases  +  resolved settings (L3 overrides)
        |- FirstInvoiceGenerator(lease, L0..L3)   -> first invoice lines (deposit, prepaid, fees)
        \- LeaseAgreementAssembler(lease, L0..L3)  -> contract document (data.fees.* = same catalog)
```

- **The lease is the single source of terms.** The form writes the lease; the invoice is **composed from the lease** (deposit months × rent, prepaid × rent, fee codes → amounts), never typed independently — so there is no second "amount" to drift.
- **Contract and invoice share one resolved rule set.** The contract's registration/honoraires clauses (`data.fees.registrationRate`, `data.fees.agencyRate`) and the invoice's fee lines both resolve from the **same L1 country pack / fee catalog**. The form captures the **registration track** (CIV `enregistrement` vs `legalisation`) — one knob — not the rates; the rates come from the pack.
- **Regenerate until sign, freeze together.** While the invoice is draft (pre-sign), editing any lease term **re-composes the draft invoice and re-renders the contract** (both regenerable). At `sign` they freeze together: the invoice is issued, the contract signed. Divergence is structurally impossible — one input set, two renderings, frozen at one moment.

### 6.5 Grandfathered and migration cases

The new ordering applies to **prospects entering `create_lease` after cutover**; existing data is not retro-fitted:

- **Imported / already-active renters** — never pass through onboarding; their first invoice is historical (legacy import Profile 2, or projection Profile 1). Untouched.
- **In-flight prospects at cutover** — complete on the path they started (old ordering); only new prospects get the new ordering.
- **Grandfathered leases** (imported, legacy, or first payment already collected historically) — activate via the direct **`LinkRenterAndActivate`** path, which **bypasses the sign / first-invoice-paid gate** (the gate's explicit "unless grandfathered" clause), and **keep their `billing_mode`** — a schedule-mode legacy lease stays schedule-mode (feeder exclusivity), never given an invoice-first first invoice.
- **Idempotency is the backstop** — the first-invoice identity `(lease_id, billing_role=first, period_start)` means a grandfathered lease that already carries a first invoice can never get a duplicate from any onboarding trigger.

So grandfathering is handled by **not forcing existing leases through the new gate** — keyed off the grandfathered flag and billing-mode, with idempotency underneath.

---

## 7. Key Design Decisions

Decision records — the durable "why," with alternatives.

### D1 — Orchestrate the one lease lifecycle; do not fork it
**Decision:** onboarding invokes the lease's canonical `sign` / `activate` actions and the invoice-first settlement path; the post-approval prospect stages are a *view* over the lease sub-states.
**Alternatives:** the AS-IS parallel prospect state machine that signs but never activates.
**Why:** a forked lifecycle drifts (it already has — renter stuck *Upcoming*, lease *pending*). One machine means one gate, one activation event, one promotion.

### D2 — Lease, first invoice, and renter (Upcoming) are created together at `create_lease`
**Decision:** one step materializes the Draft lease, the `billing_role=first` invoice (or first-payment row), and the *Upcoming* renter profile.
**Alternatives:** AS-IS — draft lease at `create_lease`, invoice + renter deferred to `convert_to_renter` (after the payment step that needs them).
**Why:** settlement and the ledger key on `client_id` (= renter profile id); the obligation must exist before collection. Creating them together removes the ordering inversion at its root.

### D3 — The first invoice is the invoice-first `billing_role=first` obligation
**Decision:** reuse `FirstInvoiceGenerator` + the L0→L3 composition; settle via `invoice-settlement`; never fabricate an amount.
**Alternatives:** AS-IS placeholder economics (lease `budget.max`/`2×rent`; FE modal `×5.1`).
**Why:** one authoritative billing model, correct per jurisdiction, auditable, and already built. The onboarding flow consumes it.

### D4 — Signature AND first-invoice payment gate activation
**Decision:** `activate` requires `SignedDate` **and** the first invoice `paid`/`overpaid` (the existing `409 LEASE_FIRST_PAYMENT_NOT_COLLECTED` gate); activation emits `rental.lease.activated`, the single promotion to renter *Active* + occupancy + portal invite.
**Alternatives:** AS-IS — sign without activating; or activate without collecting.
**Why:** mirrors agency reality (keys/activation follow a signed lease and a collected first payment) and makes "Active" mean exactly that.

### D5 — Three distinct renter artefacts (see §8)
**Decision:** proforma (quote, at `approve`) → first invoice (obligation, at `create_lease`) → formal first-invoice **document** (rendered from the actual invoice, at `sign`).
**Alternatives:** AS-IS — a single "invoice" document off budget data, conflated with the obligation.
**Why:** a quote can be edited; an issued invoice is the legal obligation; the formal document is its rendering at the moment of signature. Collapsing them is what produced the "which invoice is this?" confusion.

### D6 — Workflow shape is layered config, not code
**Decision:** the platform workflow definition is **L0** in `tenant.workflow_definitions` (GLOBAL, no RLS), seeded idempotently from `configs/reference/workflow_definitions.json`; per-tenant customization is **L2** `TenantWorkflowOverrides` (enabled stages + document-output/template overrides). A document output with an unresolvable template pin falls back to a **sensible default** (platform default template for that document type), surfaced in the editor rather than left blank.
**Alternatives:** the JSON as a runtime source (it is only a seed); per-tenant branches in code.
**Why:** stages, documents, and templates vary per agency; they are data resolved in layers, consistent with the config-consolidation model.

### D7 — Mode-agnostic onboarding
**Decision:** the same milestones drive both `invoice` and `schedule` leases; only the initial-obligation artefact differs (§5.2).
**Why:** the operator experience and the gate are identical; billing mode is an internal detail, not a different journey.

### D8 — Collapse internal steps into operator milestones
**Decision:** ~5 milestones (*Visit → Apply → Approve → Lease & payment → Handover*); `sign` / first-invoice / settlement / `activate` fold into one guided **"Lease & payment"** step (the `LeaseActivationPanel` stepper).
**Why:** the rich internal model stays intact while the operator sees one decision per screen.

### D9 — The first invoice is a draft (proforma) until signature, issued on sign
**Decision:** at `create_lease` the first invoice is created **draft/proforma** (ledger-neutral, editable); it is **issued** at `sign` (freeze snapshot, post the ledger charge, render the formal document). Settlement and the activation gate read the issued invoice.
**Alternatives:** AS-IS — the first invoice is issued (`sent`) at generation.
**Why:** creating the obligation early (D2) must not post a receivable for prospects who never sign. The invoice-first lifecycle already defines proforma-vs-issued; using it means an abandoned onboarding is ledger-neutral (§8.4) and the pre-sign edit window is natural (the draft is regenerable).

---

## 8. Documents and the Invoice Lifecycle

The renter's paperwork is **a financial obligation with a lifecycle**, the **documents rendered from it**, and a separate **lease agreement**. Keeping the obligation's *states* distinct from the rendered *documents* is what resolves the "which invoice is this?" confusion and makes abandonment clean.

### 8.1 The first invoice has a lifecycle: draft (proforma) → issued

Following the invoice-first model (proformas are regenerable and **ledger-neutral**; issued invoices are **frozen and ledger-posting**), the first invoice moves through states rather than being born final:

- **Draft (proforma)** — created at `create_lease`, composed from the **first-invoice config (L0→L3)**. **Editable, ledger-neutral.** This *is* the "proforma" the operator reviews and adjusts.
- **Issued** — at `sign`, the draft is issued: the rule-set snapshot is frozen, the ledger charge posts, and the **formal first-invoice document** is rendered. Immutable thereafter (corrections = cancel + reissue).

A proforma *preview* may also be shown earlier at `approve` (no lease yet): the **same composition engine, unpersisted**, country/tenant-scoped (L0→L2 — `CountryFirstInvoicePreviewer` / `BuildFirstInvoicePreview`), so the quote already reflects the real deposit/fee rules from config — **not** hardcoded defaults. *(AS-IS the `ProformaAssembler` hardcodes CIV fees; Phase 2 replaces it with the first-invoice composition — this is the substance of "tie the proforma to first-invoice config L1/L2.")*

### 8.2 The documents

| Document | Rendered from | Stage | Editable | Ledger |
|---|---|---|---|---|
| **Proforma** (quote) | first-invoice **preview / draft** composition (L0→L3) | approve / create_lease | yes (draft) | no |
| **Formal first invoice** | the **issued** `financial.invoices` row | sign | no (frozen) | charge on issue |
| **Lease agreement** | the lease terms via a `lease` template | create_lease (unsigned) → sign (signed) | — | — |
| **Receipt** | the settlement | payment / activate | — | — |

### 8.3 The lease agreement document (currently broken — Q4)

The lease stage declares `document_type = "lease_agreement"`, but the documents module only knows **`TypeLease` ("lease")** — there is **no `lease_agreement` type or assembler**, so no template resolves and **no contract is generated** (the "missing template" observed). Target:

1. **Align the type** — the workflow `lease_created` output uses `document_type = "lease"` (or add a `lease_agreement → lease` alias), so an assembler and template exist.
2. **Register a lease-agreement template** whose tokens are filled from the **lease form** (parties, property, unit, rent, deposit, term, special conditions). The contract is thus **generated from the form content against the template** at `create_lease` (unsigned draft), then the **signed** version is attached at `sign`.
3. **Seed from a real agency contract** — a sample contract becomes the first template; its tokens define the lease form fields (so the form and the contract stay in lock-step). Token model + form-field mapping + placeholder: [`docs/proposals/agency/templates/lease-agreement-template.md`](../proposals/agency/templates/lease-agreement-template.md). The CIV registration/honoraires clauses resolve from the **same L0→L3 fee catalog as the first invoice** — the contract and the invoice are two renderings of one rule set and must never disagree.

### 8.4 Abandonment — unsigned onboarding leaves no trace (Q1)

Because the draft invoice is **ledger-neutral** and the renter is **Upcoming** (no portal account, no unit occupancy), an onboarding that never completes unwinds cleanly. Closing or rejecting the prospect:

- **cancels the draft lease** (Draft → cancelled) and the **draft first invoice** (no ledger effect, no receivable);
- **archives the Upcoming renter** (it was never Active, so nothing to deactivate);
- leaves **no occupied unit and no portal account**.

A **reopen** regenerates the draft from current config. (Optional: a quote-validity window auto-expires stale drafts.) This is the payoff of D9 — the pre-sign obligation is a proforma, so abandoning it is a no-op for the ledger and for occupancy.

---

## 9. Configuration

### 9.1 Workflow shape (L0 + L2)

- **L0 — platform definition.** `tenant.workflow_definitions` (GLOBAL, no RLS; platform-level despite the schema name), read at runtime via sqlc/pgx (`postgres_workflow_definition_repository.go`). **Seeded** at startup from `configs/reference/workflow_definitions.json` by `internal/infrastructure/seed/workflow_definitions.go` (idempotent upsert). *The JSON is the seed, not the runtime source.*
- **L2 — tenant overrides.** `TenantWorkflowOverrides{ EnabledStages, DocumentOutputOverrides }`, overlaid by `ResolveWorkflow`/`ResolveEffectiveWorkflow`. Stage toggles and per-stage document outputs (type, template, enabled, auto_send) are edited in Configuration ▸ Workflows (`ConfigWorkflowsPanel.vue`), saved on `PUT /settings/workflows/:type/overrides` (document outputs preserved when a request omits them).
- **Platform defaults ship outputs disabled** (except `receipt`/`payment_received`), no template pinned; tenants opt in and pick templates. Unresolvable template pins resolve to the platform default for that document type (D6).

### 9.2 Invoice economics (L0→L3)

The first invoice composes from the invoice-first ladder: **L0** platform default payment profile → **L1** country pack → **L2** tenant lease-defaults → **L3** per-lease override, plus the fee catalog (merged default→country). See [invoice-first §10.2](./invoice-first-architecture.md).

---

## 10. Invariants and Contracts

- **A renter profile exists (status *Upcoming*) from `create_lease` onward** — so a `client_id` is always available for the first invoice and settlement.
- **The initial obligation exists before `record_payment`** — the first invoice (invoice-mode) or first-payment row (schedule-mode) is created at `create_lease`.
- **Activation requires signature AND a settled first obligation** — `activate` is the only transition that makes a renter *Active*, and it is gated.
- **`rental.lease.activated` is the single promotion point** — renter *Upcoming→Active*, unit occupancy, portal invite all hang off it.
- **`convert_to_renter` creates nothing** — the renter and invoice already exist; it completes/closes the prospect record.
- **Exactly one financial feeder per lease** — `billing_mode` (invoice-settlement vs schedule 4-leg); `rent_payments` writes are rejected for invoice-mode leases.
- **The three documents are never conflated** — proforma (quote) ≠ first invoice (obligation) ≠ formal invoice document (render).
- **First-invoice identity** — `(lease_id, billing_role=first, period_start)`, idempotent.
- **The pre-sign obligation is ledger-neutral** — the first invoice is draft/proforma until `sign`; it posts no charge, so creating it early carries no accounting effect (D9).
- **Abandonment leaves no trace** — a prospect closed before signing cancels the draft lease + draft invoice and archives the Upcoming renter: no receivable, no occupied unit, no portal account (§8.4).
- **The lease agreement is generated from the form against a `lease` template** — one resolvable document type (not the orphan `lease_agreement`), tokens filled from the lease form.

---

## 11. End-to-End: Events and Sequence

```mermaid
sequenceDiagram
  autonumber
  participant OP as Operator (prospect screen)
  participant PR as rental (prospect + lease)
  participant REN as rental (renter)
  participant FIN as financial (invoice-first)
  participant DOC as documents
  participant SET as invoice-settlement
  OP->>PR: approve
  PR->>DOC: proforma (quote)
  OP->>PR: create_lease
  PR->>PR: lease Draft (real terms)
  PR->>REN: renter — Upcoming (client_id)
  PR->>FIN: first invoice (billing_role=first, L0..L3)
  OP->>PR: sign
  PR->>PR: lease Draft→pending
  PR->>DOC: formal first-invoice document (from the actual invoice)
  OP->>SET: record_payment (client_id + invoice_id)
  SET->>FIN: payment + allocation + ledger legs
  OP->>PR: activate  [gate: signed AND first invoice paid]
  PR-->>REN: rental.lease.activated → renter Active
  PR-->>OP: occupancy, portal invite, receipt
```

Events: `ProspectApprovedEvent`, `LeaseCreatedForProspectEvent`, `invoice.created` (→ ledger poster + PDF), `rental.lease.activated` (→ renter promotion, occupancy, portal). Settlement is synchronous (no event). See [invoice-first §10.3–10.5](./invoice-first-architecture.md).

---

## 12. The UI Model

Internally many steps; for the operator, **five milestones, one decision each** (D8):

1. **Visit** — schedule / record interest.
2. **Apply** — collect documents, submit application.
3. **Approve** — vetting report → owner decision → proforma quote.
4. **Lease & payment** — a single guided step (the `LeaseActivationPanel` stepper) folding: review/adjust terms → sign → formal invoice → record first payment → activate. The step shows the initial-obligation breakdown and advances by sub-state (`ready_for_signature → awaiting_initial_payment → ready_to_activate → active`).
5. **Handover** — optional pre-delivery / delivery / keys, then the renter is live.

Documents are **shown** here (the artefacts produced), **configured** in Configuration ▸ Workflows. Agency-disabled stages never appear.

---

## 13. Quality Attributes, Glossary, Entry Points

**Quality attributes.** *Correctness* — one obligation, settled via the allocation ledger, gates activation; no fabricated amounts. *Consistency* — activation is the single promotion event; `client_id` exists before any money moves. *Extensibility* — stages/documents/templates are L0+L2 config; economics are L0→L3; new jurisdictions are composition inputs. *Observability* — the lease sub-state is the single progress signal the UI renders.

**Glossary.**
- **Initial obligation** — the first invoice (invoice-mode) or first-payment row (schedule-mode) collected before activation.
- **Formal first-invoice document** — the rendered legal invoice produced from the actual `financial.invoices` row at signature (distinct from the proforma quote).
- **Activation gate** — signature + settled first obligation; the precondition for `rental.lease.activated`.
- **Upcoming → Active** — the renter profile's pre- and post-activation states.

**Code entry points (for orientation).**
- Prospect orchestration: `internal/modules/rental/application/services/prospect_service.go` (`createDraftLeaseForProspect`, `ConvertToRenter`); state machine `rental/domain/prospect.go`.
- Lease lifecycle: `rental/domain/lease.go` (`ComputeSubState`), `application/services/lease_lifecycle.go` (`LinkRenter`, sign), `lease_crud.go` (create, `billing_mode`).
- First invoice: `financial/application/services/first_invoice_generator.go`, `first_invoice_on_activation.go`, `cmd/api/bootstrap/modules/first_invoice_wiring.go`.
- Settlement: `financial/application/services/invoice_payment_service.go`, `presentation/handlers/invoice_settlement_handler.go`.
- Workflow config: `tenant.workflow_definitions` via `shared/infrastructure/repositories/postgres_workflow_definition_repository.go`; seed `internal/infrastructure/seed/workflow_definitions.go`; overrides `shared/presentation/handlers/workflow_config_handler.go`; UI `ConfigWorkflowsPanel.vue`.
- Documents: `rental/infrastructure/adapters/documentgen/proforma_assembler.go`, `documents` module render.

**For AS-IS, gaps, and migration sequencing**, see the companion proposal.
