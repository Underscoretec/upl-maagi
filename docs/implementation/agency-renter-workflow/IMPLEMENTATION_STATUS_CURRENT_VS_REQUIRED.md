# Implementation Status: Current vs Required

**Version**: 1.1
**Date**: October 31, 2025 (Updated)
**Purpose**: Clarify what exists vs what needs to be implemented from the addendum
**Related Documents**:
- `CONSOLIDATED_IMPLEMENTATION_PLAN.md`
- `CONSOLIDATED_IMPLEMENTATION_PLAN_ADDENDUM.md`
- `IMPLEMENTATION_GAP_ANALYSIS.md`

---

## 🎉 Recent Updates (October 31, 2025)

### RenterProfile Repository Tests - ✅ ALL PASSING

**What Was Fixed**:
1. **Money Type Serialization** - Fixed database representation of `MonthlyIncome` value object
2. **EmploymentInfo Persistence** - Added missing database columns and GORM hooks
3. **BankInfo Persistence** - Added missing database columns and GORM hooks
4. **Search Query Optimization** - Updated repository queries for new column structure

**Files Modified**:
- ✅ `/internal/modules/rental/domain/renter_profile.go` - Added 9 new database column mappings + GORM hooks
- ✅ `/internal/modules/rental/infrastructure/repositories/renter_profile_repository.go` - Fixed search queries
- ✅ `/internal/infrastructure/database/migrations/20251031120000_fix_renter_profile_money_type.sql` - Money type fix
- ✅ `/internal/infrastructure/database/migrations/20251031130000_add_employment_bank_fields.sql` - Employment & bank fields

**Test Results**:
```
✅ All repository tests passing (17/17 tests)
✅ TestSearchRenterProfiles_Success - FIXED
✅ TestUpdate_WithEmploymentInfo - FIXED
✅ TestUpdate_WithFinancialInfo - FIXED
```

**Database Schema Updates**:
- Added `monthly_income_currency VARCHAR(3)` (supports Money value object)
- Added `job_title VARCHAR(255)` (EmploymentInfo field)
- Added `employer_address VARCHAR(500)` (EmploymentInfo field)
- Added `employment_start_date DATE` (EmploymentInfo field)
- Added `years_employed INTEGER` (EmploymentInfo field)
- Added `is_current_job BOOLEAN` (EmploymentInfo field)
- Added `bank_name VARCHAR(255)` (BankInfo field)
- Added `account_type VARCHAR(50)` (BankInfo field)
- Added `account_exists BOOLEAN` (BankInfo field)

---

## Quick Summary

| Component | Status | What Exists | What's Missing | Priority |
|-----------|--------|-------------|----------------|----------|
| **Outbox Pattern** | ✅ **COMPLETE** | Full implementation in `/internal/shared/infrastructure/messaging/outbox/` | Nothing - ready to use | N/A |
| **Domain Layer** | ✅ **COMPLETE** | Prospect, VettingWorkflow, RenterActivation, BulkImportJob entities | Nothing - production ready | N/A |
| **Database Schema** | ✅ **COMPLETE** | All tables, indexes, constraints | Nothing - migrations ready | N/A |
| **Repository Layer** | ❌ **MISSING** | Generic repository interface only | 3 concrete implementations needed | **P0** |
| **Application Services** | ❌ **MISSING** | Generic interfaces only | 3 service implementations needed | **P0** |
| **Event Handlers** | ⚠️ **PARTIAL** | Interfaces defined, not wired | Wire to NATS runtime | **P0** |
| **REST API** | ❌ **MISSING** | No handlers | 9 endpoint handlers needed | **P1** |
| **gRPC Services** | ⚠️ **PARTIAL** | Proto definitions + stubs | 13 method implementations needed | **P1** |
| **Background Jobs** | ❌ **MISSING** | No vetting workers | 4 background handlers needed | **P1** |
| **Migration Tools** | ❌ **MISSING** | No migration service | Existing renter migration service needed | **P2** |

---

## Part 1: Outbox Pattern - ✅ FULLY IMPLEMENTED

### Current Status
The transactional outbox pattern is **100% complete and production-ready** in the codebase.

### What Exists

**Files**:
- ✅ `/internal/shared/infrastructure/messaging/outbox/store.go` (242 lines)
- ✅ `/internal/shared/infrastructure/messaging/outbox/processor.go` (324 lines)
- ✅ `/internal/shared/infrastructure/messaging/outbox/listener.go` (205 lines)

**Capabilities**:
- ✅ Transactional event storage with domain operations
- ✅ PostgreSQL LISTEN/NOTIFY for < 100ms latency
- ✅ Automatic retry with exponential backoff
- ✅ Batch processing (100 events per batch)
- ✅ Health monitoring and metrics
- ✅ Cleanup of old published events

**Database**:
- ✅ `messaging.event_outbox` table exists
- ✅ PostgreSQL trigger `notify_outbox_event()` exists
- ✅ Indexes for performance

### What's Missing

**❌ NOTHING** - The outbox pattern is fully implemented and used by other modules (owner, financial, tenant).

### Action Required

**✅ NO ACTION NEEDED** - Just use it in the rental module repositories:

```go
// Example usage in ProspectRepository
func (r *ProspectRepository) Save(ctx context.Context, prospect *Prospect) error {
    return r.db.Transaction(func(tx *gorm.DB) error {
        // 1. Save prospect
        if err := tx.Save(prospect).Error; err != nil {
            return err
        }

        // 2. Save events to outbox (existing code, already works)
        for _, event := range prospect.GetEvents() {
            if err := r.outboxStore.SaveEvent(ctx, tx, event); err != nil {
                return err
            }
        }

        prospect.ClearEvents()
        return nil
    })
}
```

---

## Part 2: Domain Layer - ✅ FULLY IMPLEMENTED

### Current Status
All domain entities are **100% complete** with full business logic.

### What Exists

**Files** (4 complete domain entities):
- ✅ `/internal/modules/rental/domain/prospect.go` (21,930 bytes)
- ✅ `/internal/modules/rental/domain/vetting_workflow.go` (30,240 bytes)
- ✅ `/internal/modules/rental/domain/renter_activation.go` (20,993 bytes)
- ✅ `/internal/modules/rental/domain/bulk_import_job.go` (30,691 bytes)

**Capabilities**:
- ✅ 5-stage prospect lifecycle (Prospect → Applicant → Approved → Renter → Former Renter)
- ✅ Complete vetting workflow with 10+ verification steps
- ✅ Passwordless activation with bcrypt-hashed codes
- ✅ Bulk import job tracking with progress monitoring
- ✅ Domain events for all state transitions
- ✅ Business rule validation

### What's Missing

**❌ NOTHING** - Domain layer is production-ready.

### Action Required

**✅ NO ACTION NEEDED** - Domain entities are ready to use.

---

## Part 3: Database Schema - ✅ FULLY IMPLEMENTED

### Current Status
All database tables, indexes, and constraints are **100% complete**.

### What Exists

**Tables** (created via migrations):
- ✅ `rental.prospects`
- ✅ `rental.vetting_workflows`
- ✅ `rental.renter_activations`
- ✅ `rental.bulk_import_jobs`
- ✅ `rental.prospect_lifecycle_events`
- ✅ `rental.renter_profiles` (existing, will be updated)

**Migration Files**:
- ✅ `20250828120007_rental_tables.sql`
- ✅ All indexes, foreign keys, constraints defined

### What's Missing

**❌ NOTHING** - Database schema is production-ready.

### Action Required

**✅ NO ACTION NEEDED** - Migrations have already run.

---

## Part 4: Repository Layer - ❌ MISSING (CRITICAL BLOCKER)

### Current Status
**0% implemented** - Only generic repository interfaces exist, no concrete implementations.

### What Exists

**Generic Interface Only**:
```go
// Generic repository pattern exists but not specialized for prospects
type Repository[T any] interface {
    Save(ctx context.Context, entity T) error
    GetByID(ctx context.Context, id domain.ID) (T, error)
    // ...
}
```

**Similar Implementations** (can be used as templates):
- ✅ `/internal/modules/rental/infrastructure/repositories/renter_profile_repository.go` (7,870 bytes)
- ✅ `/internal/modules/rental/infrastructure/repositories/lease_repository.go` (8,906 bytes)

### What's Missing

**❌ THREE Critical Repository Implementations**:

1. **ProspectRepository** (estimated 400 lines)
   ```go
   // File: /internal/modules/rental/infrastructure/repositories/prospect_repository.go
   type ProspectRepository struct {
       db          *gorm.DB
       outboxStore *outbox.OutboxStore
       logger      domain.Logger
   }

   // REQUIRED METHODS:
   func (r *ProspectRepository) Save(ctx context.Context, prospect *Prospect) error
   func (r *ProspectRepository) GetByID(ctx context.Context, id domain.ID) (*Prospect, error)
   func (r *ProspectRepository) List(ctx context.Context, filters ProspectFilters) ([]*Prospect, error)
   func (r *ProspectRepository) FindByEmail(ctx context.Context, email string) (*Prospect, error)
   func (r *ProspectRepository) FindByStatus(ctx context.Context, status ProspectStatus) ([]*Prospect, error)
   func (r *ProspectRepository) CountByStatus(ctx context.Context, status ProspectStatus) (int64, error)
   func (r *ProspectRepository) Delete(ctx context.Context, id domain.ID) error
   ```

2. **VettingWorkflowRepository** (estimated 350 lines)
   ```go
   // File: /internal/modules/rental/infrastructure/repositories/vetting_workflow_repository.go
   type VettingWorkflowRepository struct {
       db     *gorm.DB
       logger domain.Logger
   }

   // REQUIRED METHODS:
   func (r *VettingWorkflowRepository) Save(ctx context.Context, vetting *VettingWorkflow) error
   func (r *VettingWorkflowRepository) GetByID(ctx context.Context, id domain.ID) (*VettingWorkflow, error)
   func (r *VettingWorkflowRepository) GetByProspectID(ctx context.Context, prospectID domain.ID) (*VettingWorkflow, error)
   func (r *VettingWorkflowRepository) FindByStatus(ctx context.Context, status string) ([]*VettingWorkflow, error)
   func (r *VettingWorkflowRepository) UpdateStepStatus(ctx context.Context, id domain.ID, step string, status string, data map[string]interface{}) error
   ```

3. **RenterActivationRepository** (estimated 300 lines)
   ```go
   // File: /internal/modules/rental/infrastructure/repositories/renter_activation_repository.go
   type RenterActivationRepository struct {
       db     *gorm.DB
       logger domain.Logger
   }

   // REQUIRED METHODS:
   func (r *RenterActivationRepository) Save(ctx context.Context, activation *RenterActivation) error
   func (r *RenterActivationRepository) GetByID(ctx context.Context, id domain.ID) (*RenterActivation, error)
   func (r *RenterActivationRepository) FindByCode(ctx context.Context, code string) (*RenterActivation, error)
   func (r *RenterActivationRepository) FindByRenterProfileID(ctx context.Context, renterProfileID domain.ID) (*RenterActivation, error)
   func (r *RenterActivationRepository) MarkAsActivated(ctx context.Context, id domain.ID, ip string, userAgent string) error
   func (r *RenterActivationRepository) FindExpired(ctx context.Context) ([]*RenterActivation, error)
   ```

### Action Required

**🔴 IMPLEMENT 3 REPOSITORIES** (~1,050 lines total, ~15 hours)

**Template to Follow** (`renter_profile_repository.go`):
```go
type RenterProfileRepository struct {
    db     *gorm.DB
    logger domain.Logger
}

func NewRenterProfileRepository(db *gorm.DB, logger domain.Logger) *RenterProfileRepository {
    return &RenterProfileRepository{
        db:     db,
        logger: logger,
    }
}

func (r *RenterProfileRepository) Save(ctx context.Context, profile *RenterProfile) error {
    // IMPORTANT: Extract tenant_id from context
    tenantID := getTenantIDFromContext(ctx)
    if tenantID == (domain.ID{}) {
        return fmt.Errorf("tenant_id missing from context")
    }

    // IMPORTANT: Validate tenant_id matches
    if profile.TenantID != tenantID {
        return fmt.Errorf("tenant_id mismatch")
    }

    return r.db.WithContext(ctx).Save(profile).Error
}

func (r *RenterProfileRepository) GetByID(ctx context.Context, id domain.ID) (*RenterProfile, error) {
    // IMPORTANT: Always filter by tenant_id
    tenantID := getTenantIDFromContext(ctx)

    var profile RenterProfile
    err := r.db.WithContext(ctx).
        Where("id = ? AND tenant_id = ?", id, tenantID).  // SECURITY: Always include tenant_id
        First(&profile).Error

    return &profile, err
}
```

---

## Part 5: Application Services - ❌ MISSING (CRITICAL BLOCKER)

### Current Status
**0% implemented** - Only interface definitions exist, no actual service logic.

### What Exists

**Interfaces Only** (no implementations):
```go
// /internal/modules/rental/application/handlers/prospect_event_handlers.go
type VettingService interface {
    StartAutomatedVetting(ctx context.Context, prospectID domain.ID) error
    ProcessVettingResult(ctx context.Context, vettingID domain.ID, result string) error
}
```

**Similar Implementations** (can be used as templates):
- ✅ `/internal/modules/rental/application/services/renter_profile_service.go` (21,166 bytes)
- ✅ `/internal/modules/rental/application/services/lease_service.go` (14,103 bytes)

### What's Missing

**❌ THREE Critical Service Implementations**:

1. **ProspectService** (estimated 500 lines)
   ```go
   // File: /internal/modules/rental/application/services/prospect_service.go
   type ProspectService struct {
       prospectRepo  ProspectRepository
       vettingRepo   VettingWorkflowRepository
       userService   UserServiceClient  // gRPC client
       eventBus      domain.EventBus
       logger        domain.Logger
   }

   // REQUIRED METHODS:
   func (s *ProspectService) CreateProspect(ctx context.Context, req CreateProspectRequest) (*Prospect, error)
   func (s *ProspectService) GetProspectByID(ctx context.Context, id domain.ID) (*Prospect, error)
   func (s *ProspectService) UpdateProspect(ctx context.Context, id domain.ID, req UpdateProspectRequest) (*Prospect, error)
   func (s *ProspectService) DeleteProspect(ctx context.Context, id domain.ID) error
   func (s *ProspectService) SubmitApplication(ctx context.Context, prospectID domain.ID, req ApplicationRequest) error
   func (s *ProspectService) ApproveProspect(ctx context.Context, prospectID domain.ID, approvedBy domain.ID, reason string) error
   func (s *ProspectService) RejectProspect(ctx context.Context, prospectID domain.ID, rejectedBy domain.ID, reason string) error
   func (s *ProspectService) ConvertToRenter(ctx context.Context, prospectID domain.ID, req ConvertToRenterRequest) (*RenterProfile, error)
   func (s *ProspectService) ListProspects(ctx context.Context, filters ProspectFilters) ([]*Prospect, error)
   ```

2. **VettingWorkflowService** (estimated 400 lines)
   ```go
   // File: /internal/modules/rental/application/services/vetting_workflow_service.go
   type VettingWorkflowService struct {
       vettingRepo    VettingWorkflowRepository
       prospectRepo   ProspectRepository
       eventBus       domain.EventBus
       logger         domain.Logger
   }

   // REQUIRED METHODS:
   func (s *VettingWorkflowService) StartAutomatedVetting(ctx context.Context, prospectID domain.ID) error
   func (s *VettingWorkflowService) GetVettingStatus(ctx context.Context, prospectID domain.ID) (*VettingWorkflow, error)
   func (s *VettingWorkflowService) ProcessBackgroundCheckResult(ctx context.Context, prospectID domain.ID, result BackgroundCheckResult) error
   func (s *VettingWorkflowService) ProcessEmploymentVerificationResult(ctx context.Context, prospectID domain.ID, result EmploymentVerificationResult) error
   func (s *VettingWorkflowService) ProcessCreditCheckResult(ctx context.Context, prospectID domain.ID, result CreditCheckResult) error
   func (s *VettingWorkflowService) ProcessReferenceCheckResult(ctx context.Context, prospectID domain.ID, result ReferenceCheckResult) error
   func (s *VettingWorkflowService) EvaluateVettingResults(ctx context.Context, prospectID domain.ID) (*VettingDecision, error)
   ```

3. **RenterActivationService** (estimated 300 lines)
   ```go
   // File: /internal/modules/rental/application/services/renter_activation_service.go
   type RenterActivationService struct {
       activationRepo RenterActivationRepository
       renterRepo     RenterProfileRepository
       userService    UserServiceClient  // gRPC client
       hashService    bcrypt.HashService
       eventBus       domain.EventBus
       logger         domain.Logger
   }

   // REQUIRED METHODS:
   func (s *RenterActivationService) GenerateActivationCode(ctx context.Context, renterProfileID domain.ID, userID domain.ID) (*RenterActivation, error)
   func (s *RenterActivationService) ActivateRenter(ctx context.Context, req ActivateRenterRequest) (*ActivationResponse, error)
   func (s *RenterActivationService) ValidateActivationCode(ctx context.Context, code string) (*RenterActivation, error)
   func (s *RenterActivationService) ResendActivationCode(ctx context.Context, renterProfileID domain.ID) error
   func (s *RenterActivationService) ExpireActivationCode(ctx context.Context, activationID domain.ID) error
   ```

### Action Required

**🔴 IMPLEMENT 3 SERVICES** (~1,200 lines total, ~18 hours)

**Template to Follow** (`renter_profile_service.go`):
```go
type RenterProfileService struct {
    renterRepo    RenterProfileRepository
    userService   UserServiceClient
    eventBus      domain.EventBus
    logger        domain.Logger
}

func NewRenterProfileService(
    renterRepo RenterProfileRepository,
    userService UserServiceClient,
    eventBus domain.EventBus,
    logger domain.Logger,
) *RenterProfileService {
    return &RenterProfileService{
        renterRepo:  renterRepo,
        userService: userService,
        eventBus:    eventBus,
        logger:      logger,
    }
}

func (s *RenterProfileService) CreateRenterProfile(ctx context.Context, req CreateRenterProfileRequest) (*RenterProfile, error) {
    // 1. Extract tenant_id from context (set by middleware)
    tenantID := getTenantIDFromContext(ctx)
    if tenantID == (domain.ID{}) {
        return nil, fmt.Errorf("tenant_id missing from context")
    }

    // 2. Create domain entity
    profile := &RenterProfile{
        ID:       domain.NewID(),
        TenantID: tenantID,  // From authenticated context
        UserID:   req.UserID,
        // ... other fields
    }

    // 3. Save via repository (will use outbox pattern)
    if err := s.renterRepo.Save(ctx, profile); err != nil {
        return nil, err
    }

    // 4. Emit domain event (goes through outbox)
    event := NewRenterProfileCreatedEvent(profile.ID, tenantID, profile.UserID)
    if err := s.eventBus.Publish(ctx, event); err != nil {
        s.logger.Warn(fmt.Sprintf("Failed to publish event: %v", err))
    }

    return profile, nil
}
```

---

## Part 6: Event Handlers - ⚠️ PARTIALLY IMPLEMENTED

### Current Status
**30% implemented** - Interface definitions and stubs exist, but not wired to NATS runtime.

### What Exists

**Event Handler Interfaces** (defined but not implemented):
- ✅ `/internal/modules/rental/application/handlers/prospect_event_handlers.go` (303 lines)
  - `ProspectEventHandler` struct defined
  - Interface methods defined (HandleProspectCreated, HandleApplicationSubmitted, etc.)
  - Cross-module service interfaces defined

**Event Publishers** (partial):
- ✅ `/internal/modules/rental/infrastructure/events/event_publisher.go` (exists but may need updating)

### What's Missing

**❌ NATS Event Subscription Wiring** (~8 hours):

1. **Background Handler Implementations** (4 handlers needed):
   ```go
   // File: /internal/modules/rental/application/handlers/background_check_handler.go
   type BackgroundCheckHandler struct {
       backgroundCheckService ThirdPartyBackgroundCheckService
       vettingRepo           VettingWorkflowRepository
       eventBus              domain.EventBus
       logger                domain.Logger
   }

   func (h *BackgroundCheckHandler) Handle(ctx context.Context, event BackgroundCheckRequestedEvent) error {
       // Call third-party API
       result, err := h.backgroundCheckService.RunCheck(ctx, event)

       // Update vetting workflow
       vetting, _ := h.vettingRepo.GetByProspectID(ctx, event.ProspectID)
       vetting.BackgroundCheckStatus = "completed"
       vetting.BackgroundCheckData = result.Data
       h.vettingRepo.Save(ctx, vetting)

       // Publish completion event
       h.eventBus.Publish(ctx, NewBackgroundCheckCompletedEvent(...))

       return nil
   }
   ```

   **Similar handlers needed**:
   - `EmploymentVerificationHandler`
   - `CreditCheckHandler`
   - `ReferenceCheckHandler`

2. **Saga Coordinator Implementation**:
   ```go
   // File: /internal/modules/rental/application/handlers/vetting_saga_coordinator.go
   type VettingSagaCoordinator struct {
       vettingRepo  VettingWorkflowRepository
       prospectRepo ProspectRepository
       eventBus     domain.EventBus
       logger       domain.Logger
   }

   func (s *VettingSagaCoordinator) HandleVettingStepCompleted(ctx context.Context, event VettingStepCompletedEvent) error {
       // Get vetting workflow
       vetting, _ := s.vettingRepo.GetByProspectID(ctx, event.ProspectID)

       // Check if all steps complete
       if !s.allStepsComplete(vetting) {
           return nil // Wait for more events
       }

       // Evaluate results
       decision := s.evaluateResults(vetting)

       // Update prospect status
       prospect, _ := s.prospectRepo.GetByID(ctx, event.ProspectID)
       if decision.Outcome == "approved" {
           prospect.Status = ProspectStatusApproved
       } else {
           prospect.Status = ProspectStatusRejected
       }
       s.prospectRepo.Save(ctx, prospect)

       // Publish decision event
       if decision.Outcome == "approved" {
           s.eventBus.Publish(ctx, NewApplicationApprovedEvent(...))
       }

       return nil
   }
   ```

3. **NATS Subscription Registration** (application startup):
   ```go
   // File: cmd/api/bootstrap/rental_module.go or similar
   func setupRentalEventHandlers(natsClient *nats.Conn, services *RentalServices) {
       // Background check handler
       backgroundCheckHandler := NewBackgroundCheckHandler(...)
       natsClient.Subscribe("rental.background_check.requested", func(msg *nats.Msg) {
           var event BackgroundCheckRequestedEvent
           json.Unmarshal(msg.Data, &event)
           go backgroundCheckHandler.Handle(context.Background(), event)
       })

       // Employment verification handler
       employmentHandler := NewEmploymentVerificationHandler(...)
       natsClient.Subscribe("rental.employment_verification.requested", func(msg *nats.Msg) {
           var event EmploymentVerificationRequestedEvent
           json.Unmarshal(msg.Data, &event)
           go employmentHandler.Handle(context.Background(), event)
       })

       // Credit check handler
       creditHandler := NewCreditCheckHandler(...)
       natsClient.Subscribe("rental.credit_check.requested", func(msg *nats.Msg) {
           var event CreditCheckRequestedEvent
           json.Unmarshal(msg.Data, &event)
           go creditHandler.Handle(context.Background(), event)
       })

       // Saga coordinator
       sagaCoordinator := NewVettingSagaCoordinator(...)
       natsClient.Subscribe("rental.background_check.completed", func(msg *nats.Msg) {
           var event BackgroundCheckCompletedEvent
           json.Unmarshal(msg.Data, &event)
           go sagaCoordinator.HandleVettingStepCompleted(context.Background(), event)
       })
       // ... subscribe to other "*_completed" events
   }
   ```

### Action Required

**🔴 IMPLEMENT EVENT WIRING** (~8 hours):
1. Create 4 background handler implementations (400 lines each = 1,600 lines)
2. Create saga coordinator (500 lines)
3. Wire handlers to NATS subscriptions (100 lines)

---

## Part 7: REST API - ❌ MISSING (HIGH PRIORITY)

### Current Status
**0% implemented** - No REST handlers exist for prospect management.

### What Exists

**Similar Handlers** (can be used as templates):
- ✅ `/internal/modules/rental/interfaces/http/handlers/renter_profile_handler.go` (exists)
- ✅ `/internal/modules/rental/interfaces/http/handlers/lease_handler.go` (exists)

### What's Missing

**❌ NINE REST Endpoint Handlers**:

1. **ProspectHandler** (estimated 600 lines):
   ```go
   // File: /internal/modules/rental/interfaces/http/handlers/prospect_handler.go
   type ProspectHandler struct {
       prospectService *ProspectService
       logger          domain.Logger
   }

   // REQUIRED METHODS (9 endpoints):
   func (h *ProspectHandler) CreateProspect(c *gin.Context)        // POST /prospects
   func (h *ProspectHandler) GetProspect(c *gin.Context)           // GET /prospects/:id
   func (h *ProspectHandler) UpdateProspect(c *gin.Context)        // PUT /prospects/:id
   func (h *ProspectHandler) DeleteProspect(c *gin.Context)        // DELETE /prospects/:id
   func (h *ProspectHandler) SubmitApplication(c *gin.Context)     // POST /prospects/:id/apply
   func (h *ProspectHandler) ApproveProspect(c *gin.Context)       // POST /prospects/:id/approve
   func (h *ProspectHandler) RejectProspect(c *gin.Context)        // POST /prospects/:id/reject
   func (h *ProspectHandler) GetProspectStatus(c *gin.Context)     // GET /prospects/:id/status
   func (h *ProspectHandler) GetVettingStatus(c *gin.Context)      // GET /prospects/:id/vetting
   ```

2. **Route Registration**:
   ```go
   // File: /internal/modules/rental/interfaces/http/routes/rental_routes.go (update)
   func RegisterRentalRoutes(r *gin.RouterGroup, handlers *RentalHandlers) {
       prospects := r.Group("/prospects")
       {
           prospects.POST("", handlers.Prospect.CreateProspect)
           prospects.GET("/:id", handlers.Prospect.GetProspect)
           prospects.PUT("/:id", handlers.Prospect.UpdateProspect)
           prospects.DELETE("/:id", handlers.Prospect.DeleteProspect)

           // Workflow triggers
           prospects.POST("/:id/apply", handlers.Prospect.SubmitApplication)
           prospects.POST("/:id/approve", handlers.Prospect.ApproveProspect)
           prospects.POST("/:id/reject", handlers.Prospect.RejectProspect)

           // Status queries
           prospects.GET("/:id/status", handlers.Prospect.GetProspectStatus)
           prospects.GET("/:id/vetting", handlers.Prospect.GetVettingStatus)
       }
   }
   ```

### Action Required

**🔴 IMPLEMENT 9 REST ENDPOINTS** (~12 hours):
1. Create ProspectHandler with 9 methods (600 lines)
2. Update route registration (50 lines)
3. Add request/response DTOs (200 lines)

**Template to Follow**:
```go
func (h *ProspectHandler) CreateProspect(c *gin.Context) {
    var req CreateProspectRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{"error": "Invalid request", "details": err.Error()})
        return
    }

    // Context already has tenant_id (set by AuthMiddleware)
    ctx := c.Request.Context()

    // Service layer handles tenant isolation
    prospect, err := h.prospectService.CreateProspect(ctx, req)
    if err != nil {
        h.logger.Error(fmt.Sprintf("Failed to create prospect: %v", err))
        c.JSON(500, gin.H{"error": "Failed to create prospect"})
        return
    }

    c.JSON(201, gin.H{
        "success": true,
        "data":    prospect,
    })
}
```

---

## Part 8: gRPC Services - ⚠️ PARTIALLY IMPLEMENTED

### Current Status
**45% implemented** - Proto definitions complete, server stubs exist, but method implementations incomplete.

### What Exists

**Proto Definitions**:
- ✅ `/proto/rental/v1/renter_service.proto` (complete)
- ✅ Generated code in `/internal/grpc/generated/proto/rental/v1/`

**Server Stubs**:
- ✅ `/internal/grpc/server/rental_renter_service.go` (550 lines)
  - 6 of 19 methods have some code
  - 13 methods return "Unimplemented"

### What's Missing

**❌ THIRTEEN gRPC Method Implementations**:

**Methods with partial code** (need repository integration):
1. `CreateProspect` - Has validation, needs persistence
2. `GetProspect` - Has framework, needs query
3. `UpdateProspectStatus` - Has validation, needs update logic

**Methods returning "Unimplemented"** (need full implementation):
4. `ListProspects`
5. `SearchProspects`
6. `GetProspectsByStatus`
7. `SubmitApplication`
8. `ApproveProspect`
9. `RejectProspect`
10. `BulkImportProspects`
11. `BulkUpdateProspectStatus`
12. `GetVettingStatus`
13. `ProcessVetting`
14. `GetConversionMetrics`
15. `GenerateRenterReport`
16. `GetRentersByProperty`

### Action Required

**🔴 COMPLETE 13 gRPC METHODS** (~35 hours):
1. Add repository/service dependencies to server struct (50 lines)
2. Implement 3 partial methods with persistence (200 lines)
3. Implement 10 unimplemented methods (2,000 lines)

**Template**:
```go
func (s *RenterManagementServer) CreateProspect(ctx context.Context, req *rentalpb.CreateProspectRequest) (*rentalpb.CreateProspectResponse, error) {
    // Extract tenant_id from gRPC context (set by interceptor)
    tenantID := getTenantIDFromContext(ctx)

    // Call application service
    serviceReq := CreateProspectRequest{
        Email:                req.Email,
        FirstName:            req.FirstName,
        LastName:             req.LastName,
        // ... map fields
    }

    prospect, err := s.prospectService.CreateProspect(ctx, serviceReq)
    if err != nil {
        return nil, status.Errorf(codes.Internal, "failed to create prospect: %v", err)
    }

    // Convert domain entity to proto
    protoProspect := convertProspectToProto(prospect)

    return &rentalpb.CreateProspectResponse{
        Prospect: protoProspect,
    }, nil
}
```

---

## Part 9: Background Jobs - ❌ MISSING

### Current Status
**0% implemented** - No background worker implementations exist.

### What's Missing

**❌ FOUR Background Worker Implementations**:

1. **BackgroundCheckHandler** (250 lines)
2. **EmploymentVerificationHandler** (250 lines)
3. **CreditCheckHandler** (200 lines)
4. **ReferenceCheckHandler** (200 lines)

See Part 6 (Event Handlers) for implementation details.

### Action Required

**🔴 IMPLEMENT 4 BACKGROUND WORKERS** (~8 hours) - Same as Part 6.

---

## Part 10: Existing Renter Migration - ❌ MISSING

### Current Status
**0% implemented** - No migration tools exist.

### What's Missing

**❌ Migration Service Implementation**:

1. **ExistingRenterMigrationService** (estimated 600 lines):
   ```go
   // File: /internal/modules/rental/application/services/existing_renter_migration_service.go
   type ExistingRenterMigrationService struct {
       renterRepo   RenterProfileRepository
       prospectRepo ProspectRepository
       vettingRepo  VettingWorkflowRepository
       eventRepo    LifecycleEventRepository
       eventBus     domain.EventBus
       logger       domain.Logger
   }

   func (s *ExistingRenterMigrationService) MigrateExistingRenter(ctx context.Context, req MigrateExistingRenterRequest) (*MigrationResult, error)
   func (s *ExistingRenterMigrationService) MigrateAllExistingRenters(ctx context.Context, tenantID domain.ID) (*BatchMigrationResult, error)
   func (s *ExistingRenterMigrationService) ValidateMigration(ctx context.Context, tenantID domain.ID) (*ValidationReport, error)
   ```

2. **Migration REST Endpoint** (optional):
   ```go
   // POST /api/v1/rental/migration/existing-renters
   func (h *MigrationHandler) MigrateExistingRenters(c *gin.Context)
   ```

### Action Required

**🟡 IMPLEMENT MIGRATION SERVICE** (~10 hours, **P2 priority**) - Can be done after core functionality is working.

---

## Summary: What Needs to Be Implemented

### Critical Blockers (Must implement first - P0)

| Component | Files | Lines | Effort | Status |
|-----------|-------|-------|--------|--------|
| **Repository Layer** | 3 files | ~1,050 | 15h | ❌ Not started |
| **Application Services** | 3 files | ~1,200 | 18h | ❌ Not started |
| **Event Handler Wiring** | 6 files | ~2,200 | 8h | ⚠️ Interfaces exist |
| **TOTAL P0** | **12 files** | **~4,450 lines** | **41 hours** | **0% complete** |

### High Priority (Core functionality - P1)

| Component | Files | Lines | Effort | Status |
|-----------|-------|-------|--------|--------|
| **REST API Handlers** | 2 files | ~850 | 12h | ❌ Not started |
| **gRPC Method Implementations** | 1 file | ~2,000 | 35h | ⚠️ 45% complete |
| **TOTAL P1** | **3 files** | **~2,850 lines** | **47 hours** | **~20% complete** |

### Medium Priority (Nice to have - P2)

| Component | Files | Lines | Effort | Status |
|-----------|-------|-------|--------|--------|
| **Migration Service** | 1 file | ~600 | 10h | ❌ Not started |
| **TOTAL P2** | **1 file** | **~600 lines** | **10 hours** | **0% complete** |

### **GRAND TOTAL**

| Priority | Files | Lines of Code | Estimated Effort | Status |
|----------|-------|---------------|------------------|--------|
| **All Missing** | **16 files** | **~7,900 lines** | **98 hours (~2.5 weeks)** | **~10% complete** |
| **MVP (P0 + P1)** | **15 files** | **~7,300 lines** | **88 hours (~2 weeks)** | **~12% complete** |

---

## Implementation Order (Recommended)

### Week 1: Foundation (P0)

1. **Day 1-2**: Implement 3 Repositories (15 hours)
   - ProspectRepository
   - VettingWorkflowRepository
   - RenterActivationRepository

2. **Day 3-4**: Implement 3 Application Services (18 hours)
   - ProspectService
   - VettingWorkflowService
   - RenterActivationService

3. **Day 5**: Wire Event Handlers to NATS (8 hours)
   - Background check handler
   - Employment verification handler
   - Credit check handler
   - Reference check handler
   - Saga coordinator
   - NATS subscriptions

### Week 2: API Layer (P1)

4. **Day 6-7**: Implement REST API (12 hours)
   - ProspectHandler with 9 endpoints
   - Route registration
   - Request/response DTOs

5. **Day 8-10**: Complete gRPC Methods (35 hours)
   - Add repository/service dependencies
   - Implement 13 missing methods
   - Test gRPC server

### Week 3: Polish & Migration (P2)

6. **Day 11**: Implement Migration Service (10 hours)
7. **Day 12-13**: Testing and bug fixes
8. **Day 14**: Documentation and deployment

---

## Key Takeaways

### ✅ What's Already Done (No work needed)
1. **Outbox Pattern** - 100% complete, production-ready
2. **Domain Layer** - 100% complete, production-ready
3. **Database Schema** - 100% complete, migrations run
4. **Proto Definitions** - 100% complete, code generated

### ❌ What Must Be Implemented (Critical)
1. **3 Repositories** - 0% complete, BLOCKING everything
2. **3 Application Services** - 0% complete, BLOCKING APIs
3. **Event Handler Wiring** - Interfaces exist, not wired to NATS
4. **9 REST Endpoints** - 0% complete
5. **13 gRPC Methods** - Stubs exist, need implementation

### 📊 Overall Progress
- **Infrastructure**: 100% complete (outbox, domain, database)
- **Business Logic**: 0% complete (repositories, services)
- **API Layer**: ~10% complete (stubs exist)
- **Event Processing**: ~30% complete (interfaces exist)

**Estimated Time to MVP**: **88 hours (2 weeks with 2 developers working full-time)**

---

**Last Updated**: October 31, 2025
**Author**: MAAGI Development Team (via Claude Code)
**Status**: Implementation Roadmap Complete
