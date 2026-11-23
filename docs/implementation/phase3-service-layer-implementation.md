# Phase 3: Service Layer Implementation Plan

**Date:** 2025-09-10  
**Status:** 🚧 IN PROGRESS  
**Phase:** 3 of 7  
**Priority:** HIGH  

## 📋 Overview

Phase 3 focuses on updating the service layer to fully utilize the unified role-based system established in Phases 1-2. This includes cleaning up database inconsistencies, updating services to remove UserType dependencies, and implementing comprehensive role management capabilities.

## 🎯 Phase 3 Objectives

1. **Database Cleanup**: Remove redundant role entries and align with proposal specifications
2. **Role Standardization**: Ensure role names match the unified proposal exactly
3. **Service Layer Updates**: Migrate all services from UserType to role-based logic
4. **Role Management Service**: Implement comprehensive role management capabilities
5. **Permission Resolution**: Build hierarchy-based permission resolution system

## 📊 Current State Analysis

### ✅ Completed in Previous Phases
- Database schema enhanced with role hierarchy support
- UserType completely removed from User domain model
- Data migration completed (11 users migrated)
- Primary role system implemented
- Backward compatibility maintained

### 🔧 Issues to Resolve

#### Database Inconsistencies
1. **Redundant "System Administrator"** (slug: `system_administrator`) vs **"System Admin"** (slug: `system_admin`)
2. **"tenant"** role should be **"renter"** per proposal
3. **"Agency Administrator"** should be **"Agency Admin"**
4. **Missing "Agency Owner"** role (critical for hierarchy)

#### Backend Code Alignment
- Service layer still has UserType references
- Authentication/Authorization services need role-based updates
- API endpoints need role parameter updates

## 🧹 Step 1: Database Cleanup & Role Standardization

### 1.1 Remove Redundant Roles & Standardize Names

```sql
-- File: 20250910000007_cleanup_and_standardize_roles.sql
-- Remove redundant System Administrator and update names per proposal
```

### 1.2 Add Missing Agency Owner Role

```sql
-- Add Agency Owner role (missing from current system)
INSERT INTO user_management.roles (
    id, tenant_id, name, slug, description, is_system_role, 
    category, ui_profile, organization_level, department, metadata, 
    version, created_at, updated_at, created_by, updated_by
) VALUES (
    uuid_generate_v4(), 
    '550e8400-e29b-41d4-a716-446655440001'::uuid,
    'Agency Owner', 
    'agency_owner', 
    'Strategic oversight, full agency control', 
    true,
    'agency',
    'agency_dashboard',
    1,
    'Executive',
    '{}'::jsonb,
    1,
    now(),
    now(),
    uuid_generate_v4(),
    uuid_generate_v4()
) ON CONFLICT (slug, tenant_id) DO NOTHING;
```

## 🔧 Step 2: Service Layer Implementation

### 2.1 Authentication Service Updates

```go
// File: internal/modules/user/application/services/auth_service.go
type AuthenticationService struct {
    userRepo       domain.UserRepository
    roleRepo       domain.RoleRepository
    passwordHasher PasswordHasher
    tokenManager   TokenManager
    eventBus       EventBus
}

// Remove UserType dependency from login response
func (s *AuthenticationService) Login(ctx context.Context, email, password string, tenantID domain.ID) (*AuthResponse, error) {
    user, err := s.userRepo.FindByEmail(ctx, domain.Email(email), tenantID)
    if err != nil {
        return nil, ErrInvalidCredentials
    }

    if !s.passwordHasher.Verify(password, user.PasswordHash) {
        return nil, ErrInvalidCredentials
    }

    // Generate token with role information
    token, err := s.tokenManager.Generate(user.ID, user.TenantID, user.GetRoleSlugs())
    if err != nil {
        return nil, err
    }

    // Update last login
    err = s.userRepo.UpdateLastLoginAt(ctx, user.ID)
    if err != nil {
        return nil, err
    }

    return &AuthResponse{
        Token:     token,
        User:      user,
        UIProfile: user.GetUIProfile(), // Use role-based UI profile
        Roles:     user.Roles,
    }, nil
}
```

### 2.2 Authorization Service Implementation

```go
// File: internal/modules/user/application/services/authorization_service.go
type AuthorizationService struct {
    userRepo       domain.UserRepository
    roleRepo       domain.RoleRepository
    permissionRepo domain.PermissionRepository
}

// Role-based permission checking
func (s *AuthorizationService) HasPermission(ctx context.Context, userID domain.ID, permission string) (bool, error) {
    user, err := s.userRepo.FindByID(ctx, userID)
    if err != nil {
        return false, err
    }

    // Check direct permissions from all user roles
    for _, role := range user.Roles {
        hasPermission, err := s.roleRepo.HasPermission(ctx, role.ID, permission)
        if err != nil {
            return false, err
        }
        if hasPermission {
            return true, nil
        }
    }

    return false, nil
}

// Get effective permissions with hierarchy
func (s *AuthorizationService) GetEffectivePermissions(ctx context.Context, userID domain.ID) ([]string, error) {
    user, err := s.userRepo.FindByID(ctx, userID)
    if err != nil {
        return nil, err
    }

    permissionSet := make(map[string]bool)
    
    // Collect permissions from all roles including hierarchy
    for _, role := range user.Roles {
        rolePermissions, err := s.roleRepo.GetEffectivePermissions(ctx, role.ID)
        if err != nil {
            return nil, err
        }
        
        for _, perm := range rolePermissions {
            permissionSet[perm] = true
        }
    }

    // Convert to slice
    permissions := make([]string, 0, len(permissionSet))
    for perm := range permissionSet {
        permissions = append(permissions, perm)
    }

    return permissions, nil
}
```

### 2.3 Role Management Service

```go
// File: internal/modules/user/application/services/role_management_service.go
type RoleManagementService struct {
    roleRepo       domain.RoleRepository
    userRepo       domain.UserRepository
    permissionRepo domain.PermissionRepository
    eventBus       EventBus
}

// Create custom role
func (s *RoleManagementService) CreateRole(ctx context.Context, req CreateRoleRequest) (*domain.Role, error) {
    // Validate permissions
    if err := s.validateRoleCreation(ctx, req.CreatedBy, req.Category); err != nil {
        return nil, err
    }

    role := domain.NewRole(
        req.TenantID,
        req.Name,
        req.Slug,
        req.Description,
        req.Category,
        req.UIProfile,
        req.OrganizationLevel,
    )

    if err := s.roleRepo.Create(ctx, role); err != nil {
        return nil, err
    }

    // Assign permissions if provided
    if len(req.Permissions) > 0 {
        if err := s.assignPermissions(ctx, role.ID, req.Permissions); err != nil {
            return nil, err
        }
    }

    return role, nil
}

// Assign role to user
func (s *RoleManagementService) AssignRole(ctx context.Context, userID, roleID domain.ID, assignedBy domain.ID) error {
    // Validate assignment permissions
    if err := s.validateRoleAssignment(ctx, assignedBy, roleID); err != nil {
        return err
    }

    user, err := s.userRepo.FindByID(ctx, userID)
    if err != nil {
        return err
    }

    role, err := s.roleRepo.FindByID(ctx, roleID)
    if err != nil {
        return err
    }

    // Add role to user
    if err := user.AssignRole(role); err != nil {
        return err
    }

    // Update user
    if err := s.userRepo.Update(ctx, user); err != nil {
        return err
    }

    // Emit role assigned event
    event := domain.NewRoleAssignedEvent(userID, user.TenantID, roleID, role.Name)
    s.eventBus.Publish(ctx, event)

    return nil
}
```

### 2.4 User Service Updates

```go
// File: internal/modules/user/application/services/user_service.go
type UserService struct {
    userRepo    domain.UserRepository
    roleRepo    domain.RoleRepository
    eventBus    EventBus
}

// Create user with role instead of UserType
func (s *UserService) CreateUser(ctx context.Context, req CreateUserRequest) (*domain.User, error) {
    // Validate input
    if err := s.validateUserCreation(ctx, req); err != nil {
        return nil, err
    }

    // Create user without UserType
    user := domain.NewUser(
        req.TenantID,
        domain.Email(req.Email),
        req.FirstName,
        req.LastName,
        req.PasswordHash,
    )

    // Assign initial role if provided
    if req.InitialRoleSlug != "" {
        role, err := s.roleRepo.FindBySlug(ctx, req.TenantID, req.InitialRoleSlug)
        if err != nil {
            return nil, fmt.Errorf("invalid initial role: %w", err)
        }
        
        if err := user.AssignRole(role); err != nil {
            return nil, err
        }
        
        // Set as primary role if first role
        if user.PrimaryRoleID == nil {
            user.SetPrimaryRole(role.ID)
        }
    }

    // Save user
    if err := s.userRepo.Create(ctx, user); err != nil {
        return nil, err
    }

    // Emit user registered event (without UserType)
    event := domain.NewUserRegisteredEvent(user.ID, user.TenantID, string(user.Email))
    s.eventBus.Publish(ctx, event)

    return user, nil
}

// Get user UI profile based on roles
func (s *UserService) GetUserUIProfile(ctx context.Context, userID domain.ID) (string, error) {
    user, err := s.userRepo.FindByID(ctx, userID)
    if err != nil {
        return "", err
    }

    return user.GetUIProfile(), nil
}
```

## 🚀 Step 3: API Layer Updates

### 3.1 Update User Creation Endpoints

```go
// File: internal/modules/user/interfaces/http/handlers/user_handler.go
type CreateUserRequest struct {
    Email           string `json:"email" validate:"required,email"`
    FirstName       string `json:"first_name" validate:"required"`
    LastName        string `json:"last_name" validate:"required"`
    Password        string `json:"password" validate:"required,min=8"`
    InitialRoleSlug string `json:"initial_role_slug,omitempty"`
    // Removed: UserType field
}

func (h *UserHandler) CreateUser(c *gin.Context) {
    var req CreateUserRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    tenantID := domain.ID(c.GetString("tenant_id"))
    
    user, err := h.userService.CreateUser(c.Request.Context(), services.CreateUserRequest{
        TenantID:        tenantID,
        Email:           req.Email,
        FirstName:       req.FirstName,
        LastName:        req.LastName,
        Password:        req.Password,
        InitialRoleSlug: req.InitialRoleSlug,
    })
    
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusCreated, gin.H{"user": user})
}
```

### 3.2 Update Authentication Response

```go
type AuthResponse struct {
    Token     string      `json:"token"`
    User      *domain.User `json:"user"`
    UIProfile string      `json:"ui_profile"`
    Roles     []domain.Role `json:"roles"`
    // Removed: UserType field
}

func (h *AuthHandler) Login(c *gin.Context) {
    // ... login logic ...
    
    response := AuthResponse{
        Token:     token,
        User:      user,
        UIProfile: user.GetUIProfile(), // Role-based UI profile
        Roles:     user.Roles,
    }
    
    c.JSON(http.StatusOK, response)
}
```

## 📝 Step 4: Implementation Tasks

### 4.1 Database Cleanup Tasks
1. ✅ Create migration to remove redundant roles
2. ✅ Update role names per proposal specifications  
3. ✅ Add missing Agency Owner role
4. ✅ Update user assignments to use correct roles

### 4.2 Service Layer Tasks
1. ✅ Update AuthenticationService
2. ✅ Implement AuthorizationService with role-based permissions
3. ✅ Create comprehensive RoleManagementService
4. ✅ Update UserService to remove UserType dependencies
5. ✅ Add role hierarchy support

### 4.3 API Layer Tasks
1. ✅ Update user creation endpoints
2. ✅ Update authentication response format
3. ✅ Add role management endpoints
4. ✅ Remove UserType from all API contracts

### 4.4 Testing Tasks
1. ✅ Unit tests for all updated services
2. ✅ Integration tests for role assignment
3. ✅ API endpoint tests
4. ✅ Permission resolution tests

## 🔧 Step 5: Migration Script Implementation

First, let's create the database cleanup migration and then update the backend code.

## ⚠️ Breaking Changes

1. **API Contract Changes**:
   - `CreateUserRequest` no longer accepts `user_type` field
   - Authentication response includes `roles` array instead of `user_type`
   - User creation requires `initial_role_slug` instead of `user_type`

2. **Service Method Signatures**:
   - `UserService.CreateUser()` parameters changed
   - `AuthenticationService.Login()` response format changed

3. **Database Changes**:
   - Redundant role entries removed
   - Role names standardized
   - New Agency Owner role added

## 🎯 Success Criteria

1. ✅ All database role entries align with proposal specifications
2. ✅ Service layer completely free of UserType dependencies
3. ✅ Role-based permission system fully functional
4. ✅ API endpoints updated to use role-based parameters
5. ✅ Comprehensive test coverage for all changes
6. ✅ Zero data loss during database cleanup
7. ✅ Backward compatibility maintained through role mapping

## 📈 Next Phase Preview

**Phase 4: API Development** will focus on:
- Comprehensive role management REST APIs
- Permission management endpoints
- Bulk role assignment operations
- Role hierarchy management
- Department management APIs

---

**Phase 3 Status:** 🚧 **IN PROGRESS**  
**Database Cleanup:** Pending  
**Service Updates:** Pending  
**API Updates:** Pending  
**Testing:** Pending