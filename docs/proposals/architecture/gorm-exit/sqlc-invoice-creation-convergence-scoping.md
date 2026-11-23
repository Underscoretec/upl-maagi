# sqlc — Invoice-Creation → pgx Convergence: Scoping

**Status:** Scoping COMPLETE (2026-09-05). **Recommendation: DEFER** — invoice creation cannot move to
a pgx transaction without first enabling atomic outbox writes on a pgx tx. Non-code doc.

> **UPDATE (2026-09-05):** the "outbox prerequisite" was RIGHT-SIZED by
> `sqlc-pgx-outbox-writer-scoping.md`. It is **not** a foundational migration — it's a small additive
> `SaveEventOnTx(pgx.Tx)` writer (an 8-column INSERT; relay is table-based; the 51 GORM callers are
> untouched). With that enabler, invoice convergence is a **bounded increment** (79-col write surface
> + per-tx numberer + sweeper pgx-native path), not a deferred foundational effort. Read the outbox
> scoping doc for the corrected plan; §"Recommendation" below is superseded by it.
**Context:** the sqlc financial pilot (Track C) migrated the renter-statement WRITE path to a fenced
pgx `RunInTenantTx` (`issueOnPgxTx`, flag `SQLC_FINANCIAL_PILOT_WRITES_ENABLED`). The stated endgame
was "converge to a single numbering path when invoice creation migrates to pgx." This scoping pass
assesses that convergence.

## TL;DR

The avis pilot moved cleanly because its write transaction contained **only** the statement row + the
numbering counter. Invoice creation is different: **every** creation path commits **three** rows in
**one GORM transaction** — the invoice (+ cascaded line items + JSON columns), the numbering counter,
and one-or-more `messaging.event_outbox` rows (`invoice.created`, plus aggregate domain events). Moving
the invoice insert + numbering to a pgx `RunInTenantTx` while the outbox stays on GORM **splits the
transactional-outbox guarantee across two connections** — `invoice.created` could commit without the
invoice, or vice-versa. That is exactly the forbidden "GORM write + sqlc write in one logical unit."

So the real prerequisite is **migrating the transactional outbox (+ a pgx-aware unit-of-work) to pgx
first**. Until then, invoice-creation convergence is not safely doable, and the standalone benefit
(retire the GORM numbering repo / one numbering path) does not justify the scope or blast radius.

## The creation paths (all converge on one GORM tx)

| Entry point | Numbering (in-tx) | Persist | Tx boundary | Same-tx co-inhabitants |
|---|---|---|---|---|
| `InvoiceService.CreateInvoice` (`invoice_service.go:303`, tx `:323`) | `numberer.Assign` `:328` | `invoiceRepo.Create` (GORM) `:335` | GORM `RunInTransaction` | invoice + line items + JSON; numbering counter; **outbox** `invoice.created` + aggregate events `:340-356` |
| `RecurringInvoiceGenerationService.GenerateInvoiceFromSchedule/…` (`:111/:415`) | via CreateInvoice | via CreateInvoice | inherits CreateInvoice's GORM tx | inherits above |
| `FirstInvoiceGenerator.Generate` (`first_invoice_generator.go:109`, tx `:112`) | `numberer.Assign` `:126` | `invoices.Create` (GORM) `:131` | GORM `gormTransactor` | invoice + numbering; **outbox** `invoice.created` `:142` |
| `RecurringInvoiceGenerator.Generate` (`recurring_invoice_generator.go:92`, tx `:95`) | `numberer.Assign` `:108` | `invoices.Create` (GORM) `:113` | GORM `gormTransactor` | invoice + numbering; **outbox** `invoice.created` `:120` |
| `RecurringSweeper.Sweep` (`recurring_sweeper.go:134`) | via generator | via generator | **nests** the generator's GORM tx *inside* `RunInBackgroundRLSContext` (GORM RLS tx) `:185` | via generator |
| `LegacyInvoiceImportService.UpsertLegacyInvoice` (`legacy_invoice_import_service.go:130`, tx `:145`) | `numberer.Next` `:203` | `store.Create` (GORM) `:181` | GORM `gormTransactor` | invoice + numbering; **outbox** imported-invoice event `:187` |

Ledger is **not** in the invoice tx — it's posted asynchronously by the `invoice.created` subscriber
(`InvoiceLedgerPostingHandler`), which opens its own tenant tx and is inbox-idempotent. Good: ledger
is not a convergence concern.

## Why this is not the avis pilot

- Avis write tx = statement row + numbering counter. No outbox in that tx (the avis is *issued from*
  the `invoice.created` handler; its own write had no event to emit atomically). → clean pgx move.
- Invoice write tx = invoice + line items + numbering + **outbox event(s)** (transactional outbox). →
  cannot move the invoice without also moving the outbox, or atomicity breaks.

## Convergence risks (from the path map)

1. **Atomicity split (the blocker).** invoice + numbering + `event_outbox` commit in one GORM tx today
   (`outbox.SaveEvent`/`SaveEventCtx` are GORM-only). Split invoice→pgx / outbox→GORM loses the
   transactional-outbox guarantee. **No shared tx handle exists to make them atomic across drivers.**
2. **Numbering must move with the insert.** Gap-free requires `NextSequenceValue` in the same tx as
   the insert; the pgx path needs a **per-tx** `numbering.PgxRepository`. The runtime `InvoiceNumberer`
   is a GORM-backed singleton shared with the statement numberer + numbering-settings service — not
   reusable per-tx; needs a per-unit-of-work numberer.
3. **ctx-propagation mismatch.** Repos/outbox/numbering resolve the ambient **GORM** tx from ctx
   (`TxFromContext`/`GetDB`). A `pgx.Tx` isn't carried by that mechanism, so those writes silently run
   on the pool unless re-plumbed onto a pgx-aware unit-of-work.
4. **Cross-module GORM read inside numbering.** Entity-aware numbering calls `ClientCodeResolver` →
   rental `renters` (GORM, under RLS) from inside `numberer.Next`. On a pgx tx this runs on a different
   connection outside the pgx `SET LOCAL` RLS scope — a correctness/RLS hazard.
5. **Sweeper nested-tx assumption.** The sweeper nests the generator's `RunInTransaction` inside a GORM
   RLS tx (`RunInBackgroundRLSContext`) and relies on tx *reuse*. Swapping to a pgx `RunInTenantTx`
   inside a GORM RLS context yields two concurrent txs on two connections for one logical unit.
6. **GORM cascade to hand-replicate.** `invoiceRepo.Create` cascades `invoice_items` (35 cols, N rows)
   and serializes JSON columns (`metadata`, `status_history`, Money-as-JSONB families). A pgx insert
   must reproduce parent + child inserts + JSON encoding by hand. The invoice row alone is **79 cols**
   with ~10 JSONB columns.
7. **Multiple outbox rows.** `CreateInvoice` writes the aggregate's events **and** `invoice.created`
   — all must stay atomic with the invoice.

## Recommendation

**Defer the invoice-creation → pgx convergence.** The correct sequencing is:

1. **Prerequisite (foundational): a pgx-aware unit-of-work + a pgx transactional-outbox writer.** Only
   once the outbox can be written on the same `pgx.Tx` as domain rows can invoice creation move
   without breaking atomicity. This is a cross-cutting change touching the outbox store, the ctx
   tx-propagation mechanism, and the `Transactor` port — well beyond the financial module.
2. **Then** migrate invoice creation: per-tx pgx numberer, sqlc `CreateInvoice` + `CreateInvoiceItem`
   (79-col + JSONB overrides + N line items), pgx outbox write, and resolve the sweeper's nested-tx +
   the cross-module numbering read — all in one `RunInTenantTx`, flag-gated with a GORM fallback.

Until the outbox is on pgx, keep invoice creation on GORM. The renter-statement pilot stays as the
proven reference; the "single numbering path" cleanup rides on step 2, not before it.

### What this means for Track C now

The pilot has delivered its value: it proved the fenced-pgx + `RunInTenantTx` + gap-free-numbering
pattern on a real write path (avis), flag-gated and reversible. Extending it to invoice creation is a
**larger program gated on the outbox migration**, not a next increment. Recommend parking invoice
convergence behind that prerequisite and leaving the avis write pilot soaking (flag on in dev).
