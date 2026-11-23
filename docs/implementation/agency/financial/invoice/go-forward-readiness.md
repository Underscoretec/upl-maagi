# Invoice-first go-forward — readiness (2026-08-09)

**Bottom line:** the go-forward path is **activation-correct but NOT a complete billing flow.** `invoice_generation_enabled` **stays OFF for global go-forward auto-generation** until the items in §"Required before enabling" ship. This note captures what a long live-smoke + fix session established, so the next person doesn't re-discover it.

> **Scope note (2026-08-25):** "stays OFF" applies to **automatic** go-forward generation on the whole portfolio. It does **not** apply to an **invoice-first re-import**, which deliberately turns the flag **ON** so imported leases are stamped `billing_mode='invoice'` — that path has since shipped (standalone Invoices + `renter_payments_invoice` importers, `reimport.sh --invoice-first`; see the [runbook](./invoice-first-reimport-runbook.md) and [behavior](./reimport-invoice-first-behavior.md) docs). Several "Required before enabling" items below have also since moved — the invoice-native **read surfaces** (IF-7 / IF-11 G2–G9) and the renter-AR **charge leg** (IF-4/G4, posting via the Alt-B ledger) are shipped and live-smoked ([smoke checklist](./reimport-live-smoke-checklist.md)). Treat the list below as the 2026-08-09 snapshot and defer to `docs/BACKLOG.md` §A for the current per-item state.

## What works today (all behind `invoice_generation_enabled`, default OFF)
For a **new, invoice-mode lease** (created while the flag is on), activation produces a correct, reconciling first invoice:
- **Activation → first invoice → ledger.** `FirstInvoiceOnActivation` ensures a `renter_account` (IF-13), resolves the first-payment composition from the country-pack profile (IF-12), generates the first invoice (deposit + prepaid), and emits `invoice.created`.
- **Ledger legs (IF-4, cash-basis, rent-only).** Renter AR charge on issue + payment per allocation; owner net-of-commission + agency commission on collection. `renter_account.balance` == invoice outstanding.
- **Feeder exclusivity (IF-9).** `billing_mode` (`schedule` default | `invoice`) on lease + renter_account; exactly one feeder posts per lease. Schedule (legacy) leases are untouched — safe-by-default.
- **Idempotency (IF-14).** DB partial-unique indexes on the charge source key make the charge race-proof under NATS at-least-once redelivery (the earlier double-charge). Verified on the **Alt-B pipeline** path (the blind spot the original seeded test missed).
- **Reconciliation harness (IF-1).** `GET /financial/reconciliation/invoice-ledger` — read-only, full-tenant, `match/mismatch/no_invoice` + delta. This is the standing parity metric.

Proven by deterministic real-Postgres tests (parity, exclusivity, idempotency, activation end-to-end). IF-1..IF-14 status is tracked in `docs/BACKLOG.md §A`.

## Required before enabling anywhere beyond a throwaway test
Enabling now would leave real leases **under-billed** (first invoice, then nothing):
- **IF-5 / G3 — recurring next-invoice generator (CRITICAL).** There is NO recurring generation yet. A new lease gets its *first* invoice on activation and **no monthly invoices after**. This is the single biggest gap.
- **G5 — full fee composition.** Only deposit + prepaid today (`Fees: nil`); catalog fees not composed.
- **IF-11 — legacy backfill.** Existing leases aren't invoice-native (KCRA: 368/636 `no_invoice`) — they can't be invoice-mode without a Profile-1 projection.
- **IF-7 — re-point reads** (rental invoice assembler, arrears, payment-application UI, owner statements) onto invoices+allocations.
- **IF-8 — converge payment endpoints** onto the invoice-settlement path.
- **IF-10 — cutover** (stop the schedule feeder for good).
- **Owner/agency reconciliation** slice (IF-1 is renter-AR-only today).

## Known caveats / traps
- **Migration `20260809031929`** creates unique indexes → **fails on any DB with pre-existing duplicate `invoice`/`payment_allocation` postings.** Prod is safe (flag OFF ⇒ no such rows). A dev DB where the smoke ran has dupes and needs a dedupe or a fresh DB.
- **CI country-pack `payment_profile` is missing** from the seeded config in dev (config keys: `defaults, workflows, ui_schemas`) — the `ivory_coast_add_payment_profile` seed didn't survive a later config restructure. The platform default (2/2 months) currently covers first-invoice generation, but CIV-specific composition + fees need the pack profile restored.
- **`InvoiceCreatedEvent.GetEventID()` returns a fresh random id each call** — inbox-dedup keyed on it never matches (pre-existing; IF-14 dedups on `InvoiceID` instead). Worth fixing at the shared-event level eventually.
- Go-forward was **under-tested** before this session (one seeded end-to-end test masked 5 distinct gaps found live). Scrutinize any *new* go-forward work with a full-live-path test, not a seeded one.

## The 5 gaps the live smoke found (cautionary record)
1. Flag precedence — env overridden by config file (#608).
2. First-invoice composition ignored the country-pack profile (IF-12, #609).
3. No renter_account created on activation (IF-13, #609).
4. `renter.UserID` guard skipped user-less renters; RLS raw-read defaulted billing_mode to schedule (#610).
5. Charge posted twice — idempotency broken under Alt-B (IF-14, #611).

## How to do a clean live confirmation (optional)
On a **fresh** DB (e.g. after a KCRA re-import): set `INVOICE_GENERATION_ENABLED=true`, restart, create+activate a lease via `scripts/ops/smoke-e2e-lease-creation.sh`, then `GET /financial/reconciliation/invoice-ledger?lease_id=<id>` → expect `match, delta 0`. Do NOT attempt on a DB that already carries smoke dupes (the unique-index migration will fail).
