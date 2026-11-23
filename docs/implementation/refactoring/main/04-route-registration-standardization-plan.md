# Route Registration Pattern Standardization Plan

## Executive Summary

This document provides a comprehensive analysis and migration plan for standardizing route registration patterns across all MAAGI modules. Currently, the codebase uses **two distinct patterns** for route registration, creating inconsistency and violating the Hybrid Modular Bootstrapping architectural principles.

**Status**: Analysis Complete | Migration Pending
**Priority**: Medium (not blocking Phase 4 - immediate workaround available)
**Estimated Effort**: 10-15 hours for full standardization
**Risk Level**: Medium (touches multiple modules, requires careful testing)

---

## Table of Contents

1. [Current State](#current-state)
2. [Pattern Analysis](#pattern-analysis)
3. [Architectural Alignment](#architectural-alignment)
4. [Migration Strategy](#migration-strategy)
5. [Module-by-Module Analysis](#module-by-module-analysis)
6. [Implementation Plan](#implementation-plan)
7. [Testing Strategy](#testing-strategy)
8. [Risk Mitigation](#risk-mitigation)
9. [Immediate Workaround](#immediate-workaround)
10. [References](#references)

---

## Current State

### Pattern Distribution

MAAGI's 12 business modules use two fundamentally different route registration patterns:

| Pattern | Module Count | Modules | Alignment with Module Pattern |
|---------|--------------|---------|------------------------------|
| **Pattern A: Self-Contained** | 5 | Property, Financial, Rental, Owner, Notification* | ❌ Poor (violates encapsulation) |
| **Pattern B: Handler-Based** | 7 | Auth, Tenant, User, Files, Search, Import, Realtime | ✅ Good (module-centric) |

*Note: Notification uses a hybrid - has RegisterRoutes() method but routes function creates services internally

### What Works Today ✅

All modules successfully register routes and serve API endpoints. The inconsistency is a **code quality** issue, not a functional bug.

### What's Problematic ❌

1. **Architectural Inconsistency**: Two different patterns violate "single way of doing things" principle
2. **Service Duplication**: Pattern A modules create duplicate service instances (HTTP vs gRPC)
3. **Tight Coupling**: Pattern A functions create services internally, bypassing module ownership
4. **Future Scalability**: Adding new transport layers (GraphQL, CLI) requires Pattern B
5. **Developer Confusion**: New team members don't know which pattern to follow

---

## Pattern Analysis

### Pattern A: Self-Contained Route Setup

**Definition**: Route setup function creates all dependencies internally (repos, services, handlers)

#### Example: Property Module
```go
// File: internal/modules/property/presentation/routes/property_routes.go

func SetupPropertyRoutes(r *gin.Engine, db *gorm.DB, userActivityService *userServices.UserActivityService) {
    // Initialize repositories INSIDE the function
    propertyRepo := repositories.NewPropertyRepository(db)
    salesListingRepo := repositories.NewSalesListingRepository(db)
    rentalListingRepo := repositories.NewRentalListingRepository(db)

    // Initialize services INSIDE the function
    propertyCodeService := services.NewPropertyCodeService(propertyRepo, logger)
    basePropertyService := services.NewPropertyServiceWithCodeService(propertyRepo, propertyCodeService)
    httpPropertyService := services.NewAuditedPropertyServiceWithBase(basePropertyService, userActivityService)
    httpListingService := services.NewListingService(propertyRepo, salesListingRepo, rentalListingRepo, viewingRepo)

    // Initialize gRPC infrastructure INSIDE the function
    grpcPropertyClient := client.NewGRPCPropertyServiceClient(logger)
    grpcListingClient := client.NewGRPCListingServiceClient(logger)

    // Initialize handlers INSIDE the function
    propertyHandler := handlers.NewPropertyHandler(propertyService)
    listingHandler := handlers.NewListingHandler(listingService)

    // Register routes
    properties := r.Group("/api/v1/properties")
    properties.POST("", propertyHandler.CreateProperty)
    properties.GET("", propertyHandler.ListProperties)
    // ... more routes
}
```

**Usage in main.go**:
```go
func registerModuleRoutes(...) error {
    // Just call the function directly
    propertyRoutes.SetupPropertyRoutes(app.Router, app.DB, userActivityService)
    financialRoutes.SetupFinancialRoutes(app.Router, app.DB, authService, authzService, userActivityService)
    rentalRoutes.SetupRentalRoutes(app.Router, app.DB, authMiddleware)
    // etc.
}
```

#### Characteristics

**Advantages**:
- ✅ Simple to call (single function, minimal parameters)
- ✅ Self-contained (all dependencies created internally)
- ✅ No need to expose handlers via module getters

**Disadvantages**:
- ❌ **Service Duplication**: Creates new service instances every time it's called
- ❌ **Bypasses Module Ownership**: Services created outside module's Startup() method
- ❌ **Tight Coupling**: Route setup function tightly coupled to infrastructure (DB, GORM)
- ❌ **Cannot Reuse Services**: gRPC server and HTTP layer create separate instances
- ❌ **Violates DDD**: Domain services should be created once by the module
- ❌ **Testing Difficulty**: Cannot inject mock services for route testing

#### Modules Using Pattern A

1. **Property Module** (Complexity: High)
   - File: `internal/modules/property/presentation/routes/property_routes.go`
   - Creates: PropertyService, ListingService, gRPC clients, bridges
   - Dependencies: db, userActivityService
   - Routes: 20+ property endpoints

2. **Financial Module** (Complexity: High)
   - File: `internal/modules/financial/presentation/routes/financial_routes.go`
   - Creates: InvoiceService, PaymentService, TransactionService, CommissionService, RevenueService, TrackingService
   - Dependencies: db, authService, authzService, userActivityService
   - Routes: 30+ financial endpoints

3. **Rental Module** (Complexity: Medium)
   - File: `internal/modules/rental/presentation/routes/rental_routes.go`
   - Creates: RentalService, LeaseService, TenantService
   - Dependencies: db, authMiddleware
   - Routes: 15+ rental endpoints

4. **Owner Module** (Complexity: Medium)
   - File: `internal/modules/owner/presentation/routes/owner_routes.go`
   - Creates: OwnerService, OwnerPortalService
   - Dependencies: db, userActivityService
   - Routes: 10+ owner endpoints

5. **Notification Module** (Complexity: Low - Hybrid)
   - File: `internal/modules/notifications/presentation/routes/notification_routes.go`
   - Creates services internally but called via module's RegisterRoutes() method
   - Dependencies: db, authService, authzService
   - Routes: 8+ notification endpoints

---

### Pattern B: Handler-Based Route Setup

**Definition**: Module creates services in Startup(), exposes handlers via getters or RegisterRoutes() method, route function just registers routes

#### Example: Auth Module
```go
// File: cmd/api/bootstrap/modules/auth.go

type AuthModule struct {
    // Services created in Startup()
    authService           *authServices.AuthService
    authzService          *authServices.AuthorizationService
    authenticationService *authServices.AuthenticationService

    // Handlers created in Startup()
    authHandler *authHandlers.AuthHandler
}

func (m *AuthModule) Startup(ctx context.Context, app *bootstrap.Application) error {
    // Create services ONCE during module startup
    m.authService = authServices.NewAuthService(...)
    m.authenticationService = authServices.NewAuthenticationService(...)
    m.authzService = authServices.NewAuthorizationService(...)

    // Services can be reused by gRPC server, CLI, etc.
    return nil
}

func (m *AuthModule) RegisterRoutes(
    app *bootstrap.Application,
    authHandler *authHandlers.AuthHandler,
    magicLinkHandler *authHandlers.MagicLinkHandler,
    tenantSwitchingHandler *authHandlers.TenantSwitchingHandler,
    auditMiddleware gin.HandlerFunc,
) error {
    // Create handlers from module's services
    // (Or pass them as parameters like shown here)

    // Call the plain route setup function
    authHttp.SetupAuthRoutes(
        app.Router,
        authHandler,
        magicLinkHandler,
        tenantSwitchingHandler,
        m.authMiddleware,
        auditMiddleware,
    )

    return nil
}
```

**Plain route setup function**:
```go
// File: internal/modules/auth/interfaces/http/routes.go

func SetupAuthRoutes(
    r *gin.Engine,
    authHandler *handlers.AuthHandler,
    magicLinkHandler *handlers.MagicLinkHandler,
    tenantSwitchingHandler *handlers.TenantSwitchingHandler,
    authMiddleware *middleware.AuthMiddleware,
    auditMiddleware gin.HandlerFunc,
) {
    // Just register routes - handlers are passed in
    api := r.Group("/api/v1")
    auth := api.Group("/auth")
    auth.Use(auditMiddleware)
    {
        auth.POST("/login", authHandler.Login)
        auth.POST("/register", authHandler.Register)
        auth.POST("/refresh", authHandler.RefreshToken)
        // ... more routes
    }
}
```

**Usage in main.go**:
```go
func registerModuleRoutes(...) error {
    // Get handlers from modules (or create them)
    authHandler := createAuthHandler(app)
    magicLinkHandler := createMagicLinkHandler(app)
    tenantSwitchingHandler := createTenantSwitchingHandler(app)

    // Call module's RegisterRoutes method
    if err := authModule.RegisterRoutes(app, authHandler, magicLinkHandler, tenantSwitchingHandler, auditMiddleware); err != nil {
        return err
    }

    // Or simpler pattern (Tenant module):
    if err := tenantModule.RegisterRoutes(app, onboardingProgressService, authMiddleware); err != nil {
        return err
    }
}
```

#### Characteristics

**Advantages**:
- ✅ **Service Reuse**: Services created once in Startup(), reused everywhere
- ✅ **Module Ownership**: Module controls service lifecycle
- ✅ **Loose Coupling**: Route setup decoupled from service creation
- ✅ **Testable**: Can inject mock services for route testing
- ✅ **Scalable**: Easy to add new transport layers (gRPC, GraphQL, CLI)
- ✅ **Aligns with DDD**: Module is responsible for its services
- ✅ **Aligns with Hybrid Modular Bootstrapping**: Module's Startup() owns initialization

**Disadvantages**:
- ⚠️ More boilerplate in main.go (handler creation)
- ⚠️ Requires module to expose handlers via getters or RegisterRoutes()
- ⚠️ Slightly more complex setup flow

#### Modules Using Pattern B

1. **Auth Module** (Complexity: Medium)
   - File: `cmd/api/bootstrap/modules/auth.go`
   - Method: `RegisterRoutes(app, authHandler, magicLinkHandler, tenantSwitchingHandler, auditMiddleware)`
   - Services created in Startup(): AuthService, AuthenticationService, AuthorizationService
   - Routes registered via: `authHttp.SetupAuthRoutes()`

2. **Tenant Module** (Complexity: Medium)
   - File: `cmd/api/bootstrap/modules/tenant.go`
   - Method: `RegisterRoutes(app, onboardingProgressService, authMiddleware)`
   - Services created in Startup(): TenantService, OnboardingService
   - Handlers created in RegisterRoutes(): TenantHandler, OnboardingHandler
   - Routes registered via: `tenantRoutes.SetupTenantRoutes()`

3. **User Module** (Complexity: Low)
   - File: `cmd/api/bootstrap/modules/user.go`
   - Method: `RegisterRoutes(app)` (placeholder - not yet implemented)
   - Services created in Startup(): UserService, RoleManagementService, etc.
   - Routes: Currently deferred to main.go (migration in progress)

4. **Files Module** (Complexity: Low)
   - File: `cmd/api/bootstrap/modules/files.go`
   - Method: `RegisterRoutes(app, authMiddle)`
   - Services created in Startup(): FileService, StorageService
   - Handlers created in Startup(): FileHandler, SecureFileHandler
   - Routes registered via: `fileRoutes.RegisterFileRoutes()`

5. **Search Module** (Complexity: Low)
   - File: `cmd/api/bootstrap/modules/search.go`
   - Method: `RegisterRoutes(app)`
   - Services created in Startup(): SearchService
   - Handlers created in Startup(): SearchHandler
   - Routes registered via: `searchRoutes.RegisterSearchRoutes()`

6. **Import Module** (Complexity: Low)
   - File: `cmd/api/bootstrap/modules/import.go`
   - Method: `RegisterRoutes(app, authMiddleware)`
   - Services created in Startup(): ImportService
   - Handlers created in Startup(): ImportHandler
   - Routes registered via: `importRoutes.RegisterImportRoutes()`

7. **Realtime Module** (Complexity: Low)
   - File: `cmd/api/bootstrap/modules/realtime.go`
   - Method: `RegisterRoutes(app, router, authMiddle)`
   - Services created in Startup(): Hub, WebSocketHandler, SSEHandler
   - Routes registered via: `realtimeRoutes.RegisterRoutes()`

---

## Architectural Alignment

### Hybrid Modular Bootstrapping Pattern Principles

From `cmd/api/bootstrap/module.go:8-40`:

> **Each module is responsible for:**
> - Initializing its own repositories
> - **Initializing its own services**
> - **Registering HTTP routes**
> - Registering event handlers
> - Managing module-specific dependencies

### Pattern Alignment Analysis

| Aspect | Pattern A (Self-Contained) | Pattern B (Handler-Based) |
|--------|---------------------------|---------------------------|
| **Module owns service initialization** | ❌ Services created in route function | ✅ Services created in Startup() |
| **Module owns route registration** | ⚠️ Partial (function is called from main.go) | ✅ Full (via RegisterRoutes() method) |
| **Service lifecycle management** | ❌ New instances per call | ✅ Single instance, reusable |
| **Cross-layer reusability** | ❌ HTTP-only instances | ✅ HTTP, gRPC, CLI can share |
| **Testability** | ❌ Hard to mock services | ✅ Easy to inject mocks |
| **DDD compliance** | ❌ Violates module boundaries | ✅ Respects module boundaries |
| **Separation of concerns** | ❌ Route function does too much | ✅ Clear separation |

**Conclusion**: **Pattern B is strongly aligned** with the Hybrid Modular Bootstrapping pattern, while **Pattern A violates** several core principles.

---

## Migration Strategy

### Recommended Approach

**Gradual Migration to Pattern B (Module Method)**

Each module will:
1. Move service initialization from route setup function to `Startup()` method
2. Store services in module struct fields
3. Add service getter methods (optional - for cross-module access)
4. Implement `RegisterRoutes()` method that creates handlers and calls route setup function
5. Update main.go to call `module.RegisterRoutes()` instead of route functions directly

### Why Pattern B?

1. **Architectural Alignment**: Matches Hybrid Modular Bootstrapping pattern exactly
2. **Service Reuse**: HTTP server, gRPC server, and future transports share services
3. **Encapsulation**: Module controls its own service lifecycle
4. **Testability**: Easy to inject mock services for testing
5. **Scalability**: Foundation for adding GraphQL, CLI, or other transports
6. **Consistency**: All modules follow the same pattern

### Why Not Keep Pattern A?

1. **Violates Module Ownership**: Services created outside module's control
2. **Duplication**: HTTP and gRPC create separate instances (memory waste, potential inconsistency)
3. **Technical Debt**: Harder to maintain as codebase grows
4. **Poor Testability**: Cannot easily test routes with mock services
5. **Tight Coupling**: Route setup functions depend on DB, GORM directly

---

## Module-by-Module Analysis

### High-Complexity Migrations

#### 1. Property Module
**File**: `internal/modules/property/presentation/routes/property_routes.go`
**Current**: Self-contained (Pattern A)
**Effort**: **High** (8-10 hours)

**Current State**:
- Route function creates: PropertyRepository, SalesListingRepository, RentalListingRepository, PropertyViewingRepository
- Creates services: PropertyCodeService, PropertyService (base + audited), ListingService
- Creates gRPC infrastructure: PropertyServiceBridge, ListingServiceBridge, gRPC clients
- 20+ routes registered

**Migration Steps**:
1. Move repository initialization to `PropertyModule.Startup()`
2. Move service initialization to `PropertyModule.Startup()`
3. Add service fields to PropertyModule struct
4. Create PropertyModule.RegisterRoutes() method
5. Update main.go to call propertyModule.RegisterRoutes()
6. Update gRPC server initialization to reuse services from module

**Breaking Changes**:
- gRPC server must get PropertyService from module instead of creating its own
- Any test code calling SetupPropertyRoutes() must be updated

---

#### 2. Financial Module
**File**: `internal/modules/financial/presentation/routes/financial_routes.go`
**Current**: Self-contained (Pattern A)
**Effort**: **High** (10-12 hours)

**Current State**:
- Route function creates: RepositoryFactory + 6 repositories
- Creates services: InvoiceService (base + audited), PaymentService, TransactionService, CommissionService, RevenueService, FinancialTrackingService
- Creates infrastructure: EventBus, Logger, complex service configurations
- 30+ routes registered

**Migration Steps**:
1. Move repository factory creation to FinancialModule.Startup()
2. Move all service initialization to FinancialModule.Startup()
3. Add service fields to FinancialModule struct (6+ services)
4. Create FinancialModule.RegisterRoutes() method
5. Update main.go to call financialModule.RegisterRoutes()
6. Update gRPC server initialization to reuse PaymentService and InvoiceService

**Special Considerations**:
- InvoiceService has both "base" and "audited" variants - need to decide which to expose
- Complex service configurations (RevenueConfig, TransactionConfig, etc.) - should these be in module config?
- Mock PaymentWorkflowRepository (TODO comment) - address during migration

**Breaking Changes**:
- gRPC server currently uses nil for PaymentService/InvoiceService - will be replaced with real services
- Any integration tests relying on SetupFinancialRoutes() must be updated

---

### Medium-Complexity Migrations

#### 3. Rental Module
**File**: `internal/modules/rental/presentation/routes/rental_routes.go`
**Current**: Self-contained (Pattern A)
**Effort**: **Medium** (4-5 hours)

**Current State**:
- Route function creates: RenterProfileRepository, LeaseRepository, RentalApplicationRepository
- Creates services: RenterProfileService, LeaseService
- 15+ routes registered

**Migration Steps**:
1. Move repository initialization to RentalModule.Startup()
2. Move service initialization to RentalModule.Startup()
3. Add GetRenterProfileService() getter (already used by gRPC server!)
4. Create RentalModule.RegisterRoutes() method
5. Update main.go to call rentalModule.RegisterRoutes()

**Note**: RentalModule already exposes GetRenterProfileService() for gRPC, so migration is partially done.

---

#### 4. Owner Module
**File**: `internal/modules/owner/presentation/routes/owner_routes.go`
**Current**: Self-contained (Pattern A)
**Effort**: **Medium** (4-5 hours)

**Current State**:
- Two route functions: SetupOwnerRoutes() and SetupOwnerPortalRoutes()
- Creates services: OwnerService, OwnerPortalService, OwnerStatementService, OwnerFinancialService
- 10+ routes registered

**Migration Steps**:
1. Move service initialization to OwnerModule.Startup()
2. Consolidate two route functions into single RegisterRoutes() method
3. Add service fields to OwnerModule struct
4. Create OwnerModule.RegisterRoutes() method
5. Update main.go to call ownerModule.RegisterRoutes()

---

### Low-Complexity Migrations (Mostly Done)

#### 5. Notification Module
**File**: `internal/modules/notifications/presentation/routes/notification_routes.go`
**Current**: Hybrid (Pattern A routes + Pattern B module method)
**Effort**: **Low** (1-2 hours)

**Current State**:
- Has RegisterRoutes() method ✅
- But route function creates services internally ❌

**Migration Steps**:
1. Update SetupNotificationRoutes() to accept handlers as parameters (already done for most modules)
2. Create handlers in RegisterRoutes() method instead of route function

---

### Already Using Pattern B ✅

These modules require **no changes**:
- **Auth Module**: RegisterRoutes() implemented, services created in Startup() ✅
- **Tenant Module**: RegisterRoutes() implemented, services created in Startup() ✅
- **User Module**: RegisterRoutes() placeholder exists, routes currently in main.go
- **Files Module**: RegisterRoutes() implemented, services created in Startup() ✅
- **Search Module**: RegisterRoutes() implemented, services created in Startup() ✅
- **Import Module**: RegisterRoutes() implemented, services created in Startup() ✅
- **Realtime Module**: RegisterRoutes() implemented, services created in Startup() ✅

---

## Implementation Plan

### Phase 1: Low-Risk Modules (Week 1)

**Day 1: Notification Module**
- [ ] Update SetupNotificationRoutes() to accept handlers
- [ ] Update NotificationModule.RegisterRoutes() to create handlers
- [ ] Test notification endpoints
- [ ] Verify no regressions

**Day 2: Owner Module**
- [ ] Move OwnerService creation to OwnerModule.Startup()
- [ ] Consolidate SetupOwnerRoutes() and SetupOwnerPortalRoutes()
- [ ] Implement OwnerModule.RegisterRoutes()
- [ ] Update main.go
- [ ] Test all owner endpoints

**Day 3: Rental Module**
- [ ] Move RenterProfileService to RentalModule.Startup()
- [ ] Implement RentalModule.RegisterRoutes()
- [ ] Update main.go
- [ ] Test rental endpoints
- [ ] Verify gRPC server still works (uses GetRenterProfileService())

### Phase 2: High-Risk Modules (Week 2)

**Day 1-2: Property Module**
- [ ] Create PropertyModule struct fields for all services
- [ ] Move repository/service initialization to PropertyModule.Startup()
- [ ] Implement PropertyModule.RegisterRoutes()
- [ ] Update gRPC server to use module's PropertyService
- [ ] Update main.go
- [ ] Run comprehensive property endpoint tests
- [ ] Verify gRPC property service works

**Day 3-4: Financial Module**
- [ ] Create FinancialModule struct fields for 6+ services
- [ ] Move RepositoryFactory to FinancialModule.Startup()
- [ ] Move all service initialization to FinancialModule.Startup()
- [ ] Implement FinancialModule.RegisterRoutes()
- [ ] Update gRPC server to use module's PaymentService/InvoiceService
- [ ] Update main.go
- [ ] Run financial endpoint integration tests
- [ ] Verify payment processing works end-to-end

**Day 5: Integration Testing**
- [ ] Run full test suite
- [ ] Test gRPC server startup with all services
- [ ] Verify no service duplication
- [ ] Performance testing (ensure no regressions)
- [ ] Documentation updates

### Phase 3: Cleanup & Documentation (Week 3)

**Day 1: Code Review**
- [ ] Review all module files for consistency
- [ ] Ensure all modules follow Pattern B
- [ ] Check for any missed migration points

**Day 2: Testing**
- [ ] End-to-end API tests across all modules
- [ ] gRPC integration tests
- [ ] Load testing to verify performance
- [ ] Security testing (ensure auth middleware still works)

**Day 3: Documentation**
- [ ] Update CLAUDE.md with standardized pattern
- [ ] Update module development guide
- [ ] Document RegisterRoutes() method signature standards
- [ ] Create example module template for future modules

---

## Testing Strategy

### Unit Tests

For each migrated module:

```go
func TestModuleRegistration(t *testing.T) {
    // Setup test application
    app := bootstrap.NewTestApplication(t)

    // Create module
    module := modules.NewPropertyModule()

    // Test Startup
    err := module.Startup(context.Background(), app)
    require.NoError(t, err)

    // Verify services created
    assert.NotNil(t, module.GetPropertyService())
    assert.NotNil(t, module.GetListingService())

    // Test RegisterRoutes
    err = module.RegisterRoutes(app)
    require.NoError(t, err)

    // Verify routes registered (check router has expected endpoints)
    routes := app.Router.Routes()
    assert.Contains(t, routes, "POST /api/v1/properties")
    assert.Contains(t, routes, "GET /api/v1/properties")
}
```

### Integration Tests

```go
func TestModuleRoutes_Integration(t *testing.T) {
    // Start full application
    app := startTestApplication(t)
    defer app.Shutdown()

    // Test property creation
    resp := makeRequest(t, "POST", "/api/v1/properties", propertyPayload)
    assert.Equal(t, 201, resp.StatusCode)

    // Verify service used is the same instance
    assert.Same(t, app.PropertyModule.GetPropertyService(), app.GRPCServer.PropertyService)
}
```

### Regression Tests

- [ ] All existing API integration tests must pass
- [ ] gRPC integration tests must pass
- [ ] No performance degradation (benchmark before/after)
- [ ] No memory leaks (service instances should be reused, not duplicated)

---

## Risk Mitigation

### Risk 1: Breaking Changes in Tests
**Probability**: High
**Impact**: Medium (delays migration)

**Mitigation**:
- [ ] Run full test suite before migration for baseline
- [ ] Update tests module-by-module alongside code changes
- [ ] Use feature flags to toggle between old/new patterns during migration

### Risk 2: gRPC Server Service Conflicts
**Probability**: Medium
**Impact**: High (gRPC server might not start)

**Mitigation**:
- [ ] Verify gRPC server initialization after each module migration
- [ ] Ensure gRPC server uses module services (no duplication)
- [ ] Add integration test for gRPC service availability

### Risk 3: Service Initialization Order Issues
**Probability**: Low
**Impact**: High (application won't start)

**Mitigation**:
- [ ] Carefully review module priority ordering
- [ ] Ensure cross-module dependencies resolved in Startup()
- [ ] Add validation checks in RegisterRoutes() to verify services exist

### Risk 4: Performance Regression
**Probability**: Low
**Impact**: Medium

**Mitigation**:
- [ ] Benchmark critical endpoints before migration
- [ ] Verify service instances are reused (no duplication)
- [ ] Monitor application startup time
- [ ] Profile memory usage

---

## Immediate Workaround

### Context

Tenant module is the last remaining module preventing 100% parity with original main.go. It already uses Pattern B (has RegisterRoutes() method), but registerModuleRoutes() doesn't call it yet.

### Solution (5 minutes)

**File**: `cmd/api/main.go`

Add at the end of `registerModuleRoutes()`:

```go
func registerModuleRoutes(
	app *bootstrap.Application,
	authModule *modules.AuthModule,
	userModule *modules.UserModule,
	tenantModule *modules.TenantModule,
	propertyModule *modules.PropertyModule,
	ownerModule *modules.OwnerModule,
	financialModule *modules.FinancialModule,
	rentalModule *modules.RentalModule,
	notificationModule *modules.NotificationModule,
	filesModule *modules.FilesModule,
	searchModule *modules.SearchModule,
	importModule *modules.ImportModule,
	realtimeModule *modules.RealtimeModule,
) error {
	log.Println("🔧 Registering module routes...")

	// ... existing route registrations for Property, Owner, Financial, Notification, Rental ...

	// === Tenant Module Routes === (NEW)
	log.Println("📦 Registering tenant routes...")
	onboardingProgressService := userModule.GetOnboardingProgressService()
	authMiddleware := authModule.GetAuthMiddleware()
	if err := tenantModule.RegisterRoutes(app, onboardingProgressService, authMiddleware.RequireAuth()); err != nil {
		return fmt.Errorf("failed to register tenant routes: %w", err)
	}

	log.Println("✅ Module routes registered successfully")
	return nil
}
```

**Result**: Achieves 100% parity with original main.go, unblocks Phase 4.

**Trade-off**: Accepts temporary inconsistency (Pattern A + Pattern B coexisting) in favor of immediate progress.

---

## References

### Internal Documentation
- **Main Refactoring Plan**: `docs/implementation/refactoring/01-main-go-refactoring-plan.md`
- **Progress Tracker**: `docs/implementation/refactoring/02-progress-tracker.md`
- **Hybrid Modular Bootstrapping**: `cmd/api/bootstrap/module.go`
- **CLAUDE.md**: Root-level project guidance

### Code Locations
- **Module Definitions**: `cmd/api/bootstrap/modules/*.go`
- **Route Functions**: `internal/modules/*/presentation/routes/*.go` or `internal/modules/*/interfaces/http/routes.go`
- **Main Initialization**: `cmd/api/main.go`

### Related Issues
- gRPC Server Service Duplication (resolved by this migration)
- Pattern Inconsistency (resolved by this migration)
- Service Lifecycle Management (improved by this migration)

---

## Appendix A: Migration Checklist Template

For each module migrating from Pattern A to Pattern B:

### Pre-Migration
- [ ] Document current route function signature
- [ ] Identify all services created in route function
- [ ] Identify all repositories created in route function
- [ ] Check if module is used by gRPC server
- [ ] Run existing tests to establish baseline

### Code Changes
- [ ] Add service fields to Module struct
- [ ] Move repository initialization to Module.Startup()
- [ ] Move service initialization to Module.Startup()
- [ ] Register services in ServiceRegistry (if needed for cross-module access)
- [ ] Add service getter methods (if needed)
- [ ] Create Module.RegisterRoutes() method
- [ ] Update route setup function to accept handlers as parameters
- [ ] Update main.go to call Module.RegisterRoutes()
- [ ] Update gRPC server to use Module services (if applicable)

### Testing
- [ ] Run module-specific unit tests
- [ ] Run API integration tests for module endpoints
- [ ] Test gRPC endpoints (if applicable)
- [ ] Verify service reuse (check no duplication)
- [ ] Performance benchmark comparison

### Documentation
- [ ] Update module documentation
- [ ] Add code comments explaining pattern
- [ ] Update CLAUDE.md if this is the first module using Pattern B

---

## Appendix B: Example Module Template

**Standard Pattern B Module Template**:

```go
package modules

import (
	"context"
	"maagi/cmd/api/bootstrap"
	// ... imports
)

type ExampleModule struct {
	// Repositories
	exampleRepo domain.ExampleRepository

	// Services
	exampleService *services.ExampleService

	// Handlers (if created in Startup)
	exampleHandler *handlers.ExampleHandler
}

func NewExampleModule() *ExampleModule {
	return &ExampleModule{}
}

func (m *ExampleModule) Name() string {
	return "Example"
}

func (m *ExampleModule) Startup(ctx context.Context, app *bootstrap.Application) error {
	app.Logger.Info("Starting Example module...")

	// Phase 1: Initialize Repositories
	m.exampleRepo = repositories.NewExampleRepository(app.DB)
	app.RepositoryRegistry.MustRegister("example.example", m.exampleRepo)

	// Phase 2: Initialize Services
	m.exampleService = services.NewExampleService(
		m.exampleRepo,
		app.GetEventBus(),
		app.Logger,
	)
	app.ServiceRegistry.MustRegister("example.exampleService", m.exampleService)

	// Phase 3: Initialize Handlers (optional - can be done in RegisterRoutes)
	m.exampleHandler = handlers.NewExampleHandler(m.exampleService, app.Logger)

	app.Logger.Info("Example module started successfully")
	return nil
}

func (m *ExampleModule) RegisterRoutes(app *bootstrap.Application) error {
	app.Logger.Info("Registering example HTTP routes...")

	// Create handlers if not created in Startup
	// handler := handlers.NewExampleHandler(m.exampleService, app.Logger)

	// Call route setup function
	routes.SetupExampleRoutes(app.Router, m.exampleHandler)

	app.Logger.Info("Example routes registered successfully")
	return nil
}

// Getter methods for cross-module access
func (m *ExampleModule) GetExampleService() *services.ExampleService {
	return m.exampleService
}
```

**Standard Route Setup Function**:

```go
package routes

import (
	"github.com/gin-gonic/gin"
	"maagi/internal/modules/example/presentation/handlers"
)

// SetupExampleRoutes registers example routes
// Handlers are passed as parameters (created by module)
func SetupExampleRoutes(r *gin.Engine, exampleHandler *handlers.ExampleHandler) {
	api := r.Group("/api/v1")

	examples := api.Group("/examples")
	{
		examples.POST("", exampleHandler.CreateExample)
		examples.GET("", exampleHandler.ListExamples)
		examples.GET("/:id", exampleHandler.GetExample)
		examples.PUT("/:id", exampleHandler.UpdateExample)
		examples.DELETE("/:id", exampleHandler.DeleteExample)
	}
}
```

---

**Document Version**: 1.0
**Last Updated**: 2025-10-24
**Author**: MAAGI Development Team
**Status**: Migration Plan - Ready for Execution
