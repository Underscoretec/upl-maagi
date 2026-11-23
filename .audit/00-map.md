# MAAGI audit — Phase 0: repository map and audit plan

Date: 2026-11-18 · Commit audited: `4a1761f32` (main, clean tree) · Outputs live in `.audit/` (excluded via `.git/info/exclude`).

Status markers used below: **[verified]** = I read the code/ran the check myself; **[inventory]** = from the route/frontend inventory sub-agents, spot-checked where noted; **[lead]** = suspicion to confirm in a later phase (not yet a finding).

---

## 1. Environment constraints (affects what can be *run*)

| Item | State | Consequence |
|---|---|---|
| Go toolchain | **not installed** (`go.mod`: go 1.27, toolchain go1.27.3) | Can't `go test`, `go build`, `govulncheck`, `golangci-lint` locally. Can run them inside a `golang:1.27` container with the repo mounted read-only. |
| Container runtime | **docker** (podman not installed; Makefile/CLAUDE.md assume podman) | `make dev-services` path may need adapting. |
| Running containers | **Another project's stack** (`scribe-be-*`): Postgres 18 on :5432, Valkey on :6379, SeaweedFS on :8080, Mailpit on :1025/:8025 | MAAGI's `docker-compose.dev.yml` hard-codes host ports 5432, 6379, 4222, 3900-3903 and the API defaults to :8080 → **port collisions**. I must not stop/remove these containers. |
| MAAGI dev stack | **not running**; no `.env.local` | Phase 3 Playwright and Phase 4 flow runs need a decision (see §10). |
| Frontend deps | `frontend/maagi-ui/node_modules` absent | `npm ci` would create files inside the repo (gitignored, but outside `.audit/`). `npm audit --package-lock-only` works without it. |
| Secret scanners | gitleaks / trufflehog not installed | Can run via container with read-only mount, or fall back to `git log -S` / `git grep` patterns. |

---

## 2. Backend architecture (as built, not as documented)

- **Entrypoint**: `cmd/api/main.go` → `init_modules.go` (module registry) → `register_routes.go` (route wiring) → `bootstrap/server.go`. Per-module wiring lives in `cmd/api/bootstrap/modules/*.go` (≈23k LOC of wiring/adapters).
- **DB pools** [verified] (`cmd/api/bootstrap/application.go:28-44`):
  - `PilotPgxPool` — app login role, RLS-fenced. Tenant work goes through `database.RunInTenantTx` / `InTenantTx` / per-request `PgxUoW`, which run `SET LOCAL ROLE <executionRole>` + `set_config('app.current_tenant_id'|'app.current_user_role', …, true)` (`internal/shared/infrastructure/database/pgx_unit_of_work.go:32-50`). Tx-local → no GUC leak across pooled connections *for this path*.
  - `SuperPgxPool` — migration/superuser credentials, **never SET ROLE → bypasses RLS**. Used by auth repos (login, sessions, passkeys, OTP, magic links), audit, outbox store, health telemetry (`register_routes.go:450-475`, `application.go:150`).
  - `executionRole` empty ⇒ `SET LOCAL ROLE` skipped (dev). Whether RLS holds then depends on the login role's ownership/BYPASSRLS and on FORCE RLS.
- **Tenant context**: `auth/interfaces/http/middleware/auth_middleware.go:70-152` (`RequireAuth`) puts `tenant_id` (from JWT) and `role = claims.Roles[0]` on the context; `shared/presentation/middleware/tenant_context.go:42` builds the lazy `PgxUoW`, checks tenant status, commits on <500.
- **Two auth middlewares** [verified]:
  - **A** `auth/interfaces/http/middleware.AuthMiddleware` (RequireAuth + `RequirePermission` → legacy `CanAccessResource`, or Casbin when `AUTHZ_CASBIN_ENFORCE_ENABLED` (default **on**) and the enforcer loaded).
  - **B** legacy `shared/presentation/middleware.AuthMiddleware()` (`auth.go:18`): JWT signature/expiry only, no session lookup, `role` from `claims["role"]`, logs full claims, and `getJWTSecret()` **falls back to a hard-coded secret when `SERVER_ENV` and `APP_ENV` are both empty** (`auth.go:160-176`). Used by owner, owner portal, agreements, property, tax, renter portal, renter move, search, OCR.
- **Authorization engines**: hand-rolled `UnifiedAuthorizationService` + Casbin (`internal/shared/authz`, model in `model.conf`, shadow + enforce flags in `shadow_config.go`). Role definitions come from **three sources**: `configs/roles/*.yaml` (starter/professional/enterprise, 15 role slugs in professional), DB catalog `config.role_template_*`, and `internal/infrastructure/seed/role_catalog.go`.
- **Background work**: NATS JetStream (event bus) + transactional outbox/inbox; **River** jobs (14 kinds: recurring_invoice_sweep, invoice_schedule_reconcile, financial_payment_reconciliation, financial_payment_promise_evaluation, financial_recurring_expense_generation, rental_proforma_expiry_sweep, tax_installment_due, tasks_reminder_sweep, storage_usage_reconcile, messaging_publish_scheduled, messaging_expire_announcements, scheduling_dispatch, scheduling_execute, river_schema_probe); **Temporal** workflows (heartbeat, lease ActivationWorkflow, rental PaymentCycleWorkflow, owner StatementWorkflow — `cmd/api/bootstrap/modules/temporal.go:137-247`).
- **gRPC**: `internal/grpc` (~93k LOC incl. generated). `configs/features/feature_flags.json` ships `grpc_server_enabled: true`, `grpc_traffic_percent: 100`, `use_grpc_notify: true`; server started in-process (`cmd/api/main.go:269-273`) on :9090. Exposes auth, financial, owner payout/statement, rental, property, listing, notification services.

### 2.1 Modules

| Module | Go files / tests | LOC (non-test) | Route registration | Auth | Route-level permission gates [inventory] |
|---|---|---|---|---|---|
| financial | 380 / 231 | 116k | `financial/presentation/routes/financial_routes.go:83` + 8 sibling route files; wired in `bootstrap/modules/financial_routes.go:464-746` | A; **public**: payment links, `POST /payments/webhooks/:provider` | ~158/181 gated; ungated: `/renters/me/*`, `/owners/me/financial/advances`, `POST /recurring-schedules/generate-and-schedule`, numbering GET/preview |
| rental | 211 / 115 | 74k | `rental_routes.go:77,89`, `renter_portal_routes.go:16`, `renter_move_routes.go:20`, `move_event_routes.go:20`, `move_settlement_routes.go:21`, `bootstrap/modules/rental.go:859` | A (main/moves/settlements), **B** (renter portal, renter move), public invitations | 9/111 on main routes — **lease transitions, payments, prospects largely auth-only** |
| owner | 137 / 43 | 46k | `owner_routes.go:108`, `owner_portal_routes.go:28`, `agreement_routes.go:27` | **B** everywhere | 7 gates in owner_routes; **portal + agreements: none** |
| user | 92 / 38 | 34k | `bootstrap/modules/user.go:312,374,542,578,596` | A; public invitation validate/accept | 6; **`PATCH /users/:id`, `PUT /users/:id/password`, invitations create/bulk/patch: auth-only** |
| maintenance | 51 / 9 | 34k | `maintenance_routes.go:126` (Startup), `renter_maintenance_routes.go:20` | A | **0 of 97** [verified 92/0 in main file] |
| import | 85 / 38 | 31k | `bootstrap/modules/import.go:870,917` (Startup) | A | group gate `tenant:bulk_import` |
| tax | 54 / 18 | 22k | `tax_routes.go:86,248` (Startup) | **B** + group gate `tax:view` | **writes have no `tax:manage` gate** |
| property | 48 / 22 | 19k | `property_routes.go:53` | **B** + DataAccessMiddleware | 1 (status); **create/update/delete auth-only** [verified] |
| documents | 71 / 24 | 18k | `bootstrap/modules/documents.go:729,771` | A | **0 of 33** (templates CRUD/publish, `/:id/pay`) |
| tenant | 61 / 42 | 17k | `tenant_routes.go:17,27,77,152`, `config_routes.go:47,80`, `customizations_routes.go:34` | A; public `POST /tenants/register` | `/admin/*` SystemAdminOnly; **`/settings/*` writes (fee catalog, payment-method catalog, lease defaults) auth-only** |
| auth | 65 / 24 | 16k | `auth/interfaces/http/routes.go:13-91` | 22 public auth routes | n/a |
| reporting | 55 / 31 | 16k | `reporting_routes.go:129` (Startup) | A + DA | 8 of 29 |
| messaging | 37 / 12 | 12k | `messaging/interfaces/http/routes.go:35` | A | **0 of 33** |
| notifications | 27 / 7 | 9.5k | `notification_routes.go:31,35,125,173` | A; public webhooks (stubs, no signature) | 4 |
| files | 30 / 13 | 8.9k | `file_routes.go:16,51,61,73` | A; QT on `/files/:id/inline`; **public `/public/files/*filepath`** | 0 |
| sales | 32 / 5 | 8.4k | `sales_routes.go:34` | A | **0 of 28** |
| health | 27 / 5 | 8.3k | `register_routes.go:231-271`, `health_routes.go:69,74` | none on `/health*`, **`/metrics` public** [verified] | platform/tenant-health SystemAdminOnly; `/api/v1/health/outbox|inbox` auth-only |
| search | 13 / 10 | 4.7k | `search_routes.go:16,82,94` | **B**; public `/public/search/*` | 0 |
| realtime | 8 / 8 | 3.1k | `realtime_routes.go` | `/ws` token in query, handler-validated; SSE query-token | 0 |
| audit | 11 / 1 | 2.8k | middleware only | — | — |
| tasks | 18 / 3 | 2.2k | `tasks/interfaces/http/routes.go:28` (Startup) | A | 4/4 |
| engagement | 10 / 5 | 1.7k | `engagement_routes.go:32` | A | **0 of 9** |
| shared: scheduling | — | — | `schedule_routes.go:47-84` | A | **auth-only incl. `run-now`, `run-due`**; gated variant `RegisterWithPermissions` unused |
| shared: statements, outbox, workflows, events catalog, OCR, entitlements | — | — | see inventory | A (OCR: **B**) | statements gated; outbox/events SystemAdminOnly; **`PUT /settings/workflows/:type/overrides` and OCR ungated** |

"Auth-only at route level" ≠ unprotected: several handlers do role-routed or persona checks internally. Phase 1 confirms per handler.

### 2.2 Public / unauthenticated surface [inventory, partially verified]
`/health`, `/health/db`, `/health/ready`, **`/metrics`**; 22 auth routes (login, register, refresh, OTP, magic link, passkey, password reset, `wizard-status/:correlation_id` + `/stream`); `POST /api/v1/tenants/register`; `/api/v1/invitations/{validate,accept}`; deprecated `/api/v1/rental/invitations/:token/*`; `/api/v1/public/payment-links/*` (60/min IP limit); `POST /api/v1/payments/webhooks/:provider` (single endpoint for all providers; signature check in `payment_service_webhook.go` ~:105 *after* tenant lookup by reference); `/api/v1/notifications/webhooks/*` (stubs, return 200); `/api/v1/public/files/*filepath`; `/api/v1/public/search/*`; `/api/v1/realtime/ws`; mobile-money mock checkout pages when `MOMO_MOCK_PROVIDERS` set (`momo_mock_checkout.go:111-143`); swagger/test routes when `Server.Env != "production"`.

### 2.3 Dead / parallel route code (not wired today) [inventory]
`user/presentation/routes/user_routes.go` (uses `TenantMiddleware("test-jwt-secret")`), `shared/presentation/middleware/route_config.go`, `owner/interfaces/http/routes.go`, `documents/interfaces/http/routes.go`, `user/interfaces/http/routes/role_routes.go`, `files/presentation/routes/file_serving_routes.go`, `property/presentation/routes/property_file_routes.go`, `rental/api/handlers/document_handler.go`, several health/event-catalog/performance handlers.

---

## 3. Database

- **Migrations** [verified]: Goose, embedded `migrations/*.sql` (non-recursive). One **1.16 MB baseline** `20261103201816_baseline_schema.sql` (31.5k lines, applied as `migration_role`) + 15 post-baseline migrations (CIV fee catalog, commission rules, proformas, PI-SPI credentials, payment links). `archive/` holds 543 pre-baseline files. `manual/20260520000001_revoke_app_user_ledger_writes.sql` (REVOKE ledger writes from `app_user`) is **not embedded and must be applied by hand** — unknown whether it was applied anywhere.
- **Schemas (23)**: app, audit, config, documents, engagement, financial, health, identity, import, jobs, maintenance, messaging, notifications, ocr, owner, property, rental, reporting, sales, storage, task, tax, tenant.
- **DB roles**: `migration_role` (BYPASSRLS, owns SECURITY DEFINER fns), `app_user`, `app_readonly`, `maagi_app`.
- **RLS coverage** (static parse of baseline + later migrations) [verified]: 233 tables, 185 with `tenant_id`; 171 RLS-enabled, 167 FORCE.
  - tenant_id tables **without RLS**: `messaging.event_inbox`, `messaging.event_outbox`, `reporting.report_executions` (+ audit partitions, which inherit).
  - **RLS enabled but not FORCE**: `financial.historical_commission_rates`, `financial.payment_batch_rows`, `financial.payment_batches`, `owner.renter_payment_status`.
  - Policies not keyed on `app.current_tenant()`: `identity.user_roles` and `identity.role_permissions` → `USING (true)`; `tenant.organizations` INSERT `WITH CHECK (tenant_id = id)`; **six `platform_admin_*` policies keyed on `app.current_user_role() = 'Platform Administrator'`** (SELECT on `identity.users`, `identity.roles`, `audit.audit_events`, `tenant.organizations`; UPDATE/DELETE on `tenant.organizations`). The GUC value is the JWT's first role *name/slug* string.
- **36 SECURITY DEFINER functions** (cross-tenant reads by design), including by-ID lookups callable by the app role: `tax.get_tax_account_by_id`, `tax.list_property_tax_accounts_by_ids`, `messaging.get_tenant_schedule_by_id`, `identity.lookup_role_with_permissions`, `financial.lookup_payment_tenant_by_reference`, `identity.find_user_memberships_by_email`.

---

## 4. Events

- **Three separate stream/event definitions** [verified]: `configs/events/event_streams.json` (18 streams, 244 subjects, 237 `event_types`), `internal/shared/infrastructure/events/event_type_registrar.go`, and hard-coded `nats_event_bus_streams.go`.
- All streams: `retention=interest`, `max_age` 24 h (rental/sales 48 h), `duplicate_window` 120 s, `replicas: 1`.
- 91 `Subscribe(...)` call sites. Subscribed literals **not bound to any stream**: `property.status_changed`, `property.ownership_transferred` (`rental/infrastructure/events/rental_event_handlers.go:238,245`), while streams/registrar carry the hyphenated `property.status-changed` / `property.ownership-transferred` → rental's property handlers likely never fire [lead, Phase 1 rental/property].
- Outbox: `messaging.event_outbox` on SuperPgxPool (no RLS); inbox on PilotPgxPool via `RunInSystemTx`, 7-day retention cleanup.
- Event handlers registered in `register_routes.go:529-614` (user, messaging, tax, auth, rental, financial, sales, tenant-status cache).

---

## 5. Frontend (`frontend/maagi-ui`) [inventory]

- **Router**: single file `src/router/index.ts` (3348 lines, ~289 records). Global `beforeEach` (`:3317-3336`) does init + tenant guard only; access control is per-route `beforeEnter`. ~200 routes guard on `requireAuth` only; `requiresPermission`/`requiresRole`/`requiresAdmin` meta are **decorative** (`enhancedRouteGuard` imported, never registered). All `/system/*` (users, roles, security-center, config, access-audit) reachable by any logged-in user at the router level.
- **Profiles**: 7 (`src/types/roles.ts:15-23`), lowercase values, uppercased at runtime (`stores/auth.ts:141-200`). Sidebar `shared/components/NewFinalSidebar.vue` has **no vendor branch**; landing route `vendor-messages` does not exist; `tenant-suspended` route missing.
- **Permission plumbing**: `useRolePermissions.ts`, `useUserContext.ts`, `components/adaptive/{PermissionGuard,RoleAwareComponent,AdaptiveNavigation,SmartRoleWrapper}.vue` (duplicates in `components/navigation/` and `components/dashboard/`). `authApi.hasPermission` (`services/authApi.ts:784-855`) returns **true for any ADMIN_DASHBOARD or AGENCY_DASHBOARD profile**. Role data cached in localStorage; `uiProfile` read from client-decoded JWT after tenant switch; `loadUserPermissions()` is a stub.
- **API client**: `services/apiClient.ts:425` axios, `withCredentials: true`; access + refresh tokens in **localStorage**; refresh posts `refresh_token` in body; hard-coded `/login` redirect (breaks `/v2/`).
- **i18n**: `src/i18n/enhancedI18n.ts`; 74 namespaces in `src/locales/enhanced/{en,fr}` + root `en.json`/`fr.json`. Key sets differ in 8 namespaces (largest: actions 184 en-only, navigation 171 en-only, tenant 142 fr-only, renter 112 en-only); root en has 146 keys fr lacks. Second i18n instance in `plugins/i18n.ts` (page titles) not synced on locale switch.
- **Formatting**: `utils/date.ts`, `utils/currency.ts` exist and are widely used, but ~83 `Intl.NumberFormat`, 89 `toFixed(`, 47 `toLocaleString(`, 47 `/ 100` bypass sites.
- **E2E**: `playwright.config.ts` (base `localhost:5173`, Vite proxies `/api` → `localhost:8080`); 111 specs + 8 `*.live.ts`; `tests/e2e/auth.setup.ts` logs in `*@test.maagi.com` users with `Test<Role>123!` (fixtures `tests/fixtures/users.ts`), which **do not match** the seeded `*@maagi-demo.com` / `password123` users in CLAUDE.md; on failure writes mock state for `localhost:5174` with keys the app never reads. No CI workflow runs Playwright.
- **maagi-ui-final**: built and deployed (`docker/frontend-final`, `docker-compose.production-app.yml:118-131`, nginx `configs/deployment/nginx.conf:141-197`, Traefik `routing.yml:42-51`) at `/v2/`.

---

## 6. CI/CD (`.github/workflows/`)

| Workflow | Trigger | Notes |
|---|---|---|
| `ci-pr.yml` | PR → main (frontend paths only) | frontend build only — **no Go build/test/lint on PRs** [lead] |
| `integration-tests.yml` | push, PR, dispatch | Go integration tests (contents to check) |
| `api-guard.yml` | PR (docs/api) | OpenAPI lint |
| `security-scan.yml` | PR | Trivy via `aquasecurity/trivy-action@master` (**unpinned @master**) |
| `build-production-images.yml` | push main (code paths), call, dispatch | backend, frontend, frontend-final images |
| `build-image.yml` / `build-multiarch.yml` / `build-ocr-image.yml` | call / dispatch / push | default runner `self-hosted` |
| `deploy-vps-self-hosted.yml` | **push to main** + dispatch | staging (rpi5-01), self-hosted runner, Tailscale |
| `deploy-production-hetzner.yml` | dispatch | production; default `image_tag: latest-amd64` (mutable tag) |

No `pull_request_target`. Actions pinned to major tags, not SHAs.

---

## 7. Configuration

`configs/app/{development,production,production-go-1.25,staging-go-1.25}.yaml`; feature flags `configs/features/feature_flags.json`; events `configs/events/`; roles `configs/roles/`; deployment `configs/deployment/` (nginx, traefik, systemd, `env.template`); `.env*.example` at repo root; Vault and Garage under `docker/`.

---

## 8. Leads carried into later phases (not findings yet)

| # | Lead | Phase |
|---|---|---|
| L1 | `platform_admin_*` RLS policies trust `app.current_user_role()` = JWT role string `'Platform Administrator'`. If an agency can create/assign a role with that name/slug, or a token carries it, cross-tenant read of users/roles/audit and UPDATE/DELETE of `tenant.organizations`. | 1 (auth/user), 2 |
| L2 | Hard-coded JWT secret fallback in legacy middleware B when `SERVER_ENV`/`APP_ENV` unset; B also skips session revocation and logs full claims. Does the main auth service use the same secret source? | 1, 2 |
| L3 | Engine-wide `r.Use(authMiddleware.CORS())` (`auth/interfaces/http/routes.go:11`, `rental_routes.go:73`) reflects any Origin with `Allow-Credentials: true`, overriding the allowlist. Impact depends on cookie use (tokens are in localStorage; check refresh/cookie flows and SSE). | 2 |
| L4 | Large auth-only surfaces (maintenance, documents, messaging, sales, engagement, property CRUD, owner portal/agreements, tax writes, settings writes, scheduling run-now, `PATCH /users/:id`, `PUT /users/:id/password`). Renter/owner/vendor tokens may reach agency-staff operations. | 1 |
| L5 | SECURITY DEFINER by-ID lookups (tax, messaging schedules, roles) — cross-tenant if reachable with user-supplied IDs. | 1 (tax, messaging, user) |
| L6 | 4 RLS-enabled tables without FORCE; `identity.user_roles` `USING (true)`; outbox/inbox/report_executions without RLS; dev `executionRole` empty. | 2 (+ runtime check if DB available) |
| L7 | Payment webhook: one endpoint for all providers, tenant resolved by reference *before* signature check; replay/idempotency/amount checks unknown. | 1 (financial-A), 4 |
| L8 | Manual ledger REVOKE migration not auto-applied. | 2 |
| L9 | gRPC server enabled by default in committed flags; auth interceptors / exposure unknown. | 2 |
| L10 | `/metrics` unauthenticated; `/api/v1/health/outbox|inbox` without tenant context. | 2 |
| L11 | Rental subscribes to `property.status_changed` / `property.ownership_transferred` — not in any stream. | 1 (rental), 2 |
| L12 | Frontend `hasPermission` returns true for all agency-dashboard users; decorative route meta. Pair with L4. | 3 |
| L13 | Public `/public/files/*filepath` and `wizard-status/:correlation_id(/stream)` — path traversal / guessable-ID exposure. | 1 (files, auth) |
| L14 | Debug `fmt.Printf("DEBUG AUTH: JWT Claims …")` on every request (`auth_middleware.go:103`). | 2 |

## 9. Doc vs code mismatches noticed so far

1. CLAUDE.md migration list (`20250828120000_infrastructure.sql` …) — those files are archived; live set is a 2026-11-03 baseline + 15 migrations.
2. CLAUDE.md schema names (`user_management`, `property_management`, `rental_management`, `financial_management`, `maintenance_management`) — actual: `identity`, `property`, `rental`, `financial`, `maintenance`, …
3. CLAUDE.md gRPC section points to `configs/feature_flags.json` with `grpc_server_enabled: false`, `grpc_traffic_percent: 0` — actual file is `configs/features/feature_flags.json` with `true` / `100`.
4. `migrations-baseline/README.md` says the baseline is **not committed**; it is committed in `migrations/`.
5. CLAUDE.md omits River and Temporal entirely.
6. CLAUDE.md test users (`*@maagi-demo.com` / `password123`) vs Playwright fixtures (`*@test.maagi.com` / `Test<Role>123!`) vs live specs (`admin@kcra.com`).
7. CLAUDE.md shows `UIProfile` values as uppercase strings; code uses lowercase and uppercases at runtime.
8. Comments call middleware A "Casbin-backed"; Casbin is authoritative only when `AUTHZ_CASBIN_ENFORCE_ENABLED` is on and the enforcer loads, otherwise legacy `CanAccessResource` decides.
9. CLAUDE.md says `PermissionGuard` with `requires-ui-profile` etc. drives access; router meta for permissions/roles is never evaluated.

---

## 10. Audit plan

### 10.1 Phase 1 — backend, per module (sub-agents write `.audit/10-backend-<slice>.md` directly)

Each agent gets the same checklist (tenant isolation incl. DB-context/pool path, authZ vs role templates and IDOR on every `:id`, validation/uploads, error mapping, money, dates, events/outbox/idempotency, payments, API conventions, concurrency), the finding format, the relevant leads from §8, and a hard read-only rule (it may only write its own `.audit/` file). It returns: counts by severity, any Critical/High with evidence, and cross-module leads for me.

**Wave 1 — security-critical core (7 agents, in parallel)**

| # | Slice | Scope |
|---|---|---|
| 1 | `auth-user` | auth + user modules, both auth middlewares, `internal/shared/authz`, role templates (3 sources), sessions/refresh/OTP/magic link/passkey/invitations, tenant switching; L1, L2, L13 (wizard-status) |
| 2 | `tenant-dbcontext` | tenant module (register, express onboarding, settings/config/customizations), `internal/shared/infrastructure/database`, `TenantContextMiddleware`, `DataAccessMiddleware`, numbering, SECURITY DEFINER callers; L6 |
| 3 | `financial-payments` | payments, webhooks, payment links (public), receipts, provider credentials, mobile money (incl. mock checkout), async clearance, payment batches/promises/destinations, collections; L7 |
| 4 | `financial-billing` | invoices, rent notices, invoice runs, recurring schedules, first-invoice/country previews, renewal preview, fee calc (`shared/feecalc`), commission rules, arrears/penalties, renter statements, numbering |
| 5 | `financial-ledger` | ledger/accounts (agency/owner/renter/vendor/batch), ledger adjustments, disbursements, owner advances/recoupments, expenses, recurring expenses, vendors, revenue, reconciliation, dashboards; L8 |
| 6 | `rental-leases` | leases, lease parties, amendments, transfers, auto-renewal, renters, prospects/proformas, renter portal (B auth), renter identity, invitations; L4, L11 |
| 7 | `rental-ops` | rent payments, reminders, settlements, move events/inspections, key custody, meter readings, rental bulk import, documentgen adapters, Temporal lease/payment workflows |

**Wave 2 (6 agents, in parallel, after I triage wave 1)**

| # | Slice | Scope |
|---|---|---|
| 8 | `owner` | owner CRUD, owner portal (B), agreements, statements (Temporal), payment batches, commissions, encryption, bank accounts |
| 9 | `documents-files` | documents (templates, generation, `/:id/pay`), files/storage (S3/Garage, pre-signed URLs, `ValidateTenantAccess`, public files, inline query-token), OCR |
| 10 | `import` | import module (registry, parsers, file encryption, pending-payment posting) |
| 11 | `maintenance-tasks` | maintenance (97 routes, renter maintenance), tasks |
| 12 | `property-sales-search` | property (B), units, listings, sales, engagement, search (incl. public), tax module (B, SECURITY DEFINER lookups); L5 |
| 13 | `messaging-reporting-ops` | messaging, notifications (+webhook stubs), realtime (WS/SSE), reporting/analytics, health, audit, scheduling routes, outbox/events admin routes; L10 |

Approximate cost: each agent reads 20–60k LOC; expect roughly 150–300k tokens per agent, ~2–3.5M tokens for Phase 1 in total. If that's too much, I can merge slices into 8 agents with shallower coverage.

### 10.2 Phase 2 — cross-cutting (`20-crosscutting.md`)
- **Run**: `git log -S`/`git grep` for secret patterns across history (values masked); gitleaks in a container with the repo mounted read-only (optional); `govulncheck` in a `golang:1.27` container (read-only mount); `npm audit --package-lock-only` for `maagi-ui` and `maagi-ui-final`; static scripts for RLS/index coverage (tenant_id + FK indexes) and event-type ↔ stream binding across the three definitions.
- **Read**: config defaults (dev/prod yaml, env templates, seeds, JWT, CORS, cookies), migrations (idempotency, role, manual steps), gRPC exposure + interceptors, observability/PII in logs, backup/restore (`docker/backup`), dead code, CI gaps, per-module test coverage.
- Delegation: 2 agents (secrets+config+deps+CI; migrations+perf+observability+dead code+tests); I run the scanners.

### 10.3 Phase 3 — UI (`30-ui.md`)
- 1 agent for the code review (guards ↔ backend enforcement, i18n diff, formatting bypasses, error codes, states, forms, a11y).
- Playwright run per role → `.audit/screens/<role>/` — **needs a running stack (decision below)**. I'll write an audit-only spec under `.audit/` and point Playwright at it rather than adding files to `tests/e2e/`.

### 10.4 Phase 4 — flows (`40-flows.md`)
I'll trace the 7 flows myself from the Phase 1 reports (step tables, retries/duplicates/partial failure), dispatching an agent only for flows where Phase 1 coverage is thin. Runtime execution is subject to the same stack decision.

### 10.5 Phase 5 — synthesis (`99-summary.md`): by me.

### 10.6 Decisions I need from you before Phase 1 starts

1. **Runtime environment** (affects Phases 2–4; Phase 1 is read-only regardless):
   - (a) **Static only.** No containers, no installs; runtime items marked "Needs verification".
   - (b) **Side-by-side stack.** I bring MAAGI up in Docker under its own compose project on non-colliding host ports, with an override file kept in `.audit/`. The API runs from the repo's `docker/backend` Dockerfile, so no local Go is needed. Scanners also run in containers. The `scribe-be` containers stay untouched. This creates Docker images and volumes outside the repo, and the frontend needs `npm ci` (creates `node_modules` inside the repo, gitignored).
   - (c) **You free the ports and start the stack yourself** (`make dev-services` / `make run-local` with Go installed); I only drive it.
2. **Phase 1 scale**: 13 agents in two waves (recommended), or a condensed 8-agent pass.
3. **External calls**: OK to run `npm audit` (sends the lockfile to the npm registry) and pull scanner images (`golang`, `gitleaks`) from Docker Hub?
