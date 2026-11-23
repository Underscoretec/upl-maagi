# MAAGI API Guidelines

## API Development Guidelines

### Overview

All HTTP API endpoints **MUST** follow the official API design standards documented in `/docs/api/API_GUIDELINES.md`. These guidelines ensure consistency, maintainability, and a superior developer experience across the entire MAAGI API surface.

**Current Compliance:** ~80-85% (actively migrating non-compliant endpoints)

### Critical Rules

#### Response Standards (MANDATORY)

**MUST** use standardized response helpers from `/internal/shared/presentation/errors.go`:

```go
// Success responses - ALWAYS use this
presentation.SendSuccessResponse(c, http.StatusOK, "Resource retrieved successfully", data)

// Error responses - ALWAYS use this
presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid input", err)

// Error with code - for domain/business errors
presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
    "INVALID_PROPERTY_ID", "Property ID is invalid", err)

// Validation errors
presentation.ValidationErrorResponse(c, validationErrors)
```

**DO NOT** use:

- ❌ `c.JSON(http.StatusOK, data)` - Missing standard wrapper
- ❌ `c.JSON(http.StatusOK, gin.H{...})` - Manual response construction
- ❌ Custom `respondWithError()` or `respondWithSuccess()` functions - Creates inconsistency

#### Standard Response Structure

**Success Response:**

```json
{
  "success": true,
  "message": "Property created successfully",
  "data": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "name": "Sunset Apartments"
  }
}
```

**Error Response:**

```json
{
  "error": "Bad Request",
  "message": "Invalid property ID",
  "details": "uuid: incorrect UUID length",
  "code": "INVALID_PROPERTY_ID"
}
```

#### RESTful Design Principles

**MUST** follow REST conventions:

```go
// ✅ CORRECT - Resource hierarchy
GET  /api/v1/owners/:owner_id/properties      // Owner's properties
GET  /api/v1/properties/:property_id/images   // Property's images
POST /api/v1/properties                       // Create property

// ❌ INCORRECT
GET  /api/v1/properties/owner/:owner_id       // Wrong hierarchy
POST /api/v1/properties/create                // Avoid action verbs
GET  /api/v1/get-properties                   // Avoid action verbs
```

**HTTP Method Usage:**

- `GET` - Retrieve resource(s)
- `POST` - Create new resource
- `PUT` - Replace entire resource
- `PATCH` - Partial update
- `DELETE` - Remove resource

#### Tenant Isolation (CRITICAL for Security)

**MUST** always extract and validate tenant context:

```go
// Extract tenant ID from JWT context (set by auth middleware)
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

// ALWAYS scope queries by tenant ID
resources, err := h.service.GetByTenantID(ctx, tenantID, filters)
```

#### Error Handling Pattern

**MUST** handle domain errors appropriately:

```go
resource, err := h.service.CreateResource(ctx, cmd)
if err != nil {
    // Check for domain errors first
    if domainErr, ok := err.(*domain.DomainError); ok {
        presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
            string(domainErr.Type), domainErr.Message, nil)
        return
    }

    // Handle service errors
    switch err {
    case services.ErrResourceNotFound:
        presentation.SendErrorResponse(c, http.StatusNotFound,
            "Resource not found", nil)
        return
    case services.ErrConflict:
        presentation.SendErrorResponse(c, http.StatusConflict,
            "Resource already exists", nil)
        return
    default:
        presentation.SendErrorResponse(c, http.StatusInternalServerError,
            "Failed to create resource", err)
        return
    }
}

presentation.SendSuccessResponse(c, http.StatusCreated,
    "Resource created successfully", resource)
```

#### Pagination Standard

**MUST** include pagination metadata in `data` field:

```go
presentation.SendSuccessResponse(c, http.StatusOK,
    "Resources retrieved successfully", gin.H{
        "items": items,              // or specific name like "properties"
        "total": 100,               // Total count
        "page": 1,                  // Current page
        "limit": 20,                // Items per page
        "total_pages": 5,           // Total pages
        "has_next": true,           // Has next page
        "has_previous": false,      // Has previous page
    })
```

### HTTP Status Code Quick Reference

| Code                      | When to Use                                 |
| ------------------------- | ------------------------------------------- |
| 200 OK                    | Successful GET, PUT, PATCH                  |
| 201 Created               | Successful POST (resource created)          |
| 204 No Content            | Successful DELETE                           |
| 400 Bad Request           | Invalid input, validation failure           |
| 401 Unauthorized          | Missing/invalid authentication              |
| 403 Forbidden             | Valid auth but insufficient permissions     |
| 404 Not Found             | Resource doesn't exist                      |
| 409 Conflict              | Duplicate resource, business rule violation |
| 500 Internal Server Error | Unexpected server error                     |

### Handler Template

**MUST** follow this structure for new endpoints:

```go
package handlers

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "maagi/internal/shared/domain"
    "maagi/internal/shared/presentation"
)

// CreateResource creates a new resource
// @Summary Create a new resource
// @Description Create a new resource with the provided details
// @Tags resources
// @Accept json
// @Produce json
// @Param request body CreateResourceRequest true "Resource creation request"
// @Success 201 {object} presentation.SuccessResponse{data=ResourceResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/resources [post]
func (h *Handler) CreateResource(c *gin.Context) {
    // 1. Extract tenant context (CRITICAL)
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

    // 2. Extract user context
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

    // 3. Parse and validate request
    var req CreateResourceRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        presentation.SendErrorResponse(c, http.StatusBadRequest,
            "Invalid request payload", err)
        return
    }

    // 4. Call service layer
    resource, err := h.service.CreateResource(c.Request.Context(),
        tenantID, userID, req)
    if err != nil {
        // 5. Handle errors appropriately
        if domainErr, ok := err.(*domain.DomainError); ok {
            presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
                string(domainErr.Type), domainErr.Message, nil)
            return
        }
        presentation.SendErrorResponse(c, http.StatusInternalServerError,
            "Failed to create resource", err)
        return
    }

    // 6. Return success response
    presentation.SendSuccessResponse(c, http.StatusCreated,
        "Resource created successfully", resource)
}
```

### JSON Serialization (MANDATORY)

**MUST** use explicit `json` struct tags with `snake_case` naming on all response structs:

```go
// ✅ CORRECT — explicit snake_case tags
type InvoicePreview struct {
    LeaseID         domain.ID    `json:"lease_id"`
    ArrearsAmount   domain.Money `json:"arrears_amount"`
    PenaltiesAmount domain.Money `json:"penalties_amount"`
}

// ❌ WRONG — missing tags, Go defaults to PascalCase
type InvoicePreview struct {
    LeaseID         domain.ID    // serializes as "LeaseID"
    ArrearsAmount   domain.Money // serializes as "ArrearsAmount"
}
```

Go serializes struct fields as PascalCase by default. Without `json` tags, the API returns `"ArrearsAmount"` instead of `"arrears_amount"`, breaking frontend consumers and API consistency.

**Rule:** Every field on every struct that reaches `SendSuccessResponse` or `c.JSON` **must** have a `json:"snake_case_name"` tag. No exceptions.

### Code Review Checklist

When reviewing or writing API endpoints, verify:

**Response Pattern:**

- [ ] Uses `presentation.SendSuccessResponse()` for success
- [ ] Uses `presentation.SendErrorResponse()` for errors
- [ ] Does NOT use direct `c.JSON()`
- [ ] Does NOT use `gin.H` for response wrapper
- [ ] Does NOT define custom response helpers

**Security:**

- [ ] Extracts `tenant_id` from JWT context
- [ ] Extracts `user_id` from JWT context
- [ ] All queries scoped by tenant ID
- [ ] Permission checks performed where needed
- [ ] Input validation performed

**RESTful Design:**

- [ ] Resource hierarchy is logical
- [ ] Uses standard HTTP methods correctly
- [ ] Query parameters for filtering/sorting
- [ ] Path parameters for resource IDs only
- [ ] Avoids action verbs in URLs

**Error Handling:**

- [ ] Appropriate HTTP status codes
- [ ] User-friendly error messages
- [ ] Domain errors mapped correctly
- [ ] No sensitive data in error details

**Documentation:**

- [ ] Swagger/OpenAPI annotations present
- [ ] Request/response schemas documented
- [ ] Error responses documented

### Reference Implementations

**Exemplary modules to follow:**

- **Auth Module** (`internal/modules/auth/`) - 9/10 compliance
- **Financial Module** (`internal/modules/financial/`) - 9/10 compliance
- **Reporting Module** (`internal/modules/reporting/`) - 10/10 compliance

**Detailed Guidelines:**

- **Full Documentation**: `/docs/api/API_GUIDELINES.md`
- **Consistency Analysis**: `/docs/implementation/api-response-consistency-analysis.md`
- **Error Handling Audit**: `/docs/implementation/api-cleanup/error-handling-audit.md`
- **Recent Inconsistencies**: `/docs/implementation/api-cleanup/new-inconsistencies-found.md`

### Common Anti-Patterns to Avoid

```go
// ❌ WRONG - Custom response helpers
func respondWithError(c *gin.Context, code int, msg string, err error) {
    c.JSON(code, gin.H{"error": msg})
}

// ❌ WRONG - Direct JSON response
c.JSON(http.StatusOK, gin.H{
    "success": true,
    "data": resource,
})

// ❌ WRONG - Missing tenant isolation
resources, err := h.repo.GetAll(ctx)  // Security vulnerability!

// ❌ WRONG - Action verbs in URL
POST /api/v1/statements/generate

// ✅ CORRECT - Use standard helpers
presentation.SendErrorResponse(c, code, msg, err)

// ✅ CORRECT - Use standard wrapper
presentation.SendSuccessResponse(c, http.StatusOK, "Success", resource)

// ✅ CORRECT - Always scope by tenant
resources, err := h.repo.GetByTenantID(ctx, tenantID)

// ✅ CORRECT - Resource-oriented URL
POST /api/v1/statements
```
