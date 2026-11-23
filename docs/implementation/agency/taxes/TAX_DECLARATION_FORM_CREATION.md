# Tax Declaration Form Creation Implementation

## Overview

This document describes the implementation that enables the Create Tax Record form to create full tax records with financial data, not just empty PropertyTaxAccount registrations.

## Problem Statement

Previously, the Create Tax Record modal only created a `PropertyTaxAccount` entity, which stores registration information (owner, jurisdiction, tax center, account number). The financial data entered in the form (annual tax, arrears, penalties) was lost because there was no backend endpoint to create `TaxDeclaration` entities.

## Solution

The implementation adds the missing API endpoints and updates the frontend to create both entities:
1. **PropertyTaxAccount** - Registration record linking owner to tax authority
2. **TaxDeclaration** - Annual tax assessment with financial data

## Entity Relationships

```
PropertyTaxAccount (1) ──────> TaxDeclaration (N per year)
         │                            │
         ├── owner_id                 ├── tax_account_id
         ├── jurisdiction_code        ├── tax_year
         ├── tax_center               ├── declared_amount
         └── account_number           ├── previous_arrears
                                      ├── penalties
                                      ├── filing_deadline
                                      └── notes
```

## Backend Changes

### 1. Service Method: GetTaxDeclaration

**File**: `internal/modules/tax/application/services/consolidated_tax_service.go`

```go
// GetTaxDeclaration retrieves a tax declaration by ID
func (s *ConsolidatedTaxService) GetTaxDeclaration(ctx context.Context, id sharedDomain.ID, tenantID sharedDomain.ID) (*TaxDeclarationResponse, error)
```

### 2. Handler Methods

**File**: `internal/modules/tax/presentation/handlers/consolidated_tax_handler.go`

#### CreateTaxDeclaration Handler
- **Endpoint**: `POST /api/v1/tax/declarations`
- **Request Body**: `CreateTaxDeclarationRequest`
  ```json
  {
    "tax_account_id": "uuid",
    "tax_year": 2025,
    "declared_amount": { "amount": 1250000, "currency": "XOF" },
    "previous_arrears": { "amount": 0, "currency": "XOF" },
    "penalties": { "amount": 0, "currency": "XOF" },
    "filing_deadline": "2025-12-31T00:00:00Z",
    "notes": "Optional notes"
  }
  ```
- **Response**: `TaxDeclarationResponse` with generated filing reference and installments

#### GetTaxDeclaration Handler
- **Endpoint**: `GET /api/v1/tax/declarations/:id`
- **Response**: `TaxDeclarationResponse` with calculated totals and installment status

### 3. Route Registration

**File**: `internal/modules/tax/presentation/routes/tax_routes.go`

```go
taxRoutes := api.Group("/tax")
{
    // Dashboard summary with quarterly collection status
    taxRoutes.GET("/dashboard", consolidatedHandler.GetTaxDashboard)

    // List all tax declarations with installment status
    taxRoutes.GET("/declarations", consolidatedHandler.ListTaxDeclarations)

    // Create a new tax declaration (form-based creation)
    taxRoutes.POST("/declarations", consolidatedHandler.CreateTaxDeclaration)

    // Get tax declaration by ID
    taxRoutes.GET("/declarations/:id", consolidatedHandler.GetTaxDeclaration)

    // Record a tax payment
    taxRoutes.POST("/payments", consolidatedHandler.RecordTaxPayment)
}
```

## Frontend Changes

### 1. API Service Methods

**File**: `src/services/propertyTaxApi.ts`

#### New Interface
```typescript
export interface CreateTaxDeclarationRequest {
  taxAccountId: string
  taxYear: number
  declaredAmount: { amount: number; currency: string }
  previousArrears?: { amount: number; currency: string }
  penalties?: { amount: number; currency: string }
  filingDeadline?: string
  notes?: string
}
```

#### New Methods
```typescript
// Create a new tax declaration for a tax account
async createTaxDeclaration(request: CreateTaxDeclarationRequest): Promise<TaxDeclarationWithInstallments>

// Get a single tax declaration by ID
async getTaxDeclaration(id: string): Promise<TaxDeclarationWithInstallments>
```

### 2. Form Submission Flow

**File**: `src/features/property-tax/components/CreateTaxRecordModal.vue`

The `submitForm()` function now performs two sequential operations:

```typescript
async function submitForm() {
  // Step 1: Create the property tax account
  const accountResponse = await createAccount({
    owner_id: form.value.ownerId,
    jurisdiction_code: selectedTaxCenter?.code || 'CI',
    tax_center: selectedTaxCenter?.name || '',
    account_number: form.value.taxAccountReference || undefined,
  })

  // Step 2: Create the tax declaration with financial data
  const taxAccountId = accountResponse?.id
  if (taxAccountId) {
    const declarationRequest: CreateTaxDeclarationRequest = {
      taxAccountId: taxAccountId,
      taxYear: form.value.taxYear,
      declaredAmount: {
        amount: Math.round(form.value.annualTaxAmount), // XOF doesn't use cents
        currency: 'XOF'
      },
      previousArrears: form.value.previousArrears > 0 ? {
        amount: Math.round(form.value.previousArrears),
        currency: 'XOF'
      } : undefined,
      penalties: form.value.penalties > 0 ? {
        amount: Math.round(form.value.penalties),
        currency: 'XOF'
      } : undefined,
      notes: form.value.notes || undefined,
    }

    await propertyTaxApi.createTaxDeclaration(declarationRequest)
  }
}
```

## Data Flow Diagram

```
┌─────────────────────────────────────────────────────────────────┐
│                    Create Tax Record Form                        │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────────┐  │
│  │ Owner +     │  │ Tax Center  │  │ Financial Data          │  │
│  │ Property    │  │ + Year      │  │ - Annual Tax Amount     │  │
│  │             │  │             │  │ - Previous Arrears      │  │
│  │             │  │             │  │ - Penalties             │  │
│  └─────────────┘  └─────────────┘  └─────────────────────────┘  │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                      Submit Form                                 │
└─────────────────────────────────────────────────────────────────┘
                              │
              ┌───────────────┴───────────────┐
              ▼                               ▼
┌─────────────────────────┐     ┌─────────────────────────────────┐
│ POST /tax/accounts      │     │ POST /tax/declarations          │
│                         │     │                                 │
│ Creates:                │     │ Creates:                        │
│ - PropertyTaxAccount    │────▶│ - TaxDeclaration               │
│                         │     │ - 4x TaxInstallments (Q1-Q4)   │
│ Returns: account.id     │     │                                 │
└─────────────────────────┘     └─────────────────────────────────┘
```

## Currency Notes

The XOF (West African CFA franc) does not use decimal subdivisions. The smallest unit is 1 XOF. Therefore, amounts are stored directly without conversion to cents:

```typescript
// Correct for XOF
declaredAmount: { amount: 1250000, currency: 'XOF' }  // 1,250,000 XOF

// Would be incorrect (treating as cents)
declaredAmount: { amount: 125000000, currency: 'XOF' }  // Wrong!
```

## Testing

### Manual Testing Steps

1. Navigate to Property Tax section
2. Click "Create Tax Record"
3. Select an owner (with or without property)
4. Select a tax center
5. Enter tax year, annual amount, arrears, and penalties
6. Submit the form
7. Verify:
   - New PropertyTaxAccount appears in the list
   - Clicking the record shows correct financial data
   - Annual tax, arrears, and penalties are preserved

### API Testing

```bash
# Create a tax declaration
curl -X POST http://localhost:8080/api/v1/tax/declarations \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "tax_account_id": "uuid-of-account",
    "tax_year": 2025,
    "declared_amount": { "amount": 1250000, "currency": "XOF" },
    "previous_arrears": { "amount": 50000, "currency": "XOF" },
    "penalties": { "amount": 5000, "currency": "XOF" }
  }'

# Get a tax declaration
curl http://localhost:8080/api/v1/tax/declarations/{id} \
  -H "Authorization: Bearer $TOKEN"
```

## Files Modified

| File | Type | Changes |
|------|------|---------|
| `internal/modules/tax/application/services/consolidated_tax_service.go` | Backend | Added `GetTaxDeclaration` method; Fixed JSONB type reference |
| `internal/modules/tax/presentation/handlers/consolidated_tax_handler.go` | Backend | Added `CreateTaxDeclaration` and `GetTaxDeclaration` handlers |
| `internal/modules/tax/presentation/routes/tax_routes.go` | Backend | Registered POST and GET routes for declarations |
| `internal/modules/tax/domain/tax_entities.go` | Backend | Replaced local `JSONB` type with `domain.JSONMap` for GORM compatibility |
| `src/services/propertyTaxApi.ts` | Frontend | Added `CreateTaxDeclarationRequest` interface and API methods |
| `src/features/property-tax/components/CreateTaxRecordModal.vue` | Frontend | Updated form submission to create both account and declaration |

## Bug Fixes

### JSONB Serialization Issue (Fixed)

**Problem**: Creating a tax declaration failed with the error:
```
sql: converting argument $18 type: unsupported type domain.JSONB, a map
```

**Root Cause**: The tax module had a local `JSONB` type defined as `map[string]interface{}` without the required `Value()` and `Scan()` methods that GORM needs to serialize/deserialize JSONB data to PostgreSQL.

**Solution**: Replaced all usages of the local `JSONB` type with `domain.JSONMap` from the shared domain package, which has proper GORM serialization support.

**Files Changed**:
- `internal/modules/tax/domain/tax_entities.go`:
  - `TaxPayment.Metadata`: `JSONB` → `domain.JSONMap`
  - `TaxDeclaration.ValidationErrors`: `JSONB` → `domain.JSONMap`
  - `TaxLegalProceeding.Metadata`: `JSONB` → `domain.JSONMap`
  - Removed local `JSONB` type definition
- `internal/modules/tax/application/services/consolidated_tax_service.go`:
  - `domain.JSONB{}` → `sharedDomain.JSONMap{}`

### Missing Required Database Columns (Fixed)

**Problem**: Creating a tax declaration failed with multiple NOT NULL constraint violations:
```
pq: null value in column "declaration_number" of relation "tax_declarations" violates not-null constraint
pq: null value in column "period_start" of relation "tax_declarations" violates not-null constraint
```

**Root Cause**: The database schema has several NOT NULL columns that the Go entity didn't have:
- `declaration_number` - Unique declaration identifier
- `period_start` - Start of the tax period
- `period_end` - End of the tax period
- `filing_date` - Date when the declaration was filed

**Solution**: Added all missing required fields to the entity and populated them appropriately during creation.

**Files Changed**:
- `internal/modules/tax/domain/tax_entities.go`:
  - Added `DeclarationNumber string` field
  - Added `PeriodStart time.Time` field
  - Added `PeriodEnd time.Time` field
  - Added `FilingDate time.Time` field
- `internal/modules/tax/application/services/consolidated_tax_service.go`:
  - Set `DeclarationNumber: filingRef` when creating declarations
  - Set `PeriodStart` to January 1 of tax year
  - Set `PeriodEnd` to December 31 of tax year
  - Set `FilingDate` to current date

### Declarations Not Showing in List View (Fixed)

**Problem**: Tax declarations created with year 2023 didn't appear when filtering by year 2023. The frontend fell back to mock data.

**Root Cause**: Two issues in the frontend:
1. The API returned `installments: null` but the code called `.map()` on it, causing an error
2. The API returned snake_case field names (`tax_account_id`, `declared_amount`) but the frontend expected camelCase (`taxAccountId`, `declaredAmount`)

**Solution**:
1. Added null check: `(d.installments || []).map()`
2. Updated interfaces and transformation to handle both snake_case and camelCase field names

**Files Changed**:
- `src/services/propertyTaxApi.ts`:
  - Updated `TaxDeclarationWithInstallments` interface to support both naming conventions
  - Updated `TaxInstallmentDetail` interface to support both naming conventions
  - Updated `listDeclarations` transformation to handle both snake_case and camelCase

## Related Documentation

- [Tax Import Entity Creation Plan](../../../../.claude/plans/scalable-prancing-raccoon.md)
- [API Guidelines](../../../../CLAUDE-API-GUIDELINES.md)
- [Property Tax Account Types](../../../../src/types/propertyTaxAccount.ts)
