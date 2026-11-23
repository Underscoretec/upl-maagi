# Bulk Import Cleanup & Migration Plan

**Version**: 1.0
**Date**: 2025-11-02
**Status**: Ready for Execution
**Phase**: Post-Phase 1 Cleanup

---

## Overview

This document details the cleanup and migration steps required to **remove the old bulk import system** from `internal/shared/` and other modules, ensuring the new registry-based system in `internal/modules/import/` is the sole implementation.

**Prerequisites**:
- ✅ Phase 1 complete (100%)
- ✅ New system tested (156 tests passing)
- ✅ All three processors implemented (Prospect, Owner, Property)
- ✅ Integration tests validating end-to-end workflows

---

## Files to Remove

### 1. Shared Module Files (Complete Removal)

#### Application Layer
```bash
internal/shared/application/bulk_import_service.go                    # 938 lines - main orchestration
internal/shared/application/bulk_import_event_handler.go              # 126 lines - event handling
```

**Replaced By**:
- `internal/modules/import/application/services/import_orchestrator.go` (63 tests)
- `internal/modules/import/application/services/import_event_handler.go` (21 tests)

#### Domain Layer
```bash
internal/shared/domain/bulk_import.go                                 # Import records & types
internal/shared/domain/bulk_import_events.go                          # Domain events
internal/shared/domain/bulk_import_job.go                            # Job model (rental-specific)
```

**Replaced By**:
- `internal/modules/import/domain/value_objects.go` (12 tests)
- `internal/modules/import/domain/import_events.go`
- `internal/modules/import/domain/import_processor.go`

#### Infrastructure Layer
```bash
internal/shared/infrastructure/repositories/bulk_import_job_repository.go
internal/shared/infrastructure/events/bulk_import_events.go
```

**Replaced By**:
- `internal/modules/import/infrastructure/repositories/` (new repository implementations)

#### Presentation Layer
```bash
internal/shared/presentation/handlers/bulk_import_handler.go          # HTTP handlers
internal/shared/presentation/routes/bulk_import_routes.go             # Route registration
internal/shared/presentation/routes/bulk_import_file_adapter.go       # File handling
```

**Replaced By**:
- `internal/modules/import/interfaces/http/handlers/import_handler_v2.go` (9 tests)
- Route registration in main application setup

---

### 2. Entity-Specific Import Services (Refactor/Remove)

#### Prospect Import Service
```bash
internal/modules/rental/application/import_services/prospect_bulk_import_service.go
```

**Status**: ✅ Logic extracted and migrated
**Replaced By**: `internal/modules/import/infrastructure/processors/prospect_import_processor.go` (25 tests)

**Actions**:
- [ ] Remove `prospect_bulk_import_service.go`
- [ ] Update any remaining imports/references
- [ ] Verify no dependencies remain

#### Property Import Logic
**Location**: Embedded in `internal/modules/property/application/services/property_service.go`

**Actions**:
- [ ] Verify PropertyImportProcessor contains all logic
- [ ] Remove import-specific methods from property_service.go
- [ ] Keep only core property management methods

**Replaced By**: `internal/modules/import/infrastructure/processors/property_import_processor.go` (30 tests)

#### Owner Import Logic
**Location**: Embedded in `internal/modules/owner/application/services/owner_service.go`

**Actions**:
- [ ] Verify OwnerImportProcessor contains all logic
- [ ] Remove import-specific methods from owner_service.go
- [ ] Keep only core owner management methods

**Replaced By**: `internal/modules/import/infrastructure/processors/owner_import_processor.go` (31 tests)

#### Renter Import Logic
**Location**: Embedded in `internal/modules/rental/application/services/renter_service.go`

**Actions**:
- [ ] Implement RenterImportProcessor (future work)
- [ ] Remove import-specific methods from renter_service.go
- [ ] Keep only core renter management methods

**Status**: 🔜 Pending implementation

---

## Database Migration

### Tables to Consolidate

**Old Tables**:
```sql
-- Multiple import job tables scattered
rental.bulk_import_jobs
property.bulk_import_jobs
owner.bulk_import_jobs
```

**New Tables**:
```sql
-- Unified import schema
import_management.import_jobs
import_management.import_records
import_management.import_templates
```

### Migration Strategy

#### Step 1: Create New Schema
```sql
-- Create import_management schema
CREATE SCHEMA IF NOT EXISTS import_management;

-- Import jobs table
CREATE TABLE import_management.import_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    created_by UUID NOT NULL,
    entity_type VARCHAR(50) NOT NULL,
    file_id UUID,
    file_name VARCHAR(255) NOT NULL,
    file_size BIGINT NOT NULL,
    status VARCHAR(50) NOT NULL,
    total_rows INTEGER DEFAULT 0,
    processed_rows INTEGER DEFAULT 0,
    success_count INTEGER DEFAULT 0,
    failed_count INTEGER DEFAULT 0,
    skipped_count INTEGER DEFAULT 0,
    skip_duplicates BOOLEAN DEFAULT false,
    continue_on_error BOOLEAN DEFAULT true,
    validate_only BOOLEAN DEFAULT false,
    error_summary JSONB,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_tenant FOREIGN KEY (tenant_id) REFERENCES tenant.tenants(id) ON DELETE CASCADE,
    CONSTRAINT fk_user FOREIGN KEY (created_by) REFERENCES user_management.users(id) ON DELETE SET NULL
);

-- Indexes
CREATE INDEX idx_import_jobs_tenant_id ON import_management.import_jobs(tenant_id);
CREATE INDEX idx_import_jobs_status ON import_management.import_jobs(status);
CREATE INDEX idx_import_jobs_entity_type ON import_management.import_jobs(entity_type);
CREATE INDEX idx_import_jobs_created_at ON import_management.import_jobs(created_at DESC);

-- Import records table (for error tracking)
CREATE TABLE import_management.import_records (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID NOT NULL,
    row_number INTEGER NOT NULL,
    raw_data JSONB NOT NULL,
    validation_errors JSONB,
    processing_errors JSONB,
    entity_id UUID,
    action VARCHAR(50),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_import_job FOREIGN KEY (job_id) REFERENCES import_management.import_jobs(id) ON DELETE CASCADE
);

CREATE INDEX idx_import_records_job_id ON import_management.import_records(job_id);
CREATE INDEX idx_import_records_validation_errors ON import_management.import_records(validation_errors) WHERE validation_errors IS NOT NULL;
```

#### Step 2: Data Migration Script
```sql
-- Migrate existing job data (if needed for historical purposes)
INSERT INTO import_management.import_jobs (
    id, tenant_id, created_by, entity_type, file_name, file_size,
    status, total_rows, processed_rows, success_count, failed_count,
    created_at, started_at, completed_at
)
SELECT
    id, tenant_id, created_by,
    'prospects' as entity_type,
    file_name, file_size, status,
    total_rows, processed_rows, success_count, failed_count,
    created_at, started_at, completed_at
FROM rental.bulk_import_jobs
WHERE job_type = 'prospects';

-- Repeat for other entity types...
```

#### Step 3: Drop Old Tables (After Verification)
```sql
-- CAUTION: Only execute after full verification
DROP TABLE IF EXISTS rental.bulk_import_jobs CASCADE;
DROP TABLE IF EXISTS property.bulk_import_jobs CASCADE;
DROP TABLE IF EXISTS owner.bulk_import_jobs CASCADE;
```

---

## Import References Update

### Step 1: Find All References
```bash
# Find all files importing old shared module
grep -r "maagi/internal/shared/application" --include="*.go" . | grep -v ".git"
grep -r "maagi/internal/shared/domain" --include="*.go" . | grep -v ".git"

# Expected files to update:
# - cmd/api/main.go (dependency injection)
# - internal/infrastructure/server/routes.go (route registration)
# - Any tests that reference old imports
```

### Step 2: Update Import Statements
```bash
# Automated replacement (review changes before committing)
find . -name "*.go" -type f -exec sed -i.bak \
  's|maagi/internal/shared/application|maagi/internal/modules/import/application/services|g' {} \;

find . -name "*.go" -type f -exec sed -i.bak \
  's|maagi/internal/shared/domain|maagi/internal/modules/import/domain|g' {} \;

# Remove backup files after verification
find . -name "*.go.bak" -delete
```

### Step 3: Update Type References
```go
// Old type references to update:
shared.BulkImportJob → importDomain.ImportJob
shared.BulkImportType → importDomain.EntityType
shared.BulkImportStatus → importDomain.ImportStatus
shared.BulkImportJobCreatedEvent → importDomain.ImportJobCreatedEvent
```

---

## Backend Wiring & Integration

### Main Application Setup

#### File: `cmd/api/main.go` or Dependency Injection Setup

```go
package main

import (
    // Import module
    importApp "maagi/internal/modules/import/application/services"
    importHandlers "maagi/internal/modules/import/interfaces/http/handlers"
    importProcessors "maagi/internal/modules/import/infrastructure/processors"

    // Entity services
    ownerServices "maagi/internal/modules/owner/application/services"
    propertyServices "maagi/internal/modules/property/application/services"
    rentalServices "maagi/internal/modules/rental/application/services"
)

func SetupImportModule(
    db *gorm.DB,
    eventPublisher events.Publisher,
    fileService files.FileService,
    logger *zap.Logger,
    // Entity services
    ownerService *ownerServices.OwnerServiceFacade,
    propertyService *propertyServices.PropertyService,
    prospectService *rentalServices.ProspectService,
    // renterService *rentalServices.RenterService, // Future
) (*importApp.ImportOrchestrator, *importHandlers.ImportHandler) {

    // 1. Create processor registry
    registry := importApp.NewImportProcessorRegistry()
    logger.Info("Created import processor registry")

    // 2. Register all processors

    // Prospect processor
    prospectProcessor := importProcessors.NewProspectImportProcessor(prospectService)
    if err := registry.Register(prospectProcessor); err != nil {
        logger.Fatal("Failed to register prospect processor", zap.Error(err))
    }
    logger.Info("Registered prospect import processor")

    // Owner processor
    ownerProcessor := importProcessors.NewOwnerImportProcessor(ownerService)
    if err := registry.Register(ownerProcessor); err != nil {
        logger.Fatal("Failed to register owner processor", zap.Error(err))
    }
    logger.Info("Registered owner import processor")

    // Property processor
    propertyProcessor := importProcessors.NewPropertyImportProcessor(propertyService)
    if err := registry.Register(propertyProcessor); err != nil {
        logger.Fatal("Failed to register property processor", zap.Error(err))
    }
    logger.Info("Registered property import processor")

    // Future processors can be added here:
    // renterProcessor := importProcessors.NewRenterImportProcessor(renterService)
    // registry.Register(renterProcessor)

    // 3. Create import repository
    importRepo := importRepositories.NewImportJobRepository(db, logger)

    // 4. Create import orchestrator
    orchestrator := importApp.NewImportOrchestrator(
        registry,
        importRepo,
        fileService,
        eventPublisher,
        logger,
    )
    logger.Info("Created import orchestrator")

    // 5. Create event handler for async processing
    eventHandler := importApp.NewImportEventHandler(
        orchestrator,
        eventPublisher,
        logger,
    )

    // 6. Subscribe to import events
    if err := eventPublisher.Subscribe("import.job_created", eventHandler.HandleJobCreatedEvent); err != nil {
        logger.Fatal("Failed to subscribe to import.job_created", zap.Error(err))
    }
    if err := eventPublisher.Subscribe("import.job.status_changed", eventHandler.HandleJobStatusChangedEvent); err != nil {
        logger.Fatal("Failed to subscribe to import.job.status_changed", zap.Error(err))
    }
    if err := eventPublisher.Subscribe("import.job.completed", eventHandler.HandleJobCompletedEvent); err != nil {
        logger.Fatal("Failed to subscribe to import.job.completed", zap.Error(err))
    }
    logger.Info("Subscribed to import events")

    // 7. Create HTTP handler
    httpHandler := importHandlers.NewImportHandler(
        orchestrator,
        registry,
        logger,
    )
    logger.Info("Created import HTTP handler")

    // 8. Log registered processors
    supportedTypes := registry.ListEntityTypes()
    logger.Info("Import module initialized",
        zap.Int("processor_count", len(supportedTypes)),
        zap.Strings("entity_types", supportedTypes),
    )

    return orchestrator, httpHandler
}
```

### Route Registration

#### File: `internal/infrastructure/server/routes.go`

```go
package server

import (
    "github.com/gin-gonic/gin"
    importHandlers "maagi/internal/modules/import/interfaces/http/handlers"
)

func RegisterImportRoutes(router *gin.RouterGroup, handler *importHandlers.ImportHandler) {
    imports := router.Group("/imports")
    {
        // Job management
        imports.POST("/jobs", handler.CreateImportJob)           // HTTP 202 - Create import job
        imports.GET("/jobs/:id", handler.GetImportJob)           // Get job status
        imports.GET("/jobs", handler.ListImportJobs)             // List jobs with filters
        imports.DELETE("/jobs/:id", handler.CancelImportJob)     // Cancel job

        // Templates
        imports.GET("/templates/:entity_type", handler.GetTemplate)    // Get specific template
        imports.GET("/templates", handler.ListTemplates)               // List all templates
    }
}

// In main route setup:
func SetupRoutes(router *gin.Engine, handlers *Handlers) {
    v1 := router.Group("/api/v1")
    {
        // ... other routes ...

        // Import routes (NEW SYSTEM)
        RegisterImportRoutes(v1, handlers.ImportHandler)

        // Remove old bulk import routes:
        // RegisterBulkImportRoutes(v1, handlers.BulkImportHandler) ❌ DELETE THIS
    }
}
```

### Health Check Integration

```go
package health

import (
    importApp "maagi/internal/modules/import/application/services"
)

type HealthChecker struct {
    // ... other dependencies
    importRegistry *importApp.ImportProcessorRegistry
}

func (h *HealthChecker) CheckImportSystem() HealthStatus {
    // Check processor registry
    supportedTypes := h.importRegistry.ListEntityTypes()

    if len(supportedTypes) < 3 {
        return HealthStatus{
            Status:  "degraded",
            Message: "Missing import processors",
            Details: map[string]interface{}{
                "registered_count": len(supportedTypes),
                "expected_count":   3,
                "registered_types": supportedTypes,
            },
        }
    }

    return HealthStatus{
        Status:  "healthy",
        Message: "Import system operational",
        Details: map[string]interface{}{
            "processor_count": len(supportedTypes),
            "entity_types":    supportedTypes,
        },
    }
}
```

---

## Verification Checklist

### Pre-Cleanup Verification
- [ ] New system deployed and tested in staging
- [ ] All 156 tests passing
- [ ] Integration tests successful
- [ ] Performance acceptable (within 10% of old system)
- [ ] Real import jobs processed successfully
- [ ] WebSocket notifications working
- [ ] Error handling verified

### Cleanup Execution
- [ ] Backup database before migration
- [ ] Create database migration script
- [ ] Update import statements across codebase
- [ ] Remove old shared module files
- [ ] Remove entity-specific import service files
- [ ] Update route registration
- [ ] Update dependency injection
- [ ] Update health checks

### Post-Cleanup Verification
- [ ] Application compiles successfully
- [ ] All tests still passing
- [ ] No references to old imports remain
- [ ] Route endpoints working
- [ ] Event subscriptions active
- [ ] Processor registry populated
- [ ] Database schema migrated
- [ ] Old tables dropped (after grace period)

---

## Rollback Plan

### If Issues Discovered

#### Immediate Rollback (< 1 hour)
```bash
# Restore old code from backup branch
git checkout backup/pre-import-cleanup
git cherry-pick <critical-fixes>
./scripts/deploy.sh production

# Database rollback
psql -U maagi_user -d maagi_db < backup_pre_migration.sql
```

#### Partial Rollback (Feature Flag)
```go
// Add feature flag to toggle between systems
type ImportConfig struct {
    UseNewImportSystem bool `env:"USE_NEW_IMPORT_SYSTEM" default:"true"`
}

// In route registration:
if config.UseNewImportSystem {
    RegisterImportRoutes(v1, handlers.ImportHandler)        // New system
} else {
    RegisterBulkImportRoutes(v1, handlers.BulkImportHandler) // Old system fallback
}
```

### Rollback Decision Matrix

| Issue Type | Severity | Action | Timeline |
|------------|----------|--------|----------|
| Import failures | High | Immediate rollback | < 1 hour |
| Performance degradation >20% | High | Immediate rollback | < 1 hour |
| Event delivery failures | High | Fix + redeploy | < 4 hours |
| Minor UI issues | Low | Fix forward | Next release |
| Missing error details | Medium | Fix forward | < 24 hours |

---

## Deployment Strategy

### Phase 1: Parallel Deployment (Week 1)
```
Day 1-2: Deploy new system alongside old system
         - Both systems running
         - New system receives 10% of traffic
         - Monitor metrics, errors, performance

Day 3-4: Increase traffic to new system
         - 50% traffic split
         - Continue monitoring
         - Fix any discovered issues

Day 5:   Full cutover to new system
         - 100% traffic to new system
         - Old system remains available (feature flag off)
```

### Phase 2: Grace Period (Week 2)
```
Day 1-5: Monitor new system exclusively
         - Old code remains in codebase but unused
         - Database tables remain for historical data
         - Quick rollback possible if needed

Day 6-7: Verify no rollback needed
         - All metrics green
         - No critical issues
         - Stakeholder approval
```

### Phase 3: Cleanup (Week 3)
```
Day 1:   Execute cleanup script
         - Remove old code files
         - Update all imports
         - Drop old database tables (after backup)

Day 2:   Post-cleanup verification
         - Full test suite
         - Integration tests
         - Smoke tests in production

Day 3-5: Documentation updates
         - Update API docs
         - Update developer guides
         - Create migration notes
```

---

## Monitoring & Metrics

### Key Metrics to Track

#### Before Cleanup
```
- Old system request count
- Old system error rate
- Old system processing time
- Database table sizes
```

#### After Cleanup
```
- New system request count
- New system error rate (should be ≤ old system)
- New system processing time (should be within 10%)
- Processor registration success rate (100%)
- Event delivery success rate (>99.9%)
- Memory usage change
- CPU usage change
```

#### Alerts to Configure
```
- Import job failure rate > 5%
- Processor registration failures
- Event delivery failures
- Import processing time > 2x baseline
- Queue depth > 1000 jobs
```

---

## Communication Plan

### Stakeholders to Notify

#### Before Cleanup
- **Engineering Team**: Implementation details, timeline
- **QA Team**: Testing requirements, regression scope
- **Product Team**: Feature parity, user impact
- **DevOps Team**: Deployment plan, monitoring setup

#### During Cleanup
- **Status Updates**: Every 4 hours during deployment window
- **Incident Channel**: Dedicated Slack channel for issues
- **On-Call**: Extended coverage during cleanup period

#### After Cleanup
- **Success Report**: Metrics, issues resolved, lessons learned
- **Documentation**: Updated guides, migration notes
- **Retrospective**: Team review of cleanup process

---

## Success Criteria

### Must Have
- ✅ All old code removed
- ✅ All tests passing
- ✅ Zero import failures
- ✅ Performance within 10% of baseline
- ✅ Event-driven processing working

### Nice to Have
- ✅ Performance improved over old system
- ✅ Reduced memory usage
- ✅ Better error messages
- ✅ Comprehensive monitoring

---

## Timeline Summary

| Phase | Duration | Status |
|-------|----------|--------|
| Phase 1: Foundation | 1 day | ✅ Complete |
| Phase 2: Testing | 1 day | ✅ Complete |
| Phase 3: Deployment | 1 week | 🔜 Ready to start |
| Phase 4: Grace Period | 1 week | 🔜 Pending |
| Phase 5: Cleanup | 3 days | 🔜 Pending |
| **Total** | **2.5 weeks** | **Phase 1 Complete** |

---

## References

- **Proposal**: `/docs/proposals/refactor/bulk-import-refactoring-proposal.md`
- **Implementation**: `/docs/implementation/refactoring/bulk-import/IMPLEMENTATION-COMPLETE.md`
- **Progress**: `/docs/implementation/refactoring/bulk-import/PROGRESS-SUMMARY.md`
- **CSV Guide**: `/docs/implementation/refactoring/bulk-import/CSV-TEMPLATE-GUIDE.md`

---

**Last Updated**: 2025-11-02
**Next Review**: After Phase 3 deployment
**Status**: Ready for execution
