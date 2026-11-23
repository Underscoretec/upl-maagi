# Tax Import Entity Creation - Implementation Plan

> **Status**: Approved | **Date**: 2026-01-17 | **Author**: Claude Code

## Problem Statement

The current tax import creates `PropertyTaxAccount` entities and stores financial data (monthly amounts, totals, arrears) in metadata. This is insufficient for:
- Historical tracking of tax assessments year-over-year
- Quarterly payment tracking (Q1-Q4 with due dates: Mar 15, Jun 15, Sep 15, Dec 15)
- Monthly payment recording and auditing
- Dashboard metrics and reporting

**Goal**: Modify import to create proper domain entities that enable full tax management per UI_SKETCHES.md.

---

## Architecture Overview

### Entity Relationships

```
PropertyTaxAccount (1) ──────┬──────> TaxDeclaration (N per year)
                             │              │
                             │              ├──> TaxInstallment (4 per declaration - Q1-Q4)
                             │              │
                             │              └──> TaxPayment (N per declaration - monthly)
                             │
                             └──────> TaxLegalProceeding (N - for overdue)
```

### What Gets Created During Import

| Entity | Purpose | When Created |
|--------|---------|--------------|
| **PropertyTaxAccount** | Links owner to tax authority | Once per owner (existing) |
| **TaxDeclaration** | Annual assessment record | Once per tax year |
| **TaxInstallment** | Quarterly payment schedule | 4 per year (Q1-Q4) |
| **TaxPayment** | Actual payment records | Per CSV monthly columns |

### Domain Entities

**TaxDeclaration** (`internal/modules/tax/domain/tax_entities.go`):
- `TaxAccountID` - Link to PropertyTaxAccount
- `TaxYear` - Assessment year
- `DeclaredAmount` - Annual tax amount
- `AssessedAmount` - Assessed value
- `FilingDeadline` - Year-end deadline
- `Status` - draft, submitted, accepted, rejected

**TaxInstallment** (`internal/modules/tax/domain/tax_entities.go`):
- `TaxAccountID` - Link to PropertyTaxAccount
- `InstallmentNumber` - Quarter (1-4)
- `TaxYear` - Assessment year
- `DueDate` - Quarterly deadline
- `Amount` - Quarter amount (total/4)
- `PaidAmount` - Amount paid so far
- `Status` - pending, paid, overdue, partial

**TaxPayment** (`internal/modules/tax/domain/tax_entities.go`):
- `TaxAccountID` - Link to PropertyTaxAccount
- `TaxYear` - Payment year
- `Amount` - Payment amount
- `PaymentDate` - When paid
- `PaymentMethod` - bank_transfer, check, cash, mobile_money
- `PaymentStatus` - pending, completed, failed

---

## Implementation Plan

### Phase 1: Backend Service Methods

#### 1.1 Extend ConsolidatedTaxService
**File**: `internal/modules/tax/application/services/consolidated_tax_service.go`

Add methods for TaxDeclaration management:

```go
// TaxDeclaration methods
type CreateTaxDeclarationRequest struct {
    TaxAccountID    domain.ID
    TaxYear         int
    DeclaredAmount  domain.Money  // Annual tax amount
    PreviousArrears domain.Money  // Arrears from prior years
    Penalties       domain.Money  // 10% penalty on arrears
    FilingDeadline  time.Time
}

func (s *ConsolidatedTaxService) CreateTaxDeclaration(ctx context.Context, req CreateTaxDeclarationRequest, userID, tenantID domain.ID) (*TaxDeclarationResponse, error)
func (s *ConsolidatedTaxService) GetTaxDeclarationByAccountAndYear(ctx context.Context, accountID domain.ID, year int, tenantID domain.ID) (*TaxDeclarationResponse, error)
func (s *ConsolidatedTaxService) ListTaxDeclarations(ctx context.Context, filters TaxDeclarationFilters, tenantID domain.ID) ([]*TaxDeclarationResponse, int64, error)
```

Add methods for TaxInstallment management:

```go
// TaxInstallment methods
func (s *ConsolidatedTaxService) CreateQuarterlyInstallments(ctx context.Context, declarationID domain.ID, taxYear int, totalAmount domain.Money, tenantID domain.ID) ([]*TaxInstallmentResponse, error)
func (s *ConsolidatedTaxService) GetInstallmentsByDeclaration(ctx context.Context, declarationID domain.ID, tenantID domain.ID) ([]*TaxInstallmentResponse, error)
func (s *ConsolidatedTaxService) UpdateInstallmentPayment(ctx context.Context, installmentID domain.ID, paidAmount domain.Money, tenantID domain.ID) error
```

Add methods for TaxPayment management:

```go
// TaxPayment methods
type CreateTaxPaymentRequest struct {
    TaxAccountID    domain.ID
    DeclarationID   *domain.ID  // Link to declaration
    InstallmentID   *domain.ID  // Link to installment (optional)
    TaxYear         int
    Amount          domain.Money
    PaymentDate     time.Time
    PaymentMonth    int         // 1-12 for monthly tracking
    PaymentMethod   domain.PaymentMethod
    Reference       string
}

func (s *ConsolidatedTaxService) RecordTaxPayment(ctx context.Context, req CreateTaxPaymentRequest, userID, tenantID domain.ID) (*TaxPaymentResponse, error)
func (s *ConsolidatedTaxService) GetPaymentsByDeclaration(ctx context.Context, declarationID domain.ID, tenantID domain.ID) ([]*TaxPaymentResponse, error)
```

#### 1.2 Add Repository Dependencies
**File**: `internal/modules/tax/application/services/consolidated_tax_service.go`

```go
type ConsolidatedTaxService struct {
    taxRepo              *repositories.ConsolidatedTaxRepository
    declarationRepo      interfaces.TaxDeclarationRepository    // ADD
    installmentRepo      interfaces.TaxInstallmentRepository    // ADD
    paymentRepo          interfaces.TaxPaymentRepository        // ADD
    eventBus             domain.EventBus
    db                   *gorm.DB
    outboxStore          *outbox.OutboxStore
}
```

---

### Phase 2: Modify Tax Import Processor

#### 2.1 Add Entity Service Dependencies
**File**: `internal/modules/import/infrastructure/processors/tax_record_import_processor.go`

```go
type TaxRecordImportProcessor struct {
    ownerServiceProvider              OwnerServiceForTaxProvider
    propertyTaxAccountServiceProvider PropertyTaxAccountServiceProvider
    consolidatedTaxServiceProvider    ConsolidatedTaxServiceProvider  // ADD
    defaultJurisdiction               string
}
```

#### 2.2 Modify ProcessRecord to Create Entities
**File**: `internal/modules/import/infrastructure/processors/tax_record_import_processor.go`

Current flow (stores in metadata):
```
1. Find owner by code/name
2. Create/get PropertyTaxAccount
3. Store financial data in result.Metadata ← PROBLEM
```

New flow (creates proper entities):
```
1. Find owner by code/name
2. Create/get PropertyTaxAccount
3. Create TaxDeclaration for tax year
4. Create 4 TaxInstallments (Q1-Q4)
5. Create TaxPayments from monthly columns
6. Update installment paid amounts
```

Implementation in `ProcessRecord`:

```go
// After PropertyTaxAccount creation/lookup...

// Step 1: Create TaxDeclaration for this year
taxService := p.getConsolidatedTaxService()
if taxService != nil {
    declReq := services.CreateTaxDeclarationRequest{
        TaxAccountID:    *propertyTaxAccountID,
        TaxYear:         taxYear,
        DeclaredAmount:  domain.Money{Amount: int64(annualTax), Currency: "XOF"},
        PreviousArrears: domain.Money{Amount: int64(previousArrears), Currency: "XOF"},
        Penalties:       domain.Money{Amount: int64(penalties), Currency: "XOF"},
        FilingDeadline:  time.Date(taxYear, 12, 31, 0, 0, 0, 0, time.UTC),
    }
    declaration, err := taxService.CreateTaxDeclaration(ctx, declReq, userID, tenantID)

    // Step 2: Create quarterly installments
    totalDue := annualTax + previousArrears + penalties
    installments, err := taxService.CreateQuarterlyInstallments(
        ctx, declaration.ID, taxYear,
        domain.Money{Amount: int64(totalDue), Currency: "XOF"},
        tenantID,
    )

    // Step 3: Create monthly payments and update installments
    for month := 1; month <= 12; month++ {
        fieldName := fmt.Sprintf("month_%02d", month)
        if amount := getMonthlyAmount(record, fieldName); amount > 0 {
            payReq := services.CreateTaxPaymentRequest{
                TaxAccountID:  *propertyTaxAccountID,
                DeclarationID: &declaration.ID,
                TaxYear:       taxYear,
                Amount:        domain.Money{Amount: int64(amount), Currency: "XOF"},
                PaymentDate:   time.Date(taxYear, time.Month(month), 15, 0, 0, 0, 0, time.UTC),
                PaymentMonth:  month,
                PaymentMethod: domain.PaymentMethodBankTransfer,
            }
            taxService.RecordTaxPayment(ctx, payReq, userID, tenantID)
        }
    }
}
```

#### 2.3 Quarterly Due Date Calculation

Per UI_SKETCHES.md, quarterly deadlines are:
- **Q1**: March 15
- **Q2**: June 15
- **Q3**: September 15
- **Q4**: December 15

```go
func getQuarterlyDueDate(taxYear, quarter int) time.Time {
    months := map[int]time.Month{
        1: time.March,
        2: time.June,
        3: time.September,
        4: time.December,
    }
    return time.Date(taxYear, months[quarter], 15, 0, 0, 0, 0, time.UTC)
}

func getQuarterForMonth(month int) int {
    return ((month - 1) / 3) + 1
}
```

---

### Phase 3: API Endpoints

#### 3.1 Dashboard Endpoint
**File**: `internal/modules/tax/presentation/handlers/consolidated_tax_handler.go`

```
GET /api/v1/property-tax/dashboard?year=2025
```

Response:
```json
{
  "total_assessed": 45230500,
  "total_collected": 32150000,
  "outstanding": 13080500,
  "penalties_applied": 890000,
  "properties_tracked": 156,
  "quarterly_status": [
    { "quarter": 1, "paid": 142, "overdue": 14, "collection_rate": 91 },
    { "quarter": 2, "paid": 98, "pending": 58, "collection_rate": 63 },
    { "quarter": 3, "upcoming": 156, "due_in_days": 62 },
    { "quarter": 4, "future": 156 }
  ]
}
```

#### 3.2 Declarations List Endpoint

```
GET /api/v1/property-tax/declarations?year=2025&page=1&limit=20
```

Response:
```json
{
  "declarations": [
    {
      "id": "uuid",
      "tax_year": 2025,
      "declared_amount": 1250000,
      "previous_arrears": 250000,
      "penalties": 25000,
      "total_due": 1525000,
      "total_paid": 612500,
      "balance": 912500,
      "owner": { "id": "uuid", "name": "KOUAME Jean" },
      "property_tax_account": { "id": "uuid", "tax_center": "CI Cocody" },
      "installments": [
        { "quarter": 1, "amount": 381250, "paid": 381250, "status": "paid" },
        { "quarter": 2, "amount": 381250, "paid": 231250, "status": "partial" },
        { "quarter": 3, "amount": 381250, "paid": 0, "status": "pending" },
        { "quarter": 4, "amount": 381250, "paid": 0, "status": "pending" }
      ]
    }
  ],
  "total": 156,
  "page": 1
}
```

#### 3.3 Record Payment Endpoint

```
POST /api/v1/property-tax/payments
```

Request:
```json
{
  "tax_account_id": "uuid",
  "declaration_id": "uuid",
  "amount": 100000,
  "payment_date": "2025-03-15",
  "payment_method": "bank_transfer",
  "reference": "VIR-2025-0315"
}
```

---

### Phase 4: Frontend Updates

#### 4.1 Tax Dashboard with Real Data
**File**: `frontend/maagi-ui/src/features/taxes/views/TaxDashboardView.vue`

Replace mock data with API calls:

```typescript
// Current: uses mock data
const summaryData = computed(() => mockDashboardData)

// New: fetch from API
const { data: summaryData } = useQuery({
  queryKey: ['tax-dashboard', selectedYear],
  queryFn: () => taxService.getDashboardSummary(selectedYear.value)
})
```

#### 4.2 Tax Records List with Quarterly Status
**File**: `frontend/maagi-ui/src/features/taxes/views/TaxNoticesView.vue`

Rename to `TaxDeclarationsView.vue` and add quarterly columns:

```vue
<template>
  <table>
    <thead>
      <tr>
        <th>Owner</th>
        <th>Property</th>
        <th>Tax Center</th>
        <th>Annual Tax</th>
        <th>Q1</th>
        <th>Q2</th>
        <th>Q3</th>
        <th>Q4</th>
        <th>Status</th>
      </tr>
    </thead>
    <tbody>
      <tr v-for="declaration in declarations">
        <td>{{ declaration.owner.name }}</td>
        <td>{{ declaration.property.name }}</td>
        <td>{{ declaration.taxCenter }}</td>
        <td>{{ formatMoney(declaration.declaredAmount) }}</td>
        <td>
          <InstallmentStatusBadge :installment="declaration.installments[0]" />
        </td>
        <!-- ... Q2, Q3, Q4 ... -->
      </tr>
    </tbody>
  </table>
</template>
```

#### 4.3 Monthly Payment Grid Component
**File**: `frontend/maagi-ui/src/features/taxes/components/MonthlyPaymentGrid.vue`

New component for monthly payment tracking per UI_SKETCHES.md section 4:

```vue
<template>
  <div class="monthly-grid">
    <div class="grid grid-cols-12 gap-1">
      <div v-for="month in 12" :key="month" class="month-cell">
        <div class="month-label">{{ getMonthAbbrev(month) }}</div>
        <div :class="getPaymentClass(month)">
          {{ formatMoney(payments[month]) || '-' }}
        </div>
      </div>
    </div>
    <div class="quarterly-summary">
      <QuarterSummary v-for="q in 4" :key="q" :quarter="q" :installment="installments[q-1]" />
    </div>
  </div>
</template>
```

#### 4.4 Installment Status Badge Component
**File**: `frontend/maagi-ui/src/features/taxes/components/InstallmentStatusBadge.vue`

Status badge per UI_SKETCHES.md status legend:

```vue
<template>
  <span :class="statusClasses">
    {{ statusIcon }} {{ formatAmount }}
  </span>
</template>

<script setup lang="ts">
const statusIcons = {
  paid: '✅',
  partial: '⚠️',
  pending: '⏳',
  overdue: '🔴',
  legal: '⚖️'
}
</script>
```

---

## Files to Modify

### Backend

| File | Action | Changes |
|------|--------|---------|
| `internal/modules/tax/application/services/consolidated_tax_service.go` | MODIFY | Add TaxDeclaration, TaxInstallment, TaxPayment methods |
| `internal/modules/import/infrastructure/processors/tax_record_import_processor.go` | MODIFY | Create entities instead of storing metadata |
| `internal/modules/import/application/services/import_orchestrator.go` | MODIFY | Wire up ConsolidatedTaxService provider |
| `internal/modules/tax/presentation/handlers/consolidated_tax_handler.go` | MODIFY | Add dashboard, declaration list endpoints |
| `internal/modules/tax/presentation/routes/tax_routes.go` | MODIFY | Register new routes |

### Frontend

| File | Action | Changes |
|------|--------|---------|
| `src/features/taxes/views/TaxDashboardView.vue` | MODIFY | Replace mock data with API calls |
| `src/features/taxes/views/TaxNoticesView.vue` | RENAME/MODIFY | Rename to TaxDeclarationsView, add quarterly columns |
| `src/features/taxes/components/MonthlyPaymentGrid.vue` | CREATE | Monthly payment tracking component |
| `src/features/taxes/components/InstallmentStatusBadge.vue` | CREATE | Quarterly status badge component |
| `src/stores/tax.ts` | MODIFY | Add declaration/installment state management |
| `src/services/tax.ts` | MODIFY | Add new API endpoints |
| `src/types/tax.ts` | MODIFY | Add TaxDeclaration, TaxInstallment types |

---

## Implementation Order

### Step 1: Backend Service Methods
1. Add repository dependencies to ConsolidatedTaxService
2. Implement CreateTaxDeclaration method
3. Implement CreateQuarterlyInstallments method
4. Implement RecordTaxPayment method
5. Add GetTaxDeclarationByAccountAndYear

### Step 2: Modify Import Processor
1. Add ConsolidatedTaxService provider
2. Modify ProcessRecord to create TaxDeclaration
3. Add quarterly installment creation
4. Add monthly payment creation from CSV columns

### Step 3: Add API Endpoints
1. GET /api/v1/property-tax/dashboard
2. GET /api/v1/property-tax/declarations
3. POST /api/v1/property-tax/payments

### Step 4: Frontend Updates
1. Create InstallmentStatusBadge component
2. Create MonthlyPaymentGrid component
3. Update TaxDashboardView with API integration
4. Rename and update TaxNoticesView → TaxDeclarationsView

### Step 5: Testing
1. Test import with sample CSV
2. Verify entities created correctly
3. Test dashboard data accuracy
4. Test quarterly status display

---

## Success Criteria

1. Tax import creates TaxDeclaration entity (not just metadata)
2. Four TaxInstallments created per declaration (Q1-Q4)
3. TaxPayments created from CSV monthly columns
4. Dashboard shows real quarterly collection status
5. Declaration list shows Q1-Q4 status badges
6. Monthly payment grid displays payment history

---

## Related Documents

- [UI Sketches](../../../proposals/agency/taxes/UI_SKETCHES.md) - Complete UI mockups
- [Tax Module PRD](../../../proposals/agency/taxes/PRD.md) - Product requirements
- [API Guidelines](../../../api/API_GUIDELINES.md) - API design patterns
