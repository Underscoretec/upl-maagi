# sqlc — pgx Outbox Writer (the invoice-convergence enabler): Scoping

**Status:** BUILT + verified (2026-09-05). `outbox.SaveEventOnTx(ctx, tx pgx.Tx, event)` shipped with
a serialization-parity unit test and an integration round-trip proving pgx-write → GORM-relay-read,
atomic rollback, and multi-event-per-tx. This corrects the earlier over-estimate in
`sqlc-invoice-creation-convergence-scoping.md` (the outbox "prerequisite" is *not* a foundational
migration — it's this one small additive writer).
**Purpose:** let a pgx unit-of-work (`database.RunInTenantTx`) write its domain rows **and** its
transactional-outbox event atomically on ONE `pgx.Tx` — the missing piece that blocked moving invoice
creation (and any future pgx write path) off GORM without splitting atomicity.

## The correction

The invoice-convergence scoping called the outbox move a "foundational cross-cutting change (outbox
store + ctx tx-propagation + Transactor port)." On inspection of the code, that's an over-estimate:

- `OutboxStore.SaveEvent` (`store.go:90`) is a **plain single-row INSERT** — serialize the event to
  `payload` JSON + a small `metadata` JSON, build an `OutboxEvent`, `db.Create(...)`. **No
  BeforeCreate/AfterSave hooks** on `OutboxEvent` (only `TableName`).
- Only **8 columns** need explicit values: `tenant_id, aggregate_type, aggregate_id, event_type,
  event_version, payload, metadata, status`. The rest default (`id gen_random_uuid()`, `created_at
  now()`, `published_attempts 0`, `published_at NULL`, DLQ fields NULL).
- The relay/processor reads `messaging.event_outbox` via **raw SQL** (`GetUnpublishedEventsWithMaxRetries`,
  `store.go:185`, `FOR UPDATE SKIP LOCKED`). It is **table-based and driver-agnostic** — it picks up a
  pgx-written row exactly like a GORM-written one. **No processor change.**
- The **51 existing `SaveEvent`/`SaveEventCtx` callers stay on GORM, untouched.** This is not a
  migration of the outbox; it's an *additional* writer for the pgx path only.

## What to build

1. **A pgx outbox writer** — e.g. `SaveEventOnTx(ctx context.Context, tx pgx.Tx, event domain.DomainEvent) error`
   (either a method on a small pgx outbox type or a free function in the pgx infra pkg). It mirrors
   `SaveEvent` exactly: `json.Marshal(event)` → payload, build the metadata map → JSON, then:
   ```sql
   INSERT INTO messaging.event_outbox
     (tenant_id, aggregate_type, aggregate_id, event_type, event_version, payload, metadata, status)
   VALUES ($1,$2,$3,$4,$5,$6,$7,'pending')
   ```
   run via `tx.Exec(ctx, ...)`. Optionally expressed as a sqlc query for type-safety (trivial), or a
   hand-written `tx.Exec` (equally fine — one static INSERT).
2. **Parity guarantee**: the same serialization (payload + metadata shape, `event_version=1`,
   `status='pending'`) so a pgx-written row is indistinguishable to the relay from a GORM-written one.
3. **A tiny unit test** (round-trip: write on a pgx tx → relay's `GetUnpublishedEvents` returns it),
   plus a "supports N events per tx" case (path #1 emits aggregate events + `invoice.created`).

That's the whole enabler. It is **reusable** — any future pgx write path gets atomic outbox for free.

## What it does NOT touch

- No change to `OutboxStore` GORM methods, the 51 GORM callers, the relay, the DLQ, or the inbox.
- No change to the ctx tx-propagation mechanism (`TxFromContext`/`GetDB`) — the pgx path already
  carries its `pgx.Tx` explicitly through `RunInTenantTx`'s closure (the avis pilot's model), so the
  pgx outbox writer takes the `tx` argument directly rather than resolving it from ctx.

## Where the real cost still lives (invoice convergence, unchanged)

With the outbox enabler in hand, invoice creation convergence is **unblocked but still non-trivial** —
the bulk of the work is on the invoice side, not the outbox:

- **sqlc write surface**: `CreateInvoice` for a **79-column** row with ~10 JSONB/Money columns
  (Valuer/Scanner overrides) + `CreateInvoiceItem` for a **35-column** child, **N rows** per invoice
  (hand-replicate GORM's cascade).
- **Per-tx pgx numberer**: build a `numbering.PgxRepository`-backed numberer inside the unit-of-work
  (the runtime `InvoiceNumberer` is a shared GORM singleton).
- **Cross-module numbering read**: `ClientCodeResolver` → rental `renters` (GORM, RLS) runs inside
  `numberer.Next`; on a pgx tx this must be resolved **before** the tx (pass the code in), not via a
  GORM read on a different connection inside the pgx tx.
- **Sweeper nested-tx**: `RecurringSweeper` nests the generator tx inside a GORM `RunInBackgroundRLSContext`;
  the pgx generator path can't nest inside a GORM RLS tx — the sweeper's per-lease unit-of-work needs
  to become pgx-native (or the generator dual-paths GORM vs pgx by flag, like the avis issuer).

## Recommendation

- **Build the pgx outbox writer now** — it's small, additive, reusable, and zero-blast-radius on
  existing paths. It permanently removes the "outbox is GORM-only" blocker for *every* pgx write path.
- **Then** treat invoice-creation convergence as a **bounded but real increment** (the 79-col write +
  per-tx numberer + cross-module code-resolution-before-tx + sweeper pgx-native path), flag-gated with
  a GORM fallback, mirroring the avis pilot. It is no longer gated on a "foundational" change.
- Sequence: (1) pgx outbox writer + tests → (2) invoice `CreateInvoice`/`CreateInvoiceItem` sqlc +
  per-tx numberer behind a flag → (3) migrate the low-risk creation path first (e.g. `CreateInvoice`
  direct calls) before the sweeper's high-volume nested path.

This supersedes the "defer, foundational prerequisite" framing in the invoice-convergence scoping: the
enabler is cheap; the remaining cost is the invoice write surface, which is a normal migration
increment.
