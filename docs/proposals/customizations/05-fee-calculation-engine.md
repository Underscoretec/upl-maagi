# Fee-Calculation Engine & Invoice-Centric First-Payment — Design & Codebase Impact

**Status:** Partially shipped — code-verified 2026-08-08. Residual: generator default-OFF (IsInvoiceGenerationEnabled), catalog fee composition deferred, reconcile percent_of_monthly_rent vs percent_of_base (see docs/BACKLOG.md §C).
**Author:** Platform engineering
**Companion to:** [`01-framework-proposal.md`](./01-framework-proposal.md), [`03-civ-agency-validation.md`](./03-civ-agency-validation.md), [`04-agency-settings-ux.md`](./04-agency-settings-ux.md)
**Date:** 2026-07-31

---

## Revision History

| Date | Change |
|---|---|
| 2026-07-25 | Initial draft — documented the fee-calculation engine as an addition to the *existing* rental first-payment path (`rent_payments` row). |
| 2026-07-31 | **Reframed around an invoice-centric target** — first payment as an immutable invoice, not a `rent_payments` row, because the fused due+paid row conflates receivable with settlement. |
| 2026-07-31 | **Code-verified reconciliation (this revision).** Two corrections after a full three-module code survey: (1) the account ledger is a **read-only derived projection**, *not* the settlement source of truth — the **invoice** is the source of record for the obligation and the **payment** for the settlement; the ledger is fed by both. (2) Documented how `financial` / `rental` / `invoice` actually interact today (three parallel "worlds," two live NATS bridges, one dead adapter), and surfaced a real integrity gap — **rent charges never reach the ledger from the live rent path** — that the invoice-centric model fixes. Added the concrete seams the design must rebuild (the dead `rental→financial` invoice-creation adapter) and port (customizations-awareness onto the live `financial.Invoice`). |
| 2026-08-01 | **Scope note (not a rewrite).** A step-back impact review ([`06-invoice-centric-impact.md`](./06-invoice-centric-impact.md)) established that the invoice-centric target below is **one of two coherent end-states**, not the default. The shipped design deliberately makes `rental.rent_payments` an operational rent sub-ledger and `financial.transactions→ledger` the general ledger; the invoice-centric re-architecture is **gated on appetite for a full legacy payment-import rewrite** (the dominant cost). The lower-cost "grain-aligned" alternative keeps `rent_payments`, adds the fee engine into the rental first-payment composition, and bridges only the charge leg to `financial.transactions`. The pure `FeeCalculator` (§"The engine") is unchanged and shared by both end-states. Retiring the dead `invoice` module is separable and low-risk ([`07-retire-invoice-module.md`](./07-retire-invoice-module.md)). Read `06` before treating the invoice-centric sections below as the chosen path. |
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Implementation design (the *what* is settled in `01`/`03`; this is the *how* in code, plus the architectural correction it forces)"). Evidence: `shared/feecalc/feecalc.go` + `invoice_composition.go` + `first_invoice_generator.go`; wiring flag-gated OFF. Tracked in docs/BACKLOG.md §C. |

---

## Why this doc exists

`01`/`03` settle *what* the fee model must do. This doc is the implementation contract — and, after a code survey, the architectural correction that must come first.

The trigger: the engine needs a consumer that turns a resolved `CatalogFee` + composition into concrete line items. The obvious question — "line items *on what*?" — surfaced that MAAGI has **three overlapping representations of money-owed** (plus the ledger projection), and the first payment currently uses the wrong one (a `rental.rent_payments` row that fuses obligation and settlement). Building the engine onto that path would harden an anti-pattern and leave a real ledger-integrity gap in place.

**Audience:** the engineer implementing this. Every claim cites a `file:line` from the current tree.

---

## The business flow this must serve

Confirmed with the CIV agency:

```
Prospect ──▶ PROFORMA ──▶ negotiation ──▶ agreement ──▶ FIRST INVOICE ──▶ payment(s)
           (mutable quote)  (regenerate     (both      (immutable,      (settlement;
                             as terms move)  parties)   creates          posts payment
                                                        the charge)      leg to ledger)
```

- The **proforma** is a mutable proposal, regenerated as terms are negotiated. No ledger impact.
- On agreement a **first invoice** is issued — **immutable**, and it is the **source of record for the obligation**.
- The **first invoice differs from regular invoices** in *composition*, not mechanism: deposit + prepaid rent + onboarding fees vs. a plain rent line.
- **Payments** settle against the invoice; a payment is the source of record for the settlement.

This is `03`'s Gap 6 (proforma-vs-invoice lifecycle) plus the fee engine feeding the first-invoice composition.

---

## Source-of-truth layering (the corrected model)

A read-only, derived ledger is a **projection / read model**, not a system of record. So:

```
SOURCE OF TRUTH (writable records)          DERIVED (read-only projection)
──────────────────────────────────         ──────────────────────────────
Invoice  = the obligation (emits a charge) ─┐
Payment  = the settlement (emits a payment)─┼──▶  Account ledger (financial.ledger_entries)
                                            │       running Balance per renter/owner/agency/vendor
                                            │       fed via SendInvoice→PostChargeToRenter
                                            └────── and payment→PostRentPaymentDoubleEntry
```

- **Invoice** = authoritative "this is owed." Immutable once issued (invariant #1). Carries its own `OutstandingAmount`.
- **Payment** = authoritative "this came in." References the invoice it settles (`financial.payment.go:53 InvoiceID`).
- **Ledger** = an append-only aggregation of those events into a per-account running balance, for account-level queries and settlement status. It is **downstream** — it cannot be where "what's owed" is authoritatively decided.

**Correlation & settlement** therefore answer at two layers, both valid:
- *Per-invoice:* `Payment.InvoiceID` links settlement to obligation; `Invoice.OutstandingAmount` says how much of that invoice is left.
- *Account-level:* the ledger's running `Balance` (balance 0 → settled; >0 → renter owes; <0 → credit/refund). This is the SWAD's chosen mechanism — it deliberately did **not** build a per-charge allocation table (`account-ledger-swad.md`, "Alternative 3" rejected).

Neither layer needs the fused `rent_payments` due+paid row.

---

## How `financial` / `rental` / `invoice` interact today

A full code survey found three parallel worlds, two live bridges, and one dead seam. This section is the factual basis for the impact assessment — the design must fit it.

### Dependency direction (compile-time)

```
rental ──imports──▶ financial      (integration_interfaces.go:7, integration_config.go:12-13,
                                    financial_service_adapter.go:9-10, renter_handler.go:16-18)
invoice ──imports──▶ financial + rental   (invoice_service.go:11, recurring_invoice_integration_service.go:8-12)
financial ──▶ (nothing)            ← clean leaf; knows nothing of rental or invoice
rental ──▶ invoice                 ← none
(nothing) ──▶ invoice              ← no module imports the invoice module
```

`financial` being the leaf is the reason the canonical receivable + ledger belong there.

### The three worlds

| World | What it is | Live? | Key sites |
|---|---|---|---|
| **A — `rental.rent_payments`** | Fused due+paid rows. First payment (`payment_kind='first_payment'`) + recurring rent. **The live rent path.** | Live, self-contained in `rental`. | first payment `lease_service.go:780-840` → `NewFirstPaymentRow` → `paymentRepo.Create` (`:834`); recurring `generatePaymentSchedule:1647-1748` → `NewRentPayment` |
| **B — `financial.Invoice` + ledger + `financial.payments`** | Real invoices, an append-only double-entry ledger, payment rows. | Live, but fed by financial's *own* HTTP endpoints + a recurring **cron**, independent of the rental rent schedule. Ledger is real. | `CreateInvoice` `invoice_service.go:270`; `SendInvoice→PostChargeToRenter` `:515,566,1019` + `ledger_service.go:151`; `PostRentPaymentDoubleEntry` `ledger_service.go:520` |
| **C — `invoice.Invoice`** (customizations-aware: Country, currency, date-format, chromedp PDF) | A *separate* Invoice entity. | **Dead as an entity** — bootstrap sets its repos to `nil` (`cmd/api/bootstrap/modules/invoice.go:140-141`); never persisted. Runs only as an `invoice.created` → PDF renderer. | `NewInvoice` `invoice/domain/invoice.go:149` called only within its own (uninstantiated) service; `pdf_event_handler.go:98,186` builds an in-memory invoice for PDF |

### The bridges (how A and B actually talk)

The **live** `rental ↔ financial` link is **NATS domain events only** — *not* the adapter:

- `rental.payment.received` — published by `rental` on payment (`payment_service.go:662-705`), consumed by `financial/infrastructure/events/payment_received_event_handler.go:93`, which posts the 4-leg `PostRentPaymentDoubleEntry` (`:225`) **and** creates a `financial.payments` row.
- `rental.lease.settlement_calculated` — consumed by `financial`'s settlement handler → `ProcessSettlement`.
- `invoice.created` — published by `financial`'s recurring generator, consumed by **World C** to render a PDF.

### The dead seam

The synchronous `rental→financial` invoice-creation adapter is fully coded but **never instantiated**:

- `InvoiceServiceAdapter.CreateRentInvoice` (`financial_service_adapter.go:252`) — no business caller.
- `IntegrationConfig` (which builds the adapters + `RentalIntegrationService`) is never constructed in `cmd/`.
- `MarkInvoiceAsPaid` is a **no-op stub** ("we'll log it and return success", `financial_service_adapter.go:268-276`).
- The `payment.completed` event it waits on has **no publisher** (`financial.NewPaymentCompletedEvent` called nowhere).
- Mapping is lossy by its own admission: `financial_service_adapter.go:249` — "LineItems … may not be supported".

### The integrity gap this exposes

**Rent charges never reach the ledger from the live rent path.** A renter payment posts a *payment* leg (via the `rental.payment.received` handler), but the matching rent *charge* leg only fires when an invoice is created **and sent through the financial module** — which the rental rent schedule (World A) never does. So on the live path the ledger receives credits without matching debits; balances only reconcile if the independent recurring-invoice **cron** (World B) happens to generate aligned invoices. That is a real charge/payment asymmetry, and the invoice-centric model closes it by construction (see below).

### Duplication to avoid compounding

Three `Invoice` representations (`financial.Invoice` live; `invoice.Invoice` dead; rental-side DTOs) plus `rent_payments` as a fourth model of the same obligation. Two recurring-invoice stacks (`financial/.../recurring_invoice_generation_service.go` live; `invoice/.../recurring_invoice_integration_service.go` uninstantiated). Two `PaymentService`s (`rental` live rent flow; `financial` HTTP-driven). The consolidation must **reduce** these, not add a fifth.

---

## Target model — invoice-centric, ledger as projection

| Concept | Definition | Backed by |
|---|---|---|
| **Proforma** | Mutable quote; no ledger impact; regenerated during negotiation. Rendered by the `documents` module (the existing `ProformaAssembler` already sits at the prospect stage). | Prospect-scoped; converts to the first invoice on agreement. |
| **First invoice** | Immutable `financial.Invoice` with `InvoiceType=first_payment` and first-payment composition. **Canonical receivable = `financial.Invoice`** (the only live, persisted, ledger-integrated one). | On issue, posts the **charge** leg to the renter ledger account via the existing `SendInvoice → PostChargeToRenter`. |
| **Payment** | Settlement referencing the invoice. | Posts the **payment** leg via the existing `PostRentPaymentDoubleEntry`; settles `Invoice.OutstandingAmount`. |
| **Ledger** | Read-only projection; account running balance = settlement status. | Fed by the two legs above; not a source of truth. |

`invoice.Invoice` (World C) is **not** the receivable — it is retired as an entity and kept (at most) as the PDF renderer; its customizations-awareness (Country, currency, composition) is **ported onto `financial.Invoice`**, which currently lacks it.

---

## The engine — `FeeCalculator` contract (unchanged by the reframe)

Pure, dependency-free. No DB, no context — inputs in, `Money` out. Independent of *which* artifact consumes it.

```go
// internal/shared/feecalc

type LeaseFacts struct {
    MonthlyRent domain.Money // the lease's monthly rent
    LeaseMonths int          // initial term length in months
    Currency    string       // ISO 4217, resolved for the tenant
}

// Calculate turns one resolved CatalogFee into a concrete Money amount.
// operator_input kinds return ErrOperatorInputRequired — the caller injects
// the negotiated amount (pas-de-porte, recurring_fees).
func Calculate(fee domain.CatalogFee, facts LeaseFacts) (domain.Money, error)
```

| Kind | Computation | Arithmetic (integer minor units — mirrors `payment_service.go:1552`) |
|---|---|---|
| `fixed` | `DefaultAmount` as major-unit decimal | `NewMoney(parseDecimal(DefaultAmount), currency)` |
| `percent_of_base` | `bp = DefaultAmount`; base by `Base` | `NewMoneyFromMinorUnits(baseMinor × bp / 10000, currency)` |
| `operator_input` | none (negotiated) | returns `ErrOperatorInputRequired`; caller injects |
| `fixed_per_unit` | `DefaultAmount × qty` | deferred (needs `operator_parameters`) |
| `derived_from_composition` | supplied by composition (`deposit_months`, `prepaid_rent_months`) | handled by the composition, not `Calculate` |

`Base` enum: `monthly_rent` → `MonthlyRent.Amount`; `monthly_rent_times_lease_months` → `MonthlyRent.Amount × LeaseMonths`. The CIV registration example (2.5% × 750 000 × 24) is `bp=250`, `Base=monthly_rent_times_lease_months`. `Money` API: `value_objects.go:467,486,578,554`, ISO-4217-exponent-aware.

### `CatalogFee` model extensions

Current: `Code`, `Translations`, `DefaultAmount`, `Currency`, `DefaultKind ∈ {fixed, percent_of_monthly_rent}` (`lease_defaults.go:82-101`). Add: widen `Kind` to `fixed | percent_of_base | operator_input`; add `Base`, `Frequency` (`one_off | recurring_monthly`), `Category`. Accept `percent_of_monthly_rent` as a deprecated alias for `percent_of_base` + `Base: monthly_rent`. Deferred: `applies_when`, `commission_eligible` object, `applicability`, `operator_parameters`, `alternative_of`, per-composition override.

---

## Data flow — revised

```
Prospect negotiation
  └─ ProformaFactory.Build(prospect, terms)
       ├─ FeeCatalogResolver.Resolve(tenantID)              [exists]
       ├─ composition (flat FeeCodes for now)
       └─ line = feecalc.Calculate(fee, facts)  OR  deposit/prepaid math   ← engine
     ⇒ Proforma (mutable; documents.ProformaAssembler renders it)

Agreement (lease creation)
  └─ rental asks financial to create+send a financial.Invoice(InvoiceType=first_payment)   ← REBUILT seam
       └─ SendInvoice → PostChargeToRenter                 [exists] ← posts the CHARGE leg (closes the gap)
     ⇒ immutable first invoice; renter ledger account debited

Payment
  └─ rental.payment.received (NATS)  [exists]
       └─ financial PostRentPaymentDoubleEntry             [exists] ← posts the PAYMENT leg
       └─ settle Invoice.OutstandingAmount
     ⇒ ledger balance nets; settled when balance = 0
```

The pure `feecalc.Calculate` is the same regardless; its output now lands on a **`financial.Invoice` line item**, not a `rent_payments` stub. The charge/payment ledger legs already exist and are wired — the design **reuses** them.

---

## Impact on the existing codebase

Grouped by move. "Now / Change" cites current `file:line`.

### A. Make `financial.Invoice` the canonical, composition-aware receivable

| Site | Now | Change |
|---|---|---|
| `financial/domain/invoice.go:17-20` (`InvoiceType`) | `rental/maintenance/utility/penalty` | Add `first_payment` (+ `renewal`); make the aggregate carry composed line items. |
| `invoice/domain/invoice.go` (Country/currency/date/PDF) | Customizations-aware but **dead as an entity** (`bootstrap/modules/invoice.go:140-141` nil repos) | Port its Country/currency/composition capabilities onto `financial.Invoice`; keep the module only as the `invoice.created` PDF renderer. |

### B. Rebuild the `rental→financial` invoice-creation seam (it's dead + lossy)

| Site | Now | Change |
|---|---|---|
| `financial_service_adapter.go:252` (`CreateRentInvoice`) | Dead; never instantiated | Rebuild as a real, non-lossy creation call (carries composed line items). Either wire `IntegrationConfig` into `cmd/`, or add a `rental→financial` first-invoice creation on lease agreement following the live NATS-or-direct-call pattern. |
| `financial_service_adapter.go:249` | "LineItems … may not be supported" | Line items are now first-class — remove the limitation. |
| `financial_service_adapter.go:268-276` (`MarkInvoiceAsPaid`) | No-op stub; waits on a never-published `payment.completed` | Real settlement on the `rental.payment.received` path (which already reaches financial). |

### C. Introduce the engine + proforma/first-invoice factory

| Site | Now | Change |
|---|---|---|
| `internal/shared/feecalc` (new) | — | Pure `Calculate` + tests. |
| `tenant/domain/lease_defaults.go:82-145` (`CatalogFee`+`Validate`) | 2 kinds, no `Base`/`Frequency`/`Category` | Add fields; widen `Kind`; alias `percent_of_monthly_rent`; extend `Validate`+tests. |
| ProformaFactory / first-invoice factory (new) | — | Consumes resolved catalog + composition; calls `feecalc.Calculate`; produces `financial.Invoice` line items. |
| `documents/.../proforma_assembler.go` | Renders a prospect proforma from ad-hoc data | Render from the factory's composed line items; link to the (future) invoice. |
| `tenant/domain/lease_defaults.go:253-286` (`DefaultFeeCatalog`) | Hardcodes `agency_fee 50000`, `registration_fee 25000` **fixed** (wrong per matrix), `notary_fee 30000` | Correct `registration_fee` → percent; add `application_fee`; or retire in favor of the CIV L1 pack seed (Open question). |
| CIV L1 pack seed `20260619152551_...sql` | fee_catalog all fixed XOF | New Goose migration per `03` Update G (forward-only). |

### D. Demote `rent_payments` to settlement (largest — staged last)

| Site | Now | Change |
|---|---|---|
| `rental/domain/rent_payment.go:93` (`AmountDue`+`AmountPaid` fused) | Obligation + settlement in one row | Long-term: `AmountDue` moves to the invoice; the row references an invoice id and records settlement only. |
| `lease_service.go:780-840` (first-payment composition) | Builds a `rent_payments` first-payment row with `0` fees (`TODO(wave-1e)` `:806-807`) | Replaced by the factory → first invoice. |
| `lease_settings_resolver.go:269-363` (fee stubs) | Emits `0`-amount fee lines | Retired; composition moves to the factory. |
| `workflows/lease/activities.go` (`VerifyFirstPaymentCollected`) | Checks a first-payment *row* exists | Checks the first *invoice* is issued/settled. |
| `lease_service.go:1647-1748` (recurring `NewRentPayment`) + `financial recurring_invoice_generation_service.go` | Two independent recurring stacks | Reconcile: recurring rent becomes invoices (posting charges), retiring the duplicate stack. |

### Not changed

Commission math (`financial/domain/transaction.go:307`), late-fee/rent-increase bp math (`payment_service.go:1552`) — separate; the engine mirrors their integer-bp idiom. Deposit/prepaid arithmetic (`lease_service.go:795`) — reused; only its output destination changes.

### The behavior change to flag loudly

Fees moving from `0` to real amounts is **financially material** for any tenant with non-empty `FeeCodes`, compounded by the artifact change (row → invoice) and the new charge leg hitting the ledger. Gate it: only tenants with configured fees are affected; invariant #1 freezes already-issued artifacts; roll out behind a flag with a reconciliation check that no in-flight first payment changes retroactively.

---

## Migration — staged, no big-bang

1. **Engine as a pure library.** `feecalc.Calculate` + `CatalogFee` fields + alias. Fully unit-tested, no consumer. Zero behavior change.
2. **Canonical-Invoice spike + decision** (Open question 1). Add `first_payment` `InvoiceType`; port customizations-awareness onto `financial.Invoice`.
3. **Rebuild the `rental→financial` creation seam** (dead today) — real, non-lossy, carrying composed line items.
4. **ProformaFactory → first Invoice.** New leases (gated): compose via the engine, issue a real first invoice, post the charge leg. Proforma rendered by the rewired `documents` assembler. Old `rent_payments` first-payment path stays for un-gated tenants.
5. **CIV pack seed corrections** (`03` Update G).
6. **Payment allocation + settlement** on the `rental.payment.received` path; retire the `MarkInvoiceAsPaid` no-op.
7. **Recurring rent → invoices** (reconcile the two stacks) and **demote `rent_payments` to settlement.** Largest; last; own migration plan.

Stages 1–3 are safe prep. Stage 4 first ships the invoice-centric flow (and closes the charge gap) for gated tenants. Stages 6–7 retire the anti-pattern.

---

## Scope boundary

**This milestone (stages 1–5):** pure `feecalc` (`fixed`/`percent_of_base`/`operator_input`); `CatalogFee` extensions; canonical-Invoice decision + `first_payment` type + customizations port; rebuilt creation seam; ProformaFactory issuing a real first invoice for gated tenants against the **flat `FeeCodes` list**; CIV seed fix.

**Deferred (designed in `01`/`03`):** conditional composition (`applies_when`/`alternative_of`/`first_payment_composition_choice`), discount lines, discretionary commission, `operator_parameters`/`fixed_per_unit`, per-composition override, `recurring_fees` auto-attach, and the full `rent_payments`→settlement + recurring-invoice reconciliation (stages 6–7).

---

## Open questions

1. **Canonical-Invoice consolidation shape.** Extend `financial.Invoice` with `invoice.Invoice`'s customizations capabilities and retire the latter (recommended), or promote `invoice.Invoice`? Blocks stage 2.
2. **Creation seam — synchronous call vs event.** Rebuild the direct `rental→financial` adapter (dependency direction is already correct), or emit a `lease.agreed` event that financial consumes (consistent with the live NATS bridge but async for something the operator issues interactively)? Recommend synchronous call on agreement; the proforma covers the interactive/negotiation phase.
3. **Per-invoice vs account-level settlement.** The ledger answers account-level; per-document ("is *this* first invoice paid?") needs `Invoice.OutstandingAmount` + the payment→invoice link. Confirm both are maintained (recommended) — dunning and terminated-lease reporting need per-document.
4. **`DefaultFeeCatalog` fate.** Delete in favor of the CIV L1 pack seed (recommended) or wire as the L0 floor?
5. **Recurring-rent reconciliation.** `rent_payments` schedule vs `recurring_invoice_generation_service` — which becomes the recurring receivable? Affects stage 7.
6. **Fee vs lease currency mismatch** — reject (recommended; FX is a framework non-goal) or convert? And **`percent_of_base` rounding** — truncate vs round-half-up (document either; audit-visible).

---

## Cross-references

- **[`01-framework-proposal.md`](./01-framework-proposal.md)** — foundational invariant #1 (immutable documents), §"Charge catalog taxonomy" (kinds/base), §"Conditional compositions" (the milestone after this).
- **[`03-civ-agency-validation.md`](./03-civ-agency-validation.md)** — Gap 6 (proforma vs invoice), Update G (pack seed corrections), Gap 3 (`operator_input`).
- **[`04-agency-settings-ux.md`](./04-agency-settings-ux.md)** — the settings preview reads the `CatalogFee` amounts this engine computes; the proforma preview is the UI over the ProformaFactory.
- **`docs/architecture/account-ledger-swad.md`** — the ledger this design builds on (charge/payment legs, running balance, "Alternative 3" allocation rejected in favor of account-balance settlement).
- **`docs/architecture/rental-management-architecture.md`** — the legacy `rent_payments` due+paid model this design supersedes.
