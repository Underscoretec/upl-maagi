# On-demand renter statement (avis d'échéance) generation

## Revision History

| Date | Version | Change |
|------|---------|--------|
| 2026-10-11 | 0.1 | Initial scope: keep async issuance, add on-demand generation for backfill / ad-hoc. Open questions flagged for sign-off before implementation. |

## Problem

The agency Statements screen (`/financial/statements` → Renter Statements) shows
**"No renter statements found"** for renters that clearly have invoices and
payments (e.g. Hervé Désiré Porquet). There is **no way to generate a statement
on demand** — the UI only lists existing statements and, per statement, offers
`generate` (re-render the PDF) and `send`.

Two causes:

1. **Nothing to list.** A renter statement is minted by `RenterStatementIssuer`,
   an **async `invoice.created` subscriber** (flag-gated on
   `IsInvoiceGenerationEnabled`). During the KCRA bulk import, `invoice.created`
   was never consumed — the `financial-events` stream uses **interest retention**,
   which silently drops events published while the consumer is behind/down (see
   `docs/proposals/architecture/async-ledger-event-delivery-interest-retention.md`
   and task #498). So no statements were created, even though charges/payments were
   (those are now posted synchronously during import).
2. **No on-demand path.** Statements are only ever created as a side effect of
   invoice issuance. There is no operator action to say "create the avis for this
   lease + period now."

## Decision (user, 2026-10-11)

- **Keep statement issuance ASYNC** on the go-forward path (invoice.created →
  `RenterStatementIssuer`). Do not move it synchronous like charges/disbursements.
- **Do NOT generate statements during import.** An avis is cumulative (it snapshots
  the period invoice + prior arrears), so it can be produced on demand afterward
  without loss of accuracy — no need to mint one per invoice during the import.
- **Add on-demand generation with two modes:**
  1. **Whole period (bulk)** — generate statements for all eligible leases for a
     given period (the backfill path for the imported book).
  2. **Targeted** — generate for a specific renter / lease + period.

This must be **properly designed and signed off before implementation** — this doc
is that scope.

## Current building blocks (reuse, don't rebuild)

- `RenterStatementIssuer` (`internal/modules/financial/application/services/renter_statement_issuer.go`):
  mints a numbered, persisted `RenterStatement` for a **(lease, period month)**,
  idempotent via `FindByLeasePeriod`. **Snapshots arrears at issue time** via
  `StatementOpenInvoicesReader.OpenInvoicesForLeaseBefore(lease, cutoff)` — i.e. the
  statement already "reflects the data at the time of creation" (the accuracy
  property the user asked for). Gated + skips opening-balance invoices.
- `RenterStatementHandler` (presentation): `ListRenterStatements`,
  `PatchRenterStatement` (`action=generate` renders the PDF for the statement's
  period invoice via `EnsureInvoicePDF`; `action=send` emails the renter).
- Numbering: `RenterStatementNumbering` settings (per-tenant sequence).
- Data source: **invoices** (the period invoice + open prior invoices for arrears),
  NOT the double-entry ledger. The avis is an accounts-receivable notice.

## Proposed design

### API — new on-demand create action
`POST /api/v1/renter-statements` (financial:write) with a body identifying the
target:
```
{ "lease_id": "...", "period_start": "YYYY-MM-01" }   // period = the invoice month
```
Handler flow (reuses the issuer, no new snapshot logic):
1. Resolve the **period invoice** for (lease, period_start). If none exists → 404
   (a statement needs a period charge; direct the operator to issue the invoice
   first). Opening-balance invoices are not eligible.
2. Call `RenterStatementIssuer.IssueForInvoice(invoice)` (extract the current
   async body into a callable method). Idempotent: returns the existing statement
   for (lease, period) if already minted. The arrears snapshot is taken **now**.
3. Optionally render the PDF immediately (reuse `EnsureInvoicePDF`) so the row is
   downloadable at once.
Return the created/existing `RenterStatementResponse`.

### UI — StatementsView (Renter Statements tab)
- Add a **"Generate statement"** control. Simplest v1: on a selected renter, show
  their leases + periods that have an invoice but no statement, and a button to
  mint one (calls the POST above), then it appears in the list for view/send.
- Keep the existing per-statement `generate` (re-render) / `send` actions.

### Idempotency & numbering
- One statement per **(lease, period_start)** — enforced by the issuer's existing
  `FindByLeasePeriod` guard. On-demand create must go through the same guard so it
  never mints a duplicate or burns a statement number on retry.

## Resolved (user, 2026-10-11)

- **Period selection + backfill:** support BOTH a **whole-period bulk** generate
  (all eligible leases for a chosen period — the KCRA backfill) and a **targeted**
  generate (specific renter/lease + period). (Was open Q1 + Q2.)
- **No during-import generation** — on-demand only (an avis is cumulative).

## Open questions (need sign-off before building)

1. **Bulk scope boundaries.** For "whole period," which leases are eligible —
   every active lease with a period invoice, or only those currently missing a
   statement for that period? And is the period a single month, or a range (mint
   one avis per month in the range per lease)?
2. **Arrears accuracy dependency.** Statements snapshot the invoice + open-invoice
   arrears. The current **payment-amount data issue** (inflated `amount_paid` →
   spurious overpayment credit — see `renter_overpayment_credit_review.csv`) means
   invoice/arrears figures are not yet trustworthy. **Generate only after that data
   is corrected + re-imported**, or statements snapshot wrong amounts.
3. **Credit visibility on the avis.** Should the statement show standing credit
   ("paid by credit" / prepayment) the way the Account Ledger now does? (Related to
   task #494.)
4. **Bulk execution model.** A tenant-wide backfill could touch hundreds of leases
   — run it synchronously (operator waits) or as a background job with progress?
5. **Permissions.** Confirm `financial:write` (or a dedicated `statements:generate`)
   for the on-demand actions.

## Verification (when built)
- Unit: on-demand create is idempotent per (lease, period); 404 when no period
  invoice; opening-balance invoices rejected.
- Integration: create → statement persisted with a number + arrears snapshot →
  listed → PDF renders → send gated on a real email.
- Live smoke on Dev KCRA (after the data fix): generate for a known lease/period,
  confirm the avis amounts match the invoice + arrears at that date.

## Out of scope
- Making issuance synchronous during import (explicitly rejected — stays async).
- The async-bus durability fix (task #498) and the overpayment-credit data fix
  (tracked separately) — both are prerequisites for *accurate* statements but are
  their own work.
