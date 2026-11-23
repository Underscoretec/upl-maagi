# Backend Framework Wiring - Complete

**Date**: 2025-11-02
**Status**: ✅ Complete
**Phase**: Post-Phase 1 Integration

---

## Overview

The new bulk import system has been successfully wired into the backend framework. The old `shared` module-based system is now deprecated, and all import functionality routes through the new registry-based architecture.

---

## Changes Made

### 1. Import Module Updated

**File**: `cmd/api/bootstrap/modules/import.go`

**Changes**:
- ✅ Replaced `ImportService` with `ImportOrchestrator`
- ✅ Added `ImportProcessorRegistry` for dynamic processor registration
- ✅ Added `ImportEventHandler` for async processing
- ✅ Implemented processor registration for all three entity types:
  - Prospect (ProspectImportProcessor)
  - Owner (OwnerImportProcessor)
  - Property (PropertyImportProcessor)
- ✅ Subscribed to import events:
  - `import.job_created`
  - `import.job.status_changed`
  - `import.job.completed`
- ✅ Registered HTTP routes in module startup:
  - POST `/api/v1/imports/jobs` (HTTP 202)
  - GET `/api/v1/imports/jobs/:id`
  - GET `/api/v1/imports/jobs`
  - DELETE `/api/v1/imports/jobs/:id`
  - GET `/api/v1/imports/templates/:entity_type`
  - GET `/api/v1/imports/templates`

### 2. Main Application Updated

**File**: `cmd/api/main.go`

**Changes**:
- ✅ Commented out old `registerBulkImportRoutes` call
- ✅ Added deprecation notice for old system
- ✅ Commented out old `registerBulkImportRoutes` function
- ✅ Updated module routes comment to reflect Import (NEW)

---

## Architecture Flow

### New System Flow

```
Application Startup
    │
    ├─► Initialize Modules (Priority Order)
    │   ├─► Tenant Module (Priority 0)
    │   ├─► Auth Module (Priority 1)
    │   ├─► User Module (Priority 2)
    │   ├─► ...
    │   └─► Import Module (Priority 11)
    │       │
    │       ├─► Create Import Job Repository
    │       ├─► Create Processor Registry
    │       ├─► Register Processors
    │       │   ├─► Prospect Processor (from Rental Module)
    │       │   ├─► Owner Processor (from Owner Module)
    │       │   └─► Property Processor (from Property Module)
    │       ├─► Create Import Orchestrator
    │       ├─► Create Event Handler
    │       ├─► Subscribe to Events
    │       │   ├─► import.job_created
    │       │   ├─► import.job.status_changed
    │       │   └─► import.job.completed
    │       ├─► Create HTTP Handler
    │       └─► Register Routes
    │           └─► /api/v1/imports/* (6 routes)
    │
    └─► Application Ready
```

### Event Flow

```
HTTP Request (POST /api/v1/imports/jobs)
    │
    ├─► ImportHandler.CreateImportJob
    │   ├─► Validate entity type against registry
    │   ├─► Save file via FileService
    │   ├─► Create ImportJob in database
    │   ├─► Publish ImportJobCreatedEvent to NATS
    │   └─► Return HTTP 202 Accepted (~50ms)
    │
    ▼
NATS JetStream Queue
    │
    ├─► ImportEventHandler.HandleJobCreatedEvent
    │   └─► Orchestrator.ProcessImportJob
    │       ├─► Get processor from registry
    │       ├─► Parse CSV file
    │       ├─► Validate records via processor
    │       ├─► Process records in batches
    │       ├─► Publish progress events (every 100 records)
    │       └─► Publish ImportJobCompletedEvent
    │
    ▼
WebSocket Notifications
    │
    └─► Real-time updates to frontend
```

---

## Module Dependencies

### Import Module Dependencies

```
ImportModule
├─► Requires:
│   ├─► AuthModule (for authentication middleware)
│   ├─► FilesModule (for file storage service)
│   ├─► OwnerModule (for OwnerService → OwnerProcessor)
│   ├─► PropertyModule (for PropertyService → PropertyProcessor)
│   └─► RentalModule (for ProspectService → ProspectProcessor)
│
└─► Provides:
    ├─► ImportJobRepository
    ├─► ImportProcessorRegistry
    ├─► ImportOrchestrator
    ├─► ImportEventHandler
    └─► ImportHandler (HTTP)
```

### Cross-Module Service Access

```go
// In ImportModule.Startup():

// Get services from other modules
ownerModule := app.ModuleRegistry.GetModule("Owner").(*OwnerModule)
propertyModule := app.ModuleRegistry.GetModule("Property").(*PropertyModule)
rentalModule := app.ModuleRegistry.GetModule("Rental").(*RentalModule)
filesModule := app.ModuleRegistry.GetModule("Files").(*FilesModule)
authModule := app.ModuleRegistry.GetModule("Auth").(*AuthModule)

// Extract services
ownerService := ownerModule.GetOwnerService()
propertyService := propertyModule.GetBasePropertyService()
prospectService := rentalModule.GetProspectService()
fileService := filesModule.GetFileService()
authMiddleware := authModule.GetAuthMiddleware()

// Create processors
prospectProcessor := importProcessors.NewProspectImportProcessor(prospectService)
ownerProcessor := importProcessors.NewOwnerImportProcessor(ownerService)
propertyProcessor := importProcessors.NewPropertyImportProcessor(propertyService)

// Register processors
registry.Register(prospectProcessor)
registry.Register(ownerProcessor)
registry.Register(propertyProcessor)
```

---

## Verification

### Expected Startup Logs

When the application starts, you should see:

```
🔧 Initializing application modules...
...
Starting Import module with registry-based architecture...
Initializing import repositories...
Import repositories registered successfully
Creating processor registry...
Processor registry created successfully
Registering entity processors...
✅ Registered Prospect import processor
✅ Registered Owner import processor
✅ Registered Property import processor
Registered 3 entity processors: [prospects owners properties]
Creating import orchestrator...
Import orchestrator created successfully
Creating import event handler...
Import event handlers subscribed successfully
Import HTTP handler created successfully
Registering import routes...
Import routes registered successfully
  - POST /api/v1/imports/jobs (create import job - HTTP 202)
  - GET /api/v1/imports/jobs/:id (get job status)
  - GET /api/v1/imports/jobs (list jobs)
  - DELETE /api/v1/imports/jobs/:id (cancel job)
  - GET /api/v1/imports/templates/:entity_type (get template)
  - GET /api/v1/imports/templates (list templates)
Import module started successfully
  - Repositories: 1 (importJob)
  - Processors: 3 ([prospects owners properties])
  - Services: 2 (orchestrator, eventHandler)
  - Event Subscriptions: 3 (job_created, status_changed, completed)
  - HTTP Routes: 6
```

### Health Check

Verify the system is working:

```bash
# Check basic health
curl http://localhost:8080/health

# Get supported import types
curl http://localhost:8080/api/v1/imports/templates \
  -H "Authorization: Bearer $TOKEN"

# Expected response:
# {
#   "success": true,
#   "data": {
#     "templates": [
#       {
#         "entity_type": "prospects",
#         "display_name": "Rental Prospects",
#         "fields": [...]
#       },
#       {
#         "entity_type": "owners",
#         "display_name": "Property Owners",
#         "fields": [...]
#       },
#       {
#         "entity_type": "properties",
#         "display_name": "Properties",
#         "fields": [...]
#       }
#     ]
#   }
# }
```

### API Test

Test the new import endpoint:

```bash
# Create test CSV file
cat > test_prospects.csv << EOF
email,first_name,last_name,phone_number,source
john@example.com,John,Doe,+1-555-0123,website
jane@example.com,Jane,Smith,+1-555-0456,referral
EOF

# Submit import job
curl -X POST http://localhost:8080/api/v1/imports/jobs \
  -H "Authorization: Bearer $TOKEN" \
  -F "entity_type=prospects" \
  -F "file=@test_prospects.csv" \
  -F "skip_duplicates=true" \
  -F "continue_on_error=true"

# Expected response (HTTP 202):
# {
#   "success": true,
#   "message": "Import job created and queued for processing",
#   "data": {
#     "job": {
#       "id": "uuid",
#       "entity_type": "prospects",
#       "status": "pending",
#       "total_rows": 2,
#       ...
#     },
#     "polling_url": "/api/v1/imports/jobs/uuid"
#   }
# }

# Poll job status
curl http://localhost:8080/api/v1/imports/jobs/{job_id} \
  -H "Authorization: Bearer $TOKEN"
```

---

## Old System Status

### Deprecated Files

The following files are **deprecated** and will be removed in the cleanup phase:

**Shared Module** (`internal/shared/`):
- `application/bulk_import_service.go` (938 lines)
- `application/bulk_import_event_handler.go` (126 lines)
- `domain/bulk_import.go`
- `domain/bulk_import_events.go`
- `domain/bulk_import_job.go`
- `infrastructure/repositories/bulk_import_job_repository.go`
- `infrastructure/events/bulk_import_events.go`
- `presentation/handlers/bulk_import_handler.go`
- `presentation/routes/bulk_import_routes.go`
- `presentation/routes/bulk_import_file_adapter.go`

**Main Application**:
- `cmd/api/main.go`: `registerBulkImportRoutes()` function (commented out)

### Migration Timeline

```
Phase 1 ✅ Complete (2025-11-02)
├─► New system implemented
├─► 156 tests passing
├─► Wired into backend
└─► Old system deprecated

Phase 2 🔜 Pending (Deployment)
├─► Deploy to staging
├─► Parallel testing
└─► Gradual rollout to production

Phase 3 🔜 Pending (Cleanup)
├─► Remove old shared module files
├─► Remove deprecated functions
├─► Drop old database tables
└─► Update documentation
```

---

## Troubleshooting

### Issue: Processors Not Registering

**Symptom**: Startup logs show fewer than 3 processors registered

**Solution**:
1. Check module initialization order (Import module must load AFTER Owner, Property, Rental modules)
2. Verify service getters exist in dependent modules:
   - `OwnerModule.GetOwnerService()`
   - `PropertyModule.GetBasePropertyService()`
   - `RentalModule.GetProspectService()`

### Issue: Routes Not Available

**Symptom**: 404 errors on `/api/v1/imports/*` endpoints

**Solution**:
1. Verify Import module is registered in `main.go`:
   ```go
   importModule := modules.NewImportModule()
   app.ModuleRegistry.Register(importModule, bootstrap.ModuleInfo{Name: "Import", Priority: 11})
   ```
2. Check that module startup completed without errors
3. Verify auth middleware is available

### Issue: Event Handlers Not Firing

**Symptom**: Jobs stuck in "pending" status

**Solution**:
1. Verify NATS connection is active
2. Check event subscriptions in logs
3. Verify event bus is properly initialized in Application
4. Check outbox processor is running

---

## Next Steps

### Immediate

1. ✅ Test the new system in development environment
2. ✅ Verify all three entity types work correctly
3. ✅ Monitor event processing and WebSocket notifications

### Short-Term

1. 🔜 Deploy to staging environment
2. 🔜 Run parallel testing (old vs new system)
3. 🔜 Monitor metrics and error rates
4. 🔜 Gradual rollout to production (10% → 50% → 100%)

### Cleanup Phase

1. 🔜 Remove old `shared` module files
2. 🔜 Remove deprecated `registerBulkImportRoutes` function
3. 🔜 Drop old database tables (after grace period)
4. 🔜 Update all documentation

See [CLEANUP-MIGRATION-PLAN.md](./CLEANUP-MIGRATION-PLAN.md) for detailed cleanup procedures.

---

## References

- **Implementation**: [IMPLEMENTATION-COMPLETE.md](./IMPLEMENTATION-COMPLETE.md)
- **Progress**: [PROGRESS-SUMMARY.md](./PROGRESS-SUMMARY.md)
- **Cleanup Plan**: [CLEANUP-MIGRATION-PLAN.md](./CLEANUP-MIGRATION-PLAN.md)
- **CSV Guide**: [CSV-TEMPLATE-GUIDE.md](./CSV-TEMPLATE-GUIDE.md)
- **Original Proposal**: `/docs/proposals/refactor/bulk-import-refactoring-proposal.md`

---

**Status**: ✅ Backend framework wiring complete
**Date**: 2025-11-02
**Ready for**: Deployment to staging environment
