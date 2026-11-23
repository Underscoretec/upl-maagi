# Bulk Import Module Refactoring Proposal

**Created**: November 2, 2025
**Status**: 📋 Proposal - Awaiting Review
**Priority**: High
**Estimated Effort**: 3-5 days

---

## Executive Summary

The bulk import functionality is currently scattered across the `internal/shared` module with hard-coded entity-specific logic. This proposal outlines a comprehensive refactoring to:

1. **Consolidate** all bulk import code into the dedicated `internal/modules/import` module
2. **Implement** a flexible, registry-based event-driven architecture
3. **Enable** adding new importable entities without code changes or rebuilds
4. **Standardize** import processing across all entity types

---

## Current State Analysis

### File Distribution

#### Files in `/internal/shared` (Should be moved)
```
internal/shared/
├── application/
│   ├── bulk_import_service.go          (938 lines - core orchestration)
│   └── bulk_import_event_handler.go    (126 lines - event handling)
├── domain/
│   ├── bulk_import.go                  (import records & types)
│   ├── bulk_import_events.go          (domain events)
│   └── bulk_import_job.go (rental)     (should be consolidated)
├── infrastructure/
│   ├── repositories/
│   │   └── bulk_import_job_repository.go
│   └── events/
│       └── bulk_import_events.go
└── presentation/
    ├── handlers/
    │   └── bulk_import_handler.go      (HTTP handlers)
    └── routes/
        ├── bulk_import_routes.go       (route registration)
        └── bulk_import_file_adapter.go (file handling)
```

#### Files in `/internal/modules/import` (Correct location)
```
internal/modules/import/
├── application/
│   └── services/
│       └── import_service.go           (partially implemented)
├── domain/
│   ├── import_job.go                   (alternative job model)
│   ├── import_template.go
│   ├── repositories.go
│   └── validators/                     (entity-specific validators)
│       ├── base_validator.go
│       ├── lease_validator.go
│       ├── owner_validator.go
│       ├── property_validator.go
│       └── [tests]
├── infrastructure/
│   └── repositories/
│       └── import_job_repository.go
└── interfaces/
    └── http/
        └── handlers/
            └── import_handler.go
```

#### Entity-Specific Import Services (Scattered)
```
internal/modules/rental/application/import_services/
└── prospect_bulk_import_service.go     (implements ProspectImportService)

internal/modules/property/application/services/
└── property_service.go                 (implements PropertyImportService)

internal/modules/owner/application/services/
└── owner_service.go                    (implements OwnerImportService)

internal/modules/rental/application/services/
└── renter_service.go                   (implements RenterImportService)
```

---

## Problems with Current Implementation

### 1. **Architectural Issues**

#### Violation of DDD Boundaries
- Shared module shouldn't contain domain logic
- Import is a bounded context, should be self-contained
- Entity-specific logic mixed with orchestration

#### Tight Coupling
```go
// Hard-coded entity type handling in switch statements
switch job.JobType {
case domain.BulkImportTypeOwners:
    return s.processOwnerImport(ctx, job, fileReader)
case domain.BulkImportTypeProperties:
    return s.processPropertyImport(ctx, job, fileReader)
case domain.BulkImportTypeRenters:
    return s.processRenterImport(ctx, job, fileReader)
case domain.BulkImportTypeProspects:
    return s.processProspectImport(ctx, job, fileReader)
default:
    return fmt.Errorf("unsupported job type: %s", job.JobType)
}
```

**Problems:**
- Adding new entity requires code changes in multiple places
- Requires rebuild and redeployment
- Violates Open-Closed Principle
- High risk of regression when adding entities

### 2. **Code Duplication**

#### Repeated Processing Logic
Each entity has nearly identical processing code (~300 lines per entity):
- `processOwnerImport()` - 114 lines
- `processPropertyImport()` - 137 lines (+ owner resolution)
- `processRenterImport()` - 116 lines
- `processProspectImport()` - 114 lines

**Common Pattern:**
```go
// Parse CSV → Validate records → Process in batches → Update progress
// This pattern is repeated 4 times with minimal variation
```

#### Repeated Validation Logic
Similar validation code in `validateRecords()` for each entity type (~100 lines each)

### 3. **Inflexible Event Handling**

#### Current Event Flow
```
Upload CSV → CreateImportJob() → Publish BulkImportJobCreatedEvent
                                          ↓
                     HandleJobCreatedEvent() → ProcessImportJob()
                                                       ↓
                                              Hard-coded switch statement
                                                       ↓
                                         processOwnerImport() [and others]
```

**Limitations:**
- Event handler hard-coded to call `ProcessImportJob()`
- No way to add custom processing logic
- Cannot handle entity-specific events
- No support for pre/post-processing hooks

### 4. **Inconsistent Domain Models**

#### Two Competing Job Models

**`shared/domain/BulkImportJob`** (Currently used)
```go
type BulkImportJob struct {
    JobType       BulkImportType
    FileURL       string
    ImportOptions ImportOptions
    Summary       ImportSummary  // Complex nested structure
    Errors        []ImportError
    Status        BulkImportStatus
    // ... 15+ fields
}
```

**`import/domain/ImportJob`** (Cleaner, unused)
```go
type ImportJob struct {
    Type              ImportJobType
    FileName          string
    TotalRecords      int
    ProcessedRecords  int
    ValidationErrors  []ValidationError
    Status            ImportJobStatus
    // ... 10 fields
}
```

**Problem**: Two models cause confusion and duplication

---

## Proposed Solution

### Architecture Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                     Import Module                                │
│                  (internal/modules/import)                       │
├─────────────────────────────────────────────────────────────────┤
│                                                                   │
│  ┌──────────────────────────────────────────────────────────┐  │
│  │              Import Orchestrator Service                  │  │
│  │  - Create job                                            │  │
│  │  - Publish events                                        │  │
│  │  - Process via registry lookup                           │  │
│  └──────────────────────────────────────────────────────────┘  │
│                            │                                     │
│                            ▼                                     │
│  ┌──────────────────────────────────────────────────────────┐  │
│  │             Import Processor Registry                     │  │
│  │  {                                                        │  │
│  │    "owners":     OwnerImportProcessor,                   │  │
│  │    "properties": PropertyImportProcessor,                │  │
│  │    "prospects":  ProspectImportProcessor,                │  │
│  │    "renters":    RenterImportProcessor,                  │  │
│  │    "leases":     LeaseImportProcessor  <- Future         │  │
│  │  }                                                        │  │
│  └──────────────────────────────────────────────────────────┘  │
│                            │                                     │
│                            ▼                                     │
│  ┌──────────────────────────────────────────────────────────┐  │
│  │          ImportProcessor Interface                        │  │
│  │  + Validate(record) error                                │  │
│  │  + Process(ctx, record, opts) Result                     │  │
│  │  + GetTemplate() Template                                │  │
│  │  + GetEntityType() string                                │  │
│  └──────────────────────────────────────────────────────────┘  │
│                            ▲                                     │
│                            │                                     │
│  ┌────────────┬────────────┴───────────┬─────────────────┐    │
│  │            │                        │                  │    │
│  ▼            ▼                        ▼                  ▼    │
│ Owner    Property                Prospect            Renter    │
│Processor Processor              Processor          Processor   │
│  │            │                        │                  │    │
│  └────────────┴────────────────────────┴──────────────────┘    │
│                            │                                     │
│                            ▼                                     │
│  ┌──────────────────────────────────────────────────────────┐  │
│  │          Event-Driven Processing                          │  │
│  │  import.job_created -> Registry lookup -> Process         │  │
│  │  import.record_processed -> Update progress               │  │
│  │  import.job_completed -> Notify stakeholders             │  │
│  └──────────────────────────────────────────────────────────┘  │
│                                                                   │
└───────────────────────────────────────────────────────────────┘
```

### Core Components

#### 1. ImportProcessor Interface

```go
// ImportProcessor defines the interface for entity-specific import logic
type ImportProcessor interface {
    // GetEntityType returns the entity type identifier (e.g., "owners", "prospects")
    GetEntityType() string

    // ValidateRecord validates a single import record before processing
    ValidateRecord(ctx context.Context, record map[string]string) []ValidationError

    // ProcessRecord processes a single validated record
    ProcessRecord(ctx context.Context, record map[string]string, options ProcessOptions) (*ProcessResult, error)

    // GetTemplate returns the CSV template for this entity type
    GetTemplate() *ImportTemplate

    // SupportsOperation checks if processor supports a specific operation
    SupportsOperation(operation Operation) bool

    // PreProcess optional hook before batch processing starts
    PreProcess(ctx context.Context, job *ImportJob) error

    // PostProcess optional hook after batch processing completes
    PostProcess(ctx context.Context, job *ImportJob, results *BatchResults) error
}

// ProcessOptions contains options for record processing
type ProcessOptions struct {
    TenantID        ID
    UserID          ID
    SkipDuplicates  bool
    ContinueOnError bool
    ValidateOnly    bool
    BatchSize       int
}

// ProcessResult contains the result of processing a single record
type ProcessResult struct {
    Success          bool
    Action           ImportAction  // created, updated, skipped, failed
    EntityID         *ID
    ValidationErrors []ValidationError
    ProcessingErrors []ProcessingError
}

// ImportTemplate defines the CSV structure for an entity
type ImportTemplate struct {
    EntityType  string
    Version     string
    Columns     []ColumnDefinition
    Example     map[string]string
    Constraints []Constraint
}
```

#### 2. Import Processor Registry

```go
// ImportProcessorRegistry manages all registered import processors
type ImportProcessorRegistry struct {
    processors map[string]ImportProcessor
    mu         sync.RWMutex
}

// Register adds a processor for an entity type
func (r *ImportProcessorRegistry) Register(processor ImportProcessor) error {
    r.mu.Lock()
    defer r.mu.Unlock()

    entityType := processor.GetEntityType()
    if _, exists := r.processors[entityType]; exists {
        return fmt.Errorf("processor already registered for type: %s", entityType)
    }

    r.processors[entityType] = processor
    log.Printf("✅ Registered import processor: %s", entityType)
    return nil
}

// GetProcessor retrieves processor for entity type
func (r *ImportProcessorRegistry) GetProcessor(entityType string) (ImportProcessor, error) {
    r.mu.RLock()
    defer r.mu.RUnlock()

    processor, exists := r.processors[entityType]
    if !exists {
        return nil, fmt.Errorf("no processor registered for type: %s", entityType)
    }

    return processor, nil
}

// ListSupportedTypes returns all registered entity types
func (r *ImportProcessorRegistry) ListSupportedTypes() []string {
    r.mu.RLock()
    defer r.mu.RUnlock()

    types := make([]string, 0, len(r.processors))
    for entityType := range r.processors {
        types = append(types, entityType)
    }
    return types
}
```

#### 3. Generic Import Orchestrator

```go
// ImportOrchestrator handles the import workflow
type ImportOrchestrator struct {
    registry       *ImportProcessorRegistry
    jobRepository  ImportJobRepository
    fileService    FileService
    eventPublisher EventPublisher
}

// CreateImportJob creates a new import job
func (o *ImportOrchestrator) CreateImportJob(
    ctx context.Context,
    entityType string,
    file io.Reader,
    fileName string,
    options ProcessOptions,
) (*ImportJob, error) {
    // Validate entity type is supported
    processor, err := o.registry.GetProcessor(entityType)
    if err != nil {
        return nil, fmt.Errorf("unsupported entity type: %w", err)
    }

    // Save file
    fileURL, err := o.fileService.SaveUploadedFile(ctx, file, fileName, options.TenantID)
    if err != nil {
        return nil, fmt.Errorf("failed to save file: %w", err)
    }

    // Create job
    job := NewImportJob(entityType, fileName, fileURL, options.TenantID, options.UserID)

    // Save to database
    if err := o.jobRepository.Save(ctx, job); err != nil {
        return nil, fmt.Errorf("failed to save job: %w", err)
    }

    // Publish event (triggers async processing)
    event := ImportJobCreatedEvent{
        JobID:      job.ID,
        EntityType: entityType,
        TenantID:   options.TenantID,
        CreatedBy:  options.UserID,
        FileURL:    fileURL,
        Options:    options,
    }

    if err := o.eventPublisher.Publish(ctx, event); err != nil {
        return nil, fmt.Errorf("failed to publish event: %w", err)
    }

    return job, nil
}

// ProcessImportJob processes an import job using the registered processor
func (o *ImportOrchestrator) ProcessImportJob(ctx context.Context, jobID ID) error {
    // Get job
    job, err := o.jobRepository.FindByID(ctx, jobID)
    if err != nil {
        return fmt.Errorf("failed to find job: %w", err)
    }

    // Get processor for entity type
    processor, err := o.registry.GetProcessor(job.EntityType)
    if err != nil {
        return fmt.Errorf("no processor for type %s: %w", job.EntityType, err)
    }

    // Get file reader
    fileReader, err := o.fileService.GetFileReader(ctx, job.FileURL)
    if err != nil {
        job.Fail("Failed to read file")
        o.jobRepository.Update(ctx, job)
        return fmt.Errorf("failed to get file: %w", err)
    }
    defer fileReader.Close()

    // Start processing
    job.Start()
    o.jobRepository.Update(ctx, job)

    // Optional pre-process hook
    if err := processor.PreProcess(ctx, job); err != nil {
        job.Fail(fmt.Sprintf("Pre-process failed: %s", err.Error()))
        o.jobRepository.Update(ctx, job)
        return err
    }

    // Parse CSV
    records, err := o.parseCSV(fileReader)
    if err != nil {
        job.Fail("Failed to parse CSV")
        o.jobRepository.Update(ctx, job)
        return err
    }

    job.TotalRecords = len(records)
    o.jobRepository.Update(ctx, job)

    // Process records in batches
    batchSize := job.Options.BatchSize
    if batchSize <= 0 {
        batchSize = 100
    }

    results := &BatchResults{}

    for i, record := range records {
        // Validate
        validationErrors := processor.ValidateRecord(ctx, record)
        if len(validationErrors) > 0 {
            job.AddErrors(validationErrors)
            results.FailedCount++

            if !job.Options.ContinueOnError {
                break
            }
            continue
        }

        // Process
        result, err := processor.ProcessRecord(ctx, record, job.Options)
        if err != nil {
            job.AddError(i+1, err.Error())
            results.FailedCount++

            if !job.Options.ContinueOnError {
                break
            }
            continue
        }

        // Update counters based on result
        if result.Success {
            results.SuccessCount++
            if result.Action == ActionCreated {
                results.CreatedCount++
            } else if result.Action == ActionUpdated {
                results.UpdatedCount++
            }
        } else {
            if result.Action == ActionSkipped {
                results.SkippedCount++
            } else {
                results.FailedCount++
            }
        }

        // Update progress periodically
        if (i+1)%batchSize == 0 || i == len(records)-1 {
            job.UpdateProgress(i+1, results)
            o.jobRepository.Update(ctx, job)

            // Publish progress event
            o.eventPublisher.Publish(ctx, ImportProgressEvent{
                JobID:    job.ID,
                Progress: job.Progress,
            })
        }
    }

    // Optional post-process hook
    if err := processor.PostProcess(ctx, job, results); err != nil {
        log.Printf("⚠️ Post-process warning for job %s: %v", job.ID, err)
    }

    // Complete job
    job.Complete()
    o.jobRepository.Update(ctx, job)

    // Publish completion event
    o.eventPublisher.Publish(ctx, ImportJobCompletedEvent{
        JobID:    job.ID,
        Results:  results,
        TenantID: job.TenantID,
    })

    return nil
}
```

#### 4. Event-Driven Architecture

```go
// Domain Events

// ImportJobCreatedEvent - triggers automatic processing
type ImportJobCreatedEvent struct {
    JobID      ID
    EntityType string  // Dynamic entity type
    TenantID   ID
    CreatedBy  ID
    FileURL    string
    Options    ProcessOptions
    CreatedAt  time.Time
}

func (e ImportJobCreatedEvent) EventName() string {
    return "import.job_created"
}

// ImportRecordProcessedEvent - published after each record
type ImportRecordProcessedEvent struct {
    JobID      ID
    RecordNum  int
    EntityType string
    EntityID   *ID
    Action     ImportAction
    Success    bool
    Errors     []ValidationError
}

func (e ImportRecordProcessedEvent) EventName() string {
    return "import.record_processed"
}

// ImportJobCompletedEvent - published when job finishes
type ImportJobCompletedEvent struct {
    JobID      ID
    EntityType string
    TenantID   ID
    Results    *BatchResults
    CompletedAt time.Time
}

func (e ImportJobCompletedEvent) EventName() string {
    return "import.job_completed"
}

// ImportProgressEvent - published periodically during processing
type ImportProgressEvent struct {
    JobID    ID
    Progress ProgressInfo
}

func (e ImportProgressEvent) EventName() string {
    return "import.progress_updated"
}
```

#### 5. Example Entity Processor Implementation

```go
// OwnerImportProcessor implements ImportProcessor for owners
type OwnerImportProcessor struct {
    ownerService *owner.OwnerService
}

func NewOwnerImportProcessor(ownerService *owner.OwnerService) *OwnerImportProcessor {
    return &OwnerImportProcessor{
        ownerService: ownerService,
    }
}

func (p *OwnerImportProcessor) GetEntityType() string {
    return "owners"
}

func (p *OwnerImportProcessor) ValidateRecord(ctx context.Context, record map[string]string) []ValidationError {
    var errors []ValidationError

    if record["email"] == "" {
        errors = append(errors, ValidationError{
            Field:   "email",
            Message: "Email is required",
            Code:    "REQUIRED_FIELD",
        })
    }

    if record["first_name"] == "" {
        errors = append(errors, ValidationError{
            Field:   "first_name",
            Message: "First name is required",
            Code:    "REQUIRED_FIELD",
        })
    }

    // Add more validation logic...

    return errors
}

func (p *OwnerImportProcessor) ProcessRecord(
    ctx context.Context,
    record map[string]string,
    options ProcessOptions,
) (*ProcessResult, error) {
    result := &ProcessResult{
        Success: false,
        Action:  ActionFailed,
    }

    // Convert record to owner creation request
    createReq := &owner.CreateOwnerRequest{
        Email:     record["email"],
        FirstName: record["first_name"],
        LastName:  record["last_name"],
        Phone:     record["phone"],
        // ... map other fields
    }

    // Create owner via service
    response, err := p.ownerService.CreateOwner(ctx, createReq, options.TenantID, options.UserID)
    if err != nil {
        // Check for duplicate
        if strings.Contains(err.Error(), "already exists") {
            if options.SkipDuplicates {
                result.Action = ActionSkipped
                return result, nil
            }
        }

        result.ProcessingErrors = []ProcessingError{{
            Code:    "CREATE_ERROR",
            Message: err.Error(),
        }}
        return result, nil
    }

    result.Success = true
    result.Action = ActionCreated
    result.EntityID = &response.ID

    return result, nil
}

func (p *OwnerImportProcessor) GetTemplate() *ImportTemplate {
    return &ImportTemplate{
        EntityType: "owners",
        Version:    "1.0",
        Columns: []ColumnDefinition{
            {Name: "email", Type: "string", Required: true},
            {Name: "first_name", Type: "string", Required: true},
            {Name: "last_name", Type: "string", Required: true},
            {Name: "phone", Type: "string", Required: false},
            {Name: "date_of_birth", Type: "date", Required: false, Format: "YYYY-MM-DD"},
            // ... more columns
        },
        Example: map[string]string{
            "email":       "john.doe@example.com",
            "first_name":  "John",
            "last_name":   "Doe",
            "phone":       "+1234567890",
        },
    }
}

func (p *OwnerImportProcessor) SupportsOperation(operation Operation) bool {
    return operation == OperationCreate || operation == OperationUpdate
}

func (p *OwnerImportProcessor) PreProcess(ctx context.Context, job *ImportJob) error {
    // Optional: Validate tenant has permission to bulk import owners
    // Optional: Check quota limits
    return nil
}

func (p *OwnerImportProcessor) PostProcess(ctx context.Context, job *ImportJob, results *BatchResults) error {
    // Optional: Send notification email to admin
    // Optional: Trigger analytics update
    log.Printf("✅ Owner import completed: %d created, %d failed", results.CreatedCount, results.FailedCount)
    return nil
}
```

---

## Why Event-Driven Processing via NATS?

### The Problem with Synchronous Request/Response

The original implementation approach (synchronous HTTP request that blocks until processing completes) has significant limitations:

#### 1. **HTTP Timeouts**
```
Client → POST /imports/jobs → Server processes entire file → Response
         [Waits.....................minutes/hours.................] ⏰ TIMEOUT
```

**Problems**:
- **Client timeouts**: Browser/proxy timeouts (30s-120s) kill long-running requests
- **Server resource exhaustion**: Thread/connection pool exhausted waiting for processing
- **No progress visibility**: Client can't tell if job is 1% or 99% complete
- **Poor user experience**: User stares at loading spinner, unsure if anything is happening

**Example**:
```
Importing 10,000 prospects at 100ms per record = 1,000 seconds = 16+ minutes
Result: HTTP timeout, frustrated user, unclear if data was imported
```

#### 2. **Scalability Limitations**

**Synchronous Model**:
```
HTTP Worker Pool (limited, e.g., 100 workers)
├── Worker 1: Processing 10,000 owner imports... [BLOCKED 15 minutes]
├── Worker 2: Processing 5,000 property imports... [BLOCKED 8 minutes]
├── Worker 3: Processing 20,000 prospect imports... [BLOCKED 30 minutes]
└── Worker 4-100: Available for other requests
```

**Problems**:
- Import jobs tie up HTTP workers for extended periods
- Other API requests queue up or get rejected
- Cannot scale horizontally (workers are coupled to HTTP layer)
- Single server failure loses all in-progress imports

#### 3. **Reliability Issues**

```
Client → POST /imports → Server crashes mid-processing ❌
                         All progress lost, no retry
```

**Problems**:
- **No recovery**: Server crash/restart loses all progress
- **No retry logic**: Network blip fails entire import
- **No audit trail**: Can't tell what happened if request fails
- **Partial imports**: Some records imported, some not, unclear state

### The Event-Driven NATS Solution

#### Architecture Overview

```
┌─────────────┐                                ┌──────────────────┐
│   Client    │                                │  HTTP Worker     │
└──────┬──────┘                                └────────┬─────────┘
       │                                                │
       │ 1. POST /imports/jobs                         │
       │ (Upload CSV file)                             │
       │────────────────────────────────────────────►  │
       │                                                │
       │                                                │ 2. Save file
       │                                                │    Create job record
       │                                                │    Publish event
       │                                                │
       │ ◄────────────────────────────────────────────│
       │ HTTP 202 Accepted                             │
       │ { "job_id": "123", "status": "pending" }      │
       │ [Returns immediately - ~50ms]                 │
       │                                                │
       │                                                ▼
       │                                    ┌──────────────────────┐
       │                                    │   NATS JetStream     │
       │                                    │   Event Queue        │
       │                                    └──────────┬───────────┘
       │                                               │
       │                                               │ 3. Event delivered
       │                                               │    (guaranteed)
       │                                               │
       │                                               ▼
       │                                    ┌──────────────────────┐
       │                                    │  Background Worker   │
       │                                    │  (Import Processor)  │
       │                                    └──────────┬───────────┘
       │                                               │
       │                                               │ 4. Process async
       │                                               │    Updates progress
       │                                               │    Publishes events
       │                                               │
       │ ◄────────────────────────────────────────────│
       │ WebSocket: Progress updates in real-time     │
       │ { "processed": 5000, "total": 10000 }        │
       │                                                │
       │ ◄────────────────────────────────────────────│
       │ WebSocket: Job completed                      │
       │ { "status": "completed", "results": {...} }   │
       │                                                │
       │ 5. GET /imports/jobs/123                      │
       │────────────────────────────────────────────►  │
       │                                                │
       │ ◄────────────────────────────────────────────│
       │ { "job": {...}, "status": "completed" }       │
       │                                                │
└──────────────────────────────────────────────────────┘
```

#### Key Advantages

### 1. **Immediate Response with HTTP 202 Accepted**

```go
// Handler returns immediately after publishing event
func (h *ImportHandler) CreateImportJob(c *gin.Context) {
    // ... parse request, save file, create job ...

    // Publish event (async processing trigger) - takes ~1-5ms
    event := ImportJobCreatedEvent{
        JobID:      job.ID,
        EntityType: req.EntityType,
        TenantID:   tenantID,
        // ...
    }
    h.eventPublisher.Publish(ctx, event)  // Non-blocking

    // Return immediately with 202 Accepted
    presentation.SendSuccessResponse(c, http.StatusAccepted,
        "Import job created and queued for processing",
        gin.H{
            "job": job,
            "message": "Import processing will begin shortly",
            "polling_url": fmt.Sprintf("/api/v1/imports/jobs/%s", job.ID),
        })

    // Total response time: ~50ms (regardless of file size)
}
```

**Benefits**:
- ✅ HTTP worker freed in <100ms
- ✅ Client gets immediate confirmation
- ✅ No HTTP timeouts
- ✅ Can handle thousands of concurrent job submissions

### 2. **Guaranteed Processing with NATS JetStream**

```
NATS JetStream Features:
├── Persistent Storage: Events saved to disk
├── Acknowledgment: Worker must confirm processing
├── Redelivery: Auto-retry if worker crashes
├── Ordering: Events processed in order per tenant
└── At-Least-Once: Guarantees event delivery
```

**Benefits**:
```go
// Event published transactionally with job creation
err = db.Transaction(func(tx *gorm.DB) error {
    // Save job
    if err := jobRepo.Save(ctx, job); err != nil {
        return err
    }

    // Publish event (transactional outbox pattern)
    if err := outboxStore.SaveEvent(ctx, tx, event); err != nil {
        return err  // Rollback both
    }

    return nil  // Commit both
})

// If transaction succeeds:
// - Job is saved ✅
// - Event is published ✅
// - Processing WILL happen ✅

// If server crashes before processing:
// - NATS redelivers event to another worker ✅
// - No data loss ✅
```

### 3. **Horizontal Scalability**

```
┌─────────────────────────────────────────────────────┐
│              NATS JetStream Queue                    │
│  [Event1, Event2, Event3, Event4, Event5, ...]      │
└────┬───────────┬───────────┬───────────┬────────────┘
     │           │           │           │
     │           │           │           │
     ▼           ▼           ▼           ▼
┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐
│Worker 1 │ │Worker 2 │ │Worker 3 │ │Worker N │
│(Server1)│ │(Server1)│ │(Server2)│ │(ServerN)│
└─────────┘ └─────────┘ └─────────┘ └─────────┘
```

**Benefits**:
- ✅ Add more workers without touching API servers
- ✅ Workers can be on separate machines
- ✅ Workers can be scaled independently
- ✅ Worker failure doesn't affect API availability
- ✅ Can dedicate high-memory machines for workers
- ✅ Load balancing automatic via NATS

**Example**:
```
# Scale workers independently
kubectl scale deployment import-workers --replicas=10

# API servers stay at current capacity
kubectl get deployment api-servers
# NAME          READY
# api-servers   3/3     (unchanged)
```

### 4. **Resilience and Reliability**

#### Automatic Retry
```go
// NATS Configuration
nats.Consumer{
    AckPolicy:      nats.AckExplicit,  // Must confirm processing
    MaxDeliver:     3,                 // Retry up to 3 times
    AckWait:        5 * time.Minute,   // Timeout per attempt
    BackOff:        []time.Duration{   // Exponential backoff
        1 * time.Minute,
        5 * time.Minute,
        15 * time.Minute,
    },
}

// If worker crashes during processing:
// 1. NATS doesn't receive ACK after 5 minutes
// 2. Event redelivered to another worker
// 3. Processing continues from job state in database
```

#### Graceful Degradation
```go
// Even if NATS is down temporarily:
// 1. Events stored in outbox table
// 2. Outbox relay publishes when NATS recovers
// 3. No events lost
```

#### Progress Tracking
```go
// Worker publishes progress events every N records
for i, record := range records {
    processRecord(record)

    if i%100 == 0 {
        publisher.Publish(ImportProgressEvent{
            JobID:     job.ID,
            Processed: i,
            Total:     len(records),
            Percent:   (i * 100) / len(records),
        })
    }
}

// Frontend receives real-time updates via WebSocket
// User sees: "Processing: 5,234 / 10,000 (52%)"
```

### 5. **Better Resource Utilization**

#### HTTP Workers (Lightweight)
```go
// API Layer - Quick operations only
POST /imports/jobs          ~50ms   (save file + publish event)
GET  /imports/jobs/:id      ~10ms   (read from database)
GET  /imports/jobs          ~20ms   (list with pagination)

// Result: Can handle 1000s of requests/second
```

#### Background Workers (Heavy Processing)
```go
// Worker Layer - Long-running operations
Process 10,000 records      ~15 minutes  (CPU + I/O intensive)

// Result: Dedicated resources, no impact on API
```

#### Resource Isolation
```
┌──────────────────────────────────────────────────┐
│          API Servers (Low Memory/CPU)            │
│  - Handle HTTP requests                          │
│  - Lightweight operations only                   │
│  - Horizontal scaling for traffic                │
└──────────────────────────────────────────────────┘

┌──────────────────────────────────────────────────┐
│       Import Workers (High Memory/CPU)           │
│  - Process large CSV files                       │
│  - Intensive database operations                 │
│  - Horizontal scaling for import volume          │
└──────────────────────────────────────────────────┘
```

### 6. **Observability and Debugging**

#### Event Audit Trail
```sql
-- Every event is logged in outbox/event tables
SELECT * FROM event_outbox
WHERE aggregate_id = 'job-123'
ORDER BY created_at;

Results:
| event_type                 | status    | created_at          | retry_count |
|----------------------------|-----------|---------------------|-------------|
| import.job_created         | published | 2025-11-02 10:00:00 | 0           |
| import.progress_updated    | published | 2025-11-02 10:05:00 | 0           |
| import.progress_updated    | published | 2025-11-02 10:10:00 | 0           |
| import.job_completed       | published | 2025-11-02 10:15:00 | 0           |
```

#### Monitoring Metrics
```go
// Track processing metrics
metrics.RecordHistogram("import.job.duration", duration,
    "entity_type", entityType)

metrics.RecordCounter("import.jobs.total", 1,
    "entity_type", entityType,
    "status", "completed")

metrics.RecordGauge("import.queue.depth", queueDepth)

// Prometheus queries:
// - Average import time per entity type
// - Queue backlog
// - Worker utilization
// - Failure rate
```

### 7. **Testability**

#### Easy to Test in Isolation
```go
// Test HTTP handler without processing
func TestCreateImportJob(t *testing.T) {
    mockPublisher := &MockEventPublisher{}
    handler := NewImportHandler(orchestrator, mockPublisher)

    // Test returns 202 immediately
    response := handler.CreateImportJob(req)
    assert.Equal(t, 202, response.StatusCode)

    // Verify event was published
    assert.Equal(t, 1, len(mockPublisher.Events))
}

// Test worker processing separately
func TestImportWorker(t *testing.T) {
    worker := NewImportWorker(orchestrator)

    event := ImportJobCreatedEvent{...}
    err := worker.HandleEvent(event)

    assert.NoError(t, err)
    // Verify processing logic
}
```

### Comparison Table

| Aspect | Synchronous Request/Response | Event-Driven NATS |
|--------|------------------------------|-------------------|
| **Response Time** | Minutes to hours | <100ms |
| **HTTP Timeouts** | Common (30s-120s limits) | Never (returns immediately) |
| **Scalability** | Limited by HTTP workers | Unlimited (separate workers) |
| **Failure Recovery** | Lost on crash | Automatic retry |
| **Progress Tracking** | Impossible | Real-time via events |
| **Resource Isolation** | HTTP workers blocked | Dedicated worker pool |
| **Horizontal Scaling** | Couples API + processing | Independent scaling |
| **Monitoring** | Request logs only | Full event audit trail |
| **User Experience** | Loading spinner, anxiety | Immediate confirmation + updates |
| **Retry Logic** | Manual (user retries) | Automatic (NATS retries) |
| **Testability** | Coupled | Decoupled |
| **Cost** | More API servers needed | Optimize each tier separately |

### Real-World Scenario

#### Scenario: Import 50,000 prospects during business hours

**Synchronous Approach**:
```
1. User uploads CSV: "Importing 50,000 records..."
2. User waits... 5 minutes... 10 minutes...
3. Browser timeout at 15 minutes
4. User: "Did it work? Should I retry?"
5. Support ticket: "Import failed, please retry"
6. User retries → creates duplicates
7. Developer: "Let me check logs... unclear state"
8. Result: Frustrated user, wasted time, possible data issues
```

**Event-Driven Approach**:
```
1. User uploads CSV
2. Server responds in 50ms: "Import job created: #12345"
3. UI shows: "Processing: 0 / 50,000 (0%)"
4. User can navigate away, come back later
5. Real-time updates: "Processing: 25,000 / 50,000 (50%)"
6. 20 minutes later: "Completed: 49,856 created, 144 failed"
7. Download error report for failed records
8. Result: Happy user, clear status, actionable data
```

### Conclusion

Event-driven processing via NATS provides:
- ✅ **Better UX**: Immediate feedback, real-time progress
- ✅ **Reliability**: Guaranteed processing, automatic retry
- ✅ **Scalability**: Independent worker scaling
- ✅ **Resilience**: Survives crashes, network issues
- ✅ **Observability**: Complete audit trail
- ✅ **Testability**: Decoupled components
- ✅ **Cost Efficiency**: Optimize resources independently

This is why the refactored solution uses NATS-based event-driven processing instead of synchronous request/response.

---

## Migration Plan

### Phase 1: Create New Structure (Week 1, Days 1-2)

#### Step 1.1: Create Import Module Structure
```bash
internal/modules/import/
├── domain/
│   ├── import_job.go              # Unified job model
│   ├── import_processor.go        # ImportProcessor interface
│   ├── import_template.go         # Template definitions
│   ├── import_events.go           # Domain events
│   └── import_errors.go           # Error types
├── application/
│   ├── import_orchestrator.go     # Main orchestration service
│   ├── import_registry.go         # Processor registry
│   └── import_event_handler.go    # Event handlers
├── infrastructure/
│   ├── repositories/
│   │   └── import_job_repository.go
│   └── processors/                # Concrete processor implementations
│       ├── owner_processor.go
│       ├── property_processor.go
│       ├── prospect_processor.go
│       └── renter_processor.go
└── interfaces/
    └── http/
        ├── import_handler.go      # HTTP handlers
        └── import_routes.go       # Route registration
```

#### Step 1.2: Implement Core Interfaces
1. Define `ImportProcessor` interface
2. Implement `ImportProcessorRegistry`
3. Create `ImportOrchestrator` service
4. Define new domain events

**Deliverables**:
- [ ] Interface definitions complete
- [ ] Registry implementation with tests
- [ ] Orchestrator skeleton with registration logic

### Phase 2: Implement Processors (Week 1, Days 3-4)

#### Step 2.1: Migrate Entity Processors
Convert existing import services to new `ImportProcessor` interface:

1. **OwnerImportProcessor**
   - Extract logic from `bulk_import_service.processOwnerImport()`
   - Implement all interface methods
   - Write unit tests

2. **PropertyImportProcessor**
   - Extract logic from `bulk_import_service.processPropertyImport()`
   - Handle owner email resolution
   - Write unit tests

3. **ProspectImportProcessor**
   - Migrate from `prospect_bulk_import_service.go`
   - Implement interface methods
   - Write unit tests

4. **RenterImportProcessor**
   - Extract logic from `bulk_import_service.processRenterImport()`
   - Implement interface methods
   - Write unit tests

**Deliverables**:
- [ ] All 4 processors implemented
- [ ] Unit tests passing (>80% coverage)
- [ ] Integration tests for each processor

### Phase 3: Event System Migration (Week 1, Day 5)

#### Step 3.1: Update Event Definitions
```go
// Old: shared.bulk_import.job_created
// New: import.job_created (with dynamic entity type)

type ImportJobCreatedEvent struct {
    EntityType string  // Dynamic instead of hard-coded JobType
    // ... rest of fields
}
```

#### Step 3.2: Implement Event Handlers
```go
// New handler uses registry lookup instead of switch
func (h *ImportEventHandler) HandleJobCreated(ctx context.Context, event ImportJobCreatedEvent) error {
    // Registry automatically routes to correct processor
    return h.orchestrator.ProcessImportJob(ctx, event.JobID)
}
```

**Deliverables**:
- [ ] New event definitions created
- [ ] Event handlers updated
- [ ] Event publishing updated
- [ ] NATS subscriptions migrated

### Phase 4: API Layer Migration (Week 2, Days 1-2)

#### Step 4.1: Update HTTP Handlers
```go
// Old endpoint: POST /api/v1/imports/jobs
// Request body had hard-coded 'type' field with enum

// New endpoint: POST /api/v1/imports/jobs
// Request body has dynamic 'entity_type' validated against registry

func (h *ImportHandler) CreateImportJob(c *gin.Context) {
    var req CreateImportJobRequest

    // Validate entity type against registry
    supportedTypes := h.orchestrator.GetSupportedTypes()
    if !contains(supportedTypes, req.EntityType) {
        return c.JSON(400, ErrorResponse{
            Message: "Unsupported entity type",
            SupportedTypes: supportedTypes,
        })
    }

    // Create job via orchestrator
    job, err := h.orchestrator.CreateImportJob(ctx, req.EntityType, ...)
    // ...
}
```

#### Step 4.2: Add Discovery Endpoint
```go
// New endpoint: GET /api/v1/imports/types
// Returns all registered entity types with templates

func (h *ImportHandler) ListImportTypes(c *gin.Context) {
    types := h.orchestrator.GetSupportedTypes()

    result := make([]EntityTypeInfo, 0, len(types))
    for _, entityType := range types {
        processor, _ := h.registry.GetProcessor(entityType)
        template := processor.GetTemplate()

        result = append(result, EntityTypeInfo{
            Type:        entityType,
            Template:    template,
            Operations:  processor.SupportedOperations(),
        })
    }

    c.JSON(200, result)
}
```

**Deliverables**:
- [ ] HTTP handlers migrated
- [ ] Routes updated
- [ ] API documentation updated
- [ ] Postman/Bruno collections updated

### Phase 5: Registration & Wiring (Week 2, Day 3)

#### Step 5.1: Update Dependency Injection
```go
// In cmd/api/main.go or dependency injection setup

func SetupImportModule(
    db *gorm.DB,
    ownerService *owner.OwnerService,
    propertyService *property.PropertyService,
    prospectService *rental.ProspectService,
    renterService *rental.RenterService,
    // ... other dependencies
) *import_module.ImportOrchestrator {

    // Create registry
    registry := import_module.NewImportProcessorRegistry()

    // Register all processors
    registry.Register(processors.NewOwnerImportProcessor(ownerService))
    registry.Register(processors.NewPropertyImportProcessor(propertyService))
    registry.Register(processors.NewProspectImportProcessor(prospectService))
    registry.Register(processors.NewRenterImportProcessor(renterService))

    // Future processors can be added here without changing any other code
    // registry.Register(processors.NewLeaseImportProcessor(leaseService))
    // registry.Register(processors.NewMaintenanceImportProcessor(maintenanceService))

    // Create orchestrator
    orchestrator := import_module.NewImportOrchestrator(
        registry,
        jobRepository,
        fileService,
        eventPublisher,
    )

    return orchestrator
}
```

**Deliverables**:
- [ ] All processors registered
- [ ] Dependency injection updated
- [ ] Application starts successfully
- [ ] All endpoints functional

### Phase 6: Testing & Validation (Week 2, Day 4)

#### Step 6.1: Integration Testing
```bash
# Test each entity type
curl -X POST /api/v1/imports/jobs \
  -F "entity_type=owners" \
  -F "file=@owners.csv"

curl -X POST /api/v1/imports/jobs \
  -F "entity_type=prospects" \
  -F "file=@prospects.csv"

# Test discovery endpoint
curl /api/v1/imports/types

# Verify event-driven processing
# Check NATS messages
# Monitor job progress
```

#### Step 6.2: Regression Testing
- [ ] All existing import tests pass
- [ ] New tests for registry functionality
- [ ] Event handling tests
- [ ] End-to-end workflow tests

**Deliverables**:
- [ ] All unit tests passing
- [ ] Integration tests passing
- [ ] Manual testing complete
- [ ] Performance benchmarks acceptable

### Phase 7: Cleanup & Documentation (Week 2, Day 5)

#### Step 7.1: Remove Old Code
```bash
# Delete old shared module files
rm internal/shared/application/bulk_import_service.go
rm internal/shared/application/bulk_import_event_handler.go
rm internal/shared/domain/bulk_import.go
rm internal/shared/domain/bulk_import_events.go
# ... etc

# Update imports across codebase
find . -name "*.go" -exec sed -i 's/maggi\/internal\/shared\/application/maggi\/internal\/modules\/import\/application/g' {} \;
```

#### Step 7.2: Update Documentation
1. Update API documentation
2. Update developer guide
3. Create "Adding New Import Types" guide
4. Update architecture diagrams

**Deliverables**:
- [ ] Old code removed
- [ ] No dead code remaining
- [ ] Documentation updated
- [ ] Migration guide created

---

## Benefits

### 1. **Architectural Benefits**

#### Proper DDD Boundaries
- Import is now a proper bounded context
- Clear separation of concerns
- Follows domain-driven design principles

#### Extensibility
```go
// Adding new entity type requires NO changes to core code
// Just implement interface and register

type LeaseImportProcessor struct {
    leaseService *lease.LeaseService
}

func (p *LeaseImportProcessor) GetEntityType() string {
    return "leases"
}

// Implement rest of interface...

// In main.go:
registry.Register(NewLeaseImportProcessor(leaseService))
// Done! No rebuild needed for existing code
```

#### Reduced Coupling
- No hard-coded switch statements
- Processors are independent
- Easy to test in isolation

### 2. **Operational Benefits**

#### Zero-Downtime Entity Addition
```go
// Add new entity type at runtime (if using plugin architecture)
// Or simply restart with new processor registered
// No code changes in core import logic
```

#### Better Observability
```go
// Event-driven architecture enables:
// - Detailed progress tracking
// - Real-time notifications
// - Audit logging
// - Performance metrics per entity type
```

#### Improved Error Handling
```go
// Processor-specific error handling
// Retry logic per entity type
// Graceful degradation
```

### 3. **Developer Experience**

#### Simplified Onboarding
```markdown
# To add new import type:
1. Implement ImportProcessor interface (1 file, ~200 lines)
2. Register in main.go (1 line)
3. Done!

# vs Old way:
1. Update BulkImportType enum
2. Add case to switch in CreateImportJob
3. Add case to switch in ValidateImportFile
4. Add case to switch in ProcessImportJob
5. Add processXImport method (~300 lines)
6. Add validateXRecords method (~100 lines)
7. Update event handler
8. Update documentation
9. Pray you didn't miss anything
```

#### Easier Testing
```go
// Test processor in isolation
func TestOwnerProcessor(t *testing.T) {
    processor := NewOwnerImportProcessor(mockOwnerService)

    record := map[string]string{
        "email": "test@example.com",
        // ...
    }

    result, err := processor.ProcessRecord(ctx, record, options)
    assert.NoError(t, err)
    assert.True(t, result.Success)
}

// No need to set up entire import infrastructure
```

### 4. **Code Quality**

#### Reduction in Code Duplication
```
Before: 4 × 300 lines = 1,200 lines of nearly identical processing logic
After:  1 × 200 lines = 200 lines of generic processing + 4 × 100 lines = 600 lines
Total reduction: 40% less code
```

#### Single Responsibility Principle
- Each processor handles ONE entity type
- Orchestrator handles workflow only
- Registry handles routing only

#### Open-Closed Principle
- Open for extension (add processors)
- Closed for modification (no core changes)

---

## Trade-offs & Risks

### Risks

#### Risk 1: Migration Complexity
**Mitigation**:
- Phased rollout with feature flags
- Parallel run old/new systems temporarily
- Comprehensive testing at each phase

#### Risk 2: Runtime Registration Issues
**Mitigation**:
- Startup validation of all registrations
- Health check endpoint for registered types
- Detailed logging of registration

#### Risk 3: Event Delivery Failures
**Mitigation**:
- NATS JetStream guarantees delivery
- Retry mechanism with exponential backoff
- Dead letter queue for failed events

### Trade-offs

#### More Initial Development Time
- **Cost**: ~5 days vs ~2 days for adding type to old system
- **Benefit**: Future additions take 1 day vs 1 day (same) but with less risk
- **ROI**: Pays off after 3-4 entity types

#### Runtime Overhead
- **Cost**: Registry lookup adds ~1-2μs per operation
- **Benefit**: Negligible compared to I/O operations (ms range)

#### Learning Curve
- **Cost**: Team needs to understand registry pattern
- **Benefit**: Industry-standard pattern, reusable knowledge

---

## Success Metrics

### Code Quality Metrics
- [ ] Code duplication reduced by >40%
- [ ] Cyclomatic complexity reduced in import flow
- [ ] Test coverage >80% for all processors
- [ ] No circular dependencies

### Performance Metrics
- [ ] Import speed within 10% of current performance
- [ ] Memory usage stable under load
- [ ] Event processing latency <100ms

### Operational Metrics
- [ ] Zero regressions in existing imports
- [ ] All 4 entity types functional
- [ ] Event-driven processing working
- [ ] Documentation complete

### Developer Experience
- [ ] New entity type added in <1 day
- [ ] No changes required to core import logic
- [ ] Clear, understandable processor interface
- [ ] Easy to debug and troubleshoot

---

## Future Enhancements

### Phase 2 Features (Post-Refactoring)

#### 1. Dynamic Processor Loading
```go
// Load processors from plugins at runtime
// Enables adding entity types without redeployment

func LoadProcessorFromPlugin(pluginPath string) (ImportProcessor, error) {
    plugin, err := plugin.Open(pluginPath)
    if err != nil {
        return nil, err
    }

    newProcessor, err := plugin.Lookup("NewImportProcessor")
    if err != nil {
        return nil, err
    }

    return newProcessor.(func() ImportProcessor)(), nil
}
```

#### 2. Advanced Validation Rules
```go
// Complex, configurable validation rules
type ValidationRule struct {
    Field      string
    Type       ValidationType  // required, format, range, custom
    Parameters map[string]interface{}
    Validator  func(value string, params map[string]interface{}) error
}
```

#### 3. Transformation Pipelines
```go
// Pre-processing transformations before import
type ImportTransformer interface {
    Transform(record map[string]string) (map[string]string, error)
}

// Example: Normalize phone numbers, dates, addresses
```

#### 4. Rollback Support
```go
// Implement undo for failed imports
type RollbackProcessor interface {
    CanRollback() bool
    Rollback(ctx context.Context, entityIDs []ID) error
}
```

#### 5. Scheduled Imports
```go
// Cron-based recurring imports
type ScheduledImport struct {
    Schedule   string  // Cron expression
    EntityType string
    FileSource string  // FTP, S3, etc.
}
```

---

## Alternative Approaches Considered

### Alternative 1: Keep in Shared Module
**Pros**: Less code movement
**Cons**: Continues to violate DDD, doesn't solve extensibility

**Decision**: Rejected - doesn't address core problems

### Alternative 2: Interface-Only Approach
**Pros**: Simpler than registry
**Cons**: Still requires code changes to add types

**Decision**: Rejected - doesn't meet flexibility requirements

### Alternative 3: gRPC-Based Import Service
**Pros**: Language-agnostic processors
**Cons**: Over-engineered for current needs

**Decision**: Rejected - unnecessary complexity for monolith

### Alternative 4: Queue-Based Processing
**Pros**: Better scalability for large files
**Cons**: Adds infrastructure dependency

**Decision**: Consider for Phase 2 if performance issues arise

---

## Questions for Review

### Architecture Questions
1. Is the `ImportProcessor` interface complete enough?
2. Should we support streaming for very large files?
3. How should we handle relationships between entities (e.g., property needs owner)?
4. Should processors be able to publish their own events?

### Implementation Questions
1. Should we implement all 4 processors in parallel or sequentially?
2. Do we need a feature flag for gradual rollout?
3. Should old endpoints remain as deprecated for a transition period?
4. What's the rollback plan if issues are discovered post-deployment?

### Operational Questions
1. How do we monitor processor health?
2. What metrics should we track per entity type?
3. How do we handle processor registration failures?
4. Should there be rate limiting per entity type?

---

## Approval Required

This proposal requires sign-off from:
- [ ] **Tech Lead**: Architecture and design review
- [ ] **Backend Team**: Implementation approach
- [ ] **DevOps**: Deployment and monitoring plan
- [ ] **Product Owner**: Feature completeness and timeline

---

## References

### Existing Documentation
- [Bulk Import Feature Guide](../features/BULK_IMPORT_FEATURE_GUIDE.md)
- [Bulk Import Integration Guide](../BULK_IMPORT_INTEGRATION_GUIDE.md)
- [Bulk Import Deployment Guide](../BULK_IMPORT_DEPLOYMENT_GUIDE.md)

### Related Patterns
- Registry Pattern: https://refactoring.guru/design-patterns/registry
- Strategy Pattern: https://refactoring.guru/design-patterns/strategy
- Event-Driven Architecture: https://martinfowler.com/articles/201701-event-driven.html

### Implementation Examples
- Current bulk import: `internal/shared/application/bulk_import_service.go`
- Prospect import: `internal/modules/rental/application/import_services/prospect_bulk_import_service.go`
- Import module: `internal/modules/import/`

---

**Next Steps**:
1. Review and discuss this proposal
2. Address questions and concerns
3. Get approval from stakeholders
4. Create implementation tickets
5. Start Phase 1 development

**Estimated Timeline**: 2 weeks for full implementation
**Risk Level**: Medium (comprehensive testing mitigates risks)
**Impact**: High (affects all import functionality)
