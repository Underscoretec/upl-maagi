# Sprint 3: Owner Management & Financial Workflows

**Implementation Date:** October 20, 2025
**Status:** 🚀 In Progress
**Sprint Duration:** 2 weeks (Weeks 5-6)
**Developer:** Claude Code

---

## Overview

Sprint 3 implements the comprehensive Owner Management Dashboard and critical Financial Workflows including bi-monthly payment scheduling (11th & 20th of each month), automated statement of account generation, and transfer order management. This sprint addresses one of the core operational needs for agency real estate management.

## Objectives

### Frontend Implementation
- [ ] Create OwnerListTable component with advanced filtering
- [ ] Create OwnerFinancialSummary card component
- [ ] Create OwnerPaymentSchedule calendar view
- [ ] Create PaymentWaveCalendar component
- [ ] Create StatementGenerator component
- [ ] Create TransferOrderCreator component
- [ ] Create TransferOrderApproval component
- [ ] Create OwnerBulkActions toolbar
- [ ] Add internationalization (English/French)
- [ ] Integrate with existing Owner Selector

### Backend Implementation
- [ ] Implement PaymentSchedulingService (cron jobs for 11th & 20th)
- [ ] Implement StatementGenerationService (PDF generation)
- [ ] Implement TransferOrderService (bank file format generation)
- [ ] Create HTTP handlers for payment waves
- [ ] Create HTTP handlers for statement generation
- [ ] Create HTTP handlers for transfer orders
- [ ] Add bulk operations endpoints for owners

### Integration & Testing
- [ ] End-to-end testing of payment workflow
- [ ] Automated statement generation testing
- [ ] Transfer order approval workflow testing
- [ ] Bulk operations testing

---

## Business Requirements

### Bi-Monthly Payment Scheduling

According to MAAGI PRD v2 specifications:

**Payment Wave 1: 11th of Each Month**
- Process payments for owners in first wave
- Generate statements of account
- Create transfer orders
- Require director approval
- Process bank transfers
- Notify owners

**Payment Wave 2: 20th of Each Month**
- Process payments for owners in second wave
- Same workflow as Wave 1

**Payment Calculation Formula:**
```
Net Payment = (Total Rent Collected - Total Expenses - Commission) + Previous Balance
```

Where:
- **Rent Collected**: Sum of all rent payments for owner's properties
- **Expenses**: Maintenance costs, property taxes, legal fees, services
- **Commission**: Agency commission (percentage or fixed amount)
- **Previous Balance**: Carried forward from previous month

---

## Component Architecture

### Frontend Components Structure

```
src/features/owners/
├── components/
│   ├── OwnerListTable.vue              // Main owner list with sorting, filtering
│   ├── OwnerFilters.vue                // Advanced multi-field search
│   ├── OwnerFinancialSummary.vue       // Owner financial overview card
│   ├── OwnerPaymentSchedule.vue        // Calendar view of payment schedule
│   ├── OwnerBulkActions.vue            // Bulk operations toolbar
│   ├── payment/
│   │   ├── PaymentWaveCalendar.vue     // Visual calendar for 11th/20th waves
│   │   ├── PaymentWaveManager.vue      // Manage payment wave settings
│   │   ├── PaymentWaveProcessor.vue    // Process payment wave
│   │   └── PaymentWaveHistory.vue      // Historical payment waves
│   ├── statements/
│   │   ├── StatementGenerator.vue      // Generate statement of account
│   │   ├── StatementViewer.vue         // View/download statements
│   │   ├── StatementList.vue           // List all statements
│   │   └── StatementTemplate.vue       // Statement template preview
│   └── transfers/
│       ├── TransferOrderCreator.vue    // Create transfer order
│       ├── TransferOrderApproval.vue   // Approve transfer order
│       ├── TransferOrderList.vue       // List all transfer orders
│       └── BankReconciliation.vue      // Reconcile bank transfers
├── views/
│   ├── OwnerManagementView.vue         // Main owner management view
│   ├── OwnerFinancialView.vue          // Owner financial dashboard
│   └── PaymentScheduleView.vue         // Payment scheduling dashboard
└── stores/
    ├── ownerFinancialStore.ts          // Owner financial state
    └── paymentWaveStore.ts             // Payment wave state
```

### Backend Services Structure

```go
internal/modules/financial/
├── domain/
│   ├── payment_wave.go                 // Payment wave entity
│   ├── statement.go                    // Statement of account entity
│   ├── transfer_order.go               // Transfer order entity
│   └── repositories.go                 // Repository interfaces
├── application/
│   ├── services/
│   │   ├── payment_scheduling_service.go
│   │   ├── statement_generation_service.go
│   │   ├── transfer_order_service.go
│   │   └── bank_reconciliation_service.go
│   ├── commands/
│   │   ├── schedule_payment_wave.go
│   │   ├── process_payment_wave.go
│   │   ├── generate_statement.go
│   │   └── create_transfer_order.go
│   └── queries/
│       ├── get_payment_wave.go
│       ├── list_statements.go
│       └── get_transfer_orders.go
└── presentation/
    ├── handlers/
    │   ├── payment_wave_handler.go
    │   └── statement_handler.go
    └── routes/
        └── financial_routes.go
```

---

## Technical Implementation

### Phase 1: Owner List & Financial Summary (Days 1-2)

#### 1.1 OwnerListTable Component

**File:** `frontend/maagi-ui/src/features/owners/components/OwnerListTable.vue`

**Features:**
- Sortable columns: Name, Properties Count, Total Revenue, Payment Status, Commission Rate
- Advanced filtering by payment status, property count, owner type
- Pagination with configurable page size
- Multi-select for bulk operations
- Quick action buttons: View Details, Send Statement, Schedule Payment
- Visual indicators for payment status

**Props:**
```typescript
interface Props {
  loading?: boolean
  searchQuery?: string
}
```

**Columns:**
| Column | Sortable | Description |
|--------|----------|-------------|
| Name | ✅ | Owner full name |
| Type | ✅ | Individual/Corporate |
| Properties | ✅ | Number of properties owned |
| Revenue | ✅ | Monthly revenue collected |
| Payment Status | ✅ | Pending/Processing/Completed |
| Next Payment | ✅ | Next payment date (11th or 20th) |
| Actions | ❌ | Quick action buttons |

#### 1.2 OwnerFinancialSummary Component

**File:** `frontend/maagi-ui/src/features/owners/components/OwnerFinancialSummary.vue`

**Features:**
- Total Properties Count
- Monthly Rent Collected
- Total Expenses (maintenance, taxes, fees)
- Commission Amount
- Net Payment Amount
- Payment History Graph (last 6 months)
- Outstanding Balance
- Payment Wave Assignment (Wave 1: 11th or Wave 2: 20th)

**Props:**
```typescript
interface Props {
  ownerId: string
  period?: 'current' | 'last-month' | 'custom'
  dateRange?: { start: Date, end: Date }
}
```

#### 1.3 Backend: Owner Financial Summary Endpoint

**Endpoint:** `GET /api/v1/owners/:id/financial-summary`

**Response:**
```json
{
  "success": true,
  "data": {
    "owner_id": "uuid",
    "period": "2025-10",
    "properties_count": 5,
    "rent_collected": 2500000,
    "expenses": {
      "maintenance": 150000,
      "taxes": 75000,
      "legal_fees": 25000,
      "services": 50000,
      "total": 300000
    },
    "commission": {
      "type": "percentage",
      "rate": 12,
      "amount": 300000
    },
    "net_payment": 1900000,
    "outstanding_balance": 0,
    "payment_wave": 1,
    "next_payment_date": "2025-11-11",
    "payment_history": [
      {
        "date": "2025-10-11",
        "amount": 1850000,
        "status": "completed"
      }
    ]
  }
}
```

---

### Phase 2: Payment Wave Calendar & Scheduling (Days 3-5)

#### 2.1 PaymentWaveCalendar Component

**File:** `frontend/maagi-ui/src/features/owners/components/payment/PaymentWaveCalendar.vue`

**Features:**
- Visual calendar showing 11th and 20th of each month highlighted
- Color-coded indicators:
  - 🟢 Green: Completed payments
  - 🟡 Yellow: Processing
  - 🔴 Red: Pending/Issues
  - ⚪ Gray: Upcoming
- Click on date to see owners included in that wave
- Hover tooltip showing payment summary
- Month/year navigation
- Quick filters: All, Wave 1 Only, Wave 2 Only

**UI Design:**
```
┌─────────────────────────────────────────────────┐
│  Payment Schedule Calendar - October 2025       │
├─────────────────────────────────────────────────┤
│  Sun  Mon  Tue  Wed  Thu  Fri  Sat             │
│              1    2    3    4    5             │
│   6    7    8    9   10  [11]  12             │
│                        🟢  Wave 1               │
│                        12 owners                │
│                        XOF 25M                  │
│  13   14   15   16   17   18   19             │
│  [20]  21   22   23   24   25   26            │
│  🟡 Wave 2                                     │
│  8 owners                                       │
│  XOF 18M                                        │
│  27   28   29   30   31                        │
└─────────────────────────────────────────────────┘
```

#### 2.2 PaymentWaveProcessor Component

**File:** `frontend/maagi-ui/src/features/owners/components/payment/PaymentWaveProcessor.vue`

**Features:**
Multi-step wizard for processing payment wave:

**Step 1: Review Owners**
- List of owners included in this wave
- Show calculated amounts for each owner
- Ability to exclude specific owners (with reason)
- Total amount to be transferred

**Step 2: Generate Statements**
- Auto-generate statements for all owners
- Preview statements (PDF)
- Bulk download all statements
- Option to email statements to owners

**Step 3: Create Transfer Orders**
- Group owners by bank
- Generate bank transfer file (CSV/Excel)
- Show formatted transfer order for director signature
- Attach any required documents

**Step 4: Approval**
- Submit for director approval
- Track approval status
- Digital signature capture
- Approval notes/comments

**Step 5: Process Transfers**
- Mark as transferred
- Attach bank confirmation receipt
- Update owner payment status
- Send payment confirmation emails/WhatsApp

**Step 6: Completion**
- Summary of processed payments
- List of any failures/issues
- Export payment report
- Schedule next wave

#### 2.3 Backend: Payment Wave Processing Service

**File:** `internal/modules/financial/application/services/payment_scheduling_service.go`

```go
type PaymentSchedulingService struct {
    ownerRepo         domain.OwnerRepository
    propertyRepo      domain.PropertyRepository
    paymentRepo       domain.PaymentRepository
    expenseRepo       domain.ExpenseRepository
    statementService  *StatementGenerationService
    transferService   *TransferOrderService
    eventPublisher    domain.EventPublisher
}

// SchedulePaymentWave schedules a payment wave for a specific date
func (s *PaymentSchedulingService) SchedulePaymentWave(
    ctx context.Context,
    date time.Time,
    waveNumber int,
    tenantID domain.ID,
) (*domain.PaymentWave, error)

// ProcessPaymentWave processes all payments for a wave
func (s *PaymentSchedulingService) ProcessPaymentWave(
    ctx context.Context,
    waveID domain.ID,
    initiatedBy domain.ID,
) (*PaymentWaveResult, error)

// CalculateOwnerPayment calculates the net payment for an owner
func (s *PaymentSchedulingService) CalculateOwnerPayment(
    ctx context.Context,
    ownerID domain.ID,
    period domain.Period,
) (*OwnerPaymentCalculation, error)

type OwnerPaymentCalculation struct {
    OwnerID         domain.ID
    Period          domain.Period
    RentCollected   domain.Money
    Expenses        []ExpenseItem
    TotalExpenses   domain.Money
    Commission      CommissionCalculation
    NetPayment      domain.Money
    PreviousBalance domain.Money
}
```

**Endpoints Required:**
```go
POST   /api/v1/financial/payment-waves/schedule
POST   /api/v1/financial/payment-waves/:id/process
GET    /api/v1/financial/payment-waves/upcoming
GET    /api/v1/financial/payment-waves/:id
PUT    /api/v1/financial/payment-waves/:id/approve
POST   /api/v1/financial/payment-waves/:id/complete
```

---

### Phase 3: Statement of Account Generation (Days 6-8)

#### 3.1 StatementGenerator Component

**File:** `frontend/maagi-ui/src/features/owners/components/statements/StatementGenerator.vue`

**Features:**
- **Generation Options:**
  - Single owner or bulk (all owners)
  - Period selection: Current month, specific month, date range
  - Statement type: Consolidated (all properties) or Per-property
  - Language: English or French
  - Format: PDF only (with agency branding)

- **Preview:**
  - Live preview of statement before generation
  - Show all line items
  - Verify calculations

- **Delivery:**
  - Download immediately
  - Email to owner
  - WhatsApp notification with link
  - Schedule for auto-send (monthly on 1st)

- **History:**
  - View all generated statements
  - Re-send previous statements
  - Export statement data to Excel

#### 3.2 Statement Template Design

**Statement of Account Template:**

```
┌─────────────────────────────────────────────────────────────┐
│                    MAAGI Real Estate                        │
│              Statement of Account                           │
│                                                             │
│  Owner: M. Jean Dupont                                     │
│  Period: October 2025                                       │
│  Statement Date: November 1, 2025                          │
│  Reference: SOA-2025-10-001                                │
└─────────────────────────────────────────────────────────────┘

Properties Managed:
────────────────────────────────────────────────────────────
1. Apartment, Dakar Plateau
   Address: 15 Avenue Georges Pompidou
   Rented to: Mme Fatou Sall
   Monthly Rent: XOF 500,000

2. House, Almadies
   Address: Villa #23, Route de Ngor
   Rented to: M. Abdou Diop
   Monthly Rent: XOF 750,000

────────────────────────────────────────────────────────────

Revenue Collected:
────────────────────────────────────────────────────────────
Property 1 - Rent (October)              XOF    500,000
Property 2 - Rent (October)              XOF    750,000
                                         ───────────────
Total Revenue Collected                  XOF  1,250,000

Expenses:
────────────────────────────────────────────────────────────
Property 1 - Plumbing Repair             XOF     50,000
Property 2 - Garden Maintenance          XOF     30,000
Property Tax (Q4 2025)                   XOF     75,000
Legal Fees - Lease Registration          XOF     25,000
                                         ───────────────
Total Expenses                           XOF    180,000

Commission:
────────────────────────────────────────────────────────────
Management Commission (12%)              XOF    150,000

Previous Balance:
────────────────────────────────────────────────────────────
Balance Carried Forward                  XOF          0

Net Amount Payable:
────────────────────────────────────────────────────────────
Revenue Collected                        XOF  1,250,000
Less: Expenses                          (XOF    180,000)
Less: Commission                        (XOF    150,000)
Plus: Previous Balance                   XOF          0
                                         ═══════════════
Net Payment                              XOF    920,000

────────────────────────────────────────────────────────────
Payment Details:
Method: Bank Transfer
Payment Date: November 11, 2025
Bank Account: ******1234 (BICIS)
Reference: TRANSFER-2025-11-001

────────────────────────────────────────────────────────────
Notes:
Thank you for your continued trust in MAAGI Real Estate.

For questions, contact: finance@maagi.com | +221 33 xxx xxxx
────────────────────────────────────────────────────────────
```

#### 3.3 Backend: Statement Generation Service

**File:** `internal/modules/financial/application/services/statement_generation_service.go`

```go
type StatementGenerationService struct {
    ownerRepo       domain.OwnerRepository
    paymentRepo     domain.PaymentRepository
    expenseRepo     domain.ExpenseRepository
    pdfGenerator    PDFGenerator
    storageService  StorageService
    emailService    EmailService
}

// GenerateStatement generates a statement of account for an owner
func (s *StatementGenerationService) GenerateStatement(
    ctx context.Context,
    req GenerateStatementRequest,
) (*domain.Statement, error)

// GenerateBulkStatements generates statements for multiple owners
func (s *StatementGenerationService) GenerateBulkStatements(
    ctx context.Context,
    req BulkStatementRequest,
) (*BulkStatementResult, error)

type GenerateStatementRequest struct {
    OwnerID      domain.ID
    Period       domain.Period
    StatementType string // "consolidated" | "per-property"
    Language     string // "en" | "fr"
    DeliveryMethod string // "download" | "email" | "whatsapp"
}
```

**Endpoints:**
```go
POST   /api/v1/financial/statements/generate
POST   /api/v1/financial/statements/bulk
GET    /api/v1/financial/statements
GET    /api/v1/financial/statements/:id
GET    /api/v1/financial/statements/:id/download
POST   /api/v1/financial/statements/:id/send
```

---

### Phase 4: Transfer Order Management (Days 9-10)

#### 4.1 TransferOrderCreator Component

**File:** `frontend/maagi-ui/src/features/owners/components/transfers/TransferOrderCreator.vue`

**Features:**
- Auto-populate from payment wave
- Group owners by bank
- Show total amount per bank
- Generate transfer file (CSV format for bank import)
- Generate PDF transfer order for director signature
- Attach supporting documents
- Add notes/instructions

**Transfer Order Format:**
```
┌─────────────────────────────────────────────────────────────┐
│                    TRANSFER ORDER                           │
│                    MAAGI Real Estate                        │
│                                                             │
│  Date: November 11, 2025                                   │
│  Reference: TO-2025-11-001                                 │
│  Payment Wave: Wave 1 - November 11, 2025                  │
└─────────────────────────────────────────────────────────────┘

Beneficiaries:
────────────────────────────────────────────────────────────
No.  Name                Bank           Account      Amount
────────────────────────────────────────────────────────────
1.   M. Jean Dupont      BICIS         ****1234    920,000
2.   Mme Marie Diallo    CBAO          ****5678    1,250,000
3.   SCI DAKAR           Ecobank       ****9012    2,100,000
4.   M. Ousmane Fall     BICIS         ****3456    650,000

                                        Total:   XOF 4,920,000
────────────────────────────────────────────────────────────

Grouped by Bank:
────────────────────────────────────────────────────────────
BICIS                                   Total:   XOF 1,570,000
CBAO                                    Total:   XOF 1,250,000
Ecobank                                 Total:   XOF 2,100,000

────────────────────────────────────────────────────────────
Approval:

Director Signature: _____________________
Name: _______________
Date: _______________

────────────────────────────────────────────────────────────
```

#### 4.2 Backend: Transfer Order Service

**File:** `internal/modules/financial/application/services/transfer_order_service.go`

```go
type TransferOrderService struct {
    paymentWaveRepo     domain.PaymentWaveRepository
    ownerRepo           domain.OwnerRepository
    transferOrderRepo   domain.TransferOrderRepository
    pdfGenerator        PDFGenerator
    bankFileGenerator   BankFileGenerator
}

// CreateTransferOrder creates a transfer order from a payment wave
func (s *TransferOrderService) CreateTransferOrder(
    ctx context.Context,
    waveID domain.ID,
    createdBy domain.ID,
) (*domain.TransferOrder, error)

// ApproveTransferOrder approves a transfer order
func (s *TransferOrderService) ApproveTransferOrder(
    ctx context.Context,
    orderID domain.ID,
    approvedBy domain.ID,
    signature string,
) error

// CompleteTransferOrder marks a transfer order as completed
func (s *TransferOrderService) CompleteTransferOrder(
    ctx context.Context,
    orderID domain.ID,
    bankReceipt string,
) error

// GenerateBankFile generates a bank import file (CSV)
func (s *TransferOrderService) GenerateBankFile(
    ctx context.Context,
    orderID domain.ID,
    bankFormat string, // "BICIS" | "CBAO" | "Ecobank" | "generic"
) ([]byte, error)
```

**Endpoints:**
```go
POST   /api/v1/financial/transfer-orders
GET    /api/v1/financial/transfer-orders
GET    /api/v1/financial/transfer-orders/:id
PUT    /api/v1/financial/transfer-orders/:id/approve
POST   /api/v1/financial/transfer-orders/:id/complete
GET    /api/v1/financial/transfer-orders/:id/bank-file
```

---

### Phase 5: Owner Bulk Operations (Days 11-12)

#### 5.1 OwnerBulkActions Component

**File:** `frontend/maagi-ui/src/features/owners/components/OwnerBulkActions.vue`

**Features:**
Similar to PropertyBulkActions, appearing as sticky bottom toolbar when owners selected.

**Actions:**
1. **Bulk Generate Statements**
   - Select period
   - Choose delivery method
   - Generate for all selected owners

2. **Bulk Process Payments**
   - Add selected owners to payment wave
   - Schedule payment date
   - Process immediately or schedule

3. **Bulk Commission Update**
   - Update commission rate for multiple owners
   - Apply percentage or fixed amount
   - Effective date selection

4. **Bulk Document Request**
   - Request specific documents from owners
   - Set deadline
   - Send email/WhatsApp notification

5. **Bulk Communication**
   - Send message to all selected owners
   - Use template or custom message
   - Email, SMS, or WhatsApp

6. **Bulk Export**
   - Export owner data to Excel/CSV
   - Include financial summary
   - Include property portfolio

**Endpoints:**
```go
POST   /api/v1/owners/bulk/statements
POST   /api/v1/owners/bulk/payments
POST   /api/v1/owners/bulk/commission-update
POST   /api/v1/owners/bulk/document-request
POST   /api/v1/owners/bulk/communication
POST   /api/v1/owners/bulk/export
```

---

## Internationalization

### English Translations

**File:** `frontend/maagi-ui/src/locales/enhanced/en/owner.json`

```json
{
  "financial": {
    "title": "Financial Management",
    "summary": "Financial Summary",
    "paymentWave": "Payment Wave",
    "nextPayment": "Next Payment",
    "rentCollected": "Rent Collected",
    "expenses": "Expenses",
    "commission": "Commission",
    "netPayment": "Net Payment",
    "outstandingBalance": "Outstanding Balance",
    "paymentHistory": "Payment History",
    "statementOfAccount": "Statement of Account",
    "transferOrder": "Transfer Order",
    "wave1": "Wave 1 (11th)",
    "wave2": "Wave 2 (20th)",
    "schedule": "Schedule",
    "process": "Process",
    "approve": "Approve",
    "complete": "Complete",
    "generateStatement": "Generate Statement",
    "sendStatement": "Send Statement",
    "viewStatement": "View Statement",
    "downloadStatement": "Download Statement"
  },
  "bulk": {
    "selected": "{count} selected",
    "clearSelection": "Clear selection",
    "generateStatements": "Generate Statements",
    "processPayments": "Process Payments",
    "updateCommission": "Update Commission",
    "requestDocuments": "Request Documents",
    "sendMessage": "Send Message",
    "export": "Export"
  }
}
```

### French Translations

**File:** `frontend/maagi-ui/src/locales/enhanced/fr/owner.json`

All keys translated to French with proper business terminology.

---

## Testing Plan

### Unit Tests
- [ ] Payment calculation logic
- [ ] Statement generation
- [ ] Transfer order creation
- [ ] Commission calculation

### Integration Tests
- [ ] Payment wave processing end-to-end
- [ ] Statement generation with PDF output
- [ ] Transfer order approval workflow
- [ ] Bulk operations for 50+ owners

### User Acceptance Tests
- [ ] Process full payment cycle (11th wave)
- [ ] Generate and send statements to owners
- [ ] Create and approve transfer orders
- [ ] Verify bank file format compatibility

---

## Success Metrics

- ✅ Automated statement generation on 1st of month for all owners
- ✅ Payment wave processing completes in under 30 minutes
- ✅ 100% accuracy in statement calculations
- ✅ Zero missed payment dates
- ✅ Owner satisfaction: 90%+ approve of financial transparency
- ✅ Time savings: 50% reduction in manual statement preparation

---

## Status

**Current Status:** 📋 Planning Complete - Ready to Start Implementation

**Next Action:** Begin Phase 1 - Owner List & Financial Summary Components

---

*Document Version: 1.0*
*Last Updated: October 20, 2025*
*Estimated Completion: November 3, 2025 (2 weeks)*
