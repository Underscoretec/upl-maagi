# Owner funds before payout

## Revision History

| Version | Date | Change |
|---------|------|--------|
| 0.1 | 2026-12-06 | Initial proposal, agreed with the product owner: one funds sheet per owner shown before every payout; the payout defaults to and is capped by "Available"; paying more is allowed only as an owner advance through the existing advance approval. |
| 0.2 | 2026-12-07 | Product owner decisions on the mockups: every payout advance is approved by the agency owner, whatever the amount; an owner who owes the agency is recovered from the next collections, and the agency may spread an expense over several payouts; "this period" runs from the last payout run (rent due on the 1st, 5-day grace). Adds the owner's payout history and clarifies the Payment Center tabs. |
| 0.3 | 2026-12-07 | Clearance settled (the current model): mobile money counts as cleared when recorded; a cheque waits for settlement. Open points closed. |
| 0.4 | 2026-12-07 | Folds in a design review of the Payment Center: funding rules by source (deposits and other owners' money never fund a payout), agency funds available for advances checked before an advance is approved, funds reserved transactionally, three choices on a shortfall (pay what is available, add an advance, defer), payment batches with a funding plan (built on the existing payment batches), an "Approvals and exceptions" queue, funding shown on every payable and payment, tabs reorganised around funds rather than payee types, EN/FR terms. Direction confirmed by the product owner on the mockups. |
| 0.5 | 2026-12-07 | Built increment 1. Correction: money not yet cleared is not in the ledger, so it is shown beside Available and not subtracted. The period starts just after the owner's last disbursement posted to the ledger (or at the start of the month). English screens say "Disbursement", not "Payout"; French keeps "versement". |
| 0.6 | 2026-12-09 | Wave 2 built: batches with a funding plan, approvals and exceptions (assign, notes, resolve, dismiss, reopen), live updates, single disbursements checked against Available, sending instructions, owner recovery plans (instalments set in the agreement, approved by the agency owner, `deferred` in the funds model), and vendor payments of approved bills (a vendor disbursement names its bills; sending it pays each bill). The built system is described in `docs/architecture/payment-center-architecture.md`, which also lists the next increments (tax withheld balance, renter refunds from credit, approval of other payments). |
| 0.7 | 2026-12-11 | Product owner decision: one approval rule for every advance, whether requested on its own or as the advance part of a payout or batch. By default every advance needs the agency owner's approval; an agency setting will let an agency choose an amount above which approval is needed. Fixes the built default, which let advances up to 150,000 be approved without the agency owner. |

> **Status: AGREED (v0.4); BUILT (v0.6) on `feat/agency-workflows-wave2` — see `docs/architecture/payment-center-architecture.md`.** Increment 1: (Funds tab, owner funds sheet,
> `GET /accounts/owners/funds[/{owner_id}]`, standard tabs, "Disbursement" wording in English). Part of the agency workflows wave (with maintenance, Insights,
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
| **= Available to pay out** | |
| Not yet cleared (shown beside it) | Cheques received but not yet settled. Mobile money counts as cleared when recorded. They are not in the balance yet: a payment waiting to clear posts nothing to the ledger until it clears, so it is shown for information and never subtracted. |

Two separate notions are kept apart on every line: **when the money was collected** and **which rent month
it pays**. A late July rent collected on 10 September shows as collected in September, paying July.

The sheet reconciles to the owner ledger balance: `available = balance − in progress`. Other credits in the
period (an imported opening balance, renter credit applied, a manual credit) are shown on their own line so
deductions never go negative.
Any difference is shown as "Unexplained" (same idea as the trust breakdown on the General Ledger agency tab).

## 3. Payout rules

1. A new payout for an owner (single or in a batch) **defaults to Available**.
2. It **cannot exceed Available** unless the excess is recorded as an **owner advance**:
   - the payout screen splits the amount into "from collected funds" and "advance";
   - the advance follows the existing advance rules for funding (agency funds; trust funding off unless
     the agency allows it) and is recovered from the owner's next collections like any advance;
   - by default, **every** advance needs approval by the agency owner (permission `financial:advance_approve`,
     held by the agency owner role), whatever the amount. One rule covers every advance: an agency that sets
     an approval amount (agency setting, see 0.7) applies it to payout advances and to other advances alike.
     Until approved, the payout stays a draft and shows under Approvals.
3. Payouts in progress reduce Available immediately, so two people cannot pay the same money twice.
4. Not-yet-cleared money is excluded from Available. Whether an agency may include it is a later knob;
   the default is to exclude it. This makes the existing clearance gate the default behaviour for owners.

### 3.1 The period

"This period" runs from the day after the last payout run to the as-of date. Rent is due on the 1st with a
5-day grace period (country default `grace_days: 5`), so the regular run happens after the grace period and
most of the month's rent is in. Rent that arrives after the run is brought forward to the next one.

### 3.2 An owner who owes the agency

When deductions exceed what was collected (for example a large repair), Available is negative. The owner
is shown as owing the agency, is left out of batches, and the amount is **recovered from the owner's next
collections** automatically.

The agency may instead **spread the expense over several payouts**, so the owner still receives something
each month:

- on the expense (or from the owner's funds sheet), "Spread over N payouts" or "recover X per payout";
- each payout deducts one instalment; the rest shows on the funds sheet as "Expense still to recover",
  with the schedule;
- the part not yet recovered is money the agency carries for the owner, so spreading is approved by the
  agency owner, like an advance;
- the owner statement shows the instalment taken that month and what remains.

### 3.3 Funding sources

What each kind of money may pay for. The backend enforces it; a payout is never "ready" just because the
agency holds enough cash overall.

| Money | May pay for |
|-------|-------------|
| An owner's cleared collections | That owner's payouts and expenses charged to that owner. |
| Another owner's collections | Never anything for a different owner. |
| Agency funds (commission earned, agency capital) | Agency expenses, partner commissions, approved owner advances. |
| Security deposits held | Only deposit returns and the deductions allowed at move-out. Never a payout. |
| Collections not yet cleared (cheques) | Nothing until cleared. |
| Money reserved for a payout in progress | Only that payout. |

An advance is not a source of money: it is agency funds paid to an owner, recorded as an amount the owner
owes back. Counting both the agency cash and the advance as available would count the same money twice.

### 3.4 Agency funds available for advances

Before an advance is approved, the screen shows **agency funds available**: the agency's own cleared balance
(the agency side of the ledger, already reduced by advances paid), minus advances approved but not yet paid,
minus an optional minimum the agency wants to keep (`payouts.agency_reserve`, empty by default). The
approval screen shows it before and after the advance. If the advance would take it below zero, the
advance cannot be approved; trust funding stays off unless the agency enables it (existing advance rules).

### 3.5 Reserving the money

Creating a payout, or adding it to a batch, **reserves** the owner's funds (and any agency funds for its
advance) in the same database transaction that checks Available, so two people preparing payouts at the
same time cannot use the same money. The check runs against the ledger, never against a dashboard figure.
A reservation ends when the payout is confirmed (the money has left), cancelled or fails.

### 3.6 When an owner's funds don't cover the amount

The payout screen offers three choices instead of silently splitting:

1. **Pay what is available** (the default).
2. **Add an agency advance** for the difference: needs the agency owner's approval (§3, rule 2) and enough
   agency funds (§3.4).
3. **Defer** the payout until more rent comes in: nothing is created; the owner stays in the Funds view.

Guaranteed rent (an agency paying the owner whether or not the renter paid) is not part of this design.
Where an engagement guarantees rent, the shortfall is the agency's own obligation, not an advance; it will
be handled with the engagement terms if agencies use it.

### 3.7 Payment batches

"Prepare a wave" becomes **Prepare a batch** (FR *Lot de paiements*), built on the existing payment
batches (`financial.payment_batches`, today used for owner payout runs and statement generation). A batch
is a set of payouts with a **funding plan**:

1. **Select** the payables (owners with Available, supplier bills, refunds).
2. **Allocate**: per payout, the part from the owner's funds and the part from an agency advance; totals,
   agency funds before and after.
3. **Review**: missing bank details, uncleared money, owners who owe the agency.
4. **Approve**: advances in the batch go to the agency owner; the batch is released when all are decided.

Batch states: draft, waiting for approval, approved, sending, completed (or partly failed, with retry of
failed rows, which exists today). One batch can mix bank transfers, mobile money, cheques and cash; each
method gets its own instructions (bank file, mobile money list, cheques to print).

### 3.8 Cash accounts

A payout is sent from one agency account (a bank account, a Wave or Orange Money wallet, the cash box).
The screen shows that account's balance as recorded in MAAGI and warns when the payout is larger. It is a
warning, not a block, until bank and mobile money statements are reconciled automatically (a later
step): only then is the recorded balance reliable enough to refuse a payout.

## 4. Screens

The Payment Center answers "can we pay, from which money, and how". Checking that the books are right
stays in the Control Center. Tabs are organised around the money, not around payee types; Owners, Suppliers,
Renters, Partners and Tax authority become filters.

| Tab (EN / FR) | Shows |
|---------------|-------|
| **Funds** / Fonds | One row of figures, only money the agency can act on: owners' available funds, money reserved for payouts in progress, collections not yet cleared, agency funds available for advances, amounts owed by owners. Deposits held are not shown here, since they can never pay a payout. Below it, one row per owner (brought forward, collected, deductions, in progress, not cleared, Available). |
| **Payables** / Paiements à effectuer | Every payment not yet sent, for any payee, with its step (draft, awaiting signature, sent) and its **funding**: covered by the owner's funds, includes an advance (waiting for approval or approved), agency expense. Totals per step. |
| **Batches** / Lots de paiements | Batches with their funding plan and state; open one to see its payouts. |
| **Approvals and exceptions** / Validations et anomalies | One queue of everything that needs a person: advances and spread expenses (agency owner), payout signatures, missing bank details, uncleared money holding a payout, owners who owe the agency, failed payments. Each item can be assigned to someone and appears in their My Work. |
| **History** / Historique | Payments that have left (confirmed, then validated) and cancelled ones, with the actual payment date, **funding** (collections, advance, or both, with the advance reference), proof, the owner statement and the ledger entries. Filter by payee type, payee and period. |

Each payment is in exactly one of Payables or History. Tabs query the server, so counts are complete (today
they count only the loaded page, and "confirmed" appears in both Payables and History). The step cards
(Awaiting signature, To deposit, To confirm, To validate) move inside Payables as its totals.

- **Owner funds drawer** (from Funds, Payables, a batch or a new payout): the full sheet with each payment
  listed, grouped by rent month, and a "Pay" action.
- **New payout:** starts at Available; the three choices of §3.6 when the amount is more; agency funds
  before and after an advance; the sending account's balance (§3.8).
- **Owner page → Payouts tab:** every payout to that owner (date, amount, advance part, statement covered,
  method, destination, status, proof), with totals: available now, in progress, paid, advance to recover.
- The Owner Advances and Collections screens stay where they are; the Payment Center links to them.
- The same sheet, read-only, is what the owner statement's "net due" should match for the period; any
  difference is explained by brought-forward and in-progress lines.

### 4.1 Terms

| English | French |
|---------|--------|
| Available to pay out | Disponible à reverser |
| Agency funds available | Fonds propres disponibles |
| Reserved for payouts in progress | Réservé aux paiements en cours |
| Not yet cleared | Non encore encaissé |
| Agency advance | Avance consentie par l'agence |
| Not enough funds | Insuffisance de fonds |
| Owner payout | Reversement propriétaire |
| Ready to pay | Prêt à décaisser |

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
  excess (error code `payout_exceeds_available`, localized in the UI), and reserves the funds in the same
  transaction (§3.5);
- `GET /accounts/agency/funds` returns agency funds available for advances (§3.4);
- payment batches gain a funding plan and the states of §3.7 on the existing `/payment-batches` resource
  (state changes as PATCH with an `action`).

Screens stay up to date through the existing real-time events (a collection clears, an advance is approved,
a payout is sent), but every funding check and reservation is made against the database, never against
what a screen last showed.

## 6. Increments

1. Funds read model and owner funds sheet; Funds tab (read only); funding rules of §3.3 enforced.
2. Payout starts at Available; the three choices on a shortfall; advance approved by the agency owner with
   agency funds checked (§3.4); funds reserved on creation (§3.5).
3. Payment batches with a funding plan and approval; Approvals and exceptions queue with My Work
   assignment; Payables and History with funding; tabs reorganised; owner Payouts tab; spreading an expense.
4. Expenses from maintenance appear as deductions (depends on the maintenance workflow proposal).
5. Later: sending-account balance from reconciled bank and mobile money statements (§3.8) becomes a
   block instead of a warning; cash-flow forecast; sending payments automatically.

## 7. Open points

- Guaranteed rent under an engagement (§3.6) is out of scope until an agency needs it.

Decided: clearance follows the current model (decided 2026-12-07): mobile money counts as cleared when it
is recorded; a cheque counts only once it is settled.
