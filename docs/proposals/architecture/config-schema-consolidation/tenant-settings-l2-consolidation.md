# CFG.3 — L2 consolidation: `config.tenant_settings` (tenant kv, canonical-key)

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.1 | 2026-10-30 | Initial spec (analysis-first). Current-state inventory of L2 (`tenant.organizations.settings` JSONB + `TenantSettings` struct); the 3-place knob mapping drift; dead `tenant.tenant_settings` kv table; 6 unregistered live keys; echo rows. Target `config.tenant_settings` (+versions) mirroring the L3 `config.entity_configs` pattern. Open design decisions surfaced (store shape, composite registration, echo suppression, blob-only fields gating the column drop). Sequencing 3a–3c. **No code yet — pending decision confirmation.** |

## Problem / context

L2 (tenant-level) config is the **one rung of the L0→L3 ladder still outside `config.*`**. L0 (`config.platform_configs`, CFG.6), L1 (`config.country_profiles`, CFG.2a-c), and L3 (`config.entity_configs`, C2/C3) have all moved; L2 is still the legacy `tenant.organizations.settings` JSONB blob, keyed by **Go struct tags** (legacy names), not by canonical registry keys.

Four problems follow from that (tracker `config-schema-consolidation.md` current-state line 130, gaps #8/#18/#19):

1. **3-place mapping drift (gap #8).** The same L2 key is hand-maintained in **three** places that can (and do) diverge:
   - (a) **registry** — `internal/shared/customizations/registry.go:76-270` (`var registry []ConfigDef`): key + type + default + validation.
   - (b) **write** — `applyKnobToSettings(s, key, raw)` at `internal/modules/tenant/infrastructure/repositories/config_knob_apply.go:89-139` (+ `applyPaymentProfileKnob` 151-180): canonical key → `TenantSettings` struct field, via a `switch`.
   - (c) **read** — `GetConfigLayerSnapshot` at `config_knob_apply.go:38-87`: struct field → canonical key, builds the L2 override map for `/config/effective`.
   - Observed drift: `billing.renewal.*` and `billing.invoice.tax_line_mode` exist in (a) + scope but are absent from (b) and (c); the payment-profile family is in (a)+(b) but deliberately excluded from (c).

2. **Echo rows (gap #18).** Many L2 rows just **re-state the inherited L0→L1 default** — e.g. `accounting.owner_statement_attribution_mode="clearance"` on ≈all tenants, explicit `currency="XOF"` on 19 CI tenants. The write path stores echoes, not just overrides, inflating the override surface. (This is the exact problem L3 delta-storage already solved — tracker rev 0.14.)

3. **6 unregistered live keys.** Six `TenantSettings` fields carry live L2 overrides with **no `ConfigDef`** — resolved through the customizations framework via dedicated resolvers, but invisible to the registry/write-gate.

4. **Dead `tenant.tenant_settings` kv table (gap #19).** A kv table structurally identical to the CFG.3 target already exists — created, RLS-decorated, **never read or written by code**.

### Current L2 surface (inventory)

**The blob + struct.** `tenant.organizations.settings JSONB` (DDL `20250828120001_tenant_tables.sql:7-19`) ↔ `type TenantSettings struct` (`internal/modules/tenant/domain/tenant.go:147-252`), via `Scan`/`Value` (`tenant.go:760-775`) and the repo's `mustJSONB`/`unmarshalJSONB` (`tenant_repository.go:1026/1065/1115`). sqlc read/write: `organization.sql.go` (`GetTenantSettings`/`UpdateTenantSettings`).

**Field → JSON tag → registry status:**

| `TenantSettings` field (`tenant.go` line) | JSON tag | Registry knob? | Scope today |
|---|---|---|---|
| `AllowSelfRegistration` (148) | `allow_self_registration` | ✅ `identity.allow_self_registration` | L2 |
| `DefaultUserRole` (149) | `default_user_role` | ✅ `identity.default_user_role` | L2 |
| `PrimaryLanguage` (150) | `primary_language` | ✅ `localization.primary_language` | L1,L2 |
| `SupportedLanguages` (151) | `supported_languages` | ✅ `localization.supported_languages` | L1,L2 |
| `Timezone` (152) | `timezone` | ✅ `localization.default_timezone` | L1,L2 |
| `Currency` (153) | `currency` | ✅ `localization.default_currency` | L1,L2 |
| `MaxUsers` (154) | `max_users` | ⚠ `limits.users.max_count` **L0-only** (realign → plan quota) | — |
| `Features` (155) | `features` | ❌ (feature flags → L0 `features.*` future) | blob-only |
| `RegulatoryProfile` (156) | `regulatory_profile` | ✅ `compliance.regulatory_profile` | L2 (pack selector) |
| `Workflows` (157) | `workflows` | ❌ (`compliance.workflows.*` future) | blob-only |
| `Accounting.OwnerStatementAttributionMode` (125) | `accounting.owner_statement_attribution_mode` | ✅ `statements.owner.attribution_basis` | L2 |
| `Generation.*` (141-144) | `generation.{renter,owner}_generation_schedule` | ✅ `statements.{renter,owner}.generation_schedule` | L2 |
| `LeaseDefaults.PaymentProfile` (`lease_defaults.go:220`) | `lease_defaults.payment_profile` | ✅ `billing.payment_schedule.*` / `billing.first_payment.*` (via `applyPaymentProfileKnob`) | L1,L2,L3 |
| `LeaseDefaults.FeeCatalog` (`lease_defaults.go:227`) | `lease_defaults.fee_catalog` | ❌ (composite) | blob-only |
| `LeaseDefaults.StatementDayOfMonth` (`lease_defaults.go:241`) | `lease_defaults.statement_day_of_month` | ❌ | blob-only |
| `PaymentMethodCatalog` (181) | `payment_method_catalog` | ❌ **(unregistered #4)** | L2 composite |
| `TemporalEnabled` (197) | `temporal_enabled` | ❌ (→ `features.temporal` future) | blob-only |
| `RenterPayment.*` (294-297) | `renter_payment.{allow_partial_payments,allow_overpayment}` | ✅ `payments.collection.allow_{partial_payments,overpayments}` | L2 |
| `RenterDocumentCulture` (214) | `renter_document_culture` | ❌ **(unregistered #1)** | composite (→ L0 per #17) |
| `MoveInspectionTemplate` (223) | `move_inspection_template` | ❌ **(unregistered #2)** | composite |
| `ChargeSchedule` (229) | `charge_schedule` | ❌ **(unregistered #3)** | composite (global L0 default) |
| `DisbursementClearanceGateEnabled` (242) | `disbursement_clearance_gate_enabled` | ❌ **(unregistered #5)** | L2 |
| `ControlCenterClose` (251) | `control_center_close` | ❌ **(unregistered #6)** | L2 |

**24 registry knobs are L2-scoped** (`scope.go:74-121`; default `{Tenant:true}` line 70): the `statements.*`, `billing.payment_schedule.*` (incl. `lead_time_days`), `billing.first_payment.*`, `billing.renewal.*`, `payments.collection.*`, `localization.*`, `identity.*`, and `compliance.regulatory_profile` families (full list with defaults in the inventory). `billing.invoice.tax_line_mode` is **Country-only** (not L2); `limits.users.max_count` is **L0-only**.

**Write funnel.** All L2 writes go through `mutateSettings` (`tenant_repository.go:856-894`): load → mutate → marshal → `UpdateTenantSettings` → `appendSettingsVersion` into **`tenant.tenant_settings_versions`** (migration `20261012191731`), same tx. Callers: `ApplyConfigKnobs` (`config_knob_apply.go:26-32`), move config, lease defaults, generation schedules, control-center-close (`tenant_settings_config.go`), regulatory profile (`onboarding_service.go:846`). Rollback: `RollbackSettings` (`tenant_repository.go:981+`).

**Read sites.** Generic: `GetSettings`/`getSettings` (`tenant_repository.go:833-852`) — whole blob, feeds `/config/effective` + `GetConfigLayerSnapshot`. Per-key accessors: `PrimaryLanguage`/`Currency`/`RegulatoryProfile`/`AllowPartialPayments`/`AllowOverpayment` (`tenant_repository.go:485-574`). Cross-module consumers read sub-trees directly: financial (`payment_method_catalog.go:64`, `settlement_policy_resolver.go`, `disbursement_service.go`), reporting (`control_center_month_end_close.go`), rental (`move_event_service.go`, `payment_profile.go`), and the L2 resolver layer (`internal/shared/customizations/resolver.go` + `tenant/application/resolvers/*`).

### The L3 pattern to mirror (`config.entity_configs`, already shipped)

- **Table** `20261029065058_config_entity_configs.sql`: PK `(tenant_id, entity_type, entity_id)`, `overrides jsonb` = `{canonical key → raw JSON}`, `version`, **forced tenant RLS**; append-only `config.entity_config_versions` (`change_kind ∈ set|rollback|backfill`).
- **Repo** `internal/shared/infrastructure/repositories/postgres_entity_config_store.go` (`PostgresEntityConfigStore`), tenant-tx scoped.
- **Port + map + projector** `internal/shared/customizations/entity_config.go` (`EntityConfigReader`/`Writer`, `EntityOverrides = map[string]json.RawMessage` + version); per-domain projector `rental/domain/entity_config_projector.go`.
- **sqlc** `internal/shared/infrastructure/sqlc/sharedcfg/queries/entity_config.sql`.
- **Delta/echo suppression** already built: `PaymentProfileDeltaWrites` + `resolveInheritedProfile` write only fields differing from the resolved parent; reader MERGES the sparse delta over the base (`ApplyEntityOverridesOnto`).

CFG.3 is "L3 for the tenant scope" — a single scope key (`tenant_id`) instead of `(entity_type, entity_id)`.

## Target schema

```
config.tenant_settings
  tenant_id    uuid PRIMARY KEY                 -- one row per tenant (scope key = tenant)
  overrides    jsonb NOT NULL DEFAULT '{}'      -- { <canonical registry key>: <raw JSON value> }
  version      integer NOT NULL DEFAULT 1
  created_at / updated_at / updated_by
  -- RLS + FORCE: tenant_id = app.current_tenant()

config.tenant_settings_versions                 -- append-only; mirrors entity_config_versions
  (id, tenant_id, version, overrides, change_kind ∈ set|rollback|backfill, changed_by, reason, created_at)
```

- **Keyed by the canonical registry key** (`statements.owner.attribution_basis`, `localization.default_currency`, …) — so `applyKnobToSettings`'s struct-field `switch` **disappears**; read and write both go `canonical key ⇄ overrides[key]`. This collapses the 3-place mapping (a)(b)(c) into **one** registry-driven map.
- **RLS + FORCE** per tracker RLS summary (line 312). Lives in the `config` schema, consistent with `config.{platform_configs,country_profiles,entity_configs}`.
- **Delta/echo semantics**: `overrides` holds only keys whose value differs from the resolved **L0→L1** parent (reuse the L3 delta approach). A value equal to the resolved parent is **not stored** (gap #18).

## Proposed decisions — **need your confirmation** (nothing built yet)

1. **Store shape — mirror L3 (one row per tenant, single `overrides` map) vs. true row-per-key kv.**
   The tracker text literally says "`kv (tenant_id, key, value jsonb)`" / "decompose → rows" (lines 144, 322). But L3 shipped as **one row per scope** with a single `overrides` JSONB map, plus a working port/projector/versions/delta stack.
   **Recommendation: mirror L3** (one `config.tenant_settings` row per tenant, `overrides` map). Rationale: maximal code reuse (the `EntityConfig*` port, versions helper, and delta/echo logic all transfer almost verbatim), one shape across L2+L3, and the tenant *is* a single scope key so "rows per key" buys little. The dead `tenant.tenant_settings` (true kv) gets **dropped**, not revived.

2. **Which keys CFG.3 moves first.** The **24 registry-backed L2 knobs** are the clean core (flat canonical keys, already validated). The **6 unregistered keys** and the **blob-only infra fields** (`features`, `workflows`, `temporal_enabled`, `lease_defaults.fee_catalog`, `lease_defaults.statement_day_of_month`) are composites/legacy with their own resolvers.
   **Recommendation:** CFG.3a-b move the 24 registered knobs + **register the 6 composites** as `ConfigDef`s (at their correct scope per the resolved product calls: `charge_schedule` global-L0+L2, `renter_document_culture` → L0, the rest L2). The infra fields (`features`/`workflows`/`temporal_enabled`) are **out of CFG.3 core scope** — but see decision 4: they gate the column drop.

3. **Echo suppression = the decomposition itself (no backfill script).** Instead of a separate compaction pass, the **decomposition migration/cutover** writes into `config.tenant_settings` only the keys that differ from each tenant's resolved L0→L1 parent — so the move *is* the compaction. Consistent with [[prefer re-import / self-healing over backfill scripts]].
   **Recommendation: confirm.** (Expected effect like L3: a large fraction of today's rows are pure echoes and simply don't carry over.)

4. **The column drop (CFG.3c) is gated on homing the blob-only fields.** `organizations.settings` can't be dropped until **every** live field has a new home — including `features`, `workflows`, `temporal_enabled`, `lease_defaults.*`, `payment_method_catalog`. The 24 knobs + 6 composites cover the knob surface; the feature-flag/workflow migration (`features.*` / `compliance.workflows.*`, tracker lines 193-194) is its own follow-up.
   **Recommendation:** CFG.3 **core** = 3a (store + dual-read) and 3b (registry-keyed write path + echo suppression + register the 6). The **drop (3c)** stays a separate gated step after the infra fields are homed and all envs are re-imported — same discipline as C3.5.

5. **Versions table.** Retire `tenant.tenant_settings_versions` (`20261012191731`) in favor of `config.tenant_settings_versions`, reusing `appendSettingsVersion`/`ListSettingsVersions`/`RollbackSettings` logic (`tenant_repository.go:913-999`) repointed to the new table.
   **Recommendation: confirm** (part of the generic-versioning unification, CFG.5).

## Sequencing (each step behaviour-neutral; same safe-cutover shape as CFG.2a-c / C3.3)

- **CFG.3a — table + reader + dual-read (behaviour-neutral).** Create `config.tenant_settings` (+versions) with RLS+FORCE; add `TenantSettingsReader/Writer` port + `PostgresTenantSettingsStore` (mirror `PostgresEntityConfigStore`) + sqlc. The L2 resolver layer prefers `config.tenant_settings`, **falls back to `organizations.settings`** until cutover proven (dual-read window). No consumer behaviour change. Equivalence integration test: resolved L2 values identical from kv-store vs blob for a representative tenant set.
- **CFG.3b — registry-keyed write path + echo suppression (the real collapse).** Register the 6 composites as `ConfigDef`s at their correct scope. Rewrite `ApplyConfigKnobs`/`applyKnobToSettings` → per-key upsert on `config.tenant_settings.overrides[canonicalKey]` (struct-field `switch` deleted); `GetConfigLayerSnapshot` reads the same map (3-place → 1-place). Apply the **write-gate** (scope enforcement via `AssertLayerAllowed`) and **don't-persist-echoes** (skip a value equal to the resolved L0→L1 parent). Decompose existing `organizations.settings` → `config.tenant_settings` (echo-suppressed) as the cutover. Repoint the cross-module per-key readers (financial/reporting/rental) to the kv-backed resolver.
- **CFG.3c — retire (gated).** After the blob-only infra fields are homed (follow-up) + all envs re-imported: drop `organizations.settings`, drop dead `tenant.tenant_settings`, drop `tenant.tenant_settings_versions`, remove `TenantSettings` Scan/Value + the column read/write + the dual-read fallback. Irreversible — gated on explicit go-ahead (like C3.5).

## Migration / safety

- **Behaviour-neutral until 3c**: golden/equivalence tests assert resolved L2 values are identical pre/post at every step; the dual-read fallback guarantees no regression during the window.
- **migration_role-runnable** (post-Phase-1 discipline, [[Post-Phase-1 migrations must be migration_role-runnable]]); apply via goose, not psql ([[apply via Goose, not psql]]). Timestamp = actual local datetime.
- **RLS+FORCE** on `tenant_id = app.current_tenant()` (RLS convention); SELECT→`app_user`, writes→`app_user` within tenant tx (pilot-pool grants target `app_user`, [[pilot_pool grants target app_user]]).
- **Decomposition = self-healing**, not a backfill script — the cutover reads each blob, resolves the L0→L1 parent, and writes only the deltas.

## Risks

- **Composite keys aren't flat scalars.** The 6 unregistered keys resolve through dedicated resolvers (`RenterDocumentCultureResolver`, `MoveInspectionTemplateResolver`, `ChargeScheduleResolver`, `PaymentMethodCatalog`, `DisbursementService`, `ControlCenterMonthEndClose`). Registering them as kv overrides must preserve each resolver's projection — covered by per-resolver equivalence tests in 3a.
- **Cross-module direct reads.** Several modules read `organizations.settings` sub-trees directly (not via the resolver). Each must be repointed in 3b and verified by `vet -tags integration` caller checks ([[signature change check]]) before the 3c drop.
- **Column-drop completeness.** Dropping `organizations.settings` requires the blob-only infra fields homed first (decision 4) — otherwise `features`/`workflows`/`temporal_enabled` are lost. 3c stays gated.
- **Echo suppression correctness.** A key equal to the resolved parent must resolve to the *same* value after it's dropped from storage — the dual-read + equivalence test is the safety net (as with L3 delta storage).
