# Identity Document Management - Proposal

**Status**: Shipped — code-verified 2026-08-08 (see docs/BACKLOG.md §B).
**Created**: 2024-12-16
**Author**: Security Architecture Team
**Stakeholders**: Product, Legal, Compliance, Engineering

---

## Revision History

| Date | Change |
|------|--------|
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Draft"). Evidence: migration 20251216000001_add_renter_identity_encryption.sql, /:id/identity/full endpoint, commit a12ce09e. Tracked in docs/BACKLOG.md §B. |

## Executive Summary

This proposal outlines three alternative approaches for securely capturing, storing, and retrieving official identification documents (national ID, passport, etc.) for owners and renters in MAAGI. Each alternative balances security, compliance, cost, and operational complexity differently.

---

## Requirements

### Functional Requirements

1. **Capture Identity Information**
   - Support multiple ID types: National ID (CNI), Passport, Driver's License, Residence Permit
   - Store ID number with metadata (issuing country, issue date, expiry date)
   - Attach scanned copy of the document (image/PDF)
   - Support for both owners and renters

2. **Bulk Import**
   - Import owners/renters with identity data via CSV/Excel
   - Upload document images in batch (ZIP archive)
   - Validation and error reporting
   - Resume capability for failed imports

3. **Secure Retrieval**
   - Role-based access (agency_admin, finance_manager can view full data)
   - Masked view for other roles (show last 4 characters only)
   - Audit trail for all access attempts
   - Time-limited access URLs for documents

### Non-Functional Requirements

| Requirement | Target |
|-------------|--------|
| Encryption at rest | AES-256 |
| Encryption in transit | TLS 1.3 |
| Data retention | Configurable (default: 7 years per OHADA regulations) |
| Access logging | 100% of access attempts |
| Document size limit | 10MB per document |
| Bulk import size | Up to 1,000 records per batch |
| GDPR/RGPD compliance | Required |

---

## Alternative 1: Integrated Encrypted Storage (Recommended)

### Overview

Extend the existing `rental.renter_profiles` table to match the encryption pattern already implemented for `owner.owners`. Leverage existing encryption infrastructure (Vault, FieldEncryptor, DocumentEncryptor) and enhance the existing file upload system with security classification.

**Current Implementation Status:**

| Component | Status | Implementation Details |
|-----------|--------|------------------------|
| **Owner Identity Encryption** | ✅ **Done** | Migration `20251214000002`: `passport_number_encrypted`, `national_id_encrypted`, `tax_id_encrypted`, `identity_key_version`, `data_encryption_status` |
| **File Encryption Schema** | ✅ **Done** | Migration `20251214000003`: `is_encrypted`, `encryption_iv`, `encryption_key_version`, `encryption_algorithm`, `original_file_size` |
| **File Category Enum** | ✅ **Done** | `owner_document`, `tenant_document`, `financial_document`, `contract_document`, `legal_document`, `user_document`, `lease_document` |
| **EncryptedFileService** | ✅ **Done** | `UploadFileWithEncryption()`, `DownloadFileDecrypted()` with AES-256-CTR |
| **Category Auto-Encryption** | ✅ **Done** | `File.RequiresEncryption()` returns true for sensitive categories |
| **Renter Identity Encryption** | ❌ **Gap** | `rental.renter_profiles` only has plaintext `id_type`, `id_number` |
| **Security Classification Override** | ⚠️ **Partial** | Categories have defaults via `RequiresEncryption()`, but no explicit `security_classification` column or user override in upload API |

**Remaining Work**:
1. Add encrypted identity columns to `rental.renter_profiles` matching `owner.owners` pattern
2. (Optional) Add `security_classification` column to files table for explicit override capability

### Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                        MAAGI Backend                            │
├─────────────────────────────────────────────────────────────────┤
│  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐      │
│  │ Owner/Renter │    │ Field        │    │ File         │      │
│  │ Service      │───▶│ Encryptor    │    │ Service      │      │
│  └──────────────┘    └──────────────┘    └──────────────┘      │
│         │                   │                    │              │
│         ▼                   ▼                    ▼              │
│  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐      │
│  │ PostgreSQL   │    │ Vault        │    │ S3/Garage    │      │
│  │ (extended    │    │ (key mgmt)   │    │ (auto-encrypt│      │
│  │  tables)     │    │              │    │  by category)│      │
│  └──────────────┘    └──────────────┘    └──────────────┘      │
└─────────────────────────────────────────────────────────────────┘
```

### Data Model - Extend Renter Profiles (Owners Already Done)

The `owner.owners` table **already has** encrypted identity columns from migration `20251214000002_sensitive_data_encryption.sql`. We need to add the same pattern to `rental.renter_profiles`.

```sql
-- ============================================================================
-- OWNER TABLE: Already implemented (reference only)
-- Migration: 20251214000002_sensitive_data_encryption.sql
-- ============================================================================
-- owner.owners already has these columns:
--   - identity_document JSONB (original schema)
--   - passport_number_encrypted BYTEA
--   - national_id_encrypted BYTEA
--   - tax_id_encrypted BYTEA
--   - identity_key_version INTEGER
--   - data_encryption_status VARCHAR(20)

-- ============================================================================
-- RENTER TABLE: Needs encryption columns added
-- New migration: 202XXXXX_add_renter_identity_encryption.sql
-- ============================================================================
-- Extend rental.renter_profiles to match owner.owners pattern
-- Existing columns: id_type VARCHAR(50), id_number VARCHAR(100), id_expiry_date DATE

ALTER TABLE rental.renter_profiles
    -- Add encrypted identity columns (matching owner.owners pattern)
    ADD COLUMN IF NOT EXISTS passport_number_encrypted BYTEA,
    ADD COLUMN IF NOT EXISTS national_id_encrypted BYTEA,
    ADD COLUMN IF NOT EXISTS identity_key_version INTEGER,
    ADD COLUMN IF NOT EXISTS data_encryption_status VARCHAR(20) DEFAULT 'plaintext',

    -- Add identity document metadata (if not present)
    ADD COLUMN IF NOT EXISTS id_issuing_country VARCHAR(3),  -- ISO 3166-1 alpha-3
    ADD COLUMN IF NOT EXISTS id_issue_date DATE,

    -- Add verification tracking
    ADD COLUMN IF NOT EXISTS id_verification_status VARCHAR(20) DEFAULT 'pending',
    ADD COLUMN IF NOT EXISTS id_verified_by UUID,
    ADD COLUMN IF NOT EXISTS id_verified_at TIMESTAMP WITH TIME ZONE;

-- Add index for key version (for key rotation queries)
CREATE INDEX IF NOT EXISTS idx_renter_profiles_identity_key_version
    ON rental.renter_profiles (identity_key_version)
    WHERE identity_key_version IS NOT NULL;

-- Add index for expiry monitoring
CREATE INDEX IF NOT EXISTS idx_renter_profiles_id_expiry
    ON rental.renter_profiles(id_expiry_date)
    WHERE id_expiry_date IS NOT NULL AND status != 'blacklisted';

-- Column comments
COMMENT ON COLUMN rental.renter_profiles.passport_number_encrypted
    IS 'AES-256-GCM encrypted passport number stored as JSON (matches owner.owners pattern).';

COMMENT ON COLUMN rental.renter_profiles.national_id_encrypted
    IS 'AES-256-GCM encrypted national ID number stored as JSON (matches owner.owners pattern).';

COMMENT ON COLUMN rental.renter_profiles.identity_key_version
    IS 'Key version used for identity field encryption (supports key rotation). NULL indicates plaintext.';
```

**Note**: The existing `id_number` column in `rental.renter_profiles` will be deprecated once data is migrated to encrypted columns.

### File Security Model (Mostly Implemented)

The file encryption infrastructure is **already implemented**. The `files.files` table has:

```sql
-- ✅ ALREADY IMPLEMENTED (migration 20251214000003):
-- files.files table has these columns:
--   is_encrypted BOOLEAN DEFAULT false
--   encryption_iv TEXT
--   encryption_key_version INTEGER
--   encryption_algorithm TEXT  -- e.g., 'AES-256-CTR'
--   original_file_size BIGINT

-- ✅ ALREADY IMPLEMENTED: File categories (enum in schema)
-- Sensitive categories that trigger auto-encryption:
--   'owner_document', 'tenant_document', 'financial_document',
--   'contract_document', 'legal_document', 'user_document', 'lease_document'
```

**Optional Enhancement** (if explicit classification needed):

```sql
-- OPTIONAL: Add explicit security classification column for user override
ALTER TABLE files.files ADD COLUMN IF NOT EXISTS
    security_classification VARCHAR(20) DEFAULT 'standard'; -- standard, sensitive, highly_sensitive

-- This would allow users to explicitly set classification beyond category defaults
```

### File Security Classification System (Already Implemented)

The encryption decision is **already implemented** in `internal/modules/files/domain/file.go`:

```go
// ✅ ALREADY IMPLEMENTED: File.RequiresEncryption() method
// Located in: internal/modules/files/domain/file.go:466-477

func (f *File) RequiresEncryption() bool {
    sensitiveCategories := map[FileCategory]bool{
        FileCategoryOwnerDocument:     true,
        FileCategoryTenantDocument:    true,
        FileCategoryFinancialDocument: true,
        FileCategoryContractDocument:  true,
        FileCategoryLegalDocument:     true,
        FileCategoryUserDocument:      true,
        FileCategoryLeaseDocument:     true,
    }
    return sensitiveCategories[f.FileCategory]
}

// ✅ ALREADY IMPLEMENTED: Encryption helper
func (f *File) NeedsEncryption() bool {
    return f.RequiresEncryption() && !f.IsEncrypted
}
```

**EncryptedFileService** (already implemented in `encrypted_file_service.go`):
- `UploadFileWithEncryption()` - Auto-encrypts if `encryption.ShouldEncryptDocument(category)` returns true
- `DownloadFileDecrypted()` - Auto-decrypts encrypted files on download
- Uses `DocumentEncryptor` with AES-256-CTR algorithm

**Optional Enhancement** (if explicit user override needed):

```go
// OPTIONAL: Additional classification types and user override
type SecurityClassification string

const (
    Standard        SecurityClassification = "standard"
    Sensitive       SecurityClassification = "sensitive"
    HighlySensitive SecurityClassification = "highly_sensitive"
)

// Mapping for additional categories beyond current implementation
var AdditionalSecurityDefaults = map[string]SecurityClassification{
    "identity_document":     HighlySensitive,  // CNI, Passport scans
    "passport":              HighlySensitive,
    "national_id":           HighlySensitive,
    "bank_statement":        HighlySensitive,
    // Current file_category enum already covers most sensitive types
}
```

### File Upload API Enhancement

```go
// Enhanced file upload request
type FileUploadRequest struct {
    File        multipart.File `form:"file"`
    Category    string         `form:"category" binding:"required"`
    EntityType  string         `form:"entity_type"` // owner, renter_profile, property, etc.
    EntityID    string         `form:"entity_id"`

    // Security override (optional - defaults based on category)
    SecurityClassification *string `form:"security_classification"` // User can override default
    ForceEncrypt           *bool   `form:"force_encrypt"`           // Force encryption regardless of category
}

// Response includes security info
type FileUploadResponse struct {
    ID                     string `json:"id"`
    Filename               string `json:"filename"`
    Category               string `json:"category"`
    SecurityClassification string `json:"security_classification"`
    IsEncrypted            bool   `json:"is_encrypted"`
    // ... other fields
}
```

### API Endpoints

```
# Owner/Renter identity info (extends existing endpoints)
PATCH  /api/v1/owners/{id}                    # Update including identity fields
GET    /api/v1/owners/{id}                    # Returns masked identity info
GET    /api/v1/owners/{id}/full               # Returns full identity info (elevated)

PATCH  /api/v1/renter-profiles/{id}           # Update including identity fields
GET    /api/v1/renter-profiles/{id}           # Returns masked identity info
GET    /api/v1/renter-profiles/{id}/full      # Returns full identity info (elevated)

# File upload with security classification (enhanced existing endpoint)
POST   /api/v1/files/upload                   # Enhanced with security_classification param
GET    /api/v1/files/{id}                     # Metadata (classification visible)
GET    /api/v1/files/{id}/download            # Pre-signed URL (decrypts if encrypted)

# Bulk Import (enhanced existing endpoints)
POST   /api/v1/import/owners                  # Now supports identity columns (appended)
POST   /api/v1/import/renter-profiles         # Now supports identity columns (appended)
GET    /api/v1/import/jobs/{jobId}/status
```

### Bulk Import Format

The identity columns are **appended as optional fields** to the existing import template format, ensuring backward compatibility. Existing CSV files without identity columns will continue to work.

**Owner CSV Format (Enhanced):**

Existing columns remain unchanged. New optional columns are appended at the end:

```csv
# EXISTING REQUIRED COLUMNS (unchanged)
email,first_name,last_name,owner_type,company_name,manager_name,phone,secondary_phone,address_street,address_city,address_postal_code,address_country,
# NEW OPTIONAL COLUMNS (appended at end) ↓
id_document_type,id_number,id_issuing_country,id_issue_date,id_expiry_date,id_document_file

# Example rows:
john.owner@example.com,John,Smith,individual,,,+1-555-0123,,123 Main Street,New York,10001,USA,national_id,CI123456789,CIV,2020-01-15,2028-12-31,john_smith_cni.pdf
contact@holdings.com,,,company,ABC Property Holdings Inc.,Jane Manager,+1-555-0456,,456 Corporate Blvd,Boston,02101,USA,,,,,,
marie.kone@example.com,Marie,Koné,individual,,,+225070000002,,15 Rue Liberté,Abidjan,,CIV,passport,P987654321,CIV,2022-06-01,2032-06-01,marie_kone_passport.jpg
```

**Note**: Identity columns are optional. If omitted, owner is created without identity info (can be added later via UI).

**Renter Profile CSV Format (Enhanced):**

Existing `rental.renter_profiles` already has `id_type` (mapped as `government_id_type`), `id_number` (mapped as `government_id`), `id_expiry_date`. New columns for encryption and verification are appended:

```csv
# EXISTING COLUMNS (renter_profiles)
first_name,last_name,email,phone,secondary_phone,government_id_type,government_id,id_expiry_date,date_of_birth,...
# NEW OPTIONAL COLUMNS (appended at end) ↓
id_issuing_country,id_issue_date,id_document_file

# Example row:
Alice,Dupont,alice@example.com,+221771234567,,national_id,SN123456789,2028-12-31,1990-05-15,...,SEN,2020-01-15,alice_dupont_cni.pdf
```

**ZIP Structure for Document Import:**
```
import_owners_2024.zip
├── owners.csv
├── documents/                    # Optional directory for ID scans
│   ├── john_smith_cni.pdf       # Filenames match id_document_file column
│   └── marie_kone_passport.jpg
```

**Backward Compatibility:**
- Existing CSV files without identity columns will import successfully
- The `id_document_file` column only works when a ZIP archive is uploaded
- If uploading just a CSV (no ZIP), identity documents must be added later via UI

### Pros & Cons

| Pros | Cons |
|------|------|
| Uses existing infrastructure (Vault, S3, encryption) | More complex key management |
| Full control over data | Higher storage costs |
| Faster retrieval (no external API calls) | Responsible for security compliance |
| Works offline | Need to handle document OCR/validation |
| Easy audit trail integration | |

### Cost Estimate

| Item | Monthly Cost |
|------|--------------|
| Additional S3 storage (est. 100GB) | ~$2.30 |
| Vault (already deployed) | $0 |
| PostgreSQL (additional columns) | Minimal |
| **Total** | **~$3/month** |

### File Upload Workflow

```
┌─────────────────────────────────────────────────────────────────┐
│                    File Upload with Security                     │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  1. User uploads file with category (e.g., "national_id")       │
│                         │                                        │
│                         ▼                                        │
│  2. System looks up default security for category               │
│     ┌─────────────────────────────────────────┐                 │
│     │ "national_id" → HighlySensitive         │                 │
│     │ "lease_contract" → Sensitive            │                 │
│     │ "property_photo" → Standard             │                 │
│     └─────────────────────────────────────────┘                 │
│                         │                                        │
│                         ▼                                        │
│  3. User can override? (optional force_encrypt param)           │
│     - Upgrade: Standard → Sensitive ✓                           │
│     - Downgrade: HighlySensitive → Standard ✗ (blocked)         │
│                         │                                        │
│                         ▼                                        │
│  4. If Sensitive or HighlySensitive:                            │
│     - Encrypt file with DocumentEncryptor                       │
│     - Store encryption_key_version                              │
│     - Set encryption_status = 'encrypted'                       │
│                         │                                        │
│                         ▼                                        │
│  5. Upload to S3/Garage                                         │
│     - Encrypted files stored with .enc extension                │
│     - Metadata includes security_classification                 │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

### File Download Workflow

```
┌─────────────────────────────────────────────────────────────────┐
│                   Secure File Download                           │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  1. User requests file download                                 │
│                         │                                        │
│                         ▼                                        │
│  2. Check user permissions                                      │
│     - HighlySensitive: agency_admin, finance_manager only       │
│     - Sensitive: agency roles + owner/tenant (own files)        │
│     - Standard: any authenticated user with entity access       │
│                         │                                        │
│                         ▼                                        │
│  3. Log access to audit trail                                   │
│     - HighlySensitive: full audit with justification            │
│     - Sensitive: standard audit                                 │
│     - Standard: minimal logging                                 │
│                         │                                        │
│                         ▼                                        │
│  4. If encrypted:                                               │
│     - Generate time-limited decryption URL (15 min)             │
│     - OR stream-decrypt on the fly                              │
│                         │                                        │
│                         ▼                                        │
│  5. Return pre-signed URL or decrypted stream                   │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

### Implementation Effort

- Backend (extend entities + file security): 2 weeks
- Frontend (upload UI + security indicators): 1 week
- Testing: 1 week
- **Total: 3-4 weeks**

---

## Alternative 2: Third-Party Identity Verification Service

### Overview

Use a specialized identity verification service (Jumio, Onfido, Veriff, or regional providers like Smile Identity for Africa) to handle document capture, verification, and storage.

### Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                        MAAGI Backend                            │
├─────────────────────────────────────────────────────────────────┤
│  ┌──────────────┐                        ┌──────────────┐      │
│  │ Identity     │◀──── Webhooks ────────│ Identity     │      │
│  │ Service      │                        │ Provider     │      │
│  │ (adapter)    │───── API Calls ───────▶│ (Onfido/     │      │
│  └──────────────┘                        │  Jumio/etc)  │      │
│         │                                └──────────────┘      │
│         ▼                                       │              │
│  ┌──────────────┐                              │              │
│  │ PostgreSQL   │◀────── Reference IDs ────────┘              │
│  │ (metadata    │                                              │
│  │  only)       │       Documents stored by provider           │
│  └──────────────┘                                              │
└─────────────────────────────────────────────────────────────────┘
```

### Data Model

```sql
-- Minimal local storage - just references
CREATE TABLE owner.identity_verifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.tenants(id),

    entity_type VARCHAR(20) NOT NULL,
    entity_id UUID NOT NULL,

    -- Provider reference (no PII stored locally)
    provider VARCHAR(50) NOT NULL, -- 'onfido', 'jumio', 'smile_identity'
    provider_reference_id VARCHAR(255) NOT NULL,
    provider_applicant_id VARCHAR(255),

    -- Verification result (no actual ID numbers)
    document_type VARCHAR(50),
    issuing_country VARCHAR(3),
    verification_status VARCHAR(20) DEFAULT 'pending',
    verification_result JSONB, -- Provider's verification report (sanitized)

    -- Expiry tracking
    document_expiry_date DATE,

    -- Audit
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    UNIQUE(provider, provider_reference_id)
);
```

### Provider Comparison

| Provider | African Coverage | Cost/Check | Features |
|----------|-----------------|------------|----------|
| **Smile Identity** | Excellent (40+ countries) | $0.50-2.00 | KYC, document, biometric |
| Onfido | Limited | $2.00-5.00 | Global coverage, AI-powered |
| Jumio | Limited | $3.00-8.00 | Enterprise-grade |
| Veriff | Moderate | $1.50-4.00 | Real-time verification |

### Bulk Import Approach

For bulk imports, the third-party service approach requires:

1. **Batch API Submission**: Submit documents in batches to provider
2. **Async Processing**: Provider processes and returns results via webhooks
3. **Status Tracking**: Track each record's verification status

```
POST /api/v1/import/owners/with-identity
  ├── Parse CSV
  ├── Create owner records locally
  ├── For each owner with ID document:
  │     └── Submit to identity provider API
  ├── Store provider reference IDs
  └── Return job ID for status tracking

Webhook: /api/v1/webhooks/identity-provider
  ├── Receive verification result
  ├── Update local verification status
  └── Trigger notifications if needed
```

### Pros & Cons

| Pros | Cons |
|------|------|
| Professional verification (fraud detection) | Per-verification cost |
| Reduced liability (provider stores PII) | Dependency on external service |
| Built-in OCR and validation | May not cover all African ID types |
| Compliance handled by provider | Latency for verification |
| Less development effort | Bulk import more complex (async) |

### Cost Estimate

| Item | Monthly Cost (500 verifications) |
|------|----------------------------------|
| Smile Identity (@ $1/check) | ~$500 |
| API integration maintenance | $0 |
| **Total** | **~$500/month** |

### Implementation Effort

- Backend (adapter): 1-2 weeks
- Frontend (SDK integration): 1 week
- Testing: 1 week
- **Total: 3-4 weeks**

---

## Alternative 3: Hybrid Approach

### Overview

Combine local encrypted storage for data with optional third-party verification. Store documents locally but use a verification service for authentication when required.

### Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                        MAAGI Backend                            │
├─────────────────────────────────────────────────────────────────┤
│  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐      │
│  │ Identity     │───▶│ Local        │    │ Verification │      │
│  │ Service      │    │ Storage      │    │ Service      │      │
│  │              │    │ (encrypted)  │    │ (optional)   │      │
│  └──────────────┘    └──────────────┘    └──────────────┘      │
│         │                   │                    │              │
│         ▼                   ▼                    ▼              │
│  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐      │
│  │ PostgreSQL   │    │ S3/Garage    │    │ Smile ID /   │      │
│  │              │    │              │    │ Onfido       │      │
│  └──────────────┘    └──────────────┘    └──────────────┘      │
└─────────────────────────────────────────────────────────────────┘
```

### Workflow

```
┌─────────────────────────────────────────────────────────────────┐
│                    Identity Document Workflow                    │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  1. CAPTURE                                                     │
│     ├── User uploads ID document                                │
│     ├── Extract metadata (type, country)                        │
│     └── Store encrypted locally                                 │
│                                                                  │
│  2. VERIFICATION (Optional - triggered by policy)              │
│     ├── High-value owner (>5 properties) → Auto-verify         │
│     ├── Suspicious patterns → Manual review                     │
│     └── Standard owner → Skip verification                      │
│                                                                  │
│  3. RETRIEVAL                                                   │
│     ├── Masked view (default)                                   │
│     ├── Full view (elevated permission + audit)                 │
│     └── Document download (time-limited URL)                    │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

### Verification Policy Configuration

```yaml
# configs/identity_verification_policy.yaml
verification_policies:
  owner:
    # When to trigger third-party verification
    auto_verify:
      - property_count >= 5
      - total_rent_value >= 10000000  # 10M XOF

    manual_review:
      - document_quality_score < 70
      - country_risk_score >= 7

    skip_verification:
      - default

  renter_profile:
    auto_verify:
      - monthly_rent >= 500000  # 500K XOF (contract registration threshold)

    manual_review:
      - previous_eviction_flag = true

    skip_verification:
      - default

providers:
  primary: smile_identity
  fallback: manual
```

### Bulk Import with Verification

```
POST /api/v1/import/owners/with-identity?verify=true

Request:
{
  "file": "import.zip",
  "options": {
    "verify_identities": true,       // Trigger verification
    "verification_policy": "auto",   // Use policy rules
    "on_verification_failure": "flag" // flag, reject, or skip
  }
}

Response:
{
  "job_id": "job_123",
  "total_records": 100,
  "immediate_results": {
    "parsed": 100,
    "created": 95,
    "failed": 5
  },
  "pending_verifications": 12,
  "status_url": "/api/v1/import/jobs/job_123/status"
}
```

### Pros & Cons

| Pros | Cons |
|------|------|
| Flexibility (verify when needed) | More complex architecture |
| Cost-effective (pay only for verifications) | Two systems to maintain |
| Full data control | Policy management overhead |
| Offline capability with local storage | |
| Professional verification when required | |

### Cost Estimate

| Item | Monthly Cost |
|------|--------------|
| S3 storage | ~$3 |
| Verification (100 high-value @ $1) | ~$100 |
| **Total** | **~$103/month** |

### Implementation Effort

- Backend (full): 3-4 weeks
- Frontend: 1-2 weeks
- Testing: 1 week
- **Total: 5-7 weeks**

---

## Comparison Matrix

| Criterion | Alt 1: Integrated | Alt 2: Third-Party | Alt 3: Hybrid |
|-----------|-------------------|--------------------| --------------|
| **Security** | High (self-managed) | High (provider-managed) | High |
| **Compliance** | Self-responsible | Provider-assisted | Mixed |
| **Cost (500 users)** | ~$3/mo | ~$500/mo | ~$100/mo |
| **Implementation** | 3-4 weeks | 3-4 weeks | 5-7 weeks |
| **Schema Changes** | Minimal (extend existing) | None (metadata only) | Mixed |
| **Verification Quality** | Manual | AI-powered | Policy-based |
| **Offline Support** | Yes | No | Partial |
| **Bulk Import** | Native | Async/Complex | Native + Async |
| **African ID Coverage** | Manual entry | Excellent (Smile ID) | Configurable |
| **Fraud Detection** | None | Built-in | Optional |
| **File Security** | Generic (any file type) | Identity docs only | Generic + verification |

---

## Recommendation

### For MAAGI's Context (West African Real Estate)

**Recommended: Alternative 1 (Integrated Encrypted Storage)** with the following rationale:

1. **Simplicity**: Extends existing tables rather than creating new ones. Leverages existing encryption infrastructure.

2. **Generic File Security**: The file security classification system benefits ALL file types, not just identity documents:
   - Lease contracts, bank statements, tax documents all get appropriate security
   - Users can opt-in to encryption for any file
   - Sensible defaults reduce configuration burden

3. **African Market Reality**:
   - Not all clients have formal ID (Attestation Villageoise supported)
   - Manual verification is often sufficient for real estate transactions
   - No dependency on external services that may not cover local document types

4. **Cost Efficiency**: ~$3/month vs $500+/month for third-party services.

5. **Bulk Import**: Native support with existing import infrastructure.

**Consider Alternative 3 (Hybrid)** if:
- You later need automated fraud detection for high-value transactions
- Regulatory requirements mandate third-party verification
- Scale reaches thousands of verifications per month

### Implementation Phases (Updated with Current Status)

```
Phase 1: Database & Entity Changes
├── ✅ DONE: owner.owners encrypted columns (migration 20251214000002)
│   └── passport_number_encrypted, national_id_encrypted, tax_id_encrypted
├── ✅ DONE: files.files encryption columns (migration 20251214000003)
│   └── is_encrypted, encryption_iv, encryption_key_version, encryption_algorithm
├── ❌ TODO: Add encryption columns to rental.renter_profiles
│   └── Add passport_number_encrypted, national_id_encrypted, identity_key_version
│   └── Match existing owner.owners pattern for consistency
├── ❌ TODO: Update RenterProfile domain entity with encrypted fields
│   └── Follow OwnerIdentityData pattern from owner/domain/encrypted_entities.go
├── ❌ TODO: Update Renter DTOs with masked/full identity views
└── ❌ TODO: Add /full endpoint for renter identity data

Phase 2: File Security System
├── ✅ DONE: File.RequiresEncryption() category-based detection
├── ✅ DONE: EncryptedFileService.UploadFileWithEncryption()
├── ✅ DONE: EncryptedFileService.DownloadFileDecrypted()
├── ✅ DONE: DocumentEncryptor with AES-256-CTR
├── ⚠️ OPTIONAL: Add security_classification column for explicit override
└── ⚠️ OPTIONAL: Add force_encrypt parameter to upload API

Phase 3: Bulk Import Enhancement
├── ❌ TODO: Append optional identity columns to owner CSV template
├── ❌ TODO: Append optional identity columns to renter CSV template
├── ❌ TODO: Handle identity document files in ZIP uploads
├── ❌ TODO: Validation for ID numbers by country
└── ❌ TODO: Error reporting for invalid documents

Phase 4: Testing & Documentation
├── ✅ DONE: File encryption/decryption tested (see encrypted_file_service.go)
├── ❌ TODO: Unit tests for renter identity encryption
├── ❌ TODO: E2E tests for bulk import with identity
├── ❌ TODO: API documentation updates
└── ❌ TODO: User guide for identity management
```

**Estimated Remaining Effort:**
- Renter identity encryption (Phase 1 remaining): ~3-4 days
- Bulk import enhancement (Phase 3): ~3-4 days
- Testing & documentation (Phase 4): ~2-3 days
- **Total remaining: ~1.5-2 weeks**

---

## Security Considerations

### Data Classification

| Field | Classification | Encryption | Access |
|-------|---------------|------------|--------|
| ID Number | HIGHLY_SENSITIVE | AES-256-GCM | agency_admin, finance_manager |
| Document Image | HIGHLY_SENSITIVE | AES-256-CTR (streaming) | agency_admin, finance_manager |
| Document Type | INTERNAL | None | All authenticated |
| Expiry Date | INTERNAL | None | All authenticated |
| Verification Status | INTERNAL | None | All authenticated |

### Access Control Matrix

| Role | View Masked | View Full | Upload | Delete | Verify |
|------|-------------|-----------|--------|--------|--------|
| Platform Admin | No | No | No | No | No |
| Agency Admin | Yes | Yes | Yes | Yes | Yes |
| Agency Manager | Yes | Yes | Yes | No | Yes |
| Finance Manager | Yes | Yes | No | No | No |
| Property Manager | Yes | No | Yes | No | No |
| Owner (own data) | Yes | Yes | Yes | No | No |
| Tenant/Renter (own data) | Yes | Yes | Yes | No | No |

### Audit Requirements

All access to identity documents must be logged:

```json
{
  "event_type": "SENSITIVE_DATA_ACCESS",
  "resource_type": "identity_document",
  "resource_id": "doc_123",
  "entity_type": "owner",
  "entity_id": "owner_456",
  "action": "view_full",
  "user_id": "user_789",
  "tenant_id": "tenant_abc",
  "access_level": "full",
  "fields_accessed": ["id_number", "document_image"],
  "justification": "lease_agreement_preparation",
  "ip_address": "192.168.1.100",
  "user_agent": "Mozilla/5.0...",
  "timestamp": "2024-12-16T10:30:00Z"
}
```

---

## Next Steps

1. **Review & Approval**: Stakeholder review of this proposal
2. **Alternative Selection**: Choose preferred approach
3. **Detailed Design**: Create technical design document
4. **Implementation**: Follow phased approach
5. **Security Review**: Penetration testing before production

---

## Appendix A: Code Changes (Current Status)

```
# Implementation Status by File

internal/modules/owner/domain/
├── owner.go                      # ✅ Has identity_document JSONB
└── encrypted_entities.go         # ✅ Has OwnerIdentityData, OwnerSensitiveData structs

internal/modules/rental/domain/
└── renter_profile.go             # ❌ TODO: Add encrypted identity fields
    # Has: id_type (GovernmentIDType), id_number (GovernmentID), id_expiry_date
    # Missing: passport_number_encrypted, national_id_encrypted, identity_key_version

internal/modules/files/
├── domain/
│   └── file.go                   # ✅ Has IsEncrypted, EncryptionIV, EncryptionKeyVersion
│                                 # ✅ Has RequiresEncryption(), NeedsEncryption()
│                                 # ✅ Has SetEncryptionMetadata(), GetEncryptionMetadata()
├── application/services/
│   ├── secure_file_service.go    # ✅ Base file service with validation
│   └── encrypted_file_service.go # ✅ UploadFileWithEncryption(), DownloadFileDecrypted()
└── README.md                     # ✅ Comprehensive documentation

internal/shared/infrastructure/encryption/
├── field_encryptor.go            # ✅ For database field encryption
└── document_encryptor.go         # ✅ For file content encryption (AES-256-CTR)

internal/modules/owner/application/services/
├── sensitive_data_service.go     # ✅ Role-based access to sensitive owner data
└── sensitive_data_dto.go         # ✅ Masked/full response DTOs

# Migrations
internal/infrastructure/database/migrations/
├── 20251214000002_sensitive_data_encryption.sql  # ✅ Owner encrypted columns
├── 20251214000003_file_encryption_metadata.sql   # ✅ File encryption columns
└── 202XXXXX_add_renter_identity_encryption.sql   # ❌ TODO: Create this migration
```

### Key Code Changes

**✅ ALREADY IMPLEMENTED - Owner Identity Encryption:**

```go
// internal/modules/owner/domain/encrypted_entities.go
// Owner identity data is already handled with encrypted fields

type OwnerIdentityData struct {
    PassportNumber  string // Decrypted on read
    NationalID      string // Decrypted on read
    TaxID           string // Decrypted on read
}

type OwnerSensitiveData struct {
    // Contains full and masked versions for role-based access
}
```

**✅ ALREADY IMPLEMENTED - File Encryption:**

```go
// internal/modules/files/domain/file.go:66-71
type File struct {
    // ... other fields ...

    // Encryption metadata (for sensitive documents)
    IsEncrypted          bool    `json:"is_encrypted" gorm:"default:false"`
    EncryptionIV         *string `json:"encryption_iv,omitempty"`
    EncryptionKeyVersion *int    `json:"encryption_key_version,omitempty"`
    EncryptionAlgorithm  *string `json:"encryption_algorithm,omitempty"`   // e.g., "AES-256-CTR"
    OriginalFileSize     *int64  `json:"original_file_size,omitempty"`
}

// internal/modules/files/domain/file.go:466-477
func (f *File) RequiresEncryption() bool {
    sensitiveCategories := map[FileCategory]bool{
        FileCategoryOwnerDocument:     true,
        FileCategoryTenantDocument:    true,
        FileCategoryFinancialDocument: true,
        FileCategoryContractDocument:  true,
        FileCategoryLegalDocument:     true,
        FileCategoryUserDocument:      true,
        FileCategoryLeaseDocument:     true,
    }
    return sensitiveCategories[f.FileCategory]
}
```

**❌ TODO - Renter Identity Encryption:**

```go
// internal/modules/rental/domain/renter_profile.go
// Need to add these fields to match owner pattern:

type RenterProfile struct {
    // ... existing fields ...

    // Current plaintext fields (to be deprecated):
    GovernmentIDType string    `json:"government_id_type" gorm:"column:id_type"`
    GovernmentID     string    `json:"-" gorm:"column:id_number"`  // Should be hidden
    IDExpiryDate     time.Time `json:"id_expiry_date" gorm:"column:id_expiry_date"`

    // TODO: Add encrypted fields (matching owner.owners pattern):
    PassportNumberEncrypted []byte `json:"-" gorm:"column:passport_number_encrypted"`
    NationalIDEncrypted     []byte `json:"-" gorm:"column:national_id_encrypted"`
    IdentityKeyVersion      *int   `json:"-" gorm:"column:identity_key_version"`
    DataEncryptionStatus    string `json:"-" gorm:"column:data_encryption_status;default:'plaintext'"`

    // TODO: Add metadata fields:
    IDIssuingCountry        string     `json:"id_issuing_country" gorm:"column:id_issuing_country"`
    IDIssueDate             *time.Time `json:"id_issue_date" gorm:"column:id_issue_date"`
    IDVerificationStatus    string     `json:"id_verification_status" gorm:"column:id_verification_status;default:'pending'"`
    IDVerifiedBy            *uuid.UUID `json:"-" gorm:"column:id_verified_by"`
    IDVerifiedAt            *time.Time `json:"-" gorm:"column:id_verified_at"`
}
```

## Appendix B: Regional ID Types

| Country | ID Types | Notes |
|---------|----------|-------|
| Ivory Coast (CIV) | CNI, Passport, Attestation Consulaire | CNI most common |
| Senegal (SEN) | CNI, Passport, Carte d'Identité CEDEAO | |
| Mali (MLI) | NINA Card, Passport | NINA is biometric |
| Burkina Faso (BFA) | CNIB, Passport | CNIB is national ID |
| Togo (TGO) | CNI, Passport | |
| Benin (BEN) | CNI, Passport, RAVIP Card | RAVIP is biometric |
