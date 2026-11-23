# ADR-005: Database Design and GORM Implementation Decisions

**Status:** Accepted  
**Date:** 2025-08-13  
**Deciders:** Claude Code Development Team  

## Context

The tax module requires a robust database design to handle complex relationships, multi-currency support, audit trails, and multi-tenant architecture. We need to balance performance, data integrity, and maintainability while supporting GORM ORM for consistency with the rest of the MAAGI platform.

## Decision

We will implement a **comprehensive database design** using PostgreSQL with GORM ORM and the following architectural decisions:

### 1. Multi-Tenant Architecture with Row Level Security (RLS)

#### Tenant Isolation Strategy
```sql
-- All tax tables include tenant_id with RLS policies
CREATE POLICY tax_accounts_tenant_isolation ON tax_accounts
FOR ALL TO application_role
USING (tenant_id = current_setting('app.current_tenant_id')::uuid);

-- Example table structure
CREATE TABLE tax_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    property_id UUID NOT NULL,
    owner_id UUID NOT NULL,
    -- ... other fields
);
```

#### Benefits
- **Data Isolation**: Complete separation between tenants
- **Security**: Database-level enforcement of tenant boundaries
- **Performance**: Efficient filtering with proper indexing
- **Compliance**: Meets multi-tenant security requirements

### 2. Money Value Object Embedding Strategy

#### GORM Embedding Approach
```go
type TaxPayment struct {
    // Money value object embedded as separate columns
    Amount          Money `gorm:"-"`
    AmountValue     int64 `gorm:"column:amount_value"`
    AmountCurrency  string `gorm:"column:amount_currency"`
    
    PenaltyApplied  Money `gorm:"-"`
    PenaltyAppliedValue    int64  `gorm:"column:penalty_applied_value"`
    PenaltyAppliedCurrency string `gorm:"column:penalty_applied_currency"`
}
```

#### GORM Hooks for Money Value Objects
```go
func (tp *TaxPayment) BeforeCreate(tx *gorm.DB) error {
    tp.AmountValue = tp.Amount.Amount
    tp.AmountCurrency = tp.Amount.Currency
    tp.PenaltyAppliedValue = tp.PenaltyApplied.Amount
    tp.PenaltyAppliedCurrency = tp.PenaltyApplied.Currency
    return nil
}

func (tp *TaxPayment) AfterFind(tx *gorm.DB) error {
    tp.Amount = Money{Amount: tp.AmountValue, Currency: tp.AmountCurrency}
    tp.PenaltyApplied = Money{Amount: tp.PenaltyAppliedValue, Currency: tp.PenaltyAppliedCurrency}
    return nil
}
```

#### Rationale
- **Type Safety**: Maintains domain Money type in Go code
- **Database Efficiency**: Stores as separate columns for better querying
- **GORM Compatibility**: Works seamlessly with GORM ORM
- **Query Performance**: Enables efficient currency-based filtering

### 3. Database Schema Design

#### Core Tables Structure
```sql
-- Tax accounts table
CREATE TABLE tax_accounts (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,
    property_id UUID NOT NULL,
    owner_id UUID NOT NULL,
    tax_identifier VARCHAR(50) NOT NULL,
    country CHAR(2) NOT NULL,
    payment_schedule VARCHAR(20) NOT NULL,
    legal_system VARCHAR(20) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    
    -- Assessment amounts (in cents)
    assessed_value_amount BIGINT NOT NULL,
    assessed_value_currency CHAR(3) NOT NULL,
    yearly_tax_amount BIGINT NOT NULL,
    yearly_tax_currency CHAR(3) NOT NULL,
    
    -- Compliance tracking
    compliance_score DECIMAL(5,2) DEFAULT 0.00,
    last_compliance_check TIMESTAMP,
    
    -- Audit fields
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    
    UNIQUE(tenant_id, tax_identifier)
);

-- Tax payments table
CREATE TABLE tax_payments (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,
    tax_account_id UUID NOT NULL REFERENCES tax_accounts(id),
    installment_id UUID REFERENCES tax_installments(id),
    payment_reference VARCHAR(100) NOT NULL UNIQUE,
    
    -- Payment amounts (in cents)
    amount_value BIGINT NOT NULL,
    amount_currency CHAR(3) NOT NULL,
    penalty_applied_value BIGINT DEFAULT 0,
    penalty_applied_currency CHAR(3),
    
    -- Payment details
    payment_date TIMESTAMP NOT NULL,
    payment_method VARCHAR(20) NOT NULL,
    tax_year INTEGER NOT NULL,
    quarter INTEGER,
    
    -- Status and reconciliation
    status VARCHAR(20) NOT NULL DEFAULT 'completed',
    is_late BOOLEAN DEFAULT FALSE,
    days_late INTEGER DEFAULT 0,
    bank_reference VARCHAR(100),
    is_reconciled BOOLEAN DEFAULT FALSE,
    receipt_number VARCHAR(50) UNIQUE,
    
    -- Audit fields
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL
);
```

### 4. Indexing Strategy

#### Performance-Critical Indexes
```sql
-- Tax accounts indexes
CREATE INDEX idx_tax_accounts_tenant_property ON tax_accounts(tenant_id, property_id);
CREATE INDEX idx_tax_accounts_country_year ON tax_accounts(country, tax_year);
CREATE INDEX idx_tax_accounts_status ON tax_accounts(tenant_id, status);
CREATE INDEX idx_tax_accounts_compliance ON tax_accounts(tenant_id, compliance_score);

-- Tax payments indexes  
CREATE INDEX idx_tax_payments_tenant_account ON tax_payments(tenant_id, tax_account_id);
CREATE INDEX idx_tax_payments_year_quarter ON tax_payments(tax_year, quarter);
CREATE INDEX idx_tax_payments_status_date ON tax_payments(status, payment_date);
CREATE INDEX idx_tax_payments_reconciliation ON tax_payments(is_reconciled, bank_reference);

-- Tax installments indexes
CREATE INDEX idx_tax_installments_tenant_account ON tax_installments(tenant_id, tax_account_id);
CREATE INDEX idx_tax_installments_due_date ON tax_installments(due_date, status);
CREATE INDEX idx_tax_installments_overdue ON tax_installments(is_overdue, status);
```

### 5. JSONB Configuration Storage

#### Country Tax Configurations
```sql
CREATE TABLE country_tax_configs (
    country_code CHAR(2) PRIMARY KEY,
    country_name VARCHAR(100) NOT NULL,
    currency CHAR(3) NOT NULL,
    payment_schedule VARCHAR(20) NOT NULL,
    legal_system VARCHAR(20) NOT NULL,
    language CHAR(2) NOT NULL,
    
    -- JSONB configuration
    payment_deadlines JSONB NOT NULL,
    tax_rates JSONB NOT NULL,
    
    -- Numeric configurations
    grace_period_days INTEGER DEFAULT 5,
    penalty_rate DECIMAL(5,4) DEFAULT 0.02,
    max_penalty_rate DECIMAL(3,2) DEFAULT 0.50,
    
    -- Audit fields
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    created_by UUID NOT NULL
);

-- Indexes for JSONB queries
CREATE INDEX idx_country_configs_payment_schedule ON country_tax_configs(payment_schedule);
CREATE INDEX idx_country_configs_legal_system ON country_tax_configs(legal_system);
CREATE INDEX idx_country_configs_currency ON country_tax_configs(currency);
```

### 6. Audit Trail and Versioning

#### Audit Strategy
- **Created/Updated timestamps**: All tables include audit timestamps
- **User tracking**: Track who created/updated each record
- **Status history**: Separate tables for status change history
- **Version control**: Optimistic locking with version numbers

#### Example Audit Table
```sql
CREATE TABLE tax_payment_audit (
    id UUID PRIMARY KEY,
    tax_payment_id UUID NOT NULL,
    action VARCHAR(20) NOT NULL, -- INSERT, UPDATE, DELETE
    old_values JSONB,
    new_values JSONB,
    changed_by UUID NOT NULL,
    changed_at TIMESTAMP NOT NULL DEFAULT NOW()
);
```

### 7. Database Migrations Strategy

#### Migration Structure
- **Sequential numbering**: 12-create-tax-schema.sql, 13-create-tax-tables.sql, etc.
- **Rollback scripts**: Each migration includes rollback instructions
- **Data migration scripts**: Separate scripts for data transformations
- **Environment-specific**: Different migrations for dev/staging/production

#### Migration Files
1. `12-create-tax-schema.sql`: Schema and type definitions
2. `13-create-tax-tables.sql`: Core tables with constraints and indexes
3. `14-create-tax-views-functions.sql`: Views, functions, and triggers
4. `15-create-tax-country-configs.sql`: Country configuration data

## Consequences

### Positive
- ✅ **Performance**: Optimized queries with proper indexing
- ✅ **Data Integrity**: Foreign key constraints and check constraints
- ✅ **Multi-tenancy**: Secure tenant isolation with RLS
- ✅ **Type Safety**: Money value objects maintain domain types
- ✅ **Auditability**: Complete audit trail for compliance
- ✅ **Scalability**: Efficient database design for large datasets
- ✅ **Maintainability**: GORM ORM consistency across the platform

### Negative
- ❌ **Complexity**: Complex database schema with many relationships
- ❌ **Migration overhead**: Multiple migration files to maintain
- ❌ **GORM hooks**: Additional complexity for Money value object handling

## Implementation Details

### GORM Configuration
```go
// Auto-migration setup
func AutoMigrate(db *gorm.DB) error {
    return db.AutoMigrate(
        &TaxAccount{},
        &TaxPayment{},
        &TaxInstallment{},
        &TaxDeclaration{},
        &TaxNotice{},
        &TaxLegalProceeding{},
        &CountryTaxConfig{},
    )
}
```

### Repository Pattern Implementation
- Interface-based repositories for testability
- GORM-specific implementations for production
- In-memory implementations for testing
- Transaction support for data consistency

### Performance Monitoring
- Query performance monitoring
- Index usage analysis
- Connection pool optimization
- Slow query identification

## Alternatives Considered

1. **NoSQL database**: Rejected due to relational data complexity
2. **Microservice database per module**: Rejected due to transaction complexity
3. **Manual SQL instead of GORM**: Rejected for consistency with platform
4. **Single Money column with JSON**: Rejected due to query limitations

## Related ADRs
- ADR-001: Tax Module Architecture
- ADR-002: Country Configuration Strategy
- ADR-003: Payment Processing Architecture
- ADR-004: Tax Compliance and Reporting