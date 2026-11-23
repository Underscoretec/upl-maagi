# Role Endpoints Optimization - Implementation Plan

**Date**: 2025-11-28
**Status**: IN PROGRESS
**Author**: Claude Code

---

## Problem Statement

The current role endpoints require multiple API calls to get complete data:

| View | Current Calls | Issue |
|------|---------------|-------|
| List (`/roles`) | 1 call | Missing `user_count` |
| Detail (`/roles/:id`) | 3 calls: role + users + permissions | Multiple round trips |

This leads to:
- Poor user experience (loading states, latency)
- Inefficient network usage
- Complex frontend state management

---

## Solution Design

### 1. List View Optimization (Option 2)

**Change**: Always include `user_count` in `GET /api/v1/roles` response

**Implementation**:
- Add repository method `GetRoleUserCounts(ctx, tenantID, roleIDs)` using efficient SQL:
  ```sql
  SELECT role_id, COUNT(user_id) as user_count
  FROM user_management.user_roles ur
  JOIN user_management.users u ON ur.user_id = u.id
  WHERE u.tenant_id = $1 AND u.status = 'active'
  GROUP BY role_id
  ```
- Create response DTO `RoleWithUserCount` in handler layer
- Update `ListRoles` handler to populate user counts

**API Response Change**:
```json
{
  "roles": [
    {
      "id": "...",
      "name": "Agency Administrator",
      "user_count": 2,  // NEW FIELD
      ...
    }
  ]
}
```

### 2. Detail View Optimization (Option 1)

**Change**: Support `?include=users,permissions` query parameter on `GET /api/v1/roles/:id`

**Implementation**:
- Parse `include` query parameter in `GetRole` handler
- Conditionally fetch and include users/permissions based on parameter
- Return composite response when requested

**API Examples**:
```
GET /api/v1/roles/:id                           -> role only
GET /api/v1/roles/:id?include=users             -> role + users
GET /api/v1/roles/:id?include=permissions       -> role + permissions
GET /api/v1/roles/:id?include=users,permissions -> role + users + permissions
```

**Response with includes**:
```json
{
  "id": "...",
  "name": "Agency Administrator",
  "permissions": [...],      // when include=permissions
  "users": [...],            // when include=users
  "user_count": 2            // always included when users requested
}
```

---

## Files to Modify

### Backend

1. **Repository Interface** (`internal/modules/user/domain/repositories.go`)
   - Add `GetRoleUserCounts(ctx, tenantID, roleIDs) (map[ID]int, error)`

2. **Repository Implementation** (`internal/modules/user/infrastructure/repositories/role_repository.go`)
   - Implement `GetRoleUserCounts` with efficient SQL

3. **Service Interface** (`internal/modules/user/application/interfaces/role_service.go`)
   - Add `GetRoleUserCounts(ctx, tenantID, roleIDs) (map[ID]int, error)`

4. **Service Implementation** (`internal/modules/user/application/services/role_management_service.go`)
   - Implement `GetRoleUserCounts`

5. **Handler** (`internal/modules/user/interfaces/http/handlers/role_handler.go`)
   - Update `ListRoles` to include user counts
   - Update `GetRole` to support `?include` parameter
   - Create response DTOs for enriched responses

6. **Tests** (`internal/modules/user/interfaces/http/handlers/role_handler_test.go`)
   - Add tests for user count in list response
   - Add tests for include parameter

### Frontend

7. **Role Service** (`frontend/maagi-ui/src/services/roleService.ts`)
   - Update `getRoleById` to support include parameter
   - Parse `user_count` from list response

8. **Role Detail View** (`frontend/maagi-ui/src/features/roles/views/RoleDetailView.vue`)
   - Use single API call with `?include=users,permissions`

---

## Implementation Order

1. Backend: Add `GetRoleUserCounts` to repository
2. Backend: Update `ListRoles` handler with user counts
3. Backend: Add `?include` support to `GetRole` handler
4. Frontend: Update service and views
5. Test end-to-end

---

## Backward Compatibility

- All changes are additive (new fields, optional parameters)
- Existing API consumers will continue to work
- Frontend can progressively adopt new features

---

## Progress Tracking

| Task | Status | Notes |
|------|--------|-------|
| Create implementation plan | DONE | This document |
| Add repository method | DONE | `GetUserCountsByRoleIDs` added to both user and auth repos |
| Add shared interface | DONE | Added to `shared/repositories/role_repository.go` |
| Add service method | DONE | `GetRoleUserCounts` in service interface and implementation |
| Update ListRoles handler | DONE | Response DTO `RoleWithUserCount` with embedded role + `user_count` |
| Add include parameter | DONE | `?include=users,permissions` support in GetRole handler |
| Update frontend | DONE | `getRoleWithDetails()` and `RoleDetailView.vue` updated |
| Test changes | DONE | API tests verified |

---

**Implementation Complete**

### Summary of Changes

**Backend:**
- `role_repository.go` (user module): Added `GetUserCountsByRoleIDs()`
- `role_repository.go` (auth module): Added `GetUserCountsByRoleIDs()`
- `role_repository.go` (shared interface): Added `GetUserCountsByRoleIDs()` to interface
- `role_service.go` (interface): Added `GetRoleUserCounts()`
- `role_management_service.go`: Implemented `GetRoleUserCounts()`
- `role_handler.go`:
  - Added `RoleWithUserCount` response DTO
  - Updated `ListRoles` to include user counts
  - Added `?include=users,permissions` support to `GetRole`
  - Added `splitAndTrim()` helper function

**Frontend:**
- `roleService.ts`:
  - Updated `getRoleById()` to support `include` parameter
  - Added `getRoleWithDetails()` for single-call data loading
- `RoleDetailView.vue`:
  - Updated `loadRole()` to use `getRoleWithDetails()` (reduces API calls from 3 to 2)

### API Examples

**List View (now includes user_count):**
```
GET /api/v1/roles
Response: { "roles": [{ "id": "...", "name": "...", "user_count": 2, ... }] }
```

**Detail View (with includes):**
```
GET /api/v1/roles/:id?include=users,permissions
Response: { "id": "...", "name": "...", "users": [...], "user_count": 2, "permissions": [...] }
```
