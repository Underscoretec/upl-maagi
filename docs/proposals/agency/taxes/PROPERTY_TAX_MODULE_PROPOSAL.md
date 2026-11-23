# Property Tax Module Proposal

**Module Type:** Optional Add-on (Subscription Service)
**Target Users:** Property Management Agencies
**Document Version:** 1.0
**Date:** 2025-01-16

---

## Executive Summary

This proposal outlines three alternative solutions for integrating property tax management capabilities into MAAGI. The module enables agencies to capture, track, calculate, and report on property taxes for owners on a yearly basis, with automated payment collection and reminder functionality.

---

## Current State Analysis

### Data Structure (Based on Agency Tax Spreadsheets)

The existing tax tracking spreadsheets contain the following data elements:

#### Core Tax Record Fields
| Field | Description | Example |
|-------|-------------|---------|
| `N°` | Sequential number | 1, 2, 3... |
| `Propriétaire` | Owner name | "COULIBALY Paule" |
| `Bien` | Property type | Villa basse, Villa duplex, Immeuble, Appartement, Terrain nu |
| `Commune` | Municipality | Cocody, Bingerville, Yopougon |
| `Quartier` | Neighborhood/Address | "Riviera Palmeraie", "2 Plateaux BMW" |
| `Centre d'imposition` | Tax center | "Riviera II", "2 Plateaux III" |
| `Poste Comptable` | Accounting post code | 908, 909, 910, 913, 914 |
| `Compte Contribuable` (NCC) | Taxpayer account number | "14 063 75 A", "04 260 71 T" |

#### Financial Fields
| Field | Description | Currency |
|-------|-------------|----------|
| `Arriérés impôts` | Arrears from previous year | XOF |
| `Pénalité` | Late payment penalties | XOF |
| `Montant Impôt [Year]` | Current year tax amount | XOF |
| `Total Impôts dûs` | Total taxes due (arrears + penalties + current) | XOF |
| `Total Versé` | Total amount paid | XOF |
| `Reste à payer` | Remaining balance | XOF |

#### Monthly Payment Tracking
- 12 columns for monthly payments (Janv. through Déc.)
- Each payment dated and tracked

#### Administrative Fields
| Field | Description |
|-------|-------------|
| `Observations` | Notes and comments |
| `Actions à mener` | Required actions (e.g., "Imprimer fiche de compte") |
| `Statut` | Payment status (Ok payé, A décaisser) |

### Key Insights
- **Multi-property owners**: One owner can have multiple properties with different tax obligations
- **Taxpayer account (NCC)**: Shared across properties for same owner
- **Tax centers**: Geographic-based tax administration
- **Payment installments**: Taxes typically paid in quarterly or monthly installments
- **Arrears tracking**: Year-over-year balance carryforward
- **Penalty calculations**: Automatic late payment penalties

---

## Solution Alternatives

### Alternative 1: Embedded Module (Recommended)

**Description:** Fully integrated tax module within MAAGI's existing DDD architecture, extending the current Owner and Property modules.

#### Architecture

```
internal/modules/tax/
├── domain/
│   ├── tax_record.go           # Tax record entity
│   ├── tax_payment.go          # Payment entity
│   ├── tax_schedule.go         # Payment schedule value object
│   ├── tax_center.go           # Tax center reference data
│   ├── repository.go           # Repository interfaces
│   └── events.go               # Domain events
├── application/
│   ├── services/
│   │   ├── tax_service.go      # Core tax operations
│   │   ├── tax_import_service.go
│   │   ├── tax_reporting_service.go
│   │   └── tax_reminder_service.go
│   ├── commands/               # CQRS commands
│   └── queries/                # CQRS queries
├── infrastructure/
│   ├── repositories/
│   │   └── tax_repository.go
│   ├── external/
│   │   └── payment_gateway.go  # External payment integration
│   └── schedulers/
│       └── reminder_scheduler.go
└── interfaces/
    └── http/
        ├── tax_handler.go
        └── tax_report_handler.go
```

#### Database Schema

```sql
-- Schema: tax_management

CREATE TABLE tax_management.tax_records (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.tenants(id),
    owner_id UUID NOT NULL REFERENCES owner.owners(id),
    property_id UUID NOT NULL REFERENCES property.properties(id),

    -- Tax identification
    tax_year INT NOT NULL,
    taxpayer_account_number VARCHAR(50),  -- NCC (Compte Contribuable)
    tax_center VARCHAR(100),               -- Centre d'imposition
    accounting_post VARCHAR(20),           -- Poste Comptable

    -- Amounts (stored in smallest currency unit)
    previous_year_arrears BIGINT DEFAULT 0,
    penalties BIGINT DEFAULT 0,
    current_year_tax BIGINT DEFAULT 0,
    total_due BIGINT GENERATED ALWAYS AS (
        previous_year_arrears + penalties + current_year_tax
    ) STORED,
    total_paid BIGINT DEFAULT 0,
    remaining_balance BIGINT GENERATED ALWAYS AS (
        previous_year_arrears + penalties + current_year_tax - total_paid
    ) STORED,

    currency VARCHAR(3) DEFAULT 'XOF',

    -- Status
    status VARCHAR(20) DEFAULT 'pending',  -- pending, partial, paid, overdue

    -- Metadata
    observations TEXT,
    actions_required TEXT,

    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    UNIQUE(tenant_id, property_id, tax_year)
);

CREATE TABLE tax_management.tax_payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    tax_record_id UUID NOT NULL REFERENCES tax_management.tax_records(id),

    -- Payment details
    amount BIGINT NOT NULL,
    currency VARCHAR(3) DEFAULT 'XOF',
    payment_date DATE NOT NULL,
    payment_month INT,  -- 1-12 for monthly tracking

    -- Payment source
    payment_method VARCHAR(50),  -- bank_transfer, mobile_money, cash, check
    payment_reference VARCHAR(100),

    -- Status
    status VARCHAR(20) DEFAULT 'completed',  -- pending, completed, failed, refunded

    -- Audit
    recorded_by UUID REFERENCES user_management.users(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE tax_management.payment_schedules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    tax_record_id UUID NOT NULL REFERENCES tax_management.tax_records(id),

    -- Schedule details
    installment_number INT NOT NULL,
    due_date DATE NOT NULL,
    amount BIGINT NOT NULL,

    -- Status
    status VARCHAR(20) DEFAULT 'scheduled',  -- scheduled, reminded, paid, overdue
    reminder_sent_at TIMESTAMP WITH TIME ZONE,
    paid_at TIMESTAMP WITH TIME ZONE,

    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE tax_management.tax_centers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,

    code VARCHAR(20) NOT NULL,
    name VARCHAR(100) NOT NULL,
    municipality VARCHAR(100),
    address TEXT,
    contact_info JSONB,

    is_active BOOLEAN DEFAULT true,

    UNIQUE(tenant_id, code)
);

-- Indexes
CREATE INDEX idx_tax_records_owner ON tax_management.tax_records(owner_id);
CREATE INDEX idx_tax_records_property ON tax_management.tax_records(property_id);
CREATE INDEX idx_tax_records_year ON tax_management.tax_records(tax_year);
CREATE INDEX idx_tax_records_status ON tax_management.tax_records(status);
CREATE INDEX idx_tax_payments_record ON tax_management.tax_payments(tax_record_id);
CREATE INDEX idx_payment_schedules_due ON tax_management.payment_schedules(due_date, status);
```

#### API Endpoints

```
# Tax Records
POST   /api/v1/tax/records                    # Create tax record
GET    /api/v1/tax/records                    # List tax records (with filters)
GET    /api/v1/tax/records/:id                # Get tax record details
PUT    /api/v1/tax/records/:id                # Update tax record
DELETE /api/v1/tax/records/:id                # Delete tax record

# Bulk Operations
POST   /api/v1/tax/import                     # Import from Excel/CSV
POST   /api/v1/tax/bulk-create                # Bulk create records

# Payments
POST   /api/v1/tax/records/:id/payments       # Record payment
GET    /api/v1/tax/records/:id/payments       # List payments for record
POST   /api/v1/tax/payments/bulk              # Bulk payment recording

# Payment Schedules
POST   /api/v1/tax/records/:id/schedule       # Create payment schedule
GET    /api/v1/tax/records/:id/schedule       # Get payment schedule
PUT    /api/v1/tax/schedules/:id              # Update schedule item

# Reports
GET    /api/v1/tax/reports/owner/:ownerId     # Owner tax summary
GET    /api/v1/tax/reports/property/:propId   # Property tax history
GET    /api/v1/tax/reports/yearly/:year       # Yearly summary
GET    /api/v1/tax/reports/outstanding        # Outstanding balances
POST   /api/v1/tax/reports/generate           # Generate custom report (PDF)

# Reminders
POST   /api/v1/tax/reminders/send             # Send payment reminders
GET    /api/v1/tax/reminders/pending          # List pending reminders
PUT    /api/v1/tax/reminders/settings         # Configure reminder rules

# Reference Data
GET    /api/v1/tax/centers                    # List tax centers
POST   /api/v1/tax/centers                    # Add tax center
```

#### Features

1. **Tax Record Management**
   - CRUD operations for tax records
   - Multi-year tracking with arrears carryforward
   - Automatic penalty calculation
   - Monthly payment tracking

2. **Import/Export**
   - Excel import with column mapping
   - CSV import/export
   - Bulk operations support

3. **Payment Processing**
   - Manual payment recording
   - Payment schedule generation (quarterly/monthly)
   - Integration hooks for payment gateways
   - Receipt generation

4. **Automated Reminders**
   - Configurable reminder schedules (7 days, 3 days, 1 day before due)
   - Email and SMS notifications
   - Escalation rules for overdue payments

5. **Reporting**
   - Per-owner tax summary across all properties
   - Per-property tax history
   - Yearly agency summary
   - Outstanding balance reports
   - PDF report generation

#### Pros
- Full integration with existing MAAGI architecture
- Leverages existing Owner/Property relationships
- Single codebase, unified deployment
- Real-time data synchronization
- Uses existing authentication/authorization
- Consistent UI/UX with rest of application

#### Cons
- Increases core application complexity
- All agencies get the code even if not subscribed
- Requires careful module isolation
- Database migrations affect all tenants

#### Estimated Effort
- Backend: 3-4 weeks
- Frontend: 2-3 weeks
- Testing: 1-2 weeks
- **Total: 6-9 weeks**

---

### Alternative 2: Microservice Architecture

**Description:** Standalone tax microservice with its own database, communicating with MAAGI via APIs and events.

#### Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                      MAAGI Core                              │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐         │
│  │   Owner     │  │  Property   │  │  Financial  │         │
│  │   Module    │  │   Module    │  │   Module    │         │
│  └──────┬──────┘  └──────┬──────┘  └──────┬──────┘         │
│         │                │                │                 │
│         └────────────────┼────────────────┘                 │
│                          │                                  │
│                    ┌─────▼─────┐                           │
│                    │   NATS    │                           │
│                    │ Event Bus │                           │
│                    └─────┬─────┘                           │
└──────────────────────────┼──────────────────────────────────┘
                           │
                    ┌──────▼──────┐
                    │   Tax       │
                    │ Microservice│
                    │             │
                    │ ┌─────────┐ │
                    │ │ Tax API │ │
                    │ └────┬────┘ │
                    │      │      │
                    │ ┌────▼────┐ │
                    │ │   DB    │ │
                    │ │(Postgres)│ │
                    │ └─────────┘ │
                    └─────────────┘
```

#### Technology Stack
- **Language:** Go (consistent with MAAGI)
- **Database:** PostgreSQL (separate instance or schema)
- **Messaging:** NATS JetStream
- **API:** REST + gRPC
- **Deployment:** Docker container

#### Communication Patterns

```go
// Events consumed from MAAGI
type OwnerCreatedEvent struct {
    TenantID   string
    OwnerID    string
    OwnerName  string
    OwnerCode  string
}

type PropertyCreatedEvent struct {
    TenantID   string
    PropertyID string
    OwnerID    string
    Address    string
    Type       string
}

// Events published by Tax Service
type TaxRecordCreatedEvent struct {
    TenantID    string
    TaxRecordID string
    OwnerID     string
    PropertyID  string
    TaxYear     int
    Amount      int64
}

type TaxPaymentRecordedEvent struct {
    TenantID    string
    TaxRecordID string
    PaymentID   string
    Amount      int64
    Balance     int64
}
```

#### Features
- Same functional features as Alternative 1
- Independent scaling
- Separate deployment lifecycle
- Can be offered to non-MAAGI customers

#### Pros
- Clean separation of concerns
- Independent scaling and deployment
- Can be developed by separate team
- Easier to disable/enable per tenant
- Can serve multiple applications
- Technology flexibility

#### Cons
- Increased operational complexity
- Network latency between services
- Data consistency challenges
- Requires API versioning strategy
- Additional infrastructure costs
- Duplicate owner/property data synchronization

#### Estimated Effort
- Backend Microservice: 4-5 weeks
- MAAGI Integration: 2 weeks
- Frontend in MAAGI: 2-3 weeks
- DevOps/Infrastructure: 1-2 weeks
- Testing: 2 weeks
- **Total: 11-14 weeks**

---

### Alternative 3: Hybrid Plugin Architecture

**Description:** Plugin-based architecture where the tax module is packaged as a loadable plugin that integrates with MAAGI at runtime.

#### Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                        MAAGI Core                            │
│                                                              │
│  ┌──────────────────────────────────────────────────────┐   │
│  │                   Plugin Manager                       │   │
│  │  ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐    │   │
│  │  │  Auth   │ │  Hook   │ │  Route  │ │  Event  │    │   │
│  │  │ Bridge  │ │ System  │ │ Register│ │ Bridge  │    │   │
│  │  └────┬────┘ └────┬────┘ └────┬────┘ └────┬────┘    │   │
│  └───────┼───────────┼──────────┼───────────┼──────────┘   │
│          │           │          │           │               │
│  ┌───────▼───────────▼──────────▼───────────▼──────────┐   │
│  │                    Tax Plugin                         │   │
│  │  ┌─────────────────────────────────────────────────┐ │   │
│  │  │  plugin.so / plugin.dll                          │ │   │
│  │  │  ┌──────────┐ ┌──────────┐ ┌──────────┐        │ │   │
│  │  │  │ Handlers │ │ Services │ │  Repos   │        │ │   │
│  │  │  └──────────┘ └──────────┘ └──────────┘        │ │   │
│  │  └─────────────────────────────────────────────────┘ │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                              │
│  ┌──────────────────────────────────────────────────────┐   │
│  │                  Shared Database                       │   │
│  │        (tax_management schema loaded on demand)        │   │
│  └──────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────┘
```

#### Plugin Interface

```go
// Plugin interface that tax module must implement
type TaxPlugin interface {
    // Lifecycle
    Initialize(ctx PluginContext) error
    Start() error
    Stop() error

    // Metadata
    Name() string
    Version() string
    Description() string
    RequiredPermissions() []string

    // Registration
    RegisterRoutes(router RouterRegistrar)
    RegisterEventHandlers(eventBus EventBus)
    RegisterMigrations() []Migration

    // Hooks
    OnOwnerCreated(event OwnerCreatedEvent)
    OnPropertyCreated(event PropertyCreatedEvent)
    OnTenantSubscribed(tenantID string)
    OnTenantUnsubscribed(tenantID string)
}

// Plugin context provides access to MAAGI services
type PluginContext interface {
    GetDB() *gorm.DB
    GetEventBus() EventBus
    GetAuthService() AuthService
    GetOwnerRepository() OwnerRepository
    GetPropertyRepository() PropertyRepository
    GetNotificationService() NotificationService
    GetLogger() Logger
}
```

#### Plugin Configuration

```yaml
# configs/plugins/tax.yaml
plugin:
  name: tax-management
  enabled: true
  version: "1.0.0"

  # Tenant subscription control
  subscription:
    mode: "opt-in"  # opt-in, opt-out, always-on
    allowed_tenants: []  # Empty = all tenants can subscribe

  # Feature flags
  features:
    import_excel: true
    automated_reminders: true
    payment_gateway_integration: false
    pdf_reports: true

  # Reminder settings
  reminders:
    default_schedule: [7, 3, 1]  # Days before due date
    channels: ["email", "sms"]

  # Database
  database:
    schema: "tax_management"
    auto_migrate: true
```

#### Features
- Same functional features as Alternative 1
- Dynamic loading/unloading
- Per-tenant activation
- Isolated testing
- Independent versioning

#### Pros
- True modular architecture
- Plugin can be distributed separately
- Easy to enable/disable per tenant
- Clean boundaries
- Can be developed independently
- Supports plugin marketplace concept

#### Cons
- Go's plugin system has limitations (Linux only, same Go version)
- Complex plugin lifecycle management
- Debugging across plugin boundaries
- Version compatibility challenges
- Performance overhead of plugin loading
- Limited IDE support for plugins

#### Estimated Effort
- Plugin Framework: 2-3 weeks
- Tax Plugin Development: 3-4 weeks
- Frontend Integration: 2-3 weeks
- Testing: 2 weeks
- **Total: 9-12 weeks**

---

## Feature Comparison Matrix

| Feature | Alt 1: Embedded | Alt 2: Microservice | Alt 3: Plugin |
|---------|----------------|---------------------|---------------|
| **Tax Record CRUD** | ✅ | ✅ | ✅ |
| **Excel Import** | ✅ | ✅ | ✅ |
| **Payment Tracking** | ✅ | ✅ | ✅ |
| **Automated Reminders** | ✅ | ✅ | ✅ |
| **PDF Reports** | ✅ | ✅ | ✅ |
| **Owner Integration** | Native | Event-based | Hook-based |
| **Property Integration** | Native | Event-based | Hook-based |
| **Per-tenant Control** | Config flag | Service toggle | Plugin toggle |
| **Independent Scaling** | ❌ | ✅ | ❌ |
| **Separate Deployment** | ❌ | ✅ | Partial |
| **Data Consistency** | Strong | Eventual | Strong |
| **Development Speed** | Fast | Medium | Medium |
| **Operational Complexity** | Low | High | Medium |

---

## Recommendation

### Primary Recommendation: Alternative 1 (Embedded Module)

**Rationale:**
1. **Fastest time to market** - Leverages existing infrastructure
2. **Lowest operational overhead** - Single deployment, single database
3. **Best data consistency** - Direct access to Owner/Property data
4. **Simplest architecture** - Follows established MAAGI patterns
5. **Cost-effective** - No additional infrastructure required

### Implementation Approach

1. **Phase 1: Core Tax Management** (Weeks 1-3)
   - Database schema and migrations
   - Domain entities and repositories
   - Basic CRUD operations
   - Excel import functionality

2. **Phase 2: Payment Processing** (Weeks 4-5)
   - Payment recording
   - Payment schedule management
   - Balance calculations
   - Arrears carryforward

3. **Phase 3: Reporting** (Week 6)
   - Owner tax summaries
   - Property tax history
   - Yearly agency reports
   - PDF generation

4. **Phase 4: Automation** (Weeks 7-8)
   - Reminder scheduling
   - Email/SMS notifications
   - Overdue escalation
   - Dashboard KPIs

5. **Phase 5: Frontend** (Weeks 9-10)
   - Tax record list view
   - Tax record details
   - Payment recording UI
   - Report generation UI
   - Import wizard

### Subscription Control

```go
// Tenant feature flag for tax module
type TenantFeatures struct {
    TaxModuleEnabled     bool      `json:"tax_module_enabled"`
    TaxModuleStartDate   time.Time `json:"tax_module_start_date"`
    TaxModuleEndDate     *time.Time `json:"tax_module_end_date"`
    TaxModulePlan        string    `json:"tax_module_plan"` // basic, premium
}

// Middleware to check subscription
func RequireTaxSubscription() gin.HandlerFunc {
    return func(c *gin.Context) {
        tenant := GetTenantFromContext(c)
        if !tenant.Features.TaxModuleEnabled {
            c.JSON(403, gin.H{"error": "Tax module not enabled for this tenant"})
            c.Abort()
            return
        }
        c.Next()
    }
}
```

---

## Appendix A: Sample Import Mapping

```go
// Excel column to domain field mapping
type TaxImportMapping struct {
    RowNumber           string `column:"N°"`
    OwnerName           string `column:"Propriétaire"`
    PropertyType        string `column:"Bien"`
    Municipality        string `column:"Commune"`
    Neighborhood        string `column:"Quartier"`
    TaxCenter           string `column:"Centre d'imposition"`
    AccountingPost      string `column:"Poste Comptable"`
    TaxpayerAccount     string `column:"Compte Contribuable"`
    PreviousYearArrears int64  `column:"Arriérés impôts {PREV_YEAR}"`
    Penalties           int64  `column:"Penalité"`
    CurrentYearTax      int64  `column:"Montant Impôt {YEAR}"`
    TotalDue            int64  `column:"Total Impôts dûs"`
    TotalPaid           int64  `column:"Total Versé"`
    RemainingBalance    int64  `column:"Reste à payer"`
    JanuaryPayment      int64  `column:"Janv."`
    FebruaryPayment     int64  `column:"Fév."`
    MarchPayment        int64  `column:"Mars"`
    AprilPayment        int64  `column:"Avr."`
    MayPayment          int64  `column:"Mai"`
    JunePayment         int64  `column:"Juin"`
    JulyPayment         int64  `column:"Juil."`
    AugustPayment       int64  `column:"Août"`
    SeptemberPayment    int64  `column:"Sept."`
    OctoberPayment      int64  `column:"Oct."`
    NovemberPayment     int64  `column:"Nov."`
    DecemberPayment     int64  `column:"Déc."`
    Observations        string `column:"Observations"`
    ActionsRequired     string `column:"Actions à mener"`
}
```

---

## Appendix B: Report Templates

### Owner Tax Summary Report
```
╔══════════════════════════════════════════════════════════════════╗
║           ÉTAT DES IMPÔTS FONCIERS - RÉCAPITULATIF PROPRIÉTAIRE  ║
╠══════════════════════════════════════════════════════════════════╣
║ Propriétaire: COULIBALY Paule                                     ║
║ Compte Contribuable: 18 684 64 A                                  ║
║ Année fiscale: 2025                                               ║
║ Date d'édition: 16/01/2025                                        ║
╠══════════════════════════════════════════════════════════════════╣
║ PROPRIÉTÉS                                                        ║
╠════════════════════════╤═══════════════╤════════════╤════════════╣
║ Bien                   │ Commune       │ Impôt dû   │ Reste      ║
╠════════════════════════╪═══════════════╪════════════╪════════════╣
║ Villa Duplex (TIT BAD) │ Bingerville   │   108,000  │   108,000  ║
║ Terrain nu (Nord-Est)  │ Bingerville   │   147,600  │   147,600  ║
║ Terrain nu (Nord-Est)  │ Bingerville   │   123,300  │   123,300  ║
║ Villa Duplex (Oscars)  │ Cocody        │ 1,872,000  │ 1,872,000  ║
║ Villas duplex (BMW)    │ Cocody        │ 7,200,000  │ 7,200,000  ║
║ Villa basse (Vallon)   │ Cocody        │ 5,040,000  │ 5,040,000  ║
╠════════════════════════╧═══════════════╪════════════╪════════════╣
║                              TOTAL     │14,490,900  │14,490,900  ║
╚════════════════════════════════════════╧════════════╧════════════╝
```

### Yearly Agency Summary
```
╔══════════════════════════════════════════════════════════════════╗
║              SYNTHÈSE ANNUELLE IMPÔTS FONCIERS 2025              ║
╠══════════════════════════════════════════════════════════════════╣
║ Agence: MAAGI Demo Company                                        ║
║ Période: Janvier - Décembre 2025                                  ║
╠══════════════════════════════════════════════════════════════════╣
║ INDICATEURS CLÉS                                                  ║
╠════════════════════════════════════════╤═════════════════════════╣
║ Nombre de propriétaires gérés          │                     125 ║
║ Nombre de propriétés                   │                     189 ║
║ Total impôts dus                       │         1,245,600,000 F ║
║ Total versé                            │           856,400,000 F ║
║ Reste à payer                          │           389,200,000 F ║
║ Taux de recouvrement                   │                  68.7%  ║
╠════════════════════════════════════════╧═════════════════════════╣
║ RÉPARTITION PAR STATUT                                            ║
╠════════════════════════════════════════╤═════════════════════════╣
║ Soldés                                 │                      45 ║
║ En cours de paiement                   │                      98 ║
║ Arriérés (impayés)                     │                      46 ║
╚════════════════════════════════════════╧═════════════════════════╝
```

---

## Appendix C: Reminder Configuration

```go
// Reminder rules configuration
type ReminderConfig struct {
    // When to send reminders (days before due date)
    DaysBeforeDue []int `json:"days_before_due"` // [7, 3, 1]

    // Escalation for overdue
    OverdueEscalation []OverdueRule `json:"overdue_escalation"`

    // Notification channels
    Channels []string `json:"channels"` // ["email", "sms", "push"]

    // Templates
    EmailTemplate string `json:"email_template"`
    SMSTemplate   string `json:"sms_template"`
}

type OverdueRule struct {
    DaysOverdue int      `json:"days_overdue"`
    Actions     []string `json:"actions"` // ["email", "sms", "call"]
    EscalateTo  string   `json:"escalate_to"` // "manager", "owner"
}

// Default configuration
var DefaultReminderConfig = ReminderConfig{
    DaysBeforeDue: []int{7, 3, 1},
    OverdueEscalation: []OverdueRule{
        {DaysOverdue: 7, Actions: []string{"email"}, EscalateTo: ""},
        {DaysOverdue: 14, Actions: []string{"email", "sms"}, EscalateTo: ""},
        {DaysOverdue: 30, Actions: []string{"email", "sms"}, EscalateTo: "manager"},
    },
    Channels: []string{"email", "sms"},
}
```

---

## Document History

| Version | Date | Author | Changes |
|---------|------|--------|---------|
| 1.0 | 2025-01-16 | MAAGI Team | Initial proposal |
