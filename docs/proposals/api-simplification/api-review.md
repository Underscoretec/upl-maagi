# API Specification Review

## MAAGI Real Estate Management System

*Findings, Recommendations, and a Path to a Simpler API*

**Prepared for:** SE
**API Version Reviewed:** 1.15.0
**Date:** May 23, 2026

> **Status (2026-09-04):** This is a point-in-time review against **v1.15.0** (`openapi-bundled.yaml`,
> frozen in this folder — do not edit). The live spec is now **v1.26.0** at ~617 paths, so the raw
> counts below are the review baseline, not current numbers. The recommendations still stand. For what
> has actually shipped against these findings and what to do next, see the single entry point
> **[`00-api-simplification-status.md`](./00-api-simplification-status.md)**. In brief: Finding 1
> (verbs in URLs) is partially addressed — PATCH-with-action shipped for payments, invoices, expenses,
> disbursements, leases, tenant-admin, and outbox; the rest of the ~120 action-verb POSTs are pending.

## Revision History

| Date       | Change |
|------------|--------|
| 2026-05-23 | Initial review of OpenAPI v1.15.0 — 12 findings, consolidated recommendations, query conventions (§6), migration strategy. |
| 2026-09-04 | Added status banner + this Revision History. Noted the v1.15.0 baseline is now stale vs live v1.26.0 and cross-linked the consolidated status doc. No findings changed. |

---

## 1. Executive Summary

This review evaluates the MAAGI Real Estate Management System OpenAPI specification (v1.15.0) against established REST design principles and identifies optimization opportunities. The current specification is 35,493 lines and defines 609 unique paths across 718 operations, organized under 111 tags and 264 reusable schemas.

The API works, but it has grown in a way that makes it hard to learn, hard to document, and hard to maintain. The biggest issues are not bugs — they are structural choices that compound over time: inconsistent resource hierarchies, action-style endpoints expressed as verbs in URLs, duplicate functionality scattered across multiple top-level resources, parameter naming that mixes camelCase and snake_case in the same file, and a few endpoints that violate HTTP semantics outright.

A targeted consolidation can reduce surface area by roughly 35–45% (from 609 paths to approximately 340–390) without removing a single capability. The revised specification accompanying this document demonstrates the pattern on representative resource groups; the same transformations apply mechanically to the remainder.

### Top-Line Numbers

| Metric | Current | Target | Reduction |
|---|---|---|---|
| Total paths | 609 | ~340–390 | ~36–44% |
| Total operations | 718 | ~520 | ~28% |
| Top-level resource groups | 46 | ~22 | ~52% |
| Tags | 111 | ~30 | ~73% |
| Action endpoints (verbs in URL) | 80 | 0 (moved to state transitions) | 100% |
| Singular/plural collisions | 2 groups | 0 | 100% |
| Parameter naming styles in path | 2 (mixed) | 1 (snake_case) | — |
| Operations missing error responses | 96 | 0 | 100% |

---

## 2. Methodology

The specification was parsed and inspected programmatically against the following criteria, drawn from REST architectural constraints (Fielding, 2000), the OpenAPI Specification 3.0.3, and widely adopted industry style guides (Microsoft, Google, Zalando):

- **Resource orientation** — URLs identify resources (nouns), not actions (verbs).
- **Uniform interface** — HTTP methods carry the semantics of the operation.
- **Consistent naming** — singular/plural, casing, identifier style applied uniformly.
- **Hierarchy and depth** — paths reflect ownership, but do not exceed two levels of nesting.
- **Proper status code usage** — including error responses for every operation.
- **Separation of concerns** — one logical resource per top-level path, no functional duplication.
- **Schema discipline** — request/response models that are reused and clearly named.

---

## 3. Detailed Findings

### Finding 1 — Verbs in URLs (80 occurrences)

**Severity:** High. **Affected operations:** 80.

The specification uses RPC-style action endpoints rather than expressing state transitions through HTTP semantics. The most common offenders are `reject` (14), `cancel` (10), `approve` (9), `verify` (6), `activate` (5), `reset` (4), `process` (4), `generate` (3), `download` (3), `send` (3), and `submit` (3).

Examples from the spec:

```
POST /expenses/{id}/approve
POST /expenses/{id}/reject
POST /maintenance/requests/{id}/cancel
POST /rental/leases/{id}/terminate
POST /rental/leases/{id}/amendments/{amdId}/approve
```

Why this matters: each action becomes its own endpoint with its own request body, response body, error model, and authorization rule. The same lease, expense, or request ends up with five to eight sibling action endpoints. This inflates the surface area, fragments authorization logic, and gives no single representation of the resource's state machine.

**Recommended pattern** — model state transitions as updates to a status field, with optional transition-specific payloads delivered to a single `transitions` sub-resource when reason or metadata is required:

```
PATCH /expenses/{id}          body: { "status": "approved" }
PATCH /expenses/{id}          body: { "status": "rejected", "reason": "..." }
```

Or, when transition history matters (which it does for leases, work orders, and approvals):

```
POST  /expenses/{id}/transitions   body: { "to": "approved" }
GET   /expenses/{id}/transitions   → audit trail
```

This collapses 80 endpoints to roughly 20–25 transition endpoints and gives you, as a bonus, a free audit log.

### Finding 2 — Overlapping Top-Level Resources

**Severity:** High. **Affected groups:** 6+.

Several top-level resources overlap semantically. The clearest examples:

| Conflict | Paths | Issue |
|---|---|---|
| `/invoice` vs `/invoices` | 3 vs 8 | Singular form holds health endpoints for the invoicing subsystem; should be `/invoices/health` or `/system/invoicing/health`. |
| `/reports` vs `/reporting` | 5 vs 7 | Two parallel hierarchies for the same domain. `/reports` has CRUD on report definitions; `/reporting` has pre-computed views. Merge under `/reports` with sub-resources. |
| `/owners` vs `/rental` vs `/properties` | 72 + 90 + 21 | Heavy overlap: leases, payments, units, statements appear in two or three groups. Consumers cannot tell which to call. |
| `/units` vs `/properties/{id}/units` | 2 vs (nested) | A unit is always a child of a property. The top-level `/units` endpoint should be removed or used only for read-only cross-property queries. |
| `/search` vs per-resource `/search` | 11 + 16 | 27 search endpoints across the API. Some live under `/search`; others are `POST /resources/search` siblings to the collection. Pick one. |
| stats/statistics/metrics/analytics | 45 paths | Same concept under four different names. Standardize on a single sub-resource (`/analytics` or `/stats`) per resource. |

### Finding 3 — Singular vs Plural Inconsistency

**Severity:** Medium.

Resource collections must be plural. The specification is mostly compliant, but `/invoice` (3 endpoints) sits alongside `/invoices` (8 endpoints) without a clear distinction. The singular `/invoice` form is reserved for health probes and should be moved under `/invoices/health` or out of the API surface entirely.

### Finding 4 — Inconsistent Parameter Casing

**Severity:** Medium. **Affected:** all path parameters.

Path parameters use both snake_case (21 distinct names) and camelCase (14 distinct names) within the same specification. This is inconsistent even within the same resource family:

```
/rental/leases/{id}/transfers/{transferId}              ← camelCase
/rental/renters/{renter_id}/invoices                    ← snake_case
/owners/me/financial/advances/{advance_id}/recoupments  ← snake_case
/users/{id}/preferences/saved-searches/{searchId}       ← camelCase
```

**Recommendation:** pick one and apply it everywhere. snake_case is more common in REST style guides (and matches the dominant pattern in this spec, 60/40). Whichever is chosen, the rule must apply to path parameters, query parameters, and JSON property names alike.

### Finding 5 — Excessive Path Depth

**Severity:** Medium. **Affected:** 57 paths (depth ≥ 5).

Nine paths reach a depth of six segments. Examples:

```
/users/{id}/preferences/saved-searches/{searchId}/use
/rental/leases/{id}/transfers/{transferId}/approve
/owners/me/financial/advances/{advance_id}/recoupments
/tax/property-manager/{property_manager_id}/owner/{owner_id}/summary
```

Each additional segment compounds three problems: it ties the client to a deeper hierarchy, it makes routing harder to maintain on the server, and it usually signals that an intermediate resource is doing too much work as a path prefix rather than as a real resource. The general rule: cap depth at two collections plus the action/sub-resource. Anything deeper either flattens to a top-level resource or moves into the query string.

**Recommended rewrites:**

| Current | Revised |
|---|---|
| `/users/{id}/preferences/saved-searches/{searchId}/use` | `POST /saved-searches/{id}/runs` |
| `/rental/leases/{id}/transfers/{transferId}/approve` | `PATCH /lease-transfers/{id} {status:approved}` |
| `/owners/me/financial/advances/{advance_id}/recoupments` | `GET /owner-advances/{id}/recoupments` |
| `/tax/property-manager/{pm_id}/owner/{owner_id}/summary` | `GET /tax-summaries?property_manager_id=…&owner_id=…` |

### Finding 6 — POST for Read Operations (Search)

**Severity:** Medium. **Affected:** 16 endpoints.

Sixteen endpoints use POST for search operations. POST is correct only when the query body is genuinely too large to fit in a URL (rare) or when the search has side effects (it should not). For everything else, GET with query parameters is the standards-compliant choice and gets you cache-ability for free.

Examples that should be GET:

```
POST /search/properties             →  GET /properties?q=…&city=…&min_price=…
POST /maintenance/requests/search   →  GET /maintenance-requests?status=…
```

Retain POST for searches only where the query body genuinely needs to be a structured JSON object larger than a few hundred bytes — and even then, prefer a dedicated `/searches` resource that returns a search-result resource the client can re-fetch.

### Finding 7 — Tag Explosion

**Severity:** Medium. **111 tags defined, 114 used.**

Tags should map to top-level resources in the documentation tree. With 111 tags for 46 resource groups, navigation becomes a maze. Several tags duplicate each other: "Renters" (26), "Renter Profiles (Deprecated)" (18), and "Tenant Management" (14) all describe the same concept.

**Recommendation:** collapse to roughly 25–30 tags, one per top-level resource group in the revised spec. Deprecated tags can be marked at the operation level instead of needing their own tag.

### Finding 8 — Missing Error Responses

**Severity:** High. **Affected:** 96 operations.

Ninety-six operations declare no 4xx or 5xx responses at all. Real consumers will encounter 401, 403, 404, 409, 422, 429, and 500 in production whether the spec mentions them or not. Examples:

```
POST   /communications/{id}/attachments
DELETE /communications/{id}/attachments/{attachmentId}
PUT    /communications/{id}/bounced
PUT    /communications/{id}/delivered
```

**Recommendation:** define a shared `ErrorResponse` schema (probably aligned with RFC 7807 Problem Details) and reference it from every operation's 4xx and 5xx responses. This is a one-time refactor with an outsized impact on client-code quality.

### Finding 9 — Inconsistent Pagination

**Severity:** Medium.

Three pagination styles appear in the same spec:

- `page` + `limit` (15 endpoints)
- `page` only (12 endpoints)
- `limit` + `offset` (1 endpoint)
- `size` (1 endpoint)

The remaining list endpoints (and there are many — 331 GETs total) imply no pagination at all, which will break under load. **Recommendation:** standardize on cursor-based pagination for high-volume collections (leases, payments, work orders, communications) and `page` + `limit` for everything else. Define the parameters once in `components.parameters` and reference them everywhere.

### Finding 10 — Deprecated Endpoints Still Present

**Severity:** Low. **Affected:** 30 operations.

Thirty operations are marked deprecated but still occupy the spec. This is fine in transition, but they should either have a sunset date in the description or be removed in the next minor version. The "Renter Profiles (Deprecated)" tag is a good example of a cluster that's ready for removal.

### Finding 11 — Stats/Metrics/Analytics Sprawl

**Severity:** Medium. **Affected:** 45 endpoints.

Statistics endpoints appear under four different conventions:

```
/{resource}/stats
/{resource}/statistics
/{resource}/metrics
/{resource}/analytics
/analytics/{resource}
```

**Recommendation:** standardize on `/{resource}/stats` for simple counters and `/{resource}/analytics` for richer time-series or aggregated data, and remove the top-level `/analytics` resource (it is just a re-routing of per-resource analytics).

### Finding 12 — Schema Inflation

**Severity:** Low–Medium.

264 schemas for 718 operations is on the high side but not catastrophic. The schemas appear to follow a consistent `{Resource}{Create|Update|Response}` pattern. Two things to clean up: ensure every resource has a single canonical `Response` schema (rather than separate `Summary`, `Detail`, and `List` variants where the differences are trivial), and lean on `allOf` composition to share common envelope fields (`id`, `created_at`, `updated_at`, `tenant_id`).

---

## 4. Consolidated Recommendations

The following table summarizes the recommended changes in priority order. Each item maps to one of the findings above.

| # | Recommendation | Effort | Impact |
|---|---|---|---|
| 1 | Replace 80 action endpoints with PATCH or transitions sub-resources | Medium | High |
| 2 | Standardize on snake_case for all parameters and JSON keys | Low | High |
| 3 | Add `ErrorResponse` to all 96 operations missing 4xx/5xx | Low | High |
| 4 | Merge `/reports` + `/reporting`, `/invoice` + `/invoices`, `/units` + `/properties/{id}/units` | Low | High |
| 5 | Resolve `/owners` + `/rental` + `/properties` overlap; pick canonical owner per resource | High | High |
| 6 | Convert POST searches to GET with query parameters (16 endpoints) | Low | Medium |
| 7 | Collapse 111 tags to ~30 aligned with top-level resources | Low | Medium |
| 8 | Standardize pagination on a single style; define parameters once | Low | Medium |
| 9 | Cap path depth at 4 segments; flatten deeper paths to top-level resources | Medium | Medium |
| 10 | Standardize stats endpoint naming (stats vs analytics vs metrics) | Low | Medium |
| 11 | Remove deprecated Renter Profiles cluster (18 endpoints) | Low | Low |
| 12 | Introduce shared envelope fields via `allOf` composition | Medium | Low |

---

## 5. Migration Strategy

A 35,000-line specification cannot be rewritten in one pass without breaking consumers. The following phased approach lets you ship the simpler API incrementally:

### Phase 1 — Non-Breaking Cleanup (1–2 sprints)

- Add missing error responses across all 96 operations.
- Define shared parameters (pagination, sorting, filtering) in `components.parameters`.
- Define shared `ErrorResponse` and `PageMeta` schemas; reference them from existing operations.
- Collapse tags to ~30 and re-tag operations.
- Mark all action endpoints (approve, reject, cancel, etc.) as deprecated and point to their PATCH replacements via the `x-deprecated-replacement` extension.

### Phase 2 — Parallel v2 Routes (2–3 sprints)

- Introduce `/api/v2/` as the simplified namespace. v1 continues to work.
- Implement PATCH-based state transitions for the 6 most-used resources (leases, expenses, work orders, maintenance requests, invoices, payments).
- Implement GET-based search replacing the 16 `POST /search` endpoints.
- Flatten the deepest paths into top-level resources (`lease-transfers`, `lease-amendments`, `owner-advances`).
- Publish a migration guide mapping every v1 endpoint to its v2 equivalent.

### Phase 3 — Deprecation and Sunset (1 quarter)

- Set `Sunset` and `Deprecation` headers on all v1 responses.
- Monitor usage by client. Reach out to top callers of soon-to-be-removed endpoints.
- Remove deprecated v1 endpoints once usage drops below an agreed threshold (typically 1% of traffic).

### Tooling Suggestions

Given the existing stack (Go backend, GitHub Actions CI/CD), the following tools are worth adding to the pipeline:

- **Spectral** — open-source OpenAPI linter. Enforce rules like "no verbs in paths" and "all operations declare errors" in CI. This stops the spec from drifting again.
- **openapi-diff** — surface breaking changes between PRs. Useful guardrail during the migration.
- **oapi-codegen** — Go server/client generation. If you generate handlers from the spec, the spec becomes the single source of truth, which is what you want.
- **Redocly CLI** — splits the bundled spec into multi-file form so individual resources can be reviewed in PRs without merging conflicts on a 35,000-line file.

---

## 6. Query Conventions — Pagination, Filtering, Sorting, and Field Selection

Finding 9 flagged pagination as inconsistent. The deeper issue across the spec is that list endpoints lack a *system* for how clients ask for the slice of data they want. This section proposes one. The same six query conventions should apply to every collection endpoint in the API, defined once in `components.parameters` and referenced from each operation. If they're defined once, they get linted once, documented once, and a Go middleware can parse them once.

### 6.1 Pagination

**Two strategies, picked per resource, never mixed within a single endpoint.**

**Page-based (default for most resources).** Simple, supports total counts, lets clients jump to arbitrary pages. Use for collections that are small-to-moderate (under ~100k rows), don't change rapidly, and where users actually paginate by clicking page numbers (admin tables, reports, dropdowns).

```
GET /properties?page=1&limit=25
```

Parameters:

| Name | Type | Default | Max | Notes |
|---|---|---|---|---|
| `page` | integer ≥ 1 | 1 | — | 1-indexed. Page 0 returns 422. |
| `limit` | integer | 25 | 100 | Anything above max is clamped, not rejected. |

Response envelope:

```json
{
  "data": [ ... ],
  "pagination": {
    "page": 1,
    "limit": 25,
    "total_items": 1247,
    "total_pages": 50,
    "has_next": true,
    "has_prev": false
  }
}
```

**Cursor-based (high-volume and write-heavy collections).** Stable under inserts, scales past a million rows, and is the only sane choice for anything a webhook or sync job consumes. Use for: `payments`, `work-orders`, `communications`, `notifications`, `documents`, `audit-events`, `transitions`, `messages`.

```
GET /payments?cursor=eyJpZCI6Ii4uLiJ9&limit=50
```

Parameters:

| Name | Type | Default | Max | Notes |
|---|---|---|---|---|
| `cursor` | opaque string | — | — | Returned from a prior response. Clients must not parse it. |
| `limit` | integer | 50 | 200 | |

Response envelope:

```json
{
  "data": [ ... ],
  "pagination": {
    "limit": 50,
    "next_cursor": "eyJpZCI6Ii4uLiJ9",
    "prev_cursor": null,
    "has_more": true
  }
}
```

The cursor encodes `(sort_key, last_id)` server-side as a base64-encoded JSON object. Total counts are deliberately omitted — they're expensive on large tables, and clients that need them should call a dedicated `/stats` endpoint.

**Rules of thumb.** Don't return `total_items` on cursor endpoints (lying about it is worse than not having it). Don't allow `page=0` or negative limits. Always document the max `limit` and clamp silently rather than rejecting. Never expose an `offset` parameter — it tempts clients to deep-paginate and degrades linearly on large tables.

### 6.2 Filtering

The current spec mixes ad-hoc query parameters (`status`, `type`, `city`), bespoke filter objects in POST bodies, and resource-specific `/search` endpoints. Standardize on a single grammar: **one query parameter per filterable field**, with a small set of suffix operators for ranges and set membership.

**Equality (default, no suffix):**

```
GET /leases?status=active
GET /leases?status=active,pending          # implicit OR via comma
GET /properties?city=Stockton&owner_id=42
```

Multiple parameters are ANDed. Comma-separated values within one parameter are ORed. This covers ~80% of real filter needs.

**Operator suffixes** for ranges, negation, and patterns:

| Suffix | Meaning | Example |
|---|---|---|
| `_gt`, `_gte`, `_lt`, `_lte` | Numeric/date comparisons | `?rent_gte=1500&rent_lt=3000` |
| `_ne` | Not equal | `?status_ne=archived` |
| `_in` | Explicit set membership (alternative to comma syntax) | `?status_in=active,pending` |
| `_contains` | Substring match (case-insensitive) | `?address_contains=main+st` |
| `_starts_with` | Prefix match | `?name_starts_with=Smith` |
| `_is_null` | Null check, takes `true` / `false` | `?moved_out_at_is_null=true` |

**Date and time** parameters always accept ISO 8601 (`2026-05-24` or `2026-05-24T10:00:00Z`). For common windows, accept named values too: `?created_at=today`, `?created_at=this_month`, `?created_at=last_30_days`. The server expands them server-side.

**Per-resource declared filters.** Every list endpoint declares its filterable fields in the OpenAPI spec via individual parameters. This is verbose but it's also the only way clients get autocompletion and the only way Spectral can verify nothing slips through unspecced.

```yaml
parameters:
  - $ref: '#/components/parameters/Page'
  - $ref: '#/components/parameters/Limit'
  - $ref: '#/components/parameters/Sort'
  - name: status
    in: query
    schema:
      type: string
      enum: [active, pending, expired, terminated]
  - name: rent_gte
    in: query
    schema: { type: number }
  - name: tenant_id
    in: query
    schema: { type: string, format: uuid }
```

**What to avoid.** Don't accept arbitrary JSON filter blobs in query strings (`?filter={"status":"active"}`) — they're unparseable in tooling, uncacheable, and a SQL-injection footgun. Don't support deeply nested logical operators (`AND`/`OR`/`NOT`) — if a client needs them, they need a `/searches` endpoint with a body, not a query string.

### 6.3 Sorting

One parameter, comma-separated, with `-` prefix for descending:

```
GET /leases?sort=created_at                    # ascending
GET /leases?sort=-created_at                   # descending
GET /leases?sort=-created_at,tenant_name       # multi-field
```

Each list endpoint declares its `sortable_fields` enum so Spectral can lint clients against typos:

```yaml
- name: sort
  in: query
  schema:
    type: string
    description: |
      Comma-separated list of fields. Prefix with `-` for descending.
      Sortable: created_at, updated_at, rent, status
```

Default sort should always be defined (typically `-created_at` so newest is first). Don't allow sorting by every field — only fields with database indexes, or you'll get a phone call the first time someone sorts by `description` on the leases table.

### 6.4 Sparse Fieldsets (Field Selection)

Many of the response payloads in this API are large because they're conservative defaults — `LeaseResponse` includes tenant details, property details, and ledger summaries because *some* client needs all of them. Let clients opt in with a `fields` parameter:

```
GET /leases?fields=id,status,start_date,end_date
GET /leases/{id}?fields=id,tenant,property.address
```

Dot notation allows reaching into nested objects. The server returns only the requested fields plus `id` (always). This reduces payload sizes on mobile and slow connections without forcing a proliferation of `LeaseSummary`/`LeaseDetail`/`LeaseListItem` schemas (Finding 12).

Don't combine with `expand` (below) — `fields` is for narrowing, `expand` is for widening.

### 6.5 Expansion (Embedding Related Resources)

The opposite of fieldsets: pull related resources into a single response to save round-trips.

```
GET /leases/{id}?expand=tenant,property
GET /leases?expand=tenant&status=active
```

Without `expand`, related resources appear as either an ID (`tenant_id: "..."`) or a reference object (`tenant: { id: "...", href: "/tenants/..." }`). With `expand`, the full resource is inlined. Hard-limit expansion to one level (no `expand=tenant.address.country`) — deeper graphs belong in a dedicated endpoint or GraphQL.

Each list endpoint declares its expandable relations:

```yaml
- name: expand
  in: query
  schema:
    type: string
    description: |
      Comma-separated list of relations to inline.
      Expandable: tenant, property, current_invoice
```

### 6.6 Full-Text Search (the `q` parameter)

For the 16 endpoints that currently use `POST /search`, the GET replacement gets one extra parameter:

```
GET /properties?q=oak+street&city=Stockton
GET /tenants?q=smith&sort=-created_at
```

`q` runs against a server-defined set of fields per resource (typically name, address, notes, IDs). It composes naturally with filters and sorting. The server picks the search backend (Postgres `tsvector`, Elasticsearch, Meilisearch — doesn't matter to the client).

If a search ever genuinely needs a structured body — geo polygons, complex boolean trees, vector embeddings — that's a different resource:

```
POST /searches/properties           → creates a search
GET  /searches/{id}                 → fetches results, paginated
```

This pattern is rare and shouldn't appear more than two or three times in the whole API.

### 6.7 Combined Example

All six conventions composing on one realistic request:

```
GET /payments
    ?status=completed,refunded
    &amount_gte=1000
    &created_at=last_30_days
    &q=stripe
    &sort=-created_at
    &fields=id,amount,status,created_at,tenant.name
    &expand=tenant
    &limit=50
    &cursor=eyJpZCI6Ii4uLiJ9
```

Every parameter here is declared once in `components.parameters` and referenced. A client SDK generated by `oapi-codegen` gets typed builders for all of it for free. A Spectral rule can verify every list endpoint references the right set.

### 6.8 Putting It in `components.parameters`

The whole point is to define these once. Sketch of what belongs in the revised spec:

```yaml
components:
  parameters:
    Page:           { name: page, in: query, schema: { type: integer, minimum: 1, default: 1 } }
    Limit:          { name: limit, in: query, schema: { type: integer, minimum: 1, maximum: 100, default: 25 } }
    Cursor:         { name: cursor, in: query, schema: { type: string } }
    CursorLimit:    { name: limit, in: query, schema: { type: integer, minimum: 1, maximum: 200, default: 50 } }
    Sort:           { name: sort, in: query, schema: { type: string } }
    Fields:         { name: fields, in: query, schema: { type: string } }
    Expand:         { name: expand, in: query, schema: { type: string } }
    Q:              { name: q, in: query, schema: { type: string } }
    CreatedAtGte:   { name: created_at_gte, in: query, schema: { type: string, format: date-time } }
    CreatedAtLte:   { name: created_at_lte, in: query, schema: { type: string, format: date-time } }
    UpdatedAtGte:   { name: updated_at_gte, in: query, schema: { type: string, format: date-time } }
    UpdatedAtLte:   { name: updated_at_lte, in: query, schema: { type: string, format: date-time } }

  schemas:
    PageMeta:
      type: object
      required: [page, limit, total_items, total_pages, has_next, has_prev]
      properties:
        page:        { type: integer }
        limit:       { type: integer }
        total_items: { type: integer }
        total_pages: { type: integer }
        has_next:    { type: boolean }
        has_prev:    { type: boolean }
    CursorMeta:
      type: object
      required: [limit, has_more]
      properties:
        limit:       { type: integer }
        next_cursor: { type: string, nullable: true }
        prev_cursor: { type: string, nullable: true }
        has_more:    { type: boolean }
```

Every list endpoint then becomes:

```yaml
/leases:
  get:
    parameters:
      - $ref: '#/components/parameters/Page'
      - $ref: '#/components/parameters/Limit'
      - $ref: '#/components/parameters/Sort'
      - $ref: '#/components/parameters/Fields'
      - $ref: '#/components/parameters/Q'
      - $ref: '#/components/parameters/CreatedAtGte'
      - $ref: '#/components/parameters/CreatedAtLte'
      - name: status
        in: query
        schema:
          type: string
          enum: [active, pending, expired, terminated]
      # ...resource-specific filters...
```

### 6.9 Enforcing It in CI

These conventions only hold if something checks them. A Spectral ruleset that fits this work:

- `list-endpoints-must-reference-pagination` — every `get` returning an array references either (`Page` + `Limit`) or (`Cursor` + `CursorLimit`).
- `list-endpoints-must-reference-sort` — every list endpoint references `Sort`.
- `filter-params-must-be-snake-case` — query parameter names match `^[a-z][a-z0-9_]*$`.
- `no-filter-blobs` — reject parameters named `filter` or `query` of type `object`.
- `list-responses-must-include-pagination-envelope` — response schemas for list endpoints reference `PageMeta` or `CursorMeta`.

Run on every PR. The spec stops drifting because it can't.

---

## 7. The Revised Specification

The accompanying file `openapi-revised.yaml` demonstrates the recommended pattern applied to the full surface of the API. It preserves every capability of v1.15.0 while applying the rules above. Key transformations encoded in the revised spec:

| Transformation | Before | After |
|---|---|---|
| State transitions | `POST /expenses/{id}/approve` | `PATCH /expenses/{id}` |
| Lease workflow | 5 action endpoints per lease | `PATCH` + `/transitions` sub-resource |
| Flattened nesting | `/owners/me/financial/advances/{id}/recoupments` | `/owner-advances/{id}/recoupments` |
| Tenant search | `POST /search/renters` | `GET /renters?q=…` |
| Reports merged | `/reports` + `/reporting` | `/reports` with sub-resources |
| Unit access | `/units`, `/properties/{id}/units` | `/properties/{id}/units` (canonical) |
| Casing | `{transferId}` and `{renter_id}` | `{transfer_id}` and `{renter_id}` (snake_case) |
| Errors | Missing on 96 operations | Shared `ErrorResponse` on all operations |
| Pagination | 3 styles | 1 style + cursor for high-volume collections |
| Tags | 111 | 28 |

The revised spec ships as a self-contained YAML file. It is shorter — by a significant margin — yet exposes the same set of business capabilities. You can diff it against v1.15.0 with `openapi-diff` to produce a complete change log automatically.

---

## 8. Closing Notes

Nothing in this review is a criticism of how the API got here. A spec that grows from a startup MVP to 35,000 lines is a spec that's been used — every endpoint was added because somebody needed it. The cleanup is an investment, not a rewrite, and the migration phases above are designed to let you cash that investment in over a quarter rather than a big-bang release.

If any of the recommendations would conflict with constraints I cannot see from the spec alone (mobile clients with hardcoded paths, partner integrations, data-residency rules, etc.), happy to revisit. The revised YAML is meant to be a reference, not an ultimatum.
