# Owner + Agency ledger legs — timing decision (accrual vs cash)

**Status:** Decision needed — **recommendation: Option A (cash-basis, on collection).** Blocks the next G4 slice (BACKLOG §A IF-4 "owner + agency legs").
**Context:** the renter-AR leg shipped (charge on invoice issue, payment per allocation — PRs #599/#600, both invoice-creation paths). This decides *when* the **owner-payable** and **agency-commission** legs post so the invoice lifecycle fully feeds the `*_accounts` ledger.

## Revision History

| Date | Change |
|------|--------|
| 2026-08-08 | Initial decision note. Frames accrual vs cash for the owner/agency legs; recommends cash-basis. |
| 2026-11-29 | A partial payment covers the rent lines first, then the deposit, then fees and charges, then penalties (`Invoice.SplitPayment`), instead of a share proportional to the lines. A fully paid invoice splits the same way. |

## The question

When the invoice lifecycle posts to the ledger, **when do the owner-payable (rent net of commission) and agency-commission legs fire** — at invoice **issue** (accrual), or at **collection** (cash)?

Today the schedule-driven `PostRentPaymentDoubleEntry` posts all four legs (renter charge, renter payment, owner net-of-commission credit, agency commission) **at payment time**, computing `commission = rate × payment`, `owner = payment − commission` (`ledger_service.go:562-566`), with the rate from `CommissionLookupService.GetRateAt(ownerID, asOf, tenantID)`.

## Option A — Cash-basis (post owner + agency legs on collection)

On each **allocation** (where G4 already posts the renter *payment* leg), also post: Cr owner payable (rent portion − commission) + Cr agency commission — on the rent portion of the amount collected (rent lines first, see the 2026-11-29 revision).

**Pros**
- **Matches trust-accounting reality:** the agency can only owe the owner, and only earns commission, on money **actually collected**. `owner_accounts.balance` is the *collected/disbursable* balance that owner disbursement pays from — accrual would let it show funds that can't be disbursed.
- **The renter-accrual / owner-cash asymmetry is correct and standard:** the renter owes when **billed** (charge at issue — already shipped); the owner/agency realize on **collection**. This is the normal property-management model (payments held, owner paid net-of-commission from collected funds).
- **Mirrors today's timing exactly** → IF-1 reconciliation is trivial (same numbers, same timing as the current 4-leg; only the *trigger* moves from rent_payment to allocation).
- **Smallest change:** reuse the existing split math + `CommissionLookupService.GetRateAt`.

**Cons**
- Not "true" accrual — owner/agency P&L doesn't recognize uncollected rent as receivable/revenue. (For MAAGI this is a feature, not a bug — see above.)

## Option B — Accrual (post owner + agency legs at invoice issue)

At invoice issue, recognize owner-payable + agency-commission-revenue immediately; collection then moves cash.

**Pros**
- Textbook accrual revenue recognition; owner statements could show "earned but uncollected."

**Cons**
- **Breaks the "disburse only collected" invariant.** Requires splitting owner accounts into **accrued vs collected/disbursable** sub-balances, and changing disbursement to read the collectable balance — a much larger change with real over-payout risk if gotten wrong.
- **Diverges from today's timing** → reconciliation must model the accrual-vs-collection gap; harder to prove parity during dual-run.
- Needs a revenue-recognition policy for arrears/write-offs (reverse accrued commission on non-collection).

## Recommendation — **Option A**

Cash-basis for owner + agency legs, keeping renter-AR accrual (charge at issue). It matches how the agency actually holds and disburses money, mirrors current timing (trivial reconciliation), and is the smallest safe step. Accrual (B) is a legitimate future enhancement but is a separate, larger project (accrued/collected split + disbursement changes) and is **not** required for the close-out.

## Implementation sketch (Option A, once approved)

- In `InvoiceLedgerPoster.PostPaymentForAllocation` (or alongside it), after the renter payment leg, post the owner + agency legs for the allocation:
  - `rate = CommissionLookupService.GetRateAt(ownerID, alloc.AppliedAt, tenantID)`; `commission = rate × rentPortion`; `owner = rentPortion − commission`.
  - `PostChargeToOwner`/`PostPaymentToOwner` (owner credit) + the agency-commission credit, reusing the existing split (mirror `PostRentPaymentDoubleEntry` legs 5/6).
- **Rent portion only** (first slice): commission applies to the **rent** component. Deposits are a held liability (not owner income, not commissionable); standalone agency fees are agency revenue, not owner-shared. Scope to rent-only invoices first (consistent with G4's renter-leg scope); deposit/fee composition split is a follow-up.
- **Idempotent** per allocation + leg (distinct `SourceType`/`SourceID`, e.g. `("owner_allocation", allocID)`, `("agency_allocation", allocID)`), sharing the flag gate; non-fatal on owner/commission resolution failure.
- Resolve the owner via the invoice's lease → engagement → owner (the same chain the owner statement + commission lookup already use).

## Open sub-questions to confirm (defaults proposed)

1. **Commission on fees?** Default: **no** — commission on rent only; fees are agency revenue booked separately. (Matches the fee catalog's `commission_eligible` intent — verify per agency.)
2. **Deposit handling on collection?** Default: deposit stays a **held liability** (no owner/agency legs). Deferred to the deposit slice.
3. **Rate source:** reuse `CommissionLookupService.GetRateAt` (historical, per-owner, as-of `alloc.AppliedAt`) — same as the current 4-leg.
