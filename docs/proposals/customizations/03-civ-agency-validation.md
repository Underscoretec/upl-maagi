# Agency Rules Validation — Côte d'Ivoire

**Status:** Partially shipped — code-verified 2026-08-08. Residual: catalog-driven fee composition (G5) + CIV proforma factory/numbering (see docs/BACKLOG.md §C).
**Author:** Platform engineering
**Companion to:** [`01-framework-proposal.md`](./01-framework-proposal.md), [`02-country-adaptive-forms.md`](./02-country-adaptive-forms.md)
**Date:** 2026-07-25

---

## Revision History

| Date | Change |
|---|---|
| 2026-07-25 | Initial draft. Consumes a real Ivorian agency's operational rules (facture proforma / premier paiement, pas-de-porte, renouvellement bail professionnel) as validation input against `01-framework-proposal.md` v8. Rule-by-rule mapping onto framework primitives; six gaps surfaced; concrete YAML sketches for the `cote_d_ivoire` pack; terminology reconciliation between the agency's `professional`/`habitation` and the framework's `residential`/`commercial`/`business`; a data correction on `renewal_fee.commission_eligible`. |
| 2026-07-25 | Second pass after agency shared two composition matrix screenshots (first invoice + renewal, both cross-tabulated by lease type and residential-rent-band track). Added §"Canonical composition matrix" transcribing both tables verbatim. Surfaced four **new line items** not in the earlier text rules: `security_deposit` and `prepaid_rent` (already implicit in `deposit_months`/`prepaid_rent_months` but not represented as visible invoice lines), `charges_locatives` (recurring monthly service charges with a prepay-once first-invoice occurrence), and `application_fee` (`frais de dossiers` — one-off onboarding fee). Added **Gap 8** — renewal composition varies by the operator's original first-payment track choice (a residential<500k Légalisation lease renews with proportional registration only, whereas Enregistrement renews with fixed registration + stamp + renewal fee); the framework's `first_payment_composition_choice` (added by Gap 1) becomes a predicate on renewal rules. Added **Gap 9** — the renewal grid shows pas-de-porte reapplying for professional leases, contradicting the earlier "payé une seule fois" text; flagged as open question to the agency. Updated Update G to add the four new codes, Updates H/I to include the visible line items across all four columns of both matrices. Terminology table extended with `frais_de_dossiers`, `charges_locatives`, `dépôt de garantie`, `avance de loyers`. |
| 2026-08-03 | **Correction (agency owner):** the **Légalisation track (Habitation < 500 000) has NO registration fee at all** — first invoice = flat `legalization_fee` (5 000 F) only; renewal = no fee lines. The earlier matrix (2nd pass) wrongly added proportional `registration_fee` to the Légalisation column on both the first-invoice and renewal grids; the original text rule B-1-1 was correct. Corrected the composition matrix (both grids), Update H (first_payment rule 2 drops `registration_fee`; renewal Légalisation rule now empty), and flagged Answer 4 as superseded. Enregistrement (fixed 25 000 + stamp) and the ≥500k / professional proportional-registration tracks are unchanged. |
| 2026-07-25 | Round-2 clarifications from the agency applied — all seven open questions answered, plus four correctness pushbacks (see new §"Answers from the agency"). **Removed Gap 9** (key money at renewal is not a contradiction — the text-rule "once at the start" refers to per-contract-term, and each renewal is a new term; `key_money.applicability` extended to `renewal_payment`). **Added Gap 10** — per-composition-rule fee calculation override so `frais d'enregistrement` folds under a single `registration_fee` code rendering either as fixed 25 000 F or proportional 2.5% depending on the composition rule's per-usage `kind`/`amount` override; removes the earlier `registration_fee_fixed` code proposal. **Renamed `charges_locatives` → `recurring_fees`** per Answer 5 and simplified it to a plain recurring monthly code (dropped the `prepay_recurring` composition-rule primitive — recurring codes are auto-attached by the invoice factory to every monthly cycle including cycle #1). **Elevated Gap 6 (proforma vs invoice) from deferred to ship-in-v9** — agency confirmed proforma is sent PRIOR to first invoice, so it must be first-class in CIV; every composition-resolver output (operator inputs, discount picks, alternative selections) targets the proforma. **CIV L1 `renewal_fee.applies_when` narrowed** per Answer 7 to exclude residential<500k (both tracks) — agencies who collect it in that segment override at L2. `application_fee` amount is L2 per Answer 6. Update H rewritten with the folded `registration_fee` overrides and the corrected renewal compositions. Phasing table reordered — 8 primitive gaps (was 6) + 4 data-correction batches. |
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Draft v1"). Evidence: CIV pack + first_payment seeded (`20260619152551…`, `20260619224701…`); fee composition sets `Fees: nil` (G5). Tracked in docs/BACKLOG.md §C. |

---

## Why this doc exists

The proposals in this folder were written from a code-and-inventory reading of MAAGI as it stood in June 2026 (`origin/main` at `092b1fa5`). The framework is largely stable through v8 and the first three implementation phases (M1 — UISchemaResolver + `property_address`; M3 — production forms iterate the schema; CurrencyResolver; phone country picker; country-derived date format) have shipped.

A real Ivorian agency has now sent their operational rules covering three surfaces the framework claims to cover: (1) the proforma / first-payment composition, (2) the commercial-lease pas-de-porte, and (3) professional-lease renewal invoicing. This document walks each rule against the framework, cites where the framework already covers it (and how the pack should encode it), and flags where the framework's design falls short of a real agency's requirements.

Two audiences:

1. **Framework designers** — the "Gaps" list below is validated design feedback from an actual production operator, not speculation. Each gap has an implication for `01-framework-proposal.md` and a resolution recommendation.
2. **Platform engineers implementing the `cote_d_ivoire` pack** — the "Proposed encoding" blocks are copy-ready YAML/JSON fragments that satisfy the agency's stated rules, given the framework's existing vocabulary.

---

## Source rules — reproduced verbatim (French)

The agency provided three blocks of operational rules. Reproduced here as the primary source so future readers can re-derive the analysis without relying on this doc's summaries.

### Block A — Facture Proforma / Premier Paiement

> Il y'a deux types de baux : professionnel et habitation
>
> **A/ Baux professionnels (quelque soit le montant du loyer)**
>
> Frais d'enregistrement (Droit d'enregistrement + frais de timbres)
>
> 1. **Droit d'enregistrement** — Calcul : 2,5 % × loyer mensuel × durée initiale du bail (en mois)
> 2. **Frais de timbres** — Montant (variable) : variable en fonction du nombre de page du contrat. Calcul : 500 F CFA × nombre de pages du contrat × nombre d'exemplaires du contrat (3 exemplaires)
>
> NB : Pour un bail professionnel, afficher les différentes lignes de remise (remise sur pas de porte, sur honoraires, etc)
>
> **B/ Baux d'habitation**
>
> **B-1. Bail d'habitation avec loyer mensuel inférieur à 500 000 F CFA**
>
> Deux choix possibles : Lorsque le contrat concerne un bail d'habitation dont le loyer mensuel est inférieur à 500 000 F CFA, les frais à facturer sont :
>
> - **B-1-1 / Légalisation à la mairie** — Frais forfaitaire de légalisation : 5 000 FCFA
> - **B-1-2 / Frais d'enregistrement** — Droit fixe d'enregistrement 25 000 FCFA + Frais de timbres (500 F × pages × exemplaires)
>
> **B-2. Bail d'habitation avec loyer mensuel supérieur ou égal à 500 000 F CFA**
>
> Frais d'enregistrement (Droit d'enregistrement 2,5 % × loyer × mois + frais de timbres 500 × pages × exemplaires)
>
> **C/ Cas d'exception**
>
> - Négociation sur les honoraires d'agence
> - Une remise peut être accordée sur la facture
> - Remise sur la caution
> - Possibilité de ne pas payer la caution

### Block B — Pas-de-porte

> Le pas-de-porte est une somme versée par le locataire lors de la signature du contrat de location, généralement pour un local commercial ou professionnel. Il représente un droit d'entrée permettant au locataire de bénéficier de l'occupation du local et de ses avantages (emplacement, clientèle potentielle, attractivité du site, etc.).
>
> Contrairement au dépôt de garantie (caution), le pas-de-porte est généralement non remboursable et n'est pas considéré comme un loyer mensuel. Il est payé une seule fois au début de la location.
>
> Commission pas de porte est de 10 %, 5 % ou 0 (permettre la saisie du montant du pas de porte et de la commission sur le pas de porte)

### Block C — Renouvellement du bail professionnel

> Le renouvellement du bail professionnel entraîne le paiement du droit d'enregistrement (2,5 %), des honoraires de renouvellement (1,5 %) ainsi que des frais de timbres calculés en fonction du nombre de pages.
>
> - **Droit d'enregistrement** — Taux de 2,5 % appliqué sur le produit du loyer mensuel par le nombre de mois du bail renouvelé.
> - **Honoraires de renouvellement** — Taux de 1,5 % calculé sur le loyer mensuel multiplié par le nombre de mois du bail à renouveler.
> - **Frais de timbres** — Montant = nombre de pages × 500 F. Exemple : pour 6 pages → 3 000 F. Le nombre de pages peut varier selon les cas.

---

## Canonical composition matrix

After the initial text rules were reviewed, the agency sent two cross-tabulated screenshots showing exactly which line items appear on the first invoice vs. the renewal, split by lease type (Professionnel / Habitation) and, for Habitation, by the rent-band track (`< 500 000` with operator-chosen Légalisation or Enregistrement, and `>= 500 000`).

These matrices are the **authoritative source of truth** for what the composition resolver must produce. Where they conflict with the earlier text rules (see Gap 9 on pas-de-porte-at-renewal), the matrix wins pending agency confirmation.

### First invoice (`Première Facture`)

| Line item | English code | Professionnel | Habitation < 500 000 Légalisation | Habitation < 500 000 Enregistrement | Habitation >= 500 000 |
|---|---|:---:|:---:|:---:|:---:|
| Dépôt de garantie | `security_deposit` | ✓ | ✓ | ✓ | ✓ |
| Avance de loyers | `prepaid_rent` | ✓ | ✓ | ✓ | ✓ |
| Pas de porte | `key_money` | ✓ | — | — | — |
| Charges locatives | `recurring_fees` (recurring — auto-attached, not in composition) | ✓ | ✓ | ✓ | ✓ |
| Honoraires Agence | `agency_fee` | ✓ | ✓ | ✓ | ✓ |
| Frais de dossiers | `application_fee` | ✓ | ✓ | ✓ | ✓ |
| Droit d'enregistrement fixe | `registration_fee` (calc `fixed`, amount 25 000) | — | — | ✓ | — |
| Droit d'enregistrement proportionnel | `registration_fee` (calc `percent_of_base`, 250 bp) | ✓ | — | — | ✓ |
| Frais de timbres | `stamp_duty` | ✓ | — | ✓ | ✓ |
| Frais de légalisation | `legalization_fee` | — | ✓ | — | — |
| Honoraires de renouvellement du bail | `renewal_fee` | ~~(N/A on first invoice)~~ | | | |

### Renewal (`Renouvellement`)

| Line item | English code | Professionnel | Habitation < 500 000 Légalisation | Habitation < 500 000 Enregistrement | Habitation >= 500 000 |
|---|---|:---:|:---:|:---:|:---:|
| Dépôt de garantie | `security_deposit` | — | — | — | — |
| Avance de loyers | `prepaid_rent` | — | — | — | — |
| Pas de porte | `key_money` | - | — | — | — |
| Charges locatives | `recurring_fees` (recurring — hits the ongoing monthly invoice, NOT the renewal document) | — | — | — | — |
| Honoraires Agence | `agency_fee` | — | — | — | — |
| Frais de dossiers | `application_fee` | — | — | — | — |
| Droit d'enregistrement fixe | `registration_fee` (calc `fixed`, amount 25 000) | — | — | ✓ | — |
| Droit d'enregistrement proportionnel | `registration_fee` (calc `percent_of_base`, 250 bp) | ✓ | — | — | ✓ |
| Frais de timbres | `stamp_duty` | ✓ | — | ✓ | ✓ |
| Frais de légalisation | `legalization_fee` | — | — | — | — |
| Honoraires de renouvellement du bail | `renewal_fee` (CIV default OFF for residential<500k — see Answer 7) | ✓ | — | (agency L2 override for this row) | ✓ |

Agency note on renewal: *"Pour les entreprises, comment récupérer les 1.5% des honoraires de renouvellement."* — a workflow question about collection mechanics for the renewal fee from business tenants, not a framework contract question. Noted but not encoded.

### What the matrices tell us that the text rules didn't

1. **`security_deposit` and `prepaid_rent` are visible invoice lines.** Framework's `deposit_months` and `prepaid_rent_months` on composition rules currently *feed* the amount but don't clearly declare they must be *rendered* as line items. Making them visible on the proforma is a rendering contract, not a new primitive.

2. **`recurring_fees` (`charges locatives`) is a recurring monthly line, not a first-invoice prepay.** Confirmed by the agency (Answer 5): treat it as a recurring fee, included in the total invoice every cycle. So it naturally shows up on the first invoice (which is cycle #1) alongside rent, and again on every subsequent monthly invoice — no special first-invoice-only prepay mechanism needed. Framework contract: any code with `frequency: recurring_monthly` gets its cycle-N occurrence rendered on invoice cycle N, including cycle #1 (the first invoice). Composition rules don't need to enumerate recurring codes; the invoice factory attaches them automatically from the lease's active recurring-fee set.

3. **`application_fee` (`frais de dossiers`) is a new one-off code.** Appears on every first-invoice column, never on renewal. Straight extension of the CI pack's fee catalog with `applicability: ["first_payment"]`. Amount varies per agency (Answer 6) — L1 default is a placeholder, L2 override is the expected setting.

4. **The renewal composition depends on the operator's first-payment track choice**, not just on lease type. A Habitation<500k lease that used Légalisation on first invoice renews with proportional registration only. A Habitation<500k lease that used Enregistrement on first invoice renews with fixed registration + stamp. Framework primitive gap: the `renewal_payment_composition` predicate vocabulary needs `first_payment_composition_choice` as a valid predicate key. Gap 1's persisted `first_payment_composition_choice` on the lease makes this a one-line addition to the predicate vocabulary. → Gap 8.

5. **`registration_fee` has two calculation modes, not two codes.** The proportional 2.5% and the fixed 25 000 F for low-rent-residential-Enregistrement are the SAME accounting concept — `frais d'enregistrement` — with two different calculation modes. Framework contract: fold under a single `registration_fee` code + let the composition rule override the calculation per usage. Avoids polluting the catalog with `registration_fee_fixed` as a separate code. Requires the composition rule to support inline fee-parameter overrides on `fee_codes` entries. → New Gap 10, folded into Gap 4's category of "primitive vocabulary extensions".

6. **`renewal_fee` (`honoraires de renouvellement`) is NOT collected by default for residential contracts with monthly rent < 500 000 F** (Answer 7). This is a CIV-agency norm, not per-lease negotiation. Encoded as a code-level `applies_when` on `renewal_fee` in the CI L1 pack that excludes residential<500k. Individual agencies who want to include it override at L2. So the Habitation<500k Enregistrement renewal composition in the matrix reflects framework plumbing (renewal_fee eligible if predicate matches), but the CIV default has the predicate excluding it.

---

## Terminology reconciliation

The agency's vocabulary and the framework's don't line up 1:1. Before mapping the rules, we need an explicit correspondence table.

| Agency term (French) | Framework term (English) | Notes |
|---|---|---|
| `professionnel` | `commercial` (or `business`) | The framework uses `commercial` and `business` as separate enum values; the agency conflates them under `professionnel`. See Gap 7 below. |
| `habitation` | `residential` | Direct mapping. |
| `honoraires d'agence` | `agency_fee` | Direct mapping. |
| `honoraires de renouvellement` | `renewal_fee` | Direct mapping. |
| `frais d'enregistrement` (2,5 %) | `registration_fee` — calculation `percent_of_base`, `base: monthly_rent_times_lease_months`, `default_rate_bp: 250` | Default calculation for the code. |
| `frais d'enregistrement` (25 000 FCFA fixe) | `registration_fee` — calculation `fixed`, `amount: "25000"` (per-composition override) | **Same code, different calculation.** The fixed-amount variant is used only for low-rent-residential-Enregistrement track. Framework contract: the composition rule inline-overrides the code's calculation for its usage (Gap 10). Avoids a separate `registration_fee_fixed` code. |
| `droit fixe d'enregistrement` | Same as above — `registration_fee` with per-composition `fixed` override | Terminology used interchangeably with the fixed-amount variant. |
| `frais de timbres` | `stamp_duty` | Direct mapping — `default_kind: fixed_per_unit`, `default_amount: "500"`. |
| `légalisation à la mairie` | `legalization_fee` | Direct mapping — `default_kind: fixed`, `default_amount: "5000"`. |
| `pas-de-porte` | `key_money` | Direct mapping — but see Gaps 3 + 4 for the amount + commission handling. |
| `caution` / `dépôt de garantie` | `security_deposit` (via `deposit_months` on composition rule) | The framework derives the amount from `deposit_months`; the composition matrix confirms this must render as a visible invoice line, not just a value. |
| `avance de loyers` | `prepaid_rent` (via `prepaid_rent_months` on composition rule) | Same shape as deposit — visible line, amount derived from `prepaid_rent_months`. |
| `charges locatives` | `recurring_fees` (NEW recurring code, `frequency: recurring_monthly`) | Recurring monthly service charges (utilities, common-area, etc). Appears on every invoice cycle including the first — no special "prepay on first invoice" primitive is needed since it's just a normal recurring line hitting cycle #1. Composition rules don't enumerate recurring codes; the invoice factory attaches them automatically from the lease's active recurring-fee set. |
| `frais de dossiers` | `application_fee` (NEW one-off code) | Application / file-opening fee. First invoice only, all four columns. Straight addition to the CI pack fee catalog. |
| `remise` | discount line | Framework doesn't have a first-class discount-line primitive on the proforma. See Gap 5. |
| `facture proforma` | (see Gap 6) | Framework doesn't distinguish proforma from invoice. |

The framework's fee-code naming should stay English-first (it's the platform's shared vocabulary); the French labels come from the `translations.fr` block on each code and are what the agency operator actually sees in the UI.

---

## Rule-by-rule mapping

### Rule 1 — Baux professionnels (Block A/A)

**Rule:** For every professional lease (any rent amount), the first-payment includes:
- `droit_enregistrement` = 2.5 % × monthly_rent × lease_duration_months
- `frais_timbres` = 500 F × pages × copies (copies default = 3)

**Framework coverage:** ✅ Fully supported.

The framework's `first_payment_composition` in [`01-framework-proposal.md` §"Conditional compositions"](./01-framework-proposal.md) already covers this exact case in its worked example (the "commercial / business" branch). Encoding:

```json
{
  "applies_when": {"lease_type": ["commercial", "business"]},
  "deposit_months": 2,
  "prepaid_rent_months": 2,
  "fee_codes": ["registration_fee", "stamp_duty"]
}
```

Where `registration_fee` is `percent_of_base` / `monthly_rent_times_lease_months` / `default_rate_bp: 250` — the exact 2.5 % formula the agency describes.

`stamp_duty` is `fixed_per_unit` / `default_amount: "500"` — the 500 F per page.

**Gaps surfaced:** Rule 1 alone triggers **Gaps 2, 5** (see consolidated list). The agency's NB requires the proforma to render discount lines inline (remise on pas-de-porte, on honoraires, etc.) as first-class visible entries — the framework's post-generation `operator_overrides` pattern doesn't produce that layout.

---

### Rule 2 — Bail d'habitation < 500 000 F CFA, opérateur choisit entre deux voies (Block A/B-1)

**Rule:** For a residential lease under 500 000 F CFA/month, the operator picks **one of two** invoicing paths:

- **Path B-1-1 (légalisation):** `legalisation_fee` = 5 000 F flat.
- **Path B-1-2 (enregistrement):** `droit_fixe_enregistrement` = 25 000 F flat + `frais_timbres` = 500 × pages × copies.

**Framework coverage:** ❌ **Partial — hits the framework's biggest resolution assumption.**

The framework's `first_payment_composition` is a `first-match-wins` ordered list (see [`01-framework-proposal.md` §"Conditional compositions"](./01-framework-proposal.md), Resolution rules 1–4). Given the two rules

```json
[
  {
    "applies_when": {"lease_type": "residential", "monthly_rent_lt": {"amount": "500000", "currency": "XOF"}},
    "fee_codes": ["legalization_fee"]
  },
  {
    "applies_when": {"lease_type": "residential", "monthly_rent_lt": {"amount": "500000", "currency": "XOF"}},
    "fee_codes": [{"code": "registration_fee", "kind": "fixed", "amount": "25000"}, "stamp_duty"]
  }
]
```

(The second rule uses Gap 10's per-composition calculation override to switch `registration_fee` to fixed 25 000 F without introducing a separate `registration_fee_fixed` code.)

the resolver would always pick the **first** rule and never surface the second. The framework has no vocabulary for "**two rules are both eligible; the operator must pick one at lease creation**".

Note also that the framework's shipped example (line 424 of `01-framework-proposal.md`) encodes the low-rent residential case as ONLY `legalization_fee` — the framework's design already implicitly picked one of the two paths on the agency's behalf. That was wrong: it's not the framework's call to make.

**Additional issue — `registration_fee` needs two calculation modes.** The framework has one `registration_fee` code with `default_kind: percent_of_base`. The 25 000 F flat "droit fixe d'enregistrement" for low-rent residential is a distinct calculation on the same conceptual fee. Agency guidance: **fold under the same code**, not a separate `registration_fee_fixed`. Same accounting concept ("frais d'enregistrement") shouldn't be split into two codes just because the calculation varies per usage.

Framework contract: composition rules inline-override the calculation on a `fee_codes` entry. Instead of

```yaml
fee_codes: ["registration_fee_fixed", "stamp_duty"]     # separate code — REJECTED
```

use

```yaml
fee_codes:
  - {code: "registration_fee", kind: "fixed", amount: "25000"}   # override calc
  - "stamp_duty"
```

This requires composition rules to accept `fee_codes` entries as either a bare string (use the code's default calculation) or a structured object with per-usage overrides. Small addition to the composition-rule schema. → **Gap 10** (see consolidated list).

**Gaps surfaced:** Rule 2 triggers **Gap 1** (operator picks between alternative compositions) and **Gap 10** (per-composition-rule fee calculation override — folds `registration_fee_fixed` back into `registration_fee`).

---

### Rule 3 — Bail d'habitation ≥ 500 000 F CFA (Block A/B-2)

**Rule:** For residential leases at or above 500 000 F CFA/month, the composition is identical to professional leases: `droit_enregistrement` (2.5 % × rent × months) + `frais_timbres` (500 × pages × copies).

**Framework coverage:** ✅ Fully supported.

The framework's worked example already covers this via the `any_of` predicate:

```json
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
  "fee_codes": ["registration_fee", "stamp_duty"]
}
```

Direct match. No gap.

---

### Rule 4 — Cas d'exception (Block A/C)

**Rule:** Operator must be able to (a) negotiate `agency_fee` down, (b) apply a discount on the invoice, (c) apply a discount on the caution, (d) waive the caution entirely.

**Framework coverage:** ⚠️ **Partial.**

Two of the four cases fit the framework as designed:
- (a) Negotiate `agency_fee` → covered by `TenantSettings.LeaseDefaults.PaymentProfile.FirstPayment.FeeCodes` L2 override for the default rate, then per-lease operator override for individual negotiations (§"Operator overrides — runtime adjustments with audit").
- (b) Discount on the invoice → covered by the operator-override mechanism *after* generation, but see Gap 5.

The other two are genuine gaps:
- (c) Discount on the caution → `deposit_months` is set at the composition-rule level with no per-lease override primitive. The operator can't say "this specific lease has a half-caution" without a runtime override on a generated line, and the composition contract doesn't expose per-lease caution overrides at all. → **Gap 5b.**
- (d) Waive the caution → same shape as (c). Setting `deposit_months: 0` for one lease requires either operator-override on the generated line item (retroactive), a per-lease `deposit_months_override` at creation (not modeled), or exposing the composition rule as editable per-lease (essentially a fifth resolution layer). → **Gap 5b (same gap).**

**Gaps surfaced:** **Gap 5** (proforma-time discount lines as first-class primitive) and **Gap 5b** (per-lease deposit-month override at creation time).

---

### Rule 5 — Pas-de-porte (Block B)

**Rule:** Operator enters the pas-de-porte **amount** (not derived from a formula) and picks the commission rate for that specific lease from `{10 %, 5 %, 0}`.

**Framework coverage:** ⚠️ **Partial.**

The framework declares `key_money` as a system code with `applies_when: {"lease_type": ["commercial", "business"]}` — correct scoping. But two issues:

1. **`default_kind: fixed` + `default_amount: "0"` is a lie.** The pas-de-porte amount is never the fixed default — it's always operator-entered per lease. The framework's calculation vocabulary is `{fixed, percent_of_base, rent_multiplier, fixed_per_unit}` (per [`01-framework-proposal.md` §"Charge catalog taxonomy"](./01-framework-proposal.md)). There's no `operator_input` kind. → **Gap 3.**

2. **Commission on pas-de-porte at `{10 %, 5 %, 0}` chosen per lease** — framework commission rules are policy (tiered rates, predicates, etc.), not per-transaction negotiation with a fixed option set. Falling back to the operator-override mechanism loses the "3 preset choices" UX contract the agency explicitly requested (and loses audit clarity — a percentage picked from a policy vs an operator override read very differently in a compliance review). → **Gap 4.**

Additionally: `key_money.commission_eligible` is currently `false` in the framework's worked example (line 569 of `01-framework-proposal.md`). Given the agency wants commission on it, this needs flipping to `true` (or better, `commission_eligible: "discretionary"` — see Gap 4 resolution) as a data correction.

**Gaps surfaced:** **Gap 3** (`operator_input` calculation kind) and **Gap 4** (discretionary commission rate with fixed option set).

---

### Rule 6 — Renouvellement du bail professionnel (Block C) + composition matrix

**Rule:** Renewal of a professional lease invoices three lines: `droit_enregistrement` (2.5 %), `honoraires_renouvellement` (1.5 %), and `frais_timbres` (500 × pages). Plus (per composition matrix + Answer 3): `key_money` is also collected on renewal for commercial leases — the text-rule phrase "payé une seule fois au début de la location" means once per contract term, and each renewal is a new term.

**Framework coverage:** ✅ Fully supported (with data corrections + the renewal_fee-per-rent-band CIV default from Answer 7).

The framework's `renewal_payment_composition` primitive and the `renewal_fee` code (with `default_kind: percent_of_base` / `default_rate_bp: 150`) match exactly. `registration_fee` is already `applicability: ["first_payment", "renewal_payment"]`, so it re-applies to renewal. `stamp_duty` is the same. `key_money` gets extended `applicability: ["first_payment", "renewal_payment"]` (was first_payment only).

Encoding:

```json
{
  "applies_when": {"lease_type": "commercial"},
  "fee_codes": ["registration_fee", "renewal_fee", "stamp_duty", "key_money"]
}
```

The `key_money` line uses `default_kind: operator_input` (per Gap 3) — operator enters the renewed amount, or 0 if not renegotiated for this term.

**Data corrections:**
- `renewal_fee.commission_eligible`: `false` → `true`. "Honoraires de renouvellement" is agency revenue.
- `key_money.applicability`: `["first_payment"]` → `["first_payment", "renewal_payment"]` per Answer 3.
- `key_money.commission_eligible`: `false` → discretionary per Gap 4.
- `renewal_fee.applies_when`: currently `{lease_type: ["commercial", "business"]}` → `{any_of: [{lease_type: "commercial"}, {all_of: [{lease_type: "residential"}, {monthly_rent_gte: {amount: "500000", currency: "XOF"}}]}]}` per Answer 7. CIV L1 default excludes residential<500k. Agency L2 override can include it if their operation collects it.

**Gaps surfaced:** None new; data corrections only.

---

## Consolidated gap list

Six gaps surfaced by the CIV agency's rules. Numbered by first-encounter order; severity assessed against the framework's stated goals (G1–G7 in `01-framework-proposal.md`).

### Gap 1 — Operator selects between alternative compositions

**Severity:** High. Directly contradicts framework Goal G2 ("self-service governance — agencies own L2 + L3 entirely").

**What's missing:** For residential leases under 500 000 XOF, two lawful invoicing paths exist (`légalisation` OR `enregistrement + timbres`). The framework's `first-match-wins` resolver picks one on the operator's behalf. The operator has no lever to pick the other short of forcing a fake predicate ("if I want path B, set some sentinel field on the lease so the predicate hits").

**Framework implication:** The composition resolver's return contract changes from "one rule" to "one rule OR a set of eligible alternatives requiring operator choice". Consumers (invoice factory, proforma UI) need to know which shape they got back.

**Resolution options:**

1. **`alternative_of` grouping** — rules with the same `alternative_of` label form an operator-choice set:
   ```json
   {"applies_when": {...}, "alternative_of": "residential_low_rent", "label": {"fr": "Légalisation à la mairie"}, "fee_codes": ["legalization_fee"]},
   {"applies_when": {...}, "alternative_of": "residential_low_rent", "label": {"fr": "Enregistrement"}, "fee_codes": [{"code": "registration_fee", "kind": "fixed", "amount": "25000"}, "stamp_duty"]}
   ```
   Resolver returns the alternative-set; UI presents a radio picker labelled by each rule's `label`; the operator's pick is persisted on the lease as `first_payment_composition_choice: "residential_low_rent/enregistrement"` for audit + reproducibility on any regenerated proforma.

2. **Sub-lease-types** — split `residential` into `residential_legalized` / `residential_registered`; operator picks up front at lease creation. Zero framework change but pollutes the lease-type enum with billing-track concerns that don't actually reflect the lease's substance.

3. **Compose-at-proforma-time** — remove the composition primitive entirely and let the operator assemble the fee list per lease. Sacrifices the framework's Goal G4 ("data-driven rendering") entirely.

**Recommendation:** **Option 1.** Adds one field (`alternative_of`) and one persisted field on the lease (`first_payment_composition_choice`), preserves the framework's data-driven contract, gives the operator the choice the rules require, and audits the pick.

---

### Gap 2 — Stamp-duty parameterization at generation time

**Severity:** Medium. Doesn't block usability but the current UX contract is fragile.

**What's missing:** `stamp_duty` is `fixed_per_unit` with `default_amount: "500"`. The operator is expected to enter `quantity = pages × copies` at attachment (per `01-framework-proposal.md` note 2 on line 578: "operator enters `quantity = pages × copies` at attachment"). That's brittle — the operator has to multiply manually, remember copies=3 by convention, and the audit trail loses the `pages` and `copies` decomposition (it stores `quantity: 15` not `{pages: 5, copies: 3}`).

The framework does address this in the same note ("The line item's `metadata` captures the source `{pages, copies}` for audit. UI surface for the operator is a small 'Stamp duty' panel with two number inputs (pages, copies) that auto-computes `quantity` for confirmation.") but this is prose, not a schema contract. A future country pack for a market where stamp duty is `pages × weight_class × 500` has no framework hook to declare that; the module has to hardcode the "pages × copies" panel for CI.

**Framework implication:** The framework needs a declarative way for a fee code to say "I have N parameters, prompt the operator for each, and compute quantity = ∏ params" (or a general expression). This is close to a formula DSL — which is a stated framework non-goal. The escape hatch: bounded closed-vocabulary parameters.

**Resolution:** Add an optional `operator_parameters` field on a fee code:

```yaml
- code: stamp_duty
  default_kind: fixed_per_unit
  default_amount: "500"
  operator_parameters:
    - key: pages
      label: {"fr": "Nombre de pages", "en": "Number of pages"}
      type: integer
      min: 1
    - key: copies
      label: {"fr": "Nombre d'exemplaires", "en": "Number of copies"}
      type: integer
      default: 3
      min: 1
  quantity_expression: "pages * copies"  # closed vocabulary: params * params only
```

The `quantity_expression` is limited to the multiplication of declared parameters — no arbitrary arithmetic, no comparisons, no function calls. This stays within the "no formula DSL" non-goal because it's just naming the parameters to multiply, not composing an expression language. If a market needs `pages + supplemental_pages`, that's an escalation path (either add addition as a supported operator, or add a new fee code).

**Recommendation:** Ship as declared. Concrete UI: the fee attachment panel iterates `operator_parameters`, renders inputs, computes `quantity` from `quantity_expression`, shows the operator the computed value for confirmation.

---

### Gap 3 — `operator_input` calculation kind for negotiated-amount fees

**Severity:** High. The `key_money` (pas-de-porte) case is the direct example; other markets will have similar "amount is what the parties agree on" fees.

**What's missing:** The framework's calculation vocabulary is `{fixed, percent_of_base, rent_multiplier, fixed_per_unit}`. Pas-de-porte has no formula — the parties negotiate it. The current workaround (`fixed` with `default_amount: "0"`, always overridden) is a lie: it's never `fixed`, it's always operator-supplied.

**Framework implication:** Add `operator_input` as a fifth calculation kind. Semantics: no `default_amount` or `default_rate_bp` is honored; the composition resolver requires the operator to supply an amount at proforma generation time; the proforma cannot be generated until the operator has entered the amount for every `operator_input` line.

**Resolution:**

```yaml
- code: key_money
  default_kind: operator_input
  currency: XOF
  # no default_amount, no default_rate_bp
  operator_input_label:
    fr: "Montant du pas-de-porte"
    en: "Key money amount"
  applies_when: {"lease_type": ["commercial", "business"]}
```

The proforma UI, when composing a lease that triggers this fee code, blocks generation until the operator has typed an amount into the field labelled by `operator_input_label`. The persisted line item captures `kind: operator_input` explicitly so an auditor can distinguish "policy said 100 000" from "operator typed 100 000".

**Recommendation:** Ship as a fifth calculation kind. Straightforward addition; no downstream API changes needed since consumers already handle line items as `(amount, currency)` tuples once resolved.

---

### Gap 4 — Discretionary commission rate with fixed option set

**Severity:** High. Directly requested by the agency; not covered by any existing framework primitive.

**What's missing:** Commission on pas-de-porte is `{10 %, 5 %, 0}` — a per-transaction operator choice from a predefined option set. Framework commission rules today are policy (`rate_bp` with optional tiers + predicates). "Operator picks from {1000 bp, 500 bp, 0 bp}" is not tiering; it's negotiation with governance guardrails.

**Framework implication:** Distinguish policy-rate (declared once, applied uniformly) from discretionary-rate (declared as an option set, operator picks per transaction). Both need audit — the policy-rate audits the *declared policy version consulted*, the discretionary-rate audits the *option chosen and the operator who chose it*.

**Resolution:** Extend the `commission_eligible` field from boolean to a small enum:

```yaml
commission_eligible: false                 # existing shape — no commission at all
commission_eligible: true                  # existing shape — policy rate from commission_rules applies
commission_eligible:                       # NEW — discretionary
  discretionary:
    options_bp: [1000, 500, 0]
    default_bp: 0
    reason_required: false                 # optional — force operator to give a reason if not choosing default
```

The proforma UI, for a fee line with `commission_eligible: {discretionary: ...}`, renders a small dropdown of the option set alongside the fee's amount input, defaulted to `default_bp`. The persisted line item captures both the chosen option and the fact that it was discretionary.

**Recommendation:** Ship this extension. Adds one nested schema shape to `commission_eligible`; consumers that only handle the boolean case are trivially updated (`discretionary` treated as "commission-eligible" with rate derived from the chosen option).

**Data correction on the shipped worked example:** flip `key_money.commission_eligible` from `false` to `{discretionary: {options_bp: [1000, 500, 0], default_bp: 0}}`.

---

### Gap 5 — Discount lines as first-class primitives on the proforma

**Severity:** Medium. The agency explicitly wants discount lines visible on the proforma; framework's `operator_overrides` pattern handles the *effect* but not the *representation*.

**What's missing:** The agency's NB on Rule 1 says "afficher les différentes lignes de remise (remise sur pas de porte, sur honoraires, etc)" — the proforma must show discount lines as first-class entries. The framework's `operator_overrides` mechanism ([`01-framework-proposal.md` §"Operator overrides — runtime adjustments with audit"](./01-framework-proposal.md)) edits an existing line's amount and records the delta as an override — it doesn't create a new "remise on X" line for the customer to read.

Cases (c) and (d) of Block A/C (discount on caution / waive caution) share the same shape: the operator wants to modify a line's amount at proforma generation, not after.

**Framework implication:** The framework already has the concept of composed line items. It needs a `discount_lines` slot alongside them:

```yaml
# In first_payment_composition rule:
- applies_when: {...}
  fee_codes: ["registration_fee", "stamp_duty"]
  deposit_months: 2
  discount_lines_allowed:
    - target_fee_code: "agency_fee"
      label: {"fr": "Remise sur les honoraires d'agence", "en": "Discount on agency fees"}
      max_percent: 100
    - target_fee_code: "key_money"
      label: {"fr": "Remise sur le pas-de-porte", "en": "Discount on key money"}
      max_percent: 100
    - target_fee_code: "@deposit"                # sentinel — targets the deposit-months-derived line
      label: {"fr": "Remise sur la caution", "en": "Discount on deposit"}
      max_percent: 100                           # 100 % = waive entirely
```

The proforma UI, when generating the proforma, exposes each `discount_lines_allowed` entry as an optional negative-line slot the operator can populate. When present, the discount lines render as their own entries (visible to the customer). Persisted line items capture `line_type: discount` so ledgers and rendering treat them appropriately.

**Sub-gap 5b — per-lease deposit override.** The same mechanism above handles cases (c) and (d) of Block A/C: `@deposit` as a sentinel `target_fee_code` allows the operator to reduce or waive the deposit line without needing a separate per-lease `deposit_months_override` field on the lease. Per Answer 2, discount and waive fall under the **same approval policy** (owner-approved) — so a single blanket `max_percent: 100` on the `@deposit` sentinel is correct; no per-discount-level policy differentiation is needed.

**Recommendation:** Ship `discount_lines_allowed` on composition rules + the `@deposit` sentinel. This satisfies Rule 1 (visible discount lines), Rule 4 (all four exception cases), and keeps the proforma composition surface unified rather than sprinkling per-lease override fields on the lease entity.

---

### Gap 6 — Proforma is not the same document as an invoice — **first-class in CIV**

**Severity:** High. Agency confirmed (round-2 clarification): the proforma is sent to the customer PRIOR to the first invoice, and must be treated as a first-class artifact — at minimum for CIV. Framework's foundational invariant #1 currently treats every generated artifact as immutable at generation time, which is wrong for proformas.

**What's missing:** The CIV workflow is: operator generates proforma → sends to customer → customer/operator negotiate → operator regenerates proforma with discount lines / operator-input amounts / composition-alternative pick → repeat until commitment → commitment triggers invoice generation. The proforma is a mutable quote that gets regenerated freely; only the invoice freezes and feeds the ledger.

**Framework implication:** Split the artifact lifecycle:
- **Proforma** — mutable draft, freely regeneratable, no ledger impact, no snapshot obligation. Represents the operator's current offer.
- **Invoice** — issued at customer commitment (typically at signature or first payment). Immutable, snapshot-frozen, ledger-generating. Foundational invariant #1 applies here, not to proformas.

Ripple through `01-framework-proposal.md`:
- Foundational invariant #1 needs to explicitly exclude proformas from the "documents immutable" clause.
- The `invoice_factory` gains a sibling `proforma_factory` (or an `artifact_type` parameter). Proformas can be freely regenerated with different discount/override inputs; invoices freeze on generation.
- Ledger creation triggers off invoice generation, never off proforma generation.
- Numbering: `tenant.numbering_schemes` gains a `proforma` key alongside the existing `invoice` key. Proformas get their own sequence; on conversion, the invoice gets a fresh invoice-sequence number (not reused from the proforma).

**Resolution:** Add §"Proforma vs invoice — separate artifact lifecycles" to `01-framework-proposal.md`. Concrete contract:

| Property | Proforma | Invoice |
|---|---|---|
| Editable after generation? | Yes — regenerate freely | No — snapshot at generation |
| Feeds ledger? | No | Yes |
| Snapshot rule (invariant #1)? | Not applicable | Applies |
| Transition path | Converts to invoice when the lease reaches the commitment gate | (terminal) |
| Numbering scheme | Separate `tenant.numbering_schemes` key: `proforma` | Existing: `invoice` |
| Superseded predecessors | Prior proforma versions retained but marked `superseded_by: <new proforma id>` for audit | N/A |

**Recommendation:** Ship in v9 alongside the composition resolver — the resolver's operator-input + discount-lines + alternative-pick outputs are meaningless without a mutable-proforma artifact to iterate on. Moved up in the phasing table.

---

### Gap 7 — `professional` vs `commercial` + `business` — terminology alignment

**Severity:** Low. Cosmetic but real — the framework's lease-type enum doesn't match the vocabulary Ivorian operators use.

**What's missing:** The agency uses `professionnel` as a single category. The framework's shipped worked examples use `commercial` and `business` as separate enum values (see `applies_when: {"lease_type": ["commercial", "business", "industrial"]}` on line 435). The lease-type UI form currently only offers `residential` and `commercial` (see `frontend/maagi-ui/src/features/leases/components/forms/LeaseBasicInfoForm.vue:163-164`), which suggests `business` and `industrial` are aspirational — no operator has ever picked them.

**Framework implication:** Either (a) collapse the aspirational values into `commercial`, (b) rename `commercial` → `professional` to match operator vocabulary and drop the aspirational values, or (c) keep the framework's broader enum but translate `professional` in French locales to encompass `commercial + business` in the UI.

**Recommendation:** (a) — collapse to `residential` + `commercial`, matching what the frontend already ships. `business` and `industrial` come back later if a market needs them and it turns out operators DO distinguish. Meanwhile the CIV pack's predicates use `commercial` and the French locale renders that as `professionnel` — the operator sees the vocabulary they expect.

---

### Gap 8 — Renewal composition depends on the operator's first-payment track choice

**Severity:** High. Surfaced only by the composition matrix; not visible from the original text rules.

**What's missing:** For Habitation < 500 000, the operator picks between Légalisation and Enregistrement at first invoice (Gap 1). The renewal composition then differs based on that first-invoice choice:

- Habitation < 500 000 **Légalisation** on first invoice → renewal is proportional registration only (2.5%).
- Habitation < 500 000 **Enregistrement** on first invoice → renewal is fixed registration (25 000 F) + stamp duty. (Not renewal fee — see Answer 7.)

The framework's `renewal_payment_composition` predicate vocabulary today accepts `lease_type`, `monthly_rent_lt/gte/between`, and boolean combinators. It has no way to key off "which first-payment track did this lease originally use". The persisted `first_payment_composition_choice` field that Gap 1's solution adds is the exact hook the renewal predicate needs.

**Framework implication:** Extend the `applies_when` predicate vocabulary with one new key:

```yaml
applies_when:
  first_payment_composition_choice: "residential_low_rent/enregistrement"
```

The predicate matches when the lease's persisted `first_payment_composition_choice` equals the given string. Combines with existing predicates via the usual `all_of` / `any_of` / `not`.

**Resolution:** Ship as a one-line extension to the closed predicate vocabulary. Full renewal encoding is in Update H below.

**Note on `recurring_fees` (`charges locatives`):** Answer 5 clarified this is a recurring monthly fee that hits every regular invoice cycle. It does NOT need a `prepay_recurring` primitive on composition rules — the invoice factory auto-attaches recurring codes to every monthly invoice, and the first monthly invoice happens to coincide with the first-payment onboarding invoice. So the first invoice bundles onboarding (deposit, prepay, agency, application, registration/legalization/stamp) + cycle #1 recurring (rent + recurring_fees). The renewal invoice is a distinct one-off document for renewal fees; recurring lines continue to hit their own monthly document. No composition-rule change needed for `recurring_fees`.

---

### Gap 10 — Per-composition-rule fee calculation override

**Severity:** Medium. Enables folding `registration_fee_fixed` back under `registration_fee` (Rule 2 discussion).

**What's missing:** Composition rules today reference fee codes by bare name — `fee_codes: ["registration_fee", "stamp_duty"]`. Each code carries one calculation (`default_kind` + amount/rate). The `frais d'enregistrement` line in the CIV composition has two calculation modes on the same code:

- Professionnel + Habitation<500k Légalisation + Habitation>=500k: proportional (2.5% × rent × months)
- Habitation<500k Enregistrement: fixed 25 000 F

Splitting into two codes (`registration_fee` + `registration_fee_fixed`) as an earlier revision proposed is rejected on the agency's guidance — same accounting concept shouldn't be split across two codes just because the calculation varies per usage.

**Framework implication:** Composition rules accept `fee_codes` entries as either a bare string (use the code's default calculation) or a structured object with per-usage overrides.

**Resolution:**

```yaml
# Current shape — bare string:
fee_codes: ["registration_fee", "stamp_duty"]

# Extended shape — mix of bare strings and per-usage overrides:
fee_codes:
  - {code: "registration_fee", kind: "fixed", amount: "25000"}    # override this usage
  - "stamp_duty"                                                   # default calc
```

The override object accepts the same calculation fields as the code definition (`kind`, `amount`, `rate_bp`, `base`) — but only those that make sense to vary per usage. Field validation is per-code (e.g., an override `{kind: "percent_of_base"}` on a code declared `kind: fixed` must supply `rate_bp` + `base`). Persisted line items still capture the resolved values as usual.

**Recommendation:** Ship. Small addition to the composition-rule schema; existing rules with bare-string `fee_codes` continue to work unchanged. Ledger + invoice consumers unaffected (they read resolved line items, not composition definitions).

---

## Proposed framework updates

Concrete edits to bring `01-framework-proposal.md` and the `cote_d_ivoire` pack seed into alignment with the CIV agency's rules.

### Update A — `01-framework-proposal.md` §"Charge catalog taxonomy"

Extend the calculation-kind enum to five values: `{fixed, percent_of_base, rent_multiplier, fixed_per_unit, operator_input}`. Add a subsection defining `operator_input` semantics (per Gap 3).

### Update B — `01-framework-proposal.md` §"Charge catalog taxonomy"

Add an optional `operator_parameters` + `quantity_expression` on fee codes (per Gap 2). Sample YAML in the `stamp_duty` example. Explicitly bound `quantity_expression` to multiplication-of-declared-parameters only — no arithmetic, no comparisons, no functions.

### Update C — `01-framework-proposal.md` §"Charge catalog taxonomy"

Extend `commission_eligible` from `bool` to `bool | {discretionary: {options_bp: [...], default_bp: N, reason_required: bool}}` (per Gap 4).

### Update D — `01-framework-proposal.md` §"Conditional compositions"

Add the `alternative_of` field on composition rules + the resolver-contract change (return alternative-set instead of single rule when multiple eligible rules share an `alternative_of` label). Add a persisted `first_payment_composition_choice` field on the lease for audit.

### Update E — `01-framework-proposal.md` §"Conditional compositions"

Add `discount_lines_allowed` on composition rules + the `@deposit` sentinel target (per Gap 5). This subsumes what would otherwise be per-lease `deposit_months_override` and equivalent per-fee override fields.

### Update F — `01-framework-proposal.md` §"Foundational invariants" #1

Add explicit carve-out: proformas are not documents in the invariant #1 sense; only invoices are. Then a new §"Proforma vs invoice — separate artifact lifecycles" spelling out the two artifact types (per Gap 6).

### Update G — `01-framework-proposal.md` §"CI pack — added system codes (v6)"

Data corrections + new codes on the worked example:

**Corrections to existing codes:**
- `renewal_fee.commission_eligible`: `false` → `true` (honoraires are agency revenue).
- `renewal_fee.applies_when`: `{lease_type: ["commercial", "business"]}` → `{any_of: [{lease_type: "commercial"}, {all_of: [{lease_type: "residential"}, {monthly_rent_gte: {amount: "500000", currency: "XOF"}}]}]}`. CIV L1 default (per Answer 7): renewal_fee is NOT collected for residential contracts with monthly rent < 500 000 F, regardless of first-payment track. Individual agencies who collect it in that segment override at L2.
- `key_money.commission_eligible`: `false` → `{discretionary: {options_bp: [1000, 500, 0], default_bp: 0}}`.
- `key_money.default_kind`: `fixed` → `operator_input`; remove `default_amount: "0"`.
- `key_money.applicability`: `["first_payment"]` → `["first_payment", "renewal_payment"]` (per Answer 3 — key money is charged at each contract-term start, including renewals).
- Update `stamp_duty` to use `operator_parameters` + `quantity_expression: "pages * copies"` instead of the prose note about operator pre-multiplication.

**No new `registration_fee_fixed` code.** Earlier revision proposed one; folded back under `registration_fee` via Gap 10's per-composition calculation override. See Update H for the composition-rule encoding.

**New system codes (surfaced by the composition matrix):**

- `application_fee` — `frais de dossiers`, agency onboarding fee. `default_kind: fixed`, placeholder L1 default (e.g. `"0"` with a `#TODO: agency sets` marker) since Answer 6 confirms **the amount varies per agency**. Expected mechanism: L2 override on `TenantSettings.LeaseDefaults.FeeCatalog.ApplicationFee.Amount`. `applies_when: null`, `applicability: ["first_payment"]`, `commission_eligible: true` (it's agency revenue). Category `onboarding_fee`.

- `recurring_fees` — recurring monthly ancillary charges (utilities pass-through, common-area upkeep, etc). Encodes what the CIV agency calls `charges locatives`. `default_kind: operator_input` (amount varies per property; agency-set at lease creation), `frequency: recurring_monthly`, `applicability: ["recurring"]` (recurring only — no special first-payment slot; the invoice factory attaches this code to every monthly invoice cycle including cycle #1, which coincides with the first-payment onboarding invoice), `commission_eligible: false` (pass-through to owner or utility provider). Category `recurring_ancillary`.

- Ensure `security_deposit` and `prepaid_rent` are declared as system codes even though their amounts derive from `deposit_months` and `prepaid_rent_months` — they need catalog entries for translation + display ordering + the rendering contract that they appear as visible lines. `default_kind: derived_from_composition`, `applicability: ["first_payment"]`, `commission_eligible: false`. (`derived_from_composition` is a sixth calculation kind but has no per-code amount input — the composition rule's `deposit_months` / `prepaid_rent_months` supply it.)

### Update H — `01-framework-proposal.md` §"Conditional compositions" — full worked example from the composition matrix

Replace the abbreviated example with the full compositions the matrix mandates. Each composition rule declares the one-off + prepay fees for that lease type/track. `security_deposit` and `prepaid_rent` come from `deposit_months` + `prepaid_rent_months` (rendered as visible lines per Update G). Recurring codes (`rent`, `recurring_fees`) are NOT enumerated in the composition — the invoice factory auto-attaches them from the lease's active recurring-fee set to every monthly invoice cycle, including cycle #1 (which coincides with the first-payment invoice).

`registration_fee` uses per-composition-rule calculation override (Gap 10) to switch between the proportional (2.5%) and fixed (25 000 F) modes without splitting into two codes.

**`first_payment_composition`** — 4 columns of the matrix become 4 composition rules (two of which share `alternative_of`):

```json
[
  {
    "applies_when": {"lease_type": "commercial"},
    "deposit_months": 2,
    "prepaid_rent_months": 2,
    "fee_codes": [
      "agency_fee", "application_fee",
      "registration_fee", "stamp_duty",
      "key_money"
    ]
  },
  {
    "applies_when": {"lease_type": "residential", "monthly_rent_lt": {"amount": "500000", "currency": "XOF"}},
    "alternative_of": "residential_low_rent",
    "label": {"fr": "Légalisation à la mairie", "en": "Legalization at the town hall"},
    "deposit_months": 2,
    "prepaid_rent_months": 2,
    "fee_codes": [
      "agency_fee", "application_fee",
      "legalization_fee"
    ]
  },
  {
    "applies_when": {"lease_type": "residential", "monthly_rent_lt": {"amount": "500000", "currency": "XOF"}},
    "alternative_of": "residential_low_rent",
    "label": {"fr": "Enregistrement", "en": "Registration"},
    "deposit_months": 2,
    "prepaid_rent_months": 2,
    "fee_codes": [
      "agency_fee", "application_fee",
      {"code": "registration_fee", "kind": "fixed", "amount": "25000"},
      "stamp_duty"
    ]
  },
  {
    "applies_when": {"lease_type": "residential", "monthly_rent_gte": {"amount": "500000", "currency": "XOF"}},
    "deposit_months": 2,
    "prepaid_rent_months": 2,
    "fee_codes": [
      "agency_fee", "application_fee",
      "registration_fee", "stamp_duty"
    ]
  }
]
```

Note: the second rule (Habitation<500k Légalisation) charges **only** `legalization_fee` (5 000 F flat) — **no registration fee, no stamp duty**. *(Agency correction 2026-08-03: the earlier matrix wrongly added proportional registration to the Légalisation track; the original text rule B-1-1 was right. Supersedes Answer 4.)* The third alternative (Enregistrement) uses `registration_fee` with a per-usage `fixed 25 000` override instead of the proportional default (Gap 10), plus `stamp_duty`.

`recurring_fees` and `rent` are absent from every rule — they're recurring codes attached automatically by the invoice factory to every monthly invoice cycle.

**`renewal_payment_composition`** — 4 columns of the renewal matrix become 4 rules keyed on `first_payment_composition_choice` (Gap 8) where the track choice matters. `renewal_fee` is included in every rule for which the CIV L1 default of `renewal_fee.applies_when` matches — which (per Answer 7) means commercial + residential>=500k, but NOT residential<500k:

```json
[
  {
    "applies_when": {"lease_type": "commercial"},
    "fee_codes": [
      "registration_fee", "stamp_duty", "renewal_fee", "key_money"
    ]
  },
  {
    "applies_when": {
      "all_of": [
        {"lease_type": "residential"},
        {"monthly_rent_lt": {"amount": "500000", "currency": "XOF"}},
        {"first_payment_composition_choice": "residential_low_rent/legalisation"}
      ]
    },
    "fee_codes": []
  },
  {
    "applies_when": {
      "all_of": [
        {"lease_type": "residential"},
        {"monthly_rent_lt": {"amount": "500000", "currency": "XOF"}},
        {"first_payment_composition_choice": "residential_low_rent/enregistrement"}
      ]
    },
    "fee_codes": [
      {"code": "registration_fee", "kind": "fixed", "amount": "25000"},
      "stamp_duty"
    ]
  },
  {
    "applies_when": {"lease_type": "residential", "monthly_rent_gte": {"amount": "500000", "currency": "XOF"}},
    "fee_codes": ["registration_fee", "stamp_duty", "renewal_fee"]
  }
]
```

Notes:

1. **`key_money` on commercial renewal** — per Answer 3, `key_money.applicability` extends to `renewal_payment` and the operator enters the renewed amount (0 if not renegotiated).
2. **Habitation<500k Légalisation renewal has NO fee lines** — no registration (agency correction 2026-08-03: the légalisation track carries no registration fee at all), no stamp duty, no renewal fee. *(Supersedes the earlier Answer 4, which said proportional registration.)*
3. **Habitation<500k Enregistrement renewal is fixed registration + stamp duty** — no renewal_fee per Answer 7 (CIV L1 default). An agency that collects it overrides at L2 by adjusting `renewal_fee.applies_when`.
4. **`recurring_fees` and `rent` continue on their own monthly cycle** — not on the renewal document, which is a one-off for renewal fees.

### Update I — `01-framework-proposal.md` §"CI pack — added system codes"

Add `discount_lines_allowed` on the professional/high-rent rule (Update H's third entry) to satisfy the Rule 1 NB:

```json
{
  "applies_when": {...},
  "fee_codes": ["registration_fee", "stamp_duty"],
  "discount_lines_allowed": [
    {"target_fee_code": "agency_fee", "label": {"fr": "Remise sur les honoraires d'agence"}, "max_percent": 100},
    {"target_fee_code": "key_money", "label": {"fr": "Remise sur le pas-de-porte"}, "max_percent": 100},
    {"target_fee_code": "@deposit", "label": {"fr": "Remise sur la caution"}, "max_percent": 100}
  ]
}
```

### Update J — Cross-reference in `00-inventory-current-state.md`

Add a footnote to §1 or wherever payment-composition inventory lives, pointing at `03-civ-agency-validation.md` as the primary validation source for the shipped CIV pack.

---

## What lands in code (implementation phasing)

Not every gap needs to ship in the next release. Ordering by (a) how many rules unblock and (b) framework surface area:

| Order | Update | Blocks | Effort |
|---|---|---|---|
| 1 | **G** — data corrections + three new codes on the CI pack worked example (`application_fee`, `recurring_fees`, plus `security_deposit`/`prepaid_rent` visibility; `renewal_fee.applies_when` narrowed per Answer 7; `key_money.applicability` extended to renewal per Answer 3) | Nothing; cheapest fix; stops shipping wrong worked-example values | Docs only |
| 2 | **A** — `operator_input` calculation kind | Rule 5 (pas-de-porte amount), and `recurring_fees` amount | Small (Go enum + resolver + one UI kind) |
| 3 | **C** — `commission_eligible.discretionary` | Rule 5 (pas-de-porte commission choice) | Small |
| 4 | **F** — proforma vs invoice artifact-lifecycle split — **elevated to first-class ship, not deferred** | Agency confirmed proforma is sent PRIOR to the first invoice and must be a first-class mutable artifact. Every composition-resolver output (operator inputs, discount picks, alternative selection) targets the proforma; without the split, invariant #1 forces immutability on iterations that must remain mutable. | Small docs; medium impl (`proforma_factory` sibling + `proforma` numbering sequence + ledger-boundary clarity) |
| 5 | **D + H** — `alternative_of` grouping + matrix-driven composition example | Rule 2 (low-rent residential path choice), and every subsequent renewal-composition rule | Medium (resolver contract change + lease-persistence field) |
| 6 | **Gap 8** — `first_payment_composition_choice` predicate on renewal `applies_when` | Renewal per first-payment-track (residential<500k Légalisation vs Enregistrement). No `prepay_recurring` primitive is added — `recurring_fees` naturally hits every monthly invoice cycle without composition-rule enumeration. | Small — one predicate-key addition |
| 7 | **Gap 10** — per-composition-rule fee calculation override (`fee_codes` entry accepts structured objects with `kind`/`amount`/`rate_bp` overrides) | Folds `registration_fee_fixed` back under `registration_fee`; enables the Enregistrement track without polluting the catalog | Small — composition-rule schema extension |
| 8 | **E + I** — `discount_lines_allowed` + `@deposit` sentinel | Rule 1 NB + Rule 4 (all four exceptions from the text rules; Answer 2 confirms single owner-approval policy) | Medium |
| 9 | **B** — `operator_parameters` + `quantity_expression` | Rule 1 (stamp-duty UX) — non-blocking, current pre-multiply workaround works | Medium |
| 10 | **G (continued)** — `stamp_duty` migration to `operator_parameters` | Blocked on B | Small |
| 11 | **J** — cross-reference in `00-inventory-current-state.md` | Nothing (docs housekeeping) | Trivial |

Order 1–8 satisfies every explicit line item in the composition matrix (both first invoice and renewal). 9–11 are followed-through cleanups.

---

## Answers from the agency (round 2, 2026-07-25)

The seven open questions raised in round 1 have all been answered. Reproducing here as authoritative record.

| # | Question | Answer | Framework impact |
|---|---|---|---|
| 1 | Copies convention — is 3 always the default for stamp duty, or does the operator vary it? | **Allow the operator to edit.** Default 3, editable. | Confirms Gap 2's `operator_parameters` design. No doc change. |
| 2 | Discount on caution vs waive caution — same approval policy? | **Same policy, all by the owner.** (Agency owner approves both.) | Confirms Gap 5's single-blanket `max_percent: 100` on `@deposit`. Update E's per-discount `max_percent` per-level is not needed. |
| 3 | Pas-de-porte on renewal — text rule "payé une seule fois" vs matrix ✓? | **Key money IS due at renewal.** No contradiction — the text-rule "once at the start" was read too literally; "the start" is per contract term, and renewal is a new term. | Removes Gap 9 as a gap. `key_money.applicability` extends to `renewal_payment`. Update H's commercial renewal composition includes `key_money`. |
| 4 | Habitation<500k Légalisation renewal — just proportional `registration_fee`, no other lines? | ~~**Correct — for renewals, this is exactly right.**~~ **⚠ SUPERSEDED 2026-08-03:** the agency clarified the **Légalisation track has NO registration fee at all** (first invoice = flat `legalization_fee` only; renewal = no fee lines). The original text rule B-1-1 was right; the matrix was wrong. See Revision History. | Matrix + Update H corrected (first-invoice + renewal Légalisation columns). |
| 5 | `charges_locatives` amount source — property-level or per-lease? | **These are recurring fees (name it as such) and included in the total invoice.** | Renamed code to `recurring_fees`. Model as recurring monthly (`frequency: recurring_monthly`), attached automatically by invoice factory to every monthly cycle (including cycle #1 which coincides with first invoice). No special first-invoice prepay primitive; drops the earlier `prepay_recurring` proposal. |
| 6 | `application_fee` default amount — uniform per pack or per-lease-type / per-rent-band? | **Varies per agency.** | L1 default is placeholder; L2 override on `TenantSettings.LeaseDefaults.FeeCatalog.ApplicationFee.Amount` is the expected setting mechanism. |
| 7 | Renewal fee collection mechanics for commercial tenants — payment-plan / split-payment need? | **No.** But: **agencies typically will NOT collect renewal_fee for residential contracts with monthly rent < 500 000 F.** Make this the default; allow agency L2 override. | CIV L1 `renewal_fee.applies_when` narrowed to `{any_of: [{lease_type: "commercial"}, {all_of: [{lease_type: "residential"}, {monthly_rent_gte: {amount: "500000", currency: "XOF"}}]}]}`. Update H's renewal compositions for Habitation<500k drop `renewal_fee` accordingly. |

**Additional round-2 clarifications** (beyond the numbered answers):

- **`registration_fee_fixed` folded back under `registration_fee`** — same accounting concept shouldn't split into two codes just because the calculation varies per usage. Introduces Gap 10 (per-composition-rule fee calculation override) and removes `registration_fee_fixed` from Update G's new-codes list.
- **`recurring_fees` (renamed from `charges_locatives`)** — Answer 5 clarification "name it as such".
- **Proforma is first-class** — Answer confirms the proforma is sent PRIOR to the first invoice, so Gap 6 is elevated from deferred to ship-in-v9.

No remaining open questions for this round.
