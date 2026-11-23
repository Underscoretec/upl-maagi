# Property Tax Module - Implementation Plan

**Version**: 1.0
**Date**: 2026-01-16
**Status**: Planning Complete - Ready for Implementation
**Related Proposal**: [GAP_ANALYSIS_OPTION1_VS_CURRENT.md](../../../proposals/agency/taxes/GAP_ANALYSIS_OPTION1_VS_CURRENT.md)
**UI Mockups**: [UI_SKETCHES.md](../../../proposals/agency/taxes/UI_SKETCHES.md)

---

## Table of Contents

1. [Executive Summary](#executive-summary)
2. [Architecture Overview](#architecture-overview)
3. [Implementation Phases](#implementation-phases)
4. [Phase 1: Database Schema](#phase-1-database-schema)
5. [Phase 2: Domain Layer](#phase-2-domain-layer)
6. [Phase 3: Repository Layer](#phase-3-repository-layer)
7. [Phase 4: Application Services](#phase-4-application-services)
8. [Phase 5: HTTP API Layer](#phase-5-http-api-layer)
9. [Phase 6: Import Processor](#phase-6-import-processor)
10. [Phase 7: Frontend Implementation](#phase-7-frontend-implementation)
11. [Testing Strategy](#testing-strategy)
12. [API Reference](#api-reference)

---

## Executive Summary

This document provides a comprehensive implementation plan for the Property Tax module enhancement. The key addition is the **PropertyTaxAccount** entity that stores property-tax-specific identifiers (NCC/Tax ID) per owner per jurisdiction, with proper encryption and multi-jurisdiction support.

### Key Features to Implement

1. **PropertyTaxAccount Entity** - Store property-tax-specific identifiers with encryption
2. **Multi-Jurisdiction Support** - One owner can have accounts in multiple countries (CI, SN, etc.)
3. **Import Processor Enhancement** - Generic `tax_id` field for agency-specific mapping
4. **PropertyCode/OwnerCode Linking** - Human-readable identifiers for import linking
5. **Sensitive Data Handling** - Masked responses with `/full` endpoint for authorized access
6. **Tax Assessment Enhancement** - Link assessments to PropertyTaxAccount

### Technology Stack

**Backend:**
- Go 1.21+ with Gin framework
- PostgreSQL 17 with schema-per-module (`tax` schema)
- Goose for database migrations
- Domain-Driven Design (DDD) architecture
- Existing encryption infrastructure

**Frontend:**
- Vue 3 with Composition API & TypeScript
- Pinia for state management
- Existing sensitive data patterns from owner module

---

## Architecture Overview

### Domain Model

```
┌─────────────────────────────────────────────────────────────────────┐
│                         TAX MODULE                                   │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│  ┌──────────────────────────┐    ┌───────────────────────────────┐  │
│  │   PropertyTaxAccount     │    │    PropertyTaxAssessment      │  │
│  │   ─────────────────────  │    │    ────────────────────────   │  │
│  │   - ID                   │───▶│    - ID                       │  │
│  │   - TenantID             │    │    - PropertyTaxAccountID     │  │
│  │   - OwnerID              │    │    - PropertyID               │  │
│  │   - OwnerCode (P-XXXXX)  │    │    - OwnerCode (denorm)       │  │
│  │   - AccountNumberEncrypted│    │    - PropertyCode (denorm)    │  │
│  │   - TaxCenter            │    │    - TaxYear                  │  │
│  │   - AccountingPost       │    │    - AnnualTaxAmount          │  │
│  │   - JurisdictionCode     │    │    - TotalPaid                │  │
│  │   - Status               │    │    - ...                      │  │
│  └──────────────────────────┘    └───────────────────────────────┘  │
│              │                                │                      │
│              │ 1:N                            │                      │
│              ▼                                ▼                      │
│  ┌──────────────────────────┐    ┌───────────────────────────────┐  │
│  │      owner.Owner         │    │    property.Property          │  │
│  │      (External)          │    │    (External)                 │  │
│  └──────────────────────────┘    └───────────────────────────────┘  │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

### API Endpoints (Following `/docs/api/API_GUIDELINES.md`)

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/api/v1/tax/accounts` | List all property tax accounts (paginated) |
| `GET` | `/api/v1/tax/accounts/:id` | Get single account (masked) |
| `GET` | `/api/v1/tax/accounts/:id/full` | Get with full unmasked data (audited) |
| `POST` | `/api/v1/tax/accounts` | Create new property tax account |
| `PATCH` | `/api/v1/tax/accounts/:id` | Update property tax account |
| `GET` | `/api/v1/tax/accounts/owner/:owner_id` | List tax accounts by owner |
| `POST` | `/api/v1/tax/accounts/lookup` | Get or create by owner_code + jurisdiction |

---

## Implementation Phases

### Phase Overview

| Phase | Description | Estimated Effort | Dependencies |
|-------|-------------|-----------------|--------------|
| 1 | Database Schema (Goose Migration) | 2 hours | None |
| 2 | Domain Layer | 3 hours | Phase 1 |
| 3 | Repository Layer | 3 hours | Phase 2 |
| 4 | Application Services | 4 hours | Phase 3 |
| 5 | HTTP API Layer | 4 hours | Phase 4 |
| 6 | Import Processor Enhancement | 3 hours | Phase 4 |
| 7 | Frontend Implementation | 6 hours | Phase 5 |

**Total Estimated Effort: ~25 hours**

---

## Phase 1: Database Schema

### Migration File

**File**: `internal/infrastructure/database/migrations/YYYYMMDDHHMMSS_add_property_tax_accounts.sql`

```sql
-- +goose Up
-- Migration: Add property tax accounts for multi-jurisdiction support
-- Purpose: Store property-tax-specific identifiers (NCC/Tax ID) per owner per jurisdiction
-- Date: 2026-01-16

-- Create property_tax_accounts table
CREATE TABLE IF NOT EXISTS tax.property_tax_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.tenants(id),
    owner_id UUID NOT NULL REFERENCES owner.owners(id),
    owner_code VARCHAR(20),  -- Denormalized for display (P-XXXXX)

    -- Tax account number with encryption
    account_number_encrypted BYTEA,

    -- Tax authority details
    tax_center VARCHAR(100),
    accounting_post VARCHAR(100),
    jurisdiction_code VARCHAR(10) DEFAULT 'CI',

    -- Status
    status VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active', 'suspended', 'closed')),
    registration_date DATE,

    -- Audit
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID,
    updated_by UUID,

    -- One account per owner per jurisdiction per tenant
    UNIQUE(tenant_id, owner_id, jurisdiction_code)
);

-- Indexes for performance
CREATE INDEX idx_property_tax_accounts_tenant ON tax.property_tax_accounts(tenant_id);
CREATE INDEX idx_property_tax_accounts_owner ON tax.property_tax_accounts(owner_id);
CREATE INDEX idx_property_tax_accounts_owner_code ON tax.property_tax_accounts(owner_code);
CREATE INDEX idx_property_tax_accounts_jurisdiction ON tax.property_tax_accounts(jurisdiction_code);

-- Update property_assessments table to link to tax account
ALTER TABLE tax.property_assessments
ADD COLUMN IF NOT EXISTS property_tax_account_id UUID REFERENCES tax.property_tax_accounts(id),
ADD COLUMN IF NOT EXISTS owner_code VARCHAR(20),
ADD COLUMN IF NOT EXISTS property_code VARCHAR(20);

CREATE INDEX idx_property_assessments_tax_account ON tax.property_assessments(property_tax_account_id);
CREATE INDEX idx_property_assessments_owner_code ON tax.property_assessments(owner_code);
CREATE INDEX idx_property_assessments_property_code ON tax.property_assessments(property_code);

-- Add comments
COMMENT ON TABLE tax.property_tax_accounts IS 'Property tax accounts per owner per jurisdiction with encrypted tax ID';
COMMENT ON COLUMN tax.property_tax_accounts.owner_code IS 'Denormalized owner code (P-XXXXX) for display and import linking';
COMMENT ON COLUMN tax.property_tax_accounts.account_number_encrypted IS 'Encrypted property tax account number (NCC, TIN, etc.)';
COMMENT ON COLUMN tax.property_tax_accounts.jurisdiction_code IS 'Country/jurisdiction code (CI=Côte d''Ivoire, SN=Senegal, etc.)';

-- +goose Down
DROP INDEX IF EXISTS tax.idx_property_assessments_property_code;
DROP INDEX IF EXISTS tax.idx_property_assessments_owner_code;
DROP INDEX IF EXISTS tax.idx_property_assessments_tax_account;

ALTER TABLE tax.property_assessments
DROP COLUMN IF EXISTS property_code,
DROP COLUMN IF EXISTS owner_code,
DROP COLUMN IF EXISTS property_tax_account_id;

DROP INDEX IF EXISTS tax.idx_property_tax_accounts_jurisdiction;
DROP INDEX IF EXISTS tax.idx_property_tax_accounts_owner_code;
DROP INDEX IF EXISTS tax.idx_property_tax_accounts_owner;
DROP INDEX IF EXISTS tax.idx_property_tax_accounts_tenant;

DROP TABLE IF EXISTS tax.property_tax_accounts;
```

### Verification Steps

1. Run `make build` to verify migration embeds correctly
2. Start the application to auto-run migration
3. Verify table exists with correct schema

---

## Phase 2: Domain Layer

### Files to Create/Modify

**New File**: `internal/modules/tax/domain/property_tax_account.go`

```go
package domain

import (
    "time"
    "maagi/internal/shared/domain"
)

// PropertyTaxAccount represents an owner's registration with a property tax authority
// One owner can have multiple accounts (different jurisdictions)
type PropertyTaxAccount struct {
    ID                     domain.ID  `json:"id" gorm:"type:uuid;primary_key"`
    TenantID               domain.ID  `json:"tenant_id" gorm:"type:uuid;not null"`
    OwnerID                domain.ID  `json:"owner_id" gorm:"type:uuid;not null"`
    OwnerCode              string     `json:"owner_code" gorm:"size:20"`

    // Encrypted account number (not exposed in JSON)
    AccountNumber          string     `json:"-" gorm:"-"`
    AccountNumberEncrypted []byte     `json:"-" gorm:"column:account_number_encrypted"`

    // Tax authority details
    TaxCenter              string     `json:"tax_center" gorm:"size:100"`
    AccountingPost         string     `json:"accounting_post" gorm:"size:100"`
    JurisdictionCode       string     `json:"jurisdiction_code" gorm:"size:10;default:'CI'"`

    // Status
    Status                 string     `json:"status" gorm:"size:20;default:'active'"`
    RegistrationDate       *time.Time `json:"registration_date"`

    // Audit
    CreatedAt              time.Time  `json:"created_at"`
    UpdatedAt              time.Time  `json:"updated_at"`
    CreatedBy              *domain.ID `json:"created_by"`
    UpdatedBy              *domain.ID `json:"updated_by"`
}

// TableName specifies the table name for GORM
func (PropertyTaxAccount) TableName() string {
    return "tax.property_tax_accounts"
}

// Validate performs domain validation
func (p *PropertyTaxAccount) Validate() error {
    if p.TenantID.IsEmpty() {
        return domain.NewDomainError("VALIDATION_ERROR", "tenant_id is required")
    }
    if p.OwnerID.IsEmpty() {
        return domain.NewDomainError("VALIDATION_ERROR", "owner_id is required")
    }
    if p.JurisdictionCode == "" {
        p.JurisdictionCode = "CI" // Default to Côte d'Ivoire
    }
    if p.Status == "" {
        p.Status = "active"
    }
    // Validate status
    validStatuses := map[string]bool{"active": true, "suspended": true, "closed": true}
    if !validStatuses[p.Status] {
        return domain.NewDomainError("VALIDATION_ERROR", "invalid status")
    }
    return nil
}

// HasAccountNumber returns true if an account number is set
func (p *PropertyTaxAccount) HasAccountNumber() bool {
    return len(p.AccountNumberEncrypted) > 0 || p.AccountNumber != ""
}

// GetAccountNumberLast4 returns the last 4 characters of the account number (for display)
func (p *PropertyTaxAccount) GetAccountNumberLast4() string {
    if p.AccountNumber == "" {
        return ""
    }
    if len(p.AccountNumber) <= 4 {
        return p.AccountNumber
    }
    return p.AccountNumber[len(p.AccountNumber)-4:]
}
```

### Domain Events

**Add to**: `internal/modules/tax/domain/events.go`

```go
// PropertyTaxAccountCreated event
type PropertyTaxAccountCreated struct {
    domain.BaseEvent
    AccountID        domain.ID `json:"account_id"`
    TenantID         domain.ID `json:"tenant_id"`
    OwnerID          domain.ID `json:"owner_id"`
    OwnerCode        string    `json:"owner_code"`
    JurisdictionCode string    `json:"jurisdiction_code"`
}

// PropertyTaxAccountUpdated event
type PropertyTaxAccountUpdated struct {
    domain.BaseEvent
    AccountID domain.ID `json:"account_id"`
    TenantID  domain.ID `json:"tenant_id"`
    OwnerID   domain.ID `json:"owner_id"`
    Fields    []string  `json:"fields"` // Which fields were updated
}
```

---

## Phase 3: Repository Layer

### Repository Interface

**Add to**: `internal/modules/tax/domain/repository.go` or create new file

```go
// PropertyTaxAccountRepository defines the interface for property tax account persistence
type PropertyTaxAccountRepository interface {
    Create(ctx context.Context, account *PropertyTaxAccount) error
    GetByID(ctx context.Context, tenantID, id domain.ID) (*PropertyTaxAccount, error)
    GetByOwnerAndJurisdiction(ctx context.Context, tenantID, ownerID domain.ID, jurisdiction string) (*PropertyTaxAccount, error)
    GetByOwnerCode(ctx context.Context, tenantID domain.ID, ownerCode, jurisdiction string) (*PropertyTaxAccount, error)
    ListByOwner(ctx context.Context, tenantID, ownerID domain.ID) ([]*PropertyTaxAccount, error)
    ListByTenant(ctx context.Context, tenantID domain.ID, filters ListFilters) ([]*PropertyTaxAccount, int64, error)
    Update(ctx context.Context, account *PropertyTaxAccount) error
    Delete(ctx context.Context, tenantID, id domain.ID) error
}
```

### Repository Implementation

**New File**: `internal/modules/tax/infrastructure/repositories/property_tax_account_repository.go`

- Implement all interface methods with tenant isolation
- Use GORM for database access
- Include encryption/decryption hooks for account number

---

## Phase 4: Application Services

### Service Interface

**New File**: `internal/modules/tax/application/services/property_tax_account_service.go`

```go
type PropertyTaxAccountService struct {
    repo         domain.PropertyTaxAccountRepository
    ownerService *ownerServices.OwnerService
    encryptor    domain.Encryptor
    logger       domain.Logger
}

// Methods:
// - CreateAccount(ctx, tenantID, userID, req CreateAccountRequest) (*PropertyTaxAccount, error)
// - GetAccount(ctx, tenantID, id) (*PropertyTaxAccount, error)
// - GetAccountFull(ctx, tenantID, id, userID) (*PropertyTaxAccount, string, error) // Returns audit event ID
// - GetOrCreateByOwnerCode(ctx, tenantID, ownerCode, jurisdiction) (*PropertyTaxAccount, error)
// - ListByOwner(ctx, tenantID, ownerID) ([]*PropertyTaxAccount, error)
// - ListByTenant(ctx, tenantID, filters) ([]*PropertyTaxAccount, int64, error)
// - UpdateAccount(ctx, tenantID, userID, id, req UpdateAccountRequest) (*PropertyTaxAccount, error)
// - SetAccountNumber(ctx, accountID, plaintext) error  // Encrypts and stores
```

### DTOs

**New File**: `internal/modules/tax/application/services/property_tax_account_dto.go`

```go
// CreatePropertyTaxAccountRequest for creating new accounts
type CreatePropertyTaxAccountRequest struct {
    OwnerID          domain.ID `json:"owner_id" binding:"required"`
    AccountNumber    string    `json:"account_number,omitempty"`
    TaxCenter        string    `json:"tax_center,omitempty"`
    AccountingPost   string    `json:"accounting_post,omitempty"`
    JurisdictionCode string    `json:"jurisdiction_code" binding:"required"`
    RegistrationDate *string   `json:"registration_date,omitempty"`
}

// PropertyTaxAccountMaskedResponse for standard responses
type PropertyTaxAccountMaskedResponse struct {
    ID                 domain.ID  `json:"id"`
    TenantID           domain.ID  `json:"tenant_id"`
    OwnerID            domain.ID  `json:"owner_id"`
    OwnerCode          string     `json:"owner_code"`
    AccountNumberLast4 string     `json:"account_number_last4"`
    HasAccountNumber   bool       `json:"has_account_number"`
    TaxCenter          string     `json:"tax_center"`
    AccountingPost     string     `json:"accounting_post"`
    JurisdictionCode   string     `json:"jurisdiction_code"`
    Status             string     `json:"status"`
    RegistrationDate   *time.Time `json:"registration_date"`
    CreatedAt          time.Time  `json:"created_at"`
    UpdatedAt          time.Time  `json:"updated_at"`
}

// PropertyTaxAccountFullResponse for /full endpoint
type PropertyTaxAccountFullResponse struct {
    PropertyTaxAccountMaskedResponse
    AccountNumber string `json:"account_number"`
    AuditEventID  string `json:"audit_event_id"`
}
```

---

## Phase 5: HTTP API Layer

### Handler

**New File**: `internal/modules/tax/presentation/handlers/property_tax_account_handler.go`

Following the handler template from `/docs/api/API_GUIDELINES.md`:

```go
package handlers

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "maagi/internal/modules/tax/application/services"
    "maagi/internal/shared/domain"
    "maagi/internal/shared/presentation"
)

type PropertyTaxAccountHandler struct {
    service *services.PropertyTaxAccountService
}

func NewPropertyTaxAccountHandler(service *services.PropertyTaxAccountService) *PropertyTaxAccountHandler {
    return &PropertyTaxAccountHandler{service: service}
}

// ListAccounts lists all property tax accounts for the tenant
// @Summary List property tax accounts
// @Tags tax
// @Produce json
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} presentation.SuccessResponse{data=ListAccountsResponse}
// @Router /api/v1/tax/accounts [get]
func (h *PropertyTaxAccountHandler) ListAccounts(c *gin.Context) {
    // 1. Extract tenant context
    tenantID, err := extractTenantID(c)
    if err != nil {
        presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
        return
    }

    // 2. Parse filters
    filters := parseListFilters(c)

    // 3. Call service
    accounts, total, err := h.service.ListByTenant(c.Request.Context(), tenantID, filters)
    if err != nil {
        presentation.SendErrorResponse(c, http.StatusInternalServerError,
            "Failed to list property tax accounts", err)
        return
    }

    // 4. Return paginated response
    presentation.SendSuccessResponse(c, http.StatusOK,
        "Property tax accounts retrieved successfully", gin.H{
            "property_tax_accounts": accounts,
            "total":                 total,
            "page":                  filters.Page,
            "limit":                 filters.Limit,
            "total_pages":           (total + int64(filters.Limit) - 1) / int64(filters.Limit),
            "has_next":              int64(filters.Page*filters.Limit) < total,
            "has_previous":          filters.Page > 1,
        })
}

// GetAccount retrieves a property tax account with masked data
// @Summary Get property tax account (masked)
// @Tags tax
// @Produce json
// @Param id path string true "Account ID"
// @Success 200 {object} presentation.SuccessResponse{data=PropertyTaxAccountMaskedResponse}
// @Router /api/v1/tax/accounts/{id} [get]
func (h *PropertyTaxAccountHandler) GetAccount(c *gin.Context) {
    // Implementation following API guidelines...
}

// GetAccountFull retrieves account with full unmasked data (audited)
// @Summary Get property tax account with full data
// @Tags tax
// @Produce json
// @Param id path string true "Account ID"
// @Success 200 {object} presentation.SuccessResponse{data=PropertyTaxAccountFullResponse}
// @Router /api/v1/tax/accounts/{id}/full [get]
func (h *PropertyTaxAccountHandler) GetAccountFull(c *gin.Context) {
    // Implementation with audit logging...
}

// ... Additional handler methods
```

### Routes

**Update**: `internal/modules/tax/presentation/routes/tax_routes.go`

```go
// Add to SetupConsolidatedTaxRoutes function:

// Property Tax Account Management Routes
taxAccounts := api.Group("/tax/accounts")
{
    taxAccounts.GET("", accountHandler.ListAccounts)
    taxAccounts.GET("/:id", accountHandler.GetAccount)
    taxAccounts.GET("/:id/full", accountHandler.GetAccountFull)
    taxAccounts.POST("", accountHandler.CreateAccount)
    taxAccounts.PATCH("/:id", accountHandler.UpdateAccount)
    taxAccounts.GET("/owner/:owner_id", accountHandler.ListByOwner)
    taxAccounts.POST("/lookup", accountHandler.LookupOrCreate)
}
```

---

## Phase 6: Import Processor Enhancement

### Template Field Update

**Modify**: Import processor template to include `tax_id` field

```go
Fields: []importDomain.TemplateField{
    {Name: "owner_code", Required: true, DataType: "string",
     Description: "Owner code (P-XXXXX) - human-readable identifier"},
    {Name: "property_ref", Required: true, DataType: "string",
     Description: "Property identifier (code PROP-XXXXX or name)"},
    {Name: "annual_tax", Required: true, DataType: "money",
     Description: "Annual tax amount"},
    {Name: "tax_id", Required: false, DataType: "string",
     Description: "Property tax account number (NCC, TIN, etc.) - encrypted"},
    {Name: "tax_center", Required: false, DataType: "string",
     Description: "Tax center / Centre d'imposition"},
    {Name: "accounting_post", Required: false, DataType: "string",
     Description: "Accounting post / Poste Comptable"},
    {Name: "jurisdiction", Required: false, DataType: "string",
     Description: "Jurisdiction code (CI, SN, etc.) - defaults to CI"},
    // ... monthly fields
}
```

---

## Phase 7: Frontend Implementation

### Components to Create

1. **PropertyTaxAccountList.vue** - List view with masked data
2. **PropertyTaxAccountDetail.vue** - Detail view with "View Full" button
3. **PropertyTaxAccountForm.vue** - Create/edit modal
4. **PropertyTaxAccountSection.vue** - Section for Owner profile

### Composable

**New File**: `frontend/maagi-ui/src/composables/usePropertyTaxAccount.ts`

```typescript
export function usePropertyTaxAccount() {
  const BASE_URL = '/api/v1/tax/accounts'

  async function getTaxAccount(accountId: string): Promise<PropertyTaxAccountMasked> {
    const response = await api.get(`${BASE_URL}/${accountId}`)
    return response.data
  }

  async function getTaxAccountFull(accountId: string): Promise<PropertyTaxAccountFull> {
    const response = await api.get(`${BASE_URL}/${accountId}/full`)
    return response.data
  }

  // ... other methods
}
```

---

## Testing Strategy

### Unit Tests

| Component | Test File | Coverage Target |
|-----------|-----------|-----------------|
| Domain Model | `property_tax_account_test.go` | 90% |
| Repository | `property_tax_account_repository_test.go` | 85% |
| Service | `property_tax_account_service_test.go` | 90% |
| Handler | `property_tax_account_handler_test.go` | 85% |

### Integration Tests

- Test tenant isolation
- Test encryption/decryption of account numbers
- Test audit logging for `/full` endpoint
- Test import processor with `tax_id` field

### E2E Tests

- Create tax account via API
- View masked vs full data
- Import with tax_id mapping

---

## API Reference

### Response Examples

**GET /api/v1/tax/accounts/:id** (masked):
```json
{
  "success": true,
  "message": "Property tax account retrieved successfully",
  "data": {
    "id": "uuid",
    "owner_id": "uuid",
    "owner_code": "P-A3B5C",
    "account_number_last4": "6789",
    "has_account_number": true,
    "tax_center": "Centre des Impôts de Cocody",
    "accounting_post": "Poste Comptable Nord",
    "jurisdiction_code": "CI",
    "status": "active"
  }
}
```

**GET /api/v1/tax/accounts/:id/full** (unmasked, audited):
```json
{
  "success": true,
  "message": "Property tax account retrieved with full data (access logged)",
  "data": {
    "id": "uuid",
    "owner_id": "uuid",
    "owner_code": "P-A3B5C",
    "account_number": "NCC-2025-00456789",
    "tax_center": "Centre des Impôts de Cocody",
    "jurisdiction_code": "CI",
    "status": "active",
    "audit_event_id": "uuid"
  }
}
```

---

## Files Summary

| Phase | File | Type |
|-------|------|------|
| 1 | `migrations/YYYYMMDDHHMMSS_add_property_tax_accounts.sql` | Migration |
| 2 | `tax/domain/property_tax_account.go` | Domain |
| 2 | `tax/domain/events.go` | Domain (update) |
| 3 | `tax/domain/repository.go` | Interface (update) |
| 3 | `tax/infrastructure/repositories/property_tax_account_repository.go` | Repository |
| 4 | `tax/application/services/property_tax_account_service.go` | Service |
| 4 | `tax/application/services/property_tax_account_dto.go` | DTOs |
| 5 | `tax/presentation/handlers/property_tax_account_handler.go` | Handler |
| 5 | `tax/presentation/routes/tax_routes.go` | Routes (update) |
| 6 | Import processor updates | Import |
| 7 | Frontend components | Vue |

---

## Success Criteria

1. `make build` succeeds
2. `make test` passes with >85% coverage
3. Migration runs successfully
4. API endpoints work per specification
5. Sensitive data properly masked/encrypted
6. Audit logging works for `/full` endpoint
7. Import processor handles `tax_id` field
8. Frontend displays masked/full data correctly
