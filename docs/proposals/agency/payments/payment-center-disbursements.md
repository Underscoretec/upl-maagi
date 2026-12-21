# Payment Center — async-aware revamp aligned to the Owner journey spec

**Date:** 2026-05-24
**Status:** **Partly superseded (2026-12-09).** The payee types, the `Disbursement` aggregate and its status machine still hold. The screen layout (tabs by payee type), the vendor and renter payment endpoints and the payee search are superseded by `docs/architecture/payment-center-architecture.md` (tabs Funds, Payables, Batches, Approvals and exceptions, History; vendors paid for approved bills; `POST /payments/vendor` removed). Originally: **Approved — Option B (disbursement-centric)** chosen. Phase 1 implementation tracked under `docs/implementation/agency/payments/payment-center-disbursements/`.
**Severity:** P1 — operator UX + product clarity. The current surface conflates the analytical view (which belongs on Aperçu Financier) with the operational disbursement workflow (which is fundamentally **multi-step async**, not the single-shot "Record Payout" the modal implements today). The Payment Center is also the single place agents disburse to **owners, vendors, renters (security deposit returns / overpayment refunds), and tax authorities** — not owner payouts alone. Without alignment to the spec, every workflow built on top will mis-model what the agency actually does.

## Revision History

| Date | Change |
|------|--------|
| 2026-05-24 | Initial entry. User flagged two related complaints: (a) the Payment Center surface is underbuilt — actions, lists, and workflows expected at an operational "payment center" are missing or stubbed; (b) the KPIs displayed at the top of the Payment Center come from `paymentCenterKPI` but include cards that aren't relevant to payment processing (they belong on Aperçu Financier instead). Pair this with `payment-center-record-payment-broken.md` — the same surface has a functional defect on the record flow itself. |
| 2026-05-24 | **Scope expanded (round 1).** User asked to anchor the revamp to the original specs (`docs/specifications/000-MAAGI_SPECIFICATIONS-v2.md` §"The Owner's journey", subsections a.1 + a.2) and to treat payments as **fundamentally async** — once initiated, additional events (bank deposit, bank confirmation, accountant validation, statement attachment) must occur before a payout is "complete". Also requested: capture owner banking info in a way that lets the disbursement method (which account, which method) be properly recorded; design for **multi-agency genericity** — KCRA is the first agency but the platform must accommodate workflow variants per tenant; present **2 alternate UX designs** (document-centric vs payout-centric) so we can pick the mental model before coding. This revision adds the spec anchor, the payout lifecycle, the multi-agency notes, the banking-info touch-points, and the two designs. |
| 2026-05-24 | **Scope expanded (round 2).** User clarified that (a) the Payment Center is the single surface for **all outbound disbursement types** — owner payouts, vendor payments, renter reimbursements (security deposit returns, overpayment refunds), tax-authority remittances, misc operational expenses — not owner payouts alone; (b) owners can receive payouts via **any** supported disbursement method (bank transfer, check, cash, mobile money, bank deposit, …), and the agent must be able to pick whichever is available for that specific owner. The entity model needs to be polymorphic by payee_type and flexible by method; payment destinations need to be richer than just a bank account row. Requested a **comprehensive design** that covers Phase 1 in implementation detail. This revision broadens "owner payout" → "disbursement" across the doc, introduces a unified `Disbursement` aggregate and a polymorphic `PaymentDestination` entity, updates both designs A and B to operate on the broader scope, and adds an end-to-end Phase 1 spec (schema + Goose migrations + domain model + service API + REST API shape + UI changes + migration of existing OwnerPayout calls). |
| 2026-05-24 | **Approved — Option B locked.** User picked the disbursement-centric design. Doc relocated to `docs/proposals/agency/payments/payment-center-disbursements.md` (out of `bug-fixes/`). REST API simplified per RESTful convention: `PATCH /api/v1/disbursements/:id/transition` collapsed to `PATCH /api/v1/disbursements/:id` (the body carries `action` + payload — matches how PATCH already partial-updates state elsewhere in the API, e.g. `PATCH /api/v1/owners/:id/bank-accounts/:id`). Implementation plan + progress tracker created under `docs/implementation/agency/payments/payment-center-disbursements/`. Banking-details capture gap (owner create form had zero banking fields) addressed as a separate Phase 1 prerequisite — backend CRUD already exists, only the UI was missing. |
| 2026-12-09 | Partly superseded by `docs/architecture/payment-center-architecture.md` (agency workflows wave 2): tabs reorganised around funds, batches with a funding plan, approvals and exceptions, recovery plans, vendor payments of approved bills. The domain model here still applies. |

---

## Scope — all outbound disbursement types

The Payment Center is the single agent surface for **every outbound payment** the agency makes. Each type shares the same async lifecycle and bank-deposit/confirmation paperwork — what differs is the payee, the source of the amount, and the linked artefact (statement, invoice, expense, tax notice…).

| Disbursement type | Payee | Amount source | Linked artefact | Cadence |
|---|---|---|---|---|
| **Owner payout** | Owner | Net of statement (rent collected − commission − expenses) | Owner statement (monthly, per owner or per property) | Wave (KCRA: 11/20) + exceptional |
| **Vendor payment** | Vendor (contractor, security, cleaning, legal…) | Vendor invoice / accepted estimate | Expense record (`expense.id`) | On approval (no fixed cadence) |
| **Renter reimbursement** | Renter | Security deposit minus end-of-lease deductions, OR overpayment refund | Lease end-account / overpayment audit row | On lease close (~30 days per spec) + on overpayment detected |
| **Tax remittance** | Tax authority | Quarterly property-tax installment (per spec §"Specific case of property taxes") | Property tax notice + installment row | Quarterly (Mar 15 · Jun 15 · Sep 15 · Dec 15) |
| **Misc / operational expense** | Anyone (one-off) | Operator-entered amount | Free-text notes; optional `expense.id` | Ad hoc |

All five share the **same lifecycle** (`draft` → `pending_signature` → `deposited` → `confirmed` → `validated` plus terminal `cancelled` / `failed`), the **same multi-agency configuration knobs** (wave schedule, signing rules, bank confirmation channel), and the **same banking/destination plumbing** (a payee has N payment destinations of mixed kinds; the operator picks one at disbursement time).

> **Out of scope for the Payment Center**: inbound payments from renters (rent collection). Those have their own surface (lease detail page's quick-record + the legacy combo importer for historical data) and a different actor (renter pays the agency, vs the agency pays out). They're related by lifecycle pattern but the Payment Center keeps its identity as the **outbound** hub.

---

## Spec anchor — The Owner journey (excerpt from §a.2)

> Every month, the owner receives his rent, by bank transfer, cheque deposit or cash payment, **into one or more bank accounts that he communicates to us**.
>
> Transfers are made by **wave of owners**, according to the rents actually collected. Transfers are made **twice (02) a month (on the 11th and 20th of each month)**. In exceptional cases, **individual transfers** may be made according to the needs of certain owners.
>
> Each rent transfer is supported by a detailed **statement of account** (monthly statement) showing all receipts and expenses incurred for each owner over the reference period. Some owners with multiple properties want the statement issued **separately per property**.
>
> Each transfer is accompanied by a document called a **"transfer order"**, listing the owners concerned by name, the references of their bank account(s) and the amounts to be transferred. The transfer order is generated in **two original copies**, **signed and sealed by the IA Director**, and **deposited with the bank**, which **unloads the second copy**.
>
> Once the transfer order has been deposited, the accountant **validates each transfer in the application** and **attaches the downloaded copy to each owner's statement**, to justify the effectiveness of the transfer.
>
> Owners must have **access to the application via a dedicated interface**, where they can consult their account balance at any time. They must be able to see the status of their management in real time: tenants, amounts collected, expenses incurred, sums paid out, etc.

The current "PostOwnerPayout — instant single-shot" model captures step 5 (validation) in isolation and treats it as the whole flow. That's the core mismatch.

## Spec anchor — Owner-related expenses (excerpt from §"Owner-related expenses" + §"Specific case of property taxes")

> Managing a property involves huge expenses that the IA incurs on behalf of the owner:
> - Work, after an estimate has been validated by the owner;
> - Deduction of management fees;
> - Payment of various service providers: **security guards, cleaning staff**, etc;
> - **Legal fees**: bailiff's fees, costs of registering deeds with the courts, costs of withdrawing decisions, costs of enforcing court rulings, etc.
> - **Property taxes** at the various tax departments.
> - Various other expenses.
>
> All these expenses, deducted from the amounts collected, are used to draw up the owner's monthly statement, and the balance is paid to him or her.
>
> Property tax: amount **must be paid in four equal installments** by the following deadlines: **March 15** (1st), **June 15** (2nd), **September 15** (3rd) and **December 15** (4th). Late payment incurs a 10% penalty.

And from §"Tenant tracking" on renter reimbursements:

> Once the exit inventory has been carried out, the tenant's final account is drawn up by deducting from his **security deposit** the estimate for the repair work validated by himself, unpaid SODECI and CIE invoices, unpaid rent and unpaid rental charges, if any.
>
> Contractually, the IA has **thirty (30) days** to **reimburse the tenant's security deposit** or balance of account.

These three classes (vendors, tax authorities, departing renters) all share the same outbound-payment shape as owner payouts. Modelling them separately would multiply UI surfaces and force operators to learn three slightly different workflows for the same paperwork.

---

## Async payout lifecycle (derived from the spec)

Five canonical states a payout transitions through. Whichever design we pick (A or B below), the lifecycle is the same — only the entity that *owns* the state differs.

| # | State | What it means | Trigger | Who acts |
|---|---|---|---|---|
| 1 | **`draft`** | Operator has selected an owner + amount + bank account but hasn't committed to the upcoming wave. | Operator builds the payout selection. | Accountant / agency admin |
| 2 | **`pending_signature`** | Transfer order document has been generated and awaits the Director's signature + seal. | "Generate transfer order" action. | Director |
| 3 | **`deposited`** | Signed/sealed transfer order has been deposited with the bank; awaiting bank confirmation. | Operator marks "Deposited at bank" + uploads scan of the deposited document. | Bank (offline) |
| 4 | **`confirmed`** | Bank has stamped the second copy ("unloaded") confirming execution. | Operator uploads the stamped bank copy. | Bank → Operator |
| 5 | **`validated`** | Accountant has validated the transfer in the app AND attached the stamped copy to the owner's statement. | Validation action; statement attachment. | Accountant |

Plus two terminal off-path states:
- **`cancelled`** — withdrawn before deposit (no money moved)
- **`failed`** — bank rejected (with a reason code); operator can re-attempt by creating a new payout

The ledger entry for the owner's net payout should be created at **step 3 (`deposited`)**, not step 1 (draft) — because that's when funds have actually left agency control. Posting earlier inflates "amount paid to owners" before bank confirms.

---

## Multi-agency genericity

KCRA's workflow is **one shape**, not the shape. The platform must let each tenant configure:

| Variant | KCRA today | Other tenants might want |
|---|---|---|
| Wave schedule | Twice per month: 11th + 20th | Weekly · last-business-day · on-demand only · custom cron |
| Wave grouping rule | All eligible owners on each date | By owner segment · by property region · by amount threshold |
| Transfer order signing | Director signs+seals physical document | Single signer · multi-signer · digital signature only · no signing step (small agencies) |
| Bank confirmation channel | Manual: operator uploads stamped scan | File feed (CSV/XML from bank) · API webhook · ISO20022 pain/camt messages |
| Statement granularity | Per owner (consolidated) OR per property (split) | Per property always · per owner always · operator chooses at runtime |
| Exceptional individual transfers | Allowed any time | Allowed · disallowed · requires admin approval |

**Implication for this revamp**: the state machine + entities are tenant-agnostic; the *cadence and approval rules* live in tenant settings. Don't hardcode "11th + 20th" — express it as a `payout_wave_schedule` config on the tenant (or per the agency module's settings table). Same for "two signed copies"; some agencies will have one or zero.

---

## Unified entity model — Disbursement + PaymentDestination

The codebase today has type-specific entities (`OwnerPayout`-ish call in the handler, `Expense` for vendor accruals, `BankAccount` only for owners) and method-specific assumptions baked into both UI and backend (the modal asks for "amount" with bank_transfer implied). To support all five disbursement types × all six methods cleanly, two new aggregates:

### `financial.disbursement` (polymorphic, replaces type-specific payout calls)

```
Disbursement
├─ id, tenant_id, created_by, created_at, updated_at
├─ payee_type      enum('owner' | 'vendor' | 'renter' | 'tax_authority' | 'other')
├─ payee_id        UUID            -- FK varies by payee_type (resolved at read time)
├─ payee_snapshot  JSONB           -- frozen display name + reference at create time
├─ amount          Money
├─ method          enum(...)       -- bank_transfer, check, cash, mobile_money_*, bank_deposit, ...
├─ destination_id  UUID NULL       -- FK to financial.payment_destination, NULL for cash/in-person
├─ destination_snapshot JSONB      -- frozen destination at create time (so later edits don't rewrite history)
├─ reference_period_start/end DATE -- e.g. "May 2026" for owner payouts; NULL for ad hoc
├─ linked_artefact_type enum NULL  -- statement | expense | tax_notice | lease_close | overpayment | none
├─ linked_artefact_id   UUID NULL
├─ wave_id         UUID NULL       -- nullable batch / wave grouping; NULL for exceptional individual
├─ status          enum            -- draft | pending_signature | deposited | confirmed | validated | cancelled | failed
├─ notes           TEXT
├─ -- lifecycle audit:
├─ pending_signature_at  TIMESTAMPTZ NULL
├─ deposited_at          TIMESTAMPTZ NULL
├─ deposit_document_id   UUID NULL  -- scan of the deposited transfer order
├─ confirmed_at          TIMESTAMPTZ NULL
├─ confirmation_document_id UUID NULL  -- bank's stamped copy
├─ validated_at          TIMESTAMPTZ NULL
├─ validated_by          UUID NULL
├─ cancelled_at, cancel_reason, failed_at, failure_reason
```

One table. Polymorphic payee. Polymorphic linked artefact. Status lives on each row.

### `financial.payment_destination` (polymorphic, generalises `financial.bank_accounts`)

```
PaymentDestination
├─ id, tenant_id, created_at, updated_at, created_by
├─ payee_type, payee_id              -- matches Disbursement's payee
├─ destination_kind enum             -- bank_account | mobile_money | cash_pickup | check_to_payee | wire_swift | other
├─ display_label    VARCHAR          -- human-friendly: "NSIA ****4321" or "Wave +225 07 00 00 01"
├─ is_primary       BOOL             -- default destination if operator doesn't pick
├─ is_verified      BOOL
├─ verification_method, verified_at
├─ -- kind-specific JSONB blob (one column, schema-validated per kind):
├─ details JSONB
│    ├─ bank_account:    { bank_name, account_holder, account_number, swift, iban, bank_branch_code }
│    ├─ mobile_money:    { provider: "wave|orange|mtn|moov", phone_number, registered_name }
│    ├─ cash_pickup:     { location, contact_name, hours, notes }
│    ├─ check_to_payee:  { payee_name_on_check }  -- when it differs from legal name
│    ├─ wire_swift:      { intermediary_bank, charges_party: "OUR|BEN|SHA" }
│    └─ other:           { free_form: TEXT }
├─ active BOOL                       -- soft-delete (don't break historical disbursement_snapshot links)
```

One destination row per (payee, method/account combination). One owner can have:
- Primary NSIA bank account
- Secondary SGCI bank account
- Wave mobile money number
- Cash pickup at Cocody branch on the 15th

Operator picks one at disbursement time. Method enum is derived from `destination_kind` by default; can be overridden (e.g. operator chooses cash even though owner also has a bank account on file).

**Migration story**: existing `financial.bank_accounts` rows for owners get migrated 1:1 into `financial.payment_destination` rows with `payee_type='owner', destination_kind='bank_account'`. The old table can stay for a release as a fallback view; new writes go to `payment_destination`. Goose migration handles the copy.

### Why one table per concept (not per type)

- Polymorphism via discriminator (`payee_type` / `destination_kind`) keeps queries simple ("show all disbursements pending bank confirmation across all payee types in one list")
- Reports that span types (e.g. cash-flow forecast: "next 30 days outbound = pending owner payouts + pending vendor payments + upcoming tax installments") become trivial joins
- One UI form template, one API contract, one set of state-machine transitions
- New payee types (e.g. insurance company, employees) only need a new enum value + a payee resolver — no new tables

### What we keep

- `financial.transactions` continues to be the immutable ledger event log — a successful `deposited` transition emits ONE rent_collection/owner_payout/expense_payment transaction (depending on type), and the projector renders ledger entries as today.
- `financial.expenses` continues to drive vendor payment amounts — disbursement rows with `linked_artefact_type='expense'` point back to the expense for the amount source.
- Existing `payment_batch_service.go` (in both financial and owner modules) is the closest precedent for wave/batch grouping — reuse rather than rebuild.

---

## Chosen design — Option B (disbursement-centric)

Both designs were drafted; **Option B was chosen**. Design A (document-centric) is preserved below as a considered alternative for reference.

Both share the lifecycle from §"Async payout lifecycle" and the multi-agency configuration knobs. They differ in **what the operator clicks on** as the primary unit of work.

### Design A — Document-centric (NOT CHOSEN — kept for reference)

**Mental model**: the operator's day-to-day artefact is the **transfer order document**, exactly like the paper world. The Payment Center home screen lists transfer-order documents by status. Clicking a document opens its detail view showing the included disbursements as line items — regardless of payee type, so a single document can mix owner payouts, vendor payments, and a renter reimbursement if they're all going to the same bank on the same day.

**Primary surface**: a list of transfer order documents.

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│ Centre de Paiement                                            [+ Nouvel OV]     │
├─────────────────────────────────────────────────────────────────────────────────┤
│ STATUS    │ DATE       │ LINES                          │ TOTAL       │ ACTIONS │
├─────────────────────────────────────────────────────────────────────────────────┤
│ Draft     │ 2026-06-11 │ 23 owners                      │ 12,450,000  │ Edit    │
│ Signature │ 2026-05-20 │ 18 owners + 4 vendors          │ 11,310,000  │ Sign    │
│ Deposited │ 2026-05-11 │ 25 owners + 1 renter refund    │ 14,510,000  │ Upload  │
│ Confirmed │ 2026-04-20 │ 22 owners + 6 vendors + 1 tax  │ 13,720,000  │ Validate│
│ Validated │ 2026-04-11 │ 24 owners                      │ 13,000,000  │ View    │
└─────────────────────────────────────────────────────────────────────────────────┘
```

Line drill-in shows mixed types with kind icons (owner / vendor / renter / tax / other):

```
Detail for "OV-2026-05-11":
├─ 👤 Kouassi R.M.E.   540,000   NSIA ****4321        [bank_transfer]  ✓
├─ 👤 Diabaté A.       380,000   SGCI ****0987        [bank_transfer]  ✓
├─ 🛠 Sécurité Plus   1,250,000  Wave +225 07…       [mobile_money]   ✓
├─ 👤 Tchimou K.       690,000   NSIA ****1122        [bank_transfer]  ✓
├─ ↩ Ndiaye (refund)   600,000   Check #C-2026-…      [check]          ✓
└─ 🏛 DGI 1er Trim. 1,890,000   DGI Treasury         [bank_transfer]  ✓
                                                      TOTAL 5,350,000
```

**Transitions are batch-level**: when the operator clicks "Confirmed" on the document, every line transitions together. Per-line failure surfaces as a flagged sub-item but the batch is the unit.

**Pros**:
- Matches the paper workflow exactly — operators trained on the paper process map their existing mental model 1:1
- Director signing is naturally a batch action (one document, one signature)
- Audit story is simple: "transfer order #123 has this lifecycle history; here are the 30 lines included (mixed types)"
- Easy to print the document at any stage
- A single bank deposit can clear many types in one go — matches what banks actually accept

**Cons**:
- Exceptional individual transfers (spec mentions these) are awkward — they become "batches of size 1" cluttering the list
- Per-payee status is implicit (derived from the batch's status) — harder to answer "what's the state of Mr. X's May payout?" or "is vendor invoice #INV-42 paid?" without drilling into batches
- Owners' portal view ("real-time access to disbursements") has to reconstruct per-payee state by querying batches
- Vendor / renter / tax workflows often have urgency the wave doesn't accommodate (a 30-day refund deadline; a quarterly tax penalty if you miss the 15th) → forcing them through the wave document feels rigid

**Best for**: agencies that strictly follow the wave model with mixed-type batches once cadence (KCRA today). Small to medium tenant count.

### Design B — Disbursement-centric (CHOSEN — implementation in flight)

**Mental model**: each disbursement (owner payout, vendor payment, renter refund, tax remit, misc) is its own entity going through the lifecycle. The Payment Center home screen lists disbursements with tab/filter chips for type. An optional "Group into transfer order" action selects N disbursements (of any type mix) and prints/persists a transfer-order document for the bank-deposit step. Each line carries its own status.

**Primary surface**: a list of disbursements, with type filter chips + grouping (wave / batch / status / due-date).

```
┌────────────────────────────────────────────────────────────────────────────────┐
│ Centre de Paiement          [+ Nouveau versement] [⊞ Préparer vague Mai-20]   │
│ Type: [Tous ✓] [Propriétaire] [Fournisseur] [Locataire] [Fisc] [Autre]        │
│ Statut: [Tous ✓] [À signer] [Déposé] [Confirmé] [Validé] [Exception]          │
├────────────────────────────────────────────────────────────────────────────────┤
│ TYPE │ PAYEE             │ AMOUNT   │ DESTINATION    │ METHOD     │ STATUS    │
├────────────────────────────────────────────────────────────────────────────────┤
│ 👤   │ Kouassi R.M.E.   │  540,000 │ NSIA ****4321  │ Virement   │ Déposé    │
│ 👤   │ Diabaté A.       │  380,000 │ SGCI ****0987  │ Virement   │ Confirmé  │
│ 🛠   │ Sécurité Plus    │1,250,000 │ Wave +225 07…  │ Mobile-M.  │ À signer  │
│ 👤   │ Tchimou K.       │  690,000 │ Cash — Cocody  │ Espèces    │ Brouillon │
│ ↩    │ Ndiaye (refund) │  600,000 │ Chèque #C-…    │ Chèque     │ À signer  │
│ 🏛   │ DGI 1er Trim.    │1,890,000 │ DGI Treasury   │ Virement   │ Validé    │
│ 👤   │ Niamba D.        │1,200,000 │ Wave +225 05…  │ Mobile-M.  │ Exception │
└────────────────────────────────────────────────────────────────────────────────┘
                         [Bulk: Sign · Deposit · Confirm · Cancel]
```

The "Préparer vague Mai-20" button opens a workspace to assemble the next wave: filter by type + amount threshold + due date, pre-compute amounts from statements/expenses/notices, generate the consolidated transfer order document on demand. The document is a *report* (PDF + persisted record) over the selected disbursements — not the primary entity.

**Transitions are per-disbursement** but can be applied to a selection (bulk action toolbar). Status lives on each row.

**Pros**:
- Exceptional individual transfers are first-class — same UX as wave transfers, just `wave_id IS NULL`
- Per-payee status is direct: one query, one row per disbursement; owner portal trivially filters by `payee_id`
- Mixed types in one list: an operator chasing the end of the day can see "what's still pending" across owners, vendors, refunds, and tax remits without switching surfaces
- Multi-agency flexibility: agencies that don't do waves at all just see a flat list; agencies with weekly cadence see the same list grouped by week
- Easier to evolve: adding new payee types (insurance, employees) or new methods (crypto, instant SWIFT) doesn't require re-thinking the document
- Per-method flexibility built in: an owner with both a bank account and a Wave number can receive May via Wave (cash flow timing) and June via bank transfer (preferred) without forcing the agency to maintain a parallel "Wave payouts" workflow
- Urgent items (a 30-day-deadline refund, an imminent tax penalty) can be created as standalone disbursements and processed immediately, outside the wave cadence

**Cons**:
- More state per row to persist (status, method, destination snapshot, wave_id, signature_id, deposit_doc_id, confirmation_doc_id, validated_by)
- The "transfer order document" becomes a generated artefact rather than an entity — agencies who think of the document as the unit of work need to be onboarded to a new mental model
- Bulk actions UX has to be solid (multi-select, "apply transition to all", reconcile per-row failures with clear error surfacing)
- Operators with very high disbursement volume need filter + sort + saved-view affordances; a flat list of hundreds of rows is unmanageable without them

**Best for**: long-term scalability, multi-agency support, owners-portal real-time visibility, mixed-type day-to-day operations.

### Recommended pick

**Design B** — disbursement-centric. With the expanded scope (vendors, renters, tax authorities mixed with owner payouts), B is the only design that handles the cadence-mismatch cleanly: owner payouts follow waves, vendor invoices come whenever the work is done, tax remits hit quarterly deadlines, renter refunds have a 30-day SLA. Forcing all of these through a single document-as-batch workflow (Design A) either rejects urgent items from the wave or forces every disbursement to wait for the next document. B treats the document as a generated artefact over a selection, which keeps the operator free to act per item when needed and to batch when convenient.

B also makes multi-agency variants drop into the same surface (the "wave" becomes a tenant-configurable group key), and naturally supports the spec's "exceptional individual transfers" without special-casing. Owner-portal real-time visibility is a one-query-per-row read.

The cost of B (more state per row) is exactly the state that's already needed to honour the lifecycle correctly — it has to live somewhere. Putting it on the disbursement (B) vs putting it on the batch and forcing operators to drill into a batch to see per-payee detail (A) is just a question of where it surfaces in the UI; the underlying data is the same.

If the user disagrees, A is a clean fallback — but the "exceptional individual transfers", the mixed-cadence types (vendor / renter / tax), and the owner-portal real-time visibility will all feel awkward under A.

---

## Out of scope for this revamp (separate items)

- **B7 — Check-clearing intermediate status (`awaiting_clearance`)**. Touches the same lifecycle but for *inbound* payments from renters paying by check, not outbound payouts to owners.
- **B6 — Per-installment audit panel on rent_payment detail**. Already a follow-up of Bug B Phase 2.
- **B2 — Account ledger batch operations**. Different surface (the read-mostly ledger view), different scope.
- **Aperçu Financier**. Stays analytical. Should not gain operational verbs.
- **Renter-portal "I paid" surface**. Same lifecycle theme but different actor; warrants its own proposal.

---

## What stays from the original symptom

The original two-line user complaint still stands and is the entry point for everything above:

1. **UI / functionality not fleshed out** — operators expect a "payment center" to be the single place to disburse to owners, record incoming payments, reconcile bank deposits, see pending checks, etc. Currently shows a stub.
2. **Unrelated KPIs at the top** — `paymentCenterKPI` pulls analytical cards (total rent collected, total commissions, net revenue) that duplicate Aperçu Financier. They belong there, not here. Replace with **action-oriented** KPIs: today's expected payouts, payouts awaiting signature, payouts awaiting bank confirmation, payouts awaiting validation, exceptions awaiting attention.

The 3-phase plan from the original entry still applies; the alternate designs above tell us *what* to build in Phase 2.

---

## Comprehensive Phase 1 design

Phase 1's goal: **land the unified model + the polymorphic destinations + a working "create disbursement (any type, any method)" surface that strips the noise from the current page**. Lifecycle transitions beyond `draft` ship in Phase 2; this phase makes the foundation correct so Phase 2 is additive, not destructive.

### 1.1 Schema (Goose migrations)

Two migrations, both idempotent and reversible (per project memory — keep them plain SQL, avoid `DO $$` blocks per `feedback_goose_migrations`):

**Migration 1 — `financial.payment_destination`**:
```sql
-- +goose Up
CREATE TABLE IF NOT EXISTS financial.payment_destination (
  id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id          UUID NOT NULL,
  created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  created_by         UUID NOT NULL,
  payee_type         TEXT NOT NULL CHECK (payee_type IN ('owner','vendor','renter','tax_authority','other')),
  payee_id           UUID NOT NULL,
  destination_kind   TEXT NOT NULL CHECK (destination_kind IN ('bank_account','mobile_money','cash_pickup','check_to_payee','wire_swift','other')),
  display_label      VARCHAR(200) NOT NULL,
  is_primary         BOOLEAN NOT NULL DEFAULT false,
  is_verified        BOOLEAN NOT NULL DEFAULT false,
  verification_method VARCHAR(40),
  verified_at        TIMESTAMPTZ,
  details            JSONB NOT NULL DEFAULT '{}'::jsonb,
  active             BOOLEAN NOT NULL DEFAULT true
);
CREATE INDEX IF NOT EXISTS idx_payment_destination_tenant_payee
  ON financial.payment_destination(tenant_id, payee_type, payee_id) WHERE active;
CREATE UNIQUE INDEX IF NOT EXISTS uq_payment_destination_one_primary_per_payee
  ON financial.payment_destination(tenant_id, payee_type, payee_id)
  WHERE active AND is_primary;
ALTER TABLE financial.payment_destination ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.payment_destination
  USING (tenant_id = app.current_tenant_id());

-- Backfill: copy existing financial.bank_accounts for owners into payment_destination.
INSERT INTO financial.payment_destination (
  id, tenant_id, created_at, updated_at, created_by,
  payee_type, payee_id, destination_kind, display_label,
  is_primary, is_verified, details, active
)
SELECT
  gen_random_uuid(), tenant_id, created_at, NOW(), created_by,
  'owner', owner_id, 'bank_account',
  COALESCE(bank_name,'') || ' ****' || RIGHT(account_number, 4),
  is_primary, is_verified,
  jsonb_build_object(
    'bank_name', bank_name,
    'account_holder', account_holder_name,
    'account_number', account_number,
    'swift', swift_code,
    'iban', iban,
    'bank_branch_code', branch_code
  ),
  true
FROM financial.bank_accounts
WHERE owner_id IS NOT NULL;

-- +goose Down
DROP TABLE IF EXISTS financial.payment_destination;
```

**Migration 2 — `financial.disbursement`**:
```sql
-- +goose Up
CREATE TABLE IF NOT EXISTS financial.disbursement (
  id                       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id                UUID NOT NULL,
  created_at               TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at               TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  created_by               UUID NOT NULL,
  payee_type               TEXT NOT NULL CHECK (payee_type IN ('owner','vendor','renter','tax_authority','other')),
  payee_id                 UUID NOT NULL,
  payee_snapshot           JSONB NOT NULL,
  amount                   JSONB NOT NULL,    -- { amount: int64, currency: ISO4217 }
  method                   TEXT NOT NULL CHECK (method IN ('bank_transfer','check','cash','mobile_money_wave','mobile_money_orange','mobile_money_mtn','mobile_money_moov','bank_deposit','card','other')),
  destination_id           UUID REFERENCES financial.payment_destination(id),
  destination_snapshot     JSONB,             -- frozen at create time
  reference_period_start   DATE,
  reference_period_end     DATE,
  linked_artefact_type     TEXT CHECK (linked_artefact_type IN ('statement','expense','tax_notice','lease_close','overpayment','none')),
  linked_artefact_id       UUID,
  wave_id                  UUID,
  status                   TEXT NOT NULL DEFAULT 'draft'
                           CHECK (status IN ('draft','pending_signature','deposited','confirmed','validated','cancelled','failed')),
  notes                    TEXT,
  pending_signature_at     TIMESTAMPTZ,
  deposited_at             TIMESTAMPTZ,
  deposit_document_id      UUID,
  confirmed_at             TIMESTAMPTZ,
  confirmation_document_id UUID,
  validated_at             TIMESTAMPTZ,
  validated_by             UUID,
  cancelled_at             TIMESTAMPTZ,
  cancel_reason            TEXT,
  failed_at                TIMESTAMPTZ,
  failure_reason           TEXT
);
CREATE INDEX IF NOT EXISTS idx_disbursement_tenant_status   ON financial.disbursement(tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_disbursement_tenant_payee    ON financial.disbursement(tenant_id, payee_type, payee_id);
CREATE INDEX IF NOT EXISTS idx_disbursement_tenant_wave     ON financial.disbursement(tenant_id, wave_id) WHERE wave_id IS NOT NULL;
ALTER TABLE financial.disbursement ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.disbursement
  USING (tenant_id = app.current_tenant_id());

-- +goose Down
DROP TABLE IF EXISTS financial.disbursement;
```

> No data migration of existing payouts: there aren't any persisted `OwnerPayout` rows today — the current handler creates a ledger entry directly without persisting a payout entity. Phase 1's new model has no historical data to absorb. After Phase 2 ships and Phase 3 backfills old ledger entries into disbursement rows, a separate one-time migration handles that.

### 1.2 Domain layer

Single aggregate root in `internal/modules/financial/domain/disbursement.go`:

```go
type Disbursement struct {
    ID, TenantID, CreatedBy, ... sharedDomain.ID
    PayeeType            PayeeType      // enum
    PayeeID              sharedDomain.ID
    PayeeSnapshot        domain.JSONMap
    Amount               sharedDomain.Money
    Method               DisbursementMethod
    DestinationID        *sharedDomain.ID
    DestinationSnapshot  domain.JSONMap
    ReferencePeriod      *PeriodRange
    LinkedArtefact       *ArtefactRef
    WaveID               *sharedDomain.ID
    Status               DisbursementStatus
    LifecycleAudit       LifecycleAudit  // all the *_at, *_by fields
    Notes                string
}

// Transitions are domain methods that enforce the state machine.
func (d *Disbursement) RequestSignature(by sharedDomain.ID) error { ... }
func (d *Disbursement) MarkDeposited(at time.Time, docID sharedDomain.ID, by sharedDomain.ID) error { ... }
func (d *Disbursement) Confirm(at time.Time, docID sharedDomain.ID, by sharedDomain.ID) error { ... }
func (d *Disbursement) Validate(by sharedDomain.ID) error { ... }
func (d *Disbursement) Cancel(reason string, by sharedDomain.ID) error { ... }
func (d *Disbursement) Fail(reason string, by sharedDomain.ID) error { ... }
```

`PaymentDestination` aggregate in `internal/modules/financial/domain/payment_destination.go` with kind-validating constructors (`NewBankAccountDestination`, `NewMobileMoneyDestination`, `NewCashPickupDestination`, …) that ensure `details` JSONB matches the expected schema.

### 1.3 Service layer

`DisbursementService` in `internal/modules/financial/application/services/disbursement_service.go`:

```go
type CreateDisbursementRequest struct {
    PayeeType            string
    PayeeID              sharedDomain.ID
    Amount               sharedDomain.Money
    Method               string
    DestinationID        *sharedDomain.ID   // nil for cash/in-person
    ReferencePeriodStart *time.Time
    ReferencePeriodEnd   *time.Time
    LinkedArtefactType   string             // optional
    LinkedArtefactID     *sharedDomain.ID
    Notes                string
}

func (s *DisbursementService) Create(ctx context.Context, req CreateDisbursementRequest, tenantID, userID sharedDomain.ID) (*Disbursement, error)
func (s *DisbursementService) Transition(ctx context.Context, id sharedDomain.ID, action TransitionAction, payload TransitionPayload, tenantID, userID sharedDomain.ID) (*Disbursement, error)
func (s *DisbursementService) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*Disbursement, error)
func (s *DisbursementService) List(ctx context.Context, filters DisbursementFilters, tenantID sharedDomain.ID) ([]*Disbursement, error)
```

`Create` validates: amount > 0, method is valid for destination_kind (with override), payee exists (resolved per payee_type), destination belongs to the payee, currency matches tenant default if not specified.

`PaymentDestinationService` in same package: CRUD + verification.

**Ledger integration**: `Transition` to `deposited` emits one `financial.transactions` row via the existing `transactionService` — `category` chosen by `payee_type` (e.g. `owner_period_payout` for owners, `vendor_payment` for vendors, `renter_refund` for renters, `tax_payment` for tax authorities — extend `movement_category.go` enum as needed). The projector materialises ledger entries per the existing pattern. **No** ledger writes happen at any earlier state.

### 1.4 REST API

Mounted under `/api/v1/disbursements` (new). Old `POST /accounts/owners/{id}/ledger/payouts` becomes a deprecated alias that internally calls `Create` with `payee_type=owner` — keeps the Phase-1-fixed modal working while the new UI rolls in.

```
POST   /api/v1/disbursements                     Create (draft)
GET    /api/v1/disbursements                     List with filters
GET    /api/v1/disbursements/:id                 Read
PATCH  /api/v1/disbursements/:id                 Partial update — includes lifecycle
                                                 transitions via body `action` +
                                                 transition-specific payload. Same
                                                 endpoint also handles notes/amount
                                                 edits when status=draft.
GET    /api/v1/disbursements/kpis                Action-oriented KPIs (replaces paymentCenterKPI)

POST   /api/v1/payment-destinations              Create destination
GET    /api/v1/payment-destinations              List (filter by payee_type/payee_id)
PATCH  /api/v1/payment-destinations/:id          Update
DELETE /api/v1/payment-destinations/:id          Soft-delete (sets active=false)
```

PATCH body shape for transitions:
```json
{ "action": "request_signature" }
{ "action": "mark_deposited", "deposit_document_id": "uuid" }
{ "action": "confirm",        "confirmation_document_id": "uuid" }
{ "action": "validate" }
{ "action": "cancel",         "reason": "free text" }
{ "action": "fail",           "reason": "free text" }
```
PATCH body shape for draft edits (action omitted):
```json
{ "amount": { "amount": 540000, "currency": "XOF" }, "notes": "Updated note" }
```
The handler routes on `action` presence: with `action` → state-machine transition; without `action` → field-level update (rejected when status != draft).

All query/body params snake_case at the wire boundary per project convention. Error codes via `presentation.SendErrorResponseWithCode(c, status, "DISBURSEMENT_*", msg, err)`; FE localises.

### 1.5 UI changes

**`OwnerPaymentDashboard.vue` (rename eventually → `PaymentCenterView.vue`)**:
- Remove the 4 KPI cards that duplicate Aperçu Financier.
- Replace with **action-oriented KPIs** from `GET /disbursements/kpis`:
  - **À signer** — count + total of disbursements at `pending_signature`
  - **À déposer** — count + total at `pending_signature` past a threshold, prompting deposit
  - **À confirmer** — count + total at `deposited` awaiting bank confirmation
  - **À valider** — count + total at `confirmed` awaiting accountant validation
  - **Échéances 7j** — disbursements due within 7 days (tax installments, refund deadlines) regardless of status
- Below KPIs, render the disbursement list per chosen design (B recommended → list with type/status filter chips). Empty state shows "Aucun versement — créer un nouveau" CTA.

**New shared component — `RecordDisbursementModal.vue`** (replaces `RecordOwnerPayoutModal.vue` — the old one becomes a thin wrapper that pre-fills `payee_type=owner` for backwards compat during Phase 1):
- Step 1: **Type** — radio cards (Owner / Vendor / Renter / Tax authority / Other), keyboard-navigable
- Step 2: **Payee** — typeahead search scoped to chosen type (uses existing owner/vendor/renter stores)
- Step 3: **Amount + linked artefact** (artefact picker shows relevant items: owner → recent statements; vendor → unpaid expenses; renter → end-of-lease accounts / detected overpayments; tax → unpaid installments)
- Step 4: **Destination + method** — lists payee's verified destinations; default to primary; "Ajouter une destination" inline form (kind picker + kind-specific fields); method auto-derives from destination_kind but can be overridden
- Step 5: **Notes + confirm** — submit creates the disbursement in `draft` state

Each step is collapsed once completed; the modal works keyboard-only.

**New owner-detail panel — `OwnerPaymentDestinations.vue`** (embedded in existing `OwnerDetailView.vue`):
- Lists all destinations for the owner
- Add / edit / verify / soft-delete actions
- Used by the modal's destination picker but also accessible standalone for setup

### 1.6 Stores + services (FE)

- `frontend/maagi-ui/src/services/disbursementApi.ts` — typed client for the new endpoints
- `frontend/maagi-ui/src/stores/disbursements.ts` — Pinia store: list + filters + create + transition; cross-tab snake_case mapping at the wire boundary (per `feedback_api_snake_case`)
- `frontend/maagi-ui/src/services/paymentDestinationApi.ts` + matching store
- `frontend/maagi-ui/src/locales/enhanced/{fr,en}/paymentCenter.json` — new keys for KPI tiles, type chips, transition labels, error codes

### 1.7 Compatibility shim

The old `POST /accounts/owners/{id}/ledger/payouts` endpoint stays for one release as an alias:

```go
func (h *AccountHandler) PostOwnerPayout(c *gin.Context) {
    // ... existing parsing ...
    // Internally creates a disbursement and transitions it through the
    // legacy "instant" path: draft → pending_signature → deposited (in one
    // atomic step) so the ledger entry still fires immediately for callers
    // that haven't migrated to the new endpoint.
    _, err := h.disbursementService.CreateAndImmediateDeposit(ctx, ...)
    // ... existing response ...
}
```

This lets the Phase-1-fixed modal keep working unchanged while the new `RecordDisbursementModal` rolls out. After Phase 2 the alias is deleted and `RecordOwnerPayoutModal` is removed.

### 1.8 Tests

- Backend: `disbursement_test.go` (domain transitions), `disbursement_service_test.go` (Create + Transition contract), `disbursement_handler_test.go` (REST shape), `payment_destination_test.go` (kind validation)
- Frontend: `RecordDisbursementModal.spec.ts` (step navigation + destination picker), `disbursementApi.test.ts` (snake_case mapping)
- E2E: `payment-center-create-disbursement.spec.ts` covering one disbursement of each payee type, end-to-end through the modal

### 1.9 Acceptance for Phase 1

- Payment Center page renders ONLY action-oriented KPIs; no duplication of Aperçu Financier
- New `RecordDisbursementModal` can create disbursements for every payee type × every method × every destination kind
- Owner detail view exposes destination management
- Existing modal `RecordOwnerPayoutModal` still works (via the compatibility shim) — no regression for operators while the new modal rolls out
- All wire params snake_case; all errors carry codes for i18n mapping
- Tests: unit + integration + at least one E2E per payee type

---

## Phase 2 — implement the chosen design's lifecycle + transitions

(Recommended Design B; if A is picked, the entity model from Phase 1 still applies — only the surface changes.)

- Lifecycle transitions UI (sign / deposit / confirm / validate / cancel / fail) per the chosen design's primary surface
- Document generation on demand: "Préparer vague" generates a transfer-order PDF over a selected subset (Design B) or natively (Design A)
- File-upload affordances for the deposited / confirmed documents
- Ledger transactions emitted at `deposited`
- Tenant-configurable wave schedule + signing rules (stored on `tenant.settings` JSONB; default to KCRA's 11/20 + 1-signer for the existing tenant)
- Bulk-action toolbar (B)

## Phase 3 — owners-portal real-time visibility

- Owner sees their disbursement timeline with status per row, filtered to `payee_id = self`
- Bank confirmation document downloadable from the owner's statement entry
- Push notification on state transitions (configurable per owner)
- Backfill old `OwnerPayout` ledger entries into `financial.disbursement` rows so the owner portal shows historical disbursements too

## Phase 4 — bank reconciliation (long-term)

- File-feed ingestion (CSV/XML from common banks in the region; later: ISO 20022 camt for SWIFT-connected institutions)
- Auto-match bank-side confirmations against disbursement records → auto-transition `deposited` → `confirmed`
- Exception queue for unmatched lines

---

## Acceptance criteria (project-wide, across phases)

- Payment Center page renders ONLY metrics + actions relevant to operational disbursement processing; no overlap with Aperçu Financier's analytical KPIs.
- The unified disbursement model supports every documented payee type (owner, vendor, renter, tax_authority, other) and every documented method (bank_transfer, check, cash, mobile_money_*, bank_deposit, card, other).
- The `RecordDisbursementModal` lists the payee's payment destinations, defaults to primary, lets the operator add new destinations inline, and persists both `destination_id` AND a frozen `destination_snapshot` on the disbursement (so later destination edits don't rewrite history).
- Disbursements move through the lifecycle states correctly; the ledger only posts the corresponding transaction at the `deposited` transition.
- Per-tenant wave schedule + signing rules are configurable (no hardcoded "11/20" or "two signed copies").
- Owner portal shows real-time disbursement state for the owner's own records (status, amounts, bank confirmation doc when validated).
- One E2E test per payee type for the create flow (Phase 1) and per lifecycle transition for the chosen design (Phase 2).

---

## Related

- **B1 (resolved)** `payment-center-record-payment-broken.md` — fixed the immediate 404 on `POST /accounts/owners/{id}/ledger/payouts` (owner-person-ID vs account-ID resolution + binding tag). This unblocks the modal itself; the rest of this proposal is what it should evolve INTO.
- **B7** `renter-payment-import-installments.md` resolved-question Q2 follow-up — check-clearing intermediate status. Same async theme on the *inbound* side.
- `internal/modules/financial/application/services/payment_batch_service.go` and `internal/modules/owner/application/services/owner_payout_service.go` — existing primitives; review for fit before scaffolding new entities.
- `docs/specifications/000-MAAGI_SPECIFICATIONS-v2.md` §"The Owner's journey" subsections a.1 + a.2 — source of truth for the workflow expectations.

---

## Resolved on approval (2026-05-24)

- **Design**: B (disbursement-centric) ✓
- **API endpoint shape**: `PATCH /api/v1/disbursements/:id` (single endpoint, body `action` switches between transition and field edit) ✓

## Open questions (still need user input — Phase 1 can start without them, but they shape later defaults)

1. **Compatibility shim duration**: keep the old `POST /accounts/owners/{id}/ledger/payouts` alias for one release (recommended) or break immediately and require the new modal on day one?
2. **`payment_destination` consolidation with `financial.bank_accounts`**: backfill once and freeze the old table (recommended) or maintain dual-writes for safety? The new table is a superset.
3. **Renter destinations**: do renters have persisted payment destinations (for refunds), or do operators enter ad hoc destinations per refund? The spec implies ad hoc — renters are transient — but a persisted "preferred refund channel" field on the renter would be more reusable.
4. **Tax authority "payee" representation**: model tax authorities as `payee_type='tax_authority'` rows in a dedicated table (clean) or as `payee_type='other'` with a free-text payee snapshot (lean)? Probably depends on whether we want quarterly remit reports keyed by tax centre.

## Open questions (still need user input before Phase 2 implementation)

6. **Wave configurability scope**: minimal (cron expression on tenant settings) or rich (DSL with calendar exceptions, payee-segment filters)? Suggest minimal first, evolve.
7. **Signing**: should we model digital signature now or punt? KCRA still uses physical sign+seal; other potential tenants may want digital from day one.
8. **Statement granularity per owner**: a single setting per owner (consolidated vs per-property) or per-statement override? Spec implies per-owner default.
9. **Owner portal scope for Phase 3**: read-only timeline, or do owners get to dispute / request follow-up via the portal?
