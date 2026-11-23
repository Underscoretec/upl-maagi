# Owner Portal API Response Standards

**Last Updated:** October 22, 2025
**Status:** Mandatory for all Owner Portal endpoints

## Overview

All new Owner Portal APIs **MUST** follow the established response pattern from the auth, user, and existing owner modules to ensure consistency across the MAAGI platform.

## Standard Response Formats

### 1. Success Response (Standard)

**Structure:**
```json
{
  "success": true,
  "message": "Operation completed successfully",
  "data": {
    // Response payload
  }
}
```

**Go Implementation (gin.H):**
```go
c.JSON(http.StatusOK, gin.H{
    "success": true,
    "message": "Tenant payment status retrieved successfully",
    "data":    paymentStatus,
})
```

**TypeScript Frontend Type:**
```typescript
interface APISuccessResponse<T = any> {
  success: true
  message?: string
  data?: T
}
```

### 2. Success Response (Paginated)

**Structure:**
```json
{
  "success": true,
  "message": "Records retrieved successfully",
  "data": {
    "statements": [...],
    "total": 150,
    "page": 1,
    "limit": 20,
    "total_pages": 8,
    "has_next": true,
    "has_previous": false
  }
}
```

**Go Implementation:**
```go
c.JSON(http.StatusOK, gin.H{
    "success": true,
    "message": "Statements retrieved successfully",
    "data": gin.H{
        "statements":    result.Statements,
        "total":         result.Total,
        "page":          result.Page,
        "limit":         result.Limit,
        "total_pages":   result.TotalPages,
        "has_next":      result.HasNext,
        "has_previous":  result.HasPrevious,
    },
})
```

**TypeScript Frontend Type:**
```typescript
interface PaginatedResponse<T> {
  success: true
  message?: string
  data: {
    [key: string]: T[]  // e.g., "statements": Statement[]
    total: number
    page: number
    limit: number
    total_pages: number
    has_next: boolean
    has_previous: boolean
  }
}
```

### 3. Error Response (Standard)

**Structure:**
```json
{
  "error": "Bad Request",
  "message": "Invalid owner ID",
  "details": "uuid: incorrect UUID length: abc123",
  "code": "INVALID_UUID"
}
```

**Go Implementation:**
```go
c.JSON(http.StatusBadRequest, gin.H{
    "error":   "Bad Request",
    "message": "Invalid owner ID",
    "details": err.Error(),
    "code":    "INVALID_UUID",
})
```

**TypeScript Frontend Type:**
```typescript
interface APIErrorResponse {
  error: string
  message?: string
  details?: string | string[]
  code?: string
}
```

### 4. Error Response (Validation)

**Structure:**
```json
{
  "error": "Validation Failed",
  "message": "Request validation failed",
  "details": [
    "Field 'email' is required",
    "Field 'password' must be at least 8 characters"
  ],
  "code": "VALIDATION_ERROR"
}
```

### 5. Error Response (Unauthorized)

**Structure:**
```json
{
  "error": "Unauthorized",
  "message": "Tenant not found"
}
```

**Go Implementation:**
```go
c.JSON(http.StatusUnauthorized, gin.H{
    "error":   "Unauthorized",
    "message": "Tenant not found",
})
```

### 6. Error Response (Not Found)

**Structure:**
```json
{
  "error": "Not Found",
  "message": "Statement not found",
  "code": "STATEMENT_NOT_FOUND"
}
```

## Owner Portal Endpoint Examples

### Example 1: Get Home Dashboard

**Request:**
```http
GET /api/v1/owners/me/home
Authorization: Bearer <jwt_token>
```

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Home data retrieved successfully",
  "data": {
    "quick_actions": [
      {
        "id": "view_statement",
        "title": "View Latest Statement",
        "description": "October 2025 statement is ready",
        "icon": "document",
        "route": "/my/statements/latest",
        "priority": "high",
        "badge": 1
      }
    ],
    "financial_snapshot": {
      "total_properties": 5,
      "rent_collected_this_month": 2500000,
      "expenses_this_month": 350000,
      "commission_this_month": 250000,
      "net_payment": 1900000,
      "outstanding_balance": 0,
      "payment_wave": 1,
      "next_payment_date": "2025-11-11T00:00:00Z"
    },
    "activity_timeline": [
      {
        "id": "uuid",
        "type": "payment",
        "description": "Tenant John D. paid rent - Property A",
        "timestamp": "2025-10-05T10:30:00Z"
      }
    ],
    "notifications": [
      {
        "id": "uuid",
        "type": "statement",
        "title": "New Statement Available",
        "message": "Your October 2025 statement is ready for review",
        "severity": "info",
        "created_at": "2025-11-01T08:00:00Z",
        "read_at": null
      }
    ]
  }
}
```

**Error Response (401 Unauthorized):**
```json
{
  "error": "Unauthorized",
  "message": "Invalid or expired token"
}
```

### Example 2: Get Tenant Payment Status

**Request:**
```http
GET /api/v1/owners/me/tenants/payments?status=overdue&page=1&limit=20
Authorization: Bearer <jwt_token>
```

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Tenant payment status retrieved successfully",
  "data": {
    "payments": [
      {
        "id": "uuid",
        "property_address": "123 Main St, Dakar",
        "unit_number": "Apt 2B",
        "tenant_display_name": "John D.",
        "lease_start_date": "2024-01-15",
        "lease_end_date": "2025-01-14",
        "monthly_rent": {
          "amount": 350000,
          "currency": "XOF"
        },
        "month_year": "2025-10",
        "payment_status": "overdue",
        "payment_date": null,
        "days_overdue": 15
      }
    ],
    "total": 3,
    "page": 1,
    "limit": 20,
    "total_pages": 1,
    "has_next": false,
    "has_previous": false
  }
}
```

### Example 3: Send Message to Agency

**Request:**
```http
POST /api/v1/owners/me/messages/send
Authorization: Bearer <jwt_token>
Content-Type: application/json

{
  "topic": "Payment Issue - Tenant A",
  "message": "I noticed Tenant A is 15 days overdue. Can you provide an update?",
  "method": "email",
  "property_id": "uuid",
  "tenant_reference": "uuid",
  "attachments": []
}
```

**Success Response (201 Created):**
```json
{
  "success": true,
  "message": "Message sent successfully",
  "data": {
    "id": "uuid",
    "owner_id": "uuid",
    "sender_type": "owner",
    "sender_id": "uuid",
    "recipient_type": "agency",
    "recipient_id": "uuid",
    "topic": "Payment Issue - Tenant A",
    "message_text": "I noticed Tenant A is 15 days overdue. Can you provide an update?",
    "delivery_method": "email",
    "delivery_status": "sent",
    "created_at": "2025-10-22T14:30:00Z",
    "delivered_at": "2025-10-22T14:30:15Z",
    "read_at": null
  }
}
```

**Error Response (400 Bad Request):**
```json
{
  "error": "Bad Request",
  "message": "Invalid request format",
  "details": "Field 'message' is required",
  "code": "VALIDATION_ERROR"
}
```

## HTTP Status Codes

| Status Code | Usage | Response Type |
|-------------|-------|---------------|
| 200 OK | Successful GET, PUT operations | Success |
| 201 Created | Successful POST (resource created) | Success |
| 400 Bad Request | Invalid request format/validation errors | Error |
| 401 Unauthorized | Missing or invalid JWT token | Error |
| 403 Forbidden | Authenticated but not authorized | Error |
| 404 Not Found | Resource doesn't exist | Error |
| 409 Conflict | Duplicate resource conflict | Error |
| 500 Internal Server Error | Server-side errors | Error |

## Implementation Guidelines

### Backend (Go Handler)

```go
func (h *OwnerPortalHandler) GetHomeData(c *gin.Context) {
    // 1. Extract owner ID from JWT (middleware sets this)
    ownerID, err := getIDFromContext(c, "owner_id")
    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{
            "error":   "Unauthorized",
            "message": "Owner not authenticated",
        })
        return
    }

    // 2. Call service layer
    homeData, err := h.portalService.GetHomeData(c.Request.Context(), ownerID)
    if err != nil {
        // Check for domain errors
        if domainErr, ok := err.(*sharedDomain.DomainError); ok {
            c.JSON(http.StatusBadRequest, gin.H{
                "error":   "Bad Request",
                "message": domainErr.Message,
                "code":    domainErr.Type,
            })
            return
        }

        // Generic error
        c.JSON(http.StatusInternalServerError, gin.H{
            "error":   "Internal Server Error",
            "message": "Failed to retrieve home data",
            "details": err.Error(),
        })
        return
    }

    // 3. Return success response
    c.JSON(http.StatusOK, gin.H{
        "success": true,
        "message": "Home data retrieved successfully",
        "data":    homeData,
    })
}
```

### Frontend (TypeScript Service)

```typescript
// src/services/ownerPortalService.ts
import { apiClient } from '@/services/apiClient'
import type { APISuccessResponse, APIErrorResponse } from '@/types/api'
import type { HomeData } from '@/types/ownerPortal'

class OwnerPortalService {
  async getHomeData(): Promise<HomeData> {
    try {
      const response = await apiClient.get<APISuccessResponse<HomeData>>('/owners/me/home')

      if (!response.data.success) {
        throw new Error(response.data.message || 'Failed to load home data')
      }

      return response.data.data!
    } catch (error: any) {
      // Handle API error response
      if (error.response?.data) {
        const errorData = error.response.data as APIErrorResponse
        throw new Error(errorData.message || errorData.error)
      }
      throw error
    }
  }

  async getTenantPayments(params: TenantPaymentParams): Promise<PaginatedResponse<TenantPayment>> {
    const response = await apiClient.get<APISuccessResponse>('/owners/me/tenants/payments', { params })

    if (!response.data.success) {
      throw new Error(response.data.message || 'Failed to load payment data')
    }

    return {
      payments: response.data.data.payments,
      total: response.data.data.total,
      page: response.data.data.page,
      limit: response.data.data.limit,
      total_pages: response.data.data.total_pages,
      has_next: response.data.data.has_next,
      has_previous: response.data.data.has_previous
    }
  }
}

export const ownerPortalService = new OwnerPortalService()
```

## Anti-Patterns to Avoid

### ❌ DON'T: Inconsistent response structure
```go
// Bad - missing "success" field
c.JSON(http.StatusOK, gin.H{
    "message": "Success",
    "result":  data,  // Should be "data", not "result"
})
```

### ❌ DON'T: Return raw data without wrapper
```go
// Bad - no standard wrapper
c.JSON(http.StatusOK, homeData)
```

### ❌ DON'T: Use different error structures
```go
// Bad - inconsistent with established pattern
c.JSON(http.StatusBadRequest, gin.H{
    "status":  "error",
    "msg":     "Invalid input",  // Should be "message"
})
```

### ❌ DON'T: Mix response patterns within same module
```go
// Bad - using both patterns
func Handler1(c *gin.Context) {
    c.JSON(200, gin.H{"success": true, "data": x})
}

func Handler2(c *gin.Context) {
    presentation.SendSuccessResponse(c, 200, "OK", x)  // Different pattern
}
```

### ✅ DO: Follow established owner module pattern
```go
// Good - consistent with owner financial module
c.JSON(http.StatusOK, gin.H{
    "success": true,
    "message": "Operation successful",
    "data":    responseData,
})
```

## Testing Response Format

### Backend Unit Test Example

```go
func TestGetHomeData(t *testing.T) {
    // Setup test
    w := httptest.NewRecorder()
    c, _ := gin.CreateTestContext(w)
    c.Set("owner_id", testOwnerID)

    handler.GetHomeData(c)

    // Assert response
    assert.Equal(t, http.StatusOK, w.Code)

    var response map[string]interface{}
    err := json.Unmarshal(w.Body.Bytes(), &response)
    assert.NoError(t, err)

    // Verify standard response structure
    assert.True(t, response["success"].(bool))
    assert.NotEmpty(t, response["message"])
    assert.NotNil(t, response["data"])

    // Verify data structure
    data := response["data"].(map[string]interface{})
    assert.Contains(t, data, "quick_actions")
    assert.Contains(t, data, "financial_snapshot")
}
```

### Frontend Unit Test Example

```typescript
// tests/unit/services/ownerPortalService.spec.ts
import { describe, it, expect, vi } from 'vitest'
import { ownerPortalService } from '@/services/ownerPortalService'
import { apiClient } from '@/services/apiClient'

describe('OwnerPortalService', () => {
  it('should return home data from API response', async () => {
    const mockResponse = {
      data: {
        success: true,
        message: 'Home data retrieved successfully',
        data: {
          quick_actions: [],
          financial_snapshot: {},
          activity_timeline: [],
          notifications: []
        }
      }
    }

    vi.spyOn(apiClient, 'get').mockResolvedValue(mockResponse)

    const result = await ownerPortalService.getHomeData()

    expect(result).toHaveProperty('quick_actions')
    expect(result).toHaveProperty('financial_snapshot')
  })
})
```

## Summary

**Key Points:**
1. ✅ **Always** use `gin.H` with the standard response structure
2. ✅ **Always** include `success`, `message`, and `data` fields for success responses
3. ✅ **Always** include `error` and `message` fields for error responses
4. ✅ **Follow** the exact pattern from `owner_financial_handler.go`
5. ✅ **Test** response structure in unit and integration tests

**Reference Files:**
- Pattern Source: `internal/modules/owner/interfaces/http/handlers/owner_financial_handler.go`
- Response Types: `internal/shared/presentation/errors.go`
- Auth Example: `internal/modules/auth/interfaces/http/handlers/auth_handler.go`

**Questions?** Contact the development team or refer to existing owner module implementation.
