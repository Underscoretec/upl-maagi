# MAAGI Module Test Failure Analysis and Remediation Plan

**Date**: September 15, 2025
**Analyst**: Backend API Architect
**Status**: Critical Test Infrastructure Issues Identified

---

## Executive Summary

A comprehensive analysis of all MAAGI modules reveals critical test infrastructure failures across 80% of modules, with only the **rental module** having properly configured TestContainer integration. This analysis provides a detailed breakdown of failures by module and a comprehensive remediation plan based on the working rental module template.

### Quick Status Overview

| Module | Status | Primary Issues | TestContainer Support |
|--------|--------|----------------|----------------------|
| **rental** | ✅ **PASSING** | Minor mock issues only | ✅ **Full Support** |
| auth | ❌ **CRITICAL** | Build failures, API changes | ❌ Missing |
| property | ❌ **CRITICAL** | Schema creation failures | ❌ Missing |
| financial | ❌ **CRITICAL** | Schema + API changes | ❌ Missing |
| user | ❌ **CRITICAL** | Interface mismatches | ❌ Missing |
| maintenance | ❌ **NEEDS TESTING** | Unknown | ❌ Missing |
| notifications | ❌ **NEEDS TESTING** | Unknown | ❌ Missing |

---

## Detailed Module Analysis

### ✅ Rental Module - Working Template

**Status**: Tests passing with complete TestContainer integration
**Location**: `internal/modules/rental/`

#### What's Working Correctly
- **TestContainer Setup**: Full PostgreSQL integration with schema creation
- **Base Integration Suite**: `internal/modules/rental/infrastructure/repositories/integration_test_setup.go`
- **Schema Management**: Automatic creation of `rental` schema
- **Cleanup Procedures**: Proper test data cleanup between tests
- **Mock Integration**: Working cross-module mock services

#### Key Files to Copy/Adapt
```
internal/modules/rental/infrastructure/repositories/
├── integration_test_setup.go          # Core TestContainer setup
├── payment_repository_integration_test.go  # Example integration test
└── lease_repository_integration_test.go    # Example integration test

internal/modules/rental/integration_tests/
├── cross_module_integration_test.go   # Cross-module testing pattern
└── event_driven_workflow_test.go      # Event workflow testing
```

---

### ❌ Auth Module - Critical Failures

**Primary Issues**:
1. **Build Failures**: Missing `UserType` references throughout test files
2. **Interface Mismatches**: Repository interfaces out of sync
3. **Missing TestContainer**: No database integration setup
4. **Schema Issues**: Expected table name mismatch (`sessions` vs `auth.sessions`)

#### Specific Errors
```go
// Build errors
undefined: userDomain.UserType
cannot use suite.mockUserRepo as interfaces.AuthUserRepository
missing method FindActiveUsersByRole
missing method FindBySlug
```

#### Required Fixes
- Remove/update all `UserType` references
- Add missing repository methods
- Create `auth` schema setup following rental pattern
- Fix table naming expectations

---

### ❌ Property Module - Schema Creation Failures

**Primary Issues**:
1. **Mock Conflicts**: Multiple redeclarations of `MockPropertyRepository`
2. **Schema Missing**: TestContainer fails with "schema 'property' does not exist"
3. **Pointer Issues**: Type mismatches in test data creation

#### Specific Errors
```go
// TestContainer failures
Failed to migrate test database: ERROR: schema "property" does not exist (SQLSTATE 3F000)

// Build errors
MockPropertyRepository redeclared in this block
cannot use propertyCode as *string value in struct literal
```

#### Required Fixes
- Consolidate mock declarations
- Add schema creation: `CREATE SCHEMA IF NOT EXISTS property`
- Fix pointer type mismatches
- Implement integration test suite following rental pattern

---

### ❌ Financial Module - Complex Issues

**Primary Issues**:
1. **API Signature Changes**: Route setup requires additional auth parameters
2. **Domain Type Issues**: `financialDomain.Money` not found
3. **Schema Missing**: TestContainer fails with "unknown database 'financial'"

#### Specific Errors
```go
// API changes
not enough arguments in call to financialRoutes.SetupFinancialRoutes
have (*gin.Engine, *gorm.DB, nil, nil)
want (*gin.Engine, *gorm.DB, *AuthService, *AuthorizationService, *UserActivityService)

// Database issues
unknown database `financial`
```

#### Required Fixes
- Update route setup calls with proper auth services
- Fix domain type imports
- Create proper schema setup
- Implement TestContainer integration

---

### ❌ User Module - Interface Signature Mismatches

**Primary Issues**:
1. **Interface Changes**: Method signatures don't match implementations
2. **Middleware Issues**: Missing parameters in middleware calls
3. **Missing Methods**: Repository interfaces incomplete

#### Specific Errors
```go
// Interface mismatches
wrong type for method GetCommunicationStatistics
have GetCommunicationStatistics(..., time.Time)
want GetCommunicationStatistics(..., time.Duration)

// Missing methods
missing method FindByName
missing method BulkTrackActivities
```

---

## Comprehensive Remediation Plan

### Phase 1: Infrastructure Template Creation (Priority 1)

Based on the working rental module, create a reusable TestContainer template:

#### 1.1 Create Shared TestContainer Base
**File**: `internal/shared/integration_tests/base_integration_suite.go`

```go
package integration_tests

import (
    "context"
    "fmt"
    "log"
    "os"
    "testing"
    "time"

    "github.com/testcontainers/testcontainers-go"
    "github.com/testcontainers/testcontainers-go/wait"
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"

    "maagi/internal/shared/domain"
)

// BaseIntegrationTestSuite provides common TestContainer setup
type BaseIntegrationTestSuite struct {
    TestDB   *TestDBContainer
    TenantID domain.ID
    UserID   domain.ID
    Ctx      context.Context
}

// TestDBContainer holds the test database container and connection
type TestDBContainer struct {
    Container testcontainers.Container
    DB        *gorm.DB
    DSN       string
}

// SetupSuite sets up the integration test suite with TestContainer
func (suite *BaseIntegrationTestSuite) SetupSuite(t *testing.T, schemaName string) {
    suite.Ctx = context.Background()

    // Setup test database
    testDB, err := SetupTestDatabase(suite.Ctx)
    if err != nil {
        t.Fatalf("Failed to setup test database: %v", err)
    }
    suite.TestDB = testDB

    // Create schema
    if err := suite.CreateSchema(schemaName); err != nil {
        t.Fatalf("Failed to create schema %s: %v", schemaName, err)
    }

    // Setup test IDs
    suite.TenantID = domain.NewID()
    suite.UserID = domain.NewID()
}

// CreateSchema creates the module-specific schema
func (suite *BaseIntegrationTestSuite) CreateSchema(schemaName string) error {
    return suite.TestDB.DB.Exec(fmt.Sprintf("CREATE SCHEMA IF NOT EXISTS %s", schemaName)).Error
}

// SetupTestDatabase creates a PostgreSQL test container
func SetupTestDatabase(ctx context.Context) (*TestDBContainer, error) {
    // Configure Podman if needed (copy from rental module)
    if err := configurePodman(); err != nil {
        return nil, fmt.Errorf("failed to configure Podman: %w", err)
    }

    req := testcontainers.ContainerRequest{
        Image:        "postgres:17-alpine",
        ExposedPorts: []string{"5432/tcp"},
        Env: map[string]string{
            "POSTGRES_PASSWORD": "testpass",
            "POSTGRES_USER":     "testuser",
            "POSTGRES_DB":       "testdb",
        },
        WaitingFor: wait.ForListeningPort("5432/tcp").WithStartupTimeout(60 * time.Second),
    }

    container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
        ContainerRequest: req,
        Started:          true,
    })
    if err != nil {
        return nil, fmt.Errorf("failed to start container: %w", err)
    }

    host, err := container.Host(ctx)
    if err != nil {
        return nil, fmt.Errorf("failed to get container host: %w", err)
    }

    port, err := container.MappedPort(ctx, "5432")
    if err != nil {
        return nil, fmt.Errorf("failed to get container port: %w", err)
    }

    dsn := fmt.Sprintf("host=%s port=%s user=testuser password=testpass dbname=testdb sslmode=disable TimeZone=UTC", host, port.Port())

    // Create GORM connection
    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
        Logger: logger.New(
            log.New(os.Stdout, "\r\n", log.LstdFlags),
            logger.Config{
                LogLevel: logger.Silent, // Silent during tests
            },
        ),
    })
    if err != nil {
        container.Terminate(ctx)
        return nil, fmt.Errorf("failed to connect to database: %w", err)
    }

    return &TestDBContainer{
        Container: container,
        DB:        db,
        DSN:       dsn,
    }, nil
}

// configurePodman sets up Docker host for Podman if needed
func configurePodman() error {
    // Copy implementation from rental module
    if dockerHost := os.Getenv("DOCKER_HOST"); dockerHost != "" {
        log.Printf("DOCKER_HOST already set to: %s", dockerHost)
        os.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true")
        return nil
    }

    // Try to detect Podman socket
    podmanSockets := []string{
        "/var/folders/r9/z0fvp1nx3wz0sjwx1mmtt4gr0000gn/T/podman/podman-machine-default-api.sock",
        "/tmp/podman/podman-machine-default-api.sock",
        "/run/user/1000/podman/podman.sock",
        "/run/podman/podman.sock",
    }

    for _, socket := range podmanSockets {
        if _, err := os.Stat(socket); err == nil {
            log.Printf("Found Podman socket at: %s", socket)
            os.Setenv("DOCKER_HOST", "unix://"+socket)
            os.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true")
            return nil
        }
    }

    log.Printf("No Podman socket found, using default Docker configuration")
    return nil
}

// TearDownSuite tears down the integration test suite
func (suite *BaseIntegrationTestSuite) TearDownSuite(t *testing.T) {
    if suite.TestDB != nil {
        if err := suite.TestDB.TeardownTestDatabase(suite.Ctx); err != nil {
            t.Logf("Failed to teardown test database: %v", err)
        }
    }
}

// SetupTest sets up each individual test
func (suite *BaseIntegrationTestSuite) SetupTest(t *testing.T, tablesToClean []string) {
    for _, table := range tablesToClean {
        if err := suite.TestDB.DB.Exec(fmt.Sprintf("TRUNCATE TABLE %s RESTART IDENTITY CASCADE", table)).Error; err != nil {
            // Ignore error if table doesn't exist
            continue
        }
    }
}

// TeardownTestDatabase stops and removes the test container
func (tc *TestDBContainer) TeardownTestDatabase(ctx context.Context) error {
    if tc.Container != nil {
        return tc.Container.Terminate(ctx)
    }
    return nil
}
```

#### 1.2 Module-Specific Integration Template
**Template File**: `templates/module_integration_test_setup.go`

```go
package repositories

import (
    "testing"
    "maagi/internal/shared/integration_tests"
    "{module}Domain" "maagi/internal/modules/{module}/domain"
)

// {Module}IntegrationTestSuite provides integration testing for {module} module
type {Module}IntegrationTestSuite struct {
    integration_tests.BaseIntegrationTestSuite
}

// SetupSuite sets up the integration test suite
func (suite *{Module}IntegrationTestSuite) SetupSuite(t *testing.T) {
    suite.BaseIntegrationTestSuite.SetupSuite(t, "{module}")

    // Run module-specific migrations
    if err := suite.MigrateDatabase(); err != nil {
        t.Fatalf("Failed to migrate test database: %v", err)
    }
}

// MigrateDatabase runs database migrations for testing
func (suite *{Module}IntegrationTestSuite) MigrateDatabase() error {
    return suite.TestDB.DB.AutoMigrate(
        // Add module-specific domain models here
        &{module}Domain.{PrimaryEntity}{},
    )
}

// SetupTest sets up each individual test
func (suite *{Module}IntegrationTestSuite) SetupTest(t *testing.T) {
    tablesToClean := []string{
        "{module}.{primary_table}",
        // Add other tables as needed
    }
    suite.BaseIntegrationTestSuite.SetupTest(t, tablesToClean)
}
```

### Phase 2: Module-by-Module Fixes (Priority 2)

#### 2.1 Auth Module Remediation

**Steps**:
1. **Remove UserType References**
   - Search and replace all `userDomain.UserType` references
   - Update `NewUser` calls to remove UserType parameter
   - Fix interface implementations

2. **Create AuthIntegrationTestSuite**
   ```bash
   cp internal/modules/rental/infrastructure/repositories/integration_test_setup.go \
      internal/modules/auth/infrastructure/repositories/integration_test_setup.go
   ```

3. **Update Schema References**
   - Change schema name from `rental` to `auth`
   - Fix table naming expectations (`auth.sessions` vs `sessions`)

4. **Fix Repository Interfaces**
   - Add missing methods: `FindActiveUsersByRole`, `FindBySlug`
   - Update mock implementations

#### 2.2 Property Module Remediation

**Steps**:
1. **Consolidate Mock Declarations**
   - Move all mocks to single file: `mocks_test.go`
   - Remove duplicate declarations

2. **Create PropertyIntegrationTestSuite**
   - Copy rental integration setup
   - Change schema name to `property`
   - Add property domain models to AutoMigrate

3. **Fix Type Issues**
   - Update test data creation to use proper pointer types
   - Fix property code generation logic

#### 2.3 Financial Module Remediation

**Steps**:
1. **Update Route Signatures**
   - Fix `SetupFinancialRoutes` calls to include auth services
   - Update all handler constructors with proper dependencies

2. **Fix Domain Imports**
   - Verify `financialDomain.Money` import paths
   - Update to use shared `domain.Money` if needed

3. **Create Financial Schema Setup**
   - Copy rental integration setup
   - Change schema name to `financial`
   - Add financial domain models

#### 2.4 User Module Remediation

**Steps**:
1. **Fix Interface Signatures**
   - Update `GetCommunicationStatistics` to use `time.Duration`
   - Add missing methods: `FindByName`, `BulkTrackActivities`

2. **Fix Middleware Calls**
   - Add missing parameters to `TenantMiddleware` calls
   - Update middleware constructors

3. **Create User Schema Setup**
   - Copy rental integration setup
   - Change schema name to `user_management` (to match existing schema)

### Phase 3: Validation and Documentation (Priority 3)

#### 3.1 Automated Testing Script
**File**: `scripts/test-all-modules.sh`

```bash
#!/bin/bash

# Test all modules and generate report
MODULES=("rental" "auth" "property" "financial" "user" "maintenance" "notifications" "tax" "tenant" "search" "reporting")
RESULTS_FILE="test-results-$(date +%Y%m%d-%H%M%S).log"

echo "MAAGI Module Test Results - $(date)" > $RESULTS_FILE
echo "========================================" >> $RESULTS_FILE

for module in "${MODULES[@]}"; do
    echo ""
    echo "Testing module: $module"
    echo ""
    echo "Testing module: $module" >> $RESULTS_FILE
    echo "------------------------" >> $RESULTS_FILE

    if go test -v ./internal/modules/$module/... >> $RESULTS_FILE 2>&1; then
        echo "✅ $module: PASSED"
        echo "✅ PASSED" >> $RESULTS_FILE
    else
        echo "❌ $module: FAILED"
        echo "❌ FAILED" >> $RESULTS_FILE
    fi
    echo "" >> $RESULTS_FILE
done

echo ""
echo "Results saved to: $RESULTS_FILE"
```

#### 3.2 Module Health Check
**File**: `scripts/module-health-check.sh`

```bash
#!/bin/bash

# Check each module for TestContainer readiness
check_module_integration() {
    local module=$1
    local setup_file="internal/modules/$module/infrastructure/repositories/integration_test_setup.go"

    if [ -f "$setup_file" ]; then
        echo "✅ $module: Integration test setup exists"

        # Check for schema creation
        if grep -q "CREATE SCHEMA" "$setup_file"; then
            echo "   ✅ Schema creation: Found"
        else
            echo "   ❌ Schema creation: Missing"
        fi

        # Check for AutoMigrate
        if grep -q "AutoMigrate" "$setup_file"; then
            echo "   ✅ AutoMigrate: Found"
        else
            echo "   ❌ AutoMigrate: Missing"
        fi
    else
        echo "❌ $module: No integration test setup"
    fi
}

MODULES=("rental" "auth" "property" "financial" "user" "maintenance" "notifications")

for module in "${MODULES[@]}"; do
    check_module_integration $module
    echo ""
done
```

---

## Implementation Timeline

### Week 1: Foundation
- [ ] Create shared TestContainer base (`BaseIntegrationTestSuite`)
- [ ] Create module template
- [ ] Fix auth module (highest priority)

### Week 2: Core Modules
- [ ] Fix property module
- [ ] Fix financial module
- [ ] Fix user module

### Week 3: Remaining Modules
- [ ] Fix maintenance module
- [ ] Fix notifications module
- [ ] Fix reporting module

### Week 4: Validation
- [ ] Run full test suite
- [ ] Create automated testing pipeline
- [ ] Document best practices

---

## Success Criteria

### Module-Level Success
- ✅ All tests pass with `go test -v ./internal/modules/{module}/...`
- ✅ TestContainer integration working
- ✅ Schema creation automated
- ✅ Proper cleanup between tests

### System-Level Success
- ✅ All modules following consistent pattern
- ✅ Automated test pipeline working
- ✅ Documentation complete
- ✅ CI/CD integration ready

---

## Risk Mitigation

### High-Risk Items
1. **API Breaking Changes**: Some modules have significant interface changes
   - *Mitigation*: Incremental fixes with backward compatibility where possible

2. **TestContainer Resource Usage**: Multiple containers may overwhelm development machines
   - *Mitigation*: Container reuse patterns, cleanup automation

3. **Schema Conflicts**: Different modules may have conflicting requirements
   - *Mitigation*: Isolated schemas, proper naming conventions

### Contingency Plans
- **Gradual Rollout**: Fix modules one at a time
- **Rollback Strategy**: Keep original test files as `.backup`
- **Performance Monitoring**: Track test execution times

---

## Conclusion

The rental module provides an excellent template for TestContainer integration. By systematically applying this pattern to all modules and fixing the identified compilation issues, we can achieve comprehensive test coverage with real database integration.

**Immediate Next Steps**:
1. Create shared TestContainer base
2. Fix auth module as proof of concept
3. Apply pattern to remaining modules

**Estimated Effort**: 2-3 weeks for complete remediation
**Risk Level**: Medium (well-defined pattern to follow)
**Business Impact**: High (enables reliable CI/CD and reduces production bugs)