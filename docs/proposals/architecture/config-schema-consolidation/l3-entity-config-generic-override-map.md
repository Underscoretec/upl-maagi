# L3 entity config — a centralized, entity-generic override store (C2)

Implementation spec for the entity layer (L3) of the config ladder. Companion to
[`config-schema-consolidation.md`](./config-schema-consolidation.md) (the architecture overview); this
doc is the detailed plan for **C2**, the storage + read + write + coverage work chosen in that doc's
rev 0.8.

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.1 | 2026-10-28 | Initial spec: generic override map on `rental.leases.settings`, map→profile projector, coverage extension, `/config/effective?lease_id=`, scope-gated write, migration, sequencing. |
| 0.2 | 2026-10-29 | **Reworked to a centralized, entity-generic store.** The lease is not the only entity that takes L3 overrides (property, owner, unit, …). Replaces the lease-column approach with one shared `config.entity_configs` store keyed by `(tenant, entity_type, entity_id)`, owned by the shared customizations module and consumed by any domain through a single `EntityConfigReader/Writer` port. Adds entity-kind scoping; per-domain projectors turn the generic map into typed structs. `rental.leases.settings` becomes a migration source, not the home. |
| 0.3 | 2026-10-29 | **C2.1 shipped** (behaviour-neutral, no consumers). Migration `20261029065058_config_entity_configs` (both tables, forced RLS, FK to `tenant.organizations`); shared ports/types in `internal/shared/customizations/entity_config.go` (`EntityRef`, `EntityOverrides`, reader/writer, `MergeOverrides`, entity-kind allowlist, `EntityTenantResolver` registry); pgx repo `PostgresEntityConfigStore` (sqlc `sharedcfg`, read-merge-write + versioning), registered as `shared.entityConfigStore`. Unit tests (merge/clear, registry) + integration tests (write/read/clear/version through RLS, tenant isolation, unknown-kind rejection) green. Next: C2.2 (projector + dual-read). |
| 0.4 | 2026-10-29 | **C2.2 shipped** (behaviour-neutral, dual-read). Billing projector `EntityOverridesToPaymentProfile` (rental services — map → sparse PaymentProfile, inverse of applyPaymentProfileKnob). The first-invoice generator + both simulators now resolve the lease's L3 via `leaseL3Override`: the entity store (`entity_type=lease`) when it carries payment-profile keys, else the legacy `lease.Settings` fallback. Store empty until C2.3 → identical behaviour (live-verified: KCRA lease e5d18c24 preview unchanged, total 526430). Projector unit tests green; unit lane green. Next: C2.3 (backfill `leases.settings` → store). |
| 0.5 | 2026-10-29 | **C2.3 shipped** — backfill migration `20261029192501_backfill_lease_entity_configs`: `rental.leases.settings` → `config.entity_configs` (`entity_type=lease`), mapping each payment-profile field to its canonical key, including only fields that actually override (non-empty strings, non-zero due_day/deposit, present `*int` pointers, non-empty fee arrays) so the store is the clean equivalent. Appends `change_kind='backfill'` version rows. Idempotent. Dev: 644 rows; KCRA e5d18c24 → the 4 non-zero fields (deposit 0 / fee_codes null correctly dropped); store-sourced preview equals the legacy one (total 526430). **Fallback kept** — `lease_crud` still writes `lease.Settings`, so the fallback + column removal move to C2.8 (after the write path). Integration template migrates clean. |
| 0.6 | 2026-10-29 | **C2.4 shipped** (behaviour-neutral, forward-wiring) — renewal L3 coverage. `billing.renewal.*` now resolves **entity (lease map) > tenant (snapshot) > platform (registry)**: the renewal resolvers take the lease's `EntityOverrides` as the highest-priority layer, and `PreviewRenewal` fetches it in lease mode. (First-payment fee selection was already L3 via the payment-profile projector's `additional_charge_codes` → `FirstPayment.FeeCodes`.) No lease carries `billing.renewal.*` yet, so behaviour is unchanged (live: renewal lease-mode still 0/L0, first-invoice still 526430); the path is ready for when renewal overrides are written per-lease. Unit tests for the 3-layer resolution (bool/int/strings) + full unit lane green. |
| 0.7 | 2026-10-29 | **C2.5–C2.8 shipped.** C2.5: `LayerScope.EntityKinds` + `AllowsEntityKind` + `AssertLayerAllowed`, enforced on the L2 `PatchConfig` (first scope enforcement — `limits.users.max_count` now rejected at L2, gap #12). C2.6: `GET /config/effective?entity_type=&entity_id=` resolves L0→L3 (entity wins, tagged `entity`); `EntityOwnership` refactored to a tenant-scoped ownership check (`NewLeaseExistsFunc`), foreign entity → 404. C2.7: `PATCH /config?entity_type=&entity_id=` (dispatcher on the `/config` PATCH) → scope-gated, versioned entity write; live-verified on KCRA e5d18c24 (set/clear renewal override, 403 on L0-only key). C2.8: `leaseL3Override` now prefers `lease.Settings` (store fallback) — removes the stale-store billing risk; one-line, no hot-path write. **Full `lease.Settings` retirement re-scoped to C3** (5 hot-path consumers — see §10/§12). |
| 0.8 | 2026-10-29 | **C3 planned + C3.1 shipped.** C3 (full `lease.Settings` retirement) fully specced: audit found **6** consumers of `lease.Settings.PaymentProfile` — incl. the **legacy import** (`matcher_import_hook` reads it; import *writes* it via `CreateLease`, no bulk bypass). Approach: hydrate `lease.Settings` from the store (reader) + persist to the store (writer), leaving the 6 consumers untouched; sequencing C3.1–C3.5. **C3.1** `PaymentProfileOverrideWrites` reverse projector shipped (pure, round-trip tested). Hot-path cutover (C3.2 writer in-tx incl. import, C3.3 batched reader, C3.4 re-backfill/flip, C3.5 drop column) pending greenlight. |
| 0.9 | 2026-10-29 | **C3.2 shipped** (write-side dual-write). `lease_crud` (Create/Update/Patch — and the import via CreateLease) mirrors a lease's PP override to the entity store, **only when it overrides a default** (`PaymentProfileOverrideWrites` + a real-override check) — default-inheriting leases get no row, so bulk import writes nothing for the common case. Best-effort + WARN; column stays authoritative. Wired via `LeaseService.WithEntityConfigWriter` (from `shared.entityConfigStore`). Unit-tested (nil/all-zero → no write; real override → correct ref+writes; nil-writer no-op). Dev data: 644/1973 leases overridden (schedule fields; 1 lead-time-only). **Import-validation + in-tx hardening gate C3.5** (column drop) per product. |
| 0.10 | 2026-10-29 | **C3.3 shipped** (chosen (A): full reader cutover). First the projector moved to the **rental domain** package (`entity_config_projector.go`) so infrastructure can call it without a layering inversion. New `hydrateLeaseOverridesFromStore` overlays each read lease's `PaymentProfile` from `config.entity_configs` in **one batched query inside the existing read tx** (RLS-fenced, enlists the ambient unit-of-work) — wired into all six read paths (`manyLeasesBase`, `oneLeaseEnriched`, `oneLeaseBaseWithParties`, enriched `listWithFiltersPgx`, `FindByLandlord`, `Search`). **Store wins, column fallback** (so the reader-flip half of C3.4 is subsumed; only the data re-backfill remains). Gated behind `LeaseRepositoryImpl.hydrateOverridesFromStore` (default OFF → unit tests + rollback stay column-only; bootstrap flips ON via `NewRentalRepositoryWithStoreHydration` / `NewLeaseRepositoryWithStoreHydration`). Equivalence integration test: store==column field-for-field, store-wins-on-disagree, no-store-row fallback, across all read paths. Unit lane (all non-excluded pkgs) compiles green. **C3.5 (column drop) still gated** on the import store-write being transactional + a validated real import. |
| 0.11 | 2026-10-29 | **Live KCRA smoke + C3.2b in-tx hardening.** Whole-population live smoke on Dev KCRA (643 overridden leases): store-derived PP == column-derived, 0 mismatches on the 4 schedule fields, 0 leases with a value in any backfill-dropped field. **C3.2b**: `PostgresEntityConfigStore.ApplyEntityOverrides` switched from `RunInTenantTx` (always-open) to `InTenantTx` (enlist-or-open) — standalone callers (admin PATCH, tests) unchanged, but the lease-create path now ENLISTS it; `LeaseService` gains `WithTxManager` + `persistLeaseWithOverrideSync`, wrapping the lease persist + override sync in one tenant tx that **propagates** a sync failure (lease rolls back). Unit-tested (atomic propagate vs best-effort swallow); store integration suite green with the enlist switch. Satisfies the transactional half of the C3.5 gate; a validated real re-import remains. |
| 0.12 | 2026-10-30 | **Delta storage (A) shipped.** The store was filling with rows that merely duplicate the inherited default (543 of KCRA's 643 rows = the platform default advance/monthly/1/clamp). New `PaymentProfileDeltaWrites(profile, default)` emits a SET only for fields that are BOTH set and differ from the default (CLEAR otherwise); `LeaseService.resolveInheritedProfile` resolves L0→L1→L2 (shared `inheritedProfileLayers`) and `writeLeaseOverridesToStore` writes NO row when the lease matches the default, else a single-key delta. The reader now MERGES the sparse delta over the column base (`ApplyEntityOverridesOnto`) instead of replacing (C3.3 hydration), the dual-write bridge until the resolver reconstructs from L0→L2 + delta post-C3.5. Unit + integration (delta all-clear, single-field delta, unset≠override, merge-over-base, round-trip; equivalence/fallback/delta-overlays-column). Expected next re-import: 643 → ~100 one-key rows.

---

## 1. The concern this answers

Binding L3 to `rental.leases.settings` solves overrides for *leases* and nobody else. But the entity
layer is inherently multi-entity: a **property** may override branding or an inspection template, an
**owner** may override payout/statement policy, a **unit** may override a charge — each is an L3
override on a *different* entity type. Doing this per-module (a `settings` column on every aggregate, a
bespoke resolver each) is exactly the bolt-on sprawl the config consolidation exists to kill.

**C2's answer: one centralized, entity-generic override store** in the shared customizations module,
keyed by entity *type* + id, consumed by every domain through a single port — the same way the
**registry** centralizes key *definitions* and **scope** centralizes override *governance*. The lease
becomes just the first `entity_type` to use it.

## 2. Goal & scope

1. **Centralized generic storage** — one `config.entity_configs` table: `(tenant_id, entity_type,
   entity_id) → overrides map`. Any entity type, no per-module tables, no schema change to add a kind.
2. **One access port** — `customizations.EntityConfigReader` / `EntityConfigWriter`, defined in the
   shared module, wired once, consumed by rental/property/owner/… via dependency injection.
3. **Entity-generic resolution** — the generic override map is the L3 **source** for any entity; small
   per-domain **projectors** turn it into the typed struct a given resolver already merges (keeping the
   typed hot paths intact). The lease's first-invoice/renewal resolution switches from
   `lease.Settings.PaymentProfile` to `entityConfig("lease", leaseID) → project → PaymentProfile`.
4. **Entity-kind scope** — extend the scope model so a key declares *which entity kinds* it may be
   overridden at (not just a single `Entity` bool). The write path enforces it.
5. **Read / write** — `GET /config/effective?entity_type=&entity_id=` (L0→L3, `entity` level tagged) and
   a scope-gated, versioned `PATCH /config?entity_type=&entity_id=`.
6. **Migrate** the existing `rental.leases.settings` payment-profile overrides into the central store as
   `entity_type='lease'` rows, then retire the column.

Non-goals: wiring property/owner/unit *keys* now (the store + port are generic; the first consumer is
`lease`). Collapsing L0/L1/L2 onto this store (the shape is designed to generalize — §9 — but L1
`regulatory_profiles` and L2 `tenant_settings` keep their established, typed, versioned homes for now).

## 3. Where it lives (centralization)

The shared customizations module already centralizes the ladder's brains:
`internal/shared/customizations` holds the **registry** (key defs), **scope** (governance), the generic
**`Resolve[T]`**, and the **L0** `PlatformConfigProvider` (which reads the central `config.platform_configs`).
The entity store belongs in exactly the same place — a sibling of the L0 provider:

- **Schema:** table `config.entity_configs` (the existing `config` schema that holds `platform_configs`).
- **Ports (shared):** `customizations.EntityConfigReader` / `EntityConfigWriter`.
- **Repo (shared infra):** a pgx repository on the pilot pool (mirrors `PlatformConfigProvider`), RLS-scoped.
- **Consumers:** rental/financial/property/… inject the port; **projectors** that map → typed struct live
  in the consuming domain (billing projector in rental/financial, since the map→`PaymentProfile`
  knowledge is billing-specific). The shared store stays domain-agnostic — it only ever moves maps.

This keeps the store module-neutral (no domain depends on rental for its overrides) and makes a new
entity kind a matter of *calling the port with a new `entity_type`*, nothing structural.

## 4. Storage

```sql
-- config.entity_configs — one row per overridden entity, any entity_type
CREATE TABLE config.entity_configs (
  tenant_id   uuid        NOT NULL,
  entity_type text        NOT NULL,            -- 'lease' | 'property' | 'owner' | 'unit' | …
  entity_id   uuid        NOT NULL,
  overrides   jsonb       NOT NULL DEFAULT '{}',  -- { "<canonical config key>": <raw value> }
  version     int         NOT NULL DEFAULT 1,
  updated_at  timestamptz NOT NULL DEFAULT now(),
  updated_by  uuid,
  PRIMARY KEY (tenant_id, entity_type, entity_id)
);
-- RLS: USING (tenant_id = app.current_tenant()); FORCE. (convention)
```

- **Keys** are canonical registry keys; **values** are the raw JSON the registry validates (identical
  encoding to the L2 snapshot). `overrides = {}` means "no override" (row may be absent entirely).
- **Versioning** (parity with L1 `regulatory_profile_versions` / L2 `tenant_settings_versions`):
  `config.entity_config_versions(tenant_id, entity_type, entity_id, version, overrides, changed_by,
  reason, change_kind, created_at)`, appended on every write.
- `entity_type` is free text validated against an **allowlist** in code (`customizations.EntityKinds`) —
  adding a kind is a one-line constant, no migration.

### Domain / ports (shared)

```go
// internal/shared/customizations
type EntityRef struct { TenantID sharedDomain.ID; Type string; ID sharedDomain.ID }

type EntityOverrides struct {
    Overrides map[string]json.RawMessage
    Version   int
}
func (o EntityOverrides) Get(key string) (json.RawMessage, bool) { v, ok := o.Overrides[CanonicalKey(key)]; return v, ok }

type EntityConfigReader interface {
    // GetEntityOverrides returns the L3 map for one entity (empty, not error, when none).
    GetEntityOverrides(ctx context.Context, ref EntityRef) (EntityOverrides, error)
}
type EntityConfigWriter interface {
    // ApplyEntityOverrides merges validated knob writes into the entity's map and appends a version row.
    ApplyEntityOverrides(ctx context.Context, ref EntityRef, label string, writes []ConfigKnobWrite) error
}
```

## 5. Resolution — generic source, typed projection

The typed resolvers stay (non-zero-wins merges in hot paths); only the **L3 source** changes from a
lease column to the central store. Per domain, a small pure projector turns the generic map into the
sparse typed struct its resolver consumes:

```go
// rental/financial — billing projector (inverse of config_knob_apply.go's applyPaymentProfileKnob)
func EntityOverridesToPaymentProfile(o customizations.EntityOverrides) *PaymentProfile
```

Flow for the first-invoice/renewal generators and the simulators (today they read
`lease.Settings.PaymentProfile`):

```
o   := entityConfig.GetEntityOverrides(ctx, {tenant, "lease", leaseID})
l3  := EntityOverridesToPaymentProfile(o)          // sparse PaymentProfile (payment_schedule + first_payment keys)
profile := settings.Resolve(platform, l1, l2, l3)  // unchanged merge
// renewal.* + fee selections: read o.Get("billing.renewal.*") directly, entity > tenant > platform
```

**Invariant:** for a lease migrated from `leases.settings`, `EntityOverridesToPaymentProfile(map)` equals
the old `lease.Settings.PaymentProfile` field-for-field (the migration equivalence test, §7).

A future **fully generic registry-driven resolver** (resolve every knob L0→L3 from maps, no typed
structs) is the endgame this store enables — but it's a separate effort; C2 keeps the typed merges and
just centralizes the L3 source.

## 6. Scope — per-entity-kind governance

Today `LayerScope{Country, Tenant, Entity bool}`. "Entity" as a single bool can't say *which* entity a
key is overridable at. Extend it:

```go
type LayerScope struct {
    Country, Tenant bool
    Entity          bool     // overridable at the entity layer at all
    EntityKinds     []string // which kinds; empty + Entity=true ⇒ the key's default kind (today: "lease")
}
func (s LayerScope) AllowsEntityKind(kind string) bool // Entity && (len(EntityKinds)==0 && kind==DefaultEntityKind || contains(EntityKinds, kind))
```

- Billing keys stay `Entity:true` with the default kind `lease`. When a property-scoped key arrives it
  declares `EntityKinds:["property"]`.
- The **write path enforces** `AllowsEntityKind(entity_type)` — the first code path to actually enforce
  the scope model (closes gap #14; we backfill the analogous `Allows(LayerTenant)` on the L2 write too).

## 7. Read / write APIs

**Read** — generalize the effective read with an entity selector:
`GET /api/v1/config/effective?entity_type=lease&entity_id=<id>` (self-tier; the entity must resolve to
the caller's tenant). The lease/entity override map feeds `resolveKnob` **ahead of** the tenant snapshot
— a one-branch extension (`entity` → else `tenant` → else default). The simulators already take a lease
(step A) and switch to reading the store via the projector; they can generalize to
`?entity_type=&entity_id=` later, but `lease` is the only billing-relevant kind today.

**Write** — scope-gated, versioned, mirrors `PatchConfig`:
`PATCH /api/v1/config?entity_type=lease&entity_id=<id>` with the same `{key,value}`/`items[]` body. Per
item: registry `Def` → `ValidateJSON` → business validation → **`AllowsEntityKind(entity_type)`** →
`EffectiveMinRole`. Apply merges into `config.entity_configs.overrides` (+ version row); a null value
clears a key (inherit). Rollback mirrors L2 (`POST /config/rollback?entity_type=&entity_id=`).

Entity → tenant resolution + authorization: the write/read resolve the entity's tenant and reject a
cross-tenant target (for `lease`, via the tenant-scoped lease read; generally, each kind has a
"resolve tenant for (type,id)" check at the boundary).

## 8. Migration

One migration, `migration_role`-runnable:

- **Backfill the store from `rental.leases.settings`:** for every lease with a typed payment-profile
  override, insert a `config.entity_configs` row `(tenant_id, 'lease', lease_id, overrides=<mapped
  keys>)`, mapping each non-zero `payment_profile` field to its canonical key.
- **Dual-read window:** land the store + port + projector first, with the generator/simulators reading
  the store and *falling back* to `lease.Settings` when the store has no row (so nothing breaks before
  the backfill). Then backfill, then drop the fallback and the `leases.settings` column.
- **Equivalence test:** on the populated dev DB (KCRA leases carry real overrides, e.g. `e5d18c24`),
  assert the store-sourced effective profile equals the pre-migration lease-sourced one, field-for-field.

## 9. Designed to generalize (future, not now)

The store's shape is deliberately the general one. L0/L1/L2 are "the same thing at a coarser scope":
platform = one singleton scope, country = scope_key is a country code, tenant = scope_key is the tenant.
A later unification could fold them into one `config_overrides(layer, scope_key, overrides, version)`
table + one registry-driven resolver — at which point `entity_configs` is just the `layer='entity'`
slice. We do **not** migrate L1 (`regulatory_profiles`, with its `countries[]`/most-specific-wins
semantics) or L2 (`tenant_settings`, typed) now; C2 proves the generic store + resolver-source pattern
at L3 so that unification is incremental later, not a big bang.

## 10. Sequencing

- **C2.1 — central store + port + repo** (`config.entity_configs`, `EntityConfigReader/Writer`, pgx repo,
  RLS). No consumers yet. *(ship)*
- **C2.2 — projector + dual-read.** Billing projector; generator/simulators read the store with
  `leases.settings` fallback. Behaviour-neutral. *(ship)*
- **C2.3 — backfill migration** (`leases.settings` → `config.entity_configs` rows, `entity_type=lease`) + equivalence verification. **Keep the dual-read fallback** — `lease_crud.go` still writes `lease.Settings` on lease create/edit, so dropping the fallback now would drop overrides set after the backfill. The fallback + the `leases.settings` column are removed later (new **C2.8**), once the write path or a `lease_crud` dual-write redirects writes to the store. *(ship)*
- **C2.4 — coverage.** `billing.renewal.*` + fee selections sourced from the entity map.
- **C2.5 — scope.** `LayerScope.EntityKinds` + `AllowsEntityKind`; enforce on write; backfill L2 scope check.
- **C2.6 — read.** `GET /config/effective?entity_type=&entity_id=` (one-branch `resolveKnob` extension).
- **C2.7 — write + versioning.** `PATCH /config?entity_type=&entity_id=` + `entity_config_versions`.
- **C2.8 — read-order fix (deployment-unblocker).** `leaseL3Override` prefers `lease.Settings` with the
  store as fallback (see §12). Removes the risk that a `lease_crud` edit after the backfill is shadowed by
  the stale store row in first-invoice generation. One-line, no hot-path write.

Each step is independently shippable + green-lane-gated; C2.1–C2.3 are behaviour-neutral.

### C3 — full retirement of `lease.Settings` (its own focused change)

Make the entity store the *sole* source of truth for a lease's payment-profile override and drop the
`rental.leases.settings` column. This touches billing + scheduling + **import** hot paths, so it is its
own workstream, sequenced below. Until it lands, for the payment profile **`lease.Settings` is
authoritative** (C2.8 reads it first); the store is its mirror + the API/admin surface.

**Consumers of `lease.Settings.PaymentProfile` (6, not 5 — the import audit added one):**
1. first-invoice adapter — `leaseL3Override` (real generator + simulators). *(C2.8: reads lease.Settings first.)*
2. `payment_service` status eval.
3. `schedule_bootstrapper`.
4. `recurring_payment_matcher`.
5. `lease_service`.
6. **legacy import** — `matcher_import_hook` reads it (schedule + first-payment derivation, 2 sites); and
   the import *writes* it via `CreateLease` (`CreateLeaseRequest.Settings = ParseCadenceOverride(csv)`).

**Writers:** `lease_crud` (CreateLease / UpdateLease / PatchLease) — and the legacy import goes **through
`CreateLease`** (no bulk-insert bypass), so redirecting the `lease_crud` write covers import writes too.

**Approach — hydrate, don't rewrite the consumers.** Keep `lease.Settings.PaymentProfile` as the in-memory
field all 6 consumers read, but change its *persistence*: the lease **reader hydrates it from the store**
(not the dropped column) and the lease **writer persists it to the store** (via `PaymentProfileOverrideWrites`
→ `ApplyEntityOverrides`). This keeps the 6 consumers untouched — only the lease repo's read/write paths
change — minimizing blast radius in billing/scheduling/import logic.

**Sequencing:**
- **C3.1 — reverse projector** `PaymentProfileOverrideWrites` (lease profile → set-or-clear writes for the
  9 PP keys). Pure + round-trip tested against `EntityOverridesToPaymentProfile`. *(shipped)*
- **C3.2 — writer → store.** `lease_crud` (Create/Update/Patch, and therefore the import, which goes through
  `CreateLease`) mirrors the lease's PP override to the store via `PaymentProfileOverrideWrites` →
  `ApplyEntityOverrides`. **Only when the lease actually overrides a default** — a default-inheriting lease
  (no settings / all-zero) gets NO row, so on dev only 644/1973 leases sync and bulk import writes nothing
  for the common case (no tx-storm). Dual-write: the column stays authoritative. *(shipped — best-effort +
  WARN log; the in-tx hardening below gates the column drop.)*
  - **C3.2b — in-tx hardening** *(shipped)*. The store write now joins the lease-create tx:
    `ApplyEntityOverrides` switched to `InTenantTx` (enlist-or-open — standalone admin/test callers open
    their own tx unchanged; the lease path enlists), and `LeaseService.WithTxManager` wraps the lease
    persist + override sync in one tenant tx via `persistLeaseWithOverrideSync`, **propagating** a sync
    failure so the lease rolls back instead of losing a cadence override once the column is gone. No
    txManager → the pre-hardening sequential persist + best-effort sync (unit-test path).
  - **Before C3.5 (import-validation gate, per product — remaining):** validate a **real import**
    end-to-end (overridden + default leases) against Dev before the column drop.
- **C3.3 — reader hydrates from store (batched).** *(shipped — chosen (A), full cutover.)* The lease reader
  overlays `lease.Settings.PaymentProfile` from `config.entity_configs` via `hydrateLeaseOverridesFromStore` —
  a **single batched** `entity_id = ANY(...)` query (never N+1), run **inside the existing read tx** so it is
  RLS-fenced and enlists the ambient unit-of-work. Wired into all six read paths (`manyLeasesBase`,
  `oneLeaseEnriched`, `oneLeaseBaseWithParties`, enriched `listWithFiltersPgx`, `FindByLandlord`, `Search`).
  **Store wins, column fallback.** The projector first moved to the rental **domain** package to avoid an
  infra→application layering inversion. Gated behind `LeaseRepositoryImpl.hydrateOverridesFromStore` (default
  OFF so unit tests + a rollback read column-only; bootstrap flips ON via the `…WithStoreHydration`
  constructors) — fully reversible. Equivalence integration test: store==column field-for-field, store-wins,
  no-row fallback, across read paths.
- **C3.4 — re-backfill → delta form.** *(subsumed by re-import, run in all envs.)* The full re-import wipes
  `config.entity_configs` (+ versions) via `clear_tenant_data.sh` and repopulates clean deltas through the
  write path (`resolveInheritedProfile` diff) — so there's no separate Go re-backfill: re-importing a tenant
  IS the re-backfill. Validated on KCRA (643 full → 100 one-key deltas; store==effective; financials
  byte-identical). Also required before C3.5: the **consumer migration** (the 5 short-circuit readers now
  resolve the full L0→L1→L2→L3 ladder via `LeaseEffectiveProfileResolver`) and **lease-delete→store-delete**
  (`LeaseRepositoryImpl.Delete` removes the `config.entity_configs` row) — both shipped.
- **C3.5 — drop the column + fallback.** *(irreversible; gated on explicit go-ahead + all envs re-imported.)*
  Remove `rental.leases.settings` (migration), the `LeaseSettings` Scan/Value + column read/write, the C3.3
  hydration column-fallback (base becomes empty → the sparse delta resolves over L0→L2 via the migrated
  consumers), and the `leaseL3Override` column-first read.

**Risks:** the lease read/write + import are the hottest paths in the app; each step is equivalence-tested
(store-sourced == column-sourced, field-for-field) on the populated dev DB before the next. The import
write MUST be transactional before the column drop (C3.5) — a best-effort store write that fails would
lose an imported lease's cadence override once the column is gone.

## 11. Risks & invariants

- **Hot-path parity (highest):** the first-invoice generator runs on activation. Projector must reproduce
  the typed merge exactly; dual-read + fallback + equivalence test guard the cutover. Never swap storage
  and consumers in one commit.
- **RLS / cross-tenant:** every entity read/write is tenant-scoped; an entity from another tenant → 404.
- **Clear vs set:** null clears (inherit); an absent key in a PATCH leaves the stored override untouched.
- **Value encoding:** raw JSON validated by the registry; projectors decode with the same coercions as
  `config_knob_apply.go`.

## 12. Open decisions

1. **Dedicated `config.entity_configs` now, or the fully general `config_overrides(layer, scope_key,…)`
   table from day one** (used only for `layer='entity'` until a later unification)? Recommendation:
   dedicated `entity_configs` now — simpler, and §9 keeps the door open — unless you want to commit to the
   unified table immediately.
2. **Entity → tenant/authorization resolution** per kind — a small `EntityTenantResolver` registry
   (`type → func(id) (tenantID, ok)`) so the generic read/write boundary can authorize any kind. Build
   it generic now (recommended) or special-case `lease` until a second kind appears?
3. **Write endpoint shape** — `?entity_type=&entity_id=` query (recommended; symmetric with the read) vs
   a path resource (`/entities/{type}/{id}/config`).
4. **Versioning in first ship** — build `entity_config_versions` into C2.7 (recommended; parity with
   L1/L2, avoids a second migration) or defer.
