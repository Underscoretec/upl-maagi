# CFG.5 — Generic config versioning (unify the per-layer `_versions` mechanisms)

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.1 | 2026-10-31 | Initial spec (analysis-first). Current-state inventory of the six `_versions` tables + their append/rollback/list code; the old-`tenant.*` vs new-`config.*` split; six cross-table inconsistencies; the latent `config.country_profile_versions` missing-INSERT-grant bug; the generic-helper design + per-layer application; sequencing 5a–5c; open decisions. **No code yet — pending review.** |
| 0.2 | 2026-10-31 | **CFG.5a + 5b shipped.** 5a: generic `AppendVersion` helper + migration `20261031095921` (rolled_back_from on the 4 `config.*` tables, REVOKE UPDATE,DELETE, country INSERT-grant fix); 3 append sites repointed. 5b: added generic `ListVersions` + `Rollback` (restore-to-version, immutable history, ErrConfigVersionNotFound) to the helper; store methods `List{Entity,Tenant,Platform}ConfigVersions` + `Rollback{Entity,Tenant,Platform}Config` on all three `config.*` stores; repointed platform `DeleteOverride` onto `AppendVersion`; **removed six now-dead sqlc queries** (Insert/List entity+tenant version, Max/Insert platform version) so append/list/rollback run through ONE mechanism. Shared integration suite over all three layers. Behaviour-neutral; unit + integration green. 5c (endpoint repoint old→new) remains gated with 3c. |

## Problem / context

Principle 6 of the consolidation: *"versioning on every layer, one generic append-on-write + rollback mechanism (not copy-paste twins)."* Today it's neither generic nor uniform:

1. **Copy-paste twins.** `appendProfileVersion` (L1, the named template — `postgres_regulatory_profile_repository.go:192-204`) and `appendSettingsVersion` (L2 live — `tenant_repository.go:916-928`, comment: *"Mirrors appendProfileVersion"*) are hand-copies; the four `config.*` stores each re-implement the insert again.
2. **A two-table split per layer.** The live append/rollback/list code for L1 + L2 runs against the **old `tenant.*`** tables (`tenant.regulatory_profile_versions`, `tenant.tenant_settings_versions`), while the consolidation's **new `config.*`** tables (`config.{platform_config,country_profile,tenant_settings,entity_config}_versions`) are the go-forward targets. CFG.3's dual-write already writes `config.tenant_settings_versions` (`postgres_tenant_config_store.go:126`), but the live `GET /config/history` + `POST /config/rollback` (`config_routes.go:59-60`) still read the **old** `tenant.tenant_settings_versions`.
3. **Three version-bump idioms.** In-SQL `COALESCE(MAX(version),0)+1` (template + live-L2); Go `current+1` from the read row (entity + new-L2 — `postgres_entity_config_store.go:122`, `postgres_tenant_config_store.go:116`); a separate `MaxPlatformConfigVersion` query + Go `+1` (L0 — `postgres_platform_config_store.go:108`).
4. **Rollback + list gaps.** Full version-restore rollback exists only for L1 (`Rollback`, `postgres_regulatory_profile_repository.go:258-291`) + live-L2 (`RollbackSettings`, `tenant_repository.go:984-1012`). **L3 entity, new-L2 (`config` store), and L0 have no restore-to-version rollback** (L0 has only clear-to-floor via `DeleteOverride`). The sqlc list queries `ListEntityConfigVersions` + `ListTenantConfigVersions` are **generated but unwired** (no Go caller, no endpoint).
5. **Six cross-table inconsistencies** (details below).
6. **A latent bug:** `config.country_profile_versions` was granted **SELECT only — no INSERT** (`20261030181435:64`), so the app role cannot append to it. Dormant today (country has no runtime write path yet — that's CFG.6-country), but it would break the moment one lands.

### The six `_versions` tables

| Table | Scope key | `change_kind` | `rolled_back_from` | identity | RLS | Grants |
|---|---|---|---|---|---|---|
| `tenant.regulatory_profile_versions` *(template)* | `profile_id TEXT` | ✅ | ✅ | uuid default | ENABLE; select `USING(true)` / insert system-tenant | SELECT+INSERT, **REVOKE UPDATE,DELETE** |
| `tenant.tenant_settings_versions` *(live L2)* | `tenant_id` | ✅ | ✅ | uuid default | ENABLE (not FORCE), per-command | SELECT+INSERT, **REVOKE UPDATE,DELETE** |
| `config.platform_config_versions` (L0) | `key` | ✅ | ❌ | bigint identity | none (global) | SELECT+INSERT (after `20261030083538`) |
| `config.country_profile_versions` (L1) | `profile_id UUID` | ✅ | ❌ | bigint identity | none (global) | **SELECT only — no INSERT** ⚠ |
| `config.tenant_settings_versions` (L2) | `tenant_id` | ✅ | ❌ | bigint identity | ENABLE+**FORCE** `tenant_isolation` | SELECT+INSERT |
| `config.entity_config_versions` (L3) | `(tenant,type,id)` | ✅ | ❌ | bigint identity | ENABLE+**FORCE** `tenant_isolation` | SELECT+INSERT |

Divergences to normalize: **`rolled_back_from` missing on all four `config.*`** (can't record rollback provenance like the template); **grants never `REVOKE UPDATE,DELETE`** on the `config.*` tables (immutable only by omission); **identity** uuid-default vs bigint-identity; **RLS** three shapes; the **country INSERT-grant bug**. `change_kind ∈ {set,rollback,backfill}` default `'set'` is consistent (good). The snapshot column name/payload legitimately differs per layer (`value`/`config`/`settings`/`overrides`) — that stays per-layer.

## Design

### A single version helper, parameterized; run inside the caller's tx
One helper owns the invariant skeleton; the caller owns the tx (so RLS / system-vs-tenant binding stays the caller's concern):

```
// shared/infrastructure/repositories (or shared/customizations)
type VersionTable struct {
    Table        string   // "config.entity_config_versions"
    ScopeCols    []string // ["tenant_id","entity_type","entity_id"]
    SnapshotCol  string   // "overrides"
}
AppendVersion(ctx, tx, vt, scopeVals []any, snapshot []byte, changedBy *ID, reason, changeKind string, rolledBackFrom *int) error
ListVersions(ctx, tx, vt, scopeVals []any) ([]VersionRow, error)
Rollback(ctx, tx, vt, scopeVals []any, toVersion int, applyCurrent func(snapshot []byte) error) error
```
- **Version bump: in-SQL `COALESCE(MAX(version),0)+1`** over the scope predicate (the template's idiom) — chosen over Go `current+1` because it's correct under concurrent writers without the caller pre-reading the row, and it's what the proven template/live-L2 already use. (See open decision 1.)
- **Rollback** = read target version's snapshot → `applyCurrent` (the layer writes it to its live table) → `AppendVersion(..., "rollback", &toVersion)`. History is never mutated — the template's exact algorithm, now shared.
- The payload is opaque `[]byte` (the caller marshals its snapshot), so one helper serves `value`/`config`/`settings`/`overrides`.

### Normalize the four `config.*` version tables (one migration)
- Add `rolled_back_from integer NULL` to all four (rollback provenance parity with the template).
- `REVOKE UPDATE, DELETE ... FROM app_user` on all four (hard immutability, not immutable-by-omission).
- **Fix the country bug:** `GRANT INSERT ON config.country_profile_versions TO app_user`.
- Leave identity (bigint) + RLS shapes as-is (the `config.*` FORCE-RLS + global split is the consolidation's intended end state; normalizing the *old* `tenant.*` to match isn't worth it since they're dropped at 3c).

### Apply the helper + close the gaps
- Repoint `appendProfileVersion`, `appendSettingsVersion`, `InsertEntityConfigVersion`, `InsertTenantConfigVersion`, `InsertPlatformConfigVersion` onto `AppendVersion` (one code path).
- **Add rollback** to the L3 entity store, the new-L2 `config` store, and L0 platform (restore-to-version, not just clear-to-floor).
- **Wire the unwired lists:** `ListEntityConfigVersions` + `ListTenantConfigVersions` get store methods + (where useful) an endpoint; add an L0 per-key history reader/endpoint over `platform_config_versions`.

### The old↔new L2/L1 reconciliation (coupled to the gated drops)
The live `/config/history` + `/config/rollback` read the **old** `tenant.tenant_settings_versions`; regulatory history/rollback read **old** `tenant.regulatory_profile_versions`. Repointing them to the `config.*` tables is a **behaviour change** (the new history is keyed by canonical keys / the new profile rows, not the blob), so it rides with the **3c `organizations.settings` drop** and the **L1 cutover** — not this phase. CFG.5 makes the `config.*` side complete + uniform *now*; the endpoint repoint + old-table drop happen with those gated drops.

## Sequencing
- **CFG.5a — the helper + table normalization (non-gated, behaviour-neutral).** Add `AppendVersion`/`ListVersions`/`Rollback`; a migration adding `rolled_back_from` + `REVOKE UPDATE,DELETE` to the four `config.*` tables + the country INSERT-grant fix. Repoint the five append sites onto the helper. Golden test: version rows identical pre/post.
- **CFG.5b — rollback + list completeness on `config.*` (non-gated). ✅ SHIPPED.** Added restore-to-version rollback to the entity, tenant, and platform stores; a generic `ListVersions` (used instead of the per-layer sqlc list queries, which were removed as redundant) covering all three layers including the L0 per-key history; one shared integration suite. Platform `DeleteOverride` repointed onto `AppendVersion`, retiring the last hand-rolled insert. Result: append/list/rollback across L0/L2/L3 all run through the single `AppendVersion`/`ListVersions`/`Rollback` helper.
- **CFG.5c — endpoint repoint old→new (GATED, with 3c / L1 cutover).** Point `/config/history` + `/config/rollback` (and the regulatory ones) at the `config.*` tables; drop the old `tenant.*` version tables with their data tables.

## Open decisions (need confirmation before code)
1. **Version-bump idiom** — standardize on in-SQL `COALESCE(MAX(version),0)+1` (the template; concurrency-safe, no pre-read). **Recommend yes.** (Alternative: Go `current+1`, but it needs the caller to hold the current row + risks a race.)
2. **Helper home** — `internal/shared/infrastructure/repositories` (next to the stores that use it) vs `internal/shared/customizations`. **Recommend shared/infrastructure/repositories** (it's a DB-insert helper, no domain logic).
3. **Rollback scope** — add restore-to-version rollback to L3 + new-L2 + L0 now (completeness), or only unify append/list and defer rollback? **Recommend add it** (small once the helper exists; closes the matrix).
4. **L2/L1 endpoint repoint timing** — confirm it stays in **5c (gated with 3c)**, not now, to avoid changing what `/config/history` returns mid-window. **Recommend yes (defer to 5c).**
5. **Identity/RLS normalization** — leave the `config.*` bigint-identity + FORCE-RLS as the end state and *not* retrofit the old `tenant.*` tables (they're dropped at 3c). **Recommend yes (no retrofit).**

## Risks
- **Country INSERT-grant fix is latent-bug territory** — verify no reliance on the absent grant; it's additive + safe.
- **Immutable grants** — `REVOKE UPDATE,DELETE` must run as `migration_role` (owns the tables); confirm migration_role-runnable (post-Phase-1 discipline).
- **One helper, four callers** — a subtle bump/ordering change would hit every layer; the golden "version rows identical pre/post" test per layer is the guard.
- **Rollback correctness** — the `applyCurrent` callback must write the live table in the same tx as the version append (atomic); mirrors the template.
