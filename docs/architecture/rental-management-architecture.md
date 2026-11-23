# Rental Management Module - Architecture & Design Document

**Version**: 2.0  
**Date**: 2025-09-13  
**Status**: 🟢 ACTIVE  
**Authors**: MAAGI Architecture Team

## 📋 Table of Contents

1. [Executive Summary](#executive-summary)
2. [System Architecture](#system-architecture)
3. [Domain-Driven Design Architecture](#domain-driven-design-architecture)
4. [Core Domain Models](#core-domain-models)
5. [Data Model & ERD](#data-model--erd)
6. [Key Architectural Patterns](#key-architectural-patterns)
7. [Business Workflows](#business-workflows)
8. [Event-Driven Architecture](#event-driven-architecture)
9. [Security & Multi-Tenancy](#security--multi-tenancy)
10. [gRPC Service Architecture](#grpc-service-architecture)
11. [Integration Architecture](#integration-architecture)
12. [Performance & Scalability](#performance--scalability)
13. [Testing Strategy](#testing-strategy)
14. [Monitoring & Observability](#monitoring--observability)

## Executive Summary

The MAAGI Rental Management Module implements a comprehensive property rental system designed for multi-tenant real estate operations in Senegal and West Africa. The system manages the complete rental lifecycle from prospect acquisition through lease termination, featuring sophisticated prospect-to-renter workflows, automated payment processing, and intelligent document management.

### Key Features
- **Complete Rental Lifecycle**: End-to-end management from prospects to active renters
- **Prospect-to-Renter Workflow**: Intelligent conversion pipeline with vetting automation
- **Advanced Payment Processing**: Automated rent collection with late fee management
- **Document Generation**: PDF contract generation and template management
- **Multi-Property Support**: Renters can manage multiple properties simultaneously
- **Automated Reminders**: Intelligent notification system for payments and lease events
- **Quality Scoring**: AI-driven renter quality assessment for better matching
- **Flexible Lease Terms**: Customizable lease conditions and renewal workflows
- **Financial Integration**: Deep integration with financial module for payment processing

## System Architecture

### High-Level Architecture

```mermaid
graph TB
    subgraph "Frontend Layer"
        VUE[Vue.js Rental Portal]
        ADMIN[Admin Dashboard]
        RENTER[Renter Portal]
    end
    
    subgraph "API Gateway & Routing"
        GATEWAY[API Gateway<br/>Rental Routes]
        LB[Load Balancer]
    end
    
    subgraph "Presentation Layer"
        REST[REST API Handlers<br/>:8080/api/v1/rental]
        DOCS[Document Handler]
        REMIND[Reminder Handler]
    end
    
    subgraph "Application Services"
        LEASE[Lease Service]
        PAYMENT[Payment Service]
        RENTER_SVC[Renter Profile Service]
        PROSPECT[Prospect Service]
        DOC_SVC[Document Service]
        REMINDER_SVC[Reminder Service]
        INTEGRATION[Integration Service]
    end
    
    subgraph "Domain Layer"
        LEASE_DOM[Lease Domain<br/>Aggregate Root]
        PAYMENT_DOM[RentPayment Domain<br/>Aggregate Root]
        RENTER_DOM[RenterProfile Domain<br/>Aggregate Root]
        PROSPECT_DOM[Prospect Domain<br/>Aggregate Root]
        EVENTS[Domain Events]
    end
    
    subgraph "Infrastructure Layer"
        REPOS[Repositories<br/>PostgreSQL]
        CACHE[Redis Cache]
        QUEUE[NATS JetStream]
        FILES[File Storage<br/>PDF/Documents]
        BRIDGE[Service Bridges<br/>Integration]
    end
    
    subgraph "External Integrations"
        PROPERTY[Property Module]
        USER[User Management]
        FINANCIAL[Financial Module]
        NOTIFY[Notification Service]
    end
    
    subgraph "Data Layer"
        PG[(PostgreSQL<br/>rental schema)]
        REDIS[(Redis Cache)]
    end
    
    VUE --> GATEWAY
    ADMIN --> GATEWAY
    RENTER --> GATEWAY
    
    GATEWAY --> REST
    REST --> DOCS
    REST --> REMIND
    
    DOCS --> LEASE
    REMIND --> PAYMENT
    REST --> LEASE
    REST --> PAYMENT
    REST --> RENTER_SVC
    REST --> PROSPECT
    
    LEASE --> LEASE_DOM
    PAYMENT --> PAYMENT_DOM
    RENTER_SVC --> RENTER_DOM
    PROSPECT --> PROSPECT_DOM
    
    LEASE_DOM --> EVENTS
    PAYMENT_DOM --> EVENTS
    RENTER_DOM --> EVENTS
    PROSPECT_DOM --> EVENTS
    
    LEASE --> REPOS
    PAYMENT --> REPOS
    RENTER_SVC --> REPOS
    PROSPECT --> REPOS
    DOC_SVC --> FILES
    REMINDER_SVC --> CACHE
    
    REPOS --> PG
    CACHE --> REDIS
    
    INTEGRATION --> PROPERTY
    INTEGRATION --> USER
    INTEGRATION --> FINANCIAL
    INTEGRATION --> NOTIFY
    
    EVENTS --> QUEUE
    QUEUE --> NOTIFY
```

### Component Architecture

```go
// Rental Module DDD Structure
internal/modules/rental/
├── domain/                              // Domain Layer - Business Logic
│   ├── lease.go                        // Lease Aggregate Root
│   ├── rent_payment.go                 // RentPayment Aggregate Root
│   ├── renter_profile.go               // RenterProfile Aggregate Root
│   ├── prospect.go                     // Prospect Aggregate Root
│   ├── lease_terms.go                  // Lease Terms Value Object
│   ├── lease_status.go                 // Status Enums & Transitions
│   ├── events.go                       // Domain Events
│   ├── repositories.go                 // Repository Interfaces
│   ├── vetting_workflow.go             // Vetting Business Logic
│   └── bulk_import_job.go              // Bulk Import Domain Logic
│
├── application/                         // Application Layer - Use Cases
│   ├── services/
│   │   ├── lease_service.go            // Lease Lifecycle Management
│   │   ├── payment_service.go          // Payment Processing
│   │   ├── renter_profile_service.go   // Renter Management
│   │   ├── document_service.go         // PDF Generation & Templates
│   │   ├── reminder_service.go         // Automated Notifications
│   │   └── integration_service.go      // Cross-Module Integration
│   ├── handlers/
│   │   └── prospect_event_handlers.go  // Domain Event Handlers
│   ├── dto/
│   │   └── document_dto.go             // Data Transfer Objects
│   └── interfaces/
│       └── integration_interfaces.go   // Integration Contracts
│
├── infrastructure/                      // Infrastructure Layer - External
│   ├── repositories/                   // Database Implementations
│   │   ├── lease_repository.go
│   │   ├── payment_repository.go
│   │   └── renter_repository.go
│   ├── adapters/                       // External Service Adapters
│   │   ├── property_adapter.go
│   │   ├── financial_bridge.go
│   │   └── notification_adapter.go
│   ├── config/                         // Configuration
│   │   ├── integration_config.go
│   │   └── bridge_config.go
│   └── pdf/                            // PDF Generation
│       ├── lease_generator.go
│       └── templates/
│
├── presentation/                        // Presentation Layer - API
│   ├── handlers/                       // HTTP Request Handlers
│   │   ├── lease_handlers.go
│   │   ├── payment_handlers.go
│   │   ├── renter_handlers.go
│   │   └── document_handlers.go
│   └── routes/
│       └── rental_routes.go            // Route Definitions
│
└── integration_tests/                   // Integration & E2E Tests
    ├── cross_module_integration_test.go
    └── event_driven_workflow_test.go
```

## Domain-Driven Design Architecture

### Domain Layer (Business Logic)

#### Core Entities & Aggregate Roots

**1. Lease Aggregate Root**
```go
type Lease struct {
    domain.AggregateRoot
    
    // Core Relationships
    PropertyID     domain.ID
    TenantUserID   domain.ID  // User ID of the tenant
    LandlordID     domain.ID  // User ID of the landlord
    
    // Financial Terms
    MonthlyRent     domain.Money
    SecurityDeposit domain.Money
    
    // Timeline
    StartDate    time.Time
    EndDate      time.Time
    SignedDate   *time.Time
    MoveInDate   *time.Time
    MoveOutDate  *time.Time
    
    // Terms and Conditions
    LeaseTerms       LeaseTerms
    RentalConditions RentalConditions
    Status           LeaseStatus
    
    // Renewal Chain
    RenewedFromLeaseID *domain.ID
    RenewedToLeaseID   *domain.ID
    
    // Relationships
    RentPayments []RentPayment
}

// Business Methods
func (l *Lease) Activate(activatedBy domain.ID) error
func (l *Lease) Terminate(terminatedBy domain.ID, reason string, date time.Time, noticeDays int) error
func (l *Lease) Renew(renewedBy domain.ID, newLeaseID domain.ID, newEndDate time.Time) error
func (l *Lease) Sign(signedBy domain.ID, signedContractURL string) error
func (l *Lease) CalculateMonthlyPayment(forMonth time.Time) domain.Money
func (l *Lease) GeneratePaymentSchedule() *PaymentSchedule
```

**2. RentPayment Aggregate Root**
```go
type RentPayment struct {
    domain.AggregateRoot
    
    LeaseID domain.ID
    
    // Payment Details
    AmountDue  domain.Money
    AmountPaid domain.Money
    DueDate    time.Time
    PaidDate   *time.Time
    
    // Status & Processing
    Status                PaymentStatus
    PaymentMethod         *string
    ExternalTransactionID *string
    
    // Late Fees
    LateFeeAmount  domain.Money
    LateFeeApplied bool
    
    // Integration
    FinancialTransactionID *domain.ID
}

// Business Methods
func (rp *RentPayment) RecordPayment(amount domain.Money, method, transactionID string, processedBy domain.ID) error
func (rp *RentPayment) ApplyLateFee(lateFeeAmount domain.Money, appliedBy domain.ID) error
func (rp *RentPayment) MarkAsOverdue(lateFee domain.Money, markedBy domain.ID) error
func (rp *RentPayment) Refund(refundAmount domain.Money, reason string, refundedBy domain.ID) error
func (rp *RentPayment) IsOverdue() bool
func (rp *RentPayment) GetTotalAmountDue() domain.Money
```

**3. RenterProfile Aggregate Root**
```go
type RenterProfile struct {
    domain.AggregateRoot
    
    // Integration Points
    ProspectID   *domain.ID  // Reference to originating prospect
    UserID       *domain.ID  // Reference to user management system
    TenantUserID domain.ID   // Legacy compatibility
    
    // Personal Information
    FirstName     string
    LastName      string
    Email         string
    Phone         string
    DateOfBirth   *time.Time
    
    // Detailed Information
    EmergencyContact EmergencyContactInfo
    EmploymentInfo   EmploymentInformation
    MonthlyIncome    *domain.Money
    CreditScore      *int
    BankInfo         BankInfo
    RentalHistory    []RentalHistoryEntry
    References       []Reference
    Documents        RenterDocuments
    
    // Verification & Status
    VerificationStatus VerificationStatus
    Status            RenterStatus
    StatusHistory     StatusHistoryList
    
    // Quality Assessment
    QualityScore   *float64
    ScoreUpdatedAt *time.Time
    
    // Preferences
    RentalPreferences RentalPreferences
}

// Business Methods
func (rp *RenterProfile) Verify(verifiedBy domain.ID, notes string) error
func (rp *RenterProfile) ChangeStatus(newStatus RenterStatus, reason string, changedBy domain.ID) error
func (rp *RenterProfile) CalculateIncomeToRentRatio(monthlyRent domain.Money) float64
func (rp *RenterProfile) MeetsIncomeRequirement(monthlyRent domain.Money, multiplier float64) bool
func (rp *RenterProfile) GetQualityScore() float64
func (rp *RenterProfile) IsComplete() bool
```

**4. Prospect Aggregate Root**
```go
type Prospect struct {
    domain.AggregateRoot
    
    // Basic Information
    Email       string
    FirstName   string
    LastName    string
    PhoneNumber string
    
    // Lifecycle Management
    Status        ProspectStatus
    StatusHistory []StatusTransition
    
    // Interest & Preferences
    InterestedProperties []domain.ID
    DesiredMoveDate     *time.Time
    BudgetRange         MoneyRange
    
    // Source Tracking
    Source        string
    SourceDetails domain.JSONMap
    ReferrerID    *domain.ID
    
    // Application Data
    PersonalInfo   PersonalInformation
    EmploymentInfo EmploymentInformation
    References     []Reference
    Documents      []Document
    
    // Lifecycle Timestamps
    ApplicationSubmittedAt *time.Time
    VettingStartedAt      *time.Time
    ApprovedAt            *time.Time
    ConvertedToRenterAt   *time.Time
    
    // Relations
    RenterProfileID *domain.ID
}

// Business Methods
func (p *Prospect) SubmitApplication(personalInfo PersonalInformation, employmentInfo EmploymentInformation, references []Reference, consent bool, submittedBy domain.ID) error
func (p *Prospect) Approve(approvedBy domain.ID, reason string) error
func (p *Prospect) Reject(rejectedBy domain.ID, reason string) error
func (p *Prospect) ConvertToRenter(renterProfileID domain.ID, convertedBy domain.ID) error
func (p *Prospect) IsApplicationComplete() bool
func (p *Prospect) HasRequiredDocuments() bool
```

#### Value Objects

**LeaseTerms** - Encapsulates lease terms and conditions
```go
type LeaseTerms struct {
    // Payment Terms
    PaymentDay        int
    PaymentFrequency  PaymentFrequency
    GracePeriodDays   int
    LateFeePercentage int
    LateFeeAmount     *domain.Money
    
    // Renewal Terms
    Renewable               bool
    AutoRenewal            bool
    RenewalNoticePeriodDays int
    RentIncreaseOnRenewal  *int
    
    // Property Usage Terms
    PetsAllowed        bool
    SmokingAllowed     bool
    MaxOccupants       int
    SubletAllowed      bool
    BusinessUseAllowed bool
    
    // Termination Terms
    EarlyTerminationAllowed bool
    EarlyTerminationFee     *domain.Money
    TerminationNoticeDays   int
    
    // Special Conditions
    SpecialConditions      []string
    RequiredInsurance      []string
    ComplianceRequirements []string
}

func (lt *LeaseTerms) CalculateLateFee(rentAmount domain.Money) domain.Money
func (lt *LeaseTerms) GetNextPaymentDate(fromDate time.Time) time.Time
func (lt *LeaseTerms) GeneratePaymentSchedule(leaseID domain.ID, startDate, endDate time.Time, monthlyRent domain.Money) *PaymentSchedule
```

### Application Layer (Use Cases)

#### Core Services

**1. LeaseService** - Lease lifecycle management
```go
type LeaseService struct {
    leaseRepo      rentalDomain.LeaseRepository
    paymentRepo    rentalDomain.RentPaymentRepository
    renterRepo     rentalDomain.RenterProfileRepository
    eventPublisher *events.EventPublisherService
}

// Key Operations
func (s *LeaseService) CreateLease(ctx context.Context, req CreateLeaseRequest, tenantID, createdBy domain.ID) (*LeaseResponse, error)
func (s *LeaseService) SignLease(ctx context.Context, leaseID domain.ID, req SignLeaseRequest, tenantID, signedBy domain.ID) (*LeaseResponse, error)
func (s *LeaseService) ActivateLease(ctx context.Context, leaseID, tenantID, activatedBy domain.ID) (*LeaseResponse, error)
func (s *LeaseService) TerminateLease(ctx context.Context, leaseID domain.ID, req TerminateLeaseRequest, tenantID, terminatedBy domain.ID) (*LeaseResponse, error)
func (s *LeaseService) RenewLease(ctx context.Context, leaseID domain.ID, req RenewLeaseRequest, tenantID, renewedBy domain.ID) (*LeaseResponse, error)
func (s *LeaseService) GetExpiringLeases(ctx context.Context, tenantID domain.ID, withinDays int) (*LeasesResponse, error)
```

**2. PaymentService** - Payment processing and management
```go
type PaymentService struct {
    paymentRepo rentalDomain.RentPaymentRepository
    leaseRepo   rentalDomain.LeaseRepository
}

// Key Operations
func (s *PaymentService) ProcessPayment(ctx context.Context, req ProcessPaymentRequest, tenantID, processedBy domain.ID) (*PaymentResponse, error)
func (s *PaymentService) ApplyLateFee(ctx context.Context, req ApplyLateFeeRequest, tenantID, appliedBy domain.ID) (*PaymentResponse, error)
func (s *PaymentService) ProcessOverduePayments(ctx context.Context, tenantID, processedBy domain.ID, lateFeePercentage int) (int, error)
func (s *PaymentService) GetOverduePayments(ctx context.Context, tenantID domain.ID) (*PaymentsResponse, error)
func (s *PaymentService) GetFinancialSummary(ctx context.Context, tenantID domain.ID, startDate, endDate time.Time) (map[string]interface{}, error)
```

**3. RenterProfileService** - Renter profile and verification management
```go
type RenterProfileService struct {
    renterRepo rentalDomain.RenterProfileRepository
}

// Key Operations
func (s *RenterProfileService) CreateRenterProfile(ctx context.Context, req CreateRenterProfileRequest, tenantID, createdBy domain.ID) (*RenterProfileResponse, error)
func (s *RenterProfileService) VerifyRenter(ctx context.Context, profileID domain.ID, req VerifyRenterRequest, tenantID, verifiedBy domain.ID) (*RenterProfileResponse, error)
func (s *RenterProfileService) VerifyTenantForLease(ctx context.Context, profileID, tenantID domain.ID, monthlyRent domain.Money) (*TenantVerificationResponse, error)
func (s *RenterProfileService) SetEmploymentInfo(ctx context.Context, profileID domain.ID, req SetEmploymentInfoRequest, tenantID, updatedBy domain.ID) (*RenterProfileResponse, error)
func (s *RenterProfileService) SetFinancialInfo(ctx context.Context, profileID domain.ID, req SetFinancialInfoRequest, tenantID, updatedBy domain.ID) (*RenterProfileResponse, error)
```

**4. DocumentService** - PDF generation and template management
```go
type DocumentService struct {
    templateRepo DocumentTemplateRepository
    fileStore    FileStorageService
}

// Key Operations
func (s *DocumentService) GenerateLeaseContract(ctx context.Context, leaseID domain.ID, templateType string) (*DocumentResponse, error)
func (s *DocumentService) GeneratePaymentReceipt(ctx context.Context, paymentID domain.ID) (*DocumentResponse, error)
func (s *DocumentService) CreateTemplate(ctx context.Context, req CreateTemplateRequest) (*TemplateResponse, error)
```

**5. ReminderService** - Automated notification management
```go
type ReminderService struct {
    reminderRepo ReminderRepository
    scheduler    SchedulerService
    notifier     NotificationService
}

// Key Operations
func (s *ReminderService) SchedulePaymentReminder(ctx context.Context, paymentID domain.ID, reminderType ReminderType, scheduleTime time.Time) error
func (s *ReminderService) ScheduleLeaseExpirationReminder(ctx context.Context, leaseID domain.ID, daysBeforeExpiry int) error
func (s *ReminderService) ProcessPendingReminders(ctx context.Context) error
```

### Infrastructure Layer (External Concerns)

#### Repository Implementations
- **PostgreSQL Repositories**: GORM-based implementations with multi-tenant support
- **Caching Layer**: Redis for frequently accessed data (renter profiles, lease terms)
- **File Storage**: PDF document storage and retrieval
- **Event Publishing**: NATS JetStream integration for domain events

#### Integration Bridges
- **Property Service Bridge**: Property validation and status updates
- **Financial Service Bridge**: Payment processing integration
- **User Management Bridge**: Renter account creation and management
- **Notification Bridge**: Email/SMS notification delivery

## Core Domain Models

### Lease Entity

The Lease is the central aggregate root managing the entire rental relationship lifecycle.

**Key Responsibilities:**
- Lease lifecycle management (Draft → Active → Terminated/Expired/Renewed)
- Payment schedule generation
- Terms and conditions enforcement
- Contract document management
- Renewal and termination workflows

**Status Transitions:**
```
Draft → Pending → Active → [Expired | Terminated | Renewed]
       ↓
   Cancelled
```

**Business Rules:**
- Lease must have verified renter profile before activation
- Property cannot have overlapping active leases
- Monthly rent must be positive
- Security deposit cannot be negative
- End date must be after start date
- Termination requires proper notice period
- Renewal creates new lease with linkage to original

### RentPayment Entity

Manages individual payment transactions within a lease agreement.

**Key Responsibilities:**
- Payment processing and recording
- Late fee calculation and application
- Payment status tracking
- Integration with financial systems
- Refund processing

**Payment Lifecycle:**
```
Pending → [Paid | Partial | Overdue] → [Cancelled | Refunded]
```

**Business Rules:**
- Payment amount must be positive
- Currency must match lease currency
- Cannot record payment exceeding total due amount
- Late fees applied based on lease terms
- Overdue status triggers after grace period
- Refunds limited to paid amount

### RenterProfile Entity

Comprehensive profile for rental prospects and active renters.

**Key Responsibilities:**
- Personal and financial information management
- Document collection and verification
- Quality score calculation
- Rental preference management
- Status transition tracking
- Income qualification assessment

**Verification Workflow:**
```
Pending → [Verified | Rejected | Incomplete | Expired]
```

**Status Management:**
```
Active → [Inactive | Suspended | Blacklisted | Former]
```

### Prospect Entity

Manages the prospect-to-renter conversion workflow with sophisticated vetting.

**Key Responsibilities:**
- Lead capture and qualification
- Application processing
- Vetting workflow management
- Document verification
- Conversion to active renter
- Source tracking and analytics

**Prospect Lifecycle:**
```
Prospect → Applicant → In Vetting → [Approved → Renter] | [Rejected]
                                         ↓
                                  Former Renter → Prospect (reactivation)
```

## Data Model & ERD

### Database Schema Overview

The rental module uses the `rental` PostgreSQL schema with the following core tables:

```sql
-- Core Tables
rental.leases                    -- Lease agreements
rental.rent_payments             -- Payment transactions  
rental.renter_profiles          -- Renter information (renamed from tenant_profiles)
rental.prospects                -- Prospect management
rental.lease_renewals           -- Renewal tracking
rental.documents                -- Document management
rental.reminders                -- Notification scheduling
rental.payment_schedules        -- Generated payment plans
```

### Entity Relationship Diagram

```mermaid
erDiagram
    LEASES ||--o{ RENT_PAYMENTS : "has"
    LEASES }o--|| RENTER_PROFILES : "rented_by"
    LEASES }o--|| PROPERTIES : "for"
    LEASES }o--|| USERS : "landlord"
    
    RENTER_PROFILES ||--o{ LEASES : "can_have_multiple"
    RENTER_PROFILES }o--o| PROSPECTS : "converted_from"
    RENTER_PROFILES }o--|| USERS : "maps_to"
    
    PROSPECTS ||--o{ DOCUMENTS : "submits"
    PROSPECTS ||--o{ VETTING_WORKFLOWS : "undergoes"
    
    RENT_PAYMENTS }o--|| FINANCIAL_TRANSACTIONS : "linked_to"
    RENT_PAYMENTS ||--o{ REMINDERS : "triggers"
    
    LEASES ||--o{ DOCUMENTS : "generates"
    LEASES ||--o{ LEASE_RENEWALS : "can_renew"
    LEASES ||--o{ REMINDERS : "triggers"
    
    PAYMENT_SCHEDULES }o--|| LEASES : "for"
    PAYMENT_SCHEDULES ||--o{ SCHEDULED_PAYMENTS : "contains"
    
    LEASES {
        uuid id PK
        uuid tenant_id FK
        uuid property_id FK
        uuid tenant_user_id FK "Renter User ID"
        uuid landlord_id FK
        jsonb monthly_rent
        jsonb security_deposit
        date start_date
        date end_date
        timestamp signed_date
        timestamp move_in_date
        timestamp move_out_date
        lease_status status
        jsonb lease_terms
        jsonb rental_conditions
        string contract_url
        string signed_contract_url
        uuid renewed_from_lease_id FK
        uuid renewed_to_lease_id FK
        string termination_reason
        timestamp termination_date
        int termination_notice
        uuid created_by FK
        uuid updated_by FK
        timestamp created_at
        timestamp updated_at
    }
    
    RENT_PAYMENTS {
        uuid id PK
        uuid tenant_id FK
        uuid lease_id FK
        jsonb amount_due
        jsonb amount_paid
        timestamp due_date
        timestamp paid_date
        payment_status status
        string payment_method
        jsonb late_fee_amount
        boolean late_fee_applied
        uuid financial_transaction_id FK
        string external_transaction_id
        string processor_response
        string failure_reason
        string payment_notes
        uuid created_by FK
        uuid updated_by FK
        timestamp created_at
        timestamp updated_at
    }
    
    RENTER_PROFILES {
        uuid id PK
        uuid tenant_id FK
        uuid prospect_id FK
        uuid user_id FK
        uuid tenant_user_id FK
        string first_name
        string last_name
        string full_name
        string email
        string phone
        timestamp date_of_birth
        string government_id
        string government_id_type
        jsonb emergency_contact
        jsonb employment_info
        jsonb monthly_income
        int credit_score
        jsonb bank_info
        jsonb rental_history
        jsonb references
        jsonb documents
        verification_status verification_status
        timestamp verified_at
        string verification_notes
        jsonb rental_preferences
        string background_check_status
        timestamp background_check_date
        boolean converted_from_prospect
        timestamp conversion_date
        string conversion_notes
        renter_status status
        jsonb status_history
        timestamp last_active_date
        float quality_score
        timestamp score_updated_at
        uuid created_by FK
        uuid updated_by FK
        timestamp created_at
        timestamp updated_at
    }
    
    PROSPECTS {
        uuid id PK
        uuid tenant_id FK
        string email
        string first_name
        string last_name
        string phone_number
        prospect_status status
        jsonb status_history
        jsonb interested_properties
        timestamp desired_move_date
        jsonb budget_range
        string source
        jsonb source_details
        uuid referrer_id FK
        jsonb personal_info
        jsonb employment_info
        jsonb references
        jsonb documents
        boolean consent_credit_check
        timestamp consent_given_at
        timestamp application_submitted_at
        timestamp vetting_started_at
        timestamp approved_at
        timestamp converted_to_renter_at
        timestamp rejected_at
        uuid renter_profile_id FK
        string notes
        jsonb tags
        jsonb metadata
        uuid created_by FK
        uuid updated_by FK
        timestamp created_at
        timestamp updated_at
    }
```

### Key Relationships

1. **One-to-Many**: Lease → RentPayments (A lease has many payment records)
2. **Many-to-One**: RenterProfile → User (Profile maps to user account)
3. **One-to-One**: Prospect → RenterProfile (Prospect converts to renter profile)
4. **Many-to-One**: Lease → Property (Multiple leases can exist for same property over time)
5. **One-to-Many**: RenterProfile → Leases (Multi-property renter support)
6. **Self-Referencing**: Lease renewal chain via `renewed_from_lease_id`/`renewed_to_lease_id`

## Key Architectural Patterns

### 1. Aggregate Root Pattern

Each core domain entity (Lease, RentPayment, RenterProfile, Prospect) serves as an aggregate root, ensuring:
- **Consistency Boundaries**: All changes go through the aggregate root
- **Business Rule Enforcement**: Domain logic encapsulated within aggregates
- **Event Publishing**: Domain events published through aggregate roots
- **Transactional Integrity**: Changes within aggregate are atomic

### 2. Repository Pattern

Data access abstracted through repository interfaces:
```go
type LeaseRepository interface {
    Create(ctx context.Context, lease *Lease) error
    GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*Lease, error)
    FindActiveLeases(ctx context.Context, tenantID domain.ID) ([]*Lease, error)
    FindExpiringLeases(ctx context.Context, withinDays int, tenantID domain.ID) ([]*Lease, error)
    Search(ctx context.Context, criteria LeaseSearchCriteria) ([]*Lease, error)
}
```

### 3. Service Layer Pattern

Application services coordinate between domain objects and infrastructure:
- **LeaseService**: Orchestrates lease lifecycle operations
- **PaymentService**: Manages payment processing workflows
- **RenterProfileService**: Handles renter profile management
- **IntegrationService**: Coordinates cross-module operations

### 4. Bridge Pattern (Service Migration)

Integration bridges provide abstraction for external service dependencies:
```go
type FinancialServiceBridge interface {
    ProcessPayment(ctx context.Context, req PaymentRequest) (*PaymentResponse, error)
    RefundPayment(ctx context.Context, req RefundRequest) (*RefundResponse, error)
    GetPaymentStatus(ctx context.Context, transactionID string) (*PaymentStatus, error)
}
```

### 5. Strategy Pattern

**Reminder Strategy**: Different reminder types with specific behavior
```go
type ReminderStrategy interface {
    CalculateNextReminder(baseDate time.Time) time.Time
    GetReminderContent(data interface{}) (string, error)
    ShouldSendReminder(reminder *Reminder) bool
}

// Implementations
type PaymentReminderStrategy struct{}
type LeaseExpirationStrategy struct{}
type DocumentSubmissionStrategy struct{}
```

**Document Generation Strategy**: Multiple document types with specific templates
```go
type DocumentGenerator interface {
    GenerateDocument(ctx context.Context, data interface{}) (*Document, error)
    GetTemplate() *Template
    ValidateData(data interface{}) error
}
```

### 6. Event Sourcing (Partial)

Critical entities maintain event history for audit and reconstruction:
- **StatusHistory**: Tracks all status changes with reasons and timestamps  
- **PaymentHistory**: Complete payment event trail
- **DocumentHistory**: Document upload and verification events

## Business Workflows

### 1. Lease Lifecycle Management

**Create Lease Workflow:**
```
1. Validate renter profile exists and is verified
2. Check property availability (no active leases)
3. Create lease domain object with terms
4. Generate initial payment schedule
5. Publish LeaseCreatedEvent
6. Return lease details
```

**Lease Activation Workflow:**
```
1. Validate lease is signed and ready
2. Check lease dates are valid
3. Activate lease status
4. Set move-in date
5. Update property status (if integrated)
6. Publish LeaseActivatedEvent
7. Schedule payment reminders
```

**Lease Termination Workflow:**
```
1. Validate termination request
2. Check notice period requirements
3. Calculate early termination costs
4. Update lease status and dates
5. Cancel future payments
6. Process security deposit return
7. Update property availability
8. Publish LeaseTerminatedEvent
```

### 2. Payment Processing Workflow

**Monthly Payment Processing:**
```
1. Identify due payments
2. Process payment through financial bridge
3. Update payment status and amounts
4. Apply late fees if overdue
5. Send payment confirmation
6. Update lease payment status
7. Publish PaymentReceivedEvent
```

**Overdue Payment Processing (Batch):**
```
1. Query all pending payments past due date
2. Calculate late fees based on lease terms
3. Apply late fees to overdue payments
4. Send overdue notices
5. Update payment statuses
6. Publish PaymentOverdueEvent
7. Schedule follow-up reminders
```

### 3. Renter Verification Workflow

**Profile Creation & Verification:**
```
1. Create renter profile with basic info
2. Collect employment information
3. Gather financial documentation
4. Upload required documents (ID, income proof, etc.)
5. Run background checks
6. Calculate quality score
7. Review and verify profile
8. Publish RenterVerifiedEvent
```

**Income Qualification Assessment:**
```
1. Verify monthly income documentation
2. Calculate debt-to-income ratio
3. Check income stability (employment history)
4. Apply income-to-rent multiplier (typically 3x)
5. Generate qualification report
6. Update quality score
```

### 4. Prospect-to-Renter Conversion

**Prospect Lifecycle:**
```
1. Initial Interest (Prospect Status)
   - Capture basic contact info
   - Track source and referrals
   - Set initial preferences
   
2. Application Submission (Applicant Status)
   - Collect detailed personal info
   - Gather employment details
   - Upload required documents
   - Obtain credit check consent
   
3. Vetting Process (In Vetting Status)
   - Verify employment and income
   - Run background checks
   - Check references
   - Review rental history
   
4. Approval & Conversion (Approved → Renter Status)
   - Generate approval decision
   - Create user account
   - Convert to renter profile
   - Publish RenterActivatedEvent
```

### 5. Document Generation Workflow

**Lease Contract Generation:**
```
1. Retrieve lease details and terms
2. Load appropriate contract template
3. Merge lease data with template
4. Generate PDF document
5. Store document in file system
6. Update lease with contract URL
7. Send contract for signature
```

**Payment Receipt Generation:**
```
1. Retrieve payment transaction details
2. Load receipt template
3. Generate PDF receipt
4. Store and return download URL
5. Optionally email to renter
```

### 6. Automated Reminder Workflow

**Payment Reminder Scheduling:**
```
1. Create payment record with due date
2. Schedule reminder sequence:
   - 3 days before due date (early reminder)
   - Day of due date (due notice)
   - 3 days after due date (overdue notice)
   - 7 days after due date (final notice)
3. Process reminders via notification service
4. Track reminder delivery status
```

**Lease Expiration Reminders:**
```
1. Identify leases expiring within timeframe
2. Schedule reminder sequence:
   - 60 days before expiration (renewal consideration)
   - 30 days before expiration (renewal decision)
   - 7 days before expiration (final notice)
3. Include renewal options in notifications
4. Track landlord and tenant responses
```

## Event-Driven Architecture

### Domain Events

The rental module publishes comprehensive domain events for cross-module integration:

#### Lease Events
```go
// Core lease lifecycle events
type LeaseCreatedEvent struct {
    LeaseID     domain.ID
    PropertyID  domain.ID
    TenantID    domain.ID
    LandlordID  domain.ID
    StartDate   time.Time
    EndDate     time.Time
    MonthlyRent domain.Money
    CreatedAt   time.Time
}

type LeaseActivatedEvent struct {
    LeaseID     domain.ID
    PropertyID  domain.ID
    TenantID    domain.ID
    ActivatedAt time.Time
}

type LeaseTerminatedEvent struct {
    LeaseID           domain.ID
    PropertyID        domain.ID
    TerminationReason string
    TerminationDate   time.Time
}

type LeaseRenewedEvent struct {
    OriginalLeaseID domain.ID
    NewLeaseID      domain.ID
    PropertyID      domain.ID
    NewEndDate      time.Time
}
```

#### Payment Events
```go
type PaymentDueEvent struct {
    PaymentID   domain.ID
    LeaseID     domain.ID
    AmountDue   domain.Money
    DueDate     time.Time
}

type PaymentReceivedEvent struct {
    PaymentID        domain.ID
    LeaseID          domain.ID
    AmountPaid       domain.Money
    PaymentMethod    string
    PaidAt           time.Time
    IsPartialPayment bool
}

type PaymentOverdueEvent struct {
    PaymentID   domain.ID
    LeaseID     domain.ID
    AmountOwed  domain.Money
    DaysOverdue int
    LateFee     domain.Money
}
```

#### Renter & Prospect Events
```go
type ProspectCreatedEvent struct {
    ProspectID    domain.ID
    TenantID      domain.ID
    Email         string
    FirstName     string
    LastName      string
    Source        string
    CreatedAt     time.Time
}

type ApplicationSubmittedEvent struct {
    ProspectID             domain.ID
    InterestedProperties   []domain.ID
    MonthlyIncomeAmount    *int64
    ConsentCreditCheck     bool
    ApplicationSubmittedAt time.Time
}

type RenterActivatedEvent struct {
    ProspectID        domain.ID
    RenterProfileID   domain.ID
    UserAccountID     *domain.ID
    Email             string
    FirstName         string
    LastName          string
    PreferredLanguage string
    ActivatedAt       time.Time
}
```

### Event Handlers

Cross-module integration through event handlers:

```go
// Property Module Integration
func (h *PropertyEventHandler) HandleLeaseActivated(ctx context.Context, event LeaseActivatedEvent) error {
    return h.propertyService.UpdatePropertyStatus(ctx, event.PropertyID, "occupied")
}

func (h *PropertyEventHandler) HandleLeaseTerminated(ctx context.Context, event LeaseTerminatedEvent) error {
    return h.propertyService.UpdatePropertyStatus(ctx, event.PropertyID, "available")
}

// Financial Module Integration  
func (h *FinancialEventHandler) HandlePaymentReceived(ctx context.Context, event PaymentReceivedEvent) error {
    return h.financialService.RecordRevenue(ctx, event.AmountPaid, event.LeaseID)
}

// User Management Integration
func (h *UserEventHandler) HandleRenterActivated(ctx context.Context, event RenterActivatedEvent) error {
    return h.userService.CreateRenterAccount(ctx, event.Email, event.FirstName, event.LastName)
}

// Notification Integration
func (h *NotificationEventHandler) HandlePaymentOverdue(ctx context.Context, event PaymentOverdueEvent) error {
    return h.notificationService.SendOverdueNotice(ctx, event.PaymentID, event.DaysOverdue)
}
```

### Event Sourcing Patterns

Selected entities maintain event streams for complete audit trails:

```go
type RenterStatusChange struct {
    RenterID     domain.ID
    FromStatus   RenterStatus
    ToStatus     RenterStatus
    Reason       string
    ChangedBy    domain.ID
    ChangedAt    time.Time
    Metadata     domain.JSONMap
}

type PaymentStatusChange struct {
    PaymentID     domain.ID
    FromStatus    PaymentStatus
    ToStatus      PaymentStatus
    Amount        domain.Money
    ProcessedBy   domain.ID
    ProcessedAt   time.Time
    TransactionID string
}
```

## Security & Multi-Tenancy

### Row-Level Security (RLS)

All rental tables implement tenant-based row-level security:

```sql
-- Enable RLS on all rental tables
ALTER TABLE rental.leases ENABLE ROW LEVEL SECURITY;
ALTER TABLE rental.rent_payments ENABLE ROW LEVEL SECURITY;
ALTER TABLE rental.renter_profiles ENABLE ROW LEVEL SECURITY;
ALTER TABLE rental.prospects ENABLE ROW LEVEL SECURITY;

-- Create policies for tenant isolation
CREATE POLICY tenant_isolation ON rental.leases
    USING (tenant_id = current_setting('app.current_tenant_id')::uuid);

CREATE POLICY tenant_isolation ON rental.rent_payments
    USING (tenant_id = current_setting('app.current_tenant_id')::uuid);

CREATE POLICY tenant_isolation ON rental.renter_profiles
    USING (tenant_id = current_setting('app.current_tenant_id')::uuid);
```

### Data Access Control

Repository implementations enforce tenant-aware queries:

```go
func (r *LeaseRepository) GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*Lease, error) {
    var lease Lease
    err := r.db.WithContext(ctx).
        Where("id = ? AND tenant_id = ?", id, tenantID).
        First(&lease).Error
    
    if err != nil {
        return nil, err
    }
    
    return &lease, nil
}

func (r *LeaseRepository) FindActiveLeases(ctx context.Context, tenantID domain.ID) ([]*Lease, error) {
    var leases []*Lease
    err := r.db.WithContext(ctx).
        Where("tenant_id = ? AND status = ?", tenantID, domain.LeaseStatusActive).
        Order("start_date DESC").
        Find(&leases).Error
    
    return leases, err
}
```

### Permission-Based Access Control

Integration with user management module for permission checking:

```go
type RentalPermissionChecker struct {
    userService UserServiceInterface
}

func (r *RentalPermissionChecker) CanManageLease(ctx context.Context, userID, tenantID, leaseID domain.ID) bool {
    // Check user has lease management permissions
    if r.userService.HasPermission(ctx, userID, tenantID, "leases:manage") {
        return true
    }
    
    // Check if user is landlord of the lease
    lease, err := r.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
    if err != nil {
        return false
    }
    
    return lease.LandlordID == userID
}

func (r *RentalPermissionChecker) CanViewPayments(ctx context.Context, userID, tenantID domain.ID) bool {
    return r.userService.HasAnyPermission(ctx, userID, tenantID, 
        []string{"payments:read", "payments:manage", "financial:read"})
}
```

### Sensitive Data Protection

Personal and financial data encrypted at rest:

```go
type EncryptedRenterProfile struct {
    // Public fields
    ID              domain.ID
    TenantID        domain.ID
    FirstName       string
    LastName        string
    Email           string
    
    // Encrypted fields
    EncryptedPhone        []byte  // AES-256 encrypted
    EncryptedGovernmentID []byte  // AES-256 encrypted
    EncryptedBankInfo     []byte  // AES-256 encrypted
    EncryptedIncome       []byte  // AES-256 encrypted
}

func (r *RenterProfileRepository) encryptSensitiveData(profile *RenterProfile) error {
    // Encrypt PII before storage
    profile.EncryptedPhone = r.encrypt(profile.Phone)
    profile.EncryptedGovernmentID = r.encrypt(profile.GovernmentID)
    // ... other sensitive fields
    
    return nil
}
```

## gRPC Service Architecture

The MAAGI Rental Management module implements a comprehensive gRPC architecture alongside REST APIs for high-performance inter-service communication and real-time streaming capabilities. The gRPC integration follows the established patterns from the MAAGI ecosystem with enhanced streaming support for bulk operations and complex rental workflows.

### gRPC Service Overview

The rental module provides multiple specialized gRPC services optimized for different aspects of rental management:

```mermaid
graph TB
    subgraph "gRPC Service Layer"
        RS[RentalService<br/>Core rental operations]
        RPS[RenterProfileService<br/>Renter management]
        PS[ProspectService<br/>Prospect workflow]
        DS[DocumentService<br/>PDF generation]
        RMS[ReminderService<br/>Notifications]
        BOS[BulkOperationService<br/>Batch processing]
    end
    
    subgraph "Client Services"
        UC[User Management Client]
        PC[Property Client]
        FC[Financial Client]
        NC[Notification Client]
    end
    
    subgraph "Infrastructure"
        CB[Circuit Breaker]
        CP[Connection Pool]
        LB[Load Balancer]
        CACHE[Redis Cache]
    end
    
    subgraph "External gRPC Services"
        UMS[User Management gRPC]
        PRS[Property gRPC]
        FIN[Financial gRPC]
        NOT[Notification gRPC]
    end
    
    RS --> UC
    RPS --> UC
    PS --> PC
    DS --> NC
    
    UC --> CB
    PC --> CB
    FC --> CB
    NC --> CB
    
    CB --> CP
    CP --> LB
    LB --> UMS
    LB --> PRS
    LB --> FIN
    LB --> NOT
    
    RS --> CACHE
    RPS --> CACHE
```

### Core gRPC Services

#### 1. RentalService - Core Rental Operations

The primary service for lease lifecycle management with streaming capabilities:

```proto
syntax = "proto3";

package rental.v1;

option go_package = "maagi/internal/grpc/generated/rental/v1";

import "google/protobuf/timestamp.proto";
import "google/protobuf/empty.proto";
import "proto/common/v1/common.proto";

// RentalService provides comprehensive lease and payment management
service RentalService {
  // ==== Lease Management ====
  
  // Standard CRUD Operations
  rpc CreateLease(CreateLeaseRequest) returns (CreateLeaseResponse);
  rpc GetLease(GetLeaseRequest) returns (GetLeaseResponse);
  rpc UpdateLease(UpdateLeaseRequest) returns (UpdateLeaseResponse);
  rpc TerminateLease(TerminateLeaseRequest) returns (TerminateLeaseResponse);
  rpc RenewLease(RenewLeaseRequest) returns (RenewLeaseResponse);
  
  // Bulk Lease Operations with Streaming
  rpc BulkCreateLeases(stream CreateLeaseRequest) returns (stream CreateLeaseResponse);
  rpc BulkUpdateLeases(stream UpdateLeaseRequest) returns (stream UpdateLeaseResponse);
  rpc StreamLeaseEvents(LeaseEventSubscription) returns (stream LeaseEvent);
  
  // ==== Payment Management ====
  
  // Payment Processing
  rpc ProcessRentPayment(ProcessPaymentRequest) returns (ProcessPaymentResponse);
  rpc ApplyLateFee(ApplyLateFeeRequest) returns (ApplyLateFeeResponse);
  rpc RefundPayment(RefundPaymentRequest) returns (RefundPaymentResponse);
  
  // Bulk Payment Operations
  rpc ProcessOverduePayments(ProcessOverdueRequest) returns (stream OverdueProcessingResult);
  rpc GeneratePaymentSchedule(GenerateScheduleRequest) returns (stream ScheduledPayment);
  rpc StreamPaymentUpdates(PaymentSubscription) returns (stream PaymentEvent);
  
  // ==== Lease Analytics ====
  
  // Reporting and Analytics
  rpc GetLeaseMetrics(LeaseMetricsRequest) returns (LeaseMetricsResponse);
  rpc GetExpiringLeases(ExpiringLeasesRequest) returns (ExpiringLeasesResponse);
  rpc GetRentalIncomeReport(IncomeReportRequest) returns (IncomeReportResponse);
  
  // Real-time Analytics Streaming
  rpc StreamLeaseMetrics(MetricsSubscription) returns (stream LeaseMetrics);
}

// Message Definitions
message CreateLeaseRequest {
  common.v1.ID tenant_id = 1;
  common.v1.ID property_id = 2;
  common.v1.ID tenant_user_id = 3;
  common.v1.ID landlord_id = 4;
  common.v1.Money monthly_rent = 5;
  common.v1.Money security_deposit = 6;
  google.protobuf.Timestamp start_date = 7;
  google.protobuf.Timestamp end_date = 8;
  LeaseTerms lease_terms = 9;
  RentalConditions rental_conditions = 10;
  common.v1.ID created_by = 11;
}

message CreateLeaseResponse {
  Lease lease = 1;
  repeated ScheduledPayment payment_schedule = 2;
  common.v1.Status status = 3;
  string message = 4;
}

message LeaseEvent {
  enum EventType {
    LEASE_CREATED = 0;
    LEASE_SIGNED = 1;
    LEASE_ACTIVATED = 2;
    LEASE_TERMINATED = 3;
    LEASE_RENEWED = 4;
    PAYMENT_DUE = 5;
    PAYMENT_RECEIVED = 6;
    PAYMENT_OVERDUE = 7;
  }
  
  EventType type = 1;
  common.v1.ID lease_id = 2;
  common.v1.ID tenant_id = 3;
  map<string, string> payload = 4;
  google.protobuf.Timestamp timestamp = 5;
  common.v1.ID triggered_by = 6;
}

message Lease {
  common.v1.ID id = 1;
  common.v1.ID tenant_id = 2;
  common.v1.ID property_id = 3;
  common.v1.ID tenant_user_id = 4;
  common.v1.ID landlord_id = 5;
  common.v1.Money monthly_rent = 6;
  common.v1.Money security_deposit = 7;
  google.protobuf.Timestamp start_date = 8;
  google.protobuf.Timestamp end_date = 9;
  google.protobuf.Timestamp signed_date = 10;
  google.protobuf.Timestamp move_in_date = 11;
  google.protobuf.Timestamp move_out_date = 12;
  LeaseStatus status = 13;
  LeaseTerms lease_terms = 14;
  RentalConditions rental_conditions = 15;
  string contract_url = 16;
  string signed_contract_url = 17;
  common.v1.ID renewed_from_lease_id = 18;
  common.v1.ID renewed_to_lease_id = 19;
  string termination_reason = 20;
  google.protobuf.Timestamp termination_date = 21;
  int32 termination_notice = 22;
  common.v1.ID created_by = 23;
  common.v1.ID updated_by = 24;
  google.protobuf.Timestamp created_at = 25;
  google.protobuf.Timestamp updated_at = 26;
}

enum LeaseStatus {
  LEASE_STATUS_UNSPECIFIED = 0;
  LEASE_STATUS_DRAFT = 1;
  LEASE_STATUS_PENDING = 2;
  LEASE_STATUS_ACTIVE = 3;
  LEASE_STATUS_EXPIRED = 4;
  LEASE_STATUS_TERMINATED = 5;
  LEASE_STATUS_RENEWED = 6;
  LEASE_STATUS_CANCELLED = 7;
}

message LeaseTerms {
  int32 payment_day = 1;
  PaymentFrequency payment_frequency = 2;
  int32 grace_period_days = 3;
  int32 late_fee_percentage = 4;
  common.v1.Money late_fee_amount = 5;
  bool renewable = 6;
  bool auto_renewal = 7;
  int32 renewal_notice_period_days = 8;
  int32 rent_increase_on_renewal = 9;
  bool pets_allowed = 10;
  bool smoking_allowed = 11;
  int32 max_occupants = 12;
  bool sublet_allowed = 13;
  bool business_use_allowed = 14;
  bool early_termination_allowed = 15;
  common.v1.Money early_termination_fee = 16;
  int32 termination_notice_days = 17;
  repeated string special_conditions = 18;
  repeated string required_insurance = 19;
  repeated string compliance_requirements = 20;
}

enum PaymentFrequency {
  PAYMENT_FREQUENCY_UNSPECIFIED = 0;
  PAYMENT_FREQUENCY_MONTHLY = 1;
  PAYMENT_FREQUENCY_QUARTERLY = 2;
  PAYMENT_FREQUENCY_ANNUAL = 3;
}

message RentalConditions {
  map<string, string> property_usage_rules = 1;
  map<string, string> maintenance_responsibilities = 2;
  map<string, string> utility_arrangements = 3;
  repeated string tenant_obligations = 4;
  repeated string landlord_obligations = 5;
}
```

#### 2. RenterProfileService - Renter Management

Service for managing renter profiles with multi-property support:

```proto
// RenterProfileService provides comprehensive renter profile management
service RenterProfileService {
  // Profile CRUD Operations
  rpc CreateRenterProfile(CreateRenterProfileRequest) returns (CreateRenterProfileResponse);
  rpc GetRenterProfile(GetRenterProfileRequest) returns (GetRenterProfileResponse);
  rpc UpdateRenterProfile(UpdateRenterProfileRequest) returns (UpdateRenterProfileResponse);
  rpc VerifyRenter(VerifyRenterRequest) returns (VerifyRenterResponse);
  rpc DeactivateRenter(DeactivateRenterRequest) returns (DeactivateRenterResponse);
  
  // Multi-Property Operations
  rpc GetRenterProperties(GetRenterPropertiesRequest) returns (GetRenterPropertiesResponse);
  rpc AssignPropertyToRenter(AssignPropertyRequest) returns (AssignPropertyResponse);
  rpc RemovePropertyFromRenter(RemovePropertyRequest) returns (RemovePropertyResponse);
  
  // Batch Operations
  rpc BulkVerifyRenters(stream VerifyRenterRequest) returns (stream VerifyRenterResponse);
  rpc BulkUpdateProfiles(stream UpdateRenterProfileRequest) returns (stream UpdateRenterProfileResponse);
  
  // Dashboard and Analytics
  rpc GetRenterDashboard(RenterDashboardRequest) returns (RenterDashboardResponse);
  rpc StreamRenterUpdates(RenterSubscription) returns (stream RenterEvent);
  rpc GetRenterQualityScore(QualityScoreRequest) returns (QualityScoreResponse);
}

message CreateRenterProfileRequest {
  common.v1.ID tenant_id = 1;
  common.v1.ID prospect_id = 2;
  common.v1.ID user_id = 3;
  common.v1.ID tenant_user_id = 4;
  string first_name = 5;
  string last_name = 6;
  string email = 7;
  string phone = 8;
  google.protobuf.Timestamp date_of_birth = 9;
  string government_id = 10;
  string government_id_type = 11;
  EmergencyContact emergency_contact = 12;
  EmploymentInformation employment_info = 13;
  common.v1.Money monthly_income = 14;
  int32 credit_score = 15;
  BankInfo bank_info = 16;
  repeated RentalHistoryEntry rental_history = 17;
  repeated Reference references = 18;
  RenterDocuments documents = 19;
  RentalPreferences rental_preferences = 20;
  common.v1.ID created_by = 21;
}

message RenterDashboardResponse {
  RenterProfile profile = 1;
  repeated PropertySummary properties = 2;
  PaymentSummary payment_summary = 3;
  repeated MaintenanceRequest maintenance_requests = 4;
  repeated Document documents = 5;
  repeated Notification notifications = 6;
  DashboardMetrics metrics = 7;
}

message PropertySummary {
  common.v1.ID property_id = 1;
  string address = 2;
  PropertyType type = 3;
  LeaseInfo lease_info = 4;
  PaymentInfo next_payment = 5;
  MaintenanceStatus maintenance_status = 6;
}
```

#### 3. ProspectService - Prospect-to-Renter Workflow

Service managing the sophisticated prospect conversion workflow:

```proto
// ProspectService handles the complete prospect-to-renter conversion workflow
service ProspectService {
  // Prospect Lifecycle
  rpc CreateProspect(CreateProspectRequest) returns (CreateProspectResponse);
  rpc SubmitApplication(SubmitApplicationRequest) returns (SubmitApplicationResponse);
  rpc ProcessApplication(ProcessApplicationRequest) returns (stream ApplicationStatusUpdate);
  rpc ApproveProspect(ApproveProspectRequest) returns (ApproveProspectResponse);
  rpc RejectProspect(RejectProspectRequest) returns (RejectProspectResponse);
  rpc ConvertToRenter(ConvertToRenterRequest) returns (ConvertToRenterResponse);
  
  // Vetting and Screening
  rpc StartVettingProcess(StartVettingRequest) returns (stream VettingUpdate);
  rpc CompleteVettingStep(CompleteVettingStepRequest) returns (CompleteVettingStepResponse);
  rpc GetVettingStatus(GetVettingStatusRequest) returns (GetVettingStatusResponse);
  
  // Bulk Operations
  rpc BulkImportProspects(stream ImportProspectRequest) returns (stream ImportProspectResponse);
  rpc BulkProcessApplications(stream ProcessApplicationRequest) returns (stream ApplicationStatusUpdate);
  
  // Analytics and Reporting
  rpc GetConversionMetrics(ConversionMetricsRequest) returns (ConversionMetricsResponse);
  rpc GetProspectFunnel(ProspectFunnelRequest) returns (ProspectFunnelResponse);
}

message SubmitApplicationRequest {
  common.v1.ID prospect_id = 1;
  PersonalInformation personal_info = 2;
  EmploymentInformation employment_info = 3;
  repeated Reference references = 4;
  repeated common.v1.ID interested_properties = 5;
  bool consent_credit_check = 6;
  bool consent_background_check = 7;
  repeated DocumentUpload document_uploads = 8;
  common.v1.ID submitted_by = 9;
}

message ApplicationStatusUpdate {
  common.v1.ID prospect_id = 1;
  ApplicationStage stage = 2;
  string status = 3;
  string message = 4;
  double completion_percentage = 5;
  map<string, string> metadata = 6;
  google.protobuf.Timestamp updated_at = 7;
}

enum ApplicationStage {
  APPLICATION_STAGE_UNSPECIFIED = 0;
  APPLICATION_STAGE_SUBMITTED = 1;
  APPLICATION_STAGE_SCREENING = 2;
  APPLICATION_STAGE_REVIEW = 3;
  APPLICATION_STAGE_APPROVED = 4;
  APPLICATION_STAGE_REJECTED = 5;
  APPLICATION_STAGE_RENTER_CREATED = 6;
}

message VettingUpdate {
  common.v1.ID workflow_id = 1;
  VettingStage stage = 2;
  double progress_percentage = 3;
  repeated VettingResult results = 4;
  repeated VettingIssue issues = 5;
  bool manual_review_required = 6;
  google.protobuf.Timestamp updated_at = 7;
}
```

#### 4. DocumentService - PDF Generation and Management

Service for document generation and template management:

```proto
// DocumentService provides PDF generation and document management
service DocumentService {
  // Document Generation
  rpc GenerateLeaseContract(GenerateLeaseContractRequest) returns (GenerateDocumentResponse);
  rpc GeneratePaymentReceipt(GeneratePaymentReceiptRequest) returns (GenerateDocumentResponse);
  rpc GenerateRentalAgreement(GenerateRentalAgreementRequest) returns (GenerateDocumentResponse);
  rpc GenerateEvictionNotice(GenerateEvictionNoticeRequest) returns (GenerateDocumentResponse);
  
  // Bulk Document Generation
  rpc BulkGenerateDocuments(stream GenerateDocumentRequest) returns (stream GenerateDocumentResponse);
  rpc BulkGenerateContracts(stream GenerateLeaseContractRequest) returns (stream GenerateDocumentResponse);
  
  // Template Management
  rpc CreateTemplate(CreateTemplateRequest) returns (CreateTemplateResponse);
  rpc UpdateTemplate(UpdateTemplateRequest) returns (UpdateTemplateResponse);
  rpc GetTemplate(GetTemplateRequest) returns (GetTemplateResponse);
  rpc ListTemplates(ListTemplatesRequest) returns (ListTemplatesResponse);
  
  // Document Storage and Retrieval
  rpc StoreDocument(StoreDocumentRequest) returns (StoreDocumentResponse);
  rpc GetDocument(GetDocumentRequest) returns (GetDocumentResponse);
  rpc DeleteDocument(DeleteDocumentRequest) returns (google.protobuf.Empty);
}

message GenerateLeaseContractRequest {
  common.v1.ID lease_id = 1;
  string template_type = 2; // standard, luxury, commercial, etc.
  string language = 3; // en, fr
  map<string, string> custom_fields = 4;
  bool include_attachments = 5;
  common.v1.ID generated_by = 6;
}

message GenerateDocumentResponse {
  common.v1.ID document_id = 1;
  string document_url = 2;
  string download_url = 3;
  string document_type = 4;
  int64 file_size = 5;
  string checksum = 6;
  google.protobuf.Timestamp generated_at = 7;
  google.protobuf.Timestamp expires_at = 8;
}
```

#### 5. ReminderService - Automated Notification Management

Service for intelligent reminder and notification scheduling:

```proto
// ReminderService provides automated notification and reminder management
service ReminderService {
  // Reminder Scheduling
  rpc SchedulePaymentReminder(SchedulePaymentReminderRequest) returns (ScheduleReminderResponse);
  rpc ScheduleLeaseExpiration(ScheduleLeaseExpirationRequest) returns (ScheduleReminderResponse);
  rpc ScheduleDocumentReminder(ScheduleDocumentReminderRequest) returns (ScheduleReminderResponse);
  rpc ScheduleCustomReminder(ScheduleCustomReminderRequest) returns (ScheduleReminderResponse);
  
  // Reminder Management
  rpc GetReminder(GetReminderRequest) returns (GetReminderResponse);
  rpc UpdateReminder(UpdateReminderRequest) returns (UpdateReminderResponse);
  rpc CancelReminder(CancelReminderRequest) returns (google.protobuf.Empty);
  
  // Batch Operations
  rpc BatchScheduleReminders(stream ScheduleReminderRequest) returns (stream ScheduleReminderResponse);
  rpc ProcessPendingReminders(ProcessPendingRemindersRequest) returns (stream ReminderProcessingResult);
  
  // Real-time Streaming
  rpc StreamReminderEvents(ReminderEventSubscription) returns (stream ReminderEvent);
}

message SchedulePaymentReminderRequest {
  common.v1.ID payment_id = 1;
  ReminderType reminder_type = 2; // EARLY, DUE_DATE, OVERDUE, FINAL_NOTICE
  google.protobuf.Timestamp schedule_time = 3;
  ReminderChannel channel = 4; // EMAIL, SMS, PUSH, IN_APP
  map<string, string> custom_data = 5;
  common.v1.ID scheduled_by = 6;
}

enum ReminderType {
  REMINDER_TYPE_UNSPECIFIED = 0;
  REMINDER_TYPE_PAYMENT_EARLY = 1;
  REMINDER_TYPE_PAYMENT_DUE = 2;
  REMINDER_TYPE_PAYMENT_OVERDUE = 3;
  REMINDER_TYPE_PAYMENT_FINAL = 4;
  REMINDER_TYPE_LEASE_EXPIRATION = 5;
  REMINDER_TYPE_RENEWAL_OPTION = 6;
  REMINDER_TYPE_DOCUMENT_SUBMISSION = 7;
  REMINDER_TYPE_MAINTENANCE_SCHEDULED = 8;
  REMINDER_TYPE_CUSTOM = 9;
}

enum ReminderChannel {
  REMINDER_CHANNEL_UNSPECIFIED = 0;
  REMINDER_CHANNEL_EMAIL = 1;
  REMINDER_CHANNEL_SMS = 2;
  REMINDER_CHANNEL_PUSH = 3;
  REMINDER_CHANNEL_IN_APP = 4;
  REMINDER_CHANNEL_WHATSAPP = 5;
}
```

### gRPC Integration Patterns

#### Bridge Pattern for Gradual Migration

The rental module implements the bridge pattern to support gradual migration from REST to gRPC:

```go
type RentalServiceBridge struct {
    grpcClient     rentalpb.RentalServiceClient
    restClient     *http.Client
    featureFlags   *config.FeatureFlags
    circuitBreaker *CircuitBreaker
}

func (b *RentalServiceBridge) CreateLease(ctx context.Context, req CreateLeaseRequest) (*CreateLeaseResponse, error) {
    // Feature flag determines routing
    if b.featureFlags.UseGRPCForLeases && b.circuitBreaker.Allow() {
        // Try gRPC first
        grpcReq := b.convertToGRPCRequest(req)
        resp, err := b.grpcClient.CreateLease(ctx, grpcReq)
        if err != nil {
            b.circuitBreaker.RecordFailure()
            
            // Fallback to REST if configured
            if b.featureFlags.EnableGRPCFallback {
                log.Warn("gRPC call failed, falling back to REST", "error", err)
                return b.createLeaseREST(ctx, req)
            }
            return nil, err
        }
        
        b.circuitBreaker.RecordSuccess()
        return b.convertFromGRPCResponse(resp), nil
    }
    
    // Use REST API
    return b.createLeaseREST(ctx, req)
}
```

#### Service-to-Service Communication

The rental module communicates with other services using internal gRPC clients:

```go
type InternalServiceClients struct {
    userClient         userpb.UserManagementServiceClient
    propertyClient     propertypb.PropertyServiceClient
    financialClient    financialpb.FinancialServiceClient
    notificationClient notificationpb.NotificationServiceClient
    connectionManager  *grpc.ClientConnManager
}

// Example: Lease creation with property validation
func (s *LeaseService) CreateLeaseWithValidation(ctx context.Context, req *CreateLeaseRequest) (*CreateLeaseResponse, error) {
    // Validate property availability via gRPC
    propResp, err := s.clients.propertyClient.GetProperty(ctx, &propertypb.GetPropertyRequest{
        PropertyId: req.PropertyId,
        TenantId:   req.TenantId,
    })
    if err != nil {
        return nil, fmt.Errorf("property validation failed: %w", err)
    }
    
    if propResp.Property.Status != propertypb.PropertyStatus_AVAILABLE {
        return nil, errors.New("property not available for lease")
    }
    
    // Validate renter via gRPC
    renterResp, err := s.clients.userClient.GetUser(ctx, &userpb.GetUserRequest{
        UserId:   req.TenantUserId,
        TenantId: req.TenantId,
    })
    if err != nil {
        return nil, fmt.Errorf("renter validation failed: %w", err)
    }
    
    if !s.hasRenterRole(renterResp.User.Roles) {
        return nil, errors.New("user does not have renter privileges")
    }
    
    // Create lease
    lease, err := s.createLease(ctx, req)
    if err != nil {
        return nil, err
    }
    
    // Update property status via gRPC
    _, err = s.clients.propertyClient.UpdatePropertyStatus(ctx, &propertypb.UpdatePropertyStatusRequest{
        PropertyId: req.PropertyId,
        Status:     propertypb.PropertyStatus_OCCUPIED,
        UpdatedBy:  req.CreatedBy,
    })
    if err != nil {
        log.Error("failed to update property status", "property_id", req.PropertyId, "error", err)
        // Don't fail the lease creation, but log for investigation
    }
    
    return &CreateLeaseResponse{
        Lease:   lease,
        Status:  common.Status_STATUS_COMPLETED,
        Message: "Lease created successfully",
    }, nil
}
```

#### Event Streaming for Real-time Updates

The rental module provides real-time streaming for coordinating with other services:

```go
func (s *RentalService) StreamLeaseEvents(req *rentalpb.LeaseEventSubscription, stream rentalpb.RentalService_StreamLeaseEventsServer) error {
    tenantID := req.GetTenantId().GetValue()
    userID := s.getCurrentUserID(stream.Context())
    
    // Validate permissions
    if !s.canAccessTenant(stream.Context(), userID, tenantID) {
        return status.Error(codes.PermissionDenied, "access denied")
    }
    
    // Create event subscription
    subscription := s.eventManager.Subscribe(tenantID, req.EventTypes)
    defer s.eventManager.Unsubscribe(subscription)
    
    // Send initial state if requested
    if req.IncludeInitialState {
        initialEvents, err := s.getInitialLeaseEvents(stream.Context(), tenantID, req.Filters)
        if err != nil {
            return status.Error(codes.Internal, err.Error())
        }
        
        for _, event := range initialEvents {
            if err := stream.Send(event); err != nil {
                return err
            }
        }
    }
    
    // Stream real-time events
    for {
        select {
        case event := <-subscription.Channel:
            if s.matchesFilter(event, req.Filters) {
                if err := stream.Send(event); err != nil {
                    return err
                }
            }
            
        case <-stream.Context().Done():
            return stream.Context().Err()
            
        case <-subscription.Done:
            return status.Error(codes.Aborted, "subscription closed")
        }
    }
}
```

#### Circuit Breaker Pattern for Resilience

All gRPC service calls implement circuit breaker patterns for resilience:

```go
type CircuitBreaker struct {
    threshold     int           // Failure threshold before opening
    timeout       time.Duration // Timeout before attempting retry
    state         CircuitState
    failures      int
    lastAttempt   time.Time
    mutex         sync.RWMutex
}

type CircuitState int

const (
    CircuitClosed CircuitState = iota
    CircuitOpen
    CircuitHalfOpen
)

func (cb *CircuitBreaker) Allow() bool {
    cb.mutex.RLock()
    defer cb.mutex.RUnlock()
    
    switch cb.state {
    case CircuitClosed:
        return true
    case CircuitOpen:
        return time.Since(cb.lastAttempt) > cb.timeout
    case CircuitHalfOpen:
        return true
    default:
        return false
    }
}

func (cb *CircuitBreaker) RecordSuccess() {
    cb.mutex.Lock()
    defer cb.mutex.Unlock()
    
    cb.failures = 0
    cb.state = CircuitClosed
}

func (cb *CircuitBreaker) RecordFailure() {
    cb.mutex.Lock()
    defer cb.mutex.Unlock()
    
    cb.failures++
    cb.lastAttempt = time.Now()
    
    if cb.failures >= cb.threshold {
        cb.state = CircuitOpen
    }
}
```

### Performance and Scalability Considerations

#### Connection Pooling

gRPC connections are pooled for optimal performance:

```go
type GRPCConnectionPool struct {
    pools map[string]*ConnectionPool
    mutex sync.RWMutex
}

type ConnectionPool struct {
    connections []*grpc.ClientConn
    index       int64
    size        int
}

func NewGRPCConnectionPool(services map[string]string, poolSize int) *GRPCConnectionPool {
    pool := &GRPCConnectionPool{
        pools: make(map[string]*ConnectionPool),
    }
    
    for service, address := range services {
        connections := make([]*grpc.ClientConn, poolSize)
        
        for i := 0; i < poolSize; i++ {
            conn, err := grpc.Dial(address,
                grpc.WithInsecure(),
                grpc.WithKeepaliveParams(keepalive.ClientParameters{
                    Time:                10 * time.Second,
                    Timeout:             time.Second,
                    PermitWithoutStream: true,
                }),
                grpc.WithDefaultServiceConfig(`{
                    "loadBalancingPolicy": "round_robin",
                    "healthCheckConfig": {
                        "serviceName": "` + service + `"
                    },
                    "methodConfig": [{
                        "name": [{"service": "` + service + `"}],
                        "retryPolicy": {
                            "maxAttempts": 3,
                            "initialBackoff": "0.1s",
                            "maxBackoff": "1s",
                            "backoffMultiplier": 2,
                            "retryableStatusCodes": ["UNAVAILABLE", "DEADLINE_EXCEEDED"]
                        }
                    }]
                }`),
            )
            if err != nil {
                log.Fatal("Failed to create gRPC connection", "service", service, "error", err)
            }
            
            connections[i] = conn
        }
        
        pool.pools[service] = &ConnectionPool{
            connections: connections,
            size:        poolSize,
        }
    }
    
    return pool
}

func (p *GRPCConnectionPool) GetConnection(service string) *grpc.ClientConn {
    p.mutex.RLock()
    pool, exists := p.pools[service]
    p.mutex.RUnlock()
    
    if !exists {
        return nil
    }
    
    index := atomic.AddInt64(&pool.index, 1)
    return pool.connections[index%int64(pool.size)]
}
```

#### Streaming for Large Datasets

Streaming is used for handling large datasets and bulk operations:

```go
func (s *RentalService) ProcessOverduePayments(req *rentalpb.ProcessOverdueRequest, stream rentalpb.RentalService_ProcessOverduePaymentsServer) error {
    tenantID := req.GetTenantId().GetValue()
    
    // Validate permissions
    if !s.canProcessPayments(stream.Context(), tenantID) {
        return status.Error(codes.PermissionDenied, "insufficient permissions")
    }
    
    // Get overdue payments in batches
    batchSize := 100
    offset := 0
    
    for {
        payments, err := s.paymentRepo.GetOverduePayments(stream.Context(), tenantID, batchSize, offset)
        if err != nil {
            return status.Error(codes.Internal, err.Error())
        }
        
        if len(payments) == 0 {
            break
        }
        
        // Process each payment
        for _, payment := range payments {
            result := s.processOverduePayment(stream.Context(), payment, req.LateFeePercentage)
            
            response := &rentalpb.OverdueProcessingResult{
                PaymentId: &common.ID{Value: payment.ID.String()},
                Success:   result.Success,
                Message:   result.Message,
                LateFee:   result.LateFee,
            }
            
            if err := stream.Send(response); err != nil {
                return err
            }
        }
        
        offset += len(payments)
        
        // Check for context cancellation
        if stream.Context().Err() != nil {
            return stream.Context().Err()
        }
    }
    
    return nil
}
```

### Security Considerations

#### gRPC Authentication and Authorization

All gRPC services implement comprehensive authentication and authorization:

```go
func AuthInterceptor(authService auth.Service) grpc.UnaryServerInterceptor {
    return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
        // Extract metadata
        md, ok := metadata.FromIncomingContext(ctx)
        if !ok {
            return nil, status.Error(codes.Unauthenticated, "missing metadata")
        }
        
        // Get authorization header
        authHeaders := md.Get("authorization")
        if len(authHeaders) == 0 {
            return nil, status.Error(codes.Unauthenticated, "missing authorization header")
        }
        
        token := strings.TrimPrefix(authHeaders[0], "Bearer ")
        
        // Validate JWT token
        claims, err := authService.ValidateToken(token)
        if err != nil {
            return nil, status.Error(codes.Unauthenticated, "invalid token")
        }
        
        // Add user info to context
        ctx = context.WithValue(ctx, "user_id", claims.UserID)
        ctx = context.WithValue(ctx, "tenant_id", claims.TenantID)
        ctx = context.WithValue(ctx, "roles", claims.Roles)
        
        // Check method-specific permissions
        requiredPermission := getRequiredPermission(info.FullMethod)
        if requiredPermission != "" {
            hasPermission, err := authService.CheckPermission(ctx, claims.UserID, claims.TenantID, requiredPermission)
            if err != nil {
                return nil, status.Error(codes.Internal, "permission check failed")
            }
            
            if !hasPermission {
                return nil, status.Error(codes.PermissionDenied, "insufficient permissions")
            }
        }
        
        return handler(ctx, req)
    }
}
```

#### Multi-tenant Security in gRPC Context

Tenant isolation is enforced at the gRPC level:

```go
func TenantIsolationInterceptor() grpc.UnaryServerInterceptor {
    return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
        // Extract tenant ID from JWT claims
        tenantID, ok := ctx.Value("tenant_id").(string)
        if !ok {
            return nil, status.Error(codes.Unauthenticated, "missing tenant context")
        }
        
        // Validate tenant in request
        if err := validateTenantInRequest(req, tenantID); err != nil {
            return nil, status.Error(codes.PermissionDenied, err.Error())
        }
        
        return handler(ctx, req)
    }
}

func validateTenantInRequest(req interface{}, expectedTenantID string) error {
    // Use reflection to find tenant_id field in request
    reqValue := reflect.ValueOf(req)
    if reqValue.Kind() == reflect.Ptr {
        reqValue = reqValue.Elem()
    }
    
    tenantField := reqValue.FieldByName("TenantId")
    if !tenantField.IsValid() {
        return nil // No tenant field to validate
    }
    
    // Extract tenant ID from protobuf ID message
    if idMsg := tenantField.Interface().(*common.ID); idMsg != nil {
        if idMsg.Value != expectedTenantID {
            return fmt.Errorf("tenant mismatch: expected %s, got %s", expectedTenantID, idMsg.Value)
        }
    }
    
    return nil
}
```

### Monitoring and Observability

#### gRPC Metrics Collection

Comprehensive metrics are collected for all gRPC operations:

```go
type GRPCMetrics struct {
    requestsTotal           *prometheus.CounterVec
    requestDuration        *prometheus.HistogramVec
    streamingConnections   *prometheus.GaugeVec
    circuitBreakerState    *prometheus.GaugeVec
}

func NewGRPCMetrics() *GRPCMetrics {
    return &GRPCMetrics{
        requestsTotal: prometheus.NewCounterVec(
            prometheus.CounterOpts{
                Name: "grpc_rental_requests_total",
                Help: "Total number of gRPC requests",
            },
            []string{"method", "status", "tenant_id"},
        ),
        requestDuration: prometheus.NewHistogramVec(
            prometheus.HistogramOpts{
                Name:    "grpc_rental_request_duration_seconds",
                Help:    "Duration of gRPC requests",
                Buckets: prometheus.DefBuckets,
            },
            []string{"method", "tenant_id"},
        ),
        streamingConnections: prometheus.NewGaugeVec(
            prometheus.GaugeOpts{
                Name: "grpc_rental_streaming_connections",
                Help: "Number of active gRPC streaming connections",
            },
            []string{"method", "tenant_id"},
        ),
    }
}

func MetricsInterceptor(metrics *GRPCMetrics) grpc.UnaryServerInterceptor {
    return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
        start := time.Now()
        tenantID := ctx.Value("tenant_id").(string)
        
        resp, err := handler(ctx, req)
        
        duration := time.Since(start)
        status := "success"
        if err != nil {
            status = "error"
        }
        
        metrics.requestsTotal.WithLabelValues(info.FullMethod, status, tenantID).Inc()
        metrics.requestDuration.WithLabelValues(info.FullMethod, tenantID).Observe(duration.Seconds())
        
        return resp, err
    }
}
```

#### Health Checks

gRPC services implement health checking:

```go
func (s *RentalService) Check(ctx context.Context, req *healthpb.HealthCheckRequest) (*healthpb.HealthCheckResponse, error) {
    // Check database connectivity
    if err := s.db.PingContext(ctx); err != nil {
        return &healthpb.HealthCheckResponse{
            Status: healthpb.HealthCheckResponse_NOT_SERVING,
        }, nil
    }
    
    // Check cache connectivity
    if err := s.cache.Ping(ctx); err != nil {
        return &healthpb.HealthCheckResponse{
            Status: healthpb.HealthCheckResponse_NOT_SERVING,
        }, nil
    }
    
    // Check dependent services
    for serviceName, client := range s.dependentServices {
        if err := client.HealthCheck(ctx); err != nil {
            log.Warn("dependent service unhealthy", "service", serviceName, "error", err)
            // Don't fail the health check, but log for monitoring
        }
    }
    
    return &healthpb.HealthCheckResponse{
        Status: healthpb.HealthCheckResponse_SERVING,
    }, nil
}
```

### Development and Testing

#### gRPC Client Generation

Client generation is automated through the build process:

```makefile
# Makefile targets for gRPC
.PHONY: proto-gen proto-lint proto-format

proto-gen:
	@echo "Generating gRPC code from proto files..."
	buf generate
	go mod tidy

proto-lint:
	@echo "Linting proto files..."
	buf lint

proto-format:
	@echo "Formatting proto files..."
	buf format -w

proto-clean:
	@echo "Cleaning generated proto files..."
	rm -rf internal/grpc/generated/
```

#### Testing Strategies for gRPC Services

Comprehensive testing approach for gRPC services:

```go
func TestRentalService_CreateLease(t *testing.T) {
    // Setup test server
    server := grpc.NewServer()
    mockDB := &MockDatabase{}
    mockClients := &MockServiceClients{}
    
    rentalService := NewRentalService(mockDB, mockClients)
    rentalpb.RegisterRentalServiceServer(server, rentalService)
    
    // Start test server
    lis, err := net.Listen("tcp", ":0")
    require.NoError(t, err)
    
    go server.Serve(lis)
    defer server.Stop()
    
    // Create test client
    conn, err := grpc.Dial(lis.Addr().String(), grpc.WithInsecure())
    require.NoError(t, err)
    defer conn.Close()
    
    client := rentalpb.NewRentalServiceClient(conn)
    
    // Test cases
    tests := []struct {
        name          string
        request       *rentalpb.CreateLeaseRequest
        setupMocks    func()
        expectedError string
    }{
        {
            name: "successful lease creation",
            request: &rentalpb.CreateLeaseRequest{
                TenantId:     &common.ID{Value: "tenant-123"},
                PropertyId:   &common.ID{Value: "property-456"},
                TenantUserId: &common.ID{Value: "user-789"},
                MonthlyRent:  &common.Money{Amount: 150000, Currency: "XOF"},
                StartDate:    timestamppb.New(time.Now()),
                EndDate:      timestamppb.New(time.Now().AddDate(1, 0, 0)),
            },
            setupMocks: func() {
                mockDB.On("CreateLease", mock.Anything, mock.AnythingOfType("*domain.Lease")).Return(nil)
                mockClients.PropertyClient.On("GetProperty", mock.Anything, mock.Anything).Return(&propertypb.GetPropertyResponse{
                    Property: &propertypb.Property{Status: propertypb.PropertyStatus_AVAILABLE},
                }, nil)
            },
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            tt.setupMocks()
            
            ctx := context.Background()
            resp, err := client.CreateLease(ctx, tt.request)
            
            if tt.expectedError != "" {
                assert.Error(t, err)
                assert.Contains(t, err.Error(), tt.expectedError)
            } else {
                assert.NoError(t, err)
                assert.NotNil(t, resp)
                assert.Equal(t, common.Status_STATUS_COMPLETED, resp.Status)
            }
        })
    }
}
```

#### Integration Testing

End-to-end integration tests with real gRPC communication:

```go
func TestRentalWorkflow_EndToEnd(t *testing.T) {
    // Setup test environment
    testEnv := setupGRPCTestEnvironment(t)
    defer testEnv.Cleanup()
    
    // Create prospect
    prospectReq := &rentalpb.CreateProspectRequest{
        Email:       "test@example.com",
        FirstName:   "John",
        LastName:    "Doe",
        PhoneNumber: "+221123456789",
        TenantId:    &common.ID{Value: testEnv.TenantID},
        CreatedBy:   &common.ID{Value: testEnv.UserID},
    }
    
    prospectResp, err := testEnv.ProspectClient.CreateProspect(context.Background(), prospectReq)
    require.NoError(t, err)
    
    // Submit application via streaming
    stream, err := testEnv.ProspectClient.ProcessApplication(context.Background())
    require.NoError(t, err)
    
    applicationReq := &rentalpb.ProcessApplicationRequest{
        ProspectId: prospectResp.Prospect.Id,
        PersonalInfo: &rentalpb.PersonalInformation{
            FirstName: "John",
            LastName:  "Doe",
            Email:     "test@example.com",
        },
    }
    
    err = stream.Send(applicationReq)
    require.NoError(t, err)
    
    // Receive status updates
    var lastUpdate *rentalpb.ApplicationStatusUpdate
    for {
        update, err := stream.Recv()
        if err == io.EOF {
            break
        }
        require.NoError(t, err)
        lastUpdate = update
        
        t.Logf("Application status: %s - %s (%.1f%%)", 
            lastUpdate.Stage, lastUpdate.Status, lastUpdate.CompletionPercentage)
    }
    
    assert.Equal(t, rentalpb.ApplicationStage_APPLICATION_STAGE_APPROVED, lastUpdate.Stage)
}
```

### Best Practices and Recommendations

#### API Design Guidelines

1. **Use Proper Field Numbering**: Reserve fields 1-15 for frequently used fields
2. **Implement Pagination**: Use cursor-based pagination for large datasets
3. **Version APIs**: Include version in package names
4. **Use Streaming Wisely**: Stream for bulk operations and real-time updates
5. **Error Handling**: Use proper gRPC status codes with detailed messages

#### Performance Guidelines

1. **Connection Pooling**: Pool connections for frequently called services
2. **Circuit Breakers**: Implement circuit breakers for all external calls
3. **Caching**: Cache frequently accessed data at the service level
4. **Batching**: Batch operations when possible to reduce network overhead
5. **Monitoring**: Comprehensive metrics and logging for all gRPC operations

#### Security Guidelines

1. **Authentication**: Always validate JWT tokens in interceptors
2. **Authorization**: Implement method-level permission checking
3. **Tenant Isolation**: Enforce tenant isolation in all requests
4. **Input Validation**: Validate all inputs at the service boundary
5. **Rate Limiting**: Implement rate limiting for resource-intensive operations

## Integration Architecture

### Property Module Integration

The rental module deeply integrates with the property module for property management:

```go
type PropertyServiceAdapter struct {
    propertyClient PropertyServiceClient
    circuitBreaker *CircuitBreaker
}

func (a *PropertyServiceAdapter) ValidatePropertyForLease(ctx context.Context, propertyID, tenantID domain.ID) (*PropertyValidation, error) {
    if !a.circuitBreaker.Allow() {
        return nil, errors.New("property service unavailable")
    }
    
    property, err := a.propertyClient.GetProperty(ctx, propertyID, tenantID)
    if err != nil {
        a.circuitBreaker.RecordFailure()
        return nil, fmt.Errorf("failed to get property: %w", err)
    }
    
    validation := &PropertyValidation{
        PropertyID:    propertyID,
        IsAvailable:   property.Status == "available",
        IsRentable:    property.Type != "commercial" || property.HasCommercialLicense,
        MaxOccupants:  property.MaxOccupants,
        PetsAllowed:   property.PetsAllowed,
        MonthlyRent:   property.MonthlyRent,
    }
    
    a.circuitBreaker.RecordSuccess()
    return validation, nil
}

func (a *PropertyServiceAdapter) UpdatePropertyStatus(ctx context.Context, propertyID domain.ID, status string) error {
    return a.propertyClient.UpdatePropertyStatus(ctx, propertyID, status)
}
```

### User Management Integration

Seamless integration for renter account creation and management:

```go
type UserManagementBridge struct {
    userClient    UserServiceClient
    roleClient    RoleServiceClient
    profileClient ProfileServiceClient
}

func (b *UserManagementBridge) CreateRenterAccount(ctx context.Context, profile *RenterProfile) (*UserAccount, error) {
    // Create user account
    userReq := CreateUserRequest{
        Email:             profile.Email,
        FirstName:         profile.FirstName,
        LastName:          profile.LastName,
        Phone:             profile.Phone,
        PreferredLanguage: "fr", // Default for Senegal
        TenantID:          profile.TenantID,
    }
    
    user, err := b.userClient.CreateUser(ctx, userReq)
    if err != nil {
        return nil, fmt.Errorf("failed to create user: %w", err)
    }
    
    // Assign renter role
    roleReq := AssignRoleRequest{
        UserID: user.ID,
        RoleID: "renter_role_id",
        Reason: "Account created from rental application",
    }
    
    if err := b.roleClient.AssignRole(ctx, roleReq); err != nil {
        return nil, fmt.Errorf("failed to assign renter role: %w", err)
    }
    
    // Link rental profile to user account
    profile.UserID = &user.ID
    
    return user, nil
}

func (b *UserManagementBridge) GetRenterMultiPropertyAccess(ctx context.Context, userID, tenantID domain.ID) ([]*PropertyAccess, error) {
    // Get user's active leases across multiple properties
    leases, err := b.leaseRepo.FindByTenant(ctx, userID, tenantID)
    if err != nil {
        return nil, err
    }
    
    var accessList []*PropertyAccess
    for _, lease := range leases {
        if lease.Status == LeaseStatusActive {
            access := &PropertyAccess{
                PropertyID: lease.PropertyID,
                LeaseID:    lease.ID,
                StartDate:  lease.StartDate,
                EndDate:    lease.EndDate,
                AccessType: "resident",
            }
            accessList = append(accessList, access)
        }
    }
    
    return accessList, nil
}
```

### Financial Module Integration

Integration for payment processing and financial reporting:

```go
type FinancialServiceBridge struct {
    financialClient FinancialServiceClient
    paymentRepo     RentPaymentRepository
}

func (b *FinancialServiceBridge) ProcessRentPayment(ctx context.Context, payment *RentPayment, paymentMethod string) (*FinancialTransaction, error) {
    // Create financial transaction
    transactionReq := CreateTransactionRequest{
        Amount:        payment.AmountDue,
        Currency:      payment.AmountDue.Currency,
        Type:          "rent_payment",
        Source:        "rental_module",
        SourceID:      payment.ID.String(),
        PaymentMethod: paymentMethod,
        Description:   fmt.Sprintf("Rent payment for lease %s", payment.LeaseID),
        TenantID:      payment.TenantID,
    }
    
    transaction, err := b.financialClient.CreateTransaction(ctx, transactionReq)
    if err != nil {
        return nil, fmt.Errorf("failed to create financial transaction: %w", err)
    }
    
    // Process payment
    processReq := ProcessPaymentRequest{
        TransactionID: transaction.ID,
        Amount:        payment.AmountDue,
        PaymentMethod: paymentMethod,
    }
    
    result, err := b.financialClient.ProcessPayment(ctx, processReq)
    if err != nil {
        return nil, fmt.Errorf("payment processing failed: %w", err)
    }
    
    // Update rental payment record
    payment.FinancialTransactionID = &transaction.ID
    payment.ExternalTransactionID = &result.ExternalTransactionID
    payment.ProcessorResponse = &result.ProcessorResponse
    
    if result.Status == "completed" {
        payment.RecordPayment(payment.AmountDue, paymentMethod, result.ExternalTransactionID, domain.SystemUserID)
    }
    
    return transaction, nil
}

func (b *FinancialServiceBridge) GenerateRentalIncomeReport(ctx context.Context, tenantID domain.ID, startDate, endDate time.Time) (*IncomeReport, error) {
    // Get payment data from rental module
    payments, err := b.paymentRepo.FindPaymentsDueInRange(ctx, startDate, endDate, tenantID)
    if err != nil {
        return nil, err
    }
    
    // Generate income report via financial module
    reportReq := GenerateReportRequest{
        Type:      "rental_income",
        StartDate: startDate,
        EndDate:   endDate,
        Payments:  payments,
        TenantID:  tenantID,
    }
    
    return b.financialClient.GenerateIncomeReport(ctx, reportReq)
}
```

### Notification System Integration

Comprehensive notification system for all rental events:

```go
type RentalNotificationService struct {
    notificationClient NotificationServiceClient
    templateService    TemplateService
}

func (n *RentalNotificationService) SendPaymentReminder(ctx context.Context, payment *RentPayment, reminderType string) error {
    // Get renter contact info
    lease, err := n.leaseRepo.GetByID(ctx, payment.LeaseID)
    if err != nil {
        return err
    }
    
    renter, err := n.renterRepo.GetByID(ctx, lease.TenantUserID)
    if err != nil {
        return err
    }
    
    // Load appropriate template
    template, err := n.templateService.GetTemplate(ctx, reminderType, renter.PreferredLanguage)
    if err != nil {
        return err
    }
    
    // Prepare notification data
    data := map[string]interface{}{
        "renter_name":    renter.GetFullName(),
        "amount_due":     payment.GetTotalAmountDue(),
        "due_date":       payment.DueDate,
        "days_overdue":   payment.GetDaysOverdue(),
        "late_fee":       payment.LateFeeAmount,
        "payment_link":   n.generatePaymentLink(payment.ID),
        "lease_address":  lease.PropertyAddress,
    }
    
    // Send notification
    notification := &Notification{
        Type:        NotificationTypeEmail,
        Recipients:  []string{renter.Email},
        Subject:     template.Subject,
        Content:     template.RenderContent(data),
        Priority:    n.getPriorityByType(reminderType),
        Metadata:    map[string]string{
            "payment_id": payment.ID.String(),
            "lease_id":   lease.ID.String(),
        },
    }
    
    return n.notificationClient.SendNotification(ctx, notification)
}

func (n *RentalNotificationService) SendLeaseExpirationNotice(ctx context.Context, lease *Lease, daysUntilExpiry int) error {
    // Similar implementation for lease expiration notices
    // Include renewal options and contact information
}

func (n *RentalNotificationService) SendWelcomeMessage(ctx context.Context, renter *RenterProfile) error {
    // Welcome message for new renters with important information
    // Include portal access, payment methods, emergency contacts
}
```

## Performance & Scalability

### Database Optimization

**Indexing Strategy:**
```sql
-- High-performance indexes for common queries
CREATE INDEX CONCURRENTLY idx_leases_tenant_status_dates 
    ON rental.leases(tenant_id, status, start_date, end_date);

CREATE INDEX CONCURRENTLY idx_payments_lease_status_due 
    ON rental.rent_payments(lease_id, status, due_date);

CREATE INDEX CONCURRENTLY idx_renter_profiles_tenant_email 
    ON rental.renter_profiles(tenant_id, email) 
    WHERE deleted_at IS NULL;

-- Partial indexes for active records
CREATE INDEX CONCURRENTLY idx_active_leases 
    ON rental.leases(property_id, tenant_id) 
    WHERE status = 'active';

CREATE INDEX CONCURRENTLY idx_overdue_payments 
    ON rental.rent_payments(tenant_id, due_date, amount_due) 
    WHERE status IN ('pending', 'overdue');

-- Composite indexes for search functionality
CREATE INDEX CONCURRENTLY idx_prospects_search 
    ON rental.prospects(tenant_id, status, created_at, source) 
    WHERE deleted_at IS NULL;
```

**Query Optimization:**
```go
// Optimized batch operations
func (r *PaymentRepository) FindOverduePaymentsWithLeaseInfo(ctx context.Context, tenantID domain.ID) ([]*PaymentWithLeaseInfo, error) {
    query := `
        SELECT 
            p.*,
            l.property_id,
            l.tenant_user_id,
            rp.first_name,
            rp.last_name,
            rp.email,
            rp.phone
        FROM rental.rent_payments p
        INNER JOIN rental.leases l ON p.lease_id = l.id
        INNER JOIN rental.renter_profiles rp ON l.tenant_user_id = rp.tenant_user_id
        WHERE p.tenant_id = $1 
          AND p.status IN ('pending', 'overdue')
          AND p.due_date < CURRENT_DATE
        ORDER BY p.due_date ASC, p.amount_due DESC
    `
    
    var results []*PaymentWithLeaseInfo
    return results, r.db.Raw(query, tenantID).Scan(&results).Error
}
```

### Caching Strategy

**Redis Caching Implementation:**
```go
type RentalCacheService struct {
    redisClient *redis.Client
    defaultTTL  time.Duration
}

func (c *RentalCacheService) CacheRenterProfile(ctx context.Context, profile *RenterProfile) error {
    key := fmt.Sprintf("renter_profile:%s:%s", profile.TenantID, profile.ID)
    data, err := json.Marshal(profile)
    if err != nil {
        return err
    }
    
    return c.redisClient.Set(ctx, key, data, c.defaultTTL).Err()
}

func (c *RentalCacheService) GetCachedRenterProfile(ctx context.Context, tenantID, profileID domain.ID) (*RenterProfile, error) {
    key := fmt.Sprintf("renter_profile:%s:%s", tenantID, profileID)
    data, err := c.redisClient.Get(ctx, key).Result()
    if err != nil {
        return nil, err
    }
    
    var profile RenterProfile
    err = json.Unmarshal([]byte(data), &profile)
    return &profile, err
}

// Cache invalidation on updates
func (c *RentalCacheService) InvalidateRenterProfile(ctx context.Context, tenantID, profileID domain.ID) error {
    key := fmt.Sprintf("renter_profile:%s:%s", tenantID, profileID)
    return c.redisClient.Del(ctx, key).Err()
}
```

**Cache Warming Strategy:**
```go
func (s *RenterProfileService) WarmCache(ctx context.Context, tenantID domain.ID) error {
    // Load frequently accessed renter profiles into cache
    activeRenters, err := s.renterRepo.FindActiveRenters(ctx, tenantID)
    if err != nil {
        return err
    }
    
    for _, renter := range activeRenters {
        s.cacheService.CacheRenterProfile(ctx, renter)
    }
    
    return nil
}
```

### Background Job Processing

**Automated Payment Processing:**
```go
type PaymentProcessingJob struct {
    paymentService *PaymentService
    scheduler      *cron.Cron
}

func (j *PaymentProcessingJob) Start() {
    // Process overdue payments daily at 6 AM
    j.scheduler.AddFunc("0 6 * * *", j.ProcessOverduePayments)
    
    // Generate monthly payment records at month start
    j.scheduler.AddFunc("0 0 1 * *", j.GenerateMonthlyPayments)
    
    // Send payment reminders
    j.scheduler.AddFunc("0 9 * * *", j.SendPaymentReminders)
    
    j.scheduler.Start()
}

func (j *PaymentProcessingJob) ProcessOverduePayments() {
    ctx := context.Background()
    tenants, err := j.getTenantList(ctx)
    if err != nil {
        log.Error("Failed to get tenant list", "error", err)
        return
    }
    
    for _, tenantID := range tenants {
        processed, err := j.paymentService.ProcessOverduePayments(ctx, tenantID, domain.SystemUserID, 200) // 2% late fee
        if err != nil {
            log.Error("Failed to process overdue payments", "tenant_id", tenantID, "error", err)
            continue
        }
        
        log.Info("Processed overdue payments", "tenant_id", tenantID, "count", processed)
    }
}
```

### Pagination & Query Optimization

**Cursor-Based Pagination:**
```go
type PaginationCursor struct {
    LastID    domain.ID `json:"last_id"`
    LastValue string    `json:"last_value"`
    HasMore   bool      `json:"has_more"`
}

func (r *LeaseRepository) ListWithCursor(ctx context.Context, tenantID domain.ID, cursor *PaginationCursor, limit int) ([]*Lease, *PaginationCursor, error) {
    query := r.db.WithContext(ctx).
        Where("tenant_id = ?", tenantID).
        Order("created_at DESC, id DESC").
        Limit(limit + 1) // Fetch one extra to determine if there are more records
    
    if cursor != nil && cursor.LastID.String() != "" {
        query = query.Where("(created_at, id) < (?, ?)", cursor.LastValue, cursor.LastID)
    }
    
    var leases []*Lease
    if err := query.Find(&leases).Error; err != nil {
        return nil, nil, err
    }
    
    hasMore := len(leases) > limit
    if hasMore {
        leases = leases[:limit] // Remove the extra record
    }
    
    var nextCursor *PaginationCursor
    if hasMore && len(leases) > 0 {
        lastLease := leases[len(leases)-1]
        nextCursor = &PaginationCursor{
            LastID:    lastLease.ID,
            LastValue: lastLease.CreatedAt.Format(time.RFC3339),
            HasMore:   true,
        }
    }
    
    return leases, nextCursor, nil
}
```

## Testing Strategy

### Unit Testing

**Domain Entity Tests:**
```go
func TestLease_Activate(t *testing.T) {
    tests := []struct {
        name          string
        lease         *Lease
        activatedBy   domain.ID
        expectedError string
    }{
        {
            name: "successful activation",
            lease: &Lease{
                Status:     LeaseStatusPending,
                SignedDate: timePtr(time.Now().AddDate(0, 0, -1)),
                StartDate:  time.Now().AddDate(0, 0, -1),
                EndDate:    time.Now().AddDate(1, 0, 0),
            },
            activatedBy:   testUserID,
            expectedError: "",
        },
        {
            name: "cannot activate unsigned lease",
            lease: &Lease{
                Status:    LeaseStatusDraft,
                StartDate: time.Now().AddDate(0, 0, -1),
                EndDate:   time.Now().AddDate(1, 0, 0),
            },
            activatedBy:   testUserID,
            expectedError: "lease must be signed before activation",
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := tt.lease.Activate(tt.activatedBy)
            
            if tt.expectedError != "" {
                assert.Error(t, err)
                assert.Contains(t, err.Error(), tt.expectedError)
            } else {
                assert.NoError(t, err)
                assert.Equal(t, LeaseStatusActive, tt.lease.Status)
                assert.NotNil(t, tt.lease.MoveInDate)
            }
        })
    }
}
```

**Service Layer Tests:**
```go
func TestPaymentService_ProcessPayment(t *testing.T) {
    // Setup mocks
    mockRepo := &MockRentPaymentRepository{}
    service := NewPaymentService(mockRepo, nil)
    
    payment := &RentPayment{
        ID:        testPaymentID,
        LeaseID:   testLeaseID,
        AmountDue: domain.Money{Amount: 100000, Currency: "XOF"},
        Status:    PaymentStatusPending,
    }
    
    mockRepo.On("GetByIDWithTenant", mock.Anything, testPaymentID, testTenantID).Return(payment, nil)
    mockRepo.On("Update", mock.Anything, mock.AnythingOfType("*RentPayment")).Return(nil)
    
    req := ProcessPaymentRequest{
        PaymentID:     testPaymentID,
        AmountPaid:    domain.Money{Amount: 100000, Currency: "XOF"},
        PaymentMethod: "bank_transfer",
        TransactionID: "TXN123",
    }
    
    response, err := service.ProcessPayment(context.Background(), req, testTenantID, testUserID)
    
    assert.NoError(t, err)
    assert.NotNil(t, response)
    assert.Equal(t, PaymentStatusPaid, response.Payment.Status)
    mockRepo.AssertExpectations(t)
}
```

### Integration Testing with TestContainers

**Database Integration Tests:**
```go
func TestLeaseRepository_Integration(t *testing.T) {
    // Setup test database container
    ctx := context.Background()
    pgContainer, err := postgres.RunContainer(ctx,
        testcontainers.WithImage("postgres:17"),
        postgres.WithDatabase("test_db"),
        postgres.WithUsername("test"),
        postgres.WithPassword("test"),
    )
    require.NoError(t, err)
    defer pgContainer.Terminate(ctx)
    
    // Get connection string and setup database
    connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
    require.NoError(t, err)
    
    db, err := gorm.Open(postgres.Open(connStr), &gorm.Config{})
    require.NoError(t, err)
    
    // Run migrations
    err = db.Exec("CREATE SCHEMA rental").Error
    require.NoError(t, err)
    
    err = db.AutoMigrate(&Lease{}, &RentPayment{}, &RenterProfile{})
    require.NoError(t, err)
    
    // Setup repository
    repo := NewLeaseRepository(db)
    
    // Test lease creation
    lease := &Lease{
        PropertyID:      domain.NewID(),
        TenantUserID:    domain.NewID(),
        LandlordID:      domain.NewID(),
        TenantID:        testTenantID,
        MonthlyRent:     domain.Money{Amount: 150000, Currency: "XOF"},
        SecurityDeposit: domain.Money{Amount: 300000, Currency: "XOF"},
        StartDate:       time.Now(),
        EndDate:         time.Now().AddDate(1, 0, 0),
        Status:          LeaseStatusDraft,
        CreatedBy:       testUserID,
        UpdatedBy:       testUserID,
    }
    
    err = repo.Create(ctx, lease)
    assert.NoError(t, err)
    assert.NotEqual(t, domain.ID{}, lease.ID)
    
    // Test retrieval
    retrieved, err := repo.GetByIDWithTenant(ctx, lease.ID, testTenantID)
    assert.NoError(t, err)
    assert.Equal(t, lease.PropertyID, retrieved.PropertyID)
    assert.Equal(t, lease.MonthlyRent.Amount, retrieved.MonthlyRent.Amount)
}
```

### Cross-Module Integration Tests

**Event-Driven Workflow Tests:**
```go
func TestRentalWorkflow_EndToEnd(t *testing.T) {
    // Setup test environment with all dependencies
    ctx := context.Background()
    testEnv := setupIntegrationTestEnvironment(t)
    defer testEnv.Cleanup()
    
    // Create prospect
    prospect := createTestProspect(t, testEnv)
    
    // Submit application
    applicationReq := SubmitApplicationRequest{
        PersonalInfo:   createTestPersonalInfo(),
        EmploymentInfo: createTestEmploymentInfo(),
        References:     createTestReferences(),
        ConsentCredit:  true,
    }
    
    err := testEnv.ProspectService.SubmitApplication(ctx, prospect.ID, applicationReq, testTenantID, testUserID)
    assert.NoError(t, err)
    
    // Approve prospect
    err = testEnv.ProspectService.Approve(ctx, prospect.ID, testUserID, "Application meets all criteria")
    assert.NoError(t, err)
    
    // Convert to renter
    renterProfile, err := testEnv.RenterService.CreateFromProspect(ctx, prospect.ID, testUserID)
    assert.NoError(t, err)
    
    // Create lease
    leaseReq := CreateLeaseRequest{
        PropertyID:      testPropertyID,
        TenantUserID:    renterProfile.TenantUserID,
        LandlordID:      testLandlordID,
        MonthlyRent:     domain.Money{Amount: 200000, Currency: "XOF"},
        SecurityDeposit: domain.Money{Amount: 400000, Currency: "XOF"},
        StartDate:       time.Now(),
        EndDate:         time.Now().AddDate(1, 0, 0),
    }
    
    lease, err := testEnv.LeaseService.CreateLease(ctx, leaseReq, testTenantID, testUserID)
    assert.NoError(t, err)
    
    // Verify payment schedule was created
    payments, err := testEnv.PaymentService.GetPaymentsByLease(ctx, lease.ID, testTenantID)
    assert.NoError(t, err)
    assert.True(t, len(payments.Payments) > 0)
    
    // Verify events were published
    testEnv.EventAsserter.AssertEventPublished("rental.lease.created")
    testEnv.EventAsserter.AssertEventPublished("rental.renter.activated")
}
```

### Mock Implementations

**Service Mocks for Testing:**
```go
type MockPropertyService struct {
    mock.Mock
}

func (m *MockPropertyService) GetProperty(ctx context.Context, propertyID, tenantID domain.ID) (*Property, error) {
    args := m.Called(ctx, propertyID, tenantID)
    return args.Get(0).(*Property), args.Error(1)
}

func (m *MockPropertyService) UpdatePropertyStatus(ctx context.Context, propertyID domain.ID, status string) error {
    args := m.Called(ctx, propertyID, status)
    return args.Error(0)
}

type MockFinancialService struct {
    mock.Mock
}

func (m *MockFinancialService) ProcessPayment(ctx context.Context, req PaymentRequest) (*PaymentResponse, error) {
    args := m.Called(ctx, req)
    return args.Get(0).(*PaymentResponse), args.Error(1)
}
```

## Monitoring & Observability

### Logging Strategy

**Structured Logging with Context:**
```go
type RentalLogger struct {
    logger *slog.Logger
}

func (l *RentalLogger) LogLeaseCreated(ctx context.Context, lease *Lease) {
    l.logger.InfoContext(ctx, "lease created",
        slog.String("lease_id", lease.ID.String()),
        slog.String("property_id", lease.PropertyID.String()),
        slog.String("tenant_user_id", lease.TenantUserID.String()),
        slog.String("tenant_id", lease.TenantID.String()),
        slog.Float64("monthly_rent", float64(lease.MonthlyRent.Amount)/100),
        slog.String("currency", lease.MonthlyRent.Currency),
        slog.Time("start_date", lease.StartDate),
        slog.Time("end_date", lease.EndDate),
        slog.String("status", string(lease.Status)),
    )
}

func (l *RentalLogger) LogPaymentProcessed(ctx context.Context, payment *RentPayment, success bool, error string) {
    fields := []slog.Attr{
        slog.String("payment_id", payment.ID.String()),
        slog.String("lease_id", payment.LeaseID.String()),
        slog.Float64("amount_paid", float64(payment.AmountPaid.Amount)/100),
        slog.String("payment_method", *payment.PaymentMethod),
        slog.Bool("success", success),
    }
    
    if error != "" {
        fields = append(fields, slog.String("error", error))
    }
    
    if success {
        l.logger.InfoContext(ctx, "payment processed successfully", fields...)
    } else {
        l.logger.ErrorContext(ctx, "payment processing failed", fields...)
    }
}
```

### Metrics Collection

**Prometheus Metrics:**
```go
type RentalMetrics struct {
    leasesCreatedTotal       *prometheus.CounterVec
    paymentsProcessedTotal   *prometheus.CounterVec
    paymentProcessingDuration *prometheus.HistogramVec
    overduePaymentsGauge     *prometheus.GaugeVec
    activeLeasesGauge        *prometheus.GaugeVec
}

func NewRentalMetrics() *RentalMetrics {
    return &RentalMetrics{
        leasesCreatedTotal: prometheus.NewCounterVec(
            prometheus.CounterOpts{
                Name: "rental_leases_created_total",
                Help: "Total number of leases created",
            },
            []string{"tenant_id", "property_type"},
        ),
        paymentsProcessedTotal: prometheus.NewCounterVec(
            prometheus.CounterOpts{
                Name: "rental_payments_processed_total",
                Help: "Total number of payments processed",
            },
            []string{"tenant_id", "payment_method", "status"},
        ),
        paymentProcessingDuration: prometheus.NewHistogramVec(
            prometheus.HistogramOpts{
                Name:    "rental_payment_processing_duration_seconds",
                Help:    "Duration of payment processing",
                Buckets: prometheus.DefBuckets,
            },
            []string{"tenant_id", "payment_method"},
        ),
        overduePaymentsGauge: prometheus.NewGaugeVec(
            prometheus.GaugeOpts{
                Name: "rental_overdue_payments_count",
                Help: "Number of overdue payments by tenant",
            },
            []string{"tenant_id"},
        ),
    }
}

func (m *RentalMetrics) RecordLeaseCreated(tenantID, propertyType string) {
    m.leasesCreatedTotal.WithLabelValues(tenantID, propertyType).Inc()
}

func (m *RentalMetrics) RecordPaymentProcessed(tenantID, paymentMethod, status string, duration time.Duration) {
    m.paymentsProcessedTotal.WithLabelValues(tenantID, paymentMethod, status).Inc()
    m.paymentProcessingDuration.WithLabelValues(tenantID, paymentMethod).Observe(duration.Seconds())
}
```

### Performance Monitoring

**Database Query Performance:**
```go
type QueryPerformanceMonitor struct {
    slowQueryThreshold time.Duration
    logger            *slog.Logger
}

func (m *QueryPerformanceMonitor) LogSlowQuery(operation string, duration time.Duration, query string, args []interface{}) {
    if duration > m.slowQueryThreshold {
        m.logger.Warn("slow database query detected",
            slog.String("operation", operation),
            slog.Duration("duration", duration),
            slog.String("query", query),
            slog.Any("args", args),
        )
    }
}
```

### Health Checks

**System Health Monitoring:**
```go
type RentalHealthChecker struct {
    leaseRepo   LeaseRepository
    paymentRepo RentPaymentRepository
    cacheService CacheService
}

func (h *RentalHealthChecker) CheckHealth(ctx context.Context) *HealthStatus {
    status := &HealthStatus{
        Service:   "rental",
        Timestamp: time.Now(),
        Checks:    make(map[string]CheckResult),
    }
    
    // Database connectivity check
    status.Checks["database"] = h.checkDatabase(ctx)
    
    // Cache connectivity check
    status.Checks["cache"] = h.checkCache(ctx)
    
    // Payment processing health
    status.Checks["payment_processing"] = h.checkPaymentProcessing(ctx)
    
    // Overall health determination
    status.Overall = h.determineOverallHealth(status.Checks)
    
    return status
}

func (h *RentalHealthChecker) checkDatabase(ctx context.Context) CheckResult {
    start := time.Now()
    _, err := h.leaseRepo.Count(ctx, testTenantID)
    duration := time.Since(start)
    
    if err != nil {
        return CheckResult{
            Status:   "unhealthy",
            Duration: duration,
            Error:    err.Error(),
        }
    }
    
    return CheckResult{
        Status:   "healthy",
        Duration: duration,
    }
}
```

### Error Tracking & Alerting

**Error Classification and Alerting:**
```go
type RentalErrorHandler struct {
    alertingService AlertingService
    errorTracker   ErrorTracker
}

func (h *RentalErrorHandler) HandlePaymentError(ctx context.Context, payment *RentPayment, err error) {
    errorContext := ErrorContext{
        Service:   "rental",
        Operation: "payment_processing",
        PaymentID: payment.ID.String(),
        LeaseID:   payment.LeaseID.String(),
        TenantID:  payment.TenantID.String(),
        Amount:    payment.AmountDue,
        Error:     err.Error(),
    }
    
    // Track error for analytics
    h.errorTracker.TrackError(ctx, errorContext)
    
    // Send alert for critical errors
    if h.isCriticalError(err) {
        alert := Alert{
            Severity:    "high",
            Service:     "rental",
            Title:       "Payment Processing Failure",
            Description: fmt.Sprintf("Payment processing failed for payment %s: %s", payment.ID, err.Error()),
            Context:     errorContext,
        }
        
        h.alertingService.SendAlert(ctx, alert)
    }
}

func (h *RentalErrorHandler) isCriticalError(err error) bool {
    criticalErrors := []string{
        "database connection",
        "financial service unavailable",
        "payment processor error",
    }
    
    errStr := strings.ToLower(err.Error())
    for _, critical := range criticalErrors {
        if strings.Contains(errStr, critical) {
            return true
        }
    }
    
    return false
}
```

---

**Document Version**: 2.0  
**Last Updated**: 2025-09-13  
**Next Review**: 2025-12-13  
**Owner**: MAAGI Architecture Team