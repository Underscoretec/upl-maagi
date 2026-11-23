# Owner Code Implementation Plan

## Overview

Implement a human-readable `owner_code` field for the Owner entity, following the established PropertyCode pattern. This allows users to reference owners in imports using memorable codes instead of UUIDs.

## Design Decisions

| Aspect | Decision | Rationale |
|--------|----------|-----------|
| **Format** | `P-XXXXX` (7 chars) | Language-neutral, "P" for Proprietor/Propriétaire |
| **Generation** | Auto-generated on creation | Consistent with PropertyCode behavior |
| **Manual Input** | Allowed during import | Agencies can use their existing codes |
| **Uniqueness** | Per tenant | Multi-tenant isolation |
| **Case** | Uppercase | Consistent with PropertyCode, avoids confusion |

## Code Format Specification

```
Format: P-XXXXX
        ├── Prefix: "P-" (fixed, 2 chars) - Language-neutral
        │   (P = Proprietor/Propriétaire/Propietario)
        └── Suffix: 5 alphanumeric chars (A-Z, 2-9, excluding 0,1,I,L,O)

Examples: P-A3B5C, P-XY789, P-2KMNP
```

**Alternative formats considered**:
- `#12345` - Symbol-based, but # has special meaning in URLs/systems
- `XXXXX-YY` - Pure alphanumeric, but no distinguishing prefix
- `OWN-XXXXX` - English-specific, rejected for i18n

**Charset**: `ABCDEFGHJKMNPQRSTUVWXYZ23456789` (32 chars, excluding confusing: 0,1,I,L,O)

---

## Files to Modify

### 1. Database Migration
**File**: `internal/infrastructure/database/migrations/YYYYMMDDHHMMSS_add_owner_code.sql`

```sql
-- Add owner_code column
ALTER TABLE owner.owners
ADD COLUMN owner_code VARCHAR(20),
ADD COLUMN owner_code_version INT DEFAULT 1;

-- Unique constraint per tenant (excluding deleted)
CREATE UNIQUE INDEX idx_owners_code_tenant
ON owner.owners(tenant_id, owner_code)
WHERE owner_code IS NOT NULL AND deleted_at IS NULL;

-- Index for fast lookups
CREATE INDEX idx_owners_code_lookup
ON owner.owners(owner_code)
WHERE owner_code IS NOT NULL;
```

### 2. Domain Model
**File**: `internal/modules/owner/domain/owner.go`

Add fields:
```go
OwnerCode        *string `json:"owner_code,omitempty" gorm:"column:owner_code;size:20"`
OwnerCodeVersion *int    `json:"owner_code_version,omitempty" gorm:"column:owner_code_version;default:1"`
```

### 3. Repository Interface
**File**: `internal/modules/owner/domain/repository.go`

Add methods:
```go
GetByOwnerCode(ctx context.Context, tenantID domain.ID, ownerCode string) (*Owner, error)
OwnerCodeExists(ctx context.Context, tenantID domain.ID, ownerCode string) (bool, error)
```

### 4. Repository Implementation
**File**: `internal/modules/owner/infrastructure/repositories/owner_repository.go`

Implement the new methods with tenant isolation.

### 5. Owner Code Service (New)
**File**: `internal/modules/owner/application/services/owner_code_service.go`

```go
type OwnerCodeService struct {
    ownerRepo domain.OwnerRepository
    charset   string
}

// Methods:
// - GenerateOwnerCode(tenantID) (string, error)
// - ValidateOwnerCode(code string) error
// - ParseOwnerCode(code string) (prefix, suffix string, error)
```

### 6. Owner Service
**File**: `internal/modules/owner/application/services/owner_service.go`

- Inject OwnerCodeService
- Auto-generate code on CreateOwner if not provided
- Validate code format/uniqueness on create/update

### 7. DTOs
**File**: `internal/modules/owner/application/services/owner_dto.go`

Add to CreateOwnerRequest:
```go
OwnerCode *string `json:"owner_code,omitempty" validate:"omitempty,max=20"`
```

Add to OwnerResponse:
```go
OwnerCode *string `json:"owner_code,omitempty"`
```

### 8. Import Processors

**Files to update**:
- `internal/modules/import/infrastructure/processors/property_import_processor.go`
- `internal/modules/import/infrastructure/processors/property_with_units_import_processor.go`
- `internal/modules/import/infrastructure/processors/lease_import_processor.go`

Changes:
- Add `owner_code` field to templates
- Add `owner_email` field as fallback option
- Implement resolution priority: `owner_id` > `owner_code` > `owner_email`

### 9. Owner Import Processor
**File**: `internal/modules/import/infrastructure/processors/owner_import_processor.go`

- Add optional `owner_code` field to template
- Allow agencies to specify their own codes during import
- Auto-generate if not provided

---

## Implementation Order

### Step 1: Database Migration
Create migration file with owner_code column and indexes.

### Step 2: Domain Layer
- Add OwnerCode fields to Owner struct
- Update Validate() if needed

### Step 3: Repository Layer
- Add interface methods
- Implement GetByOwnerCode and OwnerCodeExists

### Step 4: Owner Code Service
- Create new service for code generation/validation
- Implement charset, generation, collision detection

### Step 5: Owner Service Updates
- Inject OwnerCodeService
- Auto-generate on create
- Validate on update

### Step 6: DTO Updates
- Add owner_code to request/response DTOs

### Step 7: Import Processor Updates
- Add owner_code/owner_email fields to templates
- Implement resolution logic with priority order

### Step 8: Tests
- Unit tests for OwnerCodeService
- Integration tests for import with owner_code

---

## Import Template Changes

### Property Import (Before)
```csv
title,property_type,owner_id,...
"Sunset Apt",apartment,550e8400-e29b-41d4-a716-446655440000,...
```

### Property Import (After)
```csv
title,property_type,owner_id,owner_code,owner_email,...
"Sunset Apt",apartment,,P-A3B5C,,...
"Downtown",commercial,,,john@example.com,...
```

**Resolution Priority**:
1. `owner_id` (UUID) - direct lookup
2. `owner_code` (P-XXXXX) - lookup by code
3. `owner_email` (email) - lookup by email

---

## Key Files Summary

| Layer | File | Changes |
|-------|------|---------|
| Migration | `migrations/YYYYMMDDHHMMSS_add_owner_code.sql` | New file |
| Domain | `owner/domain/owner.go` | Add fields |
| Domain | `owner/domain/repository.go` | Add methods |
| Repository | `owner/infrastructure/repositories/owner_repository.go` | Implement methods |
| Service | `owner/application/services/owner_code_service.go` | New file |
| Service | `owner/application/services/owner_service.go` | Integrate code service |
| DTO | `owner/application/services/owner_dto.go` | Add fields |
| Import | `import/infrastructure/processors/property_import_processor.go` | Add resolution |
| Import | `import/infrastructure/processors/property_with_units_import_processor.go` | Add resolution |
| Import | `import/infrastructure/processors/lease_import_processor.go` | Add resolution |
| Import | `import/infrastructure/processors/owner_import_processor.go` | Add owner_code field |

---

## Success Criteria

1. `make build` succeeds
2. `make test` passes
3. New owners automatically get an owner_code
4. Property import works with owner_code instead of owner_id
5. Property import works with owner_email as fallback
6. Owner import allows specifying custom owner_code
7. Codes are unique per tenant
8. Existing owners can be looked up by code
