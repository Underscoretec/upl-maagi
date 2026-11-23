# Owner Module - Design and Architecture Document

## Version 1.0 - November 2024

### Table of Contents
1. [Executive Summary](#executive-summary)
2. [Architecture Overview](#architecture-overview)
3. [Data Model Design](#data-model-design)
4. [API Design](#api-design)
5. [Security Architecture](#security-architecture)
6. [Frontend Architecture](#frontend-architecture)
7. [Implementation Phases](#implementation-phases)
8. [Testing Strategy](#testing-strategy)

## Executive Summary

The Owner module is a critical component of the MAAGI property management system that manages property owners, their financial transactions, documents, and provides self-service capabilities. This document outlines the comprehensive design and architecture for implementing a robust, secure, and scalable Owner management system.

### Key Objectives
- Complete owner identity and profile management
- Automated financial processing and statement generation
- Secure document management and access control
- Real-time owner portal with self-service capabilities
- Multi-tenant security with JWT-based authentication
- Comprehensive audit trail and compliance features

## Architecture Overview

### System Architecture

```mermaid
graph TB
    subgraph "Frontend Layer"
        A[Vue.js Owner Portal] --> B[Owner Management UI]
        A --> C[Financial Dashboard]
        A --> D[Document Manager]
    end
    
    subgraph "API Gateway"
        E[JWT Authentication] --> F[Tenant Context]
        F --> G[Rate Limiting]
        G --> H[API Router]
    end
    
    subgraph "Business Logic Layer"
        I[Owner Service] --> J[Financial Service]
        I --> K[Document Service]
        I --> L[Communication Service]
        J --> M[Payment Processor]
        J --> N[Statement Generator]
    end
    
    subgraph "Data Layer"
        O[(PostgreSQL)]
        P[(Document Storage)]
        Q[(Audit Logs)]
    end
    
    A --> E
    H --> I
    I --> O
    K --> P
    I --> Q
```

### Component Architecture

```
/internal/modules/owner/
├── domain/
│   ├── owner.go                 # Owner entity & value objects
│   ├── bank_account.go          # Bank account management
│   ├── commission.go            # Commission structure
│   ├── insurance.go             # Insurance tracking
│   └── repository.go            # Repository interfaces
├── application/
│   ├── services/
│   │   ├── owner_service.go     # Core owner operations
│   │   ├── financial_service.go # Financial management
│   │   └── document_service.go  # Document handling
│   ├── commands/                # Command handlers
│   └── queries/                 # Query handlers
├── infrastructure/
│   ├── persistence/
│   │   ├── owner_repository.go  # PostgreSQL implementation
│   │   └── migrations/          # Database migrations
│   ├── storage/
│   │   └── document_storage.go  # File storage implementation
│   └── external/
│       ├── sms_gateway.go       # SMS integration
│       └── email_service.go     # Email service
└── api/
    ├── handlers/
    │   ├── owner_handler.go     # HTTP handlers
    │   └── financial_handler.go # Financial endpoints
    ├── middleware/
    │   ├── auth.go              # JWT validation
    │   └── tenant_context.go    # Tenant isolation
    └── dto/
        └── owner_dto.go         # Data transfer objects
```

## Data Model Design

### Core Owner Entity

```sql
-- Enhanced Owner table with complete specification requirements
CREATE TABLE owners (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    
    -- Identity Information
    owner_type VARCHAR(20) NOT NULL CHECK (owner_type IN ('natural_person', 'legal_entity')),
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    company_name VARCHAR(200),
    manager_name VARCHAR(200),
    email VARCHAR(255) NOT NULL UNIQUE,
    phone VARCHAR(50),
    profession VARCHAR(100),
    nationality VARCHAR(100),
    date_of_birth DATE,
    place_of_birth VARCHAR(200),
    
    -- Address Information
    address_street VARCHAR(255),
    address_city VARCHAR(100),
    address_postal_code VARCHAR(20),
    address_country VARCHAR(100),
    
    -- Business Information
    tax_management_preference VARCHAR(20) DEFAULT 'agency_managed',
    default_commission_type VARCHAR(20) DEFAULT 'percentage',
    default_commission_value DECIMAL(10,2),
    
    -- Metadata
    status VARCHAR(20) DEFAULT 'active',
    verification_status VARCHAR(20) DEFAULT 'pending',
    metadata JSONB,
    
    -- Audit Fields
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by UUID REFERENCES users(id),
    updated_by UUID REFERENCES users(id),
    
    -- Indexes
    INDEX idx_owners_tenant (tenant_id),
    INDEX idx_owners_email (email),
    INDEX idx_owners_status (status),
    INDEX idx_owners_type (owner_type)
);

-- Bank Accounts
CREATE TABLE owner_bank_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id UUID NOT NULL REFERENCES owners(id) ON DELETE CASCADE,
    account_name VARCHAR(200) NOT NULL,
    bank_name VARCHAR(200) NOT NULL,
    account_number VARCHAR(50) NOT NULL,
    iban VARCHAR(50),
    swift_code VARCHAR(20),
    branch_code VARCHAR(20),
    is_primary BOOLEAN DEFAULT false,
    status VARCHAR(20) DEFAULT 'active',
    rib_document_id UUID REFERENCES documents(id),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    
    INDEX idx_bank_accounts_owner (owner_id),
    UNIQUE(owner_id, account_number)
);

-- Property-Owner Relationships with Commission Settings
CREATE TABLE property_owners (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
    owner_id UUID NOT NULL REFERENCES owners(id) ON DELETE CASCADE,
    ownership_percentage DECIMAL(5,2) DEFAULT 100.00,
    commission_type VARCHAR(20),
    commission_value DECIMAL(10,2),
    management_start_date DATE NOT NULL,
    management_end_date DATE,
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    
    INDEX idx_property_owners_property (property_id),
    INDEX idx_property_owners_owner (owner_id),
    UNIQUE(property_id, owner_id)
);

-- Insurance Tracking
CREATE TABLE owner_insurances (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id UUID NOT NULL REFERENCES owners(id) ON DELETE CASCADE,
    property_id UUID NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
    insurance_type VARCHAR(50) NOT NULL,
    insurance_company VARCHAR(200) NOT NULL,
    policy_number VARCHAR(100) NOT NULL,
    coverage_amount DECIMAL(15,2),
    premium_amount DECIMAL(10,2),
    payment_frequency VARCHAR(20),
    effective_date DATE NOT NULL,
    expiry_date DATE NOT NULL,
    status VARCHAR(20) DEFAULT 'active',
    policy_document_id UUID REFERENCES documents(id),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    
    INDEX idx_insurance_owner (owner_id),
    INDEX idx_insurance_property (property_id),
    INDEX idx_insurance_expiry (expiry_date)
);

-- Owner Documents
CREATE TABLE owner_documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id UUID NOT NULL REFERENCES owners(id) ON DELETE CASCADE,
    document_type VARCHAR(50) NOT NULL,
    document_name VARCHAR(255) NOT NULL,
    file_path VARCHAR(500) NOT NULL,
    file_size BIGINT,
    mime_type VARCHAR(100),
    is_verified BOOLEAN DEFAULT false,
    verified_by UUID REFERENCES users(id),
    verified_at TIMESTAMP,
    expiry_date DATE,
    metadata JSONB,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by UUID REFERENCES users(id),
    
    INDEX idx_owner_documents_owner (owner_id),
    INDEX idx_owner_documents_type (document_type)
);

-- Financial Statements
CREATE TABLE owner_statements (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id UUID NOT NULL REFERENCES owners(id) ON DELETE CASCADE,
    statement_period_start DATE NOT NULL,
    statement_period_end DATE NOT NULL,
    total_rent_collected DECIMAL(15,2) DEFAULT 0,
    total_expenses DECIMAL(15,2) DEFAULT 0,
    commission_amount DECIMAL(15,2) DEFAULT 0,
    net_amount DECIMAL(15,2) DEFAULT 0,
    payment_status VARCHAR(20) DEFAULT 'pending',
    payment_date DATE,
    transfer_reference VARCHAR(100),
    bank_account_id UUID REFERENCES owner_bank_accounts(id),
    statement_document_id UUID REFERENCES documents(id),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    approved_by UUID REFERENCES users(id),
    approved_at TIMESTAMP,
    
    INDEX idx_statements_owner (owner_id),
    INDEX idx_statements_period (statement_period_start, statement_period_end),
    INDEX idx_statements_status (payment_status)
);

-- Audit Log for Owner Actions
CREATE TABLE owner_audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id UUID NOT NULL REFERENCES owners(id) ON DELETE CASCADE,
    action VARCHAR(100) NOT NULL,
    entity_type VARCHAR(50) NOT NULL,
    entity_id UUID,
    old_values JSONB,
    new_values JSONB,
    ip_address INET,
    user_agent TEXT,
    performed_by UUID REFERENCES users(id),
    performed_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    
    INDEX idx_audit_owner (owner_id),
    INDEX idx_audit_performed_at (performed_at)
);
```

### Domain Models (Go)

```go
// internal/modules/owner/domain/owner.go
package domain

import (
    "time"
    "github.com/google/uuid"
)

type OwnerType string

const (
    OwnerTypeNaturalPerson OwnerType = "natural_person"
    OwnerTypeLegalEntity   OwnerType = "legal_entity"
)

type TaxManagementPreference string

const (
    TaxManagementSelf   TaxManagementPreference = "self_managed"
    TaxManagementAgency TaxManagementPreference = "agency_managed"
)

type Owner struct {
    ID       uuid.UUID `json:"id"`
    TenantID uuid.UUID `json:"tenant_id"`
    
    // Identity
    OwnerType    OwnerType `json:"owner_type"`
    FirstName    string    `json:"first_name,omitempty"`
    LastName     string    `json:"last_name,omitempty"`
    CompanyName  string    `json:"company_name,omitempty"`
    ManagerName  string    `json:"manager_name,omitempty"`
    Email        string    `json:"email"`
    Phone        string    `json:"phone,omitempty"`
    Profession   string    `json:"profession,omitempty"`
    Nationality  string    `json:"nationality,omitempty"`
    DateOfBirth  *time.Time `json:"date_of_birth,omitempty"`
    PlaceOfBirth string    `json:"place_of_birth,omitempty"`
    
    // Address
    Address Address `json:"address"`
    
    // Business
    TaxManagementPreference TaxManagementPreference `json:"tax_management_preference"`
    DefaultCommission       Commission              `json:"default_commission"`
    
    // Relations
    BankAccounts []BankAccount `json:"bank_accounts"`
    Properties   []PropertyOwnership `json:"properties"`
    Documents    []Document    `json:"documents"`
    Insurances   []Insurance   `json:"insurances"`
    
    // Metadata
    Status             string                 `json:"status"`
    VerificationStatus string                 `json:"verification_status"`
    Metadata           map[string]interface{} `json:"metadata,omitempty"`
    
    // Audit
    CreatedAt time.Time  `json:"created_at"`
    UpdatedAt time.Time  `json:"updated_at"`
    CreatedBy *uuid.UUID `json:"created_by,omitempty"`
    UpdatedBy *uuid.UUID `json:"updated_by,omitempty"`
}

type Address struct {
    Street     string `json:"street"`
    City       string `json:"city"`
    PostalCode string `json:"postal_code"`
    Country    string `json:"country"`
}

type Commission struct {
    Type  string  `json:"type"` // "percentage" or "fixed"
    Value float64 `json:"value"`
}

// Business Rules
func (o *Owner) Validate() error {
    if o.Email == "" {
        return ErrEmailRequired
    }
    
    if o.OwnerType == OwnerTypeLegalEntity && o.CompanyName == "" {
        return ErrCompanyNameRequired
    }
    
    if o.OwnerType == OwnerTypeNaturalPerson && (o.FirstName == "" || o.LastName == "") {
        return ErrNameRequired
    }
    
    return nil
}

func (o *Owner) CanReceivePayments() bool {
    return o.Status == "active" && 
           o.VerificationStatus == "verified" && 
           len(o.BankAccounts) > 0
}

func (o *Owner) GetPrimaryBankAccount() *BankAccount {
    for _, account := range o.BankAccounts {
        if account.IsPrimary && account.Status == "active" {
            return &account
        }
    }
    if len(o.BankAccounts) > 0 {
        return &o.BankAccounts[0]
    }
    return nil
}
```

## API Design

### RESTful API Endpoints

```yaml
# Owner Management APIs
/api/v1/owners:
  get:
    summary: List all owners for tenant
    security: [JWT]
    parameters:
      - page: integer
      - limit: integer
      - search: string
      - owner_type: string
      - status: string
    responses:
      200: List of owners with pagination
      
  post:
    summary: Create new owner
    security: [JWT]
    requestBody:
      required: true
      content:
        application/json:
          schema: $ref: '#/components/schemas/CreateOwnerRequest'
    responses:
      201: Created owner

/api/v1/owners/{id}:
  get:
    summary: Get owner details
    security: [JWT]
    responses:
      200: Owner details with relations
      404: Owner not found
      
  put:
    summary: Update owner
    security: [JWT]
    requestBody:
      required: true
      content:
        application/json:
          schema: $ref: '#/components/schemas/UpdateOwnerRequest'
    responses:
      200: Updated owner
      
  delete:
    summary: Deactivate owner
    security: [JWT]
    responses:
      204: Owner deactivated

# Financial Management
/api/v1/owners/{id}/statements:
  get:
    summary: Get owner financial statements
    security: [JWT]
    parameters:
      - start_date: string
      - end_date: string
      - status: string
    responses:
      200: List of statements
      
  post:
    summary: Generate statement for period
    security: [JWT]
    requestBody:
      required: true
      content:
        application/json:
          schema:
            type: object
            properties:
              period_start: string
              period_end: string
              property_ids: array
    responses:
      201: Generated statement

/api/v1/owners/{id}/bank-accounts:
  get:
    summary: List owner bank accounts
    security: [JWT]
    responses:
      200: List of bank accounts
      
  post:
    summary: Add bank account
    security: [JWT]
    requestBody:
      required: true
      content:
        application/json:
          schema: $ref: '#/components/schemas/BankAccountRequest'
    responses:
      201: Created bank account

# Document Management
/api/v1/owners/{id}/documents:
  get:
    summary: List owner documents
    security: [JWT]
    parameters:
      - document_type: string
    responses:
      200: List of documents
      
  post:
    summary: Upload document
    security: [JWT]
    requestBody:
      required: true
      content:
        multipart/form-data:
          schema:
            type: object
            properties:
              file: binary
              document_type: string
              expiry_date: string
    responses:
      201: Uploaded document

# Owner Portal APIs
/api/v1/owner-portal/dashboard:
  get:
    summary: Get owner dashboard data
    security: [JWT]
    responses:
      200: Dashboard metrics and data
      
/api/v1/owner-portal/properties:
  get:
    summary: Get owner's properties
    security: [JWT]
    responses:
      200: List of owned properties with details
      
/api/v1/owner-portal/transactions:
  get:
    summary: Get financial transactions
    security: [JWT]
    parameters:
      - start_date: string
      - end_date: string
      - type: string
    responses:
      200: List of transactions
```

## Security Architecture

### JWT Token Structure

```json
{
  "sub": "user_id",
  "email": "user@example.com",
  "tenant_id": "tenant_uuid",
  "owner_id": "owner_uuid",
  "roles": ["owner", "property_manager"],
  "permissions": ["owner:read", "owner:write", "financial:read"],
  "exp": 1234567890,
  "iat": 1234567890
}
```

### Middleware Security Implementation

```go
// internal/modules/owner/api/middleware/auth.go
package middleware

import (
    "context"
    "net/http"
    "github.com/golang-jwt/jwt/v5"
)

type contextKey string

const (
    TenantIDKey contextKey = "tenant_id"
    OwnerIDKey  contextKey = "owner_id"
    UserIDKey   contextKey = "user_id"
)

func JWTAuth(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        token := extractToken(r)
        if token == "" {
            http.Error(w, "Unauthorized", http.StatusUnauthorized)
            return
        }
        
        claims, err := validateToken(token)
        if err != nil {
            http.Error(w, "Invalid token", http.StatusUnauthorized)
            return
        }
        
        // Extract tenant context from JWT
        tenantID := claims["tenant_id"].(string)
        userID := claims["sub"].(string)
        ownerID, _ := claims["owner_id"].(string)
        
        // Add to context
        ctx := context.WithValue(r.Context(), TenantIDKey, tenantID)
        ctx = context.WithValue(ctx, UserIDKey, userID)
        if ownerID != "" {
            ctx = context.WithValue(ctx, OwnerIDKey, ownerID)
        }
        
        next.ServeHTTP(w, r.WithContext(ctx))
    }
}

func TenantIsolation(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        tenantID := r.Context().Value(TenantIDKey)
        if tenantID == nil {
            http.Error(w, "Tenant context missing", http.StatusForbidden)
            return
        }
        
        // All queries will be filtered by tenant_id
        next.ServeHTTP(w, r)
    }
}

func OwnerAuthorization(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        ownerID := r.Context().Value(OwnerIDKey)
        requestedOwnerID := getOwnerIDFromPath(r)
        
        // Owner can only access their own data
        if ownerID != "" && ownerID != requestedOwnerID {
            http.Error(w, "Forbidden", http.StatusForbidden)
            return
        }
        
        next.ServeHTTP(w, r)
    }
}
```

### Row-Level Security

```sql
-- Enable RLS for all owner tables
ALTER TABLE owners ENABLE ROW LEVEL SECURITY;
ALTER TABLE owner_bank_accounts ENABLE ROW LEVEL SECURITY;
ALTER TABLE property_owners ENABLE ROW LEVEL SECURITY;
ALTER TABLE owner_documents ENABLE ROW LEVEL SECURITY;

-- Policy for tenant isolation
CREATE POLICY tenant_isolation ON owners
    FOR ALL
    USING (tenant_id = current_setting('app.tenant_id')::uuid);

-- Policy for owner self-access
CREATE POLICY owner_self_access ON owners
    FOR SELECT
    USING (
        id = current_setting('app.owner_id')::uuid 
        OR current_setting('app.role') IN ('admin', 'property_manager')
    );
```

## Frontend Architecture

### Vue.js Component Structure

```
/frontend/maagi-ui/src/features/owners/
├── views/
│   ├── OwnerListView.vue
│   ├── OwnerDetailView.vue
│   ├── OwnerCreateView.vue
│   ├── OwnerEditView.vue
│   └── OwnerPortalView.vue
├── components/
│   ├── OwnerForm.vue
│   ├── OwnerCard.vue
│   ├── BankAccountManager.vue
│   ├── DocumentUploader.vue
│   ├── FinancialDashboard.vue
│   ├── PropertyPortfolio.vue
│   ├── StatementViewer.vue
│   └── OwnerVerification.vue
├── composables/
│   ├── useOwnerManagement.ts
│   ├── useFinancialData.ts
│   └── useDocumentUpload.ts
└── types/
    └── owner.types.ts
```

### State Management (Pinia)

```typescript
// stores/owner.ts
import { defineStore } from 'pinia'
import { apiClient } from '@/services/apiClient'

export const useOwnerStore = defineStore('owner', {
  state: () => ({
    owners: [] as Owner[],
    currentOwner: null as Owner | null,
    statements: [] as Statement[],
    documents: [] as Document[],
    loading: false,
    error: null as string | null
  }),

  actions: {
    async fetchOwners(filters?: OwnerFilters) {
      this.loading = true
      try {
        // Tenant context is automatically included via JWT
        const response = await apiClient.get('/owners', { params: filters })
        this.owners = response.data.data
      } catch (error) {
        this.error = error.message
      } finally {
        this.loading = false
      }
    },

    async createOwner(data: CreateOwnerRequest) {
      this.loading = true
      try {
        const response = await apiClient.post('/owners', data)
        this.owners.push(response.data.data)
        return response.data.data
      } catch (error) {
        this.error = error.message
        throw error
      } finally {
        this.loading = false
      }
    },

    async generateStatement(ownerId: string, period: StatementPeriod) {
      try {
        const response = await apiClient.post(
          `/owners/${ownerId}/statements`,
          period
        )
        return response.data.data
      } catch (error) {
        this.error = error.message
        throw error
      }
    }
  }
})
```

## Implementation Phases

### Phase 1: Core Owner Management (Week 1-2)
1. **Database Schema**
   - Create migration scripts
   - Implement RLS policies
   - Set up audit triggers

2. **Domain Layer**
   - Owner entity and value objects
   - Business rule validation
   - Repository interfaces

3. **API Layer**
   - CRUD endpoints
   - JWT middleware
   - Tenant isolation

4. **Frontend**
   - Owner list view
   - Create/Edit forms
   - Basic validation

### Phase 2: Financial Management (Week 3-4)
1. **Statement Generation**
   - Bi-monthly scheduling
   - Commission calculation
   - Expense tracking

2. **Payment Processing**
   - Transfer order generation
   - Bank account management
   - Payment tracking

3. **Frontend**
   - Financial dashboard
   - Statement viewer
   - Transaction history

### Phase 3: Document Management (Week 5)
1. **File Storage**
   - Secure upload
   - Access control
   - Version management

2. **Document Types**
   - Identity documents
   - Contracts
   - Financial statements

3. **Frontend**
   - Document uploader
   - Document viewer
   - Access management

### Phase 4: Owner Portal (Week 6)
1. **Portal Dashboard**
   - Real-time metrics
   - Property overview
   - Financial summary

2. **Self-Service Features**
   - Profile management
   - Document access
   - Communication

3. **Mobile Optimization**
   - Responsive design
   - PWA features
   - Offline support

## Testing Strategy

### Unit Tests

```go
// internal/modules/owner/domain/owner_test.go
func TestOwner_Validate(t *testing.T) {
    tests := []struct {
        name    string
        owner   Owner
        wantErr bool
    }{
        {
            name: "valid natural person",
            owner: Owner{
                OwnerType: OwnerTypeNaturalPerson,
                FirstName: "John",
                LastName:  "Doe",
                Email:     "john@example.com",
            },
            wantErr: false,
        },
        {
            name: "invalid - missing email",
            owner: Owner{
                OwnerType: OwnerTypeNaturalPerson,
                FirstName: "John",
                LastName:  "Doe",
            },
            wantErr: true,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := tt.owner.Validate()
            if (err != nil) != tt.wantErr {
                t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
            }
        })
    }
}
```

### Integration Tests

```go
// internal/modules/owner/api/handlers/owner_handler_test.go
func TestOwnerHandler_Create(t *testing.T) {
    // Setup test database
    db := setupTestDB(t)
    defer db.Close()
    
    // Create test JWT with tenant context
    token := createTestJWT(t, map[string]interface{}{
        "tenant_id": "test-tenant-id",
        "user_id":   "test-user-id",
        "roles":     []string{"property_manager"},
    })
    
    // Test owner creation
    req := httptest.NewRequest("POST", "/api/v1/owners", strings.NewReader(`{
        "owner_type": "natural_person",
        "first_name": "John",
        "last_name": "Doe",
        "email": "john@example.com"
    }`))
    req.Header.Set("Authorization", "Bearer "+token)
    req.Header.Set("Content-Type", "application/json")
    
    rr := httptest.NewRecorder()
    handler := http.HandlerFunc(CreateOwnerHandler)
    
    handler.ServeHTTP(rr, req)
    
    assert.Equal(t, http.StatusCreated, rr.Code)
    
    var response map[string]interface{}
    json.Unmarshal(rr.Body.Bytes(), &response)
    assert.Equal(t, "john@example.com", response["data"].(map[string]interface{})["email"])
}
```

### E2E Tests

```typescript
// tests/e2e/owner-management.spec.ts
import { test, expect } from '@playwright/test'

test.describe('Owner Management', () => {
  test.beforeEach(async ({ page }) => {
    // Login with property manager role
    await loginAsPropertyManager(page)
  })

  test('should create new owner with complete profile', async ({ page }) => {
    await page.goto('/owners/create')
    
    // Fill owner form
    await page.selectOption('[data-testid="owner-type"]', 'natural_person')
    await page.fill('[data-testid="first-name"]', 'John')
    await page.fill('[data-testid="last-name"]', 'Doe')
    await page.fill('[data-testid="email"]', 'john@example.com')
    await page.fill('[data-testid="phone"]', '+1234567890')
    
    // Add bank account
    await page.click('[data-testid="add-bank-account"]')
    await page.fill('[data-testid="bank-name"]', 'Test Bank')
    await page.fill('[data-testid="account-number"]', '1234567890')
    
    // Submit form
    await page.click('[data-testid="submit-owner"]')
    
    // Verify creation
    await expect(page).toHaveURL(/\/owners\/[a-f0-9-]+/)
    await expect(page.locator('[data-testid="owner-name"]')).toHaveText('John Doe')
  })

  test('should enforce tenant isolation', async ({ page }) => {
    // Create owner in tenant A
    const ownerA = await createTestOwner(page, 'Tenant A Owner')
    
    // Switch to tenant B
    await switchTenant(page, 'tenant-b')
    
    // Try to access tenant A's owner
    await page.goto(`/owners/${ownerA.id}`)
    
    // Should show 404 or forbidden
    await expect(page.locator('[data-testid="error-message"]')).toBeVisible()
  })

  test('should generate financial statement', async ({ page }) => {
    const owner = await createTestOwner(page)
    await createTestProperties(page, owner.id, 3)
    await recordTestPayments(page, owner.id)
    
    await page.goto(`/owners/${owner.id}/statements`)
    await page.click('[data-testid="generate-statement"]')
    
    // Select period
    await page.fill('[data-testid="period-start"]', '2024-01-01')
    await page.fill('[data-testid="period-end"]', '2024-01-31')
    
    await page.click('[data-testid="confirm-generate"]')
    
    // Verify statement generated
    await expect(page.locator('[data-testid="statement-list"] tr')).toHaveCount(1)
    await expect(page.locator('[data-testid="net-amount"]')).toContainText('$10,000')
  })
})
```

### Security Tests

```go
// internal/modules/owner/api/security_test.go
func TestTenantIsolation(t *testing.T) {
    // Create owners for different tenants
    ownerTenantA := createOwnerForTenant(t, "tenant-a")
    ownerTenantB := createOwnerForTenant(t, "tenant-b")
    
    // Try to access tenant B's owner with tenant A's token
    tokenA := createTokenForTenant(t, "tenant-a")
    
    req := httptest.NewRequest("GET", "/api/v1/owners/"+ownerTenantB.ID, nil)
    req.Header.Set("Authorization", "Bearer "+tokenA)
    
    rr := httptest.NewRecorder()
    handler := http.HandlerFunc(GetOwnerHandler)
    
    handler.ServeHTTP(rr, req)
    
    // Should return 404 (not found due to tenant isolation)
    assert.Equal(t, http.StatusNotFound, rr.Code)
}

func TestSQLInjectionPrevention(t *testing.T) {
    // Attempt SQL injection in search parameter
    maliciousInput := "'; DROP TABLE owners; --"
    
    req := httptest.NewRequest("GET", "/api/v1/owners?search="+url.QueryEscape(maliciousInput), nil)
    req.Header.Set("Authorization", "Bearer "+validToken)
    
    rr := httptest.NewRecorder()
    handler := http.HandlerFunc(ListOwnersHandler)
    
    handler.ServeHTTP(rr, req)
    
    // Should handle safely
    assert.Equal(t, http.StatusOK, rr.Code)
    
    // Verify table still exists
    var exists bool
    db.QueryRow("SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'owners')").Scan(&exists)
    assert.True(t, exists)
}
```

## Performance Considerations

### Database Optimization
- Indexes on frequently queried columns
- Partitioning for large statement tables
- Connection pooling configuration
- Query optimization with EXPLAIN ANALYZE

### Caching Strategy
- Redis for session management
- Owner profile caching (5 minutes)
- Statement caching (1 hour)
- Document metadata caching

### API Rate Limiting
- 100 requests per minute per user
- 1000 requests per hour per tenant
- Burst allowance for batch operations

## Monitoring and Observability

### Metrics
- Owner creation rate
- Statement generation time
- Document upload success rate
- API response times
- Error rates by endpoint

### Logging
- Structured logging with correlation IDs
- Audit trail for all owner modifications
- Security event logging
- Performance metrics logging

### Alerts
- Failed payment processing
- Unusual access patterns
- Document expiry notifications
- System performance degradation

## Compliance and Audit

### Data Privacy
- PII encryption at rest
- Secure data transmission
- GDPR compliance features
- Data retention policies

### Audit Trail
- All CRUD operations logged
- Financial transaction history
- Document access logs
- Login and authentication events

### Regulatory Compliance
- Financial reporting standards
- Tax compliance features
- Document retention requirements
- KYC/AML considerations

## Conclusion

This design provides a comprehensive, secure, and scalable architecture for the Owner module that meets all specification requirements while maintaining high security standards and excellent user experience. The phased implementation approach ensures that critical features are delivered first while maintaining system stability and security throughout the development process.