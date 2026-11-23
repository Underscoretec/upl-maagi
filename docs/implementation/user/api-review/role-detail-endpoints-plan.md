# Role Detail Endpoints Implementation Plan

**Date**: 2025-11-28
**Status**: In Progress
**Author**: Claude Code

---

## Overview

This document outlines the implementation plan for two missing endpoints needed to support the role detail view in the frontend:

1. `GET /api/v1/roles/:id/users` - Get all users assigned to a specific role
2. `GET /api/v1/roles/:id/permissions` - Get all permissions for a specific role

## Current State Analysis

### Existing Infrastructure

| Component | Status | Location |
|-----------|--------|----------|
| User Repository | `FindActiveUsersByRole()` exists | `internal/modules/user/infrastructure/repositories/user_repository.go:159` |
| Role Repository | `FindByID()` with Preload("Permissions") | `internal/modules/user/infrastructure/repositories/role_repository.go:25` |
| Role Handler | Has CRUD operations | `internal/modules/user/interfaces/http/handlers/role_handler.go` |
| Service Interface | Missing new methods | `internal/modules/user/application/interfaces/role_service.go` |
| Routes | Missing new routes | `cmd/api/bootstrap/modules/user.go:299-307` |

### Gap Identified

The repository layer already supports:
- Getting users by role slug via `FindActiveUsersByRole(roleSlug)`
- Getting role with permissions via `FindByID()` with Preload

Missing pieces:
- Service interface methods
- Service implementation
- HTTP handler methods
- Route registration
- Unit tests

---

## Implementation Steps

### Step 1: Update Service Interface

**File**: `internal/modules/user/application/interfaces/role_service.go`

Add two new methods:
```go
// GetRoleUsers returns all users assigned to a specific role
GetRoleUsers(ctx context.Context, tenantID domain.ID, roleID domain.ID) ([]*userDomain.User, error)

// GetRolePermissions returns all permissions for a specific role
GetRolePermissions(ctx context.Context, tenantID domain.ID, roleID domain.ID) ([]userDomain.Permission, error)
```

### Step 2: Implement Service Methods

**File**: `internal/modules/user/application/services/role_management_service.go`

Implement:
- `GetRoleUsers()` - Uses existing `userRepo.FindActiveUsersByRole()`
- `GetRolePermissions()` - Uses existing `roleRepo.FindByID()` with Preload

### Step 3: Add Handler Methods

**File**: `internal/modules/user/interfaces/http/handlers/role_handler.go`

Add:
- `GetRoleUsers(c *gin.Context)` - Handler for GET /roles/:id/users
- `GetRolePermissions(c *gin.Context)` - Handler for GET /roles/:id/permissions

### Step 4: Register Routes

**File**: `cmd/api/bootstrap/modules/user.go`

Add routes in the roles group:
```go
roles.GET("/:id/users", roleHandler.GetRoleUsers)
roles.GET("/:id/permissions", roleHandler.GetRolePermissions)
```

### Step 5: Update Mock and Add Tests

**File**: `internal/modules/user/interfaces/http/handlers/role_handler_test.go`

- Update `MockRoleManagementService` with new methods
- Add test cases for both new endpoints

---

## API Specification

### GET /api/v1/roles/:id/users

**Description**: Returns all active users assigned to a specific role

**Request**:
- Method: GET
- Path: `/api/v1/roles/:id/users`
- Headers: `Authorization: Bearer <token>`
- Path Params: `id` - Role UUID

**Response** (200 OK):
```json
{
  "success": true,
  "message": "Role users retrieved successfully",
  "data": {
    "users": [
      {
        "id": "uuid",
        "email": "user@example.com",
        "first_name": "John",
        "last_name": "Doe",
        "status": "active",
        "tenant_id": "uuid",
        "department_id": "uuid"
      }
    ],
    "total_count": 1
  }
}
```

**Error Responses**:
- 400 Bad Request: Invalid role ID format
- 401 Unauthorized: Missing or invalid token
- 404 Not Found: Role not found

### GET /api/v1/roles/:id/permissions

**Description**: Returns all permissions assigned to a specific role

**Request**:
- Method: GET
- Path: `/api/v1/roles/:id/permissions`
- Headers: `Authorization: Bearer <token>`
- Path Params: `id` - Role UUID

**Response** (200 OK):
```json
{
  "success": true,
  "message": "Role permissions retrieved successfully",
  "data": {
    "permissions": [
      {
        "id": "uuid",
        "name": "Create Users",
        "slug": "users:create",
        "description": "Permission to create new users",
        "category": "user_management"
      }
    ],
    "total_count": 5
  }
}
```

**Error Responses**:
- 400 Bad Request: Invalid role ID format
- 401 Unauthorized: Missing or invalid token
- 404 Not Found: Role not found

---

## Testing Strategy

### Unit Tests

1. **GetRoleUsers Tests**:
   - Successful retrieval with users
   - Role not found
   - Empty users list
   - Invalid role ID format

2. **GetRolePermissions Tests**:
   - Successful retrieval with permissions
   - Role not found
   - Empty permissions list
   - Invalid role ID format

### Integration Testing

- Verify endpoints work with actual database
- Verify proper tenant isolation
- Verify authentication/authorization

---

## Files to Modify

| File | Changes |
|------|---------|
| `internal/modules/user/application/interfaces/role_service.go` | Add 2 new methods |
| `internal/modules/user/application/services/role_management_service.go` | Implement 2 new methods |
| `internal/modules/user/interfaces/http/handlers/role_handler.go` | Add 2 new handlers |
| `cmd/api/bootstrap/modules/user.go` | Register 2 new routes |
| `internal/modules/user/interfaces/http/handlers/role_handler_test.go` | Update mock, add tests |

---

## Estimated Effort

| Task | Time |
|------|------|
| Update service interface | 5 min |
| Implement service methods | 15 min |
| Add HTTP handlers | 15 min |
| Register routes | 5 min |
| Write unit tests | 30 min |
| Documentation | 10 min |
| **Total** | ~80 min |

---

## Risks and Mitigations

| Risk | Mitigation |
|------|------------|
| Repository method signature mismatch | Review `FindActiveUsersByRole` - currently uses slug, may need role ID |
| Performance with large user sets | Consider pagination for `/users` endpoint |
| Permission visibility | Ensure proper tenant isolation in permission retrieval |

---

## Dependencies

- Existing repository methods must work correctly
- Auth middleware must provide tenant_id and user_id in context
- Role permissions must be preloaded correctly by GORM

---

## Next Steps

1. Implement changes following the steps above
2. Run existing tests to ensure no regressions
3. Run new tests to verify new functionality
4. Update progress report with results
