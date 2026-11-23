# API Standardization - Implementation Plan

**Created**: 2026-04-04
**Status**: APPROVED
**Progress Tracker**: [PROGRESS.md](./PROGRESS.md)
**Source Analysis**: [api-response-consistency-analysis.md](../api-response-consistency-analysis.md)

---

## 1. Objective

Bring the MAAGI backend API to production-grade consistency by standardizing:
1. **Pagination** — one pattern, one set of field names, full metadata on every list endpoint
2. **Response wrappers** — all handlers use `presentation.Send*Response()`, no direct `c.JSON()`
3. **Frontend alignment** — frontend adapters parse the new contracts correctly

Action verb refactoring (Section 4 of the analysis) is **deferred** to a future cycle.

---

## 2. Current State

| Area | Current | Target |
|------|---------|--------|
| Pagination consistency | 45% (5 patterns) | 95% (1 pattern) |
| Response wrapper compliance | 87% (78/86 files) | 95% |
| Frontend pagination parsing | Ad-hoc per module | Shared utility |
| Overall production readiness | 70% | 90%+ |

---

## 3. Phase 1: Pagination Standardization

**Priority**: CRITICAL | **Effort**: ~18h | **Target**: Week 1-2

### 3.1 The Standard

Every list endpoint in MAAGI will follow this contract:

**Request**:
```
GET /api/v1/{resource}?page=1&page_size=20&sort_by=created_at&sort_order=desc
```

| Parameter | Type | Default | Constraints |
|-----------|------|---------|-------------|
| `page` | int | 1 | min: 1 |
| `page_size` | int | 20 | min: 1, max: 100 |
| `sort_by` | string | endpoint-specific | optional |
| `sort_order` | string | `asc` | `asc` or `desc` |

**Response**:
```json
{
  "success": true,
  "message": "Owners retrieved successfully",
  "data": {
    "items": [ ... ],
    "total": 142,
    "page": 1,
    "page_size": 20,
    "total_pages": 8,
    "has_next": true,
    "has_previous": false
  }
}
```

### 3.2 Shared Helper Implementation

Create `internal/shared/presentation/pagination.go`:

```go
package presentation

import (
    "net/http"
    "github.com/gin-gonic/gin"
)

// PaginationParams binds and validates pagination query parameters.
type PaginationParams struct {
    Page     int `form:"page"`
    PageSize int `form:"page_size"`
}

// Defaults fills zero values with safe defaults and enforces the max.
func (p *PaginationParams) Defaults() {
    if p.Page < 1 {
        p.Page = 1
    }
    if p.PageSize < 1 {
        p.PageSize = 20
    }
    if p.PageSize > 100 {
        p.PageSize = 100
    }
}

// Offset returns the SQL OFFSET for the current page.
func (p PaginationParams) Offset() int {
    return (p.Page - 1) * p.PageSize
}

// PaginatedData is the standard pagination envelope placed inside `data`.
type PaginatedData struct {
    Items       interface{} `json:"items"`
    Total       int64       `json:"total"`
    Page        int         `json:"page"`
    PageSize    int         `json:"page_size"`
    TotalPages  int         `json:"total_pages"`
    HasNext     bool        `json:"has_next"`
    HasPrevious bool        `json:"has_previous"`
}

// NewPaginatedData builds a PaginatedData computing derived fields.
func NewPaginatedData(items interface{}, total int64, page, pageSize int) PaginatedData {
    totalPages := 0
    if pageSize > 0 {
        totalPages = int((total + int64(pageSize) - 1) / int64(pageSize))
    }
    return PaginatedData{
        Items:       items,
        Total:       total,
        Page:        page,
        PageSize:    pageSize,
        TotalPages:  totalPages,
        HasNext:     page < totalPages,
        HasPrevious: page > 1,
    }
}

// SendPaginatedResponse is the one-stop helper every list handler should call.
func SendPaginatedResponse(c *gin.Context, message string, items interface{}, total int64, page, pageSize int) {
    SendSuccessResponse(c, http.StatusOK, message, NewPaginatedData(items, total, page, pageSize))
}
```

### 3.3 Unit Test Spec

Create `internal/shared/presentation/pagination_test.go`:

```go
func TestPaginationParams_Defaults(t *testing.T) {
    tests := []struct {
        name     string
        input    PaginationParams
        expected PaginationParams
    }{
        {"zero values", PaginationParams{0, 0}, PaginationParams{1, 20}},
        {"negative page", PaginationParams{-1, 10}, PaginationParams{1, 10}},
        {"over max page_size", PaginationParams{1, 200}, PaginationParams{1, 100}},
        {"valid", PaginationParams{3, 50}, PaginationParams{3, 50}},
    }
    // ...
}

func TestNewPaginatedData(t *testing.T) {
    tests := []struct {
        name        string
        total       int64
        page        int
        pageSize    int
        totalPages  int
        hasNext     bool
        hasPrevious bool
    }{
        {"first of many", 100, 1, 20, 5, true, false},
        {"last page", 100, 5, 20, 5, false, true},
        {"middle page", 100, 3, 20, 5, true, true},
        {"single page", 5, 1, 20, 1, false, false},
        {"empty result", 0, 1, 20, 0, false, false},
        {"exact boundary", 40, 2, 20, 2, false, true},
    }
    // ...
}

func TestPaginationParams_Offset(t *testing.T) {
    // page=1 size=20 -> 0
    // page=3 size=20 -> 40
    // page=1 size=100 -> 0
}
```

### 3.4 Handler Migration Pattern

Before (example — owner handler):
```go
func (h *Handler) ListOwners(c *gin.Context) {
    page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
    pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
    // ...
    presentation.SendSuccessResponse(c, http.StatusOK, "Owners retrieved", OwnersResponse{
        Owners:   owners,
        Total:    total,
        Page:     page,
        PageSize: pageSize,
    })
}
```

After:
```go
func (h *Handler) ListOwners(c *gin.Context) {
    var pp presentation.PaginationParams
    if err := c.ShouldBindQuery(&pp); err != nil {
        presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid pagination parameters", err)
        return
    }
    pp.Defaults()
    // ...
    owners, total, err := h.service.ListOwners(ctx, tenantID, pp.PageSize, pp.Offset(), filters)
    // ...
    presentation.SendPaginatedResponse(c, "Owners retrieved successfully", owners, total, pp.Page, pp.PageSize)
}
```

### 3.5 Migration Order

Grouped by risk — high-traffic endpoints first, portal endpoints last.

| Priority | Endpoints | Current Pattern | Risk |
|----------|-----------|----------------|------|
| **P0** | `GET /owners`, `GET /properties`, `GET /rental/leases` | A (flat, missing fields) | HIGH — core agency views |
| **P0** | `GET /work-orders` | C (BROKEN — no metadata) | HIGH — data loss for clients |
| **P0** | `GET /invoices`, `GET /rental/payments` | B (total_count, has total_pages but missing has_next) | MEDIUM |
| **P1** | `GET /users`, `GET /engagements`, `GET /notifications` | A (flat, missing fields) | MEDIUM |
| **P1** | `GET /conversations`, `GET /tax-accounts`, `GET /documents` | Mixed | MEDIUM |
| **P1** | `GET /rental/renters`, `GET /maintenance/requests` | Varies | MEDIUM |
| **P2** | Owner portal endpoints (`/owners/me/*`) | E (gin.H with meta) | LOW — self-contained |
| **P2** | Renter portal endpoints (`/renter/*`) | E (gin.H with meta) | LOW — self-contained |
| **P2** | `GET /recurring-schedules` | D (nested meta, non-compliant wrapper) | LOW — addressed in Phase 2 too |

### 3.6 Integration Test Pattern

For each migrated endpoint, add or update an integration test:

```go
func TestListOwners_PaginationMetadata(t *testing.T) {
    // Setup: seed 25 owners for the test tenant

    // Act: GET /api/v1/owners?page=2&page_size=10
    resp := performAuthenticatedRequest(t, "GET", "/api/v1/owners?page=2&page_size=10", nil)

    // Assert: status
    assert.Equal(t, http.StatusOK, resp.Code)

    // Assert: wrapper
    var body map[string]interface{}
    json.Unmarshal(resp.Body.Bytes(), &body)
    assert.Equal(t, true, body["success"])

    // Assert: pagination metadata
    data := body["data"].(map[string]interface{})
    assert.Equal(t, float64(25), data["total"])
    assert.Equal(t, float64(2), data["page"])
    assert.Equal(t, float64(10), data["page_size"])
    assert.Equal(t, float64(3), data["total_pages"])
    assert.Equal(t, true, data["has_next"])
    assert.Equal(t, true, data["has_previous"])

    // Assert: items array
    items := data["items"].([]interface{})
    assert.Len(t, items, 10)
}

func TestListOwners_EmptyResult(t *testing.T) {
    // GET /api/v1/owners?page=1&page_size=20 (no owners seeded)
    // Assert: items=[], total=0, total_pages=0, has_next=false, has_previous=false
}

func TestListOwners_PageSizeCap(t *testing.T) {
    // GET /api/v1/owners?page=1&page_size=999
    // Assert: page_size capped to 100
}

func TestListOwners_InvalidPage(t *testing.T) {
    // GET /api/v1/owners?page=-1
    // Assert: page defaults to 1 (or returns 400)
}
```

---

## 4. Phase 2: Response Wrapper Compliance

**Priority**: HIGH | **Effort**: ~11h | **Target**: Week 2-3

### 4.1 Scope

Migrate 7 non-compliant handler files (284 `c.JSON()` calls total) to use `presentation.Send*Response()`.

| File | Path | `c.JSON()` | Effort |
|------|------|-----------|--------|
| recurring_schedule_handler | `internal/modules/financial/presentation/handlers/` | 60 | 3h |
| owners_properties_handler_v2 | `internal/modules/import/interfaces/http/handlers/` | 46 | 2h |
| notification_preferences_handler | `internal/modules/notifications/presentation/handlers/` | 26 | 1.5h |
| document_handler (rental) | `internal/modules/rental/api/handlers/` | 24 | 1.5h |
| payment_batch_handler | `internal/modules/owner/presentation/handlers/` | 20 | 1h |
| tenant_context_handler | `internal/modules/user/interfaces/http/` | 12 | 1h |
| commission_handler | `internal/modules/owner/presentation/handlers/` | 10 | 1h |

**Excluded**: `health_handlers.go` (86 calls) — health/diagnostic endpoints are acceptable as-is.

### 4.2 Migration Rules

1. **Success responses**: Replace `c.JSON(http.StatusOK, ...)` with `presentation.SendSuccessResponse(c, http.StatusOK, message, data)`
2. **Paginated responses**: Replace with `presentation.SendPaginatedResponse(c, message, items, total, page, pageSize)` (from Phase 1)
3. **Error responses**: Replace `c.JSON(http.StatusBad*, gin.H{"error": ...})` with `presentation.SendErrorResponse(c, status, message, err)` or `SendErrorResponseWithCode()`
4. **Custom types**: Remove file-local `SuccessResponse`, `ErrorResponse`, `ListSchedulesResponse` types — use shared `presentation` types
5. **Status codes**: Preserve original status codes (200, 201, 400, 401, 404, 500, etc.)

### 4.3 Testing

For each migrated file:

```go
// Unit test: verify response structure
func TestRecurringScheduleHandler_ListSchedules_ResponseWrapper(t *testing.T) {
    // Act
    resp := performRequest("GET", "/api/v1/financial/recurring-schedules?page=1&page_size=10")

    // Assert: standard wrapper
    var body map[string]interface{}
    json.Unmarshal(resp.Body.Bytes(), &body)
    assert.Equal(t, true, body["success"])
    assert.NotEmpty(t, body["message"])
    assert.NotNil(t, body["data"])

    // Assert: NO "meta" field at root (was the old pattern)
    assert.Nil(t, body["meta"])
}

// Unit test: verify error structure
func TestRecurringScheduleHandler_CreateSchedule_ValidationError(t *testing.T) {
    resp := performRequest("POST", "/api/v1/financial/recurring-schedules", invalidPayload)

    var body map[string]interface{}
    json.Unmarshal(resp.Body.Bytes(), &body)
    assert.NotEmpty(t, body["error"])
    assert.NotEmpty(t, body["message"])
}
```

### 4.4 Verification Script

After Phase 2 completion, run this grep to confirm zero remaining `c.JSON` in target files:

```bash
# Should return 0 matches (excluding health_handlers.go)
grep -rn 'c\.JSON(' \
  internal/modules/financial/presentation/handlers/recurring_schedule_handler.go \
  internal/modules/import/interfaces/http/handlers/owners_properties_handler_v2.go \
  internal/modules/notifications/presentation/handlers/notification_preferences_handler.go \
  internal/modules/rental/api/handlers/document_handler.go \
  internal/modules/owner/presentation/handlers/payment_batch_handler.go \
  internal/modules/user/interfaces/http/tenant_context_handler.go \
  internal/modules/owner/presentation/handlers/commission_handler.go \
  | wc -l
```

---

## 5. Phase 3: Frontend Alignment

**Priority**: HIGH | **Effort**: ~13h | **Target**: Week 4-5

### 5.1 Shared Pagination Parser

Create a TypeScript utility that all service adapters use:

```typescript
// src/utils/pagination.ts

export interface PaginatedResponse<T> {
  items: T[]
  total: number
  page: number
  page_size: number
  total_pages: number
  has_next: boolean
  has_previous: boolean
}

export interface PaginationParams {
  page?: number
  page_size?: number
  sort_by?: string
  sort_order?: 'asc' | 'desc'
}

/**
 * Extract paginated data from a standard API response.
 * Handles both new standard format and legacy formats for backward compatibility.
 */
export function parsePaginatedResponse<T>(responseData: any): PaginatedResponse<T> {
  // Standard format: data.items, data.total, ...
  if (responseData.items !== undefined) {
    return responseData as PaginatedResponse<T>
  }

  // Legacy: array of items at a known key (owners, properties, etc.)
  // Detect by checking for pagination fields at the same level
  const knownKeys = ['owners', 'properties', 'leases', 'invoices',
                     'payments', 'renters', 'work_orders', 'documents',
                     'conversations', 'notifications', 'engagements']
  for (const key of knownKeys) {
    if (Array.isArray(responseData[key])) {
      return {
        items: responseData[key],
        total: responseData.total ?? responseData.total_count ?? 0,
        page: responseData.page ?? 1,
        page_size: responseData.page_size ?? responseData.limit ?? 20,
        total_pages: responseData.total_pages ?? 0,
        has_next: responseData.has_next ?? false,
        has_previous: responseData.has_previous ?? false,
      }
    }
  }

  // Fallback: return as-is
  return responseData
}

export function buildPaginationQuery(params: PaginationParams): Record<string, string | number> {
  const query: Record<string, string | number> = {}
  if (params.page) query.page = params.page
  if (params.page_size) query.page_size = params.page_size
  if (params.sort_by) query.sort_by = params.sort_by
  if (params.sort_order) query.sort_order = params.sort_order
  return query
}
```

### 5.2 Service Adapter Updates

Each service adapter that calls a list endpoint must:

1. Use `buildPaginationQuery()` to construct query params
2. Use `parsePaginatedResponse<T>()` to parse the response
3. Return typed `PaginatedResponse<T>` to the store/component

### 5.3 E2E Test Plan

| Test Suite | Scope | Key Assertions |
|------------|-------|---------------|
| Owner portal lists | `/owners/me/payments`, `/owners/me/documents`, `/owners/me/messages` | Pagination controls visible, next/prev work, page count correct |
| Agency lists | `/owners`, `/properties`, `/leases`, `/renters` | Large dataset pagination, page size selector, boundary pages |
| Financial lists | `/invoices`, `/payments` | Pagination metadata displayed, total count matches |
| Maintenance lists | `/work-orders`, `/maintenance/requests` | Work orders now paginated (was broken), controls functional |
| Empty states | Any list with no data | "No items found" message, pagination hidden, no JS errors |

---

## 6. Phase 4: Action Verb Refactoring (DEFERRED)

Deferred to a future cycle. See [api-response-consistency-analysis.md](../api-response-consistency-analysis.md) Section 4.

When resumed, the scope includes:
- 8 process/generate endpoints to convert to resource-oriented URLs
- 4 resource hierarchy fixes (`/properties/owner/:id` -> `/owners/:id/properties`)
- 3-month backward compatibility period with deprecation headers
- Estimated effort: 8h

---

## 7. Risk Mitigation

### Breaking Change Risk

| Risk | Mitigation |
|------|-----------|
| Frontend breaks on new pagination structure | Phase 3 `parsePaginatedResponse` handles both old and new formats during transition |
| Mobile app / third-party consumers | No known external consumers; internal frontend is the only client |
| Partial rollout leaves mixed formats | Deploy Phase 1 (backend) and Phase 3 (frontend) together per module |
| Regression in existing tests | Run full `make test` and `npm run test:unit` after each handler migration |

### Rollback Plan

Each phase is independently deployable. If a phase causes issues:
1. Revert the handler changes (git revert)
2. Frontend `parsePaginatedResponse` handles both formats, so frontend changes are safe to keep
3. Pagination helper (`pagination.go`) is additive and has no side effects

---

## 8. Definition of Done

The API standardization effort is complete when:

- [ ] `grep -rn 'c\.JSON(' internal/modules/` returns only `health_handlers.go` matches
- [ ] Every `GET` list endpoint returns `total`, `page`, `page_size`, `total_pages`, `has_next`, `has_previous`
- [ ] Every list endpoint accepts `?page=N&page_size=N` query parameters
- [ ] `make test` passes with zero failures
- [ ] `npm run test:unit` passes with zero failures
- [ ] Playwright E2E suite passes for all list views
- [ ] [PROGRESS.md](./PROGRESS.md) shows all active phases at 100%
