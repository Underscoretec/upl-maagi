# Config Schema Consolidation — the `config.*` L0→L3 ladder

> **Status: in progress** (last index update 2026-11-01). This directory collects the whole
> config-and-schema consolidation effort — the originating schema audit, the master plan, and every
> sub-plan it spun off — so the work can be followed end to end.

## What this effort is

A one-time, pre-full-prod restructuring that gives configuration a single, first-class home. Instead
of config scattered across `tenant.organizations.settings` JSONB blobs, a dead `tenant.tenant_settings`
table, `tax.country_configs`, and `tenant.regulatory_profiles`, all configuration now lives in one
`config.*` schema as a four-level **resolution ladder**, each level with its own versioned table:

| Level | Store | Scope | UI term (never show the code) |
|---|---|---|---|
| **L0** | `config.platform_configs` | Platform defaults-of-record (the Go registry floor + overrides) | "Platform defaults" |
| **L1** | `config.country_profiles` | Per-country / per-region packs | "Country profiles" |
| **L2** | `config.tenant_settings` | Per-tenant overrides | "Tenant" |
| **L3** | `config.entity_configs` | Per-entity (e.g. per-lease) overrides | "per-lease" / "Entity" |

Resolution is **L0 → L1(country) → L2(tenant) → L3(entity)**, each level overriding the one above.

> ⚠ **UI terminology (binding):** `L0`/`L1`/`L2`/`L3` are internal engineering shorthand. Never
> surface them in user-facing text — see [control-plane-config-admin-ui.md](./control-plane-config-admin-ui.md)
> and the standing feedback memory.

## Start here

1. **[schema-restructuring-and-audit.md](./schema-restructuring-and-audit.md)** — the origin. The
   full schema audit that introduced the `config` schema and set the direction.
2. **[config-schema-consolidation.md](./config-schema-consolidation.md)** — the master plan / hub.
   Defines the ladder, the `CFG.*` phase taxonomy, and links every sub-plan below.

## The documents

Ordered by the config ladder / phase. Statuses are summaries — the authoritative state is each doc's
own Revision History.

### Foundation
| Doc | Role | Status |
|---|---|---|
| [schema-restructuring-and-audit.md](./schema-restructuring-and-audit.md) | Origin audit: naming pass, the new `config` schema, table moves, safe sequencing | In progress (config schema landed; some schema renames still open) |
| [config-schema-consolidation.md](./config-schema-consolidation.md) | Master plan — the ladder + `CFG.*` taxonomy, hub for all sub-plans | In progress |
| [config-key-standardization.md](./config-key-standardization.md) | Naming convention: dot-separated `namespace.snake_case` keys | Reference / guideline |

### Per-level consolidation
| Doc | Phase | Status |
|---|---|---|
| [country-profiles-l1-consolidation.md](./country-profiles-l1-consolidation.md) | **CFG.2** — L1 `config.country_profiles` (one row per country) | Shipped (2a–c + CFG.6 write path); 2d part 1 ✅ (`renter_document_culture`→L0); 2d packs (CI tax-line, FR/NA) data-gated |
| [tenant-settings-l2-consolidation.md](./tenant-settings-l2-consolidation.md) | **CFG.3** — L2 `config.tenant_settings` (tenant kv, canonical-key) | Shipped (store-backed; blob dropped — PR #1225) |
| [tenant-composite-config-homing.md](./tenant-composite-config-homing.md) | **CFG.3 composites** — home the 6 blob-only composite config fields | Shipped |
| [l3-entity-config-generic-override-map.md](./l3-entity-config-generic-override-map.md) | **C2** — L3 `config.entity_configs` generic override store (delta storage) | Shipped |

### Cross-cutting mechanics
| Doc | Phase | Status |
|---|---|---|
| [config-versioning-unification.md](./config-versioning-unification.md) | **CFG.5** — one generic `_versions` mechanism across all four levels | CFG.5a/5b shipped; 5c via the blob drop |
| [config-blob-drop-3c-5c-c35.md](./config-blob-drop-3c-5c-c35.md) | **CFG.3c / 5c / C3.5** — the gated, irreversible capstone drops | Executed (PRs #1224, #1225 merged) |
| [config-blob-drop-5c-3c-implementation.md](./config-blob-drop-5c-3c-implementation.md) | Coupled 5c+3c implementation detail | Shipped (#1224, #1225 merged) |

### Write surface / control plane
| Doc | Phase | Status |
|---|---|---|
| [regulatory-l1-cutover.md](./regulatory-l1-cutover.md) | Retire `tenant.regulatory_profiles`; all L1 config via `config.country_profiles` | In review — [PR #1227](https://github.com/ethoscloud/maagi/pull/1227) |
| [control-plane-config-admin-ui.md](./control-plane-config-admin-ui.md) | The platform-admin Configuration UI (Platform + Country tabs) | v1 in review (#1227); rich field-level editor = v2 |

## Reading order (dependency flow)

```
schema-restructuring-and-audit  (origin: the config schema exists)
            │
            ▼
config-schema-consolidation     (master: the L0–L3 ladder + CFG.* phases)
   ├── config-key-standardization         (naming convention, applies throughout)
   ├── CFG.2  country-profiles-l1-consolidation        ─┐
   ├── CFG.3  tenant-settings-l2-consolidation          │  per-level
   ├── CFG.3  tenant-composite-config-homing            │  consolidation
   ├── C2     l3-entity-config-generic-override-map     ─┘
   ├── CFG.5  config-versioning-unification            (versioning across levels)
   ├── CFG.3c/5c  config-blob-drop-3c-5c-c35           ─┐  drop the legacy blobs
   │             └ config-blob-drop-5c-3c-implementation┘  (the capstone)
   └── write surface
         ├── regulatory-l1-cutover            (retire regulatory_profiles → L1)
         └── control-plane-config-admin-ui    (the admin editing UI)
```

## Not yet done (open threads)

- **CFG.2d (data-gated, DEFERRED — tax not applied, no urgency):** CI tax-line fix + FR/NA packs + filling the `_needs_review` tax placeholders in `config.country_profiles.tax`. Part 1 (`renter_document_culture`→L0) is done. Tracked in [`docs/BACKLOG.md`](../../../BACKLOG.md).
- **Control-plane v2** — the rich field-level country editor (currency/VAT/numbering pickers,
  first-invoice charge-rule + scenario tables, first-invoice simulator); v1 ships the section-JSON editor.
- **Schema renames** from the origin audit still open (e.g. `auth`+`user_management`→`identity`,
  `_management`-suffix drops) — tracked in [schema-restructuring-and-audit.md](./schema-restructuring-and-audit.md).
- **`config-key-standardization`** — applying the canonical key convention everywhere it isn't yet.

## Related docs (dependencies, not part of this directory)

These live under their own effort directories but the consolidation builds on / feeds them:

- [../../user/subscription-plans-and-plan-scoped-roles.md](../../user/subscription-plans-and-plan-scoped-roles.md) — subscription plans, also homed in `config`.
- [../../user/db-first-role-templates.md](../../user/db-first-role-templates.md) — DB-first role-template catalog (S4).
- [../../customizations/02-country-adaptive-forms.md](../../customizations/02-country-adaptive-forms.md) — the L1 `ui_schemas` country-adaptive form contract.
