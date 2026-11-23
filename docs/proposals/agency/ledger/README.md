# Agency Ledger — proposals index

This directory holds the design/proposal docs for the MAAGI **account-per-role ledger** (renter /
owner / agency accounts + the `LedgerProjector`). The canonical architecture lives in
[`docs/architecture/account-ledger-swad.md`](../../../architecture/account-ledger-swad.md); the docs
here propose the **Model B trust-accounting** rework surfaced by the 2026-10 KCRA re-import
reconciliation (agency "Net Balance" of −2.99B → −487M).

## Current status (2026-10-07)

| Decision | State |
|---|---|
| Owner-payout posts **net, not gross** (`NetAmount`) | ✅ **merged** (#1165) |
| Root cause: owner payouts corrupt the agency **commission** account; agency account commingles cash + commission; systemic sign bugs | ✅ documented (SWAD v3.1 "Known Divergences", + the docs below) |
| Target model: **Model B — trust accounting** (`agency_cash` + `deposit_liability` + `other`) | ✅ **plan locked** |
| Rent-collection entry shape: **B-collect-2** (receipt + item-type-routed recognition) | ✅ **locked** |
| Commission scoping: one shared `commissionableBase()`, driven by `commission_eligible` / `LineKind` | 📋 planned (in the plan) |
| Implementation | ⏳ not started |
| SWAD rewrite to make Model B the documented design (v4.0) | 📋 planned, **after** implementation |

## Phase tracker (done vs remaining)

- **[model-b-rollout-roadmap.md](./model-b-rollout-roadmap.md)** — the phased path from the "agency
  Net Balance −2.99B" issue to a fully resolved, documented, rolled-out ledger. Tracks completed
  **Phase 1a/1b** (+ the #1169/#1171/#1172 detour fixes) and the remaining **Phase 2–6** plus the
  parallel **status-model** track. Start here for "what's left".

## Reading order (the Model B initiative)

1. **[agency-account-cash-vs-commission-separation.md](./agency-account-cash-vs-commission-separation.md)**
   — the problem & root cause. Why the agency "Net Balance" is wrong: owner payouts post an unbalanced
   leg to the commission account. Compares the implementation to the SWAD's original intent. *(Rationale;
   the plan is authoritative for the design.)*
2. **[money-movement-ledger-map-and-gaps.md](./money-movement-ledger-map-and-gaps.md)**
   — the holistic map of **every** money movement (events × parties × category × ledger legs), assessed
   against the external item-type-centric reference model, with the confirmed gaps and the B-collect-2
   decision. Includes the **Tax Engagement** flow (property tax = owner-borne expense paid from owner
   funds).
3. **[model-b-trust-accounting-implementation-plan.md](./model-b-trust-accounting-implementation-plan.md)**
   — **the implementation plan (authoritative).** Account model, the **trust balance-sheet invariant**,
   the exact B-collect-2 legs + item-type routing table, owner payout, the other categories (with the
   audit sign-fixes), `commissionableBase()`, the reconciliation-view replacement, migration, and the
   planned SWAD v4.0 update.

## Status-model track (separate from the leg rework)

- **[account-status-model-and-owner-lifecycle.md](./account-status-model-and-owner-lifecycle.md)**
  — design note on **status semantics**: renter vs owner `status` fields conflate *relationship
  lifecycle* with *accounting state* (owner) or keep them apart (renter via `lease.status`). Documents
  the as-is engagement / owner-account / owner-record / renter state machines, the 92-vs-91 owner drift
  (SCI Cotes D'Or, P-68JZB) and its root cause, and a proposed **two-axis** target model where the owner
  lifecycle (`draft / active / dormant / inactive`) is a **projection of the engagement portfolio**.
  Open decisions in §8. *(Design note — not yet a committed plan.)*

## Key decisions captured here

- **Model B (trust accounting):** separate the client cash the agency **holds** (`agency_cash`) and
  held **deposits** (`deposit_liability`) and third-party **pass-throughs** (`other`) from the agency's
  own **commission/P&L** (`agency`). One consistent sign convention per account type.
- **The invariant is the trust balance-sheet identity**, not a per-transaction zero-sum:
  `agency_cash = Σ owner payables + Σ deposit_liability + Σ other + agency (commission − opex)`.
- **B-collect-2:** a payment is received into trust, then **recognised across the settled invoice lines
  by `LineKind`** — the only shape that lets commission scoping, deposit custody, penalty/fee routing,
  and pass-throughs all fall out of one item-type table. (B-collect-1 — commission on the whole payment
  — was rejected; it would regress the invoice path.)
- **Commission** is scoped to **commissionable item types** via one shared `commissionableBase()`,
  killing the three divergent computations (schedule / invoice / owner-statement) and activating the
  persisted-but-dead `commission_eligible` flag.

## Related docs

- Architecture (canonical): [`account-ledger-swad.md`](../../../architecture/account-ledger-swad.md)
  — v3.1 carries a "Known Divergences & Latent Bugs (2026-10)" section; a **v4.0** rewrite to document
  Model B is planned once implemented.
- Timing decision (cash vs accrual): `../financial/invoice/11-owner-agency-ledger-legs-decision.md`
  (cash-basis) and `../financial/invoice/10-target-accounting-model.md`.
- Dashboard "Net Balance" retirement: `../unapplied-payments-kpi-and-dashboard-retirement.md` (#1160).

## UI proposals (separate track)

- [ledger-entry-ui-proposals.md](./ledger-entry-ui-proposals.md) — ledger-entry UI.
- [three-account-tabs-navigation-proposal.md](./three-account-tabs-navigation-proposal.md) — account-tabs
  navigation & cross-links.
