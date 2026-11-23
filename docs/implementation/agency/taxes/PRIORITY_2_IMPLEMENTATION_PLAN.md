# Tax Module: Priority 2 Implementation Plan

> **Status**: Planning | **Date**: 2026-01-19 | **Author**: Claude Code

---

## Overview

This document outlines the implementation plan for Priority 2 items in the Tax Module:
1. **Tax Statement Generation** - PDF statements for property owners
2. **Reports with Real Data** - Replace mock data in TaxReportsView.vue

---

## 1. Tax Statement Generation

### 1.1 Objective

Enable agencies to generate PDF tax statements for property owners showing:
- Annual tax summary
- Quarterly payment status
- Payment history
- Outstanding balance

### 1.2 Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                        Tax Module                                │
│  ┌─────────────────────┐    ┌─────────────────────┐            │
│  │ TaxStatementService │───▶│ ConsolidatedTaxSvc  │            │
│  └─────────────────────┘    └─────────────────────┘            │
│            │                                                     │
│            ▼                                                     │
│  ┌─────────────────────┐                                        │
│  │ Statement Data DTO  │                                        │
│  └─────────────────────┘                                        │
│            │                                                     │
└────────────│────────────────────────────────────────────────────┘
             │
             ▼
┌─────────────────────────────────────────────────────────────────┐
│                     Documents Module                             │
│  ┌─────────────────────┐    ┌─────────────────────┐            │
│  │  Template Engine    │───▶│   PDF Converter     │            │
│  │  (Handlebars)       │    │   (ChromeDP)        │            │
│  └─────────────────────┘    └─────────────────────┘            │
│            ▲                          │                          │
│            │                          ▼                          │
│  ┌─────────────────────┐    ┌─────────────────────┐            │
│  │  HTML Templates     │    │   S3 Storage        │            │
│  │  (tax_statement)    │    │   (Generated PDFs)  │            │
│  └─────────────────────┘    └─────────────────────┘            │
└─────────────────────────────────────────────────────────────────┘
```

### 1.3 Implementation Tasks

#### Task 1.3.1: Create TaxStatementService

**File**: `internal/modules/tax/application/services/tax_statement_service.go`

```go
package services

import (
    "context"
    "time"

    "maagi/internal/modules/tax/domain"
    sharedDomain "maagi/internal/shared/domain"
)

// TaxStatementService generates tax statements for owners
type TaxStatementService struct {
    consolidatedTaxService *ConsolidatedTaxService
    propertyTaxAccountSvc  *PropertyTaxAccountService
    db                     *gorm.DB
}

// OwnerTaxStatementData contains all data needed for an owner's tax statement
type OwnerTaxStatementData struct {
    // Header Info
    StatementDate     time.Time `json:"statement_date"`
    StatementNumber   string    `json:"statement_number"`
    TaxYear           int       `json:"tax_year"`

    // Agency Info (from tenant settings)
    AgencyName        string    `json:"agency_name"`
    AgencyAddress     string    `json:"agency_address"`
    AgencyPhone       string    `json:"agency_phone"`
    AgencyEmail       string    `json:"agency_email"`
    AgencyLogo        string    `json:"agency_logo"`

    // Owner Info
    OwnerName         string    `json:"owner_name"`
    OwnerCode         string    `json:"owner_code"`
    OwnerAddress      string    `json:"owner_address"`
    OwnerPhone        string    `json:"owner_phone"`
    OwnerEmail        string    `json:"owner_email"`

    // Summary
    TotalAssessed     Money     `json:"total_assessed"`
    TotalPaid         Money     `json:"total_paid"`
    TotalBalance      Money     `json:"total_balance"`
    PenaltiesApplied  Money     `json:"penalties_applied"`

    // Properties
    Properties        []PropertyTaxSummary `json:"properties"`

    // Payment History
    Payments          []PaymentRecord      `json:"payments"`
}

// PropertyTaxSummary contains tax details for a single property
type PropertyTaxSummary struct {
    PropertyCode      string    `json:"property_code"`
    PropertyName      string    `json:"property_name"`
    PropertyAddress   string    `json:"property_address"`
    TaxCenter         string    `json:"tax_center"`
    AccountNumber     string    `json:"account_number"` // Masked: ****1234
    AnnualTax         Money     `json:"annual_tax"`
    PreviousArrears   Money     `json:"previous_arrears"`
    Penalties         Money     `json:"penalties"`
    TotalDue          Money     `json:"total_due"`
    TotalPaid         Money     `json:"total_paid"`
    Balance           Money     `json:"balance"`
    Installments      []InstallmentSummary `json:"installments"`
}

// InstallmentSummary contains quarterly installment details
type InstallmentSummary struct {
    Quarter     int       `json:"quarter"`
    DueDate     time.Time `json:"due_date"`
    Amount      Money     `json:"amount"`
    PaidAmount  Money     `json:"paid_amount"`
    Status      string    `json:"status"` // paid, partial, overdue, pending
}

// PaymentRecord contains a single payment entry
type PaymentRecord struct {
    PaymentDate       time.Time `json:"payment_date"`
    PropertyCode      string    `json:"property_code"`
    Amount            Money     `json:"amount"`
    PaymentMethod     string    `json:"payment_method"`
    TransactionRef    string    `json:"transaction_ref"`
}

// GenerateOwnerStatement generates statement data for an owner
func (s *TaxStatementService) GenerateOwnerStatement(
    ctx context.Context,
    ownerID sharedDomain.ID,
    taxYear int,
    tenantID sharedDomain.ID,
) (*OwnerTaxStatementData, error) {
    // Implementation: Aggregate data from all services
    // ...
}
```

#### Task 1.3.2: Create HTML Templates

**File**: `internal/modules/documents/templates/tax/owner_statement.html`

```html
<!DOCTYPE html>
<html lang="{{language}}">
<head>
    <meta charset="UTF-8">
    <style>
        /* PDF-optimized styles */
        @page { size: A4; margin: 2cm; }
        body { font-family: 'Helvetica Neue', Arial, sans-serif; font-size: 11pt; }
        .header { display: flex; justify-content: space-between; margin-bottom: 30px; }
        .logo { max-height: 60px; }
        .title { font-size: 24pt; font-weight: bold; color: #1a365d; }
        .section { margin-bottom: 20px; }
        .section-title { font-size: 14pt; font-weight: bold; border-bottom: 2px solid #2563eb; padding-bottom: 5px; }
        table { width: 100%; border-collapse: collapse; margin-top: 10px; }
        th, td { padding: 8px; text-align: left; border-bottom: 1px solid #e5e7eb; }
        th { background-color: #f3f4f6; font-weight: 600; }
        .amount { text-align: right; font-family: 'Courier New', monospace; }
        .status-paid { color: #059669; }
        .status-overdue { color: #dc2626; }
        .status-partial { color: #d97706; }
        .summary-box { background: #eff6ff; border: 1px solid #bfdbfe; border-radius: 8px; padding: 15px; }
        .balance-due { font-size: 18pt; font-weight: bold; color: #1e40af; }
    </style>
</head>
<body>
    <!-- Header -->
    <div class="header">
        <div>
            {{#if agency_logo}}<img src="{{agency_logo}}" class="logo" alt="Logo">{{/if}}
            <div class="title">{{agency_name}}</div>
            <div>{{agency_address}}</div>
            <div>{{agency_phone}} | {{agency_email}}</div>
        </div>
        <div style="text-align: right;">
            <div style="font-size: 18pt; font-weight: bold;">TAX STATEMENT</div>
            <div>Statement #: {{statement_number}}</div>
            <div>Date: {{formatDate statement_date "DD/MM/YYYY"}}</div>
            <div>Tax Year: {{tax_year}}</div>
        </div>
    </div>

    <!-- Owner Info -->
    <div class="section">
        <div class="section-title">Property Owner</div>
        <table>
            <tr><td width="30%">Name:</td><td><strong>{{owner_name}}</strong></td></tr>
            <tr><td>Owner Code:</td><td>{{owner_code}}</td></tr>
            <tr><td>Address:</td><td>{{owner_address}}</td></tr>
            <tr><td>Contact:</td><td>{{owner_phone}} | {{owner_email}}</td></tr>
        </table>
    </div>

    <!-- Summary -->
    <div class="section summary-box">
        <div class="section-title">Account Summary - {{tax_year}}</div>
        <table>
            <tr>
                <td>Total Tax Assessed:</td>
                <td class="amount">{{formatMoney total_assessed}}</td>
            </tr>
            <tr>
                <td>Penalties Applied:</td>
                <td class="amount">{{formatMoney penalties_applied}}</td>
            </tr>
            <tr>
                <td>Total Paid:</td>
                <td class="amount" style="color: #059669;">{{formatMoney total_paid}}</td>
            </tr>
            <tr>
                <td><strong>Balance Due:</strong></td>
                <td class="amount balance-due">{{formatMoney total_balance}}</td>
            </tr>
        </table>
    </div>

    <!-- Properties -->
    {{#each properties}}
    <div class="section" style="page-break-inside: avoid;">
        <div class="section-title">{{property_name}} ({{property_code}})</div>
        <div style="font-size: 10pt; color: #6b7280;">
            {{property_address}} | Tax Center: {{tax_center}} | Account: {{account_number}}
        </div>
        <table>
            <thead>
                <tr>
                    <th>Quarter</th>
                    <th>Due Date</th>
                    <th class="amount">Amount</th>
                    <th class="amount">Paid</th>
                    <th>Status</th>
                </tr>
            </thead>
            <tbody>
                {{#each installments}}
                <tr>
                    <td>Q{{quarter}}</td>
                    <td>{{formatDate due_date "DD/MM/YYYY"}}</td>
                    <td class="amount">{{formatMoney amount}}</td>
                    <td class="amount">{{formatMoney paid_amount}}</td>
                    <td class="status-{{status}}">{{capitalize status}}</td>
                </tr>
                {{/each}}
            </tbody>
            <tfoot>
                <tr style="font-weight: bold;">
                    <td colspan="2">Property Total</td>
                    <td class="amount">{{formatMoney total_due}}</td>
                    <td class="amount">{{formatMoney total_paid}}</td>
                    <td class="amount">{{formatMoney balance}}</td>
                </tr>
            </tfoot>
        </table>
    </div>
    {{/each}}

    <!-- Payment History -->
    {{#if payments}}
    <div class="section" style="page-break-before: auto;">
        <div class="section-title">Payment History - {{tax_year}}</div>
        <table>
            <thead>
                <tr>
                    <th>Date</th>
                    <th>Property</th>
                    <th class="amount">Amount</th>
                    <th>Method</th>
                    <th>Reference</th>
                </tr>
            </thead>
            <tbody>
                {{#each payments}}
                <tr>
                    <td>{{formatDate payment_date "DD/MM/YYYY"}}</td>
                    <td>{{property_code}}</td>
                    <td class="amount">{{formatMoney amount}}</td>
                    <td>{{payment_method}}</td>
                    <td>{{transaction_ref}}</td>
                </tr>
                {{/each}}
            </tbody>
        </table>
    </div>
    {{/if}}

    <!-- Footer -->
    <div style="margin-top: 40px; font-size: 9pt; color: #6b7280; border-top: 1px solid #e5e7eb; padding-top: 10px;">
        <p>This statement was generated on {{formatDate statement_date "DD/MM/YYYY HH:mm"}}.</p>
        <p>For questions, contact {{agency_name}} at {{agency_phone}} or {{agency_email}}.</p>
    </div>
</body>
</html>
```

#### Task 1.3.3: Register Template in Documents Module

**File**: `internal/modules/documents/domain/types.go` (add new types)

```go
// Add to existing DocumentType enum
const (
    // Existing types...
    DocumentTypeTaxOwnerStatement DocumentType = "tax_owner_statement"
    DocumentTypeTaxYearlySummary  DocumentType = "tax_yearly_summary"
)
```

#### Task 1.3.4: Create API Endpoint

**File**: `internal/modules/tax/presentation/handlers/tax_statement_handler.go`

```go
// GET /api/v1/tax/statements/owner/:owner_id
// Generates and returns a tax statement PDF for an owner

// Query params:
//   - year: Tax year (default: current year)
//   - format: "pdf" (default) or "json"
```

#### Task 1.3.5: Add Frontend Generate Button

**File**: `frontend/maagi-ui/src/features/property-tax/views/TaxDeclarationsView.vue`

Add "Generate Statement" action button that:
1. Opens owner selection if multiple owners
2. Calls API to generate PDF
3. Downloads or opens in new tab

### 1.4 API Contract

```yaml
# GET /api/v1/tax/statements/owner/{owner_id}
parameters:
  - name: owner_id
    in: path
    required: true
    schema:
      type: string
      format: uuid
  - name: year
    in: query
    schema:
      type: integer
      default: 2026
  - name: format
    in: query
    schema:
      type: string
      enum: [pdf, json]
      default: pdf

responses:
  200:
    description: Statement generated successfully
    content:
      application/pdf:
        schema:
          type: string
          format: binary
      application/json:
        schema:
          $ref: '#/components/schemas/OwnerTaxStatementData'
```

### 1.5 Database Changes

None required - uses existing tables via joins.

### 1.6 Files to Create/Modify

| File | Action | Description |
|------|--------|-------------|
| `internal/modules/tax/application/services/tax_statement_service.go` | Create | Statement data aggregation |
| `internal/modules/tax/presentation/handlers/tax_statement_handler.go` | Create | API endpoint |
| `internal/modules/tax/presentation/routes/tax_routes.go` | Modify | Add statement routes |
| `internal/modules/documents/templates/tax/owner_statement.html` | Create | HTML template |
| `internal/modules/documents/domain/types.go` | Modify | Add document types |
| `frontend/maagi-ui/src/services/propertyTaxApi.ts` | Modify | Add generateStatement method |
| `frontend/maagi-ui/src/features/property-tax/views/TaxDeclarationsView.vue` | Modify | Add Generate button |

---

## 2. Reports with Real Data

### 2.1 Objective

Replace the placeholder `TaxReportsView.vue` with a functional reporting dashboard showing:
- Collection summary (year-to-date)
- Delinquency report
- Payment trend charts
- Export to PDF/Excel

### 2.2 Report Types

| Report | Description | Data Source |
|--------|-------------|-------------|
| **Collection Summary** | Total assessed vs collected by quarter | `TaxDashboardSummary` |
| **Delinquency Report** | Overdue accounts with amounts | `ListTaxDeclarations` filtered |
| **Owner Account Status** | Per-owner payment status | Aggregate by owner |
| **Payment Trends** | Monthly/quarterly payment trends | `TaxPayment` records |

### 2.3 Implementation Tasks

#### Task 2.3.1: Create Report API Endpoints

**File**: `internal/modules/tax/presentation/handlers/tax_reports_handler.go`

```go
// GET /api/v1/tax/reports/collection-summary
// Returns collection statistics for a given year

// GET /api/v1/tax/reports/delinquency
// Returns list of overdue accounts with amounts

// GET /api/v1/tax/reports/payment-trends
// Returns monthly payment totals

// GET /api/v1/tax/reports/owner-status
// Returns aggregated owner-level payment status
```

#### Task 2.3.2: Create Report Service

**File**: `internal/modules/tax/application/services/tax_reports_service.go`

```go
package services

// CollectionSummaryReport contains collection statistics
type CollectionSummaryReport struct {
    Year              int     `json:"year"`
    TotalAssessed     Money   `json:"total_assessed"`
    TotalCollected    Money   `json:"total_collected"`
    CollectionRate    float64 `json:"collection_rate"` // percentage
    QuarterlySummary  []QuarterlyCollection `json:"quarterly_summary"`
    PropertyCount     int     `json:"property_count"`
    OwnerCount        int     `json:"owner_count"`
}

// QuarterlyCollection contains per-quarter collection data
type QuarterlyCollection struct {
    Quarter        int     `json:"quarter"`
    Assessed       Money   `json:"assessed"`
    Collected      Money   `json:"collected"`
    Rate           float64 `json:"rate"`
    PaidCount      int     `json:"paid_count"`
    OverdueCount   int     `json:"overdue_count"`
    PendingCount   int     `json:"pending_count"`
}

// DelinquencyReport contains overdue account details
type DelinquencyReport struct {
    GeneratedAt       time.Time              `json:"generated_at"`
    Year              int                    `json:"year"`
    TotalOverdue      Money                  `json:"total_overdue"`
    AccountCount      int                    `json:"account_count"`
    Accounts          []DelinquentAccount    `json:"accounts"`
}

// DelinquentAccount contains details of a single overdue account
type DelinquentAccount struct {
    OwnerCode         string    `json:"owner_code"`
    OwnerName         string    `json:"owner_name"`
    PropertyCode      string    `json:"property_code"`
    PropertyName      string    `json:"property_name"`
    AmountDue         Money     `json:"amount_due"`
    AmountPaid        Money     `json:"amount_paid"`
    Balance           Money     `json:"balance"`
    DaysPastDue       int       `json:"days_past_due"`
    LastPaymentDate   *time.Time `json:"last_payment_date"`
    HasLegalProceeding bool     `json:"has_legal_proceeding"`
}

// PaymentTrendsReport contains payment trend data
type PaymentTrendsReport struct {
    Year           int                  `json:"year"`
    MonthlyTotals  []MonthlyPayment     `json:"monthly_totals"`
    QuarterlyTotals []QuarterlyPayment  `json:"quarterly_totals"`
}

type MonthlyPayment struct {
    Month       int   `json:"month"`
    Amount      Money `json:"amount"`
    Count       int   `json:"count"`
}

type QuarterlyPayment struct {
    Quarter     int   `json:"quarter"`
    Amount      Money `json:"amount"`
    Count       int   `json:"count"`
}
```

#### Task 2.3.3: Implement TaxReportsView.vue

**File**: `frontend/maagi-ui/src/features/property-tax/views/TaxReportsView.vue`

```vue
<template>
  <div class="p-6">
    <!-- Header -->
    <div class="mb-6 flex items-center justify-between">
      <div>
        <h1 class="text-2xl font-bold text-gray-900">{{ t('propertyTax.reports') }}</h1>
        <p class="mt-1 text-sm text-gray-500">
          Tax collection reports and analytics for {{ selectedYear }}
        </p>
      </div>
      <div class="flex items-center space-x-3">
        <select v-model="selectedYear" class="input w-32" @change="fetchReports">
          <option v-for="year in availableYears" :key="year" :value="year">
            {{ year }}
          </option>
        </select>
        <button @click="exportReport" class="btn-secondary">
          <ArrowDownTrayIcon class="h-4 w-4 mr-2" />
          Export
        </button>
      </div>
    </div>

    <!-- Report Tabs -->
    <div class="mb-6">
      <nav class="flex space-x-4">
        <button
          v-for="tab in tabs"
          :key="tab.id"
          @click="activeTab = tab.id"
          :class="[
            'px-4 py-2 text-sm font-medium rounded-lg transition-colors',
            activeTab === tab.id
              ? 'bg-blue-100 text-blue-700'
              : 'text-gray-500 hover:text-gray-700 hover:bg-gray-100'
          ]"
        >
          {{ tab.label }}
        </button>
      </nav>
    </div>

    <!-- Collection Summary -->
    <div v-if="activeTab === 'collection'" class="space-y-6">
      <!-- Summary Cards -->
      <div class="grid grid-cols-1 md:grid-cols-4 gap-4">
        <SummaryCard
          :title="t('propertyTax.summary.totalAssessed')"
          :value="formatMoney(collectionSummary?.totalAssessed)"
          icon="CurrencyDollarIcon"
        />
        <SummaryCard
          :title="t('propertyTax.summary.totalCollected')"
          :value="formatMoney(collectionSummary?.totalCollected)"
          icon="CheckCircleIcon"
          color="green"
        />
        <SummaryCard
          :title="t('propertyTax.summary.collectionRate')"
          :value="`${collectionSummary?.collectionRate?.toFixed(1)}%`"
          icon="ChartBarIcon"
          color="blue"
        />
        <SummaryCard
          :title="t('propertyTax.summary.outstanding')"
          :value="formatMoney(outstanding)"
          icon="ExclamationTriangleIcon"
          color="orange"
        />
      </div>

      <!-- Quarterly Chart -->
      <div class="bg-white shadow rounded-lg p-6">
        <h3 class="text-lg font-medium mb-4">Quarterly Collection Status</h3>
        <QuarterlyCollectionChart :data="collectionSummary?.quarterlySummary" />
      </div>
    </div>

    <!-- Delinquency Report -->
    <div v-if="activeTab === 'delinquency'" class="space-y-6">
      <div class="bg-white shadow rounded-lg overflow-hidden">
        <div class="px-4 py-5 border-b border-gray-200">
          <h3 class="text-lg font-medium">Delinquent Accounts</h3>
          <p class="text-sm text-gray-500">
            {{ delinquencyReport?.accountCount }} accounts with {{ formatMoney(delinquencyReport?.totalOverdue) }} overdue
          </p>
        </div>
        <DelinquencyTable :accounts="delinquencyReport?.accounts" />
      </div>
    </div>

    <!-- Payment Trends -->
    <div v-if="activeTab === 'trends'" class="space-y-6">
      <div class="bg-white shadow rounded-lg p-6">
        <h3 class="text-lg font-medium mb-4">Payment Trends</h3>
        <PaymentTrendsChart :data="paymentTrends" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import propertyTaxApi from '@/services/propertyTaxApi'
// ... component imports

const { t } = useI18n()

const selectedYear = ref(new Date().getFullYear())
const activeTab = ref('collection')

const tabs = [
  { id: 'collection', label: 'Collection Summary' },
  { id: 'delinquency', label: 'Delinquency Report' },
  { id: 'trends', label: 'Payment Trends' }
]

const collectionSummary = ref(null)
const delinquencyReport = ref(null)
const paymentTrends = ref(null)

const outstanding = computed(() => {
  if (!collectionSummary.value) return 0
  return collectionSummary.value.totalAssessed - collectionSummary.value.totalCollected
})

async function fetchReports() {
  const [collection, delinquency, trends] = await Promise.all([
    propertyTaxApi.getCollectionSummary(selectedYear.value),
    propertyTaxApi.getDelinquencyReport(selectedYear.value),
    propertyTaxApi.getPaymentTrends(selectedYear.value)
  ])

  collectionSummary.value = collection.data
  delinquencyReport.value = delinquency.data
  paymentTrends.value = trends.data
}

onMounted(fetchReports)
</script>
```

#### Task 2.3.4: Add API Methods to propertyTaxApi.ts

**File**: `frontend/maagi-ui/src/services/propertyTaxApi.ts`

```typescript
// Add to propertyTaxApi

async getCollectionSummary(year: number): Promise<ApiResponse<CollectionSummaryReport>> {
  const response = await apiClient.get(`/tax/reports/collection-summary`, {
    params: { year }
  })
  return handleApiResponse(response)
}

async getDelinquencyReport(year: number): Promise<ApiResponse<DelinquencyReport>> {
  const response = await apiClient.get(`/tax/reports/delinquency`, {
    params: { year }
  })
  return handleApiResponse(response)
}

async getPaymentTrends(year: number): Promise<ApiResponse<PaymentTrendsReport>> {
  const response = await apiClient.get(`/tax/reports/payment-trends`, {
    params: { year }
  })
  return handleApiResponse(response)
}

async generateOwnerStatement(ownerId: string, year: number, format: 'pdf' | 'json' = 'pdf'): Promise<Blob | OwnerTaxStatementData> {
  const response = await apiClient.get(`/tax/statements/owner/${ownerId}`, {
    params: { year, format },
    responseType: format === 'pdf' ? 'blob' : 'json'
  })
  return format === 'pdf' ? response.data : handleApiResponse(response)
}
```

### 2.4 Files to Create/Modify

| File | Action | Description |
|------|--------|-------------|
| `internal/modules/tax/application/services/tax_reports_service.go` | Create | Report data aggregation |
| `internal/modules/tax/presentation/handlers/tax_reports_handler.go` | Create | Report API endpoints |
| `internal/modules/tax/presentation/routes/tax_routes.go` | Modify | Add report routes |
| `frontend/maagi-ui/src/features/property-tax/views/TaxReportsView.vue` | Rewrite | Full implementation |
| `frontend/maagi-ui/src/features/property-tax/components/QuarterlyCollectionChart.vue` | Create | Chart component |
| `frontend/maagi-ui/src/features/property-tax/components/DelinquencyTable.vue` | Create | Table component |
| `frontend/maagi-ui/src/features/property-tax/components/PaymentTrendsChart.vue` | Create | Chart component |
| `frontend/maagi-ui/src/services/propertyTaxApi.ts` | Modify | Add report methods |

---

## Implementation Timeline

| Week | Tasks | Deliverables |
|------|-------|--------------|
| **Week 1** | Tax Statement Service + Templates | Backend data aggregation, HTML template |
| **Week 2** | Statement API + Frontend | PDF generation endpoint, download button |
| **Week 3** | Report Service + API | Collection/Delinquency/Trends endpoints |
| **Week 4** | Report UI Implementation | Full TaxReportsView.vue with charts |
| **Week 5** | Testing + Polish | E2E tests, i18n, accessibility |

---

## Dependencies

| Dependency | Status | Notes |
|------------|--------|-------|
| Documents Module | ✅ Ready | Template engine and PDF converter available |
| ChromeDP | ✅ Configured | PDF conversion via headless Chrome |
| Chart Library | ⚠️ Check | May need to add Chart.js or ApexCharts |
| S3 Storage | ✅ Ready | For storing generated PDFs |

---

## Testing Requirements

### Unit Tests
- [ ] `TaxStatementService.GenerateOwnerStatement`
- [ ] `TaxReportsService.GetCollectionSummary`
- [ ] `TaxReportsService.GetDelinquencyReport`
- [ ] `TaxReportsService.GetPaymentTrends`

### Integration Tests
- [ ] Statement generation with Documents module
- [ ] PDF download endpoint
- [ ] Report data accuracy

### E2E Tests
- [ ] Generate and download statement flow
- [ ] Report tabs navigation
- [ ] Export functionality

---

## Success Criteria

1. **Tax Statements**
   - [ ] Generate PDF statement for any owner
   - [ ] Statement includes all properties and payments
   - [ ] PDF renders correctly with agency branding
   - [ ] Download works in all browsers

2. **Reports**
   - [ ] Collection summary shows accurate totals
   - [ ] Delinquency report lists all overdue accounts
   - [ ] Payment trends chart displays correctly
   - [ ] Export to Excel/PDF works

---

## Related Documents

- [GAP_ANALYSIS_ACTUAL_VS_PROPOSAL.md](./GAP_ANALYSIS_ACTUAL_VS_PROPOSAL.md)
- [IMPLEMENTATION_PLAN.md](./IMPLEMENTATION_PLAN.md)
- [Documents Module](../../../modules/documents/README.md)

---

*Created: 2026-01-19*
