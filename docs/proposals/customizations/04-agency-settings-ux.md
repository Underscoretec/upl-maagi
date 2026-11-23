# Agency Settings UX — How Knobs Reach the Operator

**Status:** Partially shipped — code-verified 2026-08-08. Residual: before/after diff view (see docs/BACKLOG.md §C).
**Author:** Platform engineering
**Companion to:** [`01-framework-proposal.md`](./01-framework-proposal.md), [`02-country-adaptive-forms.md`](./02-country-adaptive-forms.md), [`03-civ-agency-validation.md`](./03-civ-agency-validation.md)
**Date:** 2026-07-25

---

## Revision History

| Date | Change |
|---|---|
| 2026-07-25 | Initial draft. Written in response to a real design pressure: the CIV agency interviews keep surfacing new knobs, and the naïve "throw them all on a settings page" approach would drown any operator. This doc classifies every knob surfaced so far (across `01-framework-proposal.md` v9 and `03-civ-agency-validation.md`) by **where it gets set** — country pack, agency settings, per-lease, per-proforma — and specifies a preview-driven UX for the small remainder that actually belongs on a settings page. Includes ASCII mockups, anti-patterns, and a scaling contract for future clarifications. |
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Draft v1"). Evidence: `features/settings/` customizations UI + editors + live previews; no diff component. Tracked in docs/BACKLOG.md §C. |

---

## Why this doc exists

The customizations framework has accumulated real complexity as more agencies get interviewed:

- **10+ fee codes** with 6 calculation kinds and per-code `applies_when` predicates
- **8 composition rules** (4 first-invoice + 4 renewal, keyed on lease type × rent band × first-payment track choice)
- **Discretionary commission rates** with fixed option sets
- **Discount lines** with per-target-fee sentinels including `@deposit`
- **`operator_parameters`** with `quantity_expression`
- **`alternative_of`** grouping for operator-picked composition variants
- **Proforma-vs-invoice** artifact lifecycle
- **Per-composition calculation overrides** on `fee_codes` entries
- **L0–L3 four-layer resolution** with `first_payment_composition_choice` predicate keys

Presenting all of that as a settings page — even one organized by the framework's existing logical groups (Financial / Legal & Regulatory / Operations / Identity & Access / Branding & Communication / Approvals) — would overwhelm the operator. The complexity is not going away: more agencies means more knob variance. So the UX has to **absorb complexity growth without proportional operator burden**.

Two audiences:

1. **Framework designers** — the classification table below is a decision-forcing artifact. Every new knob a future agency interview surfaces gets classified into one of four buckets; misclassification is the leading cause of settings-page bloat.
2. **UI engineers implementing the settings surface** — the mockups + interaction contracts define the target shape. The framework hands over resolved values; the UI hands back overrides.

---

## Principle 1 — Stratify knobs by *where* they're set

Not every knob belongs on a settings page. Most of the complexity we've surfaced belongs at the moment of use, where the operator has the context to answer it. Four strata:

### Layer 0 — Country pack (L1)

**Set by:** Platform admin only. Rarely changes; changes only apply forward (per country-pack versioning).

**Not agency-facing.** Agencies see the *effect* — resolved defaults on their forms and invoices — but not the pack editor itself.

**Governance:** Handled by a separate platform-admin tool (out of scope for this doc). Country pack versions are immutable per lease pinning.

### Layer 1 — Agency settings (L2, edited rarely, ~5 knobs)

**Set by:** Agency admin (owner, primarily). Global to the agency, edited on a small dedicated settings surface.

**Contents:** *Only* the knobs that (a) every lease inherits by default and (b) genuinely vary per agency's business model, not per lease.

### Layer 2 — Per-lease (L3, set at lease creation)

**Set by:** Operator, during the lease creation form. Contextual — the operator has the lease-specific facts (rent amount, negotiated terms) at that moment.

**Contents:** Knobs that vary per lease but need to be locked in *before* the proforma is generated (so the composition resolver has them).

### Layer 3 — Per-proforma (runtime, at proforma generation / regeneration)

**Set by:** Operator, on the proforma preview surface. Editable across proforma regenerations; freezes on invoice conversion.

**Contents:** Knobs that are negotiation outputs — discount lines, stamp-duty pages/copies, per-line remises. The proforma is a mutable quote (per Gap 6); this is where negotiation lives.

---

## The complete classification — every knob surfaced so far

Reading `01-framework-proposal.md` v9 + `03-civ-agency-validation.md` end to end and classifying:

### Country pack (L1) — platform admin only

| Knob | Reason |
|---|---|
| Fee code catalog membership (`agency_fee`, `registration_fee`, `stamp_duty`, ...) | Codes are the framework's shared vocabulary; adding one is a platform release |
| Fee code `default_kind`, `base`, `frequency`, `applicability`, `category` | Structural — changing them changes semantics, not just amounts |
| Fee code `translations` (fr/en) | Platform-owned; agencies don't retranslate `Frais d'enregistrement` |
| Fee code `applies_when` (predicate) | Country-level rules (like "renewal_fee excludes residential<500k" per Answer 7) |
| `first_payment_composition` rule set | Rule structure is country-level; agencies edit values, not structure |
| `renewal_payment_composition` rule set | Same |
| `alternative_of` groupings | Country-level (CIV low-rent-residential has two lawful tracks; agencies can't add a third) |
| `commission_eligible.discretionary.options_bp` (`[1000, 500, 0]`) | Country-normalized option set for pas-de-porte commission |
| `operator_parameters` + `quantity_expression` on codes | Structural — a market's stamp-duty formula, not a per-agency choice |

### Agency settings (L2) — the small settings page

| Knob | Why it's here (not per-lease) | Default source |
|---|---|---|
| `application_fee` amount | Per Answer 6: varies per agency, uniform within an agency | Placeholder in L1 |
| Commission rate policy (per fee code where `commission_eligible: true`) | Agency-wide revenue-share decision, not per lease | Standard rates in L1 |
| Numbering scheme prefix + format (invoice, proforma, receipt, contract) | Agency identity + accounting convention | L1 default `{PREFIX}-{YYYY}-{SEQ}` |
| `renewal_fee.applies_when` L2 override | Agency's decision whether to collect for residential<500k | L1 default: exclude residential<500k |
| Approval policy routing (who approves discount lines, deposit waivers, commission adjustments) | Agency's internal governance | L1 default: agency owner |
| `deposit_months`, `prepaid_rent_months` default | Agency's standard offer; still overridable per-lease | L1 default: 2 / 2 |

**That's it — 6 knob categories total on the settings surface.** Everything else is either L1 (platform) or contextual (L3 lease-creation / L3 proforma).

### Per-lease (L3) — inline on the lease creation form

| Knob | Where it appears | Default |
|---|---|---|
| `lease_type` (`residential` \| `commercial`) | Basic Info tab | (required) |
| `monthly_rent` | Basic Info tab | (required) |
| `first_payment_composition_choice` (the `alternative_of` pick) | Auto-shown only if the resolver returns multiple alternatives for the entered `lease_type` + `monthly_rent`. Radio picker with the labels from each alternative. | The pack-specified default (if any) |
| `deposit_months` override | Financial section, only shown if operator toggles "customize deposit" | L2 agency default (usually 2) |
| `prepaid_rent_months` override | Same | L2 agency default (usually 2) |
| `key_money` amount (for commercial leases) | Auto-shown if `key_money` matches; `operator_input` calc kind | (required if shown) |
| `key_money` commission rate pick (`10 %` / `5 %` / `0 %`) | Radio picker next to the `key_money` amount | L1 `default_bp` |
| `application_fee` per-lease override | Only shown if operator toggles "customize" | L2 agency default |
| `recurring_fees` monthly amount | Financial section | (required — no meaningful default) |

### Per-proforma (runtime) — on the proforma preview

| Knob | Where it appears | Default |
|---|---|---|
| Stamp-duty pages + copies | On the `stamp_duty` line — small inline form (2 number inputs) | Copies default 3, pages required |
| `discount_lines_allowed` — operator adds a discount line | Each `discount_lines_allowed` entry from the composition rule renders as an "Add discount" affordance below the target line | None applied |
| Operator overrides on individual line amounts | Click a line's amount to edit; reason field appears | Original resolved amount |
| Any per-line note or memo | Small "note" affordance per line | Empty |

---

## Principle 2 — Preview-driven editing for the settings surface

The settings surface holds ~6 knob categories per §"Agency settings" above. That's small enough to fit on one page, but a raw form of 6 unrelated fields still lacks context ("what does changing this actually DO?").

Instead: the primary settings surface **is a preview of a mock invoice**. The agency sees what an invoice will look like for each lease-type / rent-band combination, and clicks a line to edit its underlying knob.

### Mockup — the primary settings surface

```
┌────────────────────────────────────────────────────────────────────────────────┐
│ Settings ▸ Invoicing                                    [Standard] [Advanced]  │
├────────────────────────────────────────────────────────────────────────────────┤
│                                                                                │
│ Preview: how your invoices will look                                           │
│                                                                                │
│ ┌─ Scenario ──────────────────────────────────────────────────────────────┐   │
│ │ Lease type: (○) Résidentiel   (●) Commercial                            │   │
│ │ Monthly rent: [   750 000  ] XOF   →  proportional-registration path    │   │
│ └─────────────────────────────────────────────────────────────────────────┘   │
│                                                                                │
│ ┌─ Première Facture (Proforma) ──────────────────────── [preview] ───────┐    │
│ │                                                                         │    │
│ │  Dépôt de garantie          (2 mois × loyer)          1 500 000 XOF ⚙  │    │
│ │  Avance de loyers           (2 mois × loyer)          1 500 000 XOF ⚙  │    │
│ │  Loyer mensuel (mois 1)                                 750 000 XOF    │    │
│ │  Charges récurrentes (mois 1)                            50 000 XOF ⚙  │    │
│ │  Honoraires d'agence                                    100 000 XOF ✎  │    │
│ │  Frais de dossiers                                       25 000 XOF ✎  │    │
│ │  Pas-de-porte                        (opérateur saisit à la création)  │    │
│ │  Droit d'enregistrement    (2,5 % × loyer × durée)     ── calculé ──   │    │
│ │  Frais de timbres          (500 × pages × copies)      ── calculé ──   │    │
│ │                                                                         │    │
│ │  Vous avez personnalisé 2 lignes par rapport au défaut Côte d'Ivoire.  │    │
│ │  [Voir mes personnalisations]  [Réinitialiser au défaut du pays]       │    │
│ └─────────────────────────────────────────────────────────────────────────┘    │
│                                                                                │
└────────────────────────────────────────────────────────────────────────────────┘

Legend: ⚙ = agency default (editable);  ✎ = customized from country default
        ── calculé ── = derived at generation, no default to set
```

### The interaction

- **Scenario picker** at top switches the preview between the 4 lease-type × rent-band combinations. Agency sees exactly what each combo produces without leaving the page.
- **Line-item icons** signal editability:
  - `⚙` — this line has an agency-editable default (deposit_months, recurring_fees rate, agency_fee amount, etc.)
  - `✎` — this line has been customized (in the CIV default it's a different value)
  - No icon — the line is derived at generation (stamp_duty from pages/copies, registration_fee from the % formula) or is operator-input-only (pas_de_porte). No agency-level default to set.
- **Click a `⚙` or `✎` line** → side panel opens with just the fields relevant to that line (amount, or `deposit_months`, etc.). No taxonomic navigation.

### Mockup — the side panel

```
┌────────────────────────────────────┐
│ Dépôt de garantie              [×] │
├────────────────────────────────────┤
│                                    │
│ Number of months of rent           │
│  [   2   ]                         │
│                                    │
│  ↑ Country default: 2              │
│  ↑ Your setting:    2 (unchanged)  │
│                                    │
│ This applies to every new lease.   │
│ Operators can override on a        │
│ specific lease at creation time.   │
│                                    │
│ [Save]   [Cancel]                  │
└────────────────────────────────────┘
```

Compact, in-context, no cross-reference to composition rules or fee catalogs. The framework primitives are invisible; the agency sees "how many months of rent for the security deposit".

---

## Principle 3 — Diff from country-pack default

Every editable value is visually marked as either **inheriting** (matches the CIV L1 default) or **customized** (differs from it). The mockup above already shows this in the primary preview via the `⚙` vs `✎` icons and the "You have customized 2 lines" summary.

Two affordances:

- **[Voir mes personnalisations]** ("View my customizations") — filter view showing only the ✎ lines. Answers "what have we changed from the country standard?"
- **[Réinitialiser au défaut du pays]** ("Reset to country default") — bulk revert with confirmation.

The framework backs this with L1 vs L2 values already tracked separately. The UI just needs to display the diff.

### Why this matters for growing complexity

As more agencies get interviewed, MORE knobs get added to the framework. If the settings surface grows in proportion, agencies drown. But if the surface stays preview-driven with diff-from-default coloring, **new knobs surface as new `⚙` icons on the same preview** — the agency doesn't have to *learn* them; they see the resolved default and only need to click if they want to change.

This is the load-bearing scaling property: **new primitives = new preview details, not new settings pages**.

---

## Principle 4 — Progressive disclosure

The settings surface starts **collapsed** — showing the preview at its default state. Every advanced control is behind an explicit affordance:

- The "Scenario picker" at top defaults to the most common combo (residential ≥ 500k for a typical CIV agency)
- The side panels are the ONLY place editable knobs surface; the main preview has no forms
- The "Advanced" tab (§Principle 6) is a separate top-level tab; nothing on the primary preview points at it unless the operator asks

Rationale: an agency that matches the CIV L1 defaults 100 % should see a fully-populated preview with zero calls to action. They open the page, verify their invoices look right, and leave. First-run experience: **read-only-by-default**.

---

## Principle 5 — In-context editing for volatile knobs

Per Principle 1, most knobs don't belong on the settings surface at all. They belong at the moment of use.

### Lease creation — the L3 knobs surface here

The existing lease creation form (`frontend/maagi-ui/src/features/leases/components/forms/LeaseBasicInfoForm.vue` + companions) gets small additions:

```
┌─────────────────────────────────────────────────────────────────────────┐
│ New Lease                                                Step 2 of 4    │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                         │
│ Type: (●) Résidentiel  (○) Commercial                                   │
│                                                                         │
│ Monthly rent:  [    400 000  ] XOF                                      │
│                                                                         │
│ ┌─ First-payment track ──────────────────────────────────────────────┐  │
│ │ ▲ Below 500 000 XOF — Ivorian regulation offers two invoicing      │  │
│ │   paths for residential leases. Please pick one:                    │  │
│ │                                                                     │  │
│ │   (○) Légalisation à la mairie  — 5 000 XOF forfait               │  │
│ │   (●) Enregistrement            — 25 000 XOF fixe + timbres        │  │
│ └─────────────────────────────────────────────────────────────────────┘  │
│                                                                         │
│ ┌─ Financial defaults ────────────────────── [Customize for this lease] │
│ │ Deposit:          2 months of rent      (agency default)              │
│ │ Prepaid rent:     2 months              (agency default)              │
│ │ Recurring fees:  [   50 000  ] XOF/month  (required)                  │
│ └───────────────────────────────────────────────────────────────────────┘
│                                                                         │
│ [Back]                                                    [Next →]      │
└─────────────────────────────────────────────────────────────────────────┘
```

Notes:

- The **track picker** appears *only* if the resolver returns >1 eligible composition rules for the entered lease_type + monthly_rent. For a Habitation ≥ 500 000 XOF the picker is absent; the operator never learns the framework has `alternative_of` groupings.
- **[Customize for this lease]** expands the deposit_months / prepaid_rent_months / application_fee overrides inline. Collapsed by default; agencies that use their standard values never see the customization affordances.
- For commercial leases, additional inputs appear: `key_money` amount (operator_input) + commission-rate radio (10/5/0).

### Proforma generation — the runtime knobs surface here

```
┌────────────────────────────────────────────────────────────────────────────┐
│ Proforma  #PRO-2026-0142      Lease: KCRA-2026-0341     [v3 — draft] 📎   │
├────────────────────────────────────────────────────────────────────────────┤
│                                                                            │
│  Dépôt de garantie                                          800 000 XOF ✎  │
│    ← reduced from 800 000 to 400 000 (Remise sur la caution)               │
│    Remise sur la caution                                   -400 000 XOF ✕  │
│                                                                            │
│  Avance de loyers                                           800 000 XOF    │
│  Honoraires d'agence                                        100 000 XOF ✎  │
│    Remise sur les honoraires (négociée)                     -25 000 XOF ✕  │
│  Frais de dossiers                                           25 000 XOF    │
│  Droit d'enregistrement (2,5 % × 400 000 × 24)              240 000 XOF    │
│  Frais de timbres                                           ⚠ à compléter  │
│    ┌ Pages: [ 5 ]  ×  Copies: [ 3 ]  = 15 × 500 = 7 500 XOF ─────────┐   │
│    │ [Confirmer]                                                       │   │
│    └────────────────────────────────────────────────────────────────────┘  │
│                                                                            │
│  [+ Ajouter une remise...]                                                 │
│  ┌ Cibles disponibles: ──────────────────────────────────────────┐        │
│  │ ○ Honoraires d'agence     ○ Pas-de-porte     ● Caution        │        │
│  │ Montant: [ ______ ] XOF   Motif: [ _____________________ ]    │        │
│  │ [Ajouter]                                                     │        │
│  └───────────────────────────────────────────────────────────────┘        │
│                                                                            │
│                                              Total: 1 548 000 XOF          │
│                                                                            │
│ [Regenerate]  [Convert to invoice]   Versions: v1 · v2 · v3 (current)      │
└────────────────────────────────────────────────────────────────────────────┘
```

Notes:

- **Stamp-duty inline form** appears only for lines whose fee code has `operator_parameters`. The operator fills pages + copies; the system computes qty and shows the resulting amount for confirmation.
- **[+ Ajouter une remise]** ("Add a discount") surfaces the `discount_lines_allowed` set from the composition rule. Operator picks a target (`@deposit`, `agency_fee`, `key_money`) from the allowed list, enters amount + reason.
- **Version history** at bottom right — proformas are freely regeneratable (per Gap 6); every regeneration creates a new numbered version. `superseded_by` links preserve audit.
- **[Convert to invoice]** is the one-way transition to the immutable, ledger-generating artifact. UI warns.

---

## Principle 6 — The Advanced tab for knobs that don't render on invoices

Some agency-settings knobs are invisible on the invoice preview:

- Commission rates (agency revenue-share, not customer-visible)
- Approval policy routing (who approves discount lines > threshold, deposit waivers, commission adjustments)
- Numbering scheme prefix + format (`{PREFIX}-{YYYY}-{SEQ}`) — visible in the invoice header, but changing format doesn't render meaningfully on a preview
- `renewal_fee.applies_when` L2 override toggle

These live under a second top-level tab: **[Advanced]**.

```
┌────────────────────────────────────────────────────────────────────────────┐
│ Settings ▸ Invoicing                             [Standard]  [Advanced ●] │
├────────────────────────────────────────────────────────────────────────────┤
│                                                                            │
│ ┌─ Commissions (agency revenue) ──────────────────────────────────────┐   │
│ │  Honoraires d'agence                       Commission: 100 % 📝     │   │
│ │  Frais de dossiers                         Commission: 100 % 📝     │   │
│ │  Honoraires de renouvellement              Commission: 100 % 📝     │   │
│ │  Pas-de-porte (opérateur choisit)          Options: 10 / 5 / 0 % 📝 │   │
│ └─────────────────────────────────────────────────────────────────────┘   │
│                                                                            │
│ ┌─ Approvals ─────────────────────────────────────────────────────────┐   │
│ │  Remise sur les honoraires                 Approver: Owner 📝       │   │
│ │  Remise / annulation de la caution         Approver: Owner 📝       │   │
│ │  Ajustement de commission                  Approver: Owner 📝       │   │
│ └─────────────────────────────────────────────────────────────────────┘   │
│                                                                            │
│ ┌─ Numbering schemes ─────────────────────────────────────────────────┐   │
│ │  Proforma          KCRA-PRO-{YYYY}-{SEQ:04} 📝                      │   │
│ │  Facture           KCRA-FAC-{YYYY}-{SEQ:04} 📝                      │   │
│ │  Reçu              KCRA-REC-{YYYY}-{SEQ:04} 📝                      │   │
│ │  Contrat           KCRA-BAI-{YYYY}-{SEQ:04} 📝                      │   │
│ └─────────────────────────────────────────────────────────────────────┘   │
│                                                                            │
│ ┌─ Renewal fee coverage ──────────────────────────────────────────────┐   │
│ │  Collect renewal fee (1,5 %) for:                                   │   │
│ │  [x] Commercial leases                                              │   │
│ │  [x] Residential ≥ 500 000 XOF                                      │   │
│ │  [ ] Residential < 500 000 XOF        ← Country default: excluded   │   │
│ └─────────────────────────────────────────────────────────────────────┘   │
│                                                                            │
└────────────────────────────────────────────────────────────────────────────┘
```

The Advanced tab uses **grouped list layouts** (not the preview pattern) because these knobs don't share a visualization surface with each other. Each group has 2-4 items; the whole tab fits on one screen without scrolling.

**Two tabs total** — Standard (preview) + Advanced (grouped list) — is the ceiling. Adding a third means we've failed to classify well.

---

## Anti-patterns to avoid

Explicit list of interaction shapes that would look tempting as we add more knobs but that we should reject:

1. **JSON / YAML editor** — a "raw configuration" tab for advanced users. Kills the diff-from-default guarantee and lets any change slip in unaudited. Framework primitives (`applies_when`, `commission_eligible.discretionary`, `alternative_of`, etc.) should never appear in the agency UI.

2. **Taxonomic navigation** — "Fee Catalog" / "Composition Rules" / "Commission Rules" / "Approval Policies" as separate settings pages. Forces the agency to learn our vocabulary. Preview-driven editing hides the taxonomy.

3. **"Reset to default" that loses L2 customization** — the [Réinitialiser au défaut du pays] button in the primary preview must confirm "You have 3 customizations that will be reset — proceed?" and log a settings-history event. Never silently overwrite.

4. **Forced settings review at onboarding** — no "Set up your invoicing" wizard on first login. The CIV L1 defaults are correct for most CIV agencies; interrupting onboarding to review them is friction with no payoff. First-run is the same as any-run: the settings page opens, the preview shows the defaults, and the agency can leave immediately.

5. **A "Save changes" button for the primary preview** — every knob edit in a side panel commits atomically. Batched save is a source of "I forgot to save" bugs; framework has audit trail per change, we don't need a manual commit.

6. **Deep validation dialogs at commit time** — validation lives at the primitive level (framework validates `commission_eligible.discretionary.options_bp` is a non-empty list, etc.). If an override is invalid, the side panel rejects it inline; no cross-form validation dialogs.

7. **Notifications framed as "Country pack updated — please review your settings"** — pack updates only apply forward per lease pinning. Agencies don't need to be alerted; new leases will use the new defaults. If we ever need agency review, it should be a specific-diff notification ("Country default for `agency_fee` changed from 100k to 120k — this affects new leases starting 2027-01-01. Your override is still 150k.") not a generic "review all settings".

---

## How this UX absorbs growing complexity

The load-bearing property of this design: **new framework primitives don't add new UI surfaces; they add new preview details on existing surfaces.**

Concrete tests against known upcoming primitives:

| Future primitive (v9 → v10) | Where it shows up in the UX | Does it add a new UI page? |
|---|---|---|
| Additional country pack (Ghana, Senegal) | Agency's `country` is set at tenant creation (Layer 0); the preview switches to that country's compositions automatically | No — same page, different scenarios |
| A new fee code (e.g. Ghana's `ghanapostgps_verification_fee`) | Appears as a new line in the preview when the scenario matches | No — same page, one more line |
| A new calculation kind (e.g. `percent_of_multiple_bases`) | Rendered on the preview as its computed amount; the ⚙ side panel exposes the inputs the operator needs | No |
| A new composition-rule field (e.g. `late_penalty_grace_days`) | New ⚙ affordance on the relevant preview line | No |
| A new `alternative_of` group for a different scenario | New track-picker on the lease creation form when the scenario applies | No |
| A new approval-policy category | New row in the Advanced tab's "Approvals" section | No |
| A new discount-line target sentinel (e.g. `@one_off_fees`) | New option in the "[+ Ajouter une remise]" target picker on the proforma | No |
| A new `operator_parameters` on some code | New inline form on that line during proforma generation | No |

Every entry in this table is "no — same page, incremental detail". If a future primitive can't be placed on an existing surface, that's a signal the classification is wrong (probably the knob doesn't actually belong at the layer it was proposed for).

---

## What the agency sees vs what the framework stores

Sanity-check that the primitives stay hidden. For the CIV agency's actual settings edits:

| Agency intent (natural language) | Where they click | What the framework stores |
|---|---|---|
| "Our agency fee is 100 000, not the CIV default" | Click `Honoraires d'agence` line in preview → side panel → enter 100000 | `TenantSettings.LeaseDefaults.FeeCatalog.AgencyFee.Amount = 100000` |
| "Our application fee is 25 000" | Click `Frais de dossiers` → side panel | `TenantSettings.LeaseDefaults.FeeCatalog.ApplicationFee.Amount = 25000` |
| "We collect the renewal fee even for small residential leases" | Advanced tab → Renewal fee coverage → check "Residential < 500 000 XOF" | `TenantSettings.LeaseDefaults.RenewalFeeCoverage.ResidentialUnder500k = true` (which the resolver reads as an override of the L1 `applies_when` predicate) |
| "This particular lease gets no deposit — the owner waived it" | Lease creation form → [Customize for this lease] → deposit_months = 0. Or later, proforma → discount line targeting `@deposit` for 100 %. | On the lease: `first_payment_composition_override.deposit_months = 0`. Or on the proforma: `discount_lines: [{target: "@deposit", amount: full_deposit, reason: "owner waived"}]` |
| "This commercial lease has 500 000 pas-de-porte at 5 % commission" | Lease creation form → key_money amount + commission-rate radio | On the lease: `first_payment_amounts.key_money = 500000`, `commission_choices.key_money = 500` |

None of these interactions expose `applies_when`, `commission_eligible.discretionary`, `alternative_of`, or `first_payment_composition_choice`. The framework's primitives are entirely subterranean.

---

## Open questions / decisions deferred

1. **Multi-language content in the diff view.** The preview shows French labels for a CIV agency, but the agency admin might be an English speaker. Do we show both, or switch based on user preference? Framework has `translations` on every code; UI needs a language toggle. Deferred — not blocker for v9.

2. **"Effective as of" for L2 overrides.** If the agency changes their `application_fee` amount today, does it apply to leases created starting today only, or retroactively to leases created earlier? Framework already does lease pinning to pack versions; L2 changes need the same treatment. Should be spec'd before shipping the settings surface.

3. **Read-write vs read-only mode for the settings page.** Should the settings page have an "Edit" mode (like GitHub file editing) or be always-editable inline? Inline is smoother for one-off changes but scares agencies who fear "clicking the wrong thing". Recommendation: always-editable inline with confirm-on-change side panels — no separate edit mode. Confirm with UX before shipping.

4. **Scenario picker for renewal previews.** The preview shown above is for the first invoice. Renewal previews need their own scenario picker (with the additional `first_payment_composition_choice` dimension for residential<500k). Adds one dropdown; probably fine, but could crowd the top. Design detail.

5. **Handling agencies with multiple business units.** A single tenant might run both a Professionnel-focused branch and a Résidentiel-focused branch with different `application_fee` amounts. Framework has one `TenantSettings` per tenant. Do we need per-business-unit overrides? Not raised by the CIV agency yet, but plausible. Out of scope; deferred until a real ask surfaces.

6. **Mobile / tablet layout.** The preview mockup is desktop-first. Small-screen adaptation needs its own design pass. Deferred.

---

## Cross-references

- **[`01-framework-proposal.md`](./01-framework-proposal.md)** — the primitives being exposed. Specifically §"Charge catalog taxonomy", §"Conditional compositions", §"Operator overrides", §"Approval workflow framework", §"Per-tenant numbering schemes", §"Settings UI mockups" (superseded by this doc).
- **[`02-country-adaptive-forms.md`](./02-country-adaptive-forms.md)** — the `ui_schemas` mechanism that adapts forms per country pack. This doc's preview pattern extends the same principle to the settings surface.
- **[`03-civ-agency-validation.md`](./03-civ-agency-validation.md)** — the real agency rules whose complexity drove this proposal. The knob classification in §"The complete classification" tracks every primitive surfaced there.

The `01-framework-proposal.md` §"Settings UI mockups" section (added in v3, based on the older logical-groupings taxonomy) is now **superseded** by this doc. A cross-reference note added to 01 in the next revision.

---

## Migration path — from what's shipped today

The existing `AccountingSettings.vue` page (per `01-framework-proposal.md` §"Mapping to the existing Accounting Settings page") is already the L2 override surface for `TenantSettings.LeaseDefaults.PaymentProfile.FirstPayment.FeeCodes` (a comma-separated list). Moving to the preview-driven surface in this doc is a UI refactor, not a data migration — L2 overrides continue to persist in the same schema.

Phased rollout:

1. **Ship the preview-driven Standard tab** for the CIV agency first. Verify the invoice preview matches their actual invoices. Iterate.
2. **Ship the Advanced tab** with commission / approvals / numbering / renewal-fee-coverage sections. Same page, second tab.
3. **Add lease-creation inline controls** (deposit override, track picker, key_money commission-rate picker) once the composition resolver is live.
4. **Ship the proforma preview** with editable discount lines + `operator_parameters` inline forms. Depends on Gap 6 (proforma-vs-invoice) shipping in framework v9.
5. **Retire the old `AccountingSettings.vue`** once the preview-driven page has feature parity.

Each phase is independently shippable — an agency can use the new Standard tab while the Advanced tab is still on the old surface.
