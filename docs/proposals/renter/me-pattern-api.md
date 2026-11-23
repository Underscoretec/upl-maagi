# Proposal: `/me` Pattern for Renter Portal API

## Context

The owner portal uses `/api/v1/owners/me/*` extensively with a `getOwnerIDFromUserContext()` helper that resolves `user_id` → `owner.id` via `OwnerRepository.GetByUserID()`. The renter portal has no equivalent — it requires the frontend to first call `/rental/renters/by-user/{user_id}` to get the renter profile, then filter leases manually.

## Problem

Currently the renter dashboard must:
1. Get the authenticated user's ID from the auth store
2. Call `GET /rental/renters/by-user/{user_id}` to resolve the renter profile ID
3. Call `GET /rental/leases?renter_id={renter_id}&status=active` to get their leases

This 2-step lookup is fragile (errors silently swallowed), inefficient, and inconsistent with the owner portal pattern.

## Proposed Endpoints

| Endpoint | Purpose |
|----------|---------|
| `GET /api/v1/rental/renters/me` | Get current renter's profile |
| `GET /api/v1/rental/renters/me/leases` | Get current renter's leases |
| `GET /api/v1/rental/renters/me/payments` | Get current renter's payment history |
| `GET /api/v1/rental/renters/me/maintenance` | Get current renter's maintenance requests |
| `GET /api/v1/rental/renters/me/documents` | Get current renter's documents |

## Implementation Approach (Follows Owner Pattern)

### Backend

1. **Create `RenterPortalHandler`** (like `OwnerPortalHandler` in `internal/modules/owner/interfaces/http/handlers/owner_portal_handler.go`)
   - Inject `RenterProfileRepository`
   - Implement `getRenterIDFromUserContext()` using `RenterProfileRepository.GetByUserID(ctx, userID, tenantID)`

2. **Create `renter_portal_routes.go`** under `internal/modules/rental/presentation/routes/`
   - Route group: `/api/v1/rental/renters/me`
   - Same middleware chain as owner portal (AuthMiddleware, TenantContextMiddleware, DataAccessMiddleware)

3. **Register routes** in `RentalModule.RegisterRoutes()`

### Frontend

- Replace 2-step lookup with direct calls:
  - `renterService.getMyProfile()` → `GET /rental/renters/me`
  - `leaseApi.getMyLeases()` → `GET /rental/renters/me/leases`
- Renter dashboard `fetchLeases()` becomes a single API call

### Reference Implementation (Owner Pattern)

**Routes:** `internal/modules/owner/presentation/routes/owner_portal_routes.go`
```
/api/v1/owners/me/
├── /home (dashboard)
├── /properties
├── /financial/* (balance, summary, statements)
├── /payments* (including overdue)
├── /documents*
├── /messages*
├── /activities*
├── /agreements*
├── /engagements
├── /analytics
├── /maintenance
└── /reports/*
```

**User ID Resolution:** `internal/modules/owner/interfaces/http/handlers/owner_portal_handler.go` lines 43-72
```go
owner, err := h.ownerRepo.GetByUserID(c.Request.Context(), tenantID, userID)
if err != nil {
    return sharedDomain.ID{}, sharedDomain.ID{}, fmt.Errorf("owner profile not linked to user account: %w", err)
}
return owner.ID, tenantID, nil
```

### Key Files

| Component | File Path |
|-----------|-----------|
| Owner Portal Routes (reference) | `internal/modules/owner/presentation/routes/owner_portal_routes.go` |
| Owner Portal Handler (reference) | `internal/modules/owner/interfaces/http/handlers/owner_portal_handler.go` |
| Owner Repository (reference) | `internal/modules/owner/infrastructure/repositories/owner_repository.go` |
| Renter Repository (has GetByUserID) | `internal/modules/rental/infrastructure/repositories/renter_repository.go` |
| Renter Handler (new portal handler) | `internal/modules/rental/presentation/handlers/renter_portal_handler.go` (NEW) |
| Renter Portal Routes (new) | `internal/modules/rental/presentation/routes/renter_portal_routes.go` (NEW) |

## Known Issues with Owner `/me` Pattern to Avoid

- The fallback `user_id == owner_id` assumption in the owner handler should NOT be replicated — always require a proper `GetByUserID` lookup
- Error handling for users without a renter profile should return a clear 404 with a helpful message, not a 500

## Benefits

- Eliminates the 2-request pattern (get profile → filter leases) currently needed
- Backend can optimize queries (single JOIN instead of separate queries)
- Consistent with the owner portal pattern
- The middleware chain handles auth + tenant context automatically
- Backend can apply role-based scoping (renter only sees their own data)
