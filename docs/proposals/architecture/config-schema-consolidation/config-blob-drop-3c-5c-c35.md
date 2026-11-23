# Config blob drop — the gated capstone (CFG.3c / 5c / C3.5)

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.1 | 2026-10-31 | Initial plan. The three irreversible drops that finish the consolidation, their blast radius, sequencing, verification, and backup/rollback. Prereqs met: decomposition rollout run in all envs (dev/staging/prod, dry-run = 0), registry-floor reconciliation closed (CFG.3c-prep, #1222). **No code yet — pending review of the approach.** |

## Context / why this is its own gated event

The consolidation is complete except the **irreversible** removal of the legacy blob columns + old version tables. Everything that read/wrote them was repointed to the `config.*` stores behind a dual-write + overlay (store wins, blob fallback). These drops remove the blob side.

**Hard constraint — each drop is one atomic PR.** Goose runs embedded migrations on deploy, so a `DROP COLUMN` migration takes effect the moment its PR deploys; and regenerating `schema.sql` after the drop removes the column from the sqlc structs, breaking compile for any code still referencing it. So for each drop: **migration + schema regen + every code repoint/removal + tests ship together**, and the PR is merged only at the chosen window (with a DB backup taken first). There is no partial staging.

**No backup needed for the config drops (3c + C3.5) — no data is lost.** Every tenant's/lease's config was already decomposed into `config.tenant_settings` / `config.entity_configs` (rollout run in all envs; registry-floor reconciliation closed), and echo values re-inherit to the identical resolved value — so after the drop, resolved config is byte-identical to today; the blob is a redundant copy. Worst case, `reimport.sh` + `decompose-tenant-settings` is a full rebuild path. Each drop migration still ships a best-effort `Down` (re-add the column) for schema reversibility.

**5c is the only unrecoverable bit.** Dropping the old version tables (`tenant.tenant_settings_versions`, `tenant.regulatory_profile_versions`) loses pre-consolidation *history* — not reimport-recoverable. Decision (confirmed): **drop them.** The `config.*_versions` tables carry history going forward; the old blob-shaped audit trail is redundant.

## The three drops

### C3.5 — drop `rental.leases.settings` (L3 blob) — most contained
- **Prereqs (met):** full-ladder lease readers hydrate from `config.entity_configs` (C3.3, `hydrateOverridesFromStore` ON at bootstrap); re-import repopulates the store in delta form (validated KCRA); lease-delete → store-delete.
- **Code:** remove the column from `lease_pgx_reader.go` (SELECT list + `LeaseSettings` scan), `lease_pgx_writer.go` (`*LeaseSettings` Value case), the `lease_pgx_override_hydration.go` **column-fallback** (store becomes the sole source; drop the "no store row → leave column value" branch + the `hydrateOverridesFromStore` gate, now always-on), the `leaseL3Override` column-first read, and the `renter_list_enrichment_repository.go` `COALESCE(l.settings->'payment_profile'…)` (read the store/terms only). Remove `rentalDomain.LeaseSettings` Scan/Value if unused elsewhere.
- **Migration:** `DROP COLUMN rental.leases.settings`.
- **Blast radius:** rental module + the entity store. Self-contained.

### CFG.5c — repoint the L2 settings history/rollback, drop `tenant.tenant_settings_versions`
- **Scope correction (survey finding):** 5c is the **L2 tenant-settings** version table ONLY. The **regulatory** version-table drop is DEFERRED to the L1 write-cutover — see below.
- **Code:** repoint the live L2 history/rollback — `SqlcTenantRepository.ListSettingsVersions` / `RollbackSettings` (`tenant_repository.go`, consumed by `/tenants/current/settings/history|rollback`) — from `tenant.tenant_settings_versions` onto `config.tenant_settings_versions` via the tenant store's `ListTenantConfigVersions` / `RollbackTenantConfig` (CFG.5b). Remove the now-dead `appendSettingsVersion` (the blob write path's old-table version write; `config.tenant_settings_versions` is already written by the dual-write's `ApplyTenantOverrides`).
- **Migration:** `DROP TABLE tenant.tenant_settings_versions`.
- **Behaviour change (intended):** `/settings/history` + `/rollback` now return/act on the `config.*` history (canonical-key shaped). Correct given the overlay + registry-floor-closed (the store is the complete source).
- **Blast radius:** `tenant_repository.go` + the version handler. Contained.

### Regulatory version table — DEFERRED to the L1 write-cutover (not this batch)
`tenant.regulatory_profile_versions` is written/read by the **still-live** legacy regulatory write path: `GET/POST /regulatory-profiles/:id/history|rollback` + Create/Update/`UpdateCountryPaymentProfile` → `appendProfileVersion`, all operating on the `regulatory_profiles` **data** table (keyed by pack-name profile-id, e.g. `cote_d_ivoire`). Dropping it cleanly requires routing regulatory writes to `config.country_profiles` (uuid/scope-level model) and retiring `regulatory_profiles` — the **L1 cutover**, a separate workstream. Dropping the version table now would break the live regulatory write path, so it stays until then.

### CFG.3c — drop `organizations.settings` (L2 blob) + dead `tenant.tenant_settings` — largest
- **Code (biggest reach, ~20 files):**
  - `getSettings` (`tenant_repository.go`): stop reading the blob as the base — build `TenantSettings` from the `config.tenant_settings` overlay alone (the overlay helper already applies every key; the base becomes the registry/zero value).
  - `mutateSettings` + `ApplyConfigKnobs` + every `mutateAndDualWriteComposite` caller: drop the blob write, keep the store write (remove the dual-write's blob half).
  - Creation/onboarding path (`onboarding_service.go`, `tenant.go` plan setup, `tenant_service*.go`): write the initial feature/workflow/profile config to the store, not the blob.
  - The ~15 raw `settings->>` / `settings->` SQL readers (currency/timezone/regulatory_profile/temporal/etc. — e.g. `temporal.go` already COALESCEs; audit the rest) → read the store (COALESCE store-only after the drop).
  - Serialization: `GET /tenants/:id` must build its settings view from the store (the overlay `getSettings`), not the column.
  - sqlc: drop `settings` from the `organizations` queries + regen; remove `GetTenantSettings`/`UpdateTenantSettings` blob accessors (or repoint to the store).
  - `TenantSettings` struct: the blob-only infra fields keep their types but are now sourced from the store overlay only.
- **Migration:** `DROP COLUMN tenant.organizations.settings`; `DROP TABLE tenant.tenant_settings` (dead kv, already unused).
- **Prereq (met):** decomposition rollout run in all envs (so the store holds every tenant's config) + registry-floor reconciliation closed.

## Sequencing — REVISED after the 5c/3c survey

**C3.5 is standalone and DONE** (drop `rental.leases.settings`). But **5c and 3c are coupled, not independent** — merge them into one PR:

- Removing `appendSettingsVersion` (required before dropping `tenant.tenant_settings_versions`) is only safe once every L2 writer versions via the store instead. Today several **live legacy per-field updaters** write the blob **alone** via `mutateSettings` with no store dual-write: `UpdateOwnerStatementAttributionMode` (tenant_settings_config), `UpdateRenter/OwnerGenerationSchedule` (tenant_settings_generation), `UpdateLeaseDefaults` (tenant_settings_config/catalogs), `UpdateRenterPaymentPolicy` (tenant_settings_config). These must be repointed to dual-write/store-only — which **is** the 3c blob-write repoint. So the version-table drop (5c) depends on the 3c repoint; do them together.
- **Coupled 5c+3c PR scope:** (a) repoint the ~5 legacy blob-only updaters to the store (dual-write now, store-only post-drop); (b) repoint `ListSettingsVersions`/`RollbackSettings` → `config.tenant_settings_versions` (CFG.5b store methods) + the shape change; (c) make `getSettings`/`mutateSettings` store-only (no blob base/write); (d) the creation/onboarding path writes the store; (e) the ~15 raw `settings->>` SQL readers → store; (f) drop `organizations.settings` + dead `tenant.tenant_settings` + `tenant.tenant_settings_versions`; schema regen.
- **Regulatory** (`tenant.regulatory_profile_versions` + `regulatory_profiles`) stays — deferred to the L1 write-cutover (its legacy write path is still live; see above).

This is a large, careful PR (~20 files + the legacy-updater repoint). Recommend scoping it as its own focused effort.

### (original plan, superseded) Three separate PRs, in increasing blast radius: C3.5 → 5c → 3c Rationale: each is independently reviewable, deployable, and verifiable; an issue in one is isolated; and the smallest (C3.5) proves the "drop column + repoint + regen" mechanics before the largest (3c). Each merged + deployed + smoke-verified before the next. (They *can* be one batch if you prefer fewer windows, but separate is safer for irreversible changes.)

Immediately before **3c** deploys: run the final `decompose-tenant-settings` in each env so any tenant created since the last run is captured (the merge-fix makes it complete). No DB backup required (see above — no config is lost; reimport+decompose rebuilds).

## Verification per drop
- Unit + `sharedcfg` integration + the affected module's integration lane.
- A fresh migrated clone proves the drop migration applies + the code reads the store with the column gone (add an integration test that drops the column in a clone and asserts reads still resolve).
- Live smoke on dev after deploy (real-tenant user): the config-driven paths (lease defaults, first invoice, statements, Temporal gating, workflow overrides, tenant settings view) unchanged.
- `scripts/ops/check-config-consolidation-readiness.sh` — after 3c, extend it to assert the column is gone.

## Decisions (confirmed)
1. **Three PRs, C3.5 → 5c → 3c** — one complete held-unpushed PR per drop, increasing blast radius.
2. **5c drops `tenant.tenant_settings_versions`** (L2 only) — accept losing the pre-consolidation blob-shaped L2 history; `/settings/history` returns the `config.*`-shaped history going forward. The regulatory version table defers to the L1 cutover (its legacy write path is still live).
3. **No backup** for 3c/C3.5 (no data loss; reimport+decompose is the rebuild path). No unrecoverable config; only 5c old audit history is dropped by choice.
