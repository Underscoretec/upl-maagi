# Documents Module: Multi-Tenant Template Engine & PDF Generation System

**Date**: 2025-11-09
**Author**: Technical Architecture Team
**Status**: Proposal for Review
**Target Release**: Q3 2025
**Related**: [Invoice-Financial Module Merge Proposal](./invoice-financial-module-merge-proposal.md)

## Executive Summary

This proposal presents a comprehensive design for a **dedicated Documents Module** that provides multi-tenant document generation capabilities across MAAGI. The module will support customizable templates for invoices, statements, leases, contracts, and other business documents while maintaining strict security isolation in a multi-tenant environment.

**Key Features**:
- 🎨 **Customizable Templates**: Agency-specific document templates with visual editor
- 🔒 **Multi-Tenant Security**: Complete template and data isolation per tenant
- 📄 **Multiple Document Types**: Invoices, statements, leases, contracts, reports, letters
- 🔄 **Version Control**: Template versioning with rollback capabilities
- 🌐 **i18n Support**: Multi-language templates (French/English)
- 📊 **Template Analytics**: Track template usage and performance
- 🎯 **Brand Consistency**: Logo, colors, fonts per agency
- ⚡ **High Performance**: Async generation with queue management

**Business Value**:
- ✅ Eliminate manual document creation (save 10+ hours/week per agency)
- ✅ Professional, branded documents for all agencies
- ✅ Compliance-ready with template audit trails
- ✅ Rapid deployment of new document types
- ✅ Reduced development effort for new features requiring documents

---

## Table of Contents

1. [Architecture Overview](#1-architecture-overview)
2. [Domain Model](#2-domain-model)
3. [Template Engine Design](#3-template-engine-design)
4. [Multi-Tenant Security](#4-multi-tenant-security)
5. [Template Management](#5-template-management)
6. [Integration Architecture](#6-integration-architecture)
7. [Document Generation Flow](#7-document-generation-flow)
8. [Recurring Document Generation](#8-recurring-document-generation)
9. [Template Customization UI](#9-template-customization-ui)
10. [Storage & Performance](#10-storage--performance)
11. [Migration Strategy](#11-migration-strategy)
12. [Implementation Roadmap](#12-implementation-roadmap)
13. [Risk Assessment](#13-risk-assessment)

---

## 1. Architecture Overview

### 1.1 Module Structure

```
internal/modules/documents/
├── application/
│   ├── services/
│   │   ├── document_generation_service.go     # Core generation orchestrator
│   │   ├── template_service.go                # Template CRUD operations
│   │   ├── template_validation_service.go     # Security validation
│   │   ├── template_rendering_service.go      # HTML/PDF rendering
│   │   ├── brand_management_service.go        # Logo, colors, fonts
│   │   └── document_history_service.go        # Audit trail service
│   ├── commands/
│   │   ├── create_template_command.go
│   │   ├── update_template_command.go
│   │   ├── generate_document_command.go
│   │   └── customize_branding_command.go
│   └── queries/
│       ├── get_template_query.go
│       ├── list_templates_query.go
│       └── get_document_history_query.go
├── domain/
│   ├── document.go                            # Document aggregate root
│   ├── template.go                            # Template entity
│   ├── template_version.go                    # Version entity
│   ├── brand_settings.go                      # Branding value object
│   ├── template_variable.go                   # Variable definitions
│   ├── document_type.go                       # Enum types
│   ├── rendering_context.go                   # Data for rendering
│   ├── events.go                              # Domain events
│   └── repositories.go                        # Repository interfaces
├── infrastructure/
│   ├── repositories/
│   │   ├── document_repository.go             # PostgreSQL implementation
│   │   ├── template_repository.go
│   │   └── brand_settings_repository.go
│   ├── rendering/
│   │   ├── handlebars_engine.go               # Handlebars template engine
│   │   ├── pdf_converter.go                   # HTML to PDF (wkhtmltopdf/Chromium)
│   │   ├── sanitizer.go                       # Template injection prevention
│   │   └── helper_functions.go                # Custom Handlebars helpers
│   ├── storage/
│   │   ├── s3_document_storage.go             # S3/MinIO for generated docs
│   │   ├── template_storage.go                # Template file storage
│   │   └── font_storage.go                    # Custom font management
│   ├── queue/
│   │   └── document_generation_worker.go      # Background job processing
│   └── validators/
│       ├── template_syntax_validator.go       # Validate template syntax
│       └── security_validator.go              # Prevent injection attacks
└── presentation/
    ├── http/
    │   ├── template_handler.go                # Template CRUD APIs
    │   ├── document_handler.go                # Document generation APIs
    │   ├── brand_handler.go                   # Branding APIs
    │   └── preview_handler.go                 # Template preview endpoint
    └── events/
        └── document_event_handlers.go         # Event subscribers
```

---

### 1.2 Integration Points with Existing Modules

```
┌─────────────────────────────────────────────────────────────────┐
│                     MAAGI Backend Modules                       │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  ┌─────────────┐         ┌─────────────┐         ┌──────────┐ │
│  │  Financial  │────────▶│  Documents  │◀────────│  Rental  │ │
│  │   Module    │         │   Module    │         │  Module  │ │
│  └─────────────┘         └─────────────┘         └──────────┘ │
│        │                        │                      │       │
│        │ Generate Invoice       │ Generate Lease       │       │
│        │ Generate Statement     │ Generate Contract    │       │
│        │                        │                      │       │
│  ┌─────────────┐         ┌─────────────┐         ┌──────────┐ │
│  │  Property   │────────▶│  Documents  │◀────────│   User   │ │
│  │   Module    │         │   Module    │         │  Module  │ │
│  └─────────────┘         └─────────────┘         └──────────┘ │
│        │                        │                      │       │
│        │ Generate Listing       │ Generate Letter      │       │
│        │ Generate Inspection    │ Generate Notice      │       │
│        │                        │                      │       │
│  ┌─────────────┐         ┌─────────────┐         ┌──────────┐ │
│  │Maintenance  │────────▶│  Documents  │◀────────│  Files   │ │
│  │   Module    │         │   Module    │         │  Module  │ │
│  └─────────────┘         └─────────────┘         └──────────┘ │
│        │                        │                      │       │
│        │ Generate Work Order    │ Store PDFs           │       │
│        │ Generate Receipt       │ Manage Uploads       │       │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

**Integration Pattern**:
```go
// Any module can request document generation
documentService.GenerateDocument(ctx, GenerateDocumentCommand{
    TenantID:     "550e8400-...",
    DocumentType: documents.TypeInvoice,
    TemplateID:   "template-uuid",  // Optional: use default if empty
    Data:         invoiceData,       // Business data from calling module
    Metadata: documents.Metadata{
        GeneratedBy:  userID,
        RelatedEntity: "invoice-123",
        Language:     "fr",
    },
})
```

---

## 2. Domain Model

### 2.1 Core Entities

#### Document Aggregate Root

```go
package domain

import (
    "time"
    "maagi/internal/shared/domain"
)

// Document represents a generated document (invoice, contract, etc.)
type Document struct {
    ID              domain.ID
    TenantID        domain.ID     // Multi-tenant isolation
    DocumentNumber  string        // Human-readable number (INV-2025-001)
    DocumentType    DocumentType
    TemplateID      domain.ID     // Template used for generation
    TemplateVersion int           // Template version snapshot

    // Metadata
    Title           string
    Description     string
    Language        string        // 'en' or 'fr'

    // Content
    HTMLContent     string        // Rendered HTML
    PDFPath         string        // S3/MinIO path to PDF
    FileSize        int64         // Bytes

    // Status
    Status          DocumentStatus // draft, generated, sent, archived
    GeneratedAt     time.Time
    SentAt          *time.Time
    ArchivedAt      *time.Time

    // Relationships
    RelatedEntity   string        // e.g., "invoice:123", "lease:456"
    GeneratedBy     domain.ID     // User who triggered generation

    // Audit
    CreatedAt       time.Time
    UpdatedAt       time.Time

    // Domain events
    events []domain.Event
}

type DocumentType string

const (
    TypeInvoice          DocumentType = "invoice"
    TypeStatement        DocumentType = "statement"
    TypeLease            DocumentType = "lease"
    TypeContract         DocumentType = "contract"
    TypeReceipt          DocumentType = "receipt"
    TypeLetter           DocumentType = "letter"
    TypeNotice           DocumentType = "notice"
    TypeReport           DocumentType = "report"
    TypeWorkOrder        DocumentType = "work_order"
    TypeInspection       DocumentType = "inspection"
    TypeProposalInvoice  DocumentType = "proposal_invoice"  // Proforma
)

type DocumentStatus string

const (
    StatusDraft     DocumentStatus = "draft"
    StatusGenerated DocumentStatus = "generated"
    StatusSent      DocumentStatus = "sent"
    StatusArchived  DocumentStatus = "archived"
)
```

---

#### Template Entity

```go
// Template represents a document template with versioning
type Template struct {
    ID           domain.ID
    TenantID     domain.ID        // NULL for system templates
    DocumentType DocumentType

    // Metadata
    Name         string           // "Standard Invoice", "Luxury Lease"
    Description  string
    Category     string           // "default", "luxury", "budget"
    IsDefault    bool             // Default template for this type
    IsActive     bool

    // Template Content
    CurrentVersion    *TemplateVersion
    Versions          []TemplateVersion
    VersionNumber     int

    // Customization
    IsSystemTemplate  bool         // Read-only system template
    BasedOnTemplateID *domain.ID   // If cloned from another template

    // i18n
    SupportedLanguages []string    // ["en", "fr"]

    // Variables
    RequiredVariables []TemplateVariable
    OptionalVariables []TemplateVariable

    // Audit
    CreatedAt    time.Time
    UpdatedAt    time.Time
    CreatedBy    domain.ID
    UpdatedBy    domain.ID
}
```

---

#### TemplateVersion Entity

```go
// TemplateVersion represents a specific version of a template
type TemplateVersion struct {
    ID              domain.ID
    TemplateID      domain.ID
    VersionNumber   int

    // Content
    HTMLTemplate    string        // Handlebars template
    CSSContent      string        // Custom CSS
    HeaderTemplate  string        // Header HTML
    FooterTemplate  string        // Footer HTML

    // Metadata
    ChangeLog       string        // What changed in this version
    PublishedAt     time.Time
    PublishedBy     domain.ID

    // Status
    Status          VersionStatus // draft, published, archived

    // Validation
    SyntaxErrors    []ValidationError
    SecurityIssues  []SecurityIssue
}

type VersionStatus string

const (
    VersionDraft     VersionStatus = "draft"
    VersionPublished VersionStatus = "published"
    VersionArchived  VersionStatus = "archived"
)
```

---

#### BrandSettings Value Object

```go
// BrandSettings represents agency-specific branding
type BrandSettings struct {
    TenantID         domain.ID

    // Logo
    LogoURL          string        // S3 path to logo
    LogoWidth        int           // px
    LogoHeight       int           // px

    // Colors
    PrimaryColor     string        // Hex color #1A73E8
    SecondaryColor   string
    AccentColor      string
    TextColor        string
    BackgroundColor  string

    // Typography
    PrimaryFont      string        // "Roboto", "Arial"
    SecondaryFont    string
    FontSize         int           // Base font size in pt

    // Layout
    PageSize         string        // "A4", "Letter"
    PageOrientation  string        // "portrait", "landscape"
    MarginTop        int           // mm
    MarginBottom     int
    MarginLeft       int
    MarginRight      int

    // Watermark
    WatermarkEnabled bool
    WatermarkText    string        // "DRAFT", "CONFIDENTIAL"
    WatermarkOpacity float64       // 0.0 - 1.0

    // Footer
    FooterText       string        // Company address, contact info
    FooterFontSize   int

    UpdatedAt        time.Time
    UpdatedBy        domain.ID
}
```

---

#### TemplateVariable Value Object

```go
// TemplateVariable defines a variable that can be used in templates
type TemplateVariable struct {
    Name         string           // "invoice.number"
    DisplayName  string           // "Invoice Number"
    Type         VariableType     // string, number, date, currency, array
    Description  string
    DefaultValue string
    Required     bool

    // Validation
    Pattern      string           // Regex pattern for validation
    MinLength    *int
    MaxLength    *int
    MinValue     *float64         // For numbers
    MaxValue     *float64

    // Formatting
    Format       string           // Date format, currency format

    // For nested objects
    Children     []TemplateVariable
}

type VariableType string

const (
    VarString   VariableType = "string"
    VarNumber   VariableType = "number"
    VarDate     VariableType = "date"
    VarCurrency VariableType = "currency"
    VarBoolean  VariableType = "boolean"
    VarArray    VariableType = "array"
    VarObject   VariableType = "object"
)
```

---

### 2.2 Template Variable Schema Examples

#### Invoice Template Variables

```json
{
  "invoice": {
    "number": "INV-2025-001",
    "date": "2025-11-09",
    "due_date": "2025-12-09",
    "currency": "XOF",
    "subtotal": 250000,
    "tax_amount": 0,
    "discount": 0,
    "total": 250000,
    "paid_amount": 0,
    "outstanding_balance": 250000,
    "status": "pending",
    "type": "rental",
    "notes": "Payment due within 30 days"
  },
  "client": {
    "name": "John Doe",
    "email": "john.doe@example.com",
    "phone": "+225 07 12 34 56 78",
    "address": {
      "street": "123 Rue des Jardins",
      "city": "Cocody",
      "postal_code": "00225",
      "country": "Côte d'Ivoire"
    }
  },
  "agency": {
    "name": "MAAGI Demo Company",
    "email": "contact@maagi-demo.com",
    "phone": "+225 05 00 00 00 00",
    "address": {
      "street": "456 Boulevard de la République",
      "city": "Plateau",
      "postal_code": "00225",
      "country": "Côte d'Ivoire"
    },
    "tax_id": "CI-123456789",
    "registration_number": "RCCM-12345"
  },
  "property": {
    "name": "3BR Modern Apartment - Cocody",
    "address": "123 Rue des Jardins, Cocody",
    "type": "apartment",
    "bedrooms": 3
  },
  "items": [
    {
      "description": "Monthly Rent - November 2025",
      "quantity": 1,
      "unit_price": 250000,
      "total": 250000
    }
  ]
}
```

#### Lease Contract Variables

```json
{
  "lease": {
    "number": "LEASE-2025-042",
    "start_date": "2025-12-01",
    "end_date": "2026-11-30",
    "duration_months": 12,
    "monthly_rent": 250000,
    "currency": "XOF",
    "security_deposit": 500000,
    "payment_day": 5,
    "payment_method": "bank_transfer",
    "auto_renewal": true,
    "notice_period_days": 60
  },
  "tenant": {
    "name": "John Doe",
    "email": "john.doe@example.com",
    "phone": "+225 07 12 34 56 78",
    "id_type": "passport",
    "id_number": "AB1234567",
    "nationality": "French",
    "occupation": "Software Engineer",
    "employer": "TechCorp SARL"
  },
  "landlord": {
    "name": "Marie Laurent",
    "email": "marie@example.com",
    "phone": "+225 05 98 76 54 32",
    "id_number": "CI-987654321"
  },
  "property": {
    "address": "123 Rue des Jardins, Cocody, Abidjan",
    "type": "apartment",
    "bedrooms": 3,
    "bathrooms": 2,
    "size_sqm": 120,
    "furnished": true,
    "parking_spaces": 1,
    "amenities": ["pool", "security", "generator"]
  },
  "terms": {
    "utilities_included": false,
    "maintenance_responsibility": "tenant_minor",
    "modifications_allowed": false,
    "subletting_allowed": false,
    "pets_allowed": false,
    "smoking_allowed": false
  },
  "signatures": {
    "tenant_signed_at": "2025-11-15",
    "landlord_signed_at": "2025-11-15",
    "witness_name": "Sophie Koné",
    "witness_signed_at": "2025-11-15"
  }
}
```

---

## 3. Template Engine Design

### 3.1 Template Engine Selection

**Chosen Engine**: **Handlebars** (Go implementation: `github.com/aymerick/raymond`)

**Rationale**:
1. ✅ **Logic-less**: Reduces template injection risks
2. ✅ **Simple Syntax**: Easy for non-technical users to learn
3. ✅ **Well-documented**: Extensive documentation and examples
4. ✅ **Go Support**: Native Go implementation with good performance
5. ✅ **Helpers**: Custom helper functions for formatting
6. ✅ **Partials**: Reusable template components

**Alternatives Considered**:
- ❌ **Go Templates** (`text/template`): More complex syntax, harder for non-developers
- ❌ **Pongo2**: Django-style syntax, allows too much logic in templates
- ⚠️ **Liquid**: Good option, but less popular in Go ecosystem

---

### 3.2 Template Syntax Examples

#### Basic Invoice Template (Handlebars)

```handlebars
<!DOCTYPE html>
<html lang="{{language}}">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{invoice.type}} - {{invoice.number}}</title>
    <style>
        {{{branding.css}}}

        body {
            font-family: {{branding.primary_font}}, sans-serif;
            color: {{branding.text_color}};
            font-size: {{branding.font_size}}pt;
        }

        .header {
            display: flex;
            justify-content: space-between;
            align-items: center;
            margin-bottom: 30px;
        }

        .logo {
            width: {{branding.logo_width}}px;
            height: {{branding.logo_height}}px;
        }

        .invoice-number {
            font-size: 24px;
            font-weight: bold;
            color: {{branding.primary_color}};
        }

        table.items {
            width: 100%;
            border-collapse: collapse;
            margin: 20px 0;
        }

        table.items th {
            background-color: {{branding.primary_color}};
            color: white;
            padding: 10px;
            text-align: left;
        }

        table.items td {
            border-bottom: 1px solid #ddd;
            padding: 10px;
        }

        .total-row {
            font-weight: bold;
            background-color: #f5f5f5;
        }

        {{#if branding.watermark_enabled}}
        .watermark {
            position: fixed;
            top: 50%;
            left: 50%;
            transform: translate(-50%, -50%) rotate(-45deg);
            font-size: 80px;
            color: rgba(0,0,0,{{branding.watermark_opacity}});
            z-index: -1;
        }
        {{/if}}
    </style>
</head>
<body>
    {{#if branding.watermark_enabled}}
    <div class="watermark">{{branding.watermark_text}}</div>
    {{/if}}

    <div class="header">
        <div>
            {{#if branding.logo_url}}
            <img src="{{branding.logo_url}}" alt="Logo" class="logo">
            {{/if}}
            <h1>{{agency.name}}</h1>
            <p>{{agency.address.street}}<br>
               {{agency.address.city}}, {{agency.address.country}}<br>
               {{t "phone"}}: {{agency.phone}}<br>
               {{t "email"}}: {{agency.email}}</p>
        </div>
        <div>
            <div class="invoice-number">{{invoice.number}}</div>
            <p>{{t "date"}}: {{formatDate invoice.date "DD/MM/YYYY"}}<br>
               {{t "due_date"}}: {{formatDate invoice.due_date "DD/MM/YYYY"}}</p>
        </div>
    </div>

    <div class="client-info">
        <h3>{{t "bill_to"}}</h3>
        <p><strong>{{client.name}}</strong><br>
           {{client.address.street}}<br>
           {{client.address.city}}, {{client.address.country}}<br>
           {{t "phone"}}: {{client.phone}}<br>
           {{t "email"}}: {{client.email}}</p>
    </div>

    <table class="items">
        <thead>
            <tr>
                <th>{{t "description"}}</th>
                <th>{{t "quantity"}}</th>
                <th>{{t "unit_price"}}</th>
                <th>{{t "total"}}</th>
            </tr>
        </thead>
        <tbody>
            {{#each items}}
            <tr>
                <td>{{this.description}}</td>
                <td>{{this.quantity}}</td>
                <td>{{formatCurrency this.unit_price ../invoice.currency}}</td>
                <td>{{formatCurrency this.total ../invoice.currency}}</td>
            </tr>
            {{/each}}

            <tr>
                <td colspan="3" style="text-align: right;">{{t "subtotal"}}</td>
                <td>{{formatCurrency invoice.subtotal invoice.currency}}</td>
            </tr>

            {{#if (gt invoice.tax_amount 0)}}
            <tr>
                <td colspan="3" style="text-align: right;">{{t "tax"}}</td>
                <td>{{formatCurrency invoice.tax_amount invoice.currency}}</td>
            </tr>
            {{/if}}

            {{#if (gt invoice.discount 0)}}
            <tr>
                <td colspan="3" style="text-align: right;">{{t "discount"}}</td>
                <td>-{{formatCurrency invoice.discount invoice.currency}}</td>
            </tr>
            {{/if}}

            <tr class="total-row">
                <td colspan="3" style="text-align: right;">{{t "total"}}</td>
                <td>{{formatCurrency invoice.total invoice.currency}}</td>
            </tr>
        </tbody>
    </table>

    {{#if invoice.notes}}
    <div class="notes">
        <h3>{{t "notes"}}</h3>
        <p>{{invoice.notes}}</p>
    </div>
    {{/if}}

    <footer>
        <p style="text-align: center; font-size: 10pt; color: #666;">
            {{branding.footer_text}}
        </p>
    </footer>
</body>
</html>
```

---

### 3.3 Custom Handlebars Helpers

```go
package rendering

import (
    "fmt"
    "time"
    "github.com/aymerick/raymond"
    "golang.org/x/text/language"
    "golang.org/x/text/message"
)

// RegisterCustomHelpers registers all custom Handlebars helpers
func RegisterCustomHelpers(engine *raymond.Template, locale string) {
    // Date formatting helper
    raymond.RegisterHelper("formatDate", func(date time.Time, format string) string {
        switch format {
        case "DD/MM/YYYY":
            return date.Format("02/01/2006")
        case "MM/DD/YYYY":
            return date.Format("01/02/2006")
        case "YYYY-MM-DD":
            return date.Format("2006-01-02")
        default:
            return date.Format(format)
        }
    })

    // Currency formatting helper
    raymond.RegisterHelper("formatCurrency", func(amount float64, currency string) string {
        switch currency {
        case "XOF":
            return fmt.Sprintf("%s XOF", formatNumber(amount, 0, locale))
        case "EUR":
            return fmt.Sprintf("€%s", formatNumber(amount, 2, locale))
        case "USD":
            return fmt.Sprintf("$%s", formatNumber(amount, 2, locale))
        default:
            return fmt.Sprintf("%s %s", formatNumber(amount, 2, locale), currency)
        }
    })

    // Number formatting helper
    raymond.RegisterHelper("formatNumber", func(number float64, decimals int) string {
        return formatNumber(number, decimals, locale)
    })

    // Translation helper (i18n)
    raymond.RegisterHelper("t", func(key string) string {
        return translate(key, locale)
    })

    // Comparison helpers
    raymond.RegisterHelper("eq", func(a, b interface{}) bool {
        return a == b
    })

    raymond.RegisterHelper("gt", func(a, b float64) bool {
        return a > b
    })

    raymond.RegisterHelper("lt", func(a, b float64) bool {
        return a < b
    })

    // Array helpers
    raymond.RegisterHelper("length", func(array []interface{}) int {
        return len(array)
    })

    // String helpers
    raymond.RegisterHelper("uppercase", func(s string) string {
        return strings.ToUpper(s)
    })

    raymond.RegisterHelper("lowercase", func(s string) string {
        return strings.ToLower(s)
    })
}

func formatNumber(number float64, decimals int, locale string) string {
    p := message.NewPrinter(language.Make(locale))
    format := fmt.Sprintf("%%.%df", decimals)
    return p.Sprintf(format, number)
}

func translate(key string, locale string) string {
    // Integrate with existing i18n system
    // See: frontend/maagi-ui/src/locales/enhanced/
    translations := loadTranslations(locale)
    if val, ok := translations[key]; ok {
        return val
    }
    return key // Fallback to key if translation missing
}
```

---

## 4. Multi-Tenant Security

### 4.1 Template Isolation Strategy

```go
// Template repository with strict tenant filtering
func (r *TemplateRepository) FindByID(ctx context.Context, id domain.ID) (*domain.Template, error) {
    // Extract tenant ID from context (set by auth middleware)
    tenantID := auth.GetTenantIDFromContext(ctx)

    var template domain.Template
    err := r.db.Where("id = ? AND (tenant_id = ? OR tenant_id IS NULL)", id, tenantID).
        First(&template).Error

    if err != nil {
        return nil, err
    }

    // System templates (tenant_id = NULL) can be read by all
    // Tenant templates can only be read by owning tenant

    return &template, nil
}

// List templates: user sees system templates + their tenant's templates
func (r *TemplateRepository) ListTemplates(ctx context.Context, filter TemplateFilter) ([]*domain.Template, error) {
    tenantID := auth.GetTenantIDFromContext(ctx)

    query := r.db.Where("(tenant_id = ? OR tenant_id IS NULL) AND is_active = ?",
        tenantID, true)

    if filter.DocumentType != "" {
        query = query.Where("document_type = ?", filter.DocumentType)
    }

    var templates []*domain.Template
    err := query.Order("is_default DESC, name ASC").Find(&templates).Error

    return templates, err
}
```

---

### 4.2 Template Injection Prevention

**Security Threats**:
1. **Server-Side Template Injection (SSTI)**: Malicious code in templates
2. **XSS via Templates**: JavaScript injection in generated PDFs
3. **File System Access**: Reading sensitive files via template code
4. **Infinite Loops**: DoS via recursive templates

**Mitigation Strategies**:

```go
package validators

import (
    "errors"
    "regexp"
    "strings"
)

type TemplateSecurityValidator struct {
    maxTemplateSize   int           // 500KB max
    maxNestingDepth   int           // 10 levels max
    blacklistedTags   []string
    blacklistedHelpers []string
}

func NewTemplateSecurityValidator() *TemplateSecurityValidator {
    return &TemplateSecurityValidator{
        maxTemplateSize: 512000, // 500KB
        maxNestingDepth: 10,
        blacklistedTags: []string{
            "<script",
            "<iframe",
            "<embed",
            "<object",
            "javascript:",
            "onerror=",
            "onload=",
        },
        blacklistedHelpers: []string{
            "exec",
            "eval",
            "system",
            "readFile",
            "writeFile",
        },
    }
}

func (v *TemplateSecurityValidator) ValidateTemplate(htmlTemplate string) []SecurityIssue {
    issues := []SecurityIssue{}

    // 1. Check template size
    if len(htmlTemplate) > v.maxTemplateSize {
        issues = append(issues, SecurityIssue{
            Severity: "high",
            Message:  fmt.Sprintf("Template exceeds maximum size of %d bytes", v.maxTemplateSize),
        })
    }

    // 2. Check for blacklisted HTML tags
    lowerTemplate := strings.ToLower(htmlTemplate)
    for _, tag := range v.blacklistedTags {
        if strings.Contains(lowerTemplate, tag) {
            issues = append(issues, SecurityIssue{
                Severity: "critical",
                Message:  fmt.Sprintf("Blacklisted tag detected: %s", tag),
            })
        }
    }

    // 3. Check for dangerous Handlebars helpers
    for _, helper := range v.blacklistedHelpers {
        pattern := fmt.Sprintf(`\{\{%s`, helper)
        if matched, _ := regexp.MatchString(pattern, htmlTemplate); matched {
            issues = append(issues, SecurityIssue{
                Severity: "critical",
                Message:  fmt.Sprintf("Blacklisted helper detected: %s", helper),
            })
        }
    }

    // 4. Check nesting depth
    depth := v.calculateNestingDepth(htmlTemplate)
    if depth > v.maxNestingDepth {
        issues = append(issues, SecurityIssue{
            Severity: "medium",
            Message:  fmt.Sprintf("Template nesting depth (%d) exceeds limit (%d)", depth, v.maxNestingDepth),
        })
    }

    // 5. Validate Handlebars syntax
    if err := v.validateHandlebarsSyntax(htmlTemplate); err != nil {
        issues = append(issues, SecurityIssue{
            Severity: "high",
            Message:  fmt.Sprintf("Invalid Handlebars syntax: %s", err.Error()),
        })
    }

    return issues
}

func (v *TemplateSecurityValidator) SanitizeHTML(html string) string {
    // Use bluemonday for HTML sanitization
    p := bluemonday.UGCPolicy()

    // Allow safe CSS inline styles
    p.AllowStyles("color", "font-size", "font-weight", "text-align",
                   "background-color", "margin", "padding")

    // Allow common formatting tags
    p.AllowElements("p", "div", "span", "strong", "em", "u", "br",
                     "h1", "h2", "h3", "h4", "h5", "h6",
                     "table", "thead", "tbody", "tr", "th", "td",
                     "ul", "ol", "li", "img")

    // Allow specific attributes
    p.AllowAttrs("src", "alt").OnElements("img")
    p.AllowAttrs("href").OnElements("a")
    p.AllowAttrs("colspan", "rowspan").OnElements("td", "th")

    return p.Sanitize(html)
}
```

---

### 4.3 Data Isolation in Rendering Context

```go
// RenderingContext contains all data for template rendering
type RenderingContext struct {
    // CRITICAL: Only include data the tenant owns
    TenantID      domain.ID

    // Business data (validated to belong to tenant)
    Data          map[string]interface{}

    // Branding (validated to belong to tenant)
    Branding      BrandSettings

    // System data (safe to expose)
    Language      string
    GeneratedAt   time.Time

    // NEVER include:
    // - Database connection strings
    // - API keys
    // - Other tenants' data
    // - Internal system paths
}

// BuildRenderingContext safely constructs context with validation
func (s *DocumentGenerationService) BuildRenderingContext(
    ctx context.Context,
    tenantID domain.ID,
    data map[string]interface{},
) (*RenderingContext, error) {

    // 1. Validate all data belongs to tenant
    if err := s.validateDataOwnership(ctx, tenantID, data); err != nil {
        return nil, fmt.Errorf("data validation failed: %w", err)
    }

    // 2. Fetch tenant's branding
    branding, err := s.brandRepo.FindByTenantID(ctx, tenantID)
    if err != nil {
        branding = s.getDefaultBranding()
    }

    // 3. Build safe context
    renderingCtx := &RenderingContext{
        TenantID:    tenantID,
        Data:        data,
        Branding:    *branding,
        Language:    s.getUserLanguage(ctx),
        GeneratedAt: time.Now(),
    }

    return renderingCtx, nil
}

func (s *DocumentGenerationService) validateDataOwnership(
    ctx context.Context,
    tenantID domain.ID,
    data map[string]interface{},
) error {
    // Example: Validate invoice belongs to tenant
    if invoiceID, ok := data["invoice_id"].(string); ok {
        invoice, err := s.invoiceRepo.FindByID(ctx, domain.NewID(invoiceID))
        if err != nil {
            return err
        }

        if invoice.TenantID != tenantID {
            return errors.New("invoice does not belong to tenant")
        }
    }

    // Validate other entities similarly...

    return nil
}
```

---

### 4.4 Generated Document Access Control

```go
// Document download endpoint with strict access control
func (h *DocumentHandler) DownloadDocument(c *gin.Context) {
    documentID := c.Param("id")
    tenantID := auth.GetTenantIDFromContext(c.Request.Context())
    userID := auth.GetUserIDFromContext(c.Request.Context())

    // 1. Fetch document
    doc, err := h.documentRepo.FindByID(c.Request.Context(), domain.NewID(documentID))
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Document not found"})
        return
    }

    // 2. Verify tenant ownership
    if doc.TenantID != tenantID {
        c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
        h.auditLog.LogUnauthorizedAccess(userID, documentID, "download_attempt")
        return
    }

    // 3. Check user permissions
    if !h.authService.HasPermission(c.Request.Context(), userID, "documents:read") {
        c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
        return
    }

    // 4. Generate signed URL (S3) or serve file
    signedURL, err := h.storageService.GenerateSignedURL(doc.PDFPath, 15*time.Minute)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate download link"})
        return
    }

    // 5. Audit log
    h.auditLog.LogDocumentAccess(userID, documentID, "download")

    c.JSON(http.StatusOK, gin.H{
        "download_url": signedURL,
        "expires_in": 900, // 15 minutes
    })
}
```

---

## 5. Template Management

### 5.1 Template Lifecycle

```
┌─────────────────────────────────────────────────────────────────┐
│                      Template Lifecycle                         │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  1. Create Draft                                                │
│     ├─ Agency admin creates new template                       │
│     ├─ Or clones existing system/custom template               │
│     └─ Status: DRAFT                                            │
│                                                                 │
│  2. Edit & Preview                                              │
│     ├─ Visual editor or code editor                            │
│     ├─ Live preview with sample data                           │
│     ├─ Syntax validation on save                               │
│     └─ Security validation (injection checks)                  │
│                                                                 │
│  3. Test Generation                                             │
│     ├─ Generate test PDF with real/sample data                 │
│     ├─ Review output quality                                   │
│     └─ Iterate on design                                        │
│                                                                 │
│  4. Publish                                                      │
│     ├─ Final validation (syntax + security)                    │
│     ├─ Create new version (immutable)                          │
│     ├─ Status: PUBLISHED                                        │
│     └─ Previous version: ARCHIVED                              │
│                                                                 │
│  5. Usage                                                        │
│     ├─ Documents generated with published template             │
│     ├─ Version number snapshot in each document                │
│     └─ Template changes don't affect old documents             │
│                                                                 │
│  6. Update Cycle                                                │
│     ├─ Edit creates new draft version                          │
│     ├─ Previous published version still in use                 │
│     ├─ Publish new version (increments version number)         │
│     └─ Old documents remain unchanged                          │
│                                                                 │
│  7. Archive/Deactivate                                          │
│     ├─ Template marked inactive (is_active = false)            │
│     ├─ Can't be selected for new documents                     │
│     └─ Historical documents retain their version snapshot      │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

---

### 5.2 System Templates (Read-Only Defaults)

MAAGI ships with professional, pre-built templates:

```go
// System templates (tenant_id = NULL, is_system_template = true)
var SystemTemplates = []Template{
    {
        ID:               "00000000-0000-0000-0000-000000000001",
        TenantID:         nil, // System template
        DocumentType:     TypeInvoice,
        Name:             "Standard Invoice",
        Description:      "Professional invoice template with itemized billing",
        Category:         "default",
        IsDefault:        true,
        IsSystemTemplate: true,
        SupportedLanguages: []string{"en", "fr"},
    },
    {
        ID:               "00000000-0000-0000-0000-000000000002",
        TenantID:         nil,
        DocumentType:     TypeLease,
        Name:             "Standard Residential Lease",
        Description:      "Comprehensive lease agreement for residential properties",
        Category:         "default",
        IsDefault:        true,
        IsSystemTemplate: true,
        SupportedLanguages: []string{"en", "fr"},
    },
    {
        ID:               "00000000-0000-0000-0000-000000000003",
        TenantID:         nil,
        DocumentType:     TypeContract,
        Name:             "Property Management Contract",
        Description:      "Agreement between property owner and management agency",
        Category:         "default",
        IsDefault:        true,
        IsSystemTemplate: true,
        SupportedLanguages: []string{"en", "fr"},
    },
    // More system templates...
}
```

**Template Cloning**:
```go
// Agency can clone system template and customize
func (s *TemplateService) CloneTemplate(
    ctx context.Context,
    sourceTemplateID domain.ID,
    newName string,
) (*domain.Template, error) {

    // Fetch source template (can be system or another tenant's if shared)
    source, err := s.templateRepo.FindByID(ctx, sourceTemplateID)
    if err != nil {
        return nil, err
    }

    tenantID := auth.GetTenantIDFromContext(ctx)

    // Create new template for tenant
    newTemplate := &domain.Template{
        ID:                domain.NewID(),
        TenantID:          &tenantID,
        DocumentType:      source.DocumentType,
        Name:              newName,
        Description:       fmt.Sprintf("Based on: %s", source.Name),
        Category:          source.Category,
        IsDefault:         false,
        IsActive:          true,
        IsSystemTemplate:  false,
        BasedOnTemplateID: &source.ID,
        SupportedLanguages: source.SupportedLanguages,
        RequiredVariables: source.RequiredVariables,
        OptionalVariables: source.OptionalVariables,
        CreatedAt:         time.Now(),
        CreatedBy:         auth.GetUserIDFromContext(ctx),
    }

    // Clone current version
    newVersion := &domain.TemplateVersion{
        ID:             domain.NewID(),
        TemplateID:     newTemplate.ID,
        VersionNumber:  1,
        HTMLTemplate:   source.CurrentVersion.HTMLTemplate,
        CSSContent:     source.CurrentVersion.CSSContent,
        HeaderTemplate: source.CurrentVersion.HeaderTemplate,
        FooterTemplate: source.CurrentVersion.FooterTemplate,
        ChangeLog:      "Cloned from system template",
        PublishedAt:    time.Now(),
        PublishedBy:    auth.GetUserIDFromContext(ctx),
        Status:         VersionDraft, // Start as draft
    }

    newTemplate.CurrentVersion = newVersion
    newTemplate.Versions = []domain.TemplateVersion{*newVersion}
    newTemplate.VersionNumber = 1

    // Save
    if err := s.templateRepo.Save(ctx, newTemplate); err != nil {
        return nil, err
    }

    return newTemplate, nil
}
```

---

## 6. Integration Architecture

### 6.1 Service-to-Service Integration Pattern

```go
// Financial module calls Documents module to generate invoice PDF
package services

import (
    "context"
    "maagi/internal/modules/documents/application/services"
    "maagi/internal/modules/documents/domain"
)

type BaseInvoiceService struct {
    invoiceRepo       domain.InvoiceRepository
    documentService   *services.DocumentGenerationService  // NEW
    // ... other dependencies
}

func (s *BaseInvoiceService) CreateInvoice(
    ctx context.Context,
    cmd CreateInvoiceCommand,
) (*domain.Invoice, error) {

    // 1. Create invoice (existing logic)
    invoice := domain.NewInvoice(cmd)
    if err := s.invoiceRepo.Save(ctx, invoice); err != nil {
        return nil, err
    }

    // 2. Generate PDF via Documents module
    doc, err := s.documentService.GenerateDocument(ctx, services.GenerateDocumentCommand{
        TenantID:     invoice.TenantID,
        DocumentType: documents.TypeInvoice,
        TemplateID:   nil, // Use default template
        Data: map[string]interface{}{
            "invoice_id": invoice.ID.String(),
            // Documents module will fetch full invoice data
        },
        Metadata: documents.Metadata{
            GeneratedBy:   auth.GetUserIDFromContext(ctx),
            RelatedEntity: fmt.Sprintf("invoice:%s", invoice.ID),
            Language:      cmd.Language,
        },
    })

    if err != nil {
        // Log error but don't fail invoice creation
        s.logger.Error("Failed to generate invoice PDF",
            "invoiceID", invoice.ID,
            "error", err)
    } else {
        // Update invoice with PDF path
        invoice.SetPDFPath(doc.PDFPath)
        s.invoiceRepo.Update(ctx, invoice)
    }

    return invoice, nil
}
```

---

### 6.2 Event-Driven Integration (Optional)

For asynchronous document generation:

```go
// Financial module publishes event
invoice.AddEvent(domain.NewInvoiceCreatedEvent(invoice))

// Documents module subscribes and generates PDF in background
func (h *InvoiceCreatedHandler) Handle(ctx context.Context, event InvoiceCreatedEvent) error {
    return h.documentService.GenerateDocumentAsync(ctx, GenerateDocumentCommand{
        TenantID:     event.TenantID,
        DocumentType: documents.TypeInvoice,
        Data: map[string]interface{}{
            "invoice_id": event.InvoiceID,
        },
    })
}
```

**Trade-offs**:
- ✅ Non-blocking invoice creation
- ✅ Retries on failure
- ❌ Eventual consistency (PDF not immediately available)
- ❌ More complex error handling

**Recommendation**: Use **direct service calls** for critical documents (invoices, contracts), **events** for optional documents (reports, letters).

---

## 7. Document Generation Flow

### 7.1 Synchronous Generation Flow

```
┌─────────────────────────────────────────────────────────────────┐
│                 Synchronous Document Generation                 │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  1. API Request                                                 │
│     POST /api/v1/documents/generate                            │
│     {                                                            │
│       "document_type": "invoice",                              │
│       "template_id": "uuid",                                   │
│       "data": { "invoice_id": "..." }                          │
│     }                                                            │
│                                                                 │
│  2. DocumentGenerationService                                   │
│     ├─ Validate request (tenant, permissions)                  │
│     ├─ Fetch template (with version)                           │
│     ├─ Fetch business data (invoice from Financial module)     │
│     ├─ Fetch branding settings                                 │
│     └─ Build rendering context                                 │
│                                                                 │
│  3. TemplateRenderingService                                    │
│     ├─ Load Handlebars template                                │
│     ├─ Register custom helpers                                 │
│     ├─ Render HTML with data                                   │
│     └─ Sanitize output HTML                                    │
│                                                                 │
│  4. PDFConversionService                                        │
│     ├─ Convert HTML to PDF (wkhtmltopdf/Chromium)             │
│     ├─ Apply watermark (if needed)                             │
│     └─ Optimize PDF size                                       │
│                                                                 │
│  5. DocumentStorageService                                      │
│     ├─ Generate document number (INV-2025-001)                 │
│     ├─ Upload PDF to S3/MinIO                                  │
│     ├─ Store document metadata in database                     │
│     └─ Create audit log entry                                  │
│                                                                 │
│  6. Response                                                     │
│     {                                                            │
│       "document_id": "uuid",                                   │
│       "document_number": "INV-2025-001",                       │
│       "pdf_url": "https://s3.../invoice.pdf",                  │
│       "generated_at": "2025-11-09T10:30:00Z"                   │
│     }                                                            │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘

**Performance**: 500-1500ms end-to-end
```

---

### 7.2 Asynchronous Generation Flow (for bulk/heavy documents)

```
┌─────────────────────────────────────────────────────────────────┐
│                Asynchronous Document Generation                 │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  1. API Request                                                 │
│     POST /api/v1/documents/generate-async                      │
│     Response (immediate):                                       │
│     {                                                            │
│       "job_id": "uuid",                                        │
│       "status": "queued",                                      │
│       "estimated_completion": "2025-11-09T10:35:00Z"           │
│     }                                                            │
│                                                                 │
│  2. Job Queue (NATS JetStream)                                 │
│     ├─ Enqueue generation job                                  │
│     ├─ Priority: high (invoices) / normal (reports)            │
│     └─ Retry policy: 3 attempts with exponential backoff       │
│                                                                 │
│  3. Background Worker Pool                                      │
│     ├─ 5 concurrent workers                                    │
│     ├─ Process jobs from queue                                 │
│     └─ Update job status in database                           │
│                                                                 │
│  4. Generation Process (same as synchronous)                    │
│     ├─ Render template                                         │
│     ├─ Convert to PDF                                          │
│     └─ Store in S3                                             │
│                                                                 │
│  5. Notification                                                │
│     ├─ WebSocket notification to user                          │
│     ├─ Email with download link (optional)                     │
│     └─ Update job status: "completed"                          │
│                                                                 │
│  6. Status Check API                                            │
│     GET /api/v1/documents/jobs/{job_id}                        │
│     {                                                            │
│       "job_id": "uuid",                                        │
│       "status": "completed",                                   │
│       "document_id": "uuid",                                   │
│       "pdf_url": "https://s3.../invoice.pdf"                   │
│     }                                                            │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘

**Use Cases**:
- Bulk invoice generation (100+ invoices)
- Complex reports with heavy charts
- Year-end statements
```

---

## 8. Recurring Document Generation

### 8.1 Overview

Recurring document generation is essential for automated business operations. MAAGI needs to automatically generate documents on schedules for:

**Monthly Documents**:
- **Rent Invoices**: Generate on the 1st of each month for all active leases
- **Payment Statements**: Generate on the 5th for previous month's transactions
- **Late Payment Notices**: Generate on the 10th for overdue invoices

**Quarterly Documents**:
- **Owner Statements**: Property performance reports every quarter
- **Commission Reports**: Agency commission summaries
- **Occupancy Reports**: Vacancy and occupancy analytics

**Annual Documents**:
- **Tax Documents**: Annual rent declarations (IFU in Côte d'Ivoire)
- **Year-End Statements**: Full financial year summary
- **Lease Renewal Notices**: 60 days before lease expiration

**Event-Based Recurring**:
- **Lease Anniversary Documents**: Generate on each yearly anniversary
- **Maintenance Schedule Reports**: Monthly maintenance activity summaries

---

### 8.2 Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│              Recurring Document Generation System               │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  ┌─────────────────────┐         ┌────────────────────────┐   │
│  │  Document Scheduler │────────▶│  NATS JetStream Queue  │   │
│  │   (Cron Service)    │         │   (Job Distribution)   │   │
│  └─────────────────────┘         └────────────────────────┘   │
│           │                                 │                  │
│           │ Schedules                       │ Consumes         │
│           ▼                                 ▼                  │
│  ┌─────────────────────┐         ┌────────────────────────┐   │
│  │  Schedule Registry  │         │ Document Worker Pool   │   │
│  │  (Database/Config)  │         │   (5-10 workers)       │   │
│  └─────────────────────┘         └────────────────────────┘   │
│                                            │                   │
│                                            │ Generates         │
│                                            ▼                   │
│                              ┌──────────────────────────────┐ │
│                              │ Document Generation Service  │ │
│                              │  (Render + Store + Notify)   │ │
│                              └──────────────────────────────┘ │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

---

### 8.3 Domain Model Extensions

#### RecurringSchedule Entity

```go
package domain

// RecurringSchedule defines a recurring document generation schedule
type RecurringSchedule struct {
    ID              domain.ID
    TenantID        domain.ID

    // Schedule Details
    Name            string           // "Monthly Rent Invoices"
    Description     string
    DocumentType    DocumentType     // TypeInvoice, TypeStatement, etc.
    TemplateID      domain.ID        // Template to use

    // Recurrence Pattern
    RecurrenceType  RecurrenceType   // monthly, quarterly, annually, custom
    CronExpression  string           // "0 0 1 * *" = 1st of month at midnight
    Timezone        string           // "Africa/Abidjan"

    // Execution Settings
    IsActive        bool
    StartDate       time.Time
    EndDate         *time.Time       // Optional end date
    LastRunAt       *time.Time
    NextRunAt       time.Time

    // Data Source Configuration
    DataSource      DataSourceConfig // How to fetch data for generation

    // Notification Settings
    NotifyOnSuccess bool
    NotifyOnFailure bool
    NotificationEmail string

    // Audit
    CreatedAt       time.Time
    UpdatedAt       time.Time
    CreatedBy       domain.ID
    UpdatedBy       domain.ID
}

type RecurrenceType string

const (
    RecurrenceMonthly    RecurrenceType = "monthly"
    RecurrenceQuarterly  RecurrenceType = "quarterly"
    RecurrenceAnnually   RecurrenceType = "annually"
    RecurrenceWeekly     RecurrenceType = "weekly"
    RecurrenceCustom     RecurrenceType = "custom"  // Uses cron expression
)

// DataSourceConfig defines how to fetch data for document generation
type DataSourceConfig struct {
    SourceType      string           // "active_leases", "overdue_invoices", "custom_query"

    // For active_leases
    LeaseStatuses   []string         // ["active", "renewed"]

    // For overdue_invoices
    DaysOverdue     int              // Generate notice if > X days

    // For custom queries
    CustomFilters   map[string]interface{}

    // Template variable mappings
    VariableMapping map[string]string
}
```

---

#### ScheduleExecution Entity (Audit Trail)

```go
// ScheduleExecution tracks each execution of a recurring schedule
type ScheduleExecution struct {
    ID              domain.ID
    ScheduleID      domain.ID
    TenantID        domain.ID

    // Execution Details
    ExecutedAt      time.Time
    Status          ExecutionStatus  // success, failed, partial

    // Results
    DocumentsGenerated int
    DocumentIDs       []domain.ID

    // Errors
    ErrorCount      int
    ErrorMessages   []string

    // Performance
    DurationMs      int64

    // Metadata
    TriggeredBy     string           // "scheduler", "manual", "retry"
}

type ExecutionStatus string

const (
    ExecutionSuccess  ExecutionStatus = "success"
    ExecutionFailed   ExecutionStatus = "failed"
    ExecutionPartial  ExecutionStatus = "partial"  // Some succeeded, some failed
)
```

---

### 8.4 Scheduler Implementation

#### Cron-Based Scheduler Service

```go
package services

import (
    "context"
    "time"
    "github.com/robfig/cron/v3"
    "maagi/internal/modules/documents/domain"
)

type DocumentSchedulerService struct {
    cronScheduler    *cron.Cron
    scheduleRepo     domain.RecurringScheduleRepository
    queueService     *DocumentQueueService
    logger           Logger
}

func NewDocumentSchedulerService(
    scheduleRepo domain.RecurringScheduleRepository,
    queueService *DocumentQueueService,
) *DocumentSchedulerService {

    // Create cron scheduler with timezone support
    location, _ := time.LoadLocation("Africa/Abidjan")
    cronScheduler := cron.New(cron.WithLocation(location))

    return &DocumentSchedulerService{
        cronScheduler:    cronScheduler,
        scheduleRepo:     scheduleRepo,
        queueService:     queueService,
    }
}

// Start initializes all active schedules
func (s *DocumentSchedulerService) Start(ctx context.Context) error {
    s.logger.Info("Starting document scheduler...")

    // Load all active schedules from database
    schedules, err := s.scheduleRepo.FindActive(ctx)
    if err != nil {
        return fmt.Errorf("failed to load schedules: %w", err)
    }

    // Register each schedule
    for _, schedule := range schedules {
        if err := s.registerSchedule(ctx, schedule); err != nil {
            s.logger.Error("Failed to register schedule",
                "scheduleID", schedule.ID,
                "error", err)
            continue
        }
    }

    // Start cron scheduler
    s.cronScheduler.Start()
    s.logger.Info("Document scheduler started",
        "activeSchedules", len(schedules))

    return nil
}

// registerSchedule adds a schedule to the cron scheduler
func (s *DocumentSchedulerService) registerSchedule(
    ctx context.Context,
    schedule *domain.RecurringSchedule,
) error {

    // Add cron job
    _, err := s.cronScheduler.AddFunc(schedule.CronExpression, func() {
        s.executeSchedule(context.Background(), schedule)
    })

    if err != nil {
        return fmt.Errorf("invalid cron expression: %w", err)
    }

    // Update next run time
    schedule.NextRunAt = s.getNextRunTime(schedule.CronExpression)
    s.scheduleRepo.Update(ctx, schedule)

    s.logger.Info("Registered schedule",
        "scheduleID", schedule.ID,
        "name", schedule.Name,
        "cron", schedule.CronExpression,
        "nextRun", schedule.NextRunAt)

    return nil
}

// executeSchedule runs a recurring schedule
func (s *DocumentSchedulerService) executeSchedule(
    ctx context.Context,
    schedule *domain.RecurringSchedule,
) {

    s.logger.Info("Executing recurring schedule",
        "scheduleID", schedule.ID,
        "name", schedule.Name)

    executionStart := time.Now()
    execution := &domain.ScheduleExecution{
        ID:         domain.NewID(),
        ScheduleID: schedule.ID,
        TenantID:   schedule.TenantID,
        ExecutedAt: executionStart,
        TriggeredBy: "scheduler",
    }

    // 1. Fetch data based on DataSource configuration
    data, err := s.fetchDataForSchedule(ctx, schedule)
    if err != nil {
        execution.Status = domain.ExecutionFailed
        execution.ErrorMessages = []string{err.Error()}
        s.saveExecution(ctx, execution)
        s.notifyFailure(schedule, err)
        return
    }

    if len(data) == 0 {
        s.logger.Info("No data to process for schedule",
            "scheduleID", schedule.ID)
        execution.Status = domain.ExecutionSuccess
        execution.DocumentsGenerated = 0
        s.saveExecution(ctx, execution)
        return
    }

    // 2. Queue document generation jobs
    successCount := 0
    failureCount := 0
    documentIDs := []domain.ID{}
    errorMessages := []string{}

    for _, item := range data {
        job := GenerateDocumentJob{
            TenantID:     schedule.TenantID,
            DocumentType: schedule.DocumentType,
            TemplateID:   schedule.TemplateID,
            Data:         item,
            ScheduleID:   &schedule.ID,
            Priority:     "normal",
        }

        // Queue for async generation
        docID, err := s.queueService.EnqueueDocumentGeneration(ctx, job)
        if err != nil {
            failureCount++
            errorMessages = append(errorMessages,
                fmt.Sprintf("Failed to queue document: %s", err.Error()))
            continue
        }

        successCount++
        documentIDs = append(documentIDs, docID)
    }

    // 3. Update execution record
    execution.DocumentsGenerated = successCount
    execution.DocumentIDs = documentIDs
    execution.ErrorCount = failureCount
    execution.ErrorMessages = errorMessages
    execution.DurationMs = time.Since(executionStart).Milliseconds()

    if failureCount == 0 {
        execution.Status = domain.ExecutionSuccess
    } else if successCount > 0 {
        execution.Status = domain.ExecutionPartial
    } else {
        execution.Status = domain.ExecutionFailed
    }

    s.saveExecution(ctx, execution)

    // 4. Update schedule last run time
    schedule.LastRunAt = &executionStart
    schedule.NextRunAt = s.getNextRunTime(schedule.CronExpression)
    s.scheduleRepo.Update(ctx, schedule)

    // 5. Send notifications
    if execution.Status == domain.ExecutionFailed && schedule.NotifyOnFailure {
        s.notifyFailure(schedule, fmt.Errorf("%d failures", failureCount))
    } else if execution.Status == domain.ExecutionSuccess && schedule.NotifyOnSuccess {
        s.notifySuccess(schedule, successCount)
    }

    s.logger.Info("Schedule execution completed",
        "scheduleID", schedule.ID,
        "status", execution.Status,
        "generated", successCount,
        "failed", failureCount,
        "duration", execution.DurationMs)
}

// fetchDataForSchedule retrieves data based on schedule configuration
func (s *DocumentSchedulerService) fetchDataForSchedule(
    ctx context.Context,
    schedule *domain.RecurringSchedule,
) ([]map[string]interface{}, error) {

    switch schedule.DataSource.SourceType {
    case "active_leases":
        return s.fetchActiveLeases(ctx, schedule)

    case "overdue_invoices":
        return s.fetchOverdueInvoices(ctx, schedule)

    case "monthly_statements":
        return s.fetchMonthlyStatementData(ctx, schedule)

    case "custom_query":
        return s.executeCustomQuery(ctx, schedule)

    default:
        return nil, fmt.Errorf("unknown data source type: %s",
            schedule.DataSource.SourceType)
    }
}

// fetchActiveLeases retrieves all active leases for rent invoice generation
func (s *DocumentSchedulerService) fetchActiveLeases(
    ctx context.Context,
    schedule *domain.RecurringSchedule,
) ([]map[string]interface{}, error) {

    // Call Rental module to get active leases
    leases, err := s.rentalService.GetActiveLeases(ctx, schedule.TenantID,
        schedule.DataSource.LeaseStatuses)
    if err != nil {
        return nil, err
    }

    // Transform to document generation data
    data := make([]map[string]interface{}, len(leases))
    for i, lease := range leases {
        data[i] = map[string]interface{}{
            "lease_id":      lease.ID.String(),
            "property_id":   lease.PropertyID.String(),
            "tenant_id":     lease.TenantUserID.String(),
            "monthly_rent":  lease.MonthlyRent,
            "currency":      lease.Currency,
            "due_date":      s.calculateDueDate(lease),
        }
    }

    return data, nil
}

// fetchOverdueInvoices retrieves overdue invoices for late payment notices
func (s *DocumentSchedulerService) fetchOverdueInvoices(
    ctx context.Context,
    schedule *domain.RecurringSchedule,
) ([]map[string]interface{}, error) {

    daysOverdue := schedule.DataSource.DaysOverdue
    cutoffDate := time.Now().AddDate(0, 0, -daysOverdue)

    // Call Financial module to get overdue invoices
    invoices, err := s.financialService.GetOverdueInvoices(ctx,
        schedule.TenantID, cutoffDate)
    if err != nil {
        return nil, err
    }

    // Transform to document data
    data := make([]map[string]interface{}, len(invoices))
    for i, invoice := range invoices {
        data[i] = map[string]interface{}{
            "invoice_id":         invoice.ID.String(),
            "invoice_number":     invoice.InvoiceNumber.String(),
            "client_id":          invoice.ClientID.String(),
            "outstanding_balance": invoice.OutstandingBalance,
            "due_date":           invoice.DueDate,
            "days_overdue":       int(time.Since(invoice.DueDate).Hours() / 24),
        }
    }

    return data, nil
}
```

---

### 8.5 Common Recurring Schedules

#### Monthly Rent Invoice Generation

```go
// Example: Create recurring schedule for monthly rent invoices
func CreateMonthlyRentInvoiceSchedule(
    ctx context.Context,
    tenantID domain.ID,
) (*domain.RecurringSchedule, error) {

    schedule := &domain.RecurringSchedule{
        ID:           domain.NewID(),
        TenantID:     tenantID,
        Name:         "Monthly Rent Invoices",
        Description:  "Generate rent invoices on 1st of each month for all active leases",
        DocumentType: domain.TypeInvoice,
        TemplateID:   getDefaultInvoiceTemplate(tenantID),

        // Recurrence: 1st of every month at 00:00 (midnight)
        RecurrenceType: domain.RecurrenceMonthly,
        CronExpression: "0 0 1 * *",
        Timezone:       "Africa/Abidjan",

        IsActive:    true,
        StartDate:   time.Now(),
        NextRunAt:   getNextFirstOfMonth(),

        DataSource: domain.DataSourceConfig{
            SourceType:    "active_leases",
            LeaseStatuses: []string{"active", "renewed"},

            VariableMapping: map[string]string{
                "lease_id":     "lease.id",
                "property_id":  "lease.property_id",
                "tenant_id":    "lease.tenant_user_id",
                "monthly_rent": "lease.monthly_rent",
                "currency":     "lease.currency",
            },
        },

        NotifyOnSuccess: false,  // Too many, don't notify
        NotifyOnFailure: true,   // Critical, notify on failure
        NotificationEmail: "admin@maagi-demo.com",
    }

    return scheduleService.CreateSchedule(ctx, schedule)
}
```

**Cron Expression Examples**:
```
0 0 1 * *          # 1st of month at midnight (rent invoices)
0 0 5 * *          # 5th of month at midnight (statements)
0 0 10 * *         # 10th of month at midnight (late notices)
0 0 1 1,4,7,10 *   # 1st of Jan, Apr, Jul, Oct (quarterly reports)
0 0 1 1 *          # 1st of January (annual tax documents)
0 0 * * 1          # Every Monday at midnight (weekly reports)
0 9 * * *          # Every day at 9 AM (daily summaries)
```

---

#### Quarterly Owner Statements

```go
// Example: Quarterly owner statements
func CreateQuarterlyOwnerStatementSchedule(
    ctx context.Context,
    tenantID domain.ID,
) (*domain.RecurringSchedule, error) {

    return &domain.RecurringSchedule{
        ID:           domain.NewID(),
        TenantID:     tenantID,
        Name:         "Quarterly Owner Statements",
        Description:  "Generate financial statements for property owners every quarter",
        DocumentType: domain.TypeStatement,
        TemplateID:   getOwnerStatementTemplate(tenantID),

        // Recurrence: 1st of Jan, Apr, Jul, Oct at 08:00
        RecurrenceType: domain.RecurrenceQuarterly,
        CronExpression: "0 8 1 1,4,7,10 *",
        Timezone:       "Africa/Abidjan",

        IsActive:  true,
        StartDate: time.Now(),

        DataSource: domain.DataSourceConfig{
            SourceType: "owner_properties",

            CustomFilters: map[string]interface{}{
                "has_active_leases": true,
                "owner_type":        "individual",
            },

            VariableMapping: map[string]string{
                "owner_id":    "owner.id",
                "property_id": "property.id",
                "quarter":     "current_quarter",
            },
        },

        NotifyOnSuccess: true,
        NotifyOnFailure: true,
        NotificationEmail: "finance@maagi-demo.com",
    }
}
```

---

#### Annual Tax Documents

```go
// Example: Annual tax declaration documents (IFU for Côte d'Ivoire)
func CreateAnnualTaxDocumentSchedule(
    ctx context.Context,
    tenantID domain.ID,
) (*domain.RecurringSchedule, error) {

    return &domain.RecurringSchedule{
        ID:           domain.NewID(),
        TenantID:     tenantID,
        Name:         "Annual Tax Documents (IFU)",
        Description:  "Generate annual rent declaration for tax purposes",
        DocumentType: domain.TypeReport,
        TemplateID:   getTaxDeclarationTemplate(tenantID),

        // Recurrence: January 15th at 09:00 (before tax deadline)
        RecurrenceType: domain.RecurrenceAnnually,
        CronExpression: "0 9 15 1 *",
        Timezone:       "Africa/Abidjan",

        IsActive:  true,
        StartDate: time.Now(),

        DataSource: domain.DataSourceConfig{
            SourceType: "annual_rent_summary",

            CustomFilters: map[string]interface{}{
                "year":          time.Now().Year() - 1,  // Previous year
                "include_taxes": true,
            },

            VariableMapping: map[string]string{
                "owner_id":     "owner.id",
                "tax_year":     "year",
                "total_rent":   "annual_rent_collected",
                "tax_withheld": "total_tax_amount",
            },
        },

        NotifyOnSuccess: true,
        NotifyOnFailure: true,
        NotificationEmail: "tax@maagi-demo.com",
    }
}
```

---

### 8.6 Management UI

#### Recurring Schedule Management Interface

```
┌─────────────────────────────────────────────────────────────────┐
│  ⏰ Recurring Document Schedules              [Agency Dashboard] │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  [+ Create New Schedule]  [Import Schedule]  [View Execution Log]│
│                                                                 │
│  Active Schedules (3)                                           │
│  ┌───────────────────────────────────────────────────────────┐ │
│  │  ✓ Monthly Rent Invoices                      [ACTIVE ●]  │ │
│  │    Type: Invoice  |  Runs: 1st of month at 00:00          │ │
│  │    Last Run: Nov 1, 2025 (150 invoices generated)         │ │
│  │    Next Run: Dec 1, 2025 at 00:00                         │ │
│  │    [Edit] [Pause] [Run Now] [View History]                │ │
│  ├───────────────────────────────────────────────────────────┤ │
│  │  ✓ Late Payment Notices                       [ACTIVE ●]  │ │
│  │    Type: Letter  |  Runs: 10th of month at 09:00          │ │
│  │    Last Run: Nov 10, 2025 (12 notices sent)               │ │
│  │    Next Run: Dec 10, 2025 at 09:00                        │ │
│  │    [Edit] [Pause] [Run Now] [View History]                │ │
│  ├───────────────────────────────────────────────────────────┤ │
│  │  ✓ Quarterly Owner Statements                 [ACTIVE ●]  │ │
│  │    Type: Statement  |  Runs: 1st of quarter at 08:00      │ │
│  │    Last Run: Oct 1, 2025 (25 statements generated)        │ │
│  │    Next Run: Jan 1, 2026 at 08:00                         │ │
│  │    [Edit] [Pause] [Run Now] [View History]                │ │
│  └───────────────────────────────────────────────────────────┘ │
│                                                                 │
│  Paused Schedules (1)                                           │
│  ┌───────────────────────────────────────────────────────────┐ │
│  │  ⏸️ Weekly Activity Reports                   [PAUSED ○]  │ │
│  │    Type: Report  |  Runs: Every Monday at 09:00           │ │
│  │    Last Run: Oct 28, 2025                                 │ │
│  │    [Edit] [Resume] [Delete]                               │ │
│  └───────────────────────────────────────────────────────────┘ │
│                                                                 │
│  📊 Execution Statistics (Last 30 Days)                         │
│  ┌───────────────────────────────────────────────────────────┐ │
│  │  Total Executions: 45                                     │ │
│  │  Success Rate: 98% (44/45)                                │ │
│  │  Documents Generated: 2,847                               │ │
│  │  Failed Executions: 1                                     │ │
│  │  Average Duration: 3.2 minutes                            │ │
│  └───────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────────┘
```

---

#### Create/Edit Schedule Interface

```
┌─────────────────────────────────────────────────────────────────┐
│  ⏰ Create Recurring Schedule                 [Agency Dashboard] │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  Basic Information                                              │
│  ┌───────────────────────────────────────────────────────────┐ │
│  │  Schedule Name: [Monthly Rent Invoices_____________]      │ │
│  │  Description:   [Generate invoices for active leases__]   │ │
│  │  Document Type: [Invoice ▼]                               │ │
│  │  Template:      [Standard Invoice ▼]                      │ │
│  └───────────────────────────────────────────────────────────┘ │
│                                                                 │
│  Recurrence Pattern                                             │
│  ┌───────────────────────────────────────────────────────────┐ │
│  │  Frequency: ● Monthly  ○ Quarterly  ○ Annually           │ │
│  │            ○ Weekly    ○ Custom (cron expression)         │ │
│  │                                                            │ │
│  │  Run on:   Day [1 ▼] of month at [00:00 ▼]              │ │
│  │  Timezone: [Africa/Abidjan ▼]                            │ │
│  │                                                            │ │
│  │  Preview: "Runs on 1st of every month at midnight"       │ │
│  │  Next 5 executions:                                       │ │
│  │    • Dec 1, 2025 at 00:00                                │ │
│  │    • Jan 1, 2026 at 00:00                                │ │
│  │    • Feb 1, 2026 at 00:00                                │ │
│  │    • Mar 1, 2026 at 00:00                                │ │
│  │    • Apr 1, 2026 at 00:00                                │ │
│  │                                                            │ │
│  │  ☑ Advanced: Cron Expression [0 0 1 * *___________]      │ │
│  └───────────────────────────────────────────────────────────┘ │
│                                                                 │
│  Data Source                                                    │
│  ┌───────────────────────────────────────────────────────────┐ │
│  │  Source Type: [Active Leases ▼]                          │ │
│  │                                                            │ │
│  │  Lease Statuses: ☑ Active  ☑ Renewed  ☐ Pending         │ │
│  │                                                            │ │
│  │  Filters:                                                 │ │
│  │  ☑ Only leases with payment_day = 1-5 of month          │ │
│  │  ☐ Exclude leases with outstanding invoices              │ │
│  │  ☐ Custom filter (advanced)                              │ │
│  └───────────────────────────────────────────────────────────┘ │
│                                                                 │
│  Schedule Duration                                              │
│  ┌───────────────────────────────────────────────────────────┐ │
│  │  Start Date: [2025-12-01________]                        │ │
│  │  End Date:   ○ Never  ● On date [2026-12-31_______]     │ │
│  └───────────────────────────────────────────────────────────┘ │
│                                                                 │
│  Notifications                                                  │
│  ┌───────────────────────────────────────────────────────────┐ │
│  │  ☑ Notify on successful execution                        │ │
│  │  ☑ Notify on failed execution                            │ │
│  │  Email: [admin@maagi-demo.com___________________]        │ │
│  └───────────────────────────────────────────────────────────┘ │
│                                                                 │
│  [Test Run with Sample Data] [Save as Draft] [Activate Schedule]│
└─────────────────────────────────────────────────────────────────┘
```

---

### 8.7 Database Schema Extensions

```sql
-- Recurring schedules table
CREATE TABLE documents_management.recurring_schedules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id),

    name VARCHAR(255) NOT NULL,
    description TEXT,
    document_type VARCHAR(50) NOT NULL,
    template_id UUID NOT NULL REFERENCES documents_management.templates(id),

    recurrence_type VARCHAR(20) NOT NULL,
    cron_expression VARCHAR(100) NOT NULL,
    timezone VARCHAR(50) DEFAULT 'Africa/Abidjan',

    is_active BOOLEAN DEFAULT TRUE,
    start_date DATE NOT NULL,
    end_date DATE,
    last_run_at TIMESTAMP,
    next_run_at TIMESTAMP,

    data_source_config JSONB NOT NULL,

    notify_on_success BOOLEAN DEFAULT FALSE,
    notify_on_failure BOOLEAN DEFAULT TRUE,
    notification_email VARCHAR(255),

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_by UUID REFERENCES users(id),
    updated_by UUID REFERENCES users(id)
);

CREATE INDEX idx_recurring_schedules_tenant ON documents_management.recurring_schedules(tenant_id);
CREATE INDEX idx_recurring_schedules_active ON documents_management.recurring_schedules(is_active);
CREATE INDEX idx_recurring_schedules_next_run ON documents_management.recurring_schedules(next_run_at);

-- Schedule executions table (audit trail)
CREATE TABLE documents_management.schedule_executions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    schedule_id UUID NOT NULL REFERENCES documents_management.recurring_schedules(id) ON DELETE CASCADE,
    tenant_id UUID NOT NULL REFERENCES tenants(id),

    executed_at TIMESTAMP NOT NULL,
    status VARCHAR(20) NOT NULL,

    documents_generated INT DEFAULT 0,
    document_ids UUID[] DEFAULT ARRAY[]::UUID[],

    error_count INT DEFAULT 0,
    error_messages TEXT[] DEFAULT ARRAY[]::TEXT[],

    duration_ms BIGINT,
    triggered_by VARCHAR(50) DEFAULT 'scheduler',

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_schedule_executions_schedule ON documents_management.schedule_executions(schedule_id);
CREATE INDEX idx_schedule_executions_tenant ON documents_management.schedule_executions(tenant_id);
CREATE INDEX idx_schedule_executions_executed_at ON documents_management.schedule_executions(executed_at);
CREATE INDEX idx_schedule_executions_status ON documents_management.schedule_executions(status);
```

---

### 8.8 Error Handling & Retry Logic

```go
// Retry configuration for failed schedule executions
type RetryConfig struct {
    MaxRetries      int           // 3 attempts
    InitialDelay    time.Duration // 5 minutes
    MaxDelay        time.Duration // 1 hour
    BackoffFactor   float64       // 2.0 (exponential)
}

// Retry failed execution with exponential backoff
func (s *DocumentSchedulerService) retryFailedExecution(
    ctx context.Context,
    execution *domain.ScheduleExecution,
    retryCount int,
) {

    if retryCount >= s.retryConfig.MaxRetries {
        s.logger.Error("Max retries exceeded for schedule execution",
            "executionID", execution.ID,
            "scheduleID", execution.ScheduleID)

        // Send critical alert
        s.alertService.SendCriticalAlert(
            "Recurring document generation failed after max retries",
            execution,
        )
        return
    }

    // Calculate backoff delay
    delay := time.Duration(float64(s.retryConfig.InitialDelay) *
        math.Pow(s.retryConfig.BackoffFactor, float64(retryCount)))

    if delay > s.retryConfig.MaxDelay {
        delay = s.retryConfig.MaxDelay
    }

    s.logger.Info("Scheduling retry for failed execution",
        "executionID", execution.ID,
        "retryCount", retryCount,
        "delay", delay)

    // Schedule retry
    time.AfterFunc(delay, func() {
        schedule, _ := s.scheduleRepo.FindByID(ctx, execution.ScheduleID)
        s.executeSchedule(ctx, schedule)
    })
}
```

---

### 8.9 Monitoring & Alerting

#### Prometheus Metrics

```go
// Metrics for recurring document generation
var (
    scheduleExecutionsTotal = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "documents_schedule_executions_total",
            Help: "Total number of recurring schedule executions",
        },
        []string{"schedule_id", "status"},
    )

    scheduleExecutionDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name:    "documents_schedule_execution_duration_seconds",
            Help:    "Duration of schedule executions",
            Buckets: prometheus.ExponentialBuckets(1, 2, 10), // 1s to 512s
        },
        []string{"schedule_id"},
    )

    documentsGeneratedBySchedule = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "documents_generated_by_schedule_total",
            Help: "Total documents generated by recurring schedules",
        },
        []string{"schedule_id", "document_type"},
    )
)
```

#### Grafana Dashboard Panels

```json
{
  "title": "Recurring Document Generation",
  "panels": [
    {
      "title": "Schedule Execution Success Rate",
      "targets": [
        {
          "expr": "rate(documents_schedule_executions_total{status=\"success\"}[1h]) / rate(documents_schedule_executions_total[1h])"
        }
      ]
    },
    {
      "title": "Documents Generated per Schedule",
      "targets": [
        {
          "expr": "sum by (schedule_id) (rate(documents_generated_by_schedule_total[1h]))"
        }
      ]
    },
    {
      "title": "Execution Duration (p95)",
      "targets": [
        {
          "expr": "histogram_quantile(0.95, rate(documents_schedule_execution_duration_seconds_bucket[5m]))"
        }
      ]
    }
  ]
}
```

---

### 8.10 API Endpoints

```
Recurring Schedule Management:

# Schedule CRUD
GET    /api/v1/documents/schedules                    # List all schedules
GET    /api/v1/documents/schedules/{id}               # Get schedule details
POST   /api/v1/documents/schedules                    # Create new schedule
PUT    /api/v1/documents/schedules/{id}               # Update schedule
DELETE /api/v1/documents/schedules/{id}               # Delete schedule

# Schedule Control
POST   /api/v1/documents/schedules/{id}/activate      # Activate schedule
POST   /api/v1/documents/schedules/{id}/deactivate    # Deactivate/pause schedule
POST   /api/v1/documents/schedules/{id}/run-now       # Trigger immediate execution
POST   /api/v1/documents/schedules/{id}/test          # Test run with sample data

# Execution History
GET    /api/v1/documents/schedules/{id}/executions    # List execution history
GET    /api/v1/documents/executions/{id}              # Get execution details
POST   /api/v1/documents/executions/{id}/retry        # Retry failed execution

# Analytics
GET    /api/v1/documents/schedules/analytics          # Schedule performance stats
GET    /api/v1/documents/schedules/{id}/analytics     # Specific schedule metrics
```

---

### 8.11 Best Practices

**1. Schedule Design**:
- ✅ Use off-peak hours for bulk generation (midnight - 6 AM)
- ✅ Stagger schedules to avoid load spikes (e.g., 00:00, 01:00, 02:00)
- ✅ Consider tenant count when setting batch size

**2. Error Handling**:
- ✅ Implement exponential backoff for retries
- ✅ Log all errors with context (schedule ID, tenant, data)
- ✅ Send alerts for critical failures (tax documents, legal notices)
- ✅ Continue processing on partial failures (don't fail entire batch)

**3. Performance**:
- ✅ Use async generation for all recurring schedules
- ✅ Limit concurrent document generation (max 100 per schedule execution)
- ✅ Queue jobs with priority (critical > normal > low)
- ✅ Monitor queue depth and worker utilization

**4. Testing**:
- ✅ Test schedules with sample data before activation
- ✅ Dry-run mode to preview results without generating documents
- ✅ Validate cron expressions before saving
- ✅ Monitor first 3 executions of new schedules closely

**5. Tenant Isolation**:
- ✅ Each schedule belongs to exactly one tenant
- ✅ Schedule execution cannot access other tenant data
- ✅ Failed schedules don't affect other tenants
- ✅ Resource limits per tenant (max 20 active schedules)

---

## 9. Template Customization UI

### 9.1 Template Editor Interface (Agency Dashboard)

```
┌─────────────────────────────────────────────────────────────────┐
│  📄 Template Editor - Standard Invoice         [Agency Dashboard]│
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  Template: Standard Invoice (v3)                                │
│  Type: Invoice                                                  │
│  Status: ● Published                                            │
│  Last Modified: Nov 8, 2025 by admin@maagi-demo.com           │
│                                                                 │
│  ┌───────────────────────────────────────────────────────────┐ │
│  │  Tabs: [● Visual Editor] [ Code Editor ] [ Preview ]     │ │
│  └───────────────────────────────────────────────────────────┘ │
│                                                                 │
│  ┌─────────────────────────┬─────────────────────────────────┐ │
│  │  Template Structure     │  Preview                        │ │
│  ├─────────────────────────┼─────────────────────────────────┤ │
│  │                         │                                 │ │
│  │  ☐ Header               │  ┌─────────────────────────┐   │ │
│  │    ├─ Logo              │  │ [LOGO]  MAAGI Demo Co.  │   │ │
│  │    ├─ Agency Info       │  │         Plateau, Abidjan│   │ │
│  │    └─ Invoice Number    │  │                         │   │ │
│  │                         │  │  INVOICE #INV-2025-001  │   │ │
│  │  ☑ Client Information   │  │  Date: 09/11/2025       │   │ │
│  │    ├─ Name              │  └─────────────────────────┘   │ │
│  │    ├─ Address           │                                 │ │
│  │    └─ Contact           │  Bill To:                       │ │
│  │                         │  John Doe                       │ │
│  │  ☑ Items Table          │  123 Rue des Jardins, Cocody   │ │
│  │    ├─ Description       │  +225 07 12 34 56 78           │ │
│  │    ├─ Quantity          │                                 │ │
│  │    ├─ Unit Price        │  ┌───────────────────────────┐ │ │
│  │    └─ Total             │  │Description   Qty   Price  │ │ │
│  │                         │  ├───────────────────────────┤ │ │
│  │  ☑ Totals Section       │  │Monthly Rent   1  250000XOF│ │ │
│  │    ├─ Subtotal          │  │                           │ │ │
│  │    ├─ Tax               │  │Subtotal:        250000XOF│ │ │
│  │    ├─ Discount          │  │Tax:                  0XOF│ │ │
│  │    └─ Total             │  │Total:           250000XOF│ │ │
│  │                         │  └───────────────────────────┘ │ │
│  │  ☐ Notes                │                                 │ │
│  │  ☐ Footer               │  Notes: Payment due in 30 days │ │
│  │                         │                                 │ │
│  │  [+ Add Section]        │  Footer: MAAGI Demo Company   │ │
│  │                         │  contact@maagi-demo.com        │ │
│  └─────────────────────────┴─────────────────────────────────┘ │
│                                                                 │
│  🎨 Branding Settings                                           │
│  ┌───────────────────────────────────────────────────────────┐ │
│  │  Primary Color: [#1A73E8] ████                           │ │
│  │  Secondary Color: [#F5F5F5] ████                         │ │
│  │  Font: [Roboto ▼]  Size: [11pt ▼]                       │ │
│  │  Logo: [maagi-logo.png] [Change]                         │ │
│  └───────────────────────────────────────────────────────────┘ │
│                                                                 │
│  📋 Available Variables                                         │
│  ┌───────────────────────────────────────────────────────────┐ │
│  │  {{invoice.number}}        Invoice Number                │ │
│  │  {{invoice.date}}          Invoice Date                  │ │
│  │  {{invoice.total}}         Total Amount                  │ │
│  │  {{client.name}}           Client Name                   │ │
│  │  {{client.email}}          Client Email                  │ │
│  │  {{agency.name}}           Agency Name                   │ │
│  │  [View All Variables]                                    │ │
│  └───────────────────────────────────────────────────────────┘ │
│                                                                 │
│  [Save Draft] [Test with Sample Data] [Publish New Version]    │
└─────────────────────────────────────────────────────────────────┘
```

---

### 8.2 Code Editor Mode (Advanced Users)

```
┌─────────────────────────────────────────────────────────────────┐
│  📄 Template Editor - Code Mode                [Agency Dashboard]│
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  ┌─────────────────────────┬─────────────────────────────────┐ │
│  │  HTML Template          │  Live Preview                   │ │
│  ├─────────────────────────┼─────────────────────────────────┤ │
│  │  1  <!DOCTYPE html>     │                                 │ │
│  │  2  <html lang="{{lang}}│  [Real-time rendered preview   │ │
│  │  3  <head>              │   updates as you type]         │ │
│  │  4    <meta charset="UTF│                                 │ │
│  │  5    <title>{{invoice.│                                 │ │
│  │  6  </head>             │                                 │ │
│  │  7  <body>              │                                 │ │
│  │  8    <div class="header│                                 │ │
│  │  9      <img src="{{bran│                                 │ │
│  │ 10      <h1>{{agency.nam│                                 │ │
│  │ 11      <div class="invo│                                 │ │
│  │ 12        {{invoice.numb│                                 │ │
│  │ 13      </div>          │                                 │ │
│  │ 14    </div>            │                                 │ │
│  │ 15                      │                                 │ │
│  │     [Syntax highlighting│                                 │ │
│  │      Autocomplete       │                                 │ │
│  │      Error indicators]  │                                 │ │
│  │                         │                                 │ │
│  └─────────────────────────┴─────────────────────────────────┘ │
│                                                                 │
│  ⚠️ Validation Results                                          │
│  ┌───────────────────────────────────────────────────────────┐ │
│  │  ✓ Syntax: Valid Handlebars template                     │ │
│  │  ✓ Security: No issues detected                          │ │
│  │  ✓ Variables: All required variables present             │ │
│  │  ⚠️ Warning: Line 42 - img src without alt attribute     │ │
│  └───────────────────────────────────────────────────────────┘ │
│                                                                 │
│  [Format Code] [Validate] [Save Draft] [Publish]               │
└─────────────────────────────────────────────────────────────────┘
```

---

### 8.3 Branding Management

```
┌─────────────────────────────────────────────────────────────────┐
│  🎨 Agency Branding Settings                   [Agency Settings]│
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  Logo                                                           │
│  ┌───────────────────────────────────────────────────────────┐ │
│  │  Current Logo:                                            │ │
│  │  ┌─────────────┐                                          │ │
│  │  │  [MAAGI]    │                                          │ │
│  │  │   DEMO CO.  │                                          │ │
│  │  └─────────────┘                                          │ │
│  │                                                            │ │
│  │  [Upload New Logo]  Recommended: 300x100px, PNG/SVG      │ │
│  │  Width: [200px ▼]  Height: [Auto ▼]                      │ │
│  └───────────────────────────────────────────────────────────┘ │
│                                                                 │
│  Color Scheme                                                   │
│  ┌───────────────────────────────────────────────────────────┐ │
│  │  Primary Color:    [#1A73E8] ████  [Color Picker]        │ │
│  │  Secondary Color:  [#F5F5F5] ████                         │ │
│  │  Accent Color:     [#FF6B35] ████                         │ │
│  │  Text Color:       [#212121] ████                         │ │
│  │  Background Color: [#FFFFFF] ████                         │ │
│  │                                                            │ │
│  │  [Use Preset Theme ▼]  Modern Blue / Classic Green / etc │ │
│  └───────────────────────────────────────────────────────────┘ │
│                                                                 │
│  Typography                                                     │
│  ┌───────────────────────────────────────────────────────────┐ │
│  │  Primary Font:    [Roboto ▼]  [Preview: The quick brown] │ │
│  │  Secondary Font:  [Open Sans ▼]                           │ │
│  │  Base Font Size:  [11pt ▼]                                │ │
│  │                                                            │ │
│  │  Available Fonts: Roboto, Open Sans, Lato, Montserrat,   │ │
│  │                   Arial, Times New Roman                  │ │
│  │  [Upload Custom Font]                                     │ │
│  └───────────────────────────────────────────────────────────┘ │
│                                                                 │
│  Document Layout                                                │
│  ┌───────────────────────────────────────────────────────────┐ │
│  │  Page Size:        ● A4  ○ Letter  ○ Legal              │ │
│  │  Orientation:      ● Portrait  ○ Landscape               │ │
│  │  Margins (mm):     Top: [20] Bottom: [20]                │ │
│  │                    Left: [15] Right: [15]                │ │
│  └───────────────────────────────────────────────────────────┘ │
│                                                                 │
│  Watermark                                                      │
│  ┌───────────────────────────────────────────────────────────┐ │
│  │  ☑ Enable watermark for draft documents                  │ │
│  │  Text: [DRAFT              ]  Opacity: [0.1 ▼]          │ │
│  │  ☐ Enable watermark for unpaid invoices                  │ │
│  │  Text: [UNPAID             ]  Opacity: [0.2 ▼]          │ │
│  └───────────────────────────────────────────────────────────┘ │
│                                                                 │
│  Footer Information                                             │
│  ┌───────────────────────────────────────────────────────────┐ │
│  │  Company Address:                                         │ │
│  │  [456 Boulevard de la République, Plateau, Abidjan]      │ │
│  │                                                            │ │
│  │  Contact Information:                                     │ │
│  │  [Phone: +225 05 00 00 00 00 | Email: contact@maagi.com]│ │
│  │                                                            │ │
│  │  Legal Information:                                       │ │
│  │  [RCCM: 12345 | Tax ID: CI-123456789]                    │ │
│  │                                                            │ │
│  │  Font Size: [9pt ▼]  Alignment: ● Center  ○ Left  ○ Right│ │
│  └───────────────────────────────────────────────────────────┘ │
│                                                                 │
│  📊 Preview                                                     │
│  ┌───────────────────────────────────────────────────────────┐ │
│  │  [Preview how documents will look with these settings]   │ │
│  │  [Generate Sample Invoice] [Generate Sample Lease]        │ │
│  └───────────────────────────────────────────────────────────┘ │
│                                                                 │
│  [Save Changes] [Reset to Defaults]                            │
└─────────────────────────────────────────────────────────────────┘
```

---

## 9. Storage & Performance

### 9.1 File Storage Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                      Document Storage Strategy                  │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  S3/MinIO Bucket Structure:                                     │
│                                                                 │
│  maagi-documents/                                               │
│  ├── tenants/                                                   │
│  │   ├── {tenant-uuid}/                                        │
│  │   │   ├── invoices/                                         │
│  │   │   │   ├── 2025/                                         │
│  │   │   │   │   ├── 11/                                       │
│  │   │   │   │   │   ├── INV-2025-001.pdf                     │
│  │   │   │   │   │   ├── INV-2025-002.pdf                     │
│  │   │   │   │   │   └── ...                                  │
│  │   │   │   │   ├── 12/                                       │
│  │   │   ├── leases/                                           │
│  │   │   │   ├── 2025/11/LEASE-2025-042.pdf                   │
│  │   │   ├── contracts/                                        │
│  │   │   ├── statements/                                       │
│  │   │   ├── reports/                                          │
│  │   │   └── branding/                                         │
│  │   │       ├── logo.png                                      │
│  │   │       └── custom-fonts/                                 │
│  │   │           └── CustomFont.ttf                            │
│  │                                                              │
│  ├── templates/                                                 │
│  │   ├── system/                                               │
│  │   │   ├── invoice-standard-v1.html                          │
│  │   │   ├── lease-standard-v1.html                            │
│  │   │   └── ...                                               │
│  │   └── custom/                                               │
│  │       └── {tenant-uuid}/                                    │
│  │           ├── invoice-luxury-v1.html                        │
│  │           └── ...                                            │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

**Storage Configuration**:
```go
type S3DocumentStorage struct {
    s3Client    *s3.Client
    bucketName  string
    region      string
}

func (s *S3DocumentStorage) SaveDocument(
    ctx context.Context,
    tenantID domain.ID,
    documentType DocumentType,
    documentNumber string,
    pdfData []byte,
) (string, error) {

    // Generate S3 path with tenant isolation
    now := time.Now()
    path := fmt.Sprintf("tenants/%s/%s/%d/%02d/%s.pdf",
        tenantID.String(),
        documentType,
        now.Year(),
        now.Month(),
        documentNumber,
    )

    // Upload to S3 with metadata
    _, err := s.s3Client.PutObject(ctx, &s3.PutObjectInput{
        Bucket:      aws.String(s.bucketName),
        Key:         aws.String(path),
        Body:        bytes.NewReader(pdfData),
        ContentType: aws.String("application/pdf"),
        Metadata: map[string]string{
            "tenant-id":      tenantID.String(),
            "document-type":  string(documentType),
            "document-number": documentNumber,
            "generated-at":   now.Format(time.RFC3339),
        },
        ServerSideEncryption: types.ServerSideEncryptionAes256,
    })

    if err != nil {
        return "", fmt.Errorf("failed to upload to S3: %w", err)
    }

    return path, nil
}
```

---

### 9.2 Performance Optimizations

#### PDF Generation Caching

```go
type PDFCacheService struct {
    cache     cache.Cache  // Redis
    storage   DocumentStorage
    ttl       time.Duration
}

// Cache PDF if template and data are identical
func (s *PDFCacheService) GetOrGenerate(
    ctx context.Context,
    templateID domain.ID,
    templateVersion int,
    dataHash string,
) ([]byte, error) {

    cacheKey := fmt.Sprintf("pdf:%s:v%d:%s",
        templateID, templateVersion, dataHash)

    // 1. Check cache
    if cachedPDF, err := s.cache.Get(ctx, cacheKey); err == nil {
        return cachedPDF, nil
    }

    // 2. Generate PDF
    pdf, err := s.generatePDF(ctx, templateID, templateVersion, data)
    if err != nil {
        return nil, err
    }

    // 3. Cache for reuse (e.g., duplicate invoices)
    s.cache.Set(ctx, cacheKey, pdf, s.ttl)

    return pdf, nil
}
```

**Use Case**: Monthly rent invoices with identical amounts and descriptions can be cached.

---

#### Async Generation with Worker Pool

```go
type DocumentGenerationWorker struct {
    queue           *nats.JetStream
    generationService *DocumentGenerationService
    workerCount     int
}

func (w *DocumentGenerationWorker) Start(ctx context.Context) {
    // Start worker pool
    for i := 0; i < w.workerCount; i++ {
        go w.worker(ctx, i)
    }
}

func (w *DocumentGenerationWorker) worker(ctx context.Context, id int) {
    sub, _ := w.queue.Subscribe("documents.generate", func(msg *nats.Msg) {
        var job GenerateDocumentJob
        json.Unmarshal(msg.Data, &job)

        // Generate document
        doc, err := w.generationService.GenerateDocument(ctx, job.Command)

        if err != nil {
            // Retry logic
            if job.RetryCount < 3 {
                job.RetryCount++
                w.queue.Publish("documents.generate", msg.Data)
            } else {
                // Send failure notification
                w.notifyFailure(job)
            }
            msg.Nak()
        } else {
            // Send success notification
            w.notifySuccess(job, doc)
            msg.Ack()
        }
    })
}
```

---

#### Template Precompilation

```go
type TemplateCache struct {
    compiledTemplates sync.Map  // map[templateID]*raymond.Template
}

func (c *TemplateCache) GetCompiledTemplate(
    ctx context.Context,
    templateID domain.ID,
    version int,
) (*raymond.Template, error) {

    cacheKey := fmt.Sprintf("%s:v%d", templateID, version)

    // Check if already compiled
    if compiled, ok := c.compiledTemplates.Load(cacheKey); ok {
        return compiled.(*raymond.Template), nil
    }

    // Fetch template source
    template, err := c.templateRepo.FindByID(ctx, templateID)
    if err != nil {
        return nil, err
    }

    // Compile Handlebars template
    compiled, err := raymond.Parse(template.CurrentVersion.HTMLTemplate)
    if err != nil {
        return nil, err
    }

    // Cache compiled version
    c.compiledTemplates.Store(cacheKey, compiled)

    return compiled, nil
}
```

---

### 9.3 Performance Benchmarks

| Operation | Target Latency | Max Acceptable |
|-----------|----------------|----------------|
| Simple invoice (1 page) | 400-600ms | 1000ms |
| Complex lease (5 pages) | 800-1200ms | 2000ms |
| Report with charts (10 pages) | 1500-2500ms | 5000ms |
| Template compilation | 50-100ms | 200ms |
| Template validation | 100-200ms | 500ms |

**Optimization Strategies**:
1. ✅ Precompile frequently used templates
2. ✅ Cache rendered PDFs for duplicate documents
3. ✅ Use worker pool for async generation (5-10 workers)
4. ✅ Compress large PDFs (reduce size by 30-50%)
5. ✅ Use CDN for serving PDFs to end-users

---

## 10. Migration Strategy

### 10.1 Phase 1: Foundation (Weeks 1-2)

**Goals**:
- Create Documents module structure
- Implement core domain models
- Set up database schema
- Implement basic template CRUD

**Tasks**:
1. Create module directory structure
2. Define domain entities (Document, Template, TemplateVersion, BrandSettings)
3. Create database migrations
4. Implement repositories (PostgreSQL)
5. Create basic application services
6. Set up S3/MinIO storage

**Deliverables**:
- ✅ Module bootstrapped in main.go
- ✅ Database schema created
- ✅ Basic CRUD APIs functional
- ✅ Unit tests passing

---

### 10.2 Phase 2: Template Engine (Weeks 3-4)

**Goals**:
- Integrate Handlebars template engine
- Implement PDF conversion (wkhtmltopdf or Chromium)
- Build template validation and security checks
- Create system templates

**Tasks**:
1. Install and configure Handlebars library
2. Implement template rendering service
3. Set up PDF conversion (wkhtmltopdf/Puppeteer)
4. Create security validator
5. Build 5 system templates (invoice, lease, contract, statement, receipt)
6. Implement custom Handlebars helpers

**Deliverables**:
- ✅ Template rendering working end-to-end
- ✅ PDFs generated successfully
- ✅ Security validation prevents injection
- ✅ System templates available

---

### 10.3 Phase 3: Integration (Weeks 5-6)

**Goals**:
- Integrate with Financial module (invoices)
- Integrate with Rental module (leases)
- Migrate existing invoice PDF generation
- Build document generation API

**Tasks**:
1. Update Financial module to call Documents service
2. Migrate invoice PDF logic from Invoice module (if exists)
3. Update Rental module for lease PDF generation
4. Create document generation HTTP endpoints
5. Build document preview endpoint
6. Implement document download with access control

**Deliverables**:
- ✅ Financial module generating invoices via Documents
- ✅ Rental module generating leases via Documents
- ✅ Old Invoice module deprecated
- ✅ Integration tests passing

---

### 10.4 Phase 4: Template Management UI (Weeks 7-9)

**Goals**:
- Build template editor (visual + code)
- Create branding management UI
- Implement template cloning
- Add live preview

**Tasks**:
1. Create template list/detail pages
2. Build visual template editor (drag-and-drop)
3. Build code editor with syntax highlighting
4. Create branding settings page
5. Implement live preview with sample data
6. Add template version history UI

**Deliverables**:
- ✅ Agency admins can create/edit templates
- ✅ Visual editor functional
- ✅ Branding customization working
- ✅ E2E tests for template management

---

### 10.5 Phase 5: Advanced Features (Weeks 10-12)

**Goals**:
- Implement async document generation
- Add template analytics
- Build bulk generation
- Create document audit trail

**Tasks**:
1. Set up NATS queue for async generation
2. Implement worker pool
3. Build template usage analytics
4. Create bulk document generation API
5. Implement comprehensive audit logging
6. Add document search and filtering

**Deliverables**:
- ✅ Async generation for bulk operations
- ✅ Template analytics dashboard
- ✅ Audit trail for all document operations
- ✅ Full test coverage (>85%)

---

### 10.6 Phase 6: Production Rollout (Weeks 13-14)

**Goals**:
- Deploy to staging
- User acceptance testing
- Performance testing
- Production deployment

**Tasks**:
1. Deploy to staging environment
2. UAT with 3-5 pilot agencies
3. Load testing (1000+ concurrent generations)
4. Fix issues identified in UAT
5. Production deployment with feature flags
6. Monitor for 2 weeks

**Deliverables**:
- ✅ Production-ready Documents module
- ✅ All agencies can generate documents
- ✅ Performance SLAs met
- ✅ Documentation complete

---

## 11. Implementation Roadmap

### 11.1 Resource Requirements

| Role | Allocation | Duration |
|------|-----------|----------|
| Backend Engineer (Go) | 1 FTE | 14 weeks |
| Frontend Engineer (Vue.js) | 1 FTE | 6 weeks (Weeks 7-12) |
| QA Engineer | 0.5 FTE | 14 weeks |
| DevOps Engineer | 0.25 FTE | 14 weeks |
| Product Manager | 0.25 FTE | 14 weeks |
| UX/UI Designer | 0.5 FTE | 4 weeks (Weeks 5-8) |

**Total Effort**: ~4.5 person-months

---

### 11.2 Timeline Summary

```
Weeks 1-2:   Foundation (domain, database, repos)
Weeks 3-4:   Template engine & PDF generation
Weeks 5-6:   Module integration (Financial, Rental)
Weeks 7-9:   Template management UI
Weeks 10-12: Advanced features (async, analytics)
Weeks 13-14: Production rollout

Total: 14 weeks (~3.5 months)
```

---

## 12. Risk Assessment

### 12.1 Technical Risks

| Risk | Impact | Probability | Mitigation |
|------|--------|-------------|------------|
| PDF generation performance issues | High | Medium | Load testing, async generation, caching |
| Template injection vulnerabilities | Critical | Low | Strict validation, sandboxing, security audits |
| S3 storage costs exceed budget | Medium | Low | Compression, lifecycle policies, cost monitoring |
| Handlebars library limitations | Medium | Low | Evaluate alternatives (Pongo2), custom helpers |
| Complex templates cause rendering errors | Medium | Medium | Template validation, error recovery, rollback |
| Multi-tenant data leakage | Critical | Very Low | Access control tests, security audit, penetration testing |

---

### 12.2 Business Risks

| Risk | Impact | Probability | Mitigation |
|------|--------|-------------|------------|
| Agencies resist template customization | Medium | Low | Provide excellent system templates, training |
| Legal compliance issues (contracts) | High | Low | Legal review of templates, disclaimers |
| Migration breaks existing invoices | High | Very Low | Feature flags, gradual rollout, extensive testing |
| Performance degrades at scale | High | Medium | Load testing, horizontal scaling, caching |

---

### 12.3 Rollback Plan

**Scenario**: Documents module has critical issues post-deployment

**Rollback Steps**:
1. Disable Documents module via feature flag: `documents_module_enabled: false`
2. Re-enable old Invoice module (if applicable): `invoice_module_enabled: true`
3. Revert Financial/Rental module integration (use old logic)
4. Restart application
5. Monitor for 24 hours

**Rollback Time**: < 15 minutes

**Data Loss**: None (all data in database, PDFs in S3 retained)

---

## 13. Success Metrics

### 13.1 Technical KPIs

| Metric | Baseline | Target (3 months) | Measurement |
|--------|----------|-------------------|-------------|
| Document generation success rate | 95% | 99.5% | Success / Total attempts |
| Average generation time (invoice) | 800ms | 500ms | 95th percentile latency |
| Template customization adoption | 0% | 60% | Agencies with custom templates |
| PDF storage cost per document | N/A | < $0.01 | S3 cost tracking |
| Security incidents | 0 | 0 | Audit logs, penetration tests |

---

### 13.2 Business KPIs

| Metric | Baseline | Target (6 months) | Measurement |
|--------|----------|-------------------|-------------|
| Time to generate invoice | 15 min (manual) | < 1 min (automated) | User surveys |
| Agency satisfaction (documents) | N/A | > 4.5/5 | NPS surveys |
| Document types supported | 2 (invoice, lease) | 8+ | Feature count |
| Documents generated per month | 500 | 5000+ | System metrics |

---

## 14. Conclusion

**Recommendation**: ✅ **Approve Documents Module Implementation**

**Justification**:
1. ✅ **Scalable Foundation**: Supports all future document needs (invoices, leases, contracts, reports)
2. ✅ **Multi-Tenant Security**: Robust isolation and access control in place
3. ✅ **Agency Flexibility**: Customizable templates empower agencies while maintaining standards
4. ✅ **Performance**: Async generation and caching ensure scalability
5. ✅ **Integration**: Seamless integration with existing modules via service calls
6. ✅ **Maintainability**: Clean DDD architecture, comprehensive testing, audit trails
7. ✅ **ROI**: Saves 10+ hours/week per agency in manual document creation

**Next Steps**:
1. **Approval**: Stakeholder review and sign-off
2. **Planning**: Finalize sprint planning for 14-week roadmap
3. **Hiring**: Secure frontend engineer if needed
4. **Design**: Complete UX/UI designs for template editor
5. **Kickoff**: Begin Phase 1 implementation

**Timeline**: 14 weeks from approval to production

**Investment**: ~4.5 person-months

**Expected ROI**: Break-even in 6 months with 20+ active agencies

---

## Appendix A: Database Schema

```sql
-- Documents Module Schema
CREATE SCHEMA documents_management;

-- Documents table
CREATE TABLE documents_management.documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    document_number VARCHAR(50) NOT NULL,
    document_type VARCHAR(50) NOT NULL,
    template_id UUID NOT NULL,
    template_version INT NOT NULL,

    title VARCHAR(255),
    description TEXT,
    language VARCHAR(5) DEFAULT 'en',

    html_content TEXT,
    pdf_path VARCHAR(500),
    file_size_bytes BIGINT,

    status VARCHAR(20) DEFAULT 'generated',
    generated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    sent_at TIMESTAMP,
    archived_at TIMESTAMP,

    related_entity VARCHAR(100),
    generated_by UUID REFERENCES users(id),

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    UNIQUE(tenant_id, document_number)
);

CREATE INDEX idx_documents_tenant ON documents_management.documents(tenant_id);
CREATE INDEX idx_documents_type ON documents_management.documents(document_type);
CREATE INDEX idx_documents_status ON documents_management.documents(status);
CREATE INDEX idx_documents_related ON documents_management.documents(related_entity);

-- Templates table
CREATE TABLE documents_management.templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID REFERENCES tenants(id),  -- NULL for system templates
    document_type VARCHAR(50) NOT NULL,

    name VARCHAR(255) NOT NULL,
    description TEXT,
    category VARCHAR(50) DEFAULT 'default',
    is_default BOOLEAN DEFAULT FALSE,
    is_active BOOLEAN DEFAULT TRUE,
    is_system_template BOOLEAN DEFAULT FALSE,
    based_on_template_id UUID REFERENCES documents_management.templates(id),

    current_version_id UUID,
    version_number INT DEFAULT 1,
    supported_languages TEXT[] DEFAULT ARRAY['en', 'fr']::TEXT[],

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_by UUID REFERENCES users(id),
    updated_by UUID REFERENCES users(id)
);

CREATE INDEX idx_templates_tenant ON documents_management.templates(tenant_id);
CREATE INDEX idx_templates_type ON documents_management.templates(document_type);
CREATE INDEX idx_templates_active ON documents_management.templates(is_active);

-- Template versions table
CREATE TABLE documents_management.template_versions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    template_id UUID NOT NULL REFERENCES documents_management.templates(id) ON DELETE CASCADE,
    version_number INT NOT NULL,

    html_template TEXT NOT NULL,
    css_content TEXT,
    header_template TEXT,
    footer_template TEXT,

    changelog TEXT,
    status VARCHAR(20) DEFAULT 'draft',

    published_at TIMESTAMP,
    published_by UUID REFERENCES users(id),

    UNIQUE(template_id, version_number)
);

CREATE INDEX idx_template_versions_template ON documents_management.template_versions(template_id);

-- Brand settings table
CREATE TABLE documents_management.brand_settings (
    tenant_id UUID PRIMARY KEY REFERENCES tenants(id),

    logo_url VARCHAR(500),
    logo_width INT DEFAULT 200,
    logo_height INT DEFAULT 100,

    primary_color VARCHAR(7) DEFAULT '#1A73E8',
    secondary_color VARCHAR(7) DEFAULT '#F5F5F5',
    accent_color VARCHAR(7) DEFAULT '#FF6B35',
    text_color VARCHAR(7) DEFAULT '#212121',
    background_color VARCHAR(7) DEFAULT '#FFFFFF',

    primary_font VARCHAR(100) DEFAULT 'Roboto',
    secondary_font VARCHAR(100) DEFAULT 'Open Sans',
    font_size INT DEFAULT 11,

    page_size VARCHAR(20) DEFAULT 'A4',
    page_orientation VARCHAR(20) DEFAULT 'portrait',
    margin_top INT DEFAULT 20,
    margin_bottom INT DEFAULT 20,
    margin_left INT DEFAULT 15,
    margin_right INT DEFAULT 15,

    watermark_enabled BOOLEAN DEFAULT FALSE,
    watermark_text VARCHAR(50),
    watermark_opacity DECIMAL(3,2) DEFAULT 0.1,

    footer_text TEXT,
    footer_font_size INT DEFAULT 9,

    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_by UUID REFERENCES users(id)
);

-- Template variables table (for documentation)
CREATE TABLE documents_management.template_variables (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    template_id UUID NOT NULL REFERENCES documents_management.templates(id) ON DELETE CASCADE,

    variable_name VARCHAR(100) NOT NULL,
    display_name VARCHAR(255),
    variable_type VARCHAR(20) NOT NULL,
    description TEXT,
    default_value TEXT,
    is_required BOOLEAN DEFAULT FALSE,

    validation_pattern VARCHAR(500),
    min_length INT,
    max_length INT,
    min_value DECIMAL,
    max_value DECIMAL,

    format VARCHAR(100),
    parent_variable_id UUID REFERENCES documents_management.template_variables(id),

    UNIQUE(template_id, variable_name)
);

CREATE INDEX idx_template_vars_template ON documents_management.template_variables(template_id);
```

---

## Appendix B: API Endpoints

```
Documents Module API Endpoints:

# Templates
GET    /api/v1/documents/templates                      # List templates
GET    /api/v1/documents/templates/{id}                 # Get template details
POST   /api/v1/documents/templates                      # Create template
PUT    /api/v1/documents/templates/{id}                 # Update template
DELETE /api/v1/documents/templates/{id}                 # Delete template
POST   /api/v1/documents/templates/{id}/clone           # Clone template
POST   /api/v1/documents/templates/{id}/publish         # Publish new version
GET    /api/v1/documents/templates/{id}/versions        # List versions
GET    /api/v1/documents/templates/{id}/preview         # Preview with sample data

# Document Generation
POST   /api/v1/documents/generate                       # Generate document (sync)
POST   /api/v1/documents/generate-async                 # Generate document (async)
GET    /api/v1/documents/jobs/{job_id}                  # Check async job status

# Documents
GET    /api/v1/documents                                # List documents
GET    /api/v1/documents/{id}                           # Get document details
GET    /api/v1/documents/{id}/download                  # Download PDF
DELETE /api/v1/documents/{id}                           # Delete document
POST   /api/v1/documents/{id}/resend                    # Resend document
POST   /api/v1/documents/{id}/archive                   # Archive document

# Branding
GET    /api/v1/documents/branding                       # Get branding settings
PUT    /api/v1/documents/branding                       # Update branding
POST   /api/v1/documents/branding/logo                  # Upload logo
DELETE /api/v1/documents/branding/logo                  # Remove logo

# Analytics
GET    /api/v1/documents/analytics/usage                # Template usage stats
GET    /api/v1/documents/analytics/performance          # Generation performance
```

---

**Document Version**: 1.0
**Last Updated**: 2025-11-09
**Review Date**: 2025-11-16
**Approved By**: [Pending Review]
