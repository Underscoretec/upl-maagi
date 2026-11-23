# How Recurring Schedules Generate Invoice PDFs

## 🔄 Complete Flow Overview

The recurring schedule system in Maagi automatically generates professional invoice PDFs based on predefined schedules. Here's how the entire process works:

## 📋 Architecture Overview

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Financial     │    │    Invoice      │    │    Storage      │
│    Module       │    │    Module       │    │    Service      │
│                 │    │                 │    │                 │
│ • Schedules     │    │ • Templates     │    │ • File Storage  │
│ • Generation    │────▶│ • PDF Creation  │────▶│ • URL Creation  │
│ • Automation    │    │ • Localization  │    │ • Access Control│
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │                       │
         ▼                       ▼                       ▼
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Email         │    │    Events       │    │   Webhooks      │
│   Service       │    │    System       │    │   & APIs        │
│                 │    │                 │    │                 │
│ • Auto-delivery │    │ • Notifications │    │ • Integrations  │
│ • Templates     │    │ • Audit Trail   │    │ • External APIs │
│ • Tracking      │    │ • System Events │    │ • Third-party   │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

## 🚀 Step-by-Step Process

### 1. 📅 Schedule Creation

When you create a recurring schedule, the system sets up:

```go
// Example: Monthly rent schedule for a property in Côte d'Ivoire
scheduleRequest := CreateRentInvoiceScheduleRequest{
    Name:              "Monthly Rent - Villa Cocody",
    Frequency:         FrequencyMonthly,
    StartDate:         time.Now(),
    DaysInAdvance:     5,    // Generate 5 days before due
    DueDaysOffset:     30,   // Due 30 days after generation
    AutoSend:          true, // Automatically email to tenant
    Currency:          "XOF", // CFA Franc
    Language:          "fr",  // French localization
}
```

**What happens:**
- Financial module stores the recurring schedule
- Background scheduler starts monitoring
- Template preferences are saved
- Auto-send settings are configured

### 2. ⏰ Background Automation

The system runs automatic background jobs that:

```go
// Daily check for due schedules
func (s *SchedulerService) CheckDueSchedules() {
    schedules := s.GetSchedulesDueForGeneration(time.Now())
    
    for _, schedule := range schedules {
        if schedule.CanGenerate() {
            s.GenerateInvoiceFromSchedule(schedule)
        }
    }
}
```

**What happens:**
- Cron job runs daily (typically early morning)
- Checks all active schedules across all tenants
- Identifies schedules due for generation based on `DaysInAdvance`
- Triggers generation for eligible schedules

### 3. 🏭 Invoice Generation Process

When a schedule triggers, the system:

#### 3a. Creates Financial Invoice
```go
// Financial module creates the base invoice
invoice := financialDomain.NewInvoice(
    schedule.ClientID,
    schedule.TenantID,
    schedule.CreatedBy,
    schedule.ClientName,
    fmt.Sprintf("%s (#%d)", schedule.InvoiceTitle, occurrence),
    dueDate,
    schedule.Currency,
)

// Add line items from template
for _, template := range schedule.GetItemsTemplate() {
    invoice.AddItem(
        template.Description,
        template.Quantity,
        template.UnitPrice,
        template.TaxRate,
    )
}
```

#### 3b. Converts to Invoice Module Format
```go
// Convert to invoice module for PDF generation
invoiceModuleData := ConvertFinancialToInvoiceModule(financialInvoice)
```

#### 3c. Applies Template & Generates PDF
```go
// Get the appropriate template (Côte d'Ivoire format)
template := s.GetTemplateForSchedule(schedule)

// Generate professional PDF
pdfData, err := s.pdfGenerator.GenerateInvoicePDF(
    ctx,
    invoiceModuleData,
    template,
    nil, // Additional data
)
```

### 4. 💾 Storage & File Management

The generated PDF is stored:

```go
// Store with organized file structure
uploadRequest := UploadFileRequest{
    FileName:   fmt.Sprintf("invoice_%s_%s.pdf", 
                 invoice.InvoiceNumber, 
                 time.Now().Format("20060102")),
    Content:    pdfData,
    BucketName: "invoices",
    Metadata: map[string]string{
        "tenant_id":      schedule.TenantID.String(),
        "schedule_id":    schedule.ID.String(),
        "invoice_type":   "recurring_rent",
        "generated_at":   time.Now().Format(time.RFC3339),
    },
}

result, err := s.storageService.UploadFile(ctx, uploadRequest)
```

**File Organization:**
```
storage/
├── invoices/
│   ├── 2025/
│   │   ├── 01/
│   │   │   ├── 20250105_120000_invoice_FACT-2025-001.pdf
│   │   │   └── 20250115_120000_invoice_FACT-2025-002.pdf
│   │   └── 02/
│   │       ├── 20250205_120000_invoice_FACT-2025-003.pdf
│   │       └── 20250215_120000_invoice_FACT-2025-004.pdf
```

### 5. 📧 Automatic Delivery (if enabled)

If `AutoSend` is true:

```go
if schedule.AutoSend {
    emailTemplate := s.GetEmailTemplate("recurring_invoice", schedule.Language)
    
    err := s.emailService.SendInvoiceEmail(ctx, SendEmailRequest{
        To:           schedule.ClientEmail,
        Subject:      fmt.Sprintf("Facture de loyer - %s", 
                       time.Now().Format("January 2006")),
        Template:     emailTemplate,
        Attachments:  []Attachment{{
            Name:     fmt.Sprintf("facture_%s.pdf", invoice.InvoiceNumber),
            Content:  pdfData,
            MimeType: "application/pdf",
        }},
        Variables: map[string]interface{}{
            "tenant_name":     schedule.ClientName,
            "invoice_number":  invoice.InvoiceNumber,
            "amount":          invoice.TotalAmount,
            "due_date":        invoice.DueDate.Format("02/01/2006"),
            "company_name":    template.CompanyInfo.Name,
        },
    })
}
```

### 6. 📢 Event Publishing

Throughout the process, events are published:

```go
// Events published during the flow
events := []DomainEvent{
    NewScheduleTriggeredEvent(schedule),
    NewInvoiceGeneratedEvent(invoice),
    NewPDFCreatedEvent(invoice, pdfFilePath),
    NewInvoiceSentEvent(invoice, schedule.ClientEmail),
}

for _, event := range events {
    s.eventBus.Publish(ctx, event)
}
```

## 🛠️ Key Integration Services

### RecurringInvoiceIntegrationService

This is the bridge between Financial and Invoice modules:

```go
type RecurringInvoiceIntegrationService struct {
    // Invoice module dependencies
    templateRepo     InvoiceTemplateRepository
    pdfGenerator     PDFInvoiceGeneratorService
    
    // Financial module services  
    scheduleService   RecurringScheduleService
    generationService RecurringInvoiceGenerationService
    
    // Infrastructure
    storageService   StorageService
    emailService     EmailService
    eventBus         EventBus
}
```

**Key Methods:**
- `CreateRentInvoiceSchedule()` - Creates recurring schedules
- `ProcessScheduledInvoices()` - Handles batch generation
- `GenerateInvoiceFromSchedule()` - Single invoice generation
- `GetSchedulePreview()` - Preview next invoice

### PDFInvoiceGeneratorService

Handles PDF creation with localization:

```go
func (s *PDFInvoiceGeneratorService) GenerateInvoicePDF(
    ctx context.Context,
    invoice *Invoice,
    template *InvoiceTemplate,
    data *InvoiceData,
) ([]byte, error) {
    
    // Create go-invoice-generator document
    doc := generator.New(generator.Invoice, &generator.Options{
        TextTypeInvoice: "FACTURE",      // French
        CurrencySymbol:  "F CFA",        // CFA Franc
        CurrencyDecimal: ",",            // French decimal separator
        CurrencyThousand: " ",           // French thousands separator
        DateFormat:      "02/01/2006",   // French date format
    })
    
    // Apply company information
    doc.SetHeader(&generator.HeaderFooter{
        Text: template.CompanyInfo.Name,
        // ... additional header config
    })
    
    // Add line items with proper CFA formatting
    for _, item := range invoice.LineItems {
        doc.AppendItem(&generator.Item{
            Name:     item.Description,
            Quantity: fmt.Sprintf("%.2f", item.Quantity),
            UnitCost: FormatCFAAmount(item.UnitPrice),
            Tax:      &generator.Tax{Percent: "0"},
        })
    }
    
    return doc.Build()
}
```

## 🌍 Côte d'Ivoire Localization

The system provides full French localization for Côte d'Ivoire:

### Currency Formatting
```go
// CFA Franc formatting
amount := 750000 // 750,000 CFA
formatted := fmt.Sprintf("%s F CFA", 
    FormatNumberWithSpaces(amount)) // "750 000 F CFA"
```

### French Text Templates
```go
templates := map[string]string{
    "invoice_title":    "FACTURE",
    "due_date":         "Date d'échéance",
    "payment_terms":    "Conditions de paiement",
    "total_amount":     "Montant total",
    "rent_description": "Loyer mensuel",
    "utilities":        "Charges",
    "thank_you":        "Merci de votre confiance",
}
```

### Professional Layout
- Company headers with CI business registration
- Proper French address formatting
- CFA Franc currency symbols
- French date formats (DD/MM/YYYY)
- Local payment methods (Orange Money, MTN Money)

## 🔧 Configuration Options

### Schedule Configuration
```yaml
recurring_invoices:
  default_advance_days: 5      # Generate 5 days early
  default_due_days: 30         # Payment due in 30 days
  max_retries: 3              # Retry failed generations
  batch_size: 50              # Process 50 schedules per batch
  
  email:
    auto_send: true            # Auto-send by default
    template: "fr_rental"      # French rental template
    retry_failed: true         # Retry failed emails
    
  storage:
    bucket: "invoices"         # Storage bucket
    path_template: "invoices/{year}/{month}/{invoice_id}.pdf"
    retention_days: 2555       # Keep for 7 years (legal requirement)
```

## 📊 Monitoring & Analytics

The system provides comprehensive monitoring:

### Generation Metrics
- Schedules processed per day
- PDF generation success/failure rates
- Email delivery statistics
- Storage usage tracking

### Business Analytics
- Revenue tracking per property
- Tenant payment patterns
- Schedule effectiveness
- Template usage statistics

## 🔒 Security & Compliance

### Access Control
- Tenant-scoped data isolation
- Role-based access to schedules
- Audit trail for all generations
- Secure file storage with access tokens

### Legal Compliance (Côte d'Ivoire)
- Proper tax ID display
- Business registration numbers
- Invoice numbering compliance
- 7-year data retention
- French language requirements

## 🚨 Error Handling & Recovery

### Generation Failures
```go
// Automatic retry with exponential backoff
if err := generateInvoice(schedule); err != nil {
    retryConfig := RetryConfig{
        MaxRetries:    3,
        InitialDelay:  1 * time.Minute,
        MaxDelay:     30 * time.Minute,
        Multiplier:   2.0,
    }
    
    return s.retryService.RetryWithBackoff(
        ctx, 
        func() error { return generateInvoice(schedule) },
        retryConfig,
    )
}
```

### Notification Alerts
- Failed generation alerts to admins
- Email delivery failure notifications  
- Storage quota warnings
- Schedule configuration errors

## 📈 Performance Optimization

### Batch Processing
- Process multiple schedules simultaneously
- Queue-based generation for high volume
- Parallel PDF generation
- Efficient database queries

### Caching Strategy
- Template caching for reuse
- Company information caching
- PDF template optimization
- Storage URL caching

## 🎯 Usage Examples

### Quick Start
```bash
# Run the complete demo
cd /Users/animr/work/ethos/maagi
go run examples/recurring_schedule_demo.go

# Test real integration
go run examples/real_integration_flow.go
```

### API Usage
```bash
# Create a recurring schedule
curl -X POST /api/v1/financial/schedules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Monthly Rent - Villa Cocody",
    "frequency": "monthly",
    "auto_send": true,
    "currency": "XOF"
  }'

# Process due schedules manually
curl -X POST /api/v1/financial/schedules/process

# Get schedule preview
curl -X GET /api/v1/financial/schedules/{id}/preview
```

## 📚 Additional Resources

- **API Documentation**: `/docs/INVOICE_PDF_GENERATOR_API.md`
- **Implementation Guide**: `/docs/BULK_IMPORT_INTEGRATION_GUIDE.md`
- **Architecture Overview**: `/docs/architecture/`
- **Test Examples**: `/examples/`

---

This comprehensive system ensures that your rental management platform automatically generates professional, localized invoices exactly when they're needed, with full integration to your existing storage and communication infrastructure.