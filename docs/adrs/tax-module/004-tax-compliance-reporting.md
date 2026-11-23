# ADR-004: Tax Compliance and Reporting Architecture

**Status:** Accepted  
**Date:** 2025-08-13  
**Deciders:** Claude Code Development Team  

## Context

Tax authorities in West African countries require comprehensive compliance tracking and reporting. Property owners need clear visibility into their compliance status, payment history, and outstanding obligations. The system must generate compliance reports for audits and regulatory purposes.

## Decision

We will implement a **comprehensive compliance and reporting system** with the following architecture:

### 1. Compliance Assessment Framework

#### Compliance Score Calculation
```go
type ComplianceMetrics struct {
    PaymentComplianceRate    float64  // % of payments made on time
    DeclarationComplianceRate float64  // % of declarations submitted
    OverallComplianceScore   float64  // Weighted average
    ComplianceStatus         string   // "excellent", "good", "poor", "critical"
    IsCompliant              bool     // Overall compliance flag
}
```

#### Scoring Algorithm
- **Payment Compliance**: (On-time payments / Total required payments) × 100
- **Declaration Compliance**: (Submitted declarations / Required declarations) × 100
- **Overall Score**: (Payment × 0.7 + Declaration × 0.3) with adjustments for:
  - Late payment frequency
  - Penalty amounts
  - Legal proceeding history

#### Compliance Status Categories
- **Excellent** (90-100%): Fully compliant, eligible for benefits
- **Good** (75-89%): Generally compliant, minor issues
- **Poor** (50-74%): Significant compliance issues
- **Critical** (<50%): Major non-compliance, risk of legal action

### 2. Declaration Management

#### TaxDeclaration Model
```go
type TaxDeclaration struct {
    TaxAccountID        ID
    DeclarationNumber   string
    TaxYear             int
    DeclarationType     DeclarationType  // Annual, Amendment, etc.
    
    // Property valuation
    PropertyValue       Money
    AssessedValue       Money
    TaxableValue        Money
    
    // Calculated taxes
    CalculatedTax       Money
    PreviousPayments    Money
    BalanceDue          Money
    
    // Submission tracking
    Status              DeclarationStatus
    SubmittedDate       *time.Time
    ValidatedDate       *time.Time
    ValidatedBy         *ID
    RejectionReason     string
}
```

#### Declaration Workflow
1. **Creation**: Property owner creates annual declaration
2. **Submission**: Declaration submitted to tax authority
3. **Validation**: Tax authority reviews and validates
4. **Acceptance/Rejection**: Final status with feedback
5. **Amendment**: Optional amendments within allowed period

### 3. Reporting Architecture

#### Report Types
1. **Compliance Assessment Reports**: Individual property compliance
2. **Payment Summary Reports**: Payment history and projections
3. **Declaration Status Reports**: Declaration tracking and validation
4. **Country-wide Reports**: Aggregate statistics by country
5. **Audit Reports**: Detailed compliance for legal proceedings

#### Report Generation Service
```go
type ComplianceReportService interface {
    AssessCompliance(ctx context.Context, accountID ID, taxYear int) (*ComplianceResponse, error)
    GenerateComplianceReport(ctx context.Context, request *ComplianceReportRequest) (*ComplianceReport, error)
    GetComplianceStats(ctx context.Context, country string, taxYear int) (*ComplianceStats, error)
    RecalculateCompliance(ctx context.Context, country string, taxYear int) error
}
```

### 4. Legal Proceedings Integration

#### TaxLegalProceeding Model
```go
type TaxLegalProceeding struct {
    TaxAccountID        ID
    ProceedingNumber    string
    ProceedingType      LegalProceedingType  // Warning, Lien, Seizure, etc.
    Status              LegalProceedingStatus
    
    // Financial details
    OutstandingAmount   Money
    PenaltiesApplied    Money
    LegalFees          Money
    
    // Timeline
    InitiatedDate      time.Time
    DueDate           time.Time
    ResolvedDate      *time.Time
    
    // Documentation
    Description        string
    IssuingAuthority   string
    AuthorityRef       string
    Documents          []string  // File references
}
```

#### Proceeding Types and Escalation
1. **Warning Notice**: First notification of non-compliance
2. **Final Notice**: Final warning before legal action
3. **Tax Lien**: Legal claim against property
4. **Asset Seizure**: Physical seizure of assets
5. **Legal Action**: Court proceedings

### 5. Compliance Monitoring

#### Automated Compliance Checks
- **Payment Deadlines**: Monitor upcoming and overdue payments
- **Declaration Deadlines**: Track declaration submission requirements
- **Penalty Calculations**: Automatic late fee calculations
- **Escalation Triggers**: Automatic legal proceeding initiation

#### Notification System
- **Reminder Notifications**: Pre-deadline reminders
- **Overdue Notifications**: Post-deadline warnings
- **Compliance Updates**: Status change notifications
- **Report Availability**: New report notifications

### 6. Integration Points

#### Property Module Integration
- Property valuation updates affect tax calculations
- Property ownership changes trigger declaration requirements
- Property status changes impact compliance tracking

#### Financial Module Integration
- Payment processing and revenue tracking
- Financial reporting includes tax revenue
- Audit trails link tax and financial records

#### Notification Module Integration
- Automated compliance notifications
- Declaration reminders and deadlines
- Payment confirmations and receipts

## Consequences

### Positive
- ✅ **Comprehensive**: Complete compliance tracking and reporting
- ✅ **Automated**: Reduces manual compliance monitoring
- ✅ **Auditable**: Full audit trail for regulatory compliance
- ✅ **Proactive**: Early warning system for compliance issues
- ✅ **Integrated**: Seamless integration with other modules
- ✅ **Scalable**: Handles multiple countries and jurisdictions

### Negative
- ❌ **Complexity**: Complex business rules and calculations
- ❌ **Performance**: Heavy reporting queries may impact performance
- ❌ **Maintenance**: Requires updates when regulations change

## Implementation Details

### Compliance API Endpoints
```
POST   /api/v1/tax/compliance/assess
GET    /api/v1/tax/accounts/{id}/compliance
GET    /api/v1/tax/compliance
POST   /api/v1/tax/compliance/reports
GET    /api/v1/tax/compliance/stats
POST   /api/v1/tax/compliance/recalculate
```

### Database Design Considerations
- Indexed queries for compliance calculations
- Aggregated tables for performance
- Historical compliance tracking
- Audit log tables for all changes

### Security and Privacy
- Role-based access to compliance data
- Audit logs for all compliance actions
- Data encryption for sensitive information
- Compliance with data protection regulations

### Performance Optimizations
- Cached compliance scores
- Background compliance recalculation
- Optimized database queries
- Report generation queuing

## Alternatives Considered

1. **External compliance service**: Rejected due to data sensitivity
2. **Manual compliance tracking**: Rejected due to scale and accuracy needs
3. **Simple compliance flags**: Rejected due to regulatory requirements

## Related ADRs
- ADR-001: Tax Module Architecture
- ADR-002: Country Configuration Strategy
- ADR-003: Payment Processing Architecture