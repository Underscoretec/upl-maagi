# Money movements → ledger: holistic map, gaps, and the B-collect decision

## Revision History

| Date       | Author | Change |
|------------|--------|--------|
| 2026-10-07 | sdeby  | Initial. Holistic map of every money movement and how it reaches the ledger; assessment of the external `money-flow-model.md` item-type model; confirmed gaps; B-collect-1 vs B-collect-2 recommendation. |
| 2026-10-07 | sdeby  | Corrected the tax row (owner-borne property-tax expense via a Tax Engagement; `CategoryTaxPayment` is a dead stub). **B-collect-2 locked** — concrete legs now in the Model B implementation plan. |

## Purpose

A single view of **every money movement** between the parties (Renter, Agency, Owner, "Other")
and **how each currently reaches the ledger** — cross-referenced against the external reference
design (`money-flow-model.md`, item-type-centric) and the Model B trust plan. Highlights gaps and
resolves the rent-collection entry-shape decision (B-collect-1 vs B-collect-2).

## 1. What the reference model gets right (and that we lack)

Its thesis: **every money line has an `item_type`; the item-type fixes (a) who nets it and (b) whether
commission applies; commission is scoped at the ALLOCATION level** (only commissionable items), and
the owner statement + disbursement derive from ONE shared `commissionableBase()`. That abstraction is
exactly what our ledger lacks a single home for.

## 2. Holistic money-movement → ledger map (current state)

Routing legend: **O**=owner payable, **A**=agency commission/revenue, **R**=renter AR, **T**=trust/held
cash (Model B, not yet real), **X**=third-party ("Other", not modelled), **V**=vendor.

| Item / event | Parties | Commissionable (ref) | Current MAAGI ledger handling | Correct? |
|---|---|---|---|---|
| **rent** | R→O (net), A (comm) | **Yes** | invoice path: renter −paid, owner +(rent−comm), agency +comm **on rent portion only** (`invoice_ledger_poster.go:276-411`). schedule path: comm on **whole** payment (`ledger_service_rent.go:122`). | invoice path ✓; schedule path over-commissions |
| **prepaid_rent** | R→O, A | **Yes (upfront)** | `LineKindPrepaidRent` treated as rent (commissionable). Statement synthesizes recovered rows. | ✓ (upfront taken) |
| **penalty** | R→A (100%) | No | Excluded from owner split, but **no agency-revenue leg** — only a renter-AR charge. Penalty revenue is **not booked to the agency**. | ✗ revenue unbooked |
| **security_deposit** | R→T (held) | No | Custody enum EXISTS (`held_by_agency/held_by_owner/previously_satisfied/no_deposit_required`, `lease_deposit_custody.go`). But **no deposit-liability account, no `deriveDeposit` leg**; deposit sits inside the renter-AR charge, never booked as a held liability; **forfeit→owner-income absent**. | ✗ not booked as liability |
| **key_money / pas-de-porte** | R→O, A | **Yes (one-time)** | Only an operator-input fee (`feecalc.KindOperatorInput`), skipped in auto-composition; no first-class `LineKind`; commissionability via the **never-read** flag. | ✗ not first-class / commission unreliable |
| **agency_fee / application_fee / renewal_fee** | R→A (100%) | n/a | Catalog fees (`LineKindFee`), charged to renter AR, excluded from owner split — but **no explicit agency-revenue leg**; agency revenue is implicit (renter charge minus rent portion). | ◑ implicit, not booked to agency |
| **registration / stamp / legalization** | R→X (statutory) | No | Same as fees — charged to renter AR, **no "Other"/third-party account**; implicitly lumped with agency. | ✗ wrongly implicit-to-agency |
| **recurring_charge / utility** | R→X (passthrough) | No | `InvoiceTypeUtility`/`BillingRoleRecurring` exist; **no pass-through posting**. `ExpenseBearerPassthrough` explicitly unsupported. | ✗ no passthrough |
| **owner_period_payout** | T→O (cash out) | — | owner −X **and agency −X** (wrong account + unbalanced); gross-not-net (fixed #1165). | ✗ (Model B) |
| **owner_advance** | A→O (recoverable) | No | **Full-featured**: amortized recoverable, recoupment modes (`owner_advance.go`). Ledger legs exist — but **wrong signs** (disburse +, recoup −) per the agency-account audit. | ◑ model good, ledger signs wrong |
| **owner_gift** (owner→agency) | O→A | No | **ABSENT.** | ✗ gap |
| **owner_contribution** (funds expense) | O→(expense) | No | **ABSENT** (closest: `ExpenseBearerOwner` = owner *bears* a cost). | ✗ gap |
| **referral_payout** (broker share) | A→Broker | No | **ABSENT.** | ✗ gap (low priority) |
| **vendor / maintenance** | T/O/A→V | No | `deriveVendorPayment` + expense accrual (bearer-aware). | ◑ (commingled on agency acct) |
| **renter_refund** | T→R (cash out) | No | agency credit +X (**wrong sign** per audit). | ✗ |
| **property tax (owner's)** | O→X (agency remits) | No | A **Tax Engagement** (`engagement_type=tax`) service: the agency manages the owner's property tax and pays it **from received owner funds**. Modeled as an **owner-borne expense** — on `tax.installment.due`, `TaxInstallmentDueExpenseHandler` auto-creates a `CategoryPropertyTax` expense with `BearerType=owner`, `SourceType=tax`, `BearerID=OwnerID` (draft→approve). Paying it debits the **owner** account (deducted from owner funds) and remits to the authority (`VendorKindTaxAuthority`); `expense.paid` marks the installment paid (`ExpensePaidTaxHandler`). ⚠️ `CategoryTaxPayment` is a **separate UNUSED stub** (no derive handler) — not this flow. | ◑ owner-debit correct; cash/vendor side shares the agency-commingling issue |

## 3. Confirmed gaps (ranked)

1. **Commission base diverges across three code paths** — schedule = whole payment, invoice = rent
   portion, owner statement = whole recovered (incl. deposit/fee allocations), plus **two rate
   sources** (`owner.DefaultCommissionValue` vs `ownerAccount.CommissionRate`). On a mixed invoice the
   **statement and the ledger disagree**, and the disbursement re-derives nothing. This is the
   reference's exact warning, and a real reconciliation bug.
2. **`commission_eligible` is a dead flag** — persisted on `financial.invoice_items` but **never read**
   for commission. The reference's whole Option B hinges on a per-line commissionable flag; we have it
   and ignore it (commission is inferred from `LineKind` via a proportional heuristic).
3. **No allocation-level item-type** — `payment_allocations` carry only `invoice_id + amount`; the
   rent portion is reconstructed proportionally from the parent invoice's lines at posting time.
4. **Deposit not booked as a liability** — custody model exists (good), but no deposit account/leg; no
   forfeit→owner-income path.
5. **Penalty / fee / statutory revenue not booked to the right party** — penalties and agency fees have
   no explicit agency-revenue leg; statutory pass-throughs have no "Other" account and leak into
   implicit agency revenue.
6. **No "Other"/third-party pass-through for RENTER-collected statutory fees** — AccountType closed
   to renter/owner/agency/vendor; `ExpenseBearerPassthrough` unsupported. (Note: the **owner's
   property tax** IS handled — as an owner-borne expense paid from owner funds via a Tax Engagement,
   routed through `vendor`/`VendorKindTaxAuthority`; the dead `CategoryTaxPayment` stub is unrelated.
   The gap is renter-paid registration/stamp/legalization and utility pass-throughs, which have no
   third-party home and leak into implicit agency revenue.)
7. **owner_gift / owner_contribution / referral_payout absent.**
8. **key_money not a first-class commissionable line.**
9. **owner_advance ledger signs wrong** (from the agency-account audit) though the domain model is good.
10. **No shared `commissionableBase()`** — three independent computations; nothing guarantees
    statement ↔ ledger ↔ disbursement reconcile.

## 4. What to adopt from the reference (recommended)

- **Item-type → routing + commissionable table as the single source of truth**, keyed off our existing
  `LineKind` (rent/deposit/prepaid_rent/fee/discount/penalty/credit/tax/commission) — we already have
  the taxonomy; wire the routing/commission rules to it and **start reading `commission_eligible`**.
- **Allocation-level (item-type) commission** = the reference's Option B. We already do the *rent
  portion* on the invoice ledger path — generalise it to the full item-type table and make it the
  ONLY commission computation (kill the schedule-whole-amount and statement-whole-recovered variants).
- **One shared `commissionableBase(ownerID, period)`** consumed by the owner statement, the ledger
  split, and the disbursement — the reconciliation invariant.
- **Deposit as a held liability** with the custody flag we already model; `owner_held`/`previously_satisfied`
  → informational only (critical for imports — pre-existing owner-collected deposits must not become
  agency cash); forfeit → explicit `deposit_to_owner_income`.
- **"Other" party / pass-through** account type for statutory + utility pass-throughs.
- **owner_gift** item type; keep **owner_advance** (fix signs).
- Defer **referral_payout** (owner-neutral agency payable) to a later phase.

## 5. Decision: B-collect-1 vs B-collect-2

The reference model **decides this for us.** A single renter payment is allocated across multiple
item-typed lines, each routing differently (rent → owner+commission; penalty → agency; deposit →
trust liability; fee → agency; statutory → Other). That is only representable as **receipt + per-item
allocation** — i.e. **B-collect-2**:

1. **Receipt** (per payment): `T (agency_cash) +paid` / `R (renter AR) −paid`.
2. **Allocation** (per settled line, by `LineKind`):
   - rent / prepaid_rent: `O +(amount−comm)`, `A +comm`, `T −amount`
   - penalty / agency fee / renewal: `A +amount`, `T −amount`
   - security_deposit (agency_held): `DepositLiability +amount`, `T −amount`
   - statutory / utility passthrough: `X (Other payable) +amount`, `T −amount`

**Why not B-collect-1:** a single `rent_collection` entry with "commission on the payment" is the
reference's *rejected* Option A — it cannot represent a mixed payment, can't scope commission per item,
and would **regress** the invoice path (which already does rent-portion commission). B-collect-1 only
works for a pure-rent payment.

**Cost/benefit:** B-collect-2 is more entries, but it is the only shape that lets commission scoping,
deposit custody, penalty/fee routing, and pass-throughs all fall out of one item-type table — and it
matches what our invoice-first path already does (per-allocation posting). We do **not** need to
persist item-type on `payment_allocations` first: the allocation legs can read `LineKind` from the
settled invoice's items at posting time (as `invoice_ledger_poster` already does). Persisting item-type
on allocations is a possible later optimisation, not a prerequisite.

**Decision: B-collect-2 — LOCKED (2026-10-07).** Implemented as the item-type-routed allocation above,
reusing existing `LineKind`s and the (currently dead) `commission_eligible` flag, feeding one shared
`commissionableBase()`. The concrete legs + invariant are specified in
[`model-b-trust-accounting-implementation-plan.md`](./model-b-trust-accounting-implementation-plan.md).

## 6. Out of scope / sequencing
- This is a target-model map; it does not re-plan the Model B migration (see
  `model-b-trust-accounting-implementation-plan.md`) — it refines its rent-collection step to B-collect-2.
- Full chart-of-accounts / accrual recognition remain out of scope (cash-basis per decision doc 11).
