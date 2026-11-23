# Contextual Document Generation — UX & Architecture Proposal

How agents generate receipts, invoices, and owner statements from entity context, with automation for recurring documents.

---

## Problem Statement

Today, generating a document requires the caller to **manually assemble the full JSON payload** — renter details, property info, lease terms, financial amounts, etc. — and send it to `POST /api/v1/documents/generate`. This is fine for API integrations but creates friction for agency agents who:

1. Are already viewing a renter's profile and want to generate a receipt **in context**
2. Need to produce monthly invoices for all active leases — one by one
3. Must generate owner statements at month-end across all owners

The infrastructure for solving this already exists in the codebase:

- **`DataAssembler` interface** + `AssemblerRegistry` — pluggable entity-to-template-data converters
- **`entity_ref` parameter** in the generate API — triggers smart data assembly
- **`DocumentScheduleActionHandler`** — NATS-based scheduler for batch generation
- **Domain events** — `invoice.created`, `payment.completed`, etc.
- **gRPC services** — 18 proto definitions, 7 active services, bridge pattern with feature-flag routing

What's missing: **assemblers for rental documents**, **frontend integration points**, and **automation triggers**.

> **Terminology note:** This document uses "renter" to refer to the person renting a property. "Tenant" (or `TenantID`) refers exclusively to the multi-tenant organization context (the agency).

---

## Table of Contents

1. [Proposal A — Smart Assemblers (Backend-Driven)](#proposal-a--smart-assemblers-backend-driven)
2. [Proposal B — Frontend-Orchestrated Generation](#proposal-b--frontend-orchestrated-generation)
3. [Proposal C — Hybrid Event-Driven + On-Demand (Recommended)](#proposal-c--hybrid-event-driven--on-demand-recommended)
4. [Comparison Matrix](#comparison-matrix)
5. [Data Flow Diagrams](#data-flow-diagrams)
6. [Shared Components](#shared-components)
7. [Framework Extensibility](#framework-extensibility)
8. [Cross-Module Communication: gRPC vs Direct Injection](#cross-module-communication-grpc-vs-direct-injection)
9. [Recommendation](#recommendation)

---

## Proposal A — Smart Assemblers (Backend-Driven)

### Concept

The backend does all the heavy lifting. New `DataAssembler` implementations fetch entity data from domain repositories and transform it into the exact template variables each document type needs. The frontend simply sends `entity_ref` and `document_type` — no data payload required.

### Architecture

```
Frontend (1 click)                    Backend (smart assembly)
┌─────────────────┐                  ┌──────────────────────────┐
│ Renter Detail    │   POST /generate│ AssemblerRegistry        │
│ [Generate Receipt│ ──────────────> │  ├─ LeaseReceiptAssembler│
│  for Oct 2025]   │  entity_ref:    │  ├─ RentalInvoiceAssembler│
│                  │  "lease:uuid"   │  └─ OwnerStatementAssembler│
└─────────────────┘  doc_type:       └──────────┬───────────────┘
                     "receipt"                   │
                                      ┌──────────▼───────────────┐
                                      │ Cross-Module Queries     │
                                      │  LeaseRepo.FindByID()    │
                                      │  RenterRepo.GetByID()    │
                                      │  PropertyRepo.GetByID()  │
                                      │  OwnerRepo.GetByID()     │
                                      │  PaymentRepo.GetByLease()│
                                      └──────────────────────────┘
```

### New Backend Components

#### 1. LeaseReceiptAssembler

Generates rent receipt data from a lease + payment context.

```
entity_ref: "lease_payment:{rent_payment_id}"
   or
entity_ref: "lease:{lease_id}" + data.paymentMonth: "2025-10"
```

**Data flow:**
```
RentPayment → Lease → Renter (name, code, phone)
                    → Property (location, description)
                    → Payment details (amount, method, date)
                    → Build receipt template variables
```

**Assembled output:** `receiptNumber`, `receiptDate`, `renterName`, `propertyLocation`, `lineItems[]`, `totalAmount`, `paymentMethod`, etc.

#### 2. RentalInvoiceAssembler

Generates avis d'echeance from a lease context.

```
entity_ref: "lease:{lease_id}" + data.billingMonth: "2025-10"
```

**Data flow:**
```
Lease → Renter (name, code, phone)
      → Property (type, location, owner code, start date, duration)
      → RentPayments (find overdue → arrears calculation)
      → Build invoice template variables with line items
```

**Assembled output:** `invoiceNumber`, `renter.*`, `property.*`, `items[]` (current month + arrears), `total`, `penaltyRate`, etc.

#### 3. OwnerStatementAssembler

Generates monthly owner statement from owner + period context.

```
entity_ref: "owner:{owner_id}" + data.period: "2025-10"
```

**Data flow:**
```
Owner → Properties (via OwnerRepo.GetPropertyOwnerships)
      → For each property:
          → Leases (active in period)
          → RentPayments (collected in period)
          → Calculate: rent due, recovered, commission, unpaid
      → Expenses (via FinancialRepo.GetExpensesByPeriod)
      → Previous balance (via FinancialRepo.GetOwnerBalance)
      → Build statement template variables
```

**Assembled output:** `owner.*`, `sites[]` with `renters[]`, `recap[]`, `expenses[]`, `balanceToRemit`, `remittance`, etc.

### Frontend Changes

Minimal — add contextual action buttons that call the generate API with `entity_ref`:

**Renter Detail View** — new action menu:
```
[Generate Receipt ▾]
  → Current month receipt
  → Specific month receipt (date picker)
  → Monthly invoice (Avis d'Echeance)
```

**Owner Detail View** — new action in Statements tab:
```
[Generate Statement ▾]
  → Current month statement
  → Specific month statement (date picker)
  → Batch: All owners (triggers scheduler)
```

**Property Detail View** — new action in Renters/Leases tab:
```
[Generate Document ▾]
  → Receipt for selected renter
  → Invoice for selected renter
```

### API Calls (Frontend → Backend)

```json
// Receipt from renter context (agent clicks "Generate Receipt" on renter page)
POST /api/v1/documents/generate
{
  "document_type": "receipt",
  "entity_ref": "lease:9f8e7d6c-...",
  "language": "fr",
  "data": { "billingMonth": "2025-10" }
}

// Invoice from renter context
POST /api/v1/documents/generate
{
  "document_type": "invoice",
  "entity_ref": "lease:9f8e7d6c-...",
  "language": "fr",
  "data": { "billingMonth": "2025-10" }
}

// Owner statement
POST /api/v1/documents/generate
{
  "document_type": "statement",
  "entity_ref": "owner:a1b2c3d4-...",
  "language": "fr",
  "data": { "period": "2025-10" }
}
```

**Response includes `download_url`** — frontend shows download button immediately.

### Pros

- **Simplest frontend** — one API call with entity ref, no data assembly
- **Single source of truth** — backend always uses live DB data, no stale frontend state
- **Reusable** — assemblers serve API clients, scheduler, and event handlers equally
- **Testable** — assemblers are pure functions (entity → template data) with unit tests
- **Consistent** — same data mapping logic regardless of trigger (manual, scheduled, event)

### Cons

- **Heavier backend work** — 3 new assemblers with cross-module queries
- **Cross-module coupling** — document module needs access to rental, property, owner, financial services
- **Latency** — each generation requires multiple DB queries (mitigated by query optimization)
- **Less flexible** — frontend can't easily preview/tweak data before generation

### Effort Estimate

| Component | Effort |
|-----------|--------|
| LeaseReceiptAssembler | Medium (2-3 days) |
| RentalInvoiceAssembler | Medium-High (3-4 days) — arrears calculation |
| OwnerStatementAssembler | High (4-5 days) — multi-property aggregation |
| Frontend action buttons + modal | Low (1-2 days) |
| Integration tests | Medium (2-3 days) |
| **Total** | **~12-17 days** |

---

## Proposal B — Frontend-Orchestrated Generation

### Concept

The frontend is the orchestrator. It fetches data from existing REST APIs (renter, lease, property, payments), assembles the template `data` payload in TypeScript, and sends the complete payload to `POST /api/v1/documents/generate`. No new backend assemblers needed.

### Architecture

```
Frontend (orchestrator)
┌────────────────────────────────────────────────────┐
│ DocumentGenerationService.ts                       │
│                                                    │
│  1. GET /api/v1/renters/:id       → renter data    │
│  2. GET /api/v1/leases/:id        → lease data     │
│  3. GET /api/v1/properties/:id    → property data   │
│  4. GET /api/v1/payments?lease=:id → payment data   │
│  5. assembleReceiptPayload()      → template vars   │
│  6. POST /api/v1/documents/generate (full payload)  │
│                                                    │
│  Preview before generate? ✓ (user can edit fields) │
└────────────────────────────────────────────────────┘
```

### New Frontend Components

#### 1. Document Generation Composable

```typescript
// composables/useDocumentGeneration.ts

export function useDocumentGeneration() {

  async function generateReceipt(leaseId: string, month: string) {
    // Fetch all needed data in parallel
    const [lease, renter, property, payments] = await Promise.all([
      leaseApi.getLease(leaseId),
      renterApi.getRenter(lease.renter_id),
      propertyApi.getProperty(lease.property_id),
      paymentApi.getPaymentsByLease(leaseId, { month })
    ])

    // Assemble template payload
    const payload = assembleReceiptData(lease, renter, property, payments, month)

    // Generate
    return documentApi.generate({
      document_type: 'receipt',
      language: 'fr',
      title: `Quittance - ${month} - ${renter.display_name}`,
      data: payload
    })
  }

  async function generateInvoice(leaseId: string, month: string) { ... }
  async function generateOwnerStatement(ownerId: string, month: string) { ... }
}
```

#### 2. Data Assembly Functions

```typescript
// services/documentDataAssemblers.ts

export function assembleReceiptData(
  lease: Lease, renter: Renter, property: Property,
  payments: Payment[], month: string
): ReceiptTemplateData {
  return {
    receiptNumber: generateReceiptNumber(lease, month),
    receiptDate: formatDate(new Date()),
    tenantName: renter.display_name,   // template variable name kept for compatibility
    propertyLocation: property.address.full,
    propertyDescription: `${property.property_type} ${property.characteristics?.bedrooms} pieces`,
    billingPeriod: formatMonth(month),
    monthlyRent: formatAmount(lease.monthly_rent),
    currency: lease.monthly_rent.currency,
    lineItems: payments.map(p => ({
      period: `Loyer ${formatMonth(p.period)}`,
      amount: `${formatAmount(p.amount_paid)} ${p.currency}`
    })),
    totalAmount: `${formatAmount(sumPayments(payments))} ${lease.monthly_rent.currency}`,
    totalAmountWords: amountToWords(sumPayments(payments), lease.monthly_rent.currency),
    paymentMethod: payments[0]?.payment_method ?? 'N/A',
    remainingBalance: calculateRemaining(lease, payments),
    agentName: getCurrentAgentName()
  }
}
```

#### 3. Generation Wizard Modal

A multi-step modal that lets agents preview and optionally adjust data before generating:

```
Step 1: Select document type + context
  → Receipt / Invoice / Statement
  → Auto-populated from current view context

Step 2: Review assembled data (editable form)
  → Shows all template fields pre-filled
  → Agent can adjust amounts, dates, notes
  → Live HTML preview panel (optional)

Step 3: Confirm & Generate
  → Calls POST /generate with assembled data
  → Shows download link on success
```

### Frontend Changes

**Renter Detail View:**
- Add `DocumentGenerationPanel` component in the detail sidebar/actions area
- Panel shows available document types based on renter's active leases
- Click → opens generation wizard pre-filled with renter + lease context

**Owner Detail View:**
- Add "Generate Statement" button in the Statements tab
- Opens wizard pre-filled with owner context
- Month picker for statement period

**Property Detail View:**
- In the Leases tab, each lease row gets a document generation dropdown
- Generate receipt or invoice for the selected lease

### Automation (Owner Statements)

For batch/scheduled generation, a lightweight **backend batch endpoint** is still needed since the frontend can't drive automation:

```
POST /api/v1/documents/generate-batch
{
  "document_type": "statement",
  "entity_type": "owner",
  "period": "2025-10",
  "owner_ids": ["uuid1", "uuid2"]   // or omit for all owners
}
```

This endpoint internally uses assembler logic (meaning some backend assembler work is still needed for batch/scheduled generation — partially defeating the purpose of a frontend-only approach).

### Pros

- **No new backend assemblers** for on-demand generation — reuses existing APIs
- **User control** — agents can preview and adjust data before generating
- **Faster iteration** — frontend changes don't require backend deployments
- **Offline preview** — HTML preview possible before committing to PDF
- **Familiar pattern** — frontend already fetches entity data for display

### Cons

- **Multiple API calls** — 3-5 REST calls to gather data before generation (latency, error handling)
- **Duplicated logic** — data assembly in TypeScript mirrors what backend assemblers would do
- **Data consistency** — risk of stale data if user has entity detail view open for a while
- **No automation** — scheduled/event-driven generation still needs backend assemblers
- **Fragile** — if backend API response shapes change, frontend assemblers break
- **Amount calculations** — financial calculations (arrears, commissions, prorating) are tricky to replicate correctly in the frontend
- **Number formatting** — `amountToWords()` in French is non-trivial

### Effort Estimate

| Component | Effort |
|-----------|--------|
| Document generation composable | Medium (2-3 days) |
| Data assembly functions (3 types) | Medium-High (3-4 days) |
| Generation wizard modal | Medium (2-3 days) |
| Action buttons in views | Low (1 day) |
| Batch endpoint (backend) for automation | Medium (2-3 days) |
| Unit tests (assemblers + composable) | Medium (2 days) |
| **Total** | **~12-16 days** |

---

## Proposal C — Hybrid Event-Driven + On-Demand (Recommended)

### Concept

Combines the best of A and B: backend assemblers for data integrity and automation, plus frontend context menus for one-click generation. Adds event-driven triggers so documents are generated automatically when business events occur. Uses the existing `AssemblerRegistry` pattern as the shared foundation for all three trigger paths.

### Architecture

```
                    ┌─────────────────────────────────┐
                    │        Three Trigger Paths       │
                    └─────────────────────────────────┘

  ① On-Demand                ② Event-Driven              ③ Scheduled
  (Agent clicks)             (Automatic)                  (Cron / Monthly)
  ┌──────────────┐           ┌───────────────┐           ┌──────────────┐
  │ Frontend     │           │ NATS Events   │           │ Scheduler    │
  │ Action Menu  │           │               │           │ (Cron)       │
  │              │           │ payment.      │           │              │
  │ "Generate    │           │  recorded ────┤           │ 1st of month │
  │  Receipt"    │           │               │           │ → all owners │
  └──────┬───────┘           │ lease.        │           └──────┬───────┘
         │                   │  activated ───┤                  │
         │                   │               │                  │
         │                   │ month.end ────┤                  │
         ▼                   └───────┬───────┘                  ▼
  ┌──────────────────────────────────▼──────────────────────────────────┐
  │                    Backend Assemblers (shared)                      │
  │  ┌─────────────────┐  ┌──────────────────┐  ┌───────────────────┐ │
  │  │ LeaseReceipt    │  │ RentalInvoice    │  │ OwnerStatement    │ │
  │  │ Assembler       │  │ Assembler        │  │ Assembler         │ │
  │  └────────┬────────┘  └────────┬─────────┘  └────────┬──────────┘ │
  │           └────────────────────┼──────────────────────┘            │
  │                                ▼                                    │
  │                   DocumentGenerationService                        │
  │                   → Render HTML → PDF → S3 → Event                 │
  └────────────────────────────────────────────────────────────────────┘
         │
         ▼
  ┌──────────────┐
  │ document.    │──→ Notification to agent / owner
  │  generated   │──→ Link in entity's document list
  └──────────────┘──→ Auto-email if configured
```

### Trigger Path ①: On-Demand (Agent-Initiated)

#### Renter Context — Receipt & Invoice Generation

When an agent is viewing a renter's detail page, they see all active leases. From this context they can generate a receipt (after recording a payment) or an invoice (avis d'echeance) for an upcoming period.

**Renter Detail View** — contextual document menu:
```
┌─────────────────────────────────────────────┐
│ DIABATE Fousseni                    Active   │
│ Renter Code: RT-00042                        │
│ Lease: LSE-20240101-a1b2 (Riviera Palmera.) │
│                                              │
│ [Edit] [Documents ▾]                         │
│         ├─ Quittance de Loyer (Receipt)      │
│         ├─ Avis d'Echeance (Invoice)         │
│         └─ Historique des documents          │
└─────────────────────────────────────────────┘
```

Clicking "Quittance de Loyer" opens a lightweight confirmation modal:

```
┌─ Generate Receipt ──────────────────────────┐
│                                              │
│  Renter:    DIABATE Fousseni                 │
│  Property:  Riviera Palmeraie, Cocody        │
│  Lease:     LSE-20240101-a1b2               │
│                                              │
│  Month:     [Octobre 2025     ▾]             │
│  Template:  [Quittance (Cachet) ▾]           │
│  Language:  [Francais          ▾]            │
│                                              │
│           [Cancel]  [Generate PDF]           │
└─────────────────────────────────────────────┘
```

**API Call:**
```json
POST /api/v1/documents/generate
{
  "document_type": "receipt",
  "entity_ref": "lease:9f8e7d6c-...",
  "language": "fr",
  "data": { "billingMonth": "2025-10" }
}
```

The backend `LeaseReceiptAssembler`:
1. Resolves `lease:9f8e7d6c` → fetches Lease, Renter, Property, and RentPayments for the specified month
2. Builds the full template data map (receipt number, renter name, amounts, line items, etc.)
3. Passes to `DocumentGenerationService` → Handlebars → PDF → S3
4. Returns `download_url` to the frontend

**Multiple leases:** If a renter has more than one active lease, the modal shows a lease picker. If only one lease exists, it is auto-selected.

#### Owner Context — Statement Generation

**Owner Detail View** — Statements tab:
```
┌─ Owner Statements ──────────────────────────┐
│                                              │
│  [Generate Statement ▾]                      │
│   ├─ Current month (Fevrier 2026)            │
│   ├─ Select month...                         │
│   └─ Batch: All owners this month            │
│                                              │
│  ┌──────────────────────────────────────┐    │
│  │ Statement   Period      Status  DL   │    │
│  │ STM-001    Oct 2025    Sent    [⬇]  │    │
│  │ STM-002    Nov 2025    Sent    [⬇]  │    │
│  │ STM-003    Dec 2025    Generated [⬇]│    │
│  └──────────────────────────────────────┘    │
└─────────────────────────────────────────────┘
```

**API Call:**
```json
POST /api/v1/documents/generate
{
  "document_type": "statement",
  "entity_ref": "owner:a1b2c3d4-...",
  "language": "fr",
  "data": { "period": "2025-10" }
}
```

The backend `OwnerStatementAssembler`:
1. Fetches owner details, all owned properties, active leases per property
2. For each lease: queries rent payments for the period, calculates arrears, commissions
3. Queries expenses, previous balance, latest payout
4. Builds the complete statement data map (sites[], recap[], expenses[], summary)

#### Property Context — Per-Lease Document Generation

**Property Detail View** — in the Leases or Renters tab:
```
┌─ Active Leases ─────────────────────────────────────────┐
│ Lease           Renter              Rent      Actions    │
│ LSE-001-a1b2   DIABATE Fousseni    150,000   [Docs ▾]  │
│                                                ├─ Receipt│
│                                                └─ Invoice│
│ LSE-002-c3d4   KOUAME Marie        200,000   [Docs ▾]  │
└─────────────────────────────────────────────────────────┘
```

Each "Docs" dropdown generates for that specific lease, so the `entity_ref` is immediately available.

### Trigger Path ②: Event-Driven (Automatic)

Wire NATS event handlers to auto-generate documents when business events occur. Each handler checks the agency's automation settings before proceeding.

| Event | Trigger | Document Generated |
|-------|---------|-------------------|
| `rent_payment.recorded` | Agent records a rent payment | Rent Receipt (auto-emailed to renter if configured) |
| `lease.activated` | New lease goes active | Welcome letter + first invoice |
| `rent_payment.overdue` | Payment passes due date | Late payment notice |

#### Implementation — Event Handlers

```go
// internal/modules/documents/infrastructure/events/rental_event_handlers.go

type RentPaymentRecordedHandler struct {
    generationService  *services.DocumentGenerationService
    automationSettings *services.AutomationSettingsService
}

func (h *RentPaymentRecordedHandler) Handle(ctx context.Context, event RentPaymentRecordedEvent) error {
    // Check if auto-generation is enabled for this agency
    settings, err := h.automationSettings.GetSettings(ctx, event.OrganizationID)
    if err != nil || !settings.AutoReceiptOnPayment {
        return nil // Auto-generation disabled — skip silently
    }

    // Auto-generate receipt
    result, err := h.generationService.GenerateDocument(ctx, GenerateDocumentRequest{
        DocumentType: "receipt",
        EntityRef:    fmt.Sprintf("lease_payment:%s", event.PaymentID),
        Language:     settings.DefaultDocumentLanguage,
        Title:        fmt.Sprintf("Quittance - %s - %s", event.Period, event.RenterName),
    })
    if err != nil {
        return fmt.Errorf("auto-generate receipt: %w", err)
    }

    // Optionally send to renter via email
    if settings.AutoSendReceiptToRenter && event.RenterEmail != "" {
        return h.generationService.SendDocument(ctx, result.DocumentID, event.RenterEmail)
    }
    return nil
}
```

```go
type LeaseActivatedHandler struct {
    generationService  *services.DocumentGenerationService
    automationSettings *services.AutomationSettingsService
}

func (h *LeaseActivatedHandler) Handle(ctx context.Context, event LeaseActivatedEvent) error {
    settings, err := h.automationSettings.GetSettings(ctx, event.OrganizationID)
    if err != nil || !settings.AutoInvoiceOnLeaseActivation {
        return nil
    }

    // Generate first month's invoice
    _, err = h.generationService.GenerateDocument(ctx, GenerateDocumentRequest{
        DocumentType: "invoice",
        EntityRef:    fmt.Sprintf("lease:%s", event.LeaseID),
        Language:     settings.DefaultDocumentLanguage,
        Title:        fmt.Sprintf("Avis d'Echeance - %s - %s", event.FirstMonth, event.RenterName),
        Data:         map[string]interface{}{"billingMonth": event.FirstMonth},
    })
    return err
}
```

```go
type OverduePaymentHandler struct {
    generationService  *services.DocumentGenerationService
    automationSettings *services.AutomationSettingsService
}

func (h *OverduePaymentHandler) Handle(ctx context.Context, event RentPaymentOverdueEvent) error {
    settings, err := h.automationSettings.GetSettings(ctx, event.OrganizationID)
    if err != nil || !settings.AutoOverdueNotice {
        return nil
    }

    // Check delay threshold
    if event.DaysOverdue < settings.OverdueNoticeDelayDays {
        return nil // Not yet past the configured delay
    }

    _, err = h.generationService.GenerateDocument(ctx, GenerateDocumentRequest{
        DocumentType: "notice",
        EntityRef:    fmt.Sprintf("lease:%s", event.LeaseID),
        Language:     settings.DefaultDocumentLanguage,
        Title:        fmt.Sprintf("Relance Impaye - %s - %s", event.Period, event.RenterName),
        Data:         map[string]interface{}{"billingMonth": event.Period, "daysOverdue": event.DaysOverdue},
    })
    return err
}
```

#### Configurable Automation — Per-Agency Settings

Each agency controls which events trigger documents:

```json
// Agency document automation settings (stored in DB per organization)
{
  "auto_generate_receipt_on_payment": true,
  "auto_send_receipt_to_renter": true,
  "auto_generate_invoice_on_lease_activation": false,
  "auto_generate_overdue_notice": true,
  "overdue_notice_delay_days": 5,
  "monthly_owner_statements": true,
  "auto_send_statement_to_owner": true,
  "default_document_language": "fr"
}
```

**Safety:** All automation starts **disabled by default**. Agencies explicitly enable each trigger via the configuration UI. This prevents unexpected document generation during rollout.

### Trigger Path ③: Scheduled (Batch Automation)

Use the existing `DocumentScheduleActionHandler` + NATS scheduler for month-end batch jobs.

#### Monthly Owner Statements (runs on 1st of each month)

```json
// Schedule configuration
{
  "name": "monthly-owner-statements",
  "cron": "0 6 1 * *",
  "action": "document.generate_batch",
  "config": {
    "document_type": "statement",
    "entity_type": "owner",
    "scope": "all_active",
    "language": "fr",
    "auto_send": true
  }
}
```

**Processing flow:**
```
Scheduler fires (1st of month, 06:00)
  → DocumentScheduleActionHandler.Handle()
  → Query all active owners for this organization
  → For each owner:
      → OwnerStatementAssembler.AssembleData(ownerID, previousMonth)
      → DocumentGenerationService.GenerateDocument()
      → If auto_send: mark as sent, email to owner
  → Log batch results: { total: 42, success: 40, failed: 2, skipped: 0 }
  → Publish batch.completed event (triggers admin notification)
```

#### Monthly Rental Invoices (runs on 25th of each month for next month)

```json
{
  "name": "monthly-rental-invoices",
  "cron": "0 8 25 * *",
  "action": "document.generate_batch",
  "config": {
    "document_type": "invoice",
    "entity_type": "lease",
    "scope": "all_active",
    "language": "fr"
  }
}
```

**Processing flow:**
```
Scheduler fires (25th of month, 08:00)
  → Query all active leases
  → For each lease:
      → RentalInvoiceAssembler.AssembleData(leaseID, nextMonth)
      → DocumentGenerationService.GenerateDocument()
  → Log batch results
```

#### Batch Generation API Endpoint

For ad-hoc batch generation from the frontend (e.g., "Generate statements for all owners for October"):

```
POST /api/v1/documents/generate-batch
{
  "document_type": "statement",
  "entity_type": "owner",
  "entity_ids": ["uuid1", "uuid2"],    // specific owners, or omit for all active
  "period": "2025-10",
  "language": "fr",
  "auto_send": false
}
```

**Response** (202 Accepted):
```json
{
  "status": "success",
  "data": {
    "batch_id": "batch-uuid",
    "total": 15,
    "queued": 15,
    "message": "Batch generation started. Documents will appear in each owner's statement list."
  }
}
```

The batch runs asynchronously via NATS. The frontend can poll `GET /api/v1/documents/batches/{batch_id}` for progress or receive a push notification on completion.

### New Backend Components — Detailed Design

#### 1. LeaseReceiptAssembler

**File:** `internal/modules/documents/application/services/assemblers/lease_receipt_assembler.go`

```go
type LeaseReceiptAssembler struct {
    leaseRepo   rental.LeaseRepository
    renterRepo  rental.RenterProfileRepository
    propertyRepo property.PropertyRepository
    paymentRepo  rental.RentPaymentRepository
    logger      domain.Logger
}

// Supports two entity ref formats:
// - "lease_payment:{paymentID}" → generate receipt for a specific payment
// - "lease:{leaseID}" + options["billingMonth"] → find payment for that month

func (a *LeaseReceiptAssembler) AssembleData(
    ctx context.Context,
    ref EntityRef,
    tenantID domain.ID,
    options map[string]interface{},
) (map[string]interface{}, error) {

    // 1. Resolve lease and payment
    var lease *rental.Lease
    var payment *rental.RentPayment
    // ... resolution logic based on ref type ...

    // 2. Fetch related entities
    renter, _ := a.renterRepo.GetByID(ctx, lease.RenterID, tenantID)
    prop, _ := a.propertyRepo.GetByID(ctx, lease.PropertyID, tenantID)

    // 3. Build template data
    return map[string]interface{}{
        "receiptNumber":      fmt.Sprintf("QT-%d-%05d", time.Now().Year(), sequence),
        "receiptDate":        time.Now().Format("02/01/2006"),
        "printedDate":        time.Now().Format("02 Jan 2006"),
        "tenantName":         renter.DisplayName(),       // template var kept for compat
        "propertyLocation":   prop.Address.Full(),
        "propertyDescription": fmt.Sprintf("%s %d piece(s)", prop.PropertyType, prop.Bedrooms),
        "billingPeriod":      formatMonth(billingMonth),
        "billingAmount":      formatXOF(lease.MonthlyRent.Amount),
        "monthlyRent":        formatXOF(lease.MonthlyRent.Amount),
        "currency":           lease.MonthlyRent.Currency,
        "lineItems":          buildLineItems(payment, lease),
        "totalAmount":        formatWithCurrency(payment.AmountPaid),
        "totalAmountWords":   amountToWordsFR(payment.AmountPaid.Amount, lease.MonthlyRent.Currency),
        "paymentMethod":      payment.PaymentMethod.LabelFR(),
        "remainingBalance":   formatXOF(payment.GetRemainingBalance()),
        "agentName":          "", // populated from user context
    }, nil
}

func (a *LeaseReceiptAssembler) SupportedEntityTypes() []string {
    return []string{"lease", "lease_payment"}
}

func (a *LeaseReceiptAssembler) SupportedDocumentTypes() []string {
    return []string{"receipt"}
}
```

#### 2. RentalInvoiceAssembler

**File:** `internal/modules/documents/application/services/assemblers/rental_invoice_assembler.go`

```go
type RentalInvoiceAssembler struct {
    leaseRepo    rental.LeaseRepository
    renterRepo   rental.RenterProfileRepository
    propertyRepo property.PropertyRepository
    ownerRepo    owner.OwnerRepository
    paymentRepo  rental.RentPaymentRepository
    logger       domain.Logger
}

func (a *RentalInvoiceAssembler) AssembleData(
    ctx context.Context,
    ref EntityRef,
    tenantID domain.ID,
    options map[string]interface{},
) (map[string]interface{}, error) {

    billingMonth := options["billingMonth"].(string) // "2025-10"

    // 1. Fetch lease + related
    lease, _ := a.leaseRepo.GetByID(ctx, ref.EntityID, tenantID)
    renter, _ := a.renterRepo.GetByID(ctx, lease.RenterID, tenantID)
    prop, _ := a.propertyRepo.GetByID(ctx, lease.PropertyID, tenantID)
    propOwner, _ := a.ownerRepo.GetByID(ctx, prop.OwnerID, tenantID)

    // 2. Calculate arrears (overdue payments before billingMonth)
    overduePayments, _ := a.paymentRepo.FindOverdueByLease(ctx, lease.ID, tenantID, billingMonth)
    arrears := calculateArrears(overduePayments)

    // 3. Build line items: arrears + current month
    items := []map[string]interface{}{}
    if arrears.TotalRent > 0 {
        items = append(items, map[string]interface{}{
            "label":     fmt.Sprintf("Impayes %s", arrears.PeriodLabel),
            "rent":      arrears.TotalRent,
            "charges":   arrears.TotalCharges,
            "penalties": arrears.TotalPenalties,
            "total":     arrears.Total,
        })
    }
    items = append(items, map[string]interface{}{
        "label":     fmt.Sprintf("Loyer %s", formatMonth(billingMonth)),
        "rent":      lease.MonthlyRent.Amount / 100,
        "charges":   lease.MonthlyCharges(),
        "penalties": 0,
        "total":     lease.MonthlyRent.Amount/100 + lease.MonthlyCharges(),
    })

    // 4. Build template data
    return map[string]interface{}{
        "invoiceNumber": generateInvoiceNumber(lease, billingMonth),
        "period":        formatMonth(billingMonth),
        "invoiceDate":   firstOfMonth(billingMonth).Format("2006-01-02"),
        "dueDate":       dueDateForMonth(billingMonth, lease.LeaseTerms).Format("2006-01-02"),
        "city":          prop.Address.City,
        "currency":      lease.MonthlyRent.Currency,
        "tenant": map[string]interface{}{       // template key kept for compat
            "code":  renter.RenterCode,
            "name":  renter.DisplayName(),
            "phone": renter.Phone,
        },
        "property": map[string]interface{}{
            "ownerCode":    propOwner.OwnerCode,
            "type":         prop.PropertyType,
            "location":     prop.Address.Full(),
            "contractCode": lease.LeaseNumber,
            "startDate":    lease.StartDate.Format("2006-01-02"),
            "duration":     leaseDurationLabel(lease),
            "monthlyRent":  lease.MonthlyRent.Amount / 100,
            "charges":      lease.MonthlyCharges(),
            "paymentMode":  "Avant consommation",
        },
        "items":          items,
        "totalRent":      sumField(items, "rent"),
        "totalCharges":   sumField(items, "charges"),
        "totalPenalties": sumField(items, "penalties"),
        "total":          sumField(items, "total"),
        "totalInWords":   amountToWordsFR(sumField(items, "total")*100, lease.MonthlyRent.Currency),
        "penaltyRate":    lease.LeaseTerms.LateFeePercentage,
        "penaltyAmount":  lease.CalculateLateFee().Amount / 100,
        "signatureTitle": "Service Comptabilite",
    }, nil
}
```

#### 3. OwnerStatementAssembler

**File:** `internal/modules/documents/application/services/assemblers/owner_statement_assembler.go`

```go
type OwnerStatementAssembler struct {
    ownerRepo       owner.OwnerRepository
    propertyRepo    property.PropertyRepository
    leaseRepo       rental.LeaseRepository
    renterRepo      rental.RenterProfileRepository
    paymentRepo     rental.RentPaymentRepository
    financialRepo   owner.FinancialRepository
    payoutRepo      owner.PayoutRepository
    logger          domain.Logger
}

func (a *OwnerStatementAssembler) AssembleData(
    ctx context.Context,
    ref EntityRef,
    tenantID domain.ID,
    options map[string]interface{},
) (map[string]interface{}, error) {

    period := options["period"].(string) // "2025-10"

    // 1. Owner details
    ownerEntity, _ := a.ownerRepo.GetByID(ctx, ref.EntityID, tenantID)

    // 2. Properties owned
    properties, _ := a.ownerRepo.GetPropertyOwnerships(ctx, ref.EntityID, tenantID)

    // 3. Build per-site data
    sites := []map[string]interface{}{}
    recapRows := []map[string]interface{}{}

    for _, prop := range properties {
        leases, _ := a.leaseRepo.FindByProperty(ctx, prop.ID, tenantID, "active")

        renterRows := []map[string]interface{}{}
        siteTotals := newSiteTotals()

        for i, lease := range leases {
            renter, _ := a.renterRepo.GetByID(ctx, lease.RenterID, tenantID)
            payments, _ := a.paymentRepo.FindByLeaseAndMonth(ctx, lease.ID, tenantID, period)

            row := buildRenterRow(i+1, renter, lease, payments, ownerEntity.DefaultCommissionValue)
            renterRows = append(renterRows, row)
            siteTotals.Accumulate(row)
        }

        site := buildSiteMap(prop.Title, renterRows, siteTotals)
        sites = append(sites, site)
        recapRows = append(recapRows, buildRecapRow(prop.Title, siteTotals))
    }

    // 4. Expenses
    expenses, _ := a.financialRepo.GetExpensesByPeriod(ctx, ref.EntityID, tenantID, period)

    // 5. Previous balance & payout
    prevBalance, _ := a.financialRepo.GetOwnerBalance(ctx, ref.EntityID, tenantID, previousMonth(period))
    latestPayout, _ := a.payoutRepo.GetLatestPayout(ctx, ref.EntityID, tenantID, period)

    // 6. Calculate general summary
    totalCollected := sumRecap(recapRows, "totalCollected")
    totalDeposits := sumRecap(recapRows, "deposit")
    totalExpenses := sumExpenses(expenses)
    totalCommission := sumSites(sites, "totalCommission")
    balanceToRemit := prevBalance + totalCollected + totalDeposits - totalExpenses - totalCommission

    // 7. Build complete template data
    return map[string]interface{}{
        "period":        formatMonth(period),
        "statementDate": lastOfMonth(period).Format("02/01/2006"),
        "city":          "Abidjan",
        "currency":      "XOF",
        "owner": map[string]interface{}{
            "name":          ownerEntity.DisplayName(),
            "code":          ownerEntity.OwnerCode,
            "phone":         ownerEntity.Phone,
            "email":         ownerEntity.Email,
            "propertyCount": len(properties),
        },
        "sites":                    sites,
        "recap":                    recapRows,
        "recapTotalMonthlyRents":   sumRecap(recapRows, "monthlyRents"),
        "recapTotalRecovered":      sumRecap(recapRows, "rentsRecovered"),
        "recapTotalDeposit":        totalDeposits,
        "recapTotalCollected":      totalCollected,
        "recapTotalUnpaid":         sumRecap(recapRows, "totalUnpaid"),
        "expenses":                 formatExpenses(expenses),
        "totalExpenses":            totalExpenses,
        "previousBalance":          prevBalance,
        "totalRentsCollected":      totalCollected,
        "totalDeposits":            totalDeposits,
        "totalCommission":          totalCommission,
        "balanceToRemit":           balanceToRemit,
        "remittance":               formatPayout(latestPayout),
    }, nil
}
```

#### 4. Batch Generation Endpoint

**File:** `internal/modules/documents/interfaces/http/batch_handler.go`

```go
type GenerateBatchRequest struct {
    DocumentType string      `json:"document_type" binding:"required"`
    EntityType   string      `json:"entity_type" binding:"required"`
    EntityIDs    []string    `json:"entity_ids"`      // specific IDs, or empty for all active
    Period       string      `json:"period"`           // "2025-10"
    Language     string      `json:"language"`
    AutoSend     bool        `json:"auto_send"`
}

// POST /api/v1/documents/generate-batch
func (h *BatchHandler) GenerateBatch(c *gin.Context) {
    // Validate request
    // Publish NATS message to document.generate_batch subject
    // Return 202 Accepted with batch_id
    // Batch processing happens asynchronously via DocumentScheduleActionHandler
}
```

#### 5. Automation Settings Domain Entity

**File:** `internal/modules/documents/domain/automation_settings.go`

```go
type DocumentAutomationSettings struct {
    OrganizationID               domain.ID  `json:"organization_id"`
    AutoReceiptOnPayment         bool       `json:"auto_generate_receipt_on_payment"`
    AutoSendReceiptToRenter      bool       `json:"auto_send_receipt_to_renter"`
    AutoInvoiceOnLeaseActivation bool       `json:"auto_generate_invoice_on_lease_activation"`
    AutoOverdueNotice            bool       `json:"auto_generate_overdue_notice"`
    OverdueNoticeDelayDays       int        `json:"overdue_notice_delay_days"`
    MonthlyOwnerStatements       bool       `json:"monthly_owner_statements"`
    AutoSendStatementToOwner     bool       `json:"auto_send_statement_to_owner"`
    DefaultDocumentLanguage      string     `json:"default_document_language"` // "fr" or "en"
}
```

**API:**
```
GET  /api/v1/documents/automation-settings
PUT  /api/v1/documents/automation-settings
```

#### 6. Bootstrap Wiring

**File:** `cmd/api/bootstrap/modules/documents.go` — additions:

```go
// Register new assemblers
if leaseRepo, ok := bootstrap.GetTyped[rental.LeaseRepository](...); ok {
    if renterRepo, ok := bootstrap.GetTyped[rental.RenterProfileRepository](...); ok {
        if propertyRepo, ok := bootstrap.GetTyped[property.PropertyRepository](...); ok {
            if paymentRepo, ok := bootstrap.GetTyped[rental.RentPaymentRepository](...); ok {

                // Receipt assembler
                assemblerRegistry.Register(assemblers.NewLeaseReceiptAssembler(
                    leaseRepo, renterRepo, propertyRepo, paymentRepo, app.Logger,
                ))

                // Invoice assembler (also needs owner repo)
                if ownerRepo, ok := bootstrap.GetTyped[owner.OwnerRepository](...); ok {
                    assemblerRegistry.Register(assemblers.NewRentalInvoiceAssembler(
                        leaseRepo, renterRepo, propertyRepo, ownerRepo, paymentRepo, app.Logger,
                    ))

                    // Statement assembler (also needs financial + payout repos)
                    if financialRepo, ok := bootstrap.GetTyped[owner.FinancialRepository](...); ok {
                        if payoutRepo, ok := bootstrap.GetTyped[owner.PayoutRepository](...); ok {
                            assemblerRegistry.Register(assemblers.NewOwnerStatementAssembler(
                                ownerRepo, propertyRepo, leaseRepo, renterRepo,
                                paymentRepo, financialRepo, payoutRepo, app.Logger,
                            ))
                        }
                    }
                }
            }
        }
    }
}

// Register event handlers
eventBus.Subscribe("rent_payment.recorded", NewRentPaymentRecordedHandler(...))
eventBus.Subscribe("lease.activated", NewLeaseActivatedHandler(...))
eventBus.Subscribe("rent_payment.overdue", NewOverduePaymentHandler(...))
```

### Frontend Changes — Detailed Design

#### 1. Context Action Menus

**Renter Detail View** (`RenterDetailView.vue`):
- Add "Documents" dropdown in the action bar (next to Edit/Delete)
- Dropdown shows: Generate Receipt, Generate Invoice, View Document History
- Each opens `DocumentGenerationModal` with pre-filled entity context

**Owner Detail View** (`OwnerDetailView.vue`):
- Add "Generate Statement" button in the Statements tab header
- Month picker dropdown with presets (Current month, Last month, Select month...)
- "Batch: All Owners" option opens a batch confirmation dialog

**Property Detail View** (`PropertyDetailView.vue`):
- In Leases/Renters tab, each lease row gets a document actions dropdown
- Icons: receipt icon, invoice icon
- Clicking opens modal pre-filled with that lease's context

#### 2. DocumentGenerationModal Component

```vue
<!-- components/documents/DocumentGenerationModal.vue -->
<template>
  <BaseModal :open="open" @close="$emit('close')" title="Generate Document">
    <!-- Context summary (read-only) -->
    <div class="context-summary">
      <InfoRow label="Renter" :value="renterName" />
      <InfoRow label="Property" :value="propertyLocation" />
      <InfoRow label="Lease" :value="leaseNumber" />
    </div>

    <!-- User-selectable options -->
    <SelectField v-model="form.documentType" label="Document Type"
      :options="availableDocumentTypes" />
    <MonthPicker v-model="form.billingMonth" label="Period" />
    <SelectField v-model="form.templateId" label="Template"
      :options="availableTemplates" />
    <SelectField v-model="form.language" label="Language"
      :options="[{value:'fr',label:'Francais'},{value:'en',label:'English'}]" />

    <!-- Actions -->
    <template #footer>
      <BaseButton variant="secondary" @click="$emit('close')">Cancel</BaseButton>
      <BaseButton variant="primary" :loading="generating" @click="generate">
        Generate PDF
      </BaseButton>
    </template>

    <!-- Success state -->
    <SuccessPanel v-if="result" :download-url="result.download_url" />
  </BaseModal>
</template>
```

The modal is lightweight — no data editing. The backend assembler handles all data fetching. The only user choices are: document type, month, template variant, and language.

#### 3. useDocumentGeneration Composable

```typescript
// composables/useDocumentGeneration.ts
export function useDocumentGeneration() {
  const generating = ref(false)
  const result = ref<GenerateResult | null>(null)

  async function generate(params: {
    documentType: string
    entityRef: string
    language: string
    billingMonth?: string
    templateId?: string
  }) {
    generating.value = true
    try {
      const response = await documentTemplatesApi.generateDocument({
        document_type: params.documentType,
        entity_ref: params.entityRef,
        template_id: params.templateId,
        language: params.language,
        data: params.billingMonth ? { billingMonth: params.billingMonth } : undefined,
      })
      result.value = response.data
      return response.data
    } finally {
      generating.value = false
    }
  }

  return { generate, generating, result }
}
```

#### 4. Automation Settings Page

New section in Agency Configuration (`AgencyConfigurationView.vue`):

```
Document Automation
┌──────────────────────────────────────────────────────────┐
│ Receipts                                                 │
│ ├─ [✓] Generate receipt when payment is recorded         │
│ └─ [✓] Email receipt to renter after generation          │
│                                                          │
│ Invoices                                                 │
│ ├─ [ ] Generate invoice when a new lease is activated    │
│ └─ [✓] Generate late payment notice after [5] days       │
│                                                          │
│ Owner Statements                                         │
│ ├─ [✓] Generate monthly statements on the 1st           │
│ └─ [✓] Email statements to owners automatically         │
│                                                          │
│ Default language: [Francais ▾]                           │
└──────────────────────────────────────────────────────────┘
```

### Pros

- **Best UX** — one-click generation from context + automatic generation on events
- **Data integrity** — backend assemblers ensure correct calculations (arrears, commissions, prorating)
- **Full automation** — receipts on payment, invoices on lease activation, statements on schedule
- **Scalable** — batch generation for 100+ owners without frontend involvement
- **Extensible** — new document types just need a new assembler + event wiring (see [Framework Extensibility](#framework-extensibility))
- **Configurable** — agencies control what's automated vs. manual
- **Consistent** — same assembler logic for manual, event, and scheduled triggers
- **Safe rollout** — all automation disabled by default, enabled per-agency

### Cons

- **Most complex** — 3 assemblers + 3 event handlers + batch endpoint + automation settings
- **Cross-module dependencies** — documents module needs access to rental, property, owner, financial services (see [gRPC discussion](#cross-module-communication-grpc-vs-direct-injection))
- **Testing surface** — event-driven paths need integration tests with NATS
- **Rollout risk** — auto-generation needs careful rollout (start disabled, enable per-agency)

### Effort Estimate

| Component | Effort |
|-----------|--------|
| LeaseReceiptAssembler | Medium (2-3 days) |
| RentalInvoiceAssembler | Medium-High (3-4 days) |
| OwnerStatementAssembler | High (4-5 days) |
| Batch generation endpoint | Medium (2 days) |
| Event handlers (3 triggers) | Medium (2-3 days) |
| Automation settings (domain + API + DB migration) | Medium (2-3 days) |
| Frontend context menus + modal | Medium (2-3 days) |
| Automation settings UI page | Low-Medium (1-2 days) |
| Integration tests | Medium-High (3-4 days) |
| **Total** | **~21-30 days** |

### Phased Rollout

| Phase | Scope | Duration | Deliverable |
|-------|-------|----------|-------------|
| **Phase 1** | Assemblers + on-demand generation (Trigger ①) | ~10 days | Agent can generate receipt/invoice/statement from entity context via API |
| **Phase 2** | Frontend context menus + confirmation modal | ~4 days | One-click generation from Renter, Owner, Property views |
| **Phase 3** | Event-driven handlers + automation settings (Trigger ②) | ~8 days | Auto-receipt on payment, auto-invoice on lease activation, late notices |
| **Phase 4** | Scheduled batch generation (Trigger ③) | ~5 days | Monthly batch statements & invoices via cron |

Phase 1+2 delivers the core value (one-click generation from context). Phases 3+4 add automation on top.

---

## Comparison Matrix

| Criteria | A: Smart Assemblers | B: Frontend-Orchestrated | C: Hybrid (Recommended) |
|----------|:-------------------:|:------------------------:|:-----------------------:|
| **UX simplicity** | Good — 1 click | Good — preview + edit | Best — 1 click + auto |
| **Data integrity** | Best — backend calcs | Risk — frontend calcs | Best — backend calcs |
| **Automation** | Manual only | Manual only (+ batch hack) | Full — events + scheduler |
| **Batch generation** | Via scheduler only | Needs backend endpoint | Via API + scheduler |
| **Offline preview** | No | Yes — before generate | No (use template preview) |
| **Backend effort** | Medium | Low (some batch work) | High |
| **Frontend effort** | Low | High | Medium |
| **Total effort** | ~12-17 days | ~12-16 days | ~21-30 days (phased) |
| **Maintenance** | Low — assemblers are stable | High — fragile data assembly | Medium — more components |
| **Extensibility** | Good — add assembler | Poor — redo for each type | Best — add assembler + event |
| **Correct financials** | Yes — backend calculations | Risk — duplicated logic | Yes — backend calculations |

---

## Data Flow Diagrams

### Receipt Generation (All Proposals)

```
Agent views renter → Clicks "Generate Receipt" → Selects month
       │
       ▼
┌─ Backend ─────────────────────────────────────────────────┐
│  Lease → monthly_rent, start_date, lease_number           │
│  Renter → first_name, last_name, renter_code, phone       │
│  Property → title, address, property_type, owner_id       │
│  RentPayment → amount_paid, payment_method, paid_date     │
│                                                           │
│  ──────────── Maps to template variables ────────────     │
│                                                           │
│  receiptNumber ← "QT-{year}-{sequence}"                   │
│  tenantName ← renter.DisplayName()  (template var name)   │
│  propertyLocation ← property.Address.Full()               │
│  monthlyRent ← lease.MonthlyRent.Amount / 100             │
│  lineItems[].amount ← payment.AmountPaid.Format()         │
│  paymentMethod ← payment.PaymentMethod.Label("fr")        │
│  remainingBalance ← payment.GetRemainingBalance()         │
└───────────────────────────────────────────────────────────┘
```

> **Note:** Template variable names like `tenantName` and `data.tenant.code` are retained for backward compatibility with existing templates. Internally, the data always comes from the Renter domain entity.

### Owner Statement Generation

```
Agent/Scheduler triggers statement for Owner X, Period M
       │
       ▼
┌─ OwnerStatementAssembler ─────────────────────────────────┐
│                                                           │
│  1. owner = OwnerRepo.GetByID(ownerID)                    │
│  2. properties = OwnerRepo.GetPropertyOwnerships(ownerID) │
│  3. For each property:                                    │
│       leases = LeaseRepo.FindByProperty(propID, active)   │
│       For each lease:                                     │
│         payments = PaymentRepo.FindByLease(leaseID, month)│
│         renter = RenterRepo.GetByID(lease.RenterID)       │
│         → Build renter row:                               │
│           monthlyRent, arrears, rentDue, recovered,       │
│           monthsRecovered, commission, unpaid              │
│       → Build site totals                                 │
│  4. expenses = FinancialRepo.GetExpensesByPeriod(owner,M) │
│  5. prevBalance = FinancialRepo.GetOwnerBalance(owner,M-1)│
│  6. commission = sum(site.totalCommission)                 │
│  7. balanceToRemit = prevBalance + totalCollected          │
│                      - totalExpenses - totalCommission     │
│  8. remittance = PayoutRepo.GetLatestPayout(owner, M)     │
│                                                           │
│  → Returns complete template data map                     │
└───────────────────────────────────────────────────────────┘
```

---

## Shared Components

Regardless of which proposal is chosen, these components are needed:

### 1. Entity-to-Lease Resolution

When the frontend is on a renter detail page, it has `renterID` but documents are generated from lease context. Need a resolution step:

```
Renter → Active Leases (may have multiple)
  → If 1 lease: auto-select
  → If multiple: show lease picker in modal
  → If 0 leases: disable generation, show message
```

This can be a backend query (`GET /api/v1/leases?renter_id=X&status=active`) or a frontend fetch — it's lightweight either way.

### 2. Document History Per Entity

All proposals need a way to view previously generated documents for an entity:

```
GET /api/v1/documents?related_entity=lease:uuid&document_type=receipt
```

This already works — the `related_entity` field on Document links to the source entity. The frontend's "Historique des documents" option in the context menu should open a filtered document list.

### 3. Number Formatting Helpers

The `amountToWords()` helper in French is needed for receipts and invoices. This already exists in the Handlebars engine (`formatCurrency`, `formatDate`). If Proposal B is chosen, it must be replicated in TypeScript — a non-trivial task for French number words.

### 4. Commission Calculation

Agency commission rates come from the owner's profile (`DefaultCommissionType`, `DefaultCommissionValue`). Supported types:
- **Percentage** — e.g., 10% of monthly rent
- **Fixed** — e.g., 15,000 FCFA per month per unit

The assembler (backend) has direct access to this. The frontend (Proposal B) would need an additional API call.

---

## Framework Extensibility

A critical requirement is that the document generation framework supports **future document types** beyond receipts, invoices, and owner statements. This section confirms the architecture is designed for extensibility and details exactly what's needed to add a new document type.

### Current Extensibility Points

The framework is built on three extension points that make adding new document types straightforward:

#### 1. DataAssembler Interface (Pluggable)

```go
// Any new document type implements this interface
type DataAssembler interface {
    AssembleData(ctx context.Context, ref EntityRef, tenantID domain.ID,
        options map[string]interface{}) (map[string]interface{}, error)
    SupportedEntityTypes() []string
    SupportedDocumentTypes() []string
}
```

The `AssemblerRegistry` auto-routes based on entity type + document type. No changes to the core `DocumentGenerationService` are needed — just register a new assembler.

#### 2. DocumentType Enum (Open)

```go
// 11 types already defined — new types added by string constant
const (
    TypeInvoice        DocumentType = "invoice"
    TypeStatement      DocumentType = "statement"
    TypeLease          DocumentType = "lease"
    TypeContract       DocumentType = "contract"
    TypeReceipt        DocumentType = "receipt"
    TypeLetter         DocumentType = "letter"
    TypeNotice         DocumentType = "notice"
    TypeReport         DocumentType = "report"
    TypeWorkOrder      DocumentType = "work_order"
    TypeInspection     DocumentType = "inspection"
    TypeProposalInvoice DocumentType = "proposal_invoice"
)
```

Adding a new type requires only adding a constant — no schema changes, no migration.

#### 3. Template System (Dynamic)

Templates are uploaded via `POST /api/v1/documents/setup` — no code deployment needed for new template designs. Any `.hbs` file with valid Handlebars syntax works.

### Recipe: Adding a New Document Type

Here's what's needed for each future document type:

| Step | What | Where | Effort |
|------|------|-------|--------|
| 1 | Add `DocumentType` constant | `domain/document.go` | 1 line |
| 2 | Create Handlebars template (`.hbs`) | `docs/proposals/agency/templates/` | 1-2 days |
| 3 | Implement `DataAssembler` | `application/services/assemblers/` | 1-5 days |
| 4 | Register assembler in bootstrap | `cmd/api/bootstrap/modules/documents.go` | ~5 lines |
| 5 | Upload template via setup API | One-time API call | Minutes |
| 6 | (Optional) Add event handler for auto-generation | `infrastructure/events/` | 1-2 days |
| 7 | (Optional) Add frontend context menu entry | Vue component | Hours |

**Steps 1-5 are mandatory. Steps 6-7 are optional enhancements.**

### Future Document Type Examples

| Document Type | Entity Ref | Assembler Needs | Complexity |
|---------------|-----------|-----------------|------------|
| **Lease Agreement** (`lease`) | `lease:{id}` | Lease + Renter + Property + Owner + Terms | High — legal clauses |
| **Move-in Inspection** (`inspection`) | `property:{id}` or `unit:{id}` | Property + Unit + Condition + Photos | Medium |
| **Maintenance Work Order** (`work_order`) | `maintenance_request:{id}` | Request + Property + Vendor + Cost | Medium |
| **Tax Declaration** (`report`) | `owner:{id}` + period | Owner + Properties + Revenue + Expenses | High — regulatory |
| **Rent Increase Notice** (`notice`) | `lease:{id}` | Lease + Renter + Old/New Rent + Effective Date | Low |
| **Payment Reminder** (`letter`) | `lease:{id}` + period | Lease + Renter + Outstanding Balance | Low |
| **Portfolio Report** (`report`) | `owner:{id}` + period | Owner + All Properties + Occupancy + Revenue | High |

### No-Code Template Creation

For agencies with technical staff, new document types can be created **without any Go code** by:

1. Designing a `.hbs` template with `{{data.*}}` and `{{branding.*}}` variables
2. Uploading via `POST /api/v1/documents/setup`
3. Generating via `POST /api/v1/documents/generate` with explicit `data` payload

The assembler is only needed for **smart generation** (entity_ref) and **automation** (event/scheduled triggers). Manual generation with explicit data always works for any template.

---

## Cross-Module Communication: gRPC vs Direct Injection

The assemblers need data from 4-5 modules (rental, property, owner, financial). This section evaluates two approaches for cross-module data access.

### Current State

The codebase uses **three patterns** for cross-module communication today:

| Pattern | Used By | How |
|---------|---------|-----|
| **Direct Service Injection** | Documents → Financial (InvoiceAssembler) | Service injected via bootstrap `ServiceRegistry` |
| **Direct SQL Joins** | Engagement → Property/Owner | Repository queries join across schemas |
| **gRPC Bridge** | Notification service (active), Auth/Property/Financial (ready) | Feature-flagged routing: HTTP ↔ gRPC |

### Option 1: Direct Service Injection (Current Pattern)

Extend the existing pattern — inject repository/service interfaces from other modules into assemblers via the bootstrap wiring.

```go
// Bootstrap wiring (current pattern)
assemblerRegistry.Register(assemblers.NewLeaseReceiptAssembler(
    leaseRepo,      // from rental module
    renterRepo,     // from rental module
    propertyRepo,   // from property module
    paymentRepo,    // from rental module
    app.Logger,
))
```

**Pros:**
- **Zero overhead** — direct Go function calls, no serialization, no network
- **Already proven** — `InvoiceAssembler` uses this pattern today
- **Simple debugging** — stack traces go straight through, no protocol layer
- **Type-safe** — Go compiler catches interface mismatches
- **Fastest** — no protobuf marshal/unmarshal, no gRPC framing
- **Transactional** — can share a database transaction if needed

**Cons:**
- **Tight coupling** — documents module imports rental, property, owner, financial interfaces
- **Dependency graph** — bootstrap ordering becomes more complex
- **No independent scaling** — all modules must run in the same process
- **No wire protocol** — can't split into microservices later without rework
- **Import cycles** — need careful interface placement to avoid circular dependencies

### Option 2: gRPC Cross-Module Calls

Use the existing gRPC infrastructure to make assemblers call other modules via gRPC clients instead of direct injection.

```
                     ┌─────────────────────────────────────────────┐
                     │ Documents Module                            │
                     │                                             │
                     │  OwnerStatementAssembler                    │
                     │    │                                        │
                     │    ├── grpcPropertyClient.GetProperty()     │
                     │    ├── grpcRenterClient.GetRenter()         │
                     │    ├── grpcFinancialClient.GetPayments()    │
                     │    └── grpcOwnerClient.GetOwnerFinancials() │
                     │                                             │
                     └───────────────┬─────────────────────────────┘
                                     │ gRPC calls (localhost:9090)
                     ┌───────────────▼─────────────────────────────┐
                     │ gRPC Server                                 │
                     │  ├── PropertyService                        │
                     │  ├── RenterManagementService                │
                     │  ├── PaymentService                         │
                     │  └── OwnerFinancialService                  │
                     └─────────────────────────────────────────────┘
```

**What already exists:**
- Proto definitions for Property, Rental (Renter), Financial (Payment), Owner (Statement, Financial, Payout) — all 18 protos defined
- gRPC server with 7 active services, extensible registration
- Client implementations for Financial, Property, Listing, Auth, Notification
- Bridge pattern with feature-flag routing and fallback
- Circuit breaker, connection pooling, retry interceptors, metrics

**What's missing:**
- gRPC client for Owner module (OwnerFinancialService, OwnerPayoutService)
- Some RPCs on existing services (e.g., `GetPaymentsByLease` on PaymentService for monthly filtering)
- Assembler implementations using gRPC clients instead of direct repos

**Pros:**
- **Loose coupling** — documents module depends only on protobuf contracts, not Go interfaces
- **Microservice-ready** — modules can be extracted into separate services without code changes
- **Wire protocol** — well-defined API boundary between modules
- **Feature-flag controlled** — can toggle gRPC on/off per service via `feature_flags.json`
- **Fallback** — automatic fallback to direct calls if gRPC fails (bridge pattern)
- **Metrics** — Prometheus metrics on every cross-module call (latency, errors, throughput)
- **Independent evolution** — proto contracts provide versioned API stability

**Cons:**
- **Performance overhead** — protobuf serialization + gRPC framing + local TCP for same-process calls (typically <1ms but adds up for N queries per assembler)
- **Complexity** — more code: proto definitions, generated stubs, client implementations, conversion layers
- **N+1 problem** — owner statement needs ~10-50 gRPC calls (1 per renter per property); no batch query support in current protos
- **Debugging harder** — stack traces go through gRPC interceptors, serialization, and client stubs
- **Proto maintenance** — new queries require proto changes + code generation + client updates
- **Overkill for monolith** — MAAGI is a modular monolith; gRPC shines for distributed systems

### Option 3: Hybrid (Recommended)

Use **direct service injection for now** (Phase 1-4), with the architecture structured so **gRPC can be swapped in later** via the bridge pattern.

```go
// Define a cross-module interface in the documents module
type RentalDataProvider interface {
    GetLease(ctx context.Context, leaseID, tenantID domain.ID) (*LeaseView, error)
    GetRenter(ctx context.Context, renterID, tenantID domain.ID) (*RenterView, error)
    GetPaymentsByLeaseAndMonth(ctx context.Context, leaseID, tenantID domain.ID, month string) ([]*PaymentView, error)
}

// Implementation 1: Direct (current)
type DirectRentalDataProvider struct {
    leaseRepo   rental.LeaseRepository
    renterRepo  rental.RenterProfileRepository
    paymentRepo rental.RentPaymentRepository
}

// Implementation 2: gRPC (future)
type GRPCRentalDataProvider struct {
    renterClient  *client.GRPCRenterServiceClient
    paymentClient *client.GRPCPaymentServiceClient
}
```

Assemblers depend on `RentalDataProvider` (interface), not on concrete repositories. Swapping from direct to gRPC is a **one-line change in bootstrap wiring** — no assembler code changes.

**Why this is the right approach:**

1. **Today:** MAAGI is a modular monolith. Direct calls are fastest, simplest, and proven.
2. **Tomorrow:** If modules need independent scaling, the interface abstraction allows gRPC swap-in without touching assembler logic.
3. **Feature flags:** The bridge pattern already supports feature-flag routing. The same pattern applies here.

**Migration path (if/when needed):**

| Step | What | Effort |
|------|------|--------|
| 1 | Add missing RPCs to existing protos (batch queries, monthly filters) | 1-2 days |
| 2 | Implement missing gRPC clients (Owner module) | 2-3 days |
| 3 | Create `GRPCRentalDataProvider`, `GRPCOwnerDataProvider`, etc. | 2-3 days |
| 4 | Add feature flag: `use_grpc_document_assemblers` | 1 line |
| 5 | Wire bridge in bootstrap — direct by default, gRPC when flagged | Hours |
| **Total** | | **~5-8 days** |

### Recommendation

**Use direct service injection now** with the `DataProvider` interface abstraction. This gives:

- Zero-overhead performance for the current modular monolith
- Clean interface boundaries that prevent import cycle issues
- A clear migration path to gRPC if/when modules are extracted
- No premature infrastructure for a problem that doesn't exist yet

The interface abstraction costs ~1 day of effort and provides full future-proofing.

---

## Recommendation

**Proposal C (Hybrid Event-Driven + On-Demand)** is recommended, implemented in phases:

1. **Phase 1** (10 days) delivers the highest-value feature first: one-click receipt and invoice generation from renter/lease context. This alone solves the daily agent workflow. Uses direct service injection with `DataProvider` interfaces.

2. **Phase 2** (4 days) adds the frontend UX (context menus, modal) making it discoverable from Renter, Owner, and Property detail views.

3. **Phase 3** (8 days) adds the "wow factor" — receipts auto-generated and emailed when payments are recorded. This saves significant manual work for agencies processing dozens of payments daily.

4. **Phase 4** (5 days) solves the month-end pain — batch owner statements generated and delivered automatically via cron scheduler.

If timeline is tight, **Phase 1+2 alone** (equivalent to Proposal A) provides 80% of the value at 50% of the effort. Automation (Phases 3+4) can be layered on later since the assemblers are the shared foundation for manual, event-driven, and scheduled generation.

The framework is extensible to any future document type — adding a new type requires only a new assembler implementation + template file, with optional event wiring for automation. Cross-module communication uses direct injection today with a clean interface abstraction that enables a gRPC migration path when needed.

---

## Key Files to Modify

| File | Changes |
|------|---------|
| `internal/modules/documents/application/services/assemblers/` | New: `lease_receipt_assembler.go`, `rental_invoice_assembler.go`, `owner_statement_assembler.go` |
| `internal/modules/documents/application/services/providers/` | New: `rental_data_provider.go`, `owner_data_provider.go`, `property_data_provider.go` (interfaces + direct implementations) |
| `internal/modules/documents/domain/automation_settings.go` | New: automation settings entity |
| `cmd/api/bootstrap/modules/documents.go` | Register new assemblers, providers, and event handlers |
| `internal/modules/documents/infrastructure/events/` | New: `rental_event_handlers.go` (payment recorded, lease activated, overdue) |
| `internal/modules/documents/interfaces/http/batch_handler.go` | New: batch generation endpoint |
| `internal/modules/documents/interfaces/http/automation_settings_handler.go` | New: automation settings CRUD |
| `internal/modules/documents/integration/scheduler_action_handler.go` | Extend for batch owner/lease generation |
| `internal/infrastructure/database/migrations/` | New: automation_settings table |
| `frontend/maagi-ui/src/features/renters/views/RenterDetailView.vue` | Add document generation action menu |
| `frontend/maagi-ui/src/features/owners/views/OwnerDetailView.vue` | Add statement generation in Statements tab |
| `frontend/maagi-ui/src/features/properties/views/PropertyDetailView.vue` | Add per-lease document dropdown |
| `frontend/maagi-ui/src/components/documents/DocumentGenerationModal.vue` | New: lightweight generation confirmation modal |
| `frontend/maagi-ui/src/composables/useDocumentGeneration.ts` | New: composable for context-aware generation |
| `frontend/maagi-ui/src/views/AgencyConfigurationView.vue` | Add automation settings section |
