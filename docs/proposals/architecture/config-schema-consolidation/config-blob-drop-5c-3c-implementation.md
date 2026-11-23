# Coupled 5c + 3c — implementation plan (drop `organizations.settings` + L2 version table)

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.1 | 2026-11-01 | Prep for the coupled 5c+3c drop (while C3.5 / PR #1223 awaits merge). Corrected registry-floor reconciliation — found 3 MORE unhomed blob fields; file-by-file edit map; phasing; per-env audit query; rebase plan. No code yet. |
| 0.2 | 2026-11-01 | #1223 merged. **Phase 0 (home `billing.fee_catalog`) split into its own PR** — forced by deploy mechanics: a newly-homed key must be deployed AND decomposed while the blob still exists, which can't happen if the homing code and the `DROP COLUMN` ship together (Goose runs the drop on the same startup). So: **PR1 = Phase 0 homing** (shipped on branch `feat/config-fee-catalog-homing`), deploy + run `decompose-tenant-settings` in all envs, confirm dry-run=0; **PR2 = coupled 5c+3c drop** (Phases 1–3), fresh branch off `main` after PR1 merges + decompose runs. Phase 0 code + round-trip test done. |
| 0.3 | 2026-11-01 | PR1 (#1224) merged. **PR2 coupled 5c+3c drop built** on `feat/config-blob-drop-5c-3c` (off merged main). Design refinement: no dual-write window, so `mutateSettings` is store-only diff-based (collapses the per-field-updater repoint of Phase 1 into Phase 2 — every legacy updater becomes a store writer for free). `getSettings` reads the store overlay on a zero base; `FindByID`/`FindByDomain` hydrate the aggregate from it (MaxUsers sourced from the plan, not L2); `Create`/`Update` sync the aggregate to the store (set-only, echo-suppressed, diff-guarded — no wipe/no version-spam); `ApplyConfigKnobs`/`mutateAndDualWriteComposite`/`workflow_settings_provider` drop the blob half; `ListSettingsVersions`/`RollbackSettings` repoint onto `config.tenant_settings_versions` (CFG.5b); `settlement_policy` reader → `(nil,nil)` (dead read); `close_config_reader` drops the blob COALESCE arm; `decompose-tenant-settings` command + its tests removed (spent after PR1). Migration drops `organizations.settings` + `tenant.tenant_settings` + `tenant.tenant_settings_versions`; schema + sqlc regenerated. |

## Status / plan
- **PR1 — Phase 0 homing (`feat/config-fee-catalog-homing`):** registry + scope + reverse-mapper + `applyKnobToSettings` case + round-trip unit test for `billing.fee_catalog`. No drop. Merge → deploy → `decompose-tenant-settings` in dev/staging/prod (backfills the key via the established Go path, writes version rows) → confirm `--dry-run` = 0. **DONE (built, unit-green); awaits push.**
- **PR2 — coupled 5c+3c drop (Phases 1–3):** fresh branch off `main` **after PR1 merges and the decompose runs**. `make sqlc-schema` + re-verify lanes. Not started.
- Why split (not one PR with an in-migration SQL backfill): the proven Go decompose path writes version rows + honors echo-suppression, and gives an interim verification window before the irreversible drop. Chosen over a raw-SQL backfill-in-migration.

## ⚠ Corrected registry-floor reconciliation — only ONE field actually needs homing

CFG.3c-prep (#1222) declared the reconciliation "closed" from a dev blob *sample*. A full `TenantSettings` ↔ reverse-mapper audit found four fields that *looked* unhomed, but on verification only **one** is a live unhomed L2 override — the other three are dead/legacy/register-only (drop-safe). The key distinction: an **L0 default** existing (and, for fee_catalog, a display composite) is NOT the same as the **L2 override** being decomposed to `config.tenant_settings`.

| Blob field | Verdict | Why |
|---|---|---|
| `lease_defaults.fee_catalog` | **HOME IT** (real gap, 1 dev tenant) | Live L2 override: written by `UpdateLeaseDefaults` (blob-only), read by `FeeCatalogResolver`'s L2 (`TenantSettings.LeaseDefaults.FeeCatalog`), **not** decomposed. `billing.fee_catalog` in `customizations_config_handler.go` is only the *display composite* for the resolved L0→L1→L2 catalog — not a stored knob. |
| `settlement_policy` | **DROP** (dead read) | **Nothing writes it** — no writer, no `applyKnob` case, not in `TenantSettings`; the generic PATCH can't set it. The reader always finds it absent → L0 `payments.settlement_policy` default. 0 dev tenants. (Confirm 0 in prod/staging via the audit.) |
| `lease_defaults.statement_day_of_month` | **DROP** + deprecate API field | Legacy single-date, explicitly "NOT auto-promoted"; superseded by the already-homed `statements.{renter,owner}.generation_schedule` (`absolute_day`). Its only consumer is the **Temporal** statement Schedule reconciler — and Temporal is being retired for River. The live per-tenant dates are the generation_schedule knobs. |
| `renter_document_culture` | **DROP** (register-only) | No L2 writer by design; resolves L0→L1. 0 dev tenants. |

Everything else in `TenantSettings` is covered (verified field-by-field against the reverse mapper).

**Per-env audit query (run on dev/staging/prod before the drop — the robust completeness check, not a sample):**
```sql
-- top-level blob keys still in use + their tenant counts
SELECT k, count(*) FROM tenant.organizations o, jsonb_object_keys(o.settings) k
WHERE o.settings IS NOT NULL AND o.settings <> '{}'::jsonb GROUP BY k ORDER BY k;
-- lease_defaults sub-keys
SELECT k, count(*) FROM tenant.organizations o, jsonb_object_keys(o.settings->'lease_defaults') k
WHERE o.settings ? 'lease_defaults' GROUP BY k ORDER BY k;
```
Cross-check every returned key against the reverse mapper; any unlisted key with a non-zero count is a new gap to home.

## Phases

### Phase 0 — home the ONE real gap: `lease_defaults.fee_catalog` (**its own PR — PR1 — DONE**)
- **`lease_defaults.fee_catalog`** → new **composite** key `billing.fee_catalog` (align with the existing display-composite name): registry entry (`Composite: true`) + scope (L0+L1+L2; no Entity) + reverse-mapper (`add` in `tenantSettingsOverrides` + `ov` in `GetConfigLayerSnapshot`) + `applyKnobToSettings` case (decode `[]tenantDomain.CatalogFee` into `LeaseDefaults.FeeCatalog`) + a round-trip unit test (`TestTenantSettingsOverrides_FeeCatalogRoundTrip`), so the decompose rollout carries existing data and `getSettings`/the resolver's L2 read it from the store. (1 live dev tenant.)
- Then **re-run `decompose-tenant-settings` in all envs** so it backfills (merge-fix carries the new key into existing rows). **This must complete before PR2's drop deploys** — it is the whole reason Phase 0 is a separate PR.
- **Drop-safe, no homing** (handled by the Phase-3 drop; confirm 0 via the prod/staging audit first):
  - `settlement_policy` — dead read (nothing writes it; reader falls back to L0 `payments.settlement_policy`). Just remove the dead reader's blob path → L0-only.
  - `lease_defaults.statement_day_of_month` — legacy; drop + deprecate the `statement_day_of_month` API field; its only consumer (Temporal statement Schedule) is being retired for River; live dates are the homed generation schedules.
  - `renter_document_culture` — register-only; drops with the blob.

### Phase 1 — repoint the ~5 live legacy blob-only updaters to the store
These call `mutateSettings` alone (blob, no store dual-write) — must dual-write (then store-only post-drop), else their config isn't in the store + they break when the column drops:
- `UpdateOwnerStatementAttributionMode` (tenant_settings_config) → route via `ApplyConfigKnobs`/`mutateAndDualWriteComposite` for `statements.owner.attribution_basis`.
- `UpdateRenterGenerationSchedule` / `UpdateOwnerGenerationSchedule` (tenant_settings_generation) → `statements.{renter,owner}.generation_schedule`.
- `UpdateLeaseDefaults` (tenant_settings_config/catalogs) → the payment-profile + fee-catalog + statement-day keys.
- `UpdateRenterPaymentPolicy` (tenant_settings_config) → `payments.collection.*`.

### Phase 2 — make the L2 read/write/version paths store-only
- `getSettings` (tenant_repository): build `TenantSettings` from the `config.tenant_settings` overlay alone (no blob base).
- `mutateSettings`: drop the blob write; **remove `appendSettingsVersion`** (config version written by `ApplyTenantOverrides`).
- `ListSettingsVersions` / `RollbackSettings` → the tenant store's `ListTenantConfigVersions` / `RollbackTenantConfig` (CFG.5b). Map `VersionRow` → `TenantSettingsVersion` (ID zero, TenantID from param, Settings = overrides-map snapshot). Intended shape change.
- Creation/onboarding (`onboarding_service.go`, `tenant.go` plan setup) → write the store, not the blob.
- The raw `settings->>` / `settings->` readers → store (COALESCE store-only after the drop): `close_config_reader.go:87`, `settlement_policy_settings_reader.go:38`, `temporal.go:574` + `:702`, `disbursement_gate_flag_provider.go:77`.
- sqlc: drop `settings` from the `organizations` queries (`GetTenantSettings`/`UpdateTenantSettings`) + regen; repoint/remove their callers.

### Phase 3 — drop + regen
- Migration (migration_role-runnable; `Down` re-adds for schema reversibility): `DROP COLUMN tenant.organizations.settings`; `DROP TABLE tenant.tenant_settings` (dead kv); `DROP TABLE tenant.tenant_settings_versions`.
- `make sqlc-schema` + `make sqlc-gen`.

## Verification
- Unit + `sharedcfg` integration + the tenant + financial + reporting module integration lanes (the raw-reader repoints span those modules).
- A clone test: apply the drop, assert config-driven reads (settings view, first invoice, statements, Temporal gating, settlement policy, workflow overrides) resolve from the store with the column gone.
- Live dev smoke after deploy; then the per-env audit query shows no un-homed key with data.
- Final `decompose-tenant-settings` in each env immediately before the drop deploys (captures window-created tenants + the Phase-0 `billing.fee_catalog` key).

## NOT in scope
- Regulatory version table + `regulatory_profiles` (the L1 write-cutover — separate workstream).
