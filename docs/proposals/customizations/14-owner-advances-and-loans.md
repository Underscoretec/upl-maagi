# Owner advances, loans and statement lines

## Revision History

| Version | Date | Change |
|---------|------|--------|
| 0.1 | 2026-11-21 | First version in the repo. Brings in the design worked out with a client agency (proposal pages v0.1–v0.6): proposal A (advance register) adopted, loans as a second kind of record, the four-attribute statement-line model, partial payouts, the review bucket, and agency settings. Defaults confirmed. Implementation plan: [owner-financing implementation plan](../../implementation/agency/financial/owner-financing/implementation-plan.md). |
| 0.2 | 2026-11-21 | Recipient names never create vendors. |
| 0.3 | 2026-11-21 | Advances are held apart from the owner's balance (model B): paying out does not touch it, recovery from rent is an explicit posting. Trust-funded advances sit in an `owner_advances` bucket. |
| 0.5 | 2026-12-12 | The review bucket is import clean-up: lines are sorted out from the Payment Center's approvals and exceptions queue (agency queue, no assignee), with outcomes for a payment to the owner, a line settled before go-live and a duplicate. Move, ask and day-to-day manual holds are dropped. |
| 0.4 | 2026-12-12 | Owners don't collect rent: `rent_received_by_owner` is no longer produced. A rent line on a statement is the owner's own rent paid for them, rent the agency advanced, or what the rent paid for. Provisions are money kept back for future repairs and charges. The export's own expense category settles a line's purpose. |

## Problem

Agencies regularly put money into an owner's account before the owner's own funds cover it:

- **Advances.** The owner asks for money, the agency finds nothing in reserve, pays the owner (or a cost for them), and takes it back from the next rent collections.
- **Loans.** The agency funds something rent isn't expected to repay, such as preparing a property for sale, and is repaid from another source (the sale proceeds, the owner's own payments).

Owner statements also carry many other kinds of line: payouts (often several, by mobile money and by bank), owner costs, refunds to renters, provisions, rent the owner collected directly. Today MAAGI records most of these as a single "owner expense" with a category, and nothing says whether a line was funded by the owner or by the agency, how it was paid, or to whom.

MAAGI already has an owner advance record, but it can't be used:

1. No screen reaches it: `OwnerAdvancesView.vue` exists but is not routed.
2. Recovery is triggered only from the legacy payment posting path. The invoice-first path, the default everywhere, posts the owner's rent share without recovering advances.
3. A cost paid for an owner with no funds can't become an advance, and the import has no step that creates advances.

## Design principles

- **Designed for most agencies.** One agency's files test the model; they don't define it.
- **Purpose is separate from funding, channel and recipient.** An advance is a way of funding a line, not a kind of line. A mobile money transfer can be a payout or a vendor payment.
- **Nothing is guessed.** In MAAGI, staff choose the attributes when they record a line. On import, rules classify what they can; anything they can't settle goes to a review bucket, never to a best guess.
- **The trust always reconciles.** Every new kind of money (under review, lent from trust) has its own row in the trust cash breakdown.

## 1. Statement lines

Every line that takes money from an owner's share carries four attributes.

| Attribute | Values |
|---|---|
| Purpose | `payout` · `owner_cost` with a type (`works`, `service`, `utilities`, `tax`, `legal`) · `paid_on_owner_behalf` · `renter_refund` · `reserve_held` · `agency_charge` · `rent_received_by_owner` · `advance_recovery` |
| Funded by | `owner_funds` · `agency_advance` · `agency_loan` |
| Channel | `bank_transfer` · `mobile_money` · `cash` · `cheque` · `offset` |
| Recipient | `owner` · `third_party` (on the owner's instruction) · `vendor` · `renter` |

- Channels come from the payment methods the agency has turned on, which are a customizations dimension (no new table). The mobile money provider is a detail of the channel.
- A payout to a relative or to a designated account is a `payout` with recipient `third_party`.
- `agency_charge` lines (commission, fees) are calculated by MAAGI. Imported commission lines are reconciled against MAAGI's own figures, not posted.
- Owners don't collect rent. A rent line on an owner statement ("Loyer Mars 26 Appartement Zone 4") is the owner's own rent paid for them to their landlord (`paid_on_owner_behalf`), rent the agency advanced to the owner ("Avance (Loyer …)", a `payout`), or, when it names a cost ("Loyer Fév 26 … (Travaux plomberie)"), that cost. `rent_received_by_owner` stays a valid value for old records but is no longer produced.
- `reserve_held` is money the agency keeps back from the owner's rent for future repairs or charges that fall due (security, cleaning, service charges).
- When the export carries its own expense category (`categorie_depense`), that category settles the purpose; the description still gives the cost category, channel and recipient.
- A recipient name never creates a vendor. Imports link a name only to an existing vendor with exactly that name; otherwise the name stays on the line as written. Legacy statements name people, relatives and free text, and vendor records made from them would be fictitious.

### Partial payouts

A settlement works out what the owner is due. Paying it is a separate step that can take several payments, each with its own channel, recipient, date and reference: part by mobile money now and the rest by bank transfer later, or numbered instalments. The statement lists each payment and what is still to pay, and the settlement is closed when the last payment is made.

## 2. Classification and the review bucket

### Rules

Import rules map a line's description to the four attributes. They come in three layers, each overriding the one before:

1. **Platform:** the purposes and generic words (commission, refund, deposit, transfer).
2. **Country:** local vocabulary. For Côte d'Ivoire this means utility names (CIE, SODECI), legal terms (assignation, signification, mise en demeure, huissier, notaire), and mobile money brands (Orange Money, Wave, MTN MoMo, Moov).
3. **Agency:** its own wording. A reviewer's decision can be saved as a new agency rule.

A fixed order between owner-cost types settles lines that match two of them: **utilities > tax > legal > works > service**.

### Review bucket

A line goes to the review bucket only when:

- no rule matches;
- rules for **different purposes** conflict (a conflict between two owner-cost types is settled by the order above);
- it is dated outside the import period;
- the statement's lines don't add up to its total.

A line in review is recorded as money out of trust, because it was paid, but is **not yet charged** to an owner, a cost, a deposit or an advance. The owner's balance leaves it out until it is decided, and the owner statement notes the lines still under review. The total under review appears as an "Under review" row in the trust cash breakdown.

The bucket is for import clean-up only: in the agency's day-to-day work every payment is recorded as what it is, so nothing is held by hand. Held lines appear in the Payment Center's approvals and exceptions queue, in the agency queue with no assignee. Someone sorts each one out, once and for good: which owner it belongs to, and what it was (an expense charged to the owner, an expense the agency pays, an advance to the owner, a payment to the owner, already settled before go-live, or a duplicate). The decision posts a transfer out of the bucket, dated as the original line; the last two record nothing else. Nothing is edited in place, and the history keeps who decided what and when.

Who sorts lines out: **agency owner**, **agency admin** and **finance manager** (`financial:review_decide`).

Tested on one agency's January–August 2026 file (1,013 lines with an amount, no manual labels), the rules classified 995 lines and left 18 for review, 5 of which genuinely need a person.

## 3. Advance register

Each advance is its own record. It follows the workflow agencies described:

1. **Request.** The owner asks in the portal, or staff record the request.
2. **Funds check.** MAAGI shows the owner's reserve, which is the **settled balance only**: rent collected but not yet settled doesn't count. If the reserve covers the amount, it is an ordinary payout and no advance is created. Otherwise the shortfall becomes the advance.
3. **Approval** follows the agency's rule (default: above 150,000 in the agency's currency).
4. **Payout,** as cash to the owner or a cost paid for them (`funded_by = agency_advance`). Paying a cost for an owner whose reserve is short offers to turn the shortfall into an advance.
5. **Recovery** happens at each settlement: rent share, less commission and the month's expenses, then advances oldest first, each following its plan. Whatever isn't recovered carries over to the next settlement.
6. **Write-off,** approved by a finance manager, after 180 days with nothing recovered.

Each advance has:

- **Recovery plan:** all that is left after expenses (default) · up to a % of each settlement · a fixed amount per settlement.
- **Start recovering:** the next settlement (default) or a chosen month, plus a note of what was agreed, with whom and when. Agreements are often verbal.
- **Fee or interest:** see section 5. The default is none.
- **Funding source:** see section 5.

The record builds on MAAGI's existing advance record, keeping its lifecycle (requested, approved, rejected, disbursed, partially recouped, fully recouped, written off).

### Historical import

- Advance lines on a statement that settled are imported as advances paid before that statement and recovered on it.
- A reimbursement line with no matching advance creates the missing advance. Its payout date comes from the description when it has one; otherwise it is marked "date not known, before the statement date" and listed for review.
- **Cut-off rule:** the import covers only its period. An advance not recovered by the period's end stays outstanding and is recovered when the next period is imported.
- Negative owner balances caused by import gaps are not advances and are never turned into advances.

## 4. Loans

A loan is a second kind of record in the same register. It shares the request, approval, payout, statement lines and portal view. It differs in how the money comes back.

| | Advance | Loan |
|---|---|---|
| Purpose | Bridges a gap until the next rent | Pays for something rent won't cover |
| Repaid from | Next rent settlements, after expenses, with carry-over | Chosen in the agreement: sale proceeds at closing, the owner's payments on a schedule, rent settlements, or a mix |
| When due | No due date | A maturity date, or an event (the closing of a named sale); can be overdue |
| How it's paid out | Usually one payment | Drawn in stages up to a ceiling, often straight to vendors |
| Agreement | Note of a verbal agreement | Signed agreement attached; approval by agency admin |
| Linked to | The owner | The owner, a property, and for a sale its listing |

Each drawdown is a statement line with `funded_by = agency_loan`, keeping its own purpose, channel and recipient.

### Repaying from a sale

All three paths are supported, chosen per loan:

1. **The agency receives the proceeds.** MAAGI settles the sale: price, less the sales commission, the loan outstanding with any interest or fee, and other costs. The owner is paid the rest, in one or several payments.
2. **The notary pays the owner.** The loan falls due on the closing date and MAAGI requests repayment from the owner. Unpaid amounts show as overdue.
3. **The notary pays the agency directly** out of the proceeds. The payment is recorded as a repayment received from the notary.

If the sale falls through, the agreement decides: repay by the maturity date, or switch to recovering from rent.

## 5. Funding, fees and interest

### Funding source

Each advance and loan names where the money came from. The agency sets a default and can change it per record.

An advance is a **separate amount owed**: paying it out does not touch the owner's balance. Rent then recovers it by an explicit posting at each settlement, which moves the recovered amount out of the owner's balance. That is what lets each advance carry its own start month and recovery plan without changing how payouts work.

- **Agency funds** (default). The cash leaves the agency's own account and nothing moves in trust at payout. Each recovery debits the owner's balance and credits the agency's earnings bucket: the agency is repaid out of trust.
- **Trust.** The cash leaves trust into an `owner_advances` bucket, which holds what owners owe the trust; the identity becomes cash + owner advances = everything the trust owes. Each recovery debits the owner's balance and reduces that bucket. The trust cash breakdown shows a "Lent from trust" row. The agency decides whether trust funding is allowed and can cap the total, because client-money rules restrict it in some places.

### Fees and interest

- **Fee:** a flat amount, or a % of the amount drawn, charged at payout or at repayment.
- **Interest:** a rate per month or per year on the amount outstanding, accrued daily and charged at each repayment and at maturity.
- Both are agency income, never trust cash, and appear as their own statement lines. Default: none. Both can be changed per record.

## 6. Owner portal

Owners see their funds in reserve and the amount they can ask for, and can request an advance (and, when the agency allows it, a loan). They see each advance and loan, its status and what is left to repay. The portal shows the repayment terms in plain words ("repaid from your next rent collections, after commission and expenses; no fee").

## 7. Agency settings

Defaults come from the platform and the country; the agency changes them on the Configuration screen. No internal level codes are shown in the UI.

| Setting | Options | Default | Per owner or record |
|---|---|---|---|
| Owner advances | Off · on | Off | No |
| Advance limit | None · fixed amount · months of rent share | 2 months of rent share | Per owner |
| Who can ask | Staff · staff and owners in the portal | Staff and owners in the portal | No |
| Advance approval | None · above an amount · always | Above 150,000 | No |
| Recovery order | After commission and the month's expenses | Fixed | No |
| Recovery amount | All that is left · up to a % · fixed amount | All that is left | Per advance |
| Carry over what isn't recovered | On · off (the balance goes negative instead) | On | No |
| Start recovering | Next settlement · a chosen month | Next settlement | Per advance |
| Fee | None · flat · % of the amount drawn | None | Per record |
| Interest | None · rate per month · rate per year | None | Per record |
| Funding source | Agency funds · trust (if allowed, with an optional cap) | Agency funds | Per record |
| Loans | Off · on; signed agreement required | Off; required | No |
| Loan approval | Agency admin · finance manager | Agency admin | No |
| Loan repayment from a sale | Agency receives proceeds · notary pays the owner · notary pays the agency | Chosen per loan | Per loan |
| Write-off | Approver and days without recovery | Finance manager, 180 days | No |
| Review bucket reviewers | Roles | Finance manager, agency admin | No |
| Statement wording | Labels for advance, loan and recovery lines | Per country language | No |

## 8. Alternatives considered

**Owner funding line (proposal B).** The owner's balance may go below zero up to a limit, and rent brings it back up. There is no record per advance. It is simpler, but rejected because:

- it can't defer recovery by agreement;
- an owner request still needs a record for approval and history;
- fees can only be agency-wide;
- negative balances caused by data errors would look like advances.

Its strength, recovery after expenses with carry-over, is the default plan in the register.

## 9. Open items

- One agency's remaining data questions (a renter refund with no renter named, a cancelled letting whose original payment is missing, a statement that may belong to another owner) are handled by the review bucket and don't block the build.
- Interest accrual convention (actual/365 or 30/360) is decided per country in increment 9.
