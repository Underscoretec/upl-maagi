# Sensitive Data Protection - Implementation Plan

**Reference Proposal**: [Sensitive Data Protection Proposal](../../../proposals/agency-portal/security/sensitive-data-protection.md)
**Status**: Planning
**Created**: 2024-12-14
**Last Updated**: 2024-12-14
**Owner**: Security Team

## Executive Summary

This implementation plan operationalizes the Sensitive Data Protection proposal, providing detailed technical specifications, code locations, testing requirements, and acceptance criteria for each phase. The implementation protects owner PII (passports, national IDs), banking information, and identity document images.

## Table of Contents

1. [Architecture Overview](#1-architecture-overview)
2. [Phase 1: Foundation](#2-phase-1-foundation)
3. [Phase 2: Document Security](#3-phase-2-document-security)
4. [Phase 3: API Security](#4-phase-3-api-security)
5. [Phase 4: Compliance & Monitoring](#5-phase-4-compliance--monitoring)
6. [Testing Strategy](#6-testing-strategy)
7. [Rollback Procedures](#7-rollback-procedures)
8. [Dependencies](#8-dependencies)

---

## 1. Architecture Overview

### Target Component Structure

```
internal/
├── shared/
│   ├── infrastructure/
│   │   └── encryption/
│   │       ├── field_encryptor.go        # AES-256-GCM field encryption
│   │       ├── document_encryptor.go     # Streaming document encryption
│   │       ├── key_provider.go           # Key management interface
│   │       ├── vault_key_provider.go     # HashiCorp Vault implementation
│   │       ├── local_key_provider.go     # Local/env-based for dev
│   │       └── encryption_test.go        # Unit tests
│   └── domain/
│       └── data_classification.go        # Classification constants
│
├── modules/
│   ├── owner/
│   │   ├── infrastructure/
│   │   │   └── audit/
│   │   │       └── sensitive_data_auditor.go  # PII access auditor
│   │   └── application/
│   │       └── services/
│   │           ├── bank_account_service.go    # Enhanced with encryption
│   │           └── owner_dto_redacted.go      # Masked response DTOs
│   │
│   └── audit/
│       └── application/
│           └── services/
│               └── audit_validator.go         # Extended sensitive fields
│
└── infrastructure/
    └── database/
        └── migrations/
            ├── 20241214000001_sensitive_data_encryption.sql
            └── 20241221000001_remove_plaintext_columns.sql
```

### Key Dependencies

| Component | Technology | Purpose |
|-----------|------------|---------|
| Secrets Management | HashiCorp Vault / AWS Secrets Manager | Store encryption keys |
| Encryption | Go `crypto/aes` + `crypto/cipher` | AES-256-GCM/CTR |
| Audit | Existing `audit_management` schema | Compliance logging |
| Database | PostgreSQL with BYTEA columns | Encrypted storage |

---

## 2. Phase 1: Foundation

**Duration**: 4-6 weeks
**Goal**: Establish encryption infrastructure and field-level encryption for database columns

### Task 1.1: Secrets Manager Setup

**Objective**: Deploy and configure secrets management

**Option A: HashiCorp Vault (Recommended for Production)**

```yaml
# docker/vault/vault-config.hcl
storage "file" {
  path = "/vault/data"
}

listener "tcp" {
  address     = "0.0.0.0:8200"
  tls_disable = 1  # Enable TLS in production
}

api_addr = "http://127.0.0.1:8200"
```

**Option B: Environment-based (Development)**

```bash
# .env.local additions
ENCRYPTION_MASTER_KEY=base64-encoded-32-byte-key
ENCRYPTION_KEY_VERSION=1
```

**Files to Create**:
- `docker/vault/vault-config.hcl` - Vault configuration
- `docker/vault/policies/maagi-policy.hcl` - Access policies
- `scripts/vault-setup.sh` - Initialization script

**Acceptance Criteria**:
- [ ] Vault container runs successfully
- [ ] MAAGI application authenticates to Vault
- [ ] Keys can be stored and retrieved
- [ ] Local development works with env-based keys

---

### Task 1.2: Key Provider Interface

**Objective**: Create abstraction layer for key management

**File**: `internal/shared/infrastructure/encryption/key_provider.go`

```go
package encryption

import (
    "context"
    "time"
)

// KeyProvider defines the interface for encryption key management
type KeyProvider interface {
    // GetCurrentKey returns the active encryption key and its version
    GetCurrentKey() (key []byte, version int, err error)

    // GetKeyByVersion returns a specific key version (for decryption of old data)
    GetKeyByVersion(version int) (key []byte, err error)

    // RotateKey triggers key rotation, returning new version
    RotateKey(ctx context.Context) (newVersion int, err error)

    // GetKeyMetadata returns key info without the key material
    GetKeyMetadata(version int) (*KeyMetadata, error)

    // ListKeyVersions returns all available key versions
    ListKeyVersions(ctx context.Context) ([]KeyMetadata, error)
}

// KeyMetadata contains non-sensitive information about a key
type KeyMetadata struct {
    Version     int
    Algorithm   string    // "AES-256-GCM", "AES-256-CTR"
    CreatedAt   time.Time
    ExpiresAt   *time.Time
    Status      KeyStatus // active, rotated, revoked
    UsageCount  int64     // Number of encryptions performed
}

// KeyStatus represents the lifecycle state of an encryption key
type KeyStatus string

const (
    KeyStatusActive  KeyStatus = "active"
    KeyStatusRotated KeyStatus = "rotated"  // Still valid for decryption
    KeyStatusRevoked KeyStatus = "revoked"  // No longer usable
)
```

**Implementations to Create**:
- `vault_key_provider.go` - Production Vault implementation
- `local_key_provider.go` - Development/testing implementation

**Acceptance Criteria**:
- [ ] Interface compiles and is documented
- [ ] Vault implementation connects and retrieves keys
- [ ] Local implementation works for development
- [ ] Unit tests pass for both implementations

---

### Task 1.3: Field Encryptor Service

**Objective**: Implement AES-256-GCM encryption for database fields

**File**: `internal/shared/infrastructure/encryption/field_encryptor.go`

```go
package encryption

import (
    "crypto/aes"
    "crypto/cipher"
    "crypto/rand"
    "encoding/json"
    "fmt"
    "io"

    "maagi/internal/shared/domain"
)

// FieldEncryptor provides field-level encryption using AES-256-GCM
type FieldEncryptor struct {
    keyProvider KeyProvider
    logger      domain.Logger
}

// EncryptedField represents an encrypted value with metadata
type EncryptedField struct {
    Ciphertext []byte `json:"ct"`  // Encrypted data
    Nonce      []byte `json:"n"`   // GCM nonce
    KeyVersion int    `json:"kv"`  // Key version used
}

// NewFieldEncryptor creates a new field encryptor
func NewFieldEncryptor(keyProvider KeyProvider, logger domain.Logger) *FieldEncryptor {
    return &FieldEncryptor{
        keyProvider: keyProvider,
        logger:      logger,
    }
}

// Encrypt encrypts a plaintext string and returns encrypted field data
func (e *FieldEncryptor) Encrypt(plaintext string) (*EncryptedField, error) {
    if plaintext == "" {
        return nil, nil // Don't encrypt empty values
    }

    key, version, err := e.keyProvider.GetCurrentKey()
    if err != nil {
        return nil, fmt.Errorf("failed to get encryption key: %w", err)
    }

    block, err := aes.NewCipher(key)
    if err != nil {
        return nil, fmt.Errorf("failed to create cipher: %w", err)
    }

    gcm, err := cipher.NewGCM(block)
    if err != nil {
        return nil, fmt.Errorf("failed to create GCM: %w", err)
    }

    nonce := make([]byte, gcm.NonceSize())
    if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
        return nil, fmt.Errorf("failed to generate nonce: %w", err)
    }

    ciphertext := gcm.Seal(nil, nonce, []byte(plaintext), nil)

    return &EncryptedField{
        Ciphertext: ciphertext,
        Nonce:      nonce,
        KeyVersion: version,
    }, nil
}

// Decrypt decrypts an encrypted field back to plaintext
func (e *FieldEncryptor) Decrypt(encrypted *EncryptedField) (string, error) {
    if encrypted == nil {
        return "", nil
    }

    key, err := e.keyProvider.GetKeyByVersion(encrypted.KeyVersion)
    if err != nil {
        return "", fmt.Errorf("failed to get key version %d: %w", encrypted.KeyVersion, err)
    }

    block, err := aes.NewCipher(key)
    if err != nil {
        return "", fmt.Errorf("failed to create cipher: %w", err)
    }

    gcm, err := cipher.NewGCM(block)
    if err != nil {
        return "", fmt.Errorf("failed to create GCM: %w", err)
    }

    plaintext, err := gcm.Open(nil, encrypted.Nonce, encrypted.Ciphertext, nil)
    if err != nil {
        return "", fmt.Errorf("failed to decrypt: %w", err)
    }

    return string(plaintext), nil
}

// EncryptToBytes returns encrypted field as JSON bytes for database storage
func (e *FieldEncryptor) EncryptToBytes(plaintext string) ([]byte, error) {
    encrypted, err := e.Encrypt(plaintext)
    if err != nil {
        return nil, err
    }
    if encrypted == nil {
        return nil, nil
    }
    return json.Marshal(encrypted)
}

// DecryptFromBytes decrypts JSON bytes from database
func (e *FieldEncryptor) DecryptFromBytes(data []byte) (string, error) {
    if len(data) == 0 {
        return "", nil
    }

    var encrypted EncryptedField
    if err := json.Unmarshal(data, &encrypted); err != nil {
        return "", fmt.Errorf("failed to parse encrypted field: %w", err)
    }

    return e.Decrypt(&encrypted)
}
```

**Acceptance Criteria**:
- [ ] Encrypt/decrypt round-trip works correctly
- [ ] Empty values handled gracefully
- [ ] Different key versions can decrypt their own data
- [ ] Tampered ciphertext fails decryption
- [ ] Unit tests achieve >90% coverage

---

### Task 1.4: Sensitive Data Auditor

**Objective**: Create specialized auditor using existing audit infrastructure

**File**: `internal/modules/owner/infrastructure/audit/sensitive_data_auditor.go`

See proposal Section 8.2 for full implementation. Key integration points:

```go
// Use existing AuditService
func NewSensitiveDataAuditor(
    auditService *auditservice.AuditService,
    logger domain.Logger,
) *SensitiveDataAuditor

// Log access as COMPLIANCE_EVENT
func (a *SensitiveDataAuditor) LogAccess(ctx context.Context, event SensitiveAccessEvent) error
```

**Acceptance Criteria**:
- [ ] Events appear in `audit_management.audit_events`
- [ ] Events queryable by `event_type = COMPLIANCE_EVENT`
- [ ] Events include `data_classification` metadata
- [ ] Failed access attempts logged with `SECURITY_EVENT`

---

### Task 1.5: Database Migration - Add Encrypted Columns

**Objective**: Add BYTEA columns for encrypted data alongside existing columns

**File**: `internal/infrastructure/database/migrations/20241214000001_sensitive_data_encryption.sql`

See Appendix A in proposal for full migration SQL.

**Key Tables Affected**:
- `owner.owner_financial_accounts` - Add `*_encrypted` columns
- `owner.owners` - Add `passport_number_encrypted`, `national_id_encrypted`, `tax_id_encrypted`

**Acceptance Criteria**:
- [ ] Migration applies cleanly to dev database
- [ ] Migration applies cleanly to test database
- [ ] Rollback (down) migration works
- [ ] Existing data preserved in plaintext columns
- [ ] New encrypted columns nullable (for transition)

---

### Task 1.6: Update Domain Models

**Objective**: Update owner domain entities to use encrypted fields

**Files to Modify**:
- `internal/modules/owner/domain/entities.go`
- `internal/modules/owner/domain/financial_account.go`

**Changes**:
```go
// Add encrypted field storage to FinancialAccount
type FinancialAccount struct {
    // ... existing fields ...

    // Encrypted versions (stored in DB)
    AccountNumberEncrypted []byte `gorm:"column:account_number_encrypted"`
    IBANEncrypted          []byte `gorm:"column:iban_encrypted"`
    SwiftCodeEncrypted     []byte `gorm:"column:swift_code_encrypted"`
    RoutingNumberEncrypted []byte `gorm:"column:routing_number_encrypted"`
    EncryptionKeyVersion   *int   `gorm:"column:encryption_key_version"`
}
```

**Acceptance Criteria**:
- [ ] GORM mappings correct
- [ ] Both plaintext and encrypted fields accessible
- [ ] Backward compatibility maintained

---

### Task 1.7: Data Backfill Script

**Objective**: Encrypt existing plaintext data

**File**: `scripts/backfill_encrypted_fields.go`

```go
// Batch process: read plaintext → encrypt → write to encrypted column
// Track progress with cursor-based pagination
// Log all operations to audit
```

**Acceptance Criteria**:
- [ ] Processes in batches (1000 records)
- [ ] Resume capability on failure
- [ ] Progress logging
- [ ] Verification report generated
- [ ] All existing data encrypted successfully

---

## 3. Phase 2: Document Security

**Duration**: 3-4 weeks
**Goal**: Encrypt identity documents before S3 storage

### Task 2.1: Document Encryptor Service

**Objective**: Implement streaming AES-256-CTR encryption for files

**File**: `internal/modules/files/infrastructure/encryption/document_encryptor.go`

See proposal Section 4.2 for implementation.

**Acceptance Criteria**:
- [ ] Encrypts files up to 100MB without OOM
- [ ] Streaming encryption (chunked)
- [ ] Decryption produces identical file
- [ ] Metadata stored for decryption (IV, key version)

---

### Task 2.2: Update SecureFileService

**Objective**: Integrate encryption into file upload/download flow

**File**: `internal/modules/files/application/services/secure_file_service.go`

**Changes**:
```go
func (s *SecureFileService) UploadFile(ctx context.Context, req UploadRequest) (*FileRecord, error) {
    // 1. Validate file (existing)
    // 2. Virus scan (existing)
    // 3. NEW: Encrypt if document type is sensitive
    if s.isSensitiveDocumentType(req.DocumentType) {
        encryptedReader, metadata, err := s.documentEncryptor.EncryptStream(req.File)
        req.File = encryptedReader
        req.EncryptionMetadata = metadata
    }
    // 4. Upload to S3 (existing)
    // 5. Store record with encryption metadata
}
```

**Acceptance Criteria**:
- [ ] Sensitive documents encrypted before upload
- [ ] Non-sensitive documents unchanged
- [ ] Encryption metadata stored in database
- [ ] Download decrypts automatically

---

### Task 2.3: Migrate Existing Documents

**Objective**: Encrypt existing identity documents in S3

**File**: `scripts/migrate_encrypted_documents.go`

**Process**:
1. Query all `owner.documents` with type `passport` or `identity_card`
2. For each: download → encrypt → re-upload → update metadata
3. Verify checksum after encryption
4. Log to audit

**Acceptance Criteria**:
- [ ] All identity documents encrypted
- [ ] Original files deleted after verification
- [ ] Checksums match after round-trip
- [ ] Migration logged to audit

---

## 4. Phase 3: API Security

**Duration**: 2-3 weeks
**Goal**: Implement response redaction and access control

### Task 3.1: Redacted DTOs

**Objective**: Create masked response types for sensitive data

**File**: `internal/modules/owner/application/services/owner_dto_redacted.go`

```go
// RedactedBankAccountResponse - for standard API responses
type RedactedBankAccountResponse struct {
    ID            string `json:"id"`
    BankName      string `json:"bank_name"`
    AccountType   string `json:"account_type"`
    AccountNumber string `json:"account_number"` // "****1234"
    IBAN          string `json:"iban,omitempty"` // "FR76****5678"
    Currency      string `json:"currency"`
    IsDefault     bool   `json:"is_default"`
}

// FullBankAccountResponse - for authorized full access (audited)
type FullBankAccountResponse struct {
    RedactedBankAccountResponse
    AccountNumberFull string `json:"account_number_full"`
    IBANFull          string `json:"iban_full,omitempty"`
    SwiftCode         string `json:"swift_code,omitempty"`
    RoutingNumber     string `json:"routing_number,omitempty"`
}
```

**Acceptance Criteria**:
- [ ] All sensitive fields masked by default
- [ ] Full access requires explicit flag + permission
- [ ] Masking consistent (last 4 digits visible)

---

### Task 3.2: Role-Based Response Filtering

**Objective**: Filter response fields based on user role

**Implementation**: Middleware or service-level filtering

```go
func (s *BankAccountService) GetBankAccount(
    ctx context.Context,
    accountID string,
    accessLevel AccessLevel, // MASKED or FULL
) (interface{}, error) {
    // ... fetch and decrypt ...

    // Audit access
    s.auditor.LogAccess(ctx, SensitiveAccessEvent{
        ResourceType: "bank_account",
        AccessLevel:  accessLevel.String(),
        // ...
    })

    if accessLevel == AccessLevelFull {
        return toFullResponse(account), nil
    }
    return toRedactedResponse(account), nil
}
```

**Acceptance Criteria**:
- [ ] Default responses are masked
- [ ] Full access logged to audit
- [ ] Permission check before full access
- [ ] API documentation updated

---

### Task 3.3: API Endpoint Updates

**Objective**: Update all owner-related endpoints to use redacted responses

**Endpoints to Update**:
- `GET /api/v1/owners/{id}` - Use redacted owner profile
- `GET /api/v1/owners/{id}/financial-accounts` - Use redacted accounts
- `GET /api/v1/owners/me/financial-accounts` - Use redacted accounts
- `GET /api/v1/financial/bank-accounts/{id}` - Use redacted response
- `GET /api/v1/owners/{id}/documents` - Filter sensitive document metadata

**Acceptance Criteria**:
- [ ] All endpoints return masked data by default
- [ ] Full access endpoints (`?full=true`) require elevated permission
- [ ] All access logged to audit
- [ ] Frontend works with new response format

---

## 5. Phase 4: Compliance & Monitoring

**Duration**: 2-3 weeks
**Goal**: Compliance reporting and monitoring dashboards

### Task 4.1: Compliance Report Service

**Objective**: Generate sensitive data access reports

**File**: `internal/modules/reporting/application/services/compliance_report_service.go`

```go
type ComplianceReportService struct {
    auditService *auditservice.AuditService
}

func (s *ComplianceReportService) GenerateSensitiveDataAccessReport(
    ctx context.Context,
    tenantID domain.ID,
    dateRange DateRange,
) (*SensitiveDataAccessReport, error) {
    // Query audit_management.audit_events
    // Filter: event_type = COMPLIANCE_EVENT, category = sensitive_data_access
    // Aggregate by user, resource type, classification
}
```

**Acceptance Criteria**:
- [ ] Report generates in < 5 minutes
- [ ] Includes all required metrics (user, resource, classification)
- [ ] Exportable to CSV/PDF
- [ ] Available via API and admin UI

---

### Task 4.2: Grafana Dashboard

**Objective**: Real-time monitoring of sensitive data access

**File**: `configs/monitoring/grafana-sensitive-data-dashboard.json`

**Panels**:
- Access count by data classification (last 24h)
- Top users accessing sensitive data (last 7d)
- Failed access attempts timeline
- Access by resource type breakdown

**Acceptance Criteria**:
- [ ] Dashboard loads in < 3 seconds
- [ ] Alerts configured for anomalies
- [ ] Data refreshes every minute
- [ ] Accessible to security team

---

### Task 4.3: Key Rotation Automation

**Objective**: Automate quarterly key rotation

**File**: `scripts/rotate_encryption_keys.go`

**Process**:
1. Generate new key in Vault
2. Mark old key as `rotated`
3. Update application config
4. Re-encrypt data with new key (background job)
5. After verification, mark old key as `revoked`

**Acceptance Criteria**:
- [ ] Rotation completes without downtime
- [ ] Old data still decryptable during transition
- [ ] Audit log of rotation event
- [ ] Alerting on rotation failure

---

## 6. Testing Strategy

### Unit Tests

| Component | File | Coverage Target |
|-----------|------|-----------------|
| FieldEncryptor | `encryption_test.go` | 95% |
| DocumentEncryptor | `document_encryptor_test.go` | 90% |
| SensitiveDataAuditor | `sensitive_data_auditor_test.go` | 90% |
| Redacted DTOs | `owner_dto_redacted_test.go` | 100% |

### Integration Tests

| Test Suite | Description |
|------------|-------------|
| Encryption Round-trip | Encrypt → store → retrieve → decrypt |
| Audit Event Creation | Verify events appear in audit table |
| Document Upload/Download | Full flow with encryption |
| API Response Filtering | Verify masked vs full responses |

### E2E Tests

| Test | Description |
|------|-------------|
| Owner adds bank account | Verify encryption and audit |
| Admin views owner data | Verify redaction and audit |
| Finance exports data | Verify full access audit trail |
| Document upload/view | Verify encrypted storage |

---

## 7. Rollback Procedures

### Phase 1 Rollback

```bash
# 1. Revert domain model changes
git revert <commit-hash>

# 2. Run down migration
goose -dir internal/infrastructure/database/migrations down 20241214000001

# 3. Restart application
make restart
```

### Phase 2 Rollback

```bash
# 1. Disable encryption in SecureFileService config
DOCUMENT_ENCRYPTION_ENABLED=false

# 2. Existing encrypted documents still readable (decryption remains)
# 3. New uploads go unencrypted
```

### Phase 3 Rollback

```bash
# 1. Revert API handlers to return full responses
# 2. Disable access level checks
# 3. Audit logging continues (no rollback needed)
```

---

## 8. Dependencies

### External Dependencies

| Dependency | Version | Purpose |
|------------|---------|---------|
| HashiCorp Vault | 1.15+ | Secrets management |
| Go crypto/aes | stdlib | AES encryption |
| Go crypto/cipher | stdlib | GCM/CTR modes |

### Internal Dependencies

| Module | Dependency |
|--------|------------|
| Encryption Service | KeyProvider interface |
| SensitiveDataAuditor | AuditService |
| SecureFileService | DocumentEncryptor |
| Owner Service | FieldEncryptor, SensitiveDataAuditor |

### Infrastructure Dependencies

| Requirement | Status |
|-------------|--------|
| PostgreSQL 17 | Available |
| S3/Garage storage | Available |
| NATS JetStream | Available |
| Audit schema | Available |

---

## Related Documents

- [Sensitive Data Protection Proposal](../../../proposals/agency-portal/security/sensitive-data-protection.md)
- [Progress Tracker](./sensitive-data-protection-progress.md)
- [API Guidelines](../../../../CLAUDE-API-GUIDELINES.md)
- [Audit Infrastructure](../../../../internal/modules/audit/README.md)
