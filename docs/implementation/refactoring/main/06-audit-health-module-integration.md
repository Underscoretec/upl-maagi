# Audit and Health Module Integration Patterns

**Document Version**: 1.0
**Last Updated**: 2025-11-03
**Author**: System Documentation

## Overview

This document explains how the Audit and Health modules are integrated into the MAAGI application, and why they use different patterns compared to full-fledged business modules (Tax, Reporting, Maintenance, etc.).

Unlike business domain modules that follow the complete Hybrid Modular Bootstrapping pattern, **Audit and Health are NOT implemented as complete modules**. They use lighter-weight integration approaches optimized for their specific purposes.

---

## 1. Health Module - Direct Route Registration

### Location
```
internal/modules/health/
├── application/services/
│   ├── tenant_health_service.go
│   ├── health_trend_service.go
│   └── platform_analytics_service.go
├── interfaces/http/
│   ├── tenant_health_handler.go
│   └── routes/health_routes.go
└── domain/
    └── (health-related domain types)
```

### Architecture Pattern
Health is a **service-based module** without a bootstrap wrapper. It's registered directly in `main.go` during the route registration phase.

### Integration in `main.go`

**Location**: `cmd/api/main.go:420-426`

```go
// Advanced health monitoring routes (with auth)
sqlDB, err := app.DB.DB()
if err != nil {
    return fmt.Errorf("failed to get sql.DB for health routes: %w", err)
}
healthRoutes.SetupHealthRoutes(app.Router, sqlDB, app.Config, authMiddleware.RequireAuth(), app)
log.Println("✅ Health monitoring routes enabled with authentication")
```

### Components

#### Services
- **`TenantHealthService`** - Monitors tenant-specific health metrics
- **`HealthTrendService`** - Tracks health trends over time
- **`PlatformAnalyticsService`** - Platform-wide analytics with Redis caching

#### Handler
- **`TenantHealthHandler`** - HTTP handler for health endpoints

#### Routes
- Registered directly via `SetupHealthRoutes()`

### Route Setup Implementation

**Location**: `internal/modules/health/interfaces/http/routes/health_routes.go:18-64`

```go
func SetupHealthRoutes(r *gin.Engine, db *sql.DB, cfg *config.Config, authMiddleware gin.HandlerFunc, app *bootstrap.Application) {
    // 1. Initialize logger
    logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

    // 2. Initialize Redis client for analytics caching
    redisAddr := fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port)
    redisClient := redis.NewClient(&redis.Options{
        Addr:     redisAddr,
        Password: cfg.Redis.Password,
        DB:       cfg.Redis.DB,
    })

    // 3. Initialize services
    tenantHealthService := healthServices.NewTenantHealthService(
        db,
        nil, // grpcHealthClient - TODO: Add gRPC support when needed
        logger,
        false, // useGRPC
    )

    trendService := healthServices.NewHealthTrendService(
        db,
        nil, // grpcHealthClient
        logger,
        false, // useGRPC
    )

    analyticsService := healthServices.NewPlatformAnalyticsService(
        db,
        redisClient,
        logger,
    )

    // 4. Initialize HTTP handler
    healthHandler := healthHttp.NewTenantHealthHandler(
        tenantHealthService,
        trendService,
        analyticsService,
    )

    // 5. Register routes with authentication
    v1 := r.Group("/api/v1")
    healthHandler.RegisterRoutes(v1, authMiddleware)

    // 6. Register outbox metrics endpoint
    healthGroup := v1.Group("/health")
    healthGroup.Use(authMiddleware)
    {
        healthGroup.GET("/outbox", func(c *gin.Context) {
            // Check if outbox processor is available
            if app.OutboxProcessor == nil {
                c.JSON(500, gin.H{
                    "status": "error",
                    "error":  "outbox processor not initialized",
                })
                return
            }

            // Get and return outbox metrics
            metrics, err := app.OutboxProcessor.GetMetrics(c.Request.Context())
            if err != nil {
                c.JSON(500, gin.H{"status": "error", "error": err.Error()})
                return
            }

            c.JSON(200, gin.H{
                "status": "healthy",
                "metrics": gin.H{
                    "unpublished_count": metrics.UnpublishedCount,
                    "failed_count":      metrics.FailedCount,
                },
            })
        })
    }

    logger.Info("✅ Health monitoring routes registered successfully with authentication")
}
```

### Registered Endpoints

| Endpoint | Method | Auth | Purpose |
|----------|--------|------|---------|
| `/api/v1/health/*` | Various | Required | Tenant health, trends, analytics |
| `/api/v1/health/outbox` | GET | Required | Outbox processor metrics |
| `/health/db` | GET | None | Simple database health check (public) |

**Note**: The `/health/db` endpoint is registered separately in `main.go:405-418` as a public health check.

---

## 2. Audit Module - Middleware-Based Integration

### Location
```
internal/modules/audit/
├── application/services/
│   ├── audit_service.go
│   ├── audit_enricher.go
│   └── audit_validator.go
├── infrastructure/repositories/
│   └── postgres_audit_repository.go
└── domain/
    └── audit_repository.go
```

### Architecture Pattern
Audit is a **middleware/service module** that gets integrated into Auth routes. It has **NO HTTP routes of its own** - it's used exclusively to track user actions via middleware.

### Integration in `main.go`

**Location**: `cmd/api/main.go:528-537` (within `registerAuthRoutes` function)

```go
// Create audit service and middleware
sqlDB, err := app.DB.DB()
if err != nil {
    return fmt.Errorf("failed to get sql.DB: %w", err)
}

// Initialize audit components
auditRepo := auditRepositories.NewPostgresAuditRepository(sqlDB, app.Logger)
auditEnricher := auditServices.NewAuditEventEnricher(app.Logger)
auditValidator := auditServices.NewAuditEventValidator(app.Logger)
auditService := auditServices.NewAuditService(auditRepo, auditEnricher, auditValidator, app.Logger)

// Create middleware
auditMiddleware := sharedMiddleware.AuditMiddleware(auditService)
```

### Components

#### Repository
- **`PostgresAuditRepository`** - Stores audit events in PostgreSQL database

#### Services
- **`AuditService`** - Main audit logging service, orchestrates enrichment and validation
- **`AuditEventEnricher`** - Enriches events with metadata (user agent, geo-location, etc.)
- **`AuditEventValidator`** - Validates events before storage (ensures data integrity)

#### Middleware
- **`AuditMiddleware`** - Intercepts HTTP requests to log actions
- **NO HTTP routes** - Purely backend tracking via middleware

### Middleware Application

The audit middleware is passed to the Auth module's route registration:

**Location**: `cmd/api/main.go:540`

```go
// Register auth routes with audit middleware
if routeErr := authModule.RegisterRoutes(app, authHandler, magicLinkHandler, tenantSwitchingHandler, auditMiddleware); routeErr != nil {
    return fmt.Errorf("failed to register auth routes: %w", routeErr)
}
```

The Auth module then applies the audit middleware to sensitive routes such as:
- Login/logout endpoints
- Role/permission changes
- User creation/modification
- Token refresh operations

### Data Flow

```
1. User Request
   ↓
2. Auth Middleware (validates JWT)
   ↓
3. Audit Middleware (captures action)
   ↓
4. AuditEventEnricher (adds context)
   ↓
5. AuditEventValidator (validates event)
   ↓
6. PostgresAuditRepository (persists to DB)
   ↓
7. Route Handler (processes request)
```

### Captured Information

The audit middleware captures:
- **User ID** - Who performed the action
- **Action Type** - What was done (login, logout, role_change, etc.)
- **Timestamp** - When it occurred
- **IP Address** - Where it came from
- **Request Details** - HTTP method, path, headers
- **User Agent** - Browser/client information
- **Geo-location** - Approximate location (via IP)
- **Outcome** - Success/failure status

---

## 3. Comparison: Full Module vs. Service-Based Integration

### Full Module Pattern (Tax, Reporting, Maintenance)

#### Structure
```
cmd/api/bootstrap/modules/{name}.go  ← Bootstrap wrapper
internal/modules/{name}/
├── domain/           ← Business entities
├── application/      ← Use cases/services
├── infrastructure/   ← Repositories
└── presentation/     ← HTTP handlers & routes
```

#### Lifecycle
```
1. Create module bootstrap file: cmd/api/bootstrap/modules/{name}.go
2. Implement Module interface: Name(), Startup()
3. Register in main.go: modules.NewXXXModule()
4. Module initializes in Startup():
   - Creates repositories
   - Creates services
   - Registers HTTP routes
   - Registers event handlers
5. Self-contained, lifecycle-managed by ModuleRegistry
```

#### Example: Tax Module
```go
// cmd/api/bootstrap/modules/tax.go
type TaxModule struct {
    // Services are initialized within the route setup function
}

func NewTaxModule() *TaxModule {
    return &TaxModule{}
}

func (m *TaxModule) Name() string {
    return "Tax"
}

func (m *TaxModule) Startup(ctx context.Context, app *bootstrap.Application) error {
    app.Logger.Info("Starting Tax module...")

    // Register routes (which internally creates services and handlers)
    routes.SetupConsolidatedTaxRoutes(app.Router, app.DB, app.OutboxStore)

    app.Logger.Info("Tax module started successfully")
    return nil
}

// main.go
taxModule := modules.NewTaxModule()
app.ModuleRegistry.Register(taxModule, bootstrap.ModuleInfo{
    Name:        "Tax",
    Description: "Tax Management",
    Version:     "1.0.0",
    Priority:    15,
})
```

### Service-Based Pattern (Health, Audit)

#### Structure
```
internal/modules/{name}/
├── application/services/  ← Services only
├── interfaces/http/       ← Handlers (Health only)
└── infrastructure/        ← Repositories

NO cmd/api/bootstrap/modules/{name}.go wrapper
```

#### Lifecycle
```
1. NO bootstrap module wrapper
2. Services created directly in main.go or helper functions
3. Routes/middleware registered inline
4. Lighter weight for cross-cutting concerns
```

#### Example: Health Routes
```go
// main.go - Direct registration
healthRoutes.SetupHealthRoutes(app.Router, sqlDB, app.Config, authMiddleware, app)
```

#### Example: Audit Middleware
```go
// main.go - Created in registerAuthRoutes()
auditService := auditServices.NewAuditService(auditRepo, auditEnricher, auditValidator, app.Logger)
auditMiddleware := sharedMiddleware.AuditMiddleware(auditService)
authModule.RegisterRoutes(..., auditMiddleware)
```

---

## 4. Why Different Approaches?

### Full Module Pattern - For Business Domains

**When to Use:**
- Complex business domains with multiple endpoints
- Multiple services and repositories
- Requires lifecycle management (startup/shutdown)
- Needs event handlers
- Independent deployment capability

**Benefits:**
- Clear domain boundaries
- Easily testable in isolation
- Independently upgradeable
- Follows DDD principles strictly
- Supports event-driven architecture

**Examples:**
- **Tax Module**: 11 endpoints for tax management
- **Reporting Module**: 27 endpoints (reports, dashboards, analytics)
- **Maintenance Module**: 67 endpoints (requests, work orders, contractors)

### Service-Based Pattern - For Infrastructure Concerns

**When to Use:**
- Cross-cutting concerns (logging, monitoring, auditing)
- Infrastructure monitoring (health checks, metrics)
- Middleware functionality
- Simpler integration requirements

**Benefits:**
- Minimal overhead
- Direct coupling to monitored systems
- No unnecessary abstraction layers
- Easier to understand for simple cases

**Examples:**

#### Health Module
- **Purpose**: Monitors system infrastructure (DB, cache, outbox)
- **Why Service-Based**: Naturally integrated with bootstrap application context
- **Endpoints**: Multiple health monitoring endpoints under `/api/v1/health/*`

#### Audit Module
- **Purpose**: Tracks user actions across ALL modules
- **Why Middleware-Based**: Applied as middleware, not a business domain
- **Integration**: No HTTP routes, purely middleware for action tracking

---

## 5. Module Comparison Matrix

| Aspect | Full Module (Tax) | Health (Service-Based) | Audit (Middleware-Based) |
|--------|------------------|----------------------|-------------------------|
| **Bootstrap File** | `/cmd/api/bootstrap/modules/tax.go` | None | None |
| **Registration** | `app.ModuleRegistry.Register(taxModule, ...)` | `healthRoutes.SetupHealthRoutes(...)` | `auditMiddleware := sharedMiddleware.AuditMiddleware(...)` |
| **HTTP Routes** | 11 endpoints at `/api/v1/tax/*` | Multiple at `/api/v1/health/*` | None (middleware only) |
| **Repositories** | Multiple domain repositories | Direct PostgreSQL queries | PostgreSQL audit repository |
| **Services** | Multiple business services | 3 health monitoring services | Audit service + enricher + validator |
| **Purpose** | Business domain (tax management) | Infrastructure monitoring | User action tracking |
| **Lifecycle** | Managed by ModuleRegistry | Manual in `registerModuleRoutes()` | Created in `registerAuthRoutes()` |
| **Pattern** | DDD Modular Architecture | Direct Route Setup | Middleware Integration |
| **Event Handlers** | Yes (domain events) | No | No |
| **Startup Priority** | 15 (registered with priority) | N/A (direct registration) | N/A (dependency of Auth) |
| **Dependencies** | OutboxStore (for events) | Redis, Outbox (for metrics) | Auth module (applied to auth routes) |

---

## 6. Best Practices

### When to Create a Full Module

Create a full module (with bootstrap wrapper) when:

1. **Complex Business Domain**: Multiple entities, aggregates, and business rules
2. **Multiple Endpoints**: 5+ HTTP endpoints
3. **Event Publishing**: Needs to publish domain events to other modules
4. **Lifecycle Management**: Requires startup/shutdown hooks
5. **Independent Testing**: Benefits from complete isolation in tests
6. **Future Growth**: Expected to grow in complexity over time

**Example**: Property, Financial, Rental, Maintenance modules

### When to Use Service-Based Integration

Use service-based integration when:

1. **Infrastructure Concern**: Monitoring, health checks, metrics
2. **Simple Integration**: 1-5 endpoints, straightforward logic
3. **Tightly Coupled**: Directly depends on bootstrap application context
4. **No Events**: Doesn't publish domain events
5. **Read-Only**: Primarily query/monitoring operations

**Example**: Health monitoring module

### When to Use Middleware-Based Integration

Use middleware-based integration when:

1. **Cross-Cutting Concern**: Affects multiple modules (logging, auditing, security)
2. **No HTTP Routes**: Doesn't expose its own API endpoints
3. **Request Interception**: Needs to intercept and process HTTP requests
4. **Applied Globally**: Applied across many routes/modules

**Example**: Audit logging middleware

---

## 7. Migration Path

### Converting Service-Based to Full Module

If a service-based module grows in complexity, migrate to full module:

```
1. Create bootstrap/modules/{name}.go
2. Move route registration to module.Startup()
3. Add repository registry integration
4. Implement event publishing (if needed)
5. Update main.go to use ModuleRegistry.Register()
6. Add tests for complete module lifecycle
```

### Converting Middleware to Module

If middleware needs its own API endpoints:

```
1. Keep middleware for cross-cutting behavior
2. Create full module for API endpoints
3. Module can export middleware for other modules to use
4. Example: Auth module exports AuthMiddleware for other modules
```

---

## 8. Testing Strategies

### Testing Full Modules

```go
// Test complete module lifecycle
func TestTaxModuleStartup(t *testing.T) {
    module := modules.NewTaxModule()
    app := setupTestApplication(t)

    err := module.Startup(context.Background(), app)
    require.NoError(t, err)

    // Verify routes registered
    // Verify services initialized
}
```

### Testing Service-Based Integration

```go
// Test service and route setup directly
func TestHealthRoutes(t *testing.T) {
    router := gin.New()
    db := setupTestDB(t)
    cfg := loadTestConfig(t)

    healthRoutes.SetupHealthRoutes(router, db, cfg, testAuthMiddleware, testApp)

    // Test endpoints
    w := httptest.NewRecorder()
    req := httptest.NewRequest("GET", "/api/v1/health/outbox", nil)
    router.ServeHTTP(w, req)

    assert.Equal(t, 200, w.Code)
}
```

### Testing Middleware

```go
// Test middleware behavior
func TestAuditMiddleware(t *testing.T) {
    auditService := setupMockAuditService(t)
    middleware := sharedMiddleware.AuditMiddleware(auditService)

    router := gin.New()
    router.Use(middleware)
    router.GET("/test", func(c *gin.Context) {
        c.JSON(200, gin.H{"status": "ok"})
    })

    // Make request
    w := httptest.NewRecorder()
    req := httptest.NewRequest("GET", "/test", nil)
    router.ServeHTTP(w, req)

    // Verify audit log created
    assert.True(t, auditService.WasLogCalled())
}
```

---

## 9. Future Considerations

### Health Module Evolution

Currently service-based, but could become a full module if:
- Needs to publish health degradation events
- Requires background monitoring workers
- Grows to 10+ endpoints
- Needs complex alerting rules

### Audit Module Evolution

Could remain middleware-based, but might add:
- Optional audit query API endpoints (would need routes)
- Real-time audit event streaming
- Integration with external SIEM systems
- Compliance report generation

If audit query API is needed:
```
Option 1: Convert to full module with routes + middleware
Option 2: Keep middleware, add separate AuditQuery module
Recommended: Option 1 for cohesion
```

---

## 10. Conclusion

MAAGI's flexible architecture allows choosing the right integration pattern based on module purpose:

- **Full Modules**: Business domains with complex logic, multiple endpoints, lifecycle needs
- **Service-Based**: Infrastructure monitoring, simple integrations, tightly coupled to app
- **Middleware-Based**: Cross-cutting concerns, request interception, no API endpoints

This pragmatic approach balances architectural purity with practical simplicity, using heavyweight patterns only where the complexity justifies the overhead.

---

## Appendix: Related Documentation

- **Module Registry Pattern**: See `docs/architecture/bootstrap-pattern.md`
- **Route Registration Standards**: See `docs/implementation/refactoring/main/04-route-registration-standardization-plan.md`
- **Outbox Integration**: See `docs/implementation/refactoring/main/03-outbox-integration-plan.md`
- **Bootstrap Implementation**: See `cmd/api/bootstrap/README.md`

---

**Document Maintenance**:
- Update when new integration patterns are introduced
- Review quarterly for accuracy
- Maintain examples with actual codebase changes
