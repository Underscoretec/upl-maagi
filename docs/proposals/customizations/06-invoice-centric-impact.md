# Invoice-Centric Re-Architecture — Module Purposes, Impact & Decision

**Status:** Analysis / decision framing (no code changes proposed here; scopes the decision that gates `05`)
**Author:** Platform engineering
**Companion to:** [`05-fee-calculation-engine.md`](./05-fee-calculation-engine.md), [`07-retire-invoice-module.md`](./07-retire-invoice-module.md)
**Date:** 2026-08-01

---

## Revision History

| Date | Change |
|---|---|
| 2026-08-01 | Initial draft. Steps back from `05`'s "make every rent obligation a `financial.Invoice`" framing to (a) define the actual purpose of the `financial` / `rental` / `invoice` modules from the shipped design, (b) assess the two impacts that decide whether the invoice-centric re-architecture is worth it — the **legacy payment import** (high) and **retiring the `invoice` module** (low, separable), and (c) frame the go/no-go decision. Grounded in a code survey + five payment/ledger design docs. |

---

## Why this doc exists

`05` proposed an invoice-centric target: the first payment (and eventually rent) becomes an immutable `financial.Invoice`, and `rental.rent_payments` is demoted to settlement. A step-back review found that framing **over-rotates** — it fights a deliberately-built, shipped design. This doc defines what each module is actually *for*, then measures the real cost of the re-architecture so the decision is made on impact, not aesthetics.

The decisive framing: the two pieces people lump together — "adopt invoices" and "kill the dead invoice module" — have **opposite risk profiles**. Separating them is the main recommendation.

---

## The three modules — purpose of each (from the shipped design)

### `rental` — the operational rent sub-ledger (renter side)

Owns the lease lifecycle **and** the renter's rent obligation/collection as a purpose-built operational record. `rent_payments` is not an accidental fused row — it has been deliberately invested in:

- Period-matching (shipped, PRs #525/#526, Jun 2026): `period_index` (which period a row bills) + an **`applications` JSONB** (the receipts applied to that period — a real per-period allocation trail; `lease-payment-grace-period-and-period-matching.md` §"applications").
- Async clearance: `unapplied_amount` + `pending → cleared → reversed` (`payment-async-clearance/README.md`).
- Arrears/penalties: `late_fee`, status (`payment-migration-arrears-penalties.md`).
- Cadence + `payment_profile`, first-payment composition frozen on lease creation (`lease_first_payments`), grace days, settlement-at-termination (`payment-cadence-and-first-payment-configuration.md`).

**Purpose: the operational sub-ledger for renter rent** — schedule, periods, receipts-applied, clearance, arrears, first-payment composition.

### `financial` — the accounting system of record (general ledger) + non-rent money

The transactions↔ledger redesign (P0–P6, ~May 2026; `transactions-ledger-event-driven-architecture.md`) made this explicit:

- `financial.transactions` = the **authoritative write surface for every financial movement**, immutable, never deleted.
- `financial.ledger_entries` = a **derived, append-only projection** produced solely by the `LedgerProjector` (post-P5 lock-down, nothing else writes it).
- `FinancialMovementCategory` (`rent_collection`, `owner_period_payout`, `owner_advance_*`, `agency_commission_earned`, `vendor_payment`, `renter_refund`, `manual_adjustment`) drives debit/credit derivation.
- Plus renter/owner/agency/vendor accounts + running balances, `Invoice` documents + recurring generation, expenses, owner advances, disbursements, commission.

**Purpose: the general ledger + AP/AR document layer.** The ledger is a projection; `transactions` is the truth.

### `invoice` — a PDF renderer that's dead as an entity

- Its `Invoice` (with `Country`/currency/date-format/chromedp PDF) is **never persisted** — bootstrap sets `invoiceRepo = nil` / `templateRepo = nil` (`bootstrap/modules/invoice.go:140-141`).
- Its only live role: subscribe to `invoice.created` (emitted by `financial`'s recurring generator) and render a customizations-aware PDF.
- Registered in `cmd/api/main.go:275,301` (Priority 12, "Invoice PDF Generation").

**Purpose today: none as a data owner.** It is a rendering island whose one unique capability is a customizations-aware PDF.

### The intended relationship (implied by the shipped work, never written down)

```
rental  = operational SUBLEDGER for rent   ──events: rent_collection, settlement──▶  financial = GENERAL LEDGER
  rent_payments: per-period obligation + applications + clearance + arrears               transactions → LedgerProjector → ledger_entries
  first-payment composition (frozen)                                                      accounts + balances, invoices(docs), expenses, advances, disbursements

documents = rendering (proforma today; invoice PDFs)   ◀── invoice module's one capability folds in here
```

A legitimate, common shape: an **operational sub-ledger** feeding a **general ledger**, with a **document/render layer**. The arrears doc all but states it: *"rent_payments = individual rent records; financial.transactions = disbursement records; no new entity types."*

---

## Impact 1 — Legacy payment import (HIGH; the crux)

The import is **not** a side concern. Per the cadence doc's D4 decision, production data is **cleared and re-imported** rather than migrated in place — so **the import *is* the production re-hydration mechanism**. An invoice-centric model cannot ship without rewriting it, because it's how prod data gets loaded.

What the import does today, all keyed on `rent_payments`:

| Component | Role |
|---|---|
| `renter_payment_import_processor.go` | The rent writer. Opening-balance rows (`:875`); **placeholder-overwrite** — recurring-generator rows absorbed by imported actuals (`:944-950`); **installment-summing** keyed on `(lease, due_date)` via `RecordPayment` (`:951+`, added after KCRA silently dropped 1,440 rows ≈ 478M XOF); duplicate-skip for real operator data. |
| `lease_import` / `lease_onboarding` / `legacy_combo` processors | Create leases → `generatePaymentSchedule` → `rent_payments` rows. |
| `ledger_posting_service.go` | Drains each `rent_payments` row into one cumulative `financial.transactions` row at end-of-job (`:155`); the projector builds the ledger. |
| `matcher_import_hook.go` / `payment_kind_classifier.go` | Period matching + kind classification against `rent_payments`. |

**If rent obligations become `financial.Invoice`,** every one of those must be re-expressed as: create an **Invoice** (obligation) + **Payment/allocation** records (paid portion), and re-implement placeholder-overwrite, installment-summing, opening-balance, and period-matching against **invoices + allocations**. That is ~4 processors + 3 supporting services of hard-won, edge-case-laden, bug-fixed logic.

**This is the dominant cost and risk of the re-architecture** — larger than the domain/service/engine changes combined.

**The silver lining:** because prod is rebuilt via clear-and-re-import, **the import rewrite *is* the data migration.** There is no risky in-place backfill. The cost concentrates in one well-tested place: rewrite the importer to emit invoices+allocations, clear, re-import, reconcile. That also means the honest way to price the whole re-architecture is to **spike one processor** (`renter_payment`) against invoices+allocations and prove the KCRA installment / placeholder / opening-balance cases still reconcile. That single spike reveals the true cost before committing.

---

## Impact 2 — Retiring the `invoice` module (LOW; separable; do it anyway)

Opposite profile. Detailed as a PR-ready plan in [`07-retire-invoice-module.md`](./07-retire-invoice-module.md); summary:

- **No data to migrate** (nil repos; nothing persisted).
- **`financial.Invoice` already renders PDFs via the Documents module** — `financial/.../invoice_service.go:312 → generateInvoicePDF → documentsDomain.TypeInvoice` (`:323`). The HTTP path never touches the invoice module.
- **The only live dependency** is the recurring generator emitting `invoice.created` (`recurring_invoice_generation_service.go:188,508`, `AutoGeneratePDF=true`) for the invoice module to render.
- **The only unique capability to preserve** is the customizations-aware render (`FormatDateForCountry`, currency, `Country` — `invoice/.../pdf_generator.go:46`).

Retirement = port that one capability into the Documents render path, point the recurring path at it, drop the `invoice.created → invoice-module` subscription, delete the module (25 files + `main.go:275,301`). **Low risk, and it removes World C, a second Invoice entity, and a duplicate recurring stack regardless of the bigger decision.**

---

## The decision

Two independent questions:

1. **Retire the `invoice` module?** — **Yes, now.** Cheap, obviously correct, unblocks nothing but cleans up real duplication. See `07`.
2. **Re-architect rent obligations onto `financial.Invoice` (invoice-centric)?** — **Gated on appetite for a payment-import rewrite.** The domain model is modest; the import is the cost. De-risk with a one-processor spike before committing.

### Two coherent end-states

| | **Grain-aligned** (respect the sub-ledger/GL split) | **Invoice-centric** (`05`'s target) |
|---|---|---|
| First payment | Stays a `rental` artifact (fee engine fills the composition); posts a **charge** to `financial.transactions` for the GL | Becomes an immutable `financial.Invoice` |
| Rent obligations | `rental.rent_payments` (sub-ledger) | `financial.Invoice` per period |
| Settlement | receipts applied in `rent_payments.applications` + `rent_collection` transactions | payment allocated against invoice |
| Import rewrite | **None** (keeps the shipped rent_payments importer) | **Full rewrite** (the crux) |
| Ledger completeness | Fixed by bridging the **charge** leg (small) | Fixed by construction |
| Fee engine | Same `feecalc` either way | Same `feecalc` either way |
| Proforma → first invoice | proforma = documents render; first invoice = rendered first-payment doc | proforma → issued `financial.Invoice` |
| Invoice module | Retire (see `07`) | Retire (see `07`) |

Both deliver the business outcomes (fees computed, proforma→first-invoice, immutable first payment, complete ledger). **Grain-aligned** costs far less because it keeps the shipped import; **invoice-centric** is textbook-cleaner but its price tag is the import rewrite.

### Recommendation

1. **Ship the `invoice`-module retirement now** (`07`) — independent quick win.
2. **Add the fee engine into the rental first-payment composition** and **bridge the charge leg** to `financial.transactions` — this delivers real fee amounts + a complete ledger under the *grain-aligned* model, small and low-risk.
3. **Before committing to invoice-centric, run the one-processor import spike.** If it reconciles cheaply, invoice-centric becomes viable; if not, the grain-aligned model already delivered the outcomes at a fraction of the cost.

`05` should be annotated to reflect that its invoice-centric target is one of two end-states and is gated on the import spike — not the default path.

---

## Cross-references

- **[`05-fee-calculation-engine.md`](./05-fee-calculation-engine.md)** — the fee engine (shared by both end-states) and the invoice-centric target this doc reframes as gated.
- **[`07-retire-invoice-module.md`](./07-retire-invoice-module.md)** — the PR-ready retirement plan for Impact 2.
- **`docs/architecture/transactions-ledger-event-driven-architecture.md`** — `financial` as GL (transactions → projector → ledger).
- **`docs/proposals/agency/leases/payment-cadence-and-first-payment-configuration.md`** — `rental` first-payment/cadence ownership.
- **`docs/proposals/agency/leases/lease-payment-grace-period-and-period-matching.md`** — `rent_payments` period-index + applications (the sub-ledger allocation trail).
- **`docs/proposals/agency/payments/payment-migration-arrears-penalties.md`** — the rent_payments vs financial.transactions split; "no new entity types."
