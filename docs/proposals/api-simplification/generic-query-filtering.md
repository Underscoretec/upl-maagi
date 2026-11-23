# Generic Query, Filtering, Sorting & Search Framework

**Status:** Implemented (shared package) — piloting on `GET /api/v1/leases`
**Package:** `internal/shared/query` (+ `internal/shared/query/gormq`)
**Supersedes (per resource):** the per-resource `POST /:resource/search` endpoints (API simplification item 9)

## Revision History

| Date | Change |
| --- | --- |
| 2026-09-14 | Initial design + shared package (`query.Parse`, `BuildWhere`/`OrderBySQL`, `gormq.Apply`) |
| 2026-09-14 | Piloted on `GET /api/v1/leases`: wire cutover + **pgx read path** (`lease_pgx_reader.go`) using `BuildWhere`/`OrderBySQL`; `POST /leases/search` deprecated; validated end-to-end on the populated dev DB under `SET ROLE app_user` + RLS |

## 1. Problem

Every collection resource re-implemented its own list/filter plumbing two ways:

- a `GET /:resource` handler hand-pulling `c.Query("status")`, `c.Query("property_id")`, … with ad-hoc validation (or none), and
- a sibling `POST /:resource/search` endpoint taking a bespoke JSON body for the "richer" filters (ranges, multi-value, sort).

That is duplicated parsing, inconsistent parameter names, inconsistent (often missing) validation, two shapes of the same query, and a POST that is really a read (uncacheable, un-RESTful, invisible to `GET` tooling). It also multiplies the surface we have to migrate off GORM.

## 2. Goal

One resource-agnostic way to express *list + filter + sort + search + paginate* over a `GET`, declared per resource by a small allowlist, with **one** parser and **two** appliers (GORM today, pgx as modules finish the migration). Retire the `POST /search` twins.

## 3. Wire syntax (`op:value`)

All parameters ride on the query string of the collection `GET`:

```
GET /api/v1/leases
      ?page=2&page_size=50
      &status=in:active,pending      # IN list
      &monthly_rent=gte:150000       # operator:value
      &renter_name=like:diallo       # ILIKE %diallo%
      &property_id=<uuid>            # bare value ⇒ eq
      &start_date=gte:2026-01-01     # dates: RFC3339 or YYYY-MM-DD
      &sort=monthly_rent:desc,created_at
      &q=diallo                      # free-text across configured columns
```

- **Filter:** `field=value` (defaults to `eq`) or `field=op:value`.
- **Operators:** `eq, ne, gt, gte, lt, lte, like, in`. `in:` takes a comma list; `like:` is wrapped as `%value%` and matched with `ILIKE`.
- **Sort:** `sort=field[:asc|desc][,field2[:...]]`. Multiple terms allowed; default `asc`.
- **Search:** `q=` free text, `ILIKE`-OR'd across the resource's configured `SearchColumns`.
- **Pagination:** the existing `page` / `page_size` (`presentation.PaginationParams`, defaults page 1 / size 20, max 100).

Chosen over the alternatives (`filter[field][op]=`, RHS-colon `field=value|op`, or an RSQL/OData grammar) because `op:value` is the least typing for the common case, is trivially readable in a URL bar and logs, and needs no grammar/parser dependency — while still covering ranges and multi-value that previously forced a `POST` body.

## 4. Security boundary — the `FilterConfig` allowlist

The parser **never** trusts a field name, column, or operator from the request. Each resource declares a `FilterConfig`:

```go
cfg := query.FilterConfig{
    Fields: map[string]query.FieldConfig{
        "status":      {Column: "status", Type: query.TypeEnum, Ops: []query.Operator{query.OpEq, query.OpNe, query.OpIn}, EnumValues: []string{"active", "pending", "ended"}},
        "property_id": {Column: "property_id", Type: query.TypeUUID, Ops: []query.Operator{query.OpEq, query.OpIn}},
        "monthly_rent":{Column: "monthly_rent", Type: query.TypeFloat, Ops: []query.Operator{query.OpGt, query.OpGte, query.OpLt, query.OpLte}},
        "start_date":  {Column: "start_date", Type: query.TypeDate, Ops: []query.Operator{query.OpGte, query.OpLte}},
    },
    Sortable:      map[string]string{"created_at": "created_at", "monthly_rent": "monthly_rent"},
    SearchColumns: []string{"renter_name", "renter_code"},
    DefaultSort:   "created_at DESC",
}
```

Guarantees that follow from the allowlist:

- **Column injection is impossible.** The API field name is a map key; the DB column is a value the developer wrote. Request-supplied identifiers are only ever compared, never interpolated. Columns (which *are* interpolated, since they can't be placeholders) come exclusively from `FilterConfig`.
- **Values are always parameterized.** Both appliers bind values as `$N` / GORM `?` — never string-concatenated.
- **Per-field operators.** A `status` enum can allow `eq/ne/in` but not `gt`; a request for a disallowed op is a 400, not a silent no-op.
- **Typed + validated values.** `int/float/bool/uuid/date/enum` are converted and range/format-checked at parse time; a bad UUID or an out-of-set enum is a 400 with a specific message.

Unknown field params are simply ignored (forward-compatible), but a *known* field with a bad op/value/enum is rejected.

## 5. Architecture — driver-free core, two appliers

Layering is dictated by the persistence-abstraction guardrail (`internal/architecture/persistence_abstraction_test.go`): the app layer must not import `gorm` or `pgx`.

```
internal/shared/query/          # DRIVER-FREE — safe to import anywhere
  query.go   types + Parse(*gin.Context, FilterConfig) (ListQuery, error)
  sql.go     (ListQuery).BuildWhere(startArg) + (ListQuery).OrderBySQL()   ← pgx path (pure string/args)
internal/shared/query/gormq/    # GORM applier — isolated so `query` stays driver-free
  gormq.go   Apply(*gorm.DB, ListQuery) *gorm.DB
```

- `query` imports only `gin` + `presentation` (for `PaginationParams`). Handlers and services can hold a `ListQuery`/`FilterConfig` without pulling a driver in.
- **pgx path:** `where, args, next := q.BuildWhere(1)` returns a parameterized fragment (no leading `WHERE`), the ordered args, and the next placeholder index — the caller appends `LIMIT/OFFSET`. `q.OrderBySQL()` returns the `ORDER BY …`. Both interpolate only allowlisted columns.
- **GORM path:** `gormq.Apply(db, q)` chains `WHERE`/`ILIKE`/`ORDER BY`/`LIMIT/OFFSET`. `gormq.ApplyFilters(db, q)` alone builds the `COUNT` query so the total reflects the filter set, not the page.

As each resource's repository finishes its GORM→pgx migration, it swaps `gormq.Apply` for `BuildWhere`/`OrderBySQL`; the handler, `FilterConfig`, and wire contract are unchanged.

## 6. Handler shape

```go
func (h *LeaseHandler) ListLeases(c *gin.Context) {
    q, err := query.Parse(c, leaseFilterConfig)
    if err != nil {
        presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_QUERY", err.Error(), nil)
        return
    }
    rows, total, err := h.service.List(c.Request.Context(), q)   // service passes q to repo → gormq.Apply / BuildWhere
    if err != nil { /* ... */ }
    presentation.SendPaginatedResponse(c, rows, total, q.Pagination)
}
```

## 7. Rollout

1. **Land the shared package** (this change) with unit tests: parse/validate, `BuildWhere` placeholder accounting, `gormq` SQL shape (sqlmock dry-run). ✅
2. **Pilot on `GET /api/v1/leases`** — ✅ done. `leaseFilterConfig` covers status, property_id, renter_id, renter_code, `q`, sort. The repo read path was migrated to pgx (`lease_pgx_reader.go`, active when the RLS pilot pool is wired) — `BuildWhere`/`OrderBySQL` drive status/property_id/search/sort; the lease-party-aware `renter_id`/`renter_code` predicates are the resource-specific escape hatch (§8). Validated on the dev DB (SQL, grants, RLS, enrichment) and end-to-end over HTTP. Range/landlord criteria from `SearchLeases` are not yet on the GET (a follow-up — no client uses them).
3. **Deprecate `POST /leases/search` → `GET`** — ✅ done (shared `presentation.Deprecated`, Sunset 2027-03-15). rental leases/renters/rent-payments have 0 FE callers.
4. **Roll to the remaining resources** and deprecate each `POST /search`: property `properties` + `rentalListings`, maintenance ×3 (6 FE callers — migrate FE first), etc. Track under item 9 in `00-api-simplification-status.md`.
5. **Remove** each `POST /search` route registration one release after its 410 drop-off counter has been zero for the agreed window.

## 8. Non-goals / limitations

- **No cross-field boolean logic** (`OR` across different fields, nested groups). Multiple filters are `AND`-ed; the only `OR` is inside a single `in:` list and inside the `q` search group. Resources needing arbitrary boolean trees keep a bespoke handler — deliberately out of scope to keep the allowlist the whole security story.
- **No joins.** `SearchColumns`/`Column` are single-table identifiers. A filter that needs a joined column is expressed by mapping to a view column or a computed column in the resource's config, not by the framework.
- **Column identifiers are trusted developer input** — never build a `FilterConfig` from user data.
