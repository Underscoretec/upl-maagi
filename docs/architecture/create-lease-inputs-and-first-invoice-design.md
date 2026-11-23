# Create-Lease Inputs & First-Invoice Lockstep — Design

> Companion to [`prospect-to-renter-onboarding-architecture.md`](./prospect-to-renter-onboarding-architecture.md).
> That doc defines the spine (create_lease → first invoice + contract → signature + payment → activation).
> This doc designs the **remaining gap**: letting the operator supply the lease terms the configured
> rules already know how to price, and reconciling the two invoice artefacts.

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.1 | 2026-11-11 | Initial design — create-lease inputs form, proforma reconciliation, first-payment receipt |
| 0.2 | 2026-11-11 | Consolidate onto the existing `LeaseCreationWizard`; config-composed Fees step + flexible custom fees; decisions resolved |
| 0.3 | 2026-11-11 | Full fee catalog (agency/application fees); effective-date naming; EN/FR; skip-first-invoice (migration) |
| 0.4 | 2026-11-11 | Correct CI mechanics — stamps belong to legalization; registration flat <500k else 2.5% of annual rent; flag the pack bug |
| 0.5 | 2026-11-12 | Re-correct: stamps apply to registration + commercial (NOT legalization); pack gate was right; preview shows 1×rent, no config tags |
| 0.6 | 2026-11-12 | Add Deliverable D — agency-owner approval gate on financial overrides (maker-checker, configurable threshold) |
| 0.7 | 2026-11-12 | Approval on the proforma (not first invoice); threshold = % of owner revenue; rent cut is sensitive; agency commission (%/fixed) captured; billing timeline |
| 0.8 | 2026-11-12 | Notification/task/post-approval flow via My Work unified queue; engagement commission_type backend fix shipped; commission out of the proforma preview |
| 0.9 | 2026-11-14 | §5a reworked: the policy is registry knobs in the existing `approvals` config group (`approvals.lease_terms.*`), default **any change from the agency defaults**; the lease-only knob set and `lease_override_approval` sidecar are dropped; approval state lives on the proforma version. Detailed in the UX consolidation proposal v0.4 §6 |
| 0.10 | 2026-11-14 | §5a: deviation = the **default and proposed terms documents differ** (one comparison, no per-line rules); deposit/advance count again through the document; the same approval applies to the **direct lease**; single knob `approvals.lease_terms.mode` (`any_change` \| `off`). Proposal v0.5 §6 |

## Decisions (resolved)

- **Proforma**: keep it, but compose from the same engine as the first invoice (§4 B1). Retire the hardcoded assembler.
- **Overrides**: every composed line starts from the configured default; the operator may override at the lease
  (entity) level. Overrides may be expressed as **discounts** (negative adjustments).
- **`legalisation` track**: gated to **residential** leases with `monthly_rent < 500 000` — surfaced in the form
  (the choice is disabled otherwise).
- **Consistency**: one lease-creation experience for the prospect and standalone paths — reuse
  `LeaseCreationWizard`, **consolidated and simplified**. In the prospect flow, Parties & Property are pre-filled
  and those steps are skipped.
- **Fees must stay flexible**: the Fees step composes the first invoice from config **and** accepts arbitrary
  non-config fees/discounts — one-time (on the first invoice) or recurring (added to monthly charges).
- **Full fee catalog**: the composition surfaces every applicable configured fee, not a subset —
  `security_deposit`, `prepaid_rent`, `agency_fee` (% of base), `application_fee` (% of rent),
  `registration_fee`/`registration_fee_fixed`, `stamp_duty` (per page) / `legalization_fee`, `key_money`
  (operator input, commercial), plus recurring `recurring_fees`. (Earlier drafts omitted agency & application fees.)
- **Skip first invoice (migration)**: the standalone wizard offers a "skip first invoice" option so a migrated
  lease — already billed elsewhere — is created **without** issuing a first invoice (§3.1b).
- **Agency-owner approval gate**: overrides to agency-revenue (`commission_eligible`) fees or deposit/pre-payment
  require sign-off from the **agency owner** (internal, not the property owner), via a configurable maker-checker
  threshold that reuses the existing four-eyes pattern (§5a).

---

## 1. Problem

`create_lease` is a **blind transition**. `ProspectService.createDraftLeaseForProspect` derives
everything from the prospect with no operator input:

- rent = budget max, security deposit = `2 × rent`, end = start + 1 year — all hardcoded,
- **no lease type**, **no registration track**, **no page count**, **no recurring charges**, **no operator-input fees**.

The country/tenant config (`Settings ▸ Configuration ▸ Billing`) already models all of this correctly —
`stamp_duty` is `fixed_per_unit` (per page) gated by a `legalisation` vs `enregistrement` choice, with a
separate `legalization_fee` and `operator_input` fees like `key_money`. But **the prospect-to-renter
workflow never presents these options for selection**, so the defaults always win and the output looks
hardcoded (e.g. stamps = `default_quantity × rate`, regardless of the real contract).

Two secondary defects share the same root:

- **Two divergent invoice engines.** The real first invoice (`INV`) is config-driven; the **proforma**
  (`PROP`, generated at approval) is produced by `proforma_assembler.go`, which **hardcodes a different CI
  schedule** (deposit 2mo, advance 2mo, agency 1mo, dossier 10%, stamp 5 000 flat). `PROP` and `INV` can
  never agree.
- **No receipt on first payment.** Invoice settlement issues no quittance, and the `payment_received →
  receipt` workflow output only runs on an async path without reliable payment context.

## 2. What already exists (do NOT rebuild)

| Capability | Where | Notes |
|---|---|---|
| Lease persists lease type | `rental/domain/lease.go` `LeaseType` | drives fee `applies_when` (residential/commercial) |
| Lease persists registration track | `Lease.FirstPaymentCompositionChoice` | `enregistrement` (default) \| `legalisation` |
| Lease persists charges & deposit | `Lease.TotalMonthlyCharges`, `Lease.SecurityDeposit` | |
| Per-lease fee overrides | `Lease.Settings *LeaseSettings` | nil = inherit tenant; home for page count / operator amounts |
| Composition engine (shared) | `financial/application/services/fee_composition.go` | L0→L1→L2→L3 resolution, `fixed_per_unit`, `operator_input` |
| First-invoice generation reads the lease | `LeaseCompositionResolver.ResolveFirstInvoice` → `GenerateFirstInvoiceInput` (`DepositMonths`, `PrepaidMonths`, `FeeCodes`, `QuantityByCode`, `AmountByCode`) | lease-mode uses the lease's **saved** values |
| Live preview endpoint | `GET /api/v1/config/first-invoice?rent=&lease_type=&composition_choice=` (+ `QuantityByCode`/`AmountByCode`) | `financial:read`; already used by the Billing simulator |
| Simulator UI pattern | `ConfigFirstInvoicePanel.vue` | lease type + track + per-fee + live preview — reuse the shape |

**Implication:** the composition is already keyed off the lease's own `LeaseType` +
`FirstPaymentCompositionChoice` + `Settings`. The feature is mostly **collecting these at create_lease and
writing them onto the lease** — not new pricing logic.

---

## 3. Deliverable A — Create-Lease inputs form (the central fix)

### 3.1 UX — one consolidated wizard for both paths

Do **not** build a separate prospect-only modal. Reuse the existing standalone wizard
(`features/leases/components/LeaseCreationWizard.vue`, steps: parties · basicInfo · terms · **fees** · review)
so the prospect and standalone paths are identical. Two changes to that wizard:

1. **Consolidate & simplify** — collapse the long steps; in the prospect flow, **Parties** (the prospect's
   renter) and **Property/Unit** (from `interested_properties`) are pre-filled and shown as a read-only summary,
   so the operator lands on *Bail & facture* (the terms + first-invoice composition).
2. **Upgrade the Fees step** — today `fees` is `LeaseFeeManager` (manual one-time/recurring only). Make it the
   **config-composed first invoice** (deposit + prepaid + registration/stamps or legalisation, resolved from
   config and recomposed live) **plus** the existing flexible custom fees. Both paths benefit.

Mockup (v2): a condensed 4-step header (Parties ✓ · Bien ✓ · Bail & facture · Révision) with a single
*Bail & facture* body — pre-filled parties/property summary, lease terms (type · dates · duration · cadence ·
payment mode · due day), financials (rent · deposit months + custody · charges · late fee · grace), the
first-invoice composition (registration track gated <500k · stamp pages · deposit/advance months · key money),
and a **Frais & remises libres** list — with a live first-invoice panel (green = config rule, amber =
operator-entered) and a separate monthly-recurring box.

### 3.1a Flexible (non-config) fees

The Fees step keeps the standalone wizard's arbitrary-fee capability. Each custom line is **fee or discount**
(discount = negative) × **one-time or recurring**:

- **one-time** → a line on the **first invoice** (amber),
- **recurring** → added to the lease's **monthly charges** (`TotalMonthlyCharges` / `RentalFees.recurringFees`),
  shown in the preview's monthly box, **not** on the first invoice.

These map to the existing `RentalFees { oneTimeFees, recurringFees }` the wizard already carries — so this is a
presentation + composition change, not a new fee model.

### 3.1b Skip first invoice (migration)

The standalone wizard (not the prospect flow, which exists to issue the first invoice) exposes a **Skip first
invoice** toggle for migration: creating a lease whose first billing already happened elsewhere. When set, the
lease is created but **no first invoice is issued** — the composition panel collapses to a "migrated lease — no
first invoice" note and the submit action reads *Create lease (no invoice)*.

Mechanism: the create path already has an `invoice_generation_enabled` gate and `FirstInvoiceOnActivation` only
issues when there is a billable composition. The toggle threads a `skip_first_invoice` (⇒ generation disabled for
this lease) through `CreateLeaseRequest`, so `FirstInvoiceOnActivation.OnLeaseCreated` no-ops for that lease. The
lease still carries its terms/fees for later scheduled billing. Grandfathered leases (no composition inputs)
already no-op today — this makes the skip **explicit** for the operator.

### 3.2 Fields → mapping

| Field | Options / default | Maps to |
|---|---|---|
| Lease type | residential \| commercial | `Lease.LeaseType` |
| Registration track (residential) | enregistrement \| legalisation | `Lease.FirstPaymentCompositionChoice` |
| Monthly rent | prefill = budget max | `Lease.MonthlyRent` |
| Start date | prefill = desired move date | `Lease.StartDate` |
| Duration | 1 / 2 / 3 yr (default 1) | `Lease.EndDate` (= start + N) |
| Deposit months | 1 / 2 / 3 (default 2) | `GenerateFirstInvoiceInput.DepositMonths` + `Lease.SecurityDeposit` |
| Advance (prepaid) months | 1 / 2 / 3 (default 2) | `GenerateFirstInvoiceInput.PrepaidMonths` |
| Stamp pages (registration / commercial — not legalisation) | default = pack `default_quantity` (15) | `Lease.Settings` → `QuantityByCode["stamp_duty"]` |
| Charges / month | default 0 | `Lease.TotalMonthlyCharges` |
| Key money (commercial) | operator input | `Lease.Settings` → `AmountByCode["key_money"]` |
| **Agency commission** (future rent) | prefill from the **engagement** (optional); **% or fixed** | `Lease` commission override; confirmed/captured here even though it is **not** a first-invoice line |

**Commission (future rent).** The agency's commission on the recurring rent is not on the first invoice, but it
must be **captured/confirmed** at lease creation and **shown** (the operator should see what the agency will earn).
It prefills from the property **engagement** (where it is optional) and must support **both a percentage of rent
and a fixed amount per period** — the engagement currently stores only `commission_rate` (a %), so this needs a
`commission_type ∈ {percent, fixed}` + amount on the engagement (and the lease override). **Shipped:** the engagement now stores `commission_type` + `commission_amount` (migration
`20261112082139`), and the owner-payout aggregator now applies the commission by **type** (fixed or %), not
always a percentage. Remaining follow-up: source the payout commission from the approved per-engagement
commission (today it still uses the owner's default commission), and a per-lease commission override. Changing it from the
engagement default is an approval-sensitive deviation (§5a).

**Billing timeline.** The composition panel shows the same **billing timeline** as the Billing simulator
(`ConfigFirstInvoicePanel.vue` — signed/proforma issued → first period start → next rent due), computed from the
effective date + advance months, so the operator sees when regular rent (and commission) resume.

### 3.2a CI registration / legalization mechanics

The residential formality is a choice of **registration** *or* **legalization** (alternatives); **stamp duty
applies to registration and to commercial — never to legalization**:

- **Enregistrement (registration)** — residential. Registration fee tiers by rent, **plus stamp duty** (per page):
  - `monthly_rent < 500 000` → **fixed 25 000** (`registration_fee_fixed`),
  - `monthly_rent ≥ 500 000` → **2.5 % of annual rent** (= `0.025 × 12 × monthly_rent`, `registration_fee`),
  - `+ stamp_duty` (`default_quantity` pages × rate).
- **Légalisation (legalization)** — residential, `rent < 500 000` only. **`legalization_fee` only — no stamps,
  no registration.** Above 500 000 the choice is unavailable and standard registration applies.
- **Commercial** — standard registration (2.5 % of annual rent) **+ stamp duty** + `key_money` (operator input).

So `stamp_duty` applies on **everything except residential legalization** — which matches the seeded pack's
`stamp_duty.applies_when = { not: … "legalisation" }` (that gate is **correct**; an earlier draft of this doc
had it backwards). The page-count input shows whenever stamps apply (registration / commercial), hidden under
legalization.

**Config point to confirm during build:** the registration tier must select `registration_fee_fixed` below
500 000 and the 2.5 %-of-**annual**-rent `registration_fee` at/above it — verify `percent_of_base` resolves
against annual rent, not monthly. The mockup reflects these mechanics.

### 3.3 Backend contract

Extend the transition to accept an optional payload (today it is `{action:"create_lease"}` with no body):

```
POST /api/v1/prospects/:id/transition
{ "action":"create_lease",
  "lease": { "lease_type","composition_choice","monthly_rent","start_date","duration_months",
             "deposit_months","prepaid_months","charges_monthly",
             "fee_quantities": {"stamp_duty": <pages>}, "fee_amounts": {"key_money": <amount>} } }
```

Thread it through `TransitionProspect → createDraftLeaseForProspect → CreateLeaseRequest` so the draft lease
is built from the payload instead of blind defaults. Absent payload ⇒ today's defaults (back-compat).

### 3.4 Live preview

Reuse `GET /config/first-invoice` with the form's `rent`, `lease_type`, `composition_choice`, and
`QuantityByCode`/`AmountByCode` from the page-count / key-money inputs. No new endpoint. (The modal need not
persist to preview — same read-only path the Billing simulator uses.)

### 3.5 Gaps to build (precise)

Status markers below track the implementation on `feat/invoice-schedule-reconciliation` (1 PR).

1. **FE — wizard** — **DONE.** Basic-Info gained the lease-type + composition (registration track) fields and a
   per-lease agency-commission override; the config-composed first-invoice panel (live `configApi.previewFirstInvoice`)
   renders in the Review step alongside `LeaseFeeManager`'s custom fees. Existing cadence/mode/due-day/deposit/late-fee
   fields untouched.
2. **FE — prospect entry** — **DONE.** `handleCreateLease` now opens the shared `LeaseCreationWizard` in a modal,
   pre-filled with the prospect (party, prospect mode) + its first interested property, instead of firing the bare
   transition. (Parties/Property are pre-selected rather than collapsed to a read-only summary — the operator confirms
   the unit; a read-only summary collapse is a later polish, not a blocker.)
3. **Submit path** — **DONE.** The wizard runs in an `externalSubmit` mode: it emits the assembled `CreateLeaseRequest`
   instead of persisting, and the prospect view routes it through the create_lease transition (new optional `lease` arg
   on `executeTransition` → `prospectApi.transitionProspect` → `{ action, lease }`). The transition accepts the payload
   (`TransitionProspectRequest.Lease` → `createDraftLeaseForProspect`), honouring the operator's inputs and forcing only
   the unit (from the prospect), the renter (linked later at conversion) and draft status. The prospect lifecycle +
   renter link + first-invoice issue still fire. `buildCreateLeasePayload` is shared so POST /leases and the transition
   map identically. Omitted payload keeps the prior budget-default behaviour.
4. **CreateLeaseRequest** — **PARTIAL.** `LeaseType`, `CompositionChoice`, and `CommissionOverride` shipped (the
   commission override persists as a lease-scope `commission_rules` row via the `LeaseCommissionOverrideWriter` port).
   `PrepaidMonths`, `Charges`, and the per-fee override maps are **DEFERRED** (the wizard carries fees/settings already;
   explicit prepaid-months + stamp-pages/key-money inputs are the remaining mockup fields — see next increment).
5. **Backend — lease-mode override read path** — **DEFERRED** (next increment). Confirm/define that lease-mode
   generation reads `Settings.QuantityByCode`/`AmountByCode` (stamp pages, key money); overrides are applied in sample
   mode today. Paired with gap 4's prepaid/stamp/key-money inputs.
6. **i18n** (en+fr) — **DONE** for all shipped labels; **validation** (rent > 0, dates ordered, legalisation gate) is
   enforced by the wizard's existing step validation + the legalisation ≥ 500k gate. Discount-≤-line is N/A (no discount
   input shipped).

> **UX consolidation — DEFERRED.** Deliverable A unified the two entry points onto one wizard but did not build the
> mockup's consolidated single "Lease & invoice" view (still the generic 5-step wizard), the prospect pre-fill is
> half-wired, and the live proforma sits in Review rather than inline. The gap analysis + staged refinement plan
> (incl. Deliverable B reconciliation and the deposit effective-source fix) is tracked in
> [`../proposals/agency/leases/create-lease-ux-consolidation.md`](../proposals/agency/leases/create-lease-ux-consolidation.md).

### 3.6 Migration / grandfathering

No data migration. Existing leases with empty `LeaseType`/`CompositionChoice` keep resolving against
config defaults (today's behaviour). The form only *adds* the ability to override per lease.

---

## 4. Deliverable B — Proforma reconciliation

**Problem:** `proforma_assembler.go` hardcodes its own fee schedule, diverging from the config-driven first
invoice. Options:

- **B1 — Drive the proforma from the shared engine.** Replace the hardcoded math with a call to the same
  composition (via the preview/`ComposeFirstInvoice` path, `billing_role=first`), so the approval-stage
  proforma is a true preview of the first invoice. One source of truth.
- **B2 — Drop the proforma.** Since the first invoice is now issued at create_lease and is the binding
  document, the separate approval-stage proforma is arguably redundant.

**Recommendation: B1.** Keep the approval-stage estimate (useful before the lease exists) but make it
consistent by composing from the engine; retire the hardcoded assembler. **Decision needed from product**
(keep-consistent vs drop).

---

## 5. Deliverable C — First-payment receipt (quittance)

**Problem:** settlement issues no receipt; the `payment_received → receipt` output runs only async and lacks
payment context (amount, method, date, invoice).

**Design:** generate the receipt **at settlement**, where the context is in hand. On a successful
`InvoicePaymentService.RecordPayment` for a `billing_role=first` invoice, emit a document-generation request
for `document_type = receipt`, scoped to the lease (and surfaced on the prospect), numbered via
`receipt_numberer`. It then appears in **Documents ▸ Receipts** (the section already exists and filters on
`REC-`). This supersedes the fragile async stage-doc path for the first payment.

Alternative (not recommended): fix the async `payment_received` stage-doc path and give the receipt assembler
a way to locate the settling payment — more moving parts, same outcome.

---

## 5a. Deliverable D — Agency-owner approval gate on financial overrides

When the agent deviates from the configured defaults on terms that affect **agency revenue** or **renter
protection**, the lease needs sign-off from the **agency owner/principal** (an internal approver — *not* the
property owner) before it can proceed. The agent still records every change; only the sensitive subset gates.

This is a **maker-checker / four-eyes** control, which already exists in the codebase and should be reused, not
reinvented:

- `financial/ledger_adjustment_service.go` — `secondApproverThreshold` (default 500 000 XOF): adjustments at/above
  it require a second approver; lifecycle `draft → pending_approval → approved/rejected`, four-eyes enforced
  before posting.
- `financial/transaction_service.go` — `AutoApproveThreshold`: commissions below it auto-approve.
- `rental/domain/lease_amendment.go` — the same `pending_approval → approved/rejected` status model.
- `permissions.json` — a maker-checker approve permission already exists for payment batches.

### 5a.1 What triggers approval (configurable)

> **Superseded (v0.9, v0.10).** The policy is **not** a lease-only knob set. It is one ordinary registry knob
> in the existing `approvals` config group (`GroupApprovals`, `internal/shared/customizations/registry.go`),
> resolved L0 → L2 like every other knob and read/written through `GET /settings/config/effective` and
> `PATCH /settings/config`. Payouts, expenses and ledger adjustments get their thresholds as further knobs in
> the same group. Full spec: [`create-lease-ux-consolidation.md`](../proposals/agency/leases/create-lease-ux-consolidation.md) §6.

| Knob | Meaning | L0 default |
|---|---|---|
| `approvals.lease_terms.mode` | `any_change` (terms differing from the default terms need approval, prospect and direct flows) \| `off` | **`any_change`** |

Dropped from the v0.8 design: `enabled` (now `mode = off`), `sensitive_fees`,
`deposit_change_requires_approval`, `prepaid_change_requires_approval`, `revenue_delta_threshold` and the
10 % threshold (no per-dimension rules at all, §5a.2), `approver_permission` (fixed:
`leases:approve_terms`, granted to `agency_owner`).

### 5a.2 Deviation detection

> **Replaced in v0.10.** No per-dimension change set. The engine composes the lease terms **twice**: from the
> agency defaults (resolved deposit/advance months, fee catalog, commission rule, no overrides or custom lines;
> rent = the listing rent for a proforma, the lease's own rent for a direct lease) and from the agent's values. Each result is reduced to a **terms snapshot** of
> `(section, line code, amount)`: the proforma lines (prospect) or the held deposit (direct), the each-period
> lines, and the commission. **Approval is required when the two snapshots differ.** The line diff is only
> displayed to the approver. Deposit and advance rent other than the default change the proforma and are
> caught like any other line.

### 5a.3 State, gate, and approver

- The approval **subject** carries the approval state, the two snapshots and their diff, the agent's
  **justification** (required to send for approval) and the decision. Prospect: the **proforma version**
  (`pending_approval` → `agreed`, or superseded with the approver's note). Direct (v0.10): the **draft lease**
  (`pending_approval` → created with its contract, or back to `draft`). One `LeaseTermsApproval` service
  serves both. No `lease_override_approval` sidecar (v0.9).
- **Gate**: the approval is on the **proforma** (where overrides are applied). While a proforma is
  `pending_approval`, the lease cannot be **signed/activated** (the first invoice — a copy of the approved
  proforma — isn't approved yet). Slots in beside the existing signature + first-invoice-payment activation gates
  (§7 of the architecture doc). The binding first invoice is issued from the approved proforma at create_lease.
- **Approve/reject** endpoints are permission-gated to the agency owner (`leases:approve_terms`),
  surfaced as a **"Pending approvals"** queue in the agency app showing the change set + delta + justification —
  reusing the ledger-adjustment approve/reject lifecycle. Approve → lease proceeds; reject (with reason) → back to
  the agent to revise.

### 5a.4 UI

- **Wizard**: when a sensitive field is changed off its default, mark it inline ("⚠ Needs agency approval") and
  keep a running "changes pending approval" summary with the net owner-revenue delta; the submit becomes
  *Create lease — send for approval* and the lease lands `pending_approval`.
- **Approver**: the Pending-approvals queue (permission-gated) with one-click approve/reject + comment.
- **Config**: the Settings **Approvals** group (today a placeholder) renders the `approvals.lease_terms.*`
  knobs through the schema-driven form (`GET /settings/config/schema`); no bespoke panel.

### 5a.4a Notification, task queue, and what happens on approval

This reuses the existing event → notification → work-queue plumbing; no new surface:

- **Raise**: on submit (proforma → `pending_approval`) the service emits a domain event over the existing
  `eventBus` (the pattern `ledger_adjustment_service` already uses). Carries the lease/proforma id, change set,
  impact, and the required approver permission.
- **Notify**: the **notifications** module subscribes and alerts the agency-owner approver(s) — the role holding
  `leases:approve_terms`.
- **Pending team tasks** — **yes, it shows in My Work.** `reporting/my_work_items_service.go` (`GetMyWorkItems`)
  is the read-time aggregator that **unions** sources into one normalized `WorkItem` queue (tasks + maintenance
  today) with mine/agency/unassigned scopes. It is **additive by design** (consumer-owned reader ports), so we
  add an **approval** source: a `WorkItemApprovalReader` returning pending proforma approvals, surfaced in the
  **Agency Queue** with `LinkEntityType="lease_approval"` deep-linking to the proforma + change set + justification.
- **Approve** → proforma `approved`; the gate clears. The contract + first invoice (issued from the approved
  proforma) become available for **signature**, and the onboarding spine resumes (signature + first-invoice
  payment → activation). The agent is notified and the work item closes.
- **Reject** (with reason) → proforma back to `draft`; the agent is notified and gets a task to revise. Nothing
  activates; no first invoice is finalized from a rejected proforma.

### 5a.5 Decisions (resolved)

- **Approval happens on the proforma, not the first invoice.** All overrides are applied and approved at the
  **proforma** stage; the binding first invoice is issued *from the approved proforma* when the lease is created,
  so by then nothing is still in flux. While a proforma is `pending_approval`, lease **activation is blocked**
  (the first invoice isn't approved yet). This makes the proforma the single place overrides + sign-off live, and
  the first invoice a faithful copy of it.
- **Any deviation from the default terms needs approval** (v0.10, replaces the 10 % threshold and the
  per-dimension rules): the default and proposed documents are compared as a whole (§5a.2). Applies to the
  proforma and to the direct lease.

## 6. Sequencing

1. **A** — create-lease inputs form (unblocks the operator; everything else is downstream). FE modal +
   transition payload + the one resolver read-path addition.
2. **C** — first-payment receipt (small, isolated, high user value).
3. **D** — agency-owner approval gate (builds on A's deviation data; reuses the four-eyes lifecycle).
4. **B** — proforma reconciliation (after the product decision in §4).

Already shipped alongside this analysis: the first-payment **amount** now prefills from the issued invoice
(not the budget) via `paymentApi.getLeaseObligations`.

## 7. Remaining unknowns (to confirm during build, not blocking)

- **§3.5(5)**: confirm whether lease-mode generation already honours `Settings.QuantityByCode`/`AmountByCode`,
  or whether that read-path is the one backend addition.
- How far to simplify the standalone wizard's Terms step (utilities / pets / subletting / amenities) — keep
  behind an optional "Additional terms" disclosure, or drop for the prospect flow. Default: collapse, not remove.

_Product decisions from v0.1 are resolved — see **Decisions** above._
