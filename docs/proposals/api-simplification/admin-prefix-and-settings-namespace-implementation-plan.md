# API namespace migration — Implementation Plan

**Companion to:** [`admin-prefix-and-settings-namespace.md`](./admin-prefix-and-settings-namespace.md) (the proposal — the *what* and *why*). This doc is the *how*. Live status: [`admin-prefix-and-settings-namespace-progress-tracker.md`](./admin-prefix-and-settings-namespace-progress-tracker.md).

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.4 | 2026-11-06 | PR-2 sub-decisions resolved: lease-defaults → **absorb** into `PATCH /settings/config` (no facade; the generic updater gains sparse-merge + fee_code↔catalog cross-validation + `Clear[]` reset); `GET generation-schedules` → **drop** (read from `/settings/config/effective`). |
| 0.3 | 2026-11-06 | **Scope trimmed to match proposal rev 0.5** (implementation-verified). Part A: removed the data-repair ops (replay/reconcile/post-pending → stay in-domain) and `/reporting/anomalies` + `/invoices/process-overdue` (→ dropped, tenant-scoped); added `/admin/workflow-definitions` → `/admin/config/workflow-definitions`. Part B: switched to the **consolidation** model (`/settings/config` unified surface + typed composites; retire redundant setters; exclude renter-document-culture). Route appendix updated. |
| 0.2 | 2026-11-06 | Granularity → 1 PR per PART; verified route appendix added. |
| 0.1 | 2026-11-05 | Initial plan. |

## Ground rules (both PRs obey these)

1. **One PR per PART.** Part A (admin) = one PR; Part B (settings) = one PR. Hard cut — the Vue app is the only consumer, so a PR that moves a route but not its FE consumer breaks the app. No aliases, no sunset.
2. **All tests pass locally before push — `make test` AND `make test-integration` green.** Push only on explicit instruction.
3. **FE moves in the same PR** — client base-path + inline literals + OpenAPI + vitest + dev smoke, together (see FE mechanics).
4. **OpenAPI in the same PR** — `docs/api/paths/*.yaml` (+ `admin.yaml`, new `settings.yaml`).
5. **No commit/PR attribution.**
6. **Route-count parity** — record gin route count before/after. Part A: the tenants/onboarding/outbox-dlq/events moves are a wash; workflow-definitions is a relocation. Part B: total drops by the retired setters + shims (note the delta).

## Routing invariants

- **`:id`/`:code`/arbitrary `tenant_id` an admin aims at any tenant → `/admin/*`, `SystemAdminOnly`.**
- **`/current/*` (JWT-scoped, caller's own tenant) → `/settings/*`** when it is *config*, else **stays** on `/tenants/current` (identity/onboarding).
- **Middleware gate, not URL, is the source of truth.** A route gated only by the `system:admin` *permission* (Casbin slug) or by plain tenant context is **not** platform-admin — it does not earn an `/admin` URL (this is why `/reporting/anomalies` + `/invoices/process-overdue` were dropped).
- **Privileged domain-repair ops** (cross-tenant, SAO, break-glass) stay in their domain namespace — the gate travels in middleware, not the prefix.

## FE mechanics (every group, both PRs)

1. Update the client's **base-path constant**.
2. `rg "api/v1/<oldpath>" frontend/maagi-ui/src` → fix inline literals.
3. For a **retired** setter (Part B consolidation): repoint its FE caller to `configApi.patch({key,value})` instead of a path rename.
4. Update the **OpenAPI** path file.
5. **vitest** for the touched client.
6. **Dev smoke** the surface (`make run-local` + the view).
7. `vue-tsc` clean on changed files.

---

## PR 1 — Part A: platform-admin endpoints → `/api/v1/admin/*`

One PR. In-PR checklist (one line per group):

- [ ] **tenants collection** → `/admin/tenants` (10, `tenant_routes.go` `systemAdminRoutes`). FE: `tenantApi.ts` admin methods.
- [ ] **tenant `:id/onboarding`** → `/admin/tenants/:id/onboarding*` (2) **+ tighten to `SystemAdminOnly`** (currently only `protected`). FE: onboarding-oversight admin svc.
- [ ] **outbox DLQ + metrics** → `/admin/outbox/dlq*` + `/admin/outbox/metrics` (4, `outbox_routes.go`; rename `dead-letter`→`dlq`). FE: outbox/DLQ admin client.
- [ ] **events catalog** → `/admin/events/catalog` (9, `events.go`). FE: events-catalog client.
- [ ] **workflow-definitions relocate** `/admin/workflow-definitions*` → `/admin/config/workflow-definitions*` (5, `workflow_routes.go` `AdminWorkflowRoutes` — platform/global state machines = platform config). FE: `adminWorkflowApi`.

**Already conformant, untouched:** `/admin/config/*`, `/admin/scheduling/cron-status`, `/admin/banks`, `/admin/config/countries/:code/first-invoice`.

### NOT in PR 1 (reviewed — do not move)
- **Data-repair ops stay in-domain (keep SAO):** `POST /outbox/replay-transactions-to-ledger`, `POST /outbox/reconcile-owner-balances`, `POST /imports/post-pending-payments`. Break-glass repair that mutates customer financial data; cross-tenant via `?tenant_id=`; no FE. (Follow-up — separate: make them tenant-admin accessible + SysAdmin `tenant_id` escalation; `docs/BACKLOG.md`.)
- **Dropped (tenant-scoped, not platform):** `GET /reporting/anomalies`, `POST /invoices/process-overdue` — caller's-JWT-tenant only, `system:admin` *permission* gated. Stay in domain (+ separate authz-review flag).
- **Stay (lifecycle):** `POST /tenants`, `/tenants/express`, `GET /tenants/templates`, `POST /tenants/register`.

See route appendix §A.

---

## PR 2 — Part B: tenant config → `/api/v1/settings/*` (with consolidation)

One PR. `/settings` = the unified config API + typed composites. In-PR checklist:

- [ ] **unified surface** `/config/*` → `/settings/config/*` (5, `config_routes.go` self group — leave `/admin/config/*` alone). FE: `configApi.ts`.
- [ ] **typed composites** → `/settings/*` (keep dedicated — `/config` rejects composites): `fee-catalog` (PUT), `control-center-close` (PATCH), `payment-method-catalog` (GET/PUT). FE: their clients.
- [ ] **effective reads** `/customizations/*` → `/settings/*` flatten (financial/effective, ui-schemas(+:name), dial-code — 4; provenance reads). FE: `customizations*` (~12 files).
- [ ] **workflows overrides** `/workflows*` → `/settings/workflows` (3). FE: workflow-overrides client.
- [ ] **brand** `/documents/brand-settings*` → `/settings/brand` (3, live path in `documents.go`). FE: brand client.
- [ ] **payment-gateways** `/tenants/current/payment-gateways*` → `/settings/payment-gateways` (4, tenant-scoped). FE: `paymentGatewayApi`.
- [ ] **CONSOLIDATE — retire these setters, FE → `PATCH /settings/config`:** `accounting-settings` (dep), `generation-schedules` PATCH (dep), `renter-payment-policy` PATCH, `lease-defaults` scalars. **lease-defaults is ABSORBED (no facade)** → `PATCH /settings/config` must gain: sparse-object merge, **fee_code↔catalog cross-validation** (validate `first_payment.fee_codes` against the `/settings/fee-catalog` composite), and the **`Clear[]`** layer-reset vocabulary. This is the main backend lift of PR 2.
- [ ] **retire shims:** `lease-numbering*` → `/numbering/lease` namespace; `GET generation-schedules` → **dropped** (UI reads `/settings/config/effective`).

**Excluded (not config):** `GET /tenants/current/renter-document-culture` — read-only, no tenant write path; leave as a resolved read. **Stay on `/tenants/current`:** identity/onboarding (`GET current`, setup-preferences, basics, subscription [AgencyAdminOnly], onboarding-state, complete-onboarding).

See route appendix §B.

---

## Verified route appendix (for review)

From a full code enumeration (2026-11-06). Abbrev: **Auth**=`RequireAuth`, **TC**=`TenantContextMiddleware`, **SAO**=`SystemAdminOnlyMiddleware`, **DA**=`DataAccessMiddleware`, **RP(x:y)**=`RequirePermission`.

### §A — Part A → `/api/v1/admin/*` (MOVING)

| Current | Target | Middleware (today) | Source |
|---|---|---|---|
| `GET /tenants` | `GET /admin/tenants` | Auth→TC→SAO | tenant_routes.go:30 |
| `GET /tenants/search` | `GET /admin/tenants/search` | Auth→TC→SAO | :31 |
| `GET /tenants/stats` | `GET /admin/tenants/stats` | Auth→TC→SAO | :32 |
| `GET /tenants/:id` | `GET /admin/tenants/:id` | Auth→TC→SAO | :34 |
| `PUT /tenants/:id` | `PUT /admin/tenants/:id` | Auth→TC→SAO | :35 |
| `DELETE /tenants/:id` | `DELETE /admin/tenants/:id` | Auth→TC→SAO | :36 |
| `PATCH /tenants/:id/feature-flags` | `PATCH /admin/tenants/:id/feature-flags` | Auth→TC→SAO | :42 |
| `PATCH /tenants/:id` | `PATCH /admin/tenants/:id` | Auth→TC→SAO | :50 |
| `GET /tenants/onboarding/active` | `GET /admin/tenants/onboarding/active` | Auth→TC→SAO | :58 |
| `GET /tenants/onboarding/metrics` | `GET /admin/tenants/onboarding/metrics` | Auth→TC→SAO | :59 |
| `GET /tenants/:id/onboarding` | `GET /admin/tenants/:id/onboarding` | Auth→TC **(+ add SAO)** | :79 |
| `POST /tenants/:id/onboarding/steps` | `POST /admin/tenants/:id/onboarding/steps` | Auth→TC **(+ add SAO)** | :80 |
| `GET /outbox/dead-letter` | `GET /admin/outbox/dlq` | Auth→TC→SAO | outbox_routes.go:31 |
| `GET /outbox/dead-letter/:id` | `GET /admin/outbox/dlq/:id` | Auth→TC→SAO | :32 |
| `PATCH /outbox/dead-letter/:id` | `PATCH /admin/outbox/dlq/:id` | Auth→TC→SAO | :33 |
| `GET /outbox/metrics` | `GET /admin/outbox/metrics` | Auth→TC→SAO | :37 |
| `GET /events/catalog/types` | `GET /admin/events/catalog/types` | Auth→TC→SAO | events.go:107 |
| `GET /events/catalog/types/:eventType` | `GET /admin/events/catalog/types/:eventType` | Auth→TC→SAO | :108 |
| `GET /events/catalog/categories` | `GET /admin/events/catalog/categories` | Auth→TC→SAO | :109 |
| `GET /events/catalog/categories/:category/types` | `GET /admin/events/catalog/categories/:category/types` | Auth→TC→SAO | :110 |
| `GET /events/catalog/streams` | `GET /admin/events/catalog/streams` | Auth→TC→SAO | :113 |
| `GET /events/catalog/streams/:streamName` | `GET /admin/events/catalog/streams/:streamName` | Auth→TC→SAO | :114 |
| `GET /events/catalog/stats` | `GET /admin/events/catalog/stats` | Auth→TC→SAO | :117 |
| `GET /events/catalog/health` | `GET /admin/events/catalog/health` | Auth→TC→SAO | :118 |
| `GET /events/catalog/search` | `GET /admin/events/catalog/search` | Auth→TC→SAO | :121 |
| `GET /admin/workflow-definitions` | `GET /admin/config/workflow-definitions` | Auth→TC→SAO | workflow_routes.go:31 |
| `GET /admin/workflow-definitions/:id` | `GET /admin/config/workflow-definitions/:id` | Auth→TC→SAO | :32 |
| `POST /admin/workflow-definitions` | `POST /admin/config/workflow-definitions` | Auth→TC→SAO | :33 |
| `PUT /admin/workflow-definitions/:id` | `PUT /admin/config/workflow-definitions/:id` | Auth→TC→SAO | :34 |
| `DELETE /admin/workflow-definitions/:id` | `DELETE /admin/config/workflow-definitions/:id` | Auth→TC→SAO | :35 |

### §A′ — Part A: NOT moving (stay in-domain / dropped)

| Route | Decision | Middleware | Source |
|---|---|---|---|
| `POST /outbox/replay-transactions-to-ledger` | stay in-domain (SAO) | Auth→TC→SAO | financial_routes.go:875 |
| `POST /outbox/reconcile-owner-balances` | stay in-domain (SAO) | Auth→TC→SAO | :876 |
| `POST /imports/post-pending-payments` | stay in-domain (SAO) | Auth→TC→SAO (`?tenant_id=`) | import.go:914 |
| `GET /reporting/anomalies` | dropped (tenant-scoped) | Auth→TC→DA→RP(system:admin) | reporting_routes.go:205 |
| `POST /invoices/process-overdue` | dropped (tenant-scoped) | Auth→TC→DA→RP(system:admin) | financial_routes.go:132 |

### §B — Part B → `/api/v1/settings/*`

**Unified surface + typed composites + reads (MOVE):**

| Current | Target | Middleware | Source |
|---|---|---|---|
| `GET /config/schema` | `GET /settings/config/schema` | Auth→TC | config_routes.go:46 |
| `GET /config/effective` | `GET /settings/config/effective` | Auth→TC | :47 |
| `PATCH /config` | `PATCH /settings/config` | Auth→TC | :52 |
| `GET /config/history` | `GET /settings/config/history` | Auth→TC | :59 |
| `POST /config/rollback` | `POST /settings/config/rollback` | Auth→TC | :60 |
| `PUT /tenants/current/lease-defaults/fee-catalog` | `PUT /settings/fee-catalog` | Auth→TC | tenant_routes.go:144 |
| `PATCH /tenants/current/control-center-close` | `PATCH /settings/control-center-close` | Auth→TC | :143 |
| `GET /tenants/current/payment-method-catalog` | `GET /settings/payment-method-catalog` | Auth→TC | :157 |
| `PUT /tenants/current/payment-method-catalog` | `PUT /settings/payment-method-catalog` | Auth→TC | :158 |
| `GET /customizations/financial/effective` | `GET /settings/financial/effective` | Auth→TC | customizations_routes.go:46 |
| `GET /customizations/ui-schemas` | `GET /settings/ui-schemas` | Auth→TC | :56 |
| `GET /customizations/ui-schemas/:name` | `GET /settings/ui-schemas/:name` | Auth→TC | :57 |
| `GET /customizations/dial-code` | `GET /settings/dial-code` | Auth→TC | :65 |
| `GET /workflows` | `GET /settings/workflows` | Auth→TC | workflow_routes.go:17 |
| `GET /workflows/:workflowType/effective` | `GET /settings/workflows/:workflowType/effective` | Auth→TC | :18 |
| `PUT /workflows/:workflowType/overrides` | `PUT /settings/workflows/:workflowType/overrides` | Auth→TC | :19 |
| `GET /documents/brand-settings` | `GET /settings/brand` | Auth→TC→DA | documents.go:699 |
| `PUT /documents/brand-settings` | `PUT /settings/brand` | Auth→TC→DA | :700 |
| `POST /documents/brand-settings/reset` | `POST /settings/brand/reset` | Auth→TC→DA | :701 |
| `GET /tenants/current/payment-gateways/available` | `GET /settings/payment-gateways/available` | Auth→TC→DA→RP(payment_gateways:read) | financial_routes.go:95 |
| `GET /tenants/current/payment-gateways` | `GET /settings/payment-gateways` | Auth→TC→DA→RP(payment_gateways:read) | :98 |
| `PUT /tenants/current/payment-gateways/:provider` | `PUT /settings/payment-gateways/:provider` | Auth→TC→DA→RP(payment_gateways:manage) | :99 |
| `PATCH /tenants/current/payment-gateways/:provider` | `PATCH /settings/payment-gateways/:provider` | Auth→TC→DA→RP(payment_gateways:manage) | :100 |

**CONSOLIDATE into `PATCH /settings/config` (RETIRE — FE repoints to the generic knob write):**

| Current | Knob | Source |
|---|---|---|
| `PATCH /tenants/current/accounting-settings` | `statements.owner.attribution_basis` | tenant_routes.go:135 |
| `PATCH /tenants/current/generation-schedules` | `statements.{renter,owner}.generation_schedule` | :148 |
| `PATCH /tenants/current/renter-payment-policy` | `payments.collection.allow_partial_payments`/`allow_overpayments` | :139 |
| `PATCH /tenants/current/lease-defaults` (scalars) | `billing.payment_schedule.*`, `billing.first_payment.*` | :138 — **absorbed** (`/config` gains sparse-merge + fee_code validation + `Clear[]`) |

**RETIRE to other namespaces / reads:**

| Current | Resolve to | Source |
|---|---|---|
| `GET/PUT/… /tenants/current/lease-numbering*` (5) | `/numbering/lease` | tenant_routes.go:112-116 |
| `GET /tenants/current/generation-schedules` | **dropped** — UI reads `/settings/config/effective` | :147 |

### §C — Excluded / stays

- **`GET /tenants/current/renter-document-culture`** (:164) — not a tenant setting (read-only, L1-jurisdictional, no tenant write). Leave as a resolved read.
- **Stay on `/tenants/current`:** `GET current`, `setup-preferences`, `basics`, `subscription` (Auth→TC→**AgencyAdminOnly**), `onboarding-state`, `complete-onboarding`.
- **Already-conformant admin:** `/admin/config/*`, `/admin/banks`, `/admin/scheduling/*` (and workflow-definitions after it relocates under `/admin/config`).

---

## Global acceptance

- Every moved group: new path serves, old path 404s (hard cut), FE view works against the new path in dev.
- `/admin/*` = platform surfaces only; `/settings/*` = tenant config only; `/tenants/current/*` = only identity/onboarding left.
- One tenant-config write path: retired setters' FE callers use `PATCH /settings/config`; no orphaned literals (`rg "api/v1/(tenants/current|customizations|outbox/dead-letter|documents/brand-settings)" frontend/maagi-ui/src` empty for moved surfaces).
- `make test` + `make test-integration` green locally before each push.

## Open decisions

1. **Ungated `POST /tenants` / `/tenants/express`** — any authed user can create a tenant. Separate authz review; unchanged here.

## Resolved

- **lease-defaults consolidation (rev 0.4): ABSORB** — `PATCH /settings/config` takes on the sparse-merge + fee_code↔catalog cross-validation + `Clear[]` reset; no thin facade. (Main backend lift of PR 2.)
- **`GET generation-schedules` (rev 0.4): DROP** — UI reads `/settings/config/effective`; no provenance DTO.
- Data-repair ops (replay/reconcile/post-pending): **stay in-domain**; future tenant-admin + SysAdmin-escalation authz is a separate backlog item.
- `/reporting/anomalies` + `/invoices/process-overdue`: **dropped** from the migration (tenant-scoped; `system:admin`-permission gate flagged for a separate authz review).
- `/admin/workflow-definitions` → `/admin/config/workflow-definitions`: **confirmed**.
- Part B: **consolidation adopted** (unified `/settings/config` + typed composites; retire redundant setters).

## Out of scope

The broader api-simplification program, the spec-vs-router drift CI check, and control-plane v2 (its endpoint already conforms to `/admin`).
