# Auth/User Module Conflict Resolution Proposal

**Date**: September 2025  
**Status**: Proposal for Review  
**Priority**: High - Blocking frontend development and gRPC integration  

## Problem Statement

The MAAGI project has significant architectural conflicts between the `auth` and `user` modules that are preventing:
- Clean compilation of user module services
- Integration of User Management gRPC service
- Proper dependency injection and service registration
- Clear business logic boundaries

### Key Issues
1. **Repository Interface Mismatches**: Different method signatures between auth and user module repository interfaces
2. **Missing Repository Implementations**: User module lacks concrete repository implementations
3. **Circular Dependencies**: Auth module imports user domain while user module needs auth interfaces
4. **Business Logic Overlap**: Unclear ownership of user creation, role management, and password operations

## Proposed Solution: Unified Repository Architecture

### Phase 1: Immediate Resolution (Priority 1 - This Sprint)

#### 1.1 Consolidate Repository Interfaces
**Goal**: Create unified repository contracts that both modules can use

**Action Plan**:
```
/Users/seby/Projects/MAAGI/internal/shared/repositories/
├── user_repository.go          # Unified UserRepository interface
├── role_repository.go          # Unified RoleRepository interface  
├── permission_repository.go    # Unified PermissionRepository interface
└── policy_repository.go        # Unified PolicyRepository interface
```

**Benefits**:
- Single source of truth for repository contracts
- Eliminates interface mismatches
- Enables proper dependency injection

#### 1.2 Create User Module Repository Implementations
**Goal**: Implement concrete repositories in user module

**Action Plan**:
```
/Users/seby/Projects/MAAGI/internal/modules/user/infrastructure/repositories/
├── user_repository.go          # Implements shared UserRepository interface
├── role_repository.go          # Implements shared RoleRepository interface
├── permission_repository.go    # Implements shared PermissionRepository interface
└── policy_repository.go        # Implements shared PolicyRepository interface
```

**Implementation Strategy**:
- Copy auth module repository implementations as base
- Enhance with user module specific methods
- Ensure compatibility with existing auth module usage

#### 1.3 Update Repository Interface Definitions
**Goal**: Merge auth and user repository interfaces into unified contracts

**Changes Required**:

**Current Auth RoleRepository** (17 methods):
```go
FindByName(ctx context.Context, tenantID domain.ID, name string) (*Role, error)
FindGlobalRoles(ctx context.Context) ([]*Role, error)
// + 15 other methods
```

**Current User RoleRepository** (15 methods):
```go
FindByCategory(ctx context.Context, tenantID domain.ID, category string) ([]*Role, error)
// + 14 other methods (missing FindByName, FindGlobalRoles)
```

**Proposed Unified RoleRepository** (19 methods):
```go
// Core methods (from both modules)
FindByID(ctx context.Context, id domain.ID) (*Role, error)
FindBySlug(ctx context.Context, tenantID domain.ID, slug string) (*Role, error)
FindByName(ctx context.Context, tenantID domain.ID, name string) (*Role, error)     // From auth
FindByCategory(ctx context.Context, tenantID domain.ID, category string) ([]*Role, error) // From user
FindGlobalRoles(ctx context.Context) ([]*Role, error)                              // From auth
FindSystemRoles(ctx context.Context) ([]*Role, error)                              // From user
// ... all other methods merged
```

### Phase 2: Business Logic Separation (Priority 2 - Next Sprint)

#### 2.1 Define Clear Module Boundaries

**Auth Module Responsibilities**:
- Authentication (login, logout, token generation)
- Session management
- Password verification during authentication
- Token validation and refresh

**User Module Responsibilities**:
- User lifecycle management (CRUD operations)
- Role and permission management (RBAC)
- User preferences and settings
- User activity tracking
- Password change operations
- User profile management

#### 2.2 Consolidate User Creation
**Problem**: Two different entry points for user creation

**Current State**:
- `AuthService.RegisterUser()` - For authentication setup
- `UserService.CreateUser()` - For user management

**Proposed Solution**:
- **Primary**: `UserService.CreateUser()` - Comprehensive user creation
- **Secondary**: `AuthService.RegisterUser()` - Calls UserService.CreateUser() + adds auth setup
- **Event-Driven**: UserCreated event triggers auth setup

#### 2.3 Centralize Role Management
**Problem**: Role operations scattered across modules

**Proposed Solution**:
- **User Module**: Owns all role management (create, assign, revoke, hierarchy)
- **Auth Module**: Consumes role data for authorization decisions
- **Communication**: Events and shared interfaces

### Phase 3: Implementation Plan

#### 3.1 Step-by-Step Implementation

**Step 1: Create Shared Repository Interfaces** (2 hours)
```bash
# Create shared repository contracts
mkdir -p /Users/seby/Projects/MAAGI/internal/shared/repositories
# Define unified interfaces
```

**Step 2: Implement User Module Repositories** (4 hours)
```bash
# Copy and enhance auth repositories
# Implement in user module
# Add missing methods for compatibility
```

**Step 3: Update Module Dependencies** (2 hours)
```bash
# Update auth module to use shared interfaces
# Update user module to use new implementations
# Update main.go dependency injection
```

**Step 4: Test and Validate** (2 hours)
```bash
# Ensure all modules compile
# Run integration tests
# Validate functionality preservation
```

#### 3.2 Migration Strategy

**Backward Compatibility**:
- Keep existing auth module repositories during transition
- Add adapter pattern if needed for smooth migration
- Gradual migration of dependencies

**Risk Mitigation**:
- Create feature branch for changes
- Maintain working main branch
- Rollback plan if issues arise

## Detailed Implementation Guide

### 1. Shared Repository Interfaces

**File**: `/Users/seby/Projects/MAAGI/internal/shared/repositories/user_repository.go`
```go
package repositories

import (
    "context"
    "time"
    userDomain "maagi/internal/modules/user/domain"
    "maagi/internal/shared/domain"
)

// UserRepository defines unified interface for user data access
type UserRepository interface {
    // Core CRUD operations (from both modules)
    FindByID(ctx context.Context, id domain.ID) (*userDomain.User, error)
    FindByEmail(ctx context.Context, email domain.Email, tenantID domain.ID) (*userDomain.User, error)
    FindByEmailGlobal(ctx context.Context, email domain.Email) (*userDomain.User, error)
    Create(ctx context.Context, user *userDomain.User) error
    Update(ctx context.Context, user *userDomain.User) error
    Delete(ctx context.Context, id domain.ID) error
    
    // Query operations
    FindByTenantID(ctx context.Context, tenantID domain.ID) ([]*userDomain.User, error)
    List(ctx context.Context, limit, offset int) ([]*userDomain.User, error)
    Count(ctx context.Context) (int64, error)
    
    // Authentication specific (from auth module)
    FindByCredentials(ctx context.Context, email domain.Email, tenantID domain.ID) (*userDomain.User, error)
    UpdatePassword(ctx context.Context, userID domain.ID, hashedPassword string) error
    
    // User management specific (from user module)
    FindActiveUsersByRole(ctx context.Context, roleSlug string) ([]*userDomain.User, error)
    UpdateLastLoginAt(ctx context.Context, userID domain.ID) error
}
```

**File**: `/Users/seby/Projects/MAAGI/internal/shared/repositories/role_repository.go`
```go
package repositories

import (
    "context"
    userDomain "maagi/internal/modules/user/domain"
    "maagi/internal/shared/domain"
)

// RoleRepository defines unified interface for role data access  
type RoleRepository interface {
    // Core CRUD operations
    FindByID(ctx context.Context, id domain.ID) (*userDomain.Role, error)
    FindBySlug(ctx context.Context, tenantID domain.ID, slug string) (*userDomain.Role, error)
    Create(ctx context.Context, role *userDomain.Role) error
    Update(ctx context.Context, role *userDomain.Role) error
    Delete(ctx context.Context, id domain.ID) error
    
    // Query operations
    FindByTenantID(ctx context.Context, tenantID domain.ID) ([]*userDomain.Role, error)
    List(ctx context.Context, limit, offset int) ([]*userDomain.Role, error)
    
    // Auth module specific
    FindByName(ctx context.Context, tenantID domain.ID, name string) (*userDomain.Role, error)
    FindGlobalRoles(ctx context.Context) ([]*userDomain.Role, error)
    
    // User module specific  
    FindByCategory(ctx context.Context, tenantID domain.ID, category string) ([]*userDomain.Role, error)
    FindSystemRoles(ctx context.Context) ([]*userDomain.Role, error)
    
    // Permission management
    AssignPermission(ctx context.Context, roleID domain.ID, permission userDomain.Permission) error
    RemovePermission(ctx context.Context, roleID domain.ID, permissionID domain.ID) error
    GetEffectivePermissions(ctx context.Context, roleID domain.ID) ([]string, error)
}
```

### 2. User Module Repository Implementations

**File**: `/Users/seby/Projects/MAAGI/internal/modules/user/infrastructure/repositories/user_repository.go`
```go
package repositories

import (
    "context"
    "time"
    
    sharedRepos "maagi/internal/shared/repositories"
    userDomain "maagi/internal/modules/user/domain"
    "maagi/internal/shared/domain"
    "gorm.io/gorm"
)

// UserRepositoryImpl implements the shared UserRepository interface
type UserRepositoryImpl struct {
    db *gorm.DB
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *gorm.DB) sharedRepos.UserRepository {
    return &UserRepositoryImpl{db: db}
}

// Implement all interface methods...
// (Copy from auth module and enhance)
```

### 3. Module Integration Updates

**File**: `/Users/seby/Projects/MAAGI/cmd/api/main.go`
```go
// Before (current workaround)
userRepo := authRepos.NewUserRepository(db)
roleRepo := authRepos.NewRoleRepository(db)

// After (proper module separation)
userRepo := userRepos.NewUserRepository(db)
roleRepo := userRepos.NewRoleRepository(db)

// Create services with proper repositories
userService := userServices.NewUserService(userRepo, roleRepo, eventBus, logger)
authService := authServices.NewAuthService(userRepo, roleRepo, sessionRepo, cfg.JWT.Secret, ...)
```

## Benefits of This Approach

### Technical Benefits
1. **Clean Compilation**: All modules will compile without interface mismatches
2. **Proper Separation**: Clear business logic boundaries between auth and user concerns
3. **Dependency Injection**: Proper module-specific repository implementations
4. **Scalability**: Each module can evolve independently

### Business Benefits
1. **User Management gRPC**: Can be properly integrated with user module repositories
2. **Feature Development**: Frontend team can access full user management capabilities
3. **Maintainability**: Clear ownership and responsibility boundaries
4. **Testing**: Each module can be tested independently

## Risk Assessment

### Low Risk
- **Repository Interface Consolidation**: Straightforward merge of similar interfaces
- **Implementation Copying**: Auth module repositories provide solid foundation

### Medium Risk  
- **Dependency Updates**: Need to carefully update all module dependencies
- **Testing Impact**: Need comprehensive testing to ensure no functionality breaks

### Mitigation Strategies
1. **Incremental Implementation**: Implement in phases with rollback points
2. **Comprehensive Testing**: Unit and integration tests for each phase
3. **Backward Compatibility**: Maintain working auth module during transition

## Success Criteria

### Phase 1 Success Metrics
- [ ] All modules compile successfully
- [ ] User module services can be instantiated 
- [ ] Repository interfaces are unified and consistent
- [ ] Main application can inject user module repositories

### Phase 2 Success Metrics  
- [ ] User Management gRPC service is operational
- [ ] User preference and activity services work correctly
- [ ] Auth and user modules have clear business boundaries
- [ ] No circular dependencies between modules

### Overall Success
- [ ] Frontend team can proceed with user management features
- [ ] gRPC User Management service is available for testing
- [ ] Audit logging and user tracking are functional
- [ ] Clean, maintainable architecture with proper separation of concerns

## Timeline Estimate

**Total Effort**: 10-12 hours  
**Timeline**: 2-3 days  

**Phase 1** (Day 1): 6 hours
- Create shared repository interfaces (2h)
- Implement user module repositories (4h)

**Phase 2** (Day 2): 4 hours  
- Update module dependencies (2h)
- Test and validate (2h)

**Phase 3** (Day 3): 2 hours
- Re-enable user module services (1h)
- Final testing and documentation (1h)

## Recommendation

**Proceed with Phase 1 immediately** to unblock frontend development. This proposal provides a clean, maintainable solution that:
- Resolves immediate build issues
- Establishes proper architectural boundaries
- Enables full user management capabilities
- Supports future gRPC service expansion

The investment in proper architecture now will pay dividends in development velocity and system maintainability going forward.