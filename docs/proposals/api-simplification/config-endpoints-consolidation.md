# Configuration endpoints — inventory & consolidation

**Status:** Proposal (not started) · **Audience:** API + platform engineers ·
**Related:** `api-review.md` (Finding 4 — param casing; §namespaces),
`00-api-simplification-status.md`, `../customizations/13-config-schema-versioning.md`
(the knob registry + versioning this builds on), `../customizations/12-settings-ux-redesign.md`
(the Settings "Configuration" UI this backs).

## Revision History

| Date | Change |
|------|--------|
| 2026-10-12 | **Phase 0 done (lease numbering absorbed)** — `DocumentTypeLease` added to the generic framework (managed type + `DefaultScheme` byte-identical to the legacy rental default `LSE-{YYYY}{MM}{DD}-{RAND}`). The rental `LeaseNumberingRepositoryImpl` is repointed to `tenant.numbering_schemes` / `numbering_sequence_counters` (`document_type='lease'`), so lease *creation* and both endpoint families now share ONE store. Existing rows **self-heal** lazily from the legacy tables on first access (tenant RLS context — no goose bulk backfill into the FORCE-RLS target; aligns with the self-healing-over-backfill preference). `/tenants/current/lease-numbering*` is **deprecated** (RFC-8594 → `/numbering/lease`) but still live on the unified store. Legacy `tenant.lease_numbering_schemes` / `_sequence_counters` are retired once all tenants migrate. Live-smoked: both endpoints return the same scheme id; generation samples unchanged (`LSE-20261012-…`). |
| 2026-10-12 | **Batch write + effective metadata** — `PATCH /config` now also accepts a batch body `{reason, items:[{key,value},…]}` applied as **one transaction + one version** (atomic: any invalid/duplicate key rejects the whole request). Single and batch share one dispatch — each knob becomes a mutation on `*TenantSettings`, composed and applied through the versioned choke point (`ApplyConfigMutation`). The per-leaf setter helpers were folded into this unified path. `GET /config/effective` (and the admin variant) now wrap the knob list with `tenant_id`, `country` (L1 pack code), and `count` metadata. Live-smoked (batch → single v20 with changed_by; KCRA country=CI, count=11). |
| 2026-10-12 | **Phase 2 built (canonical `/config` namespace)** — the registry-driven surface now lives under one namespace, two tiers: self `GET /config/schema`, `GET /config/effective`, `PATCH /config`, `GET /config/history`, `POST /config/rollback`; platform-admin `GET /admin/config/schema`, `GET /admin/config/effective?tenant_id=`. The same-session scattered homes (`/customizations/config/*`, `/tenants/current/config`, `/tenants/current/settings/*`) were **relocated** here (not aliased — they were unreleased), so the old paths now 404. Pre-existing shipped endpoints are untouched: `/customizations/financial/effective` (richer section shape, not replaced by the flat `/config/effective`), `ui-schemas`, `dial-code`, and the composite/collection writes (lease-defaults, fee-catalog, renter-payment-policy, payment-method-catalog, numbering, gateways) stay on their endpoints. The deprecated per-knob PATCHes (`accounting-settings`, `generation-schedules`) now point their successor header at `/api/v1/config`. Live-smoked on Dev. |
| 2026-10-12 | **Phase 3 built** — generic registry-driven write `PATCH /api/v1/tenants/current/config {key, value, reason}` (self, L2): validates the value against the knob's `ConfigDef` (type/enum/range), dispatches to the existing L2 mutators (scalar/cohesive knobs + per-field `payment_profile.*` merge), and rides the Phase-2 versioning — now attributing **both** `changed_by` (fixed: the user id is a `domain.ID` in the gin keys, read via `c.Get`) and the caller's `reason` (both threaded to `mutateSettings` via ctx helpers). The superseded pure-scalar per-knob PATCHes (`accounting-settings`, `generation-schedules`) now emit RFC-8594 Deprecation/Link headers pointing at `/config` (no sunset date committed). Composite/collection writes (lease-defaults, fee-catalog, renter-payment-policy, payment-method-catalog) stay typed. Unit-tested (unknown key, enum reject, range reject, scalar + payment_profile-leaf writes) + live-smoked on Dev (write→versioned with changed_by + reason; deprecation headers verified). |
| 2026-10-12 | **Phase 1 (part 3) built** — `GET /api/v1/admin/config/effective?tenant_id=` (SystemAdminOnly) ships the cross-tenant effective dump. Reuses the self handler's resolution via a shared `effectiveForTenant(ctx, tenantID)` core; the explicit-tenant readers (`InTenantTx(target)`) scope each read to the target tenant's RLS context, so no separate `SuperPgxPool` was needed for a single-target read. Separate `/admin/config` route group (auth + tenant-context + SystemAdminOnly, no DataAccessMiddleware — mirrors `AdminWorkflowRoutes`). Unit-tested + **live-smoked** on Dev: cross-tenant read of KCRA returns its real overrides (`tenant/custom`), MAAGI-Demo self read shows `{tenant:1, platform:10}` (inherited path). **Phase 1 complete.** |
| 2026-10-12 | **Phase 1 (part 2) built** — `GET /api/v1/customizations/config/effective` (self) resolves every registry knob for the calling tenant → value + winning layer (platform/country/tenant) + inherited/custom origin, generalizing `/financial/effective` to the whole registry (13- §3.4). Tenant from JWT, never a param. Needed one new reader (`SqlcTenantRepository.GetSettings`, raw L2). Also fixed a registry/runtime **drift**: `payment_profile.first_payment.deposit_months` default was 0 but `rentalDomain.DefaultPaymentProfile()` uses 2 — synced to 2 (fixes both the schema and effective reads). Unit-tested. The cross-tenant `GET /admin/config/effective?tenant_id=` (SystemAdminOnly) remains the next increment. |
| 2026-10-12 | **Phase 1 (part 1) built** — `GET /api/v1/customizations/config/schema` ships the typed knob registry over HTTP (type/group/default/enum/bounds/impact/min_role) to drive schema-generated Settings forms. Read-only, dependency-free, unit-tested. |
| 2026-10-12 | Corrected Phase 0: the generic `/numbering/:documentType` does **not** cover `lease` (managed types are invoice/renter_statement/receipt only; lease numbering predates the generic framework and still lives on its own tables, and lease *creation* reads them). Phase 0 is therefore an absorb-into-generic migration, not a delete-the-duplicate quick win. Sequencing table + problem #2 updated accordingly. |
| 2026-10-12 | Initial inventory of all config-related endpoints + a phased consolidation plan, with an explicit long-term end-state ("the knob registry is the config API contract"). Proposal only. |

---

## TL;DR

Agency/platform configuration is spread across **four unrelated URL namespaces**
for what is conceptually one surface, numbering is **defined twice**, and the
"effective config" read is **Financial-only + self-only**. This doc inventories
every config endpoint and proposes consolidating them, in phases, toward a single
**registry-driven config API** split by auth tier (agency self vs platform admin).

The long-term target: the Phase-1 **knob registry** (`customizations.Registry()`)
becomes the single contract — one `/config` namespace does *schema discovery*,
*effective reads*, *validated+versioned writes*, and *history/rollback* generically
over every declared knob, with typed sub-resources only where a knob is genuinely
more than key/value (fee catalog, numbering, gateway secrets).

---

## 1. Current inventory

All paths are under `/api/v1`. "Self" = tenant from JWT; "Admin" = SystemAdminOnly.

### A. Agency self-config — `/tenants/current/*` (self)
| Method | Path | Knob |
|---|---|---|
| PATCH | `/accounting-settings` | attribution mode |
| PATCH | `/lease-defaults` | payment profile / first-invoice |
| PUT | `/lease-defaults/fee-catalog` | fee catalog |
| PATCH | `/renter-payment-policy` | partial / overpayment |
| GET·PATCH | `/generation-schedules` | renter + owner cadence |
| GET·PUT | `/payment-method-catalog` | payment methods |
| GET·PUT·POST | `/lease-numbering` (+ `/history`, `/preview`, `/confirm`) | lease numbering |

### B. Customizations — `/customizations/*` (self, reads)
`GET /financial/effective` · `GET /ui-schemas` · `GET /ui-schemas/:name` · `GET /dial-code`

### C. Generic numbering — `/numbering/:documentType` (self)
`GET` · `GET /history` · `POST /preview` · `POST /confirm` · `PUT` — keyed by document type (lease / invoice / renter-statement).

### D. Payment gateways — `/tenants/current/payment-gateways` (self)
`GET` · `GET /available` · `PUT /:provider` · `PATCH /:provider` · (renter read: `GET /renters/me/payment-gateways`)

### E. Platform-admin — `/tenants/*` (admin)
`GET·POST /regulatory-profiles` · `GET·PUT /regulatory-profiles/:id` · `PATCH /:id/payment-profile` · `GET /:id/history` · `POST /:id/rollback` · `PATCH /:id/feature-flags`

---

## 2. Problems

1. **Namespace sprawl.** One concept ("agency configuration") lives under four
   prefixes: `/tenants/current/*`, `/customizations/*`, `/numbering/*`,
   `/tenants/current/payment-gateways`. Hard to discover, document, and gate
   consistently. (Compounds `api-review.md` §"inconsistent resource hierarchies".)
2. **Numbering is defined twice — and the two are not interchangeable.** There are
   two numbering mechanisms for the *same* concept. The generic
   `/numbering/:documentType` (C) manages **invoice / renter_statement / receipt**
   on `tenant.numbering_schemes` + `tenant.numbering_sequence_counters`. The older
   `/tenants/current/lease-numbering` (A) manages **lease** on its *own* tables
   (`tenant.lease_numbering_schemes` + `tenant.lease_sequence_counters`), and lease
   *creation* reads that store. The generic framework has **no `lease` document
   type** (`managedDocumentTypes` = invoice/renter_statement/receipt;
   `scheme.go:40-44` notes lease is "NOT yet managed here"). So they are two code
   paths + two FE adapters for one concept, backed by different data — **not** a
   thin duplicate one can simply alias away.
3. **Per-knob write endpoints.** `accounting-settings`, `lease-defaults`,
   `renter-payment-policy`, `generation-schedules` are each a bespoke PATCH, each
   hand-validating. With the knob registry these are all "set a knob" — the bespoke
   handlers are avoidable surface.
4. **Effective read is narrow.** Only `GET /customizations/financial/effective`
   (Financial-only, self-only) answers "what applies to me?". No all-knob dump, no
   operator cross-tenant view (see `13-` §3.4).
5. **No schema discovery.** Clients (the Settings UI) hand-build a form per knob;
   the registry isn't exposed, so forms can't be generated from it.

---

## 3. Consolidation plan (phased, each backward-compatible)

Each phase follows the folder's established pattern: add canonical, alias the old
path with `Deprecation`/`Sunset`/successor `Link`, flip to 410 after the window.

- **Phase 0 — absorb lease into the generic numbering framework (medium, not a
  quick win).** The generic framework does not yet manage `lease` and lease
  *generation* reads the rental-owned tables, so this is a real migration, done in
  order: (1) add `DocumentTypeLease` to `managedDocumentTypes` + a `DefaultScheme`
  case; (2) rewire lease-number *generation* at lease creation
  (`rentalDomain.LeaseNumberGenerator` → the shared `numbering.Generator`),
  preserving the current scope_key and format so emitted numbers are unchanged;
  (3) data-migrate `tenant.lease_numbering_schemes` → `numbering_schemes` and
  `tenant.lease_sequence_counters` → `numbering_sequence_counters` **carrying the
  current counter values** (so the next lease number neither collides nor resets);
  (4) point the lease-numbering UI at `/numbering/lease`; (5) deprecate
  `/tenants/current/lease-numbering*` (alias → 410 after the window) and retire the
  rental tables. Behaviour-parity (same next number before/after) is the gate.
  Mirrors the Settings "Documents" section that already combined the three numbering
  editors into one.
- **Phase 1 — registry-driven reads (depends on `13-` Phase 1).**
  - `GET /customizations/config/schema` — the registry (type/enum/default/impact/
    group/min_role) → drives schema-generated forms (kills per-knob form code).
    **✅ Built** (`customizations_config_handler.go`, unit-tested).
  - `GET /customizations/config/effective` (self) — all knobs' resolved value +
    winning layer + inherited/custom origin (`13-` §3.4). Generalizes
    `financial/effective`. **✅ Built** (same handler; `SqlcTenantRepository.GetSettings`
    added for raw-L2 layer labelling).
  - `GET /admin/config/effective?tenant_id=` (admin) — same dump, cross-tenant,
    SystemAdminOnly. **✅ Built** (shared `effectiveForTenant` core; the
    explicit-tenant readers already scope to any target, so no `SuperPgxPool`
    needed; live-smoked cross-tenant on Dev).
- **Phase 2 — one config namespace.** Introduce `/tenants/current/config/*` (self)
  and `/admin/config/*` (platform); move/alias the scattered A/B/D endpoints under
  it with deprecation. `/customizations/*` reads fold into `/config/*`.
- **Phase 3 — generic validated+versioned writes (depends on `13-` Phase 1+2).**
  `PATCH /config { key, value, reason }` (self → L2) + admin equivalents (→ L1
  country) — each validated against the ConfigDef and versioned (history/rollback,
  `13-` Phase 2). Deprecate the per-knob PATCHes that are pure key/value.

---

## 4. Long-term end-state — "the knob registry is the config API contract"

The destination is **one config API, two auth tiers, driven by the registry**, with
typed sub-resources only where a knob is more than key/value:

```
Self (agency admin, tenant from JWT)        Platform admin (SystemAdminOnly)
──────────────────────────────────────     ──────────────────────────────────────
GET    /config/schema                       GET  /admin/config/schema        (same registry)
GET    /config/effective                    GET  /admin/config/effective?tenant_id=
PATCH  /config            {key,value,reason} PATCH /admin/config/country/:code {key,value,reason}
GET    /config/history                       GET  /admin/config/country/:code/history
POST   /config/rollback                      POST /admin/config/country/:code/rollback

Typed sub-resources (live under the same namespace — NOT forced into key/value):
  /config/fee-catalog         (list CRUD)
  /config/numbering/:type     (needs preview + confirm dry-run)
  /config/payment-gateways    (secret credentials, provider-specific validation)
```

Properties of the end-state:
- **One contract.** A knob is declared once in `customizations.Registry()` (Phase 1).
  That one declaration then powers: write **validation**, the Settings **form**
  (via `/config/schema`), **versioning** (Phase 2), the **effective** read, and the
  **docs** — no drift between them.
- **Two tiers, never a mixed param.** Self endpoints take the tenant from the JWT
  (never a `tenant_id`); admin endpoints are SystemAdminOnly and address other
  tenants/countries explicitly. (Same reasoning as `13-` §3.4 — an optional
  `tenant_id` is an IDOR footgun.)
- **Generic for scalars/JSON, typed for composites.** Pure key/value and composite-
  VO knobs go through the generic `PATCH /config`; fee catalog (a collection),
  numbering (preview/confirm), and gateways (secrets) stay typed sub-resources —
  because their shape is genuinely richer than `{key, value}`.
- **What collapses:** the four per-knob PATCHes in (A), the `/customizations/*`
  reads (B), and the lease-numbering duplicate all fold into `/config/*`. Net: four
  namespaces → one; two numbering definitions → one; N bespoke validators → the
  registry.
- **What stays specialized:** feature-flags (a distinct platform concern with its
  own rollout semantics) and the renter-facing `/renters/me/payment-gateways`
  (a consumer read, not config authoring) remain where they are.

This is the same "registry is the single source" principle as `13-`, extended from
*storage/validation* to the *API surface*: the HTTP layer becomes a thin, generic
shell over the registry instead of one hand-written endpoint per knob.

---

## 5. Sequencing & dependencies

| Phase | Depends on | Risk | Value |
|---|---|---|---|
| 0 — absorb lease into generic numbering | — | **medium** (generation rewire + data migration; behaviour-parity gate) | collapses two numbering code paths → one |
| 1 — schema + effective reads | `13-` Phase 1 (registry, ✅ built) | low | unblocks schema-driven forms + the effective-config question |
| 2 — `/config/*` namespace | Phase 1 | medium (route moves + deprecation windows) | one discoverable surface |
| 3 — generic versioned writes | `13-` Phase 1+2 (✅ country built) | medium | collapses per-knob handlers; validation+versioning for free |

Recommended order: **1 → 3 → 2 → 0**. Phase 1 is the true quick win (registry is
already built, pure additive reads). Phase 0 was *assumed* to be the easy starter
but turned out to be a data/generation migration with a behaviour-parity gate — so
it is best sequenced last (or run independently whenever the lease-number rewire is
scheduled), not first.

## 6. Non-goals / open questions
- Do the composite sub-resources (fee catalog, numbering, gateways) move under
  `/config/*` in Phase 2, or keep their current paths with only the scalar knobs
  consolidating? (Lean: move, for one namespace — but deprecation cost is real.)
- Feature-flags: in or out of `/config`? (Lean: out — distinct rollout model.)
- Whether `PATCH /config` accepts a batch of knobs (one transaction, one version)
  vs one knob per call. (Lean: accept a batch — matches how the Settings UI saves a
  section.)
