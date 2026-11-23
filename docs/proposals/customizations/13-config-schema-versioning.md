# Configuration — Schema & Versioning (MAAGI)

## Revision History

| Date | Version | Change |
|------|---------|--------|
| 2026-10-12 | 0.9 | **Registry broadened beyond financial** — added 10 knobs so `/config/*` covers more of the Settings surface: `renter_payment.allow_partial_payments`/`allow_overpayment`, `currency`, `timezone`, `primary_language`, `supported_languages`, `allow_self_registration`, `default_user_role`, `max_users` (platform-admin), `regulatory_profile` (platform-admin). Registry now spans financial / operations / branding_communication / identity_access / legal_regulatory (21 knobs). The effective read's provenance snapshot became a generic override map (`ConfigLayerSnapshot.Overrides`) so resolve/write scale to any scalar knob without per-field handler code (field access stays in the repo per the arch contract). **Composites stay typed sub-resources** (fee catalog, numbering, payment gateways, workflows, roles, payment-method catalog, feature flags) — a collection/secret/preview-flow can't be `{key,value}`. |
| 2026-10-12 | 0.8 | **Canonical `/config` namespace** — the registry-driven reads/write/history/rollback moved from their initial homes (`/customizations/config/*`, `/tenants/current/config`, `/tenants/current/settings/*`) to the unified `/api/v1/config` (self) + `/api/v1/admin/config` (platform) namespace (consolidation-doc Phase 2). The §3.4 effective-read paths above are therefore now `/config/effective` (self) and `/admin/config/effective?tenant_id=` (admin). |
| 2026-10-12 | 0.7 | **Phase 2 tenant layer (L2) built** — append-only `tenant.tenant_settings_versions` (tenant-isolated RLS on both read + write, grant-level immutability, backfilled v1 per tenant; migration `20261012191731`). Versioning happens at the `mutateSettings` repo choke point, so **every** settings write (lease-defaults, accounting, generation-schedules, fee/payment-method catalogs, …) auto-appends a `set` snapshot — no per-handler change. Self endpoints `GET /tenants/current/settings/history` + `POST /tenants/current/settings/rollback` (JWT-scoped; rollback overwrites current + appends a `rollback` version, never mutates history). `changed_by` is populated on rollback (authenticated user) and left NULL on auto `set` writes (per-write attribution is a follow-up, best threaded with the generic `PATCH /config` write). Unit-tested + live-smoked on Dev (write→v2 set→rollback→v3, value restored). **Phase 2 complete (country + tenant).** |
| 2026-10-12 | 0.6 | **§3.4 fully built (both tiers)** — added the admin cross-tenant `GET /admin/config/effective?tenant_id=` (SystemAdminOnly) alongside the self endpoint. Both share one `effectiveForTenant(ctx, tenantID)` core; the explicit-tenant readers scope each read to the target under RLS, so **no `SuperPgxPool` was needed** for a single-target read (the §3.4 note's elevated path is only required for multi-tenant aggregate reads). Live-smoked cross-tenant on Dev (KCRA overrides vs MAAGI-Demo inherited). |
| 2026-10-12 | 0.5 | **Phase 1 reads built** — `GET /customizations/config/schema` (registry dump → schema-driven forms) and `GET /customizations/config/effective` (self; every knob resolved → value + winning layer + inherited/custom origin, §3.4's self tier). Added `SqlcTenantRepository.GetSettings` (raw L2) for layer labelling and synced a registry/runtime default drift (`deposit_months` 0→2). See `../api-simplification/config-endpoints-consolidation.md`. |
| 2026-10-12 | 0.4 | **Effective-config read API design (§3.4)** — close the "what does tenant X resolve?" gap with **two endpoints, one resolver, split by auth tier**: `GET /customizations/config/effective` (agency admin, tenant from JWT, never a param) and `GET /admin/config/effective?tenant_id=` (platform admin, cross-tenant). Rationale: a single endpoint with an optional `tenant_id` is an IDOR footgun; the split mirrors the `/tenants/current/*` vs `/tenants/:id/*` convention. Proposal only — not built. |
| 2026-10-12 | 0.3 | **Phase 2 (country layer) built** — `tenant.regulatory_profile_versions` (append-only, grant-level immutability, RLS mirrors `regulatory_profiles`, backfilled; migration `20261012153251`). `RegulatoryProfileRepository` gains version-on-write (`Update` appends a `set` snapshot in-tx), `ListVersions`, and `Rollback` (append `rollback`, never mutate). System-admin endpoints `GET /regulatory-profiles/:id/history` + `POST /:id/rollback`; the country PATCH now records `changed_by` + `reason`. Tenant-layer versioning + the UI are the remaining Phase 2 work. |
| 2026-10-12 | 0.2 | **Phase 1 built** — typed knob registry shipped (`internal/shared/customizations/registry.go`): `ConfigDef` catalog (type/default/validation/group/impact/role) for the existing knobs + the first-invoice/payment-profile leaf knobs; `ValidateJSON` write-validator; `knobGroups` now **derived from the registry** (single source). Unit-tested. Phases 2–3 (version history/rollback, generation) still proposed. |
| 2026-10-12 | 0.1 | Initial MAAGI adaptation of an external control-plane "config schema & versioning" spec. Maps that design onto MAAGI's `customizations.Resolve[T]` 4-layer resolver, assesses the gap, and proposes a phased MAAGI-specific plan (typed knob registry → version history + rollback → optional cache/generation). Assessment-first: what's worth doing now vs deferring. |

> **Status:** proposal / assessment. Nothing here is built. Companion to
> `08-config-reorganization-plan.md`, `09-config-inventory-by-level.md`,
> `12-settings-ux-redesign.md`. The inspiration is an external platform's
> implemented spec; this doc keeps the *ideas* and discards the parts that don't
> fit MAAGI's architecture.

---

## TL;DR

MAAGI already has the hard part the inspiration doc builds toward: a generic
**4-layer resolver** (`internal/shared/customizations.Resolve[T]`) —
**L0 platform code → L1 country pack → L2 tenant → L3 entity** — with per-domain
merge. What MAAGI is missing, and what that spec adds, is everything *around* the
resolver:

1. **A typed schema (definition registry).** Today a "knob" is just a string that
   some resolver reads; `customizations.KnobGroups` maps knob→group for the UI but
   carries **no type, default, validation, secret flag, or impact**. There is no
   write-time validation and no single catalog of what a knob *is*.
2. **Versioning + rollback.** Config writes mutate JSONB **in place**. There is no
   history ("what changed, when, by whom, from what") and **no rollback**. A bad
   country-pack edit — e.g. the platform-admin `PATCH /regulatory-profiles/:id/payment-profile`
   added in the first-invoice work — silently changes behaviour for **every tenant
   in that country** with no undo.
3. **Change-coherence + audit.** There is no config-level audit trail and (today)
   no resolver cache to invalidate — so the generation-counter machinery in the
   source spec is **not yet needed**, but becomes relevant if/when we add caching.

This doc assesses each idea against MAAGI and proposes a phased plan. The headline
recommendation: **do the registry (safety) and country/tenant version-history +
rollback (undo) — skip the generation counter until there's a cache to coherence.**

---

## 1. The source design, mapped onto MAAGI

The external spec and MAAGI are the *same shape* (a layered resolver with a
code-level default floor), so the mapping is direct:

| Source concept | Source location | MAAGI equivalent (today) | Gap |
|---|---|---|---|
| 4-layer resolver (entity→tenant→country→platform→default) | `config.Resolver` | `customizations.Resolve[T]` (L0 Initial + `[L1,L2,L3]` layers + Merge) | **none** — MAAGI has this |
| L-default = platform code | `PlatformConfigRegistry` (registry.go) | L0 `Spec.Initial` from Go (`DefaultPaymentProfile`, `DefaultFeeCatalog`, …) | exists as values, **not a typed registry** |
| Country layer | `config.country_profiles` (columns) | `tenant.regulatory_profiles.config` JSONB (`defaults.*`) | JSONB blob, not columns; **no versioning** |
| Tenant layer | `config.tenant_config` (key/value) | `tenant.organizations.settings` JSONB (`lease_defaults`, `accounting`, …) + a few dedicated tables | JSONB blob, not key/value; **no versioning** |
| Entity layer | `config.entity_config` | `rental.leases.settings` JSONB (`payment_profile`) | exists; **no versioning** |
| Schema registry (types, default, secret, impact) | `registry.go` | `customizations.KnobGroups` (group only) + `ui_schema.go` (form schemas, different purpose) | **missing** the typed knob catalog |
| Version history per layer | `*_config_versions` (append-only) | — | **missing** |
| Global generation counter | `config.config_generation` | — (no resolver cache to bust) | **not needed yet** |
| Config audit | `platform.admin_audit` | gRPC `audit.go` / `*_audited.go` (not config-specific) | **missing for config** |
| Secret redaction | `Secret` flag + read redaction | gateway creds encrypted (`payment_provider_credential`) | partial; not knob-level |
| Effective-config read endpoints | `GET /config/effective` | Financial-only, JWT-self (`/customizations/financial/effective`) | **gap**: no all-knob dump; no cross-tenant operator view — designed as a two-endpoint split in §3.4 |

**Key architectural difference:** the source stores each layer as **rows**
(key/value or columns), so versioning is naturally per-key. MAAGI stores L1/L2/L3
as **JSONB blobs** (`regulatory_profiles.config`, `organizations.settings`,
`leases.settings`). So MAAGI version history is cleanest as a **whole-blob snapshot
per write** (exactly what the source does for `country_profile_versions.value` =
"full profile snapshot"), not per-key rows. That's a simplification, not a problem.

---

## 2. Gap assessment — what's worth doing, and when

| Capability | MAAGI today | Value | Effort | Recommendation |
|---|---|---|---|---|
| **Typed knob registry** (type, default, validation, secret, impact) | KnobGroups (group only) | **High** — kills schema/reader drift; powers the B2 settings UI (schema-driven forms) + write validation | Medium | **Do (Phase 1)** — extend `KnobGroups` into `ConfigDef`s |
| **Country-pack version history + rollback** | in-place JSONB edit | **High** — a bad country edit hits every tenant in the country; the platform-admin editor has no undo | Medium | **Do (Phase 2)** — operator-scoped, reuses admin pool |
| **Tenant-settings version history + rollback** | in-place JSONB edit | **Medium** — blast radius is one tenant; still useful for "who changed our billing defaults" | Medium (RLS-isolated) | **Do (Phase 2)**, after country |
| **Config audit trail** | none for config | Medium | Low (falls out of versioning: who/when/reason live on the version row) | **Free with Phase 2** |
| **Secret knob redaction** | gateway creds already encrypted | Low–Med | Low | Fold into the registry (`Secret` flag) when a secret knob appears |
| **Effective-config debug dump** | none | Medium (support/debug) | Low | **Nice-to-have** — one read endpoint over the registry |
| **Generation counter + cache invalidation** | no resolver cache exists | **Low now** | Medium (+ event wiring) | **Defer** until a resolver cache is introduced |

**The one-line verdict:** MAAGI should adopt the **registry** (safety + drives the
settings UI) and **country/tenant version-history + rollback** (undo for high-blast
edits). It should **not** build the generation counter yet — MAAGI's resolver reads
the DB per request (no cache → no staleness → nothing to coherence). Adding caching
*later* is when generation earns its keep.

---

## 3. Proposed MAAGI design

### 3.1 Phase 1 — the knob registry (schema, in code) — ✅ IMPLEMENTED

> **Shipped** in `internal/shared/customizations/registry.go` (`ConfigDef`,
> `Registry()`, `Def()`, `ValidateJSON()`). `knobGroups` is now derived from it.
> Next: wire `ValidateJSON` into the write handlers + render the Settings editors
> from `Registry()` (the schema-driven-forms consistency fix).

Promote `customizations.KnobGroups` from a `map[knob]Group` into a typed catalog.
A knob is declared once, next to the resolver that reads it:

```go
// internal/shared/customizations/registry.go
type KnobType string
const ( KnobBool KnobType="bool"; KnobInt KnobType="int"; KnobString KnobType="string"
        KnobEnum KnobType="enum"; KnobJSON KnobType="json" )

type ConfigDef struct {
    Key         string       // e.g. "payment_profile.due_day"
    Type        KnobType
    Group       Group        // existing B1 grouping (Financial, …)
    Default     any          // the L0 value (today scattered in DefaultPaymentProfile, etc.)
    Enum        []string
    Min, Max    *float64
    Secret      bool         // redact on read
    Impact      string       // blast-radius text for the UI + rollback dialog
    Description string       // shown in Settings → Configuration
    MinRole     string       // who may change it (agency admin vs platform admin)
}
func Registry() []ConfigDef
```

What this buys MAAGI immediately, beyond the source doc's goals:

- **Write validation** at the country-pack + tenant editors (the `PATCH
  /regulatory-profiles/:id/payment-profile` and `PATCH /tenants/current/lease-defaults`
  handlers validate against the def instead of accepting arbitrary JSON).
- **Schema-driven B2 settings UI** — the inline editors from `12-settings-ux-redesign.md`
  can render from the registry (type → input, enum → select, description, impact)
  instead of hand-built forms per knob. This directly reduces the UX inconsistency
  flagged during the B2 build.
- **Enforces the `09-config-inventory-by-level.md` inventory** — the inventory stops
  being a doc you have to keep in sync by hand and becomes the registry itself
  (the guardrail: "a new knob = a new `ConfigDef`").

Non-goal: the registry does **not** replace the per-domain `Merge` funcs — it
describes knobs; `Resolve[T]` still merges. Leaf knobs (e.g. `due_day`) and
composite VOs (e.g. the whole `payment_profile`) both get a def; composites carry
`Type=json`.

### 3.2 Phase 2 — version history + rollback (data)

Append-only snapshot tables, one per **writable** layer, mirroring the source's
immutable `*_versions` + reason + `change_kind`:

```sql
-- L1 country pack (operator-scoped). Snapshot the whole config JSONB per write.
CREATE TABLE tenant.regulatory_profile_versions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    profile_id TEXT NOT NULL,              -- e.g. 'cote_d_ivoire'
    version INT NOT NULL,                  -- per-profile monotonic
    config JSONB NOT NULL,                 -- full snapshot
    changed_by UUID, reason TEXT,
    change_kind TEXT NOT NULL,             -- 'set' | 'rollback' | 'backfill'
    rolled_back_from INT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (profile_id, version)
);
-- L2 tenant settings (tenant-scoped, RLS-isolated — a tenant sees only its own).
CREATE TABLE tenant.tenant_settings_versions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,               -- FK tenant.organizations
    version INT NOT NULL,
    settings JSONB NOT NULL,               -- full snapshot (or per-section)
    changed_by UUID, reason TEXT,
    change_kind TEXT NOT NULL,
    rolled_back_from INT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, version)
);
```

MAAGI-specific rules (this is where the source spec can't be copied verbatim):

- **Immutability** via a `BEFORE UPDATE OR DELETE` trigger (MAAGI already uses
  this pattern; append-only, tamper-evident).
- **RLS** — `tenant_settings_versions` gets the standard forced-RLS policy
  (`app.current_tenant()`); writes go through `RunInTenantTx` so the `WITH CHECK`
  passes (same constraint the `SettingsHandler`/billing-policy handlers already hit).
  `regulatory_profile_versions` is operator-scoped (system tenant / admin pool),
  read cross-tenant via the established `SuperPgxPool` / `SECURITY DEFINER` path.
- **Goose migrations** authored migration-role-runnable (post-Phase-1 constraint);
  the immutability trigger + RLS policy follow the existing conventions.
- **Write path becomes transactional-versioned:** the existing handlers
  (`UpdateCountryPaymentProfile`, `UpdateLeaseDefaults`) wrap: `max(version)+1` →
  insert snapshot → update current blob → (reason required). One tx.
- **Rollback = append, never mutate** — restore a prior snapshot as a new version
  tagged `rollback`/`rolled_back_from`. History stays linear.
- **Backfill** one `version=1` row per existing `regulatory_profiles` /
  `organizations.settings` row (`change_kind='backfill'`).

API (mirrors the source, scoped to MAAGI's existing surfaces):

| Method | Path | Who | Purpose |
|---|---|---|---|
| GET | `/tenants/regulatory-profiles/:id/history` | platform admin | country-pack version list (who/when/reason/diff) |
| POST | `/tenants/regulatory-profiles/:id/rollback` | platform admin | restore a prior country-pack version |
| GET | `/tenants/current/settings/history` | agency admin | tenant settings history (RLS-scoped) |
| POST | `/tenants/current/settings/rollback` | agency admin | restore a prior tenant settings version |
| GET | `/customizations/config/effective` | agency admin | caller's own tenant — every registry knob's resolved value + layer (see §3.4) |
| GET | `/admin/config/effective?tenant_id=…` | platform admin | ANY tenant — same dump, cross-tenant (see §3.4) |

### 3.4 Effective-config read API (closing the "what does tenant X resolve?" gap)

There is no way today to ask "what is the **effective** value of every knob for a
tenant, and which layer won?" The Financial slice exists
(`GET /customizations/financial/effective`, JWT-scoped) but it's Financial-only and
self-only. With the Phase 1 registry, a full dump is a loop over `Registry()`
resolving each knob. The design is **two endpoints, one resolver, split by auth
tier** — NOT one endpoint with an optional `tenant_id`.

**Why two, not one.** A single endpoint that "defaults `tenant_id` to the JWT but
accepts an override" is a security footgun: a tenant admin could pass another
tenant's id and read its config (an IDOR). Splitting by auth tier makes the
scoping unambiguous and mirrors MAAGI's established `/tenants/current/*`
(JWT-scoped self) vs `/tenants/:id/*` (system-admin cross-tenant) convention. A
tenant admin's tenant is **always** the JWT — never a parameter.

| Endpoint | Who | Tenant source | Purpose |
|---|---|---|---|
| `GET /api/v1/customizations/config/effective` | agency admin | **JWT** (no param) | the caller's own effective config — every registry knob + value + winning layer + origin (inherited/custom), secrets redacted |
| `GET /api/v1/admin/config/effective?tenant_id={id}[&country=&entity_type=&entity_id=]` | **platform admin** (SystemAdminOnly) | **query param** | the same dump for ANY tenant; optional override params simulate resolution ("what would tenant X resolve for country Y") |

**Shared internals.** One service does the work; the handlers differ only in
middleware and where the tenant id comes from:

```go
// Iterates customizations.Registry(), resolves each knob for the tenant,
// redacts secrets. Used by both handlers.
EffectiveForTenant(ctx, tenantID, opts) ([]EffectiveKnob, error)
// EffectiveKnob{ Key, Type, Group, Value, Level, Origin, Impact, Secret }
//   Level  = which layer won (platform | country | tenant | entity)
//   Origin = "inherited" (L0/L1) | "custom" (L2/L3), as in financial/effective
```

**RLS / cross-tenant.** The self endpoint reads under the caller's RLS context
(JWT tenant). The admin endpoint inspects a tenant *other than the operator's*, so
it runs the resolver in a transaction scoped to the **target** tenant via the
elevated path (`SuperPgxPool` + `RunInTenantTx(targetTenant)` / a SECURITY DEFINER
read) — the same cross-tenant pattern operators already use. Country/region layers
are global (`USING(true)`), so only the tenant/entity layer needs the target
context.

**How it's used.**
- *Tenant admin UI* — an "Effective configuration" view: every setting that applies
  to my agency and whether each value is inherited (country/platform) or my own
  override. Generalizes the inherited/override card beyond the Financial section.
- *Platform admin / support* — "show me tenant X's effective config + provenance":
  debugging ("why does tenant X see `due_day = 5`?"), a **blast-radius check before
  a country-pack edit** (who resolves to the layer I'm about to change?), and audit.

Both are read-only; the self endpoint is the one wired into the agency app, the
admin endpoint into the control-plane / support tooling. Independently shippable —
the self endpoint first (reuses the existing JWT-scoped pattern), the admin one
once the cross-tenant read path is wired.

### 3.3 Deferred — cache + generation counter

The source's `config_generation` + `platform.config.updated.v1` +
`ConfigInvalidationSubscriber` exist to keep a **5-minute resolver cache** coherent
across instances. **MAAGI has no such cache today** — `Resolve[T]` runs the layer
closures (DB reads) per call. So:

- There is **no staleness bug to fix** → no generation counter needed now.
- The cost MAAGI pays instead is **DB reads per resolve**. If profiling shows the
  resolver is hot (e.g. first-invoice composition in bulk sweeps), the fix is to
  add a short-TTL cache — **and only then** does the generation counter + the
  existing outbox/JetStream (`messaging.event_outbox` → a `config.updated` subject)
  become worthwhile for cross-instance (blue/green) coherence.
- Recommendation: leave a `// cache seam` note on `Resolve[T]`; don't build it
  speculatively.

---

## 4. Where this plugs into current work

- **Platform-admin country editor (just built):** `PATCH
  /regulatory-profiles/:id/payment-profile` is the textbook high-blast write the
  source spec worries about. Phase 2 gives it history + rollback — the single
  highest-value item here.
- **B2 settings redesign (`12-`):** the registry (Phase 1) lets the inline editors
  render from schema, directly attacking the "mix of cards/forms is inconsistent"
  feedback — one renderer, driven by `ConfigDef.Type`.
- **Config inventory (`09-`):** the registry *is* the inventory, enforced in code
  (retires the hand-maintained table).
- **First-invoice L1→L2 work:** already proved the resolver chain is correct; this
  doc adds the *governance* layer (validate, version, undo) on top.

## 5. What MAAGI should NOT copy from the source

- **Generation counter / fleet cache-busting** — no cache to bust (see §3.3).
- **Columns-per-country-profile** — MAAGI's country layer is JSONB; snapshot the
  blob, don't reshape to columns.
- **A separate `config.*` schema** — MAAGI keeps config in `tenant.*`
  (`regulatory_profiles`, `organizations.settings`); add `*_versions` siblings
  there, don't introduce a new schema.
- **Reject-unknown on the tenant layer** — the source allows free-form tenant keys;
  MAAGI's tenant settings are already structured, so validate structured knobs but
  keep the generic passthrough (`settings_handler`) for genuinely free-form tenant data.

## 6. Recommendation

1. **Phase 1 (registry)** — highest leverage: unblocks schema-driven settings UI +
   write validation + retires the inventory doc. Pure code, no migration, low risk.
2. **Phase 2 (country + tenant version history + rollback)** — adds undo/audit to
   the high-blast country editor and the tenant editors. Medium effort (migrations +
   RLS + handler wrapping), high operational value.
3. **Defer** the generation counter until a resolver cache exists.

Phases 1 and 2 are independently shippable and each stands on its own. Suggested
order: Phase 1, then Phase 2-country (operator, no RLS wrinkle), then Phase 2-tenant
(RLS-isolated).

## References
- `internal/shared/customizations/resolver.go` (`Resolve[T]`, `Spec`, `Merge`)
- `internal/shared/customizations/groups.go` (`KnobGroups` — the registry seed)
- `internal/modules/tenant/application/resolvers/postgres_country_pack_reader.go` (L1)
- `internal/modules/tenant/presentation/handlers/regulatory_profile_handler.go` (country write path)
- `08-config-reorganization-plan.md` · `09-config-inventory-by-level.md` · `12-settings-ux-redesign.md`
