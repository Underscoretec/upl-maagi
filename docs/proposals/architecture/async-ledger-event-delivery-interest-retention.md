# Async ledger-event delivery is lossy for bulk imports (interest retention + DeliverNew)

## Revision History

| Date | Version | Change |
|------|---------|--------|
| 2026-10-11 | 0.3 | Added **Clarifications** (B latency / A-after-B / outbox role) and **Other async-preserving options** (C outbox-backed self-healing reconciler, D end-to-end ack, E narrow per-stream retention, F DLQ+alerting) — so most consumers stay async while the drop is closed. Recommended layering: B + C now, E/D later. |
| 2026-10-11 | 0.2 | Added the **go-live (rolling sweeper)** section: the default-ON flag (#1185) makes the sweeper a second lossy trigger. Documents **Option A — durable delivery** (systemic) vs **Option B — sweeper-sync-charge** (narrow, go-live-ready, mirrors the import's `WithChargePoster`/`PostChargeForInvoice`), with idempotency, tradeoffs, and a recommendation (ship B now, pursue A). |
| 2026-10-10 | 0.1 | Initial write-up: root-cause of silent event loss during the KCRA re-import; proposed retention/deliver-policy fix + migration path. |

## Problem

Ledger legs that depend on **async** projection are silently lost during bulk
imports. Observed on the KCRA re-import (tenant `d0cfb0c3-9498-415b-8e66-dfafc5a6c0bd`):

- 430 `owner_period_payout` transactions were created, plus 410 validated
  disbursement-mirror rows (406.8M FCFA) — but **zero** `owner_period_payout`
  ledger legs posted, so the agency trust-cash-out never happened and "Trust cash
  held" was overstated by the full disbursed amount.
- `transaction.created` (2046) and `invoice.created` (1808) sit in
  `messaging.event_outbox` marked `published`, yet the `financial-events`
  JetStream stream is **empty** (`msgs=0`, `last_seq=10722` — thousands passed
  through and were discarded), and `LedgerProjector processing transaction.created`
  appears **0 times** in the app log. `messaging.event_inbox` has only
  `import.job.*` rows.

The same dead-delivery path is why renter-AR **charges** were missing (worked
around by posting charges synchronously on invoice import) and why renter
**statements** render empty.

## Root cause

`financial-events` (and every domain stream in
`configs/events/event_streams.json`) uses **`retention: interest`**, and its
durable consumers (`transaction_created-consumer`, `invoice_created-consumer`, …)
are **`deliver_policy: new` (DeliverNew)**, explicit-ack, pull.

- **Interest retention** keeps a message only while an interested consumer has not
  yet acked it, and discards it entirely if no interested consumer is positioned to
  receive it. It does not hold a time-bounded backlog the way `limits` does.
- **DeliverNew** starts a consumer from "messages arriving after it is current" —
  so any backlog accumulated while the consumer was behind, reset, or its client
  disconnected is **skipped, never replayed**.

A bulk historical import fires thousands of events in a few minutes while the DB is
under load. During the KCRA re-import the Postgres container crashed into recovery
mode and the API restarted repeatedly (timeline: events published 11:48–11:52 PDT;
the surviving app instance only started 12:18:53). With interest retention +
DeliverNew, every event published while the projector's consumer was not actively
draining was dropped on the floor — no dead-letter, no error, no trace.

### Why a config edit alone does NOT fix it

`NATSEventBus.setupStreams` calls `CreateStream`, and on "already exists" falls back
to `UpdateStream`. **Retention policy and deliver policy are immutable after stream
/ consumer creation** — `UpdateStream` returns an error, which the code swallows and
"uses the existing stream as-is"
(`internal/shared/infrastructure/events/nats_event_bus_streams.go:213-222`). So
changing `retention_policy` to `limits` in the config has no effect on existing
streams; they keep `interest` and only a Warn is logged.

## Mitigation already shipped

Bulk imports no longer depend on the bus for the critical legs:

- **Charges** — posted synchronously on invoice import (`InvoiceImportProcessor`
  + `InvoiceLedgerPoster.PostCharge`).
- **Disbursements** — posted synchronously via
  `LedgerService.CreateAndProjectInline` (`CreateTransactionCtx` +
  `ProjectInlineCtx` in one tenant tx). Idempotent + double-post-safe: the
  per-transaction guard `LedgerEntriesExistForTransactionOnTx` makes any future
  async redelivery a no-op.

Synchronous projection is the correct design for imports regardless of this fix —
an import is a batch job that must not depend on an event-bus round-trip. This
proposal is about making the **general async path** (live, non-import flows)
durable, not about re-routing imports back onto it.

## Proposed fix

Make domain-event delivery **at-least-once and replayable**:

1. **Retention → `limits`** for domain-event streams that feed projectors
   (`financial-events` at minimum; audit the rest). Messages then persist up to
   `max_age` (24h today) / `max_msgs` (1M) regardless of consumer ack state, so a
   consumer that was down catches up on reconnect. Keep `workqueue` only for
   streams with exactly one consumer per subject (not the case here —
   `financial-events` has many).
2. **Deliver policy → `all`** (or an explicit start seq) on first consumer
   creation, so a newly (re)created durable drains the retained backlog instead of
   skipping it.
3. **Make the swallowed `UpdateStream` failure loud**, or add a guarded
   delete+recreate path for retention/deliver changes (see migration), so a future
   config change can't silently no-op again.

### Migration (immutable config → must recreate)

Because retention/deliver are immutable:

- In a maintenance window (no publishers active), **delete and recreate** the
  affected streams + consumers with the new policy. In-flight messages are lost by
  definition — acceptable because the outbox is the durable source of truth and can
  be re-driven (below).
- Alternatively, create new stream names and cut consumers over.

### Double-post safety (critical before enabling replay)

Once `limits` + DeliverAll replays a backlog, the async projector will process
`transaction.created` for transactions whose legs may ALSO have been posted
synchronously (invoice-first payments, inline disbursements, inline charges). The
existing guards must be confirmed to cover every such category:

- `insertEntriesOnTx` → `LedgerEntriesExistForTransactionOnTx(transaction_id)`
  (transaction-level) + the `(transaction_id, leg_index)` unique index.
- The synchronous invoice-first payment path posts legs keyed per-allocation —
  **verify those legs share the same `transaction_id`** the projector would derive,
  or the transaction-level guard won't catch them and re-enabling replay would
  double-post. This is the main risk and must be covered by an integration test
  (re-deliver a payment's `transaction.created` after sync posting → assert no new
  legs, balances unchanged) before flipping any live stream.

## Go-live: the rolling sweeper is a second lossy trigger

The original report is about bulk **imports**. As of PR #1185, `invoice_generation_enabled`
defaults ON, which makes the **rolling invoice sweeper** a second high-volume trigger of this
same async path. On the first prod sweep the sweeper catches up **every unissued period** back
to the invoice-first floor for each invoice-mode lease — a one-time burst (observed **1229
invoices on KCRA dev** in a single catch-up; `scripts/ops/smoke-e2e-invoice-generation.sh`).

Each generated invoice posts its renter-AR charge **only via the async `invoice.created`
subscriber** — `recurring_invoice_generator.go.generateOnTx` writes the invoice and emits
`invoice.created` through the transactional outbox; `InvoiceLedgerPostingHandler` (the G4
subscriber) posts the charge leg. The outbox makes the *publish* durable, but the
`financial-events` stream's interest retention (above) can still drop the message if the
consumer is down/behind during the burst → invoices with **no renter-AR legs** (exactly the
import symptom, now reachable in normal go-live operation).

Two ways to close this for the sweeper:

### Option A — durable delivery (systemic #498 fix)
The "Proposed fix" above (limits/work-queue retention + `DeliverAll` + the double-post safety
guards). **Pros:** fixes *every* async consumer at once — renter-AR charges, owner-statement
issuing, PDF render, the ledger projector — for both imports and the sweeper. **Cons:** streams
are immutable, so it needs a recreate migration + a proven double-post/replay safety pass
(above) before flipping a live stream; larger blast radius; must land carefully.

### Option B — sweeper-sync-charge (narrow, go-live-targeted)
Post the renter-AR charge **synchronously inside the generate transaction**, mirroring the
import path (`InvoiceImportProcessor.WithChargePoster` → `InvoiceLedgerPoster.PostChargeForInvoice`,
`import.go:466/503`). Concretely:

- Add `WithChargePoster(*InvoiceLedgerPoster)` to `RecurringInvoiceGenerator` (sibling of the
  existing `WithOutbox`).
- In `generateOnTx`, immediately after `g.pgxWriter.CreateInvoice(ctx, inv)` and in the **same
  `WithinTenantTx`**, call `g.chargePoster.PostChargeForInvoice(ctx, inv, in.TenantID, in.By)`
  (the poster takes the in-hand aggregate — no read-after-write — and is flag-gated + idempotent
  via `ledgerRepo.ExistsBySource(invoice, …)`). Keep the `invoice.created` emit as-is so the PDF
  + statement subscribers still fire.
- Wire the poster in `recurring_invoice_wiring.go` (same `InvoiceLedgerPoster` the import uses).

**Idempotency / double-post:** safe both ways — `PostChargeForInvoice` short-circuits on
`ExistsBySource`, and the async `InvoiceLedgerPostingHandler` is inbox-deduped and uses the same
existence guard, so if the async event *also* arrives it is a no-op. The charge is now posted in
the invoice's own commit, so it can never be lost to the bus.

**Pros:** small, low-risk, go-live-ready now, same proven pattern as the import fix; the charge —
the financially critical leg — never depends on the async bus. **Cons:** narrow — it does **not**
fix the still-async owner-statement issuing, PDF render, or ledger projector, which remain
exposed to the interest-retention drop (less critical than a missing AR charge, and covered by
the reconciliation gate + eventually Option A).

### Recommendation
Ship **Option B** to de-risk the invoice-first go-live now (it closes the one financially
material gap — the renter-AR charge — with a proven, narrow change), and pursue **Option A** as
the systemic fix for the remaining async consumers. The first-sweep **reconciliation gate**
(`invoice-first/stabilization-plan.md`) remains the safety net until A lands.

| | A — durable delivery | B — sweeper-sync-charge |
|---|---|---|
| Scope | all async consumers (import + sweeper) | renter-AR charge on generated invoices |
| Risk / blast radius | high (stream recreate + replay safety) | low (one tx, idempotent, import-proven) |
| Go-live readiness | needs migration + safety pass | ready now |
| Leaves exposed | — | owner-statement/PDF/projector (async) |

### Clarifications (latency / Option A after B / outbox role)

- **Latency of B.** No hot-path cost. The charge post joins the generate transaction, which
  runs on the background sweeper (hourly) or the admin force-run — never a renter/agency request.
  It is a few ledger-leg INSERTs in the *same* tx, and it is *moved* work (the charge was already
  posted, just async), not new work. Steady state (1 invoice/lease/cycle) is negligible; only the
  one-time backfill sweep (and large force-runs) run measurably longer.
- **Is A still needed after B to unblock prod?** No. Generation emits only `invoice.created`
  (never `transaction.created`), whose subscribers are the renter-AR **charge** (B → sync), the
  **PDF render**, and **renter-statement issuing**. B closes the one financially material gap; the
  remainder is cosmetic/regenerable and covered by the reconciliation gate. A stays the right
  *systemic* fix (remaining async consumers + imports) but is off the go-live critical path.
- **Does the outbox help?** It closes the **app→stream** gap (event written in the invoice's tx,
  relayed with retry — never lost before the stream), but **not the stream→consumer** gap:
  interest retention still discards a message with no positioned consumer, *after* the relay has
  marked the outbox row `published`. So "published" means publish-accepted, not consumer-delivered
  — the exact gap #498 is about. The outbox cannot compensate for the stream dropping the message.

### Other async-preserving options (keep the flow async, prevent the drop)

B makes one critical leg synchronous, but most consumers should stay async (we can't block
everything). These close the drop *without* going sync — use alongside B:

- **C. Outbox-backed self-healing reconciler (recommended complement).** The outbox already holds
  a durable record of every emitted event. Add a periodic job (River) that, per event type,
  checks whether the expected side-effect exists and re-drives it if missing — e.g. for
  `invoice.created`, `ExistsBySource(invoice)` → if absent, re-post the charge (idempotent);
  generalize to statements/PDF. This keeps the flow async, self-corrects any stream drop, needs
  **no stream migration**, and subsumes the manual reconciliation gate. Cheapest durable net.
- **D. End-to-end ack on the relay.** Only mark the outbox row `published` once the *effect* is
  confirmed (consumer ack or a side-effect probe), so an undelivered event stays pending and is
  retried. Stronger than today's publish-accepted semantics; more invasive to the relay.
- **E. Narrow, per-stream retention fix.** Apply A to **only** `financial-events` (limits/
  work-queue + `DeliverAll`) rather than every domain stream — smaller blast radius than a
  fleet-wide flip, same durability for the ledger-critical stream.
- **F. Dead-letter + alerting.** Max-deliver → DLQ on the durable consumers + a lag/`msgs=0`
  alert, so a drop/backlog is surfaced operationally instead of silently lost.

Recommended layering: **B** (sync the critical charge now) + **C** (async self-healing net) for
the go-live; then **E/D** (durable stream) as the systemic hardening. A/E and C are complementary
— C heals, E/D prevents.

## Separately: `calendar.*` has no stream at all

`calendar.meeting.created` fails to publish with `nats: no response from stream` —
the subject is bound to **no** JetStream stream (not in
`configs/events/event_streams.json`). That's a distinct bug (bind `calendar.*` to a
stream, or remove the stray scheduled publisher) and is out of scope here.

## Verification

- Unit/integration: the double-post replay test above (must pass before any live
  flip).
- Live smoke on Dev KCRA: with `limits`+DeliverAll, publish a `transaction.created`
  while the consumer is briefly paused, resume, confirm the projector drains it and
  the leg posts.
- Re-import smoke: confirm imports still post synchronously (unchanged) and the
  async path no longer loses live events.

## Out of scope

- Re-routing imports back onto the async bus (they are correctly synchronous now).
- The `calendar.*` missing-stream bug.
