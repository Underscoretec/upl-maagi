# Owner funds before payout

## Revision History

| Version | Date | Change |
|---------|------|--------|
| 0.1 | 2026-12-06 | Initial proposal, agreed with the product owner: one funds sheet per owner shown before every payout; the payout defaults to and is capped by "Available"; paying more is allowed only as an owner advance through the existing advance approval. |

> **Status: AGREED, not started.** Part of the agency workflows wave (with maintenance, Insights,
> prospect sources and party titles).

## 1. Problem

Before paying an owner, the agency must know **how much was collected for that owner and is available**.
Today it sees one number.

- The owner balance is already cash-basis: when a renter payment is allocated, the owner share (after
  commission and advance recovery) is credited at that moment (`InvoiceLedgerPoster.PostPaymentForAllocation`,
  decision doc 11, Option A).
- The Payment Center's "Prepare payout" drawer pays that balance as a single figure
  (`PrepareWaveDrawer.vue`, from `GET /accounts/owners`).
- A payout created one by one is not checked against anything (`disbursement_service.go`, create path).
- The "only cleared funds can be paid out" gate exists but ships off (`DisbursementClearanceGateEnabled`).
- Money collected **after** a month's regular payout run (late rent for that month, or for earlier months)
  is in the balance but nothing shows where it came from. Imported opening balances are the same.

So the agency cannot answer "what makes up this amount, and which of it is safe to pay?" before paying.

## 2. Target: the owner funds sheet

For each owner, as of a date (default today):

| Line | Content |
|------|---------|
| **Brought forward** | Collected before the period and not yet paid out. Includes late collections that arrived after a payout run and imported opening balances. Each line keeps the rent month it paid. |
| **Collected this period** | Each renter payment allocated to the owner's units: renter, unit, rent month paid, date received, payment method. |
| − Agency commission | Per payment, as posted. |
| − Expenses charged to the owner | Maintenance and other owner-charged costs (fed by the maintenance workflow). |
| − Advances recovered | Recovered from collections, as posted. |
| − Already paid out | Confirmed payouts. |
| − Payouts in progress | Created, not yet confirmed (pending signature, deposit, confirmation). |
| − Not yet cleared | Received but not yet confirmed (mobile money pending, cheques not cleared). Shown separately, never silently included. |
| **= Available to pay out** | |

Two separate notions are kept apart on every line: **when the money was collected** and **which rent month
it pays**. A late July rent collected on 10 September shows as collected in September, paying July.

The sheet reconciles to the owner ledger balance: `balance − in progress − not cleared = available`.
Any difference is shown as "Unexplained" (same idea as the trust breakdown on the General Ledger agency tab).

## 3. Payout rules

1. A new payout for an owner (single or in a wave) **defaults to Available**.
2. It **cannot exceed Available** unless the excess is recorded as an **owner advance**:
   - the payout screen splits the amount into "from collected funds" and "advance";
   - the advance goes through the **existing advance approval** (`AdvancePolicy.ApprovalThreshold`,
     platform default 150,000 XOF, permission `financial:advance_approve`) and its funding-source rules
     (trust funding off unless the agency allows it);
   - it is recovered from the owner's next collections like any advance.
3. Payouts in progress reduce Available immediately, so two people cannot pay the same money twice.
4. Not-yet-cleared money is excluded from Available. Whether an agency may include it is a later knob;
   the default is to exclude it. This makes the existing clearance gate the default behaviour for owners.

## 4. Screens

- **Payment Center → Owners tab:** one row per owner with Brought forward, Collected, Deductions,
  In progress, Not cleared and **Available**, sortable by Available. Filters: property, has available funds.
- **Owner funds drawer** (from a row, from Prepare payout, and from New payout): the full sheet with each
  payment listed, grouped by rent month, and a "Pay" action that pre-fills the amount.
- **Prepare payout (wave):** per-owner amounts come from Available, with the excess-as-advance split
  available per owner.
- The same sheet, read-only, is what the owner statement's "net due" should match for the period; any
  difference is explained by brought-forward and in-progress lines.

## 5. Data and API

No new ledger postings. Everything comes from existing records:

- owner ledger entries (credits from allocations with their invoice period, commission, advance recovery,
  payouts);
- payments with their allocation, method, date received and clearance state;
- disbursements and their status (in progress vs confirmed);
- owner-charged expenses.

API, following the reuse-first rule:

- extend `GET /accounts/owners` rows with `available`, `in_progress`, `not_cleared` (snake_case);
- add one read, `GET /accounts/owners/{owner_id}/funds?as_of=YYYY-MM-DD`, returning the sheet lines;
- disbursement creation validates the amount against Available and requires an `advance` part for the
  excess (error code `payout_exceeds_available`, localized in the UI).

## 6. Increments

1. Funds read model + `GET /accounts/owners/{owner_id}/funds` + Owners tab and drawer (read-only).
2. Payout default and cap, excess as advance through the advance approval; wave uses Available.
3. Expenses from maintenance appear as deductions (depends on the maintenance workflow proposal).

## 7. Open points

- Clearance per payment method (when is mobile money or a cheque "cleared"?) follows the existing
  clearance proposal (`finance-control-center-and-clearance.md`); this proposal only consumes it.
