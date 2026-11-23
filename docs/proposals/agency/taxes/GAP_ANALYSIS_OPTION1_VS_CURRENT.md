# Gap Analysis: Proposal Option 1 vs Current Tax Module Implementation

**Document Version:** 2.0
**Date:** 2025-01-16
**Purpose:** Reconcile proposed features with existing implementation, leveraging existing MAAGI infrastructure

---

## Executive Summary

The existing MAAGI tax module is a **production-grade, feature-rich implementation** that already covers many of the requirements outlined in Option 1. This revised analysis aligns the proposal with existing MAAGI patterns:

1. **New `PropertyTaxAccount` entity** for taxpayer account numbers (NCC/Compte Contribuable) - property-tax-specific
2. **Use `OwnerCode` (P-XXXXX)** for linking owners in imports - human-readable identifier
3. **Use existing async import framework** (`/api/v1/imports/jobs`) with new `tax_assessments` processor
4. **Leverage messaging module** for notifications/reminders via domain events
5. **Event-driven approach** for scheduled operations (reminders, reports)

| Category | Existing Coverage | Gap Level | Integration Approach |
|----------|------------------|-----------|---------------------|
| Core Tax Management | 90% | Low | Extend existing services |
| Payment Processing | 85% | Low | Extend existing entities |
| Import/Export | 20% | **Medium** | New import processor |
| Automated Reminders | 10% | **Medium** | Event-driven via messaging |
| Reporting | 40% | **Medium** | Extend reporting module |
| Property Tax Accounts | 0% | **Medium** | New PropertyTaxAccount entity |

---

## Key Design Decisions

### 1. Property Tax Account (NCC)

**Why Not Use `Owner.TaxID`?**

The NCC (Numéro de Compte Contribuable) is **property-tax-specific**, not a general taxpayer ID:
- It's a registration number with the property tax authority
- An owner can have different NCCs in different jurisdictions (Côte d'Ivoire vs Senegal)
- It's tax administration data, not owner identity data

**Approved Approach:** New `PropertyTaxAccount` entity in the Tax module.

#### PropertyTaxAccount Entity

```go
// internal/modules/tax/domain/property_tax_account.go

// PropertyTaxAccount represents an owner's registration with a property tax authority
// One owner can have multiple accounts (different jurisdictions)
type PropertyTaxAccount struct {
    ID                      domain.ID  `json:"id" gorm:"type:uuid;primary_key"`
    TenantID                domain.ID  `json:"tenant_id" gorm:"type:uuid;not null"`
    OwnerID                 domain.ID  `json:"owner_id" gorm:"type:uuid;not null"`
    OwnerCode               string     `json:"owner_code" gorm:"size:20"`  // P-XXXXX for display/linking

    // NCC with encryption (property-tax-specific)
    AccountNumber           string     `json:"-" gorm:"-"`                          // Plaintext (in-memory)
    AccountNumberEncrypted  []byte     `json:"-" gorm:"column:account_number_encrypted"` // Encrypted (DB)

    // Tax authority details
    TaxCenter               string     `json:"tax_center" gorm:"size:100"`           // Centre d'imposition
    AccountingPost          string     `json:"accounting_post" gorm:"size:100"`      // Poste Comptable
    JurisdictionCode        string     `json:"jurisdiction_code" gorm:"size:10"`     // "CI", "SN", etc.

    // Account status
    Status                  string     `json:"status" gorm:"size:20;default:'active'"` // active, suspended, closed
    RegistrationDate        *time.Time `json:"registration_date"`

    // Audit
    CreatedAt               time.Time  `json:"created_at"`
    UpdatedAt               time.Time  `json:"updated_at"`
}

// PropertyTaxAssessment links to PropertyTaxAccount and Property
// Uses denormalized codes for display and import linking
type PropertyTaxAssessment struct {
    ID                    domain.ID  `json:"id" gorm:"type:uuid;primary_key"`
    TenantID              domain.ID  `json:"tenant_id" gorm:"type:uuid;not null"`
    PropertyTaxAccountID  domain.ID  `json:"property_tax_account_id" gorm:"type:uuid;not null"` // Links to PropertyTaxAccount
    PropertyID            domain.ID  `json:"property_id" gorm:"type:uuid;not null"`

    // Denormalized codes for display and import linking
    OwnerCode             string     `json:"owner_code" gorm:"size:20"`    // P-XXXXX (from Owner)
    PropertyCode          string     `json:"property_code" gorm:"size:20"` // PROP-XXXXX (from Property)

    TaxYear               int        `json:"tax_year" gorm:"not null"`
    AnnualTaxAmount       int64      `json:"annual_tax_amount"`  // In cents
    PreviousYearArrears   int64      `json:"previous_year_arrears"`
    PenaltyAmount         int64      `json:"penalty_amount"`
    TotalDue              int64      `json:"total_due"`
    TotalPaid             int64      `json:"total_paid"`
    Currency              string     `json:"currency" gorm:"size:3;default:'XOF'"`

    // Metadata
    Observations          string     `json:"observations"`
    ActionsRequired       string     `json:"actions_required"`

    CreatedAt             time.Time  `json:"created_at"`
    UpdatedAt             time.Time  `json:"updated_at"`
}
```

#### Database Schema

```sql
-- Migration: Create property tax account table
CREATE TABLE IF NOT EXISTS tax.property_tax_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.tenants(id),
    owner_id UUID NOT NULL REFERENCES owner.owners(id),
    owner_code VARCHAR(20),  -- Denormalized for display (P-XXXXX)

    -- NCC with encryption
    account_number_encrypted BYTEA,

    -- Tax authority
    tax_center VARCHAR(100),
    accounting_post VARCHAR(100),
    jurisdiction_code VARCHAR(10) DEFAULT 'CI',

    -- Status
    status VARCHAR(20) DEFAULT 'active',
    registration_date DATE,

    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    -- One account per owner per jurisdiction
    UNIQUE(tenant_id, owner_id, jurisdiction_code)
);

CREATE INDEX idx_property_tax_accounts_owner ON tax.property_tax_accounts(owner_id);
CREATE INDEX idx_property_tax_accounts_owner_code ON tax.property_tax_accounts(owner_code);

-- Update assessments to reference tax account and add denormalized codes
ALTER TABLE tax.property_assessments
ADD COLUMN IF NOT EXISTS property_tax_account_id UUID REFERENCES tax.property_tax_accounts(id),
ADD COLUMN IF NOT EXISTS owner_code VARCHAR(20),     -- P-XXXXX (denormalized for display)
ADD COLUMN IF NOT EXISTS property_code VARCHAR(20);  -- PROP-XXXXX (denormalized for display)

CREATE INDEX idx_property_assessments_owner_code ON tax.property_assessments(owner_code);
CREATE INDEX idx_property_assessments_property_code ON tax.property_assessments(property_code);
```

#### Using OwnerCode for Linking

The `OwnerCode` (P-XXXXX) provides a **human-readable identifier** for linking in imports:

```go
// PropertyTaxAccountService handles account management
type PropertyTaxAccountService struct {
    accountRepo  PropertyTaxAccountRepository
    ownerService *ownerServices.OwnerService
    encryptor    domain.Encryptor
}

// GetOrCreateByOwnerCode finds or creates a tax account using OwnerCode
func (s *PropertyTaxAccountService) GetOrCreateByOwnerCode(
    ctx context.Context,
    tenantID domain.ID,
    ownerCode string,        // P-XXXXX
    jurisdictionCode string, // "CI", "SN"
) (*PropertyTaxAccount, error) {
    // 1. Lookup owner by code
    owner, err := s.ownerService.GetOwnerByCode(ctx, tenantID, ownerCode)
    if err != nil {
        return nil, fmt.Errorf("owner not found with code %s: %w", ownerCode, err)
    }

    // 2. Check for existing tax account in this jurisdiction
    account, err := s.accountRepo.FindByOwnerAndJurisdiction(ctx, tenantID, owner.ID, jurisdictionCode)
    if err == nil && account != nil {
        return account, nil
    }

    // 3. Create new account if not exists
    account = &PropertyTaxAccount{
        TenantID:         tenantID,
        OwnerID:          owner.ID,
        OwnerCode:        owner.OwnerCode,  // Denormalize for easy display
        JurisdictionCode: jurisdictionCode,
        Status:           "active",
    }

    if err := s.accountRepo.Create(ctx, account); err != nil {
        return nil, err
    }

    return account, nil
}

// SetAccountNumber encrypts and stores the NCC
func (s *PropertyTaxAccountService) SetAccountNumber(
    ctx context.Context,
    accountID domain.ID,
    accountNumber string,
) error {
    encrypted, err := s.encryptor.Encrypt([]byte(accountNumber))
    if err != nil {
        return err
    }

    return s.accountRepo.UpdateAccountNumber(ctx, accountID, encrypted)
}

// GetAccountNumber decrypts the NCC (for authorized display)
func (s *PropertyTaxAccountService) GetAccountNumber(
    ctx context.Context,
    accountID domain.ID,
) (string, error) {
    account, err := s.accountRepo.GetByID(ctx, accountID)
    if err != nil {
        return "", err
    }

    if account.AccountNumberEncrypted == nil {
        return "", nil
    }

    decrypted, err := s.encryptor.Decrypt(account.AccountNumberEncrypted)
    if err != nil {
        return "", err
    }

    return string(decrypted), nil
}

// GetMaskedAccountNumber returns masked NCC for display (***6789)
func (s *PropertyTaxAccountService) GetMaskedAccountNumber(
    ctx context.Context,
    accountID domain.ID,
) (string, error) {
    accountNumber, err := s.GetAccountNumber(ctx, accountID)
    if err != nil {
        return "", err
    }

    return maskAccountNumber(accountNumber), nil
}

func maskAccountNumber(number string) string {
    if len(number) <= 4 {
        return "****"
    }
    return "***" + number[len(number)-4:]
}
```

#### Benefits of This Approach

| Aspect | Owner.TaxID (Old) | PropertyTaxAccount (New) |
|--------|-------------------|--------------------------|
| **Scope** | General taxpayer ID | Property-tax-specific |
| **Multi-jurisdiction** | Not supported | ✅ One account per jurisdiction |
| **Module ownership** | Owner module | Tax module (correct) |
| **Encryption** | In Owner | In Tax (isolated) |
| **OwnerCode linking** | Not used | ✅ P-XXXXX for human-readable imports |
| **Tax center/post** | Scattered | ✅ Stored with account |

#### Migration from Owner.TaxID

If `Owner.TaxID` was previously used, migrate data to PropertyTaxAccount:

```go
// One-time migration script
func MigrateOwnerTaxIDToPropertyTaxAccount(ctx context.Context, db *gorm.DB) error {
    var owners []Owner
    db.Where("tax_id_encrypted IS NOT NULL").Find(&owners)

    for _, owner := range owners {
        account := PropertyTaxAccount{
            TenantID:                owner.TenantID,
            OwnerID:                 owner.ID,
            OwnerCode:               owner.OwnerCode,
            AccountNumberEncrypted:  owner.TaxIDEncrypted,
            JurisdictionCode:        "CI", // Default - review manually
            Status:                  "active",
        }
        db.Create(&account)
    }

    // Clear old field after verification
    // db.Model(&Owner{}).Update("tax_id_encrypted", nil)

    return nil
}
```

### 2. Import Framework Integration

**Current Proposal (Rejected):** New dedicated endpoints (`POST /api/v1/tax/import`).

**Revised Approach (Approved):** Use existing async import framework.

```go
// Add new entity type to import domain
const (
    EntityTypeTaxAssessment EntityType = "tax_assessments"
)

// Create new processor: internal/modules/import/infrastructure/processors/tax_assessment_import_processor.go
type TaxAssessmentImportProcessor struct {
    taxService      *taxServices.ConsolidatedTaxService
    ownerRepo       ownerDomain.OwnerRepository
    propertyRepo    propertyDomain.PropertyRepository
}

func (p *TaxAssessmentImportProcessor) GetEntityType() importDomain.EntityType {
    return importDomain.EntityTypeTaxAssessment
}
```

**Usage:**
```bash
# Existing import endpoint with tax_assessments type
POST /api/v1/imports/jobs
Content-Type: multipart/form-data

entity_type: tax_assessments
file: @etat-impot-2025.csv
year: 2025
```

### 3. Notifications & Reminders

**Current Proposal (Rejected):** New dedicated reminder endpoints and scheduler.

**Revised Approach (Approved):** Event-driven via existing messaging module.

```go
// Domain events for tax reminders
type TaxPaymentDueEvent struct {
    AssessmentID   domain.ID
    TenantID       domain.ID
    OwnerID        domain.ID
    PropertyID     domain.ID
    DueDate        time.Time
    AmountDue      domain.Money
    DaysUntilDue   int
}

type TaxPaymentOverdueEvent struct {
    AssessmentID   domain.ID
    TenantID       domain.ID
    OwnerID        domain.ID
    DaysOverdue    int
    BalanceDue     domain.Money
    PenaltyAmount  domain.Money
}

// Event handler registered in messaging module
func (h *TaxNotificationHandler) HandleTaxPaymentDue(ctx context.Context, event TaxPaymentDueEvent) error {
    // Use existing notification service to send reminder
    return h.notificationSvc.SendNotification(ctx, notification.Request{
        TemplateID: "tax_payment_reminder",
        RecipientID: event.OwnerID,
        Channels: []string{"email", "sms"},
        Data: map[string]interface{}{
            "amount_due": event.AmountDue,
            "due_date": event.DueDate,
            "days_until_due": event.DaysUntilDue,
        },
    })
}
```

**Scheduled Event Publishing (Cron Job):**
```go
// Scheduled job publishes events, handlers send notifications
func (s *TaxSchedulerService) PublishDueReminders(ctx context.Context) error {
    // Find assessments with upcoming due dates
    assessments, _ := s.assessmentRepo.FindByDueDateRange(ctx, tenantID, startDate, endDate)

    for _, assessment := range assessments {
        event := NewTaxPaymentDueEvent(assessment)
        s.eventBus.Publish(ctx, event) // Messaging module handles delivery
    }
    return nil
}
```

### 4. Reports & Statements

**Current Proposal (Rejected):** New dedicated report/PDF endpoints.

**Revised Approach (Approved):** Use existing Documents module for statement generation.

```go
// Existing document types in documents module include:
const (
    TypeStatement DocumentType = "statement"  // Already exists!
    TypeReport    DocumentType = "report"
    TypeReceipt   DocumentType = "receipt"
)

// Tax statement service uses DocumentGenerationService
type TaxStatementService struct {
    docGenService *documents.DocumentGenerationService
    taxRepo       TaxAssessmentRepository
    ownerRepo     ownerDomain.OwnerRepository
}

// GenerateOwnerTaxStatement creates a tax statement PDF via documents module
func (s *TaxStatementService) GenerateOwnerTaxStatement(
    ctx context.Context,
    tenantID, ownerID domain.ID,
    year int,
) (*documents.GenerateDocumentResponse, error) {
    // 1. Gather tax data for owner
    assessments, _ := s.taxRepo.FindByOwnerAndYear(ctx, tenantID, ownerID, year)
    owner, _ := s.ownerRepo.GetByID(ctx, ownerID)

    // 2. Prepare template data with monthly breakdown
    data := map[string]interface{}{
        "owner":       owner,
        "year":        year,
        "assessments": assessments,
        "monthly_payments": s.getMonthlyPaymentGrid(ctx, assessments),
        "quarterly_totals": s.getQuarterlyTotals(assessments),
        "total_due":   calculateTotalDue(assessments),
        "total_paid":  calculateTotalPaid(assessments),
    }

    // 3. Generate via documents module
    return s.docGenService.GenerateDocument(ctx, documents.GenerateDocumentRequest{
        TenantID:      tenantID,
        DocumentType:  documents.TypeStatement,
        Title:         fmt.Sprintf("Tax Statement - %s - %d", owner.DisplayName(), year),
        Language:      owner.PreferredLanguage,
        Data:          data,
        RelatedEntity: fmt.Sprintf("owner:%s:tax:%d", ownerID, year),
        GeneratedBy:   currentUserID,
    })
}
```

**Tax Statement Template (HTML template for documents module):**
```html
<!-- templates/tax/owner_tax_statement.html -->
<h1>RELEVÉ D'IMPÔTS FONCIERS - {{.year}}</h1>
<h2>Propriétaire: {{.owner.display_name}}</h2>
<h3>N° Contribuable: {{.owner.tax_id_masked}}</h3>

<table class="monthly-grid">
  <tr>
    <th>Bien</th>
    {{range .months}}<th>{{.}}</th>{{end}}
    <th>Total</th>
  </tr>
  {{range .assessments}}
  <tr>
    <td>{{.property.name}}</td>
    {{range $.monthly_payments[.id]}}
    <td>{{formatMoney .amount}}</td>
    {{end}}
    <td>{{formatMoney .total_paid}}</td>
  </tr>
  {{end}}
</table>

<div class="quarterly-summary">
  <h3>Échéances Trimestrielles</h3>
  <table>
    <tr><th>Q1 (15 Mars)</th><td>{{formatMoney .quarterly_totals.q1}}</td></tr>
    <tr><th>Q2 (15 Juin)</th><td>{{formatMoney .quarterly_totals.q2}}</td></tr>
    <tr><th>Q3 (15 Sept)</th><td>{{formatMoney .quarterly_totals.q3}}</td></tr>
    <tr><th>Q4 (15 Déc)</th><td>{{formatMoney .quarterly_totals.q4}}</td></tr>
  </table>
</div>
```

**Usage via existing documents API:**
```bash
# Generate tax statement using documents module
POST /api/v1/documents/generate
{
  "document_type": "statement",
  "template_id": "tax_owner_statement",  # or use default
  "title": "Tax Statement - KOUAME Jean - 2025",
  "language": "fr",
  "data": {
    "owner_id": "uuid",
    "year": 2025
  },
  "related_entity": "owner:uuid:tax:2025"
}
```

**For analytics/reporting, extend reporting module:**
```go
// Register tax report generators for dashboard analytics
func (m *TaxModule) RegisterReportGenerators(reportingSvc *reportingServices.ReportService) {
    reportingSvc.RegisterGenerator("tax_yearly_summary", NewTaxYearlySummaryGenerator(...))
    reportingSvc.RegisterGenerator("tax_outstanding", NewTaxOutstandingGenerator(...))
    reportingSvc.RegisterGenerator("tax_by_center", NewTaxByCenterGenerator(...))
}

---

## Detailed Gap Analysis

### 1. Schema Changes Required

```sql
-- Migration: Create property tax account table (see Section 1 for details)
CREATE TABLE IF NOT EXISTS tax.property_tax_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.tenants(id),
    owner_id UUID NOT NULL REFERENCES owner.owners(id),
    owner_code VARCHAR(20),  -- P-XXXXX for display/linking

    -- NCC with encryption
    account_number_encrypted BYTEA,

    -- Tax authority
    tax_center VARCHAR(100),
    accounting_post VARCHAR(100),
    jurisdiction_code VARCHAR(10) DEFAULT 'CI',

    -- Status
    status VARCHAR(20) DEFAULT 'active',
    registration_date DATE,

    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    UNIQUE(tenant_id, owner_id, jurisdiction_code)
);

CREATE INDEX idx_property_tax_accounts_owner ON tax.property_tax_accounts(owner_id);
CREATE INDEX idx_property_tax_accounts_owner_code ON tax.property_tax_accounts(owner_code);

-- Update assessments to reference tax account
ALTER TABLE tax.property_assessments
ADD COLUMN IF NOT EXISTS property_tax_account_id UUID REFERENCES tax.property_tax_accounts(id),
ADD COLUMN IF NOT EXISTS previous_year_arrears BIGINT DEFAULT 0,
ADD COLUMN IF NOT EXISTS penalty_amount BIGINT DEFAULT 0,
ADD COLUMN IF NOT EXISTS observations TEXT,
ADD COLUMN IF NOT EXISTS actions_required TEXT;

-- Monthly payment tracking table (for agency workflow - 12 months)
CREATE TABLE IF NOT EXISTS tax.monthly_payment_tracking (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.tenants(id),
    assessment_id UUID NOT NULL REFERENCES tax.property_assessments(id),

    payment_month INT NOT NULL CHECK (payment_month BETWEEN 1 AND 12),
    payment_year INT NOT NULL,
    target_amount BIGINT,
    actual_amount BIGINT,
    payment_date DATE,
    payment_reference VARCHAR(100),
    payment_method VARCHAR(50),

    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    UNIQUE(tenant_id, assessment_id, payment_month, payment_year)
);

CREATE INDEX idx_monthly_payment_assessment ON tax.monthly_payment_tracking(assessment_id);
CREATE INDEX idx_monthly_payment_year_month ON tax.monthly_payment_tracking(payment_year, payment_month);
```

**Note:** NCC (property tax account number) is stored in `tax.property_tax_accounts` with encryption. Use `OwnerCode` (P-XXXXX) for linking owners in imports.

### 2. Feature Mapping

| Feature | Current State | Required Change | Effort |
|---------|---------------|-----------------|--------|
| **PropertyTaxAccount** | Not exists | New entity with NCC encryption | Medium |
| **OwnerCode Linking** | `Owner.OwnerCode` exists | Use for import resolution | Low |
| **Tax Center** | Missing | Stored in PropertyTaxAccount | Low |
| **Accounting Post** | Missing | Stored in PropertyTaxAccount | Low |
| **Monthly Tracking** | Missing | New table + service methods | Medium |
| **Excel Import** | Import framework exists | New `TaxAssessmentImportProcessor` | Medium |
| **Reminders** | Messaging module exists | New event types + handlers | Medium |
| **Reports** | Reporting module exists | New report generators | Medium |
| **Penalty Calculation** | Partial (in adjustments) | Dedicated field + service method | Low |
| **Arrears Carryforward** | Manual | Automated service method | Low |

### 3. Import Processor Implementation (Generalized)

The import processor uses **runtime column mapping** so agencies can use their own column names (French, English, or custom) without code changes.

#### Design: No Hardcoded Column Names

```go
// internal/modules/import/infrastructure/processors/tax_assessment_import_processor.go

type TaxAssessmentImportProcessor struct {
    taxService        taxServices.TaxServiceInterface
    taxAccountService *taxServices.PropertyTaxAccountService  // For NCC management
    ownerService      *ownerServices.OwnerService             // For OwnerCode lookup
    propertyRepo      propertyDomain.PropertyRepository
    logger            domain.Logger
}

// GetTemplate returns SYSTEM field definitions (not agency-specific headers)
// Column mapping is done at import time via UI, not compile time
func (p *TaxAssessmentImportProcessor) GetTemplate() *importDomain.ProcessorTemplate {
    return &importDomain.ProcessorTemplate{
        EntityType:  importDomain.EntityTypeTaxAssessment,
        DisplayName: "Tax Assessments",
        Description: "Import property tax assessments with flexible column mapping",

        // System fields - agencies map their columns to these at import time
        Fields: []importDomain.TemplateField{
            // Required fields
            {Name: "owner_code", Required: true, DataType: "string",
             Description: "Owner code (P-XXXXX) - human-readable identifier"},
            {Name: "property_ref", Required: true, DataType: "string",
             Description: "Property identifier (code PROP-XXXXX or name)"},
            {Name: "annual_tax", Required: true, DataType: "money",
             Description: "Annual tax amount"},
            {Name: "tax_year", Required: false, DataType: "integer",
             Description: "Tax year (defaults to current year)"},

            // Property Tax Account fields
            {Name: "tax_id", Required: false, DataType: "string",
             Description: "Property tax account number (NCC, TIN, etc.) - encrypted, stored in PropertyTaxAccount"},
            {Name: "tax_center", Required: false, DataType: "string",
             Description: "Tax center / Centre d'imposition (stored in PropertyTaxAccount)"},
            {Name: "accounting_post", Required: false, DataType: "string",
             Description: "Accounting post / Poste Comptable (stored in PropertyTaxAccount)"},
            {Name: "jurisdiction", Required: false, DataType: "string",
             Description: "Jurisdiction code (CI, SN, etc.) - defaults to CI"},

            // Assessment fields
            {Name: "previous_arrears", Required: false, DataType: "money",
             Description: "Previous year arrears"},
            {Name: "penalty", Required: false, DataType: "money",
             Description: "Penalty amount (10% per PRD)"},
            {Name: "total_paid", Required: false, DataType: "money",
             Description: "Total amount paid to date"},

            // Monthly payment fields (Jan-Dec)
            {Name: "month_01", Required: false, DataType: "money", Description: "January"},
            {Name: "month_02", Required: false, DataType: "money", Description: "February"},
            {Name: "month_03", Required: false, DataType: "money", Description: "March"},
            {Name: "month_04", Required: false, DataType: "money", Description: "April"},
            {Name: "month_05", Required: false, DataType: "money", Description: "May"},
            {Name: "month_06", Required: false, DataType: "money", Description: "June"},
            {Name: "month_07", Required: false, DataType: "money", Description: "July"},
            {Name: "month_08", Required: false, DataType: "money", Description: "August"},
            {Name: "month_09", Required: false, DataType: "money", Description: "September"},
            {Name: "month_10", Required: false, DataType: "money", Description: "October"},
            {Name: "month_11", Required: false, DataType: "money", Description: "November"},
            {Name: "month_12", Required: false, DataType: "money", Description: "December"},

            {Name: "notes", Required: false, DataType: "string",
             Description: "Observations / Notes"},
            {Name: "actions", Required: false, DataType: "string",
             Description: "Required actions"},
        },

        // Enable runtime column mapping in import UI
        SupportsColumnMapping: true,
    }
}

// ProcessRecord uses mapped field names (not hardcoded headers)
// The import framework maps user's columns to system fields before calling this
func (p *TaxAssessmentImportProcessor) ProcessRecord(
    ctx context.Context,
    record map[string]string,  // Already mapped: {"owner_code": "P-A3B5C", "annual_tax": "1000000"}
    tenantID, userID domain.ID,
    options importDomain.ProcessOptions,
) (*importDomain.ProcessResult, error) {
    result := &importDomain.ProcessResult{Success: false, Action: importDomain.ImportActionFailed}

    // 1. Resolve owner by OwnerCode (P-XXXXX)
    ownerCode := strings.TrimSpace(record["owner_code"])
    owner, err := p.ownerService.GetOwnerByCode(ctx, tenantID, strings.ToUpper(ownerCode))
    if err != nil {
        result.ProcessingErrors = []importDomain.ProcessingError{
            {Code: importDomain.ProcessingErrorValidation,
             Message: fmt.Sprintf("Owner not found with code %s: %v", ownerCode, err)},
        }
        return result, nil
    }

    // 2. Get or create PropertyTaxAccount for this owner
    jurisdiction := strings.TrimSpace(record["jurisdiction"])
    if jurisdiction == "" {
        jurisdiction = "CI" // Default to Côte d'Ivoire
    }
    taxAccount, err := p.taxAccountService.GetOrCreateByOwnerCode(ctx, tenantID, ownerCode, jurisdiction)
    if err != nil {
        result.ProcessingErrors = []importDomain.ProcessingError{
            {Code: importDomain.ProcessingErrorDatabase, Message: err.Error()},
        }
        return result, nil
    }

    // 3. Update PropertyTaxAccount with tax_id if provided
    if taxID := strings.TrimSpace(record["tax_id"]); taxID != "" {
        if err := p.taxAccountService.SetAccountNumber(ctx, taxAccount.ID, taxID); err != nil {
            p.logger.Warn("Failed to set tax account number", domain.Field{Key: "error", Value: err})
        }
    }
    // Update tax center and accounting post if provided
    if taxCenter := strings.TrimSpace(record["tax_center"]); taxCenter != "" {
        taxAccount.TaxCenter = taxCenter
    }
    if accountingPost := strings.TrimSpace(record["accounting_post"]); accountingPost != "" {
        taxAccount.AccountingPost = accountingPost
    }

    // 4. Resolve property by code or name
    property, err := p.resolveProperty(ctx, tenantID, owner.ID, record["property_ref"])
    if err != nil {
        result.ProcessingErrors = []importDomain.ProcessingError{
            {Code: importDomain.ProcessingErrorValidation, Message: err.Error()},
        }
        return result, nil
    }

    // 5. Create or update tax assessment (linked to PropertyTaxAccount)
    assessment, action, err := p.createOrUpdateAssessment(ctx, tenantID, userID, taxAccount, property, record)
    if err != nil {
        result.ProcessingErrors = []importDomain.ProcessingError{
            {Code: importDomain.ProcessingErrorDatabase, Message: err.Error()},
        }
        return result, nil
    }

    // 6. Process monthly payments if present (month_01 through month_12)
    if err := p.processMonthlyPayments(ctx, assessment.ID, record); err != nil {
        p.logger.Warn("Failed to process monthly payments", domain.Field{Key: "error", Value: err})
    }

    result.Success = true
    result.Action = action
    result.EntityID = &assessment.ID
    return result, nil
}

// resolveProperty finds property by code (PROP-XXXXX) or name
func (p *TaxAssessmentImportProcessor) resolveProperty(
    ctx context.Context,
    tenantID, ownerID domain.ID,
    propertyRef string,
) (*propertyDomain.Property, error) {
    propertyRef = strings.TrimSpace(propertyRef)

    // 1. By property code (PROP-XXXXX)
    if strings.HasPrefix(strings.ToUpper(propertyRef), "PROP-") {
        return p.propertyRepo.GetByCode(ctx, tenantID, strings.ToUpper(propertyRef))
    }

    // 2. By name (search among owner's properties)
    return p.propertyRepo.FindByOwnerAndName(ctx, tenantID, ownerID, propertyRef)
}
```

#### Saved Column Mapping Templates

Agencies can save their column mappings as reusable templates:

```sql
-- Agencies can save their Excel column mappings
CREATE TABLE IF NOT EXISTS import.column_mapping_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.tenants(id),
    entity_type VARCHAR(50) NOT NULL,  -- 'tax_assessments'
    template_name VARCHAR(100) NOT NULL,
    mappings JSONB NOT NULL,  -- {"Propriétaire": "owner_ref", "Montant Impôt": "annual_tax"}
    is_default BOOLEAN DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(tenant_id, entity_type, template_name)
);
```

**Example saved mapping (French agency):**
```json
{
  "Code Propriétaire": "owner_code",
  "Bien": "property_ref",
  "Montant Impôt": "annual_tax",
  "NCC": "tax_id",
  "Centre d'imposition": "tax_center",
  "Poste Comptable": "accounting_post",
  "Arriérés impôts": "previous_arrears",
  "Janv.": "month_01",
  "Févr.": "month_02",
  "Mars": "month_03",
  "Observations": "notes"
}
```

**Example saved mapping (English agency):**
```json
{
  "Owner Code": "owner_code",
  "Property": "property_ref",
  "Annual Tax": "annual_tax",
  "Tax ID": "tax_id",
  "Tax Office": "tax_center",
  "Arrears": "previous_arrears",
  "Jan": "month_01",
  "Feb": "month_02",
  "Mar": "month_03",
  "Notes": "notes"
}
```

**Benefits:**
- Zero code changes per agency
- Agencies use their own column names (any language)
- Mappings saved and reusable across imports
- Works with existing import UI workflow

### 4. Event-Driven Reminders

```go
// Domain events (internal/modules/tax/domain/events.go)
type TaxPaymentDueEvent struct {
    domain.BaseEvent
    AssessmentID   domain.ID     `json:"assessment_id"`
    TenantID       domain.ID     `json:"tenant_id"`
    OwnerID        domain.ID     `json:"owner_id"`
    PropertyID     domain.ID     `json:"property_id"`
    DueDate        time.Time     `json:"due_date"`
    AmountDue      int64         `json:"amount_due"`
    Currency       string        `json:"currency"`
    DaysUntilDue   int           `json:"days_until_due"`
    InstallmentNum int           `json:"installment_num"` // 1-4 for quarterly
}

func (e TaxPaymentDueEvent) EventType() string {
    return "tax.payment.due"
}

// Scheduled job publishes events
type TaxDueReminderJob struct {
    assessmentRepo TaxAssessmentRepository
    eventBus       domain.EventBus
    logger         domain.Logger
}

// Run is called by the scheduler (cron)
func (j *TaxDueReminderJob) Run(ctx context.Context) error {
    // PRD: Quarterly deadlines - March 15, June 15, September 15, December 15
    reminderDays := []int{7, 3, 1} // Send reminders 7, 3, 1 days before due

    for _, days := range reminderDays {
        targetDate := time.Now().AddDate(0, 0, days)
        assessments, err := j.assessmentRepo.FindByNextDueDate(ctx, targetDate)
        if err != nil {
            j.logger.Error("Failed to find due assessments", domain.Field{Key: "error", Value: err})
            continue
        }

        for _, assessment := range assessments {
            event := TaxPaymentDueEvent{
                AssessmentID:   assessment.ID,
                TenantID:       assessment.TenantID,
                OwnerID:        assessment.OwnerID,
                PropertyID:     assessment.PropertyID,
                DueDate:        assessment.NextDueDate,
                AmountDue:      assessment.InstallmentAmount,
                Currency:       assessment.Currency,
                DaysUntilDue:   days,
            }
            j.eventBus.Publish(ctx, event)
        }
    }
    return nil
}

// Handler in messaging module
type TaxNotificationHandler struct {
    notificationSvc notification.Service
    ownerRepo       ownerDomain.OwnerRepository
}

func (h *TaxNotificationHandler) HandleTaxPaymentDue(ctx context.Context, event TaxPaymentDueEvent) error {
    owner, err := h.ownerRepo.GetByID(ctx, event.OwnerID)
    if err != nil {
        return err
    }

    return h.notificationSvc.SendNotification(ctx, notification.Request{
        TemplateKey: "tax_payment_reminder",
        RecipientID: owner.ID,
        Channels:    []string{"email", "sms"},
        Data: map[string]interface{}{
            "owner_name":     owner.DisplayName(),
            "amount_due":     formatMoney(event.AmountDue, event.Currency),
            "due_date":       event.DueDate.Format("02/01/2006"),
            "days_until_due": event.DaysUntilDue,
        },
    })
}
```

---

## Implementation Roadmap (Revised)

### Phase 1: Schema & Domain Extensions (3-4 days)
- [ ] Add `tax_center`, `accounting_post`, `penalty_amount`, `arrears` columns
- [ ] Create `monthly_payment_tracking` table
- [ ] Add domain events for tax reminders
- [ ] Extend assessment entity with new fields

### Phase 2: Import Processor (4-5 days)
- [ ] Add `EntityTypeTaxAssessment` to import domain
- [ ] Create `TaxAssessmentImportProcessor`
- [ ] Implement owner/property resolution (by code, name, or TaxID)
- [ ] Handle monthly payment columns
- [ ] Register processor in import module
- [ ] Create CSV template download

### Phase 3: Monthly Payment Tracking (2-3 days)
- [ ] Create monthly payment repository
- [ ] Add service methods for recording/querying payments
- [ ] Implement yearly payment grid API
- [ ] Add quarterly installment calculation (PRD: March/June/Sept/Dec 15)

### Phase 4: Event-Driven Reminders (3-4 days)
- [ ] Register tax events with event bus
- [ ] Create `TaxDueReminderJob` for scheduled event publishing
- [ ] Implement `TaxNotificationHandler` in messaging module
- [ ] Add notification templates (email/SMS)
- [ ] Configure escalation rules (10% penalty per PRD)

### Phase 5: Report Generators (2-3 days)
- [ ] Create `TaxOwnerSummaryGenerator`
- [ ] Create `TaxYearlySummaryGenerator`
- [ ] Create `TaxOutstandingGenerator`
- [ ] Register with reporting service
- [ ] Add PDF templates

### Phase 6: Frontend Updates (3-4 days)
- [ ] Tax dashboard with agency workflow focus
- [ ] Monthly payment grid component
- [ ] Import via existing import UI (new entity type)
- [ ] Report generation via existing reports UI

**Total Estimated Effort: 3-4 weeks** (reduced from 10-11 weeks)

---

## PRD Alignment

Per the PRD "Specific case of property taxes" section:

| PRD Requirement | Implementation |
|-----------------|----------------|
| Annual tax notice per property | `property_assessments` table |
| Four quarterly installments (Mar/Jun/Sep/Dec 15) | `TaxInstallment` entity |
| 10% late payment penalty | `penalty_amount` field + automated calculation |
| Arrears tracking (N-1 → N) | `previous_year_arrears` field + carryforward |
| Tax center tracking | `tax_center` column |
| Amendment declarations | Existing `appeal_*` fields |
| Legal proceedings | Existing assessment tracking (extend if needed) |
| Per-owner/property summaries | Report generators via reporting module |

---

## Conclusion

By leveraging existing MAAGI infrastructure:

1. **PropertyTaxAccount** → New entity for NCC with encryption and multi-jurisdiction support
2. **OwnerCode (P-XXXXX)** → Human-readable identifier for linking owners in imports
3. **Import framework** → Tax assessment processor with runtime column mapping
4. **Messaging module** → Event-driven reminders - decoupled architecture
5. **Documents module** → Tax statement generation via existing templates
6. **Reporting module** → Tax reports - unified reporting experience

This approach:
- Reduces implementation effort by ~60%
- Maintains architectural consistency
- Avoids duplicate infrastructure
- Enables easier maintenance and testing
- Properly separates property-tax-specific data from owner identity data
