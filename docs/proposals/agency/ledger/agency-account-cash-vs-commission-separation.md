# Agency account: separate cash from commission (the "Net Balance" −2.99B)

## Revision History

| Date       | Author | Change |
|------------|--------|--------|
| 2026-10-06 | sdeby  | Initial draft. Root-caused the KCRA Dashboard "Net Balance" of −2,990,963,788 to a single `AccountType="agency"` ledger bucket that commingles commission revenue with owner-payout cash outflows. Proposes options. |
| 2026-10-07 | sdeby  | Added comparison to the SWAD original intent: the real defect is that `owner_period_payout` is an UNBALANCED transaction (all 429 KCRA payouts flagged `unbalanced`), violating the balanced double-entry invariant, and corrupts the commission account. Added the agency_cash-vs-commission leg classification and the Model A (operating) vs Model B (trust) distinction; recommend Model B. |
| 2026-10-07 | sdeby  | Updated recommendation: Model B (A1) is now the locked implementation plan (B-collect-2); #3 merged (#1165). This doc is the root-cause/rationale; the plan is authoritative for the design. |

## Problem

The legacy Dashboard "Revenue Pulse" card shows **Net Balance = −2,990,963,788 F CFA** for KCRA while
MTD Income and MTD Expenses both read 0 — an obviously wrong, alarming figure.

`Net Balance` = the **stored balance of the tenant's `commission_revenue` agency account**
(`AgencyAccountService.GetStats` → `account.Balance`, `agency_account_service.go:361`;
`GetByTenantID` → `AgencyAccountKindCommissionRevenue`, `agency_account_repository.go:47`). It is an
**all-time** balance, unrelated to the **month-to-date** income/expense figures shown beside it — so
the card juxtaposes two different axes.

That account's balance decomposes as:

| Source | Entries | Amount |
|--|--|--|
| `agency_commission / commission_income` | 605 | **+18,977,640** (correct — the earned commission) |
| `owner_period_payout / "Sortie de caisse"` | 2426 | **−3,009,941,428** |
| **Net (= displayed Net Balance)** | | **−2,990,963,788** |

So owner-payout cash-out legs are posted to the **commission-revenue** account, dragging it ~−3.0B.

## Root cause

The ledger `AccountType` enum has a **single** agency bucket — `renter`, `owner`, **`agency`**, `vendor`
(`ledger_entry.go:71-74`). There is no distinct *agency cash* vs *agency commission* ledger account.

`deriveOwnerPayout` (`ledger_projector_derive.go`) emits the payout's cash-out leg to
`AccountTypeAgency` — its own comment calls it **"agency_cash"** — but with only one agency account
type, that leg lands on the same account that accrues commission revenue. Meanwhile a **separate
"Agency Cash Account" (kind = `cash`) exists and sits at balance 0** — the ledger never touches it.
That dormant cash account is strong evidence the model *intended* to separate agency cash from
commission, but the ledger projector only ever resolves the commission-revenue account.

Net effect: one account mixes two unrelated flows (commission earned **+**, owner cash paid out **−**),
and its balance — which is neither a meaningful "commission revenue" nor a clean "cash position" — is
surfaced to users as **"Net Balance."**

## Comparison to the original architecture (SWAD) — and the real defect

Reviewing `docs/architecture/account-ledger-swad.md` (the canonical Account Ledger
design) reframes this proposal. The SWAD is explicit on two points:

1. **Balanced double-entry is the invariant.** "Every money movement is an immutable,
   balanced double-entry journal; `balance ≡ SUM(lines)`" (target-accounting-model §1),
   and the `transaction_reconciliation` view flags any transaction whose legs don't sum
   to zero as `unbalanced`. The canonical rent payment obeys this: −500k renter + 450k
   owner + 50k agency = **0**.
2. **The agency account is a commission / P&L account** — `Balance = income − expenses`,
   where income = commission + service fees and expenses = the agency's *operational*
   costs (office, marketing). Owner payouts are **not** in that model: they are client
   money (collected rent passed through to owners), tracked as the owner payable.

Against that, the live `owner_period_payout` is a **malformed, unbalanced transaction**:
it posts owner −X **and** agency −X (= −2X), and the agency leg lands on the
`commission_revenue` account. **All 429 KCRA payout transactions are flagged
`unbalanced`** by the reconciliation view (net −1.01B). So the headline issue is not
merely "commingling" — it is that **owner payouts violate the core double-entry
invariant** and corrupt the commission account as a side effect.

### So the fix is: make the payout balance, with the offset off the commission account
A correct payout settles the owner payable and moves cash — it must **not** touch
`commission_revenue`. Restoring balance requires an account to carry the cash-out
offset, which is exactly the `agency_cash` this proposal introduces. But note the SWAD
model never posts the **gross cash-IN** on rent collection (the agency is credited only
the commission), so a cash account cannot balance in isolation — the inflow side must
be added too. This is why the half-measure ("route only the payout cash-out leg to a
cash account") is insufficient; see Model A vs B below.

### What belongs in `agency_cash` vs `commission_revenue`
Classifying every current `AccountType="agency"` leg by what the projector comments
already call it:

| Flow (category / leg) | Belongs in |
|---|---|
| rent commission earned (`rent_collection` leg 3); `agency_commission` / `sales_commission` *revenue* legs | **commission_revenue** |
| **gross rent received** (`rent_collection` — MISSING today, must be added for a coherent cash book) | **agency_cash (in)** |
| commission/sales commission *received* (the cash side of those) | agency_cash (in) |
| `owner_period_payout`, `owner_advance_disbursement` | agency_cash (out) |
| `owner_advance_recoupment` | agency_cash (in) |
| `vendor_payment`, agency-borne `expense`, `renter_refund` | agency_cash (out) |

**Two coherent target models:**
- **Model A — agency operating cash only:** `agency_cash` holds the agency's *own* money
  (commission received, operating expenses). Owner payouts do **not** touch it — they
  settle the owner payable, funded from a client/trust balance. Smallest change that
  keeps `commission_revenue` clean, but needs the payout's offset to live somewhere
  (the trust balance), i.e. it still implies Model B's trust account.
- **Model B — client/trust cash (recommended):** collected rent is held *in trust*:
  rent gross **in**, owner payouts + on-behalf vendor/expense **out** (net ≈ owner
  payable); the agency's commission is swept to operating cash; `commission_revenue`
  holds only earned commission. This matches property-management trust accounting and
  is the only model under which every payout is a balanced transaction.

Recommendation within A1: implement **Model B (trust accounting)** — add the rent
cash-in leg and route payout/vendor/refund cash-out to the trust/cash account, leaving
`commission_revenue` to mean exactly what the SWAD says.

## Relationship to the other two issues

- **#3 (fixed, this branch):** `deriveOwnerPayout` posted the **gross** collected (`t.Amount`) instead
  of the **net** reversed (`t.NetAmount`), inflating payouts from 2.2B to 3.0B. With #3, the commingled
  balance becomes ≈ +18.98M − 2.2B, still deeply negative — because the **account is still the wrong
  one** (this proposal).
- **#2 (mitigated):** the import loaded owner payouts for 2020–2026 but rent for only Jan–May 2026.
  Scoping disbursements to the 2026-only reversements export shrinks payouts to ~421M, but the
  **commingling remains** regardless of data scope.

## Options

### Option A — Separate agency cash from commission in the ledger (full fix)
Give the ledger a distinct cash account for agency outflows so `owner_period_payout` (and other
cash-out categories) post there, leaving `commission_revenue` to hold only earned commission.

Two sub-variants:
- **A1 (new account type):** add `AccountType = "agency_cash"`, point the payout cash-out leg at it, and
  resolve it to the existing `kind='cash'` agency account in the projector's `resolveAccountIDs`.
  Commission stays on `AccountType="agency"` → `kind='commission_revenue'`.
- **A2 (route by kind within `agency`):** keep one `AccountType="agency"` but have the projector pick
  the account **by kind** per category (cash-out → `cash`, commission → `commission_revenue`). Less of
  an enum/contract change; more routing logic.

Impact: changes which account each agency leg hits → **historical balances recompute** on the next
projection/re-import. Needs a migration/backfill story for already-projected tenants (or is naturally
corrected by the re-import flow, which wipes + re-projects). Touches `deriveOwnerPayout`,
`resolveAccountIDs`, possibly the account-type enum + any reader that assumes one agency account.
This is the **correct** long-term model but the larger change.

### Option B — Fix the surface, retire the legacy metric (low effort)
The −2.99B is only shown on the **legacy `/dashboard`**, which
[`unapplied-payments-kpi-and-dashboard-retirement.md`](../unapplied-payments-kpi-and-dashboard-retirement.md)
already plans to **retire** in favour of Home → Overview. The authoritative Financial Overview
(Total Rent Collected 281M, Total Commissions 18.98M) reads correct, purpose-built sources — it does
**not** show this commingled balance. So:
- Retire / stop surfacing the commingled "Net Balance" tile (or relabel it precisely as the
  commission-account balance, which it is), and
- Let Home → Overview be the single financial-health surface.

This removes the misleading number without the ledger-model surgery. It does **not** fix the underlying
commingling (the commission account still nets payouts), so any future consumer of that account's
balance would still be wrong.

## Recommendation (updated 2026-10-07)

**Both tracks are now decided:**
- **Option B (surface):** retire/relabel the legacy Dashboard "Net Balance" — the interim, zero-risk
  step, aligned with the dashboard retirement (#1160).
- **Option A1 (ledger fix):** the real fix — **`agency_cash` trust account** — is now **specified and
  locked** as **Model B** in
  [`model-b-trust-accounting-implementation-plan.md`](./model-b-trust-accounting-implementation-plan.md)
  (B-collect-2 rent collection + item-type routing). That plan supersedes the "schedule for later"
  framing below.
- **#3 (net-not-gross)** shipped independently (**merged #1165**) — correct regardless of A vs B.

## Verification (for Option A, when taken)
- Projector unit tests: `owner_period_payout` cash-out leg resolves to the **cash** account, commission
  to **commission_revenue**; the commission account balance no longer moves on a payout.
- Integration: re-project a tenant with commission + payouts; assert `commission_revenue` balance ==
  Σ commission, `cash` balance == Σ(inflows − payouts).
- Live KCRA smoke after a re-import: commission account ≈ +18.98M; cash reflects collections − payouts.

## Out of scope
- #3 (net-vs-gross) — already fixed.
- The legacy Dashboard retirement mechanics — tracked in the #1160 proposal.
