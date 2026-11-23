# Property Management Agency - Complete Tenant Lifecycle Management

## Executive Summary

This proposal addresses the comprehensive tenant lifecycle management workflow for property management agencies (AI - Agence Immobilière) in the MAAGI system. Based on the specifications, the **three main players** are:

1. **Property Management Agency (AI)** - An organization with multiple roles including agency admin, property manager, finance manager, agent, and owner roles
2. **Property Owner** - Individual property owners who entrust their properties to the agency for management
3. **Tenant User/Renter** - Individuals who rent properties managed by the agency

The agency serves as the central hub managing all relationships between property owners and tenants, handling the complete tenant lifecycle from screening through offboarding.

## Current State Analysis

### Existing Implementation
- Basic tenant profile management in `internal/modules/rental/domain/tenant_profile.go`
- Simple lease creation workflow without screening gates
- No differentiation between agency and property manager workflows
- Missing screening criteria evaluation and documentation

### Identified Gaps
1. **No Screening Workflow**: Agencies cannot systematically evaluate tenant applications
2. **Missing Documentation**: No centralized storage for screening documents and reports
3. **Lack of Approval Gates**: Lease creation proceeds without mandatory screening approval
4. **No Risk Assessment**: Missing credit, employment, and reference verification workflows

## Proposed Solution

### 1. Screening Module Architecture

#### Domain Objects
```go
// New domain objects to add to rental module
type TenantApplication struct {
    domain.AggregateRoot
    
    // Application Details
    PropertyID       domain.ID    `json:"property_id"`
    ApplicantUserID  domain.ID    `json:"applicant_user_id"`
    AgencyID         domain.ID    `json:"agency_id"`
    ApplicationDate  time.Time    `json:"application_date"`
    
    // Screening Information
    EmploymentInfo   EmploymentDetails   `json:"employment_info"`
    CreditInfo       CreditInformation   `json:"credit_info"`
    References       []Reference         `json:"references"`
    BackgroundCheck  BackgroundCheckInfo `json:"background_check"`
    
    // Financial Assessment
    MonthlyIncome    domain.Money `json:"monthly_income"`
    Debts           []DebtInfo    `json:"debts"`
    
    // Application Status
    Status          ApplicationStatus    `json:"status"`
    ScreeningResult ScreeningResult     `json:"screening_result"`
    
    // Decision Tracking
    ReviewedBy      *domain.ID   `json:"reviewed_by,omitempty"`
    ReviewedAt      *time.Time   `json:"reviewed_at,omitempty"`
    DecisionReason  *string      `json:"decision_reason,omitempty"`
    
    // Documents
    Documents       []ApplicationDocument `json:"documents"`
}

type ScreeningCriteria struct {
    domain.ValueObject
    
    // Income Requirements
    MinIncomeRatio      float64 `json:"min_income_ratio"` // e.g., 3x rent
    MaxDebtToIncomeRatio float64 `json:"max_debt_to_income_ratio"`
    
    // Credit Requirements
    MinCreditScore      int  `json:"min_credit_score"`
    AllowNoCredit      bool `json:"allow_no_credit"`
    
    // Background Requirements
    RequireBackground   bool `json:"require_background"`
    AllowCriminalRecord bool `json:"allow_criminal_record"`
    
    // Reference Requirements
    MinReferences       int  `json:"min_references"`
    RequirePrevLandlord bool `json:"require_previous_landlord"`
    
    // Employment Requirements
    MinEmploymentMonths int  `json:"min_employment_months"`
    RequireProofOfIncome bool `json:"require_proof_of_income"`
}
```

#### Screening Workflow States
```go
type ApplicationStatus string

const (
    ApplicationStatusSubmitted   ApplicationStatus = "submitted"
    ApplicationStatusUnderReview ApplicationStatus = "under_review"
    ApplicationStatusPending     ApplicationStatus = "pending_documents"
    ApplicationStatusApproved    ApplicationStatus = "approved"
    ApplicationStatusRejected    ApplicationStatus = "rejected"
    ApplicationStatusWithdrawn   ApplicationStatus = "withdrawn"
)

type ScreeningResult string

const (
    ScreeningResultPending  ScreeningResult = "pending"
    ScreeningResultPassed   ScreeningResult = "passed"
    ScreeningResultFailed   ScreeningResult = "failed"
    ScreeningResultConditional ScreeningResult = "conditional"
)
```

### 2. Enhanced User Experience Flow

#### Agency Workflow
1. **Property Listing with Screening Criteria**
   - Agencies set screening requirements per property
   - Automated calculation of income requirements
   - Document requirements specification

2. **Application Submission Portal**
   - Tenant-facing application form with file uploads
   - Real-time validation against screening criteria
   - Progress tracking for incomplete applications

3. **Screening Dashboard**
   - Centralized view of all pending applications
   - Automated scoring based on criteria compliance
   - Document verification checklist
   - Integrated communication with applicants

4. **Decision Workflow**
   - Approval/rejection with mandatory reasoning
   - Automated notification to applicants
   - Lease creation trigger for approved applications

#### Integration with Existing Lease System
```go
// Enhanced lease creation with screening gate
func (l *LeaseService) CreateLeaseFromApplication(
    ctx context.Context, 
    applicationID domain.ID, 
    createdBy domain.ID,
) (*domain.Lease, error) {
    // Verify application is approved
    application, err := l.applicationRepo.GetByID(ctx, applicationID)
    if err != nil {
        return nil, err
    }
    
    if application.Status != ApplicationStatusApproved {
        return nil, fmt.Errorf("cannot create lease from non-approved application")
    }
    
    // Create lease with pre-populated data from application
    lease := domain.NewLeaseFromApplication(application, createdBy)
    
    // Continue with existing lease creation logic...
}
```

### 3. Database Schema Extensions

#### New Tables
```sql
-- Tenant Applications
CREATE TABLE rental.tenant_applications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    property_id UUID NOT NULL,
    applicant_user_id UUID NOT NULL,
    agency_id UUID NOT NULL,
    application_date TIMESTAMP NOT NULL,
    employment_info JSONB,
    credit_info JSONB,
    references JSONB,
    background_check JSONB,
    monthly_income JSONB,
    debts JSONB,
    status VARCHAR(20) NOT NULL DEFAULT 'submitted',
    screening_result VARCHAR(20) NOT NULL DEFAULT 'pending',
    reviewed_by UUID,
    reviewed_at TIMESTAMP,
    decision_reason TEXT,
    documents JSONB,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    
    CONSTRAINT fk_tenant_applications_property 
        FOREIGN KEY (property_id) REFERENCES property.properties(id),
    CONSTRAINT fk_tenant_applications_applicant 
        FOREIGN KEY (applicant_user_id) REFERENCES user_management.users(id),
    CONSTRAINT fk_tenant_applications_agency 
        FOREIGN KEY (agency_id) REFERENCES organization.organizations(id)
);

-- Screening Criteria per Property
CREATE TABLE rental.property_screening_criteria (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    property_id UUID NOT NULL,
    criteria JSONB NOT NULL,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    
    CONSTRAINT fk_screening_criteria_property 
        FOREIGN KEY (property_id) REFERENCES property.properties(id),
    UNIQUE(property_id, is_active) WHERE is_active = true
);

-- Application Documents
CREATE TABLE rental.application_documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    application_id UUID NOT NULL,
    document_type VARCHAR(50) NOT NULL,
    file_path TEXT NOT NULL,
    file_name TEXT NOT NULL,
    file_size BIGINT,
    mime_type VARCHAR(100),
    uploaded_at TIMESTAMP DEFAULT NOW(),
    uploaded_by UUID NOT NULL,
    verified_at TIMESTAMP,
    verified_by UUID,
    
    CONSTRAINT fk_application_documents_application 
        FOREIGN KEY (application_id) REFERENCES rental.tenant_applications(id) 
        ON DELETE CASCADE
);
```

### 4. API Endpoints

#### New REST Endpoints
```go
// Application Management
POST   /api/v1/rental/applications              // Submit new application
GET    /api/v1/rental/applications              // List applications (agency view)
GET    /api/v1/rental/applications/{id}         // Get application details
PUT    /api/v1/rental/applications/{id}         // Update application
DELETE /api/v1/rental/applications/{id}         // Withdraw application

// Screening Actions
POST   /api/v1/rental/applications/{id}/review  // Start review process
POST   /api/v1/rental/applications/{id}/approve // Approve application
POST   /api/v1/rental/applications/{id}/reject  // Reject application

// Document Management
POST   /api/v1/rental/applications/{id}/documents    // Upload document
GET    /api/v1/rental/applications/{id}/documents    // List documents
DELETE /api/v1/rental/applications/{id}/documents/{docId} // Delete document

// Screening Criteria
GET    /api/v1/rental/properties/{id}/screening-criteria    // Get criteria
POST   /api/v1/rental/properties/{id}/screening-criteria    // Set criteria
PUT    /api/v1/rental/properties/{id}/screening-criteria    // Update criteria

// Reports and Analytics
GET    /api/v1/rental/applications/analytics    // Screening analytics
GET    /api/v1/rental/applications/reports      // Screening reports
```

### 5. Frontend Components

#### Key UI Components
1. **Application Form Widget**
   - Multi-step form with progress indicator
   - Document upload with drag-and-drop
   - Real-time validation feedback

2. **Screening Dashboard**
   - Kanban-style application pipeline
   - Quick decision actions
   - Document preview and verification

3. **Criteria Configuration Panel**
   - Property-specific screening setup
   - Template-based criteria sets
   - Preview of applicant-facing requirements

### 6. Integration Points

#### With Existing Modules
- **Property Module**: Link screening criteria to property listings
- **User Management**: Applicant profile integration
- **Organization Module**: Agency-specific settings and permissions
- **Notification Module**: Application status updates and alerts

#### Third-Party Services (Future)
- Credit reporting APIs (Experian, TransUnion)
- Background check services
- Employment verification services
- Income verification platforms

## Implementation Phases

### Phase 1: Core Infrastructure (Sprint 1-2)
- Database schema creation
- Basic domain objects and repositories
- Core application submission workflow

### Phase 2: Screening Engine (Sprint 3-4)
- Criteria evaluation logic
- Document management system
- Basic approval/rejection workflow

### Phase 3: Enhanced UX (Sprint 5-6)
- Advanced dashboard and reporting
- Multi-step application forms
- Automated notifications and reminders

### Phase 4: Advanced Features (Sprint 7-8)
- Analytics and reporting
- Template management
- Bulk application processing

## Benefits

### For Agencies
- **Risk Mitigation**: Systematic tenant evaluation reduces bad debt risk
- **Efficiency**: Automated screening reduces manual review time
- **Compliance**: Standardized process ensures fair housing compliance
- **Documentation**: Complete audit trail for all decisions

### For Tenants
- **Transparency**: Clear understanding of requirements upfront
- **Speed**: Faster decision process with automated initial screening
- **Convenience**: Single portal for all application needs

### For System
- **Data Quality**: Richer tenant profiles for future decisions
- **Reporting**: Comprehensive analytics on screening effectiveness
- **Scalability**: Supports high-volume agency operations

## Risk Assessment

### Technical Risks
- **Data Security**: Sensitive financial information requires enhanced security
- **Performance**: Document storage and processing at scale
- **Integration**: Complexity of third-party service integrations

### Business Risks
- **Legal Compliance**: Fair housing and discrimination law compliance
- **User Adoption**: Change management for existing agency users
- **Cost**: Document storage and processing costs

## Success Metrics

### Key Performance Indicators
- **Application Processing Time**: Target <72 hours for complete applications
- **Approval Rate Accuracy**: Reduce lease defaults by 40%
- **User Satisfaction**: >4.5/5 rating from agency users
- **System Adoption**: 80% of agencies using screening within 6 months

### Technical Metrics
- **API Response Time**: <500ms for application operations
- **Document Upload Success**: >99% success rate
- **System Availability**: 99.9% uptime for screening services

## Tenant Lifecycle Management for Agencies

### 7. Agency Organization and Role-Based Access Control

#### Agency Internal Roles and Permissions
```go
type UserRole string

const (
    // Agency Internal Roles (Organization with multiple roles)
    RoleAgencyAdmin       UserRole = "agency_admin"        // Full system access
    RolePropertyManager   UserRole = "property_manager"    // Property & tenant management
    RoleFinanceManager    UserRole = "finance_manager"     // Financial operations
    RoleAgent            UserRole = "agent"               // Sales & leasing activities  
    RoleAgencyOwner      UserRole = "agency_owner"        // Agency ownership level
    RoleLegalAssistant   UserRole = "legal_assistant"     // Legal department
    RoleWorksManager     UserRole = "works_manager"       // Works department
    
    // External Players
    RolePropertyOwner    UserRole = "property_owner"      // Individual property owners
    RoleTenant          UserRole = "tenant"              // Tenant users/renters
)

type AccessControl struct {
    // Agency Internal Permissions (Organization with hierarchical access)
    AgencyInternalPermissions = map[UserRole]map[string][]string{
        RoleAgencyAdmin: {
            "property_owners": {"create", "read", "update", "delete"},
            "properties":      {"create", "read", "update", "delete"},
            "tenants":         {"create", "read", "update", "delete"},
            "leases":          {"create", "read", "update", "delete"},
            "payments":        {"create", "read", "update", "process"},
            "maintenance":     {"create", "read", "update", "assign", "close"},
            "reports":         {"full_access"},
            "financials":      {"full_access"},
            "legal":           {"full_access"},
            "system":          {"full_access"},
        },
        RolePropertyManager: {
            "property_owners": {"read", "update"},
            "properties":      {"create", "read", "update"},
            "tenants":         {"create", "read", "update", "delete"},
            "leases":          {"create", "read", "update", "activate", "terminate"},
            "payments":        {"read", "update", "process"},
            "maintenance":     {"create", "read", "update", "assign"},
            "reports":         {"property_reports", "tenant_reports"},
            "financials":      {"property_financials"},
        },
        RoleFinanceManager: {
            "payments":        {"create", "read", "update", "process", "reconcile"},
            "financials":      {"full_access"},
            "reports":         {"financial_reports"},
            "commissions":     {"calculate", "process"},
            "statements":      {"generate", "approve"},
        },
        RoleAgent: {
            "tenants":         {"create", "read", "update"},
            "leases":          {"create", "read"},
            "properties":      {"read"},
            "applications":    {"create", "read", "update"},
            "showings":        {"create", "read", "update"},
        },
        RoleLegalAssistant: {
            "leases":          {"read", "review", "register"},
            "legal":           {"create", "read", "update"},
            "contracts":       {"generate", "review"},
            "proceedings":     {"track", "manage"},
        },
        RoleWorksManager: {
            "maintenance":     {"create", "read", "update", "assign", "close"},
            "properties":      {"read", "inspect"},
            "vendors":         {"manage"},
            "inspections":     {"schedule", "conduct"},
        },
    }
    
    // Property Owner Permissions - External Portal Access
    PropertyOwnerPortalPermissions = map[string][]string{
        "properties":      {"read_own"}, // Only their properties
        "tenants":         {"read_basic_own"}, // Basic info for their properties only
        "leases":          {"read_own"}, // Their property leases only
        "payments":        {"read_own"}, // Their payment history only
        "maintenance":     {"read_own"}, // View only, no direct interaction
        "reports":         {"owner_reports"}, // Limited financial reports
        "statements":      {"read_own"}, // Their statements only
        "documents":       {"read_own"}, // Their documents only
        "communication":   {"agency_only"}, // Can only contact agency
    }
    
    // Tenant Portal Permissions
    TenantPortalPermissions = map[string][]string{
        "lease":           {"read_own"},
        "payments":        {"read_own", "make_payment"},
        "maintenance":     {"create", "read_own"},
        "documents":       {"read_own"},
        "communication":   {"agency_only"},
        "profile":         {"read", "update_contact"},
    }
}

// Permission checking middleware with agency role hierarchy
func CheckPermission(userRole UserRole, resource string, action string) bool {
    switch userRole {
    case RoleAgencyAdmin, RoleAgencyOwner:
        return true // Full system access
    case RolePropertyManager, RoleFinanceManager, RoleAgent, RoleLegalAssistant, RoleWorksManager:
        return checkAgencyRolePermission(userRole, resource, action)
    case RolePropertyOwner:
        return checkPropertyOwnerPortalPermission(resource, action)
    case RoleTenant:
        return checkTenantPortalPermission(resource, action)
    default:
        return false
    }
}
```

### 8. Payment Management System

#### Comprehensive Payment Processing
```go
type PaymentManagement struct {
    PaymentProcessor PaymentProcessor
    NotificationService NotificationService
    ReportingService ReportingService
}

type RentPayment struct {
    domain.AggregateRoot
    
    // Core Payment Info
    LeaseID         domain.ID       `json:"lease_id"`
    TenantID        domain.ID       `json:"tenant_id"`
    PropertyID      domain.ID       `json:"property_id"`
    AgencyID        domain.ID       `json:"agency_id"`
    PropertyOwnerID domain.ID       `json:"property_owner_id"`
    
    // Payment Details
    Amount          domain.Money    `json:"amount"`
    DueDate         time.Time       `json:"due_date"`
    PaymentDate     *time.Time      `json:"payment_date,omitempty"`
    PaymentMethod   PaymentMethod   `json:"payment_method"`
    TransactionID   *string         `json:"transaction_id,omitempty"`
    
    // Status Tracking
    Status          PaymentStatus   `json:"status"`
    LateFee         *domain.Money   `json:"late_fee,omitempty"`
    
    // Distribution (Agency manages split)
    AgencyFee       domain.Money    `json:"agency_fee"`
    OwnerAmount     domain.Money    `json:"owner_amount"`
    
    // Reconciliation
    ReconciledAt    *time.Time      `json:"reconciled_at,omitempty"`
    ReconciledBy    *domain.ID      `json:"reconciled_by,omitempty"`
}

// Automated payment collection and distribution
func (pm *PaymentManagement) ProcessMonthlyPayments(ctx context.Context) error {
    // Get all active leases
    activeLeases, err := pm.leaseRepo.FindActiveLeases(ctx)
    if err != nil {
        return err
    }
    
    for _, lease := range activeLeases {
        // Create payment record
        payment := &RentPayment{
            LeaseID:         lease.ID,
            TenantID:        lease.TenantUserID,
            PropertyID:      lease.PropertyID,
            AgencyID:        lease.AgencyID,
            PropertyOwnerID: lease.PropertyOwnerID,
            Amount:          lease.MonthlyRent,
            DueDate:         calculateDueDate(lease),
            Status:          PaymentStatusPending,
            AgencyFee:       calculateAgencyFee(lease.MonthlyRent),
            OwnerAmount:     calculateOwnerAmount(lease.MonthlyRent),
        }
        
        // Process automatic payment if enabled
        if lease.AutoPayEnabled {
            err := pm.ProcessAutomaticPayment(ctx, payment)
            if err != nil {
                pm.handlePaymentFailure(ctx, payment, err)
            }
        } else {
            // Send payment reminder
            pm.sendPaymentReminder(ctx, payment)
        }
    }
    
    return nil
}

// Payment dashboard for agencies
type PaymentDashboard struct {
    PendingPayments    []RentPayment     `json:"pending_payments"`
    OverduePayments    []RentPayment     `json:"overdue_payments"`
    ProcessedPayments  []RentPayment     `json:"processed_payments"`
    TotalCollected     domain.Money      `json:"total_collected"`
    TotalPending       domain.Money      `json:"total_pending"`
    TotalOverdue       domain.Money      `json:"total_overdue"`
    CollectionRate     float64           `json:"collection_rate"`
    AverageDelayDays   float64           `json:"average_delay_days"`
}
```

### 9. Maintenance Request Management

#### Agency-Centric Maintenance Workflow
```go
type MaintenanceRequest struct {
    domain.AggregateRoot
    
    // Request Details
    PropertyID      domain.ID              `json:"property_id"`
    TenantID        domain.ID              `json:"tenant_id"`
    AgencyID        domain.ID              `json:"agency_id"`
    PropertyOwnerID domain.ID              `json:"property_owner_id"`
    
    // Issue Information
    Category        MaintenanceCategory    `json:"category"`
    Priority        MaintenancePriority    `json:"priority"`
    Description     string                 `json:"description"`
    Location        string                 `json:"location"`
    Images          []string               `json:"images,omitempty"`
    
    // Assignment (Agency handles)
    AssignedTo      *domain.ID             `json:"assigned_to,omitempty"`
    VendorID        *domain.ID             `json:"vendor_id,omitempty"`
    EstimatedCost   *domain.Money          `json:"estimated_cost,omitempty"`
    ApprovalStatus  ApprovalStatus         `json:"approval_status"`
    
    // Timeline
    ReportedAt      time.Time              `json:"reported_at"`
    AcknowledgedAt  *time.Time             `json:"acknowledged_at,omitempty"`
    ScheduledFor    *time.Time             `json:"scheduled_for,omitempty"`
    CompletedAt     *time.Time             `json:"completed_at,omitempty"`
    
    // Status
    Status          MaintenanceStatus      `json:"status"`
    Resolution      *string                `json:"resolution,omitempty"`
    
    // Communication (Tenant <-> Agency only)
    Communications  []MaintenanceMessage   `json:"communications"`
    
    // Property owner is notified but not involved
    OwnerNotifiedAt *time.Time             `json:"owner_notified_at,omitempty"`
}

// Agency maintenance management service
func (ms *MaintenanceService) HandleMaintenanceRequest(
    ctx context.Context,
    request CreateMaintenanceRequest,
) (*MaintenanceRequest, error) {
    
    // Create maintenance request
    maintenance := &MaintenanceRequest{
        PropertyID:      request.PropertyID,
        TenantID:        request.TenantID,
        AgencyID:        request.AgencyID,
        PropertyOwnerID: getPropertyOwner(request.PropertyID),
        Category:        request.Category,
        Priority:        determinePriority(request),
        Description:     request.Description,
        Location:        request.Location,
        Images:          request.Images,
        ReportedAt:      time.Now(),
        Status:          MaintenanceStatusNew,
    }
    
    // Save request
    if err := ms.repo.Create(ctx, maintenance); err != nil {
        return nil, err
    }
    
    // Notify agency immediately
    ms.notifyAgency(ctx, maintenance)
    
    // Notify property owner (information only)
    ms.notifyPropertyOwner(ctx, maintenance, NotificationTypeInformational)
    
    // Auto-assign based on category and priority
    if maintenance.Priority == MaintenancePriorityEmergency {
        ms.autoAssignEmergency(ctx, maintenance)
    }
    
    return maintenance, nil
}

// Agency dashboard for maintenance
type MaintenanceDashboard struct {
    // Active requests by priority
    EmergencyRequests  []MaintenanceRequest `json:"emergency_requests"`
    HighPriority       []MaintenanceRequest `json:"high_priority"`
    MediumPriority     []MaintenanceRequest `json:"medium_priority"`
    LowPriority        []MaintenanceRequest `json:"low_priority"`
    
    // Statistics
    AverageResolutionTime time.Duration      `json:"avg_resolution_time"`
    OpenRequests          int                `json:"open_requests"`
    PendingApproval       int                `json:"pending_approval"`
    InProgress            int                `json:"in_progress"`
    
    // Vendor management
    ActiveVendors         []Vendor           `json:"active_vendors"`
    VendorPerformance     map[string]float64 `json:"vendor_performance"`
}
```

### 10. Tenant Offboarding and Lease Termination

#### Comprehensive Offboarding Workflow
```go
type OffboardingProcess struct {
    domain.AggregateRoot
    
    // Core Information
    LeaseID          domain.ID           `json:"lease_id"`
    TenantID         domain.ID           `json:"tenant_id"`
    PropertyID       domain.ID           `json:"property_id"`
    AgencyID         domain.ID           `json:"agency_id"`
    
    // Termination Details
    TerminationType  TerminationType     `json:"termination_type"`
    TerminationDate  time.Time           `json:"termination_date"`
    Reason           string              `json:"reason"`
    InitiatedBy      domain.ID           `json:"initiated_by"`
    
    // Checklist Items
    MoveOutInspection   InspectionResult `json:"move_out_inspection"`
    KeysReturned        bool             `json:"keys_returned"`
    PropertyCleaned     bool             `json:"property_cleaned"`
    DamagesAssessed     []DamageItem     `json:"damages_assessed"`
    
    // Financial Settlement
    SecurityDeposit     domain.Money     `json:"security_deposit"`
    Deductions          []Deduction      `json:"deductions"`
    RefundAmount        domain.Money     `json:"refund_amount"`
    FinalBillAmount     *domain.Money    `json:"final_bill_amount,omitempty"`
    
    // Status Tracking
    Status              OffboardingStatus `json:"status"`
    CompletedSteps      []string         `json:"completed_steps"`
    PendingSteps        []string         `json:"pending_steps"`
}

type TerminationType string

const (
    TerminationTypeNormal      TerminationType = "normal_completion"
    TerminationTypeEarlyTenant TerminationType = "early_tenant_initiated"
    TerminationTypeEarlyOwner  TerminationType = "early_owner_initiated"
    TerminationTypeEviction    TerminationType = "eviction"
    TerminationTypeMutual      TerminationType = "mutual_agreement"
)

// Eviction process management
type EvictionProcess struct {
    domain.AggregateRoot
    
    // Legal Requirements
    LeaseID             domain.ID        `json:"lease_id"`
    TenantID            domain.ID        `json:"tenant_id"`
    AgencyID            domain.ID        `json:"agency_id"`
    
    // Eviction Details
    GroundsForEviction  []EvictionGround `json:"grounds_for_eviction"`
    NoticeType          NoticeType       `json:"notice_type"`
    NoticeServedDate    time.Time        `json:"notice_served_date"`
    CureDeadline        *time.Time       `json:"cure_deadline,omitempty"`
    
    // Legal Proceedings
    CourtFilingDate     *time.Time       `json:"court_filing_date,omitempty"`
    HearingDate         *time.Time       `json:"hearing_date,omitempty"`
    JudgmentDate        *time.Time       `json:"judgment_date,omitempty"`
    EvictionDate        *time.Time       `json:"eviction_date,omitempty"`
    
    // Documentation
    Notices             []LegalNotice    `json:"notices"`
    Evidence            []Evidence       `json:"evidence"`
    CourtDocuments      []Document       `json:"court_documents"`
    
    // Status
    Status              EvictionStatus   `json:"status"`
    CurrentPhase        EvictionPhase    `json:"current_phase"`
}

// Agency-managed offboarding service
func (os *OffboardingService) InitiateOffboarding(
    ctx context.Context,
    leaseID domain.ID,
    terminationType TerminationType,
    reason string,
    initiatedBy domain.ID,
) (*OffboardingProcess, error) {
    
    lease, err := os.leaseRepo.GetByID(ctx, leaseID)
    if err != nil {
        return nil, err
    }
    
    // Create offboarding process
    offboarding := &OffboardingProcess{
        LeaseID:         leaseID,
        TenantID:        lease.TenantUserID,
        PropertyID:      lease.PropertyID,
        AgencyID:        lease.AgencyID,
        TerminationType: terminationType,
        TerminationDate: calculateTerminationDate(lease, terminationType),
        Reason:          reason,
        InitiatedBy:     initiatedBy,
        Status:          OffboardingStatusInitiated,
        SecurityDeposit: lease.SecurityDeposit,
    }
    
    // Initialize checklist based on termination type
    offboarding.PendingSteps = os.generateOffboardingChecklist(terminationType)
    
    // Handle eviction differently
    if terminationType == TerminationTypeEviction {
        return os.initiateEvictionProcess(ctx, offboarding)
    }
    
    // Schedule move-out inspection
    os.scheduleMoveOutInspection(ctx, offboarding)
    
    // Notify all parties
    os.notifyOffboardingInitiated(ctx, offboarding)
    
    return offboarding, nil
}
```

### 11. Agency Interface Components

#### Multi-Role Agency Dashboard
```typescript
interface AgencyDashboard {
    // Organization Overview (All agency roles can see)
    totalProperties: number;
    totalPropertyOwners: number;
    totalTenants: number;
    activeLeases: number;
    
    // Financial Overview (Finance Manager + Admin)
    monthlyRevenue: Money;
    agencyCommissions: Money;
    pendingPayments: Money;
    overduePayments: Money;
    collectionRate: number;
    
    // Operations Overview (Property Manager + Admin)
    openMaintenanceRequests: number;
    emergencyRequests: number;
    avgResolutionTime: string;
    pendingApplications: Application[];
    
    // Legal Overview (Legal Assistant + Admin)
    contractsToRegister: number;
    legalProceedings: LegalProceeding[];
    
    // Works Overview (Works Manager + Admin)
    scheduledInspections: Inspection[];
    ongoingWork: WorkOrder[];
    
    // Role-specific quick actions
    quickActions: QuickAction[];
}

// Agency internal interface with role-based views
const AgencyManagementInterface: React.FC = () => {
    const { userRole, agencyId } = useAuth();
    const [view, setView] = useState('dashboard');
    
    // Navigation items based on role
    const navigationItems = useMemo(() => {
        const baseItems = [
            { id: 'dashboard', label: 'Dashboard', icon: 'dashboard' }
        ];
        
        if (hasPermission(userRole, 'property_owners', 'read')) {
            baseItems.push({ id: 'owners', label: 'Property Owners', icon: 'owners' });
        }
        if (hasPermission(userRole, 'properties', 'read')) {
            baseItems.push({ id: 'properties', label: 'Properties', icon: 'properties' });
        }
        if (hasPermission(userRole, 'tenants', 'read')) {
            baseItems.push({ id: 'tenants', label: 'Tenants', icon: 'tenants' });
        }
        if (hasPermission(userRole, 'payments', 'read')) {
            baseItems.push({ id: 'payments', label: 'Payments', icon: 'payments' });
        }
        if (hasPermission(userRole, 'maintenance', 'read')) {
            baseItems.push({ id: 'maintenance', label: 'Maintenance', icon: 'maintenance' });
        }
        if (hasPermission(userRole, 'legal', 'read')) {
            baseItems.push({ id: 'legal', label: 'Legal', icon: 'legal' });
        }
        
        return baseItems;
    }, [userRole]);
    
    return (
        <AgencyLayout userRole={userRole}>
            <AgencyHeader>
                <AgencyLogo />
                <UserRoleBadge role={userRole} />
                <NotificationCenter />
            </AgencyHeader>
            
            <NavigationSidebar>
                {navigationItems.map(item => (
                    <NavItem 
                        key={item.id}
                        active={view === item.id} 
                        onClick={() => setView(item.id)}
                        icon={item.icon}
                    >
                        {item.label}
                    </NavItem>
                ))}
            </NavigationSidebar>
            
            <MainContent>
                {view === 'dashboard' && (
                    <RoleSpecificDashboard userRole={userRole} />
                )}
                {view === 'owners' && hasPermission(userRole, 'property_owners', 'read') && (
                    <PropertyOwnerManagement userRole={userRole} />
                )}
                {view === 'properties' && hasPermission(userRole, 'properties', 'read') && (
                    <PropertyManagement userRole={userRole} />
                )}
                {view === 'tenants' && hasPermission(userRole, 'tenants', 'read') && (
                    <TenantManagement userRole={userRole} />
                )}
                {view === 'payments' && hasPermission(userRole, 'payments', 'read') && (
                    <PaymentManagement userRole={userRole} />
                )}
                {view === 'maintenance' && hasPermission(userRole, 'maintenance', 'read') && (
                    <MaintenanceManagement userRole={userRole} />
                )}
                {view === 'legal' && hasPermission(userRole, 'legal', 'read') && (
                    <LegalManagement userRole={userRole} />
                )}
            </MainContent>
            
            <QuickActionsPanel userRole={userRole}>
                {getQuickActionsForRole(userRole).map(action => (
                    <QuickAction 
                        key={action.id}
                        icon={action.icon} 
                        onClick={action.handler}
                        disabled={!hasPermission(userRole, action.resource, action.permission)}
                    >
                        {action.label}
                    </QuickAction>
                ))}
            </QuickActionsPanel>
        </AgencyLayout>
    );
};

// Property owner portal interface (external)
const PropertyOwnerPortal: React.FC = () => {
    const { userId, managedByAgency } = useAuth();
    const [properties, setProperties] = useState<PropertySummary[]>([]);
    const [selectedProperty, setSelectedProperty] = useState<PropertySummary | null>(null);
    
    return (
        <OwnerPortalLayout>
            <PortalHeader>
                <Welcome>Welcome, Property Owner</Welcome>
                <AgencyInfo>
                    <AgencyLabel>Managed by: {managedByAgency.name}</AgencyLabel>
                    <ContactAgencyButton agency={managedByAgency} />
                </AgencyInfo>
            </PortalHeader>
            
            <PropertyPortfolio>
                <SectionTitle>Your Properties</SectionTitle>
                <PropertyGrid>
                    {properties.map(property => (
                        <PropertyCard 
                            key={property.id} 
                            onClick={() => setSelectedProperty(property)}
                            readOnly
                        >
                            <PropertyImage src={property.imageUrl} />
                            <PropertyInfo>
                                <Address>{property.address}</Address>
                                <TenantStatus>
                                    {property.currentTenant ? (
                                        <TenantBasicInfo>
                                            {/* Basic info only - no contact details */}
                                            <Name>{property.currentTenant.firstName} {property.currentTenant.lastName.charAt(0)}.</Name>
                                            <LeaseStatus>{property.leaseStatus}</LeaseStatus>
                                            <MoveInDate>Since {property.currentTenant.moveInDate}</MoveInDate>
                                        </TenantBasicInfo>
                                    ) : (
                                        <VacantStatus>
                                            <VacantBadge>Vacant</VacantBadge>
                                            <VacantSince>Since {property.vacantSince}</VacantSince>
                                        </VacantStatus>
                                    )}
                                </TenantStatus>
                                <FinancialSummary>
                                    <MonthlyRent>{property.monthlyRent}</MonthlyRent>
                                    <LastPayment status={property.lastPaymentStatus}>
                                        {property.lastPaymentDate}
                                    </LastPayment>
                                </FinancialSummary>
                            </PropertyInfo>
                        </PropertyCard>
                    ))}
                </PropertyGrid>
            </PropertyPortfolio>
            
            {selectedProperty && (
                <PropertyDetailsModal property={selectedProperty}>
                    <Tabs>
                        <Tab>Overview</Tab>
                        <Tab>Financial Statements</Tab>
                        <Tab>Maintenance History</Tab>
                        <Tab>Documents</Tab>
                    </Tabs>
                    
                    <TabContent>
                        {/* Read-only views with agency contact for actions */}
                        <RestrictedActionMessage>
                            For property management actions, please contact your agency directly.
                        </RestrictedActionMessage>
                    </TabContent>
                </PropertyDetailsModal>
            )}
            
            <AgencyContactPanel>
                <ContactTitle>Need Assistance?</ContactTitle>
                <ContactMethods>
                    <ContactMethod onClick={handleEmailAgency}>
                        <Icon name="email" />
                        Email Agency
                    </ContactMethod>
                    <ContactMethod onClick={handleCallAgency}>
                        <Icon name="phone" />
                        Call Agency
                    </ContactMethod>
                    <ContactMethod onClick={handleWhatsAppAgency}>
                        <Icon name="whatsapp" />
                        WhatsApp
                    </ContactMethod>
                </ContactMethods>
            </AgencyContactPanel>
            
            <DisclaimerPanel>
                <Note>
                    Your properties are professionally managed by {managedByAgency.name}. 
                    All tenant communications and property operations are handled by the agency 
                    to ensure optimal service and legal compliance.
                </Note>
            </DisclaimerPanel>
        </OwnerPortalLayout>
    );
};

// Tenant portal interface (external)
const TenantPortal: React.FC = () => {
    const { tenantProfile, currentLease, managedByAgency } = useAuth();
    
    return (
        <TenantPortalLayout>
            <TenantHeader>
                <Welcome>Welcome, {tenantProfile.firstName}</Welcome>
                <PropertyInfo>
                    <Address>{currentLease.property.address}</Address>
                    <ManagedBy>Managed by {managedByAgency.name}</ManagedBy>
                </PropertyInfo>
            </TenantHeader>
            
            <TenantActions>
                <ActionCard primary>
                    <ActionTitle>Rent Payment</ActionTitle>
                    <PaymentInfo>
                        <NextDue>{currentLease.nextPaymentDue}</NextDue>
                        <Amount>{currentLease.monthlyRent}</Amount>
                    </PaymentInfo>
                    <PaymentMethods>
                        <PaymentButton method="mobile_money">Mobile Money</PaymentButton>
                        <PaymentButton method="bank_transfer">Bank Transfer</PaymentButton>
                        <PaymentButton method="cash">Cash at Agency</PaymentButton>
                    </PaymentMethods>
                </ActionCard>
                
                <ActionCard>
                    <ActionTitle>Maintenance Request</ActionTitle>
                    <RequestButton onClick={handleMaintenanceRequest}>
                        Report Issue
                    </RequestButton>
                    <OpenRequests requests={tenantProfile.openMaintenanceRequests} />
                </ActionCard>
                
                <ActionCard>
                    <ActionTitle>Documents</ActionTitle>
                    <DocumentList>
                        <DocumentItem>Lease Contract</DocumentItem>
                        <DocumentItem>Payment Receipts</DocumentItem>
                        <DocumentItem>Inventory Reports</DocumentItem>
                    </DocumentList>
                </ActionCard>
                
                <ActionCard>
                    <ActionTitle>Contact Agency</ActionTitle>
                    <ContactOptions>
                        <ContactOption method="whatsapp">WhatsApp</ContactOption>
                        <ContactOption method="email">Email</ContactOption>
                        <ContactOption method="call">Call</ContactOption>
                    </ContactOptions>
                </ActionCard>
            </TenantActions>
        </TenantPortalLayout>
    );
};
```

### 12. Database Schema for Lifecycle Management

```sql
-- Payment Management
CREATE TABLE rental.rent_payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    lease_id UUID NOT NULL,
    property_id UUID NOT NULL,
    agency_id UUID NOT NULL,
    property_owner_id UUID NOT NULL,
    amount JSONB NOT NULL,
    due_date DATE NOT NULL,
    payment_date TIMESTAMP,
    payment_method VARCHAR(50),
    transaction_id VARCHAR(255),
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    late_fee JSONB,
    agency_fee JSONB NOT NULL,
    owner_amount JSONB NOT NULL,
    reconciled_at TIMESTAMP,
    reconciled_by UUID,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    
    CONSTRAINT fk_rent_payments_lease 
        FOREIGN KEY (lease_id) REFERENCES rental.leases(id),
    INDEX idx_payment_status (status, due_date),
    INDEX idx_payment_tenant (tenant_id, status)
);

-- Maintenance Requests
CREATE TABLE rental.maintenance_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    property_id UUID NOT NULL,
    tenant_user_id UUID NOT NULL,
    agency_id UUID NOT NULL,
    property_owner_id UUID NOT NULL,
    category VARCHAR(50) NOT NULL,
    priority VARCHAR(20) NOT NULL,
    description TEXT NOT NULL,
    location VARCHAR(255),
    images JSONB,
    assigned_to UUID,
    vendor_id UUID,
    estimated_cost JSONB,
    approval_status VARCHAR(20),
    reported_at TIMESTAMP NOT NULL,
    acknowledged_at TIMESTAMP,
    scheduled_for TIMESTAMP,
    completed_at TIMESTAMP,
    status VARCHAR(20) NOT NULL DEFAULT 'new',
    resolution TEXT,
    owner_notified_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    
    CONSTRAINT fk_maintenance_property 
        FOREIGN KEY (property_id) REFERENCES property.properties(id),
    CONSTRAINT fk_maintenance_tenant 
        FOREIGN KEY (tenant_user_id) REFERENCES user_management.users(id),
    INDEX idx_maintenance_status (status, priority),
    INDEX idx_maintenance_property (property_id, status)
);

-- Offboarding Process
CREATE TABLE rental.offboarding_processes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    lease_id UUID NOT NULL,
    tenant_user_id UUID NOT NULL,
    property_id UUID NOT NULL,
    agency_id UUID NOT NULL,
    termination_type VARCHAR(50) NOT NULL,
    termination_date DATE NOT NULL,
    reason TEXT NOT NULL,
    initiated_by UUID NOT NULL,
    move_out_inspection JSONB,
    keys_returned BOOLEAN DEFAULT false,
    property_cleaned BOOLEAN DEFAULT false,
    damages_assessed JSONB,
    security_deposit JSONB NOT NULL,
    deductions JSONB,
    refund_amount JSONB,
    final_bill_amount JSONB,
    status VARCHAR(20) NOT NULL DEFAULT 'initiated',
    completed_steps JSONB DEFAULT '[]',
    pending_steps JSONB DEFAULT '[]',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    
    CONSTRAINT fk_offboarding_lease 
        FOREIGN KEY (lease_id) REFERENCES rental.leases(id),
    INDEX idx_offboarding_status (status, termination_date)
);

-- Eviction Process
CREATE TABLE rental.eviction_processes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    lease_id UUID NOT NULL,
    tenant_user_id UUID NOT NULL,
    agency_id UUID NOT NULL,
    grounds_for_eviction JSONB NOT NULL,
    notice_type VARCHAR(50) NOT NULL,
    notice_served_date DATE NOT NULL,
    cure_deadline DATE,
    court_filing_date DATE,
    hearing_date DATE,
    judgment_date DATE,
    eviction_date DATE,
    notices JSONB,
    evidence JSONB,
    court_documents JSONB,
    status VARCHAR(20) NOT NULL DEFAULT 'notice_served',
    current_phase VARCHAR(50) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    
    CONSTRAINT fk_eviction_lease 
        FOREIGN KEY (lease_id) REFERENCES rental.leases(id),
    INDEX idx_eviction_status (status, current_phase)
);
```

## Updated Implementation Phases

### Phase 1: Core Infrastructure (Sprint 1-2)
- Database schema creation
- Basic domain objects and repositories
- Core application submission workflow
- Role-based access control setup

### Phase 2: Screening & Onboarding (Sprint 3-4)
- Criteria evaluation logic
- Document management system
- Basic approval/rejection workflow
- Tenant profile creation

### Phase 3: Lifecycle Management (Sprint 5-6)
- Payment processing system
- Maintenance request workflow
- Agency dashboard components
- Property owner interface

### Phase 4: Offboarding & Advanced Features (Sprint 7-8)
- Lease termination workflows
- Eviction process management
- Analytics and reporting
- Bulk operations and automation

## Conclusion

This comprehensive tenant screening and lifecycle management workflow transforms MAAGI into a complete property management platform that serves agencies, property owners, and tenants effectively. The system maintains clear separation of concerns with agencies managing all operational aspects while property owners maintain visibility without direct tenant interaction.

The proposed architecture ensures scalability, security, and compliance while providing intuitive interfaces tailored to each user type's specific needs and permissions.