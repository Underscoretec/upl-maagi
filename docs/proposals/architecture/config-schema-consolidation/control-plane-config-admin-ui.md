# Control-plane Configuration admin UI (L0 platform + L1 country)

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.1 | 2026-11-01 | Initial design. The platform-admin Configuration control plane: a Platform-knobs (L0) tab + a Country-profiles (L1) tab, evolving the two existing `/system/*` views onto the consolidated `config.*` endpoints. Scopes v1 to the canonical artifact mockup (section-JSON editor + history/rollback); the rich form editor in the screenshots is a documented future phase. Backend is ready (incl. the new raw country read). FE build pending review. |
| 0.2 | 2026-11-01 | Decisions locked: **(1)** one `/system/config` with two tabs; **(2)** jurisdictional fields (currency/legal_system/language) **read-only in v1**; **(3)** v1 section-JSON editor is the **durable** surface, the rich field editor is a separate later v2. **Terminology: the UI must NOT surface the internal ladder codes (L0/L1/L2/L3)** — tabs/sections use plain names ("Platform defaults", "Country profiles"); the codes stay in code/docs only (see memory feedback_no_internal_layer_codes_in_ui). FE build starting. |

| 0.3 | 2026-11-01 | **FE v1 built** (held unpushed on `feat/regulatory-l1-cutover`). One tabbed `ControlPlaneConfigView` at `/system/config` (**Platform defaults** + **Country profiles**); `PlatformKnobsPanel` (knobs table + typed override drawer, set/clear) and `CountryProfilesPanel` (country list + four section-JSON cards + drawer + version history/rollback). `configApi` extended with the platform + country admin methods; `regulatoryProfileApi.ts` + `CountryPaymentDefaultsView.vue` retired, old route redirects to the Countries tab. EN/FR i18n + `configApi.admin.spec.ts` (green). Country editing is scoped to country-rows (both read + write require `scope_level='country'`); region bases are listed read-only. |

| 0.4 | 2026-11-01 | **v1 polish pass** (full, to the mockup). Platform knobs now **grouped by section** (Financial / Legal & regulatory / …) with per-group override counts and origin dots; both drawers share a `SlideOverDrawer` (slide-in, Esc-to-close, backdrop, body-scroll lock) and a `JsonFieldEditor` (monospace, live JSON validity, Format button — Save gated on valid JSON). Loading **skeletons** + friendly empty states throughout; country history rendered as a timeline; refined header/chrome/chips. Still the section-JSON surface (rich field-level editors remain v2). `JsonFieldEditor.spec.ts` added (green). |

| 0.5 | 2026-11-01 | Review feedback. Platform knobs: **restored the group filter** as a secondary tab strip (All + per-group, with count + override dot) — defaults to the first group so the view opens compact instead of all groups stacked. Country list: show the **flag + localized country name** (via `Intl.DisplayNames`) with the alpha-2 code as a secondary chip, so entries aren't bare codes (`features/admin/utils/country.ts`, tested). |
| 0.6 | 2026-11-01 | **v2 PR1 — backend country first-invoice simulator.** New `GET /api/v1/admin/config/countries/:code/first-invoice` (SystemAdminOnly, no tenant) composes a first-invoice preview from a country's L0→L1 effective config, returning the same `FirstInvoicePreview` shape with `scope="country"` and platform|country provenance only. Reuses the existing pure composition engine — added by-code reader methods (`GetPaymentProfileForCountry`/`GetFeeCatalogForCountry` on `PostgresCountryPackReader`, by-tenant methods now delegate), a `countryPackByCodeReader` port, `leaseCompositionAdapter.PreviewCountryFirstInvoice`, and the `CountryFirstInvoicePreviewer` service port. Unit-tested (reader by-code, adapter rules-only/with-rent/nil-pack provenance, handler branches). FE editors (PR2) + the embedded simulator UI (PR3) follow. |

> **UI terminology (binding):** never show `L0`/`L1`/`L2`/`L3` in user-facing text. Tab 1 = **Platform defaults** (or "Platform"); tab 2 = **Country profiles** (or "Countries"). The ladder codes are internal only.

## Why
The regulatory L1 cutover (see `regulatory-l1-cutover.md`) retires the legacy `/regulatory-profiles/*` write surface the FE used, in favour of the consolidated L0/L1 config store. This is the FE half of that cutover: a single platform-admin Configuration surface over `config.platform_configs` (L0) and `config.country_profiles` (L1). It replaces the ad-hoc `CountryPaymentDefaultsView` (payment-defaults only, now broken by the cut) with a general country-config editor, and gives L0 a real knobs editor.

## Canonical design (the artifact mockup)
Mockup: a two-tab **Configuration** control plane (sidebar: L0 Platform / L1 Countries).

- **L0 — Platform knobs.** A registry-knobs table (key · type · effective value · origin [inherited|override] · impact). Row → a drawer showing the Go-floor default + an override value field (validated) + reason; Save sets the override, Clear re-inherits. Composite keys keep their own typed editors (the generic write rejects them). Backed by `GET/PATCH /api/v1/admin/config/platform` (already live).
- **L1 — Country profiles.** A country list + per-country **section cards** for `defaults` / `workflows` / `ui_schemas` / `tax`. Each card shows the section's raw JSON (or "not set — inherits region/L0"); Edit/Set → a drawer with a whole-section JSON editor + reason (whole-section replace; clear re-inherits region→L0). Below: a **version history** panel (`config.country_profile_versions`) with per-version rollback.

The two screenshots (rich field-level editor — currency/VAT/numbering/payment-method checkboxes/first-invoice charge-rule tables + scenarios + a first-invoice simulator) are **aspirational inspiration for a later phase**, not v1. v1 is the section-JSON editor above, which round-trips the raw config and needs no per-field backend mapping.

## Backend — ready (no further work for v1)
- **L0:** `GET/PATCH /api/v1/admin/config/platform` (+ the effective/platform reads) — live.
- **L1 list:** `GET /api/v1/admin/config/countries` — pack summaries (profile_id/name/region/countries/sets).
- **L1 read (editor bind):** `GET /api/v1/admin/config/countries/{code}/raw` — **NEW** (this change): the country's OWN row raw (`config` sub-trees + jurisdictional columns + version). This is what the editor binds + saves back, distinct from `GET …/{code}` (the merged, per-composite *layer view* for inspection).
- **L1 write:** `PATCH /api/v1/admin/config/countries/{code}` `{section,value,reason}` — set/clear a section; validates `defaults.payment_profile` (preserving the retired endpoint's check).
- **L1 history/rollback:** `GET …/{code}/history`, `POST …/{code}/rollback`.
All SystemAdminOnly.

## Data-model mapping (L1 section cards ↔ `config.country_profiles`)
- `defaults` → the resolver's financial/regulatory defaults (fee_catalog, payment_profile, payment_methods, currency formatting, dial code, renter_document_culture, …) — read per-composite by the pack reader.
- `tax` → the per-country fiscal sub-tree (VAT etc.; may carry `_needs_review`).
- `workflows` → per-country workflow enablement.
- `ui_schemas` → the country-adaptive forms contract.
- Jurisdictional columns (currency / legal_system / language) surface on the country header; editing them is a later enhancement (the raw read returns them; the section PATCH does not set them yet).

## FE work plan (built — Rev 0.3)
Was: `/system/config` → `features/settings/views/SettingsView.vue` (generic, reused); `/system/country-payment-defaults` → `features/admin/views/CountryPaymentDefaultsView.vue` (payment-defaults only).
1. **`configApi` extended** (`src/services/configApi.ts` — the existing unified service, not a new file): `getPlatform` / `setPlatformOverride` / `clearPlatformOverride`; `listCountries` / `getCountryRaw` / `setCountrySection` / `clearCountrySection` / `getCountryHistory` / `rollbackCountry`, with snake_case↔camelCase wire mappers. `regulatoryProfileApi.ts` **deleted**. ✅
2. **Platform tab** — `PlatformKnobsPanel.vue`: a registry-knobs table (setting · type · effective value · source [Default|Overridden] · impact), group filter, a typed override drawer (bool/int/float/string select-or-input, `json` textarea) with Save-override / Clear-override and a baseline-drift banner. ✅
3. **Country tab** — `CountryProfilesPanel.vue`: a country list (country-rows editable; region bases read-only), a read-only jurisdictional header, four section-JSON cards (`defaults`/`workflows`/`ui_schemas`/`tax`) each with a whole-section JSON drawer (Set / Clear), and an inline version-history panel with per-version rollback. Hosted with the Platform tab in `ControlPlaneConfigView.vue` at `/system/config`; the old `/system/country-payment-defaults` route redirects to `?tab=countries`. `CountryPaymentDefaultsView.vue` **deleted**. ✅
4. **Nav** — `SystemAdminNavigation.vue`: single **Configuration** entry (the separate Country-payment-defaults item removed). ✅ (`WorkflowSettingsCard.vue` fold-in deferred — per-country workflows are now editable via the `workflows` section card.)
5. **i18n** EN/FR `admin.config.*`; `regulatoryProfileApi.spec.ts` → `src/services/__tests__/configApi.admin.spec.ts` (green). ✅

## Scope / phases
- **v1 (this effort):** the artifact section-JSON control plane (L0 knobs + L1 section cards + history/rollback). Unblocks the hard cut (the FE no longer calls `/regulatory-profiles/*`).
- **v2 (future, the screenshots):** field-level country editor (currency/VAT/numbering/payment-method pickers, first-invoice charge-rule + scenario tables, embedded first-invoice simulator via `GET /config/first-invoice`). Larger; needs per-field ↔ config mapping + the simulator wiring.

## Verification
- FE: vitest for `configApi` + the new components; manual smoke on `/system/config` (L0 set/clear) + the L1 editor (section set/clear/history/rollback) against dev.
- Backend: already green (regulatory cut + the raw read); add a handler unit test for `GetConfigCountryRaw`.

## Resolved decisions (were open questions)
1. **One `/system/config` with two tabs** — ✅ adopted (`ControlPlaneConfigView`); the old country route redirects in.
2. **Jurisdictional fields** (currency/legal_system/language) — ✅ **read-only in v1** (shown on the country header; no PATCH path).
3. **v2 rich editor** — ✅ v1 section-JSON editor is the **durable** surface; the field-level editor stays a separate future v2.

## Follow-ups (not blocking the hard cut)
- Region-base editing: `GetCountryProfileRaw` + the section PATCH both require `scope_level='country'`, so region bases are read-only in this UI. If operators need to edit region defaults, add a region-scoped raw read + write (own effort).
- Fold `WorkflowSettingsCard.vue` fully into the Country `workflows` section (today it is a separate card; the section editor already covers the data).
