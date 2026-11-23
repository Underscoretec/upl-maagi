# Agency-Managed Renter Workflow Proposal (v2)

## Executive Summary

This proposal addresses critical workflow gaps in the MAAGI multi-tenant system for agency-managed renter onboarding. It introduces a **prospect-to-renter lifecycle** and clarifies the terminology confusion between "tenant" (organization/agency) and "renter" (end user). The proposal recommends leveraging gRPC for high-volume operations and NATS for workflow orchestration rather than creating numerous REST endpoints.

## Terminology Clarification

### Current Confusion
The system currently uses "tenant" for two different concepts:
- **Tenant (Organization)**: An agency/company using MAAGI (multi-tenancy context)
- **Tenant (User)**: A renter living in a property (rental context)

### Proposed Terminology
- **Tenant/TenantID**: Refers exclusively to the organization (agency) in multi-tenant context
- **Renter**: The end user who rents properties
- **Prospect**: A potential renter in the vetting process
- **RenterProfile**: Replaces "TenantProfile" for clarity

### Required Refactoring
```bash
# Current (Confusing)
/api/v1/rental/tenant-profiles → /api/v1/rental/renter-profiles
rental.tenant_profiles → rental.renter_profiles
TenantProfileService → RenterProfileService
```

## Prospect-to-Renter Lifecycle

### Complete Workflow Stages

```mermaid
graph LR
    A[Prospect] -->|Application| B[Applicant]
    B -->|Verification| C[Approved]
    C -->|Lease Signing| D[Renter]
    D -->|Lease End| E[Former Renter]
    B -->|Rejection| F[Rejected]
```

### Stage 1: Prospect Registration
**Definition**: Initial interest expression, no commitment

**Data Captured**:
- Basic contact information
- Property interests
- Desired move-in date
- Budget range

### Stage 2: Applicant (Application Submitted)
**Definition**: Formal application with documentation

**Data Required**:
- Complete personal information
- Employment verification
- Income documentation
- References
- Credit check consent

### Stage 3: Approved Applicant
**Definition**: Passed vetting, eligible for lease

**Verification Steps**:
- Background check completed
- Income verified (3x rent rule)
- References checked
- Credit score validated

### Stage 4: Active Renter
**Definition**: Lease signed and activated

**Transition Requirements**:
- Lease agreement signed
- Security deposit paid
- Move-in inspection completed

### Stage 5: Former Renter
**Definition**: Lease ended, history retained

**Data Retention**:
- Payment history
- Maintenance records
- Reference availability

## Proposed Architecture: Event-Driven with gRPC

### Why Not More REST Endpoints?

**Problems with REST-heavy approach:**
- Endpoint proliferation (already 50+ endpoints)
- Tight coupling between services
- Synchronous blocking calls
- Complex orchestration logic
- Transaction boundary issues

### Recommended Approach: gRPC + NATS Orchestration

#### 1. gRPC for High-Volume Operations

**Create RenterManagementService.proto:**
```protobuf
syntax = "proto3";

package rental.v1;

service RenterManagementService {
  // Bulk operations via streaming
  rpc BulkImportProspects(stream ProspectData) returns (BulkImportResponse);
  rpc BulkUpdateRenterStatus(stream RenterStatusUpdate) returns (BulkUpdateResponse);
  
  // Efficient queries
  rpc SearchProspects(SearchProspectsRequest) returns (stream Prospect);
  rpc GetRentersByProperty(PropertyRequest) returns (stream Renter);
  
  // Complex workflows
  rpc ProcessApplication(ApplicationRequest) returns (ApplicationResponse);
  rpc ExecuteVetting(VettingRequest) returns (stream VettingProgress);
}

message ProspectData {
  string email = 1;
  string first_name = 2;
  string last_name = 3;
  string phone_number = 4;
  repeated string interested_properties = 5;
  google.protobuf.Timestamp desired_move_date = 6;
  Money budget_range = 7;
}

message ApplicationRequest {
  string prospect_id = 1;
  PersonalInfo personal_info = 2;
  EmploymentInfo employment_info = 3;
  repeated Document documents = 4;
  repeated Reference references = 5;
  bool consent_credit_check = 6;
}

enum RenterStatus {
  PROSPECT = 0;
  APPLICANT = 1;
  APPROVED = 2;
  ACTIVE_RENTER = 3;
  FORMER_RENTER = 4;
  REJECTED = 5;
}
```

**Benefits of gRPC here:**
- **Streaming for bulk imports** - Process thousands of prospects efficiently
- **Bidirectional streaming** - Real-time progress updates during vetting
- **Type safety** - Strongly typed contracts with protobuf
- **Performance** - Binary protocol, ~10x faster than REST for bulk ops
- **Connection pooling** - Reuse connections for multiple operations

#### 2. NATS for Workflow Orchestration

**Event-Driven Workflow Pattern:**
```go
// Prospect to Renter State Machine via Events
type RenterLifecycleEvents struct {
    // Stage transitions
    ProspectCreated       // Initial registration
    ApplicationSubmitted  // Prospect → Applicant
    VettingStarted       // Background checks initiated
    VettingCompleted     // All checks complete
    ApplicationApproved  // Applicant → Approved
    ApplicationRejected  // Applicant → Rejected
    LeaseCreated        // Lease agreement generated
    LeaseSigned         // Approved → Renter
    LeaseActivated      // Renter move-in
    LeaseTerminated     // Renter → Former Renter
}
```

**NATS Workflow Implementation:**
```go
// Workflow Saga Pattern
type RenterOnboardingSaga struct {
    ProspectID   string
    TenantID     string // Organization ID
    CurrentState RenterStatus
    Steps        []WorkflowStep
}

func (s *RenterOnboardingSaga) Handle(event interface{}) error {
    switch e := event.(type) {
    case ApplicationSubmittedEvent:
        // Trigger parallel vetting processes
        s.PublishCommands([]Command{
            StartBackgroundCheck{ProspectID: e.ProspectID},
            VerifyEmployment{ProspectID: e.ProspectID},
            CheckReferences{ProspectID: e.ProspectID},
            RunCreditCheck{ProspectID: e.ProspectID},
        })
        
    case VettingCompletedEvent:
        if e.AllChecksPassed {
            s.Publish(ApplicationApprovedEvent{
                ProspectID: e.ProspectID,
                ApprovedBy: "system",
            })
        } else {
            s.Publish(ApplicationRejectedEvent{
                ProspectID: e.ProspectID,
                Reasons:    e.FailureReasons,
            })
        }
    }
    return nil
}
```

**Benefits of NATS here:**
- **Asynchronous processing** - Non-blocking vetting operations
- **Parallel execution** - Multiple checks simultaneously
- **Event sourcing** - Complete audit trail
- **Retry mechanisms** - Automatic failure handling
- **Loose coupling** - Services communicate via events

### 3. Minimal REST Endpoints (Orchestration Only)

**Keep REST for simple CRUD and UI interactions:**

```bash
# Prospect Management (Simple CRUD)
POST   /api/v1/rental/prospects          # Create prospect
GET    /api/v1/rental/prospects/{id}     # Get prospect details
PUT    /api/v1/rental/prospects/{id}     # Update prospect
DELETE /api/v1/rental/prospects/{id}     # Remove prospect

# Workflow Triggers (Initiate async processes)
POST   /api/v1/rental/prospects/{id}/apply         # Start application
POST   /api/v1/rental/applications/{id}/approve    # Approve application
POST   /api/v1/rental/applications/{id}/reject     # Reject application

# Status Queries
GET    /api/v1/rental/prospects/{id}/status        # Current lifecycle stage
GET    /api/v1/rental/applications/{id}/progress   # Vetting progress
```

## Refactored Database Schema

### Rename for Clarity
```sql
-- Rename tenant_profiles to renter_profiles
ALTER TABLE rental.tenant_profiles RENAME TO rental.renter_profiles;

-- Add prospect tracking
CREATE TABLE rental.prospects (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL, -- Organization/Agency ID
    email VARCHAR(255) NOT NULL,
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    phone_number VARCHAR(50),
    status rental.renter_status DEFAULT 'prospect',
    interested_properties UUID[],
    desired_move_date DATE,
    budget_min DECIMAL(15, 2),
    budget_max DECIMAL(15, 2),
    source VARCHAR(100), -- 'website', 'agent', 'referral'
    created_at TIMESTAMP DEFAULT NOW(),
    converted_to_renter_at TIMESTAMP,
    UNIQUE(tenant_id, email)
);

-- Vetting workflow tracking
CREATE TABLE rental.vetting_workflows (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    prospect_id UUID NOT NULL REFERENCES rental.prospects(id),
    tenant_id UUID NOT NULL,
    background_check_status VARCHAR(50),
    employment_verification_status VARCHAR(50),
    reference_check_status VARCHAR(50),
    credit_check_status VARCHAR(50),
    credit_score INTEGER,
    income_verified BOOLEAN DEFAULT FALSE,
    income_amount DECIMAL(15, 2),
    decision VARCHAR(50), -- 'approved', 'rejected', 'pending'
    decision_reasons JSONB,
    started_at TIMESTAMP DEFAULT NOW(),
    completed_at TIMESTAMP
);

-- State transition audit log
CREATE TABLE rental.renter_lifecycle_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    prospect_id UUID NOT NULL,
    tenant_id UUID NOT NULL,
    from_status rental.renter_status,
    to_status rental.renter_status,
    event_type VARCHAR(100),
    event_data JSONB,
    triggered_by UUID,
    occurred_at TIMESTAMP DEFAULT NOW()
);
```

## Implementation Priorities

### Phase 1: Terminology Refactoring (Week 1)
1. Database migration: tenant_profiles → renter_profiles
2. API endpoint renaming with backwards compatibility
3. Update domain models and services
4. Documentation updates

### Phase 2: Prospect Workflow (Week 2-3)
1. Implement prospect CRUD operations
2. Create NATS event handlers for state transitions
3. Build vetting workflow orchestration
4. Add progress tracking APIs

### Phase 3: gRPC Services (Week 4-5)
1. Define protobuf contracts
2. Implement RenterManagementService
3. Add streaming bulk operations
4. Create gRPC gateway for REST compatibility

### Phase 4: Integration & Migration (Week 6)
1. Update frontend to use new APIs
2. Migrate existing data to new schema
3. Deploy with feature flags
4. Monitor and optimize

## Architecture Decision: When to Use What

### Use REST When:
- Simple CRUD operations
- UI-driven interactions
- Public API exposure
- Request-response patterns
- Small payload sizes

### Use gRPC When:
- Bulk operations (100+ records)
- Inter-service communication
- Streaming data requirements
- High-performance needs
- Type safety critical

### Use NATS When:
- Multi-step workflows
- Asynchronous processing
- Event notifications
- Saga patterns
- Audit logging

## Example: Complete Prospect-to-Renter Flow

### 1. Prospect Registration (REST)
```bash
POST /api/v1/rental/prospects
{
  "email": "john.doe@email.com",
  "first_name": "John",
  "last_name": "Doe",
  "phone_number": "+1234567890",
  "interested_properties": ["prop_uuid_1", "prop_uuid_2"],
  "desired_move_date": "2024-02-01",
  "budget_range": {
    "min": 1000,
    "max": 1500,
    "currency": "USD"
  }
}
```

### 2. Application Submission (REST triggers NATS)
```bash
POST /api/v1/rental/prospects/{id}/apply
{
  "employment_info": {...},
  "references": [...],
  "documents": [...],
  "consent_credit_check": true
}
```
**Triggers NATS Events:**
- `rental.application.submitted`
- `rental.vetting.started`
- `rental.background_check.requested`
- `rental.employment_verification.requested`

### 3. Vetting Process (NATS Orchestration)
```go
// Parallel async processing via NATS
backgroundCheckService.Subscribe("rental.background_check.requested")
employmentService.Subscribe("rental.employment_verification.requested")
creditCheckService.Subscribe("rental.credit_check.requested")

// Each service publishes completion events
publish("rental.background_check.completed", result)
publish("rental.employment_verification.completed", result)
publish("rental.credit_check.completed", result)

// Saga coordinator aggregates results
if allChecksPass {
    publish("rental.application.approved", decision)
} else {
    publish("rental.application.rejected", reasons)
}
```

### 4. Bulk Import (gRPC Streaming)
```go
// Agency imports 1000 prospects via CSV
stream, _ := grpcClient.BulkImportProspects(ctx)
for _, prospect := range csvRecords {
    stream.Send(&ProspectData{
        Email:     prospect.Email,
        FirstName: prospect.FirstName,
        // ...
    })
}
response, _ := stream.CloseAndRecv()
// Returns: 985 successful, 15 failed with reasons
```

### 5. Progress Monitoring (REST + WebSocket)
```bash
GET /api/v1/rental/applications/{id}/progress
```
```json
{
  "prospect_id": "uuid",
  "current_status": "applicant",
  "vetting_progress": {
    "background_check": "completed",
    "employment_verification": "in_progress",
    "reference_check": "completed",
    "credit_check": "pending"
  },
  "completion_percentage": 50,
  "estimated_completion": "2024-01-15T14:00:00Z"
}
```

## Security Considerations

### Multi-Tenant Isolation
```go
// Always filter by tenant_id (organization)
func (s *RenterService) GetProspects(ctx context.Context) ([]*Prospect, error) {
    tenantID := ctx.Value("tenant_id").(string)
    return s.repo.FindByTenantID(tenantID)
}
```

### Role-Based Access
- **Agency Admin**: Full prospect/renter management
- **Property Manager**: View/manage assigned properties only
- **Leasing Agent**: Create prospects, view applications
- **Renter**: View own profile only

### Data Privacy
- PII encryption at rest
- Audit logging for all status changes
- GDPR compliance for data retention
- Consent tracking for credit checks

## Performance Optimizations

### Database Indexes
```sql
CREATE INDEX idx_prospects_tenant_status ON rental.prospects(tenant_id, status);
CREATE INDEX idx_prospects_email ON rental.prospects(email);
CREATE INDEX idx_vetting_prospect ON rental.vetting_workflows(prospect_id);
CREATE INDEX idx_lifecycle_events_prospect ON rental.renter_lifecycle_events(prospect_id, occurred_at DESC);
```

### Caching Strategy
- Cache renter profiles (TTL: 5 minutes)
- Cache vetting results (TTL: 1 hour)
- Invalidate on status changes

### Batch Processing
- Process vetting checks in parallel
- Bulk import via gRPC streaming
- Batch NATS event publishing

## Success Metrics

### Efficiency Improvements
- **API Calls**: Reduce from 5+ to 1-2 per prospect
- **Onboarding Time**: 70% reduction (from 30 min to 9 min)
- **Bulk Import**: 1000 records in < 30 seconds
- **Vetting Time**: Parallel processing reduces from 48h to 4h

### System Performance
- **gRPC Throughput**: 10,000 prospects/minute
- **NATS Event Processing**: < 100ms latency
- **REST Response Time**: < 200ms p95
- **Database Query Time**: < 50ms p99

## Handling Existing Renters

### Current State Analysis

**Existing Data Structure:**
- `rental.tenant_profiles` table contains active renter data
- No prospect tracking or lifecycle history
- Missing vetting workflow records
- No bulk operation capabilities

### Migration Strategy for Existing Renters

#### 1. Single Existing Renter Management

**Import Existing Renter into New System:**
```bash
POST /api/v1/rental/existing-renters/import
```

**Request:**
```json
{
  "tenant_profile_id": "existing_uuid",
  "prospect_data": {
    "source": "legacy_system",
    "original_application_date": "2023-06-15",
    "skip_vetting": true,
    "auto_approve": true
  },
  "lifecycle_reconstruction": {
    "prospect_date": "2023-05-01",
    "application_date": "2023-05-15",
    "approval_date": "2023-06-01",
    "lease_start_date": "2023-06-15"
  },
  "backfill_events": true
}
```

**Implementation Logic:**
```go
func (s *RenterService) ImportExistingRenter(ctx context.Context, req ImportExistingRenterRequest) error {
    tx := s.db.Begin()
    
    // 1. Get existing tenant profile
    existingProfile, err := s.renterRepo.GetByID(ctx, req.TenantProfileID)
    if err != nil {
        return err
    }
    
    // 2. Create prospect record (backdated)
    prospect := &Prospect{
        ID:           domain.NewID(),
        TenantID:     existingProfile.TenantID,
        Email:        existingProfile.User.Email,
        FirstName:    existingProfile.User.FirstName,
        LastName:     existingProfile.User.LastName,
        Status:       ProspectStatusRenter, // Skip to final status
        Source:       req.ProspectData.Source,
        CreatedAt:    req.LifecycleReconstruction.ProspectDate,
        ConvertedAt:  &req.LifecycleReconstruction.LeaseStartDate,
    }
    
    // 3. Create vetting workflow (approved state)
    vetting := &VettingWorkflow{
        ProspectID: prospect.ID,
        TenantID:   existingProfile.TenantID,
        BackgroundCheckStatus: "approved",
        EmploymentVerificationStatus: "approved",
        ReferenceCheckStatus: "approved",
        CreditCheckStatus: "approved",
        Decision: "approved",
        DecisionReasons: map[string]interface{}{
            "source": "legacy_import",
            "note": "Existing active renter",
        },
        StartedAt:   req.LifecycleReconstruction.ApplicationDate,
        CompletedAt: &req.LifecycleReconstruction.ApprovalDate,
    }
    
    // 4. Backfill lifecycle events if requested
    if req.BackfillEvents {
        events := []RenterLifecycleEvent{
            {
                ProspectID:   prospect.ID,
                TenantID:     existingProfile.TenantID,
                FromStatus:   nil,
                ToStatus:     ProspectStatusProspect,
                EventType:    "prospect_created",
                OccurredAt:   req.LifecycleReconstruction.ProspectDate,
            },
            {
                ProspectID:   prospect.ID,
                TenantID:     existingProfile.TenantID,
                FromStatus:   ProspectStatusProspect,
                ToStatus:     ProspectStatusApplicant,
                EventType:    "application_submitted",
                OccurredAt:   req.LifecycleReconstruction.ApplicationDate,
            },
            {
                ProspectID:   prospect.ID,
                TenantID:     existingProfile.TenantID,
                FromStatus:   ProspectStatusApplicant,
                ToStatus:     ProspectStatusApproved,
                EventType:    "application_approved",
                OccurredAt:   req.LifecycleReconstruction.ApprovalDate,
            },
            {
                ProspectID:   prospect.ID,
                TenantID:     existingProfile.TenantID,
                FromStatus:   ProspectStatusApproved,
                ToStatus:     ProspectStatusRenter,
                EventType:    "lease_activated",
                OccurredAt:   req.LifecycleReconstruction.LeaseStartDate,
            },
        }
        
        for _, event := range events {
            if err := s.eventRepo.Create(ctx, tx, &event); err != nil {
                tx.Rollback()
                return err
            }
        }
    }
    
    // 5. Link prospect to existing renter profile
    existingProfile.ProspectID = &prospect.ID
    if err := s.renterRepo.Update(ctx, tx, existingProfile); err != nil {
        tx.Rollback()
        return err
    }
    
    tx.Commit()
    
    // 6. Publish import completed event
    s.eventBus.Publish("rental.existing_renter.imported", ExistingRenterImportedEvent{
        ProspectID: prospect.ID,
        RenterProfileID: existingProfile.ID,
        TenantID: existingProfile.TenantID,
    })
    
    return nil
}
```

#### 2. Bulk Import of Existing Renters

**Using gRPC Streaming for Performance:**

**gRPC Service Definition:**
```protobuf
service RenterManagementService {
  rpc BulkImportExistingRenters(stream ExistingRenterImportData) returns (BulkImportResponse);
}

message ExistingRenterImportData {
  string tenant_profile_id = 1;
  string email = 2;
  string lease_start_date = 3;
  string source = 4;
  bool skip_vetting = 5;
  repeated string property_ids = 6;
  ExistingRenterMetadata metadata = 7;
}

message ExistingRenterMetadata {
  google.protobuf.Timestamp original_application_date = 1;
  string previous_system_id = 2;
  bool has_payment_history = 3;
  bool has_maintenance_history = 4;
}

message BulkImportResponse {
  int32 total_processed = 1;
  int32 successful_imports = 2;
  int32 failed_imports = 3;
  repeated ImportError errors = 4;
  google.protobuf.Duration processing_time = 5;
}
```

**Implementation:**
```go
func (s *RenterManagementServer) BulkImportExistingRenters(stream rental.RenterManagementService_BulkImportExistingRentersServer) error {
    ctx := stream.Context()
    tenantID := getTenantIDFromContext(ctx)
    
    var (
        totalProcessed    int32
        successfulImports int32
        failedImports     int32
        errors           []ImportError
        startTime        = time.Now()
    )
    
    // Process in batches for performance
    batch := make([]*ExistingRenterImportData, 0, 50)
    
    for {
        req, err := stream.Recv()
        if err == io.EOF {
            // Process final batch
            if len(batch) > 0 {
                results := s.processBatch(ctx, tenantID, batch)
                successfulImports += results.Successful
                failedImports += results.Failed
                errors = append(errors, results.Errors...)
                totalProcessed += int32(len(batch))
            }
            break
        }
        if err != nil {
            return err
        }
        
        batch = append(batch, req)
        totalProcessed++
        
        // Process batch when full
        if len(batch) >= 50 {
            results := s.processBatch(ctx, tenantID, batch)
            successfulImports += results.Successful
            failedImports += results.Failed
            errors = append(errors, results.Errors...)
            batch = batch[:0] // Reset batch
        }
    }
    
    processingTime := time.Since(startTime)
    
    return stream.SendAndClose(&BulkImportResponse{
        TotalProcessed:    totalProcessed,
        SuccessfulImports: successfulImports,
        FailedImports:     failedImports,
        Errors:           errors,
        ProcessingTime:   durationpb.New(processingTime),
    })
}

func (s *RenterManagementServer) processBatch(ctx context.Context, tenantID string, batch []*ExistingRenterImportData) BatchResult {
    var result BatchResult
    
    // Process batch in parallel goroutines
    const maxWorkers = 10
    jobs := make(chan *ExistingRenterImportData, len(batch))
    results := make(chan ImportResult, len(batch))
    
    // Start workers
    for w := 0; w < maxWorkers; w++ {
        go func() {
            for data := range jobs {
                err := s.importSingleExistingRenter(ctx, tenantID, data)
                if err != nil {
                    results <- ImportResult{
                        Success: false,
                        Error: &ImportError{
                            TenantProfileId: data.TenantProfileId,
                            Email:          data.Email,
                            Error:          err.Error(),
                        },
                    }
                } else {
                    results <- ImportResult{Success: true}
                }
            }
        }()
    }
    
    // Send jobs
    for _, data := range batch {
        jobs <- data
    }
    close(jobs)
    
    // Collect results
    for i := 0; i < len(batch); i++ {
        res := <-results
        if res.Success {
            result.Successful++
        } else {
            result.Failed++
            result.Errors = append(result.Errors, *res.Error)
        }
    }
    
    return result
}
```

#### 3. CSV Upload for Existing Renters

**REST Endpoint for File Upload:**
```bash
POST /api/v1/rental/existing-renters/bulk-import-csv
Content-Type: multipart/form-data
```

**CSV Format:**
```csv
email,first_name,last_name,phone_number,current_property_id,lease_start_date,monthly_rent,source
john.doe@email.com,John,Doe,+1234567890,prop_uuid_1,2023-06-15,1500,legacy_system
jane.smith@email.com,Jane,Smith,+0987654321,prop_uuid_2,2023-07-01,1800,previous_management
```

**Implementation:**
```go
func (h *RenterHandler) BulkImportExistingRentersCSV(c *gin.Context) {
    tenantID := getTenantID(c)
    
    // Parse uploaded file
    file, header, err := c.Request.FormFile("csv_file")
    if err != nil {
        c.JSON(400, gin.H{"error": "Invalid file upload"})
        return
    }
    defer file.Close()
    
    // Validate file size (max 10MB)
    if header.Size > 10*1024*1024 {
        c.JSON(400, gin.H{"error": "File too large, max 10MB allowed"})
        return
    }
    
    // Parse CSV
    csvReader := csv.NewReader(file)
    records, err := csvReader.ReadAll()
    if err != nil {
        c.JSON(400, gin.H{"error": "Invalid CSV format"})
        return
    }
    
    // Validate headers
    if len(records) == 0 || !validateCSVHeaders(records[0]) {
        c.JSON(400, gin.H{"error": "Invalid CSV headers"})
        return
    }
    
    // Start async processing job
    jobID := domain.NewID()
    go func() {
        h.processCSVImport(context.Background(), jobID, tenantID, records[1:]) // Skip header
    }()
    
    c.JSON(202, gin.H{
        "job_id": jobID,
        "status": "processing",
        "total_records": len(records) - 1,
        "message": "Import started, check status endpoint for progress"
    })
}

func (h *RenterHandler) processCSVImport(ctx context.Context, jobID, tenantID string, records [][]string) {
    // Create import job record
    job := &BulkImportJob{
        ID:             jobID,
        TenantID:       tenantID,
        TotalRecords:   len(records),
        Status:         "processing",
        StartedAt:      time.Now(),
    }
    h.importJobRepo.Create(ctx, job)
    
    // Use gRPC streaming for actual processing
    stream, err := h.grpcClient.BulkImportExistingRenters(ctx)
    if err != nil {
        h.updateJobStatus(ctx, jobID, "failed", 0, len(records))
        return
    }
    
    // Send records via stream
    for i, record := range records {
        if len(record) < 8 {
            continue // Skip invalid records
        }
        
        err := stream.Send(&ExistingRenterImportData{
            Email:          record[0],
            FirstName:      record[1],
            LastName:       record[2],
            PhoneNumber:    record[3],
            PropertyId:     record[4],
            LeaseStartDate: record[5],
            MonthlyRent:    record[6],
            Source:         record[7],
        })
        
        if err != nil {
            log.Errorf("Failed to send record %d: %v", i, err)
            continue
        }
        
        // Update progress every 100 records
        if (i+1)%100 == 0 {
            h.updateJobProgress(ctx, jobID, i+1)
        }
    }
    
    // Get results
    response, err := stream.CloseAndRecv()
    if err != nil {
        h.updateJobStatus(ctx, jobID, "failed", 0, len(records))
        return
    }
    
    // Update final status
    h.updateJobStatus(ctx, jobID, "completed", 
        int(response.SuccessfulImports), 
        int(response.FailedImports))
    
    // Store error details
    if len(response.Errors) > 0 {
        h.storeImportErrors(ctx, jobID, response.Errors)
    }
}
```

#### 4. Progress Tracking for Bulk Operations

**Check Import Job Status:**
```bash
GET /api/v1/rental/bulk-import-jobs/{job_id}
```

**Response:**
```json
{
  "job_id": "uuid",
  "status": "processing",
  "progress": {
    "total_records": 1000,
    "processed_records": 750,
    "successful_records": 720,
    "failed_records": 30,
    "completion_percentage": 75
  },
  "started_at": "2024-01-15T10:00:00Z",
  "estimated_completion": "2024-01-15T10:08:30Z",
  "errors_summary": {
    "duplicate_email": 15,
    "invalid_property_id": 10,
    "missing_required_field": 5
  }
}
```

#### 5. Data Reconciliation and Validation

**Post-Import Validation:**
```bash
POST /api/v1/rental/existing-renters/validate-import
```

**Request:**
```json
{
  "job_id": "import_job_uuid",
  "validation_rules": {
    "check_duplicate_emails": true,
    "validate_property_assignments": true,
    "verify_lease_dates": true,
    "check_payment_histories": true
  }
}
```

**Validation Logic:**
```go
func (s *RenterService) ValidateImport(ctx context.Context, jobID string, rules ValidationRules) (*ValidationReport, error) {
    report := &ValidationReport{
        JobID: jobID,
        TenantID: getTenantID(ctx),
        StartedAt: time.Now(),
    }
    
    // Get all renters from import job
    renters, err := s.getRentersByImportJob(ctx, jobID)
    if err != nil {
        return nil, err
    }
    
    if rules.CheckDuplicateEmails {
        duplicates := s.findDuplicateEmails(ctx, renters)
        report.DuplicateEmails = duplicates
        report.IssueCount += len(duplicates)
    }
    
    if rules.ValidatePropertyAssignments {
        orphaned := s.findOrphanedPropertyAssignments(ctx, renters)
        report.OrphanedProperties = orphaned
        report.IssueCount += len(orphaned)
    }
    
    if rules.VerifyLeaseDates {
        invalidDates := s.findInvalidLeaseDates(ctx, renters)
        report.InvalidLeaseDates = invalidDates
        report.IssueCount += len(invalidDates)
    }
    
    if rules.CheckPaymentHistories {
        missingPayments := s.findMissingPaymentHistories(ctx, renters)
        report.MissingPaymentHistories = missingPayments
        report.IssueCount += len(missingPayments)
    }
    
    report.CompletedAt = time.Now()
    report.Status = "completed"
    
    // Store validation report
    if err := s.validationRepo.Store(ctx, report); err != nil {
        return nil, err
    }
    
    return report, nil
}
```

## Complete API Reference

### New REST Endpoints

#### Prospect Management
```bash
# Core CRUD Operations
POST   /api/v1/rental/prospects                    # Create new prospect
GET    /api/v1/rental/prospects/{id}               # Get prospect details
PUT    /api/v1/rental/prospects/{id}               # Update prospect information
DELETE /api/v1/rental/prospects/{id}               # Delete prospect
GET    /api/v1/rental/prospects                    # List prospects with filtering

# Workflow Operations
POST   /api/v1/rental/prospects/{id}/apply         # Submit application (prospect → applicant)
POST   /api/v1/rental/prospects/{id}/approve       # Approve application (applicant → approved)
POST   /api/v1/rental/prospects/{id}/reject        # Reject application (applicant → rejected)
POST   /api/v1/rental/prospects/{id}/convert       # Convert to renter (approved → renter)

# Status and Progress
GET    /api/v1/rental/prospects/{id}/status        # Get current lifecycle stage
GET    /api/v1/rental/prospects/{id}/vetting       # Get vetting progress
GET    /api/v1/rental/prospects/{id}/history       # Get lifecycle event history
```

#### Existing Renter Management
```bash
# Single Import
POST   /api/v1/rental/existing-renters/import      # Import single existing renter

# Bulk Operations
POST   /api/v1/rental/existing-renters/bulk-import-csv  # CSV file upload
GET    /api/v1/rental/bulk-import-jobs/{job_id}         # Check import job status
GET    /api/v1/rental/bulk-import-jobs                  # List import jobs

# Validation and Reconciliation
POST   /api/v1/rental/existing-renters/validate-import # Validate imported data
GET    /api/v1/rental/validation-reports/{report_id}   # Get validation report
```

### Renamed/Refactored Endpoints

#### Current → New Endpoint Mapping
```bash
# Renter Profiles (renamed from tenant-profiles)
/api/v1/rental/tenant-profiles → /api/v1/rental/renter-profiles
/api/v1/rental/tenant-profiles/{id} → /api/v1/rental/renter-profiles/{id}
/api/v1/rental/tenant-profiles/{id}/verify → /api/v1/rental/renter-profiles/{id}/verify
/api/v1/rental/tenant-profiles/by-user/{user_id} → /api/v1/rental/renter-profiles/by-user/{user_id}
/api/v1/rental/tenant-profiles/pending-verification → /api/v1/rental/renter-profiles/pending-verification

# Enhanced Lease Management (existing endpoints extended)
POST   /api/v1/rental/leases                      # Enhanced with prospect linking
GET    /api/v1/rental/leases/{id}/renter          # Get associated renter info
POST   /api/v1/rental/leases/{id}/convert-prospect # Convert approved prospect to lease
```

### New gRPC Services

#### RenterManagementService
```protobuf
syntax = "proto3";

package rental.v1;

service RenterManagementService {
  // Bulk prospect operations
  rpc BulkImportProspects(stream ProspectData) returns (BulkImportResponse);
  rpc BulkUpdateProspectStatus(stream ProspectStatusUpdate) returns (BulkUpdateResponse);
  
  // Existing renter import
  rpc BulkImportExistingRenters(stream ExistingRenterImportData) returns (BulkImportResponse);
  
  // Search and query operations
  rpc SearchProspects(SearchProspectsRequest) returns (stream Prospect);
  rpc GetProspectsByStatus(ProspectStatusRequest) returns (stream Prospect);
  rpc GetRentersByProperty(PropertyRequest) returns (stream Renter);
  
  // Vetting workflow
  rpc ProcessVetting(VettingRequest) returns (stream VettingProgress);
  rpc GetVettingStatus(VettingStatusRequest) returns (VettingStatus);
  
  // Analytics and reporting
  rpc GetConversionMetrics(MetricsRequest) returns (ConversionMetrics);
  rpc GenerateRenterReport(ReportRequest) returns (stream ReportData);
}

// Core data structures
message ProspectData {
  string tenant_id = 1;        // Organization ID
  string email = 2;
  string first_name = 3;
  string last_name = 4;
  string phone_number = 5;
  repeated string interested_properties = 6;
  google.protobuf.Timestamp desired_move_date = 7;
  Money budget_range_min = 8;
  Money budget_range_max = 9;
  string source = 10;          // 'website', 'agent', 'referral'
}

message ExistingRenterImportData {
  string tenant_id = 1;        // Organization ID
  string email = 2;
  string first_name = 3;
  string last_name = 4;
  string phone_number = 5;
  string current_property_id = 6;
  string lease_start_date = 7;
  Money monthly_rent = 8;
  string source = 9;
  ExistingRenterMetadata metadata = 10;
}

message VettingRequest {
  string prospect_id = 1;
  VettingConfiguration config = 2;
}

message VettingConfiguration {
  bool run_background_check = 1;
  bool verify_employment = 2;
  bool check_references = 3;
  bool run_credit_check = 4;
  int32 minimum_credit_score = 5;
  double income_to_rent_ratio = 6;    // Default 3.0
}

message VettingProgress {
  string prospect_id = 1;
  VettingStage current_stage = 2;
  map<string, VettingStepResult> step_results = 3;
  int32 completion_percentage = 4;
  google.protobuf.Timestamp estimated_completion = 5;
}

enum VettingStage {
  VETTING_INITIATED = 0;
  BACKGROUND_CHECK_IN_PROGRESS = 1;
  EMPLOYMENT_VERIFICATION_IN_PROGRESS = 2;
  REFERENCE_CHECK_IN_PROGRESS = 3;
  CREDIT_CHECK_IN_PROGRESS = 4;
  VETTING_COMPLETED = 5;
}

message VettingStepResult {
  string step_name = 1;
  bool passed = 2;
  string result_data = 3;
  google.protobuf.Timestamp completed_at = 4;
  string failure_reason = 5;
}
```

### Enhanced NATS Events

#### New Event Types
```go
// Prospect lifecycle events
const (
    EventProspectCreated           = "rental.prospect.created"
    EventApplicationSubmitted      = "rental.application.submitted"
    EventVettingStarted           = "rental.vetting.started"
    EventVettingStepCompleted     = "rental.vetting.step.completed"
    EventVettingCompleted         = "rental.vetting.completed"
    EventApplicationApproved      = "rental.application.approved"
    EventApplicationRejected      = "rental.application.rejected"
    EventProspectConvertedToRenter = "rental.prospect.converted"
    
    // Existing renter import events
    EventExistingRenterImported    = "rental.existing_renter.imported"
    EventBulkImportStarted         = "rental.bulk_import.started"
    EventBulkImportCompleted       = "rental.bulk_import.completed"
    EventBulkImportFailed          = "rental.bulk_import.failed"
    
    // Validation events
    EventValidationStarted         = "rental.validation.started"
    EventValidationCompleted       = "rental.validation.completed"
    EventDataInconsistencyFound    = "rental.validation.inconsistency"
)

// Event payload structures
type ProspectCreatedEvent struct {
    ProspectID     string                 `json:"prospect_id"`
    TenantID       string                 `json:"tenant_id"`
    Email          string                 `json:"email"`
    Source         string                 `json:"source"`
    CreatedBy      string                 `json:"created_by"`
    Timestamp      time.Time              `json:"timestamp"`
    Metadata       map[string]interface{} `json:"metadata"`
}

type VettingCompletedEvent struct {
    ProspectID      string                 `json:"prospect_id"`
    TenantID        string                 `json:"tenant_id"`
    VettingResults  map[string]interface{} `json:"vetting_results"`
    Decision        string                 `json:"decision"` // 'approved', 'rejected'
    DecisionReasons []string               `json:"decision_reasons"`
    ProcessingTime  time.Duration          `json:"processing_time"`
    Timestamp       time.Time              `json:"timestamp"`
}

type BulkImportCompletedEvent struct {
    JobID              string    `json:"job_id"`
    TenantID           string    `json:"tenant_id"`
    TotalRecords       int       `json:"total_records"`
    SuccessfulImports  int       `json:"successful_imports"`
    FailedImports      int       `json:"failed_imports"`
    ProcessingTime     time.Duration `json:"processing_time"`
    Timestamp          time.Time `json:"timestamp"`
}
```

## Migration Path

### Phase 1: Database Schema Migration (Week 1)
```sql
-- 1. Rename main table
ALTER TABLE rental.tenant_profiles RENAME TO rental.renter_profiles;

-- 2. Update column references
ALTER TABLE rental.leases RENAME COLUMN tenant_profile_id TO renter_profile_id;

-- 3. Create new prospect tables
CREATE TABLE rental.prospects (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    email VARCHAR(255) NOT NULL,
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    phone_number VARCHAR(50),
    status rental.prospect_status DEFAULT 'prospect',
    interested_properties UUID[],
    desired_move_date DATE,
    budget_min DECIMAL(15, 2),
    budget_max DECIMAL(15, 2),
    source VARCHAR(100),
    created_at TIMESTAMP DEFAULT NOW(),
    converted_to_renter_at TIMESTAMP,
    renter_profile_id UUID REFERENCES rental.renter_profiles(id),
    UNIQUE(tenant_id, email)
);

-- 4. Create vetting workflow tables
CREATE TABLE rental.vetting_workflows (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    prospect_id UUID NOT NULL REFERENCES rental.prospects(id),
    tenant_id UUID NOT NULL,
    background_check_status VARCHAR(50) DEFAULT 'pending',
    employment_verification_status VARCHAR(50) DEFAULT 'pending',
    reference_check_status VARCHAR(50) DEFAULT 'pending',
    credit_check_status VARCHAR(50) DEFAULT 'pending',
    credit_score INTEGER,
    income_verified BOOLEAN DEFAULT FALSE,
    income_amount DECIMAL(15, 2),
    decision VARCHAR(50),
    decision_reasons JSONB,
    started_at TIMESTAMP DEFAULT NOW(),
    completed_at TIMESTAMP
);

-- 5. Create import job tracking
CREATE TABLE rental.bulk_import_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    job_type VARCHAR(50) NOT NULL, -- 'prospect_import', 'existing_renter_import'
    total_records INTEGER NOT NULL,
    processed_records INTEGER DEFAULT 0,
    successful_records INTEGER DEFAULT 0,
    failed_records INTEGER DEFAULT 0,
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    error_log JSONB,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    started_at TIMESTAMP,
    completed_at TIMESTAMP
);

-- 6. Create lifecycle events table
CREATE TABLE rental.prospect_lifecycle_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    prospect_id UUID NOT NULL,
    tenant_id UUID NOT NULL,
    from_status VARCHAR(50),
    to_status VARCHAR(50),
    event_type VARCHAR(100),
    event_data JSONB,
    triggered_by UUID,
    occurred_at TIMESTAMP DEFAULT NOW()
);

-- 7. Add indexes for performance
CREATE INDEX idx_prospects_tenant_status ON rental.prospects(tenant_id, status);
CREATE INDEX idx_prospects_email ON rental.prospects(email);
CREATE INDEX idx_vetting_prospect ON rental.vetting_workflows(prospect_id);
CREATE INDEX idx_lifecycle_events_prospect ON rental.prospect_lifecycle_events(prospect_id, occurred_at DESC);
CREATE INDEX idx_import_jobs_tenant ON rental.bulk_import_jobs(tenant_id, created_at DESC);

-- 8. Create prospect status enum
CREATE TYPE rental.prospect_status AS ENUM ('prospect', 'applicant', 'approved', 'renter', 'former_renter', 'rejected');
```

### Phase 2: Service Layer Updates (Week 2)
```go
// 1. Rename services and repositories
type RenterProfileService struct { // Renamed from TenantProfileService
    renterRepo     *RenterProfileRepository
    prospectRepo   *ProspectRepository
    vettingRepo    *VettingWorkflowRepository
    eventBus       *EventBus
}

// 2. Add prospect management methods
func (s *RenterProfileService) CreateProspect(ctx context.Context, req CreateProspectRequest) (*Prospect, error)
func (s *RenterProfileService) SubmitApplication(ctx context.Context, prospectID string, req ApplicationRequest) error
func (s *RenterProfileService) ProcessVetting(ctx context.Context, prospectID string, config VettingConfiguration) error
func (s *RenterProfileService) ApproveProspect(ctx context.Context, prospectID string, approvedBy string) error
func (s *RenterProfileService) ConvertToRenter(ctx context.Context, prospectID string) (*RenterProfile, error)

// 3. Add bulk import capabilities
func (s *RenterProfileService) ImportExistingRenter(ctx context.Context, req ImportExistingRenterRequest) error
func (s *RenterProfileService) BulkImportFromCSV(ctx context.Context, csvData [][]string) (*BulkImportJob, error)
```

### Phase 3: API Layer Migration (Week 3)
```go
// 1. Update existing handlers
func (h *RenterHandler) CreateRenterProfile(c *gin.Context) // Renamed method
func (h *RenterHandler) GetRenterProfile(c *gin.Context)   // Renamed method
func (h *RenterHandler) UpdateRenterProfile(c *gin.Context) // Renamed method

// 2. Add new prospect handlers
func (h *ProspectHandler) CreateProspect(c *gin.Context)
func (h *ProspectHandler) SubmitApplication(c *gin.Context)
func (h *ProspectHandler) ApproveProspect(c *gin.Context)
func (h *ProspectHandler) GetVettingStatus(c *gin.Context)

// 3. Add bulk import handlers
func (h *BulkImportHandler) ImportExistingRentersCSV(c *gin.Context)
func (h *BulkImportHandler) GetImportJobStatus(c *gin.Context)
func (h *BulkImportHandler) ValidateImportResults(c *gin.Context)

// 4. Update route registration
func RegisterRentalRoutes(r *gin.RouterGroup, handlers *RentalHandlers) {
    // Prospect management routes
    prospects := r.Group("/prospects")
    prospects.POST("", handlers.Prospect.CreateProspect)
    prospects.GET("/:id", handlers.Prospect.GetProspect)
    prospects.PUT("/:id", handlers.Prospect.UpdateProspect)
    prospects.DELETE("/:id", handlers.Prospect.DeleteProspect)
    prospects.POST("/:id/apply", handlers.Prospect.SubmitApplication)
    prospects.POST("/:id/approve", handlers.Prospect.ApproveProspect)
    prospects.POST("/:id/reject", handlers.Prospect.RejectProspect)
    prospects.GET("/:id/status", handlers.Prospect.GetProspectStatus)
    prospects.GET("/:id/vetting", handlers.Prospect.GetVettingStatus)
    
    // Renamed renter profile routes
    renterProfiles := r.Group("/renter-profiles")
    renterProfiles.POST("", handlers.Renter.CreateRenterProfile)
    renterProfiles.GET("/:id", handlers.Renter.GetRenterProfile)
    renterProfiles.PUT("/:id", handlers.Renter.UpdateRenterProfile)
    renterProfiles.POST("/:id/verify", handlers.Renter.VerifyRenterProfile)
    
    // Bulk import routes
    bulkImport := r.Group("/bulk-import")
    bulkImport.POST("/existing-renters/csv", handlers.BulkImport.ImportExistingRentersCSV)
    bulkImport.GET("/jobs/:job_id", handlers.BulkImport.GetImportJobStatus)
    bulkImport.POST("/validate/:job_id", handlers.BulkImport.ValidateImportResults)
}
```

## Inter-Module Communication Patterns

### Module Interaction Architecture

The renter module operates as a **domain orchestrator** that coordinates between core platform modules while maintaining loose coupling through event-driven patterns.

#### Core Module Dependencies

```mermaid
graph TD
    A[Renter Module] --> B[User Management Module]
    A --> C[Property Module]
    A --> D[Payment Module]
    A --> E[Notification Module]
    
    B --> F[Auth Service]
    B --> G[Role Service]
    
    C --> H[Property Service]
    C --> I[Listing Service]
    
    D --> J[Invoice Service]
    D --> K[Payment Service]
    
    E --> L[Email Service]
    E --> M[SMS Service]
```

### 1. Renter ↔ User Management Module

#### Data Flow Pattern
The renter module interacts with user management through a **hybrid synchronous/asynchronous pattern**:

**Synchronous Operations (gRPC):**
- User creation and authentication
- Role assignment and permission checking
- Profile updates requiring immediate validation

**Asynchronous Operations (NATS):**
- User status change notifications
- Audit logging and compliance tracking
- Analytics and reporting data sync

#### Implementation Details

**User Creation Flow:**
```go
type RenterUserCreationFlow struct {
    renterService    *RenterService
    userService      *UserManagementServiceClient  // gRPC client
    authService      *AuthServiceClient            // gRPC client
    eventBus         *NATSEventBus
}

func (f *RenterUserCreationFlow) CreateRenterWithActivationCode(ctx context.Context, req CreateRenterRequest) (*RenterWithActivationCode, error) {
    // 1. Create user account via gRPC (immediate)
    userReq := &user.CreateUserRequest{
        Email:             req.Email,
        FirstName:         req.FirstName,
        LastName:          req.LastName,
        PreferredLanguage: req.PreferredLanguage,
        TenantId:          req.TenantID,
        SkipPasswordSetup: true,  // Key: No password created
        CreatedBy:         req.CreatedBy,
        DepartmentId:      req.DepartmentID,
    }
    
    userResp, err := f.userService.CreateUser(ctx, userReq)
    if err != nil {
        return nil, fmt.Errorf("failed to create user: %w", err)
    }
    
    // 2. Assign renter role via gRPC (immediate)
    roleReq := &user.AssignRoleRequest{
        UserId:       userResp.User.Id,
        RoleId:       getRenterRoleID(ctx, req.TenantID),
        SetAsPrimary: true,
        AssignedBy:   req.CreatedBy,
    }
    
    if err := f.userService.AssignRole(ctx, roleReq); err != nil {
        // Rollback user creation
        f.userService.DeleteUser(ctx, &user.DeleteUserRequest{UserId: userResp.User.Id})
        return nil, fmt.Errorf("failed to assign renter role: %w", err)
    }
    
    // 3. Create renter profile (local)
    renterProfile := &RenterProfile{
        ID:           domain.NewID(),
        UserID:       userResp.User.Id,
        TenantID:     req.TenantID,
        ProspectID:   req.ProspectID,
        Status:       RenterStatusActive,
        CreatedAt:    time.Now(),
    }
    
    if err := f.renterService.renterRepo.Create(ctx, renterProfile); err != nil {
        // Rollback user and role
        f.userService.DeleteUser(ctx, &user.DeleteUserRequest{UserId: userResp.User.Id})
        return nil, fmt.Errorf("failed to create renter profile: %w", err)
    }
    
    // 4. Generate activation code (no password stored)
    activationCode := f.generateSecureActivationCode()
    activation := &RenterActivation{
        ID:               domain.NewID(),
        RenterProfileID:  renterProfile.ID,
        UserID:           userResp.User.Id,
        ActivationCode:   activationCode,
        ExpiresAt:        time.Now().Add(7 * 24 * time.Hour), // 7 days
        Status:           ActivationStatusPending,
        CreatedAt:        time.Now(),
    }
    
    if err := f.renterService.activationRepo.Create(ctx, activation); err != nil {
        // Rollback all previous operations
        return nil, fmt.Errorf("failed to create activation: %w", err)
    }
    
    // 5. Publish async events (non-blocking)
    go func() {
        f.eventBus.Publish("rental.renter.created", RenterCreatedEvent{
            RenterProfileID: renterProfile.ID,
            UserID:          userResp.User.Id,
            TenantID:        req.TenantID,
            Email:           req.Email,
            CreatedBy:       req.CreatedBy,
            Timestamp:       time.Now(),
        })
        
        f.eventBus.Publish("auth.activation.required", ActivationRequiredEvent{
            UserID:         userResp.User.Id,
            Email:          req.Email,
            ActivationCode: activationCode,
            ExpiresAt:      activation.ExpiresAt,
            Timestamp:      time.Now(),
        })
    }()
    
    return &RenterWithActivationCode{
        RenterProfile:  renterProfile,
        User:           userResp.User,
        ActivationCode: activationCode,
        ExpiresAt:      activation.ExpiresAt,
    }, nil
}
```

#### Data Synchronization Strategy

**What Gets Copied to User Management Tables:**
```sql
-- user_management.users table receives:
INSERT INTO user_management.users (
    id,                    -- Generated UUID
    email,                 -- From renter creation request
    first_name,            -- From renter creation request  
    last_name,             -- From renter creation request
    preferred_language,    -- From renter creation request ('en' or 'fr')
    tenant_id,             -- Organization/Agency ID
    department_id,         -- Optional: Property management department
    email_verified,        -- FALSE initially (verified via activation)
    password_hash,         -- NULL (passwordless activation)
    status,                -- 'pending_activation'
    created_at,            -- Timestamp
    created_by             -- Agency user who created the renter
);

-- user_management.user_roles table receives:
INSERT INTO user_management.user_roles (
    id,                    -- Generated UUID
    user_id,               -- Reference to users.id
    role_id,               -- Renter role UUID for this tenant
    assigned_by,           -- Agency user who created the renter
    assigned_at,           -- Timestamp
    is_primary,            -- TRUE (renter is primary role)
    status                 -- 'active'
);
```

**What Stays in Renter Module:**
```sql
-- rental.renter_profiles table contains:
INSERT INTO rental.renter_profiles (
    id,                    -- Renter-specific UUID
    user_id,               -- Foreign key to user_management.users.id
    tenant_id,             -- Organization/Agency ID (duplicate for performance)
    prospect_id,           -- Link to prospect workflow (if applicable)
    phone_number,          -- Renter-specific contact info
    date_of_birth,         -- Rental verification data
    employment_status,     -- Rental-specific info
    monthly_income,        -- Financial verification data
    emergency_contact,     -- Rental-specific contact
    rental_history,        -- Previous rental information
    verification_status,   -- 'pending', 'verified', 'rejected'
    credit_score,          -- Vetting result data
    move_in_date,          -- Rental timeline info
    lease_preferences,     -- Renter-specific preferences
    documents,             -- Rental application documents
    status,                -- 'active', 'inactive', 'suspended'
    created_at,
    updated_at
);

-- rental.renter_activations table contains:
INSERT INTO rental.renter_activations (
    id,                    -- Activation UUID
    renter_profile_id,     -- Reference to renter_profiles.id
    user_id,               -- Reference to user_management.users.id
    activation_code,       -- Secure random code (hashed)
    expires_at,            -- Expiration timestamp
    activated_at,          -- NULL until activated
    activation_ip,         -- IP address used for activation
    activation_user_agent, -- Browser info for activation
    status,                -- 'pending', 'activated', 'expired', 'revoked'
    created_at
);
```

### 2. Passwordless Activation Code System

#### Security Architecture

**Activation Code Generation:**
```go
type ActivationCodeService struct {
    cryptoRand   *crypto.CryptoRandGenerator
    hashService  *bcrypt.HashService
    redis        *redis.Client
}

func (s *ActivationCodeService) GenerateActivationCode() (string, string, error) {
    // Generate cryptographically secure random code
    codeBytes := make([]byte, 32) // 256 bits
    if _, err := rand.Read(codeBytes); err != nil {
        return "", "", fmt.Errorf("failed to generate random bytes: %w", err)
    }
    
    // Create human-readable code (for email/SMS)
    readableCode := strings.ToUpper(hex.EncodeToString(codeBytes)[:16]) // 16 chars
    
    // Create hash for database storage (bcrypt with cost 12)
    hashedCode, err := s.hashService.HashPassword(readableCode)
    if err != nil {
        return "", "", fmt.Errorf("failed to hash activation code: %w", err)
    }
    
    return readableCode, hashedCode, nil
}

func (s *ActivationCodeService) ValidateActivationCode(inputCode, hashedCode string) error {
    // Rate limiting check
    if s.isRateLimited(inputCode) {
        return ErrActivationRateLimited
    }
    
    // Validate against bcrypt hash
    if err := s.hashService.ComparePassword(hashedCode, inputCode); err != nil {
        s.recordFailedAttempt(inputCode)
        return ErrInvalidActivationCode
    }
    
    return nil
}
```

**Activation Flow:**
```go
type RenterActivationFlow struct {
    renterService     *RenterService
    userService       *UserManagementServiceClient
    notificationService *NotificationServiceClient
    tokenService      *JWTTokenService
}

func (f *RenterActivationFlow) ActivateRenter(ctx context.Context, req ActivateRenterRequest) (*ActivationResponse, error) {
    // 1. Find activation record
    activation, err := f.renterService.activationRepo.FindByCode(ctx, req.ActivationCode)
    if err != nil {
        return nil, ErrInvalidActivationCode
    }
    
    // 2. Validate code and expiration
    if activation.Status != ActivationStatusPending {
        return nil, ErrActivationAlreadyUsed
    }
    
    if activation.ExpiresAt.Before(time.Now()) {
        return nil, ErrActivationExpired
    }
    
    if err := f.validateActivationCode(req.ActivationCode, activation.ActivationCodeHash); err != nil {
        return nil, err
    }
    
    // 3. Allow user to set password (first time only)
    if req.NewPassword != "" {
        if err := f.validatePasswordStrength(req.NewPassword); err != nil {
            return nil, err
        }
        
        // Set password in user management system
        passwordReq := &user.SetPasswordRequest{
            UserId:      activation.UserID,
            NewPassword: req.NewPassword,
        }
        
        if err := f.userService.SetPassword(ctx, passwordReq); err != nil {
            return nil, fmt.Errorf("failed to set password: %w", err)
        }
    }
    
    // 4. Update user status to active
    updateUserReq := &user.UpdateUserStatusRequest{
        UserId:    activation.UserID,
        Status:    "active",
        UpdatedBy: activation.UserID, // Self-activation
    }
    
    if err := f.userService.UpdateUserStatus(ctx, updateUserReq); err != nil {
        return nil, fmt.Errorf("failed to activate user: %w", err)
    }
    
    // 5. Mark activation as used
    activation.Status = ActivationStatusActivated
    activation.ActivatedAt = &time.Now()
    activation.ActivationIP = req.ClientIP
    activation.ActivationUserAgent = req.UserAgent
    
    if err := f.renterService.activationRepo.Update(ctx, activation); err != nil {
        return nil, fmt.Errorf("failed to update activation: %w", err)
    }
    
    // 6. Generate authentication tokens
    tokens, err := f.tokenService.GenerateTokenPair(ctx, activation.UserID)
    if err != nil {
        return nil, fmt.Errorf("failed to generate tokens: %w", err)
    }
    
    // 7. Publish activation completed event
    go f.publishActivationEvent(activation)
    
    return &ActivationResponse{
        UserID:       activation.UserID,
        AccessToken:  tokens.AccessToken,
        RefreshToken: tokens.RefreshToken,
        ExpiresAt:    tokens.ExpiresAt,
        Activated:    true,
    }, nil
}
```

### 3. Renter ↔ Property Module

#### Integration Pattern

**Property Assignment Workflow:**
```go
func (s *RenterService) AssignRenterToProperty(ctx context.Context, req AssignRenterToPropertyRequest) error {
    // 1. Validate property availability via gRPC
    propertyReq := &property.GetPropertyAvailabilityRequest{
        PropertyId: req.PropertyID,
        StartDate:  req.LeaseStartDate,
        EndDate:    req.LeaseEndDate,
    }
    
    availability, err := s.propertyService.GetPropertyAvailability(ctx, propertyReq)
    if err != nil {
        return fmt.Errorf("failed to check property availability: %w", err)
    }
    
    if !availability.IsAvailable {
        return ErrPropertyNotAvailable
    }
    
    // 2. Create lease record locally
    lease := &Lease{
        ID:              domain.NewID(),
        PropertyID:      req.PropertyID,
        RenterProfileID: req.RenterProfileID,
        TenantID:        req.TenantID,
        MonthlyRent:     req.MonthlyRent,
        StartDate:       req.LeaseStartDate,
        EndDate:         req.LeaseEndDate,
        Status:          LeaseStatusActive,
        CreatedAt:       time.Now(),
    }
    
    if err := s.leaseRepo.Create(ctx, lease); err != nil {
        return fmt.Errorf("failed to create lease: %w", err)
    }
    
    // 3. Update property occupancy via gRPC
    occupancyReq := &property.UpdatePropertyOccupancyRequest{
        PropertyId:    req.PropertyID,
        OccupiedBy:    req.RenterProfileID,
        OccupiedFrom:  req.LeaseStartDate,
        OccupiedUntil: req.LeaseEndDate,
        LeaseId:       lease.ID,
    }
    
    if err := s.propertyService.UpdatePropertyOccupancy(ctx, occupancyReq); err != nil {
        // Rollback lease creation
        s.leaseRepo.Delete(ctx, lease.ID)
        return fmt.Errorf("failed to update property occupancy: %w", err)
    }
    
    // 4. Publish property assignment event (async)
    go s.eventBus.Publish("rental.property.assigned", PropertyAssignedEvent{
        LeaseID:         lease.ID,
        PropertyID:      req.PropertyID,
        RenterProfileID: req.RenterProfileID,
        TenantID:        req.TenantID,
        AssignedAt:      time.Now(),
    })
    
    return nil
}
```

### 4. Renter ↔ Payment Module

#### Financial Integration Pattern

**Payment Setup Workflow:**
```go
func (s *RenterService) SetupRenterPayments(ctx context.Context, renterID string, leaseID string) error {
    // 1. Get lease details
    lease, err := s.leaseRepo.GetByID(ctx, leaseID)
    if err != nil {
        return fmt.Errorf("failed to get lease: %w", err)
    }
    
    // 2. Create payment schedule via gRPC
    scheduleReq := &payment.CreatePaymentScheduleRequest{
        LeaseId:        leaseID,
        PayerId:        renterID,
        PayeeId:        lease.LandlordID,
        Amount:         lease.MonthlyRent,
        Currency:       lease.Currency,
        Frequency:      "monthly",
        StartDate:      lease.StartDate,
        EndDate:        lease.EndDate,
        DueDay:        1, // 1st of each month
        TenantId:      lease.TenantID,
    }
    
    schedule, err := s.paymentService.CreatePaymentSchedule(ctx, scheduleReq)
    if err != nil {
        return fmt.Errorf("failed to create payment schedule: %w", err)
    }
    
    // 3. Update renter profile with payment info
    renterProfile, err := s.renterRepo.GetByID(ctx, renterID)
    if err != nil {
        return fmt.Errorf("failed to get renter profile: %w", err)
    }
    
    renterProfile.PaymentScheduleID = &schedule.ScheduleId
    renterProfile.PaymentStatus = PaymentStatusActive
    
    if err := s.renterRepo.Update(ctx, renterProfile); err != nil {
        // Rollback payment schedule
        s.paymentService.DeletePaymentSchedule(ctx, &payment.DeletePaymentScheduleRequest{
            ScheduleId: schedule.ScheduleId,
        })
        return fmt.Errorf("failed to update renter profile: %w", err)
    }
    
    // 4. Subscribe to payment events
    go s.subscribeToPaymentEvents(renterID, schedule.ScheduleId)
    
    return nil
}

func (s *RenterService) subscribeToPaymentEvents(renterID, scheduleID string) {
    // Subscribe to payment-related NATS events
    s.eventBus.Subscribe("payment.invoice.created", func(event PaymentInvoiceCreatedEvent) {
        if event.PayerID == renterID {
            // Notify renter about new invoice
            s.notifyRenter(renterID, "new_invoice", event)
        }
    })
    
    s.eventBus.Subscribe("payment.received", func(event PaymentReceivedEvent) {
        if event.PayerID == renterID {
            // Update renter payment status
            s.updateRenterPaymentStatus(renterID, event)
        }
    })
    
    s.eventBus.Subscribe("payment.overdue", func(event PaymentOverdueEvent) {
        if event.PayerID == renterID {
            // Handle overdue payment
            s.handleOverduePayment(renterID, event)
        }
    })
}
```

### 5. Data Consistency and Synchronization

#### Event-Driven Synchronization

**Cross-Module Data Sync:**
```go
type CrossModuleDataSyncHandler struct {
    renterService   *RenterService
    userService     *UserManagementServiceClient
    propertyService *PropertyServiceClient
    paymentService  *PaymentServiceClient
}

func (h *CrossModuleDataSyncHandler) HandleUserUpdatedEvent(event UserUpdatedEvent) error {
    // Sync user changes to renter profile
    renterProfile, err := h.renterService.renterRepo.GetByUserID(context.Background(), event.UserID)
    if err != nil {
        return fmt.Errorf("failed to get renter profile: %w", err)
    }
    
    // Update relevant fields from user update
    updated := false
    if event.Changes["email"] != nil {
        renterProfile.Email = event.Changes["email"].(string)
        updated = true
    }
    
    if event.Changes["first_name"] != nil {
        renterProfile.FirstName = event.Changes["first_name"].(string)
        updated = true
    }
    
    if event.Changes["last_name"] != nil {
        renterProfile.LastName = event.Changes["last_name"].(string)
        updated = true
    }
    
    if updated {
        return h.renterService.renterRepo.Update(context.Background(), renterProfile)
    }
    
    return nil
}

func (h *CrossModuleDataSyncHandler) HandlePropertyUpdatedEvent(event PropertyUpdatedEvent) error {
    // Find leases affected by property changes
    leases, err := h.renterService.leaseRepo.FindByPropertyID(context.Background(), event.PropertyID)
    if err != nil {
        return fmt.Errorf("failed to find leases: %w", err)
    }
    
    for _, lease := range leases {
        // Update lease with property changes if relevant
        if event.Changes["monthly_rent"] != nil {
            newRent := event.Changes["monthly_rent"].(decimal.Decimal)
            
            // Only update if lease allows rent adjustments
            if lease.AllowRentAdjustments {
                lease.MonthlyRent = newRent
                
                // Update payment schedule
                _, err := h.paymentService.UpdatePaymentSchedule(context.Background(), &payment.UpdatePaymentScheduleRequest{
                    ScheduleId: lease.PaymentScheduleID,
                    NewAmount:  newRent,
                    UpdatedBy:  event.UpdatedBy,
                })
                
                if err != nil {
                    log.Errorf("Failed to update payment schedule for lease %s: %v", lease.ID, err)
                    continue
                }
                
                if err := h.renterService.leaseRepo.Update(context.Background(), lease); err != nil {
                    log.Errorf("Failed to update lease %s: %v", lease.ID, err)
                }
            }
        }
    }
    
    return nil
}
```

#### Data Integrity Safeguards

**Consistency Checks:**
```go
type DataConsistencyChecker struct {
    renterService   *RenterService
    userService     *UserManagementServiceClient
    propertyService *PropertyServiceClient
    paymentService  *PaymentServiceClient
}

func (c *DataConsistencyChecker) RunConsistencyCheck(ctx context.Context, tenantID string) (*ConsistencyReport, error) {
    report := &ConsistencyReport{
        TenantID:  tenantID,
        StartedAt: time.Now(),
        Checks:    make(map[string]CheckResult),
    }
    
    // Check 1: User-Renter Profile Consistency
    userRenterCheck := c.checkUserRenterConsistency(ctx, tenantID)
    report.Checks["user_renter_consistency"] = userRenterCheck
    
    // Check 2: Property-Lease Consistency  
    propertyLeaseCheck := c.checkPropertyLeaseConsistency(ctx, tenantID)
    report.Checks["property_lease_consistency"] = propertyLeaseCheck
    
    // Check 3: Payment-Lease Consistency
    paymentLeaseCheck := c.checkPaymentLeaseConsistency(ctx, tenantID)
    report.Checks["payment_lease_consistency"] = paymentLeaseCheck
    
    // Check 4: Activation Status Consistency
    activationCheck := c.checkActivationStatusConsistency(ctx, tenantID)
    report.Checks["activation_status_consistency"] = activationCheck
    
    report.CompletedAt = time.Now()
    return report, nil
}

func (c *DataConsistencyChecker) checkUserRenterConsistency(ctx context.Context, tenantID string) CheckResult {
    var issues []string
    
    // Get all renter profiles for tenant
    renters, err := c.renterService.renterRepo.FindByTenantID(ctx, tenantID)
    if err != nil {
        return CheckResult{Status: "error", Error: err.Error()}
    }
    
    for _, renter := range renters {
        // Verify user exists in user management
        user, err := c.userService.GetUser(ctx, &user.GetUserRequest{UserId: renter.UserID})
        if err != nil {
            issues = append(issues, fmt.Sprintf("Renter %s has invalid user ID %s", renter.ID, renter.UserID))
            continue
        }
        
        // Check data consistency
        if user.User.Email != renter.Email {
            issues = append(issues, fmt.Sprintf("Email mismatch for renter %s: user=%s, renter=%s", 
                renter.ID, user.User.Email, renter.Email))
        }
        
        if user.User.FirstName != renter.FirstName {
            issues = append(issues, fmt.Sprintf("First name mismatch for renter %s", renter.ID))
        }
        
        // Check role assignment
        roles, err := c.userService.GetUserRoles(ctx, &user.GetUserRolesRequest{UserId: renter.UserID})
        if err != nil {
            issues = append(issues, fmt.Sprintf("Failed to get roles for user %s", renter.UserID))
            continue
        }
        
        hasRenterRole := false
        for _, role := range roles.Roles {
            if role.Slug == "renter" {
                hasRenterRole = true
                break
            }
        }
        
        if !hasRenterRole {
            issues = append(issues, fmt.Sprintf("User %s missing renter role", renter.UserID))
        }
    }
    
    status := "pass"
    if len(issues) > 0 {
        status = "fail"
    }
    
    return CheckResult{
        Status: status,
        Issues: issues,
        CheckedCount: len(renters),
    }
}
```

## Conclusion

This proposal addresses the critical workflow gaps while:
1. **Clarifying terminology** between tenant (organization) and renter (user)
2. **Adding prospect lifecycle** for complete vetting workflow
3. **Leveraging gRPC** for high-volume operations instead of REST endpoint proliferation
4. **Using NATS** for complex workflow orchestration
5. **Maintaining REST** only for simple UI interactions
6. **Implementing passwordless activation** with secure activation codes
7. **Defining clear inter-module communication patterns** with data consistency safeguards

The hybrid approach (REST + gRPC + NATS) provides the right tool for each use case, avoiding the complexity of dozens of new REST endpoints while delivering superior performance and maintainability. The activation code system eliminates password storage concerns while the event-driven architecture ensures data consistency across all modules.

---

**Document Version**: 2.0  
**Date**: December 2024  
**Author**: MAAGI Development Team  
**Status**: Proposal - Revised