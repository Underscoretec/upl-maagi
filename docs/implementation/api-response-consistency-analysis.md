# API Response Consistency Analysis

**Date**: October 27, 2025
**Last Updated**: April 4, 2026
**Scope**: All HTTP API endpoint responses in MAAGI backend
**Purpose**: Identify inconsistencies in response patterns and establish standardization plan

---

## Revision History

| Date | Version | Author | Changes |
|------|---------|--------|---------|
| 2025-10-27 | 1.0 | Claude | Initial analysis: response wrapper, RESTful design, error handling |
| 2026-04-04 | 2.0 | Claude | Full re-audit: pagination deep-dive, c.JSON quantification, action verb inventory, remediation plan with phases and timelines |

---

## Executive Summary

This document provides a systematic review of all API endpoint responses across the MAAGI backend codebase. The analysis reveals response pattern, pagination, and RESTful design gaps that must be addressed before production release.

**Key Findings (v2.0 - April 2026)**:

| Category | Score | Status |
|----------|-------|--------|
| Response Standardization | 87% | 78 handler files compliant, 8 files still use direct `c.JSON()` |
| Pagination Consistency | 45% | 5+ distinct patterns, missing metadata, inconsistent field names |
| Tenant Isolation | 98% | Multi-layer enforcement, excellent |
| Error Handling | 90% | Mostly `presentation.Send*Response()`, a few `c.JSON()` holdouts |
| RESTful Design | 70% | 85+ action verbs in URLs across all modules |

**Critical Gap**: Pagination is the single biggest consistency problem. No two modules use the same pagination structure, field names vary (`total` vs `total_count` vs `Total`; `limit` vs `page_size`), and several list endpoints return no pagination metadata at all.

---

## Section 1: Standard Response Pattern

### 1.1 The Official MAAGI Standard

Defined in `/internal/shared/presentation/errors.go`:

```go
// Success responses
presentation.SendSuccessResponse(c, statusCode, message, data)

// Error responses
presentation.SendErrorResponse(c, statusCode, message, err)
presentation.SendErrorResponseWithCode(c, statusCode, code, message, err)
presentation.ValidationErrorResponse(c, validationErrors)
```

### 1.2 Expected Response Structures

**Success Response:**
```json
{
  "success": true,
  "message": "Properties retrieved successfully",
  "data": { ... }
}
```

**Error Response:**
```json
{
  "error": "Bad Request",
  "message": "Invalid property ID",
  "details": "uuid: invalid UUID format",
  "code": "VALIDATION_ERROR"
}
```

### 1.3 Pagination Standard (RECOMMENDED)

All paginated list endpoints SHOULD return pagination metadata inside the `data` field:

```json
{
  "success": true,
  "message": "Resources retrieved successfully",
  "data": {
    "items": [...],
    "total": 100,
    "page": 1,
    "page_size": 20,
    "total_pages": 5,
    "has_next": true,
    "has_previous": false
  }
}
```

**Standard query parameters**: `?page=1&page_size=20` (defaults: page=1, page_size=20, max page_size=100)

---

## Section 2: Response Pattern Compliance by Module

### 2.1 Compliant Modules (using `presentation.Send*Response()`)

| Module | Handler Files | Compliance | Notes |
|--------|--------------|------------|-------|
| **Auth** | auth, magic_link, otp, passkey, tenant_switching, discovery, password_reset | 100% | All use presentation helpers |
| **Property** | property, unit, property_file, listing | 100% | Fixed since v1.0 |
| **Rental** | lease, renter, payment, prospect, settlement, lease_amendment, lease_transfer, renter_portal, renter_identity, lease_auto_renewal | 99% | document_handler.go is exception |
| **Financial** | invoice, payment, account, revenue, reporting | 95% | recurring_schedule_handler.go is exception |
| **Maintenance** | maintenance_request, work_order, preventive_maintenance, reporting, contractor, integration | 100% | All compliant |
| **Documents** | document, template, brand_settings, setup, file, file_serving, secure_file_serving | 100% | |
| **Messaging** | conversation, announcement, template | 100% | |
| **User** | user, role, team_invitation, user_preferences, user_activity, user_communication, onboarding_progress | 95% | tenant_context_handler is exception |
| **Owner** | owner, owner_portal, owner_financial, owner_group, agreement | 95% | commission, payment_batch handlers are exceptions |
| **Reporting** | kpi, dashboard, report, analytics | 100% | Exemplary |
| **Tax** | property_tax_account, consolidated_tax, tax_reports | 100% | |
| **Engagement** | engagement | 100% | |
| **Search** | search | 100% | |
| **Import** | import, import_v2 | 50% | owners_properties_handler_v2 non-compliant |
| **Notifications** | notification | 95% | notification_preferences is exception |
| **Tenant** | tenant, onboarding, regulatory_profile, system_admin | 100% | |
| **Sales** | sales_listing, sales_offer, sales_viewing | 100% | |

### 2.2 Non-Compliant Files (still using direct `c.JSON()`)

These 8 handler files bypass the standard wrapper and must be migrated:

| File | `c.JSON()` Count | Pattern Used | Priority |
|------|-----------------|-------------|----------|
| `health/health_handlers.go` | 86 | `c.JSON()` with `gin.H` | LOW (health endpoints) |
| `financial/recurring_schedule_handler.go` | 60 | `c.JSON()` with custom Response types | **CRITICAL** |
| `import/owners_properties_handler_v2.go` | 46 | `c.JSON()` with `gin.H` | HIGH |
| `notifications/notification_preferences_handler.go` | 26 | `c.JSON()` with `gin.H` | HIGH |
| `rental/api/document_handler.go` | 24 | `c.JSON()` with `gin.H` | HIGH |
| `owner/payment_batch_handler.go` | 20 | `c.JSON()` with `presentation.APIErrorResponse` struct | MEDIUM |
| `user/tenant_context_handler.go` | 12 | `c.JSON()` with `gin.H` | MEDIUM |
| `owner/commission_handler.go` | 10 | `c.JSON()` with `presentation.APIErrorResponse` struct | MEDIUM |

**Total non-compliant `c.JSON()` calls**: ~284 across 8 files
**Total compliant `presentation.Send*Response()` calls**: ~4,027 across 78 files

---

## Section 3: Pagination Deep-Dive

### 3.1 Current State: 5 Distinct Patterns

The backend has **no unified pagination standard**. Five incompatible patterns exist simultaneously:

#### Pattern A: Page + PageSize, Flat (No TotalPages)

**Used by**: Owner `ListOwners`, Property `ListProperties`, Rental `ListLeases`

```go
// Response:
{
  "owners": [...],
  "total": 150,       // or Total
  "page": 2,
  "page_size": 50     // or PageSize
}
// MISSING: total_pages, has_next, has_previous
```

**Query params**: `?page=2&page_size=50`

#### Pattern B: Page + PageSize + TotalPages (No has_next)

**Used by**: Financial `ListInvoices`, Rental `ListPayments`

```go
// Response:
{
  "invoices": [...],
  "total_count": 100,   // NOTE: "total_count" not "total"!
  "page": 1,
  "page_size": 20,
  "total_pages": 5
}
// MISSING: has_next, has_previous
```

**Query params**: `?page=1&page_size=20`

#### Pattern C: Offset + Limit, No Metadata

**Used by**: Maintenance `ListWorkOrders`

```go
// Response:
{
  "work_orders": [...]
}
// MISSING: ALL pagination metadata
```

**Query params**: `?offset=0&limit=20`

#### Pattern D: Nested `meta` Field

**Used by**: Financial `ListSchedules` (recurring_schedule_handler)

```go
// Response (non-compliant c.JSON):
{
  "success": true,
  "data": [...],
  "meta": {
    "page": 1,
    "limit": 20,        // NOTE: "limit" not "page_size"!
    "total": 45,
    "total_pages": 3
  }
}
```

**Query params**: `?page=1&limit=20`

#### Pattern E: Separate `meta` at Root Level

**Used by**: Owner Portal `GetPayments`, `GetDocuments`, `GetMessages`, `GetActivities`

```go
// Response (non-compliant c.JSON with gin.H):
{
  "success": true,
  "message": "...",
  "data": [...],
  "meta": {
    "total": 45,
    "page": 1,
    "limit": 20,
    "total_pages": 3,
    "has_next": true,
    "has_previous": false
  }
}
```

This is actually the **most complete pattern** but uses `gin.H` instead of `presentation.Send*Response()`.

### 3.2 Field Name Inconsistencies

| Concept | Variations Found | Standard |
|---------|-----------------|----------|
| Total count | `total`, `Total`, `total_count`, `TotalCount`, `count` | `total` |
| Page size | `page_size`, `PageSize`, `limit`, `Limit` | `page_size` |
| Current page | `page`, `Page` | `page` |
| Total pages | `total_pages`, `TotalPages` (or MISSING) | `total_pages` |
| Has next | `has_next`, `HasNext` (or MISSING) | `has_next` |
| Has previous | `has_previous`, `HasPrevious` (or MISSING) | `has_previous` |

### 3.3 Query Parameter Inconsistencies

| Module | Page Param | Size Param | Size Default | Size Max |
|--------|-----------|-----------|-------------|---------|
| Owner | `page` | `page_size` | 20 | 100 |
| Property | `page` | `limit` or `page_size` | 10 | 100 |
| Rental (leases) | `page` | `page_size` | 20 | 100 |
| Rental (payments) | `page` | `page_size` | 20 | 100 |
| Financial (invoices) | `page` | `page_size` | 10 | 100 |
| Financial (schedules) | `page` | `limit` | 20 | 100 |
| Maintenance | N/A | `limit` | 20 | 100 |
| Documents | `page` | `limit` | 20 | 100 |

### 3.4 Pagination Compliance by Endpoint

| Module | Endpoint | Params | Metadata | TotalPages | has_next | Status |
|--------|----------|--------|----------|-----------|---------|--------|
| Owner | `GET /owners` | page, page_size | total, page, page_size | NO | NO | INCOMPLETE |
| Property | `GET /properties` | page, limit | total, page, page_size | NO | NO | INCOMPLETE |
| Rental | `GET /rental/leases` | page, page_size | total, page, page_size | NO | NO | INCOMPLETE |
| Rental | `GET /rental/renters` | page, page_size | service-defined | ? | ? | UNCLEAR |
| Financial | `GET /invoices` | page, page_size | total_count, page, page_size, total_pages | YES | NO | PARTIAL |
| Financial | `GET /recurring-schedules` | page, limit | meta: total, page, limit, total_pages | YES | NO | NON-STANDARD |
| Maintenance | `GET /work-orders` | offset, limit | NONE | NO | NO | **BROKEN** |
| Maintenance | `GET /requests` | page, page_size | total, page, page_size, total_pages | YES | NO | PARTIAL |
| Documents | `GET /documents` | page, limit | total, page, limit, total_pages, has_next, has_previous | YES | YES | **BEST** |
| Owner Portal | `GET /owners/me/payments` | page, limit | meta: total, page, limit, total_pages, has_next, has_previous | YES | YES | COMPLETE (non-standard wrapper) |
| Owner Portal | `GET /owners/me/documents` | page, limit | meta: total, page, limit, total_pages, has_next, has_previous | YES | YES | COMPLETE (non-standard wrapper) |
| Owner Portal | `GET /owners/me/messages` | page, limit | meta: total, page, limit, total_pages, has_next, has_previous | YES | YES | COMPLETE (non-standard wrapper) |
| Messaging | `GET /conversations` | page, limit | total, page, page_size | NO | NO | INCOMPLETE |
| Notifications | `GET /notifications` | page, page_size | total, page, page_size, total_pages | YES | NO | PARTIAL |
| User | `GET /users` | page, page_size | total, page, page_size | NO | NO | INCOMPLETE |
| Engagement | `GET /engagements` | page, page_size | total, page, page_size | NO | NO | INCOMPLETE |
| Tax | `GET /tax-accounts` | page, page_size | total, page, page_size, total_pages | YES | NO | PARTIAL |
| Renter Portal | `GET /renter/payments` | page, page_size | meta: total, page, limit, total_pages, has_next, has_previous | YES | YES | COMPLETE (non-standard wrapper) |

---

## Section 4: Action Verbs in URLs

### 4.1 Full Inventory

85+ endpoints use action verbs in URLs. While some are acceptable (auth operations, complex state transitions), many could be converted to resource-oriented PATCH operations.

#### State Transition Actions (Acceptable - Document as convention)

These represent valid state machine transitions on resources:

| Module | Verb | Count | Examples |
|--------|------|-------|---------|
| Rental | sign, activate, terminate, cancel, renew, validate | 6 | `POST /leases/:id/sign` |
| Rental | approve, reject (amendments, transfers) | 6 | `POST /leases/:id/amendments/:amdId/approve` |
| Rental | verify, reject (renters, identity) | 8 | `POST /renters/:id/verify` |
| Maintenance | approve, reject, assign, cancel, suspend | 7 | `POST /requests/:id/approve` |
| Maintenance | activate, deactivate, suspend (contractors) | 3 | `POST /contractors/:id/activate` |
| Sales | publish, cancel, reject | 3 | `POST /listings/:id/publish` |
| Financial | send, cancel (invoices) | 2 | `POST /invoices/:id/send` |
| Messaging | publish, cancel (announcements) | 2 | `POST /announcements/:id/publish` |
| Messaging | activate, deactivate (templates) | 2 | `POST /templates/:id/activate` |
| Owner | send (statements), approve (expenses/adjustments) | 3 | `POST /statements/:id/send` |
| Tax | suspend, activate (accounts) | 2 | `POST /tax-accounts/:id/suspend` |
| Tenant | suspend, activate, reset | 3 | `POST /tenants/:id/suspend` |
| Engagement | activate | 1 | `POST /engagements/:id/activate` |
| Auth | activate | 1 | `POST /auth/activate` |

#### Process/Generate Actions (Should be refactored)

| Endpoint | Current | Recommended |
|----------|---------|-------------|
| `POST /documents/generate` | Action verb | `POST /documents` with type in body |
| `POST /properties/:id/codes/generate` | Action verb | `POST /properties/:id/codes` |
| `POST /owners/payment-waves/process` | Action verb | `POST /owners/payment-batches` |
| `POST /leases/:id/settlement/calculate` | Action verb | `GET /leases/:id/settlement-preview` |
| `POST /leases/:id/settlement/finalize` | Action verb | `POST /leases/:id/settlements` |
| `POST /reports/:id/execute` | Action verb | `POST /reports/:id/runs` |
| `POST /maintenance/reports/generate` | Action verb | `POST /maintenance/reports` |
| `POST /maintenance/reports/:id/export` | Action verb | `GET /maintenance/reports/:id?format=csv` |

#### Search Actions (Acceptable - Industry standard)

| Endpoint | Status |
|----------|--------|
| `POST /leases/search` | Acceptable for complex query bodies |
| `POST /renters/search` | Acceptable |
| `POST /properties/search` | Acceptable |
| `POST /payments/search` | Acceptable |
| `POST /work-orders/search` | Acceptable |
| `POST /contractors/search` | Acceptable |
| `POST /maintenance/requests/search` | Acceptable |
| `POST /sales-listings/search` | Acceptable |
| `POST /rental-listings/search` | Acceptable |

#### Other Verb Actions

| Endpoint | Current | Recommended |
|----------|---------|-------------|
| `POST /brand-settings/reset` | Action verb | `DELETE /brand-settings` (reset to defaults) |
| `POST /templates/:id/render` | Action verb | Acceptable (read-only transform) |
| `POST /templates/:id/duplicate` | Action verb | `POST /templates` with `source_id` in body |
| `POST /templates/:id/validate` | Action verb | Acceptable (read-only validation) |
| `POST /:id/preferences/reset` | Action verb | `DELETE /users/:id/preferences` |
| `PATCH /properties/:id/transfer` | Action verb | `PATCH /properties/:id` with `owner_id` in body |
| `POST /role-assignments/bulk` | Batch | Acceptable |
| `POST /work-orders/batch` | Batch | Acceptable |

### 4.2 RESTful Design: Resource Hierarchy Issues

| Current | Issue | Recommended |
|---------|-------|-------------|
| `GET /properties/owner/:owner_id` | Owner under properties | `GET /owners/:owner_id/properties` |
| `GET /properties/owner/:owner_id/stats` | Owner stats under properties | `GET /owners/:owner_id/property-stats` |
| `PUT /owners/expenses/:expense_id/approve` | Missing owner scope | `PUT /owners/:owner_id/expenses/:expense_id` with status in body |
| `PUT /owners/adjustments/:adjustment_id/approve` | Missing owner scope | `PUT /owners/:owner_id/adjustments/:adjustment_id` with status in body |

---

## Section 5: Tenant Isolation Assessment

**Score: 98% - Excellent**

### 5.1 Multi-Layer Enforcement

1. **Middleware**: `TenantContextMiddleware()` + `DataAccessMiddleware()` inject and enforce `tenant_id`
2. **Handler**: Explicit `c.Get("tenant_id")` extraction and validation
3. **Database**: Row-Level Security (RLS) in GORM context

### 5.2 Minor Gaps

- Health endpoints (`health_handlers.go`) operate without tenant context - **acceptable** for system health
- Import bulk handlers (`owners_properties_handler_v2.go`) should be verified for tenant scoping in batch operations

---

## Section 6: Remediation Plan

### Phase 1: Pagination Standardization (CRITICAL - Week 1-2)

**Goal**: Establish and enforce a single pagination standard across ALL list endpoints.

#### Step 1.1: Create Shared Pagination Helper

Add to `/internal/shared/presentation/errors.go`:

```go
// PaginationParams standardizes pagination query parameters
type PaginationParams struct {
    Page     int `form:"page" binding:"min=1"`
    PageSize int `form:"page_size" binding:"min=1,max=100"`
}

func (p *PaginationParams) SetDefaults() {
    if p.Page == 0 { p.Page = 1 }
    if p.PageSize == 0 { p.PageSize = 20 }
    if p.PageSize > 100 { p.PageSize = 100 }
}

func (p *PaginationParams) Offset() int {
    return (p.Page - 1) * p.PageSize
}

// PaginatedData wraps list results with pagination metadata
type PaginatedData struct {
    Items       interface{} `json:"items"`
    Total       int64       `json:"total"`
    Page        int         `json:"page"`
    PageSize    int         `json:"page_size"`
    TotalPages  int         `json:"total_pages"`
    HasNext     bool        `json:"has_next"`
    HasPrevious bool        `json:"has_previous"`
}

func NewPaginatedData(items interface{}, total int64, page, pageSize int) PaginatedData {
    totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))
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

// SendPaginatedResponse sends a standardized paginated success response
func SendPaginatedResponse(c *gin.Context, message string, items interface{}, total int64, page, pageSize int) {
    SendSuccessResponse(c, http.StatusOK, message, NewPaginatedData(items, total, page, pageSize))
}
```

#### Step 1.2: Migrate Endpoints (by priority)

| Priority | Endpoints | Effort |
|----------|-----------|--------|
| P0 | `GET /owners`, `GET /properties`, `GET /rental/leases`, `GET /rental/renters` | 4h |
| P0 | `GET /invoices`, `GET /payments`, `GET /work-orders` (broken!) | 3h |
| P1 | `GET /users`, `GET /engagements`, `GET /conversations`, `GET /notifications` | 3h |
| P1 | `GET /tax-accounts`, `GET /recurring-schedules`, `GET /documents` | 2h |
| P2 | All owner portal paginated endpoints (`/owners/me/*`) | 4h |
| P2 | All renter portal paginated endpoints (`/renter/*`) | 2h |

**Total estimated effort**: 18 hours

#### Step 1.3: Standard Query Parameters

All list endpoints MUST accept:

```
?page=1          # Page number (default: 1, min: 1)
&page_size=20    # Items per page (default: 20, min: 1, max: 100)
&sort_by=name    # Sort field (optional, endpoint-specific)
&sort_order=asc  # Sort direction: asc|desc (default: asc)
```

Endpoints currently using `limit`/`offset` MUST be migrated to `page`/`page_size`.

### Phase 2: Response Wrapper Compliance (HIGH - Week 2-3)

**Goal**: Migrate all 8 non-compliant handler files to use `presentation.Send*Response()`.

| File | `c.JSON()` calls | Effort | Notes |
|------|-----------------|--------|-------|
| `recurring_schedule_handler.go` | 60 | 3h | Has custom Response types to replace |
| `owners_properties_handler_v2.go` | 46 | 2h | Import bulk handler |
| `notification_preferences_handler.go` | 26 | 1.5h | Uses `gin.H` throughout |
| `rental/api/document_handler.go` | 24 | 1.5h | Uses `gin.H` throughout |
| `payment_batch_handler.go` | 20 | 1h | Already uses `presentation.APIErrorResponse` struct |
| `tenant_context_handler.go` | 12 | 1h | |
| `commission_handler.go` | 10 | 1h | Already uses `presentation.APIErrorResponse` struct |
| `health_handlers.go` | 86 | LOW | Health endpoints acceptable as-is |

**Total estimated effort**: 11 hours (excluding health handlers)

### Phase 3: RESTful Route Refactoring (MEDIUM - Week 3-4)

**Goal**: Refactor process/generate action verbs and fix resource hierarchy issues.

#### 3.1: Resource Hierarchy Fixes

| Change | Files | Effort |
|--------|-------|--------|
| `GET /properties/owner/:id` -> `GET /owners/:id/properties` | property_routes.go, property_handler.go | 2h |
| `GET /properties/owner/:id/stats` -> `GET /owners/:id/property-stats` | property_routes.go, property_handler.go | 1h |
| Add deprecation headers to old routes | middleware | 1h |

#### 3.2: Action Verb Refactoring

| Change | Files | Effort |
|--------|-------|--------|
| `POST /documents/generate` -> `POST /documents` | document routes + handler | 1h |
| `POST /payment-waves/process` -> `POST /payment-batches` | owner routes + handler | 1h |
| `POST /reports/:id/execute` -> `POST /reports/:id/runs` | reporting routes + handler | 1h |
| `POST /maintenance/reports/generate` -> `POST /maintenance/reports` | maintenance routes + handler | 1h |

**Total estimated effort**: 8 hours

#### 3.3: Backward Compatibility

All route changes MUST maintain old endpoints with deprecation headers for 3 months:

```go
c.Header("Deprecation", "true")
c.Header("Sunset", "2026-07-04")
c.Header("Link", "</api/v1/owners/:id/properties>; rel=\"successor-version\"")
```

### Phase 4: Frontend Alignment (HIGH - Week 4-5)

**Goal**: Update all frontend service adapters to match new pagination contracts.

| Area | Changes | Effort |
|------|---------|--------|
| API client pagination parsing | Standardize response parsing | 2h |
| Owner portal services | Update pagination field names | 3h |
| Renter portal services | Update pagination field names | 2h |
| Dashboard/reporting services | Update list endpoint calls | 2h |
| E2E test updates | Validate pagination in all flows | 4h |

**Total estimated effort**: 13 hours

---

## Section 7: Overall Remediation Timeline

| Phase | Scope | Priority | Effort | Target |
|-------|-------|----------|--------|--------|
| **Phase 1** | Pagination standardization | CRITICAL | 18h | Week 1-2 |
| **Phase 2** | Response wrapper compliance | HIGH | 11h | Week 2-3 |
| **Phase 3** | RESTful route refactoring | MEDIUM | 8h | Week 3-4 |
| **Phase 4** | Frontend alignment | HIGH | 13h | Week 4-5 |
| **Total** | | | **50h** | **5 weeks** |

---

## Section 8: Production Readiness Scorecard

### Current State (April 2026)

| Category | Score | Target | Gap |
|----------|-------|--------|-----|
| Response wrapper compliance | 87% | 95% | 8 handler files |
| Pagination consistency | 45% | 90% | 5 patterns -> 1 |
| Pagination metadata completeness | 30% | 100% | Most endpoints missing has_next/total_pages |
| Query parameter consistency | 50% | 100% | page_size vs limit vs offset |
| RESTful URL design | 70% | 85% | 8 process/generate verbs to fix |
| Resource hierarchy | 90% | 95% | 4 endpoints to restructure |
| Tenant isolation | 98% | 99% | Minor verification needed |
| Error handling | 90% | 95% | Align with `SendErrorResponse()` |
| **Overall** | **70%** | **90%** | **Phase 1-4 required** |

### After Remediation (Target)

| Category | Target Score |
|----------|-------------|
| Response wrapper compliance | 95% |
| Pagination consistency | 95% |
| Pagination metadata completeness | 100% |
| Query parameter consistency | 100% |
| RESTful URL design | 85% |
| Resource hierarchy | 95% |
| Tenant isolation | 99% |
| Error handling | 95% |
| **Overall** | **95%** |

---

## Appendix A: Non-Compliant Handler File Details

### A.1 `recurring_schedule_handler.go` (60 `c.JSON()` calls)

**Path**: `internal/modules/financial/presentation/handlers/recurring_schedule_handler.go`

Uses custom `SuccessResponse`, `ErrorResponse`, `ListSchedulesResponse` types with `PaginationMeta` nested in `meta` field. Must be refactored to use `presentation.Send*Response()` and `SendPaginatedResponse()`.

### A.2 `owners_properties_handler_v2.go` (46 `c.JSON()` calls)

**Path**: `internal/modules/import/interfaces/http/handlers/owners_properties_handler_v2.go`

Bulk import handler using `gin.H` directly. Heavily non-compliant.

### A.3 `notification_preferences_handler.go` (26 `c.JSON()` calls)

**Path**: `internal/modules/notifications/presentation/handlers/notification_preferences_handler.go`

Uses `gin.H` with inline `"success": true` wrapper - close to standard but bypasses helper functions.

### A.4 `rental/api/document_handler.go` (24 `c.JSON()` calls)

**Path**: `internal/modules/rental/api/handlers/document_handler.go`

Simple `gin.H` objects with minimal error structure. Missing standard error codes.

### A.5 `payment_batch_handler.go` (20 `c.JSON()` calls)

**Path**: `internal/modules/owner/presentation/handlers/payment_batch_handler.go`

Mix of `c.JSON()` with `presentation.APIErrorResponse` struct (close) and `gin.H` for success responses.

### A.6 `commission_handler.go` (10 `c.JSON()` calls)

**Path**: `internal/modules/owner/presentation/handlers/commission_handler.go`

Uses `c.JSON()` with `presentation.APIErrorResponse` for errors but raw objects for success.

### A.7 `tenant_context_handler.go` (12 `c.JSON()` calls)

**Path**: `internal/modules/user/interfaces/http/tenant_context_handler.go`

Uses `gin.H` directly throughout.

### A.8 `health_handlers.go` (86 `c.JSON()` calls)

**Path**: `internal/modules/health/interfaces/http/health_handlers.go`

Health/diagnostic endpoints - lowest priority for standardization.

---

## Appendix B: Complete Action Verb Inventory

See Section 4 above for the full inventory of 85+ action verb endpoints, categorized by:
- **State transitions** (acceptable, document as convention): 47 endpoints
- **Process/generate** (should refactor): 8 endpoints
- **Search** (acceptable, industry standard): 9 endpoints
- **Other** (case-by-case): 8 endpoints
- **Bulk/batch** (acceptable): 4 endpoints

---

## Appendix C: Pagination Migration Checklist

For each list endpoint, verify after migration:

- [ ] Accepts `page` and `page_size` query parameters
- [ ] Defaults: page=1, page_size=20
- [ ] Max page_size=100 enforced
- [ ] Response uses `presentation.SendPaginatedResponse()`
- [ ] Response includes: `total`, `page`, `page_size`, `total_pages`, `has_next`, `has_previous`
- [ ] Items wrapped in `items` key (or module-specific key like `"owners"`)
- [ ] Empty result returns `items: []` with `total: 0`
- [ ] Frontend adapter updated to parse new structure
- [ ] Integration test validates pagination metadata

---

**Document Version**: 2.0
**Last Updated**: 2026-04-04
**Authors**: Claude (API Cleanup Project - v1.0 Oct 2025, v2.0 Apr 2026)
