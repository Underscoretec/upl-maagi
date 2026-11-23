# API namespace migration — `/api/v1/admin/*` for platform admin, `/api/v1/settings/*` for tenant config

**Companion docs:** [`…-implementation-plan.md`](./admin-prefix-and-settings-namespace-implementation-plan.md) (PR-by-PR execution, FE-in-lockstep per slice) · [`…-progress-tracker.md`](./admin-prefix-and-settings-namespace-progress-tracker.md) (live status board).

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.6 | 2026-11-06 | Two PR-2 sub-decisions resolved: **(1) lease-defaults → ABSORB** (`PATCH /settings/config` takes on the sparse-merge + fee_code↔catalog cross-validation + `Clear[]` reset; no thin facade). **(2) `GET generation-schedules` → DROP** (read from `/settings/config/effective`; no provenance DTO). |
| 0.5 | 2026-11-06 | Review round 4 — **implementation-verified scope trim**. **Part A:** (a) the cross-tenant **data-repair ops** (`replay-transactions-to-ledger`, `reconcile-owner-balances`, `imports/post-pending-payments`) are pulled OUT of the `/admin` move — they stay in-domain with the SAO gate (break-glass repair that mutates customer financial data; the codebase already keeps them in-domain by design). Separate follow-up: evolve them to **tenant-admin accessible** (own tenant) with **SysAdmin `tenant_id` escalation** (backlog). (b) `/reporting/anomalies` + `/invoices/process-overdue` **dropped** — verified caller-tenant-scoped + `system:admin`-*permission* gated, not platform; stay in-domain (+ authz-review flag). (c) `/admin/workflow-definitions` **relocates under `/admin/config/workflow-definitions`** (platform/global state machines = platform config). **Part B:** adopt **consolidation** — `/config` is already the generic tenant-config surface, so `/settings/config/*` is primary and the redundant per-section setters (`accounting-settings`, `generation-schedules` PATCH, `renter-payment-policy`, `lease-defaults` scalars) are **retired into `PATCH /settings/config`**, not renamed; dedicated typed `/settings/*` endpoints only for composites (`fee-catalog`, `control-center-close`, `payment-method-catalog`) + brand/workflows/payment-gateways/effective-reads; `renter-document-culture` **excluded** (not a tenant setting). |
| 0.4 | 2026-11-06 | Review round 3 + **full route enumeration** (every targeted route verified against its real middleware — see the implementation plan's route appendix). Three corrections: (1) **brand-settings** — the live route is already **`/api/v1/documents/brand-settings`** (`cmd/api/bootstrap/modules/documents.go`, tenant-scoped); the `internal/modules/documents/interfaces/http/routes.go` file cited before is **dead code** (never instantiated). Target unchanged (`/settings/brand`), source corrected. (2) **`/invoices/process-overdue` + `/reporting/anomalies`** are gated by `RequirePermission("system","admin")` (a Casbin **permission slug**, reachable by any role granted it), **NOT `SystemAdminOnlyMiddleware`** (the platform-admin gate). Moving them under `/admin` implies a platform gate they don't have → **open decision**: tighten to `SystemAdminOnlyMiddleware` on the move, or leave as permission-gated (then `/admin` is a weaker promise). Same caveat on the already-conformant `POST /admin/banks`. (3) `/tenants/current/payment-gateways*` confirmed **tenant-scoped** (`RequirePermission("payment_gateways",…)`), correctly Part B. Also: **`PUT /tenants/current/subscription`** carries an inline `AgencyAdminOnlyMiddleware` — stays on `/tenants/current` but preserve that gate. **Granularity decision: ship 1 PR per PART (not per slice)** — see the implementation plan. |
| 0.3 | 2026-11-02 | Review round 2 (in progress). Added the **routing principle**: a `:id`/`:code` path naming an explicit tenant is platform-admin (only admin supplies an arbitrary `tenant_id`; others are JWT-scoped via `/current`). Reclassified **`/tenants/:id/onboarding*` → `/admin/tenants/:id/onboarding*`** (currently only `protected` → also **tighten to `SystemAdminOnly`**). Off-prefix admin count ~28→~30. Still iterating — not PR-ready. |
| 0.2 | 2026-11-02 | Review round 1. Part A: outbox DLQ target renamed `dead-letter`→`dlq` (`/admin/outbox/dlq*`); documented WHY tenant creation/lifecycle is not `/admin` (self-service + protected, not SystemAdminOnly) and stays on `/tenants`. Part B: `GET /tenants/current` + onboarding STAY under `/tenants/current` (identity/lifecycle, only genuine config moves); the `customizations` namespace is dropped — `/customizations/*` flattens directly into `/settings/*`. Added an **explicit per-route `/tenants/current/*` → `/settings` mapping table** (6 stay, ~8 move, 3 deprecated shims reconciled). **Clarified self-service (code-verified):** public `POST /tenants/register` is `self_signup_enabled`-gated and **defaults off** (disabled); `POST /tenants`/`/express` is a separate authenticated-but-ungated surface (any authed user) — flagged for a separate authz review, stays as-is here. |
| 0.1 | 2026-11-02 | Initial proposal. Two coordinated moves: (1) relocate every platform-admin endpoint under `/api/v1/admin/*`; (2) relocate tenant self-service **config** endpoints under `/api/v1/settings/*`. Hard cut (admin endpoints are not externally exposed), FE updated in lockstep, no sunset window. Endpoint census + target mapping + FE blast radius + phased sequencing. For review — not yet executed. |

## Why

The API has two namespaces that should be self-describing by prefix but aren't:
- **Platform-admin** (cross-tenant, SystemAdminOnly) endpoints are scattered — some already under `/api/v1/admin/*` (config, workflow-definitions, scheduling, banks), but ~28 others still live under feature prefixes (`/tenants`, `/outbox`, `/imports`, `/events/catalog`, …). A reader can't tell "is this a platform-admin surface?" from the path.
- **Tenant self-service config** is spread across `/config/*`, `/tenants/current/*`, `/customizations/*`, `/workflows`, `/brand-settings` with no common prefix, and several already carry deprecation headers pointing at a (partial) `/config` consolidation.

Target: `/api/v1/admin/*` means "platform admin, cross-tenant, SystemAdminOnly"; `/api/v1/settings/*` means "the calling tenant's own configuration". Both are **first-party only** (consumed by the in-repo Vue app) — admin endpoints are not exposed to external integrators — so these are **hard cuts** with the FE moved in the same PR, no deprecation window.

## The boundary (the crux)

The distinction is **who the endpoint acts on**, not the noun in the path:

- **`/tenants` (the collection) IS admin** — `GET /tenants`, `/tenants/search`, `/tenants/stats`, `GET|PUT|DELETE|PATCH /tenants/:id`, `/tenants/:id/feature-flags`, `/tenants/onboarding/active|metrics`. All `SystemAdminOnlyMiddleware`, cross-tenant (target tenant from `:id`, not the JWT). → **`/api/v1/admin/tenants`**.
- **`/tenants/current/*` is NOT admin** — it is the calling tenant operating on **its own** data, tenant-isolated via JWT (`TenantContextMiddleware`, no SystemAdminOnly). Its *config* sub-paths → **`/api/v1/settings`**.

So the `/tenants` prefix is **split** by this migration: the admin collection moves to `/admin/tenants`; the self-service `current` subtree moves to `/settings` (config) or stays tenant-scoped (identity/onboarding lifecycle — see below).

## Part A — admin endpoints → `/api/v1/admin/*` (hard cut)

**Only genuine platform-administration surfaces move** (rev 0.5 trim; see "Explicitly NOT moving" below). ~30 routes touched (25 relocate to `/admin`; `/admin/workflow-definitions` → `/admin/config/*` is a 5-route relocation within `/admin`).

| Current | Target | File |
|---|---|---|
| `/tenants` (list/search/stats/`:id` CRUD+PATCH/feature-flags/onboarding oversight) — 10 | `/admin/tenants` | `tenant_routes.go` (`systemAdminRoutes`) |
| `/tenants/:id/onboarding`, `/tenants/:id/onboarding/steps` — 2 (currently `protected`, **not** SAO → reclassify + **tighten to `SystemAdminOnly`**) | `/admin/tenants/:id/onboarding*` | `tenant_routes.go` (`protected`) |
| `/outbox/dead-letter*` (rename `dead-letter`→`dlq`), `/outbox/metrics` — 4 (platform event-bus infra) | `/admin/outbox/dlq*`, `/admin/outbox/metrics` | `outbox_routes.go` |
| `/events/catalog/*` — 9 | `/admin/events/catalog` | `events.go` |
| `/admin/workflow-definitions/*` — 5 (platform/global state machines, no `tenant_id`) **relocate under platform config** | `/admin/config/workflow-definitions*` | `workflow_routes.go` (`AdminWorkflowRoutes`) |

**Already conformant (unchanged):** `/admin/config/*`, `/admin/scheduling/cron-status`, `/admin/banks`, and v2's `/admin/config/countries/:code/first-invoice`.

> **Routing principle:** a `:id`/`:code`/arbitrary-`tenant_id` path that an admin aims at *any* tenant is platform-admin → `/admin`; `/current` (JWT-scoped) → `/settings` or stays tenant-scoped. `/tenants/:id/onboarding*` moves to `/admin` (+ gets `SystemAdminOnly`); `/tenants/current/onboarding*` stays self-service.

### Explicitly NOT moving (reviewed rev 0.5)

**(a) Privileged cross-tenant data-repair ops — stay in-domain, keep the SAO gate.** `POST /outbox/replay-transactions-to-ledger`, `POST /outbox/reconcile-owner-balances` (`financial_routes.go` `SetupAdminRoutes`), `POST /imports/post-pending-payments` (`import.go`). Verified: each takes an **arbitrary `?tenant_id=`**, is `SystemAdminOnly`, has **no FE caller**, and mutates customer financial data as break-glass repair (ledger rebuild / owner-balance reconcile / pending-payment drain). The codebase already keeps these in-domain by design (`import.go`: *"admin gating is via middleware, not URL"*); a generic `/admin` prefix adds no clarity. **Follow-up (separate, not this migration — `docs/BACKLOG.md`):** evolve authz so a **tenant admin** can run them for their own tenant (self-service repair), with **SystemAdmin** supplying `tenant_id` only for cross-tenant escalation.

**(b) Tenant-scoped ops mis-labeled as admin — dropped from the move.** `GET /reporting/anomalies`, `POST /invoices/process-overdue`. Verified: both act **only on the caller's JWT tenant** (no tenant param) and are gated by the **`system:admin` permission** (a Casbin slug, not `SystemAdminOnlyMiddleware`). Not platform surfaces → stay in their domain namespaces. **Separate authz-review flag:** gating a tenant-scoped action with `system:admin` is questionable (should be a tenant-role permission).

**(c) Tenant creation/lifecycle** with no `:id` (`POST /tenants`, `/tenants/express`, `GET /tenants/templates`) — stay on `/tenants`.

> **Two tenant-creation surfaces (verified):** `POST /tenants/register` (public, `self_signup_enabled`-gated, **defaults OFF**) vs `POST /tenants` + `/tenants/express` (authenticated, **no flag, no SAO** — any authed user can create a tenant). The latter stays as-is here but is flagged for a **separate authz review**.

## Part B — tenant self-service config → `/api/v1/settings/*` (hard cut, **with consolidation**)

`/settings` exposes tenant **config only** — and `/config` already *is* that surface: a generic, registry-driven knob updater (`PATCH /config`) writing the tenant-settings store, which only **rejects composite knobs**. So `/settings` is **not** a flat rename of every `/tenants/current/*`; it is the unified config API plus a few typed endpoints for the composites `/config` can't express. Redundant per-section setters are **retired**, not renamed (rev 0.5).

### 1. The surface
| Current | Target | Notes |
|---|---|---|
| `/config/*` (schema/effective/PATCH/history/rollback) — 5 | `/settings/config/*` | The unified tenant-config API. `PATCH /settings/config {key,value}` is the primary write path for all **non-composite** knobs. |

### 2. Typed `/settings/*` endpoints — ONLY where `/config` can't serve
| Current | Target | Why dedicated |
|---|---|---|
| PUT `/tenants/current/lease-defaults/fee-catalog` | `/settings/fee-catalog` | composite (`billing.fee_catalog`) |
| PATCH `/tenants/current/control-center-close` | `/settings/control-center-close` | composite (`accounting.period_close.policy`) |
| GET/PUT `/tenants/current/payment-method-catalog` | `/settings/payment-method-catalog` | composite (`payments.methods.available`) + provenance read |
| `/workflows` (+ `/:type/effective`, `/:type/overrides`) | `/settings/workflows` | tenant workflow overrides |
| `/documents/brand-settings` (GET/PUT/`reset`) | `/settings/brand` | brand assets (not a registry knob) |
| `/customizations/financial/effective`, `/ui-schemas`(+`:name`), `/dial-code` | `/settings/financial/effective`, `/settings/ui-schemas*`, `/settings/dial-code` | provenance-tagged *effective reads* the UI binds to (`/config/effective` is a superset of values but lacks the shape) |
| `/tenants/current/payment-gateways*` | `/settings/payment-gateways` | BYO mobile-money credentials (`payment_gateways:*` perm) |

### 3. CONSOLIDATE into `/settings/config` — RETIRE these per-section setters (FE → `PATCH /settings/config`)
Non-composite knobs the generic updater already handles (same underlying store):
| Current | Knob | Status |
|---|---|---|
| PATCH `/tenants/current/accounting-settings` | `statements.owner.attribution_basis` | already Deprecated→/config — retire |
| PATCH `/tenants/current/generation-schedules` | `statements.{renter,owner}.generation_schedule` | already Deprecated→/config — retire |
| PATCH `/tenants/current/renter-payment-policy` | `payments.collection.allow_partial_payments` / `allow_overpayments` | functionally redundant (not yet flagged) — retire |
| PATCH `/tenants/current/lease-defaults` (scalars) | `billing.payment_schedule.*`, `billing.first_payment.*` | **ABSORB (decided rev 0.6 — no facade):** `PATCH /settings/config` takes on this endpoint's sparse-object merge, fee_code↔catalog cross-validation (against `/settings/fee-catalog`), and the `Clear[]` layer-reset. Real backend work in PR 2 — the generic knob updater gains cross-field validation + the reset vocabulary. |

### 4. STAY on `/tenants/current` (identity/onboarding — NOT config)
`GET /tenants/current`; `PUT …/setup-preferences`, `…/basics`, `…/subscription` (keep `AgencyAdminOnly`), `GET …/onboarding-state`, `POST …/complete-onboarding`.

### 5. Explicitly EXCLUDED from `/settings`
- **`GET /tenants/current/renter-document-culture`** — read-only, L1-jurisdictional, **no tenant write path exists**. A resolved read, not a tenant setting → leave as a resolved read (stays, or fold into `/config/effective`); do **not** give it a `/settings` write surface.
- **`/tenants/current/lease-numbering*`** (5, already Deprecated→`/numbering/lease`) — resolve in the numbering namespace, not `/settings`.
- **`GET /tenants/current/generation-schedules`** — **DROPPED (decided rev 0.6)**: the value is already in `/settings/config/effective`; the UI reads it there, no provenance DTO kept.

## Approach

- **Hard cut, no sunset.** Admin and tenant-config endpoints are first-party (the Vue app). The PR moves routes AND updates their FE consumers in the same change — the regulatory-L1-cutover pattern (PR #1227). No `Deprecated()`/`Removed()` aliases.
- **One PR per PART** (rev 0.5 — per-slice PRs are too costly): Part A = one PR, Part B = one PR; the per-group slices are an in-PR checklist. See the implementation plan.
- **All tests green locally before push** — `make test` + `make test-integration`.
- **OpenAPI:** update `docs/api/paths/*.yaml` (+ `admin.yaml`, a new `settings.yaml`) in the same PR (the spec is hand-authored; a drift check is a separate backlog item).

### FE blast radius
Path literals are centralized in `src/services/*Api.ts` clients, so each move touches one client (+ its spec):
- `/admin/` → `tenantApi.ts` (admin), onboarding-oversight admin svc, `adminWorkflowApi.ts`, outbox/DLQ + events-catalog admin clients.
- `/settings/*` → `configApi.ts` (the unified surface — **absorbs** the retired per-section setters' callers), plus the composite clients kept as typed endpoints (`feeCatalog`, `controlCenterClose`, `paymentMethodCatalog`), `customizations*` (~12 files), workflow-overrides, brand, `paymentGatewayApi`.

Update the client's base-path constant + the OpenAPI path; components that call clients need no change. **Consolidation note:** retiring the per-section setters means their FE callers switch to `configApi.patch({key,value})` rather than a path rename — slightly more FE work, in exchange for one config write path.

## Sequencing
1. **PR 1 — Part A (admin)** first — smaller, lower FE churn.
2. **PR 2 — Part B (`/settings`)** after — larger FE footprint (the consolidation).
3. Each PR: all routes + all FE clients + OpenAPI together; hard cut; `make test` + `make test-integration` green before push.

## Out of scope
- The broader api-simplification program (verb inventory, generic query filtering, jobs/statements consolidation) — see the sibling docs under `docs/proposals/api-simplification/`.
- The spec-vs-router drift CI check (tracked separately).
- Control-plane v2 (the country rich editor) — its new endpoint already conforms to `/admin`.
