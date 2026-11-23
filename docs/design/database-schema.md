# MAAGI Database Schema Documentation

## Table of Contents
- [Schema Overview](#schema-overview)
- [Core Tables](#core-tables)
- [Relationships](#relationships)
- [JSONB Fields](#jsonb-fields)
- [Indexes and Performance](#indexes-and-performance)
- [Migration History](#migration-history)
- [Data Types](#data-types)

## Schema Overview

The MAAGI database uses PostgreSQL 17 with extensive JSONB support for flexible data storage. The schema follows a multi-tenant architecture with audit trails and soft deletes.

### Database Configuration
- **Engine**: PostgreSQL 17
- **Character Set**: UTF-8
- **Timezone**: UTC
- **Connection Pool**: 10-100 connections

## Core Tables

### Authentication Module

#### `tenants`
Multi-tenant organization management
```sql
CREATE TABLE tenants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(), 
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    version BIGINT DEFAULT 0,
    
    name VARCHAR(255) NOT NULL,
    domain VARCHAR(255) UNIQUE,
    status VARCHAR(50) DEFAULT 'active',
    subscription_plan VARCHAR(100),
    
    -- Configuration
    settings JSONB,
    metadata JSONB
);
```

#### `users`  
User authentication and profile management
```sql
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    version BIGINT DEFAULT 0,
    
    -- Authentication
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    
    -- Profile
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    phone VARCHAR(20),
    user_type VARCHAR(50) NOT NULL,
    status VARCHAR(50) DEFAULT 'active',
    
    -- Tracking
    email_verified_at TIMESTAMPTZ,
    last_login_at TIMESTAMPTZ,
    failed_login_attempts INTEGER DEFAULT 0,
    locked_until TIMESTAMPTZ,
    
    -- Metadata
    preferred_language VARCHAR(10) DEFAULT 'en',
    metadata JSONB
);
```

#### `roles`
Role-based access control
```sql  
CREATE TABLE roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    version BIGINT DEFAULT 0,
    
    name VARCHAR(100) NOT NULL,
    description TEXT,
    is_system BOOLEAN DEFAULT false,
    
    UNIQUE(tenant_id, name)
);
```

### Property Module

#### `properties`
Core property information  
```sql
CREATE TABLE properties (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    version BIGINT DEFAULT 0,
    
    -- Basic Info
    title VARCHAR(500) NOT NULL,
    description TEXT,
    property_type VARCHAR(50) NOT NULL,
    
    -- Address (JSONB for flexibility)
    address JSONB NOT NULL,
    
    -- Location
    city VARCHAR(100),
    neighborhood VARCHAR(100), 
    country VARCHAR(100),
    
    -- Ownership
    owner_id UUID NOT NULL REFERENCES users(id),
    
    -- Status
    status VARCHAR(50) DEFAULT 'available',
    
    -- Property Details (JSONB for complex characteristics)
    characteristics JSONB,
    features JSONB,
    
    -- Legal
    legal_restrictions JSONB,
    
    -- Metadata
    metadata JSONB
);
```

#### `property_images`
Property image management
```sql
CREATE TABLE property_images (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    
    property_id UUID NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
    
    -- Image Info
    url TEXT NOT NULL,
    alt_text TEXT,
    caption TEXT,
    
    -- Organization
    is_primary BOOLEAN DEFAULT false,
    display_order INTEGER DEFAULT 0,
    
    -- Metadata
    file_size BIGINT,
    mime_type VARCHAR(100),
    width INTEGER,
    height INTEGER
);
```

#### `sales_listings`
Property sales listings
```sql
CREATE TABLE sales_listings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    version BIGINT DEFAULT 0,
    
    property_id UUID NOT NULL REFERENCES properties(id),
    
    -- Listing Info
    listing_type VARCHAR(50) NOT NULL,
    status VARCHAR(50) DEFAULT 'draft',
    description TEXT,
    
    -- Pricing
    price_amount BIGINT NOT NULL,
    price_currency CHAR(3) DEFAULT 'XOF',
    commission_rate DECIMAL(5,4),
    minimum_offer_amount BIGINT,
    minimum_offer_currency CHAR(3) DEFAULT 'XOF',
    
    -- Listing Management
    listed_by UUID NOT NULL REFERENCES users(id),
    listed_at TIMESTAMPTZ DEFAULT NOW(),
    expires_at TIMESTAMPTZ,
    is_exclusive BOOLEAN DEFAULT false,
    
    -- Contact (Embedded JSON structure)
    contact_name VARCHAR(255),
    contact_phone VARCHAR(20),
    contact_email VARCHAR(255),
    contact_whatsapp VARCHAR(20),
    preferred_contact VARCHAR(20),
    
    -- Viewing Rules
    viewing_days VARCHAR(255),
    viewing_start_time VARCHAR(10),
    viewing_end_time VARCHAR(10),
    notice_required INTEGER,
    max_group_size INTEGER,
    requires_approval BOOLEAN DEFAULT false,
    special_notes TEXT,
    
    -- Marketing (JSONB arrays)
    marketing_channels JSONB,
    featured_until TIMESTAMPTZ,
    
    -- Statistics
    view_count INTEGER DEFAULT 0,
    inquiry_count INTEGER DEFAULT 0,
    viewing_count INTEGER DEFAULT 0
);
```

### Financial Module

#### `invoices`
Invoice management with complex structure
```sql
CREATE TABLE invoices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    version BIGINT DEFAULT 0,
    
    -- Invoice Identity
    invoice_number VARCHAR(100) UNIQUE NOT NULL,
    external_id VARCHAR(255),
    
    -- Invoice Details
    title VARCHAR(500) NOT NULL,
    description TEXT,
    currency CHAR(3) NOT NULL DEFAULT 'XOF',
    
    -- Amounts (stored as cents/centimes)
    subtotal_amount BIGINT NOT NULL DEFAULT 0,
    subtotal_currency CHAR(3) NOT NULL DEFAULT 'XOF',
    tax_amount BIGINT DEFAULT 0,
    tax_currency CHAR(3) NOT NULL DEFAULT 'XOF',
    discount_amount BIGINT DEFAULT 0,
    discount_currency CHAR(3) NOT NULL DEFAULT 'XOF',
    total_amount BIGINT NOT NULL DEFAULT 0,
    total_currency CHAR(3) NOT NULL DEFAULT 'XOF',
    paid_amount BIGINT DEFAULT 0,
    paid_currency CHAR(3) NOT NULL DEFAULT 'XOF',
    outstanding_amount BIGINT DEFAULT 0,
    outstanding_currency CHAR(3) NOT NULL DEFAULT 'XOF',
    
    -- Client Information
    client_id UUID NOT NULL,
    client_name VARCHAR(255) NOT NULL,
    client_email VARCHAR(255),
    client_phone VARCHAR(50),
    
    -- Address Information (Added during schema fixes)
    client_street TEXT,
    client_city VARCHAR(100),
    client_region VARCHAR(100),  -- Added for GORM compatibility
    client_country VARCHAR(100),
    client_postal_code VARCHAR(20),
    
    billing_street TEXT,
    billing_city VARCHAR(100),
    billing_region VARCHAR(100),  -- Added for GORM compatibility
    billing_country VARCHAR(100),
    billing_postal_code VARCHAR(20),
    
    -- Status and Timing
    status VARCHAR(50) NOT NULL DEFAULT 'draft',
    status_history JSONB,
    
    -- Important Dates
    issue_date TIMESTAMPTZ NOT NULL,
    due_date TIMESTAMPTZ NOT NULL,
    sent_date TIMESTAMPTZ,
    paid_date TIMESTAMPTZ,
    cancelled_date TIMESTAMPTZ,
    
    -- Related Entities (Added during schema fixes)
    property_id UUID,
    contract_id UUID,  -- Added
    project_id UUID,   -- Added
    
    -- Tax Information
    tax_rate DECIMAL(5,4) DEFAULT 0.0000,
    tax_type VARCHAR(50),
    tax_registration VARCHAR(100),
    
    -- Templates and Communication
    template VARCHAR(100),
    language VARCHAR(10) DEFAULT 'fr',
    notes TEXT,
    terms TEXT,
    
    -- Payment Information (Added during schema fixes)
    payments JSONB,           -- Added
    payment_terms TEXT,       -- Added
    payment_methods JSONB,    -- Added
    
    -- Reminders (Added during schema fixes)
    reminders_sent INTEGER DEFAULT 0,    -- Added
    last_reminder_at TIMESTAMPTZ,        -- Added
    next_reminder_at TIMESTAMPTZ,        -- Added
    
    -- Metadata (Added during schema fixes)
    tags JSONB,               -- Added
    metadata JSONB
);
```

#### `invoice_items`
Individual line items for invoices
```sql
CREATE TABLE invoice_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID,          -- Added during schema fixes
    updated_by UUID,          -- Added during schema fixes
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    version BIGINT DEFAULT 0, -- Added during schema fixes
    
    invoice_id UUID NOT NULL REFERENCES invoices(id) ON DELETE CASCADE,
    
    -- Item Details
    name VARCHAR(255),        -- Legacy field (nullable)
    description TEXT,
    quantity DECIMAL(10,4) NOT NULL DEFAULT 1.0000,
    
    -- Pricing (Multiple representations for compatibility)
    unit_price BIGINT,        -- Legacy field
    unit_amount BIGINT,       -- Added for GORM embedding  
    unit_currency CHAR(3) NOT NULL DEFAULT 'XOF',
    
    line_total BIGINT,        -- Legacy field
    total_amount BIGINT,      -- Added for GORM embedding
    total_currency CHAR(3) DEFAULT 'XOF',  -- Added
    line_currency CHAR(3) NOT NULL DEFAULT 'XOF',
    
    -- Tax Information
    tax_rate DECIMAL(5,4) DEFAULT 0.0000,
    tax_amount BIGINT DEFAULT 0,
    tax_currency CHAR(3) DEFAULT 'XOF',  -- Added
    
    -- Classification
    item_category VARCHAR(100),
    item_code VARCHAR(100),
    category TEXT,            -- Added for GORM compatibility
    product_code TEXT,        -- Added for GORM compatibility
    
    -- Related Entities (Added during schema fixes)
    property_id UUID,         -- Added
    service_id UUID,          -- Added
    
    -- Metadata
    metadata JSONB
);
```

## Relationships

### Entity Relationship Diagram

```
tenants (1) ──┬─── (n) users
              └─── (n) properties
                   │
                   ├─── (n) property_images  
                   ├─── (n) property_documents
                   ├─── (n) sales_listings ──┬─── (n) property_viewings
                   │                          └─── (n) sales_offers
                   └─── (n) rental_listings ──┬─── (n) property_viewings
                                              └─── (n) rental_applications

users (1) ──┬─── (n) properties [owner]
            ├─── (n) sales_listings [listed_by]
            └─── (n) invoices [client]

invoices (1) ──── (n) invoice_items
         │
         └─── (n) payments
```

### Key Foreign Key Relationships

```sql
-- Multi-tenancy
ALTER TABLE users ADD CONSTRAINT fk_users_tenant 
    FOREIGN KEY (tenant_id) REFERENCES tenants(id);
    
-- Property ownership
ALTER TABLE properties ADD CONSTRAINT fk_properties_owner 
    FOREIGN KEY (owner_id) REFERENCES users(id);
    
-- Listing relationships  
ALTER TABLE sales_listings ADD CONSTRAINT fk_sales_listings_property 
    FOREIGN KEY (property_id) REFERENCES properties(id);
    
-- Financial relationships
ALTER TABLE invoice_items ADD CONSTRAINT fk_invoice_items_invoice 
    FOREIGN KEY (invoice_id) REFERENCES invoices(id) ON DELETE CASCADE;
```

## JSONB Fields

### Property Characteristics
```json
{
  "total_area": 450.0,
  "bedrooms": 4,
  "bathrooms": 3,
  "floors": 2,
  "parking_spaces": 2,
  "condition": "excellent",
  "furnishing": "unfurnished",
  "year_built": 2020,
  "lot_size": 800.0
}
```

### Property Address
```json
{
  "street": "Route des Almadies",
  "city": "Dakar", 
  "district": "Almadies",
  "postal_code": "12500",
  "country": "Senegal",
  "coordinates": {
    "latitude": 14.7167,
    "longitude": -17.4833
  }
}
```

### Marketing Channels Array  
```json
["MLS", "Website", "Social Media", "Print Ads", "Radio"]
```

### Utilities Included Array
```json  
["Water", "Electricity", "Internet", "Cable TV", "Security"]
```

### Status History
```json
[
  {
    "status": "draft",
    "timestamp": "2024-01-15T10:00:00Z",
    "changed_by": "user-id",
    "reason": "Initial creation"
  },
  {
    "status": "active", 
    "timestamp": "2024-01-15T11:00:00Z",
    "changed_by": "user-id",
    "reason": "Published listing"
  }
]
```

## Indexes and Performance

### Critical Indexes

```sql
-- Authentication
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_tenant_status ON users(tenant_id, status);

-- Properties
CREATE INDEX idx_properties_tenant ON properties(tenant_id);
CREATE INDEX idx_properties_owner ON properties(owner_id);
CREATE INDEX idx_properties_type_city ON properties(property_type, city);
CREATE INDEX idx_properties_status ON properties(status);

-- Property Images
CREATE INDEX idx_property_images_property ON property_images(property_id);
CREATE INDEX idx_property_images_primary ON property_images(property_id, is_primary);

-- Sales Listings
CREATE INDEX idx_sales_listings_property ON sales_listings(property_id);
CREATE INDEX idx_sales_listings_tenant_status ON sales_listings(tenant_id, status);
CREATE INDEX idx_sales_listings_agent ON sales_listings(listed_by);
CREATE INDEX idx_sales_listings_price ON sales_listings(price_amount);

-- JSONB Indexes for fast queries
CREATE INDEX idx_properties_characteristics 
    ON properties USING gin(characteristics);
CREATE INDEX idx_sales_listings_marketing 
    ON sales_listings USING gin(marketing_channels);

-- Financial
CREATE INDEX idx_invoices_tenant_status ON invoices(tenant_id, status);
CREATE INDEX idx_invoices_client ON invoices(client_id);
CREATE INDEX idx_invoices_due_date ON invoices(due_date) 
    WHERE status IN ('sent', 'overdue');
CREATE INDEX idx_invoice_items_invoice ON invoice_items(invoice_id);
```

### Query Performance Optimizations

```sql
-- Fast property search with JSONB
SELECT * FROM properties 
WHERE tenant_id = $1 
  AND characteristics->>'bedrooms' >= '3'
  AND characteristics->>'condition' = 'excellent';

-- Fast listing search with marketing channels
SELECT * FROM sales_listings 
WHERE tenant_id = $1
  AND status = 'active'
  AND marketing_channels ? 'Website';
```

## Migration History

### Schema Evolution

#### Initial Schema (v1.0)
- Basic table structure
- Standard foreign key relationships
- Basic JSONB fields

#### GORM Compatibility Updates (v1.1)
During Go 1.24 and GORM v1.30.1 upgrade:

**Invoice Table Additions:**
```sql
ALTER TABLE invoices ADD COLUMN client_region VARCHAR(100);
ALTER TABLE invoices ADD COLUMN billing_region VARCHAR(100);
ALTER TABLE invoices ADD COLUMN contract_id UUID;
ALTER TABLE invoices ADD COLUMN project_id UUID;
ALTER TABLE invoices ADD COLUMN payments JSONB;
ALTER TABLE invoices ADD COLUMN payment_terms TEXT;
ALTER TABLE invoices ADD COLUMN payment_methods JSONB;
ALTER TABLE invoices ADD COLUMN tax_type TEXT;
ALTER TABLE invoices ADD COLUMN tax_registration TEXT;
ALTER TABLE invoices ADD COLUMN template TEXT;
ALTER TABLE invoices ADD COLUMN language VARCHAR(10) DEFAULT 'fr';
ALTER TABLE invoices ADD COLUMN terms TEXT;
ALTER TABLE invoices ADD COLUMN reminders_sent INTEGER DEFAULT 0;
ALTER TABLE invoices ADD COLUMN last_reminder_at TIMESTAMPTZ;
ALTER TABLE invoices ADD COLUMN next_reminder_at TIMESTAMPTZ;
ALTER TABLE invoices ADD COLUMN tags JSONB;
```

**Invoice Items Table Additions:**
```sql
ALTER TABLE invoice_items ADD COLUMN created_by UUID;
ALTER TABLE invoice_items ADD COLUMN updated_by UUID;
ALTER TABLE invoice_items ADD COLUMN version BIGINT DEFAULT 0;
ALTER TABLE invoice_items ADD COLUMN unit_amount BIGINT;
ALTER TABLE invoice_items ADD COLUMN total_amount BIGINT;
ALTER TABLE invoice_items ADD COLUMN total_currency CHAR(3) DEFAULT 'XOF';
ALTER TABLE invoice_items ADD COLUMN tax_currency CHAR(3) DEFAULT 'XOF';
ALTER TABLE invoice_items ADD COLUMN property_id UUID;
ALTER TABLE invoice_items ADD COLUMN service_id UUID;
ALTER TABLE invoice_items ADD COLUMN category TEXT;
ALTER TABLE invoice_items ADD COLUMN product_code TEXT;

-- Remove NOT NULL constraints for legacy fields
ALTER TABLE invoice_items ALTER COLUMN name DROP NOT NULL;
ALTER TABLE invoice_items ALTER COLUMN unit_price DROP NOT NULL;
ALTER TABLE invoice_items ALTER COLUMN line_total DROP NOT NULL;
```

## Data Types

### Standard Types
- **UUID**: All primary keys and references
- **TIMESTAMPTZ**: All timestamp fields (UTC)
- **BIGINT**: Monetary amounts (in cents/centimes)
- **DECIMAL(5,4)**: Percentage rates (tax, commission)
- **JSONB**: Complex nested data structures
- **TEXT**: Long text fields without length limits
- **VARCHAR(n)**: String fields with known max length

### Money Representation
All monetary values are stored as BIGINT in the smallest currency unit:
- 1 XOF = 100 cents
- 10,000 XOF = 1,000,000 cents (stored as 1000000)

### Currency Codes
ISO 4217 three-letter currency codes:
- **XOF**: West African CFA franc (primary)
- **USD**: US Dollar
- **EUR**: Euro

### Status Enums

**Property Status:**
- `available`, `rented`, `sold`, `maintenance`, `inactive`

**Listing Status:**  
- `draft`, `active`, `paused`, `sold`, `rented`, `expired`, `withdrawn`

**Invoice Status:**
- `draft`, `sent`, `viewed`, `partial`, `paid`, `overdue`, `cancelled`

**User Status:**
- `active`, `inactive`, `suspended`, `pending_verification`

---

*This schema documentation reflects the current state after Go 1.24 upgrade and GORM compatibility improvements.*