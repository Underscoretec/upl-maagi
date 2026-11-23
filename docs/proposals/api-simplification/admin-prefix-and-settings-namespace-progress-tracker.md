# API namespace migration — Progress Tracker

**Companion to:** [`admin-prefix-and-settings-namespace.md`](./admin-prefix-and-settings-namespace.md) (proposal) and [`admin-prefix-and-settings-namespace-implementation-plan.md`](./admin-prefix-and-settings-namespace-implementation-plan.md) (plan). Living status board.

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.4 | 2026-11-06 | PR-2 sub-decisions resolved: lease-defaults → **absorb** (no facade); `GET generation-schedules` → **drop**. |
| 0.3 | 2026-11-06 | Scope trimmed (proposal rev 0.5): Part A drops the data-repair ops + anomalies/process-overdue, adds workflow-definitions relocation; Part B switched to the consolidation model. Route counts + checklists updated. |
| 0.2 | 2026-11-06 | Restructured to 2 PRs (Part A, Part B). |
| 0.1 | 2026-11-05 | Tracker created. |

## Legend

- **Status:** `NOT STARTED` · `IN PROGRESS` · `IN REVIEW` (PR open) · `MERGED` · `BLOCKED`
- A PR is done only when **BE + FE + API all ✅ and `make test` + `make test-integration` are green locally**.

## PR-level status

| PR | Scope | Groups | Routes | BE | FE | API | Local unit+integ | PR | Status |
|----|-------|:------:|:------:|:--:|:--:|:---:|:----------------:|----|--------|
| **1** | Part A — platform-admin → `/api/v1/admin/*` | 5 | 30 (25 to `/admin` + 5 relocated within `/admin`) | ✅ | ✅ | ✅ | unit ✅ / integ ✅ / FE smoke ✅ | **#1260** | IN REVIEW |
| **2** | Part B — tenant config → `/api/v1/settings/*` (**Option 2: move as typed endpoints; absorb deferred**) | 7 route groups | ~26 relocated to `/settings/*` (typed, behaviour-preserved) | ✅ | ✅ | ✅ | unit running / integ pending | — | IN PROGRESS (branch `feat/api-namespace-part-b`) |

## PR 1 — Part A checklist (one PR)

| Group | Routes | → target | FE client | Done |
|---|:--:|---|---|:--:|
| tenants collection | 10 | `/admin/tenants` | `tenantService.ts` + `tenantApiService.ts` (both) | ✅ BE+FE+API |
| tenant `:id/onboarding` (+ tighten SAO) | 2 | `/admin/tenants/:id/onboarding*` | (no FE caller) | ✅ BE+API |
| outbox DLQ + metrics (dlq rename) | 4 | `/admin/outbox/*` | (no FE caller) | ✅ BE+API |
| events catalog | 9 | `/admin/events/catalog` | (no FE caller) | ✅ BE+API |
| workflow-definitions relocate | 5 | `/admin/config/workflow-definitions*` | `adminWorkflowApi.ts` | ✅ BE+FE+API |

**Impl notes (branch `feat/api-namespace-part-a`):** BE = 4 route files; FE = `tenantService.ts`, `tenantApiService.ts`, `TenantManagementView.vue`, `adminWorkflowApi.ts`, `systemStatsService.ts` (stats + onboarding/metrics); OpenAPI = `admin.yaml`/`tenants.yaml`/`outbox.yaml`/`events-catalog.yaml` renamed + root `openapi.yaml` keys/refs (bundles clean). **Left as pre-existing FE drift** (dead calls, no backend route): `/tenants/:id/{invitations,metrics,upgrade,subscription,settings,export,notification,reset-password,health,analytics}`. **FE runtime smoke of the admin tenant UI still pending** (hard cut).

**NOT in PR 1:** data-repair ops (replay/reconcile/post-pending) stay in-domain; `/reporting/anomalies` + `/invoices/process-overdue` dropped (tenant-scoped). See the deferred-authz backlog row.

## PR 2 — Part B checklist (one PR)

**Approach: Option 2 (user) — move all tenant config to `/settings/*` as typed endpoints (behaviour-preserving); defer folding the scalar setters into the generic `PATCH /settings/config` (the "absorb") to a backlog follow-up.**

| Group | Routes | → target | FE | Done |
|---|:--:|---|---|:--:|
| unified config surface (+ first-invoice/renewal simulators) | 7 | `/settings/config/*` | `configApi.ts` | ✅ BE+FE+API |
| typed composites | 4 | `/settings/{fee-catalog,control-center-close,payment-method-catalog}` | leaseDefaults/paymentMethodCatalog clients | ✅ BE+FE+API |
| effective reads (customizations flattened) | 4 | `/settings/{financial/effective,ui-schemas*,dial-code}` | `customizationsApi.ts` | ✅ BE+FE+API |
| workflows overrides | 3 | `/settings/workflows` | `workflowConfigApi.ts` | ✅ BE+FE+API |
| brand (live `/documents/brand-settings`) | 3 | `/settings/brand` | `brandSettingsApi.ts` | ✅ BE+FE+API |
| payment-gateways | 4 | `/settings/payment-gateways` | `paymentGatewayApi.ts` | ✅ BE+FE+API |
| scalar setters **moved as typed endpoints** (NOT retired — Option 2) | 4 | `/settings/{accounting-settings,lease-defaults,renter-payment-policy,generation-schedules}` | accountingSettings/leaseDefaults/renterPaymentPolicy/generationSchedule clients | ✅ BE+FE+API |

**Excluded:** `renter-document-culture` moved to `/settings/renter-document-culture` as a read (the "not a setting" exclusion only applied to the absorb model; under Option 2 it relocates cleanly). **Stay on `/tenants/current`:** identity/onboarding + the `lease-numbering*` deprecated shims (already pointing at `/numbering/lease`, a separate track). **Deferred to backlog:** the absorb — fold the scalar setters into `PATCH /settings/config` + add lease-defaults sparse-merge / fee_code↔catalog validation / `Clear[]` to the generic path.

**Impl notes (branch `feat/api-namespace-part-b`):** BE = config_routes.go, customizations_routes.go, workflow_routes.go, tenant_routes.go (`/settings` group), documents.go (brand), financial_routes.go (payment-gateways + 2 simulators), first_invoice/renewal_preview_routes.go. FE = 11 `*Api.ts` clients + 5 vitest specs updated (admin config spec untouched). OpenAPI = config/customizations/workflows/documents/tenants path files + root (bundles clean). FE vitest ✅ (49/49 on affected specs).

> After each PR: no orphaned literals — `rg "api/v1/(tenants/current|customizations|outbox/dead-letter|documents/brand-settings)" frontend/maagi-ui/src` → empty for moved surfaces.

## Decisions log

| Date | Decision | Status |
|---|---|---|
| 2026-11-02 | `dead-letter` → `dlq`; drop `customizations` namespace; `/tenants/current` identity stays | Agreed (rev 0.2) |
| 2026-11-02 | `/tenants/:id/onboarding*` → `/admin` + tighten SAO | Agreed (rev 0.3) |
| 2026-11-06 | 1 PR per PART | Agreed (user) |
| 2026-11-06 | Data-repair ops (replay/reconcile/post-pending) **stay in-domain**; tenant-admin + SysAdmin-escalation authz is a separate backlog item | Agreed (user) |
| 2026-11-06 | `/reporting/anomalies` + `/invoices/process-overdue` **dropped** (tenant-scoped) | Agreed (user) |
| 2026-11-06 | Part B **consolidation** adopted (`/settings/config` + typed composites; retire redundant setters) | Agreed (user) |
| 2026-11-06 | `/admin/workflow-definitions` → `/admin/config/workflow-definitions` | Agreed (user) |
| 2026-11-06 | lease-defaults consolidation → **ABSORB** into `PATCH /settings/config` (no facade; `/config` gains sparse-merge + fee_code↔catalog validation + `Clear[]`) | Agreed (user) |
| 2026-11-06 | `GET generation-schedules` → **DROP** (UI reads `/settings/config/effective`) | Agreed (user) |
| — | Ungated `POST /tenants` / `/tenants/express` authz | **OPEN** (separate review) |

## Notes / blockers

- Hard cut: no deprecation aliases — each PR's FE lands in the same PR or the app breaks.
- Route-count: Part A is a wash + a relocation; Part B drops by the retired setters (4) + shims (2).
- Proposal + plan + tracker are on `main` once this review branch merges; execution PRs branch fresh off `main`.
