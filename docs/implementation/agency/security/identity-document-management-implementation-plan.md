# Identity Document Management - Implementation Plan

**Reference Proposal**: [Identity Document Management Proposal](../../../proposals/security/identity-document-management-proposal.md)
**Status**: Ready for Implementation
**Created**: 2024-12-16
**Last Updated**: 2024-12-16
**Owner**: Security Team

---

## Executive Summary

This implementation plan addresses the remaining gaps identified in the Identity Document Management proposal. The owner identity encryption and file encryption systems are **already implemented**. This plan focuses on:

1. **Renter Identity Encryption** - Add encrypted identity columns to `rental.renter_profiles`
2. **File Security Classification** - Add explicit `security_classification` column and user override capability
3. **Bulk Import Enhancement** - Append optional identity columns to existing CSV templates

---

## Current Implementation Status

| Component | Status | Notes |
|-----------|--------|-------|
| Owner Identity Encryption | ✅ Done | `20251214000002_sensitive_data_encryption.sql` |
| File Encryption Schema | ✅ Done | `20251214000003_file_encryption_metadata.sql` |
| EncryptedFileService | ✅ Done | `encrypted_file_service.go` |
| Category Auto-Encryption | ✅ Done | `File.RequiresEncryption()` |
| Renter Identity Encryption | ❌ Gap | This plan - Phase 1 |
| Security Classification Override | ❌ Gap | This plan - Phase 2 |
| Bulk Import with Identity | ❌ Gap | This plan - Phase 3 |

---

## Table of Contents

1. [Phase 1: Renter Identity Encryption](#phase-1-renter-identity-encryption)
2. [Phase 2: File Security Classification Enhancement](#phase-2-file-security-classification-enhancement)
3. [Phase 3: Bulk Import Enhancement](#phase-3-bulk-import-enhancement)
4. [Phase 4: Testing & Documentation](#phase-4-testing--documentation)
5. [Progress Tracking](#progress-tracking)
6. [Rollback Procedures](#rollback-procedures)

---

## Phase 1: Renter Identity Encryption

**Duration**: 3-4 days
**Goal**: Add encrypted identity columns to `rental.renter_profiles` matching the `owner.owners` pattern

### Task 1.1: Database Migration

**Objective**: Add encrypted identity columns to `rental.renter_profiles`

**File**: `internal/infrastructure/database/migrations/20251216000001_add_renter_identity_encryption.sql`

```sql
-- +goose Up
-- +goose StatementBegin
-- Migration: Add encrypted identity columns to renter_profiles
-- Purpose: Match owner.owners encryption pattern for renter identity data
-- Date: 2024-12-16
-- Reference: identity-document-management-proposal.md

-- Add encrypted identity columns (matching owner.owners pattern)
ALTER TABLE rental.renter_profiles
    ADD COLUMN IF NOT EXISTS passport_number_encrypted BYTEA,
    ADD COLUMN IF NOT EXISTS national_id_encrypted BYTEA,
    ADD COLUMN IF NOT EXISTS identity_key_version INTEGER,
    ADD COLUMN IF NOT EXISTS data_encryption_status VARCHAR(20) DEFAULT 'plaintext';

-- Add identity document metadata columns (if not present)
ALTER TABLE rental.renter_profiles
    ADD COLUMN IF NOT EXISTS id_issuing_country VARCHAR(3),
    ADD COLUMN IF NOT EXISTS id_issue_date DATE;

-- Add verification tracking columns
ALTER TABLE rental.renter_profiles
    ADD COLUMN IF NOT EXISTS id_verification_status VARCHAR(20) DEFAULT 'pending',
    ADD COLUMN IF NOT EXISTS id_verified_by UUID,
    ADD COLUMN IF NOT EXISTS id_verified_at TIMESTAMP WITH TIME ZONE;

-- Add index for key version (for key rotation queries)
CREATE INDEX IF NOT EXISTS idx_renter_profiles_identity_key_version
    ON rental.renter_profiles (identity_key_version)
    WHERE identity_key_version IS NOT NULL;

-- Add index for verification status
CREATE INDEX IF NOT EXISTS idx_renter_profiles_verification_status
    ON rental.renter_profiles (id_verification_status)
    WHERE id_verification_status IS NOT NULL;

-- Add check constraint for encryption status
ALTER TABLE rental.renter_profiles
    ADD CONSTRAINT chk_renter_data_encryption_status
    CHECK (data_encryption_status IN ('plaintext', 'encrypted', 'migrating', 'failed'));

-- Add check constraint for verification status
ALTER TABLE rental.renter_profiles
    ADD CONSTRAINT chk_renter_verification_status
    CHECK (id_verification_status IN ('pending', 'verified', 'rejected', 'expired'));

-- Column comments
COMMENT ON COLUMN rental.renter_profiles.passport_number_encrypted
    IS 'AES-256-GCM encrypted passport number stored as JSON (matches owner.owners pattern).';

COMMENT ON COLUMN rental.renter_profiles.national_id_encrypted
    IS 'AES-256-GCM encrypted national ID number stored as JSON (matches owner.owners pattern).';

COMMENT ON COLUMN rental.renter_profiles.identity_key_version
    IS 'Key version used for identity field encryption (supports key rotation). NULL indicates plaintext.';

COMMENT ON COLUMN rental.renter_profiles.data_encryption_status
    IS 'Status of identity data encryption: plaintext, encrypted, migrating, failed.';

COMMENT ON COLUMN rental.renter_profiles.id_issuing_country
    IS 'ISO 3166-1 alpha-3 country code of ID issuing authority.';

COMMENT ON COLUMN rental.renter_profiles.id_verification_status
    IS 'Identity verification status: pending, verified, rejected, expired.';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove check constraints
ALTER TABLE rental.renter_profiles DROP CONSTRAINT IF EXISTS chk_renter_verification_status;
ALTER TABLE rental.renter_profiles DROP CONSTRAINT IF EXISTS chk_renter_data_encryption_status;

-- Remove indexes
DROP INDEX IF EXISTS rental.idx_renter_profiles_verification_status;
DROP INDEX IF EXISTS rental.idx_renter_profiles_identity_key_version;

-- Remove columns (reverse order)
ALTER TABLE rental.renter_profiles
    DROP COLUMN IF EXISTS id_verified_at,
    DROP COLUMN IF EXISTS id_verified_by,
    DROP COLUMN IF EXISTS id_verification_status,
    DROP COLUMN IF EXISTS id_issue_date,
    DROP COLUMN IF EXISTS id_issuing_country,
    DROP COLUMN IF EXISTS data_encryption_status,
    DROP COLUMN IF EXISTS identity_key_version,
    DROP COLUMN IF EXISTS national_id_encrypted,
    DROP COLUMN IF EXISTS passport_number_encrypted;

-- +goose StatementEnd
```

**Acceptance Criteria**:
- [ ] Migration applies cleanly to dev database
- [ ] Migration applies cleanly to test database
- [ ] Rollback (down) migration works correctly
- [ ] Existing data preserved (plaintext `id_number` column unchanged)
- [ ] Indexes created for performance

**Test Command**:
```bash
# Apply migration
make run-local  # Migrations run automatically on startup

# Verify columns exist
podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db -c \
  "SELECT column_name, data_type FROM information_schema.columns
   WHERE table_schema = 'rental' AND table_name = 'renter_profiles'
   AND column_name LIKE '%encrypt%' OR column_name LIKE 'id_verif%';"
```

---

### Task 1.2: Update RenterProfile Domain Entity

**Objective**: Add encrypted identity fields to the RenterProfile domain entity

**File**: `internal/modules/rental/domain/renter_profile.go`

**Changes**:

```go
// Add these fields to RenterProfile struct:

type RenterProfile struct {
    // ... existing fields ...

    // Encrypted identity fields (matching owner.owners pattern)
    PassportNumberEncrypted []byte `json:"-" gorm:"column:passport_number_encrypted"`
    NationalIDEncrypted     []byte `json:"-" gorm:"column:national_id_encrypted"`
    IdentityKeyVersion      *int   `json:"-" gorm:"column:identity_key_version"`
    DataEncryptionStatus    string `json:"-" gorm:"column:data_encryption_status;default:plaintext"`

    // Identity document metadata
    IDIssuingCountry string     `json:"id_issuing_country,omitempty" gorm:"column:id_issuing_country"`
    IDIssueDate      *time.Time `json:"id_issue_date,omitempty" gorm:"column:id_issue_date"`

    // Verification tracking
    IDVerificationStatus string     `json:"id_verification_status,omitempty" gorm:"column:id_verification_status;default:pending"`
    IDVerifiedBy         *uuid.UUID `json:"-" gorm:"column:id_verified_by;type:uuid"`
    IDVerifiedAt         *time.Time `json:"-" gorm:"column:id_verified_at"`
}

// Add helper methods for encryption status
func (r *RenterProfile) IsIdentityEncrypted() bool {
    return r.DataEncryptionStatus == "encrypted" && r.IdentityKeyVersion != nil
}

func (r *RenterProfile) NeedsIdentityEncryption() bool {
    return r.DataEncryptionStatus == "plaintext" &&
           (r.GovernmentID != "" || r.GovernmentIDType != "")
}

func (r *RenterProfile) SetEncryptionStatus(status string, keyVersion int) {
    r.DataEncryptionStatus = status
    r.IdentityKeyVersion = &keyVersion
}
```

**Acceptance Criteria**:
- [ ] GORM mappings correct (column names match migration)
- [ ] JSON serialization hides encrypted fields (use `json:"-"`)
- [ ] Helper methods work correctly
- [ ] Unit tests pass

---

### Task 1.3: Create RenterIdentityData Struct

**Objective**: Create DTOs for renter identity data (masked/full views)

**File**: `internal/modules/rental/application/services/renter_identity_dto.go` (NEW)

```go
package services

import (
    "strings"
    "time"

    "maagi/internal/shared/domain"
)

// RenterIdentityData contains decrypted identity information
type RenterIdentityData struct {
    GovernmentIDType string     `json:"government_id_type,omitempty"`
    GovernmentID     string     `json:"government_id,omitempty"`      // Full or masked
    PassportNumber   string     `json:"passport_number,omitempty"`    // Full or masked
    NationalID       string     `json:"national_id,omitempty"`        // Full or masked
    IDIssuingCountry string     `json:"id_issuing_country,omitempty"`
    IDIssueDate      *time.Time `json:"id_issue_date,omitempty"`
    IDExpiryDate     *time.Time `json:"id_expiry_date,omitempty"`

    // Verification info
    VerificationStatus string     `json:"verification_status,omitempty"`
    VerifiedAt         *time.Time `json:"verified_at,omitempty"`
}

// RenterIdentityMasked returns identity data with masked sensitive fields
type RenterIdentityMasked struct {
    GovernmentIDType     string     `json:"government_id_type,omitempty"`
    GovernmentIDMasked   string     `json:"government_id,omitempty"`   // "****1234"
    PassportNumberMasked string     `json:"passport_number,omitempty"` // "****5678"
    NationalIDMasked     string     `json:"national_id,omitempty"`     // "****9012"
    IDIssuingCountry     string     `json:"id_issuing_country,omitempty"`
    IDExpiryDate         *time.Time `json:"id_expiry_date,omitempty"`
    VerificationStatus   string     `json:"verification_status,omitempty"`
    HasIdentityDocument  bool       `json:"has_identity_document"`
}

// MaskIdentityNumber masks all but last 4 characters
func MaskIdentityNumber(value string) string {
    if value == "" {
        return ""
    }
    if len(value) <= 4 {
        return strings.Repeat("*", len(value))
    }
    return strings.Repeat("*", len(value)-4) + value[len(value)-4:]
}

// ToMasked converts full identity data to masked version
func (r *RenterIdentityData) ToMasked() *RenterIdentityMasked {
    hasDoc := r.GovernmentID != "" || r.PassportNumber != "" || r.NationalID != ""

    return &RenterIdentityMasked{
        GovernmentIDType:     r.GovernmentIDType,
        GovernmentIDMasked:   MaskIdentityNumber(r.GovernmentID),
        PassportNumberMasked: MaskIdentityNumber(r.PassportNumber),
        NationalIDMasked:     MaskIdentityNumber(r.NationalID),
        IDIssuingCountry:     r.IDIssuingCountry,
        IDExpiryDate:         r.IDExpiryDate,
        VerificationStatus:   r.VerificationStatus,
        HasIdentityDocument:  hasDoc,
    }
}
```

**Acceptance Criteria**:
- [ ] Masking function correctly masks all but last 4 characters
- [ ] Empty values handled gracefully
- [ ] `HasIdentityDocument` flag correctly computed
- [ ] Unit tests pass

---

### Task 1.4: Create RenterSensitiveDataService

**Objective**: Create service for managing renter sensitive data access (follow owner pattern)

**File**: `internal/modules/rental/application/services/renter_sensitive_data_service.go` (NEW)

```go
package services

import (
    "context"
    "fmt"

    "maagi/internal/modules/rental/domain"
    rentalInterfaces "maagi/internal/modules/rental/application/interfaces"
    sharedDomain "maagi/internal/shared/domain"
    "maagi/internal/shared/infrastructure/encryption"
)

// RenterSensitiveDataService handles access to renter sensitive/identity data
type RenterSensitiveDataService struct {
    renterRepo     rentalInterfaces.RenterProfileRepository
    fieldEncryptor *encryption.FieldEncryptor
    logger         sharedDomain.Logger
}

// NewRenterSensitiveDataService creates a new renter sensitive data service
func NewRenterSensitiveDataService(
    renterRepo rentalInterfaces.RenterProfileRepository,
    fieldEncryptor *encryption.FieldEncryptor,
    logger sharedDomain.Logger,
) *RenterSensitiveDataService {
    return &RenterSensitiveDataService{
        renterRepo:     renterRepo,
        fieldEncryptor: fieldEncryptor,
        logger:         logger,
    }
}

// Role-based access control (matches owner sensitive data service)
var renterRolesAllowedFullAccess = map[string]bool{
    // Role slugs
    "agency_admin":             true,
    "agency_administrator":     true,
    "finance_manager":          true,
    "agency_manager":           true,
    "agency_financial_manager": true,
    // Role names
    "Agency Administrator":     true,
    "Finance Manager":          true,
    "Agency Manager":           true,
}

// CanAccessFullIdentity checks if user role can access full identity data
func (s *RenterSensitiveDataService) CanAccessFullIdentity(userRoles []string) bool {
    for _, role := range userRoles {
        if renterRolesAllowedFullAccess[role] {
            return true
        }
    }
    return false
}

// GetIdentityData retrieves and decrypts renter identity data
func (s *RenterSensitiveDataService) GetIdentityData(
    ctx context.Context,
    renterID sharedDomain.ID,
    full bool,
) (*RenterIdentityData, error) {
    renter, err := s.renterRepo.GetByID(ctx, renterID)
    if err != nil {
        return nil, fmt.Errorf("failed to get renter: %w", err)
    }
    if renter == nil {
        return nil, sharedDomain.NewNotFoundError("renter_profile", renterID.String())
    }

    identityData := &RenterIdentityData{
        GovernmentIDType:   renter.GovernmentIDType,
        IDIssuingCountry:   renter.IDIssuingCountry,
        IDIssueDate:        renter.IDIssueDate,
        IDExpiryDate:       &renter.IDExpiryDate,
        VerificationStatus: renter.IDVerificationStatus,
        VerifiedAt:         renter.IDVerifiedAt,
    }

    // If encrypted, decrypt the identity fields
    if renter.IsIdentityEncrypted() && s.fieldEncryptor != nil {
        if len(renter.PassportNumberEncrypted) > 0 {
            decrypted, err := s.fieldEncryptor.DecryptFromBytes(renter.PassportNumberEncrypted)
            if err != nil {
                s.logger.Error("Failed to decrypt passport number",
                    sharedDomain.Field{Key: "renter_id", Value: renterID.String()},
                    sharedDomain.Field{Key: "error", Value: err.Error()})
            } else {
                identityData.PassportNumber = decrypted
            }
        }

        if len(renter.NationalIDEncrypted) > 0 {
            decrypted, err := s.fieldEncryptor.DecryptFromBytes(renter.NationalIDEncrypted)
            if err != nil {
                s.logger.Error("Failed to decrypt national ID",
                    sharedDomain.Field{Key: "renter_id", Value: renterID.String()},
                    sharedDomain.Field{Key: "error", Value: err.Error()})
            } else {
                identityData.NationalID = decrypted
            }
        }
    }

    // Fall back to plaintext if not encrypted
    if renter.GovernmentID != "" && identityData.NationalID == "" && identityData.PassportNumber == "" {
        // Map based on ID type
        switch renter.GovernmentIDType {
        case "passport":
            identityData.PassportNumber = renter.GovernmentID
        default:
            identityData.NationalID = renter.GovernmentID
        }
    }

    return identityData, nil
}

// GetMaskedIdentityData returns masked identity data for standard access
func (s *RenterSensitiveDataService) GetMaskedIdentityData(
    ctx context.Context,
    renterID sharedDomain.ID,
) (*RenterIdentityMasked, error) {
    fullData, err := s.GetIdentityData(ctx, renterID, false)
    if err != nil {
        return nil, err
    }
    return fullData.ToMasked(), nil
}

// EncryptIdentityData encrypts renter identity fields
func (s *RenterSensitiveDataService) EncryptIdentityData(
    ctx context.Context,
    renter *domain.RenterProfile,
    passportNumber, nationalID string,
) error {
    if s.fieldEncryptor == nil {
        return fmt.Errorf("field encryptor not configured")
    }

    var keyVersion int

    if passportNumber != "" {
        encrypted, err := s.fieldEncryptor.EncryptToBytes(passportNumber)
        if err != nil {
            return fmt.Errorf("failed to encrypt passport number: %w", err)
        }
        renter.PassportNumberEncrypted = encrypted

        // Get key version from last encryption
        field, _ := s.fieldEncryptor.Encrypt(passportNumber)
        if field != nil {
            keyVersion = field.KeyVersion
        }
    }

    if nationalID != "" {
        encrypted, err := s.fieldEncryptor.EncryptToBytes(nationalID)
        if err != nil {
            return fmt.Errorf("failed to encrypt national ID: %w", err)
        }
        renter.NationalIDEncrypted = encrypted
    }

    renter.SetEncryptionStatus("encrypted", keyVersion)
    return nil
}
```

**Acceptance Criteria**:
- [ ] Role-based access control works correctly
- [ ] Encryption/decryption round-trip successful
- [ ] Falls back to plaintext when encrypted data not available
- [ ] Masking consistent with owner module
- [ ] Unit tests pass

---

### Task 1.5: Add /full Endpoint for Renter Identity

**Objective**: Add API endpoint for full (unmasked) renter identity access

**File**: `internal/modules/rental/interfaces/http/renter_handler.go` (MODIFY)

Add new handler method:

```go
// GetRenterIdentityFull godoc
// @Summary Get full renter identity information
// @Description Returns unmasked identity data for authorized roles (audited)
// @Tags Renters
// @Accept json
// @Produce json
// @Param id path string true "Renter Profile ID"
// @Success 200 {object} presentation.SuccessResponse{data=services.RenterIdentityData}
// @Failure 403 {object} presentation.ErrorResponse
// @Failure 404 {object} presentation.ErrorResponse
// @Security BearerAuth
// @Router /api/v1/renter-profiles/{id}/identity/full [get]
func (h *RenterHandler) GetRenterIdentityFull(c *gin.Context) {
    ctx := c.Request.Context()

    // Extract user context
    userCtx, err := middleware.GetUserContext(c)
    if err != nil {
        presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", nil)
        return
    }

    // Check role-based access
    if !h.sensitiveDataService.CanAccessFullIdentity(userCtx.Roles) {
        presentation.SendErrorResponse(c, http.StatusForbidden,
            "Insufficient permissions to access full identity data", nil)
        return
    }

    renterID, err := domain.ParseID(c.Param("id"))
    if err != nil {
        presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid renter ID", nil)
        return
    }

    // Log access to audit (similar to owner sensitive data)
    h.logger.Info("Full renter identity access",
        domain.Field{Key: "renter_id", Value: renterID.String()},
        domain.Field{Key: "user_id", Value: userCtx.UserID.String()},
        domain.Field{Key: "access_type", Value: "full_identity"})

    identityData, err := h.sensitiveDataService.GetIdentityData(ctx, renterID, true)
    if err != nil {
        if domain.IsNotFoundError(err) {
            presentation.SendErrorResponse(c, http.StatusNotFound, "Renter not found", nil)
            return
        }
        presentation.SendErrorResponse(c, http.StatusInternalServerError,
            "Failed to retrieve identity data", nil)
        return
    }

    presentation.SendSuccessResponse(c, http.StatusOK, "Identity data retrieved", identityData)
}
```

**Route Registration** (in router setup):

```go
renterGroup.GET("/:id/identity/full", renterHandler.GetRenterIdentityFull)
```

**Acceptance Criteria**:
- [ ] Endpoint returns 403 for unauthorized roles
- [ ] Endpoint returns decrypted data for authorized roles
- [ ] Access is logged to audit
- [ ] API documentation updated (Swagger)

---

### Task 1.6: Data Backfill Script for Renters

**Objective**: Encrypt existing plaintext renter identity data

**File**: `scripts/backfill_renter_identity_encryption.go` (NEW)

```go
// Script to encrypt existing plaintext identity data in rental.renter_profiles
// Usage: go run scripts/backfill_renter_identity_encryption.go

// Process:
// 1. Query renters where data_encryption_status = 'plaintext' AND id_number IS NOT NULL
// 2. For each renter:
//    a. Read plaintext id_number
//    b. Encrypt based on id_type (passport vs national_id)
//    c. Store in appropriate *_encrypted column
//    d. Update data_encryption_status = 'encrypted'
// 3. Log progress and any failures
// 4. Generate summary report
```

**Acceptance Criteria**:
- [ ] Processes in batches (500 records)
- [ ] Resume capability on failure (tracks last processed ID)
- [ ] Progress logging every 100 records
- [ ] Error handling for individual record failures
- [ ] Summary report at completion

---

### Phase 1 Progress Report Template

```markdown
## Phase 1: Renter Identity Encryption - Progress Report

**Date**: YYYY-MM-DD
**Status**: In Progress / Completed / Blocked

### Completed Tasks
- [ ] Task 1.1: Database Migration
- [ ] Task 1.2: Update RenterProfile Domain Entity
- [ ] Task 1.3: Create RenterIdentityData Struct
- [ ] Task 1.4: Create RenterSensitiveDataService
- [ ] Task 1.5: Add /full Endpoint
- [ ] Task 1.6: Data Backfill Script

### Test Results
| Test Type | Passed | Failed | Skipped |
|-----------|--------|--------|---------|
| Unit Tests | | | |
| Integration Tests | | | |
| Manual API Tests | | | |

### Issues Encountered
1. [Issue description and resolution]

### Next Steps
1. [Next task to work on]
```

---

## Phase 2: File Security Classification Enhancement

**Duration**: 2-3 days
**Goal**: Add explicit security classification column and user override capability

### Task 2.1: Database Migration for Security Classification

**Objective**: Add `security_classification` column to files table

**File**: `internal/infrastructure/database/migrations/20251216000002_add_file_security_classification.sql`

```sql
-- +goose Up
-- +goose StatementBegin
-- Migration: Add security classification column to files table
-- Purpose: Allow explicit security classification override beyond category defaults
-- Date: 2024-12-16

-- Add security classification column
ALTER TABLE files.files
    ADD COLUMN IF NOT EXISTS security_classification VARCHAR(20) DEFAULT 'auto';

-- Add index for filtering by classification
CREATE INDEX IF NOT EXISTS idx_files_security_classification
    ON files.files (security_classification)
    WHERE security_classification != 'auto';

-- Add check constraint for valid values
ALTER TABLE files.files
    ADD CONSTRAINT chk_file_security_classification
    CHECK (security_classification IN ('auto', 'standard', 'sensitive', 'highly_sensitive'));

-- Column comment
COMMENT ON COLUMN files.files.security_classification
    IS 'Security classification: auto (use category default), standard, sensitive, highly_sensitive. Determines encryption and access controls.';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

ALTER TABLE files.files DROP CONSTRAINT IF EXISTS chk_file_security_classification;
DROP INDEX IF EXISTS files.idx_files_security_classification;
ALTER TABLE files.files DROP COLUMN IF EXISTS security_classification;

-- +goose StatementEnd
```

**Acceptance Criteria**:
- [ ] Migration applies cleanly
- [ ] Rollback works correctly
- [ ] Default value is 'auto'
- [ ] Constraint prevents invalid values

---

### Task 2.2: Update File Domain Entity

**Objective**: Add security classification field to File entity

**File**: `internal/modules/files/domain/file.go` (MODIFY)

```go
// Add to File struct:
SecurityClassification string `json:"security_classification" gorm:"column:security_classification;default:auto"`

// Add constants:
const (
    SecurityClassificationAuto           = "auto"
    SecurityClassificationStandard       = "standard"
    SecurityClassificationSensitive      = "sensitive"
    SecurityClassificationHighlySensitive = "highly_sensitive"
)

// Add/modify methods:

// GetEffectiveSecurityClassification returns the actual classification
// considering both explicit setting and category defaults
func (f *File) GetEffectiveSecurityClassification() string {
    if f.SecurityClassification != "" && f.SecurityClassification != SecurityClassificationAuto {
        return f.SecurityClassification
    }

    // Fall back to category-based classification
    if f.RequiresEncryption() {
        return SecurityClassificationHighlySensitive
    }
    return SecurityClassificationStandard
}

// SetSecurityClassification sets explicit security classification
// Returns error if trying to downgrade from category default
func (f *File) SetSecurityClassification(classification string) error {
    // Validate classification value
    validClassifications := map[string]bool{
        SecurityClassificationAuto:            true,
        SecurityClassificationStandard:        true,
        SecurityClassificationSensitive:       true,
        SecurityClassificationHighlySensitive: true,
    }

    if !validClassifications[classification] {
        return domain.NewValidationError("security_classification",
            "invalid classification: must be auto, standard, sensitive, or highly_sensitive")
    }

    // Prevent downgrade from category default
    if f.RequiresEncryption() && classification == SecurityClassificationStandard {
        return domain.NewValidationError("security_classification",
            "cannot downgrade security classification for sensitive file category")
    }

    f.SecurityClassification = classification
    f.IncrementVersion()
    return nil
}

// ShouldEncrypt determines if file should be encrypted based on
// explicit classification or category default
func (f *File) ShouldEncrypt() bool {
    effectiveClass := f.GetEffectiveSecurityClassification()
    return effectiveClass == SecurityClassificationSensitive ||
           effectiveClass == SecurityClassificationHighlySensitive
}
```

**Acceptance Criteria**:
- [ ] `GetEffectiveSecurityClassification()` returns correct value
- [ ] Downgrade prevention works
- [ ] `ShouldEncrypt()` considers explicit classification
- [ ] Unit tests pass

---

### Task 2.3: Update EncryptedFileService

**Objective**: Use security classification for encryption decision

**File**: `internal/modules/files/application/services/encrypted_file_service.go` (MODIFY)

```go
// Update UploadFileWithEncryption to use ShouldEncrypt():

func (s *EncryptedFileService) UploadFileWithEncryption(ctx context.Context, req SecureUploadRequest) (*SecureUploadResponse, error) {
    // Create file entity first to check classification
    file, err := domain.NewFile(...)
    if err != nil {
        return nil, err
    }

    // Set category
    file.SetCategory(req.Category, req.EntityType, *req.EntityID)

    // Apply explicit security classification if provided
    if req.SecurityClassification != "" {
        if err := file.SetSecurityClassification(req.SecurityClassification); err != nil {
            return nil, err
        }
    }

    // Use the new ShouldEncrypt() method
    shouldEncrypt := s.enableEncryption && s.documentEncryptor != nil && file.ShouldEncrypt()

    // ... rest of implementation
}
```

**Acceptance Criteria**:
- [ ] Explicit classification overrides category default
- [ ] Cannot downgrade sensitive categories
- [ ] Encryption applied based on effective classification
- [ ] Integration tests pass

---

### Task 2.4: Update File Upload API Request

**Objective**: Add security classification parameter to upload endpoint

**File**: `internal/modules/files/interfaces/http/file_handler.go` (MODIFY)

```go
// Update SecureUploadRequest (or create enhanced version):
type FileUploadRequest struct {
    File                   *multipart.FileHeader `form:"file" binding:"required"`
    Category               string                `form:"category" binding:"required"`
    EntityType             string                `form:"entity_type"`
    EntityID               string                `form:"entity_id"`
    IsPublic               bool                  `form:"is_public"`

    // NEW: Security classification override
    SecurityClassification string `form:"security_classification"` // auto, standard, sensitive, highly_sensitive
}

// Update handler to pass classification:
func (h *FileHandler) UploadFile(c *gin.Context) {
    var req FileUploadRequest
    if err := c.ShouldBind(&req); err != nil {
        presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request", nil)
        return
    }

    // ... file processing ...

    uploadReq := services.SecureUploadRequest{
        // ... existing fields ...
        SecurityClassification: req.SecurityClassification,
    }

    // ... rest of handler
}
```

**Acceptance Criteria**:
- [ ] API accepts `security_classification` parameter
- [ ] Default is 'auto' when not provided
- [ ] Response includes effective classification
- [ ] Swagger documentation updated

---

### Task 2.5: Update File Response DTO

**Objective**: Include security classification in file responses

**File**: `internal/modules/files/application/services/file_dto.go` (MODIFY)

```go
type FileResponse struct {
    ID                     string    `json:"id"`
    FileName               string    `json:"file_name"`
    OriginalName           string    `json:"original_name"`
    FileSize               int64     `json:"file_size"`
    MimeType               string    `json:"mime_type"`
    Category               string    `json:"category"`

    // Security info
    SecurityClassification string    `json:"security_classification"` // Effective classification
    IsEncrypted            bool      `json:"is_encrypted"`

    // ... other fields
}
```

**Acceptance Criteria**:
- [ ] Response includes `security_classification` field
- [ ] Shows effective classification (not 'auto')
- [ ] Frontend can display security indicator

---

### Phase 2 Progress Report Template

```markdown
## Phase 2: File Security Classification - Progress Report

**Date**: YYYY-MM-DD
**Status**: In Progress / Completed / Blocked

### Completed Tasks
- [ ] Task 2.1: Database Migration
- [ ] Task 2.2: Update File Domain Entity
- [ ] Task 2.3: Update EncryptedFileService
- [ ] Task 2.4: Update File Upload API
- [ ] Task 2.5: Update File Response DTO

### Test Results
| Test Type | Passed | Failed | Skipped |
|-----------|--------|--------|---------|
| Unit Tests | | | |
| Integration Tests | | | |
| API Tests | | | |

### Issues Encountered
1. [Issue description and resolution]

### Next Steps
1. [Next task to work on]
```

---

## Phase 3: Bulk Import Enhancement

**Duration**: 3-4 days
**Goal**: Append optional identity columns to existing CSV templates

### Task 3.1: Update Owner Import Template

**Objective**: Append optional identity columns to owner CSV template

**File**: `internal/modules/import/domain/import_template.go` (MODIFY)

```go
// Update OwnerImportColumns to append identity columns at end:
var OwnerImportColumns = []ImportColumn{
    // EXISTING REQUIRED COLUMNS (unchanged)
    {Name: "email", Required: true, Type: "string"},
    {Name: "first_name", Required: true, Type: "string"},
    {Name: "last_name", Required: true, Type: "string"},
    {Name: "owner_type", Required: true, Type: "string"},
    {Name: "company_name", Required: false, Type: "string"},
    {Name: "manager_name", Required: false, Type: "string"},
    {Name: "phone", Required: false, Type: "string"},
    {Name: "secondary_phone", Required: false, Type: "string"},
    {Name: "address_street", Required: false, Type: "string"},
    {Name: "address_city", Required: false, Type: "string"},
    {Name: "address_postal_code", Required: false, Type: "string"},
    {Name: "address_country", Required: false, Type: "string"},

    // NEW OPTIONAL IDENTITY COLUMNS (appended at end)
    {Name: "id_document_type", Required: false, Type: "string",
        Description: "Type of ID: national_id, passport, drivers_license"},
    {Name: "id_number", Required: false, Type: "string",
        Description: "ID number (will be encrypted)"},
    {Name: "id_issuing_country", Required: false, Type: "string",
        Description: "ISO 3166-1 alpha-3 country code"},
    {Name: "id_issue_date", Required: false, Type: "date",
        Description: "ID issue date (YYYY-MM-DD)"},
    {Name: "id_expiry_date", Required: false, Type: "date",
        Description: "ID expiry date (YYYY-MM-DD)"},
    {Name: "id_document_file", Required: false, Type: "string",
        Description: "Filename in documents/ folder (for ZIP uploads)"},
}
```

**Acceptance Criteria**:
- [ ] Existing CSV files without identity columns still import successfully
- [ ] New columns are optional
- [ ] Template generation includes new columns
- [ ] Backward compatibility maintained

---

### Task 3.2: Update Owner Import Processor

**Objective**: Process identity columns during owner import

**File**: `internal/modules/import/infrastructure/processors/owner_import_processor.go` (MODIFY)

```go
// Add to processRow function:

func (p *OwnerImportProcessor) processRow(ctx context.Context, row map[string]string, rowNum int) (*ImportResult, error) {
    // ... existing owner creation logic ...

    // Process identity columns if present
    if idType := row["id_document_type"]; idType != "" {
        owner.IDDocumentType = idType
    }

    if idNumber := row["id_number"]; idNumber != "" {
        // Encrypt identity data before storing
        if p.fieldEncryptor != nil {
            // Determine which encrypted field to use based on type
            switch owner.IDDocumentType {
            case "passport":
                encrypted, err := p.fieldEncryptor.EncryptToBytes(idNumber)
                if err != nil {
                    return nil, fmt.Errorf("row %d: failed to encrypt passport: %w", rowNum, err)
                }
                owner.PassportNumberEncrypted = encrypted
            default:
                encrypted, err := p.fieldEncryptor.EncryptToBytes(idNumber)
                if err != nil {
                    return nil, fmt.Errorf("row %d: failed to encrypt national ID: %w", rowNum, err)
                }
                owner.NationalIDEncrypted = encrypted
            }
            owner.DataEncryptionStatus = "encrypted"
        } else {
            // Store in plaintext if encryption not available
            owner.IDNumber = idNumber
        }
    }

    if country := row["id_issuing_country"]; country != "" {
        // Validate ISO 3166-1 alpha-3
        if len(country) != 3 {
            return nil, fmt.Errorf("row %d: invalid id_issuing_country, must be 3-letter code", rowNum)
        }
        owner.IDIssuingCountry = strings.ToUpper(country)
    }

    if issueDate := row["id_issue_date"]; issueDate != "" {
        parsed, err := time.Parse("2006-01-02", issueDate)
        if err != nil {
            return nil, fmt.Errorf("row %d: invalid id_issue_date format: %w", rowNum, err)
        }
        owner.IDIssueDate = &parsed
    }

    if expiryDate := row["id_expiry_date"]; expiryDate != "" {
        parsed, err := time.Parse("2006-01-02", expiryDate)
        if err != nil {
            return nil, fmt.Errorf("row %d: invalid id_expiry_date format: %w", rowNum, err)
        }
        owner.IDExpiryDate = &parsed
    }

    // Handle document file (for ZIP imports)
    if docFile := row["id_document_file"]; docFile != "" {
        // Store reference for document processing phase
        p.pendingDocuments = append(p.pendingDocuments, PendingDocument{
            OwnerID:  owner.ID,
            FileName: docFile,
            Category: "owner_document",
        })
    }

    // ... rest of processing
}
```

**Acceptance Criteria**:
- [ ] Identity columns processed correctly
- [ ] Encryption applied when encryptor available
- [ ] Validation for country codes and dates
- [ ] Document file references tracked
- [ ] Error messages include row number

---

### Task 3.3: Update Renter Import Template

**Objective**: Append optional identity columns to renter CSV template

**File**: `internal/modules/import/domain/import_template.go` (MODIFY)

```go
var RenterImportColumns = []ImportColumn{
    // EXISTING COLUMNS
    {Name: "first_name", Required: true, Type: "string"},
    {Name: "last_name", Required: true, Type: "string"},
    {Name: "email", Required: true, Type: "string"},
    {Name: "phone", Required: false, Type: "string"},
    {Name: "secondary_phone", Required: false, Type: "string"},
    {Name: "government_id_type", Required: false, Type: "string"},
    {Name: "government_id", Required: false, Type: "string"},
    {Name: "id_expiry_date", Required: false, Type: "date"},
    {Name: "date_of_birth", Required: false, Type: "date"},
    // ... other existing columns ...

    // NEW OPTIONAL IDENTITY COLUMNS (appended at end)
    {Name: "id_issuing_country", Required: false, Type: "string",
        Description: "ISO 3166-1 alpha-3 country code"},
    {Name: "id_issue_date", Required: false, Type: "date",
        Description: "ID issue date (YYYY-MM-DD)"},
    {Name: "id_document_file", Required: false, Type: "string",
        Description: "Filename in documents/ folder (for ZIP uploads)"},
}
```

---

### Task 3.4: Update Renter Import Processor

**Objective**: Process identity columns during renter import with encryption

**File**: `internal/modules/import/infrastructure/processors/renter_import_processor.go` (MODIFY)

Similar to owner import processor, add identity column processing with encryption.

**Acceptance Criteria**:
- [ ] Identity columns processed correctly
- [ ] Encryption applied matching Phase 1 implementation
- [ ] Backward compatibility with existing CSV files
- [ ] Document file references tracked

---

### Task 3.5: ZIP Import Document Handler

**Objective**: Process identity documents from ZIP archive

**File**: `internal/modules/import/application/services/zip_document_handler.go` (NEW or MODIFY)

```go
// ProcessPendingDocuments uploads identity documents from ZIP archive
func (s *ImportService) ProcessPendingDocuments(
    ctx context.Context,
    zipReader *zip.Reader,
    pendingDocs []PendingDocument,
    tenantID, userID domain.ID,
) (*DocumentProcessingResult, error) {
    result := &DocumentProcessingResult{}

    for _, pending := range pendingDocs {
        // Find file in ZIP archive
        file, err := findFileInZip(zipReader, "documents/"+pending.FileName)
        if err != nil {
            result.Failed = append(result.Failed, DocumentError{
                FileName: pending.FileName,
                Error:    "File not found in documents/ folder",
            })
            continue
        }

        // Open and read file
        reader, err := file.Open()
        if err != nil {
            result.Failed = append(result.Failed, DocumentError{
                FileName: pending.FileName,
                Error:    fmt.Sprintf("Failed to open file: %v", err),
            })
            continue
        }
        defer reader.Close()

        // Upload via encrypted file service
        uploadReq := services.SecureUploadRequest{
            FileName:               pending.FileName,
            Content:                reader,
            ContentType:            mime.TypeByExtension(filepath.Ext(pending.FileName)),
            FileSize:               int64(file.UncompressedSize64),
            Category:               domain.FileCategory(pending.Category),
            EntityType:             pending.EntityType,
            EntityID:               &pending.EntityID,
            UploadedBy:             userID,
            TenantID:               tenantID,
            IsPublic:               false,
            SecurityClassification: "highly_sensitive", // Identity docs always highly sensitive
        }

        _, err = s.encryptedFileService.UploadFileWithEncryption(ctx, uploadReq)
        if err != nil {
            result.Failed = append(result.Failed, DocumentError{
                FileName: pending.FileName,
                Error:    fmt.Sprintf("Upload failed: %v", err),
            })
            continue
        }

        result.Processed++
    }

    return result, nil
}
```

**Acceptance Criteria**:
- [ ] Documents extracted from ZIP correctly
- [ ] Files uploaded with encryption
- [ ] Linked to correct owner/renter entity
- [ ] Error handling for missing files
- [ ] Progress reporting

---

### Task 3.6: Update Import API Documentation

**Objective**: Document new identity columns in API/template documentation

**Files to Update**:
- `docs/api/import-api.md`
- Template generation endpoint response

**Acceptance Criteria**:
- [ ] CSV template includes column descriptions
- [ ] API documentation shows new columns
- [ ] Example CSV files updated

---

### Phase 3 Progress Report Template

```markdown
## Phase 3: Bulk Import Enhancement - Progress Report

**Date**: YYYY-MM-DD
**Status**: In Progress / Completed / Blocked

### Completed Tasks
- [ ] Task 3.1: Update Owner Import Template
- [ ] Task 3.2: Update Owner Import Processor
- [ ] Task 3.3: Update Renter Import Template
- [ ] Task 3.4: Update Renter Import Processor
- [ ] Task 3.5: ZIP Import Document Handler
- [ ] Task 3.6: Update API Documentation

### Test Results
| Test Type | Passed | Failed | Skipped |
|-----------|--------|--------|---------|
| Unit Tests | | | |
| Integration Tests | | | |
| Import Tests | | | |

### Backward Compatibility Tests
| Test Case | Result |
|-----------|--------|
| Import CSV without identity columns | |
| Import CSV with identity columns | |
| Import ZIP with documents | |

### Issues Encountered
1. [Issue description and resolution]

### Next Steps
1. [Next task to work on]
```

---

## Phase 4: Testing & Documentation

**Duration**: 2-3 days
**Goal**: Comprehensive testing and documentation updates

### Task 4.1: Unit Tests

**Files to Create/Update**:

```
internal/modules/rental/application/services/
├── renter_identity_dto_test.go          # Test masking functions
└── renter_sensitive_data_service_test.go # Test encryption/decryption

internal/modules/files/domain/
└── file_security_classification_test.go  # Test classification logic

internal/modules/import/infrastructure/processors/
├── owner_import_processor_test.go        # Test identity column processing
└── renter_import_processor_test.go       # Test identity column processing
```

**Test Coverage Targets**:
| Component | Target Coverage |
|-----------|-----------------|
| RenterIdentityDTO | 100% |
| RenterSensitiveDataService | 90% |
| File Security Classification | 95% |
| Import Processors | 85% |

**Acceptance Criteria**:
- [ ] All unit tests pass
- [ ] Coverage targets met
- [ ] Edge cases covered (empty values, invalid input)

---

### Task 4.2: Integration Tests

**Files to Create**:

```
test/integration/
├── renter_identity_encryption_test.go    # Full encryption flow
├── file_security_classification_test.go  # Classification + encryption flow
└── import_with_identity_test.go          # Import with identity columns
```

**Test Scenarios**:
1. Renter creation with identity → verify encryption
2. Renter retrieval with different roles → verify masked/full access
3. File upload with classification override → verify encryption applied
4. Import CSV with identity columns → verify encryption
5. Import ZIP with documents → verify document upload

**Acceptance Criteria**:
- [ ] All integration tests pass
- [ ] Database state verified after operations
- [ ] Encryption verified in stored data

---

### Task 4.3: E2E API Tests

**File**: `test/e2e/identity_management_e2e_test.go`

**Test Scenarios**:
```go
func TestRenterIdentityE2E(t *testing.T) {
    // 1. Create renter with identity via API
    // 2. Verify response is masked for standard user
    // 3. Verify response is full for finance_manager
    // 4. Verify audit log entries
}

func TestFileSecurityClassificationE2E(t *testing.T) {
    // 1. Upload file with standard classification
    // 2. Verify not encrypted
    // 3. Upload file with highly_sensitive classification
    // 4. Verify encrypted
    // 5. Download and verify decryption
}

func TestBulkImportWithIdentityE2E(t *testing.T) {
    // 1. Import CSV with identity columns
    // 2. Verify owners/renters created
    // 3. Verify identity data encrypted
    // 4. Import ZIP with documents
    // 5. Verify documents uploaded and linked
}
```

**Acceptance Criteria**:
- [ ] All E2E tests pass
- [ ] Tests run in CI pipeline
- [ ] Test data cleaned up after runs

---

### Task 4.4: Documentation Updates

**Files to Update**:

1. **API Documentation** (`docs/api/`)
   - Update renter-profiles endpoints
   - Add security classification parameter to file upload
   - Document new import columns

2. **User Guide** (`docs/user-guides/`)
   - How to manage renter identity information
   - How to use security classification on file uploads
   - How to import owners/renters with identity data

3. **Proposal Status Update**
   - Update proposal with implementation status
   - Mark completed items

**Acceptance Criteria**:
- [ ] API documentation complete
- [ ] User guide updated
- [ ] Proposal status current

---

### Task 4.5: Frontend Updates (if applicable)

**Files to Consider**:

If frontend changes are in scope:
- Add security classification selector to file upload
- Display identity verification status on renter profiles
- Update import templates download

**Acceptance Criteria**:
- [ ] Frontend builds without errors
- [ ] Type definitions updated
- [ ] UI tests pass

---

### Phase 4 Progress Report Template

```markdown
## Phase 4: Testing & Documentation - Progress Report

**Date**: YYYY-MM-DD
**Status**: In Progress / Completed / Blocked

### Completed Tasks
- [ ] Task 4.1: Unit Tests
- [ ] Task 4.2: Integration Tests
- [ ] Task 4.3: E2E API Tests
- [ ] Task 4.4: Documentation Updates
- [ ] Task 4.5: Frontend Updates (if applicable)

### Test Coverage Summary
| Component | Target | Actual |
|-----------|--------|--------|
| RenterIdentityDTO | 100% | |
| RenterSensitiveDataService | 90% | |
| File Security Classification | 95% | |
| Import Processors | 85% | |

### All Tests Summary
| Test Suite | Passed | Failed | Skipped |
|------------|--------|--------|---------|
| Unit Tests | | | |
| Integration Tests | | | |
| E2E Tests | | | |
| **Total** | | | |

### Documentation Status
| Document | Status |
|----------|--------|
| API Documentation | |
| User Guide | |
| Proposal Update | |

### Issues Encountered
1. [Issue description and resolution]
```

---

## Progress Tracking

### Overall Implementation Progress

```markdown
## Identity Document Management - Overall Progress

**Start Date**: YYYY-MM-DD
**Target Completion**: YYYY-MM-DD
**Actual Completion**: TBD

### Phase Summary
| Phase | Status | Completion % | Notes |
|-------|--------|--------------|-------|
| Phase 1: Renter Identity Encryption | Not Started | 0% | |
| Phase 2: File Security Classification | Not Started | 0% | |
| Phase 3: Bulk Import Enhancement | Not Started | 0% | |
| Phase 4: Testing & Documentation | Not Started | 0% | |

### Blockers
| Blocker | Impact | Resolution Status |
|---------|--------|-------------------|
| None | | |

### Risks
| Risk | Probability | Mitigation |
|------|-------------|------------|
| Key management integration | Medium | Use existing Vault setup |
| Backward compatibility | Low | Extensive testing |

### Key Milestones
| Milestone | Target Date | Actual Date | Status |
|-----------|-------------|-------------|--------|
| Phase 1 Complete | | | |
| Phase 2 Complete | | | |
| Phase 3 Complete | | | |
| All Tests Passing | | | |
| Documentation Complete | | | |
| Ready for Production | | | |
```

---

## Rollback Procedures

### Phase 1 Rollback

```bash
# 1. Rollback migration
goose -dir internal/infrastructure/database/migrations down 20251216000001

# 2. Revert code changes
git revert <phase-1-commit-hash>

# 3. Restart application
make restart

# Note: Any encrypted data will need decryption before rollback
# Run: scripts/rollback_renter_encryption.go
```

### Phase 2 Rollback

```bash
# 1. Rollback migration
goose -dir internal/infrastructure/database/migrations down 20251216000002

# 2. Revert code changes
git revert <phase-2-commit-hash>

# 3. Restart application
make restart

# Note: Files already encrypted remain encrypted
# Decryption still works, only new uploads affected
```

### Phase 3 Rollback

```bash
# 1. Revert import processor changes
git revert <phase-3-commit-hash>

# 2. Restart application
make restart

# Note: Data imported with identity columns remains
# Only affects future imports
```

---

## Dependencies

### External Dependencies

| Dependency | Version | Status |
|------------|---------|--------|
| FieldEncryptor | Existing | Available |
| DocumentEncryptor | Existing | Available |
| Vault KeyProvider | Existing | Available |
| Audit Service | Existing | Available |

### Internal Dependencies

| Module | Dependency | Status |
|--------|------------|--------|
| Renter Sensitive Data | FieldEncryptor | Available |
| Renter Sensitive Data | RenterProfileRepository | Available |
| File Security | EncryptedFileService | Available |
| Import Processors | FieldEncryptor | Available |

---

## Related Documents

- [Identity Document Management Proposal](../../../proposals/security/identity-document-management-proposal.md)
- [Sensitive Data Protection Implementation Plan](./sensitive-data-protection-implementation-plan.md)
- [File Module README](../../../../internal/modules/files/README.md)
- [API Guidelines](../../../../CLAUDE-API-GUIDELINES.md)
