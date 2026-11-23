# Renter Statement-Based Flexible Payment

> **Status (reviewed 2026-11-15): implemented** in #989 (per-lease allocation, penalties last, FIFO), #990 (`GET /renters/me/payment-summary`, `POST /renters/me/payments` with `lease_id` and an optional `amount`), #991 (editable amount in the portal) and #992 (agency policy, on by default with opt-out). The balance reads invoice-mode figures rather than `RenterAccountSummary.TotalOutstanding`. Open questions 1–3 were resolved as recommended. Still unverified: owner payout and commission timing on partial collection, and the handling of overpayment credit. See the [index](README.md).

## Revision History

| Version | Date | Change |
|---------|------|--------|
| 0.1 | 2026-09-25 | Initial proposal. |
| 0.2 | 2026-11-15 | Status reviewed against the code; status note added at the top. Indexed in the folder README. |

## Problem / motivation

The renter portal pays a **single invoice's** amount, and that amount is fully
server-derived (#427, to never trust a client-supplied amount). But a single
invoice shows only the current period's actuals — **arrears and penalties are not
reflected in the payable amount**. A renter who is behind can neither see nor
clear their true balance from the pay flow.

In the target market (Côte d'Ivoire, mobile money) renters commonly:

- pay rent in **tranches** (partial), and
- occasionally **clear everything at once** (incl. arrears) or **pre-pay**
  (overpay).

## Goals

- Base the payment on the renter's **statement balance** — the total amount due
  = **arrears + current period + penalties**.
- Let the renter **choose the amount**: clear the balance (default), pay partial,
  or overpay.
- The **server validates and publishes the verified amount** — the renter's input
  is a request, never the authoritative amount (#427 preserved).
- Settle **FIFO across open invoices** (oldest / arrears first); route any
  **overpayment to renter credit**.

## Non-goals

- Changing owner-payout or commission-timing logic (flagged as implications).
- Removing the per-invoice pay path — it stays as a convenience CTA and both
  paths converge on the same validated-amount + correlator settlement.

## What already exists (build on, don't rebuild)

- **`RenterAccountSummary.TotalOutstanding`** is already documented as
  *"arrears + current month balance + penalties"* (`renter_portal_repository.go`)
  — this is the statement balance to pay against.
- **Renter statements (avis)** are numbered, persisted docs at
  `GET /api/v1/renters/me/statements`.
- **`CorrelatePayment`** already supports **FIFO allocation across a client's open
  invoices** (when no specific `invoice_id` is given) and routes **overpayment to
  renter credit** — atomically, and (post-#986) writing the allocation with the
  method and emitting `invoice.paid` once.
- Penalties are modeled as **penalty invoices / penalty line-kinds** (and
  `late_fee` on schedule-mode rows), so they already appear in the open-invoice
  set the correlator allocates against.

So the backend settlement machinery is largely in place; the new work is a
balance-aware **read**, an amount-accepting **initiate** path with server
validation, and the **frontend** amount UX.

## Design

### 1. Balance read for the pay flow

Expose the statement balance to the pay flow — `TotalOutstanding` (arrears +
current + penalties) plus a small breakdown (open invoices, penalties) and the
currency. Prefer a focused `GET /api/v1/renters/me/payment-summary` (or reuse the
dashboard summary) returning `{ balance, currency, breakdown[] }`.

### 2. Initiation — server-authoritative amount

Extend the renter initiate path (`POST /api/v1/renters/me/payments`) to accept an
**optional** `amount`:

- **omitted** → server uses the current statement balance (default).
- **provided** → server **validates** (> 0, currency matches the account) and,
  subject to policy, **clamps/recomputes** and **persists the verified amount** on
  the payment record. The client value is a request, not the source of truth.

Decouple settlement from a single invoice: initiate against the **account**
(renter), and settle via `CorrelatePayment` with `InvoiceID = nil` → **FIFO across
open invoices** (arrears first), overpayment → credit. Keep the existing
`invoice_id` path for the per-invoice CTA; it flows through the same validation +
correlator.

### 3. Validation & security (preserves #427)

- Every amount is validated **server-side**; the renter never sets an
  authoritative amount. Minimum 1 minor unit; currency must match the account.
- **Per-tenant policy flags**: `allow_partial_payments`, `allow_overpayment`
  (default **ON** for this rollout; agencies can opt out). When a flag is off, the
  server clamps to the full balance / rejects overpayment — i.e. reverts to
  today's behaviour. This keeps the platform default configurable and lets
  conservative agencies keep full-only.
- Reuse the hardened signed webhook + settle-then-post; #986 guarantees correct
  allocations + a single `invoice.paid` for partial and full settlements.

### 4. Settlement semantics

- **FIFO oldest-first** (correlator): a partial payment fully settles the oldest
  invoices, then partially the next; the remainder stays `partial`/open.
- **Penalties**: they're in the open-invoice set; **allocation ordering when
  penalties and rent coexist** is a decision (due-date FIFO vs. penalties-last) —
  see Open questions.
- **Overpayment** → renter credit; future invoices can draw from it.

### 5. Frontend

- The pay flow shows the **statement balance** (with an arrears + current +
  penalties breakdown) as the default, **editable** amount.
- Amount field: prefilled = balance; inline validation (min, currency); helper
  text explaining **partial** (remaining balance stays owed; penalties may keep
  accruing) and **overpay** (excess becomes account credit).
- After settlement: show what was cleared and the **remaining balance / new
  credit**.

## Risks & implications

- **Penalties keep accruing** on the unpaid remainder after a partial — the UX
  must make the remaining balance obvious so a renter isn't surprised.
- **Owner payouts**: partial rent collection means partial/deferred owner payout
  — verify payout logic handles partial collection (out of scope here).
- **Commission timing** on partial collection — verify (collection-based vs
  invoice-based).
- **Holding customer funds** (overpayment credit) creates refund/reconciliation
  duties and, in some jurisdictions, float/regulatory considerations.

## Test plan

- **Validation**: reject amount ≤ 0 and currency mismatch; clamp to balance when
  the policy flag is off; accept partial/overpay when on.
- **FIFO settlement**: partial clears oldest first; overpay → credit; invoice
  statuses correct; allocations carry the method (via #986).
- **Idempotency**: redelivery does not double-apply.
- **Frontend**: balance + breakdown display, amount-edit bounds, partial/overpay
  messaging, post-settlement summary.

## Rollout

Behind the per-tenant policy flags; enable for the pilot tenant; smoke on the
populated dev DB with a renter that has **arrears + penalties** (not just a single
clean invoice).

## Open questions

1. **Allocation ordering** when penalties and rent coexist — due-date FIFO, or
   penalties last (or first)?
2. Should a renter be able to target a **specific invoice** *and* pay partial on
   it, or is pay-toward-account the only flexible path? (Proposal:
   pay-toward-account is primary; per-invoice stays a convenience that pays that
   invoice's outstanding.)
3. Default policy per environment — ON platform-wide, or opt-in per agency?
