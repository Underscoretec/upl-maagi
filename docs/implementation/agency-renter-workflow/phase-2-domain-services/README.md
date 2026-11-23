# Phase 2: Domain Models and Services

This phase implements the Go domain models, application services, and event handlers for the Agency Renter Workflow system.

## Phase Overview

### Goals
1. **Domain Models**: Create rich domain entities for the new workflow
2. **Application Services**: Implement business logic and orchestration
3. **Event Handlers**: Add NATS event-driven architecture
4. **Repository Implementations**: Database access layer updates
5. **Service Integration**: Cross-module communication patterns

### Architecture Alignment
- **Domain-Driven Design**: Following existing MAAGI patterns
- **Clean Architecture**: Proper layer separation and dependencies
- **Event-Driven**: NATS integration for workflow orchestration
- **Security-First**: Comprehensive validation and audit logging

## Implementation Structure

### Domain Entities (internal/modules/rental/domain/)
1. **`Prospect`** - Core prospect entity with lifecycle management
2. **`RenterProfile`** - Updated renter entity (renamed from TenantProfile)  
3. **`RenterActivation`** - Passwordless activation security entity
4. **`VettingWorkflow`** - Automated verification process entity
5. **`BulkImportJob`** - Batch operation management entity

### Application Services (internal/modules/rental/application/services/)
1. **`ProspectManagementService`** - Prospect lifecycle orchestration
2. **`RenterActivationService`** - Secure onboarding workflows
3. **`BulkImportService`** - High-volume import operations
4. **`VettingOrchestrationService`** - Automated verification coordination
5. **`CrossModuleIntegrationService`** - Inter-module communication

### Repository Layer (internal/modules/rental/infrastructure/repositories/)
1. **`ProspectRepository`** - Database access for prospects
2. **`RenterActivationRepository`** - Activation code management
3. **`VettingWorkflowRepository`** - Vetting process data access
4. **`BulkImportJobRepository`** - Import operation tracking
5. **`RenterProfileRepository`** - Updated renter profile access

### Event Handlers (internal/modules/rental/infrastructure/events/)
1. **`ProspectLifecycleEventHandler`** - Status transition events
2. **`ActivationEventHandler`** - Security and notification events
3. **`BulkImportEventHandler`** - Import progress and completion events
4. **`CrossModuleEventHandler`** - Inter-module communication events

## Domain Model Specifications

### Prospect Entity
```go
type Prospect struct {
    // Core Identity
    ID           domain.ID
    TenantID     domain.ID  // Organization ID
    
    // Basic Information
    Email        domain.EmailAddress
    FirstName    string
    LastName     string
    PhoneNumber  domain.PhoneNumber
    
    // Lifecycle Management
    Status       ProspectStatus
    StatusHistory []StatusTransition
    
    // Interest and Preferences  
    InterestedProperties []domain.ID
    DesiredMoveDate     *time.Time
    BudgetRange        MoneyRange
    
    // Application Data (populated during vetting)
    PersonalInfo    PersonalInformation
    EmploymentInfo  EmploymentInformation
    References      []Reference
    Documents       []Document
    
    // Audit and Metadata
    CreatedAt    time.Time
    CreatedBy    domain.ID
    UpdatedAt    time.Time
    UpdatedBy    *domain.ID
    Metadata     domain.JSONMap
}
```

### RenterActivation Entity
```go
type RenterActivation struct {
    // Core Identity
    ID                domain.ID
    RenterProfileID   domain.ID
    UserID           domain.ID
    TenantID         domain.ID
    
    // Security
    ActivationCodeHash string // bcrypt hashed
    ExpiresAt          time.Time
    MaxAttempts        int
    AttemptCount       int
    
    // Status and Results
    Status        ActivationStatus
    ActivatedAt   *time.Time
    ActivationIP  net.IP
    UserAgent     string
    
    // Security Tracking
    SecurityEvents []SecurityEvent
    RiskScore      int
    
    // Audit
    CreatedAt time.Time
    CreatedBy domain.ID
}
```

## Service Implementation Patterns

### Prospect Management Service
```go
type ProspectManagementService struct {
    prospectRepo     ProspectRepository
    vettingRepo      VettingWorkflowRepository  
    userService      UserManagementServiceClient // gRPC
    propertyService  PropertyServiceClient       // gRPC
    eventBus         EventBus                   // NATS
    validator        ProspectValidator
}

// Core Methods
func (s *ProspectManagementService) CreateProspect(ctx context.Context, req CreateProspectRequest) (*Prospect, error)
func (s *ProspectManagementService) SubmitApplication(ctx context.Context, prospectID domain.ID, app Application) error
func (s *ProspectManagementService) ProcessVetting(ctx context.Context, prospectID domain.ID) (*VettingWorkflow, error)
func (s *ProspectManagementService) ApproveProspect(ctx context.Context, prospectID domain.ID, decision ApprovalDecision) error
func (s *ProspectManagementService) ConvertToRenter(ctx context.Context, prospectID domain.ID) (*RenterProfile, error)
```

### Cross-Module Integration Patterns
```go
type CrossModuleIntegrationService struct {
    userServiceClient    UserManagementServiceClient
    propertyServiceClient PropertyServiceClient  
    paymentServiceClient  PaymentServiceClient
    eventBus             EventBus
    logger               Logger
}

// User Management Integration
func (s *CrossModuleIntegrationService) CreateRenterUser(ctx context.Context, prospect *Prospect) (*User, error)
func (s *CrossModuleIntegrationService) AssignRenterRole(ctx context.Context, userID domain.ID) error

// Property Module Integration  
func (s *CrossModuleIntegrationService) ValidatePropertyAvailability(ctx context.Context, propertyID domain.ID, dates DateRange) error
func (s *CrossModuleIntegrationService) ReserveProperty(ctx context.Context, propertyID domain.ID, renterID domain.ID) error

// Payment Module Integration
func (s *CrossModuleIntegrationService) SetupPaymentSchedule(ctx context.Context, leaseID domain.ID, renterID domain.ID) error
```

## Event-Driven Architecture

### NATS Event Types
```go
const (
    // Prospect Lifecycle Events
    EventProspectCreated           = "rental.prospect.created"
    EventApplicationSubmitted      = "rental.application.submitted"
    EventVettingStarted           = "rental.vetting.started"
    EventVettingCompleted         = "rental.vetting.completed"
    EventProspectApproved         = "rental.prospect.approved"
    EventProspectRejected         = "rental.prospect.rejected"
    EventProspectConvertedToRenter = "rental.prospect.converted"
    
    // Activation Events
    EventActivationCodeCreated     = "rental.activation.created"
    EventActivationAttempted       = "rental.activation.attempted"
    EventActivationSuccessful      = "rental.activation.successful"
    EventActivationFailed          = "rental.activation.failed"
    EventActivationExpired         = "rental.activation.expired"
    
    // Bulk Import Events
    EventBulkImportStarted         = "rental.bulk_import.started"
    EventBulkImportProgress        = "rental.bulk_import.progress"
    EventBulkImportCompleted       = "rental.bulk_import.completed"
    EventBulkImportFailed          = "rental.bulk_import.failed"
)
```

### Event Handler Implementation
```go
type ProspectLifecycleEventHandler struct {
    prospectService    ProspectManagementService
    activationService  RenterActivationService
    notificationService NotificationServiceClient
    logger            Logger
}

func (h *ProspectLifecycleEventHandler) HandleProspectCreated(ctx context.Context, event ProspectCreatedEvent) error {
    // Send welcome email
    // Create initial vetting workflow
    // Notify agency of new prospect
}

func (h *ProspectLifecycleEventHandler) HandleApplicationSubmitted(ctx context.Context, event ApplicationSubmittedEvent) error {
    // Start automated vetting processes
    // Update prospect status
    // Notify relevant parties
}
```

## Repository Implementation Patterns

### Following Existing MAAGI Patterns
- **Interface-first design**: Repository interfaces in domain layer
- **PostgreSQL integration**: Using existing database connection patterns
- **Transaction support**: Proper transaction boundary management
- **Error handling**: Consistent error types and logging
- **Performance optimization**: Efficient queries with proper indexing

### Example Repository Structure
```go
type PostgreSQLProspectRepository struct {
    db     *sql.DB
    logger Logger
}

func (r *PostgreSQLProspectRepository) Create(ctx context.Context, prospect *Prospect) error
func (r *PostgreSQLProspectRepository) GetByID(ctx context.Context, id domain.ID) (*Prospect, error)
func (r *PostgreSQLProspectRepository) Update(ctx context.Context, prospect *Prospect) error
func (r *PostgreSQLProspectRepository) FindByTenantIDAndStatus(ctx context.Context, tenantID domain.ID, status ProspectStatus) ([]*Prospect, error)
func (r *PostgreSQLProspectRepository) FindByEmail(ctx context.Context, tenantID domain.ID, email string) (*Prospect, error)
```

## Security Implementation

### Activation Code Security
- **bcrypt hashing**: Cost factor 12 for strong security
- **Cryptographically secure random generation**: 256-bit entropy
- **Rate limiting**: Attempt counting and IP tracking
- **Audit logging**: Comprehensive security event recording

### Cross-Module Security
- **gRPC authentication**: Service-to-service token validation
- **Tenant isolation**: All queries filtered by tenant ID
- **Role-based access**: Integration with existing RBAC system
- **Input validation**: Comprehensive request validation

## Testing Strategy

### Unit Tests
- **Domain entity validation**: Business rule enforcement
- **Service method testing**: Core business logic validation
- **Repository testing**: Database interaction verification
- **Event handler testing**: Event processing validation

### Integration Tests
- **Database integration**: Repository integration with TestContainers
- **gRPC integration**: Service-to-service communication testing
- **NATS integration**: Event publishing and handling testing
- **Cross-module integration**: End-to-end workflow testing

---

**Phase Status**: Ready for Implementation  
**Estimated Duration**: 1-2 weeks  
**Dependencies**: Phase 1 database migrations completed  
**Key Risk**: Cross-module integration complexity