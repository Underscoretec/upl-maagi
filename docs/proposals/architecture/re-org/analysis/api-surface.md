# MAAGI Backend — API Surface: Analysis & Recommendations

Scope: the HTTP (Gin) and gRPC surface exposed by `cmd/api`. Grounded in direct source
inspection — route files, `internal/shared/presentation/`, and the router bootstrap. Companion to
[architecture-overview.md](./architecture-overview.md) and [critical-analysis.md](./critical-analysis.md).

---

## 1. Surface at a glance

- **Transport:** REST over HTTP/JSON via Gin, plus an internal gRPC server (`internal/grpc`,
  largely stubbed — see §7).
- **Base path & versioning:** a single version, `/api/v1`, mounted in every module's route file
  as `r.Group("/api/v1")`. There is **no `/api/v2`**; the `*_v2.go` suffixes in the `import`
  module are handler *file* names, not URL versions.
- **Size:** route registrations (`.GET/.POST/.PUT/.PATCH/.DELETE`) appear ~3,330 times across 282
  files (this count includes test mocks). The real surface is dominated by a few very large route
  files: `financial_routes.go` (185 registrations), `rental_routes.go` (105),
  `maintenance_routes.go` (92), `owner_routes.go` (65), `user_routes.go` (54),
  `property_routes.go` (44), `tenant_routes.go` (40), `tax_routes.go` (38). This is a **large
  surface for a modular monolith** and reflects the breadth of the domain.
- **Docs:** Swagger/OpenAPI via `swaggo` annotations, exposed at `/swagger`, `/api-ui`,
  `/api-docs` **only in non-production** (`cmd/api/bootstrap/router.go: SetupSwagger`). A
  hand-maintained `docs/openapi-spec.yaml` and `docs/asyncapi-spec.yaml` also exist, plus a Bruno
  collection under `bruno/`.

### Middleware pipeline (per authenticated route group)
Applied at the group level in each route file, in this order:
1. `AuthMiddleware()` — JWT validation, resolves user/tenant/role.
2. `TenantContextMiddleware()` — opens the RLS transaction, `SET LOCAL` tenant GUCs + `SET ROLE`.
3. `DataAccessMiddleware()` — data-scoping/authorization.
4. Per-route `authMiddle.RequirePermission(resource, action)` — fine-grained PBAC check.

CORS is hand-rolled in `SetupMiddleware` (echoes the `Origin` header back only if it is in the
configured allowlist; methods `GET, POST, PUT, PATCH, DELETE, OPTIONS`). Tracing via `otelgin`
filters `/health` and `/metrics`.

---

## 2. What is done well

- **Consistent security envelope.** Every business route group applies the same auth → tenant →
  data-access → permission chain. Permissions are declared per route as
  `RequirePermission("properties", "approve")`, which keeps authorization legible at the routing
  layer.
- **Resource-oriented grouping.** Routes are grouped by resource (`/properties`, `/owners`,
  `/financial/payments`, `/rental/leases`) with sub-groups, which is idiomatic REST.
- **A real deprecation policy exists.** `internal/shared/presentation/deprecation.go` implements
  **RFC 8594** signaling — `Deprecated()` middleware stamps `Deprecation`/`Sunset`/`Link`/
  `X-Deprecation-Message`; `Removed()` returns **410 Gone** with error code `ENDPOINT_REMOVED`.
  There is an active, disciplined migration of legacy action-verb `POST`s (e.g.
  `POST /invoices/:id/void`) to `PATCH /invoices/:id {"action":"void"}`.
- **Ordering hazards are handled.** Static sub-paths are registered before `/:id` catch-alls
  (e.g. `properties.GET("/export", ...)` before `GET /:id`) to avoid Gin route collisions.

---

## 3. Consistency issues (the main problem)

The API works, but its **conventions are not uniform**. This is the single biggest source of
client-side friction and onboarding confusion. All items below are observed in source.

### I1 — Two response-writing paradigms coexist
`internal/shared/presentation/` ships **two parallel families** of response helpers:
- `http_responses.go` writes to a raw `http.ResponseWriter` (`WriteSuccessResponse`,
  `WriteErrorResponse`, `WriteValidationErrorResponse`, …).
- `errors.go` writes via Gin's `c.JSON` (`SendSuccessResponse`, `SendErrorResponse`,
  `HandleError`, `HandleSuccess`, `ErrorResponse`, …).

Handlers pick whichever they happened to copy from. Same wire shape *usually*, but two code paths
mean drift is inevitable.

### I2 — Success envelope has many aliases
`SuccessResponse{success, message, data}` is aliased as `APIResponse`, `Response`, and
`APISuccessResponse` (for swagger). Multiple names for one type make the contract harder to see
and grep.

### I3 — Three different list/pagination shapes
1. `PaginatedResponse{success, message, data, total, limit, offset}` — **top-level** total with
   **limit/offset**.
2. `ListResponse{success, message, data, count}` — a bare count, no pagination.
3. `PaginatedData{items, total, page, page_size, total_pages, has_next, has_previous}` **nested**
   inside `data` — the newer, richer envelope emitted by `SendPaginatedResponse`.

A client cannot predict which of the three a given list endpoint returns.

### I4 — Pagination parameter vs response mismatch
`PaginationParams` binds query params **`page` / `page_size`** (default 20, hard cap 100), and the
recommended `SendPaginatedResponse` returns `page`/`page_size`. But `PaginatedResponse` (still in
use) reports **`limit` / `offset`**. So the input vocabulary (`page`) and part of the output
vocabulary (`offset`) disagree.

### I5 — Structural inconsistency in where routes live
Modules disagree on package layout for the HTTP layer:
- `presentation/routes` + `presentation/handlers`: property, financial, rental, owner, tenant,
  tax, sales, maintenance, notifications, engagement, search.
- `interfaces/http`: auth, messaging, documents, import, user (roles), health, audit.
- `api/` (with `api/routes`, `api/handlers`, `api/dto`, `api/csv`, `api/middleware`): reporting.
- **`owner` has both** `presentation/` and `interfaces/http/`; **`rental` has both**
  `presentation/` and `api/handlers`.

This triples the number of places a new engineer must look to find "where are this module's
endpoints."

### I6 — Deprecation helper duplicated despite a shared one existing
`deprecation.go` is the intended single source, yet `financial_routes.go` still defines a local
`financialActionDeprecation()` that hand-rolls the same RFC 8594 headers. Convergence is
incomplete.

### I7 — Error body is reasonable but `code` is optional/inconsistent
The error shape `{error, message, details, code}` is good, but `code` is only populated on some
paths (`VALIDATION_ERROR`, `ENDPOINT_REMOVED`). Most errors carry no machine-readable code, so
clients must string-match `message` or rely on HTTP status alone.

### I8 — Bulk responses use a different, looser shape
`SendBulkResponse` returns `200` (all ok) / `207 Multi-Status` (mixed) / `400` (all failed), but
the mixed/failed branches emit an inline `gin.H` rather than the typed `SuccessResponse`, and
callers must inspect `data.results[]`. It's documented, but it's a fourth response contract.

---

## 4. Functional/robustness issues

- **No global API rate limiting.** Only the realtime hub has a limiter (100/min). Login, OTP,
  magic-link, and search endpoints have no consistent throttling → brute-force/scraping exposure
  (see critical-analysis S7/S-search).
- **CORS is hand-rolled.** Correct today (allowlist echo), but easy to get subtly wrong; a vetted
  middleware (e.g. `gin-contrib/cors`) is safer and self-documenting.
- **Swagger disabled in production.** Reasonable for the interactive UI, but there is no
  published, versioned machine contract for production consumers unless `openapi-spec.yaml` is
  kept in sync manually (drift risk — there's a `spectral.yaml` lint and a `bruno-drift-check.js`,
  which helps but doesn't guarantee parity).
- **Very large route files** (financial 185 routes in one file) are hard to review and a merge-
  conflict magnet.

---

## 5. Recommendations

Prioritized; most are low-risk because they converge on helpers that already exist.

### R1 — Adopt ONE response contract and delete the alternatives *(highest impact)*
Pick the Gin-based `Send*` family + the nested `PaginatedData` envelope as the single standard.
Then:
- Deprecate and remove the `Write*` (`http.ResponseWriter`) family and the `PaginatedResponse`
  (limit/offset) and `ListResponse` types.
- Collapse the `APIResponse`/`Response`/`APISuccessResponse` aliases to the one canonical type.
- Add a lint or a small `httptest` conformance suite asserting every list endpoint returns
  `PaginatedData`.

### R2 — Standardize pagination on `page`/`page_size` end-to-end
Make every list endpoint accept `page`/`page_size` (via `PaginationParams`) and return
`PaginatedData`. Remove `limit`/`offset` from the public contract (translate internally).

### R3 — Introduce a machine-readable error-code catalog
Define a typed enum of error codes (e.g. `VALIDATION_ERROR`, `NOT_FOUND`, `FORBIDDEN`,
`CONFLICT`, `ENDPOINT_REMOVED`, domain-specific ones) and require every error response to set
`code`. This lets clients branch on `code` instead of `message`.

### R4 — Unify the HTTP-layer package structure
Choose one convention — recommend `interfaces/http/{handlers,routes,dto,middleware}` (already the
majority for identity modules) **or** `presentation/{...}` — and migrate all modules to it. Retire
`owner`'s and `rental`'s duplicate trees and fold `reporting`'s `api/` into the standard.

### R5 — Finish the deprecation convergence
Replace `financialActionDeprecation` (and any remaining per-module copies) with the shared
`presentation.Deprecated(...)` / `presentation.Removed(...)` helpers.

### R6 — Add API-wide rate limiting
Introduce a middleware (Redis-backed token bucket) applied globally with stricter buckets on
`auth/*` and `search/*`. Include account lockout on repeated auth failures.

### R7 — Publish and enforce the OpenAPI contract
Generate the OpenAPI spec from code (swaggo) in CI, diff it against the committed
`openapi-spec.yaml`, and fail the build on drift. Keep the Spectral lint. Consider serving a
read-only spec (not the interactive UI) in production for client codegen.

### R8 — Split the mega route files
Break `financial_routes.go` (and similarly large files) into per-sub-resource route files
(`invoice_routes.go`, `payment_routes.go`, `disbursement_routes.go`, …) registered by a small
module aggregator. Improves reviewability and reduces merge conflicts.

### R9 — Replace hand-rolled CORS with a vetted middleware
Move to `gin-contrib/cors` (or equivalent) configured from the existing allowlist, removing the
bespoke handler.

---

## 6. A worked example of the target contract

```
GET /api/v1/properties?page=2&page_size=20&status=available
→ 200 OK
{
  "success": true,
  "message": "Properties retrieved",
  "data": {
    "items": [ ... ],
    "total": 137,
    "page": 2,
    "page_size": 20,
    "total_pages": 7,
    "has_next": true,
    "has_previous": true
  }
}

POST /api/v1/properties            (invalid body)
→ 400 Bad Request
{
  "error": "Bad Request",
  "code": "VALIDATION_ERROR",
  "message": "Request validation failed",
  "details": ["title is required", "type must be one of [apartment house ...]"]
}
```

---

## 7. gRPC surface (status)

`internal/grpc/server/` defines services (auth, rental, financial, user, property, …) but is
**not production-ready**: authentication interceptors are commented out
(`server.go`: `// TODO: Add authentication interceptor when ready`), token validation in
`auth_server.go` is a TODO returning empty user/roles, and many rental/bulk handlers are stubs
(`// TODO: Save prospect using repository`). There is an HTTP↔gRPC bridge with fallback to HTTP.

**Recommendation:** treat gRPC as experimental. Before exposing any gRPC endpoint on the network,
wire the auth interceptor and complete the handlers, or gate the server off entirely. Decide
whether gRPC is a committed direction or should be removed to reduce surface area.


---

## 8. Public vs internal: an explicit API-plane taxonomy

**Problem today:** every endpoint mounts under the same `/api/v1` base path on the same public
HTTP listener. "Internal" is expressed *only* through middleware, never through
network/path/host separation. So an ops or cross-tenant-admin endpoint sits on the same socket,
reachable by the same clients, as a tenant-facing business endpoint — one middleware mistake away
from exposure.

What already exists (good): the tenant module cleanly splits three groups in
`tenant_routes.go` — a **public** group (`POST /tenants/register`), a **system-admin** group
gated by `SystemAdminOnlyMiddleware()`, and a **protected** tenant-scoped group. The outbox DLQ
routes are likewise `SystemAdminOnly`. This is the right pattern; it just isn't applied as a
consistent, system-wide taxonomy.

### Proposed planes

| Plane | Audience | Examples | Gating today | Target |
|---|---|---|---|---|
| **Public tenant API** | Agency staff (tenant-scoped) | `/properties`, `/rental/leases`, `/financial/*`, `/owners`, `/maintenance` | auth+tenant+data-access+`RequirePermission` | Keep public; unchanged |
| **Portal API (`/me`)** | Owners & renters (self-service) | `/owners/me/*`, `/renters/me/*` | auth+tenant+data-access (no permission) | Public but persona-gated + scoped (see §9) |
| **Admin / system API** | Platform/system admins (cross-tenant) | `/tenants` (list/search/stats/update/delete), `/tenants/onboarding/*`, `/tenants/regulatory-profiles/*`, reporting agency-rollup admin, `admin_workflow_handler`, `workflow_config_handler` | `SystemAdminOnly` (mostly) | Separate plane; bind to admin listener/host |
| **Ops / internal API** | Operators / SRE | `/outbox/dead-letter*`, `/outbox/metrics`, deep health (`/health/db`,`/nats`,`/redis`), `/metrics` (Prometheus) | `SystemAdminOnly` / none | **Internal-only**: separate listener, not on the public ingress |
| **Provider webhook API** | Payment providers (machine, inbound) | financial `/webhook` (Orange/MTN/Wave/Stripe) | JWT-style public route | **Provider-authenticated plane**: signature verification, no JWT, IP allowlist |

### Endpoints that should become internal (not publicly routable)

- **Outbox DLQ + metrics** (`/api/v1/outbox/*`) — pure operator tooling (requeue/discard/inspect
  dead-letter, queue metrics). No tenant user should reach these.
- **Deep health checks** (`/health/db`, `/health/nats`, `/health/redis`) and **`/metrics`** —
  infra/observability; keep `/health` (liveness) public for the load balancer, move the rest
  internal. (`/metrics` is already excluded from tracing but is still publicly routable.)
- **Cross-tenant admin** — the `SystemAdminOnly` `/tenants` management, onboarding oversight, and
  regulatory-profile CRUD, plus the shared `admin_workflow_handler` / `workflow_config_handler`.
  Correctly gated, but should not share the public plane.
- **Swagger UI** — already non-production only; keep it that way.

### The webhook special case

Financial payment-provider webhooks (`/webhook`) are **inbound machine calls from Orange Money /
MTN / Wave / Stripe**, not user traffic. They must not be authenticated with the tenant JWT
scheme. Give them a dedicated plane with **provider signature verification** (HMAC/shared secret
per provider), an IP allowlist where the provider supports it, and idempotency keys. They can stay
publicly reachable (providers must reach them) but on their own authenticated path, never behind
the JWT auth middleware.

### Recommendations

- **R-plane-1:** Define the five planes explicitly. Give each its own top-level router group and an
  `internal`/`admin`/`webhook` marker so the plane of every route is obvious at registration.
- **R-plane-2:** Bind the **ops/internal** and ideally the **admin/system** planes to a **separate
  listener (port/host)** that the public ingress/load-balancer does not expose; enforce with
  network policy. Defense-in-depth beyond `SystemAdminOnly` — a middleware regression then can't
  leak an internal endpoint to the internet.
- **R-plane-3:** Add an `InternalOnly` middleware (allowlist by network/source) on the ops plane in
  addition to `SystemAdminOnly`, so it fails closed even if mounted on the wrong listener.
- **R-plane-4:** Move webhooks to a provider-authenticated plane (signature verification), off the
  JWT path.
- **R-plane-5:** Keep only liveness `/health` public; move `/health/db|nats|redis` and `/metrics`
  to the internal plane.

---

## 9. The `/me` portal pattern (owners & renters) — scope limiting

Two self-service surfaces use the `/me` convention:
- **`/api/v1/owners/me/*`** (`owner/presentation/routes/owner_portal_routes.go`)
- **`/api/v1/renters/me/*`** (`rental/presentation/routes/renter_portal_routes.go`; canonical,
  with a deprecated `/rental/renters/me` alias carrying RFC 8594 headers). Financial adds
  self-service payment endpoints under `/renters/me/*` too.

### How scope is limited today

Scope is enforced **inside each handler**, not by the authorization layer. The portal route groups
apply only `AuthMiddleware + TenantContextMiddleware + DataAccessMiddleware` — deliberately **no
`RequirePermission`** (the financial routes explicitly note that `/renters/me` omits it). Each
handler then resolves "who am I" and filters to that identity. For owners
(`owner_portal_handler.go: getOwnerIDFromUserContext`):

1. Read `user_id` + `tenant_id` from the JWT context.
2. `ownerRepo.GetByUserID(tenant, user)` → the owner's own ID.
3. Fallback: match `ownerRepo.GetByEmail(tenant, jwt-email)` (covers invite-before-link cases).
4. If still not found → `404 owner profile not found`.
5. **Legacy fallback:** if `ownerRepo == nil`, it **assumes `user_id == owner_id`**.

### Issues

- **I-me-1 — Implicit, per-handler enforcement.** Correctness depends on *every* portal handler
  remembering to call the resolver and to filter by the resolved ID (and never trusting an ID from
  the path/query). One forgetful handler = a cross-owner data leak. There is no single chokepoint.
- **I-me-2 — Dangerous legacy fallback.** `ownerRepo == nil ⇒ user_id == owner_id` silently treats
  the JWT subject as the owner ID. If that dependency is ever wired nil, the portal would serve
  data for whatever owner happens to share that UUID space. It's a latent scope-safety hazard that
  should not exist on a data-access path.
- **I-me-3 — Email-based broadening.** The `GetByEmail` fallback widens the match beyond the
  explicit `user_id` FK link; acceptable as a migration bridge but should be time-boxed.
- **I-me-4 — No persona gate.** Any authenticated user in the tenant can *call* `/owners/me/*`;
  they simply 404 if they have no owner profile. There's no positive assertion that the caller *is*
  an owner-portal / renter-portal persona.
- **I-me-5 — No enforced RBAC scope.** The Casbin `scope` column (`own`) is non-deciding (Phase 0
  shadow — see critical-analysis S2), so "own-records-only" is not enforced by the authz layer at
  all; it lives entirely in handler code.
- **I-me-6 — Duplicated resolver logic** across the owner and renter portals.

### Recommendations

- **R-me-1 — One `SelfServiceContext` middleware (single chokepoint).** Add a portal middleware
  that resolves the caller's `owner_id` / `renter_id` from `user_id` and injects it into the
  request context. Every `/me` handler reads the injected ID; none re-derives it. This makes the
  scope boundary structural instead of a convention repeated ~30 times.
- **R-me-2 — Fail closed; delete the `user_id == owner_id` fallback.** If no linked owner/renter
  profile exists, reject (403/404) — never assume identity.
- **R-me-3 — Explicit persona gate.** Require an `owner-portal` / `renter-portal` role (or a
  verified profile link) to enter the `/me` group, so non-persona users are rejected at the group,
  not deep in a handler.
- **R-me-4 — Never accept an owner/renter ID from the path or query on `/me` routes.** The
  identity comes *only* from the resolved context. (Cross-tenant/admin reads of a specific
  owner/renter belong on the admin plane with `RequirePermission`.)
- **R-me-5 — Turn on Casbin `scope=own` once the authz cutover completes** so the "own records"
  constraint is enforced by the authorization layer as defense-in-depth, not just handler code.
- **R-me-6 — Share one resolver** across both portals (helped for free by the identity module
  grouping in `codebase-reorganization.md` §12).
- **R-me-7 — Time-box the email fallback** and remove it once `user_id` backfill is complete.

---

## 10. Pagination — is there a better approach to retrofit?

**Yes — retrofit keyset (cursor) pagination on the high-volume, append-mostly endpoints; keep
offset for small bounded lists.**

### Current state

Pagination is **uniformly OFFSET/LIMIT** — `OFFSET`/`.Offset()` appears across ~340 files and
there is **zero** cursor/keyset usage anywhere. `PaginationParams` (`page`/`page_size`, default 20,
cap 100) computes `OFFSET = (page-1)*page_size`, and `PaginatedData` returns
`total`/`total_pages`/`has_next`/`has_previous`, which requires a `COUNT(*)` per list call.

### Why offset is the wrong default for the hot tables

- **Deep-page cost.** `OFFSET N` makes PostgreSQL scan and discard N rows before returning the
  page — cost grows linearly with page depth. Page 500 of the ledger scans ~10,000 rows to return
  20.
- **Instability under concurrent inserts.** On append-heavy tables, rows inserted between page
  requests shift the offset window → users see **duplicated or skipped rows**.
- **`COUNT(*)` tax.** Returning `total`/`total_pages` forces a second full count query on every
  list call, which is itself expensive on large tables.

This is fine for small, bounded, admin-ish lists (roles, tenants, catalogs), but poor for the
large, time-ordered, append-mostly tables: `financial.ledger_entries`, `transactions`, `payments`,
`invoices`, `notifications`, `user_activities`, `audit_management.*`, `messaging.messages`.

### The retrofit: keyset/cursor pagination

Order by a stable, indexed tuple — for these tables `(created_at DESC, id DESC)` — and page with a
**`WHERE (created_at, id) < (:last_created_at, :last_id)` … `LIMIT n`** predicate instead of
`OFFSET`. The client passes back an **opaque cursor** (base64 of the last row's `(created_at, id)`)
rather than a page number. This is O(log n) per page regardless of depth and is stable under
concurrent inserts.

Add a parallel envelope alongside the existing one (don't rip out offset):

```go
// shared/presentation — new, sits beside PaginationParams/PaginatedData
type CursorParams struct {
    Cursor string `form:"cursor"`     // opaque; empty = first page
    Limit  int    `form:"limit"`      // default 20, cap 100
}
type CursorPage struct {
    Items      any    `json:"items"`
    NextCursor string `json:"next_cursor,omitempty"` // empty = end
    HasNext    bool   `json:"has_next"`
    // Total omitted by default — COUNT is the expensive part; expose only when cheap/needed.
}
```

### Recommendations

- **R-pg-1 — Add a shared `CursorParams`/`CursorPage`** in `internal/shared/presentation`
  alongside the existing `PaginationParams`/`PaginatedData` (do not remove offset).
- **R-pg-2 — Add a parallel keyset path in the shared repo helpers.** All list repos already
  funnel through a limit/offset helper; add a sibling keyset helper so migration is table-by-table,
  not a rewrite.
- **R-pg-3 — Migrate the hot endpoints first** (ledger, transactions, payments, invoices,
  notifications, activities, audit, messages). Ensure each is backed by an index leading with
  `tenant_id` then `(created_at DESC, id DESC)` (ties into database-schema R7).
- **R-pg-4 — Make `total` optional.** Drop the mandatory `COUNT(*)` on cursor endpoints; return it
  only where the UI truly needs a total and the count is cheap.
- **R-pg-5 — Keep offset for small bounded lists** (roles, tenants, catalogs, admin tables) — the
  simplicity is worth more than the marginal cost there.
- **R-pg-6 — Sequence after the response-envelope unification** (§5 R1/R2). Standardize the
  envelope first, then introduce the cursor variant as a first-class member of that one contract,
  so you don't add a new shape on top of the existing three.
