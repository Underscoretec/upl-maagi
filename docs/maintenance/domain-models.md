# Maintenance Module Domain Models

## Overview

This document describes the domain models used in the Maintenance Module, following Domain-Driven Design (DDD) principles.

## Core Entities

### MaintenanceRequest

The MaintenanceRequest entity represents a request for maintenance work on a property.

```go
type MaintenanceRequest struct {
    // Identity
    ID       domain.ID `gorm:"type:uuid;primary_key"`
    TenantID domain.ID `gorm:"type:uuid;not null;index"`
    
    // Core Fields
    Title       string                  `gorm:"not null"`
    Description string                  `gorm:"type:text"`
    Category    MaintenanceCategory     `gorm:"not null;index"`
    Priority    MaintenancePriority     `gorm:"not null;index"`
    Status      MaintenanceRequestStatus `gorm:"not null;index"`
    
    // Property Information
    PropertyID   domain.ID  `gorm:"type:uuid;not null;index"`
    PropertyType string     `gorm:"type:varchar(50)"`
    Location     string     `gorm:"type:varchar(255)"`
    
    // Request Details
    RequestedBy        domain.ID  `gorm:"type:uuid;not null;index"`
    RequestedDate      time.Time  `gorm:"not null"`
    PreferredStartDate *time.Time
    PreferredEndDate   *time.Time
    
    // Contact Information
    ContactEmail       string `gorm:"type:varchar(255)"`
    ContactPhone       string `gorm:"type:varchar(50)"`
    AlternateContact   string `gorm:"type:varchar(255)"`
    AccessInstructions string `gorm:"type:text"`
    
    // Assignment and Approval
    AssignedTo  *domain.ID `gorm:"type:uuid;index"`
    ApprovedBy  *domain.ID `gorm:"type:uuid"`
    ApprovedAt  *time.Time
    RejectedBy  *domain.ID `gorm:"type:uuid"`
    RejectedAt  *time.Time
    RejectionReason string `gorm:"type:text"`
    
    // Work Order Reference
    WorkOrderID *domain.ID `gorm:"type:uuid;index"`
    
    // Completion Information
    CompletedAt      *time.Time
    CompletionNotes  string `gorm:"type:text"`
    ResolutionTime   *int   // in minutes
    
    // Feedback
    SatisfactionRating *int    `gorm:"check:satisfaction_rating >= 1 AND satisfaction_rating <= 5"`
    FeedbackComments   string  `gorm:"type:text"`
    FeedbackDate       *time.Time
    
    // Media
    ImageURLs   []string `gorm:"type:text[]"`
    DocumentURLs []string `gorm:"type:text[]"`
    
    // Emergency Handling
    IsEmergency        bool
    EmergencyLevel     *int `gorm:"check:emergency_level >= 1 AND emergency_level <= 5"`
    EmergencyContactedAt *time.Time
    
    // Recurring Request
    IsRecurring        bool
    RecurrencePattern  string     `gorm:"type:varchar(50)"`
    RecurrenceEndDate  *time.Time
    ParentRequestID    *domain.ID `gorm:"type:uuid"`
    
    // Warranty
    IsWarrantyClaim    bool
    WarrantyProvider   string     `gorm:"type:varchar(255)"`
    WarrantyClaimNumber string     `gorm:"type:varchar(100)"`
    OriginalWorkOrderID *domain.ID `gorm:"type:uuid"`
    
    // Metadata
    Tags         []string           `gorm:"type:text[]"`
    CustomFields map[string]interface{} `gorm:"type:jsonb"`
    Notes        string             `gorm:"type:text"`
    
    // Audit Fields
    CreatedAt time.Time
    UpdatedAt time.Time
    CreatedBy domain.ID `gorm:"type:uuid;not null"`
    UpdatedBy domain.ID `gorm:"type:uuid;not null"`
    Version   int       `gorm:"not null;default:1"`
}
```

#### Enumerations

```go
type MaintenanceCategory string

const (
    MaintenanceCategoryPlumbing      MaintenanceCategory = "plumbing"
    MaintenanceCategoryElectrical    MaintenanceCategory = "electrical"
    MaintenanceCategoryHVAC          MaintenanceCategory = "hvac"
    MaintenanceCategoryAppliance     MaintenanceCategory = "appliance"
    MaintenanceCategoryStructural    MaintenanceCategory = "structural"
    MaintenanceCategoryExterior      MaintenanceCategory = "exterior"
    MaintenanceCategoryInterior      MaintenanceCategory = "interior"
    MaintenanceCategoryLandscaping   MaintenanceCategory = "landscaping"
    MaintenanceCategoryPestControl   MaintenanceCategory = "pest_control"
    MaintenanceCategorySecurity      MaintenanceCategory = "security"
    MaintenanceCategoryCleaning      MaintenanceCategory = "cleaning"
    MaintenanceCategoryOther         MaintenanceCategory = "other"
)

type MaintenancePriority string

const (
    MaintenancePriorityLow      MaintenancePriority = "low"
    MaintenancePriorityMedium   MaintenancePriority = "medium"
    MaintenancePriorityHigh     MaintenancePriority = "high"
    MaintenancePriorityCritical MaintenancePriority = "critical"
)

type MaintenanceRequestStatus string

const (
    MaintenanceRequestStatusPending     MaintenanceRequestStatus = "pending"
    MaintenanceRequestStatusApproved    MaintenanceRequestStatus = "approved"
    MaintenanceRequestStatusRejected    MaintenanceRequestStatus = "rejected"
    MaintenanceRequestStatusAssigned    MaintenanceRequestStatus = "assigned"
    MaintenanceRequestStatusInProgress  MaintenanceRequestStatus = "in_progress"
    MaintenanceRequestStatusOnHold      MaintenanceRequestStatus = "on_hold"
    MaintenanceRequestStatusCompleted   MaintenanceRequestStatus = "completed"
    MaintenanceRequestStatusCancelled   MaintenanceRequestStatus = "cancelled"
)
```

#### Business Rules

```go
// Domain methods
func (m *MaintenanceRequest) Approve(approverID domain.ID) error {
    if m.Status != MaintenanceRequestStatusPending {
        return ErrInvalidStatusTransition
    }
    
    m.Status = MaintenanceRequestStatusApproved
    m.ApprovedBy = &approverID
    m.ApprovedAt = timePtr(time.Now())
    return nil
}

func (m *MaintenanceRequest) Reject(rejectorID domain.ID, reason string) error {
    if m.Status != MaintenanceRequestStatusPending {
        return ErrInvalidStatusTransition
    }
    
    m.Status = MaintenanceRequestStatusRejected
    m.RejectedBy = &rejectorID
    m.RejectedAt = timePtr(time.Now())
    m.RejectionReason = reason
    return nil
}

func (m *MaintenanceRequest) AssignTo(assigneeID domain.ID) error {
    if m.Status != MaintenanceRequestStatusApproved {
        return ErrMustBeApprovedBeforeAssignment
    }
    
    m.Status = MaintenanceRequestStatusAssigned
    m.AssignedTo = &assigneeID
    return nil
}

func (m *MaintenanceRequest) MarkInProgress() error {
    if m.Status != MaintenanceRequestStatusAssigned {
        return ErrMustBeAssignedBeforeProgress
    }
    
    m.Status = MaintenanceRequestStatusInProgress
    return nil
}

func (m *MaintenanceRequest) Complete(notes string) error {
    if m.Status != MaintenanceRequestStatusInProgress {
        return ErrMustBeInProgressBeforeCompletion
    }
    
    m.Status = MaintenanceRequestStatusCompleted
    m.CompletedAt = timePtr(time.Now())
    m.CompletionNotes = notes
    
    if m.RequestedDate.IsZero() {
        m.ResolutionTime = intPtr(0)
    } else {
        duration := time.Since(m.RequestedDate)
        m.ResolutionTime = intPtr(int(duration.Minutes()))
    }
    
    return nil
}

func (m *MaintenanceRequest) SetSatisfactionRating(rating int, comments string) error {
    if m.Status != MaintenanceRequestStatusCompleted {
        return ErrCannotRateIncompleteRequest
    }
    
    if rating < 1 || rating > 5 {
        return ErrInvalidRating
    }
    
    m.SatisfactionRating = &rating
    m.FeedbackComments = comments
    m.FeedbackDate = timePtr(time.Now())
    return nil
}
```

### WorkOrder

The WorkOrder entity represents the actual work to be performed.

```go
type WorkOrder struct {
    // Identity
    ID       domain.ID `gorm:"type:uuid;primary_key"`
    TenantID domain.ID `gorm:"type:uuid;not null;index"`
    
    // Work Order Number (auto-generated)
    WorkOrderNumber string `gorm:"unique;not null"`
    
    // Reference to Maintenance Request
    MaintenanceRequestID domain.ID `gorm:"type:uuid;not null;index"`
    
    // Core Fields
    Title       string              `gorm:"not null"`
    Description string              `gorm:"type:text"`
    Type        WorkOrderType       `gorm:"not null;index"`
    Category    MaintenanceCategory `gorm:"not null;index"`
    Priority    MaintenancePriority `gorm:"not null;index"`
    Status      WorkOrderStatus     `gorm:"not null;index"`
    
    // Property Information
    PropertyID domain.ID `gorm:"type:uuid;not null;index"`
    Location   string    `gorm:"type:varchar(255)"`
    
    // Assignment
    AssignedContractorID *domain.ID `gorm:"type:uuid;index"`
    AssignedTechnicianID *domain.ID `gorm:"type:uuid;index"`
    AssignedBy           *domain.ID `gorm:"type:uuid"`
    AssignedAt           *time.Time
    
    // Scheduling
    ScheduledStartDate *time.Time `gorm:"index"`
    ScheduledEndDate   *time.Time `gorm:"index"`
    EstimatedDuration  int        // in minutes
    
    // Actual Timeline
    ActualStartDate *time.Time
    ActualEndDate   *time.Time
    ActualDuration  int // in minutes
    
    // Cost Information
    EstimatedCost    domain.Money `gorm:"embedded;embeddedPrefix:estimated_cost_"`
    ActualCost       *domain.Money `gorm:"embedded;embeddedPrefix:actual_cost_"`
    BudgetApproved   bool
    BudgetApprovedBy *domain.ID `gorm:"type:uuid"`
    BudgetApprovedAt *time.Time
    
    // Materials and Parts
    RequiredParts []Part     `gorm:"type:jsonb"`
    UsedParts     []Part     `gorm:"type:jsonb"`
    MaterialsCost *domain.Money `gorm:"embedded;embeddedPrefix:materials_cost_"`
    LaborCost     *domain.Money `gorm:"embedded;embeddedPrefix:labor_cost_"`
    
    // Work Details
    WorkPerformed      string   `gorm:"type:text"`
    IssuesFound        string   `gorm:"type:text"`
    RecommendedActions string   `gorm:"type:text"`
    RequiredSkills     []string `gorm:"type:text[]"`
    RequiredTools      []string `gorm:"type:text[]"`
    SafetyRequirements []string `gorm:"type:text[]"`
    
    // Completion Information
    CompletedBy        *domain.ID `gorm:"type:uuid"`
    CompletionNotes    string     `gorm:"type:text"`
    CompletionPhotos   []string   `gorm:"type:text[]"`
    RequiresFollowUp   bool
    FollowUpDate       *time.Time
    FollowUpNotes      string     `gorm:"type:text"`
    
    // Quality Control
    QualityCheckedBy    *domain.ID `gorm:"type:uuid"`
    QualityCheckedAt    *time.Time
    QualityCheckPassed  bool
    QualityCheckNotes   string `gorm:"type:text"`
    QualityRating       *int   `gorm:"check:quality_rating >= 1 AND quality_rating <= 5"`
    RequiresRework      bool
    ReworkNotes         string `gorm:"type:text"`
    
    // Recurring Work Order
    IsRecurring          bool
    RecurrencePattern    RecurrencePattern `gorm:"type:varchar(50)"`
    RecurrenceInterval   int
    RecurrenceEndDate    *time.Time
    ParentWorkOrderID    *domain.ID `gorm:"type:uuid"`
    NextScheduledDate    *time.Time
    
    // Preventive Maintenance
    IsPreventive              bool
    PreventiveScheduleID      *domain.ID `gorm:"type:uuid"`
    ChecklistItems            []ChecklistItem `gorm:"type:jsonb"`
    ChecklistCompletionStatus map[string]bool `gorm:"type:jsonb"`
    
    // Warranty Information
    WarrantyWork      bool
    WarrantyProvider  string     `gorm:"type:varchar(255)"`
    WarrantyClaimID   string     `gorm:"type:varchar(100)"`
    WarrantyStartDate *time.Time
    WarrantyEndDate   *time.Time
    WarrantyPeriod    int        // in days
    
    // External References
    ExternalRefNumber  string `gorm:"type:varchar(100)"`
    InvoiceNumber      string `gorm:"type:varchar(100)"`
    PurchaseOrderNumber string `gorm:"type:varchar(100)"`
    
    // Metadata
    Tags         []string               `gorm:"type:text[]"`
    CustomFields map[string]interface{} `gorm:"type:jsonb"`
    Notes        string                 `gorm:"type:text"`
    
    // Audit Fields
    CreatedAt time.Time
    UpdatedAt time.Time
    CreatedBy domain.ID `gorm:"type:uuid;not null"`
    UpdatedBy domain.ID `gorm:"type:uuid;not null"`
    Version   int       `gorm:"not null;default:1"`
}
```

#### Value Objects

```go
type Part struct {
    Name        string       `json:"name"`
    Description string       `json:"description"`
    SKU         string       `json:"sku"`
    Quantity    int          `json:"quantity"`
    UnitCost    domain.Money `json:"unit_cost"`
    TotalCost   domain.Money `json:"total_cost"`
    Supplier    string       `json:"supplier"`
}

type ChecklistItem struct {
    ID          string    `json:"id"`
    Description string    `json:"description"`
    Required    bool      `json:"required"`
    Completed   bool      `json:"completed"`
    CompletedAt *time.Time `json:"completed_at"`
    CompletedBy *domain.ID `json:"completed_by"`
    Notes       string    `json:"notes"`
}

type RecurrencePattern string

const (
    RecurrencePatternDaily    RecurrencePattern = "daily"
    RecurrencePatternWeekly   RecurrencePattern = "weekly"
    RecurrencePatternBiweekly RecurrencePattern = "biweekly"
    RecurrencePatternMonthly  RecurrencePattern = "monthly"
    RecurrencePatternQuarterly RecurrencePattern = "quarterly"
    RecurrencePatternAnnually RecurrencePattern = "annually"
)

type WorkOrderType string

const (
    WorkOrderTypeRepair      WorkOrderType = "repair"
    WorkOrderTypePreventive  WorkOrderType = "preventive"
    WorkOrderTypeInspection  WorkOrderType = "inspection"
    WorkOrderTypeInstallation WorkOrderType = "installation"
    WorkOrderTypeReplacement WorkOrderType = "replacement"
    WorkOrderTypeEmergency   WorkOrderType = "emergency"
)

type WorkOrderStatus string

const (
    WorkOrderStatusPending    WorkOrderStatus = "pending"
    WorkOrderStatusAssigned   WorkOrderStatus = "assigned"
    WorkOrderStatusScheduled  WorkOrderStatus = "scheduled"
    WorkOrderStatusInProgress WorkOrderStatus = "in_progress"
    WorkOrderStatusOnHold     WorkOrderStatus = "on_hold"
    WorkOrderStatusCompleted  WorkOrderStatus = "completed"
    WorkOrderStatusCancelled  WorkOrderStatus = "cancelled"
)
```

### Contractor

The Contractor entity represents service providers.

```go
type Contractor struct {
    // Identity
    ID       domain.ID `gorm:"type:uuid;primary_key"`
    TenantID domain.ID `gorm:"type:uuid;not null;index"`
    
    // Basic Information
    CompanyName     string `gorm:"not null;index"`
    TradeName       string
    RegistrationNumber string `gorm:"unique"`
    TaxID           string `gorm:"unique"`
    
    // Contact Information
    ContactPerson string       `gorm:"not null"`
    Email         string       `gorm:"not null;unique"`
    Phone         string       `gorm:"not null"`
    AlternatePhone string
    Website       string
    Address       domain.Address `gorm:"embedded;embeddedPrefix:address_"`
    
    // Service Information
    Specialties        []string `gorm:"type:text[]"`
    ServiceAreas       []string `gorm:"type:text[]"`
    EmergencyAvailable bool
    Available24x7      bool
    ResponseTime       int      // average response time in hours
    
    // Certifications and Licenses
    Certifications []Certification `gorm:"type:jsonb"`
    Licenses       []License       `gorm:"type:jsonb"`
    
    // Insurance Information
    Insurance InsuranceInfo `gorm:"type:jsonb"`
    
    // Financial Information
    HourlyRate      domain.Money `gorm:"embedded;embeddedPrefix:hourly_rate_"`
    MinimumCharge   domain.Money `gorm:"embedded;embeddedPrefix:minimum_charge_"`
    PaymentTerms    string
    BankAccount     BankAccountInfo `gorm:"type:jsonb"`
    
    // Performance Metrics
    Rating              float64 `gorm:"default:0"`
    TotalJobs           int     `gorm:"default:0"`
    CompletedJobs       int     `gorm:"default:0"`
    OnTimeCompletion    float64 `gorm:"default:0"`
    AverageResponseTime int     // in hours
    CustomerSatisfaction float64 `gorm:"default:0"`
    
    // Status and Availability
    Status          ContractorStatus `gorm:"not null;index"`
    AvailableFrom   *time.Time
    AvailableUntil  *time.Time
    WorkingHours    WorkingHours `gorm:"type:jsonb"`
    BlackoutDates   []DateRange  `gorm:"type:jsonb"`
    MaxConcurrentJobs int
    CurrentJobCount int
    
    // Compliance and Documentation
    BackgroundCheckDate    *time.Time
    BackgroundCheckPassed  bool
    DrugTestDate          *time.Time
    DrugTestPassed        bool
    SafetyTrainingDate    *time.Time
    SafetyScore           float64
    ComplianceDocuments   []Document `gorm:"type:jsonb"`
    
    // Suspension Information
    IsSuspended       bool
    SuspensionReason  string
    SuspendedAt       *time.Time
    SuspendedBy       *domain.ID `gorm:"type:uuid"`
    SuspensionEndDate *time.Time
    
    // Blacklist Information
    IsBlacklisted     bool
    BlacklistReason   string
    BlacklistedAt     *time.Time
    BlacklistedBy     *domain.ID `gorm:"type:uuid"`
    
    // Preferences and Settings
    PreferredCategories []MaintenanceCategory `gorm:"type:text[]"`
    MaxTravelDistance   int // in kilometers
    MinJobValue         domain.Money `gorm:"embedded;embeddedPrefix:min_job_value_"`
    AutoAssignEnabled   bool
    NotificationPreferences NotificationPreferences `gorm:"type:jsonb"`
    
    // Integration
    ExternalID        string `gorm:"type:varchar(100);index"`
    IntegrationSource string `gorm:"type:varchar(50)"`
    
    // Metadata
    Tags         []string               `gorm:"type:text[]"`
    CustomFields map[string]interface{} `gorm:"type:jsonb"`
    Notes        string                 `gorm:"type:text"`
    
    // Audit Fields
    CreatedAt    time.Time
    UpdatedAt    time.Time
    CreatedBy    domain.ID `gorm:"type:uuid;not null"`
    UpdatedBy    domain.ID `gorm:"type:uuid;not null"`
    Version      int       `gorm:"not null;default:1"`
    OnboardedAt  *time.Time
    OnboardedBy  *domain.ID `gorm:"type:uuid"`
    LastActiveAt *time.Time
}
```

#### Value Objects for Contractor

```go
type Certification struct {
    Name        string    `json:"name"`
    Issuer      string    `json:"issuer"`
    Number      string    `json:"number"`
    IssueDate   time.Time `json:"issue_date"`
    ExpiryDate  time.Time `json:"expiry_date"`
    DocumentURL string    `json:"document_url"`
    Verified    bool      `json:"verified"`
    VerifiedAt  *time.Time `json:"verified_at"`
}

type License struct {
    Type        string    `json:"type"`
    Number      string    `json:"number"`
    Issuer      string    `json:"issuer"`
    State       string    `json:"state"`
    IssueDate   time.Time `json:"issue_date"`
    ExpiryDate  time.Time `json:"expiry_date"`
    DocumentURL string    `json:"document_url"`
    Verified    bool      `json:"verified"`
}

type InsuranceInfo struct {
    Provider        string       `json:"provider"`
    PolicyNumber    string       `json:"policy_number"`
    Type            string       `json:"type"` // general_liability, professional, workers_comp
    CoverageAmount  domain.Money `json:"coverage_amount"`
    EffectiveDate   time.Time    `json:"effective_date"`
    ExpiryDate      time.Time    `json:"expiry_date"`
    DocumentURL     string       `json:"document_url"`
    Verified        bool         `json:"verified"`
}

type BankAccountInfo struct {
    BankName      string `json:"bank_name"`
    AccountName   string `json:"account_name"`
    AccountNumber string `json:"account_number"`
    RoutingNumber string `json:"routing_number"`
    SwiftCode     string `json:"swift_code"`
    IBAN          string `json:"iban"`
}

type WorkingHours struct {
    Monday    *DaySchedule `json:"monday"`
    Tuesday   *DaySchedule `json:"tuesday"`
    Wednesday *DaySchedule `json:"wednesday"`
    Thursday  *DaySchedule `json:"thursday"`
    Friday    *DaySchedule `json:"friday"`
    Saturday  *DaySchedule `json:"saturday"`
    Sunday    *DaySchedule `json:"sunday"`
}

type DaySchedule struct {
    Start string `json:"start"` // "09:00"
    End   string `json:"end"`   // "17:00"
    Break *TimeRange `json:"break,omitempty"`
}

type TimeRange struct {
    Start string `json:"start"`
    End   string `json:"end"`
}

type DateRange struct {
    Start time.Time `json:"start"`
    End   time.Time `json:"end"`
    Reason string   `json:"reason"`
}

type Document struct {
    Type        string    `json:"type"`
    Name        string    `json:"name"`
    URL         string    `json:"url"`
    UploadedAt  time.Time `json:"uploaded_at"`
    ExpiryDate  *time.Time `json:"expiry_date"`
    Verified    bool      `json:"verified"`
}

type NotificationPreferences struct {
    EmailEnabled    bool     `json:"email_enabled"`
    SMSEnabled      bool     `json:"sms_enabled"`
    PushEnabled     bool     `json:"push_enabled"`
    PreferredMethod string   `json:"preferred_method"`
    EmailAddresses  []string `json:"email_addresses"`
    PhoneNumbers    []string `json:"phone_numbers"`
}

type ContractorStatus string

const (
    ContractorStatusActive      ContractorStatus = "active"
    ContractorStatusInactive    ContractorStatus = "inactive"
    ContractorStatusSuspended   ContractorStatus = "suspended"
    ContractorStatusBlacklisted ContractorStatus = "blacklisted"
    ContractorStatusOnboarding  ContractorStatus = "onboarding"
)
```

## Domain Services

### MaintenanceRequestService

```go
type MaintenanceRequestService struct {
    repo           MaintenanceRequestRepository
    workOrderRepo  WorkOrderRepository
    eventPublisher EventPublisher
}

// Core business logic methods
func (s *MaintenanceRequestService) CreateMaintenanceRequest(...)
func (s *MaintenanceRequestService) ApproveRequest(...)
func (s *MaintenanceRequestService) RejectRequest(...)
func (s *MaintenanceRequestService) AssignRequest(...)
func (s *MaintenanceRequestService) CompleteRequest(...)
func (s *MaintenanceRequestService) SetSatisfactionRating(...)
```

### WorkOrderService

```go
type WorkOrderService struct {
    repo                   WorkOrderRepository
    maintenanceRequestRepo MaintenanceRequestRepository
    contractorRepo         ContractorRepository
    eventPublisher         EventPublisher
}

// Core business logic methods
func (s *WorkOrderService) CreateWorkOrder(...)
func (s *WorkOrderService) AssignWorkOrder(...)
func (s *WorkOrderService) ScheduleWorkOrder(...)
func (s *WorkOrderService) StartWorkOrder(...)
func (s *WorkOrderService) CompleteWorkOrder(...)
func (s *WorkOrderService) ApproveBudget(...)
```

### ContractorService

```go
type ContractorService struct {
    repo           ContractorRepository
    eventPublisher EventPublisher
}

// Core business logic methods
func (s *ContractorService) RegisterContractor(...)
func (s *ContractorService) UpdateContractor(...)
func (s *ContractorService) ActivateContractor(...)
func (s *ContractorService) SuspendContractor(...)
func (s *ContractorService) BlacklistContractor(...)
func (s *ContractorService) UpdateRating(...)
```

## Repository Interfaces

### MaintenanceRequestRepository

```go
type MaintenanceRequestRepository interface {
    // Basic CRUD
    Create(ctx context.Context, request *MaintenanceRequest) error
    GetByID(ctx context.Context, id domain.ID) (*MaintenanceRequest, error)
    Update(ctx context.Context, request *MaintenanceRequest) error
    Delete(ctx context.Context, id domain.ID) error
    
    // Queries
    FindByProperty(ctx context.Context, propertyID, tenantID domain.ID) ([]*MaintenanceRequest, error)
    FindByStatus(ctx context.Context, status MaintenanceRequestStatus, tenantID domain.ID) ([]*MaintenanceRequest, error)
    FindByPriority(ctx context.Context, priority MaintenancePriority, tenantID domain.ID) ([]*MaintenanceRequest, error)
    FindPendingRequests(ctx context.Context, tenantID domain.ID) ([]*MaintenanceRequest, error)
    FindEmergencyRequests(ctx context.Context, tenantID domain.ID) ([]*MaintenanceRequest, error)
    FindOverdueRequests(ctx context.Context, tenantID domain.ID) ([]*MaintenanceRequest, error)
    
    // Additional repository methods...
}
```

## Domain Events

```go
// MaintenanceRequestCreatedEvent is published when a new request is created
type MaintenanceRequestCreatedEvent struct {
    RequestID   domain.ID           `json:"request_id"`
    TenantID    domain.ID           `json:"tenant_id"`
    PropertyID  domain.ID           `json:"property_id"`
    Category    MaintenanceCategory `json:"category"`
    Priority    MaintenancePriority `json:"priority"`
    IsEmergency bool                `json:"is_emergency"`
    CreatedBy   domain.ID           `json:"created_by"`
    CreatedAt   time.Time           `json:"created_at"`
}

// WorkOrderCompletedEvent is published when a work order is completed
type WorkOrderCompletedEvent struct {
    WorkOrderID   domain.ID    `json:"work_order_id"`
    RequestID     domain.ID    `json:"request_id"`
    PropertyID    domain.ID    `json:"property_id"`
    ContractorID  domain.ID    `json:"contractor_id"`
    CompletedBy   domain.ID    `json:"completed_by"`
    CompletedAt   time.Time    `json:"completed_at"`
    ActualCost    domain.Money `json:"actual_cost"`
    QualityRating *int         `json:"quality_rating"`
}

// ContractorPerformanceAlertEvent is published when contractor performance issues are detected
type ContractorPerformanceAlertEvent struct {
    ContractorID  domain.ID `json:"contractor_id"`
    AlertType     string    `json:"alert_type"`
    Metric        string    `json:"metric"`
    CurrentValue  float64   `json:"current_value"`
    Threshold     float64   `json:"threshold"`
    Message       string    `json:"message"`
    Timestamp     time.Time `json:"timestamp"`
}
```

## Aggregate Boundaries

### MaintenanceRequest Aggregate

- **Root**: MaintenanceRequest
- **Entities**: None (MaintenanceRequest is self-contained)
- **Value Objects**: ContactInfo, Location, EmergencyInfo
- **Invariants**:
  - A request must be approved before work order creation
  - Only completed requests can be rated
  - Emergency requests bypass approval

### WorkOrder Aggregate

- **Root**: WorkOrder
- **Entities**: None
- **Value Objects**: Part, ChecklistItem, ScheduleInfo
- **Invariants**:
  - Budget must be approved for high-value work orders
  - Work order must be assigned before scheduling
  - Quality check required for certain categories

### Contractor Aggregate

- **Root**: Contractor
- **Entities**: None
- **Value Objects**: Certification, License, Insurance, WorkingHours
- **Invariants**:
  - Active contractors must have valid insurance
  - Suspended contractors cannot be assigned new work
  - Certifications must be valid for specialized work

## Business Rules

### Request Approval Rules

```go
func (r *MaintenanceRequest) RequiresApproval() bool {
    // Emergency requests don't require approval
    if r.IsEmergency {
        return false
    }
    
    // High priority requests may bypass approval based on configuration
    if r.Priority == MaintenancePriorityCritical {
        return false // or check configuration
    }
    
    // All other requests require approval
    return true
}
```

### Work Order Assignment Rules

```go
func (w *WorkOrder) CanBeAssignedTo(contractor *Contractor) error {
    // Check contractor status
    if contractor.Status != ContractorStatusActive {
        return ErrContractorNotActive
    }
    
    // Check required skills
    for _, skill := range w.RequiredSkills {
        if !contractor.HasSkill(skill) {
            return ErrContractorLacksRequiredSkill
        }
    }
    
    // Check service area
    if !contractor.ServicesArea(w.PropertyLocation) {
        return ErrContractorDoesNotServiceArea
    }
    
    // Check availability
    if !contractor.IsAvailable(w.ScheduledStartDate, w.ScheduledEndDate) {
        return ErrContractorNotAvailable
    }
    
    return nil
}
```

### Cost Validation Rules

```go
func (w *WorkOrder) ValidateCost() error {
    // Check if actual cost exceeds estimated by threshold
    if w.ActualCost != nil && w.EstimatedCost.Amount > 0 {
        variance := float64(w.ActualCost.Amount - w.EstimatedCost.Amount)
        percentageVariance := (variance / float64(w.EstimatedCost.Amount)) * 100
        
        if percentageVariance > 20 { // 20% threshold
            return ErrCostExceedsThreshold
        }
    }
    
    return nil
}
```

## Validation Rules

### MaintenanceRequest Validation

```go
func (r *MaintenanceRequest) Validate() error {
    if r.Title == "" {
        return ErrTitleRequired
    }
    
    if len(r.Title) > 255 {
        return ErrTitleTooLong
    }
    
    if r.Category == "" {
        return ErrCategoryRequired
    }
    
    if !IsValidCategory(r.Category) {
        return ErrInvalidCategory
    }
    
    if r.Priority == "" {
        return ErrPriorityRequired
    }
    
    if !IsValidPriority(r.Priority) {
        return ErrInvalidPriority
    }
    
    if r.PropertyID.IsEmpty() {
        return ErrPropertyRequired
    }
    
    if r.ContactEmail != "" && !IsValidEmail(r.ContactEmail) {
        return ErrInvalidEmail
    }
    
    if r.ContactPhone != "" && !IsValidPhone(r.ContactPhone) {
        return ErrInvalidPhone
    }
    
    return nil
}
```

## Domain Errors

```go
var (
    // Request errors
    ErrRequestNotFound             = errors.New("maintenance request not found")
    ErrInvalidStatusTransition     = errors.New("invalid status transition")
    ErrMustBeApprovedBeforeAssignment = errors.New("request must be approved before assignment")
    ErrCannotRateIncompleteRequest = errors.New("cannot rate incomplete request")
    
    // Work order errors
    ErrWorkOrderNotFound          = errors.New("work order not found")
    ErrMustBeAssignedBeforeProgress = errors.New("work order must be assigned before starting")
    ErrCostExceedsThreshold       = errors.New("actual cost exceeds threshold")
    ErrBudgetNotApproved          = errors.New("budget not approved")
    
    // Contractor errors
    ErrContractorNotFound         = errors.New("contractor not found")
    ErrContractorNotActive        = errors.New("contractor is not active")
    ErrContractorLacksRequiredSkill = errors.New("contractor lacks required skill")
    ErrContractorNotAvailable     = errors.New("contractor is not available")
    
    // Validation errors
    ErrTitleRequired    = errors.New("title is required")
    ErrCategoryRequired = errors.New("category is required")
    ErrPriorityRequired = errors.New("priority is required")
    ErrPropertyRequired = errors.New("property is required")
    ErrInvalidEmail     = errors.New("invalid email format")
    ErrInvalidPhone     = errors.New("invalid phone format")
    ErrInvalidRating    = errors.New("rating must be between 1 and 5")
)
```