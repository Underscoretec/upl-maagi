# Invoice Domain Model — Flexible, Composition-Driven

**Status:** Design (Phase 0). Defines the `financial.Invoice` domain model so that **one model + one assembly pipeline** consistently support every agency customization rule — first vs recurring vs renewal, residential vs commercial, per-country — as *inputs*, not special cases.
**Branch:** `feat/invoice-projection`
**Consumes the rules from:** `docs/proposals/customizations/` (`01-framework-proposal`, `05-fee-calculation-engine`, `03`, `04-agency-settings-ux`, `00-inventory`). Implementation lives here; the rules stay in the proposals.
**Part of:** [`05-invoice-first-target-model.md`](./05-invoice-first-target-model.md) Phase 0.

---

## Revision History

| Date | Change | Author |
|---|---|---|
| 2026-08-03 | Initial design. Principle: **stable Invoice container + a composition/assembly engine** driven by the variation axes; ~30 customization rule dimensions map onto ~7 axes so first/recurring/business/residential/country all produce one consistent invoice shape. Reconciles the naming (invoice_type stays a simple category; `billing_role` selects the composition; proforma is a lifecycle stage). Reuses the shipped 4-layer resolvers; the `feecalc` engine + line-item provenance are the build. | Platform engineering |
| 2026-08-03 | Corrected settlement + idempotency: made **multi-installment** (one invoice ← many payments ← many allocations) explicit; **replaced `rent_payment_id (unique)`** — it mis-grains (obligations span multiple rent_payments rows / 101 multi-row periods) — with a go-forward natural key `(lease_id, billing_role, period_start)` + a many:1 `invoice_source_rent_payments` link table for legacy provenance. | Platform engineering |

---

## Design principle — container vs composition

The customization survey found **~30 rule dimensions** (fee catalog, first-payment/renewal composition, cadence, commissions, discounts, tax, penalties, lease-type variants, country packs, numbering, allocation, credit, snapshot…). Encoding those into invoice *types* or schema branches would explode the model. Instead:

> **The Invoice is a stable container. All flexibility lives in a composition/assembly engine that produces the invoice's line set from the variation axes.** First vs recurring, residential vs commercial, and per-country are different *inputs* to the same pipeline → the same output shape.

```mermaid
flowchart LR
  subgraph IN["Inputs (variation axes)"]
    A1["billing_role<br/>(first / recurring / renewal / penalty / adjustment)"]
    A2["lease_type × rent band<br/>(residential / commercial, CIV 500k)"]
    A3["country pack + version"]
    A4["resolution layers L0→L3<br/>+ operator inputs/overrides"]
  end
  subgraph ENG["Composition / assembly engine"]
    R1["resolve composition<br/>(fee codes, deposit, prepaid — applies_when)"]
    R2["feecalc: compute each line<br/>(kind × base × rate)"]
    R3["tax · discounts · ordering · totals"]
    R4["freeze snapshot<br/>(labels, provenance, pack version, currency)"]
  end
  OUT["financial.Invoice<br/>(stable container: header + lines + snapshot)"]
  A1 --> ENG
  A2 --> ENG
  A3 --> ENG
  A4 --> ENG
  R1 --> R2 --> R3 --> R4 --> OUT
```

The **7 axes** the model is parameterized by: (1) artifact lifecycle (proforma → issued invoice); (2) billing role (first/recurring/renewal/…); (3) lease type × rent band; (4) country (+ pack version); (5) resolution layer / override provenance (L0 platform → L1 country → L2 agency → L3 lease → runtime); (6) snapshot vs live; (7) per-line calc override.

## Naming — reconciled with the earlier simplification

Holding the earlier decision (keep the identity simple; don't over-encode):

| Concern | Where it lives | Not |
|---|---|---|
| **What kind of thing** | `invoice_type` (category): `rental`, `vendor`, `maintenance`, `utility`, `penalty`, `deposit`, `other` | a growing enum with `first_payment`/`renewal`/`recurring` baked in |
| **Which composition** | `billing_role` (a value): `first` \| `recurring` \| `renewal` \| `penalty` \| `adjustment` \| `ad_hoc` | an invoice *type* |
| **Proforma vs issued** | **lifecycle status** (`draft` → `proforma` → `issued` → `sent` → `paid/partial` → `cancelled`) | a category |

So the "First Invoice" is `invoice_type=rental, billing_role=first` — the composition engine, keyed on `billing_role` + axes, picks the first-payment line set. No type explosion.

## The Invoice aggregate (container)

Extends `financial.domain.Invoice` (`invoice.go`). New/confirmed fields:

| Field | Purpose | Today |
|---|---|---|
| `invoice_type` | category (above) | exists (add `vendor` when AP lands) |
| `billing_role` | composition selector | **new** |
| `status` / lifecycle | proforma↔issued mutability | partial (`draft` guard only) |
| `lease_id`, `property_id`, `period_start`, `period_end`, `sequence_no` | which lease/period this bills | columns exist; **domain doesn't map period** |
| `lease_type` (+ rent-band context, snapshotted) | drives which rules applied | **new** |
| `client_id/name/email/phone` | the party (renter/business) | exists |
| `currency`, `due_date` | from cadence + country | exists |
| `items []InvoiceItem` | the composed line set | exists (needs enrichment, below) |
| `subtotal, tax_total, discount_total, total, paid_amount, outstanding` | amounts | exist (discount is a single aggregate — see line items) |
| `rule_set_snapshot` | frozen provenance (see below) | only free `metadata` today |
| `country`, `amount_in_words` | render-time formatting, frozen | **new** (port from documents helpers) |
| **idempotency key** `(lease_id, billing_role, period_start)` unique | one invoice per lease-period-role; redelivery/re-gen safe | **new** (natural key — *not* `rent_payment_id`; see Settlement & idempotency) |

## The line item (`InvoiceItem`) — the real carrier of flexibility

Today it's `{description, quantity, unit_price, tax}` with `ItemType` hardcoded `"general"`. Enrich it to carry *what the rule produced and why*:

| Field | Purpose |
|---|---|
| `code` | stable fee code (`agency_fee`, `registration_fee`, `security_deposit`, `rent`…) — keys icons, commission, tax, allocation priority |
| `kind` | `rent` \| `deposit` \| `prepaid_rent` \| `fee` \| `discount` \| `penalty` \| `credit` \| `tax` \| `commission` (port from rental `LineItem.Kind`) |
| `label` (frozen) | snapshotted, tenant-locale (invariant #2) |
| `quantity` + `params` | e.g. stamp_duty `{pages, copies}` for `fixed_per_unit` |
| `unit_price` (Money) | XOF exp 0 via `NewMoney` |
| **calc provenance** `calc_kind, base, rate_bp, multiplier, resolved_from` | how the amount was computed + which layer it came from (audit + per-line override, Gap 10) |
| flags `taxable, commission_eligible, refundable, applies_first_period` | drive tax base, commission, refunds |
| `tax_rate, tax_amount` | per-line tax |
| `display_order` | rule-defined ordering (rent 100, recurring 200s, onboarding 300s, deposit 500, penalty 700+) |
| `amount` (Money) | line total |

Discounts, credits, and penalties become **line items with a `kind`** (negative for discount/credit) — not aggregate scalars — so they're visible, targeted, and auditable.

## Rule-set snapshot (invariants #1/#2)

Every **issued** invoice freezes the resolved rule set so later edits to catalogs/packs don't mutate history:
- resolved **pack id + version**, resolved **policy versions** (composition, commission, allocation), resolved **locale** + **label snapshot**, **currency at issue**, and **per-line calc provenance** (kind/base/rate/`resolved_from` layer).
- **Proformas are regenerable** (mutable, no ledger, `superseded_by`); **invoices are immutable** once issued. Same container, different lifecycle rules.

## The composition / assembly engine

One contract, all axes:

```
Assemble(ctx, AssemblyInput) → Invoice
  AssemblyInput = { lease/plan, billing_role, period, country_pack(+version), operator_inputs, overrides }
  1. resolve composition   — which fee codes + deposit/prepaid, via applies_when(billing_role, lease_type, rent_band)
  2. feecalc per line       — amount = f(calc_kind, base, rate_bp/qty)   [the engine 05 designs; unbuilt]
  3. tax                    — per-line taxable → tax lines (country baseline → tenant → txn)
  4. discounts / operator   — negative line items (v9)
  5. order + total          — display_order; subtotal/tax/discount/total
  6. freeze snapshot        — labels, provenance, pack version, currency, amount-in-words
```

Same pipeline for a **first residential CIV** invoice (deposit+prepaid+agency/registration fees), a **recurring commercial** invoice (rent + recurring fees + commission line), or a **renewal** invoice (renewal composition) — only the inputs differ. That is the "handled consistently" guarantee.

## Settlement & idempotency (multi-installment)

**An invoice can be paid in multiple installments** — one invoice ← many payments ← many allocations. This is precisely why settlement lives in **`payment_allocations`** (append-only), never on the invoice or on the single `financial.payments.invoice_id` FK (1 payment → 1 invoice — cannot express partial or multi-installment):

- Each received payment creates one or more **allocations** to invoice(s)/periods. A single payment can also span **multiple invoices** (settle arrears + current) — allocations model that too.
- `invoice.paid_amount = SUM(allocations for that invoice)` (recomputed in app — the rent_payments trigger was retired); `outstanding = total − paid`; status `partial` until `paid`.
- **Overpayment** (payment > outstanding) → the excess allocates to **credit balance** (policy apply-to-next / hold) — never a negative outstanding.
- So multi-installment, partial, and multi-invoice settlement are all native to the allocation model, with **no per-payment columns on the invoice**.

**Idempotency & legacy linkage — why not `rent_payment_id (unique)`:**

- **Go-forward:** the invoice is generated from the lease plan, so idempotency is the natural key **`(lease_id, billing_role, period_start)`** — no legacy artifact on the core model.
- **Legacy backfill (`04`):** the obligation→source relationship is **many `rent_payments` rows : one invoice** — installment rows and the **101 multi-row `(lease,due_date)` periods** the spike found. A unique `rent_payment_id` column would **mis-grain**, fragmenting one obligation into several invoices. Instead: backfill **one invoice per `(lease, period)`**, aggregating multi-rows, and record provenance in a **link table `financial.invoice_source_rent_payments (invoice_id, rent_payment_id)`** (many:1). The backfill's idempotency key is the same `(lease, period)`.

## Reuse vs build

**Reuse (shipped — do not rebuild):** the 4-layer `FeeCatalogResolver` + `LeaseSettingsResolver` wired to `PostgresCountryPackReader`; `CatalogFee` + CIV L1 seed; `Money`/ISO-4217 exponent (`value_objects.go`); `FormatDateForCountry` (`date_format.go`); `numberToWordsFR`; `CountryTaxConfig`; cadence/due-day/grace (`PaymentProfileSnapshot`); `OverpaymentPolicy`/`credit_balance`; ledger projection + `OutstandingAmount`.

**Build:** `internal/shared/feecalc` (pure engine, `05` — does not exist; fees are stubbed to `0` today); `applies_when` predicate eval; the composition resolver (`first_payment` / `renewal`); extended `CatalogFee` calc-kinds + `base`; the enriched `InvoiceItem` (Kind/Code/provenance/flags/order); the `rule_set_snapshot`; the country + amount-in-words port onto `financial.Invoice`; `payment_allocations` (Phase 0 settlement).

## Phase 0 scope

**Build now** (the flexible foundation):
1. **Schema + domain**: `billing_role`, period fields, `lease_type`, `country`, `amount_in_words` on `financial.invoices` + unique `(lease_id, billing_role, period_start)`; enrich `invoice_items` with `code, kind, calc_kind, base, rate_bp, flags, display_order`; a `rule_set_snapshot` (jsonb) column; `financial.invoice_source_rent_payments` link table (legacy provenance, many:1).
2. **Assembly contract** + a first `feecalc` slice covering the **two shipped calc kinds** (`fixed`, `percent_of_monthly_rent`) so first-payment + recurring compositions produce **real amounts** (un-stub the `0` fees) via the existing resolvers.
3. **`payment_allocations`** table + credit-balance foundation (§3 of `05`).
4. Tests (test-first) + KCRA end-to-end.

**Deferred (v9 — the model already accommodates them; no reshape needed):** discount lines, `operator_parameters`/stamp_duty qty, `alternative_of` track choice, commission tiers + `payer` lines, renewal composition, calc kinds beyond the two shipped, invoice/proforma numbering schemes, country-pack version pinning. Each is a new `calc_kind`, `kind`, predicate, or snapshot field — additive.

## Open questions

- **`feecalc` build scope in Phase 0** — just the 2 shipped kinds (un-stub fees), or more? (Recommend: 2 kinds now; grow with the composition rules.)
- **Where `rule_set_snapshot` lives** — one jsonb blob vs normalized columns (blob is simpler + matches "frozen provenance"; recommend blob + a few indexed columns).
- **CIV VAT (18%)** is an unmet gap (`00` L615) — single-rate tax model today; when does CIV tax land?
- **Carrier during transition** — new leases are invoice-first (`05`); old leases stay on `rent_payments` until backfilled. The model + `feecalc` are carrier-independent, so this doesn't reshape the design.

## Grounding

Rules: `docs/proposals/customizations/01-framework-proposal.md` (catalog, calc kinds, bases, compositions, commission, discounts, numbering, allocation, credits, snapshot invariants), `05-fee-calculation-engine.md` (the `feecalc` engine + Impact A/B), `03` (CIV matrix, gaps), `04-agency-settings-ux.md`, `00-inventory-current-state.md`. Code: `financial/domain/invoice.go` + `20250828120006_financial_tables.sql`; `rental/domain/rent_payment.go:65-83` (LineItem/Kind); `rental/.../lease_settings_resolver.go:269` (`BuildFirstPaymentLineItems`, fees stubbed `:302-312`); `tenant/.../fee_catalog_resolver.go`, `lease_defaults.go:82` (`CatalogFee`); `value_objects.go:409,444` (exponent); `shared/domain/date_format.go`; `documents/.../lease_receipt_assembler.go:637` (`numberToWordsFR`); `tax/domain/country_config.go` (no CI entry). `internal/shared/feecalc` — absent.
