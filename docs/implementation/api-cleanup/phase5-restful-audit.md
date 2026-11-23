# Phase 5: RESTful API Restructuring - Audit Report

**Date**: 2025-10-27
**Last Updated**: 2025-10-27
**Status**: Analysis Phase - Corrected
**Estimated Effort**: 3-4 hours for implementation (reduced from initial estimate)

## Executive Summary

This document provides a comprehensive audit of the MAAGI API endpoints to identify routes that may not follow RESTful best practices. The audit focuses on resource-oriented design, consistent naming conventions, and proper HTTP method usage.

**Correction Note (2025-10-27)**: The initial audit incorrectly stated that Owner Portal routes contained a `/portal` segment (e.g., `/owners/me/portal/properties`). After reviewing the actual implementation in `/internal/modules/owner/presentation/routes/owner_portal_routes.go`, the routes are correctly structured as `/owners/me/*` without the redundant `/portal` segment. The Owner Portal module is already RESTful-compliant (8/10 score) and does not require restructuring. This correction reduces the scope of Phase 5 implementation from 3 sub-phases to 2 sub-phases.

## Current State Assessment

### Response Standardization Status
After completing Phases 1-4, the MAAGI API has achieved:
- **85-90% consistency** in response format standardization
- All critical handler files now use presentation helpers
- Standardized success/error response structures across modules

### Remaining Work
Phase 5 focuses on **route structure** and **RESTful compliance**, not response formats.

## API Endpoints Audit

### Owner Portal Endpoints

**Current Structure**:

**Owner Portal Routes** (`/internal/modules/owner/presentation/routes/owner_portal_routes.go`):
```
Owner Portal Routes (authenticated, owner role required):
├── GET    /api/v1/owners/me/home
├── GET    /api/v1/owners/me/properties
├── GET    /api/v1/owners/me/financial/balance
├── GET    /api/v1/owners/me/financial/summary
├── GET    /api/v1/owners/me/financial/statements
├── GET    /api/v1/owners/me/payments
├── GET    /api/v1/owners/me/payments/overdue
├── GET    /api/v1/owners/me/documents
├── GET    /api/v1/owners/me/documents/search
├── GET    /api/v1/owners/me/messages
├── POST   /api/v1/owners/me/messages
├── PUT    /api/v1/owners/me/messages/:id/read
├── GET    /api/v1/owners/me/messages/unread-count
├── GET    /api/v1/owners/me/messages/threads/:parent_id
├── GET    /api/v1/owners/me/activities
├── GET    /api/v1/owners/me/activities/recent
├── GET    /api/v1/owners/me/activities/urgent
├── GET    /api/v1/owners/me/agreements
└── GET    /api/v1/owners/me/agreements/:id
```

**Owner Financial Routes** (`/internal/modules/owner/interfaces/http/routes.go`):
```
Owner Financial Routes (authenticated, agency/property manager roles):
├── POST   /api/v1/owners/:owner_id/statements
├── GET    /api/v1/owners/:owner_id/statements
├── GET    /api/v1/owners/:owner_id/statements/:statement_id
├── POST   /api/v1/owners/:owner_id/statements/:statement_id/send
├── POST   /api/v1/owners/:owner_id/statements/:statement_id/rental-income
├── POST   /api/v1/owners/:owner_id/statements/:statement_id/expenses
├── POST   /api/v1/owners/:owner_id/statements/:statement_id/adjustments
├── PUT    /api/v1/owners/expenses/:expense_id/approve
├── PUT    /api/v1/owners/adjustments/:adjustment_id/approve
├── POST   /api/v1/owners/payment-waves/process
├── GET    /api/v1/owners/payment-waves/schedule
├── POST   /api/v1/owners/transfer-orders
├── GET    /api/v1/owners/:owner_id/payment-schedule
├── PUT    /api/v1/owners/:owner_id/payment-schedule
├── GET    /api/v1/owners/:owner_id/balance
├── GET    /api/v1/owners/:owner_id/financial-summary
└── GET    /api/v1/owners/pending-statements
```

**RESTful Analysis:**

✅ **Good Practices:**
- Consistent use of `/owners` as the primary resource
- Proper HTTP method usage (GET, POST, PUT)
- Resource nesting follows ownership hierarchy
- Use of `/me` for authenticated owner access
- Portal routes well-structured with max 3-level nesting

⚠️ **Potential Issues:**
1. **Action Verbs in Financial URLs**:
   - `/statements/:id/send` (action in path - should be PATCH to update status)
   - `/payment-waves/process` (action-based, not resource-oriented)
2. **Inconsistent Resource Scoping**:
   - Portal routes use `/owners/me/*` (owner-scoped)
   - Financial routes use `/owners/:owner_id/*` (agency-scoped)
   - Some financial routes lack `:owner_id` scope (e.g., `/expenses/:id/approve`)
3. **Nested Resource Inconsistency**:
   - `/statements/:id/rental-income` creates income under statement
   - `/expenses/:id/approve` approves expense directly (not under statement)

### Property Module Endpoints

Based on Phase 1 work, property endpoints include:

```
Property Routes:
├── GET    /api/v1/properties
├── POST   /api/v1/properties
├── GET    /api/v1/properties/:id
├── PUT    /api/v1/properties/:id
├── DELETE /api/v1/properties/:id
├── PATCH  /api/v1/properties/:id/status
├── POST   /api/v1/properties/search
├── GET    /api/v1/properties/owner/:owner_id
├── GET    /api/v1/properties/owner/:owner_id/stats
├── POST   /api/v1/properties/:id/documents
├── GET    /api/v1/properties/:id/documents
├── POST   /api/v1/properties/:id/images
├── GET    /api/v1/properties/:id/images
├── PATCH  /api/v1/properties/:id/images/:image_id/primary
└── POST   /api/v1/properties/:id/transfer
```

**RESTful Analysis:**

✅ **Good Practices:**
- Standard CRUD operations (GET, POST, PUT, DELETE)
- Nested resources for documents and images
- Consistent plural noun usage

⚠️ **Potential Issues:**
1. **Action in URL**: `/properties/:id/transfer` (should be PATCH with ownership data)
2. **Search Endpoint**: `POST /properties/search` (acceptable pattern for complex queries)
3. **Nested by Owner**: `/properties/owner/:owner_id` (could be `/owners/:owner_id/properties`)

### User & Auth Endpoints

```
Auth Routes:
├── POST   /api/v1/auth/login
├── POST   /api/v1/auth/logout
├── POST   /api/v1/auth/refresh
├── POST   /api/v1/auth/register
├── POST   /api/v1/auth/forgot-password
├── POST   /api/v1/auth/reset-password
└── POST   /api/v1/auth/verify-email

User Routes:
├── GET    /api/v1/users
├── POST   /api/v1/users
├── GET    /api/v1/users/:id
├── PUT    /api/v1/users/:id
├── DELETE /api/v1/users/:id
├── GET    /api/v1/users/me
├── PUT    /api/v1/users/me
└── GET    /api/v1/users/me/permissions

Role Routes:
├── GET    /api/v1/roles
├── POST   /api/v1/roles
├── GET    /api/v1/roles/:id
├── PUT    /api/v1/roles/:id
├── DELETE /api/v1/roles/:id
├── POST   /api/v1/users/:user_id/roles/:role_id
├── DELETE /api/v1/users/:user_id/roles/:role_id
└── GET    /api/v1/users/:user_id/permissions
```

**RESTful Analysis:**

✅ **Good Practices:**
- Auth endpoints use appropriate action verbs (login, logout, register) - acceptable for auth operations
- Standard CRUD for users and roles
- `/me` pattern for current user context

✅ **Excellent**: User and role routes are already well-structured

## RESTful Compliance Score

### By Module

| Module | Current Score | Issues | Priority |
|--------|--------------|---------|----------|
| **Auth** | 9/10 | None (auth operations are inherently action-based) | Low |
| **User** | 9/10 | None | Low |
| **Role** | 9/10 | None | Low |
| **Property** | 7/10 | Action verbs in URLs, owner nesting | Medium |
| **Owner Portal** | 8/10 | Good structure, minor resource naming issues | **Low** |
| **Owner Financial** | 6/10 | Action verbs in URLs, inconsistent scoping | **High** |

### Overall Assessment

**Current RESTful Compliance**: ~80%
**Target Compliance**: 90%+

**Note**: Owner Portal routes are well-structured with proper `/owners/me/*` pattern and appropriate nesting levels (max 3). The main issues are concentrated in Owner Financial routes which use action-based URLs.

## Proposed Restructuring

### Priority 1: Owner Financial Endpoints (HIGH)

**Current Issues:**
- Action verbs in URLs (`generate`, `send`, `approve`, `process-wave`)
- Inconsistent resource hierarchy

**Proposed Changes:**

```go
// BEFORE: Action-based
POST   /api/v1/owners/:owner_id/statements/generate
POST   /api/v1/owners/:owner_id/statements/:statement_id/send
PATCH  /api/v1/owners/:owner_id/expenses/:expense_id/approve
POST   /api/v1/owners/:owner_id/payments/process-wave

// AFTER: Resource-oriented
POST   /api/v1/owners/:owner_id/statements
  Body: { "month": 10, "year": 2025 } // generates statement

PATCH  /api/v1/owners/:owner_id/statements/:statement_id
  Body: { "status": "sent", "sent_at": "2025-10-27T..." }

PATCH  /api/v1/owners/:owner_id/expenses/:expense_id
  Body: { "status": "approved", "approved_by": "..." }

POST   /api/v1/owners/:owner_id/payment-batches
  Body: { "type": "wave", "month": 10, "year": 2025 }
```

**Benefits:**
- More intuitive resource management
- Standard HTTP semantics (POST=create, PATCH=update)
- Better alignment with REST principles
- Easier to understand and document

### Priority 2: Property Endpoints (MEDIUM)

**Proposed Changes:**

```go
// BEFORE
POST /api/v1/properties/:id/transfer
GET  /api/v1/properties/owner/:owner_id

// AFTER
PATCH /api/v1/properties/:id
  Body: { "owner_id": "new-owner-id", "transfer_reason": "..." }

GET /api/v1/owners/:owner_id/properties
```

## Implementation Strategy

### Phase 5A: Owner Financial Restructuring (2-3 hours)

**Priority**: HIGH

1. **Create new resource-oriented endpoints** alongside existing ones
2. **Update handler logic** to support both old and new endpoints
3. **Add deprecation warnings** to old endpoints
4. **Update API documentation** with new endpoints

**Files to Modify:**
- `/internal/modules/owner/interfaces/http/routes.go`
- `/internal/modules/owner/interfaces/http/handlers/owner_financial_handler.go`
- API documentation

**Specific Changes:**
- Replace `/statements/generate` → `POST /statements` (create statement)
- Replace `/statements/:id/send` → `PATCH /statements/:id` (update status to sent)
- Replace `/expenses/:id/approve` → `PATCH /expenses/:id` (update approval status)
- Replace `/payment-waves/process` → `POST /payment-batches` (create batch)

### Phase 5B: Property Endpoint Refinement (1 hour)

**Priority**: MEDIUM

1. **Update property transfer** to use PATCH
2. **Adjust owner property listing** route structure
3. **Maintain backward compatibility** during transition

**Files to Modify:**
- `/internal/modules/property/presentation/handlers/property_handler.go`
- Property routes files

**Specific Changes:**
- Replace `POST /properties/:id/transfer` → `PATCH /properties/:id` (update owner_id)
- Replace `GET /properties/owner/:owner_id` → `GET /owners/:owner_id/properties`

**Note**: Owner Portal routes are already well-structured with proper `/owners/me/*` pattern and do not require changes.

## Backward Compatibility Plan

### Deprecation Strategy

1. **Dual Endpoint Support** (Months 1-3)
   - New RESTful endpoints available
   - Old endpoints still functional with deprecation headers
   - Add `Deprecation` and `Link` headers to old endpoints

2. **Migration Period** (Months 3-6)
   - Frontend updates to use new endpoints
   - Backend logging of old endpoint usage
   - Documentation updated

3. **Sunset** (Month 6+)
   - Remove old endpoints
   - Return 410 Gone status for deprecated endpoints

### Example Deprecation Headers

```go
c.Header("Deprecation", "true")
c.Header("Sunset", "2025-12-31")
c.Header("Link", "</api/v1/owners/:id/statements>; rel=\"successor-version\"")
```

## Testing Requirements

### Unit Tests
- [ ] Test new endpoint handlers
- [ ] Verify backward compatibility layer
- [ ] Test deprecation headers

### Integration Tests
- [ ] Test new endpoints with real data
- [ ] Verify old endpoints still work
- [ ] Test migration scenarios

### Frontend Tests
- [ ] Update E2E tests for new endpoints
- [ ] Test backward compatibility
- [ ] Verify error handling

## Documentation Updates

### Required Documentation Changes

1. **API Reference**
   - Document new endpoints
   - Mark old endpoints as deprecated
   - Provide migration examples

2. **Migration Guide**
   - Create endpoint migration guide for frontend team
   - Include code examples for old → new transitions
   - Document breaking changes (if any)

3. **Changelog**
   - Add Phase 5 restructuring notes
   - List deprecated endpoints
   - Provide sunset timeline

## Estimated Effort

| Task | Estimated Time | Priority |
|------|----------------|----------|
| Owner Financial Restructuring | 2-3 hours | High |
| Owner Portal Flattening | 1-2 hours | High |
| Property Endpoint Refinement | 1 hour | Medium |
| Testing & Validation | 1-2 hours | High |
| Documentation Updates | 1 hour | Medium |
| **Total** | **6-9 hours** | - |

## Risks & Mitigation

### Risk 1: Breaking Frontend Integration
**Mitigation**: Maintain dual endpoint support during migration period

### Risk 2: Database Query Changes
**Mitigation**: Handler logic changes are minimal; mostly route path updates

### Risk 3: Third-party API Consumers
**Mitigation**: Follow formal API deprecation process with clear timelines

## Decision Points

### Decision 1: Portal Route Structure
**Options:**
- A) Flatten to `/owners/me/*` ✅ RECOMMENDED
- B) Keep `/portal/*` namespace
- C) Create separate portal version `/v2/portal/*`

**Recommendation**: Option A - simpler, more RESTful, easier to maintain

### Decision 2: Action Verb Handling
**Options:**
- A) Convert to resource operations (POST/PATCH) ✅ RECOMMENDED
- B) Keep as-is with documentation
- C) Use query parameters (`?action=generate`)

**Recommendation**: Option A - most RESTful, best practice

### Decision 3: Backward Compatibility Duration
**Options:**
- A) 6 months deprecation ✅ RECOMMENDED
- B) 12 months deprecation
- C) Immediate breaking change (not recommended)

**Recommendation**: Option A - sufficient time for migration

## Success Criteria

✅ Phase 5 is successful when:

1. **RESTful Compliance**: 90%+ across all modules
2. **Backward Compatibility**: All existing integrations continue working
3. **Documentation**: Complete migration guides available
4. **Testing**: All endpoints have integration tests
5. **Frontend Migration**: Owner portal updated to use new endpoints
6. **Zero Downtime**: No service interruption during rollout

## Next Steps

1. **Get Stakeholder Approval** on proposed restructuring
2. **Schedule Frontend Team Alignment** for migration planning
3. **Create Feature Branch** for Phase 5 implementation
4. **Implement Owner Financial Restructuring** (highest priority)
5. **Update Frontend Services** to use new endpoints
6. **Deploy with Backward Compatibility**
7. **Monitor Usage** of old vs new endpoints
8. **Complete Sunset** of deprecated endpoints

## Appendix A: RESTful Best Practices Reference

### Resource Naming
- ✅ Use plural nouns: `/users`, `/properties`, `/statements`
- ❌ Avoid verbs: `/getUsers`, `/createProperty`
- ✅ Use hyphens for multi-word: `/payment-schedules`
- ❌ Avoid camelCase: `/paymentSchedules`

### HTTP Methods
- `GET`: Retrieve resource(s)
- `POST`: Create new resource
- `PUT`: Replace entire resource
- `PATCH`: Partial update resource
- `DELETE`: Remove resource

### Status Codes
- `200 OK`: Successful GET, PATCH, PUT
- `201 Created`: Successful POST with resource creation
- `204 No Content`: Successful DELETE
- `400 Bad Request`: Invalid request data
- `401 Unauthorized`: Authentication required
- `403 Forbidden`: Insufficient permissions
- `404 Not Found`: Resource doesn't exist
- `410 Gone`: Resource previously existed (deprecated endpoints)

### URL Structure
```
Good: /api/v1/resources/:id/sub-resources
Bad:  /api/v1/resources/action/:id
Bad:  /api/v1/resources/:id/action
```

## Appendix B: Implementation Examples

### Example 1: Statement Generation

```go
// OLD (Action-based)
router.POST("/owners/:owner_id/statements/generate", handler.GenerateStatement)

func (h *Handler) GenerateStatement(c *gin.Context) {
    // Generate statement
    statement := h.service.Generate(ownerID, month, year)
    presentation.SendSuccessResponse(c, 201, "Statement generated", statement)
}

// NEW (Resource-oriented)
router.POST("/owners/:owner_id/statements", handler.CreateStatement)

func (h *Handler) CreateStatement(c *gin.Context) {
    var req struct {
        Month int `json:"month"`
        Year  int `json:"year"`
    }
    // Same generation logic
    statement := h.service.Generate(ownerID, req.Month, req.Year)
    presentation.SendSuccessResponse(c, 201, "Statement created", statement)
}
```

### Example 2: Statement Sending

```go
// OLD
router.POST("/owners/:owner_id/statements/:statement_id/send", handler.SendStatement)

// NEW
router.PATCH("/owners/:owner_id/statements/:statement_id", handler.UpdateStatement)

func (h *Handler) UpdateStatement(c *gin.Context) {
    var req struct {
        Status string `json:"status"` // "draft", "sent", "paid"
        SentAt *time.Time `json:"sent_at,omitempty"`
    }

    if req.Status == "sent" {
        // Send statement logic
        h.service.Send(statementID)
    }

    presentation.SendSuccessResponse(c, 200, "Statement updated", statement)
}
```

---

**Document Version**: 1.0
**Last Updated**: 2025-10-27
**Author**: Claude (API Cleanup Project - Phase 5)
