# CFG.2 — L1 consolidation: `config.country_profiles` (one row per country)

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.1 | 2026-10-30 | Initial spec. Country-per-row grain (confirmed); region defaults as region-scoped rows + most-specific-wins; merge the tax country-config (today a hardcoded Go map, NOT the empty `tax.country_configs` table) into L1 under a `tax` sub-tree; scaffold CI + 11 WA tax entries as `needs_review` placeholders ((b)); register `tax.*` keys in the config registry at L1 scope. Sequencing 2a–2d. |
| 0.2 | 2026-10-31 | **CFG.6-country (L1 write path) shipped.** `PATCH /api/v1/admin/config/countries/{code}` (SystemAdminOnly) sets/clears one top-level config section (`defaults`/`workflows`/`ui_schemas`/`tax`) of a country's own row; `GET …/history` + `POST …/rollback` expose the version history and restore-to-version. `PostgresCountryConfigStore` edits the row in place and appends a **whole-row** snapshot to `config.country_profile_versions` (the version table snapshots the full profile, not a single blob — so this is bespoke, not the generic CFG.5 helper); the first edit also snapshots the pre-edit baseline so rollback can return to the seeded original. Grant migration `20261031115203` adds `UPDATE ON config.country_profiles TO app_user` (the versions INSERT grant landed in CFG.5a `20261031095921`). Store integration suite (set/clear/history/rollback under app_user, proving the grant) + handler unit tests. Writes target `scope_level='country'` rows only; region rows are not edited here. |
| 0.3 | 2026-11-01 | **CFG.2d part 1 — `renter_document_culture` promoted to L0.** Its L1 copies (`config.country_profiles.config.defaults.renter_document_culture = "notice_first"` on the `west_africa` region row + `CI` country row) were pure duplication of the L0 registry default `documents.renter.default_locale` (`DefaultRenterDocumentCulture = notice_first`). Migration `20261101163114` strips them (guarded to `= 'notice_first'` so a genuine non-default override would be preserved). Behaviour-neutral: `GetRenterDocumentCultureForTenant` returns `("", nil)` when absent → the resolver falls through to the identical L0 default (only the provenance label flips `country`→`default`, which is now correct). Verified on dev + sharedcfg integration green. **`charge_schedule` is NOT promoted** — its L0 default is empty by design ("markets differ") and its L1 value is a jurisdiction-specific XOF barème; it correctly stays at L1. **Remaining 2d (data-gated, needs real jurisdictional values):** CI tax-line fix + FR/NA packs. |

## Problem / context

"Drop the dead `tax.country_configs`" (CFG.2, tracker) is only half the story. L1 country config lives in **three** places today, not one:

1. **`tenant.regulatory_profiles`** — the *live* L1 (4 rows): `id/name/region/countries[]/config` JSONB (keys `defaults`, `workflows`, `ui_schemas`), read by `PostgresRegulatoryProfileRepository` → the config resolver's L1 layer. Covers CI, FR, CA/US, and a 13-country `west_africa_default`.
2. **`tax.country_configs`** (DB table, 30 cols) — **0 rows, no DB reader**. Genuinely dead *as a table*.
3. **`countryConfigs` Go map** (`internal/modules/tax/domain/country_config.go`) — the *real* tax country config (`CountryTaxConfig`: tax rates by property type, payment deadlines, penalty/grace, declaration cycle, exemption thresholds, legal system). Hardcoded, **5 countries (SN, GH, NG, SL, LR)**. One consumer: `consolidated_tax_account.go` (tax-account create + payment-schedule validation).

So the content that must survive the merge is the **Go map**, not the empty table. The two live layers (regulatory vs tax) are **almost disjoint** — only **SN** is covered by both.

### Coverage today (one row per country)

| Country | Region | Regulatory (L1) | Tax (Go map) | Merge action |
|---|---|---|---|---|
| SN | west_africa | WA-default | ✅ | full merge (only country with both) |
| CI | west_africa | cote_d_ivoire (+ fee_catalog, ui_schemas) + WA-default | ❌ | author tax placeholder (b) |
| CM, ML, BF, GN, TG, BJ, NE, TD, CG, GA, CF | west_africa | WA-default | ❌ | author tax placeholder (b) — 11 countries |
| FR | europe | france | ❌ | tax out of (b) scope |
| CA, US | north_america | north_america_default | ❌ | tax out of (b) scope |
| GH, NG, SL, LR | *(no profile)* | ❌ | ✅ | tax-only (no regulatory tenant) |

## Decisions (confirmed)

1. **Grain = one row per country.** Region groupings (`west_africa_default`, …) become **region-scoped rows** (country_code NULL) rather than copying shared config into 13 country rows. The reader resolves **most-specific-wins: L0 → region row → country row**.
2. **Tax merge = (b):** carry the 5 Go-map countries as-is **and** author tax config for **CI + the 11 other WA-default countries** (12 new entries). FR/CA/US tax stays empty (out of scope). GH/NG/SL/LR stay tax-only.
3. **Scaffold, don't invent:** the 12 new tax entries are **placeholders marked `needs_review`** (structure from the SN/WA pattern; no fabricated fiscal numbers).
4. **Registry:** `tax.*` keys registered in the config registry at **L1 scope**, so they flow through `/config/effective` + per-field provenance like every other knob.
5. **Shared fields dedupe to the top level.** `currency`, `legal_system`, `language` appear in *both* layers → they become **top-level country columns**, not re-declared inside `tax`/`defaults` (so SN doesn't carry currency twice).

## Target schema

```
config.country_profiles
  id              uuid pk
  scope_level     text  NOT NULL CHECK (scope_level IN ('region','country'))
  region          text  NOT NULL                 -- west_africa | europe | north_america | …
  country_code    text  NULL                      -- NULL for region rows; ISO-2 for country rows
  currency        text  NULL                      -- top-level shared field
  legal_system    text  NULL
  language        text  NULL
  config          jsonb NOT NULL DEFAULT '{}'     -- sub-trees: tax / defaults / workflows / ui_schemas
  is_active       boolean NOT NULL DEFAULT true
  version         integer NOT NULL DEFAULT 1
  created_at / updated_at / updated_by
  UNIQUE (scope_level, region, country_code)       -- one region row per region; one row per country

config.country_profile_versions   -- mirrors the entity/tenant versioning pattern (CFG.5-consistent)
```

`config` JSONB sub-trees per country row:
- `tax` — `{ payment_schedule, payment_deadlines[], grace_period_days, penalty_rate, max_penalty_rate, declaration_cycle, declaration_deadline, amendment_period_days, tax_rates{}, exemption_threshold }` (from the Go map; 12 new = placeholders)
- `defaults` — `{ default_dial_code, renter_document_culture, fee_catalog[], … }` (regulatory)
- `workflows`, `ui_schemas` — regulatory, as today

Region rows carry only the shared regulatory sub-trees (e.g. WA-default's `workflows` + `renter_document_culture`); country rows carry country-specific overrides + `tax`.

## Seed (from current config)

**Region rows** (3): `west_africa` (workflows + `renter_document_culture=notice_first`), `europe` (france workflows/ui_schemas → or keep france as a country row — see note), `north_america` (NA-default workflows).

**Country rows** — tax sub-tree source:
- SN, GH, NG, SL, LR → **copied verbatim** from the Go map.
- CI + {CM, ML, BF, GN, TG, BJ, NE, TD, CG, GA, CF} → **`tax` placeholder**:
  ```json
  "tax": { "_needs_review": true, "currency": "XOF", "payment_schedule": "quarterly",
           "tax_rates": { "default": null }, "exemption_threshold": null,
           "penalty_rate": null, "grace_period_days": null, "declaration_cycle": "annual",
           "declaration_deadline": null }
  ```
  (CI also keeps its regulatory `defaults.fee_catalog` + `ui_schemas`.)
- CI's top-level `currency=XOF`, `default_dial_code=+225` from the regulatory profile.

## Decision — tax placeholders stay `_needs_review` (product, 2026-10-30)

CI + the 11 WA-default countries keep their `_needs_review` tax placeholders for now — **do not fill with
guesses**. Rationale: the country tax config drives only the tax module (`consolidated_tax_account`), which
KCRA's flows never exercise (no CI tax accounts), so `GetCountryTaxConfig("CI")` returning nil is harmless
and matches pre-consolidation behaviour; a wrong rate would only bite when a CI property-tax feature goes
live, which is exactly when authoritative DGI values are needed. The placeholders are visible in
`GET /admin/config/countries/{code}` so they're tracked, not lost. Fill them as a separate, data-sourced
task when a real CI tax requirement lands.

## Sequencing

- **CFG.2a — table + seed + reader (behaviour-neutral).** Create `config.country_profiles` (+versions), seed the merged rows (regulatory verbatim; tax from Go map + placeholders), add `CountryProfileRepository` + resolver L1 layer reading it. **Dual-read window:** resolver prefers `country_profiles`, falls back to `regulatory_profiles` until cutover proven. No consumer behaviour change (regulatory sub-trees identical; tax not yet read from L1).
- **CFG.2b — tax into L1 (the real merge).** Register `tax.*` in the config registry (L1 scope); add the L1-backed tax reader; migrate `consolidated_tax_account.go` (`GetCountryTaxConfig`) to resolve from `country_profiles` instead of the Go map. Equivalence test (L1 == Go map for SN/GH/NG/SL/LR).
- **CFG.2c — retire.** Drop the dead `tax.country_configs` table **and** the hardcoded `countryConfigs` Go map + `GetCountryTaxConfig`, once the L1 reader is the source of truth and the dual-read window is closed.
- **CFG.2d — packs/fixes.** CI tax-line fix + FR/NA packs; move identical-everywhere keys to L0.
  - ✅ **`renter_document_culture` promoted to L0** (migration `20261101163114`) — the L1 copies equalled the L0 default, so they were stripped; single source of truth is now the L0 knob `documents.renter.default_locale`.
  - ⛔ **`charge_schedule` NOT promoted** — not identical-everywhere: L0 default is empty by design ("markets differ"), the L1 value is a jurisdiction-specific XOF barème. It correctly stays at L1.
  - ⏸ **DEFERRED (not urgent — tax not applied):** CI tax-line (`invoice_tax_line`) fix + FR/NA packs + filling the CI/11-WA `_needs_review` tax placeholders. All data-gated (need correct jurisdictional / real fiscal values). Tracked in `docs/BACKLOG.md`. Per owner (2026-11-01): no urgency since tax isn't applied today.
  - **Audit (2026-11-01):** all 7 keys present in the L1 `defaults` sub-trees were checked against their L0 defaults — `renter_document_culture` was the **only** redundant-vs-L0 duplication. The rest are correctly L1: `currency`/`default_dial_code`/`fee_catalog`/`payment_profile` (per-country), `charge_schedule` + `payment_methods` (WA-specific — uniform across the two WA rows but **not** the L0 default, so promoting would wrongly apply WA values globally), and `move_inspection_template` (genuinely varies between rows). No further promotion candidates.

## Migration / safety

- RLS + grants mirror `tenant.regulatory_profiles` (global SELECT via `USING(true)`; writes gated to the system tenant). `country_profiles` lives in the `config` schema (consistent with `config.entity_configs`).
- Behaviour-neutral until CFG.2b: the resolver's regulatory sub-trees resolve identically; `consolidated_tax_account` keeps reading the Go map until 2b flips it.
- The `_needs_review` tax placeholders resolve to nulls — the tax reader (2b) must treat a `_needs_review` entry as "no usable tax config" (same as a missing country today) so a placeholder never silently yields a zero tax rate.

## Risks

- **Placeholder leakage:** a `_needs_review` tax row must never be treated as real fiscal config. Guard in the 2b reader + a startup warning listing un-reviewed countries.
- **Region-vs-country precedence bugs:** the most-specific-wins merge (L0 → region → country) must be covered by equivalence tests against the current regulatory resolver output.
- **GH/NG/SL/LR have no region/regulatory config** — their rows are tax-only; the reader must tolerate a country row with no regulatory sub-trees.
