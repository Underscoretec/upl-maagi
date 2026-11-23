# CFG.3 composites — homing the 6 blob-only composite config fields

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.1 | 2026-10-31 | Design note (analysis, pre-code). Current-state inventory of the 6 composite `TenantSettings` fields that CFG.3's scalar extraction left in the blob; per-composite target layer, canonical key, `ConfigDef` shape, migration approach, and cross-workstream entanglements; recommended sequencing (dead-write → pure-L2 → L1-bearing → feature-flag); open decisions. Blocks the 3c `organizations.settings` drop. |
| 0.2 | 2026-10-31 | **Corrected #5 `disbursement_clearance_gate_enabled`.** The *global* toggle is an **env-driven** feature flag (`config.FeatureFlags`, env `DISBURSEMENT_CLEARANCE_GATE_ENABLED`, default OFF) — not listed in `feature_flags.json`, which is why it wasn't found there. But the thing in the **blob** (the 3c blocker) is only the **per-tenant `*bool` override** — a plain L2 bool knob. So #5 is **homeable under CFG.3** (M effort, like #6), NOT a deferred feature-flag workstream; the global flag stays untouched. Updated the table, §5, sequencing, and open decision 3. |
| 0.3 | 2026-10-31 | **All 4 decisions confirmed.** Canonical names chosen: **`disbursements.require_funds_clearance`** (#5), **`accounting.period_close.policy`** (#6) — new namespaces, verified no collision with any existing key/alias (no conflict / no extra work). Keep dedicated endpoints + dual-write (2); home #5 under CFG.3 (3); `renter_document_culture` register-only (4). Ready to implement; order: #1 → #6 + #2 → #5 → #3 + #4. |

## Problem / context

CFG.3 core (3a–3b-4) migrated the **24 scalar L2 knobs** from `tenant.organizations.settings` into `config.tenant_settings` (dual-write + echo-suppressed, overlay read, decomposition, accessors repointed). Six **composite** fields were deliberately left behind ([[tenant-settings-l2-consolidation]] decision 4) — they are richer than `{key,value}`, each has its own resolver and dedicated endpoint, and several target L0/L1 rather than L2. They remain the blockers for **3c** (dropping `organizations.settings`): the column cannot go until every live field has a new home.

Shared facts (from the current-state sweep):
- **All six persist through one choke point** — `SqlcTenantRepository.mutateSettings(ctx, tenantID, <key>, mutator)`, which versions + writes the whole settings blob.
- **None has a `ConfigDef`** (`registry.go`) or `knobScope` entry (`scope.go`). Four have canonical-key **aliases** (`key_aliases.go`) but an alias is not a registry entry; two have no canonical key at all.
- **Two resolver styles.** Fields 1–4 resolve through the `customizations.Resolve[T]` / `ResolveL0` framework with narrow L1/L2 reader ports (and already pass a canonical "Name" to `Resolve` + have `SetL0Provider`). Fields 5–6 are **ad-hoc inline** resolution with their own 15s-TTL-cached readers that query `organizations.settings` **via direct SQL, bypassing the repo** (`disbursement_gate_flag_provider.go`, `close_config_reader.go`) — so homing them changes read sites, not just the writer.
- **L1 country-pack reader** (`postgres_country_pack_reader.go:422-477`) already carries `payment_methods`, `renter_document_culture`, `move_inspection_template`, `charge_schedule` in its `packDefaults` schema — the L1 layer exists for all the jurisdictional ones.

## Shared mechanics (what "homing" reuses)

The scalar extraction already built everything a composite needs:
- **Store**: `config.tenant_settings.overrides` is `{canonical key → raw JSON}` — a composite value (an object/array) is one entry under one key. No schema change.
- **Dual-write**: `ApplyConfigKnobs` writes blob + store atomically, echo-suppressed. Composites keep their **dedicated endpoints** (rich validation) but those endpoints dual-write to the store the same way (or route through `ApplyConfigKnobs` with a `KnobJSON` value).
- **Overlay read**: `overlayTenantConfigOnTx` applies store overrides onto `TenantSettings` via `applyKnobToSettings`. Homing a composite = **add an `applyKnobToSettings` case** that unmarshals the composite JSON into its struct field, then the existing overlay + the repointed accessors do the rest.
- **Decomposition**: `tenantSettingsOverrides` emits canonical keys from the blob — **add the composite fields** to that emitter.
- **Registry/scope**: register each as a `ConfigDef` (`KnobJSON` for composites, `KnobBool`/`KnobEnum` for the two simple ones) + a `knobScope` entry; the generic `PATCH /config` **rejects `KnobJSON` composite keys** (they stay on their typed endpoints — the handler already documents this split) while still cataloging them for the schema UI + `/config/effective` provenance + `AssertLayerAllowed`.

## Per-composite plan

| # | Field / canonical key | Target scope | KnobType / Group | Write today | Effort |
|---|---|---|---|---|---|
| 1 | `renter_document_culture` → `documents.renter.default_locale` | L0 + L1 (+L2) | Enum / legal_regulatory | **none (read-only; no setter)** | **XS** |
| 2 | `move_inspection_template` → `inspections.move_in.templates.{furnished,unfurnished}` | L0 + L1 + L2 | JSON / operations | rental endpoint → mutateSettings | M |
| 3 | `charge_schedule` → `billing.charge_schedule` | L0 + L1 + L2 | JSON / financial | rental endpoint → mutateSettings | M |
| 4 | `payment_method_catalog` → `payments.methods.available` | L0 + L1 + L2 | JSON / financial | tenant endpoint → mutateSettings | L |
| 5 | `disbursement_clearance_gate_enabled` → `disbursements.require_funds_clearance` | L0 + L2 | Bool / financial | platform-admin feature-flags endpoint → mutateSettings | M (per-tenant override only) |
| 6 | `control_center_close` → `accounting.period_close.policy` | L0 + L2 | JSON / operations | tenant endpoint → mutateSettings | M |

### 1. `renter_document_culture` — **easiest; effectively already homed**
- **State**: resolver already L0→L1→L2 via `ResolveL0(..., "documents.renter.default_locale", DefaultRenterDocumentCulture)` (`renter_document_culture_resolver.go`). **No write path exists** — no `UpdateRenterDocumentCulture`, no setter endpoint. So the blob field is **never written by the app**; a value only ever comes from the L1 pack or L0 default.
- **Home**: register `ConfigDef{documents.renter.default_locale, Enum[notice_first,invoice_first], default notice_first}` + scope `{Country: true}` (L1-jurisdictional; tracker says "move to L0" — the L0 default already is `notice_first`, and no tenant overrides it). Since nothing writes the blob field, **no dual-write / decomposition needed** — just register, then drop the dead `RenterDocumentCulture` struct field at 3c.
- **Entanglement**: none. Tracker resolved call: move to L0/pack.

### 2. `move_inspection_template` — pure-L2 composite (L0 default + L1 pack)
- **State**: framework resolver L0→L1→L2, per-variant keys `inspections.move_in.templates.{furnished,unfurnished}`; L2 editor on the **rental** `MoveEventHandler` (`GET/PUT/DELETE /move-events/inspection-template/override`) → `UpdateMoveInspectionTemplate` → mutateSettings.
- **Home**: register two `KnobJSON` defs (per variant) + scope `{Country, Tenant}`; add `applyKnobToSettings` cases for the two keys (unmarshal into `s.MoveInspectionTemplate`); the editor dual-writes to the store; repoint the L2 reader port (`GetMoveInspectionTemplateOverride`) through the overlay-aware `GetSettings`; add to the decomposition emitter.

### 3. `charge_schedule` — L0 (empty, promote) + L1 pack barème + L2
- **State**: framework resolver L0(empty)→L1(pack)→L2; rental `LeaseSettlementHandler` editor → `UpdateChargeSchedule` → mutateSettings. Merge-by-code.
- **Home**: register `KnobJSON billing.charge_schedule` + scope `{Country, Tenant}`; `applyKnobToSettings` case; editor dual-writes; repoint `GetChargeScheduleOverride` via overlay; decomposition emitter. Tracker resolved: global L0 default (promote WA value) + L1/L2 override.

### 4. `payment_method_catalog` — L1 region-shared + L2
- **State**: resolver L0(region-filtered YAML)→L1(pack)→L2; **financial-owned** `PaymentMethodCatalog.ListForTenant`; tenant endpoint → `UpdatePaymentMethodCatalog` → mutateSettings; per-(tenant,regulatoryProfile) TTL cache. Financial has **no compile dep on tenant** — the L2 reader port is adapted at the composition root.
- **Home**: register `KnobJSON payments.methods.available` + scope `{Country, Tenant}`; `applyKnobToSettings` case (unmarshal into `s.PaymentMethodCatalog`); endpoint dual-writes; repoint the adapted L2 reader port through the overlay; invalidate the catalog cache on write (seam exists); decomposition emitter. Heaviest of the framework four (cache + cross-module port + region filtering).

### 5. `disbursement_clearance_gate_enabled` — L2 per-tenant override of an env feature flag (homeable under CFG.3)
- **State — two distinct things:** (i) the **global** toggle is an *env-driven feature flag* — `config.FeatureFlags.DisbursementClearanceGateEnabled` (`feature_flags.go:82`), default OFF, overridden only by env `DISBURSEMENT_CLEARANCE_GATE_ENABLED` (`feature_flags.go:183`); it is **not** in `feature_flags.json` (so it's env-or-default). (ii) the **per-tenant override** is `TenantSettings.DisbursementClearanceGateEnabled *bool` (tri-state; nil = inherit the global) — the only part in the **blob**, and therefore the only 3c blocker. **No framework resolver** — inline `DisbursementService.effectiveClearanceGateEnabled` (`disbursement_service.go:501`): per-org override wins if non-nil, else the global flag, else false (owner disbursements only). L2 read via **direct SQL** (`disbursement_gate_flag_provider.go`, 15s cache, bypasses repo). Write via platform-admin `PATCH /tenants/:id/feature-flags` → `UpdateDisbursementClearanceGateEnabled` → mutateSettings.
- **Home (CFG.3 — the per-tenant override only)**: register `ConfigDef{disbursements.require_funds_clearance, Bool, default false}` scope `{Tenant}`; add an `applyKnobToSettings` case; the feature-flags endpoint dual-writes the override to the store; **repoint the direct-SQL gate reader** to the overlay-aware path; add to the decomposition emitter. The **global** env flag stays exactly as-is — `effectiveClearanceGateEnabled` keeps reading `featureFlags.IsDisbursementClearanceGateEnabled()` for the inherit case. No feature-flag→registry bridge needed for 3c.
- **Optional, deferred (NOT a 3c blocker)**: also cataloging the *global* env feature flags in the registry (`features.*` → L0) is a separate, optional enhancement — the registry `ConfigDef` default here is just the documentational floor (`false`); the live global value stays env-driven.

### 6. `control_center_close` — pure-L2 composite over an in-code default
- **State**: `{Enabled *bool, TaskKeys []string}`. **No framework resolver** — reporting-owned `CloseConfigReader.GetCloseConfig` reads `settings->'control_center_close'` via **direct SQL** (bypasses repo), default `Enabled:true`. Write via tenant `PATCH /tenants/current/control-center-close` → `UpdateControlCenterClose` → mutateSettings. No L1.
- **Home**: register `KnobJSON accounting.period_close.policy` + scope `{Tenant}` (L0 default `{enabled:true}`); `applyKnobToSettings` case (unmarshal into `s.ControlCenterClose`); endpoint dual-writes; **repoint the reporting direct-SQL reader** to the overlay-aware path (or a shared `TenantConfigReader`); decomposition emitter.

## Recommended sequencing

1. **`renter_document_culture`** (XS) — register + mark the field dead (no writer); nothing to migrate. Immediate.
2. **`control_center_close`** + **`move_inspection_template`** (pure-L2 composites) — establish the **composite homing pattern** (ConfigDef KnobJSON + `applyKnobToSettings` case + endpoint dual-write + overlay-repointed reader + decomposition). #6 also exercises repointing a direct-SQL reader.
3. **`disbursement_clearance_gate_enabled`** (#5) — a simple L2 **bool** override (not KnobJSON); pairs naturally with #6 since both repoint a direct-SQL reader. Homes the per-tenant override only; the global env flag is untouched.
4. **`charge_schedule`** + **`payment_method_catalog`** (L1-bearing) — same pattern + the L1 pack layer already exists; #4 adds the cross-module port + cache invalidation.

After all six are homed (store-backed read + write, blob kept as fallback), 3c can drop `organizations.settings` + the dead `tenant.tenant_settings` — gated as before on all-envs re-import + a live dev smoke, and the registry-floor reconciliation (the `allow_partial`/currency floors, [[tenant-settings-l2-consolidation]]).

## Decisions (confirmed 2026-10-31)

1. **Canonical namespaces for the two unkeyed composites**: ✅ **`disbursements.require_funds_clearance`** (#5) and **`accounting.period_close.policy`** (#6) — chosen over the `features.*`/`operations.*` proposals (more semantic; #5 drops the "feature" framing). New namespaces, no collision with any existing key/alias → no conflict, no extra work (a canonical key is a free-choice registry/alias/store identifier; value shapes unchanged — bool for #5, object for #6). The other four reuse their existing alias/Resolve keys.
2. **Composite write routing**: ✅ keep the **dedicated typed endpoints** (rich per-entry validation) + **dual-write to the store**; the generic `PATCH /config` *rejects* `KnobJSON` composite keys (matches the handler's documented split).
3. **#5 scope**: ✅ home the **per-tenant override** under CFG.3 (a plain L2 bool, the only part in the blob); leave the **global env feature flag** untouched. Cataloging the global env flags in the registry (`features.*`→L0) stays optional/deferred (not a 3c blocker).
4. **`renter_document_culture` (#1)**: ✅ register-only (L0+L1), **no** L2 write path added; drop the dead field at 3c.

## Risks
- **Direct-SQL readers (#5, #6)** bypass the repo — their read sites must be repointed to the overlay/store, or they'll miss store values once the blob is dropped. Covered by repointing in each item.
- **Composite overlay correctness**: `applyKnobToSettings` must unmarshal the stored composite JSON into the exact struct the resolver merges; per-composite equivalence test (store value == blob value through the resolver) is the guard, as with the scalars.
- **payment_method_catalog cache**: the write path must invalidate the per-tenant catalog cache after a store dual-write (seam exists: `InvalidateCacheForTenant`).
- **Behaviour-neutrality**: every step keeps the blob as fallback + dual-writes, so resolved values are unchanged until 3c; equivalence tests per composite.
