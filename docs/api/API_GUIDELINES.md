# MAAGI API Design Guidelines

**Version:** 1.0
**Last Updated:** 2025-11-15
**Status:** Official Standard
**Scope:** All HTTP API endpoints in MAAGI backend

---

## Table of Contents

1. [Introduction](#introduction)
2. [Response Standards](#response-standards)
3. [Error Handling](#error-handling)
4. [RESTful Design Principles](#restful-design-principles)
5. [Pagination](#pagination)
6. [Authentication & Authorization](#authentication--authorization)
7. [HTTP Status Codes](#http-status-codes)
8. [Validation](#validation)
9. [Dates & Timezones](#dates--timezones)
10. [Documentation](#documentation)
11. [Code Review Checklist](#code-review-checklist)

---

## Introduction

### Purpose

This document establishes the official API design standards for the MAAGI real estate management system. All new API endpoints MUST follow these guidelines, and existing endpoints SHOULD be migrated to compliance during maintenance cycles.

### Philosophy

- **Consistency Over Convention**: Predictable patterns reduce cognitive load
- **Developer Experience First**: Clear, self-documenting APIs
- **Security by Default**: Tenant isolation and proper authorization
- **Domain-Driven Design**: Business logic drives API structure
- **Backward Compatibility**: Changes must not break existing clients

### Compliance Level

- ✅ **MUST**: Mandatory requirement (non-negotiable)
- ⚠️ **SHOULD**: Strongly recommended (exceptions require justification)
- 💡 **MAY**: Optional enhancement (use when beneficial)

---

## Response Standards

### Standard Response Wrapper

**MUST** use the standardized response wrappers defined in `/internal/shared/presentation/errors.go`.

#### Success Response Structure

```go
type SuccessResponse struct {
    Success bool        `json:"success"`
    Message string      `json:"message,omitempty"`
    Data    interface{} `json:"data,omitempty"`
}
```

**Example:**
```json
{
  "success": true,
  "message": "Property created successfully",
  "data": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "name": "Sunset Apartments",
    "address": "123 Main St"
  }
}
```

#### Helper Function

**MUST** use the standard helper:

```go
presentation.SendSuccessResponse(c, http.StatusOK, "Resource retrieved successfully", data)
```

**DO NOT** use:
- ❌ `c.JSON(http.StatusOK, data)` - Missing wrapper
- ❌ `c.JSON(http.StatusOK, gin.H{"success": true, "data": data})` - Manual construction
- ❌ Custom `respondWithJSON()` functions - Creates inconsistency

### Empty/No Content Responses

For operations that don't return data:

**MUST** use `http.StatusNoContent` (204) for DELETE operations:
```go
c.Status(http.StatusNoContent)
```

**SHOULD** use wrapped response for other operations:
```go
presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", nil)
```

### Single Resource vs Collection

**Single Resource:**
```json
{
  "success": true,
  "message": "Property retrieved successfully",
  "data": {
    "id": "...",
    "name": "..."
  }
}
```

**Collection (non-paginated):**
```json
{
  "success": true,
  "message": "Properties retrieved successfully",
  "data": {
    "properties": [...],
    "count": 5
  }
}
```

---

## Error Handling

### Standard Error Response Structure

```go
type APIErrorResponse struct {
    Error   string      `json:"error"`
    Message string      `json:"message,omitempty"`
    Details interface{} `json:"details,omitempty"`
    Code    string      `json:"code,omitempty"`
}
```

**Example:**
```json
{
  "error": "Bad Request",
  "message": "Invalid property ID",
  "details": "uuid: incorrect UUID length: abc123",
  "code": "INVALID_PROPERTY_ID"
}
```

### Error Response Helpers

**MUST** use one of these standard helpers:

#### Basic Error Response
```go
presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid input", err)
```

#### Error with Code
```go
presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
    "INVALID_PROPERTY_ID", "Property ID is invalid", err)
```

#### Validation Error
```go
presentation.ValidationErrorResponse(c, validationErrors)
```

### Error Handling Decision Tree

```
Request Validation Failed?
  └─> 400 + presentation.ValidationErrorResponse(c, errors)

Resource Not Found?
  └─> 404 + presentation.SendErrorResponse(c, 404, "Resource not found", nil)

User Not Authenticated?
  └─> 401 + presentation.SendErrorResponse(c, 401, "User not authenticated", nil)

User Lacks Permission?
  └─> 403 + presentation.SendErrorResponse(c, 403, "Access denied", nil)

Business Rule Violation (Domain Error)?
  └─> 409 + presentation.SendErrorResponseWithCode(c, 409, domainErr.Type, domainErr.Message, nil)

Duplicate Resource?
  └─> 409 + presentation.SendErrorResponse(c, 409, "Resource already exists", nil)

Service/Database Error?
  └─> 500 + presentation.SendErrorResponse(c, 500, "Failed to {action}", err)
```

### Domain Error Handling Pattern

**SHOULD** check for domain errors and map appropriately:

```go
if domainErr, ok := err.(*sharedDomain.DomainError); ok {
    presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
        string(domainErr.Type), domainErr.Message, nil)
    return
}
```

### Service Error Handling Pattern

**SHOULD** use switch statements for known service errors:

```go
switch err {
case services.ErrResourceNotFound:
    presentation.SendErrorResponse(c, http.StatusNotFound,
        "Resource not found", nil)
    return
case services.ErrConflict:
    presentation.SendErrorResponse(c, http.StatusConflict,
        "Resource already exists", nil)
    return
case services.ErrUnauthorized:
    presentation.SendErrorResponse(c, http.StatusUnauthorized,
        "User not authenticated", nil)
    return
default:
    presentation.SendErrorResponse(c, http.StatusInternalServerError,
        "Failed to process request", err)
    return
}
```

### Security Considerations

**MUST NOT** expose internal error details in production:
- Database connection strings
- Stack traces
- Internal service names
- File paths

**SHOULD** log full error details server-side but return sanitized messages to clients.

---

## RESTful Design Principles

### Resource Naming

**MUST** use plural nouns for resources:
- ✅ `/api/v1/properties`
- ❌ `/api/v1/property`

**MUST** use kebab-case for multi-word resources:
- ✅ `/api/v1/work-orders`
- ❌ `/api/v1/workOrders` or `/api/v1/work_orders`

**SHOULD** keep URLs short and intuitive:
- ✅ `/api/v1/properties/:id/images`
- ❌ `/api/v1/properties/:id/property-images-and-photos`

### Resource Hierarchy

**MUST** reflect parent-child relationships in URL structure:

✅ **Correct:**
```
GET  /api/v1/owners/:owner_id/properties
GET  /api/v1/properties/:property_id/images
POST /api/v1/properties/:property_id/documents
```

❌ **Incorrect:**
```
GET  /api/v1/properties/owner/:owner_id  # Owner is parent, not child
GET  /api/v1/properties/:id/owner/stats  # Stats belong to owner, not property
```

### HTTP Methods

**MUST** use standard HTTP methods correctly:

| Method | Purpose | Idempotent | Example |
|--------|---------|------------|---------|
| GET | Retrieve resource(s) | ✅ Yes | `GET /api/v1/properties/:id` |
| POST | Create new resource | ❌ No | `POST /api/v1/properties` |
| PUT | Replace entire resource | ✅ Yes | `PUT /api/v1/properties/:id` |
| PATCH | Partial update | ❌ No | `PATCH /api/v1/properties/:id/status` |
| DELETE | Remove resource | ✅ Yes | `DELETE /api/v1/properties/:id` |

### Action-Based URLs

**SHOULD AVOID** action verbs in URLs. Use HTTP methods instead.

❌ **Avoid:**
```
POST /api/v1/statements/generate
POST /api/v1/statements/:id/send
POST /api/v1/payment-waves/process
```

✅ **Prefer:**
```
POST  /api/v1/statements              # Generate = Create
PATCH /api/v1/statements/:id          # Send = Update status
POST  /api/v1/payment-batches         # Process = Create batch
```

**MAY** use action verbs for:
- Complex operations that don't fit CRUD model
- Calculations or analytics
- Workflow transitions

✅ **Acceptable:**
```
POST /api/v1/properties/:id/validate
POST /api/v1/leases/:id/renew
POST /api/v1/reports/generate
```

### Query Parameters

**MUST** use query parameters for filtering, sorting, and pagination:

```
GET /api/v1/properties?status=active&city=Montreal&page=2&limit=20&sort=-created_at
```

**Common query parameters:**
- `page`, `limit`, `offset` - Pagination
- `sort` - Sorting (prefix with `-` for descending)
- `filter[field]` - Filtering by field
- `search`, `q` - Full-text search
- `include` - Relationship expansion

**MUST NOT** use query parameters for resource identification:
- ❌ `/api/v1/properties?id=123` (use path param instead)

### Versioning

**MUST** include API version in URL:
```
/api/v1/properties
/api/v2/properties  # Future version
```

**MUST NOT** version individual endpoints within a version.

---

## Pagination

### Standard Pagination Pattern

**MUST** include pagination metadata in `data` field for paginated endpoints:

```json
{
  "success": true,
  "message": "Properties retrieved successfully",
  "data": {
    "properties": [...],
    "total": 100,
    "page": 1,
    "limit": 20,
    "total_pages": 5,
    "has_next": true,
    "has_previous": false
  }
}
```

### Pagination Parameters

**MUST** support these query parameters:

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `page` | integer | 1 | Current page number (1-indexed) |
| `limit` | integer | 20 | Items per page |
| `offset` | integer | 0 | Alternative to page (0-indexed) |

**Example:**
```
GET /api/v1/properties?page=2&limit=50
GET /api/v1/properties?offset=50&limit=50
```

### Pagination Response Fields

**MUST** include in paginated responses:

```go
type PaginatedData struct {
    Items       interface{} `json:"items"`        // or specific name like "properties"
    Total       int64       `json:"total"`        // Total number of items
    Page        int         `json:"page"`         // Current page number
    Limit       int         `json:"limit"`        // Items per page
    TotalPages  int         `json:"total_pages"`  // Total number of pages
    HasNext     bool        `json:"has_next"`     // Whether next page exists
    HasPrevious bool        `json:"has_previous"` // Whether previous page exists
}
```

### Empty Results

**MUST** return empty array for no results, not null:

```json
{
  "success": true,
  "message": "Properties retrieved successfully",
  "data": {
    "properties": [],
    "total": 0,
    "page": 1,
    "limit": 20,
    "total_pages": 0,
    "has_next": false,
    "has_previous": false
  }
}
```

---

## Authentication & Authorization

### Context Extraction

**MUST** extract tenant and user IDs from JWT context:

```go
// Extract tenant ID (CRITICAL for tenant isolation)
tenantIDValue, exists := c.Get("tenant_id")
if !exists {
    presentation.SendErrorResponse(c, http.StatusUnauthorized,
        "Tenant ID not found in context", nil)
    return
}

tenantID, ok := tenantIDValue.(domain.ID)
if !ok {
    presentation.SendErrorResponse(c, http.StatusInternalServerError,
        "Invalid tenant ID type", nil)
    return
}

// Extract user ID
userIDValue, exists := c.Get("user_id")
if !exists {
    presentation.SendErrorResponse(c, http.StatusUnauthorized,
        "User ID not found in context", nil)
    return
}

userID, ok := userIDValue.(domain.ID)
if !ok {
    presentation.SendErrorResponse(c, http.StatusInternalServerError,
        "Invalid user ID type", nil)
    return
}
```

### Tenant Isolation

**MUST** always scope queries by tenant ID:

```go
// Correct
properties, err := h.propertyService.GetByTenantID(ctx, tenantID, filters)

// Incorrect - Security vulnerability!
properties, err := h.propertyService.GetAll(ctx, filters)
```

### Permission Checking

**SHOULD** check permissions before operations:

```go
hasPermission, err := h.authService.CheckPermission(ctx, userID,
    "properties:write")
if err != nil || !hasPermission {
    presentation.SendErrorResponse(c, http.StatusForbidden,
        "Access denied", nil)
    return
}
```

---

## HTTP Status Codes

### Success Codes

| Code | Status | Usage |
|------|--------|-------|
| 200 | OK | Successful GET, PUT, PATCH |
| 201 | Created | Successful POST (resource created) |
| 204 | No Content | Successful DELETE |

### Client Error Codes

| Code | Status | Usage |
|------|--------|-------|
| 400 | Bad Request | Invalid input, validation failure |
| 401 | Unauthorized | Missing or invalid authentication |
| 403 | Forbidden | Valid auth but insufficient permissions |
| 404 | Not Found | Resource doesn't exist |
| 409 | Conflict | Resource already exists, business rule violation |
| 422 | Unprocessable Entity | Valid syntax but semantic errors |
| 429 | Too Many Requests | Rate limiting |

### Server Error Codes

| Code | Status | Usage |
|------|--------|-------|
| 500 | Internal Server Error | Unexpected server error |
| 502 | Bad Gateway | Upstream service failure |
| 503 | Service Unavailable | Temporary service outage |
| 504 | Gateway Timeout | Upstream service timeout |

### Status Code Guidelines

**MUST** use 400 for:
- Invalid UUID format
- Missing required fields
- Invalid enum values
- Type conversion errors

**MUST** use 401 for:
- Missing JWT token
- Expired token
- Invalid token signature

**MUST** use 403 for:
- User lacks required role
- User lacks required permission
- Operation violates tenant isolation

**MUST** use 404 for:
- Resource ID not found
- Endpoint doesn't exist

**MUST** use 409 for:
- Duplicate resource (e.g., email already exists)
- Business rule violation (e.g., can't delete property with active leases)
- Optimistic locking conflicts

**MUST** use 500 for:
- Database connection failures
- Unexpected errors
- Third-party service failures

---

## Validation

### Request Validation

**MUST** validate request body before processing:

```go
var req CreatePropertyRequest
if err := c.ShouldBindJSON(&req); err != nil {
    presentation.SendErrorResponse(c, http.StatusBadRequest,
        "Invalid request payload", err)
    return
}
```

### Field Validation

**SHOULD** use struct tags for basic validation:

```go
type CreatePropertyRequest struct {
    Name    string `json:"name" binding:"required,min=1,max=255"`
    Address string `json:"address" binding:"required"`
    Type    string `json:"type" binding:"required,oneof=apartment house condo"`
    Price   float64 `json:"price" binding:"required,gt=0"`
}
```

### Business Validation

**MUST** perform business validation in domain layer:

```go
// In handler
property, err := h.propertyService.CreateProperty(ctx, cmd)
if err != nil {
    if domainErr, ok := err.(*domain.DomainError); ok {
        presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
            string(domainErr.Type), domainErr.Message, nil)
        return
    }
    // ...
}
```

### Validation Error Response

**MUST** return structured validation errors:

```json
{
  "error": "Validation Failed",
  "message": "Request validation failed",
  "code": "VALIDATION_ERROR",
  "details": {
    "name": "Name is required",
    "price": "Price must be greater than 0"
  }
}
```

---

## Dates & Timezones

**Principle: store in UTC, present in the user's timezone.**

1. **Store UTC.** Persist every instant as `timestamptz` normalized to UTC. Never store local/naive
   wall-clock times, and never store a timezone offset baked into the value.
2. **Transport UTC.** API responses **MUST** return timestamps as RFC 3339 / ISO 8601 in UTC (a trailing
   `Z`, e.g. `2026-09-28T22:15:00Z`). Do **not** pre-format timestamps to a local timezone in the backend.
   Go `time.Time` read from a `timestamptz` column marshals to RFC 3339 automatically — just ensure the value
   is UTC (`.UTC()`) before returning.
3. **Present in the user's timezone — on the frontend.** Converting a UTC instant to the viewer's local time
   for display is a presentation concern owned by the frontend (`utils/date.ts`:
   `formatCalendarDate`/`formatMonthYear` for UTC-anchored calendar dates, `formatTimestamp` for local wall
   time). The backend does not localize.
4. **Timezone-aware *logic* uses the tenant timezone.** The one place the backend must apply a timezone is
   when a business rule depends on the *local calendar* — "due today", overdue boundaries, reminder windows,
   end-of-month, scheduled jobs. Compute these against the **tenant's IANA timezone**
   (`tenant.organizations.timezone`, e.g. `Africa/Dakar`), then convert back to a UTC instant for storage and
   scheduling. A naive UTC-day comparison is a bug for any tenant not on UTC.
   - Example: "remind at 09:00 the morning a task is due" = 09:00 in the tenant tz → stored/enqueued as the
     equivalent UTC instant. River jobs and periodic sweeps schedule on UTC instants derived from tenant-local
     boundaries.
5. **Test the boundary.** Any local-calendar logic needs a test proving a value near midnight buckets into the
   correct *local* day for a non-UTC tenant (e.g. `Africa/Dakar`) — not just the UTC day.

---

## Documentation

### OpenAPI/Swagger Annotations

**SHOULD** include Swagger annotations for all endpoints:

```go
// CreateProperty creates a new property
// @Summary Create a new property
// @Description Create a new property with the provided details
// @Tags properties
// @Accept json
// @Produce json
// @Param request body CreatePropertyRequest true "Property creation request"
// @Success 201 {object} SuccessResponse{data=PropertyResponse}
// @Failure 400 {object} APIErrorResponse
// @Failure 401 {object} APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/properties [post]
func (h *PropertyHandler) CreateProperty(c *gin.Context) {
    // ...
}
```

### Code Comments

**SHOULD** document:
- Complex business logic
- Non-obvious design decisions
- Security-critical operations
- Performance considerations

**Example:**
```go
// CRITICAL: Always verify tenant isolation before querying
// This prevents cross-tenant data leakage
properties, err := h.repo.FindByTenantID(ctx, tenantID, filters)
```

---

## Code Review Checklist

Use this checklist when reviewing new API endpoints:

### Response Pattern
- [ ] Uses `presentation.SendSuccessResponse()` for success responses
- [ ] Uses `presentation.SendErrorResponse()` or `presentation.SendErrorResponseWithCode()` for errors
- [ ] Does NOT use direct `c.JSON()` for standard responses
- [ ] Does NOT use `gin.H` directly (except for specific data structures)
- [ ] Does NOT define custom response helper functions

### RESTful Design
- [ ] Resource hierarchy is logical (parent/child relationships correct)
- [ ] Uses standard HTTP methods correctly (GET, POST, PUT, PATCH, DELETE)
- [ ] Query parameters used for filtering/sorting/pagination
- [ ] Path parameters used for resource IDs only
- [ ] Avoids action verbs in URLs (unless justified)

### Error Handling
- [ ] All errors handled with appropriate status codes
- [ ] Error messages are user-friendly and informative
- [ ] Domain errors mapped to HTTP errors correctly
- [ ] Details field NOT exposing sensitive information
- [ ] Validation errors use `ValidationErrorResponse()`

### Security
- [ ] Extracts `tenant_id` from JWT context
- [ ] Extracts `user_id` from JWT context
- [ ] All queries scoped by tenant ID (tenant isolation)
- [ ] Permission checks performed where needed
- [ ] No SQL injection vulnerabilities
- [ ] No command injection vulnerabilities
- [ ] Input validation performed

### Pagination
- [ ] Paginated endpoints include `total`, `page`, `limit` in response
- [ ] Uses consistent pagination parameter names (`page`, `limit`)
- [ ] Returns empty array for no results (not null)
- [ ] Includes `has_next` and `has_previous` flags

### Documentation
- [ ] Swagger/OpenAPI annotations present
- [ ] Request/response schemas documented
- [ ] Error responses documented
- [ ] Example requests/responses provided
- [ ] Security requirements documented

### Testing
- [ ] Unit tests cover happy path
- [ ] Unit tests cover error cases
- [ ] Integration tests verify end-to-end flow
- [ ] Permission checks tested
- [ ] Tenant isolation tested

---

## Migration Strategy

For existing non-compliant endpoints:

### Phase 1: Identify
1. Use audit reports in `/docs/implementation/api-cleanup/`
2. Prioritize by usage and impact
3. Document breaking vs non-breaking changes

### Phase 2: Migrate
1. Update handler to use standard helpers
2. Add/update tests
3. Update OpenAPI documentation
4. Update frontend clients if needed

### Phase 3: Deprecate (if breaking)
1. Add deprecation headers to old endpoint
2. Implement new compliant endpoint
3. Support both for 2-3 releases
4. Remove old endpoint in major version

### Phase 4: Verify
1. Run test suite
2. Perform API contract testing
3. Monitor production usage
4. Update migration guide

---

## Reference Implementation

See these modules for compliance examples:

- **Auth Module** (`/internal/modules/auth/`) - 9/10 compliance
- **Financial Module** (`/internal/modules/financial/`) - 9/10 compliance
- **Reporting Module** (`/internal/modules/reporting/`) - Strong domain error handling

**Model Handler:**
```go
// internal/modules/auth/interfaces/http/handlers/auth_handler.go
// Demonstrates proper use of standard response helpers
```

---

## Appendix A: Anti-Patterns

### ❌ Custom Response Helpers

**DO NOT** create module-specific response helpers:

```go
// WRONG - Creates inconsistency
func respondWithError(c *gin.Context, code int, msg string, err error) {
    c.JSON(code, gin.H{"error": msg})
}

func respondWithSuccess(c *gin.Context, code int, msg string, data interface{}) {
    c.JSON(code, gin.H{"success": true, "data": data})
}
```

**USE** standard helpers instead:
```go
// CORRECT
presentation.SendErrorResponse(c, code, msg, err)
presentation.SendSuccessResponse(c, code, msg, data)
```

### ❌ Direct JSON Responses

**DO NOT** construct responses manually:

```go
// WRONG
c.JSON(http.StatusOK, gin.H{
    "success": true,
    "message": "Resource created",
    "data": resource,
})
```

**USE** standard helpers:
```go
// CORRECT
presentation.SendSuccessResponse(c, http.StatusOK,
    "Resource created successfully", resource)
```

### ❌ Inconsistent Pagination

**DO NOT** use separate `meta` objects:

```go
// WRONG
c.JSON(http.StatusOK, gin.H{
    "success": true,
    "data": items,
    "meta": gin.H{
        "total": 100,
        "page": 1,
    },
})
```

**USE** flat structure in data:
```go
// CORRECT
presentation.SendSuccessResponse(c, http.StatusOK, "Resources retrieved", gin.H{
    "items": items,
    "total": 100,
    "page": 1,
    "limit": 20,
})
```

---

## Appendix B: Quick Reference

### Standard Imports
```go
import (
    "net/http"
    "github.com/gin-gonic/gin"
    "maagi/internal/shared/domain"
    "maagi/internal/shared/presentation"
)
```

### Handler Template
```go
func (h *Handler) CreateResource(c *gin.Context) {
    // 1. Extract context
    tenantID, err := extractTenantID(c)
    if err != nil {
        presentation.SendErrorResponse(c, http.StatusUnauthorized,
            "Unauthorized", err)
        return
    }

    // 2. Parse request
    var req CreateResourceRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        presentation.SendErrorResponse(c, http.StatusBadRequest,
            "Invalid request", err)
        return
    }

    // 3. Call service
    resource, err := h.service.Create(c.Request.Context(), tenantID, req)
    if err != nil {
        // 4. Handle errors
        if domainErr, ok := err.(*domain.DomainError); ok {
            presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
                string(domainErr.Type), domainErr.Message, nil)
            return
        }
        presentation.SendErrorResponse(c, http.StatusInternalServerError,
            "Failed to create resource", err)
        return
    }

    // 5. Send response
    presentation.SendSuccessResponse(c, http.StatusCreated,
        "Resource created successfully", resource)
}
```

---

## Version History

| Version | Date | Changes |
|---------|------|---------|
| 1.0 | 2025-11-15 | Initial release based on consistency audit findings |

---

**Maintained by:** MAAGI Backend Team
**Questions?** See `/docs/implementation/api-cleanup/` for detailed audit reports
