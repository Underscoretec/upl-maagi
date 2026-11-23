# Create-lease UX consolidation — proforma-first negotiation flow

## Revision History

| Version | Date | Change |
|---------|------|--------|
| 0.1 | 2026-11-13 | Initial proposal — gap analysis vs the mockup + staged refinement plan. Work deferred; this doc is the iteration backlog. |
| 0.2 | 2026-11-13 | Corrected document lifecycle (proforma → approval → contract + first invoice). The negotiated terms live on a **draft lease created at proforma time** (option a). The consolidated "Lease & invoice" step becomes the **proforma editor**. Deliverable B is now a prerequisite. Added unit availability for upcoming units (derived "available from" label, no new unit status) and reservation lifecycle/expiry. |
| 0.3 | 2026-11-13 | Resolved open questions: proforma validity 15 days, extendable by the agent; pre-let horizon 120 days, overridden by a later desired move date; "available from" only once notice is formally recorded; the first draft lease blocks competing negotiations; no proforma stage in standalone mode. |
| 0.4 | 2026-11-14 | Aligned with mockup v10. Review step dropped; separate prospect and direct step sequences; unit chosen inline; fees inline. Approval rule: **any change to the agency's commercial terms** (rent, commission, fees, discounts) needs agency-owner approval, with a required justification. Deposit and advance rent are first-payment settings and never go through approval. The approval policy becomes **registry knobs in the existing `approvals` config group** (no new policy table), shared later by payouts, expenses and ledger adjustments. Approver screen specified. Direct lease generates lease + contract, no first invoice. Lease type residential/commercial only; duration 1/2/3 years or custom. Backend composition gaps folded into the same PR. Single PR. |
| 0.5 | 2026-11-14 | Approval compares **whole documents, not line rules**: the lease terms are composed twice (agency defaults vs the agent's values) and any difference needs approval. Deposit and advance rent count again (they change the proforma). The same approval is **reused for the direct lease** (compared on held deposit, each-period lines and commission, at the lease's own rent, so only agency settings can deviate). One knob, `approvals.lease_terms.mode` (`any_change` \| `off`); the revenue-impact percentage is dropped. Mockup v12. |
| 0.6 | 2026-11-14 | Status updated: increments 3, 4, 5 and the prospect side of 7 are built. Approval permission named `leases:approve_terms`. §6.5 records how the comparison was built (rent default from the listing rent, commission default from the active rental engagement), the read shape, and what is still open (direct-lease subject, events). Form layout follows the residential and commercial mockups. |
| 0.7 | 2026-11-14 | Increment 6 built: `leasing.proforma_validity_days` (country + agency, default 15), hourly River sweep that expires issued / pending-approval proformas past their validity, and unsent drafts left unchanged for as many days, and cancels their draft lease (unit released); withdrawing does the same. The "Under negotiation" availability label moves to increment 2, which owns availability. |

> **Status: IN PROGRESS (v0.7).** Increments 3, 4, 5, 6 and the prospect side of 7 are built on the branch
> (§6.5). Open: increment 2 (with the "Under negotiation" label), the direct-lease approval. Deliverable A (create-lease inputs) shipped and is the base.
>
> Target design: [`create-lease-inputs-and-first-invoice-design.md`](../../../architecture/create-lease-inputs-and-first-invoice-design.md)
> (Deliverables A–D). Mockup: Claude artifact `VeGAo8sh3CWoXD3QLxjSNv` ("Create Lease Form", v12).

## 1. Business flow (target)

The **proforma** is the first financial document shared with the prospect. It is the basis of the
negotiation and can be revised several times. Once the prospect accepts it, and the agency owner approves
it when it differs from the default proforma (Deliverable D, §6), it becomes the source for the
**lease contract** and the **first invoice**. Nothing is re-entered between the proforma and the binding
documents.

```mermaid
flowchart LR
    A[Prospect approved] --> B[Draft terms in the Proforma step]
    B --> C[Proforma vN sent to prospect]
    C -->|prospect asks for changes| B
    C --> D{Differs from the default proforma}
    D -->|no| F[Proforma agreed]
    D -->|yes, with justification| E[Agency-owner approval]
    E -->|approved| F
    E -->|rejected with note| B
    F --> G[create_lease finalizes the draft lease]
    G --> H[Contract and first invoice from the agreed version]
    H --> I[Signature then first-invoice payment then activation]
```

A **direct lease** (standalone `/leases/create`, e.g. a migrated or already-running lease) skips the
proforma and the first invoice. Creating it generates the **lease and its contract**; billing starts with
the first rent period. The **same approval** applies: when its terms differ from the default lease terms,
the agency owner approves before the lease and contract are created (§6).

## 2. Current state — what the code does today

| Stage / action | Document | Producer | Computed from |
|---|---|---|---|
| `approve` → `approved` | Proforma (`proposal_invoice`, `PROP-…`) — if the tenant enabled the stage output | `rental/infrastructure/adapters/documentgen/proforma_assembler.go` via the stage-document generator | The **prospect record only** (rent = budget max, start = desired move date, property = `interested_properties[0]`) and a **hardcoded** CI fee schedule (deposit 2 mo, charges 2 mo, advance 2 mo, agency 1 mo, dossier 10 %, stamps 5 000 flat) |
| `create_lease` → `lease_created` | Draft lease + renter profile | `ProspectService.createDraftLeaseForProspect` | The create-lease wizard inputs (Deliverable A) |
| same | First invoice, **draft** (`INV-…`, ledger-neutral) | `FirstInvoiceOnActivation.OnLeaseCreated` → composition engine | Lease + resolved platform → country → agency → lease config. Gated by `IsInvoiceGenerationEnabled()` |
| same | Lease contract, unsigned | `GenerateLeaseAgreement` | Draft lease + renter |
| same | Optional stage outputs (`proposal_invoice`, `invoice`, `lease_agreement`) | Stage-document generator, keyed on the **prospect** | ⚠ A prospect-scoped `invoice` output is also rendered by `ProformaAssembler` (hardcoded math) |
| lease signed | First invoice **issued** (payable) | `OnLeaseSigned` → `IssueFirstInvoice` | The existing draft |

### Gaps against the target flow

1. **The proforma comes before any terms exist.** It is generated at `approve`, but the operator only
   enters rent/deposit/commission/composition/fees at `create_lease`. Negotiated terms never reach it.
2. **The proforma can't be revised.** It is a one-off per transition, with no versions and no re-send.
3. **Two engines.** The proforma is hardcoded and the first invoice is config-driven, so they can't agree
   (Deliverable B).
4. **No link from the agreed proforma to the first invoice.** The first invoice is recomposed at
   `create_lease` from separately entered inputs.
5. **The composition engine ignores per-lease inputs** (`cmd/api/bootstrap/modules/first_invoice_wiring.go`):
   - `composeFees` prices catalog fees from the catalog's `DefaultQuantity`/`DefaultAmount`, so a per-lease
     stamp page count or a commercial key money never reaches the first invoice. The preview endpoint
     already accepts `fee_qty`/`fee_amount`, but the persisted lease has nowhere to keep them.
   - Wizard one-time fees and discounts are saved into `rental_conditions` and never reach the first invoice.
   - There is no persisted "no first invoice" flag for a direct lease.
6. **UI gaps** (from v0.1, still valid):
   - The wizard is the generic 5-step one with the new fields added on.
   - The live preview sits in Review, not inline. Review's edit links point at the wrong steps, and its
     move-in summary (rent + deposit) disagrees with the preview.
   - The prospect pre-fill doesn't show the property name or units.
   - The deposit auto-calc reads the raw tenant override instead of the resolved effective value.

## 3. Decision — option (a): terms live on a draft lease created at proforma time

**Chosen:** the Proforma step creates (first save) and then updates a **draft lease**. The proforma
is composed from that draft lease by the **same engine** as the first invoice. `create_lease` stops being
"create" and becomes **"finalize the draft"**.

Rejected alternative (b), a separate proforma record holding the terms and copied onto the lease at
`create_lease`, needs a second home for the same inputs and a copy step that can drift.

Why (a):

- **One set of inputs.** Rent, deposit, custody, commission override, composition choice, fees and cadence
  all already persist on the lease (Deliverable A: `Lease.Settings`, `FirstPaymentCompositionChoice`,
  lease-scope commission rule).
- **One engine.** `ResolveFirstInvoice(leaseID)` already composes from the lease, so proforma = first invoice
  by construction.
- **The unit is held during negotiation** through the existing reservation mechanism (§5).

### 3.1 Lease status during negotiation

The draft lease stays `draft` throughout negotiation. The **proforma** carries the negotiation state rather
than the lease, so lease activation gates stay unchanged:

| Proforma state | Meaning | Lease |
|---|---|---|
| `draft` | Terms being edited, not yet sent | `draft` |
| `issued` (v*n*) | Sent to the prospect, awaiting their answer | `draft` |
| `pending_approval` | Prospect accepted; the proforma differs from the default proforma, waiting on the agency owner (§6) | `draft` |
| `agreed` | Accepted (and approved when required), terms frozen | `draft` → finalized at `create_lease` |
| `superseded` | Replaced by a newer version (revised, withdrawn or rejected) | — |
| `expired` / `withdrawn` | Validity elapsed or negotiation abandoned | `cancelled` (reservation released, §5.3) |

Each edit after an `issued` version produces a new version (`PROP-…-001`, `-002`, …). Earlier versions stay
in the prospect's documents as `superseded`, which keeps a record of what was offered. A rejected version
keeps the approver's note.

### 3.2 Backend changes

1. **Proforma from the engine (Deliverable B1, now a prerequisite).**
   - Compose the proforma through the first-invoice composition path (`billing_role=first`) for the draft
     lease, and render it with the `proposal_invoice` template.
   - Retire the hardcoded math in `proforma_assembler.go`. The prospect-scoped `invoice` stage output
     goes too: the first invoice is a lease document.
2. **Per-lease composition inputs (gap 5, same PR).**
   - Persist per-lease fee overrides (`fee_qty`, `fee_amount` by fee code: stamp pages, key money) on
     `Lease.Settings.PaymentProfile.FirstPayment`, and have `composeFees` prefer them over the catalog
     defaults. The preview already takes the same shape.
   - Persist one-time custom fees and discounts as first-payment lines (not `rental_conditions`), so they
     appear on the proforma and the first invoice.
   - Add a "no first invoice" marker for direct leases; `OnLeaseCreated` skips the draft first invoice when
     it is set.
3. **Draft lease before `create_lease`.**
   - Lift the draft-lease creation out of the `create_lease` transition into a "save terms" operation,
     available from `approved`.
   - Following API conventions (no action verbs), that is a `PUT/PATCH` on the prospect's lease terms,
     which creates or updates the draft lease.
   - `create_lease` then reuses `prospect.LeaseID` when present, applies no new inputs, and runs the
     existing renter-association, first-invoice-draft and contract steps.
   - The bare `create_lease` path without prior terms keeps its current budget-derived behaviour, for
     backward compatibility.
4. **Freeze on agreement.** Once the proforma is `agreed`, terms edits are rejected. Reopening means
   withdrawing the agreed version, which creates a new draft version and re-runs the approval check.
5. **Stage outputs.** The `approved`-stage `proposal_invoice` output no longer fires on the transition itself.
   The proforma is issued explicitly from the Proforma step.
   Migration: tenants with the output enabled keep their documents. The setting now means "allow issuing
   proformas".

## 4. UI — one form, two step sequences

The same component serves both flows. The layout follows the mockup (v10): editable terms on the left, a
sticky panel on the right that changes with the stage. **There is no Review step**: the right-hand panel is
the review.

| Flow | Steps | Right-hand panel | Primary action |
|---|---|---|---|
| Prospect (`approved` → "Prepare proforma") | Parties → Property → **Proforma** → **Approval** → **Contract** | Live proforma (lines, total due at signature, each-period recurring box, approval status, versions, billing timeline) | Send proforma v*n* → Prospect accepted / Send for approval → Create lease · issue contract & first invoice |
| Direct (standalone `/leases/create`) | Parties → Property → **Lease** → **Approval** → **Contract** | Lease summary (rent, charges and recurring fees, commission, amount billed per period), billing timeline, approval status | **Create lease & contract**, or **Send for approval** when the terms differ from the defaults |

Parties and Property are pre-filled for a prospect and shown as read-only cards. The **unit is chosen
inline** on the property card, with its availability label (§5.2); there is no separate Property step for a
prospect with several possible units.

Left column (both flows):

- **Lease:** type (residential / commercial only), start date, duration (1 / 2 / 3 years, or custom with
  an explicit end date), billing cadence, payment mode and due day.
- **Financials:** rent, deposit months and custody, advance rent months, agency commission (% or fixed).
- **Composition** (prospect only): regulatory track (registration / legalization, legalization only for
  residential rent below 500 000), stamp pages, key money (commercial).
- **Fees and discounts inline:** label, amount, fee or discount, one-time or recurring. On a direct lease
  every fee is recurring (no first invoice).

Stage behaviour (prospect):

| Stage | Terms | Panel shows | Footer actions |
|---|---|---|---|
| `draft` | Editable | "Valid 15 days from the day it's sent"; approval status (default vs proposed totals) | Cancel · **Send proforma v*n*** |
| `issued` | Locked ("revise to create v*n+1*") | Valid-until date with **Extend** (new date + reason); justification box when approval is needed | Revise terms · **Prospect accepted** (or **Send for approval**) |
| `pending_approval` | Locked | Sent to the approver, link to the approval screen | Withdraw & revise · Awaiting approval (disabled) |
| `agreed` | Locked | Accepted by the prospect, approved by the owner | Withdraw & revise · **Create lease · issue contract & first invoice** |
| created | Locked | Issued documents: contract (unsigned), first invoice from proforma v*n*, the agreed proforma; next steps (signature, first-invoice payment, activation) | Open lease |

A field changed off its default carries a **"Needs approval"** badge (rent, deposit, advance rent,
commission). The badge is a hint only: the decision is the document comparison (§6.3).

Direct lease: `draft` (editable; justification box when approval is needed) → `pending_approval` (locked,
Withdraw & revise) → created (lease + contract), or back to `draft` with the approver's note on rejection.

### 4.1 Approval screen (agency owner)

One screen for both flows, opened from the **My Work** queue (or the link in the pending panel).
Breadcrumb *My Work › Approvals › PROF-… v*n** (prospect) or *› LEASE-…* (direct).

- **Request header:** requested by, sent at; for a proforma, decide before (its valid-until date).
- **Agent's justification** (always present: it is required to send for approval).
- **Default vs proposed:** total due at signature (prospect only), amount per period, commission per period,
  each as default → proposed with the difference. The policy line reads "Any deviation from the default
  proforma (lease terms) needs approval".
- **What differs:** the line-by-line difference between the two composed documents, columns *Line ·
  Default · Proposed · Difference*, grouped as at signature / held deposit / each period / commission. It
  is generated from the comparison, not from per-term rules.
- **Context:** unit and vacancy, prospect budget, vetting result, property owner.
- **Offer history** (prospect): all versions with status (superseded, rejected) and totals.
- **Decision:** note to the agent (**required to reject**) · **Reject** · **Approve**. The right-hand side
  shows the proforma exactly as the prospect accepted it, or the direct lease summary.

Approve → proforma `agreed` (prospect) or lease and contract created (direct); the agent is notified and the
work item closes. Reject → prospect: the version is superseded with the note and a new draft version opens;
direct: the lease returns to `draft` with the note.

### 4.2 Carried over from v0.1

- **Prospect pre-fill fix.** Fetch the interested property by id when it is outside the picker's filtered
  list, load its units, and auto-select the only eligible unit.
- **Deposit source fix.** Seed cadence, mode, deposit months and advance months from
  `GET /settings/financial/effective` (`leaseDefaultsApi.getFinancialEffective()`, resolved effective), not
  the raw tenant override. Render "No deposit (agency default)" for a true zero.

## 5. Unit availability — upcoming units and reservations

### 5.1 Problem

The prospect flow currently only offers units whose status is `available`, in two places:

- the property picker: `has_available_unit=true`
- the unit picker: `status in (available, vacant)`

A unit whose current lease is about to end (notice given, or lease ending without renewal) is hidden, even
though agencies market and pre-let exactly those units. The backend already allows this: lease creation
uses **date-overlap** detection (`lease_crud.go`, "allows pre-leasing while current lease is still
active"), so a lease starting after the current one ends is accepted today. The restriction is in the UI
filters and the reservation rule.

### 5.2 Proposal — a derived availability label, not a new unit status

`Unit.Status` is a state machine (`available → reserved → rented → …`) that also drives property occupancy
(`Property.RecalculateStatusFromUnits` counts `rented`/`reserved` as occupied). Adding a stored "to be
rented" status would distort occupancy and KPIs and need transitions of its own. Instead, expose a
**derived availability** on unit reads (list + detail):

| Label | Derived when | Bookable for |
|---|---|---|
| **Available** | `status = available`, no live lease | Any start date |
| **Available from {date}** ("to be rented") | Unit occupied, but its current lease has a **formally recorded end** within the look-ahead horizon: terminated with a future move-out date, or a scheduled `move_out` event. A lease merely reaching `end_date` with auto-renewal off does **not** count (decided: the renter may still renew) | Start date ≥ the available-from date |
| **Under negotiation** | A draft lease from another prospect holds the period (§5.3) | Not bookable for the overlapping period |
| **Unavailable** | Occupied with no known end, maintenance/renovation, owner-occupied, inactive | — |

- **Read model.** Add `availability` (`available` \| `available_from` \| `under_negotiation` \| `unavailable`)
  and `available_from` (date, nullable) to the unit DTO. Compute it in the unit query from the unit's
  leases and move events; nothing new is stored.
- **Filter.** Replace `has_available_unit=true` with `availability=bookable&available_by=<date>`. That covers
  units available now plus units available by the prospect's desired move date (or by today + the
  horizon). Keep `has_available_unit` as an alias, so existing callers don't break.
- **Horizon.** A registry knob (`leasing.pre_let_horizon_days`, **default 120**). It decides how far ahead
  an upcoming unit is shown. **Override:** when the prospect's desired move date is later than today +
  horizon, the desired move date is used as `available_by` instead, so a prospect moving in later still sees
  the units that will be free by then.
- **UI.** Unit pickers and the prospect's property card show the label as a badge, e.g.
  "Available from 1 Feb 2027". Choosing an upcoming unit **defaults the lease start date** to the
  available-from date and prevents an earlier start.

### 5.3 Reservation lifecycle (with option a)

Creating the draft lease at proforma time means a unit can be held during negotiation:

- **Available unit.** The draft lease reserves it (`Unit.Reserve`, existing behaviour at draft-lease
  creation). Other prospects see "Under negotiation".
- **Upcoming unit (still rented).** `Unit.Reserve` only accepts `available` units, so the status stays
  `rented`. The hold is the **draft lease's date range**: the existing overlap check already rejects a
  second lease over the same period. The availability read model reports "Under negotiation" for that period.
- **One negotiation per unit and period** (decided). The first draft lease **blocks** competing ones: a
  second prospect can't save terms for an overlapping period on that unit until the first negotiation
  expires, is withdrawn, or is rejected. The save-terms endpoint returns a coded error
  (e.g. `UNIT_UNDER_NEGOTIATION`) that the UI localizes, naming the period and when the hold lapses.
- **No indefinite holds.**
  - An issued proforma has a **validity** (registry knob `leasing.proforma_validity_days`, **default 15**),
    printed on the document. The **agent can extend it** per proforma: a new expiry date with a reason,
    recorded on the proforma. Extending doesn't create a new version, because the terms are unchanged.
  - When it lapses, the proforma becomes `expired`. The scheduler (River, as for other periodic jobs)
    cancels the draft lease, which releases the reservation (`Unit.CancelReservation`). A pending approval
    on it lapses too.
  - Rejecting or withdrawing the prospect does the same immediately.
  - Re-issuing a new version resets the validity.
- **When the current lease is renewed instead of ending**, the upcoming unit's available-from disappears.
  An open negotiation on it is flagged to the agent (My Work), and its draft lease fails the overlap check
  at `create_lease`, so nothing is silently double-let.

## 6. Approval policy — reuse the config registry, don't add a lease-only mechanism

### 6.1 What already exists

The "when does the agency owner have to approve" question has been designed several times, and none of
those designs is built as a tenant setting:

| Where | What it says | State |
|---|---|---|
| [`financial-access-matrix.md`](../financial-access-matrix.md) §"Approval authority & escalation to owner"; `BACKLOG.md` "Payment approvals: authority limits + owner escalation" | Manager approves payouts up to a configurable limit; owner approves above it and for flagged types | Designed, PENDING |
| [`expenses/holistic-expense-handling-proposal.md`](../expenses/holistic-expense-handling-proposal.md) | Per-tenant expense auto-approve threshold; per-tenant second-approver threshold for ledger adjustments (500 000) | Open question / hard-coded |
| [`customizations/01-framework-proposal.md`](../../customizations/01-framework-proposal.md) §"Approval workflow framework" | Generic `tenant.approval_policies` + `tenant.pending_approvals` tables | Designed, not built |
| [`create-lease-inputs-and-first-invoice-design.md`](../../../architecture/create-lease-inputs-and-first-invoice-design.md) §5a (v0.8) | A lease-only knob set and a `lease_override_approval` sidecar | Designed, not built |

In code there are only hard-coded or per-record controls: `ledger_adjustment_service.go`
(`secondApproverThresholdDefault = 500 000`), `AutoApproveThreshold` on the transaction/commission service
configs, the binary `disbursements:approve` permission, every expense going draft → `pending_approval`, and
a per-schedule `auto_approve` on recurring expenses.

What **is** built is the configuration platform those designs should sit on:

- the typed knob registry (`internal/shared/customizations/registry.go`) with an **`approvals` group**
  (`GroupApprovals`) that has no knobs yet;
- L0 → L1 (country) → L2 (tenant) resolution, version history and rollback;
- `GET /settings/config/schema` (schema-driven forms), `GET /settings/config/effective` (every knob resolved
  with its `group`, `level` and `origin`), `PATCH /settings/config` (validated, versioned write);
- the Settings UI's Approvals placeholder.

### 6.2 Decision

The approval policy is an **ordinary registry knob in the `approvals` group**. No new policy table (this
supersedes `01-`'s `tenant.approval_policies` and §5a's bespoke knob set). Lease terms are the first
consumer, for both the proforma and the direct lease; payouts, expenses and ledger adjustments follow as
further knobs in the same group.

Knob shipped in this PR:

| Key | Type | L0 default | Meaning |
|---|---|---|---|
| `approvals.lease_terms.mode` | enum `any_change` \| `off` | **`any_change`** | `any_change`: a lease whose terms differ from the default terms needs agency-owner approval, in the prospect and the direct flow. `off`: no approval |

Fixed rules (not knobs):

- **Who approves:** holders of `leases:approve_terms` (granted to `agency_owner`). Routing is
  the RBAC grant; there is no approver-role knob to keep in sync with it.
- **Justification** is required to send for approval. A **note** is required to reject.
- **No L3 override.** An entity-level approval rule would let a single property or owner opt out of the
  agency's control. The knob is tenant-wide.
- **Lease imports** (the bulk import processors) don't go through approval: they record existing leases.

Follow-up knobs in the same group (tracked, not in this PR): `approvals.payouts.manager_limit` (+ flagged
types), `approvals.expenses.auto_approve_below`, `approvals.ledger_adjustments.second_approver_from`
(replacing the hard-coded 500 000).

### 6.3 How a deviation is detected — compare documents, not line items

There is **no per-term rule**. The server composes the lease terms **twice** with the same engine:

1. **Default terms:** the resolved L0 → L2 settings (deposit and advance months, fee catalog, commission
   rule), no per-lease overrides, no custom fees or discounts. Inputs that have no agency default (dates,
   duration, regulatory track, stamp pages, key money, service charges) take the agent's values on both
   sides, so they never count as a deviation by themselves.
   - **Rent:** for a prospect, the default is the unit's **listing rent**, so a negotiated rent is a
     deviation. For a **direct lease**, rent is not an agency default (a migrated lease carries its actual,
     often historical, rent): the default terms are composed **at the lease's own rent**. Only changes to
     agency settings (commission, deposit, fees, discounts, custom fees) trigger approval.
2. **Proposed terms:** the draft lease as the agent set it.

Each composition is reduced to a **terms snapshot**, a list of `(section, line code, amount)`:

| Section | Prospect | Direct |
|---|---|---|
| At signature (the proforma lines) | ✓ | — (no first invoice) |
| Held deposit (stated on the contract) | — (it is a proforma line) | ✓ |
| Each period (rent, service charges, recurring fees) | ✓ | ✓ |
| Commission per period | ✓ | ✓ |

**Deviation = the two snapshots differ.** One equality check decides; there is nothing to configure per line.
Deposit or advance rent other than the default (2 × rent) changes the proforma and is caught like any other
difference. On a proforma, a rent change is caught through every line that depends on rent. The line-by-line difference is
kept only to **show** the approver what changed (§4.1).

Comparing the full snapshot, not just the totals, means offsetting changes (e.g. a lower rent with a higher
deposit) can't cancel out.

### 6.4 One mechanism for both flows

The approval is built once in the rental application layer and used by both flows:

- **`LeaseTermsApproval` service:** `Evaluate(lease) → {required, snapshot_default, snapshot_proposed, diff}`
  (reads `approvals.lease_terms.mode` through the resolver), `Request(subject, justification)`,
  `Decide(subject, decision, note)`.
- **Subject:** the thing being approved, behind one small interface with two implementations:
  - prospect: the **proforma version** (`pending_approval` → `agreed`, or superseded with the note);
  - direct: the **draft lease** (`pending_approval` → created with its contract, or back to `draft`).

  Both store the same approval record: snapshots, diff, justification, decision, who decided and when. No
  generic `pending_approvals` table yet; it is built when a second consumer (payouts) needs a shared queue.
- **My Work:** one `WorkItemApprovalReader` port on `GetMyWorkItems` (`reporting/my_work_items_service.go`,
  additive reader pattern) returns both kinds with `LinkEntityType="lease_terms_approval"` and the subject
  type, opening the same approval screen.
- **Events:** `lease_terms.approval_requested` and `lease_terms.approval_decided` (payload carries the
  subject type and id), bound to a JetStream stream subject; notifications alert the approver and, on
  decision, the agent.
- **Read:** the proforma preview / save-terms responses and the direct-lease preview carry
  `approval: {required, mode, totals: {default, proposed}, diff: [{section, line, default, proposed, difference}]}`,
  so the UI never recomputes the policy.
- **Decide** (no action verbs, permission-gated to `leases:approve_terms`):
  - prospect: `PATCH /prospects/{id}/proforma/versions/{v}` with `{"approval": {"decision": "approved" | "rejected", "note": "…"}}`;
  - direct: `PATCH /leases/{id}` with the same `approval` body. On approval the contract is generated.

  Errors are coded (`APPROVAL_JUSTIFICATION_REQUIRED`, `APPROVAL_NOTE_REQUIRED`, `APPROVAL_NOT_PENDING`) and
  localized by the UI.
- **Settings UI:** the Approvals group renders the knob through the schema-driven form, replacing the
  placeholder.

### 6.5 As built (prospect flow)

Where the implementation differs from §6.3–6.4:

- **Comparison.** Both compositions go through the first-invoice preview engine. The proposed side is the
  draft lease as saved; the default side is a sample composition at the default rent with no per-lease
  overrides. Lines are compared **by code** on their totals.
  - Inputs with no agency default are carried onto the default side: the lease term, catalog quantities
    (stamp pages), and the amounts of fees whose catalog amount is negotiated or empty (key money,
    service charges). An amount override of a priced catalog fee is a deviation.
  - **Rent:** the default is the unit's listing rent (`market_rent`). When the unit has none, the lease's
    own rent is used, so rent is not compared. KCRA units have no listing rent today.
  - **Recurring custom fees and discounts** are always a deviation (the agency has no default for them).
  - **Commission:** a lease-scope commission rule is a deviation. The default commission is the authored
    rule for the property / unit / engagement or, when none, the active rental engagement's rate, which
    is what billing applies. The form saves a lease-scope rule only when the agent changes the value.
- **Read shape.** `approval: {required, mode, diff: [{section, code, label, default, proposed, detail}]}`
  on `GET /prospects/{id}/proforma`. Sections: `first_payment`, `each_period`, `commission`. No totals
  object: the approver screen reads the version's snapshot total.
- **Permission:** `leases:approve_terms`, granted to `agency_owner` (role catalog, YAML templates, and a
  migration for existing tenants). `agency_admin` passes through `*:*`.
- **My Work:** the approval reader returns items with `source = "approval"`, `link_entity_type = "prospect"`
  and the prospect id.
- **Errors:** a decision on a version that is not pending returns `PROFORMA_INVALID_TRANSITION`.
- **One PDF per agreed version.** Agreement generates the `proposal_invoice` PDF with a new-version flag that
  skips the per-prospect dedupe, so each agreed version keeps its own document.
- **Not built yet:** the direct-lease subject, the `lease_terms.approval_*` events and notifications.

## 7. Delivery plan

**One PR**, built as the increments below (one or more commits each).

| # | Increment | Layer | Depends on |
|---|---|---|---|
| 1 | Form layout per §4: two step sequences, no Review, inline unit choice and fees, live right-hand panel and billing timeline; residential/commercial; 1/2/3-year or custom duration; prospect pre-fill fix; deposit effective-source fix | FE | — |
| 2 | Unit availability read model (`availability`, `available_from`, `availability=bookable&available_by`), `leasing.pre_let_horizon_days`, picker badges + start-date default, and the "Under negotiation" label for a unit held by an open proforma (from increment 6) | BE + FE | — |
| 3 | Deliverable B1 — proforma composed by the engine from a lease; retire hardcoded `proforma_assembler` math and the prospect-scoped `invoice` output | BE | — |
| 4 | Per-lease composition inputs (§3.2.2): fee overrides honoured by `composeFees`, custom fees/discounts as first-payment lines, "no first invoice" for direct leases | BE | — |
| 5 | Draft lease at proforma time: save-terms endpoint, proforma versions + states, `create_lease` finalizes the existing draft, freeze on agreement; direct lease saved as draft, then lease + contract | BE + FE | 1, 3, 4 |
| 6 | Proforma validity + extension, expiry job (River) releasing the reservation; `leasing.proforma_validity_days`. **Built** (v0.7); the "Under negotiation" availability label moved to increment 2 | BE + FE | 5 |
| 7 | Approval (§6), both flows: `approvals.lease_terms.mode`, `LeaseTermsApproval` (snapshot comparison), proforma and direct-lease subjects, justification, approver screen, decide endpoints, events + notifications, My Work reader, Settings Approvals form | BE + FE | 5 |

Increments 1–4 are independent. 5 is the pivot that delivers the proforma-first flow.

## 8. Decisions

| # | Question | Decision |
|---|---|---|
| 1 | Proforma validity | **15 days** by default (`leasing.proforma_validity_days`), **extendable by the agent** per proforma (§5.3) |
| 2 | Pre-let horizon | **120 days** by default (`leasing.pre_let_horizon_days`); a later **desired move date overrides** it (§5.2) |
| 3 | Upcoming signal for active leases | **Only once notice is formally recorded** (termination with a future move-out, or a scheduled move-out). A lease ending without renewal doesn't count by itself (§5.2) |
| 4 | Concurrent negotiations on one unit | **Block.** The first draft lease holds the unit/period until it expires, is withdrawn or is rejected (§5.3) |
| 5 | Proforma in standalone `/leases/create` | **No.** A direct lease has no proforma and no first invoice; it generates the lease and its contract (§1, §4) |
| 6 | Review step | **Dropped.** The right-hand panel is the review (§4) |
| 7 | Prospect with several possible units | **No Property step.** The unit is chosen inline on the property card (§4) |
| 8 | Fees | **Inline** in the terms column (§4) |
| 9 | Lease type / duration | Residential or commercial only; 1, 2 or 3 years, or custom with an end date (§4) |
| 10 | Approval rule | A proforma (or direct lease) that **differs from the default one** needs agency-owner approval (`approvals.lease_terms.mode = any_change`). Detected by comparing the two composed documents, **not per line item**; deposit and advance rent count through the document (§6.3) |
| 11 | Approval settings home | **Registry knobs in the `approvals` group**, shared later by payouts, expenses and ledger adjustments; no lease-only mechanism, no new policy table (§6.2) |
| 12 | Justification / rejection note | Both **required** (§6.2) |
| 13 | Backend composition gaps | Fixed **in the same PR** (§3.2.2) |
| 14 | Delivery | **One PR** (§7) |
| 15 | Direct lease | **Same approval, same mechanism** (§6.4), but rent is not a default: approval only when agency settings change (commission, deposit, fees, discounts, custom fees). Lease and contract are created after approval |
| 16 | Lease imports | **No approval** (§6.2) |
