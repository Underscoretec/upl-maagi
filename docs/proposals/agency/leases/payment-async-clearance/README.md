# Lease Payment — Async Clearance Workflow

**Date:** 2026-05-25
**Status:** Draft v2 — awaiting review
**Owner:** Engineering (initial implementation), Finance/Operations (workflow validation)

## Revision History

| Date       | Change                                                                                                                                                                                                                                                                                                                  |
| ---------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 2026-05-25 | Initial draft — narrow scope on the `pending_clearance` intermediate status + mark-as-cleared / reverse flow.                                                                                                                                                                                                            |
| 2026-05-25 | **v2** — Partial and overpayment handling brought into scope (they interact with clearance timing, can't be deferred). Mermaid state-machine diagram added. API redesigned: `/clear` and `/reverse` POST verbs replaced with a single `PATCH /payments/:pid` taking `action` in the payload, matching the new house style. |
| 2026-05-25 | **v3** — Added explicit "Before / After" state tables so the operator-visible change at each transition point is unambiguous. Added `credit_card` and `debit_card` to the payment-method matrix (both classified synchronous; chargebacks handled by the existing `reverse` action). Added a new section on impact to the renter-payment-import flow (`renter-payment-import-installments.md`) — historical imports are classified `cleared` by definition; the new `settles_synchronously` flag has no impact on backfill imports, only on fresh ongoing imports of in-flight cheques. |
| 2026-05-25 | **v4** — FR badge label corrected to "À l'encaissement" (replaces "À éclaircir") and action verbs to "encaissé/encaissés". All five open questions resolved and folded into the design: (1) reverse on a published statement locks the original and issues a corrected version via `OwnerStatementService` (NOT silent reversal); (2) overpayment residual stays operator-applied for MVP; (3) bank-feed auto-clear stays out of scope; (4) >5-business-day aged-pending warning **promoted into MVP**; (5) permissions narrowed to Finance Manager + Agency Owner — Platform Admin explicitly excluded (no platform-admin access to agency financial data). |
| 2026-05-25 | **v4.1** — API surface audited against `rental_routes.go`. Net new routes: **1** (`PATCH /api/v1/rental/payments/:pid`). All other API entries are field/filter additions to existing endpoints. PATCH URL switched from the nested form (`/leases/:id/payments/:pid`) to the flat form (`/payments/:pid`) to match the existing per-payment route convention (`/payments/:id/process` etc.). Existing action-verb POSTs (`/process`, `/refund`, `/late-fee`) called out as B15 consolidation candidates — to fold into the same dispatcher later, not now. |
| 2026-05-25 | **v4.2** — Scope expanded: since we're already adding the PATCH dispatcher, **absorb the legacy `POST /process` · `/refund` · `/late-fee` action-verb URLs into the same endpoint** as part of this proposal (was previously deferred to B15). New Wave 3.5 covers the dispatcher expansion, OpenAPI `deprecated: true`, `Deprecation` + `Sunset` response headers per RFC 8594, FE migration, and a 60-day deprecation window before the legacy routes are removed. Clarified that the financial-module `/api/v1/payments/:id/refund` (gateway transaction refund) is a different entity and is **not** in scope. |
| 2026-05-25 | **v4.3** — Permission scope expanded: `lease:payment:clear` and `lease:payment:reverse` are also granted to `agency_admin` (in addition to `finance_manager` and `agency_owner`). Rationale: owners typically delegate day-to-day finance operations to their agency administrator. Platform Admin remains explicitly excluded. Already reflected in all three role-template YAMLs. |

---

## Problem

Today, when an operator records a lease payment by **cheque** or **bank transfer**, the
payment is immediately marked `paid` and the corresponding rent invoice is settled.
That is **technically incorrect**:

- A cheque can bounce. Until the agency's bank confirms funds, the money has not
  been received.
- A bank transfer can take 1–3 business days to clear, and can be reversed by the
  remitting bank if the source account lacks funds.

Three operational consequences:

1. **Owner statements are wrong**. We tell the owner they have been paid (or owe a
   commission) on rent that hasn't actually cleared. If the cheque bounces, the
   owner statement has to be reversed retroactively — a manual, error-prone
   correction the operator may forget.
2. **Reconciliation drifts**. The agency's ledger says "20M XOF received" but the
   bank statement says nothing yet. Operators reconcile against the bank weekly
   and have to mentally separate "recorded but not cleared" from "actually
   received" themselves.
3. **Partial / overpayment classifications fire too early**. If a renter writes a
   cheque for 80k on a 100k invoice, today we mark the invoice `partial` the
   moment the cheque is recorded. If a renter overpays by 20k, today we create
   a tenant credit balance immediately. Both are wrong — they imply money has
   moved when it hasn't.

Cash and mobile-money payments don't have this problem — they're synchronous and
final at the moment of recording. The fix has to be method-aware.

---

## Before / After — what changes at each step

The change is method-aware: **synchronous methods see no behavior change** (record
and clearance are the same instant). **Async methods** get a new intermediate
`pending_clearance` state where the invoice, ledger, and owner statement remain
untouched until the operator (or, future, the bank feed) confirms the funds.

### Synchronous methods (cash · mobile_money · credit_card · debit_card)

| Step                            | Before                                                                   | After                                                                    |
| ------------------------------- | ------------------------------------------------------------------------ | ------------------------------------------------------------------------ |
| Operator records payment        | Payment row created, status `paid`                                        | Payment row created, status `paid`, `clearance_status='cleared'`         |
| Invoice / lease balance         | Updated immediately (`partial` / `paid`)                                  | Updated immediately — **no change**                                      |
| Ledger entries                  | Posted immediately                                                       | Posted immediately — **no change**                                       |
| Owner statement inclusion       | Included in the next statement run                                       | Included — **no change**                                                 |
| Overpayment residual            | Tracked at ledger level (renter credit balance)                          | Also written to `rent_payments.unapplied_amount` (seed for future entity) |
| Reversal                        | `ProcessReversal` exists; unwinds ledger                                  | Same `reverse` action; now also clears `unapplied_amount`                |

**Net for sync methods: nothing operators do today changes.** Only the new
`unapplied_amount` column is populated where previously the excess only
appeared as a credit on the ledger.

### Async methods (check · bank_transfer · bank_deposit)

| Step                            | Before                                                                   | After                                                                                          |
| ------------------------------- | ------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------- |
| Operator records payment        | Payment row created, status `paid`                                        | Payment row created, status `pending_clearance`, `unapplied_amount=0`                          |
| Invoice / lease balance         | Updated immediately (`partial` / `paid`)                                  | **Unchanged** — invoice stays `unpaid`, balance stays outstanding                              |
| Ledger entries                  | Posted immediately (wrong: money hasn't moved)                            | **Not posted** — no double-entry until clearance                                                |
| Owner statement inclusion       | Included immediately (wrong: owner sees money that hasn't arrived)        | **Excluded** until clearance                                                                   |
| Overpayment residual            | Recorded as a renter credit at record time                                | **Not computed** until clearance                                                                |
| New step: `clear`               | _(no equivalent — clearance is implicit at record)_                        | Operator marks cleared (or bank feed in Phase 4). Triggers: invoice update, ledger post, statement inclusion, residual computation |
| New step: `reverse` (post-clear) | `ProcessReversal` exists; manual unwind of ledger                         | `reverse` action: ledger reversed, invoice rolled back, `unapplied_amount` zeroed, statement adjusted |
| Reverse before clearance        | _(operator can't really "un-pay"; deletes the row or files a correction)_ | `reverse` action transitions `pending_clearance → reversed` with no downstream impact (nothing posted yet) |

**Net for async methods**: operators gain one extra step (marking cleared) but
in exchange the owner statements, lease balances, and ledger stop reflecting
money that hasn't actually arrived. Bounced cheques become a clean one-click
unwind instead of a manual multi-system correction.

### Visible KPI / UI deltas

| Surface                                          | Before                                                            | After                                                                                          |
| ------------------------------------------------ | ----------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| Lease-payment row status badge                   | `Paid` only                                                       | `À l'encaissement` / `Pending clearance` (amber) or `Payé` / `Paid` (green) — same row can transition |
| Lease header KPI                                 | (none for pending)                                                | New tile: "À l'encaissement — N paiements · X FCFA"                                             |
| Payment Center "Today's expected payments"       | Counts as paid the moment recorded                                | Counts as paid only after clearance                                                            |
| Owner statement total                            | Includes uncleared cheques                                        | Excludes uncleared cheques (only `cleared` payments are included)                              |
| Renter ledger account                            | Charge + payment legs immediately                                 | Charge leg unchanged; payment leg deferred until clearance                                     |
| Agency cash position / dashboard cash KPI        | Inflated by uncleared cheques                                     | Reflects actually-received cash only                                                           |

---

## Existing design context

A comprehensive design doc already exists at
`docs/proposals/agency/leases/payment_workflow_change_summary.md`. It covers the
full target architecture (split statuses, tenant credit balances, UI redesigns).
This proposal carves out the **smallest viable slice** that closes the "Paid
means cleared" bug, plus the partial / overpayment mechanics that are
*inseparable from clearance timing*.

The slices still **explicitly deferred**:

- Tenant credit balance **as a first-class entity / store / UI surface**
  (overpayments are still tracked here as `unapplied_amount` on the payment
  row — a dedicated credit-balance entity comes later)
- Payment-modal redesign with dynamic per-method fields
- Settlement messaging beyond the status badge
- Bank-feed auto-clearing (Phase 4 roadmap)

---

## In-scope (commit list)

1. **`pending_clearance` payment status** for async methods (cheque, bank
   transfer, bank deposit). Cash + mobile money go straight to `cleared`.
2. **Partial / overpayment classification deferred until clearance**. Invoice
   status updates and credit allocation happen at the clear moment, not at the
   record moment.
3. **`unapplied_amount` field** on `rent_payments` to track the residual when a
   cleared payment exceeds the invoice it was applied against (the seed of a
   future tenant-credit entity).
4. **Two transition actions** — `clear` and `reverse` — exposed via a single
   `PATCH /payments/:pid` endpoint (action in the payload, no `/clear` or
   `/reverse` URL verbs).
5. **`Reverse` semantics that cleanly unwind partial / overpayment effects** —
   not just the ledger entry but the invoice-status downgrade and the
   credit-residual reversal.

---

## State machine

```mermaid
stateDiagram-v2
    direction LR

    [*] --> draft : POST /payments

    state "draft" as draft
    state "pending_clearance" as pending
    state "cleared" as cleared
    state "reversed" as reversed

    draft --> cleared : save · method.settles_synchronously = true\n(cash · mobile_money)
    draft --> pending : save · method.settles_synchronously = false\n(check · bank_transfer · bank_deposit)

    pending --> cleared : PATCH action=clear\n(bank confirmed funds)
    pending --> reversed : PATCH action=reverse\n(bounced cheque / rejected transfer / mistake)

    cleared --> reversed : PATCH action=reverse\n(post-clearance bounce or operator error)

    cleared --> [*]
    reversed --> [*]

    note right of pending
        Invoice stays unpaid.
        unapplied_amount NOT computed yet.
        Owner statement excludes.
    end note

    note right of cleared
        Invoice settled (partial / paid).
        unapplied_amount computed if overpaid.
        Ledger entries posted.
        Owner statement includes.
    end note

    note right of reversed
        Invoice unwound to pre-payment status.
        unapplied_amount cleared.
        Ledger entries reversed via LedgerAdjustmentService.
        If included in an issued owner statement:
        original is locked + corrected revision issued
        (OwnerStatementService.Supersede).
    end note
```

---

## Partial and overpayment handling

The classifications themselves (`partial`, `paid`, plus the tenant credit
mechanic for overpayments) are not new — they exist in the codebase today. What
changes is **when** they take effect: only when the payment actually clears.

### Three scenarios, all supported methods

| Method            | Renter pays         | At record (T₀)                                                | At clearance (T₁ — manual or bank-feed)                                                         | If reversed                                                       |
| ----------------- | ------------------- | ------------------------------------------------------------- | ----------------------------------------------------------------------------------------------- | ----------------------------------------------------------------- |
| **cash**          | exact (100k / 100k) | `cleared` · invoice → `paid` · ledger posted · stmt includes  | n/a (already cleared)                                                                            | invoice → `unpaid` · ledger reversed · stmt excludes              |
| **cash**          | partial (80k/100k)  | `cleared` · invoice → `partial` · ledger posted · stmt incl   | n/a                                                                                              | invoice → `unpaid` · ledger reversed                              |
| **cash**          | over (120k/100k)    | `cleared` · invoice → `paid` · `unapplied=20k` · ledger posted | n/a                                                                                              | invoice → `unpaid` · `unapplied=0` · ledger reversed              |
| **mobile_money**  | (same three)        | Same as cash — synchronous method                              | n/a                                                                                              | same                                                              |
| **credit_card**   | (same three)        | Same as cash — synchronous method (auth+capture at terminal/gateway is final for our purposes; chargebacks handled via `reverse` after the fact) | n/a | same; chargeback flows in as a post-clear `reverse` with `reason="chargeback"` |
| **debit_card**    | (same three)        | Same as cash — synchronous method (PIN-debit captures funds immediately)                          | n/a                                                                                              | same                                                              |
| **check**         | exact (100k/100k)   | `pending_clearance` · invoice **unchanged (`unpaid`)** · no ledger · stmt **excludes** | `cleared` · invoice → `paid` · ledger posted · stmt now includes                                | rewinds to T₀-equivalent: invoice stays `unpaid`, no ledger, no stmt impact (if cleared first: full unwind) |
| **check**         | partial (80k/100k)  | `pending_clearance` · invoice **stays `unpaid`** · `unapplied=0` · no ledger · stmt excludes | `cleared` · invoice → `partial` · ledger posted (80k) · stmt now includes                       | invoice → `unpaid` · ledger reversed                              |
| **check**         | over (120k/100k)    | `pending_clearance` · invoice **stays `unpaid`** · `unapplied=0` · no ledger · stmt excludes | `cleared` · invoice → `paid` · `unapplied=20k` recorded · ledger posted · stmt includes         | invoice → `unpaid` · `unapplied=0` · ledger reversed              |
| **bank_transfer** | (same three)        | Same as check — async method                                   | same as check                                                                                    | same                                                              |
| **bank_deposit**  | (same three)        | Same as check — async method                                   | same as check                                                                                    | same                                                              |

### Why cards are classified synchronous

A credit-card authorization + capture against a card terminal or online
gateway settles to the agency's merchant account within seconds (auth) to
hours (capture/batch). The funds are guaranteed by the card network at
capture — equivalent to cash for the "money has arrived" question this
proposal is trying to answer.

Chargebacks DO happen (cardholder disputes, fraud) but they typically arrive
60-180 days later and are themselves a discrete event, not a delayed
clearance. The existing `reverse` action handles them cleanly: the original
payment was correctly recorded as cleared at the time, and the chargeback
unwinds it post-hoc the same way a bounced cheque unwinds a cleared payment.
Tagging the reversal with `reason="chargeback"` keeps the audit trail
distinct from operator-error reversals.

Card-network settlement to the agency's bank (T+1 to T+3) is an
internal-banking concern that doesn't change what the renter or the owner
sees — the rent is paid the moment the card swipes. We don't model it.

### The core rule

> **Invoice status, ledger posting, owner-statement inclusion, AND
> credit-residual recording all happen at the clearance moment — never at the
> record moment — for async methods. For synchronous methods nothing changes;
> "record" and "clearance" are the same instant.**

### Multiple async payments against the same invoice

Common case: cheque #1 for 80k clears, then renter writes cheque #2 for 20k.

- After cheque #1 clears: invoice → `partial` (80k applied, 20k outstanding).
- Cheque #2 recorded: `pending_clearance`, invoice still `partial`, balance
  outstanding still 20k.
- Cheque #2 clears: invoice → `paid` (full 100k now applied).

The invoice-apportionment logic that already exists in `PaymentService.settle`
runs at every `clear` event. It already handles partial accumulation correctly;
we just gate it on the new event boundary.

### Overpayment residual storage (the deferred credit-balance question)

A `cleared` overpayment produces excess money the agency holds for the renter.
Long-term this should be a first-class `tenant_credit_balances` entity. For
this MVP we store the residual on the payment row itself:

```sql
ALTER TABLE rental.rent_payments
  ADD COLUMN IF NOT EXISTS unapplied_amount NUMERIC NOT NULL DEFAULT 0
    CHECK (unapplied_amount >= 0);
```

Operators query "what does the renter have on deposit?" with
`SUM(unapplied_amount) WHERE renter_id=? AND clearance_status='cleared'`. The
follow-up proposal can promote this into a richer entity with its own ledger
without changing the payment-side semantics.

---

## Data model

### `rental.rent_payments`

```sql
ALTER TABLE rental.rent_payments
  ADD COLUMN IF NOT EXISTS clearance_status TEXT NOT NULL DEFAULT 'cleared'
    CHECK (clearance_status IN ('pending', 'cleared', 'reversed'));

ALTER TABLE rental.rent_payments
  ADD COLUMN IF NOT EXISTS cleared_at TIMESTAMPTZ NULL;
ALTER TABLE rental.rent_payments
  ADD COLUMN IF NOT EXISTS cleared_by UUID NULL;
ALTER TABLE rental.rent_payments
  ADD COLUMN IF NOT EXISTS clearance_reference TEXT NOT NULL DEFAULT '';

ALTER TABLE rental.rent_payments
  ADD COLUMN IF NOT EXISTS reversed_at TIMESTAMPTZ NULL;
ALTER TABLE rental.rent_payments
  ADD COLUMN IF NOT EXISTS reversed_by UUID NULL;
ALTER TABLE rental.rent_payments
  ADD COLUMN IF NOT EXISTS reversal_reason TEXT NOT NULL DEFAULT '';

ALTER TABLE rental.rent_payments
  ADD COLUMN IF NOT EXISTS unapplied_amount NUMERIC NOT NULL DEFAULT 0
    CHECK (unapplied_amount >= 0);
```

**Why a separate column instead of overloading `status`?** The existing
`status` column already drives invoice/payment lifecycle code in dozens of
places. A new `clearance_status` column defaults to `'cleared'` for every
existing row — backwards-compatible on day one.

### `financial.payment_method_catalog`

```sql
ALTER TABLE financial.payment_method_catalog
  ADD COLUMN IF NOT EXISTS settles_synchronously BOOLEAN NOT NULL DEFAULT TRUE;

-- Async methods (require operator/bank confirmation before funds are real)
UPDATE financial.payment_method_catalog
  SET settles_synchronously = FALSE
  WHERE code IN ('check', 'bank_transfer', 'bank_deposit');

-- Synchronous methods (cash, mobile_money, credit_card, debit_card)
-- inherit the default TRUE — explicit UPDATE only needed to override.
```

The lease-payment service reads `settles_synchronously` to decide which initial
`clearance_status` to apply. New methods added later (e.g. another async
channel) just need the flag set correctly — no code change in the service.

**Why cards default to synchronous**: see the matrix above. Auth+capture is
final from the agency's perspective; chargebacks are post-clear reversals,
not delayed clearance.

### Invoice settlement decoupling

The existing `payment_service.go → settleInvoice(...)` path runs unconditionally
today. It will be gated on `clearance_status = 'cleared'`. Specifically:

- `RecordPayment` for async methods → inserts the payment row with
  `clearance_status='pending'`, `unapplied_amount=0`, does NOT run
  `settleInvoice` yet, does NOT post to ledger.
- `clear` action → updates `clearance_status='cleared'`, runs `settleInvoice`
  (which computes invoice partial/paid and any residual), posts to ledger.
- `reverse` action → updates `clearance_status='reversed'`; if invoice was
  settled, unsettles it via the existing apportionment logic; if ledger was
  posted, calls `LedgerAdjustmentService.ReverseTransaction(...)` (existing);
  if the payment was included in an **issued** owner statement, calls
  `OwnerStatementService.Supersede(...)` to lock the original and emit a
  corrected revision (see Resolved decisions #1).

---

## API surface

### Inventory — what already exists vs what's new

The rental module already has a payment route surface. The clearance work
needs **one new endpoint** plus **two response/filter extensions** on
existing endpoints. No nested URL is added.

**Existing today** (`internal/modules/rental/presentation/routes/rental_routes.go`):

| Verb | Path                                                    | Status today                                                                 | After this proposal                                                      |
| ---- | ------------------------------------------------------- | ---------------------------------------------------------------------------- | ------------------------------------------------------------------------ |
| GET  | `/api/v1/rental/payments`                               | Exists — `paymentHandler.ListPayments`                                       | unchanged (gains `clearance_status` query param)                         |
| GET  | `/api/v1/rental/payments/:id`                           | Exists — `paymentHandler.GetPayment`                                         | unchanged (DTO gains new fields)                                         |
| GET  | `/api/v1/rental/leases/:id/payments`                    | Exists — `paymentHandler.GetPaymentsByLease`                                 | unchanged (DTO gains new fields)                                         |
| POST | `/api/v1/rental/payments`                               | Exists — `paymentHandler.CreatePayment`                                      | unchanged                                                                |
| POST | `/api/v1/rental/payments/:id/process`                   | Exists — `paymentHandler.ProcessPayment`                                     | **Deprecated** (60-day sunset) → `PATCH /payments/:pid {"action":"process"}` |
| POST | `/api/v1/rental/payments/:id/late-fee`                  | Exists — `paymentHandler.ApplyLateFee`                                       | **Deprecated** (60-day sunset) → `PATCH /payments/:pid {"action":"apply_late_fee"}` |
| POST | `/api/v1/rental/payments/:id/refund`                    | Exists — `paymentHandler.RefundPayment`                                      | **Deprecated** (60-day sunset) → `PATCH /payments/:pid {"action":"refund"}` |
| GET  | `/api/v1/rental/payments/overdue` / `pending` / etc.    | Exists — pre-canned filter shortcuts                                         | unchanged (B15 may later fold into `?status=` filter)                    |

### House convention going forward

**No more action verbs in URLs.** This is the proximate cause of the endpoint
explosion the team flagged. Going forward, state transitions on a resource go
through a single `PATCH /resource/:id` endpoint with the action specified in
the payload — same pattern already used by `PATCH /disbursements/:id`.

```http
PATCH /api/v1/rental/payments/:pid
Content-Type: application/json

{ "action": "clear",   "bank_reference": "BANK-2026-001", "notes": "..." }
{ "action": "reverse", "reason":         "Cheque returned NSF",    "notes": "..." }
```

The handler dispatches on `action`. Field-edit PATCHes (no `action` key) remain
valid for non-transition mutations. Mixing both is rejected with
`BODY_MIXES_TRANSITION_AND_EDIT`.

The URL is **flat** (`/payments/:pid`) to stay consistent with the existing
per-payment endpoints — every current per-payment route uses
`/rental/payments/:id/...`. Adding a nested form (`/leases/:id/payments/:pid`)
would create two parallel addressing schemes for the same resource. The lease
context isn't needed in the URL — the handler reads `lease_id` off the
payment record for authorization.

### Delta vs today

| Verb  | Path                                                      | Change                                                                                                                                            |
| ----- | --------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- |
| PATCH | `/api/v1/rental/payments/:pid`                            | **NEW**. Action-dispatch endpoint for `clear` / `reverse`. Also accepts non-action body for field edits (consistent with `PATCH /disbursements/:id`). |
| GET   | `/api/v1/rental/payments?clearance_status=pending` (etc.) | **MODIFIED**. New optional filter param on the existing `ListPayments` endpoint. Powers the "to clear" backlog tile + bulk-clear selection. No new route. |
| GET   | `/api/v1/rental/payments/:id`                             | **MODIFIED**. Response DTO gains `clearance_status`, `cleared_at`, `clearance_reference`, `reversed_at`, `reversal_reason`, `unapplied_amount`. No new route. |
| GET   | `/api/v1/rental/leases/:id/payments`                      | **MODIFIED**. Same response-DTO additions as `/payments/:id`. No new route.                                                                       |

**Net new routes: 1.** The other three rows are existing endpoints whose
DTOs / query params gain new fields — backwards-compatible.

### Absorbing the legacy action-verb POSTs (now in scope)

Since we're already adding the `PATCH /payments/:pid` dispatcher, the three
existing action-verb POSTs are folded into it in the same delivery rather
than waiting for B15. The cost is small (the dispatcher already exists, we
just add three more `case` branches and FE wrappers), the win is
immediate: we set the precedent for B15 with a real concrete migration
that other modules can copy.

**Scope clarification**: this only covers rental-module action verbs.
`POST /api/v1/payments/:id/refund` (financial module) is a **different
entity** (`financial.Payment` — gateway transaction with provider /
webhook semantics) and is **not** in scope. See the inventory above for
the entity comparison.

#### Action mapping

| Today (deprecated)                                  | After                                                                                                | Payload fields                                          |
| --------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ------------------------------------------------------- |
| `POST /api/v1/rental/payments/:pid/process`         | `PATCH /api/v1/rental/payments/:pid` `{"action":"process", ...}`                                     | `amount`, `currency`, `payment_method`, `reference`, `description`, `processed_at` |
| `POST /api/v1/rental/payments/:pid/late-fee`        | `PATCH /api/v1/rental/payments/:pid` `{"action":"apply_late_fee", ...}`                              | `amount`, `currency`, `reason`                          |
| `POST /api/v1/rental/payments/:pid/refund`          | `PATCH /api/v1/rental/payments/:pid` `{"action":"refund", ...}`                                      | `amount`, `currency`, `reason`                          |
| _(new)_ `POST /api/v1/rental/payments/:pid/clear`   | `PATCH /api/v1/rental/payments/:pid` `{"action":"clear", ...}`                                       | `bank_reference`, `notes`                               |
| _(new)_ `POST /api/v1/rental/payments/:pid/reverse` | `PATCH /api/v1/rental/payments/:pid` `{"action":"reverse", ...}`                                     | `reason`, `notes`                                       |

The dispatcher dispatches `action` to existing service methods —
`ProcessPayment`, `ApplyLateFee`, `RefundPayment` — so the deprecated
POSTs and the new PATCH share a single code path. No double-implementation.

#### Deprecation mechanics

The legacy POSTs remain registered and functional during the deprecation
window. They gain three signals:

1. **OpenAPI**: each route gets `deprecated: true` and a `description`
   pointing to the PATCH equivalent. Swagger UI renders them struck-through.
2. **`Deprecation` response header** (RFC 8594): `Deprecation: @1748102400`
   (Unix timestamp of when deprecation took effect).
3. **`Sunset` response header** (RFC 8594): `Sunset: Fri, 25 Jul 2026 00:00:00 GMT`
   (60 days after deprecation goes live — concrete removal date).
4. **`Link` header** to the replacement: `Link: </api/v1/rental/payments/{id}>; rel="successor-version"`.

Server-side logs increment a counter (`rental_legacy_action_verb_calls_total{action="process|refund|late_fee"}`)
so we can monitor real usage drop-off before flipping the kill switch.

#### Deprecation timeline

| Day | Milestone                                                                                          |
| --- | -------------------------------------------------------------------------------------------------- |
| T+0 | Wave 3.5 lands: dispatcher accepts all five actions; legacy POSTs gain deprecation headers + OpenAPI flag |
| T+0 | FE migrates `paymentApi.ts` `processPayment` / `refundPayment` / `applyLateFee` to PATCH dispatcher |
| T+30 | Monitor `rental_legacy_action_verb_calls_total` — expect drop to ~0 from internal clients          |
| T+60 | Legacy POST routes return `410 Gone` with body pointing at the PATCH equivalent; remove handler registrations one release later |

The 60-day window matches what we'd ask of an external integrator. Internal
callers (the FE) flip immediately in Wave 3.5, so the window is really for
any direct API consumer we don't know about (mostly defensive — there are
no documented external integrators today).

#### Why fold them in now instead of waiting for B15

- The dispatcher is a sunk cost — we're building it for `clear` / `reverse` regardless.
- Three more `case` branches is a couple of hours, not days.
- B15 needs **N real consolidation precedents** to pattern-match against. Shipping one with this proposal makes the next module's consolidation cheaper.
- Keeping the legacy POSTs alive for one more release cycle past `clear`/`reverse` going live means **two FE versions of the payment-action wrappers** in the same codebase — avoidable churn.

The mechanical work (headers, OpenAPI annotation, metric counter) is the
template for every future deprecation in B15. Capture it once, here.

---

## UI changes (minimum needed)

### Lease-payments table

Status column gains a new badge: `À l'encaissement` (FR) / `Pending clearance` (EN)
in amber. The existing `Payé` / `Paid` green badge stays for `cleared`.

When a row has `unapplied_amount > 0`, append a small "+N FCFA crédit"
indicator under the amount column.

**Aged-pending warning**: when a row's `clearance_status='pending'` and the
record date is more than **5 business days** old, render a small warning
glyph (amber → red transition) next to the badge with a tooltip
("En attente depuis N jours ouvrés"). Powered by a computed property
client-side; no backend change beyond exposing `created_at` (already in the
response).

### Per-row actions

`pending_clearance` rows get a "Marquer comme encaissé" kebab item. Any
non-`reversed` row gets "Annuler le paiement". Existing actions unchanged.

### Bulk clear

When ≥ 1 `pending_clearance` row is selected, a "Marquer N comme encaissés"
button appears in the bulk-actions toolbar. Calls PATCH per row with
`{action:"clear"}`, reports aggregate success/failure. Same pattern as the
Payment Center's bulk request-signature flow.

### Lease detail header KPI

Add one tile alongside the existing rent/balance summary:

```
À l'encaissement
2 paiements · 750 000 FCFA
```

Operators see at a glance how much money is "recorded but not yet real".

---

## Implementation plan

| Wave  | Scope                                                                                                                                                                              | Estimated effort |
| ----- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------- |
| 1     | Goose migration (rent_payments columns + payment_method_catalog flag); domain `RentPayment` fields; backfill `cleared` for existing rows                                            | 1 day            |
| 2     | Service: `Clear` / `Reverse` actions; gate `settleInvoice` on `clearance_status='cleared'`; compute `unapplied_amount` at clearance; ledger reversal hookup; new permissions (`lease:payment:clear`, `lease:payment:reverse`) wired to `finance_manager` + `agency_owner` templates (Platform Admin excluded) | 2 days           |
| 2.5   | `OwnerStatementService.Supersede`: when `reverse` runs against a payment included in an issued statement, lock the original and emit a corrected revision (revision_number, supersedes_statement_id, superseded_at, supersede_reason). PDF header gains "Revisé le …" line | 1.5 days         |
| 3     | PATCH-on-action handler (single endpoint, dispatcher) wired for `clear` / `reverse`; list endpoint filter extension; OpenAPI updates                                                | 1 day            |
| 3.5   | Dispatcher absorbs `process` / `apply_late_fee` / `refund` actions (delegates to existing service methods — no double impl); legacy POSTs (`/process`, `/late-fee`, `/refund`) gain `deprecated: true` in OpenAPI + `Deprecation`/`Sunset`/`Link` response headers (RFC 8594); metric counter `rental_legacy_action_verb_calls_total` for monitoring drop-off; 60-day sunset documented in CHANGELOG | 1 day            |
| 4     | FE: badge, per-row + bulk actions via PATCH, residual indicator, KPI tile, aged-pending >5-business-day warning glyph; statement-history UI surfaces revision chain; i18n EN+FR (`À l'encaissement`, `Marquer comme encaissé`, etc.); **migrate `paymentApi.ts` `processPayment`/`refundPayment`/`applyLateFee` to PATCH dispatcher in the same wave** (no behavioral change, just URL/body); component tests | 3 days           |
| 5     | E2E: (a) exact cheque → pending → clear → paid · ledger posted · stmt includes; (b) partial cheque → clear → invoice partial; (c) overpaid cheque → clear → invoice paid + residual; (d) bounce: clear, then reverse → full unwind including residual rollback + supersede on already-published statement; (e) permission denial as platform admin; **(f) PATCH dispatcher accepts all five actions; legacy POSTs still 200 OK but return `Deprecation` + `Sunset` headers** | 2 days           |
| Post-launch | T+60: legacy POSTs return `410 Gone` (one PR); T+60 + 1 release: handler/route registrations removed entirely | 0.5 day each |

**Total: ~10.5 days of focused work for the launch waves** (Wave 1 + 2 + 2.5 + 3 + 3.5 + 4 + 5 = ~10.5d), plus two small follow-ups at T+60 and T+60 + 1 release for the legacy-route removal. Each wave ships independently behind a
feature flag (`async_payment_clearance_enabled`). With the flag off, the new
columns exist but every payment defaults to `cleared` immediately — same
behavior as today. **The PATCH dispatcher itself is NOT behind the flag** —
it's available for the deprecation migration regardless of clearance rollout
status.

---

## Migration considerations

- **Existing rows** all get `clearance_status='cleared'`, `unapplied_amount=0`
  by the column defaults. Backfill is a no-op.
- **In-flight cheques/transfers** at cutover that were already marked "paid"
  remain `cleared`. The new workflow applies only to payments recorded
  **after** cutover. No retroactive correction.
- **Feature flag** controls service-layer behavior. With flag off, every
  payment gets `clearance_status='cleared'` regardless of method. Lets us ship
  the columns first, then opt agencies in one by one.

---

## Impact on `renter-payment-import-installments.md`

The companion proposal `docs/proposals/bug-fixes/renter-payment-import-installments.md`
defines the legacy CSV import path. In its resolved question Q2 it flagged
**check-clearing state** as a future feature with this exact problem in
mind:

> "When a payment method is `check` / `cheque`, the row should NOT flip to
> `paid` until the check actually clears at the bank. … Touches both
> operational and import paths and needs domain modelling. Captured for
> backlog."

This proposal is the work that closes that backlog item — but only for the
**operational** path. The **import** path needs a deliberate carve-out.

### Recommended treatment for the import path: classify all imported payments as `cleared`

Historical legacy CSV rows represent payments that **already settled**, often
years ago. The cheque either cashed or didn't, and whatever happened is
baked into the legacy system's records. Forcing 17,000 imported cheque rows
into `pending_clearance` and asking operators to mark them cleared one by
one would be operationally absurd.

**The import processors (`renter_payment_import_processor.go`,
`legacy_combo_import_processor.go`, `lease_onboarding_import_processor.go`)
will ignore `settles_synchronously` and unconditionally set
`clearance_status='cleared'` on every row they create.** This is encoded as
a single line in the create branch:

```go
// Imported payments are historical and assumed already settled.
// We do NOT apply the async-clearance workflow to imports.
payment.ClearanceStatus = rentalDomain.ClearanceStatusCleared
```

### What this preserves

- **The Phase 1 + Phase 2 import work shipped on 2026-05-23/24 is
  untouched.** Per-installment ledger transactions, currency rejection,
  installment summing on `rent_payments`, the `rent_legs` metadata path —
  all of it continues to behave exactly as it does today.
- **`source='import'` rows continue to post to the ledger and appear on
  owner statements immediately.** The async-clearance gate (`if
  clearance_status='cleared' then settle`) is satisfied at row creation, so
  the existing posting/statement code paths run unchanged.
- **Currency rejection (Q3) and dedup-or-sum behavior** are orthogonal to
  clearance and stay as-is.

### Edge case: fresh ongoing imports of in-flight cheques

A small minority of imports may carry recently-issued cheques that **haven't
actually cleared yet** at the source. Treating these as `cleared` introduces
the same wrongness this proposal is fixing. Two options:

1. **Operator handles manually post-import**: after the import, the operator
   walks the recent uncleared rows and uses the `reverse` action if a
   cheque later bounces. Simple. Acceptable for the legacy KCRA migration
   where the data is years old.
2. **Add an opt-in CSV column** (`clearance_status` or
   `awaiting_clearance_flag`) that the operator sets to `true` for cheques
   they want to treat as in-flight. The import would honor it. Add only
   when a real customer requests it — not in MVP.

**Default: option 1.** Document in the importer's operator guide that the
import treats every payment as cleared; recent in-flight cheques should be
recorded operationally (not imported) to benefit from the
`pending_clearance` workflow.

### Cross-link the docs

- Update `renter-payment-import-installments.md` resolved question Q2 with a
  pointer to this proposal once shipped, and a note that the import path is
  intentionally exempt.
- Update the backlog row B6 ("Per-installment audit UX") — no change needed,
  it's already in the right place.
- Backlog row B7 (the original ask) is already replaced by this proposal.

---

## Resolved decisions

The five open questions raised during v2/v3 review are settled. The
decisions are folded into the design above; this section is the canonical
record of WHAT was decided and WHY for future readers.

### 1. Reverse-on-published-statement behavior — **lock + issue corrected version**

When `reverse` is invoked on a payment that has already been included in an
**issued** owner statement, the statement is **locked** (immutable, kept on
file as the original version sent to the owner) and a new corrected
statement is generated for the same period reflecting the post-reversal
state.

This is option (c) from the original question. The existing
`OwnerStatementService` is the implementation hook — we add a `Supersede`
operation (or extend `Reopen`) that:

1. Marks the existing statement `status='superseded'`, sets
   `superseded_at`, `superseded_by_statement_id` (forward link), and
   `supersede_reason='payment_reversed'`.
2. Generates a new statement for the same `(owner_id, period)` with
   `revision_number=N+1` and `supersedes_statement_id` (back link).
3. Both versions remain accessible in the statement history UI; the
   "current" statement for the owner is the highest revision number.
4. PDF generation includes a "Revisé le YYYY-MM-DD — remplace la version
   du YYYY-MM-DD" header on the corrected version.

This is more work than silent reversal but keeps the audit trail honest —
the owner already received the original document, so we can't pretend it
never happened. Added as **Wave 2.5** in the implementation plan below.

### 2. Overpayment auto-application — **manual for MVP**

When a cleared payment has `unapplied_amount > 0`, the residual sits on the
payment row as renter credit until an operator manually applies it. No
automatic carry-forward to the next invoice. The future credit-balance
entity (out-of-scope deferred item) will own the auto-apply decision.

UI surface for MVP: the renter ledger view shows total
`SUM(unapplied_amount)` as a "Crédit disponible" line. The lease-payment
detail panel exposes an "Appliquer le crédit" action that opens the
existing record-payment modal pre-filled with the credit amount.

### 3. Bank-feed auto-clear — **out of scope (confirmed)**

The Phase 4 bank reconciliation feed could auto-transition `pending →
cleared` on a matching credit. Not in MVP. The data model already
anticipates it via `clearance_reference` (the bank's transaction reference
will match what the feed reports). No design changes today.

### 4. Aged-pending warning — **promoted into MVP (>5 business days)**

`pending_clearance` rows aged more than **5 business days** show an
amber→red warning indicator with a tooltip
("En attente depuis N jours ouvrés"). Implementation is client-side via a
computed property over `created_at` (already in the response). Documented
above in the UI section. Adds ~2 hours to Wave 4 — not enough to move the
wave estimate.

### 5. Permissions — **Finance Manager + Agency Owner + Agency Admin**

| Action    | Roles                                              |
| --------- | -------------------------------------------------- |
| `clear`   | Finance Manager, Agency Owner, Agency Admin        |
| `reverse` | Finance Manager, Agency Owner, Agency Admin        |

**Platform Admin is explicitly excluded** from both actions. The platform
admin role does not (and must not) handle agency-tenant financial data;
this remains a tenant-internal concern. If an agency loses access to all
Finance Manager / Owner / Admin accounts simultaneously, recovery goes
through the existing account-recovery flow (re-assignment of an Owner
role to another tenant user), not through platform-admin intervention on
financial records.

**Why Agency Admin is included**: agency owners typically delegate
day-to-day finance operations (clearing cheques, marking reversals) to
their agency administrator. Restricting these actions to Finance Manager
+ Agency Owner would force the owner to either hold the keystrokes
themselves or grant the broader `finance_manager` role unnecessarily.
The `agency_admin` already has tenant-wide administrative scope; adding
two narrow lease-payment transitions is consistent with that role's
existing surface.

Permission codes (added to the role-template YAMLs):

- `lease:payment:clear`
- `lease:payment:reverse`

Granted to `finance_manager`, `agency_owner`, and `agency_admin`
templates in all three tiers (`real-estate-starter.yaml`,
`real-estate-professional.yaml`, `real-estate-enterprise.yaml` — the
enterprise `agency_admin` has `*:*` so the grant is explicit for
grep-ability only). Audit: the existing `audit_log` middleware captures
the actor; no new table needed.

---

## Out of scope (for this MVP — deferred to a follow-up)

- **First-class tenant credit balance entity / store / UI surface**. We track
  the residual on `rent_payments.unapplied_amount` for now; the dedicated
  entity comes later.
- **Auto-application of credit to the renter's next invoice**.
- **Payment-modal redesign** with dynamic per-method fields and settlement
  messaging.
- **Bank-feed auto-clearing** (Phase 4 roadmap).
- **Aged-pending visual indicator** (Open question #4).
