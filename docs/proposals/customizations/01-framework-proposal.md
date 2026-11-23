# Agency Customizations — Framework Proposal

**Status:** Shipped (core substrate; ongoing extensions per Revision History) — code-verified 2026-08-08 (see docs/BACKLOG.md §C).
**Author:** Platform engineering
**Builds on:** `00-inventory-current-state.md`
**Date:** 2026-06-18

> **v8 note (2026-07-03):** This revision sharpens the framework's operator-facing contract. Two shifts:
>
> 1. **Country context is transparent to the tenant.** Country packs are engineering plumbing — the tenant never sees, thinks about, or interacts with them. They fill in what their operations need; the *framework* is responsible for adapting the surface (fields present, labels, validation, defaults) to match the country. Elevated to a first-class goal + foundational invariant.
> 2. **Country packs shape the UI, not just seed the data.** The address form for a Ghanaian agency shouldn't have a `municipality`/`cadastre`/`parcel` optional set carried over from the Ivorian pack; it should show GhanaPostGPS digital-address input, with matching validation. Property tax ID, business registration ID, phone country code, currency display — all vary by country. Made explicit in §"Country packs shape the UI"; concrete implementation details deferred to `02-country-adaptive-forms.md`.
>
> These are refinements, not architecture changes — the 4-layer model is unchanged. What changed is *why*.

> **v9 note (2026-07-25):** A real Ivorian agency's operational rules (facture proforma / premier paiement, pas-de-porte, renouvellement bail professionnel) plus two composition-matrix screenshots (first invoice + renewal, cross-tabulated by lease type × residential rent-band track) plus a round of clarifying answers were applied as validation input against v8. See [`03-civ-agency-validation.md`](./03-civ-agency-validation.md) for the rule-by-rule walkthrough. **Eight gaps surfaced that need to land in v9** before the composition resolver ships to production:
>
> 1. **Operator selects between alternative compositions** — first-match-wins doesn't model the CIV "légalisation OR enregistrement" choice for low-rent residential. Add `alternative_of` grouping + persisted per-lease `first_payment_composition_choice`.
> 2. **Stamp-duty parameterization at generation time** — the "operator pre-multiplies pages × copies" workaround loses audit fidelity and doesn't generalize. Add `operator_parameters` + `quantity_expression` (bounded to multiplication of declared parameters only).
> 3. **`operator_input` calculation kind** — pas-de-porte amount is negotiated, not calculated. Same for `recurring_fees`. Extend the calculation-kind enum from four values to six: `{fixed, percent_of_base, rent_multiplier, fixed_per_unit, operator_input, derived_from_composition}` (`derived_from_composition` for `security_deposit`/`prepaid_rent`).
> 4. **Discretionary commission rates with fixed option set** — commission on pas-de-porte is `{10 %, 5 %, 0}` picked per lease, not tiered policy. Extend `commission_eligible` from bool to `bool | {discretionary: {options_bp, default_bp, reason_required}}`.
> 5. **Discount lines as first-class primitives on the proforma** — the CIV agency explicitly wants "remise sur pas de porte / sur honoraires / sur caution / caution waived" as visible negative lines, not post-generation operator overrides. Add `discount_lines_allowed` on composition rules + `@deposit` sentinel target (subsumes what would otherwise be per-lease `deposit_months_override`). Agency Answer 2 confirms single owner-approval policy — a blanket `max_percent: 100` is correct, no per-discount-level differentiation needed.
> 6. **Proforma vs invoice — separate artifact lifecycles. Ship in v9 alongside the composition resolver.** Agency confirmed the proforma is sent PRIOR to the first invoice and must be first-class in CIV — every composition-resolver output (operator inputs, discount picks, alternative selections) targets the proforma. Foundational invariant #1 gets an explicit carve-out excluding proformas from "documents immutable"; add §"Proforma vs invoice — separate artifact lifecycles".
> 7. **Renewal composition varies by first-payment track choice** — a residential<500k Légalisation lease renews with proportional registration only; the same lease type on the Enregistrement track renews with fixed registration + stamp. Extend the `applies_when` predicate vocabulary with `first_payment_composition_choice` (leverages Gap 1's persisted field).
> 8. **Per-composition-rule fee calculation override** — the composition rule's `fee_codes` entries accept either bare strings (use code's default calculation) or structured objects with per-usage `kind`/`amount`/`rate_bp` overrides. Enables `frais d'enregistrement` to render as either the proportional (2.5%) or fixed (25 000 F) calculation depending on composition context, folded under a single `registration_fee` code without splitting into `registration_fee_fixed`.
>
> **Data corrections + new codes on the shipped worked example (v6 CI pack):** `renewal_fee.commission_eligible` false → true (honoraires are agency revenue); `renewal_fee.applies_when` narrowed per Answer 7 (CIV default: NOT collected for residential<500k regardless of track; agencies who collect it override at L2); `key_money.commission_eligible` false → discretionary; `key_money.default_kind` fixed → operator_input; `key_money.applicability` extended to `renewal_payment` per Answer 3 (key money IS due at renewal for commercial — the earlier text-rule "payé une seule fois" refers to per-contract-term, and each renewal is a new term). Three new codes surfaced by the composition matrix — `application_fee` (`frais de dossiers`, first-invoice all columns, amount L2 per Answer 6), `recurring_fees` (Answer 5 rename of `charges locatives`, recurring monthly, auto-attached by invoice factory to every monthly cycle including cycle #1), plus explicit catalog entries for `security_deposit` and `prepaid_rent` so they render as visible lines. Also collapse the aspirational `business`/`industrial` lease-type enum values to `commercial` to match the actually-shipped UI enum (`residential | commercial`).
>
> **No `prepay_recurring` composition-rule primitive** — earlier proposal dropped after Answer 5 clarified `recurring_fees` is a normal recurring monthly code; the invoice factory auto-attaches recurring codes to every monthly invoice, and the first invoice naturally coincides with cycle #1. No composition-rule enumeration of recurring codes needed.
>
> These are additions to the framework's primitive vocabulary, not architecture changes — the 4-layer model, country-pack shape, and resolution-order semantics are unchanged. What changed is the depth of each primitive.

## Revision History

| Date | Change |
|---|---|
| 2026-06-18 | Initial draft. Establishes 4-layer resolution as the canonical pattern + addresses first-payment / custom-charges / documents / commissions / locales explicitly. |
| 2026-06-18 | v1 review: resolved all 7 open questions into decisions. Added §"Charge catalog taxonomy" (system vs custom, categories, frequency, translations). Reworked the commissions section as a rules-based model handling corner cases (per-category rates, caps/floors, accrual vs cash basis, first-period waiver, partial payments, manual per-period adjustments). Added §"Country pack versioning" — L1 changes don't retroactively touch existing leases; new versions apply to future leases only. |
| 2026-06-18 | v2 review: promoted tiered commission from "deferred" to "in scope" — model now handles per-category tiers + per-lease-type variants (residential vs commercial) + tier scope (per_period / annual / lifetime). Promoted approval workflow from "out of scope" to "in scope" — generalized as `tenant.approval_policies` + `tenant.pending_approvals` covering commission adjustments, lease terminations, expense overrides, refunds, rate changes — surfaces in a single approvals queue on the agency owner dashboard. Added §"Logical groupings of configurations" — orthogonal business-domain organization (Financial / Legal & Regulatory / Operations / Identity & Access / Branding & Communication / Approvals) layered on top of the L0-L3 technical model; drives Settings UI navigation, permission scoping, audit filtering. |
| 2026-06-18 | v3 review: consolidated 3 per-document numbering schema tables into a single `tenant.numbering_schemes` table keyed by `document_type` — extensible to receipt / disbursement / contract / any future document type without schema churn. Added §"Settings UI mockups" with ASCII layouts of the 6 group tabs + drill-downs (fee catalog, commission rules with tier editor, approval queue, numbering schemes). Added §"Enforcement — how settings actually reach entity creation" — factory pattern with resolver injection at the service-construction layer; lint check to fail any module that bypasses; audit-trail invariant that ties every persisted entity to a resolver invocation. |
| 2026-06-18 | v5 review (incorporating external proposal feedback): added §"Foundational invariants" — `editable / immutable / append-only` triad (policies editable; documents immutable; ledgers append-only) + locale-and-label snapshot at generation time. Extended §"Non-goals" — calculation methods bounded to `fixed` / `percent_of_base` / `rent_multiplier`; no custom formula DSL. Added `payer` field on commission rules — `owner` / `renter` / `shared` (with split fractions); answers "who pays the leasing commission" per-engagement. Added §"Payment allocation policy" — when a payment doesn't equal an invoice total (partial, overpayment, multi-invoice), allocation order resolves through the 4 layers (FIFO / by-category-priority / operator-directed). Added §"Renter credits and overpayments" — overpayments materialize as `credit_balance` entries; consumption policy is per-tenant. Added §"Operator overrides — runtime adjustments with audit" — distinct from L3 config overrides; an operator edits a *generated* invoice line at runtime, supplies a required reason, captured in `financial.operator_overrides` with (original, new, reason, user, timestamp). Extended audit-trail invariant — every framework-tracked document also captures `rendered_locale` + `label_snapshot` so future locale additions or label changes can't retroactively alter old documents. Added "Minimum event set" table inside §"Enforcement" — the 12 events the factory layer is contractually required to emit, the audit-trail invariant verifies presence. |
| 2026-06-18 | v7 review (agency rule definition + existing-UI mapping + Phase-2 alignment): added `miscellaneous` category as catch-all. Added §"How agencies define their own rules" — extends the existing `CatalogFee` Go struct and the `FeeCatalogEditor.vue` UI rather than introducing new surface; default values let simple cases stay simple (most catalog entries don't need a predicate; the builder is collapsed by default). Added §"Mapping to the existing Accounting Settings page" — anchors each part of the existing `AccountingSettings.vue` page to its framework equivalent; spells out the comma-separated `fee_codes` → predicate-driven `first_payment_composition` migration path (data-preserving — flat list becomes a single unconditional rule); page lands in the Financial logical-group tab. Added §"Payment Method Catalog Phase 2 alignment" — explicit cross-reference; Phase 2's sentinel-UUID pattern is L0; tenant-specific row is L2; `regions` field becomes the L1 hook; Phase 4 Settings UI slots into the Financial group. Renumbered phases were not needed — Phase 2 already covers the payment-method catalog work as the canonical convention. |
| 2026-07-03 | v8 revision — tenant transparency principle promoted to a first-class contract. Added goal G7: "Country context is transparent to the tenant". Added foundational invariant #4: "Country packs shape the UI, not just seed the data" — modules render forms by iterating over the country pack's `ui_schema`, never hardcoding fields. Added §"Country packs shape the UI" to the country-pack section, with worked examples (address form + property tax identifier + business registration + phone/currency display across CI / GH / SN / FR). Concrete implementation details deferred to a new companion doc `02-country-adaptive-forms.md`. Small non-goal added: no visual layout DSL — schema declares fields + validation, not pixel layout. Updated §"Mapping to the existing Accounting Settings page" to reflect PR-5 (label-only fee entry) as the first concrete example of the transparency principle in shipped code. |
| 2026-07-03 | v8 correctness pass. Country name standardized to **Côte d'Ivoire** throughout (not "Ivory Coast"). Pack ID convention aligned: country packs use the bare slug (`cote_d_ivoire`, `france`, `ghana`, `senegal`); only regional/fallback packs keep `_default` (`west_africa_default`, `north_america_default`). Existing shipped `ivory_coast` + `france_default` DB rows flagged for rename migrations at Phase M2. Ivorian address-form worked example updated to reflect: `street` is optional; new `landmark` field replaces the required-street pattern; no property tax ID on the property form (CI's NCC lives on the owner-attached `tax.property_tax_accounts` entity, already modeled). Business registration for CI simplified to RCCM only (the Compte Contribuable / NCC is a tax ID, not a business registration). All these corrections were pushed down into `02-country-adaptive-forms.md` where the concrete per-country tables live. |
| 2026-06-18 | v6 review (correctness pass + agency rule incorporation): **Corrections** — `tenant.settings` is a JSONB column on `tenant.organizations` (not a table); `TenantSettings` struct lives at `internal/modules/tenant/domain/tenant.go`. Country pack `id` is UUID `gen_random_uuid()`; added `code` TEXT column for human-readable pack identifier (same `code` across versions; distinct UUID per version). Numbering schemes — acknowledge existing `tenant.lease_numbering_schemes` + `tenant.lease_sequence_counters` + `tenant.organizations.lease_numbering_confirmed` BOOLEAN; use `replaced_at IS NULL` versioning idiom (not `is_active`); preserve existing token vocabulary `{PREFIX}, {YYYY}, {YY}, {MM}, {DD}, {SEQ}, {SEQ:N}, {PROP}, {UNIT}, {RAND}`. Added `display_order INT` field to fee catalog entries and invoice line items (snapshot rule applies). Added one-line gloss "rate_bp = basis points, 100 bp = 1%". §"Renter credits and overpayments" rewritten — existing implementation acknowledged (`rentalDomain.OverpaymentPolicy` enum, `Lease.HoldCredit/DrainCredit` methods, `rental.leases.credit_balance` JSONB column); framework contribution narrowed to (a) adding tenant default policy + (b) consumption rules. No new tables. **Extensions for agency rules** — added `applies_when` predicate vocabulary on fee codes + composition entries (closed: `lease_type`, `monthly_rent_lt/gte/between`, `any_of`, `all_of`, `not`). Extended calculation kinds: `percent_of_base` now carries a named `base` field, closed enum: `monthly_rent`, `monthly_rent_times_lease_months`, `invoice_total`, `outstanding_balance`, `paid_amount_this_period`. Added `renewal_payment_composition` parallel to `first_payment_composition` in country packs; new `LeaseRenewed` event triggers the renewal-invoice factory path. Added `key_money` + `registration_fee` + `renewal_fee` + `stamp_duty` + `legalization_fee` as system codes in the CI pack with their respective `applies_when` predicates and base expressions. Stamp-duty multi-quantity (`pages × copies`) handled by operator pre-multiplying at attachment time. |
| 2026-07-25 | v9 gap-list from real-agency validation (see [`03-civ-agency-validation.md`](./03-civ-agency-validation.md) for the full walkthrough). Six primitive-level gaps queued for v9: (1) `alternative_of` composition grouping + persisted `first_payment_composition_choice` on leases, (2) `operator_parameters` + `quantity_expression` on fee codes (bounded to parameter multiplication only, staying inside the no-formula-DSL non-goal), (3) `operator_input` as a fifth calculation kind, (4) `commission_eligible` extended from bool to `bool \| {discretionary: {options_bp, default_bp, reason_required}}`, (5) `discount_lines_allowed` on composition rules + `@deposit` sentinel target, (6) proforma-vs-invoice artifact-lifecycle split with foundational invariant #1 carve-out. Also five data corrections on the shipped worked example: `renewal_fee.commission_eligible` false → true, `key_money.commission_eligible` false → discretionary, `key_money.default_kind` fixed → operator_input, new `registration_fee_fixed` code for low-rent residential, and the aspirational `business`/`industrial` lease-type enum values collapsed to `commercial` to match the shipped frontend UI. Two open questions bubbled up to the agency: copies convention (always 3?) + discount-on-caution-vs-waive-caution audit-tier distinction. |
| 2026-07-25 | v9 gap-list extended after agency shared two composition-matrix screenshots (first invoice + renewal, cross-tabulated by lease type × residential rent-band track). Two additional primitive gaps queued: **Gap 8** — `first_payment_composition_choice` becomes a valid predicate key on `renewal_payment_composition` rules so the renewal for a residential<500k lease can differ based on the operator's original Légalisation vs Enregistrement track choice; **Gap 8 (part 2)** — `prepay_recurring: [{code, months}]` field on composition rules to generalize the "prepay a recurring line at first invoice" pattern beyond rent (surfaces `charges_locatives` prepay). Four new system codes added to the CI pack worked example: `registration_fee_fixed` (25 000 XOF flat, low-rent-residential Enregistrement track only), `application_fee` (`frais de dossiers`, one-off first-invoice all columns), `charges_locatives` (recurring monthly, prepay-once on first invoice, `operator_input` amount), plus explicit catalog entries for `security_deposit` and `prepaid_rent` (with new `derived_from_composition` calculation kind) so they render as visible invoice lines instead of only as composition-rule inputs. One additional open question (Gap 9) — the renewal matrix marks pas-de-porte for professional leases, contradicting the text-rule "payé une seule fois au début"; kicked back to the agency. |
| 2026-07-25 | v9 round-2 clarifications from the agency applied. **Gap 9 dissolved** — key money at renewal is not a contradiction; the text-rule "once at the start" refers to per-contract-term. `key_money.applicability` extends to `renewal_payment`. **Gap 10 added** — per-composition-rule fee calculation override (`fee_codes` entries accept structured objects with `kind`/`amount`/`rate_bp` overrides), folding `registration_fee_fixed` back under a single `registration_fee` code. **`charges_locatives` → `recurring_fees`** rename with mechanism simplification: recurring codes are auto-attached by the invoice factory to every monthly cycle, so no `prepay_recurring` composition-rule primitive is needed (drops the primitive proposed in the previous round-1 pass). **Gap 6 (proforma vs invoice) elevated from deferred to ship-in-v9** — agency confirmed the proforma is sent PRIOR to first invoice; every composition-resolver output targets the proforma; must ship together. **CIV L1 `renewal_fee.applies_when` narrowed** to exclude residential<500k (both tracks) per Answer 7; agency L2 override includes it for agencies that collect. **`application_fee` amount is L2** per Answer 6 (varies per agency, not per lease-type). All seven open questions answered — reproduced verbatim as an authoritative "Answers from the agency" section in [`03-civ-agency-validation.md`](./03-civ-agency-validation.md). |
| 2026-07-25 | New companion doc [`04-agency-settings-ux.md`](./04-agency-settings-ux.md) — UX design for exposing the accumulated primitive complexity to agencies without proportional operator burden. Introduces a four-layer knob-classification model that stratifies every framework primitive by *where* it gets set (country pack / agency settings / per-lease / per-proforma), pushing most knobs off the settings page into contextual editing at the moment of use. Preview-driven editing + diff-from-default visualization + Advanced tab for invariant-approval knobs. **`01-framework-proposal.md` §"Settings UI mockups" is now superseded by that companion doc** — the older mockups predated the v9 primitive additions and the growing-complexity pressure. Left in place for historical context; new UI work references `04-agency-settings-ux.md`. |
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Draft v1"). Evidence: `shared/customizations/resolver.go` `Resolve[T]`; `TenantSettings.LeaseDefaults`/`FeeCatalog`; RegulatoryProfile seed migrations. Tracked in docs/BACKLOG.md §C. |
| 2026-08-16 | **Payment methods folded into the resolver (Option 2).** Rewrote §"Payment Method Catalog Phase 2 alignment" — Phase 2 now resolves payment methods via `ConfigResolver[T]` (a `PaymentMethodResolver` mirroring `FeeCatalogResolver`; L0 platform default → L1 country pack `config.payment_methods` → L2 tenant `settings.payment_methods`, merge-by-code + `enabled` flag), **superseding the standalone `financial.payment_methods` table** in the payments README. The per-method `regions:` field is retired (region-specificity moves into the country pack). `GET /payments/methods` shape unchanged. Refined the dimensions-table row accordingly. |
| 2026-08-16 | **`lead_time_days` added as a resolver-backed payment-profile knob** (invoice-first IF-5a rolling generator — how many days before a period's due date the next recurring invoice is issued). Added to the governance/contract table (L0 default 14 → L1 country pack → L2 tenant → L3 lease, same nil-cascade as `grace_days`) and the country-pack `payment_profile` example. Shipped at the resolver level: `PaymentProfile.LeadTimeDays` (`*int`, `DefaultLeadTimeDays=14`, `EffectiveLeadTimeDays`, bounds validation), merged in `LeaseSettingsResolver` + `tenant.PaymentProfileSnapshot` + `SnapshotToPaymentProfile`. Remaining: tenant-settings HTTP field so agencies edit it via the Financial settings page. |
| 2026-11-14 | §"Approval workflow framework": the `tenant.approval_policies` table is **superseded** by registry knobs in the `approvals` config group (`approvals.<action>.*`, resolved L0→L2, no L3), first shipped for proforma lease terms. The `pending_approvals` queue is deferred until a second consumer; until then each consumer holds its own approval state and surfaces it in My Work. See [`create-lease-ux-consolidation.md`](../agency/leases/create-lease-ux-consolidation.md) §6. |

## Why this exists

The inventory (00-) catalogued what exists today: a partial 3-layer merge pattern (`LeaseSettingsResolver`), a rich `settings` JSONB column on `tenant.organizations` (deserialized into the `TenantSettings` struct at `internal/modules/tenant/domain/tenant.go:115`), per-tenant role + document template CRUD, an underused `RegulatoryProfile` table, Ivorian defaults baked into many domain types, and several already-designed-but-unshipped proposals.

> **Terminology note.** Throughout this document, references to "`tenant.settings`" mean the **`settings` JSONB column on the `tenant.organizations` table** — *not* a separate `tenant.settings` table. The Go-side type is `TenantSettings`. There is no `tenant.settings` table and the framework does not add one; all per-tenant configuration introduced here extends fields on the `TenantSettings` struct.

This document proposes the **uniform framework** that ties those into a single mental model. The motivating constraint from review: **agencies must self-serve their customizations without the platform admin becoming a maintenance bottleneck**. Adding a new fee code, changing first-payment composition, or hosting a Ghanaian agency cannot require a code release.

## Goals

1. **One mental model** for all per-tenant customization, applied uniformly. Today the pattern exists for `payment_profile` but not for fee catalogs, payment methods, role permissions, document templates, or commission rules — even though each has its own ad-hoc override mechanism. Unify them.
2. **Self-service governance** — agencies own L2 + L3 entirely (tenant settings + entity overrides). Platform admin owns L0 + L1 (code defaults + country packs) and treats those as low-churn.
3. **Country packs as the lever** for "Ghana first-payment looks different from Côte d'Ivoire first-payment". Populating `RegulatoryProfile.Config` with concrete defaults eliminates the per-tenant-at-creation manual override burden.
4. **Data-driven rendering** for auto-generated documents (invoices, receipts, statements). New fee codes appear in PDFs automatically; templates iterate over the lease's actual charges, not hardcoded categories.
5. **First-class commission base configuration** — "commission on rent only" vs "rent + charges" vs custom rules per fee code. Penalties handled the same way (a charge code with its own commission-eligibility flag).
6. **Single-language tenants are first class.** A French-only agency never sees an English string they didn't ask for; an English-only agency never sees French. Platform strings fall back to en when an agency's primary translation is missing; agency-defined content has no fallback (it's the agency's call whether to translate their own fee codes).
7. **Country context is transparent to the tenant.** The tenant never sees, thinks about, or interacts with country packs. They fill in what their operations need — addresses in the format their country actually uses, tax IDs with their country's label, phone numbers with the right country code prefix pre-filled — and the framework is responsible for adapting the surface (which fields exist, how they're labeled, how they're validated, what defaults show up). Country packs are engineering plumbing; the operator vocabulary stays in the operator's world. See §"Country packs shape the UI, not just seed the data" and the companion doc `02-country-adaptive-forms.md` for the concrete surface-adaptation contract.

## Non-goals

- **Multi-currency per lease.** Single currency per tenant continues; lease currency is inherited. The `Money` value object already supports multi-currency at the type level, so this isn't blocked by the framework — just not in scope.
- **Currency conversion / FX rates.** Same as above. Out of scope.
- **Country-pack-as-a-product.** Agencies don't browse a country-pack marketplace; the platform admin populates packs based on operational need. If we ever want agency-visible country selection at signup, that's a future layer.
- **Visual UI / Settings pages** as a primary deliverable. The framework backs the UI; specific pages are tracked as separate proposals (most already exist — e.g. payment-method-catalog Phase 4 Settings UI).
- **Permission system overhaul.** Roles already work per §2.7 of the inventory. The framework defers to that and just makes sure the resolver mechanism is consistent.
- **Custom formula DSL on charges or commissions.** Calculation methods are bounded to three forms (see §"Charge catalog taxonomy"): `fixed`, `percent_of_base` (where base is `monthly_rent`, `invoice_total`, or `outstanding_balance`), and `rent_multiplier`. Anything like `(monthly_rent * 2) + tax_rate * 15%` is explicitly out of scope. The reasoning: a configuration-language DSL becomes its own programming language with its own bugs, security review, sandbox, and debugger; agencies who need that complexity should escalate as a feature request rather than self-serve a Turing-complete expression.
- **Visual layout DSL in country packs.** The `ui_schema` inside a country pack (see §"Country packs shape the UI") declares **what** to collect (fields), **how** to validate it, and **how to label it** per locale. It does NOT describe pixel layout, section grouping, or conditional field visibility beyond the closed-vocabulary predicate language already used for `applies_when`. Layout is the module's job; the schema is a contract. Same reasoning as the formula-DSL non-goal — a layout language is another programming language we don't want to own.

## Foundational invariants

Three contracts hold across every customizable surface. Stating them up front sets reader expectations and gives the rest of the document — including the resolution layers, factories, and audit trail — something concrete to point back to.

### 1. Policies editable. Documents immutable. Ledgers append-only.

| Class | Examples | Contract |
|---|---|---|
| **Policy** (config) | Country pack, tenant settings, fee catalog, commission rules, numbering scheme, approval policy, payment allocation policy | Editable at any time. Edits trigger versioning + audit. Old policy versions remain queryable. |
| **Document** (rendered artifact) | Invoice, receipt, statement, disbursement note, signed lease PDF | **Never recalculated** after generation. Stored as a snapshot of (resolved values, rendered locale, label translations, currency, policy versions consulted). If policy changes later, the existing document does not change. |
| **Ledger** (accounting record) | Renter ledger, owner ledger, agency revenue, disbursement ledger | **Append-only.** Corrections are new entries (reversal + replacement), never `UPDATE` or `DELETE`. Every entry traces back to a document. |

This triad is the financial-domain echo of the resolution model: L0-L3 is where the *policy* lives; documents and ledgers are the *consequences* of resolved policy at a moment in time, and they don't move once written.

A common bug is treating these classes uniformly — e.g. "regenerate the statement" when a fee changes. The correct shape is: edit the policy → issue a new document (with a reason → operator override or commission adjustment) → ledger absorbs the delta as a new entry. The old document and the old ledger entries remain.

### 2. Documents snapshot their rendering context

When a document is generated, the framework captures:

- **Resolved values** — every line item's amount, currency, kind
- **Rendered locale** — the language the document was generated in (e.g. `fr`, `en`)
- **Label snapshot** — the translated label for each line item code, at generation time (e.g. `"agency_fee" → "Frais d'agence"`)
- **Policy versions consulted** — country pack version, fee catalog version, commission rules version, numbering scheme version
- **Generation timestamp + actor**

This means: if next year a tenant adds German, or the platform retranslates "Frais d'agence" to "Frais d'agence immobilière", existing invoices keep rendering with the original French label they shipped with. PDF re-rendering from the stored snapshot is byte-stable (subject to template + brand changes — see below).

Brand surfaces (logo, letterhead, color) are *not* snapshotted by default — agency rebrand changes apply to historical document re-renders. If an agency needs brand stability for legal documents, they can opt-in per document type.

### 3. The resolver is the single funnel for policy lookup

There's exactly one path from "I want to know X for this tenant/lease/period" to a resolved value: through the `ConfigResolver[T]`. Modules don't read the `tenant.organizations.settings` JSONB column directly; they don't call `regulatory_profile.config.defaults.fee_catalog` directly; they don't fall back to "the L0 default if the tenant's value is missing" with their own logic. The resolver is the contract. This is enforced by §"Enforcement" — factory pattern + lint + audit-trail invariant.

The corollary: when adding a new customizable knob, the only code changes are (a) adding a row to the contract table at the top of §"The architectural principle: 4-layer resolution", and (b) adding the resolver call inside the relevant factory. No module shortcut needed.

### 4. Country packs shape the UI, not just seed the data

A country pack is not just "the values a new agency inherits" — it's also **the description of the surface the operator sees**. Two agencies operating in different countries look at the same platform module (property creation, tenant onboarding, invoice generation) and see **different forms** because their country packs describe different fields:

- An Ivorian property form asks for `commune`, `lot`, `îlot`, `parcelle` (cadastral scheme).
- A Ghanaian property form asks for a **GhanaPostGPS digital address** and a region-district-locality triple.
- A French property form asks for a `numéro fiscal` (13 digits) for the property tax identifier.
- A US property form asks for `street`, `city`, `state` (2-letter), `zip` (5+4 digits) plus `APN` (Assessor's Parcel Number, format varies by county).

None of these differences require the operator to know the word "country pack", "L1", or "regulatory profile". They just fill in what makes sense in their world. The framework's contract is:

- **Every module that renders a form asks the resolver for the field schema.** No hardcoded field lists in module code.
- **The country pack owns the schema.** Fields, input types, per-locale labels, validation rules, hints, formatting.
- **The tenant can override individual field defaults (L2)** — e.g. set a default business-registration-ID prefix — but they cannot add, remove, or rename fields. That's the platform admin's job (via the country pack).
- **When a country's rules change, the platform admin ships a new pack version** (per §"Country pack versioning"). Existing entities are pinned to the version they were created against; new entities pick up the new schema.

Concrete contract: §"Country packs shape the UI, not just seed the data" (below). Field-level worked examples across CI / GH / SN / FR / US: `02-country-adaptive-forms.md`.

**PR-5 (label-only fee entry) is the first shipped example.** The operator types a fee name in their language; the framework generates the internal `code`, wires it into the resolver, and never surfaces the identifier back to the operator. That's the transparency invariant applied to fee creation. Country-adaptive forms extend the same principle to address, tax ID, business registration, phone, currency display, and every other jurisdiction-varying surface.

## The architectural principle: 4-layer resolution

Every customizable knob in the framework resolves through the same 4 layers, in order of specificity. Earlier layers are fallbacks; later layers override.

```
┌────────────────────────────────────────────────────────────────┐
│  L0 — Platform default (Go code)                                │
│       Hardcoded minimum-viable values. Never references country.│
│       Released only with platform versions.                     │
├────────────────────────────────────────────────────────────────┤
│  L1 — Country pack (RegulatoryProfile.Config JSONB)             │
│       Per-country sensible defaults. Operator-edited via seed   │
│       migrations or admin tool. Low churn.                      │
├────────────────────────────────────────────────────────────────┤
│  L2 — Tenant override (tenant.organizations.settings JSONB)     │
│       Agency self-service via Settings UI. Agencies own this.   │
├────────────────────────────────────────────────────────────────┤
│  L3 — Entity override (entity-level JSONB column)               │
│       Per-lease, per-property, per-engagement. Set via the      │
│       relevant entity's create/edit UI. Agencies own this.      │
└────────────────────────────────────────────────────────────────┘
```

Resolution rule: walk from L3 to L0 and take the first non-null value. For container types (lists, maps), the merge is field-by-field; for scalars, the whole value replaces.

`LeaseSettingsResolver` already implements this shape for `PaymentProfile`. The framework's first deliverable is **generalizing it into `ConfigResolver[T]`** so the pattern can be reused without copy-paste:

```go
// internal/shared/customization/resolver.go (new package)

type ConfigResolver[T any] struct {
    PlatformDefault T
    CountryPack     func() (*T, error)  // late-bound; reads RegulatoryProfile
    TenantOverride  func() (*T, error)  // late-bound; reads tenant.organizations.settings (JSONB)
    EntityOverride  func() (*T, error)  // optional; nil for tenant-only resolvers
    Merger          func(layers ...*T) T // type-specific merge logic
}

func (r ConfigResolver[T]) Resolve() (T, error) { ... }
```

The merger function is the per-type customization. For `PaymentProfile`, it's the existing field-by-field-with-nil-cascade logic from `LeaseSettingsResolver`. For `FeeCatalog`, it's union-by-code with later-layer codes shadowing earlier ones. For scalar fields (currency, language), it's "later wins, ignore nil".

### Which layers can override which knobs

The framework's most important contract isn't the resolution mechanic — it's **declaring which knobs each layer is permitted to override**. This is the governance answer to "how do we prevent agency snowflakes from making the platform unmaintainable":

| Knob | L0 floor | L1 country | L2 tenant | L3 entity |
|---|---|---|---|---|
| Currency | XOF | required | optional override | not allowed (currency is tenant-wide) |
| Default first-payment composition | `deposit_months=0, prepaid_rent_months=0, fee_codes=[]` | per-country (see §3.1 below) | overridable | overridable per lease ("negotiable") |
| Rolling invoice lead time (`payment_profile.lead_time_days`) | 14 days (`DefaultLeadTimeDays`) | per-country override (`config.defaults.payment_profile.lead_time_days`) | overridable per tenant (`lease_defaults.payment_profile.lead_time_days`) | overridable per lease (`settings.payment_profile.lead_time_days`) |
| Fee catalog (codes + labels + default amounts) | empty | per-country baseline | additive only — new codes; cannot remove L1 codes | n/a |
| Per-lease fee amounts (overrides on top of catalog defaults) | n/a | n/a | n/a | overridable per lease |
| Commission rate | 0% | per country if regulated | per engagement (existing) | n/a |
| Commission base (which fee codes participate) | rent only | per country | per fee code in catalog (L2) | n/a |
| Payment methods (`PaymentMethodResolver`) | universal subset (cash, bank_transfer, bank_deposit, card, check, other) | per-country method set (`config.payment_methods`, e.g. `west_africa` adds orange_money/wave/moov_money/mtn_momo) | enable/disable/relabel/reorder per tenant (`settings.payment_methods`) | not allowed |
| Primary language | en | per country (`fr` for CI/SN, `en` for GH/KE) | overridable (single value) | per-user (`user.preferred_language`) |
| Timezone | UTC | per country | overridable | not allowed |
| Default phone country code | none (must be E.164) | per country | overridable | n/a |
| Address schema (required fields) | minimal (street, city, country) | per country (cadastral fields for CI, GhanaPostGPS for GH) | not overridable | not overridable |
| Lease activation gates | signed_at + first_payment_paid + date_window | per country (some markets allow electronic-only, some allow back-dating) | overridable (limited to gates the country profile permits) | per lease (`ImportGrandfatheredAt` extant; framework formalizes) |
| Document templates (HTML/Handlebars) | platform base per type | per country if needed | per tenant clone-and-edit (existing §2.4) | not allowed |
| Notification channel preference per notification type | platform default routing | per country (e.g. WhatsApp default in CI/KE/GH) | overridable per notification type (closes gap §4.5) | not allowed |
| Lease numbering scheme | `LSE-{YYYY}{MM}{DD}-{RAND}` | n/a | per tenant (existing) | n/a |
| Tax / VAT rate | 0% | per country baseline | per tenant (existing) | per transaction (existing) |
| Role definitions | platform base templates (`configs/roles/*.yaml`) | n/a | per tenant CRUD (existing §2.7) | n/a |

Knobs marked "not overridable" at a layer should fail loudly if the resolver finds a value there — that's a data-quality problem, not a customization. The Settings UI doesn't expose those knobs to agencies.

The table is the framework's **contract**. Adding a new customizable knob = adding a row. Changing a knob's overridability = updating this table + a code change.

## Country packs — the new lever

`tenant.regulatory_profiles.Config` JSONB already exists with the `Workflows` substructure (per inventory §1.6). The framework extends it:

```json
{
  "workflows": { ... existing stage configs ... },
  "defaults": {
    "currency": "XOF",
    "timezone": "Africa/Abidjan",
    "primary_language": "fr",
    "phone_country_code": "+225",
    "tax_rate_bp": 1800,
    "commission_base": "rent_and_charges",
    "first_payment": {
      "deposit_months": 2,
      "prepaid_rent_months": 2,
      "fee_codes": ["agency_fee", "registration_fee", "notary_fee"]
    },
    "payment_profile": {
      "basis": "advance",
      "frequency": "monthly",
      "due_day": 1,
      "grace_days": 3,
      "lead_time_days": 14,
      "late_fee_percent_bp": 200
    },
    "fee_catalog": [
      {
        "code": "agency_fee",
        "translations": {"fr": "Frais d'agence"},
        "default_amount": "50000",
        "currency": "XOF",
        "default_kind": "fixed",
        "commission_eligible": true
      },
      {
        "code": "registration_fee",
        "translations": {"fr": "Frais d'enregistrement"},
        "default_amount": "25000",
        "currency": "XOF",
        "default_kind": "fixed",
        "commission_eligible": false
      },
      {
        "code": "notary_fee",
        "translations": {"fr": "Frais de notaire"},
        "default_amount": "30000",
        "currency": "XOF",
        "default_kind": "fixed",
        "commission_eligible": false
      }
    ],
    "address_schema": {
      "required_fields": ["street", "city", "country"],
      "optional_fields": ["municipality", "department", "lot_number", "section", "parcel"]
    },
    "payment_methods_enabled": ["cash", "bank_transfer", "bank_deposit", "orange_money", "moov_money", "wave", "mtn_momo", "check", "card", "other"],
    "activation_gates": {
      "signed_at_required": true,
      "first_payment_required": true,
      "date_window_enforced": true
    }
  }
}
```

The shape is **the same as `tenant.organizations.settings` (JSONB)** — same field names, same nesting. A country pack is just "tenant settings, but applied to all tenants in this country unless they override". This symmetry makes the resolver trivial: merge layers with identical schemas.

### Country packs shape the UI, not just seed the data

Per foundational invariant #4, country packs carry more than data defaults — they describe **the surface**. Every module that renders a form (property creation, tenant onboarding, invoice generation, etc.) asks the resolver for the field schema for the current tenant's country. No hardcoded field lists in module code.

The pack extends with a `ui_schemas` block alongside the existing `defaults`:

```json
{
  "workflows": { ... },
  "defaults": { ... existing ... },
  "ui_schemas": {
    "property_address": {
      "fields": [
        {"key": "street",       "input": "text",   "required": false, "label_key": "address.street"},
        {"key": "landmark",     "input": "text",   "required": false, "label_key": "address.landmark_ci"},
        {"key": "commune",      "input": "text",   "required": true,  "label_key": "address.commune_ci"},
        {"key": "lot",          "input": "text",   "required": false, "label_key": "address.lot_ci"},
        {"key": "ilot",         "input": "text",   "required": false, "label_key": "address.ilot_ci"},
        {"key": "parcelle",     "input": "text",   "required": false, "label_key": "address.parcelle_ci"},
        {"key": "city",         "input": "text",   "required": true,  "label_key": "address.city"},
        {"key": "country",      "input": "readonly_country", "required": true, "value": "CI"}
      ]
    },
    "property_tax_identifier": {
      "fields": []
      // Côte d'Ivoire's tax identifier is the NCC (Numéro de Compte
      // Contribuable), assigned to the OWNER, not to the property. It's
      // already modeled by tax.property_tax_accounts in the tax module
      // (owner_id + jurisdiction_code, encrypted). The property form
      // renders no property-attached fiscal ID.
    },
    "business_registration": {
      "fields": [
        {"key": "rccm_number",   "input": "text", "required": true,
         "label_key": "business.rccm_ci", "validation": {"pattern": "^CI-[A-Z]{3}-[0-9]{4}-[A-Z]-[0-9]{4,6}$"}}
        // The Compte Contribuable (CC / NCC) is a tax account — modeled
        // by the tax module, not a business-registration field.
      ]
    },
    "phone": {
      "default_country_code": "+225",
      "format": "10 digits, starts with 0"
    }
  }
}
```

**Fields the schema can declare** (closed vocabulary — extending it is a platform release, same rules as the calculation-kind enum):

| Property | Values | Meaning |
|---|---|---|
| `input` | `text` \| `number` \| `select` \| `date` \| `phone` \| `readonly_country` \| `digital_address` | The input type the UI renders. Adds are code changes. |
| `required` | bool | Client + server validation both consult it |
| `label_key` | i18n key | Resolves via the framework's i18n layer; per-locale |
| `validation` | `{pattern, min, max, min_length, max_length}` | Closed-vocabulary validators — no regex library, no arbitrary predicate |
| `hint_key` | i18n key (optional) | Rendered as a hint below the input |
| `value` | any (optional) | Server-supplied constant (e.g. `country: "CI"` — auto-filled, read-only) |

**Non-goals** (echoing the top-level Non-goals section):
- No layout / grouping DSL. The module owns pixel layout; the schema tells it *what*.
- No conditional field visibility beyond the existing `applies_when` predicate vocabulary (already used elsewhere in the framework).
- No client-side computed fields. Anything derived (e.g. "cadastral code" built from commune + lot + parcelle) is server-side.

### Worked example — the same property-creation form in three countries

Same module code path. Different country packs. Different surface — automatically, transparently to the operator.

**Ivorian agency (`cote_d_ivoire` pack)** creating a property in Cocody:

```
┌─ Nouvelle propriété — Adresse ──────────────────────────────────────────────┐
│ Rue                      [__________________________________]              │
│                          (optionnel)                                        │
│ Repère                   [En face de la pharmacie Sainte-Marie]            │
│ Commune *                [Cocody___________________________]               │
│ Lot                      [__________]                                       │
│ Îlot                     [__________]                                       │
│ Parcelle                 [__________]                                       │
│ Ville *                  [Abidjan____________________________]             │
│ Pays                     [Côte d'Ivoire] 🔒                                │
│ Téléphone du gestionnaire [+225 __________]                                │
└─────────────────────────────────────────────────────────────────────────────┘

(No property-attached tax ID on the form — the NCC lives on the owner's
tax accounts via `tax.property_tax_accounts`; the property form doesn't
ask for it.)
```

**Ghanaian agency (`ghana` pack)** creating a property in East Legon:

```
┌─ New property — Address ────────────────────────────────────────────────────┐
│ Street *                 [East Legon, American House_______]              │
│ GhanaPostGPS *           [GA-543-0182_________________]                   │
│                          (format: XX-###-####)                             │
│ Region *                 [Greater Accra ▾]                                │
│ District *               [Ayawaso West_________________]                  │
│ Locality *               [East Legon___________________]                  │
│ Country                  [Ghana] 🔒                                       │
│ TIN                      [P0006512345____________________]                │
│                          (Ghana Revenue Authority Taxpayer ID)            │
│ Property manager phone   [+233 __________]                                │
└─────────────────────────────────────────────────────────────────────────────┘
```

**French agency (`france` pack)** creating a property in Lyon:

```
┌─ Nouveau bien — Adresse ────────────────────────────────────────────────────┐
│ Numéro et rue *          [12 rue de la République__________]              │
│ Complément d'adresse     [Bâtiment B, 3e étage____________]               │
│ Code postal *            [69002___]                                        │
│ Ville *                  [Lyon___________________________]                │
│ Pays                     [France] 🔒                                      │
│ Numéro fiscal du bien *  [1234567890123]                                   │
│                          (13 chiffres, source Cerfa 6650)                  │
│ SIRET du gestionnaire    [123 456 789 00012]                              │
│ Téléphone gestionnaire   [+33 _ __ __ __ __]                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

Three completely different forms. Same Vue module (`PropertyCreateForm.vue`). Same Go handler (`POST /api/v1/properties`). The module iterates over `resolver.Resolve(ctx, tenantID, "property_address")` and renders whatever fields the country pack declares. Validation runs the same way on both client (before submit) and server (before persist).

### What the tenant CAN override at L2

Not the schema shape (adding, removing, renaming fields is platform-admin territory — a schema change requires code that knows how to consume the new field). But specific per-field defaults + overrides:

- **Default values** — e.g. an agency operating only in the Riviera district can pre-fill `commune: "Cocody"` at L2 so operators don't type it every time.
- **Additional client-side validation** — tighter but never looser than the country pack's baseline.
- **Custom hint text** — the agency's internal shorthand ("use the internal parcel code, not the RCCM code").

None of these touch schema shape. They tune the values inside the shape. Same pattern as the fee catalog: agencies add custom fees but can't invent new categories.

### What breaks if a module hardcodes a form field

If `PropertyCreateForm.vue` hardcodes `<input v-model="street" required>` instead of iterating over the resolved schema, that field appears identically in Ghana, France, and Côte d'Ivoire — no jurisdictional adaptation. Worse, when the country pack adds a new field (e.g. Ghana's GhanaPostGPS), the module renders no input for it → the property is created with a missing field → downstream reports break.

The **lint rule** from §"Enforcement" extends to catch this: any `<input>` inside a form-labeled component whose model isn't sourced from the resolver output is flagged. Same allowlist mechanic as the entity-creation rule.

### Concrete packs to ship at L1

**`cote_d_ivoire` pack** — the values currently hardcoded in Go land here. After populating, `DefaultFeeCatalog()` returns empty at L0; the Ivorian fees come from L1. Existing Ivorian tenants get the same values they have today via the new path.

**`west_africa_default` pack** — already exists but only carries workflow stage configs. Framework extends to include the BCEAO-wide defaults (XOF, French-language, similar fee shapes).

**`ghana` pack** (new) — answers "what does a Ghanaian agency get out of the box". Currency GHS, English, +233, GhanaPostGPS-friendly address schema, MTN MoMo as primary mobile money, etc. Created via a single seed migration, no code change needed for actual Ghanaian onboarding to work after.

The pack-population cadence: **one migration per country**, hand-crafted in collaboration with someone who knows that market. Not every country needs a pack — agencies in unrepresented countries fall through to the West Africa default (or a future "global default") with explicit override of currency / locale at signup.

### How a tenant picks its pack

Add `country` (ISO 3166-1 alpha-2) column on `tenant.organizations`, **at tenant creation only**, with FK validation. At signup, the country is supplied; the bootstrap selects the matching `RegulatoryProfile` automatically (first pack whose `countries` array contains the supplied code). The chosen profile_id is stored in the existing `TenantSettings.RegulatoryProfile` field (`tenant.organizations.settings -> 'regulatory_profile'`).

If multiple profiles match (e.g. `west_africa_default` and `cote_d_ivoire` both contain `CI`), the more-specific one wins (smaller `countries` array). Operator can override the auto-selection at tenant creation if needed.

After creation: `country` is immutable. Agencies can override individual L2 knobs but not the pack assignment. A genuine relocation case = recreating the tenant (handled separately as out of scope).

### Conditional compositions — `first_payment_composition` and `renewal_payment_composition`

The flat `first_payment.fee_codes` list above works when every lease in a country pays the same first-payment composition. Real markets are conditional. CI splits residential leases at the 500,000 XOF/month threshold: under it = legalization fee only; at or above (and all commercial leases) = registration fee + stamp duty.

The framework supports this with an **ordered list of predicate-guarded composition rules**, evaluated top-to-bottom — first match wins:

```json
{
  "defaults": {
    "first_payment_composition": [
      {
        "applies_when": {
          "lease_type": "residential",
          "monthly_rent_lt": {"amount": "500000", "currency": "XOF"}
        },
        "deposit_months": 2,
        "prepaid_rent_months": 2,
        "fee_codes": ["legalization_fee"]
      },
      {
        "applies_when": {
          "any_of": [
            {"all_of": [
              {"lease_type": "residential"},
              {"monthly_rent_gte": {"amount": "500000", "currency": "XOF"}}
            ]},
            {"lease_type": ["commercial", "business", "industrial"]}
          ]
        },
        "deposit_months": 2,
        "prepaid_rent_months": 2,
        "fee_codes": ["registration_fee", "stamp_duty"]
      }
    ],
    "renewal_payment_composition": [
      {
        "applies_when": {"lease_type": ["commercial", "business"]},
        "fee_codes": ["registration_fee", "renewal_fee", "stamp_duty"]
      }
    ]
  }
}
```

**Resolution rules:**
1. Walk the list in order.
2. First rule whose `applies_when` predicate matches the lease → use its composition.
3. If no rule matches → empty composition + warning event emitted (`FirstPaymentCompositionNoMatch` / `RenewalPaymentCompositionNoMatch`) so the platform notices uncovered cases.
4. The L0 default supplies an unconditional fallback `[{applies_when: null, fee_codes: []}]` — defensive zero-fee composition that ensures lease activation can proceed even if the pack is misconfigured.

**Renewal flow:** when an operator marks a lease as renewed (existing renewal action; will emit a new `LeaseRenewed` domain event), the framework's `InvoiceFactory` invokes the resolver against `renewal_payment_composition` exactly like activation does against `first_payment_composition`. The resulting renewal invoice carries the fees from the matched rule; the snapshot rule applies (renewal invoice frozen at generation).

**Lease pinning still applies:** a 2026 renewal of a 2024-vintage lease consults the renewal composition from the pack version the lease was pinned to (per §"Country pack versioning"). If regulations changed between 2024 and 2026, the 2024 pack's renewal composition is what's used. The platform admin can opt to publish a "renewals-only" pack-version bump that DOES affect existing leases — captured as a special `renewal_uses_current_pack_version: true` flag at activation if the agency prefers that behavior.

### CI pack — added system codes (v6)

The CI agency rules surfaced three new system codes plus the existing three. The full L1 catalog:

```json
{
  "fee_catalog": [
    {
      "code": "agency_fee",
      "is_system": true,
      "category": "onboarding_fee",
      "frequency": "one_off",
      "applicability": ["first_payment"],
      "translations": {"fr": "Frais d'agence", "en": "Agency fee"},
      "default_amount": "50000",
      "currency": "XOF",
      "default_kind": "fixed",
      "display_order": 300,
      "commission_eligible": true
    },
    {
      "code": "legalization_fee",
      "is_system": true,
      "category": "onboarding_fee",
      "frequency": "one_off",
      "applicability": ["first_payment"],
      "applies_when": {
        "lease_type": "residential",
        "monthly_rent_lt": {"amount": "500000", "currency": "XOF"}
      },
      "translations": {"fr": "Frais de légalisation", "en": "Legalization fee"},
      "default_amount": "5000",
      "currency": "XOF",
      "default_kind": "fixed",
      "display_order": 310,
      "commission_eligible": false
    },
    {
      "code": "registration_fee",
      "is_system": true,
      "category": "onboarding_fee",
      "frequency": "one_off",
      "applicability": ["first_payment", "renewal_payment"],
      "translations": {"fr": "Frais d'enregistrement", "en": "Registration fee"},
      "default_kind": "percent_of_base",
      "base": "monthly_rent_times_lease_months",
      "default_rate_bp": 250,
      "currency": "XOF",
      "display_order": 320,
      "commission_eligible": false
    },
    {
      "code": "renewal_fee",
      "is_system": true,
      "category": "onboarding_fee",
      "frequency": "one_off",
      "applicability": ["renewal_payment"],
      "applies_when": {"lease_type": ["commercial", "business"]},
      "translations": {"fr": "Frais de renouvellement", "en": "Renewal fee"},
      "default_kind": "percent_of_base",
      "base": "monthly_rent_times_lease_months",
      "default_rate_bp": 150,
      "currency": "XOF",
      "display_order": 330,
      "commission_eligible": false
    },
    {
      "code": "stamp_duty",
      "is_system": true,
      "category": "onboarding_fee",
      "frequency": "one_off",
      "applicability": ["first_payment", "renewal_payment"],
      "translations": {"fr": "Droit de timbre", "en": "Stamp duty"},
      "default_kind": "fixed_per_unit",
      "default_amount": "500",
      "currency": "XOF",
      "display_order": 340,
      "commission_eligible": false
    },
    {
      "code": "notary_fee",
      "is_system": true,
      "category": "onboarding_fee",
      "frequency": "one_off",
      "applicability": ["first_payment"],
      "translations": {"fr": "Frais de notaire", "en": "Notary fee"},
      "default_amount": "30000",
      "currency": "XOF",
      "default_kind": "fixed",
      "display_order": 350,
      "commission_eligible": false
    },
    {
      "code": "key_money",
      "is_system": true,
      "category": "key_money",
      "frequency": "one_off",
      "applicability": ["first_payment"],
      "applies_when": {"lease_type": ["commercial", "business"]},
      "translations": {"fr": "Pas-de-porte", "en": "Key money"},
      "default_amount": "0",
      "currency": "XOF",
      "default_kind": "fixed",
      "display_order": 360,
      "refundable": false,
      "taxable": true,
      "commission_eligible": false
    }
  ]
}
```

Three notes on the new codes:

1. **`key_money` is its own category**, not `onboarding_fee`. Accountants treat it distinctly (non-refundable upfront business-premise entry fee with its own ledger treatment in some markets). Added to the category enum at the engine level. `refundable: false` is the contract — if a future market wants partially-refundable key money, that's a new category, not a flag on this one.

2. **`stamp_duty` uses `fixed_per_unit`** — operator enters `quantity = pages × copies` at attachment. The line item's `metadata` captures the source `{pages, copies}` for audit. UI surface for the operator is a small "Stamp duty" panel with two number inputs (pages, copies) that auto-computes `quantity` for confirmation.

3. **`registration_fee` and `renewal_fee` use `monthly_rent_times_lease_months` base.** A 1.5%/2.5% rate × monthly_rent × lease_term_months evaluates correctly through the engine without operator intervention. The lease term comes from `rental.leases.lease_term_months` (existing field).

These additions are pure data (one Goose migration adds them to the `cote_d_ivoire` pack) — no engine changes required beyond the `applies_when` + `base` + `fixed_per_unit` work in §"Charge catalog taxonomy".

## Charge catalog taxonomy

A "fee code" in the inventory was treated as a single concept. Review surfaced that it isn't — the framework needs to distinguish **system charges** (platform/country-defined, semantically known to the engine) from **custom charges** (agency-defined, opaque to the engine), and both need explicit **category** + **frequency** + **translation** handling.

### System vs custom

| Property | System charges | Custom charges |
|---|---|---|
| Defined at | L0 (platform) and L1 (country pack) | L2 (tenant catalog) |
| Code is reserved | Yes — agencies cannot create a code that collides with a system code | No — agency picks the code |
| Has engine semantics | Yes — the engine knows what `security_deposit` means (refundable; not commission-eligible; subject to escrow rules in some markets) | No — engine treats it as a generic line item with the supplied flags |
| Translations | Platform/country pack supplies authoritative translations per pack-supported locale | Agency supplies; primary locale required; others optional |
| Removable at L2 | No — agencies can't drop a system charge from the catalog (Q5) | Yes — agency creates and removes its own codes |
| Default amount overridable at L2 | Yes (e.g. set `default_amount: 0` to disable for new leases without dropping the code) | Yes |
| Commission eligibility configurable at L2 | Yes (per code) | Yes (per code) |

**Reserved system codes** (`is_system: true` in the catalog, code-level immutable):

| Code | Category | Frequency | Default refundable | Default commission-eligible | Notes |
|---|---|---|---|---|---|
| `monthly_rent` | `rent` | recurring | no | yes | Always present; amount is the lease's `monthly_rent` field, not from catalog |
| `security_deposit` | `deposit` | one_off | **yes** | no | Refundable at lease termination subject to deductions |
| `agency_fee` | `onboarding_fee` | one_off | no | yes (typically) | First-payment composition |
| `registration_fee` | `onboarding_fee` | one_off | no | no | First-payment composition |
| `notary_fee` | `onboarding_fee` | one_off | no | no | First-payment composition |
| `prepaid_rent` | `rent_advance` | one_off | no | yes | The N months advance computed from `prepaid_rent_months` |
| `late_fee` | `penalty` | conditional | no | no (typically) | Triggered when overdue + grace expired |
| `damage_charge` | `penalty` | conditional | no | depends | Triggered manually at termination |

**Custom codes** are anything the agency creates — `parking_fee`, `pool_maintenance`, `generator_fuel_surcharge`, `concierge_fee`, etc.

### Categories

A fixed enum at the engine level, used for grouping, reporting, accounting treatment, and template iteration:

| Category | Purpose | Examples |
|---|---|---|
| `rent` | Base rent | `monthly_rent` |
| `rent_advance` | Prepaid rent included in first payment | `prepaid_rent` |
| `deposit` | Refundable security held in escrow | `security_deposit` |
| `onboarding_fee` | One-off fees collected at lease start or renewal | `agency_fee`, `registration_fee`, `notary_fee`, `legalization_fee`, `stamp_duty`, `renewal_fee` |
| `key_money` | Non-refundable upfront entry fee, typically commercial leases | `key_money` (CI commercial leases) |
| `recurring_charge` | Recurring non-rent line items | `parking_fee`, `utility_charge`, `pool_maintenance`, `concierge_fee` |
| `penalty` | Triggered charges | `late_fee`, `damage_charge`, `key_replacement` |
| `adjustment` | Manual credits / debits | `goodwill_credit`, `owner_negotiated_discount` |
| `miscellaneous` | Catch-all for charges that don't fit elsewhere | agency-defined; default for custom codes when category not specified |

The `key_money` category is distinct from `onboarding_fee` because accountants treat it differently (non-refundable upfront business-premise entry fee with its own ledger handling — see §"Country packs — CI pack additions" below).

`miscellaneous` exists because the framework can't enumerate every category an agency might need. It's the default category for any custom fee code where the agency doesn't pick something more specific. The engine treats it as commission-eligible by default but otherwise has no special semantics — it's a "we don't know how to categorize this beyond it being a line item" category. The Settings UI surfaces it as the last option in the category picker so it doesn't crowd out the meaningful choices. If a particular `miscellaneous` use case becomes common across agencies (e.g. enough agencies use a "tax adjustment" custom code), the platform admin can promote it to a first-class category in a future release.

System charges have a fixed category. Custom charges declare their category when created — the agency picks from this list. This enum is **not** agency-overridable; it's the language the engine speaks.

### Frequency

Per fee code, separate from applicability (which contexts can use the code):

| Frequency | When charged |
|---|---|
| `one_off` | Charged once at the appropriate context (lease activation, first payment, ad-hoc) |
| `recurring` | Charged each rent period — added to the monthly invoice |
| `conditional` | Triggered by an event (overdue, damage report, manual operator action) |
| `on_demand` | Manually invoked by operator on an ad-hoc invoice |

`monthly_rent` is `recurring`. `security_deposit` is `one_off`. `late_fee` is `conditional`. `key_replacement` could be either `on_demand` or `conditional` depending on whether it's triggered by a workflow or by operator click.

### Translations

Per inventory §3.8 and §5.2: the framework expects translations to honor the tenant's primary language as the only required field.

**System charges**: country pack supplies translations for every locale the pack supports.

```json
{
  "code": "notary_fee",
  "is_system": true,
  "translations": {
    "fr": "Frais de notaire",
    "en": "Notary fee"
  }
}
```

If a system code's translation is missing for a locale the tenant uses, fall back to the country pack's default locale (typically the country's primary language).

**Custom charges**: agency supplies translations. Primary locale required; others optional.

```json
{
  "code": "pool_maintenance",
  "is_system": false,
  "translations": {
    "fr": "Entretien piscine"
    // en omitted — tenant is fr-only
  }
}
```

If a custom code is rendered in a locale the agency didn't provide a translation for, **show the primary translation** (not the code, not empty). Documented in §"Locale handling" as the no-fallback policy for agency content.

### Calculation kinds — `default_kind` + named `base` expressions

Bounded to four kinds. The `base` field (used when `default_kind` is `percent_of_base` or `fixed_per_unit`) is a **closed enum of named bases** — no formula DSL, just named expressions the engine knows how to evaluate at attachment time:

| `default_kind` | What it computes | Required fields |
|---|---|---|
| `fixed` | `default_amount` | `default_amount`, `currency` |
| `fixed_per_unit` | `default_amount × quantity` (operator supplies `quantity` at attachment) | `default_amount`, `currency` |
| `percent_of_base` | `default_rate_bp / 10000 × eval(base)` | `default_rate_bp`, `base` |
| `rent_multiplier` | `default_multiplier × monthly_rent` | `default_multiplier` |

**Named bases for `percent_of_base`** (closed enum):

| `base` | Evaluates to | Typical use |
|---|---|---|
| `monthly_rent` | The lease's `monthly_rent` field | Single-month percentage (e.g. agency_fee = 5% of monthly_rent) |
| `monthly_rent_times_lease_months` | `monthly_rent × lease_term_months` | Lease-term-aware fees (e.g. registration_fee = 2.5% × rent × 12 months) |
| `invoice_total` | Sum of the invoice's lines BEFORE this charge | Add-on percentages (e.g. processing fee = 1% of invoice total) |
| `outstanding_balance` | Renter's outstanding balance at compute time | Penalty interest (e.g. late_fee = 2% of outstanding) |
| `paid_amount_this_period` | Amount paid in the current rent period | Commission-on-collected variants |

Adding a new base = adding a row to this enum + the corresponding evaluator. Agencies can't define new bases; the platform admin can in a release.

**`quantity` for `fixed_per_unit`.** When an operator attaches a `fixed_per_unit` charge to a lease/invoice, they supply the `quantity`. Stamp duty's *"500 × pages × copies"* is handled by pre-multiplying at attachment: operator computes `quantity = pages × copies` and the engine applies `default_amount × quantity`. Simpler than a multi-quantity schema; the (`pages`, `copies`) source values can be recorded in the line item's `metadata` JSONB for audit if the agency needs it.

### `applies_when` — closed-vocabulary predicates on fee codes

Some fees apply only under specific conditions (lease type, rent threshold, market segment). Fee catalog entries and composition rules can carry an optional `applies_when` predicate; when present, the resolver only attaches the fee if the predicate evaluates true against the lease.

The predicate language is **closed-vocabulary**, not Turing-complete:

| Predicate | Shape | Example |
|---|---|---|
| `lease_type` | `"residential" \| "commercial" \| "industrial" \| ["residential", "commercial"]` (string or array) | `{"lease_type": "commercial"}` |
| `monthly_rent_lt` | `{amount, currency}` (less than) | `{"monthly_rent_lt": {"amount": "500000", "currency": "XOF"}}` |
| `monthly_rent_gte` | `{amount, currency}` (≥) | `{"monthly_rent_gte": {"amount": "500000", "currency": "XOF"}}` |
| `monthly_rent_between` | `{from: {amount, currency}, to: {amount, currency}}` | `{"monthly_rent_between": {"from": {"amount": "100000", "currency": "XOF"}, "to": {"amount": "500000", "currency": "XOF"}}}` |
| `any_of` | `[<predicate>, <predicate>, ...]` — true if ANY child predicate matches | `{"any_of": [{...}, {...}]}` |
| `all_of` | `[<predicate>, ...]` — true if ALL children match | `{"all_of": [{...}, {...}]}` |
| `not` | `<predicate>` — inverts | `{"not": {"lease_type": "commercial"}}` |

The flat-object form (top-level fields) is implicit `all_of` — e.g. `{"lease_type": "residential", "monthly_rent_lt": {...}}` means both must hold. Equivalent to `{"all_of": [{"lease_type": "residential"}, {"monthly_rent_lt": {...}}]}`.

Currency mismatches between `monthly_rent_*` comparators and the lease's currency are rejected at evaluation time (logged + the predicate evaluates to false; never silent FX conversion). Adding a new comparator = code change.

### Full fee code shape

```json
{
  "code": "pool_maintenance",
  "is_system": false,
  "category": "recurring_charge",
  "frequency": "recurring",
  "applicability": ["recurring", "one_off"],   // which contexts can attach this code
  "applies_when": null,                         // optional predicate (see above); null = always applicable
  "translations": {
    "fr": "Entretien piscine"
  },
  "default_amount": "10000",
  "currency": "XOF",
  "default_kind": "fixed",                      // 'fixed' | 'fixed_per_unit' | 'percent_of_base' | 'rent_multiplier'
  "base": null,                                 // required when default_kind = 'percent_of_base'
  "default_rate_bp": null,                      // required when default_kind = 'percent_of_base'
  "default_multiplier": null,                   // required when default_kind = 'rent_multiplier'
  "display_order": 100,                         // sort order within a composition / invoice — lower = earlier
  "commission_eligible": true,                  // see Commission rules below
  "refundable": false,                          // most charges aren't
  "taxable": true,                              // included in tax base
  "applies_first_period": true                  // see commission rules — does this charge appear in the lease activation cycle
}
```

**`display_order` field — ordering of line items.** Each fee code carries a `display_order INT` that controls where the line appears when multiple fees are rendered together (invoice, receipt, first-payment composition). Lower values appear first. Ties break by `code` alphabetically (deterministic ordering). Per §"Foundational invariants", the `display_order` value used at generation is captured in the document snapshot — future catalog reorders don't reshuffle old documents.

System codes ship with curated `display_order` values (rent = 100, recurring_charges = 200-299, onboarding fees = 300-399, deposits = 500, penalties = 700+, adjustments = 900) so an agency's custom codes naturally interleave by category without explicit ordering work. Agencies can override the field via the Settings UI when needed; per-invoice ordering overrides via the §"Operator overrides" path (the operator drags lines up/down → an operator_overrides row records the original/new order + reason).

The framework's job is to make all of these fields layerable through the resolver. The Settings UI surface for agencies is a CRUD list of their custom codes plus override sliders for `default_amount`, `commission_eligible`, and `display_order` on the system codes they're allowed to tune.

## How agencies define their own rules

The framework cannot enumerate every code an agency might need (parking fees, generator-fuel surcharges, pool maintenance, concierge fees, country-specific compliance fees, etc.). Custom codes are the agency's job. The framework's job is to make creation **structured-but-bounded** — agencies can express any reasonable rule via the existing fields without writing code.

### The mechanism builds on what's already there

`internal/modules/tenant/domain/lease_defaults.go:82` already defines a `CatalogFee` struct with: `Code`, `Translations`, `DefaultAmount`, `Currency`, `DefaultKind`. The frontend already has `FeeCatalogEditor.vue` + `FeeRowForm.vue` for CRUD. The framework **extends** these — it does NOT replace them.

The extended `CatalogFee`:

```go
type CatalogFee struct {
    // EXISTING fields — unchanged contract
    Code         string            `json:"code"`              // ^[a-z][a-z0-9_]{2,40}$
    Translations map[string]string `json:"translations"`      // at least one of "en"/"fr"
    DefaultAmount string           `json:"default_amount"`
    Currency      string           `json:"currency"`          // ISO 4217
    DefaultKind   string           `json:"default_kind"`      // see Calculation kinds

    // NEW fields — all OPTIONAL with sensible defaults so existing rows stay valid
    Category           string   `json:"category,omitempty"`             // default: "miscellaneous"
    Frequency          string   `json:"frequency,omitempty"`            // default: "one_off"
    Applicability      []string `json:"applicability,omitempty"`        // default: ["one_off"]
    AppliesWhen        Predicate `json:"applies_when,omitempty"`        // default: nil (always applies)
    Base               string   `json:"base,omitempty"`                 // required when DefaultKind="percent_of_base"
    DefaultRateBP      *int     `json:"default_rate_bp,omitempty"`      // required when DefaultKind="percent_of_base"
    DefaultMultiplier  *string  `json:"default_multiplier,omitempty"`   // required when DefaultKind="rent_multiplier"
    DisplayOrder       int      `json:"display_order,omitempty"`        // default: 500 (between deposits and penalties)
    CommissionEligible *bool    `json:"commission_eligible,omitempty"`  // default: true
    Refundable         *bool    `json:"refundable,omitempty"`           // default: false
    Taxable            *bool    `json:"taxable,omitempty"`              // default: true
    AppliesFirstPeriod *bool    `json:"applies_first_period,omitempty"` // default: true
}
```

Pointer types where the zero value carries meaning (`*bool`, `*int`, `*string`) so JSON omission means "use the default", not "set to false / zero / empty".

### What the form looks like

The existing `FeeRowForm.vue` adds fields progressively — simple fields visible, advanced fields collapsible. Concrete layout:

```
┌─ Fee code ────────────────────────────────────────────────────────────────────┐
│ Code:        [pool_maintenance____]    (^[a-z][a-z0-9_]{2,40}$ — locked once   │
│                                         saved; rename = create new + retire)  │
│ Label (fr):  [Entretien piscine________]                                      │
│ Label (en):  [Pool maintenance_________]   (optional if tenant is fr-only)    │
│                                                                                │
│ Category:    [recurring_charge ▾]  Frequency: [recurring ▾]                   │
│ Applies in:  [✓] recurring  [ ] one_off  [ ] first_payment  [ ] renewal_payment│
│                                                                                │
│ How to compute the amount:                                                    │
│ Kind:        [fixed ▾]                                                        │
│   ↳ Amount:  [10000_____] [XOF ▾]                                            │
│                                                                                │
│ ▶ Advanced (commission, ordering, tax, refundable, condition rule)            │
└────────────────────────────────────────────────────────────────────────────────┘
```

Click "Advanced" → reveals:
- `commission_eligible` toggle
- `display_order` number
- `refundable` toggle (rarely changed; defaults to false)
- `taxable` toggle
- `applies_first_period` toggle (for commission semantics)
- **"Only apply when…" predicate builder** (the new piece)

### The predicate builder

Most fees don't need a predicate. The builder is collapsed by default; the agency only opens it for conditional fees. When opened, it's a structured form — NOT free-text JSON:

```
┌─ Only apply when… (advanced) ─────────────────────────────────────────────────┐
│                                                                                │
│ [Match: ALL ▾] of these conditions:    [ + Add condition ]                    │
│                                                                                │
│  ┌────────────────────────────────────────────────────────────────────┐ [×]   │
│  │ Lease type   [is ▾]   [commercial ▾]                                │       │
│  └────────────────────────────────────────────────────────────────────┘       │
│  ┌────────────────────────────────────────────────────────────────────┐ [×]   │
│  │ Monthly rent [is at least ▾]  [500000__] [XOF ▾]                    │       │
│  └────────────────────────────────────────────────────────────────────┘       │
│                                                                                │
│ [ Add nested group (ANY of…) ]                                                │
│                                                                                │
│ Preview: This fee will apply to commercial leases with monthly rent ≥ 500,000 XOF. │
└────────────────────────────────────────────────────────────────────────────────┘
```

The plain-language **Preview** line is computed from the predicate tree so the agency can confirm before saving. Predicate vocabulary is the closed set from §"Charge catalog taxonomy"; the dropdowns enforce it (no way to type an unknown comparator).

Saving serializes the tree to the JSONB `applies_when` field. The backend `CatalogFee.Validate()` checks the predicate is well-formed (closed-vocabulary, currencies match, no infinite nesting).

### Validation summary

Backend-side, extending the existing `CatalogFee.Validate()`:

| Rule | Check |
|---|---|
| Code regex | unchanged: `^[a-z][a-z0-9_]{2,40}$` |
| Reserved system codes | Custom codes cannot collide with codes registered as `is_system: true` in the country pack or L0 (e.g. an agency can't shadow `monthly_rent`) |
| Translations | unchanged: at least one non-empty `en`/`fr` value |
| `default_kind` | enum: `fixed` / `fixed_per_unit` / `percent_of_base` / `rent_multiplier` |
| `base` | required + valid enum when `default_kind = percent_of_base` |
| `default_rate_bp` | required + 0..10000 when `default_kind = percent_of_base` |
| `default_multiplier` | required + decimal string when `default_kind = rent_multiplier` |
| `category` | enum: `rent`, `rent_advance`, `deposit`, `onboarding_fee`, `key_money`, `recurring_charge`, `penalty`, `adjustment`, `miscellaneous` |
| `frequency` | enum: `one_off`, `recurring`, `conditional`, `on_demand` |
| `applicability` | non-empty subset of: `first_payment`, `renewal_payment`, `recurring`, `one_off`, `penalty` |
| `applies_when` | closed-vocabulary predicate; currencies match the lease's denomination; max nesting depth = 5 |

### Reuse vs. extension — what does NOT change

- The Settings page route (`/settings/accounting`) — re-organized under Financial group, redirect maintained
- The CRUD API for fee catalog entries (existing endpoints continue to work; new fields are additive)
- The validation flow (extended, not replaced)
- The Vue components (extended)
- The migration of historical rows (zero touch — pointer/optional fields mean omitted = use default)

The agency's CRUD-creation experience for a simple fee is **unchanged**. For a conditional fee, they expand the Advanced section and use the predicate builder. The framework's job is the engine that consumes the saved fields; the UI is a progressive disclosure of the existing form.

## Mapping to the existing Accounting Settings page

The `AccountingSettings.vue` page at route `/settings/accounting` (KCRA screenshot in v7 review) already implements parts of what the framework formalizes. Recording the precise mapping so engineering knows what changes vs. what stays.

### Per-section mapping

| Existing UI section | Edits today | Framework alignment |
|---|---|---|
| **Attribution mode** ("Clearance") | `TenantSettings.Accounting.OwnerStatementAttributionMode` | Already L2. Framework wraps in a single-knob `ConfigResolver[AccountingPolicy]`. No UI change. |
| **Payment cadence** (basis, frequency, due day, grace period, day-not-exists handling) | `TenantSettings.LeaseDefaults.PaymentProfile` | Already L2. Framework adds L0 + L1 fallbacks via country pack `payment_profile`. Form stays; placeholder/help text shifts to show the inherited value ("inherited from CI pack: monthly / day 1 / 3-day grace") when the tenant hasn't overridden. |
| **First-payment composition: default deposit (months)** | `TenantSettings.LeaseDefaults.PaymentProfile.FirstPayment.DepositMonths` | Already L2. Framework lifts the *default* to country-pack `first_payment_composition[].deposit_months`. The L2 override is unchanged on this page. |
| **First-payment composition: default prepaid rent (months)** | same struct | Same as above. |
| **Default fee codes** (comma-separated string `agency_fee, application_fee, official_stamp_fee`) | `TenantSettings.LeaseDefaults.PaymentProfile.FirstPayment.FeeCodes` (string array) | **Biggest delta.** The flat list becomes the *unconditional terminal rule* of the new predicate-driven `first_payment_composition`. Migration path below. |
| **Fee catalog** (per-fee rows with edit/delete) | `TenantSettings.LeaseDefaults.FeeCatalog` (`[]CatalogFee`) | Already L2 CRUD. Framework extends the `CatalogFee` struct with category, frequency, applicability, applies_when, base, display_order. Existing rows back-fill with default values for the new fields (no migration script needed for data — pointer types mean omitted = default). |

### Migration of the comma-separated `fee_codes` → composition rules

Today the page edits a comma-separated string. The framework's `first_payment_composition` is a list of predicate-guarded rules. Zero data loss; the existing flat list becomes a single unconditional rule:

**Before (today, on `TenantSettings.LeaseDefaults.PaymentProfile.FirstPayment`):**
```json
{
  "deposit_months": 2,
  "prepaid_rent_months": null,
  "fee_codes": ["agency_fee", "application_fee", "official_stamp_fee"]
}
```

**After (framework's `TenantSettings.LeaseDefaults.FirstPaymentComposition`):**
```json
[
  {
    "applies_when": null,
    "deposit_months": 2,
    "prepaid_rent_months": null,
    "fee_codes": ["agency_fee", "application_fee", "official_stamp_fee"]
  }
]
```

Single rule with `applies_when: null` = "always applies" — behaviorally identical to today. A one-shot Goose migration rewrites the JSONB shape; the engine reads from the new field; the old field is retained for one release as a `@deprecated` fallback and then dropped.

### UI evolution

The existing single text input becomes a **list of rules** in the editor. For agencies with no conditional logic (most), the list has exactly one unconditional rule and the editor visually collapses to look almost identical to today (just with a single auto-displayed text input). For CI-style conditional rules, the editor exposes the predicate builder per rule (§"How agencies define their own rules" above).

```
┌─ FIRST-PAYMENT COMPOSITION ────────────────────────────────────────────────────┐
│  What gets collected at lease creation as the onboarding artefact.            │
│                                                                                │
│  Rule 1 — applies to: all leases                       [ + Add condition ]    │
│  ┌──────────────────────────────────────────────────────────────────────────┐ │
│  │ Default deposit (months):     [2]                                        │ │
│  │ Default prepaid rent (months):[auto]    (Blank = use cadence period)     │ │
│  │ Default fee codes:            [agency_fee, application_fee, off…]        │ │
│  └──────────────────────────────────────────────────────────────────────────┘ │
│                                                                                │
│  [ + Add rule ]                                                                │
│                                                                                │
│  Order matters: rules are evaluated top-to-bottom; the first matching rule is │
│  used. Reorder by dragging.                                                   │
└────────────────────────────────────────────────────────────────────────────────┘
```

When the agency clicks **+ Add condition** on a rule, that rule's `applies_when` becomes non-null and the predicate builder opens. The "applies to: all leases" label changes to a plain-language summary of the predicate.

### Where this page lands in the 6 logical groups

It belongs in **Financial**. The existing route `/settings/accounting` becomes `/settings/financial/accounting` under the new structure; the old route is preserved as a redirect so deep links and bookmarks continue to work. The Settings landing page (§"Settings UI mockups") shows it as one of the Financial-tab cards.

## Payment Method Catalog Phase 2 alignment

> **Decision (2026-08-16): Phase 2 resolves payment methods through this framework's `ConfigResolver[T]`, not a standalone `financial.payment_methods` table.** This supersedes the standalone-table design in `docs/proposals/agency/payments/payment-method-catalog-phase-2/README.md` (2026-05-25). Payment methods become a first-class customization dimension, resolved exactly like `fee_catalog` — L0 platform default → L1 country pack → L2 tenant override, merged by `code`. The `GET /api/v1/payments/methods` response contract is **unchanged**.

**Rationale.** Payment methods vary by country (Orange Money / Wave / MTN MoMo are West-Africa-specific; a Ghana or France pack differs), so they belong to the country pack — the same lever that already carries currency, lease defaults, fee catalog, and payment profile. A separate table + RLS + bespoke cache would be a parallel mechanism for something the resolver already does. The dimensions table above already lists "Payment methods enabled" with exactly this L0→L1→L2 shape; this section makes the implementation match it.

### Layers

| Layer | Source | Contributes |
|---|---|---|
| **L0** platform default | Go / embedded `payment-methods.yaml` | The region-agnostic universal set: `cash`, `bank_transfer`, `bank_deposit`, `card`, `check`, `other`. Always present (the floor). |
| **L1** country pack | `tenant.regulatory_profiles.config.payment_methods` | The market's methods — e.g. `west_africa` adds `orange_money`, `moov_money`, `wave`, `mtn_momo`; a per-country pack (`cote_d_ivoire`) can refine further. **Replaces the old per-method `regions:` field** — region-specificity now lives in the pack, not on the method. |
| **L2** tenant override | `tenant.organizations.settings.payment_methods` | Per-tenant enable / disable / relabel / reorder. Written through the existing tenant-settings path (like `LeaseDefaults.FeeCatalog`). |
| **L3** entity | — | Not applicable (the catalog is tenant-scoped, not per-lease). |

Merge is **by `code`** (same idea as `MergeFeeCatalogByCode`), extended with an `enabled` flag so a later layer can hide an earlier layer's method (`enabled: false`); `ListForTenant` returns only enabled entries, sorted by `sort_order`.

### What this changes vs. the 2026-05-25 README (Option 2)

- **No `financial.payment_methods` table, no bespoke RLS policy, no dedicated repository, no sentinel-UUID row.** Dropped in favour of the resolver reading the existing `regulatory_profiles.config` (L1) + `organizations.settings` (L2) JSONB — governed by the RLS those tables already carry.
- **The `regions:` field is retired.** Regional methods move into the country pack `config.payment_methods` (L1); L0 keeps only the universal set.
- **A `PaymentMethodResolver`** mirrors `FeeCatalogResolver` (`internal/modules/tenant/application/resolvers/`), and `CountryPackReader` gains `GetPaymentMethodsForTenant` — the interface already anticipates this ("Future PRs add … same shape per method").
- **The catalog service keeps its interface + cache;** `ListForTenant(tenantID)` becomes a resolver call. `GET /payments/methods` returns the identical DTO (incl. the `settles_async` field added in Stage A).
- **Settings UI** lands in the Financial logical group alongside the fee-catalog editor — resolving L0→L1→L2 with live preview, consistent with every other dimension.

The framework's `ConfigResolver[T]` caching convention (TTL + `customizations.cache.invalidate.<resolver>` NATS topic) applies to the payment-method resolver like any other.

Full staged plan (Stages A + B + C **shipped** — #633, #634; D deferred YAGNI, B1 deferred): `docs/implementation/agency/payments/payment-method-catalog-phase-2/IMPLEMENTATION_PLAN.md`. **This is the first non-fee dimension proven on the resolver end-to-end** (L0→L1→L2 read + per-tenant/country-pack write + editor).

## Country pack versioning

Per the resolved Q6: **L1 changes don't retroactively touch existing leases**. New L1 values apply to future leases only. The mechanism is explicit versioning on the country pack.

### Schema additions

`tenant.regulatory_profiles` already carries `id` (UUID, `gen_random_uuid()`), `name`, `region`, `countries`, `config`, `is_active`. Versioning adds:

```sql
ALTER TABLE tenant.regulatory_profiles
  ADD COLUMN code TEXT NOT NULL,                  -- human-readable slug ("cote_d_ivoire", "ghana")
                                                  -- SAME across versions; together with version uniquely identifies a pack
  ADD COLUMN version INTEGER NOT NULL DEFAULT 1,
  ADD COLUMN effective_from TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  ADD COLUMN superseded_at TIMESTAMPTZ,           -- non-null when retired
  ADD COLUMN superseded_by UUID REFERENCES tenant.regulatory_profiles(id);

CREATE UNIQUE INDEX uq_regulatory_profile_code_version
  ON tenant.regulatory_profiles(code, version);
```

**How a new version is created.** The `id` is a UUID assigned automatically by Postgres (`gen_random_uuid()`); the platform admin does NOT pick it. They pick the **human-readable `code`** (constant across versions, e.g. `cote_d_ivoire`) and bump the `version` integer in the new row. The migration is two statements: an `INSERT` for the new pack row (new UUID, same code, version+1) and an `UPDATE` setting `superseded_at` + `superseded_by` on the previous row.

A regulator change in Côte d'Ivoire that lifts `notary_fee` from 30,000 to 35,000 isn't an UPDATE on the existing row — it's a new row:

| id (UUID) | code | name | version | effective_from | superseded_at | config.fee_catalog[notary_fee].default_amount |
|---|---|---|---|---|---|---|
| `7f3a…` | `cote_d_ivoire` | Côte d'Ivoire | 1 | 2026-03-21 | 2026-09-01 | 30000 |
| `b1c2…` | `cote_d_ivoire` | Côte d'Ivoire | 2 | 2026-09-01 | (null) | 35000 |

Both rows remain queryable. At lease creation, the engine selects the version where `code = 'cote_d_ivoire' AND effective_from <= NOW() AND (superseded_at IS NULL OR superseded_at > NOW())` — i.e. the active version at that moment. The lease pins to the UUID (next subsection), so historical resolution always returns the exact frozen pack data even if `superseded_at` is later corrected.

### Lease pinning

Each lease records the pack version it was created against:

```sql
ALTER TABLE rental.leases
  ADD COLUMN regulatory_profile_id_at_creation UUID,
  ADD COLUMN regulatory_profile_version_at_creation INTEGER;
```

When resolving a fee code's `default_amount` for an existing lease (e.g. statement generation for a 2025-vintage lease in 2027), the resolver looks up **the pack version the lease was pinned to**, not the current active version. Contract stability — Q6's intent.

For NEW leases, the resolver uses the currently-active pack version. Agencies see the new amounts in the Settings UI; they can preview the impact on a new-lease calculator before the change takes effect.

### Tenant-level overrides survive L1 updates

If KCRA agency had `notary_fee.default_amount: 25000` set at L2, that override survives the L1 version bump — KCRA continues to charge 25,000 on new leases. The L1 change only affects tenants who don't override.

### Operator workflow for shipping a new version

| Step | What |
|---|---|
| 1 | Platform admin drafts a new pack version in a Goose migration |
| 2 | Migration inserts a new row with `effective_from = <future date>` and updates the previous version's `superseded_at` |
| 3 | Migration applies in dev/staging; an integration test creates a lease with the new pack and validates the computed first-payment |
| 4 | Affected tenants get notified (event emitted on rolling effective_from) |
| 5 | After `effective_from`, new leases use the new version automatically |

### Limits of pinning

Pinning works for amounts and rates. It doesn't work for **structural changes** like adding a new system fee code (e.g. country pack v2 introduces a new mandatory `digital_id_fee`). Such structural changes need a separate migration: new code added at the engine level, agencies are notified, future leases include it; historical leases continue without it. Documented per change.

## Answers to your specific questions

### Q1 — First payment with country-specific rules, with agency negotiability

> *"In Côte d'Ivoire: 2× monthly rent as security deposit + 2 months in advance, negotiable."*

**Concrete resolution path:**

1. **L0 (Go default)**: `{deposit_months: 0, prepaid_rent_months: 0, fee_codes: []}` — neutral baseline.
2. **L1 (`cote_d_ivoire` pack)**: `{deposit_months: 2, prepaid_rent_months: 2, fee_codes: ["agency_fee", "registration_fee", "notary_fee"]}` — the Ivorian rule, populated in the pack.
3. **L2 (tenant override)**: empty unless the agency has its own policy. A KCRA agency might say "we charge 3 months deposit, not 2" — they set `{deposit_months: 3}` in their settings; everything else inherits from L1.
4. **L3 (per-lease override)**: when an operator types up a specific lease, they can override per-lease for THAT renter. The "negotiable" piece. The UI shows the resolved value (e.g. 2 months) with an edit affordance; if the operator overrides it, that lease's `settings.payment_profile.first_payment.deposit_months = 1` (or whatever they negotiated).

For amount calculations: `first_payment_total = deposit_months × monthly_rent + prepaid_rent_months × monthly_rent + Σ(resolved_fee_codes.amount)`. The fee codes resolve through their own resolver — see Q2.

**What the platform admin does**: writes the `cote_d_ivoire` pack ONCE. Future Ivorian agencies inherit it automatically.
**What the agency does**: clicks "Edit defaults" in Settings UI → enters their values → done.
**What the operator does**: when creating a specific lease, sees the resolved values, edits per-lease if the deal differs.

No platform admin involvement after the country pack is seeded. Same flow for Ghana once the `ghana` pack is populated.

### Q2 — Custom charges added by agencies

> *"How to handle custom charges added by the agencies?"*

Two distinct cases:

**Case A: Agency adds a charge to its catalog.** Example: a luxury agency adds `pool_maintenance_fee` to their offerings. The agency's L2 fee catalog gets a new entry:

```json
{
  "code": "pool_maintenance_fee",
  "translations": {"fr": "Entretien piscine"},
  "default_amount": "10000",
  "currency": "XOF",
  "default_kind": "fixed",
  "commission_eligible": true,
  "applicability": ["recurring"]
}
```

The `applicability` field is new — it answers "where does this fee appear":
- `first_payment` — adds to first-payment composition (referenced by code in `first_payment_composition.fee_codes`)
- `renewal_payment` — adds to renewal composition; triggered by the `LeaseRenewed` domain event
- `recurring` — added to every monthly rent invoice (e.g. utility, pool maintenance)
- `one_off` — operator selects from a list when creating ad-hoc invoices (e.g. key replacement)
- `penalty` — appears on overdue / penalty-trigger events

Same fee code can have multiple applicabilities (e.g. `agency_fee` is `first_payment` only; `pool_maintenance` is `recurring`).

**Case B: Per-lease specific charge.** Example: this particular lease has `parking_space=2` so add `parking_fee × 2` to recurring. Two ways to model:

- If the charge is part of a standard catalog entry (`parking_fee` exists at L1 or L2): the lease's `settings.recurring_charges = [{code: "parking_fee", quantity: 2}]` — the entity-level override.
- If the charge is genuinely one-off: an entry in `rental.lease_recurring_charges` table (new) with the lease_id, fee_code, amount, applicability — directly attached, no resolver involved.

The catalog itself is per-tenant CRUD (extending the existing `lease_defaults.fee_catalog` API). Adding `pool_maintenance` doesn't need platform admin — agency self-serves via Settings UI.

### Q3 — Capturing these on invoices, receipts, statements (auto-generated)

> *"How can these details be captured on the invoices, receipts and statements? These are auto-generated. We also want to give the ability to the agency to override where appropriate."*

The principle: **templates iterate over the entity's actual charges, not hardcoded categories.** Template authors write generic loops over data; new fee codes appear automatically without template changes.

Today's pattern (hardcoded):
```handlebars
<tr><td>Loyer</td><td>{{lease.monthly_rent}}</td></tr>
<tr><td>Frais d'agence</td><td>{{lease.agency_fee}}</td></tr>
<tr><td>Frais de notaire</td><td>{{lease.notary_fee}}</td></tr>
{{!-- pool_maintenance won't appear unless we edit the template --}}
```

The framework pattern (data-driven):
```handlebars
{{#each invoice.line_items}}
  <tr><td>{{this.label}}</td><td>{{formatMoney this.amount this.currency}}</td></tr>
{{/each}}
<tr class="total"><td>Total</td><td>{{formatMoney invoice.total invoice.currency}}</td></tr>
```

Where `invoice.line_items` is a list of resolved fee instances with their labels (in the tenant's primary language) and amounts. New codes added by the agency at L2 automatically appear; agencies don't need to edit templates to add a new line.

**The line_items resolver** (new helper):
1. Read the entity's effective charges (lease.recurring_charges, first_payment.composition, etc.)
2. For each charge code: resolve the fee code's metadata (label, amount, kind) through `FeeCatalogResolver`
3. Compute per-line amount (fixed or percent_of_monthly_rent × monthly_rent × quantity)
4. Return list of `{code, label, amount, currency, kind}` tuples

The template only sees the resolved list. It doesn't know which fees came from L1 vs L2 vs entity override. Doesn't matter.

**Agency override of templates** stays unchanged — the existing per-tenant template system (inventory §2.4) with `based_on_template_id` references continues to work. Agencies can:
- Take the platform base template, clone via `based_on_template_id`, customize for their brand
- Their custom template uses the same `{{#each invoice.line_items}}` pattern; new fees appear without re-cloning

**Brand surfaces** (logo, colors, letterhead) come from `documents_management.brand_settings` per tenant — unchanged from today.

**Locale**: the document generation picks the template variant matching the tenant's primary language (or falls back per §6 below).

### Q4 — Commissions (incl. rent + charges + penalties + corner cases)

> *"What about commissions? There are cases where the commission is on both the rent and charges. We also have penalties that need to be accounted for."* + review comment that the simple-rate model misses corner cases at the agency level.

A flat `commission_rate × commission_base` doesn't survive contact with reality. The framework introduces a **per-category rule set** with caps/floors, a basis selector, first-period semantics, and a per-period adjustment mechanism. The whole rule set resolves through the standard 4 layers, with the engagement (owner-agency agreement) as the L3 entity.

> **Rate convention — basis points (`rate_bp`).** Throughout the rule set and the rest of the framework, rates are stored as **basis points**: 1 bp = 0.01%, so `100 bp = 1%`, `1000 bp = 10%`, `10000 bp = 100%`. Integer math avoids float drift; one decimal place below percent is enough precision for every audited use case. Same convention as `tax_rate_bp`, `late_fee_percent_bp`, etc. already in the codebase.

#### The rule set

Each layer can supply a `commission_rules` object:

```json
{
  "commission_rules": {
    "default": {
      "rate_bp": 1000,                  // 10% — applies to any category not overridden
      "basis": "collected"              // see "Basis: collected vs accrued" below
    },
    "per_category": {
      "rent": {
        "rate_bp": 1000,
        "basis": "collected",
        "include_first_period": false   // agencies often waive rent commission on the activation month
      },
      "rent_advance": {
        "rate_bp": 0                    // typically not commission-bearing (it's prepaid future rent)
      },
      "recurring_charge": {
        "rate_bp": 500                  // 5% on parking, utilities, etc.
      },
      "onboarding_fee": {
        "rate_bp": 10000                // 100% — agency keeps onboarding fees entirely
      },
      "penalty": {
        "rate_bp": 0                    // no commission on penalties by default
      },
      "deposit": {
        "rate_bp": 0                    // never on refundable deposits
      },
      "adjustment": {
        "rate_bp": 0                    // manual credits/debits don't move commission
      }
    },
    "caps": {
      "min_per_period_amount": "50000",  // floor; agency takes at least this much per period
      "min_per_period_currency": "XOF",
      "max_per_period_amount": null,     // no ceiling
      "applies_to_categories": ["rent", "recurring_charge"]  // categories the cap applies to
    },
    "rounding": "to_nearest_unit"        // rounding policy for the computed commission
  }
}
```

#### Basis: collected vs accrued

| Basis | When commission is earned |
|---|---|
| `collected` (cash basis) | When the renter actually pays — including partial payments (proportional commission) |
| `accrued` (accrual basis) | When the charge is due — regardless of collection |

`collected` is the safe default. `accrued` matches some markets' accounting conventions but creates exposure if renters default. The choice is per-category — common to use `collected` for rent + `accrued` for onboarding fees that are collected upfront anyway.

#### Per-period adjustments

Some periods need a manual override that isn't a rule change — owner negotiated a waiver, agency credited the renter, regulatory rebate, etc. Modeled as explicit rows in a new table:

```sql
CREATE TABLE financial.commission_adjustments (
    id                  UUID PRIMARY KEY,
    tenant_id           UUID NOT NULL,
    engagement_id       UUID NOT NULL,
    period_start        DATE NOT NULL,
    period_end          DATE NOT NULL,
    adjustment_type     TEXT NOT NULL,    -- 'waiver' | 'addition' | 'override'
    amount              NUMERIC,
    currency            VARCHAR(3),
    reason              TEXT NOT NULL,    -- audit; required
    created_by          UUID NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (engagement_id, period_start, period_end, adjustment_type)
);
```

The commission engine computes the rule-based commission per period, then applies pending adjustments. Audit trail per Q7.

#### How the layers stack for an engagement

The most common case: tenant publishes a commission policy at L2; specific engagements at L3 deviate per owner.

Resolution order for the rule set:
1. **L0**: `default.rate_bp: 0`, no per-category, no caps. Neutral baseline.
2. **L1 (country pack)**: typical market rates — CI pack might set `default.rate_bp: 1000` and `per_category.onboarding_fee.rate_bp: 10000`.
3. **L2 (tenant)**: agency's published policy — overrides L1 categories or rates.
4. **L3 (engagement)**: per-owner agreement — sometimes "this owner takes 8% instead of 10%, and waives commission on parking entirely".

Merge semantics: deep merge of `per_category` (later layer's category overrides earlier); whole-object replacement for `default`, `caps`, `rounding` (later layer's value replaces earlier).

#### Computation (worked example)

KCRA agency, with a Côte d'Ivoire L1 pack, has:

| Layer | What's set |
|---|---|
| L0 | `default.rate_bp: 0` |
| L1 (`cote_d_ivoire` v2) | `default.rate_bp: 1000`, `per_category.rent.include_first_period: false`, `per_category.onboarding_fee.rate_bp: 10000`, `per_category.penalty.rate_bp: 0` |
| L2 (KCRA tenant) | `per_category.recurring_charge.rate_bp: 500` (Ivorian default if set; otherwise inherits) |
| L3 (engagement with owner X) | `default.rate_bp: 800` (this owner negotiated 8%) |

Resolved rule set:
- Default: 8% (L3 overrides L1)
- Rent: 8% (L3 default applies since no per-category L3 override for rent) — but `include_first_period: false` inherited from L1
- Recurring charges: 5% (L2 sets this; L3 doesn't override)
- Onboarding fees: 100% (L1 sets this; not overridden downstream)
- Penalties: 0% (L1)
- Caps: none (no layer sets caps)

For period 3 (a non-first month, so rent counts):
- Rent collected: 150,000 XOF → commission: 150,000 × 0.08 = 12,000 XOF
- Parking fee collected: 10,000 XOF → commission: 10,000 × 0.05 = 500 XOF
- Late fee collected: 5,000 XOF → commission: 5,000 × 0 = 0 XOF
- **Total commission**: 12,500 XOF

For period 1 (activation month):
- Onboarding fees collected: 105,000 XOF → commission: 105,000 × 1.00 = 105,000 XOF (agency keeps all)
- Rent (`include_first_period: false` → no commission this period) → 0
- Security deposit (`per_category.deposit.rate_bp: 0`) → 0
- **Total commission for activation month**: 105,000 XOF

Then apply any pending commission_adjustments rows. Result is the period's commission amount, persisted on the owner's account.

#### Corner cases addressed

| Corner case | Where in the model |
|---|---|
| Different commission per charge type | `per_category` map |
| Commission on rent + charges + nothing on penalties | Default ruleset (L1 supplies sensible per-category defaults) |
| Floor (agency must earn at least X) | `caps.min_per_period_amount` |
| Ceiling | `caps.max_per_period_amount` |
| Cash vs accrual basis | `basis` per category |
| First-period waiver | `per_category.<x>.include_first_period: false` |
| Partial payment | Built into `basis: collected` (commission scales with collected portion) |
| Manual one-off waiver | `commission_adjustments` row, type `waiver` |
| Owner-specific commission rate | L3 engagement override |
| Commission on late fees specifically | `per_category.penalty.rate_bp` (set to non-zero if desired) |
| Tiered commission (e.g. higher rate above threshold) | Out of scope for v1; modeled as a future `per_category.<x>.tiers` array |
| Commission on disbursement vs receipt timing | `basis: collected` + the cash flow happens when the renter pays; commission accrues at that moment |

#### Tiered rates + lease-type variants

Two extension dimensions are first-class in the rule set, not deferred. Both are common asks from agencies and central to the platform's adoption story.

**Per-lease-type variants.** A residential and a commercial lease on the same portfolio can have different commission terms. Each `per_category` entry can declare per-lease-type overrides:

```json
{
  "per_category": {
    "rent": {
      "rate_bp": 1000,
      "basis": "collected",
      "include_first_period": false,
      "per_lease_type": {
        "commercial": {
          "rate_bp": 800,
          "include_first_period": true
        },
        "industrial": {
          "rate_bp": 600
        }
      }
    }
  }
}
```

Resolution: for a lease of type `residential`, use the outer values directly. For a `commercial` lease, look up `per_lease_type.commercial` and overlay it on the outer values (per-field overrides; fields not set in the lease-type block inherit from the outer category). For lease types with no specific override, inherit from the outer values.

Lease type comes from `rental.leases.lease_type` — already an enum field (`residential`, `commercial`, `industrial`, etc.). The framework respects whatever values are in that enum; agencies don't define lease types in their settings.

**Tiered rates within a category.** Some agencies use threshold-based rates: 10% on the first 1M XOF per period, 8% above that. The `tiers` array describes the breakpoints:

```json
{
  "per_category": {
    "rent": {
      "rate_bp": 1000,
      "basis": "collected",
      "tier_scope": "per_period",
      "tiers": [
        {
          "threshold_amount": "1000000",
          "threshold_currency": "XOF",
          "rate_bp": 1000
        },
        {
          "threshold_amount": null,
          "rate_bp": 800
        }
      ]
    }
  }
}
```

Reading:
- The OUTER `rate_bp: 1000` is a fallback / "single-tier" rate. Used when `tiers` is omitted or empty.
- When `tiers` is present, the outer `rate_bp` is ignored and the tier table is the authoritative rate ladder.
- Each tier has `threshold_amount` (above which the NEXT tier's rate kicks in) and `rate_bp` (the rate THIS tier earns).
- The last tier's `threshold_amount: null` means "no upper limit — the rest of the collected amount uses this rate."
- `tier_scope` controls how the threshold is measured:
  - `per_period` (default): tier resets each rent period (each month for monthly cadence)
  - `annual`: tier accumulates across the calendar year (or anchored year per the country pack)
  - `lifetime`: tier accumulates across the lifetime of the engagement (rarely used; for long-term portfolio agreements)

**Combining the two.** Tiers can live inside a `per_lease_type` block — commercial leases can have their own tier table independent of residential. The structure is:

```json
{
  "per_category": {
    "rent": {
      "rate_bp": 1000,                     // fallback
      "tier_scope": "per_period",
      "tiers": [                            // residential default
        {"threshold_amount": "1000000", "threshold_currency": "XOF", "rate_bp": 1000},
        {"threshold_amount": null, "rate_bp": 800}
      ],
      "per_lease_type": {
        "commercial": {
          "tier_scope": "per_period",
          "tiers": [
            {"threshold_amount": "5000000", "threshold_currency": "XOF", "rate_bp": 800},
            {"threshold_amount": null, "rate_bp": 600}
          ]
        }
      }
    }
  }
}
```

#### Computation with tiers (worked example)

KCRA's residential rule: 10% up to 1M XOF/period, then 8%. Engagement collects 1,400,000 XOF in rent this period.

```
Tier 1 (≤1,000,000): 1,000,000 × 0.10 = 100,000 XOF
Tier 2 (>1,000,000): 400,000 × 0.08 = 32,000 XOF
Total commission on rent: 132,000 XOF
```

If the same engagement is commercial with the commercial tiers (8% up to 5M, then 6%): the full 1,400,000 is under 5M so it all earns 8% → 112,000 XOF. The lease-type override changes both the absolute rates AND the tier breakpoints.

#### Who pays the commission — `payer` field per rule

A commission rule entry can declare which party bears the commission. Most commonly the owner pays from collected funds (the rate is netted out of the disbursement), but for some products — especially the **leasing commission** (one-off, lease signing) — markets and individual deals split it differently.

```json
{
  "per_category": {
    "onboarding_fee": {
      "rate_bp": 10000,                 // 100% of onboarding fees go to commission
      "payer": "renter"                 // the renter pays — added to first-payment invoice
    },
    "rent": {
      "rate_bp": 1000,
      "payer": "owner"                  // default — netted from disbursement
    },
    "leasing_commission_advance": {     // a per-engagement one-off
      "rate_bp": 5000,
      "payer": "shared",
      "payer_split": {
        "owner": 0.5,
        "renter": 0.5
      }
    }
  }
}
```

The `payer` field is enum: `owner` | `renter` | `shared`. When `shared`, `payer_split` must be supplied (fractions summing to 1.0; the resolver validates).

Resolution implications:
- `payer: "owner"` → commission is computed at collection, netted from the disbursement to the owner. No renter-facing line item.
- `payer: "renter"` → commission appears as a line item on the renter's invoice (typically the first-payment invoice for one-off commissions like leasing), category `onboarding_fee` or similar. Collected directly from renter.
- `payer: "shared"` → both: a line on the renter's invoice for the renter's share, plus a netted deduction from the owner's disbursement for the owner's share.

This answers the common Ivorian variant: "agency fee is paid by the renter, but a portion of rent commission netted from the owner". Two different `payer` settings on two different categories.

**Default per category** (when `payer` is omitted in the rule and not set in any layer): falls back to `owner` for rent / recurring / penalty / deposit / adjustment categories; falls back to `renter` for `onboarding_fee` category (matching the most common market convention). The country pack can shift this default per market.

L3 (engagement) can override the payer per category — useful when a specific owner accepts to absorb what the agency normally bills to the renter (a sweetener for a renter), or vice versa.

#### Multi-engagement aggregation (out of scope for v1)

The `tier_scope` field describes aggregation WITHIN an engagement. A separate question: should tiers aggregate ACROSS engagements (e.g. a multi-property owner gets the higher tier rate on each property's first 1M individually, OR on combined portfolio gross)? v1 says per-engagement only. Multi-engagement aggregation is a future extension; tracked in resolved-decisions as a deferral.

#### What this replaces

The existing `commission_rate` + `commission_base` simple fields on engagement / settings remain as **migration sources** but become read-only after migration. New code reads from `commission_rules`. Existing simple values map to:

```
commission_rate: 1000  →  commission_rules.default.rate_bp: 1000
commission_base: "rent_only"  →  commission_rules.per_category.{deposit,onboarding_fee,recurring_charge,penalty,adjustment}.rate_bp: 0
```

A migration script generates the rule object for every existing engagement; downstream code switches over.

## Payment allocation policy

When a payment arrives, it has to be applied to one or more invoice lines. The decision isn't obvious in three common cases:

- **Partial payment.** Renter pays 200,000 against a 350,000 invoice that has rent (300,000) + late fee (50,000). Does the 200,000 apply to rent first, late fee first, or pro-rata?
- **Overpayment.** Renter pays 400,000 against a 350,000 invoice. The 50,000 excess goes to credit balance (next section) — but the framework must materialize that decision in the ledger.
- **Multi-invoice payment.** Renter pays 800,000 with three outstanding invoices (June, July, August at 300,000 each). Does the payment land on the oldest first (FIFO), the newest first, operator-chosen?

Different agencies have different conventions, and some markets have regulatory preferences (e.g. "must apply to oldest debt first"). This is a per-tenant policy that resolves through the standard 4 layers.

### The policy shape

```json
{
  "payment_allocation": {
    "default_strategy": "fifo_by_due_date",
    "within_invoice_priority": [
      "penalty",
      "recurring_charge",
      "rent",
      "rent_advance",
      "onboarding_fee",
      "deposit",
      "adjustment"
    ],
    "overpayment_handling": "credit_balance",
    "allow_operator_override": true
  }
}
```

| Field | Choices | Meaning |
|---|---|---|
| `default_strategy` | `fifo_by_due_date` / `lifo_by_due_date` / `operator_directed` | Which invoice the payment lands on first when multiple are outstanding |
| `within_invoice_priority` | ordered list of categories | When a payment partially covers an invoice, which line items get paid first. Default order above prefers retiring penalties first (some agencies prefer rent first; both reasonable) |
| `overpayment_handling` | `credit_balance` / `reject` / `prompt_operator` | What happens to the surplus |
| `allow_operator_override` | bool | If true, operator can override the strategy per payment via the UI. If false, the policy is binding |

### Resolution layers

- **L0**: `fifo_by_due_date`, `penalty → recurring → rent → ...`, `credit_balance`, `allow_operator_override: true`. Conservative defaults.
- **L1 (country pack)**: market-specific overrides. E.g. some markets mandate "oldest debt first" with no operator override.
- **L2 (tenant)**: agency policy. Most agencies leave the L1 defaults; some specifically configure "rent first, then penalties" to maximize cash flow on rent.
- **L3 (entity)**: rarely used. A specific lease could pin its allocation policy via `lease.settings.payment_allocation`. More common is per-payment operator override at runtime (governed by `allow_operator_override`).

### Operator override at the payment record

When `allow_operator_override: true`, the payment recording UI surfaces the resolved policy's choice + an "override" button. If the operator overrides, the override carries a reason (free-text) and is captured by §"Operator overrides — runtime adjustments with audit" below.

### Allocation in the data model

The payment-to-line linkage lives in an `allocations` join table — one payment can hit many line items, one line item can be partially covered by many payments:

```sql
CREATE TABLE financial.payment_allocations (
    id              UUID PRIMARY KEY,
    tenant_id       UUID NOT NULL,
    payment_id      UUID NOT NULL REFERENCES financial.payments(id),
    invoice_line_id UUID NOT NULL REFERENCES financial.invoice_lines(id),
    amount          NUMERIC NOT NULL,
    currency        VARCHAR(3) NOT NULL,
    allocated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    strategy_used   TEXT NOT NULL,                  -- 'fifo_by_due_date' | 'operator_override' | ...
    override_reason TEXT,                            -- non-null when strategy_used='operator_override'
    allocated_by    UUID                             -- user_id when operator-driven; NULL when auto
);
```

This is the source-of-truth for "what did this payment pay for". Receipts, statements, and ledger entries all derive from it.

## Renter credits and overpayments

Overpayment handling is **already implemented** in the codebase; the framework's contribution here is narrower than v5 implied — it formalizes the tenant-default policy + consumption rules, not the underlying mechanics. Recording this accurately because the gap is smaller than the v5 draft suggested.

### What already exists

The runtime path is in place:

| Component | Location | Behavior |
|---|---|---|
| `OverpaymentPolicy` enum | `internal/modules/rental/domain/applications.go:87` | Two values: `apply-to-next` (excess goes to next-period row) and `hold-as-credit` (excess parked on lease credit balance) |
| `Lease.HoldCredit()` / `Lease.DrainCredit()` | `internal/modules/rental/domain/lease_credit.go` | Add / consume credit; cross-currency rejected; receipt IDs recorded |
| `rental.leases.credit_balance` JSONB column | (lease aggregate) | Persists `LeaseCredit{Amount, SourceReceiptIDs[]}` |
| `PaymentService.ProcessPaymentWithOverpayment` | `internal/modules/rental/application/services/payment_service.go:1066` | Caps the first application at remaining; routes excess by policy |
| `RecordPaymentModal.vue` overpayment UI | `frontend/maagi-ui/src/features/leases/components/RecordPaymentModal.vue` | Detects excess, prompts operator with the two-option radio (matching the enum exactly) |

The screenshot of "Record Payment Received" with the warning *"Payment exceeds amount due — Apply the excess to the next scheduled period / Hold the excess as credit on the lease"* is the existing flow at work.

### What the framework adds

Today the policy choice is **per-payment, operator-decided every time**. There's no tenant default — every operator picks again on every overpayment. Two small extensions:

**1. Tenant default policy.** A field on `TenantSettings.LeaseDefaults` (existing struct, see §1.7 of inventory):

```go
type LeaseDefaults struct {
    // ... existing fields (PaymentProfile, FeeCatalog, ...) ...

    // New (v6)
    DefaultOverpaymentPolicy rentalDomain.OverpaymentPolicy `json:"default_overpayment_policy,omitempty"`
    // Empty string → no default (UI keeps showing the choice every time, matching today's behavior).
    // 'apply-to-next' or 'hold-as-credit' → UI defaults the radio + can be configured to auto-apply
    //   without prompting on overpayments below a threshold.
    OverpaymentAutoApplyBelowAmount   *string `json:"overpayment_auto_apply_below_amount,omitempty"`
    OverpaymentAutoApplyBelowCurrency *string `json:"overpayment_auto_apply_below_currency,omitempty"`
}
```

The resolver order is unchanged from §"The architectural principle: 4-layer resolution" — country pack default → tenant default → entity (`rental.leases.settings`) override → per-payment operator choice.

**2. Consumption rules for `hold-as-credit`.** Today `DrainCredit` is called from a single code path (recurring matcher), so the consumption order is implicit. As more invoice paths begin consuming credit (statement-driven invoices, ad-hoc invoices, renewal invoices), the framework needs an explicit consumption-priority spec on `LeaseDefaults`:

```go
type LeaseDefaults struct {
    // ...
    CreditConsumptionPriority []string `json:"credit_consumption_priority,omitempty"`
    // Ordered category list, default: ["rent", "recurring_charge", "penalty"].
    // 'deposit' and 'onboarding_fee' are NOT default-eligible — some markets bar
    // using held credit to satisfy refundable balances. Agencies opt in.
    CreditRefundFloorAmount         *string `json:"credit_refund_floor_amount,omitempty"`
    CreditRefundFloorCurrency       *string `json:"credit_refund_floor_currency,omitempty"`
    CreditRefundRequiresApproval    bool    `json:"credit_refund_requires_approval,omitempty"`
}
```

When the recurring matcher (or any new path) calls `DrainCredit` against a multi-line invoice, the consumption resolver walks the line items in category-priority order and drains up to the available balance per line.

### What does NOT change

- No new tables. `rental.leases.credit_balance` JSONB stays as is.
- `OverpaymentPolicy` enum stays as is.
- `Lease.HoldCredit/DrainCredit` signatures stay as is.
- The two-option UI radio stays — when the tenant sets a default, the radio is pre-selected (still editable); when an auto-apply threshold is set + the overpayment is under it, the radio + the warning banner are suppressed for sub-threshold overpayments and the policy is applied silently (audit row still written via the existing path).

### Audit-trail invariant fit

`Lease.HoldCredit` already records `SourceReceiptIDs[]` on the credit balance. The framework adds two events the audit-trail invariant verifies presence of:

- `RenterCreditCreated` — emitted when `HoldCredit` is called (carries source receipt, amount, applied policy, policy source = `country|tenant|entity|operator`)
- `RenterCreditApplied` — emitted when `DrainCredit` is called (carries consumed amount, target invoice/line, priority used)

These slot into the §"Minimum event set" table without changing the factory contract; the existing services emit them as a small addition to their existing event publication.

### Receipt rendering (unchanged from existing path)

Receipts for invoices that consumed credit already render the applied-credit line in `PaymentReceiptFactory`. The framework's snapshot rule from §"Foundational invariants" applies — the rendered text is frozen at generation, so future policy changes don't retroactively alter how the receipt reads.

## Operator overrides — runtime adjustments with audit

Distinct from L3 configuration overrides (which set lease-level defaults), an **operator override** is a *runtime* edit to a generated document or computation — an operator on the floor adjusting an invoice line, a finance manager waiving a late fee, an agency owner approving a one-off rent reduction.

These exist because reality doesn't always match policy: a renter's payment was delayed by a bank holiday and the agency owner waives the late fee; an operator typo on a fee amount needs correcting before the invoice goes out; a one-off promotional discount needs to be applied to this specific invoice only.

### What the framework guarantees

Every operator override:

1. **Requires a reason.** Free-text. Not optional. UI enforces; API rejects empty.
2. **Captures (original, new, reason, user, timestamp)** in a single audit row. The original value is preserved exactly so "what would this have been" is queryable.
3. **Flows through approval workflow** (see next section) when above per-action thresholds. Sub-threshold overrides are applied immediately; above-threshold overrides queue for the configured approver.
4. **Emits a domain event.** `InvoiceLineOverridden`, `LateFeeWaived`, `RentAdjustedOneOff`, etc. — the audit-trail invariant verifies presence.

### The schema

```sql
CREATE TABLE financial.operator_overrides (
    id               UUID PRIMARY KEY,
    tenant_id        UUID NOT NULL,
    -- What was overridden — polymorphic via two columns
    target_kind      TEXT NOT NULL,                 -- 'invoice_line' | 'commission' | 'penalty' | 'disbursement' | ...
    target_id        UUID NOT NULL,                 -- the row on the target table
    field_path       TEXT NOT NULL,                 -- e.g. 'amount', 'due_date', 'waived'
    -- The override itself
    original_value   JSONB NOT NULL,                -- snapshot at override time — never changes
    new_value        JSONB NOT NULL,
    reason           TEXT NOT NULL,
    -- Who / when
    created_by       UUID NOT NULL REFERENCES user_management.users(id),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    -- Approval linkage (when threshold-bound)
    approval_id      UUID REFERENCES tenant.pending_approvals(id),
    approved_at      TIMESTAMPTZ,                   -- non-null once the approval is granted
    -- Reversal (operators can reverse their overrides; the reversal is its own row)
    reversed_at      TIMESTAMPTZ,
    reversed_by      UUID REFERENCES user_management.users(id),
    reversal_reason  TEXT
);
```

### Three categories of override

| Category | Examples | Approval required? |
|---|---|---|
| **Correction** | Operator typo on amount; wrong fee code attached; corrected before invoice issued | Usually sub-threshold; applied immediately. Audit row written. |
| **Discretion** | Late fee waiver; one-off rent discount; goodwill credit | Often above-threshold per tenant approval policy. Flows through the queue. |
| **Force-majeure** | Bank-holiday late-payment forgiveness applied across many leases | Triggered by a separate bulk-action workflow; each affected line item gets an operator_overrides row tagged with the campaign id |

### What an operator override is NOT

- **Not a policy change.** Editing the commission rate in Settings is L2 config (versioned, applies to new periods/leases). An operator override doesn't touch settings; it adjusts a *single computed value* on a *single document or line*.
- **Not a document re-render.** The override edits the line; the invoice is reissued (new version, new number); the original document remains in storage with its snapshot.
- **Not a ledger UPDATE.** The override generates a *new* ledger entry (reversal + replacement); the original entry is preserved per the append-only contract.

### UI surface

In the invoice detail view (operator role): each line item has a small edit affordance. Clicking opens a modal asking for the new value + reason. The modal shows: "Original: 50,000 XOF → New: 25,000 XOF — Reason: [free-text required]". Submit either applies immediately (sub-threshold) or queues for approval (above-threshold) — the modal makes which one it is explicit before submission.

### Worked example

Operator notices the July invoice for renter Diallo has a 25,000 cleaning fee but the property doesn't get cleaning. Edit → "Original: 25,000 → New: 0 → Reason: Cleaning not part of this lease (added by mistake)". Tenant's approval policy says cleaning-fee waivers below 50,000 don't need approval. Override applies. Invoice is reissued as INV-202607-0042-A; original INV-202607-0042 keeps its snapshot. A `InvoiceLineOverridden` event fires; the audit trail captures the (original, new, reason, user, timestamp).

Next month, finance team is reconciling and wants to know "why was line X zero?" — they query `operator_overrides WHERE target_id = INV-line-uuid` and get the full provenance.

## Approval workflow framework

> **Superseded in part (2026-11-14).** Policies are registry knobs in the `approvals` config group, not the
> `tenant.approval_policies` table below; the shared `pending_approvals` queue is deferred. The action list, flow
> and "no L3" rule still hold. See [`create-lease-ux-consolidation.md`](../agency/leases/create-lease-ux-consolidation.md) §6.

Several operational actions in the platform need owner approval above a threshold. The framework introduces a generic approval mechanism rather than bolting per-action approval flags onto individual modules. One queue, one UI surface, configurable per tenant.

### Actions that flow through the approval framework

| Action type | Default threshold trigger | Typical approver role |
|---|---|---|
| `commission_adjustment` | Any waiver or addition > X% of expected commission | `agency_owner` |
| `lease_termination` | Early termination (before end_date) | `agency_owner` |
| `property_expense` | Single expense > X amount | `agency_owner` or `finance_manager` |
| `refund_to_renter` | Refund > X amount | `agency_owner` |
| `rate_change_on_active_lease` | Mid-lease rate change > X% variance | `agency_owner` |
| `late_fee_waiver` | Waiver > X amount | `finance_manager` |
| `owner_discretionary_credit` | Any | `agency_owner` |
| `commission_rule_change` | Any change to `commission_rules` | `agency_owner` (self — but logged) |
| `fee_catalog_default_amount_change` | Change > X% | `agency_owner` |

The list isn't exhaustive — modules opt into the approval framework by declaring their action type + threshold predicate. New actions can be added without changing the approval machinery.

### Schema

```sql
-- Tenant-level policy: which actions require approval, at what threshold, by whom
CREATE TABLE tenant.approval_policies (
    id                            UUID PRIMARY KEY,
    tenant_id                     UUID NOT NULL,
    action_type                   TEXT NOT NULL,                -- e.g. 'commission_adjustment', 'lease_termination'
    threshold_predicate           JSONB NOT NULL DEFAULT '{}',  -- e.g. {"amount_gt": "100000", "currency": "XOF"} or {"percent_variance_gt": 5}
    approver_role_slug            TEXT NOT NULL,                -- e.g. 'agency_owner', 'finance_manager'
    auto_approve_below_threshold  BOOLEAN NOT NULL DEFAULT true,
    require_requester_reason      BOOLEAN NOT NULL DEFAULT true,
    require_approver_note         BOOLEAN NOT NULL DEFAULT false,
    is_active                     BOOLEAN NOT NULL DEFAULT true,
    created_at                    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at                    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, action_type)
);

-- Queue: pending + decided approvals
CREATE TABLE tenant.pending_approvals (
    id                       UUID PRIMARY KEY,
    tenant_id                UUID NOT NULL,
    action_type              TEXT NOT NULL,
    target_entity_type       TEXT,                          -- 'engagement', 'lease', 'property', etc.
    target_entity_id         UUID,                          -- the specific entity the action targets
    payload                  JSONB NOT NULL,                -- the proposed action's full details
    threshold_evaluation     JSONB NOT NULL,                -- how it crossed the threshold (snapshot of the predicate eval)
    requested_by             UUID NOT NULL,
    requested_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    requested_reason         TEXT,                          -- required if policy.require_requester_reason
    status                   TEXT NOT NULL,                 -- 'pending' | 'approved' | 'rejected' | 'expired'
    decided_by               UUID,
    decided_at               TIMESTAMPTZ,
    decision_note            TEXT,                          -- required if policy.require_approver_note
    expires_at               TIMESTAMPTZ,                   -- optional; policy-configurable expiry
    CHECK (status IN ('pending', 'approved', 'rejected', 'expired'))
);

CREATE INDEX idx_pending_approvals_tenant_status_role
    ON tenant.pending_approvals (tenant_id, status)
    WHERE status = 'pending';
```

### Flow

1. **Operator initiates action** via existing module UI (e.g. operator clicks "Adjust commission" on a period).
2. **Module evaluates the threshold predicate** from `approval_policies` for that `action_type` against the action's payload. If the predicate doesn't trigger (e.g. amount below threshold), action proceeds normally — no approval needed.
3. **If threshold triggers**: instead of executing the action, the module writes a `pending_approvals` row with the full payload + the threshold evaluation snapshot. The operator sees "Submitted for approval" in the UI.
4. **Approver (e.g. agency_owner) sees the pending item** in the dashboard approvals queue. The queue renders all pending items across action types in a single list, sorted by `requested_at`. Each item shows the action description, the threshold that triggered, the requester's reason, and approve/reject buttons.
5. **Approver decides.** On `approve`, a domain event `approval.decided` is emitted; the originating module subscribes and executes the originally-proposed action with the approved status. On `reject`, the action is dropped; the requester sees the rejection note.
6. **Audit log** captures the full lifecycle: request, decision, action execution. Standard `audit.audit_events` pattern.

### Why threshold predicates are JSONB, not typed columns

The space of predicates is open-ended: amount-based, percent-variance-based, count-based ("more than N adjustments this period"), date-window-based ("any termination > 6 months from start"), or combinations. Modeling these as columns would lock in a small subset; JSONB with a documented predicate vocabulary lets each module declare what it understands without schema churn.

The predicate vocabulary v1:
- `amount_gt`, `amount_lt`, `amount_currency` — numeric amount thresholds
- `percent_variance_gt`, `percent_variance_lt` — relative variance from expected
- `count_in_period_gt` — frequency-based
- `days_remaining_lt` — date-window-based
- `any: true` — always trigger (no threshold; every action of this type needs approval)

Modules implement their predicate evaluators; framework provides shared helpers for the common shapes.

### Layering: where does approval policy resolve?

`approval_policies` is per-tenant (L2). L0/L1 supply default policies — a country pack might require approval on any termination in jurisdictions where eviction is regulated (`lease_termination: {any: true}`); the tenant inherits unless they explicitly override.

L3 (per-engagement override) is **not supported** for approval policies — an engagement-specific approval rule would let owners game thresholds. Approval policy is tenant-wide.

### Dashboard surface

A new section on the agency owner's dashboard renders the pending approvals queue:

```
┌─ Pending Approvals (5) ───────────────────────────────────────┐
│                                                                │
│ Commission waiver — Owner: K. Mensah                          │
│   Period: 2026-06  Amount: 75,000 XOF  Reason: "Tenant promo"│
│   Requested by: A. Diallo (Finance Manager) — 2 hours ago    │
│   [ Approve ]  [ Reject ]                                    │
│                                                                │
│ Lease termination — Property: Riviera Apt 4B                  │
│   Effective: 2026-07-15 (4 months early)                     │
│   Requested by: M. Kone (Property Agent) — 5 hours ago       │
│   Reason: "Tenant relocation, mutual agreement"              │
│   [ Approve ]  [ Reject ]                                    │
│                                                                │
│ ...                                                            │
└────────────────────────────────────────────────────────────────┘
```

Implementation: a single Vue component that reads `pending_approvals WHERE tenant_id = me AND status = 'pending'`, polymorphically renders each row based on `action_type`. New approvable actions plug in by registering a renderer component.

### Notification

When a `pending_approvals` row is created, a notification fires to the approver via the standard notification pipeline (channel per the user's preferences). Same for decision events back to the requester. Uses the existing notification infrastructure; framework just emits the events.

### Examples of approval policy in practice

| Policy entry | Effect |
|---|---|
| `{action_type: "commission_adjustment", predicate: {amount_gt: "50000", currency: "XOF"}, approver: "agency_owner"}` | Waivers above 50K XOF need owner approval; below = self-serve |
| `{action_type: "lease_termination", predicate: {any: true}, approver: "agency_owner"}` | Every termination needs owner approval, regardless of amount |
| `{action_type: "property_expense", predicate: {amount_gt: "500000"}, approver: "finance_manager"}` | Expense > 500K XOF needs Finance approval |
| `{action_type: "rate_change_on_active_lease", predicate: {percent_variance_gt: 10}, approver: "agency_owner"}` | Mid-lease rate change > 10% variance needs owner approval |

For tenants that don't configure a policy for an action type, the default is **self-serve** (no approval needed). Adding approvals is opt-in.

## Logical groupings of configurations

The 4-layer model (L0-L3) is the **technical resolution mechanism** — how a value is computed at runtime. It's not the right organization for the human-facing Settings UI, for permission scoping, or for audit-trail filtering. Those need a **business-domain grouping** layered orthogonally.

The framework defines 6 logical groups. Every customizable knob (every row of the "Which layers can override which knobs" table) belongs to exactly one group:

### Group A — Financial

Money in, money out, who collects what.

| Knob | Layers | Notes |
|---|---|---|
| Currency | L1 / L2 | Per tenant |
| Tax rates | L1 / L2 / per-transaction | Single-rate model in v1; tiered tax brackets deferred |
| Fee catalog (codes + default amounts + commission eligibility) | L1 / L2 | Agencies add custom codes |
| First-payment composition (deposit months, prepaid months, fee codes) | L1 / L2 / L3 | Per-lease "negotiable" |
| Payment profile (cadence, due day, basis, grace days, late fee) | L1 / L2 / L3 | Per-lease overrides |
| Payment methods enabled | L1 / L2 | Phase 2 of payment catalog |
| Commission rules (per-category rates, tiers, per-lease-type, caps, basis) | L1 / L2 / L3-per-engagement | The big one |
| Commission adjustments (per-period waivers/additions) | L3 only | Per-period mutations |
| Numbering schemes — invoice, statement | L1 / L2 | Per-tenant accounting format |

### Group B — Legal & Regulatory

What the platform enforces because the law says so.

| Knob | Layers |
|---|---|
| Activation gates (signed_at_required, first_payment_required, date_window_enforced) | L1 / L2 (subject to D4) |
| Address schema (required vs optional fields) | L1 (not L2-overridable) |
| Regulatory profile assignment | L1 (immutable post-creation) |
| Country (`tenant.organizations.country`) | L1 (immutable post-creation) |
| Document compliance flags (e.g. mandatory clauses in lease contracts) | L1 |
| Eviction notice periods | L1 (where regulated) |
| Lease term minimums/maximums | L1 (where regulated) |

### Group C — Operations

The day-to-day knobs that affect workflow execution.

| Knob | Layers |
|---|---|
| Notification channel preferences per notification type | L1 / L2 |
| Universal scheduler — agency-created Schedules | L2 |
| Lease activation policy (within country gates) | L2 / L3 |
| Lease numbering scheme | L1 / L2 |
| Recurring fee defaults per category | L1 / L2 |
| Auto-deliver statements toggle | L2 |
| Owner statement attribution mode (clearance vs deposit) | L2 |
| Approval policies (which actions, what threshold, who approves) | L1 / L2 |

### Group D — Identity & Access

Who can do what.

| Knob | Layers |
|---|---|
| Role definitions (permissions, hierarchy) | L0 (templates) / L2 (per-tenant CRUD) |
| User-role assignments | L2 (per user) |
| Departments | L2 |
| UI profiles | L0 (fixed enum) / via primary role |
| Self-signup allow | L2 |

### Group E — Branding & Communication

How the tenant appears to its owners + renters.

| Knob | Layers |
|---|---|
| Branding (logo, colors, letterhead, fonts) | L2 |
| Document templates (HTML/Handlebars) | L0 (base) / L2 (clone-and-edit) |
| Primary language | L1 / L2 |
| Supported languages | L2 (informational) |
| Date format, number format, address format | L1 / L2 |
| Phone country code default | L1 / L2 |
| Notification email "from" name / address | L2 |

### Group F — Approvals & Audit

Who reviews what + the audit trail.

| Knob | Layers |
|---|---|
| Approval policies | L1 / L2 (covered in Group C operationally; here for governance focus) |
| Pending approvals queue | L3 (per action; per tenant view) |
| Audit retention overrides | L0 (platform default; rarely L1) |
| Required-reason policies (which actions need a written rationale) | L1 / L2 |

### Why this grouping matters

**Settings UI navigation.** Six tabs (or sidebar sections) in the agency owner's Settings page, one per group. Each tab houses the knobs that group owns. Today's MAAGI Settings page is fragmented (some financial knobs under "Configuration", some under specific module pages); the grouping is the navigation contract.

**Permission scoping.** A `finance_manager` role gets `settings:financial:edit`. A `legal_manager` gets `settings:legal:read` (with edits requiring `agency_owner`). The grouping is the permission boundary — much cleaner than per-knob permissions.

**Audit filtering.** `audit_events.payload.group = 'financial'` lets the owner filter the audit log to "what changed in financial settings this month" without knowing the underlying field paths.

**Discoverability.** A new agency operator landing on the Settings page sees six clearly-labelled categories rather than a flat list of 50 knobs.

**Change-event grouping.** The `tenant.settings.updated` domain event carries the group: downstream consumers can filter by group rather than parsing JSONB paths.

### Knobs that span groups

A few knobs are inherently cross-group. The framework's choice: pick the **primary group** based on what an owner would intuitively look for. Examples:

- **Approval policies** logically belong to both Operations (they affect workflow) and Approvals (they are the governance layer). Primary group: Operations. Approvals tab shows them too, but the edit/owner action stays in Operations.
- **Document templates** could be Branding (visual) or Legal (contract language). Primary: Branding for letterhead/styling; Legal for mandatory-clause templates (lease contracts).
- **Commission rules** could be Financial (money) or Operations (workflow). Primary: Financial.

These are conventions; the framework doesn't ban a knob appearing in multiple group views (e.g. approval policies surface in both Operations and Approvals tabs), but the **edit authority** lives in the primary group only.

### Adding a new knob

When adding a customizable knob:
1. Add a row to the "Which layers can override which knobs" table (technical model).
2. Assign it a primary group from the 6 above.
3. Decide which permission slug controls editing (typically `settings:<group>:edit`).
4. Decide if it surfaces in audit events with the group label.

The 6 groups are explicit and fixed; adding a 7th group is a framework-level change, not per-knob.

## Settings UI mockups

The 6 logical groups (§"Logical groupings") drive the Settings page layout. The proposal isn't visual design — these mockups establish the **structural contract** so engineering, design, and product agree on what surfaces exist before pixel-level work.

### Top-level Settings page

```
┌─ MAAGI / Paramètres ──────────────────────────────────────────────────────────┐
│                                                                                │
│  Configurez les règles de votre agence. Les modifications sont auditées.      │
│                                                                                │
│  ┌──────────────────┬──────────────────┬──────────────────┐                  │
│  │  💰 Financier   │ ⚖️  Légal &      │ ⚙️  Opérations  │                  │
│  │  Loyer, frais,  │     Régulatoire  │  Workflows,     │                  │
│  │  commissions    │  Pays, signature │  notifications  │                  │
│  └──────────────────┴──────────────────┴──────────────────┘                  │
│  ┌──────────────────┬──────────────────┬──────────────────┐                  │
│  │  👥 Identité &  │  🎨 Image &      │  ✅ Approbations │                  │
│  │     Accès        │     Communication│     & Audit     │                  │
│  │  Rôles, équipes │  Logo, modèles  │  Validations    │                  │
│  └──────────────────┴──────────────────┴──────────────────┘                  │
│                                                                                │
│  Profil actif: 🌍 Côte d'Ivoire (west_africa_default v2 — depuis 2026-09-01) │
│  [ Voir l'historique des versions du pays ]                                  │
└────────────────────────────────────────────────────────────────────────────────┘
```

One tile per group. The bottom strip shows the active country pack + version, since pack updates affect new leases (per D6).

### Financier — fee catalog editor

The most-used surface. Shows system codes (read-only metadata, editable amount) and tenant-custom codes (full CRUD).

```
┌─ Paramètres / Financier / Catalogue des frais ────────────────────────────────┐
│                                                                                │
│  Frais système (définis par le pays — Côte d'Ivoire)                          │
│  ┌──────────────────────────────────────────────────────────────────────────┐ │
│  │ Code             │ Libellé          │ Catégorie       │ Montant │ Comm. │ │
│  │──────────────────┼──────────────────┼─────────────────┼─────────┼───────│ │
│  │ agency_fee       │ Frais d'agence   │ Onboarding      │ 50 000  │  ✓    │ │
│  │ registration_fee │ Enregistrement   │ Onboarding      │ 25 000  │  ✗    │ │
│  │ notary_fee       │ Frais de notaire │ Onboarding      │ 30 000  │  ✗    │ │
│  │ security_deposit │ Caution          │ Dépôt           │ —       │  ✗    │ │
│  │ late_fee         │ Frais de retard  │ Pénalité        │ 2% loyer│  ✗    │ │
│  └──────────────────────────────────────────────────────────────────────────┘ │
│  ℹ️  Les frais système ne peuvent pas être supprimés. Mettre le montant à 0   │
│     pour les désactiver pour les nouveaux baux.                              │
│                                                                                │
│  Frais personnalisés (votre agence)                       [ + Ajouter ]       │
│  ┌──────────────────────────────────────────────────────────────────────────┐ │
│  │ Code             │ Libellé          │ Catégorie       │ Montant │ Comm. │ │
│  │──────────────────┼──────────────────┼─────────────────┼─────────┼───────│ │
│  │ pool_maintenance │ Entretien piscine│ Récurrent       │ 10 000  │  ✓    │ │
│  │ parking_fee     │ Parking          │ Récurrent       │ 15 000  │  ✓    │ │
│  └──────────────────────────────────────────────────────────────────────────┘ │
└────────────────────────────────────────────────────────────────────────────────┘
```

Hovering a system row shows tooltip "Défini par le pays. Modifiable: montant uniquement." Clicking an editable cell opens an inline edit (debounced PATCH on blur).

### Financier — commission rules with tier editor

The rule set's complexity needs progressive disclosure. Default view shows the rule per category; expanding a row reveals tiers + per-lease-type variants.

```
┌─ Paramètres / Financier / Commissions ────────────────────────────────────────┐
│                                                                                │
│  Politique de commission par défaut: 10% (collected)                          │
│                                                                                │
│  Par catégorie                                                                │
│  ┌──────────────────────────────────────────────────────────────────────────┐ │
│  │ Catégorie         │ Taux par défaut │ Base    │ 1er mois │ Variantes    │ │
│  │───────────────────┼─────────────────┼─────────┼──────────┼──────────────│ │
│  │ ▼ Loyer           │     10%         │ collecté│  Exclu   │ Résidentiel  │ │
│  │     ↳ Paliers     │ 0–1M XOF: 10%   │         │          │   par défaut │ │
│  │                   │ 1M+:     8%     │         │          │ Commercial:  │ │
│  │                   │                 │         │          │   8% → 6%    │ │
│  │     ↳ [ Modifier paliers ]  [ Modifier variantes ]                      │ │
│  │───────────────────┼─────────────────┼─────────┼──────────┼──────────────│ │
│  │ ▶ Charges récur.  │      5%         │ collecté│  —       │ —            │ │
│  │ ▶ Frais onboard.  │    100%         │ accrual │  —       │ —            │ │
│  │ ▶ Pénalités       │      0%         │   —     │  —       │ —            │ │
│  │ ▶ Dépôts          │      0%         │   —     │  —       │ —            │ │
│  └──────────────────────────────────────────────────────────────────────────┘ │
│                                                                                │
│  Plafonds (planchers / plafonds par période)                  [ + Ajouter ]   │
│  ┌──────────────────────────────────────────────────────────────────────────┐ │
│  │ Catégories ciblées        │ Plancher       │ Plafond                    │ │
│  │───────────────────────────┼────────────────┼────────────────────────────│ │
│  │ Loyer + Charges récurr.   │ 50 000 XOF     │ aucun                      │ │
│  └──────────────────────────────────────────────────────────────────────────┘ │
│                                                                                │
│  ⚠️  Modifications de commissions s'appliquent aux NOUVEAUX baux uniquement.  │
│      Les baux existants conservent les règles du moment de leur création.    │
└────────────────────────────────────────────────────────────────────────────────┘
```

Clicking "Modifier paliers" opens a modal with the tier editor (threshold + rate per row, add/remove). "Modifier variantes" lets the agency add or edit per-lease-type overrides for that category.

### Approbations — pending queue + policies

Two views in one tab: pending queue (top, the actionable list) and approval policies (bottom, the configuration that drives what shows up in the queue).

```
┌─ Paramètres / Approbations ────────────────────────────────────────────────────┐
│                                                                                │
│  📥 File d'attente — 4 en attente                                             │
│  ┌──────────────────────────────────────────────────────────────────────────┐ │
│  │ Type                │ Détails                       │ Demandé par │ Time│ │
│  │─────────────────────┼───────────────────────────────┼─────────────┼─────│ │
│  │ Ajustement commiss. │ Propriétaire K. Mensah        │ A. Diallo   │ 2h  │ │
│  │                     │ Période 2026-06, –75 000 XOF  │ (Finance)   │     │ │
│  │                     │ Motif: "Promo locataire"      │             │     │ │
│  │                     │ [ Approuver ] [ Refuser ]                  │     │ │
│  │─────────────────────┼───────────────────────────────┼─────────────┼─────│ │
│  │ Résiliation bail   │ Riviera Apt 4B, –4 mois       │ M. Kone     │ 5h  │ │
│  │                     │ Motif: "Relocalisation"       │ (Agent)     │     │ │
│  │                     │ [ Approuver ] [ Refuser ]                  │     │ │
│  └──────────────────────────────────────────────────────────────────────────┘ │
│                                                                                │
│  ⚙️  Politiques d'approbation — qui doit approuver quoi ?                     │
│  ┌──────────────────────────────────────────────────────────────────────────┐ │
│  │ Action               │ Seuil                  │ Approbateur            │ │
│  │──────────────────────┼────────────────────────┼────────────────────────│ │
│  │ Ajustement commiss.  │ > 50 000 XOF           │ Propriétaire d'agence │ │
│  │ Résiliation bail     │ Toute résiliation      │ Propriétaire d'agence │ │
│  │ Dépense propriété    │ > 500 000 XOF          │ Responsable finance   │ │
│  │ Remboursement        │ > 100 000 XOF          │ Propriétaire d'agence │ │
│  │ Variation tarif      │ > 10% écart            │ Propriétaire d'agence │ │
│  │ [ + Ajouter une politique ]                                          │ │
│  └──────────────────────────────────────────────────────────────────────────┘ │
└────────────────────────────────────────────────────────────────────────────────┘
```

The agency owner dashboard surfaces the same "file d'attente" widget on the main page (per the approval workflow framework section) so the owner doesn't need to navigate to Settings to act.

### Opérations — numbering schemes

Single page for all document types, drop-down to pick which one to edit. Replaces what would have been three separate Settings pages.

```
┌─ Paramètres / Opérations / Numérotation ──────────────────────────────────────┐
│                                                                                │
│  Schéma de numérotation pour:  [ Factures ▾ ]                                │
│                                                                                │
│  Modèle:                                                                       │
│  ┌──────────────────────────────────────────────────────────────────────────┐ │
│  │  INV-{YYYY}{MM}-{SEQ}                                                    │ │
│  └──────────────────────────────────────────────────────────────────────────┘ │
│                                                                                │
│  Aperçu: INV-202607-0001, INV-202607-0002, INV-202607-0003 …                 │
│                                                                                │
│  Réinitialisation de la séquence:  ( ) Jamais   (●) Annuelle   ( ) Mensuelle │
│  Remplissage de la séquence:      [ 4 ] chiffres                            │
│                                                                                │
│  Tokens disponibles:                                                          │
│  {YYYY} année 4 chiffres • {YY} année 2 chiffres • {MM} mois • {DD} jour    │
│  {SEQ} séquence • {RAND} aléatoire • {TENANT_CODE} • {LEASE_CODE}            │
│  {OWNER_CODE}                                                                 │
│                                                                                │
│  [ Enregistrer ]                                                              │
│                                                                                │
│  ℹ️  Le nouveau schéma s'applique aux NOUVELLES factures uniquement. Les     │
│      factures existantes conservent leur numérotation actuelle.              │
└────────────────────────────────────────────────────────────────────────────────┘
```

The dropdown lists every `document_type` the consolidated `numbering_schemes` table supports — adding `receipt` later means it appears in the dropdown without UI changes.

### Légal & Régulatoire — mostly read-only

This tab shows the country pack's enforced settings (read-only for agencies in countries where they're regulated) plus the few legal knobs the agency can adjust within the pack's bounds (D2 + D4):

```
┌─ Paramètres / Légal & Régulatoire ────────────────────────────────────────────┐
│                                                                                │
│  🌍 Pays: Côte d'Ivoire (CI)                                                  │
│      Profil régulatoire: west_africa_default v2                              │
│      Le pays détermine les règles non négociables.                           │
│                                                                                │
│  Activation des baux                                                          │
│  ┌──────────────────────────────────────────────────────────────────────────┐ │
│  │ ✓ Signature physique requise (modifiable par votre agence)               │ │
│  │ ✓ Premier paiement requis (non modifiable — exigence légale)            │ │
│  │ ✓ Fenêtre de dates appliquée (non modifiable — exigence légale)         │ │
│  └──────────────────────────────────────────────────────────────────────────┘ │
│                                                                                │
│  Schéma d'adresse                                                             │
│  ┌──────────────────────────────────────────────────────────────────────────┐ │
│  │ Requis: rue, ville, pays                                                 │ │
│  │ Optionnels: commune, département, lot, section, parcelle                │ │
│  │ Modifiable par votre agence: Aucun (défini par le pays)                 │ │
│  └──────────────────────────────────────────────────────────────────────────┘ │
│                                                                                │
│  Période minimale d'un bail: 12 mois (non modifiable)                        │
│  Préavis de résiliation: 3 mois (non modifiable)                             │
└────────────────────────────────────────────────────────────────────────────────┘
```

Knobs that are L1-locked don't show edit affordances. The "(non modifiable — exigence légale)" label communicates *why* — important so the agency understands it's not an oversight, it's by design.

### Agency owner dashboard — approvals widget

Not part of Settings; on the main owner dashboard. Same "file d'attente" content as the Settings/Approbations view, surfaced where the owner spends their time.

```
┌─ Tableau de bord — A. KCRA Propriétaire ──────────────────────────────────────┐
│                                                                                │
│  🔔 Notifications  (3 récentes)        📥 Approbations  (4 en attente)       │
│  ──────────────────────────────────    ──────────────────────────────        │
│  • Bail signé: King Cobra Apt 12       Ajust. commiss. — 75 000 XOF [Voir]   │
│  • Statement Juin disponible            Résiliation — Riviera 4B    [Voir]   │
│  • Paiement reçu: 150 000 XOF           Dépense propriété — Plat... [Voir]   │
│  [ Voir tout ]                          Remboursement — D. Toure    [Voir]   │
│                                         [ Voir tout ]                         │
│                                                                                │
│  📊 KPI Mensuel    │  🏘️  Portefeuille   │  💼 Mes équipes                  │
│  ...               │   ...                │   ...                            │
└────────────────────────────────────────────────────────────────────────────────┘
```

## Enforcement — how settings actually reach entity creation

The framework's biggest risk isn't designing the right model; it's **forgetting to call it**. If invoice generation in one module reads from `tenant.settings.numbering_schemes` but disbursement creation in another module hardcodes `DISB-{YYYY}-{SEQ}` directly, agencies get inconsistent behavior. The mechanism must be **structural, not voluntary**.

### Factory pattern with resolver injection

Every domain entity that's customizable goes through a **factory** that owns the resolver and applies it before persistence. Direct construction via `&Invoice{...}` + `Create()` is forbidden by convention (and enforced by lint).

```go
// internal/modules/financial/application/factories/invoice_factory.go (new)

type InvoiceFactory struct {
    repo               domain.InvoiceRepository
    feeCatalogResolver *customization.FeeCatalogResolver
    numberingResolver  *customization.NumberingSchemeResolver
    commissionResolver *customization.CommissionRulesResolver
    eventBus           events.EventBus
}

func NewInvoiceFactory(...) *InvoiceFactory { ... }

func (f *InvoiceFactory) Create(ctx context.Context, req CreateInvoiceRequest) (*domain.Invoice, error) {
    // 1. Resolve the numbering scheme — uses the framework's 4-layer resolver
    scheme, err := f.numberingResolver.Resolve(ctx, req.TenantID, "invoice")
    if err != nil { return nil, err }

    // 2. Reserve the next sequence number (atomic via numbering_sequence_counters)
    invoiceNumber, err := scheme.NextNumber(ctx)
    if err != nil { return nil, err }

    // 3. Resolve fee catalog for line items
    catalog, err := f.feeCatalogResolver.Resolve(ctx, req.TenantID, req.LeaseID)
    if err != nil { return nil, err }

    // 4. Build line items using the resolved catalog
    lineItems := f.buildLineItems(req, catalog)

    // 5. Construct + persist the invoice. The Invoice struct's New() constructor
    //    requires the resolved values — there's no way to skip the resolver.
    invoice, err := domain.NewInvoice(req.TenantID, req.LeaseID, invoiceNumber, lineItems, req.DueDate)
    if err != nil { return nil, err }

    if err := f.repo.Create(ctx, invoice); err != nil { return nil, err }

    // 6. Emit a domain event so audit knows this entity was resolver-touched
    f.eventBus.Publish(ctx, events.InvoiceCreated{
        TenantID: req.TenantID, InvoiceID: invoice.ID,
        ResolverContext: events.ResolverContext{
            NumberingSchemeVersion: scheme.Version,
            FeeCatalogVersion:      catalog.Version,
            CountryPackVersion:     catalog.PackVersion,
        },
    })

    return invoice, nil
}
```

Same shape for `LeaseFactory`, `StatementFactory`, `DisbursementFactory`, `PaymentReceiptFactory`. **The factory IS the framework's reach into module code.** Modules import factories from `internal/modules/financial/application/factories/` rather than calling the resolver directly.

### Why domain constructors take resolved values

`domain.NewInvoice(...)` requires the already-resolved `invoiceNumber`, `lineItems`, etc. There's no `NewInvoiceWithoutNumbering()` helper. The domain struct's invariants (number is non-empty, every line item has a resolved amount) are enforced at construction. You cannot persist a half-resolved entity.

The compiler enforces this. If a developer tries to skip resolution and persist `&domain.Invoice{}` directly, the type system rejects it (required fields are unexported; only `NewInvoice(...)` can populate them).

### Lint rule

A static analyzer checks for `repo.Create(&domain.Invoice{...})` patterns in non-factory code:

```yaml
# .golangci-customization.yml
rules:
  - name: customization/no-bypass
    pattern: |
      (gorm.DB).Create(domain.Invoice|domain.Lease|domain.Disbursement|...)
    allowlist:
      - internal/modules/financial/application/factories/
      - internal/shared/integration_tests/
    severity: error
    message: |
      Direct domain entity creation bypasses the customization framework's
      resolver. Use the corresponding factory from
      internal/modules/<m>/application/factories/. If you genuinely need
      to bypass (tests, imports), allowlist explicitly.
```

CI fails the build if any non-allowlisted file calls `Create` on a framework-tracked entity type. The allowlist is short: factories themselves + integration tests (which use a `TestInvoiceFactory` that takes pre-resolved values for deterministic testing) + the import processors (which have their own grandfather flag).

### Audit-trail invariant

For every persisted entity row, there's a corresponding `audit_events` row with `event_type = 'invoice_created'` (or similar) carrying the resolver context (versions consulted, layers that contributed values). A nightly job verifies: every invoice row from the last 24 hours has a matching audit event. If not, something bypassed the factory — investigated as a bug.

This catches edge cases the lint misses (e.g. a future module that uses raw SQL `INSERT` instead of GORM).

#### What the ResolverContext snapshot captures

For every framework-tracked document (invoice / receipt / statement / disbursement / lease), the event payload also captures **the rendering context that was active at generation time** — per §"Foundational invariants" #2:

```go
type ResolverContext struct {
    // Policy versions consulted
    CountryPackID          uuid.UUID
    CountryPackVersion     int
    FeeCatalogVersion      int
    CommissionRulesVersion int
    NumberingSchemeVersion int
    PaymentAllocationVersion int
    ApprovalPolicyVersion  int

    // Rendering context (for documents — empty for non-rendered entities like ledger entries)
    RenderedLocale         string                 // 'fr', 'en', etc.
    LabelSnapshot          map[string]string      // {"agency_fee": "Frais d'agence", ...}
    CurrencyAtRender       string                 // 'XOF'
    BrandSnapshotID        *uuid.UUID             // non-null when opt-in brand snapshotting is set

    // Provenance
    GeneratedAt            time.Time
    GeneratedByUserID      uuid.UUID
    FactoryName            string                 // 'InvoiceFactory', etc. — for the lint allowlist
}
```

The audit-trail invariant nightly job verifies not just *presence* of the event, but that `RenderedLocale` + `LabelSnapshot` are populated for every document type. A document without a label snapshot is broken — re-rendering would risk pulling current labels (potentially in a different locale, potentially retranslated), violating the invariant.

#### Minimum event set the factory layer must emit

The contract: every factory in `internal/modules/<m>/application/factories/` emits at least one event per call. The nightly invariant check verifies each framework-tracked row has a matching event from this set:

| Event | Emitted by | What it carries |
|---|---|---|
| `LeaseCreated` | `LeaseFactory` | full ResolverContext, policy snapshots |
| `PaymentPolicyApplied` | `LeaseFactory` on activation | which policy version applied, first-payment composition |
| `LeaseRenewed` | `LeaseFactory` on renewal | new lease-term, renewal_payment composition, source-lease pointer |
| `FirstPaymentCompositionNoMatch` | `LeaseFactory` (warning event) | lease id + predicate trace — when no `first_payment_composition` rule matched |
| `RenewalPaymentCompositionNoMatch` | `LeaseFactory` (warning event) | lease id + predicate trace — when no `renewal_payment_composition` rule matched |
| `InvoiceGenerated` | `InvoiceFactory` | ResolverContext, line items, rendered locale + labels |
| `InvoiceLineOverridden` | `OperatorOverrideService` | (original, new, reason, user) per §"Operator overrides" |
| `PaymentReceived` | `PaymentFactory` | amount, method, allocation strategy |
| `PaymentAllocated` | `PaymentAllocationService` | per-line allocation amounts + strategy used |
| `RenterCreditCreated` | `PaymentFactory` (on overpayment) | source payment, amount |
| `RenterCreditApplied` | `InvoiceFactory` (when consuming credit) | credit balance id, consumed amount |
| `ReceiptGenerated` | `PaymentReceiptFactory` | snapshot, rendered locale, label snapshot |
| `PenaltyApplied` | `PenaltyFactory` | rule version, target invoice, amount |
| `CommissionCalculated` | `CommissionService` per period | rule version, per-category breakdown, payer split |
| `OwnerStatementGenerated` | `StatementFactory` | period, ledger snapshot, rendered locale |
| `DisbursementCreated` | `DisbursementFactory` | computation breakdown, deductions |
| `DisbursementPaid` | `DisbursementFactory` (or external integration) | external reference, paid_at |

A factory that fails to emit its required event(s) fails CI: integration tests assert event presence. A module that bypasses a factory (and therefore skips event emission) fails the nightly invariant check.

This list is closed at v5 — adding a new framework-tracked entity = adding a new factory + adding a new event row to this table.

### Migration: existing code paths

Today's code creates entities ad-hoc. The migration plan:

1. **Phase A (per module)**: write the factory; it takes the same inputs as today's `Create` but adds the resolver injection. Existing callers continue to work — they just route through the factory now.
2. **Phase B**: update each caller to use the factory. Mostly mechanical search-and-replace; the factory's signature mirrors the existing one.
3. **Phase C**: enable the lint rule. Fail CI on any remaining direct entity creation.
4. **Phase D**: enable the audit-trail invariant check.

Modules migrate independently. Lease module first (lowest risk — already has `LeaseSettingsResolver`). Then financial (invoices, receipts, disbursements). Then owner (statements). Order chosen so the highest-impact surfaces ship first.

### What this looks like at runtime

A renter pays their July rent via the operator UI. Trace:

```
1. POST /api/v1/rental/payments → PaymentHandler.RecordPayment
2. PaymentHandler calls PaymentFactory.Create(req)
3. PaymentFactory:
   a. NumberingSchemeResolver.Resolve(ctx, tenantID, "receipt")
      → walks L3 (lease.settings — none for receipts) → L2
        (tenant.numbering_schemes WHERE document_type='receipt')
        → L1 (regulatory_profile.config.defaults.numbering_schemes
        — typically not set per country) → L0 (platform default
        "REC-{YYYY}{MM}-{SEQ}"). Returns scheme.
   b. scheme.NextNumber(ctx) → atomic increment of
        tenant.numbering_sequence_counters → "REC-202607-0042"
   c. FeeCatalogResolver.Resolve(ctx, tenantID, leaseID) → resolves
        rent + applicable charges (recurring fees this period)
   d. CommissionRulesResolver.Resolve(ctx, tenantID, engagementID,
        lease.lease_type) → resolves rules for the engagement
   e. Computes line items + commission breakdown
   f. domain.NewPaymentReceipt(...) — required fields enforced
   g. paymentReceiptRepo.Create(ctx, receipt)
   h. eventBus.Publish(events.PaymentReceiptCreated{
          ResolverContext: { ... versions consulted ... }
      })
4. PaymentHandler returns 201 with the receipt
5. Async: audit event recorded; document templates fired to generate PDF
```

Every layer is named. Every resolution is auditable. New customizations land at the resolver level; the rest of the pipeline doesn't need to change.

## Per-tenant numbering schemes

Lease numbering is already per-tenant (inventory §3.7, table `tenant.lease_numbering_schemes`). The framework generalizes the pattern to cover **invoice**, **statement**, **receipt**, **disbursement**, and any future numbered document type. **Single table keyed by `document_type`**, not one table per document type.

### Why one table, not many

A separate `lease_numbering_schemes` + `invoice_numbering_schemes` + `statement_numbering_schemes` was rejected:

| Aspect | 3 tables | 1 table with `document_type` |
|---|---|---|
| Adding a new document type (e.g. receipts) | Schema migration | Insert rows |
| Cross-type queries ("all numbering schemes for tenant X") | UNION across 3 tables | Single query |
| Code duplication | 3 GORM models + 3 repos + 3 services | 1 generic NumberingSchemeService |
| Settings UI | 3 separate pages | 1 page, document_type filter / tabs |
| Migration of existing `lease_numbering_schemes` | n/a | Copy rows with `document_type='lease'`; drop old table |

The cost of the consolidated approach: a `document_type` column adds a discriminator, and the unique constraint becomes composite (`tenant_id`, `document_type`). Both small.

### Existing implementation that the consolidation must preserve

Migration `20260417000002_create_lease_numbering.sql` already shipped the lease side:

```sql
-- Existing today
CREATE TABLE tenant.lease_numbering_schemes (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID NOT NULL REFERENCES tenant.organizations(id),
    template        VARCHAR(200) NOT NULL,
    prefix          VARCHAR(20) DEFAULT '',
    seq_reset_mode  VARCHAR(20) NOT NULL DEFAULT 'yearly',
    seq_padding     INT NOT NULL DEFAULT 4,
    effective_from  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    replaced_at     TIMESTAMPTZ,                         -- versioning: NULL = active
    created_by      UUID NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE tenant.lease_sequence_counters (
    tenant_id   UUID NOT NULL,
    scope_key   VARCHAR(20) NOT NULL,                    -- "2026" yearly | "202604" monthly | "global"
    next_value  BIGINT NOT NULL DEFAULT 1,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, scope_key)
);

-- Plus a flag on tenant.organizations:
ALTER TABLE tenant.organizations
ADD COLUMN lease_numbering_confirmed BOOLEAN NOT NULL DEFAULT false;
-- Tenant explicitly confirmed scheme before first import; reset to false when scheme changes.
```

The consolidated framework table **must preserve these idioms**:
- `replaced_at IS NULL` = active (not `is_active` boolean)
- Token vocabulary from the COMMENT: `{PREFIX}, {YYYY}, {YY}, {MM}, {DD}, {SEQ}, {SEQ:N}, {PROP}, {UNIT}, {RAND}` (richer than v5 drew)
- Counter table keyed by `scope_key` (not `period_key`) with values `"2026"` / `"202604"` / `"global"`
- `lease_numbering_confirmed` flag — required for the import gate; generalized below for other document types

### Schema (aligned with existing idioms)

```sql
CREATE TABLE tenant.numbering_schemes (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id         UUID NOT NULL REFERENCES tenant.organizations(id),
    document_type     TEXT NOT NULL,
        -- 'lease' | 'invoice' | 'statement' | 'receipt' | 'disbursement' | 'contract' | ...
    template          VARCHAR(200) NOT NULL,
    prefix            VARCHAR(20) DEFAULT '',
    seq_reset_mode    VARCHAR(20) NOT NULL DEFAULT 'yearly', -- 'yearly' | 'monthly' | 'never'
    seq_padding       INT NOT NULL DEFAULT 4,
    effective_from    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    replaced_at       TIMESTAMPTZ,                          -- versioning: NULL = active
    created_by        UUID NOT NULL,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Partial index: fast lookup for the active scheme per (tenant, document_type).
CREATE INDEX idx_numbering_schemes_tenant_doctype_active
    ON tenant.numbering_schemes(tenant_id, document_type) WHERE replaced_at IS NULL;

-- Atomic sequence counters; shared across document types.
-- scope_key matches the existing lease pattern ("2026" / "202604" / "global"),
-- with document_type added so receipts don't collide with invoices on "2026".
CREATE TABLE tenant.numbering_sequence_counters (
    tenant_id     UUID NOT NULL,
    document_type TEXT NOT NULL,
    scope_key     VARCHAR(20) NOT NULL,
    next_value    BIGINT NOT NULL DEFAULT 1,
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, document_type, scope_key)
);
```

### `<doc_type>_numbering_confirmed` — generalizing the gate flag

`lease_numbering_confirmed` exists because the lease-import flow needs the agency to **explicitly approve** their numbering scheme before any historical leases get numbered (otherwise an undo would touch operator records). Other document types have a smaller version of this concern: an agency configuring an invoice scheme should similarly confirm before the first invoice is generated.

Rather than adding `invoice_numbering_confirmed`, `statement_numbering_confirmed`, etc. as separate columns, generalize to a single JSONB map on `tenant.organizations`:

```sql
ALTER TABLE tenant.organizations
ADD COLUMN numbering_confirmed JSONB NOT NULL DEFAULT '{}'::jsonb;
-- Map: document_type -> bool. Example: {"lease": true, "invoice": false}
-- Backfill from existing lease_numbering_confirmed during migration.
```

Then keep `lease_numbering_confirmed` column for one release for backward compatibility; both reads ANDed; UI writes go to the JSONB map; the legacy column is dropped in a follow-up release once code switches. Pattern used elsewhere in the codebase (e.g. `temporal_enabled` migration).

### Migration from the existing `tenant.lease_numbering_schemes`

```sql
-- Phase 1: backfill new table from old (PRESERVING UUIDs so existing references work)
INSERT INTO tenant.numbering_schemes
       (id, tenant_id, document_type, template, prefix, seq_reset_mode, seq_padding,
        effective_from, replaced_at, created_by, created_at)
SELECT id, tenant_id, 'lease',         template, prefix, seq_reset_mode, seq_padding,
        effective_from, replaced_at, created_by, created_at
  FROM tenant.lease_numbering_schemes;

-- Phase 1: backfill counters
INSERT INTO tenant.numbering_sequence_counters
       (tenant_id, document_type, scope_key, next_value, updated_at)
SELECT tenant_id, 'lease', scope_key, next_value, updated_at
  FROM tenant.lease_sequence_counters;

-- Phase 1: backfill confirmation flag map
UPDATE tenant.organizations
   SET numbering_confirmed = jsonb_build_object('lease', lease_numbering_confirmed);

-- Phase 2: code migrated to read from new tables; old tables become read-only
-- Phase 3: drop old tables + old column
ALTER TABLE tenant.organizations DROP COLUMN lease_numbering_confirmed;
DROP TABLE tenant.lease_sequence_counters;
DROP TABLE tenant.lease_numbering_schemes;
```

### Template tokens (existing vocabulary)

The existing implementation already documents these tokens — the framework adopts them verbatim:

| Token | Substitution |
|---|---|
| `{PREFIX}` | the row's `prefix` column |
| `{YYYY}` | 4-digit year |
| `{YY}` | 2-digit year |
| `{MM}` | 2-digit month |
| `{DD}` | 2-digit day |
| `{SEQ}` | sequence number padded to `seq_padding` |
| `{SEQ:N}` | sequence padded to N digits, overriding `seq_padding` |
| `{RAND}` | short random string (3-5 chars) |
| `{PROP}` | property short code (lease/invoice docs only) |
| `{UNIT}` | unit identifier within a property |

The framework adds (new tokens; documented at first use):

| Token | Substitution |
|---|---|
| `{TENANT_CODE}` | agency's short code from `company_info` |
| `{LEASE_CODE}` | for invoices/receipts: link to the source lease's number |
| `{OWNER_CODE}` | for statements/disbursements: link to the owner |

Examples:
- Invoice: `INV-{YYYY}{MM}-{SEQ}` → `INV-202607-0001`
- Invoice with lease ref: `INV-{LEASE_CODE}-{SEQ}` → `INV-LSE20260315-0001`
- Statement: `STMT-{OWNER_CODE}-{YYYY}{MM}` → `STMT-OWN0042-202607`

### Defaults

Platform default at L0 (per inventory §1.7):

| Doc type | Default template |
|---|---|
| Lease | `LSE-{YYYY}{MM}{DD}-{RAND}` (existing) |
| Invoice | `INV-{YYYY}{MM}-{SEQ}` |
| Statement | `STMT-{YYYY}{MM}-{SEQ}` |

L1 country packs MAY override (some jurisdictions mandate specific invoice formats for tax compliance). L2 tenants override via the Settings UI — same shape as the existing lease numbering page.

### Backward compatibility

Existing invoices and statements use auto-generated IDs without a tenant scheme today (they fall back to platform default). After the framework ships:
- Existing IDs are preserved; only new documents use the scheme
- Tenants without a configured scheme inherit the L1 (or L0 fallback) default
- A `regenerate_historical` action is NOT offered — IDs are stable identifiers

### Per-tenant scheme governance

Schemes can collide across tenants, since each tenant's sequence counter is its own (`tenant_id`-keyed). Two agencies both using `INV-{YYYY}{MM}-{SEQ}` produce identical-looking IDs but they're in separate tenant scopes — no real collision. The system surfaces the tenant in audit views; the tenant ID is the disambiguator if anyone needs cross-tenant reporting (platform admin).



## Locale handling — single primary + en fallback for platform only

Today's pattern: `tenant.settings.primary_language = "fr"` + a `supported_languages` array. UI is hardcoded to en/fr.

Framework changes:

1. **A tenant declares ONE primary language.** That's their default for everything: UI strings, document templates, fee code labels in receipts. The `supported_languages` field becomes informational only — describes which languages the agency CAN serve users in (e.g. for renter-facing emails).

2. **Platform strings fall back to en** if the tenant's primary translation is missing for a given key. This is the only fallback; tenants explicitly declaring a primary other than en accept that some platform corners may render in en until the locale ships.

3. **Agency-defined content has no fallback.** If an agency creates `pool_maintenance` with only a `fr` translation and a user lands on the page in `en`, the system shows the `fr` label. That's the agency's choice — they didn't translate it. Better than showing an empty string or the machine code.

4. **The frontend locale list becomes data-driven** — populated from a small registry that the platform can extend without rebuilding the UI. Adding `sw` (Swahili) for East African expansion = adding a translation directory + registering it; no code edits to the locale enumeration.

5. **Single-language tenants are first class.** A Ghana-only agency:
   - Primary language = `en`
   - Never sees French anywhere (the platform doesn't ship them French)
   - Custom fee codes only need `en` translations; no requirement to fill in `fr`
   - Document templates exist in `en` only

   The current shape where every translation object has both `en` and `fr` keys (e.g. `lease_defaults.fee_catalog`) becomes: required key is the tenant's primary; other keys are optional and only used if the tenant has multi-language users (e.g. a tenant with both French and English-speaking renters).

This is the bare minimum to host an English-only agency without forcing them through French-leaning defaults. Multi-language support stays for tenants who want it (e.g. a CI agency with both Francophone and Anglophone clientele).

## Migration & backward compatibility

The framework is **additive and gradual**:

1. **Existing tenants don't break.** All current values in `tenant.settings` stay where they are. The resolver reads the same JSONB paths it does today; only the fallback chain becomes richer.

2. **`country` column on `tenant.organizations`** is initially nullable. Backfill via a heuristic (look at `company_info.address.country` text + the `regulatory_profile` if set). Tenants where backfill is ambiguous get flagged for operator review. Future tenants are required to specify country at signup.

3. **L1 country packs ship as DB seeds**, one migration per country. The first migration (Phase 1) populates `cote_d_ivoire` from the values currently hardcoded in Go. Behavior is unchanged for Ivorian tenants — they continue to see the same defaults via the new path.

4. **L0 Go defaults shrink as L1 packs land.** Once `cote_d_ivoire` pack is populated, `DefaultFeeCatalog()` in Go can return empty (the L1 pack supplies the content). Code can be removed gradually; no big-bang refactor.

5. **`LeaseSettingsResolver` becomes one instance of `ConfigResolver[PaymentProfile]`.** Existing code paths that call it continue to work. New code uses the generic version. Eventual harmonization but not blocking.

6. **The Settings UI is a separate workstream** (multiple existing proposals, e.g. payment-method-catalog Phase 4). The framework enables it; doesn't ship it.

## Phasing

| Phase | Deliverable | Risk | Unblocks |
|---|---|---|---|
| **1** | `country` column on `tenant.organizations` + backfill migration + framework data model docs in `tenant.regulatory_profiles.Config` JSONB schema | Low | Subsequent phases |
| **2** | `cote_d_ivoire` country pack seed migration with full `defaults` substructure (currency, locale, first_payment, fee_catalog, payment_profile, commission_base). Behavior unchanged in prod (values match current Go hardcoded defaults). | Low | Ghana / Senegal / others |
| **3** | `ConfigResolver[T]` generic + `FeeCatalogResolver` + `FirstPaymentResolver` + reroute `LeaseSettingsResolver` to use the generic | Medium | All subsequent rule changes |
| **4** | `ghana` country pack — first non-Ivorian pack. Validates the framework against a real new-country scenario. | Low | Ghana hosting |
| **5** | Full `commission_rules` rule set (per-category + per-lease-type + tiers + caps + basis) + `commission_adjustments` table + per-engagement L3 override + migration script from `commission_rate`/`commission_base` simple fields | High | Charge-aware commissions, tiered rates, lease-type variants — the headline business feature |
| **5b** | Country pack versioning (`version`, `effective_from`, `superseded_at`, `superseded_by` columns on `regulatory_profiles`; lease pinning columns on `rental.leases`; resolver consults pinned version) | Medium | Contract stability across rule changes (D6) |
| **5c** | Approval workflow framework (`tenant.approval_policies` + `tenant.pending_approvals` tables; module integration hooks; agency owner dashboard queue component) | Medium-high | Owner-approval gates on commission adjustments, terminations, expense overrides, refunds — directly answers the v2 review |
| **6** | Template data-binding refactor — invoices / receipts / statements iterate over `line_items` instead of hardcoded fields. Platform base templates updated; tenant clones updated via the rebase path (gap §4.3) | Medium-high | Agency-driven fee codes appearing in PDFs without template edits |
| **6b** | Charge catalog taxonomy (system vs custom, category enum, frequency, applicability arrays) — schema additions to fee_catalog entries + resolver awareness | Medium | Charge categorization for reporting + commission rules |
| **7** | Single-primary-locale refactor — frontend locale list data-driven, fee-code translations require only primary | Medium | English-only tenants |
| **7b** | Invoice + statement numbering schemes (`tenant.invoice_numbering_schemes`, `tenant.statement_numbering_schemes`) extending the existing lease numbering pattern | Low | Per-tenant accounting-format compliance |
| **8** | Logical groupings rollout — Settings UI restructured into 6 tabs (Financial / Legal & Regulatory / Operations / Identity & Access / Branding & Communication / Approvals); permission slugs `settings:<group>:edit` introduced; audit events tagged with `group` | Medium | Settings discoverability + permission scoping + audit filtering |
| **9** | Settings UI surfaces per group (per-tenant fee catalog, commission rules with tier editor, approval queue dashboard, numbering schemes) — many already proposed in `docs/proposals/agency/`. Framework provides the API contracts. | Low (UI; each surface its own PR) | Operator self-service |
| **10** | Factory pattern rollout per module — `InvoiceFactory`, `LeaseFactory`, `StatementFactory`, `DisbursementFactory`, `PaymentReceiptFactory`. Lease module first (lowest risk), then financial, then owner. Lint rule enabled progressively per module. | Medium-high | Enforcement of the framework at entity creation; can't be bypassed |
| **11** | Audit-trail invariant — nightly job verifies every framework-tracked entity has a matching `audit_events` row with `ResolverContext` (including `RenderedLocale` + `LabelSnapshot` for documents). Catches bypass bugs the lint misses (raw SQL, future modules). | Low | Observability of framework reach |
| **12** | Payment allocation policy resolver (`PaymentAllocationResolver`) + `financial.payment_allocations` table + integration into `PaymentFactory`. Migration of existing payments to populate retroactive allocations from current implicit logic. | Medium | Predictable + agency-configurable allocation behavior; receipts can render the per-line breakdown |
| **13** | Renter credit-balance subsystem — `financial.renter_credit_balances` table + `RenterCreditConsumptionService` + integration into `InvoiceFactory` (auto-consumption on generation per policy) + Settings UI surface in the Financial group. | Medium | First-class overpayment handling; eliminates orphaned reconciliation deltas |
| **14** | Operator-overrides subsystem — `financial.operator_overrides` table + `OperatorOverrideService` + UI affordances on invoice/disbursement/penalty detail views + integration with approval workflow framework. | Medium | Auditable runtime adjustments; closes the loop on "operator changed an amount and I can't tell why" |
| **15** | `payer` field on commission rules — schema migration + resolver + commission engine update to bill non-owner shares as line items + receipts/statements rendering. | Medium | Per-engagement leasing-commission split; common Ivorian model where renter pays agency fee |
| **16** | `applies_when` predicate engine — closed-vocabulary evaluator + GORM-side serialization + Settings UI for editing predicates on fee codes and composition rules. Unit tests covering each comparator + composition (any_of / all_of / not). | Medium | Conditional fee application — answers the CI rent-threshold first-payment rule |
| **17** | Named `base` expressions for `percent_of_base` calculation kind + `fixed_per_unit` calculation kind. Engine extensions to evaluate each base. Migration updates existing percent-of-rent fee codes to use the named `base: monthly_rent` form. | Small-medium | Registration fee, renewal fee, stamp duty, and other compound calculations |
| **18** | `renewal_payment_composition` resolver + `LeaseRenewed` domain event + `InvoiceFactory` integration. Renewal UI button on lease detail view; renewal invoice generated through the factory pipeline. Pinning honors `renewal_uses_current_pack_version` flag. | Medium | Commercial lease renewals as a first-class lifecycle event |
| **19** | Consolidated `tenant.numbering_schemes` table + `numbering_confirmed` JSONB on `tenant.organizations` — migration from existing `tenant.lease_numbering_schemes` + `tenant.lease_sequence_counters` + `lease_numbering_confirmed` column. Preserves `replaced_at` versioning idiom and token vocabulary. Engine + lint references updated to new tables. | Medium | Extension of numbering to invoice / statement / receipt / disbursement without per-type schema work |
| **20** | CI pack v2 seed migration — adds `legalization_fee`, `registration_fee` (rate-based), `renewal_fee`, `stamp_duty` (per-unit), `key_money` system codes + `first_payment_composition` predicate rules + `renewal_payment_composition`. Tested against KCRA + uatllc tenant data; existing leases pinned to v1 and unaffected. | Low (data-only after engine work in 16-18) | CI agency rules satisfied end-to-end |

Phases 1–5 are the **load-bearing engineering work** — gets the framework usable. Phase 6 is the document-rendering payoff. Phase 7 unlocks new market. Phase 8 is UI consolidation that can happen in parallel with the others as proposals land.

## Resolved decisions

The 7 open questions from v0 are resolved into the following decisions:

### D1. Commission policy is per-engagement (L3), not just per-tenant

**Decision:** `commission_rules` resolves through the full 4 layers, with `engagement` as the L3 entity. Different owners under the same agency can have different commission terms (rate, base, caps, first-period semantics, adjustments). The existing engagement-level `commission_rate_bp` is the simple-case shadow of the full rule set; the migration script translates one to the other.

### D2. Activation gates are L1 defaults that tenants can override (within country bounds)

**Decision:** The country pack's `activation_gates` (`signed_at_required`, `first_payment_required`, `date_window_enforced`) are sensible defaults — e.g. CI requires wet signature so `signed_at_required: true` ships in `cote_d_ivoire`. An agency CAN override at L2 if their operations allow it (e.g. an Ivorian agency that's gone fully electronic with the right legal coverage). The Settings UI exposes the toggle; legal/operational responsibility for the override sits with the agency.

This is consistent with D4 below (L2 only exposes overridable knobs) — the framework doesn't expose L1-locked knobs to the UI, so agencies can never accidentally violate a hard country rule.

### D3. Country pack governance is platform-admin-managed

**Decision:** New country packs and pack version updates are platform-admin features. They roll out as ordinary platform releases (Goose migrations + integration tests + change notes), the same way any other new platform feature ships. The reviewer is whoever has domain expertise in that market — the platform admin engages them as part of the release. No separate governance body; standard release process.

### D4. L2 UI only exposes overridable knobs — no conflict can occur

**Decision:** The Settings UI is built from the "Which layers can override which knobs" contract (the table at the top of this proposal). Knobs marked as L1-locked (e.g. legally-mandated requirements where the country pack is authoritative) simply do not appear in the UI. There's no L2 input path that could conflict with L1 by construction.

Practical implication for engineering: the resolver's L2 layer ignores values for L1-locked knobs even if they're somehow present in `tenant.settings` JSONB (from a corrupted import or an older settings version). This is defensive — the UI is the surface, but the resolver enforces the contract.

### D5. Fee catalog is additive-only at L2

**Decision:** L2 cannot drop L1 codes. To effectively disable a system charge, set its `default_amount: 0`. Historical leases that already reference the code render normally; new leases pick up the 0 default. The code remains in the catalog as a historical anchor.

### D6. L1 changes are versioned; existing leases stay pinned

**Decision:** Country packs are versioned (see §"Country pack versioning" above). Each lease records the pack version it was created against. When the engine resolves a fee amount for a 2025-vintage lease in 2027, it consults the pack version pinned to that lease — not the current active version. Contract stability.

Pack version upgrades affect new leases only. Agencies see the new amounts in the Settings UI; the change takes effect at the pack's declared `effective_from`. Pending leases (drafts) re-evaluate against the new version on save.

### D7. L2 changes emit audit events

**Decision:** Every L2 write to `tenant.settings` (and any new per-tenant config surface) emits a `tenant.settings.updated` domain event with:
- `tenant_id`, `actor_user_id`, `actor_role`, `timestamp`
- The path that changed (e.g. `lease_defaults.fee_catalog[code=parking_fee].default_amount`)
- Before and after values
- Optional `reason` field (some changes require it — e.g. commission adjustment)

The existing audit pipeline consumes the event and produces the audit trail. No new audit infrastructure needed; the framework just emits the events.

## Open questions remaining after v2 review

Both v1-review questions were resolved into the framework (tiered + lease-type commission is in scope; approval workflow generalized as Group F). Two new questions surfaced from v2 review that don't block proceeding:

1. **Multi-engagement aggregation for tiered commission** — `tier_scope` controls aggregation within an engagement (per_period / annual / lifetime). A multi-property owner might want tiers to aggregate across all their engagements with the agency (the "portfolio" tier). v1 says per-engagement only — deferred. The shape would be a tenant-level `tier_aggregation_strategy` that the engagement honors when computing tier breakpoints.

2. **Permission grouping enforcement** — the logical-groups framework proposes `settings:<group>:edit` permission slugs. The existing permission system uses resource:action pairs. Mapping the 6 groups to permission slugs cleanly is a small migration; minor naming question (e.g. `settings:financial:edit` vs `financial-settings:edit`). Not blocking.

## References

- `docs/proposals/customizations/00-inventory-current-state.md` — the foundation
- `docs/proposals/agency/payments/payment-method-catalog-phase-2/README.md` — designed-but-not-shipped; the framework adopts its sentinel-UUID-for-global-defaults pattern as a candidate convention for other catalogs
- `docs/proposals/agency/leases/custom-lease-numbering-scheme.md` — existing per-tenant scheme; precedent for the L2 override pattern
- `internal/modules/rental/application/services/lease_settings_resolver.go` — the existing 3-layer merge to generalize
- `internal/modules/tenant/domain/lease_defaults.go` — `DefaultFeeCatalog()` and `LeaseDefaults` — the L0 to lift into L1 packs
- `internal/shared/domain/workflow.go` — `RegulatoryProfile` + `Config` JSONB — the home for L1 country packs

## Recommended next step — MVP slice

The proposal at v7 is thorough enough. Further design without implementation feedback risks designing the wrong abstractions. **Recommendation: pick the highest-value end-to-end thread and ship it to production in ~2-3 weeks** — validates the model with real code before committing to the rest of the phasing.

Specifically:

1. **Phase 1** — `country` column on `tenant.organizations` + framework data-model doc as `internal/architecture/customizations-resolver.md` reference
2. **Phase 3 narrow slice** — `ConfigResolver[T]` generic applied to ONE resolver (`FeeCatalogResolver`); reroute the existing `LeaseSettingsResolver` to use it
3. **Phase 2** — `cote_d_ivoire` country pack seed (data only; behavior unchanged in prod)
4. Wire the existing Accounting Settings UI to call the resolver path; verify everything still works on production with KCRA + uatllc tenant data
5. **Decision point** — pick the next high-leverage thread (Phase 5 commission rules, Phase 16 predicate engine, or Phase 8 logical groupings rollout) based on operational feedback from steps 1-4

This validates the resolver mechanic, lets us measure cache hit rate, surfaces operational issues (RLS edge cases, migration drift, JSONB shape stability), and gives the team a working pattern to extend. Each subsequent phase becomes a delta on a known-good substrate, not a leap of faith.

### Alternatives if MVP is premature

- **Companion design docs.** Write `02-country-pack-schema.md` (full JSON schema for `RegulatoryProfile.Config.defaults`, validation rules, country-pack template), `03-fee-catalog-resolver.md` (resolver implementation contract), `04-line-items-template-contract.md` (template binding). Useful if review reveals the model has more open questions than the v7 round addressed.
- **PR review first.** The proposal is at v7; reviewer feedback before implementation may reshape the architecture (e.g. predicate vocabulary, named-base enum, payer-split semantics). If the team needs to weigh in before code lands, that conversation belongs on the PR.

The default recommendation is to **ship the MVP slice**. The proposal has converged enough that the remaining unknowns are operational, not architectural.

## Next documents in this folder

- **[`02-country-adaptive-forms.md`](./02-country-adaptive-forms.md)** ✅ *shipped in v8* — the concrete `ui_schemas` contract + closed vocabulary of `input` types + `validation` predicates + per-country worked mappings across CI / SN / GH / FR / US for address, property tax ID, business registration, person identifier, phone, currency display, and postal address rendering.
- `03-country-pack-schema.md` (planned) — full JSON schema for `RegulatoryProfile.Config` (data defaults + `ui_schemas` merged) + validation rules + seed migration template
- `04-fee-catalog-resolver.md` (planned) — implementation details for `FeeCatalogResolver`, generalizing the pattern to future resolvers (`UISchemaResolver`, `CommissionRulesResolver`, etc.)
- `05-line-items-template-contract.md` (planned) — the template-side contract for invoices / receipts / statements
