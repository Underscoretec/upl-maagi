# Model B — rollout roadmap & phase tracker

> The phased path from the "agency Net Balance is −2.99B" issue to a fully correct, documented, and
> rolled-out trust-accounting ledger. Tracks **what's done** (Phase 1a/1b + opportunistic fixes) and
> **what remains** (Phase 2–6), plus the parallel **status-model** track.
>
> Design authority: [model-b-trust-accounting-implementation-plan.md](./model-b-trust-accounting-implementation-plan.md)
> (the exact legs & invariant) and [account-status-model-and-owner-lifecycle.md](./account-status-model-and-owner-lifecycle.md)
> (the status track). This file is the **tracker**; those are authoritative for design.

## Revision history

| Date | Version | Change |
|------------|---------|--------|
| 2026-10-07 | 1.0 | Initial roadmap. Maps the completed Phase 1a/1b + the #1169/#1171/#1172 detour fixes, and lays out Phase 2–6 + the status-model track. |
| 2026-10-08 | 1.1 | Status-model decisions locked — re-ordered the S-track to **enum-split-first** (4-state lifecycle as projection, dormant=freeze). #1173 (Phase 1 + fixes) and #1174 (docs) merged. |

---

## The initial issue (recap)

The KCRA re-import showed an agency **Net Balance of −2.99B** (→ −487M on the 2026 file). Root cause
(agency-account audit + SWAD v3.1 "Known Divergences"): the single `AccountType="agency"` ledger
account **commingles** the agency's own commission/P&L with **pass-through client cash** (owner
payouts, advances, on-behalf vendor payments, renter refunds), several posted with **inverted signs**;
`sales_commission` self-cancels. "Fully resolving" it means the agency **commission** account holds
only `commission − opex`, client cash lives in a **trust** account, deposits are a **liability**, the
**trust identity** reconciles, historical data is corrected, and it's documented + rolled out.

---

## Phase status at a glance

| Phase | Scope | Status |
|---|---|---|
| **1a** | Owner payout → agency **cash** account, not commission | ✅ done (`88486abec`) |
| **1b** | Rent **cash-in** receipt leg + surface **trust cash** in UI | ✅ done (`08ad76ca9`, `32d80217c`) |
| **— detour —** | #1169 payout source_id · #1172 period summary (be+ui) · #1171 per-property commission | ✅ done (branch, unpushed) |
| **2** | **Deposits** as a liability + full **B-collect-2** item-type recognition + **`commissionableBase()`** | 📋 planned |
| **3** | **Sign-bug** category fixes (vendor/refund/advances) + `balanceDelta` cleanup (unsigned legs) | 📋 planned |
| **4** | **`other`** pass-through account (statutory / utility) | 📋 planned (optional / lower priority) |
| **5** | **Reconciliation view** → trust identity + **historical backfill** | 📋 planned |
| **6** | **SWAD v4.0** rewrite + **rollout** (flag flip to prod) | 📋 planned |
| **S** | **Status model** — owner lifecycle projection + import reconciliation + two-axis **badges** | 🔨 decisions locked; executing (enum-split-first) |

Everything in Phase 1 + the detour currently lives **unpushed** on `feat/model-b-phase1-agency-cash-split`.

---

## Done

### Phase 1a — cash vs commission separation (the big fix)
Owner-period payouts were debiting the agency **commission** account, driving Net Balance negative.
Now routed to the agency **cash** (trust) account (`kind='cash'`). Result on KCRA: commission reads a
correct **+18,977,640**; the payout outflow moved to trust cash. *(This alone resolved the headline
number.)*

### Phase 1b — rent cash-in + trust visibility
Rent collection now posts a **cash-in** receipt leg to the trust account (`PostAgencyCashIn`), and the
UI surfaces **Trust cash held** on the Agency Cash & P&L tab (amber warning when negative). KCRA trust
cash = −221.6M, correctly flagged as a data span mismatch (payouts cover more months than collections).

### Opportunistic fixes (found while validating 1a/1b)
- **#1169** — owner-payout legs now stamp `source_id` (were NULL; 858 entries).
- **#1172** — agency period-summary cards read the **ledger** (commission account), not
  `financial.transactions`; FE cards now follow the selected period, not just MTD.
- **#1171** — commission uses the **per-property engagement rate**, not the owner-level rate.

> These were off-plan but are prerequisites for trusting the numbers during the remaining phases.

---

## Remaining

### Phase 2 — Deposits + full B-collect-2 recognition
The core accounting-correctness phase. Currently rent recognition is partial (the invoice path splits
owner/agency on the rent portion; the schedule path and deposits/penalties are not trust-routed).

- **2a — `deposit_liability` account kind.** Add the new agency account kind; route **agency-held**
  deposits to `deposit_liability +amt`; **owner-held / previously-satisfied** deposits get **no ledger
  leg** (informational). *(plan §Target account model, §Other categories)*
- **2b — B-collect-2 recognition.** `deriveRentCollection` becomes **receipt + item-type-routed
  recognition** per `LineKind`: rent/prepaid → `owner` + `agency` (commission); penalty/fee/gift →
  `agency`; deposit → `deposit_liability`; pass-through → `other` (Phase 4, interim → agency flagged).
  Align the **invoice path** (`invoice_ledger_poster`) so both posting paths produce identical legs.
  *(plan §B-collect-2)*
- **2c — `commissionableBase()` unification.** One shared commission computation consumed by the
  schedule path, the invoice path, **and** the owner-statement + disbursement — killing the three
  divergent calculations and activating the dead `commission_eligible` flag. Folds in #1171's
  per-property rate as the canonical base. *(plan §Commission scoping)*

**Exit check:** project a mixed payment (rent + penalty + agency-held deposit) and assert the trust
identity holds leg-for-leg (plan's worked example: Δcash +500k == owner +360k + deposit_liability +50k
+ agency +90k).

### Phase 3 — Sign-bug fixes + balanceDelta cleanup
Stop the remaining pass-through categories from corrupting the commission account.

- Fix `deriveVendorPayment`, `deriveRenterRefund`, `deriveOwnerAdvanceDisbursement`,
  `deriveOwnerAdvanceRecoupment` to the **trust pattern** with correct signs (audit rows: vendor −108M
  on P&L; advance disburse/recoup and refund all wrong-signed). *(plan §Other categories)*
- `balanceDelta`: add the new account cases; **store legs unsigned** and drop the Path-1 pre-signed
  special case (removes the `Negate()` hack).

**Exit check:** each fixed category projects to the correct account with the correct sign; `agency`
(commission) only ever moves on commission/opex.

### Phase 4 — `other` pass-through account (optional)
New `other` agency kind for amounts owed to third parties (statutory, utilities) that transit the
agency but are neither owner payable nor agency revenue. Until this lands, Phase 2b routes them to
agency revenue with a flag. Lower priority — only material if KCRA has statutory pass-throughs.

### Phase 5 — Reconciliation view + historical backfill
- Replace the raw-amount `transaction_reconciliation` `SUM=0` view (valid only for pre-signed rent
  legs; false signals elsewhere) with the **trust-identity** assertion per tenant:
  `agency_cash == Σ owner payables + Σ deposit_liability + Σ other + agency (commission − opex)`.
- **Backfill:** re-project (replay `transaction.created`) or an append-only corrective migration to
  re-route historically mis-posted entries so production data matches the new model. *(plan §Migration)*

**Exit check:** the trust identity reconciles to 0 for KCRA after backfill; the new view shows no false
"unbalanced" signals.

### Phase 6 — SWAD v4.0 + rollout
- Rewrite `docs/architecture/account-ledger-swad.md` to **v4.0**, documenting Model B as *the* design
  (not a divergence note): new account types, the B-collect-2 example, the trust identity, sign
  conventions, `commissionableBase()`.
- **Rollout:** flag flip / staged enablement to prod per the dev→prod parity rules.

---

## Parallel track — Status model (independent of the legs)

From [account-status-model-and-owner-lifecycle.md](./account-status-model-and-owner-lifecycle.md)
(decisions **locked** — §8). Does **not** depend on Phase 2–6 and can proceed alongside. Re-ordered to
**enum-split-first** per the locked decisions:

- **S1 — enum split (up front).** Migration: add `owner_accounts.account_state` (stored accounting axis
  incl. `frozen`), backfill from `status`; add the owner **lifecycle read view** projecting
  `draft/active/dormant/inactive` from the engagement portfolio; stamp `closed_at` on close.
- **S2 — domain two-axis model.** `OwnerAccountState` (accounting) + derived `OwnerLifecycle`
  (projection); `dormant → frozen` blocks new postings; owner creation starts `draft`.
- **S3 — reconciliation + single source of truth.** Import `PostProcess` + runtime handlers
  (`engagement.activated` / `engagement.paused`, extending `engagement.closed`); dashboard + ledger both
  read the projection → kills the 92-vs-91 drift.
- **S4 — two-axis badges.** Renter lifecycle chip from `lease.status` + existing financial chip; owner
  lifecycle chip (projection) + `account_state` chip. *(the originally requested renter + owner badges)*
- **S5 — SWAD refresh** for the two-axis owner model.

---

## Suggested sequencing

1. **Finish the current branch** — verify Phase 1a/1b + detour fixes, then **push + PR** (auto-closes
   #1169/#1171/#1172).
2. **Phase 2** (deposits + B-collect-2 + commissionableBase) — the correctness core; biggest remaining
   lift.
3. **Phase 3** (sign fixes) — can overlap Phase 2; both touch the projector derive functions.
4. **Phase 5** (reconciliation view + backfill) — once 2+3 make new postings correct, fix history.
5. **Phase 4** (`other`) if KCRA needs it; **Phase 6** (SWAD + rollout) last.
6. **Status track (S1/S2)** — in parallel whenever; S1 resolves the owner-count drift the user raised.

## Dependencies

- Phase 5 backfill depends on Phase 2+3 (the new legs must be correct before replaying history).
- Phase 6 rollout depends on Phase 5 (reconciliation must be green in dev first — dev/prod parity rule).
- Status track is independent; S2 badges are the home for the UI work requested.
