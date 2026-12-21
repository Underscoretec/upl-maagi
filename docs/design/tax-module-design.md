# Tax Management Module - Design and Architecture Document

> **Superseded (2026-12-13)** by `docs/proposals/owner/tax/property-tax-management-redesign.md`. Kept as history.

## Executive Summary

The Tax Management Module is a critical component of the MAAGI Real Estate Management System, designed to handle comprehensive tax management for property owners across West Africa. This module ensures compliance with regional tax regulations, automates tax calculations and payments, manages tax notices and declarations, and tracks legal proceedings related to tax matters across multiple West African jurisdictions.

## 1. Business Context and Requirements

### 1.1 Business Overview

West African property tax systems typically require property owners to:
- Pay property taxes in periodic installments (varying by country: quarterly, bi-annual, or annual)
- File regular tax declarations (annual or bi-annual depending on jurisdiction)
- Submit amendment declarations when rental income or property value changes
- Handle tax notices and assessments from local authorities
- Manage penalties for late payments according to local regulations
- Track legal proceedings (court summons, property liens, seizure orders)
- Comply with different currencies (XOF, GHS, NGN, etc.) and exchange rates

### 1.2 Key Business Requirements

#### Tax Payment Management
- **Flexible Payment Schedules**: Support for quarterly, bi-annual, and annual payment cycles based on country requirements
- **Multi-Currency Support**: Handle payments in XOF (WAEMU), GHS (Ghana), NGN (Nigeria), SLE (Sierra Leone), LRD (Liberia)
- **Configurable Deadlines**: Country-specific payment deadlines and grace periods
- **Penalty Management**: Jurisdiction-specific penalty rates and calculation methods
- **Regional Payment Methods**: Bank transfers, mobile money (Orange Money, MTN Money, Airtel Money), cash payments

#### Tax Notice and Declaration
- **Flexible Declaration Cycles**: Annual, bi-annual, or custom cycles based on local requirements
- **Country-Specific Forms**: Support for different declaration formats across jurisdictions
- **Amendment Processes**: Variable amendment periods (30-180 days) based on local laws
- **Multi-Language Support**: English, French, Portuguese for different West African countries
- **Digital Signatures**: Support for local digital signature standards

#### Legal Proceedings
- **Regional Legal Systems**: Support for both common law (Nigeria, Ghana) and civil law (Senegal, Côte d'Ivoire) systems
- **Local Court Integration**: Interface with different court systems and procedures
- **Property Lien Management**: Track liens and encumbrances according to local property laws
- **Cross-Border Compliance**: Handle properties owned by foreign nationals with different tax obligations

### 1.3 Integration Requirements

The Tax Module must integrate with:
- **Property Module**: Property valuations and ownership information
- **Financial Module**: Payment processing and accounting
- **Owner Module**: Owner information and management mandates
- **Rental Module**: Rental income for tax calculations
- **Legal & Compliance Module**: Legal proceedings and document management

## 2. Domain Model Design

### 2.1 Core Aggregates

#### TaxAccount (Aggregate Root)
```go
type TaxAccount struct {
    domain.AggregateRoot
    PropertyID          domain.ID
    OwnerID            domain.ID
    TaxIdentifier      string // Official tax reference number
    Status             TaxAccountStatus
    CurrentAssessment  Money
    YearlyTaxAmount    Money
    
    // Regional Configuration
    Country            string // ISO country code (SN, GH, NG, etc.)
    TaxJurisdiction    string // State/Region/Province
    LocalTaxCode       string // Local authority tax code
    PaymentSchedule    PaymentScheduleType // QUARTERLY, BIANNUAL, ANNUAL
    Currency           string // XOF, GHS, NGN, SLE, LRD
    
    // Tax periods
    CurrentTaxYear     int
    TaxPeriodStart     time.Time
    TaxPeriodEnd       time.Time
    LastAssessmentDate time.Time
    NextPaymentDue     time.Time
    
    // Compliance status
    IsCompliant        bool
    ComplianceScore    float64
    LastAuditDate      *time.Time
    
    // Regional settings
    Language           string // en, fr, pt
    LegalSystem        LegalSystemType // COMMON_LAW, CIVIL_LAW
    
    // Relationships
    TaxNotices         []TaxNotice
    Payments           []TaxPayment
    Declarations       []TaxDeclaration
    Installments       []TaxInstallment
    LegalProceedings   []TaxLegalProceeding
}
```

#### TaxNotice
```go
type TaxNotice struct {
    domain.Entity
    TaxAccountID       domain.ID
    NoticeNumber       string
    NoticeType         TaxNoticeType
    IssuedDate         time.Time
    DueDate            time.Time
    
    // Assessment details
    PropertyValue      Money
    TaxRate           float64
    AssessedAmount    Money
    PenaltyAmount     Money
    TotalAmount       Money
    
    // Processing
    Status            NoticeStatus
    ProcessedDate     *time.Time
    ProcessedBy       *domain.ID
    
    // Document references
    DocumentURL       string
    DocumentHash      string
}
```

#### TaxPayment
```go
type TaxPayment struct {
    domain.Entity
    TaxAccountID      domain.ID
    InstallmentID     *domain.ID
    PaymentReference  string
    
    // Payment details
    Amount           Money
    PaymentDate      time.Time
    PaymentMethod    PaymentMethod
    
    // Period coverage
    TaxYear         int
    Quarter         int
    PeriodStart     time.Time
    PeriodEnd       time.Time
    
    // Status
    Status          PaymentStatus
    IsLate          bool
    DaysLate        int
    PenaltyApplied  Money
    
    // Reconciliation
    BankReference   string
    ReceiptNumber   string
    ReceiptURL      string
}
```

#### TaxDeclaration
```go
type TaxDeclaration struct {
    domain.Entity
    TaxAccountID     domain.ID
    DeclarationType  DeclarationType
    TaxYear         int
    
    // Declaration details
    PropertyValue    Money
    RentalIncome    Money
    Deductions      Money
    TaxableAmount   Money
    DeclaredTax     Money
    
    // Filing information
    FilingDate      time.Time
    FilingDeadline  time.Time
    FilingReference string
    
    // Status
    Status          DeclarationStatus
    IsAmendment     bool
    AmendmentReason string
    OriginalDeclID  *domain.ID
    
    // Validation
    IsValidated     bool
    ValidationDate  *time.Time
    ValidationNotes string
}
```

#### TaxInstallment
```go
type TaxInstallment struct {
    domain.Entity
    TaxAccountID    domain.ID
    TaxYear        int
    Quarter        int
    
    // Installment details
    DueDate        time.Time
    Amount         Money
    
    // Payment tracking
    Status         InstallmentStatus
    PaidAmount     Money
    PaidDate       *time.Time
    PaymentID      *domain.ID
    
    // Penalties
    IsOverdue      bool
    DaysOverdue    int
    PenaltyRate    float64
    PenaltyAmount  Money
    
    // Reminders
    RemindersSent  int
    LastReminder   *time.Time
}
```

### 2.2 Value Objects

```go
// Tax-specific value objects
type TaxAccountStatus string
const (
    TaxAccountStatusActive    TaxAccountStatus = "active"
    TaxAccountStatusSuspended TaxAccountStatus = "suspended"
    TaxAccountStatusClosed    TaxAccountStatus = "closed"
    TaxAccountStatusDisputed  TaxAccountStatus = "disputed"
)

type PaymentScheduleType string
const (
    PaymentScheduleQuarterly  PaymentScheduleType = "quarterly"
    PaymentScheduleBiannual   PaymentScheduleType = "biannual"  
    PaymentScheduleAnnual     PaymentScheduleType = "annual"
    PaymentScheduleMonthly    PaymentScheduleType = "monthly"
)

type LegalSystemType string
const (
    LegalSystemCommonLaw  LegalSystemType = "common_law"    // Nigeria, Ghana, Sierra Leone, Liberia
    LegalSystemCivilLaw   LegalSystemType = "civil_law"     // Senegal, Côte d'Ivoire, Burkina Faso, Mali
    LegalSystemMixed      LegalSystemType = "mixed"         // Some countries have hybrid systems
)

type TaxNoticeType string
const (
    NoticeTypeAnnualAssessment  TaxNoticeType = "annual_assessment"
    NoticeTypeSupplementary     TaxNoticeType = "supplementary"
    NoticeTypePenalty          TaxNoticeType = "penalty"
    NoticeTypeReminder         TaxNoticeType = "reminder"
    NoticeTypeLegal            TaxNoticeType = "legal"
    NoticeTypeRevaluation      TaxNoticeType = "revaluation"
    NoticeTypeExemption        TaxNoticeType = "exemption"
)

type DeclarationType string
const (
    DeclarationTypeAnnual     DeclarationType = "annual"
    DeclarationTypeAmendment  DeclarationType = "amendment"
    DeclarationTypeInitial    DeclarationType = "initial"
    DeclarationTypeFinal      DeclarationType = "final"
    DeclarationTypeBiannual   DeclarationType = "biannual"
)

type InstallmentStatus string
const (
    InstallmentStatusPending   InstallmentStatus = "pending"
    InstallmentStatusPaid      InstallmentStatus = "paid"
    InstallmentStatusPartial   InstallmentStatus = "partial"
    InstallmentStatusOverdue   InstallmentStatus = "overdue"
    InstallmentStatusCancelled InstallmentStatus = "cancelled"
)

type CountryTaxConfig struct {
    CountryCode       string
    CountryName       string
    Currency          string
    PaymentSchedule   PaymentScheduleType
    LegalSystem       LegalSystemType
    Language          string
    
    // Payment deadlines (month/day format)
    PaymentDeadlines  []PaymentDeadline
    GracePeriodDays   int
    PenaltyRate       float64
    MaxPenaltyRate    float64
    
    // Declaration requirements
    DeclarationCycle  DeclarationType
    DeclarationDeadline string // MM-DD format
    AmendmentPeriodDays int
    
    // Tax rates by property type
    TaxRates          map[string]float64
    ExemptionThreshold Money
}

type PaymentDeadline struct {
    Quarter     int    // 1-4 for quarterly, 1-2 for biannual, 1 for annual
    Month       int    // 1-12
    Day         int    // 1-31
    Description string // "Q1 Payment", "First Half", etc.
}

type TaxRate struct {
    Country       string
    PropertyType  string
    Location      string
    BaseRate      float64
    Multiplier    float64
    EffectiveDate time.Time
    ExpiryDate    *time.Time
    
    // Regional variations
    StateRate     float64
    LocalRate     float64
    TotalRate     float64
}

type TaxCalculation struct {
    Country         string
    PropertyValue   Money
    TaxRate        float64
    BaseAmount     Money
    Deductions     Money
    Exemptions     Money
    TaxableAmount  Money
    CalculatedTax  Money
    AppliedCredits Money
    FinalAmount    Money
    
    // Regional components
    NationalTax    Money
    StateTax       Money
    LocalTax       Money
}
```

### 2.3 Domain Events

```go
// Tax Notice Events
type TaxNoticeReceivedEvent struct {
    domain.BaseDomainEvent
    TaxAccountID   domain.ID
    NoticeNumber   string
    NoticeType     TaxNoticeType
    AssessedAmount Money
    DueDate        time.Time
}

type TaxAssessmentUpdatedEvent struct {
    domain.BaseDomainEvent
    TaxAccountID    domain.ID
    OldAssessment   Money
    NewAssessment   Money
    EffectiveDate   time.Time
}

// Payment Events
type TaxPaymentScheduledEvent struct {
    domain.BaseDomainEvent
    TaxAccountID   domain.ID
    InstallmentID  domain.ID
    Amount         Money
    DueDate        time.Time
}

type TaxInstallmentPaidEvent struct {
    domain.BaseDomainEvent
    TaxAccountID   domain.ID
    InstallmentID  domain.ID
    PaymentID      domain.ID
    Amount         Money
    PaymentDate    time.Time
}

type TaxPaymentOverdueEvent struct {
    domain.BaseDomainEvent
    TaxAccountID   domain.ID
    InstallmentID  domain.ID
    DaysOverdue    int
    PenaltyAmount  Money
}

// Declaration Events
type TaxDeclarationSubmittedEvent struct {
    domain.BaseDomainEvent
    TaxAccountID    domain.ID
    DeclarationID   domain.ID
    DeclarationType DeclarationType
    TaxYear        int
    DeclaredAmount Money
}

type AmendmentDeclarationFiledEvent struct {
    domain.BaseDomainEvent
    TaxAccountID     domain.ID
    DeclarationID    domain.ID
    OriginalAmount   Money
    AmendedAmount    Money
    Reason          string
}

// Legal Events
type TaxPenaltyAppliedEvent struct {
    domain.BaseDomainEvent
    TaxAccountID   domain.ID
    PenaltyAmount  Money
    Reason         string
    AppliedDate    time.Time
}

type TaxClearanceObtainedEvent struct {
    domain.BaseDomainEvent
    TaxAccountID        domain.ID
    ClearanceNumber     string
    ValidFrom          time.Time
    ValidUntil         time.Time
}

type LegalProceedingInitiatedEvent struct {
    domain.BaseDomainEvent
    TaxAccountID    domain.ID
    ProceedingType  string
    CaseNumber      string
    OutstandingAmount Money
}
```

## 3. Application Layer Design

### 3.1 Command Handlers

```go
// Tax Account Management
type TaxAccountService struct {
    repo           TaxAccountRepository
    eventPublisher EventPublisher
    propertyClient PropertyServiceClient
    financialClient FinancialServiceClient
}

func (s *TaxAccountService) CreateTaxAccount(ctx context.Context, cmd CreateTaxAccountCommand) (*TaxAccount, error)
func (s *TaxAccountService) UpdateAssessment(ctx context.Context, cmd UpdateAssessmentCommand) error
func (s *TaxAccountService) CalculateInstallments(ctx context.Context, accountID domain.ID) ([]TaxInstallment, error)
func (s *TaxAccountService) GetComplianceStatus(ctx context.Context, accountID domain.ID) (*ComplianceReport, error)

// Tax Payment Processing
type TaxPaymentService struct {
    repo           TaxPaymentRepository
    accountRepo    TaxAccountRepository
    eventPublisher EventPublisher
    paymentGateway PaymentGateway
}

func (s *TaxPaymentService) ProcessPayment(ctx context.Context, cmd ProcessTaxPaymentCommand) (*TaxPayment, error)
func (s *TaxPaymentService) ScheduleInstallments(ctx context.Context, accountID domain.ID, year int) error
func (s *TaxPaymentService) ApplyPenalty(ctx context.Context, installmentID domain.ID) error
func (s *TaxPaymentService) ReconcilePayment(ctx context.Context, bankRef string) error

// Tax Declaration Management
type TaxDeclarationService struct {
    repo           TaxDeclarationRepository
    accountRepo    TaxAccountRepository
    calculator     TaxCalculator
    eventPublisher EventPublisher
}

func (s *TaxDeclarationService) SubmitDeclaration(ctx context.Context, cmd SubmitDeclarationCommand) (*TaxDeclaration, error)
func (s *TaxDeclarationService) FileAmendment(ctx context.Context, cmd FileAmendmentCommand) (*TaxDeclaration, error)
func (s *TaxDeclarationService) ValidateDeclaration(ctx context.Context, declarationID domain.ID) error
func (s *TaxDeclarationService) GenerateDeclarationForm(ctx context.Context, accountID domain.ID, year int) (*DeclarationForm, error)

// Tax Notice Processing
type TaxNoticeService struct {
    repo           TaxNoticeRepository
    accountRepo    TaxAccountRepository
    documentStore  DocumentStore
    eventPublisher EventPublisher
}

func (s *TaxNoticeService) RecordNotice(ctx context.Context, cmd RecordTaxNoticeCommand) (*TaxNotice, error)
func (s *TaxNoticeService) ProcessNotice(ctx context.Context, noticeID domain.ID) error
func (s *TaxNoticeService) GenerateResponse(ctx context.Context, noticeID domain.ID) (*NoticeResponse, error)
func (s *TaxNoticeService) TrackDeadlines(ctx context.Context) ([]DeadlineAlert, error)
```

### 3.2 Query Handlers

```go
type TaxQueryService struct {
    readRepo TaxReadRepository
    cache    CacheService
}

// Account queries
func (s *TaxQueryService) GetTaxAccount(ctx context.Context, accountID domain.ID) (*TaxAccountDTO, error)
func (s *TaxQueryService) ListAccountsByOwner(ctx context.Context, ownerID domain.ID) ([]TaxAccountDTO, error)
func (s *TaxQueryService) GetAccountCompliance(ctx context.Context, accountID domain.ID) (*ComplianceDTO, error)

// Payment queries
func (s *TaxQueryService) GetPaymentHistory(ctx context.Context, accountID domain.ID, filters PaymentFilters) ([]TaxPaymentDTO, error)
func (s *TaxQueryService) GetUpcomingInstallments(ctx context.Context, accountID domain.ID) ([]InstallmentDTO, error)
func (s *TaxQueryService) GetOverduePayments(ctx context.Context, tenantID domain.ID) ([]OverduePaymentDTO, error)

// Declaration queries
func (s *TaxQueryService) GetDeclarations(ctx context.Context, accountID domain.ID, year int) ([]TaxDeclarationDTO, error)
func (s *TaxQueryService) GetPendingDeclarations(ctx context.Context, tenantID domain.ID) ([]PendingDeclarationDTO, error)

// Analytics queries
func (s *TaxQueryService) GetTaxAnalytics(ctx context.Context, filters AnalyticsFilters) (*TaxAnalyticsDTO, error)
func (s *TaxQueryService) GetComplianceReport(ctx context.Context, tenantID domain.ID, year int) (*ComplianceReportDTO, error)
```

### 3.3 Process Managers / Sagas

#### Quarterly Tax Payment Saga
```go
type QuarterlyTaxPaymentSaga struct {
    accountService     TaxAccountService
    paymentService     TaxPaymentService
    notificationService NotificationService
    reminderScheduler  ReminderScheduler
}

func (s *QuarterlyTaxPaymentSaga) Execute(ctx context.Context, accountID domain.ID) error {
    // 1. Calculate quarterly installments for the year
    // 2. Create installment records with due dates
    // 3. Schedule payment reminders (30, 15, 7, 1 days before)
    // 4. Process payments on due dates
    // 5. Apply late fees after grace period (5 days)
    // 6. Send overdue notices
    // 7. Escalate to legal if necessary (30 days overdue)
    // 8. Update compliance status
    // 9. Generate reports for authorities
}
```

#### Annual Tax Declaration Saga
```go
type AnnualTaxDeclarationSaga struct {
    declarationService TaxDeclarationService
    propertyService    PropertyServiceClient
    rentalService      RentalServiceClient
    documentService    DocumentService
}

func (s *AnnualTaxDeclarationSaga) Execute(ctx context.Context, accountID domain.ID, year int) error {
    // 1. Gather property valuation data
    // 2. Collect rental income information
    // 3. Calculate deductions and exemptions
    // 4. Generate pre-filled declaration form
    // 5. Send to owner for review (60 days before deadline)
    // 6. Process owner confirmations/amendments
    // 7. Submit declaration to authorities
    // 8. Track submission confirmation
    // 9. Store declaration documents
    // 10. Update tax account with new assessment
}
```

#### Tax Compliance Monitoring Saga
```go
type TaxComplianceMonitoringSaga struct {
    accountService    TaxAccountService
    paymentService    TaxPaymentService
    legalService      LegalServiceClient
    alertService      AlertService
}

func (s *TaxComplianceMonitoringSaga) Execute(ctx context.Context, tenantID domain.ID) error {
    // 1. Monitor all tax accounts for the tenant
    // 2. Track payment deadlines
    // 3. Calculate compliance scores
    // 4. Identify at-risk accounts
    // 5. Generate compliance alerts
    // 6. Prepare compliance reports
    // 7. Initiate preventive actions
    // 8. Track legal proceedings
    // 9. Update dashboards and metrics
}
```

## 4. Infrastructure Layer Design

### 4.1 Repository Interfaces

```go
type TaxAccountRepository interface {
    // CRUD operations
    Create(ctx context.Context, account *TaxAccount) error
    GetByID(ctx context.Context, id domain.ID) (*TaxAccount, error)
    GetByPropertyID(ctx context.Context, propertyID domain.ID) (*TaxAccount, error)
    Update(ctx context.Context, account *TaxAccount) error
    Delete(ctx context.Context, id domain.ID) error
    
    // Query operations
    ListByOwner(ctx context.Context, ownerID domain.ID, filters AccountFilters) ([]*TaxAccount, error)
    ListByStatus(ctx context.Context, status TaxAccountStatus, filters AccountFilters) ([]*TaxAccount, error)
    ListOverdue(ctx context.Context, tenantID domain.ID) ([]*TaxAccount, error)
    GetComplianceMetrics(ctx context.Context, tenantID domain.ID) (*ComplianceMetrics, error)
}

type TaxPaymentRepository interface {
    Create(ctx context.Context, payment *TaxPayment) error
    GetByID(ctx context.Context, id domain.ID) (*TaxPayment, error)
    Update(ctx context.Context, payment *TaxPayment) error
    
    ListByAccount(ctx context.Context, accountID domain.ID, filters PaymentFilters) ([]*TaxPayment, error)
    ListByDateRange(ctx context.Context, start, end time.Time) ([]*TaxPayment, error)
    GetTotalPaid(ctx context.Context, accountID domain.ID, year int) (Money, error)
    GetPaymentStatistics(ctx context.Context, tenantID domain.ID, period DateRange) (*PaymentStats, error)
}

type TaxInstallmentRepository interface {
    Create(ctx context.Context, installment *TaxInstallment) error
    GetByID(ctx context.Context, id domain.ID) (*TaxInstallment, error)
    Update(ctx context.Context, installment *TaxInstallment) error
    
    ListByAccount(ctx context.Context, accountID domain.ID, year int) ([]*TaxInstallment, error)
    ListUpcoming(ctx context.Context, tenantID domain.ID, days int) ([]*TaxInstallment, error)
    ListOverdue(ctx context.Context, tenantID domain.ID) ([]*TaxInstallment, error)
    MarkAsPaid(ctx context.Context, installmentID, paymentID domain.ID) error
}

type TaxDeclarationRepository interface {
    Create(ctx context.Context, declaration *TaxDeclaration) error
    GetByID(ctx context.Context, id domain.ID) (*TaxDeclaration, error)
    Update(ctx context.Context, declaration *TaxDeclaration) error
    
    ListByAccount(ctx context.Context, accountID domain.ID, filters DeclarationFilters) ([]*TaxDeclaration, error)
    GetByYear(ctx context.Context, accountID domain.ID, year int) (*TaxDeclaration, error)
    ListPending(ctx context.Context, tenantID domain.ID) ([]*TaxDeclaration, error)
    GetAmendmentHistory(ctx context.Context, originalID domain.ID) ([]*TaxDeclaration, error)
}

type TaxNoticeRepository interface {
    Create(ctx context.Context, notice *TaxNotice) error
    GetByID(ctx context.Context, id domain.ID) (*TaxNotice, error)
    Update(ctx context.Context, notice *TaxNotice) error
    
    ListByAccount(ctx context.Context, accountID domain.ID, filters NoticeFilters) ([]*TaxNotice, error)
    ListUnprocessed(ctx context.Context, tenantID domain.ID) ([]*TaxNotice, error)
    GetByNoticeNumber(ctx context.Context, noticeNumber string) (*TaxNotice, error)
    ListByDueDate(ctx context.Context, start, end time.Time) ([]*TaxNotice, error)
}
```

### 4.2 Database Schema

```sql
-- Tax Accounts table
CREATE TABLE tax_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    property_id UUID NOT NULL REFERENCES properties(id),
    owner_id UUID NOT NULL REFERENCES owners(id),
    tax_identifier VARCHAR(100) UNIQUE NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'active',
    
    -- Regional Configuration
    country VARCHAR(2) NOT NULL, -- ISO country code (SN, GH, NG, SL, LR, etc.)
    tax_jurisdiction VARCHAR(100), -- State/Region/Province
    local_tax_code VARCHAR(50), -- Local authority tax code
    payment_schedule VARCHAR(20) NOT NULL DEFAULT 'quarterly', -- quarterly, biannual, annual, monthly
    legal_system VARCHAR(20) NOT NULL DEFAULT 'civil_law', -- common_law, civil_law, mixed
    language VARCHAR(2) NOT NULL DEFAULT 'fr', -- en, fr, pt
    
    -- Assessment details
    current_assessment DECIMAL(15,2),
    yearly_tax_amount DECIMAL(15,2),
    currency VARCHAR(3) NOT NULL DEFAULT 'XOF', -- XOF, GHS, NGN, SLE, LRD
    
    -- Tax periods
    current_tax_year INTEGER NOT NULL,
    last_assessment_date TIMESTAMP,
    next_payment_due TIMESTAMP,
    
    -- Compliance
    is_compliant BOOLEAN DEFAULT true,
    compliance_score DECIMAL(5,2),
    last_audit_date TIMESTAMP,
    
    -- Metadata
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by UUID NOT NULL,
    updated_by UUID,
    
    -- Indexes
    INDEX idx_tax_accounts_tenant (tenant_id),
    INDEX idx_tax_accounts_property (property_id),
    INDEX idx_tax_accounts_owner (owner_id),
    INDEX idx_tax_accounts_status (status),
    INDEX idx_tax_accounts_compliance (is_compliant),
    INDEX idx_tax_accounts_next_payment (next_payment_due)
);

-- Tax Notices table
CREATE TABLE tax_notices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    tax_account_id UUID NOT NULL REFERENCES tax_accounts(id),
    notice_number VARCHAR(100) UNIQUE NOT NULL,
    notice_type VARCHAR(50) NOT NULL,
    
    -- Dates
    issued_date TIMESTAMP NOT NULL,
    due_date TIMESTAMP NOT NULL,
    processed_date TIMESTAMP,
    
    -- Assessment
    property_value DECIMAL(15,2),
    tax_rate DECIMAL(5,4),
    assessed_amount DECIMAL(15,2) NOT NULL,
    penalty_amount DECIMAL(15,2) DEFAULT 0,
    total_amount DECIMAL(15,2) NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'XOF',
    
    -- Status
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    processed_by UUID,
    
    -- Documents
    document_url TEXT,
    document_hash VARCHAR(256),
    
    -- Metadata
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    
    -- Indexes
    INDEX idx_tax_notices_account (tax_account_id),
    INDEX idx_tax_notices_status (status),
    INDEX idx_tax_notices_due_date (due_date),
    INDEX idx_tax_notices_type (notice_type)
);

-- Tax Payments table
CREATE TABLE tax_payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    tax_account_id UUID NOT NULL REFERENCES tax_accounts(id),
    installment_id UUID REFERENCES tax_installments(id),
    payment_reference VARCHAR(100) UNIQUE NOT NULL,
    
    -- Payment details
    amount DECIMAL(15,2) NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'XOF',
    payment_date TIMESTAMP NOT NULL,
    payment_method VARCHAR(50) NOT NULL,
    
    -- Period coverage
    tax_year INTEGER NOT NULL,
    quarter INTEGER,
    period_start DATE,
    period_end DATE,
    
    -- Status
    status VARCHAR(50) NOT NULL DEFAULT 'completed',
    is_late BOOLEAN DEFAULT false,
    days_late INTEGER DEFAULT 0,
    penalty_applied DECIMAL(15,2) DEFAULT 0,
    
    -- Reconciliation
    bank_reference VARCHAR(100),
    receipt_number VARCHAR(100),
    receipt_url TEXT,
    
    -- Metadata
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by UUID NOT NULL,
    
    -- Indexes
    INDEX idx_tax_payments_account (tax_account_id),
    INDEX idx_tax_payments_installment (installment_id),
    INDEX idx_tax_payments_year_quarter (tax_year, quarter),
    INDEX idx_tax_payments_date (payment_date),
    INDEX idx_tax_payments_status (status)
);

-- Tax Installments table
CREATE TABLE tax_installments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    tax_account_id UUID NOT NULL REFERENCES tax_accounts(id),
    tax_year INTEGER NOT NULL,
    quarter INTEGER NOT NULL CHECK (quarter BETWEEN 1 AND 4),
    
    -- Installment details
    due_date DATE NOT NULL,
    amount DECIMAL(15,2) NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'XOF',
    
    -- Payment tracking
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    paid_amount DECIMAL(15,2) DEFAULT 0,
    paid_date TIMESTAMP,
    payment_id UUID REFERENCES tax_payments(id),
    
    -- Penalties
    is_overdue BOOLEAN DEFAULT false,
    days_overdue INTEGER DEFAULT 0,
    penalty_rate DECIMAL(5,4) DEFAULT 0,
    penalty_amount DECIMAL(15,2) DEFAULT 0,
    
    -- Reminders
    reminders_sent INTEGER DEFAULT 0,
    last_reminder TIMESTAMP,
    
    -- Metadata
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    
    -- Constraints
    UNIQUE(tax_account_id, tax_year, quarter),
    
    -- Indexes
    INDEX idx_tax_installments_account (tax_account_id),
    INDEX idx_tax_installments_due_date (due_date),
    INDEX idx_tax_installments_status (status),
    INDEX idx_tax_installments_overdue (is_overdue)
);

-- Tax Declarations table
CREATE TABLE tax_declarations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    tax_account_id UUID NOT NULL REFERENCES tax_accounts(id),
    declaration_type VARCHAR(50) NOT NULL,
    tax_year INTEGER NOT NULL,
    
    -- Declaration details
    property_value DECIMAL(15,2),
    rental_income DECIMAL(15,2),
    deductions DECIMAL(15,2) DEFAULT 0,
    taxable_amount DECIMAL(15,2),
    declared_tax DECIMAL(15,2),
    currency VARCHAR(3) NOT NULL DEFAULT 'XOF',
    
    -- Filing information
    filing_date TIMESTAMP NOT NULL,
    filing_deadline DATE NOT NULL,
    filing_reference VARCHAR(100) UNIQUE,
    
    -- Status
    status VARCHAR(50) NOT NULL DEFAULT 'draft',
    is_amendment BOOLEAN DEFAULT false,
    amendment_reason TEXT,
    original_declaration_id UUID REFERENCES tax_declarations(id),
    
    -- Validation
    is_validated BOOLEAN DEFAULT false,
    validation_date TIMESTAMP,
    validation_notes TEXT,
    
    -- Supporting documents
    documents JSONB,
    
    -- Metadata
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by UUID NOT NULL,
    submitted_by UUID,
    
    -- Indexes
    INDEX idx_tax_declarations_account (tax_account_id),
    INDEX idx_tax_declarations_year (tax_year),
    INDEX idx_tax_declarations_type (declaration_type),
    INDEX idx_tax_declarations_status (status),
    INDEX idx_tax_declarations_deadline (filing_deadline)
);

-- Tax Legal Proceedings table
CREATE TABLE tax_legal_proceedings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    tax_account_id UUID NOT NULL REFERENCES tax_accounts(id),
    proceeding_type VARCHAR(50) NOT NULL,
    case_number VARCHAR(100) UNIQUE,
    
    -- Case details
    initiated_date TIMESTAMP NOT NULL,
    court_name VARCHAR(200),
    outstanding_amount DECIMAL(15,2),
    disputed_amount DECIMAL(15,2),
    currency VARCHAR(3) NOT NULL DEFAULT 'XOF',
    
    -- Status
    status VARCHAR(50) NOT NULL DEFAULT 'active',
    resolution_date TIMESTAMP,
    resolution_type VARCHAR(50),
    resolution_notes TEXT,
    
    -- Documents and events
    documents JSONB,
    events JSONB,
    
    -- Metadata
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by UUID NOT NULL,
    
    -- Indexes
    INDEX idx_tax_legal_account (tax_account_id),
    INDEX idx_tax_legal_status (status),
    INDEX idx_tax_legal_type (proceeding_type)
);

-- Country tax configuration table
CREATE TABLE country_tax_configs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    country_code VARCHAR(2) NOT NULL UNIQUE, -- SN, GH, NG, SL, LR, etc.
    country_name VARCHAR(100) NOT NULL,
    currency VARCHAR(3) NOT NULL, -- XOF, GHS, NGN, SLE, LRD
    payment_schedule VARCHAR(20) NOT NULL, -- quarterly, biannual, annual
    legal_system VARCHAR(20) NOT NULL, -- common_law, civil_law, mixed
    language VARCHAR(2) NOT NULL, -- en, fr, pt
    
    -- Payment configuration
    payment_deadlines JSONB NOT NULL, -- Array of {quarter, month, day, description}
    grace_period_days INTEGER DEFAULT 5,
    penalty_rate DECIMAL(5,4) DEFAULT 0.02, -- Monthly penalty rate
    max_penalty_rate DECIMAL(5,4) DEFAULT 0.50, -- Max 50% of original
    
    -- Declaration configuration
    declaration_cycle VARCHAR(20) NOT NULL DEFAULT 'annual',
    declaration_deadline VARCHAR(5) NOT NULL DEFAULT '12-31', -- MM-DD format
    amendment_period_days INTEGER DEFAULT 90,
    
    -- Default tax rates by property type
    tax_rates JSONB, -- {property_type: rate} mapping
    exemption_threshold DECIMAL(15,2) DEFAULT 0,
    
    -- Metadata
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by UUID NOT NULL,
    
    -- Sample data for major West African countries:
    -- Senegal: SN, XOF, quarterly, civil_law, fr
    -- Ghana: GH, GHS, annual, common_law, en  
    -- Nigeria: NG, NGN, annual, common_law, en
    -- Sierra Leone: SL, SLE, annual, common_law, en
    -- Liberia: LR, LRD, annual, common_law, en
);

-- Regional tax rates table (more granular than country config)
CREATE TABLE tax_rates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    country VARCHAR(2) NOT NULL REFERENCES country_tax_configs(country_code),
    state_province VARCHAR(100), -- State/Province/Region
    locality VARCHAR(100), -- City/District/Local Authority
    property_type VARCHAR(50) NOT NULL,
    
    -- Rate structure
    base_rate DECIMAL(5,4) NOT NULL,
    state_rate DECIMAL(5,4) DEFAULT 0, -- State/provincial rate
    local_rate DECIMAL(5,4) DEFAULT 0, -- Local government rate
    total_rate DECIMAL(5,4) NOT NULL, -- Computed total
    multiplier DECIMAL(5,2) DEFAULT 1.0,
    
    -- Validity
    effective_date DATE NOT NULL,
    expiry_date DATE,
    
    -- Additional rates
    penalty_rate DECIMAL(5,4), -- Override country default if set
    interest_rate DECIMAL(5,4) DEFAULT 0,
    
    -- Metadata
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by UUID NOT NULL,
    
    -- Indexes
    INDEX idx_tax_rates_country (country),
    INDEX idx_tax_rates_location (country, state_province, locality),
    INDEX idx_tax_rates_type_location (property_type, country, state_province),
    INDEX idx_tax_rates_effective (effective_date, expiry_date)
);
```

## 5. API Layer Design

### 5.1 REST API Endpoints

#### Tax Account Management
```yaml
Tax Accounts:
  POST   /api/v1/tax/accounts                 # Create tax account
  GET    /api/v1/tax/accounts                 # List tax accounts
  GET    /api/v1/tax/accounts/{id}            # Get tax account details
  PUT    /api/v1/tax/accounts/{id}            # Update tax account
  DELETE /api/v1/tax/accounts/{id}            # Delete tax account
  GET    /api/v1/tax/accounts/{id}/compliance # Get compliance status
  POST   /api/v1/tax/accounts/{id}/calculate  # Calculate tax amount
```

#### Tax Payments
```yaml
Payments:
  POST   /api/v1/tax/payments                      # Process payment
  GET    /api/v1/tax/payments                      # List payments
  GET    /api/v1/tax/payments/{id}                 # Get payment details
  GET    /api/v1/tax/accounts/{id}/payments        # Get account payments
  POST   /api/v1/tax/payments/{id}/reconcile       # Reconcile payment
  GET    /api/v1/tax/payments/{id}/receipt         # Download receipt

Installments:
  GET    /api/v1/tax/installments                  # List all installments
  GET    /api/v1/tax/installments/upcoming         # Get upcoming installments
  GET    /api/v1/tax/installments/overdue          # Get overdue installments
  GET    /api/v1/tax/accounts/{id}/installments    # Get account installments
  POST   /api/v1/tax/installments/{id}/pay         # Pay installment
  POST   /api/v1/tax/installments/{id}/reminder    # Send reminder
```

#### Tax Declarations
```yaml
Declarations:
  POST   /api/v1/tax/declarations                  # Submit declaration
  GET    /api/v1/tax/declarations                  # List declarations
  GET    /api/v1/tax/declarations/{id}             # Get declaration details
  PUT    /api/v1/tax/declarations/{id}             # Update declaration
  POST   /api/v1/tax/declarations/{id}/submit      # Submit to authorities
  POST   /api/v1/tax/declarations/{id}/amend       # File amendment
  GET    /api/v1/tax/declarations/{id}/form        # Generate form
  POST   /api/v1/tax/declarations/{id}/validate    # Validate declaration
```

#### Tax Notices
```yaml
Notices:
  POST   /api/v1/tax/notices                       # Record notice
  GET    /api/v1/tax/notices                       # List notices
  GET    /api/v1/tax/notices/{id}                  # Get notice details
  PUT    /api/v1/tax/notices/{id}                  # Update notice
  POST   /api/v1/tax/notices/{id}/process          # Process notice
  POST   /api/v1/tax/notices/{id}/respond          # Generate response
  GET    /api/v1/tax/notices/deadlines             # Get upcoming deadlines
```

#### Analytics and Reports
```yaml
Analytics:
  GET    /api/v1/tax/analytics/summary             # Tax summary dashboard
  GET    /api/v1/tax/analytics/compliance          # Compliance metrics
  GET    /api/v1/tax/analytics/payments            # Payment analytics
  GET    /api/v1/tax/analytics/penalties           # Penalty analysis
  GET    /api/v1/tax/reports/annual                # Annual tax report
  GET    /api/v1/tax/reports/quarterly             # Quarterly report
  POST   /api/v1/tax/reports/custom                # Generate custom report
```

### 5.2 Request/Response DTOs

```go
// Request DTOs
type CreateTaxAccountRequest struct {
    PropertyID    string  `json:"property_id" validate:"required,uuid"`
    OwnerID       string  `json:"owner_id" validate:"required,uuid"`
    TaxIdentifier string  `json:"tax_identifier" validate:"required"`
    YearlyAmount  float64 `json:"yearly_amount" validate:"required,min=0"`
}

type ProcessPaymentRequest struct {
    AccountID      string  `json:"account_id" validate:"required,uuid"`
    InstallmentID  string  `json:"installment_id,omitempty" validate:"omitempty,uuid"`
    Amount         float64 `json:"amount" validate:"required,min=0"`
    PaymentMethod  string  `json:"payment_method" validate:"required,oneof=bank_transfer cash mobile_money"`
    BankReference  string  `json:"bank_reference,omitempty"`
}

type SubmitDeclarationRequest struct {
    AccountID     string  `json:"account_id" validate:"required,uuid"`
    TaxYear       int     `json:"tax_year" validate:"required,min=2020"`
    PropertyValue float64 `json:"property_value" validate:"required,min=0"`
    RentalIncome  float64 `json:"rental_income" validate:"min=0"`
    Deductions    float64 `json:"deductions" validate:"min=0"`
}

// Response DTOs
type TaxAccountResponse struct {
    ID                string    `json:"id"`
    PropertyID        string    `json:"property_id"`
    OwnerID           string    `json:"owner_id"`
    TaxIdentifier     string    `json:"tax_identifier"`
    Status            string    `json:"status"`
    CurrentAssessment float64   `json:"current_assessment"`
    YearlyTaxAmount   float64   `json:"yearly_tax_amount"`
    InstallmentAmount float64   `json:"installment_amount"`
    NextPaymentDue    time.Time `json:"next_payment_due"`
    IsCompliant       bool      `json:"is_compliant"`
    ComplianceScore   float64   `json:"compliance_score"`
}

type PaymentResponse struct {
    ID               string    `json:"id"`
    AccountID        string    `json:"account_id"`
    Amount           float64   `json:"amount"`
    PaymentDate      time.Time `json:"payment_date"`
    PaymentMethod    string    `json:"payment_method"`
    Status           string    `json:"status"`
    ReceiptNumber    string    `json:"receipt_number"`
    ReceiptURL       string    `json:"receipt_url"`
}

type ComplianceReportResponse struct {
    AccountID          string    `json:"account_id"`
    ComplianceStatus   string    `json:"compliance_status"`
    ComplianceScore    float64   `json:"compliance_score"`
    PaymentsOnTime     int       `json:"payments_on_time"`
    PaymentsLate       int       `json:"payments_late"`
    TotalPenalties     float64   `json:"total_penalties"`
    OutstandingAmount  float64   `json:"outstanding_amount"`
    LastPaymentDate    time.Time `json:"last_payment_date"`
    NextPaymentDue     time.Time `json:"next_payment_due"`
    Recommendations    []string  `json:"recommendations"`
}
```

## 6. Integration Architecture

### 6.1 Module Integration Points

#### Property Module Integration
```go
type PropertyServiceClient interface {
    GetProperty(ctx context.Context, propertyID domain.ID) (*PropertyInfo, error)
    GetPropertyValuation(ctx context.Context, propertyID domain.ID) (*PropertyValuation, error)
    GetPropertyOwner(ctx context.Context, propertyID domain.ID) (*OwnerInfo, error)
    UpdatePropertyTaxStatus(ctx context.Context, propertyID domain.ID, status TaxComplianceStatus) error
}
```

#### Financial Module Integration
```go
type FinancialServiceClient interface {
    ProcessPayment(ctx context.Context, payment PaymentRequest) (*PaymentResult, error)
    RecordTransaction(ctx context.Context, transaction TransactionRecord) error
    GenerateInvoice(ctx context.Context, invoice InvoiceRequest) (*Invoice, error)
    GetAccountBalance(ctx context.Context, accountID domain.ID) (*AccountBalance, error)
}
```

#### Rental Module Integration
```go
type RentalServiceClient interface {
    GetRentalIncome(ctx context.Context, propertyID domain.ID, year int) (*RentalIncomeReport, error)
    GetLeaseAgreements(ctx context.Context, propertyID domain.ID) ([]*LeaseInfo, error)
    NotifyTenantTaxChange(ctx context.Context, leaseID domain.ID, taxChange TaxChangeNotice) error
}
```

### 6.2 Event-Driven Integration

```go
// Subscribed Events from Other Modules
type TaxEventSubscriber struct {
    taxService TaxAccountService
}

func (s *TaxEventSubscriber) HandlePropertyRegistered(event PropertyRegisteredEvent) error {
    // Create tax account for new property
}

func (s *TaxEventSubscriber) HandlePropertySold(event PropertySoldEvent) error {
    // Transfer tax account to new owner
}

func (s *TaxEventSubscriber) HandleLeaseAgreementSigned(event LeaseAgreementSignedEvent) error {
    // Update tax calculations based on rental income
}

func (s *TaxEventSubscriber) HandlePaymentReceived(event PaymentReceivedEvent) error {
    // Process tax payment if applicable
}

// Published Events to Other Modules
type TaxEventPublisher struct {
    eventBus EventBus
}

func (p *TaxEventPublisher) PublishTaxPaymentProcessed(payment TaxPayment) error
func (p *TaxEventPublisher) PublishTaxComplianceUpdated(account TaxAccount) error
func (p *TaxEventPublisher) PublishLegalProceedingInitiated(proceeding LegalProceeding) error
```

## 7. Business Rules and Invariants

### 7.1 Core Business Rules by Region

#### 7.1.1 WAEMU Countries (Senegal, Côte d'Ivoire, Mali, Burkina Faso)
1. **Payment Schedule Rules**
   - Quarterly installments: March 15, June 15, September 15, December 15
   - Grace period: 5-15 days (varies by country)
   - Late payment penalty: 1.5-2.5% per month
   - Maximum penalty: 50% of original amount

2. **Declaration Rules**
   - Annual declarations by December 31
   - Amendment period: 90 days from change
   - Rental income change threshold: 10%
   - Currency: XOF (West African CFA Franc)

#### 7.1.2 Ghana
1. **Payment Schedule Rules**
   - Annual payments due by March 31
   - Property rate varies by district
   - Penalty: 5% per annum on overdue amounts
   - Currency: GHS (Ghana Cedi)

2. **Declaration Rules**
   - Annual property return by January 31
   - Amendment period: 60 days
   - Digital filing mandatory for properties > GHS 50,000

#### 7.1.3 Nigeria
1. **Payment Schedule Rules**
   - Annual payments (varies by state)
   - Lagos: Due by March 31
   - Federal Capital Territory: Due by December 31
   - Penalty: 10-20% per annum (state-dependent)
   - Currency: NGN (Nigerian Naira)

2. **Declaration Rules**
   - Annual property tax returns
   - Self-assessment system in major states
   - Amendment period: 30-90 days (state-dependent)

#### 7.1.4 Sierra Leone & Liberia
1. **Payment Schedule Rules**
   - Annual property tax
   - Sierra Leone: Due by April 30 (SLE - Sierra Leone Leone)
   - Liberia: Due by March 31 (LRD - Liberian Dollar/USD accepted)
   - Penalty: 2-5% per month

### 7.2 Universal Business Rules

1. **Multi-Currency Compliance**
   - Exchange rate updates daily for cross-border properties
   - Payment acceptance in local currency only
   - Conversion rates locked at payment time

2. **Cross-Border Ownership**
   - Foreign owners subject to additional withholding tax (5-15%)
   - Enhanced documentation requirements
   - Mandatory local tax representative in some jurisdictions

3. **Legal Proceeding Triggers**
   - Common law countries: Court proceedings after 60-90 days
   - Civil law countries: Administrative procedures after 120 days
   - Property lien registration varies by jurisdiction

4. **Compliance Scoring (Universal)**
   - Payment timeliness: 40%
   - Declaration accuracy: 25%
   - Documentation completeness: 20%
   - Legal compliance: 15%

### 7.3 Domain Invariants

```go
// Domain Invariants
func (ta *TaxAccount) ValidateInvariants() error {
    // Validate country-specific payment schedule
    config := GetCountryTaxConfig(ta.Country)
    if !config.IsValidPaymentSchedule(ta.PaymentSchedule) {
        return ErrInvalidPaymentSchedule
    }
    
    // Validate currency matches country
    if ta.Currency != config.Currency {
        return ErrCurrencyMismatch
    }
    
    // Cannot be compliant with overdue payments
    if ta.HasOverduePayments() && ta.IsCompliant {
        return ErrInvalidComplianceStatus
    }
    
    // Compliance score must be between 0 and 100
    if ta.ComplianceScore < 0 || ta.ComplianceScore > 100 {
        return ErrInvalidComplianceScore
    }
    
    // Legal system must match country
    expectedLegalSystem := GetLegalSystem(ta.Country)
    if ta.LegalSystem != expectedLegalSystem {
        return ErrInvalidLegalSystem
    }
    
    return nil
}

func (tp *TaxPayment) ValidateInvariants() error {
    // Payment amount must be positive
    if tp.Amount <= 0 {
        return ErrInvalidPaymentAmount
    }
    
    // Currency must be valid for the country
    if !IsValidCurrency(tp.Currency) {
        return ErrInvalidCurrency
    }
    
    // Late payment penalty validation varies by country
    config := GetCountryTaxConfig(ta.Country)
    if tp.IsLate && !config.ValidatePenalty(tp.PenaltyApplied, tp.Amount, tp.DaysLate) {
        return ErrInvalidPenaltyCalculation
    }
    
    // Payment date cannot be in future
    if tp.PaymentDate.After(time.Now()) {
        return ErrFuturePaymentDate
    }
    
    return nil
}

func (td *TaxDeclaration) ValidateInvariants() error {
    // Declaration type must be supported in country
    config := GetCountryTaxConfig(td.Country)
    if !config.SupportsDeclarationType(td.DeclarationType) {
        return ErrUnsupportedDeclarationType
    }
    
    // Amendment period validation
    if td.IsAmendment {
        maxAmendmentDays := config.AmendmentPeriodDays
        if time.Since(td.OriginalFilingDate).Hours()/24 > float64(maxAmendmentDays) {
            return ErrAmendmentPeriodExpired
        }
    }
    
    return nil
}
```

## 8. Security and Compliance

### 8.1 Security Measures

1. **Data Protection**
   - Encryption of sensitive tax information at rest
   - TLS for all API communications
   - PII data masking in logs
   - Audit trails for all tax operations

2. **Access Control**
   - Role-based access control (RBAC)
   - Multi-factor authentication for tax operations
   - IP whitelisting for authority integrations
   - API rate limiting

3. **Document Security**
   - Digital signatures for declarations
   - Document hash verification
   - Secure document storage with versioning
   - Access logs for all document views/downloads

### 8.2 Compliance Requirements

1. **Multi-Jurisdictional Regulatory Compliance**
   - **WAEMU (Senegal, Côte d'Ivoire, Mali, Burkina Faso)**: WAEMU tax harmonization directives
   - **Nigeria**: Federal and state tax compliance (FIRS, Lagos State, FCT, etc.)
   - **Ghana**: Ghana Revenue Authority (GRA) requirements
   - **Sierra Leone**: National Revenue Authority (NRA) compliance
   - **Liberia**: Liberia Revenue Authority (LRA) requirements
   - **GDPR**: For EU property owners and investors
   - **Data retention**: 5-10 years (varies by country)
   - **Cross-border reporting**: OECD BEPS compliance for foreign investors

2. **Reporting Requirements by Jurisdiction**
   - **Monthly**: Payment collection reports (all countries)
   - **Quarterly**: Compliance summaries (WAEMU countries)
   - **Semi-Annual**: Property valuation updates (Ghana, Nigeria)
   - **Annual**: Tax reconciliation and statistical returns (all countries)
   - **Ad-hoc**: Authority requests, audit responses, legal proceedings

## 9. Performance Considerations

### 9.1 Caching Strategy

```go
type TaxCacheService struct {
    redis RedisClient
}

// Cache tax rates (TTL: 24 hours)
func (c *TaxCacheService) GetTaxRate(propertyType, location string) (float64, error)

// Cache installment schedules (TTL: 1 hour)
func (c *TaxCacheService) GetInstallmentSchedule(accountID domain.ID) ([]*TaxInstallment, error)

// Cache compliance scores (TTL: 15 minutes)
func (c *TaxCacheService) GetComplianceScore(accountID domain.ID) (float64, error)
```

### 9.2 Database Optimization

1. **Indexing Strategy**
   - Composite indexes on (tenant_id, status) for filtered queries
   - Partial indexes on overdue payments
   - BRIN indexes on timestamp columns
   - GIN indexes on JSONB fields

2. **Query Optimization**
   - Materialized views for compliance dashboards
   - Partitioning by tax year for historical data
   - Connection pooling with pgbouncer
   - Query result pagination

3. **Background Processing**
   - Async penalty calculations
   - Batch reminder sending
   - Scheduled report generation
   - Queue-based document processing

## 10. Monitoring and Observability

### 10.1 Key Metrics

```yaml
Business Metrics:
  - Total tax collected (daily/monthly/yearly)
  - Payment success rate
  - Average days to payment
  - Compliance rate by property type
  - Declaration submission rate
  - Penalty collection rate

System Metrics:
  - API response times
  - Database query performance
  - Cache hit rates
  - Queue processing times
  - Error rates by operation
  - Integration success rates

Compliance Metrics:
  - Overdue payment count
  - Average compliance score
  - Legal proceedings initiated
  - Successful collections
  - Amendment declaration rate
```

### 10.2 Alerting Rules

```yaml
Critical Alerts:
  - Payment processing failures > 5% in 5 minutes
  - Database connection pool exhausted
  - Authority API integration down
  - Data inconsistency detected

Warning Alerts:
  - Compliance score drop > 10%
  - Unusual payment patterns detected
  - High penalty accumulation rate
  - Cache miss rate > 30%

Business Alerts:
  - Large payment received (> 10M XOF)
  - Multiple failed payment attempts
  - New legal proceeding initiated
  - Compliance deadline approaching
```

## 11. Testing Strategy

### 11.1 Unit Testing

```go
// Domain logic tests
func TestTaxCalculation(t *testing.T)
func TestPenaltyCalculation(t *testing.T)
func TestInstallmentSchedule(t *testing.T)
func TestComplianceScoring(t *testing.T)

// Business rule tests
func TestPaymentDeadlines(t *testing.T)
func TestDeclarationValidation(t *testing.T)
func TestLegalProceedingTriggers(t *testing.T)
```

### 11.2 Integration Testing

```go
// Module integration tests
func TestPropertyIntegration(t *testing.T)
func TestFinancialIntegration(t *testing.T)
func TestRentalIntegration(t *testing.T)

// External system tests
func TestAuthorityAPIIntegration(t *testing.T)
func TestPaymentGatewayIntegration(t *testing.T)
func TestDocumentStorageIntegration(t *testing.T)
```

### 11.3 End-to-End Testing

```go
// Complete workflows
func TestAnnualTaxCycle(t *testing.T)
func TestPaymentProcessing(t *testing.T)
func TestDeclarationSubmission(t *testing.T)
func TestComplianceMonitoring(t *testing.T)
func TestLegalProceedings(t *testing.T)
```

## 12. Migration and Deployment

### 12.1 Data Migration

```sql
-- Migration script for existing tax data
BEGIN;

-- Import existing tax accounts
INSERT INTO tax_accounts (property_id, owner_id, tax_identifier, ...)
SELECT ... FROM legacy_tax_data;

-- Import historical payments
INSERT INTO tax_payments (tax_account_id, amount, payment_date, ...)
SELECT ... FROM legacy_payment_data;

-- Calculate initial compliance scores
UPDATE tax_accounts
SET compliance_score = calculate_compliance_score(id);

COMMIT;
```

### 12.2 Deployment Strategy

1. **Phase 1: Foundation (Week 1-2)**
   - Deploy database schema
   - Implement core domain models
   - Basic CRUD operations
   - Unit tests

2. **Phase 2: Payment Processing (Week 3-4)**
   - Payment service implementation
   - Installment management
   - Penalty calculations
   - Payment gateway integration

3. **Phase 3: Declarations (Week 5-6)**
   - Declaration submission
   - Amendment processing
   - Validation rules
   - Document generation

4. **Phase 4: Compliance (Week 7-8)**
   - Compliance monitoring
   - Legal proceedings
   - Reporting system
   - Analytics dashboard

5. **Phase 5: Integration (Week 9-10)**
   - Module integrations
   - Event publishing/subscribing
   - End-to-end testing
   - Performance optimization

## 13. Future Enhancements

### 13.1 Planned Features

1. **AI-Powered Compliance Prediction**
   - Machine learning models for payment behavior
   - Risk scoring algorithms
   - Automated compliance recommendations

2. **Mobile Application**
   - Tax payment via mobile app
   - Push notifications for deadlines
   - Document scanning and upload
   - Payment history access

3. **Blockchain Integration**
   - Immutable tax payment records
   - Smart contracts for automatic payments
   - Transparent audit trails

4. **Advanced Analytics**
   - Predictive analytics for revenue forecasting
   - Comparative analysis with similar properties
   - Tax optimization recommendations

5. **Government API Integration**
   - Direct submission to tax authorities
   - Real-time verification
   - Automatic tax certificate generation
   - Electronic payment confirmation

### 13.2 West African Expansion Roadmap

1. **Phase 1: WAEMU Integration (3-6 months)**
   - Complete Senegal, Côte d'Ivoire, Mali, Burkina Faso support
   - XOF currency integration
   - French language localization
   - WAEMU tax harmonization compliance

2. **Phase 2: Major Anglophone Markets (6-12 months)**
   - Nigeria (Lagos State, FCT, Rivers State priority)
   - Ghana (Greater Accra, Ashanti regions)
   - Sierra Leone (Western Area)
   - English language localization
   - Common law system adaptations

3. **Phase 3: Remaining Markets (12-18 months)**
   - Liberia (Montserrado County)
   - Guinea-Bissau (Portuguese localization)
   - Cape Verde (special autonomous region status)
   - Multi-currency exchange rate management

4. **Phase 4: Advanced Regional Features (18+ months)**
   - ECOWAS cross-border property compliance
   - Regional property investment funds
   - Multi-jurisdictional dispute resolution
   - Pan-West African tax optimization

## Conclusion

The Tax Management Module is designed to be a comprehensive, scalable, and compliant solution for managing property taxes across West African markets. The architecture follows Domain-Driven Design principles, ensuring clear boundaries and maintainable code while supporting the diverse regulatory and cultural requirements of multiple countries.

**Key Architectural Strengths:**

1. **Multi-Jurisdictional Support**: Built-in support for different legal systems (common law vs. civil law), currencies (XOF, GHS, NGN, SLE, LRD), and payment schedules across West Africa.

2. **Regulatory Compliance**: Comprehensive compliance framework supporting WAEMU harmonization, individual country requirements, and cross-border investment regulations.

3. **Cultural Adaptation**: Multi-language support (English, French, Portuguese) and region-specific business processes to ensure local market fit.

4. **Scalable Architecture**: Event-driven design with clear module boundaries enabling horizontal scaling and easy integration with government systems.

5. **Financial Integration**: Native multi-currency support with real-time exchange rates and regional payment method integration (mobile money, bank transfers).

The implementation prioritizes regulatory compliance while providing flexibility for rapid expansion across West African markets. With robust security measures, comprehensive monitoring, and a phased deployment strategy, this module will serve as the foundation for MAAGI's expansion across the West African real estate management market.

The design enables MAAGI to serve property owners, real estate agencies, and government authorities across multiple countries while maintaining compliance with local laws and providing a consistent, localized user experience in each market.
