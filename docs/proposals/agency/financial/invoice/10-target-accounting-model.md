# Target Accounting Model (clean-slate principles)

**Status:** Design (principles) — anchors the invoice-first close-out (`05` §9, `BACKLOG.md` §A IF-1..IF-10)
**Scope:** how the ledger + `*_accounts` should relate to invoices; corrects the "invoice is the single feeder" oversimplification.

## Revision History

| Date | Change |
|------|--------|
| 2026-08-08 | Initial principles. Added the `agency_accounts` expansion — the agency ledger is a general P&L/cash book, only its rent-commission slice is invoice-driven — and the resulting reconciliation/G4 scoping. |
| 2026-08-08 | Added symmetric `owner_accounts` + `renter_accounts` feeder breakdowns (from live ledger categories) and a summary table of each account's invoice-reconcilable slice vs its GL-native feeders. |

## Principles (target)

1. **The general ledger is the single source of truth; `*_accounts` balances are projections.** Every money movement is an immutable, balanced double-entry journal. `renter/owner/agency` balances are folds over journal lines — never written directly. `balance ≡ SUM(lines)` by construction, so reconciliation is an invariant, not a task.
2. **One posting service; no side channels.** A balance may only change via a balanced entry through that service. *The invoice-first gap was exactly a side channel* — `invoices`/`payment_allocations` were written but never posted a journal, so they never reached the accounts.
3. **Append-only journal + idempotent postings** keyed by event id. Corrections are new entries, never balance edits; replay/re-import safe; balances always re-derivable.
4. **Accounts are already the right bones.** MAAGI's `owner`/`renter`/`agency` accounts + the single `LedgerProjector` are correct. The close-out changes *what feeds them*, not the accounts.

## The invoice is the feeder for RENT BILLING only — not the GL as a whole

The invoice lifecycle posts exactly the **rent-billing** double-entry:
- **Invoice issued** → Dr renter AR / Cr owner rent-payable / Cr agency rent-commission (this is **G4**, not yet built).
- **Payment allocated** → Dr cash / Cr renter AR.

That is the *only* subset the invoice-first cutover re-sources. Many other business events feed the same GL independently and **must not** be forced through invoices.

## `agency_accounts` — a general P&L / cash ledger, mostly NOT invoice-driven

Verified from the live agency-account ledger categories (`financial.ledger_entries WHERE account_type='agency'`):

| Category | Driver | Invoice-driven? |
|---|---|---|
| `rent_collection` (commission) | rent 4-leg / rent invoice | ✅ **only this slice** |
| `vendor_payment` | agency pays vendors (AP) | ❌ |
| `expense_payment`, `office_rent`, `travel`, `office_supplies`, `professional_accounting`, `professional_legal`, `software_subscription`, `bank_fees`, `marketing`, `other` | agency operating expenses | ❌ |
| `sales_commission` | property sales (sales module) | ❌ |
| `owner_period_payout`, `owner_advance_disbursement`, `owner_advance_recoupment` | owner cash movements through agency | ❌ |
| `renter_refund` | refunds | ❌ |

So the agency P&L is: **rent commission (invoice-fed) + expenses + sales commission + vendor AP + owner advances/disbursements + refunds**. Each non-rent stream is its own balanced journal (via `agency_account_service`, `expense_service`, `payment_center_service` vendor payments, `owner_advance_service`, the sales `financial_adapter`) and stays that way.

## `owner_accounts` — rent income + payouts are invoice-related; maintenance & advances are not

Verified from the live owner-account ledger categories:

| Category | Driver | Invoice-related? |
|---|---|---|
| `rent_collection` (credit) | owner's net rent income (rent minus commission) | ✅ **invoice-driven** |
| `owner_period_payout`, `payout` (payment) | disbursement of the owed balance to the owner | ◑ settles the invoice-derived balance (cash-out side) |
| `vendor_payment`, `repair` (debit) | owner charged for maintenance on their property | ❌ (maintenance/vendor) |
| `owner_advance_recoupment`, `owner_advance_disbursement` | agency advances to the owner + recoupment | ❌ |

Owner balance = **rent income (invoice-fed) − payouts − maintenance charges − advance movements**. Only the first two relate to the rent invoice; the payout is the cash-out that settles the invoice-derived receivable, so IF-1 reconciles `rent_collection` + payouts as the invoice slice, and excludes maintenance/advances.

## `renter_accounts` — essentially all rent-billing (cleanest to reconcile)

Verified from the live renter-account ledger categories:

| Category | Driver | Invoice-driven? |
|---|---|---|
| `rent_collection` (charge + payment) | the renter charge + payment legs — core rent AR | ✅ |
| `rent_payment` (payment) | legacy `PaymentReceivedEventHandler` path (`createFinancialPaymentRecord` / `PostRentPaymentDoubleEntry`) | ✅ (rent) |
| `renter_refund` (debit) | refund of overpayment | ◑ (ties to credit balance) |

Renter AR is almost entirely rent-billing, so it reconciles most directly against `invoices` outstanding + `payment_allocations` + `renter_credit_entries` (refund ↔ credit). This is the account where the invoice-first swap is most complete.

## Summary — which slice each account exposes to the invoice reconciliation

| Account | Invoice-reconcilable slice | Out of scope (GL-native, other feeders) |
|---|---|---|
| `renter_accounts` | `rent_collection` (charge+payment), `rent_payment`; refunds ↔ credit | — (almost nothing) |
| `owner_accounts` | `rent_collection` (net income) + payouts | `vendor_payment`, `repair`, owner advances |
| `agency_accounts` | `rent_collection` (commission) | `expense_*`, `vendor_payment`, `sales_commission`, owner advances, refunds |

## Implications for the close-out

- **G4 scope:** invoice issue/settlement posts only the **rent-billing** legs (renter charge + owner rent-payable + agency rent-commission). It does **not** touch expenses, sales, vendor AP, owner advances, or refunds.
- **IF-1 reconciliation scope:** reconcile the **invoice-derived categories only** (`rent_collection` for agency; rent-income + payout for owner; renter AR for renter) against `invoices` + `payment_allocations` + `renter_credit_entries`. Reconciling the *whole* agency/owner balance would never converge — expenses/sales/advances have no rent invoice. Non-rent categories are already GL-native and out of scope.
- **After cutover:** the GL stays whole; only the rent feeder flips from schedule-driven (`rent_payments` 4-leg) to invoice-driven. All non-rent agency/owner streams are unchanged.
