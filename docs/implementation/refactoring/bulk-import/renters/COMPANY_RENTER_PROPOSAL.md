# Proposal: Supporting Company/Legal Entity Renters

**Date**: 2025-12-20
**Status**: Draft - Pending Review
**Author**: Claude Code

---

## Executive Summary

This proposal outlines the changes required to support company and legal entity renters in addition to individual renters. Currently, the renter import and management system assumes all renters are individuals with `first_name` and `last_name` as required fields. This proposal introduces a `renter_type` field to distinguish between individuals and companies, following the existing pattern used by the `Owner` entity.

### Simplified Approach (MVP)

This proposal uses a **minimal field set** for company renters - only **3 new fields**:

| Field | Required | Description |
|-------|----------|-------------|
| `renter_type` | No (defaults to `individual`) | Type discriminator |
| `company_name` | **Yes** (for company types) | Legal or trading name |
| `registration_number` | No | NINEA or company ID (optional) |
| `contact_person_name` | No | Who to ask for when calling |

The existing `phone` and `email` fields serve as the company's primary contact information. No separate contact person phone/email needed.

---

## Current State Analysis

### Renter Domain Entity (`internal/modules/rental/domain/renter.go`)

```go
type Renter struct {
    domain.AggregateRoot
    FirstName   string     `json:"first_name" gorm:"not null"`
    LastName    string     `json:"last_name" gorm:"not null"`
    // ... other fields
}
```

**Issues:**
- `FirstName` and `LastName` are marked as `not null` in GORM
- No `RenterType` field to distinguish individual vs company
- No `CompanyName` field for legal entities
- No representative/contact person fields for companies

### Database Schema (`rental.tenant_profiles` → `rental.renters`)

```sql
CREATE TABLE rental.tenant_profiles (
    first_name VARCHAR(255) NOT NULL,
    last_name VARCHAR(255) NOT NULL,
    -- No company-related fields
);
```

### Import Processor (`renter_import_processor.go`)

Current required fields:
- `first_name` (required)
- `last_name` (required)
- `phone` (required)

**Impact**: Companies cannot be imported as they don't have first/last names.

---

## Proposed Solution

### 1. Renter Types

Following the Owner pattern, introduce a `RenterType` enum:

| Type | Description | Required Fields |
|------|-------------|-----------------|
| `individual` | Natural person renter | `first_name`, `last_name`, `phone` |
| `company` | Registered company | `company_name`, `phone`, `registration_number` |
| `association` | Non-profit/association | `company_name`, `phone` |
| `government` | Government entity | `company_name`, `phone` |

### 2. New Fields for Company Renters

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `renter_type` | string | No (defaults to `individual`) | Type of renter: individual, company, association, government |
| `company_name` | string | **Yes** (for non-individual types) | Legal or trading name of the company |
| `registration_number` | string | No | Company registration/NINEA number (for verification) |
| `contact_person_name` | string | No | Name of person to ask for when calling |

**Note**: The existing `phone` and `email` fields are used as the company's primary contact. No separate contact person phone/email needed.

---

## Impact Analysis

### 1. Database Schema Changes

**New Migration Required**:

```sql
-- Migration: Add company renter support
ALTER TABLE rental.renters
ADD COLUMN IF NOT EXISTS renter_type VARCHAR(20) DEFAULT 'individual' NOT NULL,
ADD COLUMN IF NOT EXISTS company_name VARCHAR(255),
ADD COLUMN IF NOT EXISTS registration_number VARCHAR(100),
ADD COLUMN IF NOT EXISTS contact_person_name VARCHAR(255);

-- Update constraint: first_name/last_name nullable for companies
ALTER TABLE rental.renters
ALTER COLUMN first_name DROP NOT NULL,
ALTER COLUMN last_name DROP NOT NULL;

-- Add check constraint for type-specific requirements
ALTER TABLE rental.renters
ADD CONSTRAINT chk_renter_type_fields CHECK (
    (renter_type = 'individual' AND first_name IS NOT NULL AND last_name IS NOT NULL)
    OR
    (renter_type IN ('company', 'association', 'government') AND company_name IS NOT NULL)
);

-- Add index for company lookups
CREATE INDEX idx_renters_company_name ON rental.renters(company_name) WHERE company_name IS NOT NULL;
CREATE INDEX idx_renters_renter_type ON rental.renters(renter_type);
```

**Existing Data Migration**: All existing renters will default to `renter_type = 'individual'` (no data loss).

### 2. Domain Model Changes

**File**: `internal/modules/rental/domain/renter.go`

```go
// RenterType defines the type of renter
type RenterType string

const (
    RenterTypeIndividual  RenterType = "individual"
    RenterTypeCompany     RenterType = "company"
    RenterTypeAssociation RenterType = "association"
    RenterTypeGovernment  RenterType = "government"
)

type Renter struct {
    domain.AggregateRoot

    // Type discriminator
    RenterType          RenterType `json:"renter_type" gorm:"column:renter_type;not null;default:'individual'"`

    // Individual fields (required for individual, optional for company)
    FirstName           *string    `json:"first_name,omitempty" gorm:"column:first_name"`
    LastName            *string    `json:"last_name,omitempty" gorm:"column:last_name"`

    // Company fields (company_name required for non-individual types)
    CompanyName         *string    `json:"company_name,omitempty" gorm:"column:company_name"`
    RegistrationNumber  *string    `json:"registration_number,omitempty" gorm:"column:registration_number"`
    ContactPersonName   *string    `json:"contact_person_name,omitempty" gorm:"column:contact_person_name"`

    // ... existing fields unchanged
}

// DisplayName returns the appropriate display name based on renter type
func (r *Renter) DisplayName() string {
    if r.RenterType == RenterTypeIndividual {
        return fmt.Sprintf("%s %s", *r.FirstName, *r.LastName)
    }
    return *r.CompanyName
}

// Validate validates the renter based on type
func (r *Renter) Validate() error {
    switch r.RenterType {
    case RenterTypeIndividual:
        if r.FirstName == nil || *r.FirstName == "" {
            return errors.New("first_name is required for individual renters")
        }
        if r.LastName == nil || *r.LastName == "" {
            return errors.New("last_name is required for individual renters")
        }
    case RenterTypeCompany, RenterTypeAssociation, RenterTypeGovernment:
        if r.CompanyName == nil || *r.CompanyName == "" {
            return errors.New("company_name is required for company renters")
        }
    default:
        return errors.New("invalid renter_type")
    }
    return nil
}
```

### 3. Application Service Changes

**File**: `internal/modules/rental/application/services/renter_service.go`

```go
type CreateRenterProfileRequest struct {
    UserID             domain.ID  `json:"user_id" binding:"required"`

    // Type discriminator (defaults to individual)
    RenterType         string     `json:"renter_type" binding:"omitempty,oneof=individual company association government"`

    // Individual fields (required for individual type)
    FirstName          string     `json:"first_name"`
    LastName           string     `json:"last_name"`

    // Company fields (company_name required for non-individual types)
    CompanyName        string     `json:"company_name,omitempty"`
    RegistrationNumber string     `json:"registration_number,omitempty"`
    ContactPersonName  string     `json:"contact_person_name,omitempty"`

    // ... existing fields
}
```

### 4. Import Processor Changes

**File**: `internal/modules/import/infrastructure/processors/renter_import_processor.go`

**New Template Fields**:

```go
{
    Name:        "renter_type",
    DisplayName: "Renter Type",
    Required:    false,  // Defaults to 'individual'
    DataType:    "string",
    Description: "Type of renter: individual (default), company, association, or government",
    Example:     "individual",
    Validation: &importDomain.FieldValidation{
        AllowedValues: []string{"individual", "company", "association", "government"},
    },
},
{
    Name:        "company_name",
    DisplayName: "Company Name",
    Required:    false,  // Conditionally required for company types
    DataType:    "string",
    Description: "Name of the company (required for company/association/government types)",
    Example:     "Senegal Tech Solutions SARL",
},
{
    Name:        "registration_number",
    DisplayName: "Registration Number",
    Required:    false,
    DataType:    "string",
    Description: "Company registration number (NINEA in Senegal)",
    Example:     "SN12345678901234",
},
{
    Name:        "contact_person_name",
    DisplayName: "Contact Person Name",
    Required:    false,
    DataType:    "string",
    Description: "Name of person to ask for when calling the company",
    Example:     "Amadou Diallo",
},
```

**Updated Validation Logic**:

```go
func (p *RenterImportProcessor) ValidateRecord(ctx context.Context, record map[string]string) []importDomain.ValidationError {
    var errors []importDomain.ValidationError

    renterType := strings.TrimSpace(record["renter_type"])
    if renterType == "" {
        renterType = "individual"  // Default
    }

    switch renterType {
    case "individual":
        // Require first_name and last_name
        if firstName := strings.TrimSpace(record["first_name"]); firstName == "" {
            errors = append(errors, importDomain.ValidationError{
                Column:  "first_name",
                Message: "first_name is required for individual renters",
            })
        }
        if lastName := strings.TrimSpace(record["last_name"]); lastName == "" {
            errors = append(errors, importDomain.ValidationError{
                Column:  "last_name",
                Message: "last_name is required for individual renters",
            })
        }

    case "company", "association", "government":
        // Require company_name
        if companyName := strings.TrimSpace(record["company_name"]); companyName == "" {
            errors = append(errors, importDomain.ValidationError{
                Column:  "company_name",
                Message: fmt.Sprintf("company_name is required for %s renters", renterType),
            })
        }

    default:
        errors = append(errors, importDomain.ValidationError{
            Column:  "renter_type",
            Value:   renterType,
            Message: "invalid renter_type (must be: individual, company, association, or government)",
        })
    }

    // Phone is always required
    // ... existing phone validation

    return errors
}
```

### 5. API Contract Changes

**Affected Endpoints**:

| Endpoint | Method | Changes |
|----------|--------|---------|
| `POST /api/v1/renters` | POST | Add new fields to request body |
| `GET /api/v1/renters/:id` | GET | Response includes new fields |
| `PUT /api/v1/renters/:id` | PUT | Add new fields to update request |
| `GET /api/v1/renters` | GET | Add `renter_type` filter parameter |

**New Query Parameters**:
- `renter_type`: Filter by renter type (individual, company, etc.)
- `company_name`: Search by company name (partial match)

### 6. Frontend Changes

**Affected Components**:

| Component | Changes Required |
|-----------|------------------|
| `RenterForm.vue` | Add type selector, conditional fields |
| `RenterList.vue` | Add type column, filters |
| `RenterDetails.vue` | Display appropriate fields based on type |
| `BulkImportWizard.vue` | Update template download and preview |

**UI Behavior**:
- Default to "Individual" type
- When "Company" selected:
  - Hide first_name/last_name fields
  - Show company_name, registration_number, contact_person_name

### 7. gRPC Service Changes

**File**: `proto/rental/v1/renter_service.proto`

```protobuf
enum RenterType {
    RENTER_TYPE_UNSPECIFIED = 0;
    RENTER_TYPE_INDIVIDUAL = 1;
    RENTER_TYPE_COMPANY = 2;
    RENTER_TYPE_ASSOCIATION = 3;
    RENTER_TYPE_GOVERNMENT = 4;
}

message Renter {
    // ... existing fields

    RenterType renter_type = 20;
    optional string company_name = 21;
    optional string registration_number = 22;
    optional string contact_person_name = 23;
}
```

---

## Updated Import Template

### CSV Format for Company Renters

```csv
renter_type,first_name,last_name,company_name,registration_number,phone,email,contact_person_name
individual,Amadou,Diallo,,,+221771234567,amadou@example.com,
company,,,Senegal Tech Solutions SARL,SN12345678901234,+221338001234,info@sentech.sn,Fatou Sow
association,,,Association des Locataires du Plateau,ASC-2024-001,+221776655443,contact@alp.sn,Moussa Ndiaye
```

---

## Risk Assessment

### Low Risk
- Backward compatible: existing renters default to `individual`
- No data migration needed for existing records
- API remains backward compatible (new fields are optional)

### Medium Risk
- Frontend forms need redesign for conditional fields
- Import template changes require documentation update
- Unit tests need updates for new validation logic

### Considerations
- Company renters may have different verification requirements
- Employment info fields may not apply to company renters
- Emergency contact concept differs for companies vs individuals

---

## Implementation Order

1. **Database Migration** - Add new columns with defaults
2. **Domain Model** - Update Renter entity with new fields and validation
3. **Application Services** - Update DTOs and business logic
4. **Repository** - Update queries and filters
5. **REST API** - Update handlers and OpenAPI documentation
6. **gRPC Services** - Update protobuf and implementations
7. **Import Processor** - Add new template fields and validation
8. **Frontend** - Update forms, lists, and import wizard
9. **Tests** - Add test coverage for company renter scenarios
10. **Documentation** - Update API docs and user guides

---

## Alternatives Considered

### Alternative 1: Separate Company Renter Table
**Pros**: Clean separation of concerns
**Cons**: Duplicate code, complex lease relationships, harder to query across types
**Decision**: Rejected - single table with type discriminator is simpler

### Alternative 2: Use Existing Owner Entity for Companies
**Pros**: Reuse existing company support
**Cons**: Semantically incorrect (owner ≠ renter), different business rules
**Decision**: Rejected - keep renter and owner as separate entities

### Alternative 3: Metadata/JSONB for Company Fields
**Pros**: No schema changes needed
**Cons**: No type safety, harder to query, no database constraints
**Decision**: Rejected - proper columns are better for data integrity

---

## Approval Checklist

- [ ] Architecture Review
- [ ] Database Schema Review
- [ ] API Contract Review
- [ ] Frontend Design Review
- [ ] Security Review (company registration numbers are sensitive)
- [ ] Documentation Update Plan

---

## References

- Owner Entity Pattern: `/internal/modules/owner/domain/owner.go`
- Current Renter Entity: `/internal/modules/rental/domain/renter.go`
- Import Processor: `/internal/modules/import/infrastructure/processors/renter_import_processor.go`
- Database Schema: `/internal/infrastructure/database/migrations/20250828120007_rental_tables.sql`
