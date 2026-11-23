# Regulatory L1 cutover — retire `tenant.regulatory_profiles` + its version table

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.1 | 2026-11-01 | Initial plan. Full consolidation (Option B): migrate the FE to `/admin/config/countries/*`, retire `/regulatory-profiles/*`, route all L1 writes to `config.country_profiles`, drop `tenant.regulatory_profiles` + `tenant.regulatory_profile_versions`. Phasing + the split-brain/drift finding + per-env drift check. No code yet — pending review. |
| 0.2 | 2026-11-01 | User decisions: **hard cut-over** — delete `/regulatory-profiles/*` outright (no 410 deprecation window; the FE migrates in the same PR, so the old endpoints go in one change). The new surface is already under `/api/v1/admin/config/countries/*`, consistent with the standing direction to **move all admin endpoints under `/api/v1/admin`** (broader sweep tracked separately, not this PR). |
| 0.3 | 2026-11-01 | **Backend cut DONE + validated** (Phases 1/2/4 + 5-code). `CountryProfileRepository` now implements the slimmed `RegulatoryProfileRepository` (`GetByCountry`/`GetMostSpecificByCountry`/`List`); the dual-read, `PostgresRegulatoryProfileRepository`, `RegulatoryProfileHandler`, the `/regulatory-profiles/*` routes, the `regulatory_profile.sql` sqlc queries/gen are all deleted; the 5 bootstrap sites repoint to the config-only repo; Phase-2 payment-profile validation added to `PatchConfigCountry` (section=defaults). Migration `20261101140800` drops both tables; schema + sqlc regenerated. Obsolete tests removed/reworked (handler test deleted; equivalence test → config-only resolution; sharedcfg CRUD test removed; `first_invoice` + payment-methods seeds repointed to `config.country_profiles`). Backend + all affected integration lanes green. **Remaining: Phase 3 (FE).** |
| 0.4 | 2026-11-01 | **Phase 3 (FE) DONE — cutover complete + pushed as [PR #1227](https://github.com/ethoscloud/maagi/pull/1227).** Read-shape decision **(A)** taken: added `GET /admin/config/countries/{code}/raw`; the FE binds to it. Built the control-plane **Configuration** admin UI (one tabbed `/system/config`: Platform defaults + Country profiles) — see `control-plane-config-admin-ui.md` (Rev 0.5). Retired `regulatoryProfileApi.ts` + `CountryPaymentDefaultsView.vue`; old route redirects in. Gates green before push: Go unit + Go integration (`sharedcfg` + `financial/integration_tests`) + FE vitest (`configApi.admin` / `JsonFieldEditor` / `country`). **Pre-deploy gate per env:** run the drift check below + confirm the `config.country_profiles` seed is in place before `20261101140800` runs. |

## Phase 3 note — the FE read-shape mismatch (decision)
The FE editor (`CountryPaymentDefaultsView`) round-trips the **raw** `config.defaults.payment_profile` + `fee_catalog` (via `regulatoryProfileApi`), but the new `GET /admin/config/countries/{code}` returns a **transformed knobs/composites layer view**, not raw config. The write (`PATCH section=defaults` with merged `payment_profile`, validated) is ready. Options for the read:
- **(A) Add a raw country-config read** (e.g. `GET /admin/config/countries/{code}/raw` returning the raw `config` / `defaults`) → FE keeps its `payment_profile`/`fee_catalog` model, only URLs change. Smaller FE change; one small backend endpoint.
- **(B) Adapt the FE to the knobs/composites view** — map the `billing.payment_schedule.*` / `billing.first_payment.*` knobs + the fee-catalog composite back into the editor's model. No new backend, bigger FE remap.
Recommendation: **(A)** — least total churn, keeps a clean round-trip.

## Goal
Finish CFG.2/CFG.6: one L1 store (`config.country_profiles` + `config.country_profile_versions`), one admin surface (`PATCH /api/v1/admin/config/countries/{code}` + history/rollback). Retire the legacy `tenant.regulatory_profiles` data table and `tenant.regulatory_profile_versions` entirely.

## Current state (survey)
- **Reads** already resolve from `config.country_profiles` — `DualReadRegulatoryProfileRepository` prefers it for the country-read methods (`GetByCountry`, `GetMostSpecificByCountry`), falling back to the legacy table only on not-found. The resolver (`postgres_country_pack_reader`, 11 sites), `onboarding_service`, and `workflow_config_service` all go through those methods.
- **Writes are 100% legacy.** The dual-read delegates `Create/Update/List/GetByID/ListVersions/Rollback` straight to `PostgresRegulatoryProfileRepository` (→ `tenant.regulatory_profiles` + `tenant.regulatory_profile_versions`). The FE writes via `/regulatory-profiles/*` (`regulatoryProfileApi.ts`, `CountryPaymentDefaultsView.vue` → `UpdateCountryPaymentProfile`, `WorkflowSettingsCard.vue`).
- **CFG.6-country already writes** `config.country_profiles` section-by-section (`defaults`/`workflows`/`ui_schemas`/`tax`) with whole-row-snapshot versioning + history + rollback (`PostgresCountryConfigStore`, `PATCH /admin/config/countries/{code}`), but **the FE doesn't use it yet**.

### ⚠ Split-brain finding (shapes the drop)
Since CFG.2a flipped reads to `config.country_profiles` while writes stayed on `tenant.regulatory_profiles`, **any country-config edit made via `/regulatory-profiles/*` since the CFG.2a seed (2026-10-30) went to the legacy table and is NOT what the resolver reads** — it's silently dead. So:
- Dropping the legacy table is **behaviour-neutral for resolution** (resolution is already config-driven).
- But those drifted edits represent admin intent that's been ignored. **Decision needed per the drift check below:** apply them (re-sync into `config.country_profiles`) or discard them.
- **Drift check (run per env before the drop):** `SELECT id, updated_at FROM tenant.regulatory_profiles ORDER BY updated_at DESC;` — any `updated_at` after the CFG.2a seed deploy = a drifted edit to reconcile. If all predate it, there's no drift and nothing to re-sync.

## Phases

### Phase 1 — backend: make `config.country_profiles` the sole L1 repo
- Provide a config-only implementation of `domain.RegulatoryProfileRepository` backed by `config.country_profiles` (+ `config.country_profile_versions` for versioning), covering what consumers need: `GetByCountry` / `GetMostSpecificByCountry` (already in `CountryProfileRepository.ResolveCountry`), `List` (list country+region rows), `GetByID` (by pack-slug → row, via a slug↔row map), `Update` / `ListVersions` / `Rollback` (→ `PostgresCountryConfigStore`), `Create` (retire — countries are seeded, not created at runtime; return unsupported).
- Repoint every bootstrap site from `DualReadRegulatoryProfileRepository` to the config-only repo; delete the dual-read + `PostgresRegulatoryProfileRepository`.
- `config_layer_handlers` `List`/`GetByID` now read `config.country_profiles`.

### Phase 2 — the write path (payment-profile + workflows) on `config.country_profiles`
- `UpdateCountryPaymentProfile`'s payment-profile validation + merge-into-`defaults` must be expressible on the new store. Either (a) the handler reads the current `defaults`, merges `payment_profile`, validates, and PATCHes `section=defaults`; or (b) add a payment-profile-aware path to `PostgresCountryConfigStore`. Prefer (a) — keep the store section-generic.
- Confirm `section=workflows` covers what `WorkflowSettingsCard` writes.
- Grants: `config.country_profiles` is UPDATE-only for `app_user` today (CFG.6-country). Updates/versioning are covered; no new grant needed unless runtime Create is kept (it isn't).

### Phase 3 — FE migration to `/admin/config/countries/*`
- `regulatoryProfileApi.ts` → call `GET /admin/config/countries` (list), `GET /admin/config/countries/{code}` (read), `PATCH /admin/config/countries/{code}` `{section,value,reason}` (write), `.../{code}/history` + `.../{code}/rollback`.
- `CountryPaymentDefaultsView.vue` → PATCH `section=defaults` (merged payment_profile) by country code.
- `WorkflowSettingsCard.vue` → PATCH `section=workflows` by country code.
- Keyed by **country code** (CI/FR/…), not pack-slug. Update i18n keys as needed. FE unit tests (`regulatoryProfileApi.spec.ts`) reworked.

### Phase 4 — retire the legacy endpoints + tables (HARD CUT)
- **Hard cut (no 410 window):** delete the `/regulatory-profiles/*` routes (7) + `RegulatoryProfileHandler` outright — the FE migrates in the same PR (Phase 3), so the old endpoints are removed in one change, not deprecated.
- Delete `PostgresRegulatoryProfileRepository`, the dual-read, `appendProfileVersion`, the `regulatory_profile.sql` sqlc queries + gen.
- Migration: `DROP TABLE tenant.regulatory_profile_versions; DROP TABLE tenant.regulatory_profiles;` (schema-reversible `Down`). `make sqlc-schema` + `make sqlc-gen`.
- **Admin-prefix alignment:** the new surface is `/api/v1/admin/config/countries/*` — already under `/api/v1/admin`, consistent with the standing goal of consolidating all admin endpoints there (the broader admin-prefix sweep is tracked separately).

### Phase 5 — drift reconciliation (gated, per env — mirrors the 3c fee_catalog gate)
- Run the drift check per env. If edits post-date the CFG.2a seed, re-sync them into `config.country_profiles` (via the new PATCH path) **before** the drop deploys; else proceed.

## Verification
- Unit: handler + resolver + `workflow_config_service` + `onboarding_service` (repointed repo); FE unit (`regulatoryProfileApi.spec.ts`).
- Integration: `sharedcfg` (country equivalence — reworked to config-only, the dual-read parity test retires), country-config write/history/rollback, tax L1.
- A clone test: drop the legacy tables, assert resolution + the admin read/write/history/rollback all work off `config.country_profiles`.
- Live smoke: edit a country's payment defaults + workflow toggles via the migrated FE → resolves through the pack reader.

## Not in scope
- CFG.2d (tax packs / `_needs_review` placeholders — data-blocked).
