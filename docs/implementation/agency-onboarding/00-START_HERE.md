# Agency Onboarding Implementation - START HERE

## 📚 Documentation Overview

This directory contains the complete implementation plan for the agency onboarding feature. All documents have been revised to align with MAAGI's existing architecture and conventions.

**Read documents in this order**:

---

## 1. 📋 CORRECTIONS_SUMMARY.md ⭐ **READ THIS FIRST**

**Quick reference showing all architectural corrections**

Key points:
- ✅ Extend existing `tenant`, `auth`, `user` modules (NO new `onboarding` module)
- ✅ Use `presentation.SendSuccessResponse()` and `presentation.SendErrorResponse()`
- ✅ Correct API endpoints: `/api/v1/tenants/current/*`, `/api/v1/auth/*`, `/api/v1/users/*`
- ✅ Use existing database schemas (`user_management`, not `onboarding_management`)
- ✅ Team invitations use `/users/invitations/*` (consistent with existing `/users` patterns)

---

## 2. 🔒 05-SECURITY_AND_TENANT_ISOLATION.md ⭐ **CRITICAL**

**Tenant isolation and security architecture**

**MUST READ** before implementing any code. Covers:
- Multi-tenant data isolation (6 layers of defense)
- JWT-based tenant_id enforcement
- Repository pattern with tenant scoping
- Cross-tenant attack prevention
- Security testing requirements
- Audit logging

**Key Security Principles**:
```go
// ✅ ALWAYS get tenant_id from JWT context
tenantID, _ := c.Get("tenant_id")  // From auth middleware

// ✅ ALWAYS include tenant_id in queries
db.Where("id = ? AND tenant_id = ?", id, tenantID)

// ❌ NEVER accept tenant_id from request body
// req.TenantID = ... // FORBIDDEN!
```

---

## 3. 📖 00-IMPLEMENTATION_PLAN_REVISED.md

**Authoritative implementation guide**

Detailed week-by-week plan with:
- Module structure (extending existing modules)
- API endpoint corrections
- Database schema usage
- Code examples for all layers

---

## 4. 📖 01-IMPLEMENTATION_PLAN.md

**Detailed implementation with code examples**

Contains:
- Complete code examples for domain entities
- Service implementations
- Repository patterns
- HTTP handlers with correct response formats
- Route registration

---

## 5. 🔌 02-API_SPECIFICATION.md

**API endpoint documentation**

Reference for response formats (note: endpoints are updated in CORRECTIONS_SUMMARY)

Use this for:
- Understanding `presentation.Send*Response()` patterns
- Event schemas
- Error response formats

---

## 6. ✅ 03-TESTING_STRATEGY.md

**Testing approach and examples**

Covers:
- Unit testing (80% of tests)
- Integration testing (15%)
- E2E testing (5%)
- Security testing (REQUIRED)

---

## 7. 🗄️ 04-DATABASE_MIGRATIONS.sql

**Database schema migrations**

**IMPORTANT**: Use existing schemas:
- ✅ `user_management.magic_links`
- ✅ `user_management.passkeys`
- ✅ `user_management.team_invitations`
- ✅ `import_management.*` (NEW schema for import)
- ❌ NO `onboarding_management` schema

---

## Quick Reference: API Endpoints

### Authentication
```
POST /api/v1/auth/magic-link/request
POST /api/v1/auth/magic-link/verify
POST /api/v1/auth/passkey/register/*
POST /api/v1/auth/passkey/login/*
```

### Tenant Onboarding
```
PUT  /api/v1/tenants/current/setup-preferences
PUT  /api/v1/tenants/current/basics
PUT  /api/v1/tenants/current/subscription
GET  /api/v1/tenants/current/onboarding-state
POST /api/v1/tenants/current/complete-onboarding
```

### User Invitations (NOT /teams!)
```
POST   /api/v1/users/invitations/bulk
GET    /api/v1/users/invitations
POST   /api/v1/users/invitations/accept
DELETE /api/v1/users/invitations/:id
POST   /api/v1/users/invitations/:id/resend
GET    /api/v1/users/activity
```

### Bulk Import
```
GET  /api/v1/import/templates
POST /api/v1/import/validate
POST /api/v1/import/execute
GET  /api/v1/import/:id/status
GET  /api/v1/import/:id/report
```

---

## Module Structure

```
internal/modules/
├── tenant/                          # ✅ EXISTING - Enhance
│   ├── domain/tenant.go            # Has OnboardingState embedded
│   ├── application/services/
│   │   └── onboarding_service.go   # ENHANCE with new methods
│   └── interfaces/http/handlers/
│       └── onboarding_handler.go   # NEW
│
├── auth/                            # ✅ EXISTING - Extend
│   ├── domain/
│   │   ├── magic_link.go           # NEW
│   │   └── passkey.go              # NEW
│   ├── application/services/
│   │   ├── magic_link_service.go   # NEW
│   │   └── passkey_service.go      # NEW
│   └── interfaces/http/handlers/
│       ├── magic_link_handler.go   # NEW
│       └── passkey_handler.go      # NEW
│
├── user/                            # ✅ EXISTING - Extend
│   ├── domain/
│   │   └── team_invitation.go      # NEW
│   ├── application/services/
│   │   └── team_invitation_service.go  # NEW
│   └── interfaces/http/handlers/
│       └── team_invitation_handler.go  # NEW
│
└── import/                          # ✅ NEW MODULE (justified)
    ├── domain/
    │   ├── import_job.go
    │   └── validators/
    ├── application/services/
    └── interfaces/http/handlers/
```

---

## Database Tables

### Use Existing Schemas

```sql
-- Auth tables (in user_management schema)
user_management.magic_links
user_management.passkeys
user_management.team_invitations

-- Tenant onboarding (NO new tables - use existing)
tenant_management.tenants.onboarding_state  -- JSONB field

-- Import (NEW schema justified)
import_management.import_jobs
import_management.validation_cache
import_management.import_templates
```

---

## Security Checklist

Before implementing ANY code:

- [ ] Read `05-SECURITY_AND_TENANT_ISOLATION.md` completely
- [ ] Understand 6-layer tenant isolation architecture
- [ ] Know how to extract `tenant_id` from JWT context
- [ ] Know how to scope repository queries by tenant
- [ ] Understand service-layer tenant validation
- [ ] Know security testing requirements

---

## Implementation Checklist

### Week 1: Auth & Setup
- [ ] Magic link domain entity (`auth/domain/magic_link.go`)
- [ ] Magic link service (`auth/application/services/magic_link_service.go`)
- [ ] Magic link repository (`auth/infrastructure/repositories/magic_link_repository.go`)
- [ ] Magic link handler (`auth/interfaces/http/handlers/magic_link_handler.go`)
- [ ] Passkey domain entity and services
- [ ] Enhance tenant `OnboardingService` with new methods
- [ ] Create tenant onboarding handler
- [ ] Database migrations for magic_links and passkeys

### Week 2: Team & Import
- [ ] Team invitation domain entity (`user/domain/team_invitation.go`)
- [ ] Team invitation service with tenant validation
- [ ] Team invitation repository with tenant scoping
- [ ] Team invitation handler
- [ ] Import module (domain, services, repositories, handlers)
- [ ] CSV validators with security checks
- [ ] Database migrations for team_invitations and import tables

### Week 3: Polish
- [ ] Frontend onboarding views
- [ ] Frontend composables and services
- [ ] i18n translations (EN/FR)
- [ ] E2E tests for all flows
- [ ] Security tests for tenant isolation
- [ ] Performance optimization

---

## Response Format Standards

### ✅ ALWAYS Use Presentation Helpers

```go
import "maagi/internal/shared/presentation"

// Success response
presentation.SendSuccessResponse(c, http.StatusOK, "Action completed", gin.H{
    "field": value,
})

// Error response
presentation.SendErrorResponse(c, http.StatusBadRequest, "Action failed", err)
```

### Results in:

**Success**:
```json
{
  "success": true,
  "message": "Action completed",
  "data": {
    "field": "value"
  }
}
```

**Error**:
```json
{
  "error": "Bad Request",
  "message": "Action failed",
  "details": "error details"
}
```

---

## Common Pitfalls to Avoid

### ❌ DON'T
```go
// ❌ Create new onboarding module
internal/modules/onboarding/

// ❌ Use /api/v1/onboarding/* endpoints
POST /api/v1/onboarding/preferences

// ❌ Use /api/v1/teams/* endpoints
POST /api/v1/teams/invitations/bulk

// ❌ Accept tenant_id from request body
req.TenantID = request.Body.TenantID

// ❌ Custom response formats
c.JSON(200, gin.H{"success": true, "user": user})

// ❌ Create onboarding_management schema
CREATE SCHEMA onboarding_management;

// ❌ Query without tenant_id filter
db.Where("id = ?", id).First(&entity)
```

### ✅ DO
```go
// ✅ Extend existing modules
internal/modules/tenant/application/services/onboarding_service.go

// ✅ Use correct endpoints
PUT /api/v1/tenants/current/setup-preferences
POST /api/v1/users/invitations/bulk

// ✅ Get tenant_id from JWT context
tenantID, _ := c.Get("tenant_id")

// ✅ Use presentation helpers
presentation.SendSuccessResponse(c, 200, "Success", data)

// ✅ Use existing schemas
user_management.magic_links

// ✅ Always include tenant_id in queries
db.Where("id = ? AND tenant_id = ?", id, tenantID).First(&entity)
```

---

## Getting Help

**Questions about**:
- Architecture → Read `CORRECTIONS_SUMMARY.md`
- Security → Read `05-SECURITY_AND_TENANT_ISOLATION.md`
- Implementation → Read `00-IMPLEMENTATION_PLAN_REVISED.md`
- API patterns → Read `01-IMPLEMENTATION_PLAN.md` (code examples)
- Testing → Read `03-TESTING_STRATEGY.md`

**Still unclear?**
- Check existing modules: `auth`, `tenant`, `user`
- Look at existing handlers for patterns
- Review `internal/shared/presentation/errors.go` for response helpers

---

**Document Version**: 1.0  
**Last Updated**: 2025-10-04  
**Status**: Ready for Implementation  
**Next Steps**: Read CORRECTIONS_SUMMARY.md → Read Security doc → Start implementing
