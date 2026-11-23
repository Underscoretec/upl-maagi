# RBAC/PBAC Improvements Implementation

**Implementation of Alternative 4: Enhanced Custom Solution**

This folder contains the implementation documentation for the RBAC/PBAC improvements based on the proposal at `docs/proposals/user/RBAC_PBAC_ALTERNATIVES_PROPOSAL.md` (v1.5).

## Documents

| Document | Description |
|----------|-------------|
| [01-IMPLEMENTATION-PLAN.md](./01-IMPLEMENTATION-PLAN.md) | Detailed implementation plan with tasks and phases |
| [02-PROGRESS-REPORT.md](./02-PROGRESS-REPORT.md) | Progress tracker updated after each task completion |

## Overview

Alternative 4 (Enhanced Custom Solution) addresses the following issues:

| Issue | Solution |
|-------|----------|
| `uiProfile` undefined in frontend | Standardize login response + fix frontend extraction |
| `hasPermission` returns false incorrectly | Use profile from login response, not JWT |
| Permission checking inconsistent | Single `UnifiedAuthorizationService` |
| No permission caching | PostgreSQL UNLOGGED table cache |
| Cache invalidation missing | Outbox pattern + NATS event propagation |
| Cross-tenant admin checks ad-hoc | Centralized in authorization service |

## Architecture

```
Login Flow:
  POST /auth/login -> Response: tokens + profile (NOT in JWT)

Authorization Flow:
  Request with JWT -> JWT Middleware (extract user_id, tenant_id)
                   -> UnifiedAuthorizationService
                   -> Check PostgreSQL cache -> Evaluate -> Cache + Audit

Cache Invalidation:
  Role/Permission Change -> PostgreSQL Trigger -> messaging.event_outbox
                        -> OutboxProcessor -> NATS JetStream
                        -> All instances clear cache
```

## Key Components

### Backend
- `UnifiedAuthorizationService` - Single authorization entry point
- `PostgresPermissionCache` - UNLOGGED table for fast permission lookups
- `CacheInvalidationHandler` - NATS event handler for cache clearing
- Database migration - New tables for cache, audit, and policy overrides

### Frontend
- Fixed auth store to use profile from login response
- `hasPermission` uses stored profile, not JWT claims
- Route guards use profile-based permission checks

## Related Files

### Proposal
- `docs/proposals/user/RBAC_PBAC_ALTERNATIVES_PROPOSAL.md`

### Backend Implementation
- `internal/modules/auth/application/services/unified_authorization.go`
- `internal/modules/auth/infrastructure/cache/postgres_permission_cache.go`
- `internal/modules/auth/infrastructure/events/cache_invalidation_handler.go`
- `internal/infrastructure/database/migrations/YYYYMMDDHHMMSS_enhanced_authorization.sql`

### Frontend Implementation
- `frontend/maagi-ui/src/stores/auth.ts`
- `frontend/maagi-ui/src/services/authApi.ts`
- `frontend/maagi-ui/src/router/guards.ts`

## Testing

All new code must have passing tests:
- Backend: Unit tests for services and handlers
- Frontend: Unit tests for stores and services
- Integration: API endpoint tests
- E2E: All 7 UI profiles validated
