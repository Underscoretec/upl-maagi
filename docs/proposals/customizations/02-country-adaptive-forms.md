# Country-Adaptive Forms — Design & Implementation Contract

**Status:** Partially shipped — code-verified 2026-08-08. Residual: extend ui_schema beyond property_address + phone to remaining forms (see docs/BACKLOG.md §C).
**Author:** Platform engineering
**Companion to:** [`01-framework-proposal.md`](./01-framework-proposal.md) §"Country packs shape the UI, not just seed the data"
**Date:** 2026-07-03

---

## Revision History

| Date | Change |
|---|---|
| 2026-07-03 | Initial draft. Extracts the concrete field-schema contract + per-country worked mappings out of `01-framework-proposal.md` so the primary proposal stays at the "why" altitude and this doc carries the "how" for each jurisdiction. |
| 2026-07-03 | Correctness pass. Country name is **Côte d'Ivoire** throughout (not "Ivory Coast"). **Pack ID convention** made explicit and applied uniformly (see §"Pack ID convention"): country packs use the bare country slug (`cote_d_ivoire`, `france`, `senegal`, `ghana`); only regional/fallback packs keep the `_default` suffix (`west_africa_default`, `north_america_default`). Existing shipped `ivory_coast` and `france_default` DB rows flagged for rename migrations. Address `street` is **optional** for Côte d'Ivoire + Senegal — properties there are typically identified by commune + lot + landmarks; new optional `landmark` field added to capture site descriptions. Ivorian business registration simplified to RCCM only (removed `cc_number` — that's the Compte Contribuable, a tax ID, not a business registration). Property tax section corrected: for Côte d'Ivoire the identifier is the **NCC (Numéro de Compte Contribuable)** — assigned to the owner, not the property — and it's **already modeled in code** as `tax.property_tax_accounts` (owner-level, per-jurisdiction, encrypted NCC + tax center + accounting post). The framework's `property_tax_identifier` UI schema stays reserved for jurisdictions where the tax ID is actually attached to the property (FR: numéro fiscal du bien; US: APN); Côte d'Ivoire / Senegal / Ghana have empty `property_tax_identifier`. No new `owner_tax_identifier` UI schema — the tax module owns that surface via the existing tax-account entity. |
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Draft v1"). Evidence: `shared/customizations/ui_schema.go` + resolver + `GET /customizations/ui-schemas/:name`; PropertyForm/phone iterate schema. Tracked in docs/BACKLOG.md §C. |

---

## Why this doc exists

The framework's foundational invariant #4 says country packs shape the UI, not just seed the data. `01-framework-proposal.md` establishes the principle; this doc is the **implementation contract** — the exact schema, the closed vocabulary of validators, and the per-country field mappings that engineering needs to populate the cote_d_ivoire, ghana, senegal, france, and future packs.

Two audiences:

1. **Platform engineers writing pack migrations** — this doc's per-country tables tell you exactly what fields to declare and what validation to attach.
2. **Module authors writing UI or handlers** — this doc's schema section defines the exact vocabulary you can rely on when consuming resolver output.

Nothing here is speculative. Every field listed is a concrete jurisdictional requirement that the platform will hit as it expands beyond Côte d'Ivoire.

---

## Pack ID convention

Two shapes of pack exist, and their IDs signal which is which:

| Shape | ID convention | Examples | Meaning |
|---|---|---|---|
| **Country pack** — covers exactly one country | Bare country slug (lowercase, ASCII, underscores) | `cote_d_ivoire`, `france`, `senegal`, `ghana`, `us` | The authoritative pack for that country |
| **Regional / fallback pack** — covers multiple countries | Suffixed with `_default` | `west_africa_default`, `north_america_default`, `europe_default` (future) | Used when no more-specific country pack matches at resolver time |

The `_default` suffix carries the meaning "*this is the fallback when nothing more specific applies*". A country pack does not need it — there's only one authoritative pack per country by definition, so the suffix would be redundant.

**Currently shipped (needs migration):**

| Existing ID | Should be | Reason |
|---|---|---|
| `ivory_coast` | `cote_d_ivoire` | Wrong country name + missing conformance to the country-slug convention |
| `france_default` | `france` | Country pack; the `_default` suffix is misleading |

These renames are a data migration in a follow-up PR — every reference in `tenant.organizations.settings.regulatory_profile` also has to be updated in the same transaction. Tracked as a small pre-req to Phase M2 of §"Migration path".

## The `ui_schemas` contract

A country pack's `config.ui_schemas` is a **map from schema name → field list**. Schema names are drawn from a closed vocabulary keyed by the module that consumes them:

| Schema name | Consumed by | Purpose |
|---|---|---|
| `property_address` | `PropertyCreateForm.vue`, `PropertyEditForm.vue`, address rendering in owner/renter portals | Address fields per country's postal / cadastral convention |
| `property_tax_identifier` | Same as above, in the "Legal & fiscal" section of the property form | Country-specific property tax ID label + validation |
| `business_registration` | `TenantOnboardingForm.vue`, agency settings | Business ID(s) — RCCM, SIRET, TIN, etc. |
| `person_identifier` | Owner/renter/vendor onboarding forms | National ID / passport / residency card per country convention |
| `phone` | Every phone-input surface | Country code prefix, format hint, validation |
| `currency_display` | Formatters app-wide | ISO 4217 code, decimal separator, thousand separator, symbol placement |
| `postal_address` | Contact card renderers | Multi-line address printing (billing letters, receipts, statements) |

Extending this list = platform release (a new module needs a new schema). Adding a field to an existing schema for a specific country = just a pack migration.

### Field-declaration vocabulary

Each field in a schema is:

```json
{
  "key":         "commune",
  "input":       "text",
  "required":    true,
  "label_key":   "address.commune_ci",
  "hint_key":    "address.commune_ci.hint",
  "validation":  {"pattern": "^[A-Za-zÀ-ÿ '-]{2,40}$"},
  "value":       null,
  "applies_when": null
}
```

**Closed enum of `input` types** — extending is a platform release:

| `input` | Renders as | Wire type |
|---|---|---|
| `text` | Text input | string |
| `number` | Number input, optional `min` + `max` | number |
| `select` | Dropdown; requires `options: [{value, label_key}]` | string |
| `date` | Date picker | ISO 8601 date string |
| `phone` | Phone-formatted input, prefill from schema's `default_country_code` | E.164 string |
| `readonly_country` | Static text; `value` supplies the country name (localized) | ISO 3166-1 alpha-2 string |
| `digital_address` | Free-text with format validator + resolver hook for e.g. GhanaPostGPS geocode lookup | string |
| `email` | Email input, HTML5 validation | string |
| `checkbox` | Boolean toggle | bool |

**Closed enum of `validation` predicates**:

| Predicate | Meaning | Example |
|---|---|---|
| `pattern` | Regex (server-validated, client-hinted) | `"^[0-9]{13}$"` for FR numéro fiscal |
| `min`, `max` | Numeric bounds (input=number) | `{"min": 0, "max": 100}` |
| `min_length`, `max_length` | String length | `{"min_length": 8, "max_length": 20}` |
| `enum` | Whitelisted values | `["GA", "AS", "BA", ...]` (Ghana regions) |
| `one_of_ids` | Value must match a row in a referenced platform catalog | `"one_of_ids": "ghana_regions"` |

Adding a new predicate = platform release + validator implementation. No user-defined validators.

### Rendering rules

- The module iterates over the resolved schema's `fields` list in the order supplied. Order matters and is the pack author's responsibility.
- Labels come from the framework's i18n layer via `label_key`. Missing labels fall back to `key` (rendered as `snake_case → Snake case`).
- Missing hints are simply not rendered — no fallback text.
- `applies_when` uses the same predicate language as `first_payment_composition` in the main proposal, evaluated against the entity being edited (e.g. hide `parcelle` if `lease_type = commercial`). Same closed-vocabulary rules.

---

## Per-country worked mappings

The following tables spell out what each shipping pack declares for each schema. These are the migrations engineering will write against.

### Address schema

The most-varying surface. Each country's convention is different.

| Field concept | `cote_d_ivoire` | `senegal` | `ghana` | `france` | `us` (future) |
|---|---|---|---|---|---|
| Street line | `street` (**optional**) | `street` (**optional**) | `street` (required) | `street` (required, `numéro et rue`) | `street` (required) |
| Line 2 (apt/floor) | — | — | — | `line2` (optional, `complément d'adresse`) | `line2` (optional) |
| Landmark / repère | `landmark` (optional, `Repère` — e.g. "En face de la pharmacie X") | `landmark` (optional) | — | — | — |
| Digital address code | — | — | **`ghana_post_gps`** (required, `^[A-Z]{2}-[0-9]{3}-[0-9]{4}$`) | — | — |
| Commune / Municipality | `commune` (required) | `commune` (required) | — | — | — |
| Region | — | `region` (required, enum) | `region` (required, enum: GA/AS/BA/…) | — | `state` (required, enum, 50 states + DC) |
| District / Department | `departement` (optional) | `departement` (optional) | `district` (required) | `departement` (optional, 2-3 digits) | `county` (optional) |
| Postal code | — | `postal_code` (optional, 5 digits) | — | **`code_postal`** (required, 5 digits) | **`zip`** (required, `^[0-9]{5}(-[0-9]{4})?$`) |
| City / Locality | `city` (required) | `city` (required) | `locality` (required) | `ville` (required) | `city` (required) |
| Country | `country: "CI"` readonly | `country: "SN"` readonly | `country: "GH"` readonly | `country: "FR"` readonly | `country: "US"` readonly |
| Cadastral: lot | `lot` (optional) | — | — | — | — |
| Cadastral: îlot | `ilot` (optional) | — | — | — | — |
| Cadastral: parcelle | `parcelle` (optional) | `parcelle` (optional) | — | `parcelle` (optional, cadastre.gouv.fr format) | — |
| Cadastral: section | — | `section` (optional) | — | `section` (optional, cadastre) | — |
| APN (US) | — | — | — | — | `apn` (optional, format varies by county) |

**Why `street` is optional in CI + SN:** In practice, Ivorian and Senegalese properties are identified by **commune + lot + landmarks** rather than a formal street name. Many neighbourhoods (Cocody-Riviera, Yopougon, Treichville) don't have street signs or a stable street numbering; the site is described relative to a landmark ("En face de la pharmacie Sainte-Marie, à côté du lycée technique"). Making `street` required would force operators to invent addresses that don't exist. The `landmark` field is the canonical way to capture the description-based site identifier.

Locale note: label keys map to the primary locale of the pack (`fr` for CI/SN/FR; `en` for GH/US). Secondary locale hints when available.

### Property tax identifier

**Important scope note.** This schema is for **property-attached** tax identifiers — cases where the taxing authority issues an ID that belongs to the property itself (regardless of who owns it at any given time). Examples: French `numéro fiscal du bien` (13 digits, tied to the parcel forever), US `APN` (Assessor's Parcel Number).

For jurisdictions where the tax ID is instead attached to the **owner** — including Côte d'Ivoire's **NCC (Numéro de Compte Contribuable)** — the existing `tax.property_tax_accounts` entity in the `tax` module is the source of truth. It carries the encrypted NCC + Centre d'imposition + Poste comptable, keyed by owner + jurisdiction. The framework does NOT introduce a parallel UI schema; the tax module owns that surface.

| Country | Field | Label (primary locale) | Validation |
|---|---|---|---|
| `cote_d_ivoire` | *(empty — see note above; NCC lives on `tax.property_tax_accounts`)* | — | — |
| `senegal` | *(empty — see note above; NINEA and equivalents attach to the taxpayer, not the property)* | — | — |
| `ghana` | *(empty for property; TIN attaches to the taxpayer)* | — | — |
| `france` | `numero_fiscal` | `Numéro fiscal du bien` | pattern `^[0-9]{13}$`, required |
| `us` | `apn` | `APN (Assessor's Parcel Number)` | format varies by county; free text with soft length hint |

For countries with an empty `property_tax_identifier` schema, the property form renders no fiscal-ID field. The owner's tax accounts appear on the owner's page instead — same operator UX as today.

### Business registration

For tenants signing up as agencies.

| Country | Required fields | Notes |
|---|---|---|
| `cote_d_ivoire` | `rccm_number` (`^CI-[A-Z]{3}-[0-9]{4}-[A-Z]-[0-9]{4,6}$`) | Only the RCCM is a business registration in Côte d'Ivoire. The Compte Contribuable (CC / NCC) is a tax account — modeled separately per §"Property tax identifier" above; not a business registration field. |
| `senegal` | `rccm_number` (`^SN-[A-Z]{3}-[0-9]{4}-[A-Z]-[0-9]{4,6}$`), `ninea` (`^[0-9]{9}[0-9A-Z]{3}$`) | NINEA is Senegal's national business + tax ID and IS a business registration there (distinct from the Ivorian model). |
| `ghana` | `rgd_number` (Registrar General's Department, pattern `^C[SVK][0-9]{10}$`), `tin` | Two IDs, both required |
| `france` | `siret` (`^[0-9]{14}$`), optional `siren` (derived — 9 first digits) | SIRET auto-validated by Luhn check |
| `us` | `ein` (`^[0-9]{2}-[0-9]{7}$`), optional `state_registration_number` | EIN is federal; state ID varies |

### Person identifier (owners, renters, vendors)

| Country | Field | Notes |
|---|---|---|
| `cote_d_ivoire` | `cni_number` (CNI, `^C[0-9]{9}$`) or `passport_number` (either/or) | Presence of one is required |
| `senegal` | `cin_number` or `passport_number` | Same either/or |
| `ghana` | `ghana_card_number` (`^GHA-[0-9]{9}-[0-9]$`), passport as fallback | Ghana Card widely rolled out; passport still allowed |
| `france` | `id_carte_national` OR `passeport` OR `titre_de_sejour` (residency card) | Three-way choice — schema declares all three as `applies_when: person.doc_type = X` |
| `us` | Free-text with type dropdown (SSN, driver's license, state ID, passport) | SSN validation optional (many US tenancy laws restrict collection) |

### Phone

Simple schema, no field list — carries a country-code prefix + format hint:

| Country | `default_country_code` | Format hint |
|---|---|---|
| `cote_d_ivoire` | `+225` | 10 digits, starts with 0 |
| `senegal` | `+221` | 9 digits |
| `ghana` | `+233` | 9 digits, no leading 0 |
| `france` | `+33` | 9 digits, no leading 0 |
| `us` | `+1` | 10 digits (NPA-NXX-XXXX) |

### Currency display

Every module rendering a money value consults `currency_display`:

| Country | `iso_code` | Symbol | Symbol placement | Decimal separator | Thousand separator | Fraction digits |
|---|---|---|---|---|---|---|
| `cote_d_ivoire` | XOF | F CFA | suffix (`150 000 F CFA`) | `,` | ` ` (nbsp) | 0 |
| `senegal` | XOF | same | same | same | same | 0 |
| `ghana` | GHS | GH₵ | prefix (`GH₵ 1,500.00`) | `.` | `,` | 2 |
| `france` | EUR | € | suffix (`1 500,00 €`) | `,` | ` ` (nbsp) | 2 |
| `us` | USD | $ | prefix (`$1,500.00`) | `.` | `,` | 2 |

The existing `Money` value object already supports multi-currency; this schema tells renderers how to format.

### Postal address (for printed documents)

Multi-line rendering rules for receipts, statements, invoice headers.

Format strings — literal text + interpolated fields:

| Country | Rendered format |
|---|---|
| `cote_d_ivoire` | `{{name}}\n{{street}}\n{{commune}}, {{city}}\n{{country}}` |
| `ghana` | `{{name}}\n{{street}}\n{{ghana_post_gps}}\n{{locality}} — {{district}}, {{region}}\n{{country}}` |
| `france` | `{{name}}\n{{street}}{{#if line2}} — {{line2}}{{/if}}\n{{code_postal}} {{ville}}\n{{country}}` |
| `us` | `{{name}}\n{{street}}{{#if line2}}, {{line2}}{{/if}}\n{{city}}, {{state}} {{zip}}\n{{country}}` |

These are Handlebars templates (the framework's existing document-template layer, per the main proposal). Snapshotted with rendered documents so a re-print of a 2024 lease uses the 2024 country pack's format even if we ship a new one in 2026.

---

## Migration path

### Phase M1 — Schema plumbing (backend)

1. Extend `RegulatoryProfileConfig` (Go type) with a `UISchemas map[string]UISchema` field. Round-trips through the existing JSONB column.
2. Add `UISchemaResolver` — first concrete resolver beyond `FeeCatalogResolver`. Reads L1 (pack) then L2 (tenant per-field overrides where allowed).
3. Add server-side validators for the closed enum of `input` types + `validation` predicates. One `internal/shared/customizations/schema_validator.go` file, keyed by predicate.

Estimate: 3-5 days per module (property, tenant, owner, renter, vendor).

### Phase M2 — Côte d'Ivoire pack migration (data-only)

Populate `ui_schemas.property_address`, `property_tax_identifier` (empty for CI), `business_registration`, `person_identifier`, `phone`, `currency_display`, `postal_address` for the `cote_d_ivoire` pack. Values match today's hardcoded Vue form fields exactly — no behavior change in prod. Includes the DB rename `ivory_coast` → `cote_d_ivoire` (data migration touches `tenant.regulatory_profiles` + every tenant's `settings.regulatory_profile` reference in one transaction).

### Phase M3 — Frontend schema-driven forms (per module)

Rewrite `PropertyCreateForm.vue`, `PropertyEditForm.vue`, `TenantOnboardingForm.vue`, address renderer components to iterate over the resolved schema. One module per PR.

Lint rule enabled per module as it lands.

### Phase M4 — First non-CI pack (Ghana)

Ship `ghana` with fully-populated `ui_schemas`. Validate against the module code by having engineering create + edit a property as a Ghanaian test tenant. First real proof of transparency: same module code, different form.

### Phase M5 — Additional packs

Senegal, France, US on their own cadences, each pack a single migration.

---

## What this doc explicitly does NOT specify

- **Visual layout / grouping** — how a form arranges its fields on the page. Modules own that.
- **Conditional field visibility beyond `applies_when`** — the closed predicate vocabulary already documented.
- **Rich text / HTML in labels or hints** — labels are strings, period.
- **Client-side computed fields** — anything derived is server-side.
- **Field-level access control** — permissions are checked at the module handler, not by the schema.
- **Multi-column layout, wizards, or step forms** — those are UX patterns; the schema is data.

---

## Related documents

- [`01-framework-proposal.md`](./01-framework-proposal.md) — the authoritative framework proposal; §"Country packs shape the UI, not just seed the data" is where this doc's principle is declared.
- [`00-inventory-current-state.md`](./00-inventory-current-state.md) §1.6 — current state of `tenant.regulatory_profiles` and the `address_schema` field already carried by cote_d_ivoire.
- `/docs/architecture/customizations-resolver.md` — engineering reference for the 4-layer resolver mechanic that this doc's schemas resolve through.
