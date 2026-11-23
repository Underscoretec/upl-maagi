# Invoice / payment / arrears — the account model (charge · payment · ledger)

**Status:** Design proposal (for sign-off). Establishes the canonical model for how invoices, payments, arrears, and overpayments relate across MAAGI's surfaces, and corrects a "whack-a-mole" inconsistency where the *same period* showed different amounts on the invoice list, the invoice detail, the avis, and the lease ledger. Grounds the fixes shipped in #697–#703 and states what to keep vs. change.
**Relates to:** [`10-target-accounting-model.md`](./10-target-accounting-model.md), [`21-renter-payment-screen-invoice-first.md`](./21-renter-payment-screen-invoice-first.md), [`08-legacy-invoice-import.md`](./08-legacy-invoice-import.md); implementation in [`../../../implementation/agency/financial/invoice/`](../../../implementation/agency/financial/invoice/).

## Revision History

| Date | Change |
|------|--------|
| 2026-09-02 | Initial proposal. Charge/payment/ledger three-layer model; arrears is a ledger figure (never a per-invoice field); three documents (invoice · statement/avis · receipt); overpayment → credit. Corrects #703 (invoice detail showed charge + arrears = 205k, diverging from the invoice-list row's 100k). Note: #703 was **not** merged. |
| 2026-09-02 | Added §5 (payment-application view: one payment → many invoices) and §6 (document identity — statement number vs invoice number, and how a statement correlates to invoices when there are arrears). |
| 2026-09-02 | §6 revised: the renter statement is an **official document**, so it gets its own **customizable, gap-free numbered sequence** via the shared `numbering` package (new `renter_statement` document type, default `AV-{RENTER_CODE}-{YYYY}-{SEQ}`, tenant-configurable), which requires persisting the statement as a `financial.renter_statements` record. Supersedes the earlier "derived ref, no sequence needed" note. |

## 1. The problem — one period, four different amounts

For lease `ad3708d7` (monthly rent 100 000; unpaid Aug 100 000, Jul 100 000, opening-balance May 5 000; account owes **205 000**), the **August** obligation rendered as:

| Surface | Showed | Correct? |
|---|---|---|
| Lease Payments list row (Aug) | 100 000 | ✅ the charge |
| Lease Payment Summary (ledger) | 205 000 outstanding | ✅ the balance |
| Avis d'échéance (Aug) | 100 000 + Impayés 105 000 = 205 000 | ✅ the statement |
| Invoice **detail** (Aug), per open PR #703 | **205 000** | ❌ conflates charge with balance |

Each fix moved the mismatch because we kept trying to make a **single invoice** carry the **account's** arrears. It can't: arrears is not an attribute of the August invoice — it's the sum of *all* unpaid charges, owned by the lease account.

## 2. The model — three layers, kept separate

This is the standard used by Buildium / AppFolio / Yardi / DoorLoop.

| Layer | What it is | Mutability | Example |
|---|---|---|---|
| **Charge (invoice)** | one obligation for one period (rent, a fee, an opening balance) | issued once; settled by allocations | Aug 100 000 · Jul 100 000 · May-OB 5 000 |
| **Payment (receipt)** | money received, **allocated** to charges (FIFO/oldest-first or manual) | append-only journal | (none yet) |
| **Ledger (account balance)** | running position = Σ charges − Σ payments − credits | derived, always | 205 000 owed |

### Principles
1. **Arrears is a ledger figure, derived — never a field on an invoice.** The Aug invoice is 100 000. *The account* owes 205 000. Storing arrears on an invoice (or summing per-invoice "totals with arrears") double-counts.
2. **Three documents, three jobs:**
   - **Invoice / facture** — one period's charge (100 000). The same number on the list, the detail, the API, and the ledger row.
   - **Statement / avis d'échéance / relevé** — "current charge + prior balance = total to pay" (205 000). The **customer-facing "what you owe now."** This is what "arrears as a line item, sent to the customer" actually means.
   - **Receipt / quittance** — confirms a payment applied.
3. **Overpayment → unapplied credit** on the ledger, auto-applied to the next charge (or refundable). Never a negative invoice.
4. **One source of truth for arrears:** `ArrearsForLeaseBefore` (Σ outstanding on invoices with `period_start` before a date). Every surface that shows arrears reads this — so they cannot diverge.

## 3. Mapping to MAAGI — keep vs. change

| Surface | Should show | Status |
|---|---|---|
| Invoice record / detail / list row | the invoice's **own charge** (100 000) | detail must be **corrected** (see §4) — list row + record already correct |
| Lease **Payment Summary** (ledger) | running balance (205 000) + per-period rows at their own amounts | ✅ correct today |
| **Avis d'échéance** (statement) | current 100 000 + Impayés 105 000 = 205 000 | ✅ correct (#701/#702) |
| Receipt | payment applied | ✅ |
| Overpayment | credit on the ledger, auto-applied | ⏳ credit seeding deferred (28 leases, −5.38M) |

## 4. Proposed changes

1. **Correct the invoice detail — close PR #703 (still open, do NOT merge as-is).** #703 made the detail show charge + arrears (205 000), which is the wrong direction under this model. Instead the detail shows the invoice's own charge/balance (100 000), matching the list row and the record. The account's arrears does **not** appear as "this invoice's total due." Optional, clearly-labelled context: a *"Renter account balance: 205 000 → View statement"* link (distinct from the invoice's own figure), not a merged total. (The backend `arrears_amount` field #703 added is still useful for that labelled context/link — the fix is to not present it as the invoice's total.)
2. **The avis d'échéance is the statement** — the only surface that composes current + arrears (already shipped). It is "what's sent to the customer."
3. **Arrears everywhere reads `ArrearsForLeaseBefore`** (single source) — the avis and the ledger already do; nothing else should recompute or store it.
4. **Overpayments become `renter_credit`** (the deferred seed), shown on the ledger and auto-applied — never negative invoices.

## 5. One payment → many invoices (the payment-application view)

A payment is **not** owned by one invoice. The join is `financial.payment_allocations` — one row per *(payment, invoice)* pair with the amount applied. This already exists: `AllocatePayment` waterfalls a receipt across a list of invoices (the **order is the policy** — pass them oldest-first for FIFO), settling each via `ApplySettlement`, and returns any leftover as `credit` for the renter account. So "one payment settles Aug + part of Jul, remainder to credit" is a first-class, already-supported outcome — not a special case.

**What the payment detail view must show** (the mirror of the invoice detail, which already lists *its* allocations):

| Section | Fields |
|---|---|
| Header | payment total · date · method · reference/receipt · payer |
| **Applied to** (one row per allocation) | **invoice number** · period · invoice total · **amount applied** · invoice balance after |
| Footer | Σ applied **+** credit to renter account **=** payment total *(the invariant below)* |

Invariant: `payment.amount == Σ(allocation.amount) + credit_created`. The renter always sees *which* invoices a single payment cleared, and any overflow shown explicitly as credit — no silent "where did the rest go."

Backend note: `PaymentAllocationRepository.FindByPayment` already returns the allocations for a payment; the work is presentation — a payment-detail endpoint/section that renders them (today only the *invoice* detail renders its allocations, i.e. the reverse direction).

## 6. Document identity — the statement is an official numbered document

Because charge and statement are **different documents** (§2), they carry **different identity**. Both are official documents sent to the renter, so **both get a customizable, gap-free numbered sequence** — and, critically, **the invoice number remains the durable correlation key for money** (allocations, receipts, ledger all reference invoices, never statements).

| Document | `document_type` | Identifier | Default template | Nature |
|---|---|---|---|---|
| Invoice / facture | `invoice` (exists) | **invoice number** | `INV-{RENTER_CODE}-{YYYY}-{SEQ}` | fiscal charge document |
| Statement / avis d'échéance | `renter_statement` (**new**) | **statement number** | `AV-{RENTER_CODE}-{YYYY}-{SEQ}` | official account statement / call-for-payment sent to the renter |

**Why a separate number.** If the statement reused the invoice number, a renter would see "INV-123 = 100 000" on the invoice and "INV-123 = pay 205 000" on the avis — the exact ambiguity that started this. A distinct number makes it unmistakable that the 205 000 document is an *account statement*, not a second version of the invoice.

### 6.1 Reuse the numbering subsystem — do not fork it

The statement number rides the **existing** `internal/shared/numbering` package, which is already multi-document-type by design (per-tenant versioned `NumberingScheme`, atomic gap-free `SequenceCounter`, entity-aware `{RENTER_CODE}` tokens, tx-scoped reservation). The work is additive:

1. **`DocumentTypeStatement DocumentType = "renter_statement"`** in `scheme.go`, added to `managedDocumentTypes`.
2. A **`DefaultScheme` case** → `AV-{RENTER_CODE}-{YYYY}-{SEQ}`, `SeqResetMode: yearly`, `SeqPadding: 4` — same continuous, gapless-per-year rationale the invoice default documents (best practice for an official numbered document).
3. A **`StatementNumberer`** mirroring `InvoiceNumberer` (or a small generalisation of it), whose `Assign` is called **inside the statement's persist transaction** so a rollback also rolls back the reserved sequence value — no gaps on failure.
4. **Tenant settings UI**: the numbering-scheme config surface that exists for invoices gains a "Renter statement" document type — this is the "customizable" requirement (each tenant can set its own template/prefix/reset/padding, with the default above as fallback).

### 6.2 Persistence implication — the statement becomes a record

A durable, gap-free number means the statement **can no longer be a purely on-the-fly render** — it must be persisted so the number is stable and the document is reproducible and immutable once issued. Proposed: a `financial.renter_statements` record capturing, at issue time — statement number, lease/renter, as-of date + billing period, current charge, arrears total, **total due**, and a **snapshot of the enumerated open invoices** (their numbers + outstanding at issue). The avis PDF renders from this record; regenerating the PDF never changes the number or the figures. (The invoice already works this way; this brings the statement to parity.)

### 6.3 How the statement correlates to invoices when there are arrears

The statement *enumerates* invoices; the payment *allocates* to invoices; the loop closes on **invoice** numbers (the statement number is for human/official reference, not for settling money):

1. The Aug statement (`AV-…-2026-0042`) lists **the current invoice** (`INV-Aug`, 100 000) **and every still-open prior invoice** that composes the arrears (`INV-Jul` 100 000 + `INV-May-OB` 5 000). The "Impayés" figure is not a lump — it is the sum of these named, still-open invoices (the snapshot in §6.2).
2. The renter pays against the statement total. That one payment is allocated oldest-first across the enumerated invoices via `AllocatePayment` → `payment_allocations` rows keyed by **invoice number** → each invoice's balance drops → next month's `ArrearsForLeaseBefore` (and therefore the next statement's arrears) shrinks automatically. Overflow → credit.
3. Auditability holds off invoice numbers in both directions: *"what did payment P settle?"* (allocations by payment) and *"which invoices make up statement S's arrears?"* (the snapshot / open invoices before the period).

**Backend gap to close for step 1.** `ArrearsForLeaseBefore` today returns only the **aggregate** (`Amount, FirstPeriod, LastPeriod, Count`) — enough for a one-line "Impayés {first}–{last}", not for the itemised snapshot. Add an itemised read (e.g. `OpenInvoicesForLeaseBefore(leaseID, before) → []{number, period, outstanding}`) alongside the existing aggregate; the aggregate stays the single source for the *total*, the itemised list is what the statement snapshots and must sum to it.

## 7. Consistency contract (the invariant to hold going forward)

> The **invoice** is a period charge and shows the same amount on every invoice surface. The **avis** is a statement (current + arrears). The **ledger** is the running balance. Arrears and credits live only on the ledger, derived from `ArrearsForLeaseBefore` / `renter_credit`. No surface stores arrears on an invoice.

Any future "the numbers don't match" bug should be resolved by asking *"is this surface an invoice, a statement, or the ledger?"* and showing the corresponding figure — not by adding arrears to an invoice.

## 8. Non-goals / follow-ups
- Credit seeding for pre-window overpayments (28 leases) — separate PR (`renter_credit`).
- Tenant-configurable line-item labels (long-term).
- Payment-detail "applied to" view (§5) — presentation work over the existing `FindByPayment` allocations.
- Statement numbering (§6) — new `DocumentTypeStatement` + default `AV-…` scheme + `StatementNumberer` in the shared `numbering` package, tenant-configurable via the existing numbering-settings UI; a `financial.renter_statements` record to persist the number + issue-time snapshot; and the itemised `OpenInvoicesForLeaseBefore` reader the snapshot needs (the aggregate `ArrearsForLeaseBefore` stays authoritative for the total).
- This proposal is about *presentation coherence + where arrears lives*; it does not change the double-entry ledger posting (IF-4/G4) or the importer.
