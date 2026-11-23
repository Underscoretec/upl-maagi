# Renter Bulk Import Implementation Plan

**Date**: 2024-12-20
**Status**: In Progress
**Author**: Claude Code

## Overview

Implement bulk import support for Renters, enabling agencies to migrate renter data from external systems. This follows the established patterns from Owner, Property, and Prospect import processors.

## Key Requirements

1. **Support both `renter_id` and alternative identifiers** - Some renters may not have email addresses
2. **Follow existing processor patterns** - Consistent with OwnerImportProcessor, PropertyImportProcessor
3. **Integrate with RenterProfileService** - Use existing service layer for renter creation
4. **Support lease import lookup** - Update lease processor to look up renters by email

## Architecture

### Component Diagram

```
┌─────────────────────────────────────────────────────────────────┐
│                      Frontend (Vue.js)                         │
├─────────────────────────────────────────────────────────────────┤
│  BulkImportWizard.vue                                          │
│  ├── importTypes[] - Add "renters" option                      │
│  └── Import type translations (EN/FR)                          │
└──────────────────────────┬──────────────────────────────────────┘
                           │
                           ▼
┌─────────────────────────────────────────────────────────────────┐
│                      Backend (Go)                               │
├─────────────────────────────────────────────────────────────────┤
│  Import Module                                                  │
│  ├── domain/value_objects.go - EntityTypeRenter (exists)        │
│  ├── processors/renter_import_processor.go (NEW)                │
│  └── services/import_registry.go - Register processor           │
├─────────────────────────────────────────────────────────────────┤
│  Rental Module                                                  │
│  ├── domain/renter.go - Renter entity                          │
│  ├── services/renter_service.go - CreateRenterProfile          │
│  └── repositories/renter_repository.go - GetByEmail, GetByPhone│
└─────────────────────────────────────────────────────────────────┘
```

## CSV Template Fields

### Required Fields

| Field | Type | Description | Example |
|-------|------|-------------|---------|
| `first_name` | string | Renter's first name | `Amadou` |
| `last_name` | string | Renter's last name | `Diallo` |
| `phone` | string | Primary phone (used as identifier if no email) | `+221771234567` |

### Optional Fields

| Field | Type | Default | Description | Example |
|-------|------|---------|-------------|---------|
| `email` | email | - | Email address (optional for renters without email) | `amadou@example.com` |
| `secondary_phone` | string | - | Alternative phone number | `+221338001234` |
| `date_of_birth` | date | - | Date of birth (YYYY-MM-DD) | `1985-03-15` |
| `id_type` | string | - | Government ID type | `passport`, `national_id`, `driver_license` |
| `id_number` | string | - | Government ID number (encrypted) | `SN123456789` |
| `employer_name` | string | - | Current employer name | `Sonatel` |
| `job_title` | string | - | Job title | `Software Engineer` |
| `monthly_income` | integer | - | Monthly income in minor units | `500000` (5000.00 XOF) |
| `income_currency` | string | `XOF` | Currency for income | `XOF`, `EUR` |
| `emergency_contact_name` | string | - | Emergency contact name | `Fatou Diallo` |
| `emergency_contact_phone` | string | - | Emergency contact phone | `+221771234568` |
| `emergency_contact_relationship` | string | - | Relationship | `spouse`, `parent`, `sibling` |

### Sample CSV

```csv
first_name,last_name,phone,email,secondary_phone,date_of_birth,id_type,id_number,employer_name,job_title,monthly_income,income_currency
Amadou,Diallo,+221771234567,amadou@example.com,,1985-03-15,national_id,SN123456789,Sonatel,Software Engineer,500000,XOF
Fatou,Sow,+221778765432,,,1990-07-22,passport,AB1234567,Self-employed,Tailor,200000,XOF
Moussa,Ndiaye,+221776543210,moussa.ndiaye@mail.sn,+221338009900,1978-11-01,driver_license,DL98765,Bank of Africa,Manager,800000,XOF
```

## Implementation Tasks

### Phase 1: Backend - Import Processor

#### Task 1.1: Create RenterImportProcessor
**File**: `internal/modules/import/infrastructure/processors/renter_import_processor.go`

```go
type RenterImportProcessor struct {
    renterService *rentalServices.RenterProfileService
    userService   *userServices.UserService  // For creating stub user accounts
}
```

**Key Methods**:
- `GetEntityType()` - Returns `EntityTypeRenter`
- `GetTemplate()` - Returns CSV template definition
- `ValidateRecord()` - Validates each CSV row
- `ProcessRecord()` - Creates renter via service
- `SupportsOperation()` - Returns true for Create, Validate

**Validation Rules**:
- `first_name` - Required, non-empty
- `last_name` - Required, non-empty
- `phone` - Required, valid format (Senegalese numbers)
- `email` - Optional but must be valid format if provided
- `date_of_birth` - Optional, valid date format
- `monthly_income` - Optional, must be positive if provided

#### Task 1.2: Register Processor
**File**: Where processors are bootstrapped (app initialization)

```go
renterProcessor := processors.NewRenterImportProcessor(renterService, userService)
registry.Register(renterProcessor)
```

### Phase 2: Frontend - Wizard Updates

#### Task 2.1: Update Import Types
**File**: `frontend/maagi-ui/src/types/import.ts`

```typescript
export type ImportType = 'owners' | 'properties' | 'prospects' | 'leases' | 'renters'
export const IMPORT_TYPES: ImportType[] = ['owners', 'properties', 'renters', 'prospects', 'leases']
```

#### Task 2.2: Update Wizard Component
**File**: `frontend/maagi-ui/src/features/import/components/BulkImportWizard.vue`

Add renters to `importTypes` array with appropriate icon and description.

#### Task 2.3: Update Translations
**Files**:
- `frontend/maagi-ui/src/locales/enhanced/en/import.json`
- `frontend/maagi-ui/src/locales/enhanced/fr/import.json`

Add translations for:
- `import.types.renters.label`
- `import.types.renters.description`

### Phase 3: Lease Import Enhancement

#### Task 3.1: Update Lease Processor for Email Lookup
**File**: `internal/modules/import/infrastructure/processors/lease_import_processor.go`

Add support for `renter_email` as an alternative to `renter_id`:

```go
// Look up renter by email if renter_id not provided
if renterID == "" && renterEmail != "" {
    renter, err := renterService.GetByEmail(ctx, renterEmail, tenantID)
    if err == nil && renter != nil {
        renterID = renter.ID.String()
    }
}
```

### Phase 4: Testing

#### Task 4.1: Unit Tests
**File**: `internal/modules/import/infrastructure/processors/renter_import_processor_test.go`

Test cases:
- Template generation
- Validation (valid records, missing required fields, invalid formats)
- Record processing (success, duplicate handling, skip duplicates mode)
- Supported operations

#### Task 4.2: Integration Tests
**File**: `internal/modules/import/test/integration/renter_import_integration_test.go`

Test cases:
- Full import workflow with renter service
- Duplicate email/phone handling
- Validation-only mode

## Dependencies

### Backend Dependencies
- `rental/application/services/RenterProfileService` - For creating renters
- `rental/domain/RenterProfileRepository` - For duplicate checking
- `user/application/services/UserService` - For creating stub user accounts (renters need a user_id)

### Frontend Dependencies
- No new dependencies required

## Risk Mitigation

### Risk 1: User ID Requirement
**Issue**: Renters require a `user_id` but imported renters don't have user accounts.

**Mitigation**:
- Option A: Create stub user accounts during import
- Option B: Make `user_id` optional and generate placeholder
- **Recommended**: Option A - Create minimal user accounts that can be claimed later

### Risk 2: Phone Number Validation
**Issue**: Senegalese phone numbers may have various formats.

**Mitigation**:
- Accept multiple formats (+221, 221, leading 7)
- Normalize to standard format during import
- Use existing `isValidPhone` function with relaxed rules

### Risk 3: Duplicate Detection
**Issue**: Renters may be duplicated across imports.

**Mitigation**:
- Check by email (if provided)
- Check by phone (always available)
- Support `skipDuplicates` option

## Success Criteria

1. [ ] Renters can be imported via CSV file
2. [ ] Phone number serves as primary identifier (email optional)
3. [ ] Proper validation errors for missing/invalid data
4. [ ] Duplicate detection by email and phone
5. [ ] Frontend wizard shows "Renters" option
6. [ ] Lease import can look up renters by email
7. [ ] Unit tests pass with >80% coverage
8. [ ] Integration tests pass

## Estimated Effort

| Phase | Tasks | Estimate |
|-------|-------|----------|
| Phase 1 | Backend Processor | 2-3 hours |
| Phase 2 | Frontend Updates | 1 hour |
| Phase 3 | Lease Enhancement | 1 hour |
| Phase 4 | Testing | 2 hours |
| **Total** | | **6-7 hours** |
