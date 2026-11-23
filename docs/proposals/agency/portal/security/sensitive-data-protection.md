# Proposal: Sensitive Data Protection for Owner Information

**Status:** Shipped — code-verified 2026-08-08 (see docs/BACKLOG.md §C).
**Author:** Security Team
**Created:** 2024-12-14
**Last Updated:** 2024-12-14

## Revision History

| Date | Change |
|------|--------|
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Draft"). Evidence: owner `sensitive_data_service.go` + renter `renter_sensitive_data_service.go` + `shared/infrastructure/masking/data_masker.go`; migrations `20251214000002/3`, `20251216000001`. Tracked in docs/BACKLOG.md §C. |

## Executive Summary

This proposal addresses the protection of sensitive owner data within the MAAGI platform, including personal identification documents (passports, national IDs), banking information, and related document images. Based on an analysis of the current implementation, this document outlines security gaps and recommends best practices aligned with industry standards (GDPR, PCI-DSS, SOC 2).

The proposal leverages MAAGI's existing `audit_management` schema and audit infrastructure to track sensitive data access, extending it with encryption capabilities and enhanced access controls.

## Table of Contents

1. [Current State Analysis](#1-current-state-analysis)
   - 1.1 [Sensitive Data Inventory](#11-sensitive-data-inventory)
   - 1.2 [Current Security Controls](#12-current-security-controls)
   - 1.3 [Current File Storage Architecture](#13-current-file-storage-architecture)
   - 1.4 [Identity Document Storage UX Flow](#14-identity-document-storage-ux-flow) *(NEW)*
   - 1.5 [Existing Audit Infrastructure](#15-existing-audit-infrastructure)
2. [Identified Security Gaps](#2-identified-security-gaps)
3. [Proposed Security Architecture](#3-proposed-security-architecture)
4. [Implementation Recommendations](#4-implementation-recommendations)
5. [Data Classification Framework](#5-data-classification-framework)
6. [Encryption Strategy](#6-encryption-strategy)
7. [Access Control Enhancements](#7-access-control-enhancements)
8. [Audit Integration](#8-audit-integration)
9. [Implementation Phases](#9-implementation-phases)
10. [Risk Assessment](#10-risk-assessment)

---

## 1. Current State Analysis

### 1.1 Sensitive Data Inventory

The following sensitive data types are currently stored in the MAAGI system:

| Data Category | Data Elements | Current Storage | Risk Level |
|--------------|---------------|-----------------|------------|
| **Personal Identification** | Passport Number, National ID, Date of Birth, Place of Birth | Plaintext VARCHAR | Critical |
| **Banking Information** | Account Number, IBAN, SWIFT Code, Routing Number | Plaintext VARCHAR | Critical |
| **Tax Information** | Tax ID, Tax Type | Plaintext VARCHAR | High |
| **Contact Information** | Email, Phone Numbers, Address | Plaintext VARCHAR | Medium |
| **Identity Documents** | Passport Images, ID Card Scans | S3/Garage (unencrypted) | Critical |
| **Financial Documents** | Bank Statements, Title Deeds | S3/Garage (unencrypted) | High |

### 1.2 Current Security Controls

**Existing Protections:**
- Multi-tenant isolation via `tenant_id` filtering
- File path isolation: `tenants/{tenant_id}/{category}/{year}/{month}/{filename}`
- SHA-256 checksums for file integrity verification
- Presigned URLs with time-limited access (24 hours)
- Basic data masking in owner portal views (last 4 digits of account numbers)
- CSRF protection and rate limiting
- TLS in transit (deployment-level)
- **Comprehensive audit logging via `audit_management` schema** (see Section 1.5)

**Database Schema Locations:**
- Owner data: `owner.owners`, `owner.owner_documents`
- Banking data: `owner.owner_financial_accounts`, `financial.bank_accounts`
- Documents: File references in `owner.owner_documents`
- Audit logs: `audit_management.audit_events`

### 1.3 Current File Storage Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    Current Architecture                      │
├─────────────────────────────────────────────────────────────┤
│  Client → API → SecureFileService → S3Storage → Garage/S3   │
│                       │                                      │
│              ┌────────┴────────┐                            │
│              │ Validations:    │                            │
│              │ - File type     │                            │
│              │ - File size     │                            │
│              │ - Virus scan    │                            │
│              │ - Path security │                            │
│              └─────────────────┘                            │
│                                                             │
│  Storage Path: tenants/{tenant_id}/{category}/{year}/{month}/{day}│
│  Access: Presigned URLs (24h expiry)                        │
│  Encryption: None (files stored as-is)                      │
└─────────────────────────────────────────────────────────────┘
```

### 1.4 Identity Document Storage UX Flow

This section clarifies how passport and ID card images are stored and retrieved in the current system.

#### 1.4.1 Current Document Types

The system supports the following identity document types (defined in `internal/modules/owner/domain/entities.go`):

| Document Type | Constant | Description |
|--------------|----------|-------------|
| Identity Card | `DocumentTypeIdentityCard` | National ID card scans |
| Passport | `DocumentTypePassport` | Passport photo pages |
| Title Deed | `DocumentTypeTitleDeed` | Property ownership documents |
| Land Certificate | `DocumentTypeLandCertificate` | Land ownership certificates |
| Tax Document | `DocumentTypeTaxDocument` | Tax-related documents |

#### 1.4.2 Upload Flow (User Experience)

```
┌──────────────────────────────────────────────────────────────────────┐
│                    IDENTITY DOCUMENT UPLOAD FLOW                      │
├──────────────────────────────────────────────────────────────────────┤
│                                                                       │
│  1. FRONTEND                                                          │
│     ┌─────────────────────────────────────────────────────────┐      │
│     │  Owner/Agency uploads document via form:                 │      │
│     │  - Select document type (passport, identity_card)        │      │
│     │  - Choose file (JPEG, PNG, PDF - max 10MB)              │      │
│     │  - Add optional expiry date                              │      │
│     │  - Submit form (multipart/form-data)                     │      │
│     └─────────────────────────────────────────────────────────┘      │
│                              │                                        │
│                              ▼                                        │
│  2. API ENDPOINT                                                      │
│     POST /api/v1/owners/{owner_id}/documents                         │
│     or POST /api/v1/owners/me/documents (owner portal)               │
│                              │                                        │
│                              ▼                                        │
│  3. SecureFileService.UploadFile()                                   │
│     ┌─────────────────────────────────────────────────────────┐      │
│     │  Validations:                                            │      │
│     │  ✓ Tenant context verified                               │      │
│     │  ✓ File type validation (allowed MIME types)             │      │
│     │  ✓ File size validation (max 10MB)                       │      │
│     │  ✓ Virus scan (if enabled)                               │      │
│     │  ✓ SHA-256 checksum computed                             │      │
│     └─────────────────────────────────────────────────────────┘      │
│                              │                                        │
│                              ▼                                        │
│  4. SECURE PATH GENERATION                                           │
│     Path: tenants/{tenant_id}/{category}/{year}/{month}/{day}/{hash}_{name}│
│     Example: tenants/550e8400.../documents/2024/12/14/a1b2c3d4_passport.jpg│
│                              │                                        │
│                              ▼                                        │
│  5. S3/GARAGE STORAGE                                                │
│     ┌─────────────────────────────────────────────────────────┐      │
│     │  File stored with metadata:                              │      │
│     │  - tenant_id: Tenant isolation                           │      │
│     │  - uploaded_by: User who uploaded                        │      │
│     │  - category: "documents"                                 │      │
│     │  - entity_type: "owner"                                  │      │
│     │  - entity_id: Owner ID                                   │      │
│     │  - checksum: SHA-256 hash                                │      │
│     │  ACL: "private" (not publicly accessible)                │      │
│     └─────────────────────────────────────────────────────────┘      │
│                              │                                        │
│                              ▼                                        │
│  6. DATABASE RECORD                                                  │
│     Table: owner.documents                                           │
│     ┌─────────────────────────────────────────────────────────┐      │
│     │  id: UUID                                                │      │
│     │  tenant_id: Tenant isolation                             │      │
│     │  owner_id: Owner association                             │      │
│     │  document_type: "passport" | "identity_card"             │      │
│     │  file_url: S3 storage path (NOT presigned URL)           │      │
│     │  file_hash: SHA-256 checksum                             │      │
│     │  expires_at: Document expiration date (if applicable)    │      │
│     │  is_verified: Verification status                        │      │
│     └─────────────────────────────────────────────────────────┘      │
│                                                                       │
└──────────────────────────────────────────────────────────────────────┘
```

#### 1.4.3 Retrieval Flow (User Experience)

```
┌──────────────────────────────────────────────────────────────────────┐
│                   IDENTITY DOCUMENT RETRIEVAL FLOW                    │
├──────────────────────────────────────────────────────────────────────┤
│                                                                       │
│  1. FRONTEND REQUEST                                                  │
│     GET /api/v1/owners/me/documents/{document_id}/download           │
│     or GET /api/v1/owners/{owner_id}/documents/{document_id}         │
│                              │                                        │
│                              ▼                                        │
│  2. ACCESS CONTROL                                                   │
│     ┌─────────────────────────────────────────────────────────┐      │
│     │  Validation checks:                                      │      │
│     │  ✓ User authenticated (JWT token)                        │      │
│     │  ✓ Tenant isolation (user's tenant_id matches document)  │      │
│     │  ✓ Permission check:                                     │      │
│     │    - Owner: Can only access own documents                │      │
│     │    - Agency Admin: Can access all tenant documents       │      │
│     │    - Property Manager: Limited by role permissions       │      │
│     └─────────────────────────────────────────────────────────┘      │
│                              │                                        │
│                              ▼                                        │
│  3. SecureFileService.GetFileSecurely()                              │
│     ┌─────────────────────────────────────────────────────────┐      │
│     │  - Retrieve file record from database                    │      │
│     │  - CRITICAL: Verify tenant_id matches                    │      │
│     │  - Check file is not deleted                             │      │
│     │  - Update last_accessed timestamp                        │      │
│     └─────────────────────────────────────────────────────────┘      │
│                              │                                        │
│                              ▼                                        │
│  4. PRESIGNED URL GENERATION                                         │
│     StorageService.GetFileURL(path, duration: 24h)                   │
│     ┌─────────────────────────────────────────────────────────┐      │
│     │  Presigned URL characteristics:                          │      │
│     │  - Time-limited: 24 hours expiry                         │      │
│     │  - Signed: Cryptographically signed by S3/Garage         │      │
│     │  - Direct access: Bypasses API for download              │      │
│     │  - Single-use intent: Should be used promptly            │      │
│     └─────────────────────────────────────────────────────────┘      │
│                              │                                        │
│                              ▼                                        │
│  5. FRONTEND DISPLAY                                                 │
│     Response: { "download_url": "https://s3.../...?X-Amz-Sig..." }   │
│     ┌─────────────────────────────────────────────────────────┐      │
│     │  Frontend options:                                       │      │
│     │  - Display in <img> tag (for images)                     │      │
│     │  - Open in new tab for PDF viewer                        │      │
│     │  - Trigger browser download                              │      │
│     │  - Show in modal/lightbox                                │      │
│     └─────────────────────────────────────────────────────────┘      │
│                                                                       │
└──────────────────────────────────────────────────────────────────────┘
```

#### 1.4.4 Storage Location Summary

| Component | Location | Purpose |
|-----------|----------|---------|
| **File Storage** | S3/Garage bucket: `maagi-storage` | Binary file content |
| **Storage Path** | `tenants/{tenant_id}/{category}/{year}/{month}/{day}/{hash}_{filename}` | Tenant-isolated path |
| **Database Record** | `owner.documents` table | Metadata, ownership, status |
| **Access Method** | Presigned URLs (24h expiry) | Secure time-limited access |

#### 1.4.5 Current Security Controls

| Control | Implementation | Status |
|---------|---------------|--------|
| Tenant Isolation | Path includes `tenant_id` + DB filter | ✅ Implemented |
| File Validation | MIME type, size, extension checks | ✅ Implemented |
| Virus Scanning | Configurable via `enableVirusScanning` | ✅ Available |
| Checksum Verification | SHA-256 on upload | ✅ Implemented |
| Access Control | JWT + tenant verification | ✅ Implemented |
| Time-limited URLs | Presigned URLs (24h) | ✅ Implemented |
| **Encryption at Rest** | File content encryption | ❌ **Gap - Proposed** |
| **Audit Logging** | PII-specific access logging | ⚠️ **Partial - Needs Enhancement** |

#### 1.4.6 Technical Debt: Path Generator Inconsistency (RESOLVED)

> **Status: FIXED** - The inconsistency between path generation implementations has been resolved.
>
> | Component | Location | Format | Status |
> |-----------|----------|--------|--------|
> | `S3Storage.generateSecureStoragePath()` | `s3_storage.go:324` | `{year}/{month}/{day}` | ✅ Current |
> | `SecurePathGenerator.GenerateSecurePath()` | `secure_path_generator.go:84` | `{year}/{month}/{day}` | ✅ Fixed |
>
> **Fix applied:** Updated `secure_path_generator.go` to include the day field, along with `PathInfo` struct and `ParsePath()` function to handle the new format consistently.

#### 1.4.7 Proposed Enhancements for Identity Documents

With the proposed security architecture, the flow will be enhanced:

**Upload Enhancement:**
```
Current: File → Validation → S3 Storage (plaintext)
Proposed: File → Validation → DocumentEncryptor → S3 Storage (encrypted)
```

**Retrieval Enhancement:**
```
Current: S3 → Presigned URL → Frontend
Proposed: S3 → DecryptStream → Presigned URL → Frontend + Audit Log
```

**Audit Enhancement:**
- Every access to identity documents will trigger a `COMPLIANCE_EVENT`
- Access logs will include: user, timestamp, document type, access level
- Failed access attempts will be flagged with `SECURITY_EVENT`

---

### 1.5 Existing Audit Infrastructure

MAAGI has a comprehensive audit system in place that this proposal will leverage:

#### Database Schema (`audit_management`)

**Core Table: `audit_management.audit_events`**
- Range-partitioned by timestamp (monthly partitions)
- 12-month default retention with automatic cleanup
- Row-Level Security (RLS) for multi-tenant isolation

**Key Columns:**
- Event identification: `event_id`, `correlation_id`, `timestamp`
- Context: `user_id`, `tenant_id`, `session_id`
- Service: `service_name`, `method_name`, `protocol`
- Performance: `duration_ms`, `request_size_bytes`, `response_size_bytes`
- Status: `status_code`, `error_message`
- **JSONB storage: `event_data`** (complete audit event with all contexts)

**Existing Views:**
- `audit_statistics_daily`: Daily aggregations with percentiles (p50, p95, p99)
- `audit_trail_view`: Resource-specific audit trails

#### Audit Service Components

| Component | Location | Purpose |
|-----------|----------|---------|
| `AuditService` | `internal/modules/audit/application/services/` | Core event recording and querying |
| `AuditEventEnricher` | `internal/modules/audit/application/services/` | Geolocation, user, tenant, security context |
| `AuditEventValidator` | `internal/modules/audit/application/services/` | Validation and sensitive data masking |
| `PostgresAuditRepository` | `internal/modules/audit/infrastructure/repositories/` | Database persistence with RLS |
| `AuditMiddleware` | `internal/shared/presentation/middleware/` | REST API automatic logging |
| `AuditUnaryInterceptor` | `internal/grpc/interceptors/` | gRPC automatic logging |

#### Existing Event Types (from `proto/audit/v1/audit.proto`)

```protobuf
enum AuditEventType {
  AUDIT_EVENT_TYPE_UNSPECIFIED = 0;
  AUDIT_EVENT_TYPE_API_CALL = 1;
  AUDIT_EVENT_TYPE_AUTHENTICATION = 2;
  AUDIT_EVENT_TYPE_AUTHORIZATION = 3;
  AUDIT_EVENT_TYPE_DATA_ACCESS = 4;
  AUDIT_EVENT_TYPE_DATA_MODIFICATION = 5;
  AUDIT_EVENT_TYPE_SYSTEM_EVENT = 6;
  AUDIT_EVENT_TYPE_SECURITY_EVENT = 7;
  AUDIT_EVENT_TYPE_BUSINESS_EVENT = 8;
  AUDIT_EVENT_TYPE_COMPLIANCE_EVENT = 9;
}
```

#### Existing Security Context

The audit system already captures security-related information:

```protobuf
message SecurityContext {
  string authentication_method = 1;
  string authorization_result = 2;
  bool mfa_verified = 3;
  repeated string security_flags = 4;  // suspicious_activity, automated_request, etc.
  string risk_level = 5;               // LOW, MEDIUM, HIGH, CRITICAL
  string client_fingerprint = 6;
}
```

#### Existing Sensitive Data Masking

The `AuditEventValidator` already implements masking for:
- Headers: `authorization`, `token`, `cookie`, `session`, `password`, `secret`, `api-key`, `x-api-key`
- Parameters: `password`, `secret`, `token`, `credit_card`, `ssn`, `api_key`

---

## 2. Identified Security Gaps

### 2.1 Critical Gaps

| Gap | Description | Impact | Priority |
|-----|-------------|--------|----------|
| **G1** | No encryption at rest for sensitive database columns | Data breach exposes plaintext PII/banking data | P0 |
| **G2** | No encryption for stored documents/images | Identity document images accessible if storage compromised | P0 |
| **G3** | Full sensitive data exposure in API responses | Admin APIs return complete account numbers, IDs | P0 |
| **G4** | No secrets management system | Encryption keys in environment variables | P1 |
| **G5** | Sensitive data access not tracked as distinct audit events | Cannot differentiate PII access from regular API calls | P1 |
| **G6** | No key rotation strategy | Long-lived encryption keys increase risk | P1 |

### 2.2 Compliance Concerns

| Regulation | Requirement | Current Status |
|------------|-------------|----------------|
| **GDPR** | Data minimization, encryption, right to erasure | Partial - no encryption |
| **PCI-DSS** | Encrypt cardholder data, mask PAN | Non-compliant for banking data |
| **SOC 2** | Access controls, encryption, audit trails | Partial - audit exists, missing encryption |

### 2.3 Audit System Gaps for Sensitive Data

While the audit system is comprehensive, it needs extension for sensitive data:

| Gap | Current State | Required Enhancement |
|-----|---------------|---------------------|
| **Field-level tracking** | Logs resource access at API level | Need to track which specific sensitive fields were accessed |
| **Before/after values** | `ResourceContext` supports it but not used for sensitive data | Implement for banking info, ID changes |
| **Compliance event triggering** | Manual implementation required | Automatic `COMPLIANCE_EVENT` for sensitive data access |
| **Data classification in audit** | Not tracked | Add `data_classification` to audit events |

---

## 3. Proposed Security Architecture

### 3.1 Target Architecture

```
┌──────────────────────────────────────────────────────────────────────┐
│                     Proposed Security Architecture                    │
├──────────────────────────────────────────────────────────────────────┤
│                                                                       │
│  ┌─────────────┐     ┌─────────────────────────────────────────┐    │
│  │   Secrets   │     │            Application Layer             │    │
│  │   Manager   │────▶│  ┌─────────────────────────────────┐    │    │
│  │  (Vault)    │     │  │     Encryption Service          │    │    │
│  └─────────────┘     │  │  - Field-level encryption       │    │    │
│        │             │  │  - Document encryption          │    │    │
│        │             │  │  - Key versioning               │    │    │
│        ▼             │  └─────────────────────────────────┘    │    │
│  ┌─────────────┐     │                  │                       │    │
│  │    Key      │     │  ┌───────────────┴───────────────┐      │    │
│  │  Management │     │  │                               │      │    │
│  │   Service   │     │  ▼                               ▼      │    │
│  └─────────────┘     │ Database                    S3 Storage  │    │
│                      │ (Encrypted columns)      (Encrypted files)│   │
│                      └─────────────────────────────────────────┘    │
│                                                                       │
│  ┌─────────────────────────────────────────────────────────────┐    │
│  │              Existing Audit Infrastructure                   │    │
│  │  audit_management.audit_events (extended for sensitive data) │    │
│  │  - COMPLIANCE_EVENT for PII access                           │    │
│  │  - ResourceContext with field-level tracking                 │    │
│  │  - SecurityContext with data_classification                  │    │
│  └─────────────────────────────────────────────────────────────┘    │
│                                                                       │
└──────────────────────────────────────────────────────────────────────┘
```

### 3.2 Component Overview

| Component | Purpose | Implementation |
|-----------|---------|----------------|
| **Secrets Manager** | Store and manage encryption keys | HashiCorp Vault, AWS Secrets Manager |
| **Encryption Service** | Application-level encryption/decryption | New: `internal/shared/infrastructure/encryption/` |
| **Key Management** | Key rotation, versioning, access control | Vault Transit or local with rotation |
| **Audit Service** | Log all sensitive data access | **Existing**: Extend `audit_management` schema |
| **Sensitive Data Auditor** | Specialized auditor for PII/financial data | New: Wrapper using existing `AuditService` |

---

## 4. Implementation Recommendations

### 4.1 Database Encryption Strategy

#### Option A: Application-Level Encryption (Recommended)

Encrypt sensitive fields before storage using AES-256-GCM:

```go
// internal/shared/infrastructure/encryption/field_encryptor.go

type FieldEncryptor struct {
    keyProvider KeyProvider
    logger      domain.Logger
}

type EncryptedField struct {
    Ciphertext []byte `json:"ciphertext"`
    Nonce      []byte `json:"nonce"`
    KeyVersion int    `json:"key_version"`
}

func (e *FieldEncryptor) Encrypt(plaintext string) (*EncryptedField, error) {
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
```

### 4.2 Document Encryption

#### Encrypt Documents Before S3 Upload

```go
// internal/modules/files/infrastructure/encryption/document_encryptor.go

type DocumentEncryptor struct {
    keyProvider KeyProvider
    chunkSize   int // 64KB chunks for streaming
}

func (e *DocumentEncryptor) EncryptStream(
    reader io.Reader,
    writer io.Writer,
) (*DocumentMetadata, error) {
    key, version, err := e.keyProvider.GetCurrentKey()
    if err != nil {
        return nil, err
    }

    // Generate random IV
    iv := make([]byte, aes.BlockSize)
    if _, err := io.ReadFull(rand.Reader, iv); err != nil {
        return nil, err
    }

    // Write IV to output
    if _, err := writer.Write(iv); err != nil {
        return nil, err
    }

    block, err := aes.NewCipher(key)
    if err != nil {
        return nil, err
    }

    stream := cipher.NewCTR(block, iv)

    // Stream encryption
    buf := make([]byte, e.chunkSize)
    for {
        n, err := reader.Read(buf)
        if n > 0 {
            encrypted := make([]byte, n)
            stream.XORKeyStream(encrypted, buf[:n])
            if _, writeErr := writer.Write(encrypted); writeErr != nil {
                return nil, writeErr
            }
        }
        if err == io.EOF {
            break
        }
        if err != nil {
            return nil, err
        }
    }

    return &DocumentMetadata{
        KeyVersion:  version,
        Algorithm:   "AES-256-CTR",
        EncryptedAt: time.Now(),
    }, nil
}
```

### 4.3 API Response Redaction

#### Create Redacted DTOs

```go
// internal/modules/owner/application/services/owner_dto_redacted.go

// RedactedBankAccountResponse - for non-admin API responses
type RedactedBankAccountResponse struct {
    ID            string `json:"id"`
    BankName      string `json:"bank_name"`
    AccountType   string `json:"account_type"`
    AccountNumber string `json:"account_number"` // Masked: ****1234
    IBAN          string `json:"iban,omitempty"` // Masked: ****XXXX
    Currency      string `json:"currency"`
    IsDefault     bool   `json:"is_default"`
}

// Masking utility
func MaskAccountNumber(accountNumber string) string {
    if len(accountNumber) <= 4 {
        return "****"
    }
    return "****" + accountNumber[len(accountNumber)-4:]
}

func MaskIBAN(iban string) string {
    if len(iban) <= 8 {
        return strings.Repeat("*", len(iban))
    }
    // Show country code and last 4: FR76****1234
    return iban[:4] + strings.Repeat("*", len(iban)-8) + iban[len(iban)-4:]
}
```

---

## 5. Data Classification Framework

### 5.1 Classification Levels

| Level | Description | Examples | Controls Required |
|-------|-------------|----------|-------------------|
| **CRITICAL** | Data that could cause severe harm if exposed | Passport numbers, National ID numbers, Full bank account details | Encryption + Audit + MFA + Limited access |
| **HIGH** | Sensitive personal or financial data | Tax IDs, Date of birth, Bank statements | Encryption + Audit + Role-based access |
| **MEDIUM** | Personal data with limited sensitivity | Email, Phone, Address | Access control + Audit on modification |
| **LOW** | Non-sensitive business data | Property descriptions, Listing details | Standard access controls |

### 5.2 Data Element Classification

```go
// internal/shared/domain/data_classification.go

type DataClassification string

const (
    ClassificationCritical DataClassification = "CRITICAL"
    ClassificationHigh     DataClassification = "HIGH"
    ClassificationMedium   DataClassification = "MEDIUM"
    ClassificationLow      DataClassification = "LOW"
)

// DataClassificationRegistry defines classification for known fields
var DataClassificationRegistry = map[string]DataClassification{
    // Critical - requires encryption + full audit
    "passport_number":     ClassificationCritical,
    "national_id":         ClassificationCritical,
    "account_number":      ClassificationCritical,
    "iban":                ClassificationCritical,
    "swift_code":          ClassificationCritical,
    "routing_number":      ClassificationCritical,
    "id_document_image":   ClassificationCritical,

    // High - requires encryption
    "tax_id":              ClassificationHigh,
    "date_of_birth":       ClassificationHigh,
    "place_of_birth":      ClassificationHigh,
    "bank_statement":      ClassificationHigh,

    // Medium - access controlled
    "email":               ClassificationMedium,
    "phone_number":        ClassificationMedium,
    "address":             ClassificationMedium,

    // Low - standard protection
    "first_name":          ClassificationLow,
    "last_name":           ClassificationLow,
    "nationality":         ClassificationLow,
}
```

---

## 6. Encryption Strategy

### 6.1 Key Hierarchy

```
┌─────────────────────────────────────────────────────────┐
│                    Master Key (MK)                       │
│         Stored in: HashiCorp Vault / AWS KMS            │
│         Rotation: Annual with manual ceremony           │
└───────────────────────┬─────────────────────────────────┘
                        │
        ┌───────────────┼───────────────┐
        │               │               │
        ▼               ▼               ▼
┌───────────────┐ ┌───────────────┐ ┌───────────────┐
│  Database     │ │  Document     │ │  API Token    │
│  Encryption   │ │  Encryption   │ │  Encryption   │
│  Key (DEK)    │ │  Key (DOK)    │ │  Key (AEK)    │
│               │ │               │ │               │
│  Rotation:    │ │  Rotation:    │ │  Rotation:    │
│  Quarterly    │ │  Quarterly    │ │  Monthly      │
└───────────────┘ └───────────────┘ └───────────────┘
```

### 6.2 Key Provider Interface

```go
// internal/shared/infrastructure/encryption/key_provider.go

type KeyProvider interface {
    // GetCurrentKey returns the active encryption key
    GetCurrentKey() (key []byte, version int, err error)

    // GetKeyByVersion returns a specific key version for decryption
    GetKeyByVersion(version int) (key []byte, err error)

    // RotateKey triggers key rotation
    RotateKey(ctx context.Context) error

    // GetKeyMetadata returns key metadata without the key material
    GetKeyMetadata(version int) (*KeyMetadata, error)
}

type KeyMetadata struct {
    Version   int
    Algorithm string
    CreatedAt time.Time
    ExpiresAt time.Time
    Status    KeyStatus // active, rotated, revoked
}
```

### 6.3 Algorithm Selection

| Use Case | Algorithm | Key Size | Notes |
|----------|-----------|----------|-------|
| Database field encryption | AES-256-GCM | 256-bit | Authenticated encryption |
| Document encryption | AES-256-CTR | 256-bit | Stream cipher for large files |
| Key wrapping | AES-256-KWP | 256-bit | For wrapping DEKs |
| Hashing (non-reversible) | Argon2id | - | For passwords, tokens |
| Integrity verification | SHA-256 | - | File checksums |

---

## 7. Access Control Enhancements

### 7.1 Permission Matrix for Sensitive Data

| Role | View Masked | View Full | Modify | Delete | Export |
|------|-------------|-----------|--------|--------|--------|
| System Admin | Yes | Yes (audit) | Yes (audit) | Yes (audit) | Yes (audit) |
| Agency Admin | Yes | Yes (audit) | Yes (audit) | No | No |
| Property Manager | Yes | No | No | No | No |
| Finance Manager | Yes | Yes (audit) | Yes (audit) | No | Yes (audit) |
| Owner Portal | Own data only | Own data only | Own data (audit) | No | Own data |
| Vendor Portal | No | No | No | No | No |
| Renter Portal | No | No | No | No | No |

### 7.2 Field-Level Access Control

```go
// internal/modules/auth/domain/field_permissions.go

type FieldPermission struct {
    Field      string
    ViewMasked []string // Roles that can view masked
    ViewFull   []string // Roles that can view full (requires audit)
    Modify     []string // Roles that can modify
}

var SensitiveFieldPermissions = []FieldPermission{
    {
        Field:      "account_number",
        ViewMasked: []string{"agency_admin", "finance_manager", "property_manager"},
        ViewFull:   []string{"system_admin", "agency_admin", "finance_manager"},
        Modify:     []string{"system_admin", "agency_admin"},
    },
    {
        Field:      "passport_number",
        ViewMasked: []string{"agency_admin", "property_manager"},
        ViewFull:   []string{"system_admin", "agency_admin"},
        Modify:     []string{"system_admin", "agency_admin"},
    },
}
```

---

## 8. Audit Integration

### 8.1 Leveraging Existing Audit Infrastructure

Rather than creating a separate audit system, we extend the existing `audit_management` schema:

#### Existing Infrastructure to Reuse

| Component | Location | How to Leverage |
|-----------|----------|-----------------|
| `audit_management.audit_events` | Database | Add events with `event_type = COMPLIANCE_EVENT` |
| `AuditService` | `internal/modules/audit/application/services/` | Use `RecordEvent()` for sensitive data access |
| `AuditEventEnricher` | Same location | Extend to add `data_classification` |
| `AuditEventValidator` | Same location | Already masks sensitive headers/params |
| `ResourceContext` | Protobuf definition | Use `before_value`/`after_value` for changes |
| `SecurityContext` | Protobuf definition | Add risk assessment for PII access |

### 8.2 Sensitive Data Auditor (New Component)

Create a specialized wrapper that uses the existing audit service:

```go
// internal/modules/owner/infrastructure/audit/sensitive_data_auditor.go

package audit

import (
    "context"
    "time"

    auditv1 "maagi/internal/grpc/generated/proto/audit/v1"
    auditservice "maagi/internal/modules/audit/application/services"
    "maagi/internal/shared/domain"
)

// SensitiveDataAuditor wraps the existing AuditService for PII/financial data access
type SensitiveDataAuditor struct {
    auditService *auditservice.AuditService
    logger       domain.Logger
}

func NewSensitiveDataAuditor(
    auditService *auditservice.AuditService,
    logger domain.Logger,
) *SensitiveDataAuditor {
    return &SensitiveDataAuditor{
        auditService: auditService,
        logger:       logger,
    }
}

// SensitiveAccessEvent represents a sensitive data access event
type SensitiveAccessEvent struct {
    TenantID         domain.ID
    UserID           domain.ID
    SessionID        string
    ResourceType     string            // "bank_account", "owner_document", "owner_profile"
    ResourceID       string
    FieldsAccessed   []string          // ["account_number", "iban"]
    AccessLevel      string            // "masked", "full", "encrypted"
    Action           string            // "view", "modify", "delete", "export"
    DataClassification string          // "CRITICAL", "HIGH", "MEDIUM"
    IPAddress        string
    UserAgent        string
    Success          bool
    FailureReason    string
    BeforeValue      map[string]string // For modifications
    AfterValue       map[string]string // For modifications
}

// LogAccess records a sensitive data access event using the existing audit infrastructure
func (a *SensitiveDataAuditor) LogAccess(ctx context.Context, event SensitiveAccessEvent) error {
    // Build the audit event using existing protobuf structures
    auditEvent := &auditv1.AuditEvent{
        EventId:       domain.NewID().String(),
        Timestamp:     time.Now().Format(time.RFC3339Nano),
        CorrelationId: getCorrelationID(ctx),

        // Mark as COMPLIANCE_EVENT for sensitive data
        EventType: auditv1.AuditEventType_AUDIT_EVENT_TYPE_COMPLIANCE_EVENT,
        Category:  "sensitive_data_access",
        Subcategory: event.ResourceType,

        // Severity based on data classification
        Severity: mapClassificationToSeverity(event.DataClassification),

        // Service context
        ServiceContext: &auditv1.ServiceContext{
            ServiceName: "owner-service",
            MethodName:  event.Action + "_" + event.ResourceType,
            Protocol:    "rest",
        },

        // User context
        UserContext: &auditv1.UserContext{
            UserId:    event.UserID.String(),
            TenantId:  event.TenantID.String(),
            SessionId: event.SessionID,
        },

        // Request context
        RequestContext: &auditv1.RequestContext{
            ClientIp:  event.IPAddress,
            UserAgent: event.UserAgent,
        },

        // Resource context - key for tracking what was accessed
        ResourceContext: &auditv1.ResourceContext{
            ResourceType:  event.ResourceType,
            ResourceId:    event.ResourceID,
            OperationType: mapActionToOperation(event.Action),
            BeforeValue:   marshalValues(event.BeforeValue),
            AfterValue:    marshalValues(event.AfterValue),
        },

        // Security context
        SecurityContext: &auditv1.SecurityContext{
            RiskLevel: mapClassificationToRisk(event.DataClassification),
            SecurityFlags: buildSecurityFlags(event),
        },

        // Custom metadata for sensitive data tracking
        Metadata: map[string]string{
            "data_classification": event.DataClassification,
            "access_level":        event.AccessLevel,
            "fields_accessed":     strings.Join(event.FieldsAccessed, ","),
            "success":             strconv.FormatBool(event.Success),
        },

        Tags: []string{
            "sensitive_data",
            "pii_access",
            event.DataClassification,
            event.ResourceType,
        },
    }

    if !event.Success {
        auditEvent.ErrorContext = &auditv1.ErrorContext{
            ErrorMessage: event.FailureReason,
            ErrorType:    "access_denied",
        }
    }

    // Use existing audit service to record
    _, err := a.auditService.RecordEvent(ctx, auditEvent)
    if err != nil {
        a.logger.Error("Failed to record sensitive data access audit",
            domain.Field{Key: "error", Value: err.Error()},
            domain.Field{Key: "resource_type", Value: event.ResourceType},
            domain.Field{Key: "resource_id", Value: event.ResourceID})
        return err
    }

    return nil
}

// Helper functions

func mapClassificationToSeverity(classification string) auditv1.AuditSeverity {
    switch classification {
    case "CRITICAL":
        return auditv1.AuditSeverity_AUDIT_SEVERITY_CRITICAL
    case "HIGH":
        return auditv1.AuditSeverity_AUDIT_SEVERITY_HIGH
    case "MEDIUM":
        return auditv1.AuditSeverity_AUDIT_SEVERITY_MEDIUM
    default:
        return auditv1.AuditSeverity_AUDIT_SEVERITY_LOW
    }
}

func mapClassificationToRisk(classification string) string {
    switch classification {
    case "CRITICAL":
        return "HIGH"
    case "HIGH":
        return "MEDIUM"
    default:
        return "LOW"
    }
}

func mapActionToOperation(action string) auditv1.OperationType {
    switch action {
    case "view":
        return auditv1.OperationType_OPERATION_TYPE_READ
    case "modify":
        return auditv1.OperationType_OPERATION_TYPE_UPDATE
    case "delete":
        return auditv1.OperationType_OPERATION_TYPE_DELETE
    case "export":
        return auditv1.OperationType_OPERATION_TYPE_READ
    default:
        return auditv1.OperationType_OPERATION_TYPE_UNSPECIFIED
    }
}

func buildSecurityFlags(event SensitiveAccessEvent) []string {
    flags := []string{}

    if event.DataClassification == "CRITICAL" {
        flags = append(flags, "critical_data_access")
    }

    if event.AccessLevel == "full" {
        flags = append(flags, "unmasked_data_access")
    }

    if event.Action == "export" {
        flags = append(flags, "data_export")
    }

    if !event.Success {
        flags = append(flags, "access_denied")
    }

    return flags
}
```

### 8.3 Integration with Owner Service

```go
// internal/modules/owner/application/services/bank_account_service.go

type BankAccountService struct {
    repo              BankAccountRepository
    encryptor         *encryption.FieldEncryptor
    sensitiveAuditor  *audit.SensitiveDataAuditor
    logger            domain.Logger
}

func (s *BankAccountService) GetBankAccount(
    ctx context.Context,
    tenantID, userID domain.ID,
    accountID string,
    accessLevel string, // "masked" or "full"
) (*BankAccountResponse, error) {
    // Fetch account
    account, err := s.repo.GetByID(ctx, tenantID, accountID)
    if err != nil {
        return nil, err
    }

    // Decrypt sensitive fields
    decryptedAccount, err := s.decryptAccount(account)
    if err != nil {
        return nil, err
    }

    // Determine fields accessed based on access level
    fieldsAccessed := []string{"bank_name", "account_type", "currency"}
    if accessLevel == "full" {
        fieldsAccessed = append(fieldsAccessed, "account_number", "iban", "swift_code")
    }

    // Audit the access using existing infrastructure
    auditErr := s.sensitiveAuditor.LogAccess(ctx, audit.SensitiveAccessEvent{
        TenantID:           tenantID,
        UserID:             userID,
        SessionID:          middleware.GetSessionID(ctx),
        ResourceType:       "bank_account",
        ResourceID:         accountID,
        FieldsAccessed:     fieldsAccessed,
        AccessLevel:        accessLevel,
        Action:             "view",
        DataClassification: "CRITICAL",
        IPAddress:          middleware.GetClientIP(ctx),
        UserAgent:          middleware.GetUserAgent(ctx),
        Success:            true,
    })
    if auditErr != nil {
        // Log but don't fail the request
        s.logger.Warn("Failed to audit sensitive data access",
            domain.Field{Key: "error", Value: auditErr.Error()})
    }

    // Return masked or full response
    if accessLevel == "full" {
        return toFullBankAccountResponse(decryptedAccount), nil
    }
    return toMaskedBankAccountResponse(decryptedAccount), nil
}
```

### 8.4 Querying Sensitive Data Access (Using Existing Audit Service)

```go
// Query sensitive data access using existing audit infrastructure

func (s *ComplianceReportService) GetSensitiveDataAccessReport(
    ctx context.Context,
    tenantID domain.ID,
    startDate, endDate time.Time,
) (*SensitiveDataAccessReport, error) {
    // Use existing AuditService.QueryEvents with filter
    filter := &auditv1.AuditEventFilter{
        TenantIds:  []string{tenantID.String()},
        EventTypes: []auditv1.AuditEventType{
            auditv1.AuditEventType_AUDIT_EVENT_TYPE_COMPLIANCE_EVENT,
        },
        Categories:    []string{"sensitive_data_access"},
        TimeRange: &auditv1.TimeRange{
            StartTime: startDate.Format(time.RFC3339),
            EndTime:   endDate.Format(time.RFC3339),
        },
        // Filter for critical/high severity (sensitive data)
        Severities: []auditv1.AuditSeverity{
            auditv1.AuditSeverity_AUDIT_SEVERITY_CRITICAL,
            auditv1.AuditSeverity_AUDIT_SEVERITY_HIGH,
        },
    }

    events, _, err := s.auditService.QueryEvents(ctx, filter, 1000, "")
    if err != nil {
        return nil, err
    }

    return buildReport(events), nil
}
```

### 8.5 Extending AuditEventValidator for New Sensitive Fields

Update the existing validator to include owner-specific sensitive fields:

```go
// Add to internal/modules/audit/application/services/audit_validator.go

// Additional sensitive fields for owner data
var ownerSensitiveFields = []string{
    "passport_number",
    "national_id",
    "account_number",
    "iban",
    "swift_code",
    "routing_number",
    "tax_id",
    "date_of_birth",
    "place_of_birth",
}

func init() {
    // Extend existing sensitive parameters list
    sensitiveParams = append(sensitiveParams, ownerSensitiveFields...)
}
```

---

## 9. Implementation Phases

### Phase 1: Foundation (4-6 weeks)

| Task | Priority | Effort | Dependencies |
|------|----------|--------|--------------|
| Set up HashiCorp Vault or alternative secrets manager | P0 | 1 week | Infrastructure |
| Implement KeyProvider interface with Vault backend | P0 | 1 week | Vault setup |
| Create FieldEncryptor service | P0 | 1 week | KeyProvider |
| Create SensitiveDataAuditor (using existing AuditService) | P0 | 0.5 week | None |
| Extend AuditEventValidator with owner sensitive fields | P0 | 0.5 week | None |
| Update owner domain model with encrypted fields | P0 | 1 week | FieldEncryptor |
| Database migration for encrypted columns | P0 | 1 week | Domain updates |

### Phase 2: Document Security (3-4 weeks)

| Task | Priority | Effort | Dependencies |
|------|----------|--------|--------------|
| Implement DocumentEncryptor service | P0 | 1 week | KeyProvider |
| Update SecureFileService with encryption | P0 | 1 week | DocumentEncryptor |
| Integrate SensitiveDataAuditor for document access | P1 | 0.5 week | Auditor |
| Migrate existing documents (backfill encryption) | P1 | 1.5 weeks | DocumentEncryptor |

### Phase 3: API Security (2-3 weeks)

| Task | Priority | Effort | Dependencies |
|------|----------|--------|--------------|
| Create redacted DTOs for all sensitive entities | P0 | 1 week | None |
| Implement role-based response filtering | P0 | 1 week | Redacted DTOs |
| Add SensitiveDataAuditor calls to owner endpoints | P0 | 0.5 week | Auditor |
| Update API documentation | P1 | 0.5 week | All above |

### Phase 4: Compliance & Monitoring (2-3 weeks)

| Task | Priority | Effort | Dependencies |
|------|----------|--------|--------------|
| Implement compliance reporting (using existing audit queries) | P1 | 1 week | SensitiveDataAuditor |
| Add Grafana dashboard for sensitive data access | P1 | 1 week | Audit events |
| Key rotation automation | P1 | 1 week | KeyProvider |
| Security documentation and runbooks | P2 | 1 week | All above |

---

## 10. Risk Assessment

### 10.1 Risk Matrix

| Risk | Likelihood | Impact | Mitigation | Residual Risk |
|------|------------|--------|------------|---------------|
| Data breach exposing PII | Medium | Critical | Encryption at rest | Low |
| Key compromise | Low | Critical | Key rotation, Vault | Low |
| Unauthorized data access | Medium | High | RBAC, audit logging | Low |
| Compliance violation | Medium | High | Audit trails, reports | Low |
| Performance degradation from encryption | Medium | Medium | Caching, async encryption | Low |
| Migration data loss | Low | High | Backups, staged rollout | Low |

### 10.2 Rollback Strategy

1. **Database Changes**: All migrations include DOWN scripts
2. **Encryption**: Maintain ability to read unencrypted data during transition
3. **API Changes**: Version APIs, maintain backward compatibility
4. **Document Migration**: Keep original files until verification complete

### 10.3 Success Metrics

| Metric | Target | Measurement |
|--------|--------|-------------|
| Sensitive data encrypted at rest | 100% | Database audit |
| Documents encrypted | 100% | S3 metadata check |
| Audit log coverage | 100% of sensitive access | Query `audit_management.audit_events` |
| Key rotation compliance | Quarterly | Vault metrics |
| Failed access attempts detected | 100% | Audit event analysis |
| Compliance report generation | < 5 minutes | Performance test |

---

## Appendix A: Database Migration (Goose Format)

Create the following migration file at:
`internal/infrastructure/database/migrations/20241214000001_sensitive_data_encryption.sql`

```sql
-- +goose Up
-- Migration: Add encrypted columns for sensitive owner data
-- Purpose: Support field-level encryption for PII and financial data
-- Date: 2024-12-14

-- +goose StatementBegin
-- Add encrypted columns to owner_financial_accounts
-- Keep original columns during migration period for data backfill
ALTER TABLE owner.owner_financial_accounts
    ADD COLUMN IF NOT EXISTS account_number_encrypted BYTEA,
    ADD COLUMN IF NOT EXISTS iban_encrypted BYTEA,
    ADD COLUMN IF NOT EXISTS swift_code_encrypted BYTEA,
    ADD COLUMN IF NOT EXISTS routing_number_encrypted BYTEA,
    ADD COLUMN IF NOT EXISTS encryption_key_version INTEGER;
-- +goose StatementEnd

-- +goose StatementBegin
-- Add index for key version (used for key rotation queries)
CREATE INDEX IF NOT EXISTS idx_owner_financial_accounts_key_version
    ON owner.owner_financial_accounts (encryption_key_version)
    WHERE encryption_key_version IS NOT NULL;
-- +goose StatementEnd

-- +goose StatementBegin
-- Add encrypted columns to owners table for identity documents
ALTER TABLE owner.owners
    ADD COLUMN IF NOT EXISTS passport_number_encrypted BYTEA,
    ADD COLUMN IF NOT EXISTS national_id_encrypted BYTEA,
    ADD COLUMN IF NOT EXISTS tax_id_encrypted BYTEA,
    ADD COLUMN IF NOT EXISTS identity_key_version INTEGER;
-- +goose StatementEnd

-- +goose StatementBegin
-- Add index for owner identity key version
CREATE INDEX IF NOT EXISTS idx_owners_identity_key_version
    ON owner.owners (identity_key_version)
    WHERE identity_key_version IS NOT NULL;
-- +goose StatementEnd

-- +goose StatementBegin
-- Add column comments for documentation
COMMENT ON COLUMN owner.owner_financial_accounts.account_number_encrypted
    IS 'AES-256-GCM encrypted account number. See KeyProvider for decryption.';
COMMENT ON COLUMN owner.owner_financial_accounts.encryption_key_version
    IS 'Key version used for encryption (supports key rotation)';
COMMENT ON COLUMN owner.owners.passport_number_encrypted
    IS 'AES-256-GCM encrypted passport number';
COMMENT ON COLUMN owner.owners.national_id_encrypted
    IS 'AES-256-GCM encrypted national ID number';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS owner.idx_owner_financial_accounts_key_version;
-- +goose StatementEnd

-- +goose StatementBegin
DROP INDEX IF EXISTS owner.idx_owners_identity_key_version;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE owner.owner_financial_accounts
    DROP COLUMN IF EXISTS account_number_encrypted,
    DROP COLUMN IF EXISTS iban_encrypted,
    DROP COLUMN IF EXISTS swift_code_encrypted,
    DROP COLUMN IF EXISTS routing_number_encrypted,
    DROP COLUMN IF EXISTS encryption_key_version;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE owner.owners
    DROP COLUMN IF EXISTS passport_number_encrypted,
    DROP COLUMN IF EXISTS national_id_encrypted,
    DROP COLUMN IF EXISTS tax_id_encrypted,
    DROP COLUMN IF EXISTS identity_key_version;
-- +goose StatementEnd
```

### Phase 2 Migration: Remove Plaintext Columns

After verifying all data has been successfully encrypted and backfilled, create a second migration:

`internal/infrastructure/database/migrations/20241221000001_remove_plaintext_sensitive_columns.sql`

```sql
-- +goose Up
-- Migration: Remove plaintext sensitive columns after encryption migration
-- Purpose: Complete encryption transition by removing unencrypted data
-- Date: 2024-12-21
-- IMPORTANT: Only run after verifying all data is encrypted

-- +goose StatementBegin
-- Remove plaintext columns from owner_financial_accounts
ALTER TABLE owner.owner_financial_accounts
    DROP COLUMN IF EXISTS account_number,
    DROP COLUMN IF EXISTS iban,
    DROP COLUMN IF EXISTS swift_code,
    DROP COLUMN IF EXISTS routing_number;
-- +goose StatementEnd

-- +goose StatementBegin
-- Remove plaintext columns from owners (if any)
-- Note: Only remove if these columns exist in your schema
ALTER TABLE owner.owners
    DROP COLUMN IF EXISTS passport_number,
    DROP COLUMN IF EXISTS national_id,
    DROP COLUMN IF EXISTS tax_id;
-- +goose StatementEnd

-- +goose Down
-- WARNING: This migration is NOT reversible for data recovery
-- The down migration restores column structure but NOT data
-- +goose StatementBegin
ALTER TABLE owner.owner_financial_accounts
    ADD COLUMN IF NOT EXISTS account_number VARCHAR(50),
    ADD COLUMN IF NOT EXISTS iban VARCHAR(50),
    ADD COLUMN IF NOT EXISTS swift_code VARCHAR(20),
    ADD COLUMN IF NOT EXISTS routing_number VARCHAR(20);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE owner.owners
    ADD COLUMN IF NOT EXISTS passport_number VARCHAR(50),
    ADD COLUMN IF NOT EXISTS national_id VARCHAR(50),
    ADD COLUMN IF NOT EXISTS tax_id VARCHAR(50);
-- +goose StatementEnd
```

---

## Appendix B: Grafana Dashboard Query Examples

Using the existing `audit_management` schema:

```sql
-- Sensitive data access by classification (last 24 hours)
SELECT
    event_data->'metadata'->>'data_classification' as classification,
    COUNT(*) as access_count
FROM audit_management.audit_events
WHERE
    tenant_id = $tenant_id
    AND timestamp > NOW() - INTERVAL '24 hours'
    AND event_data->>'category' = 'sensitive_data_access'
GROUP BY classification
ORDER BY access_count DESC;

-- Top users accessing sensitive data
SELECT
    user_id,
    COUNT(*) as access_count,
    COUNT(DISTINCT event_data->'resource_context'->>'resource_id') as unique_resources
FROM audit_management.audit_events
WHERE
    tenant_id = $tenant_id
    AND timestamp > NOW() - INTERVAL '7 days'
    AND event_data->>'category' = 'sensitive_data_access'
GROUP BY user_id
ORDER BY access_count DESC
LIMIT 10;

-- Failed access attempts to sensitive data
SELECT
    timestamp,
    user_id,
    event_data->'resource_context'->>'resource_type' as resource_type,
    event_data->'error_context'->>'error_message' as reason
FROM audit_management.audit_events
WHERE
    tenant_id = $tenant_id
    AND timestamp > NOW() - INTERVAL '24 hours'
    AND event_data->>'category' = 'sensitive_data_access'
    AND event_data->'metadata'->>'success' = 'false'
ORDER BY timestamp DESC;
```

---

## Appendix C: References

- [OWASP Data Protection Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cryptographic_Storage_Cheat_Sheet.html)
- [PCI-DSS Requirements for Data Protection](https://www.pcisecuritystandards.org/)
- [GDPR Article 32 - Security of Processing](https://gdpr-info.eu/art-32-gdpr/)
- [HashiCorp Vault Transit Secrets Engine](https://www.vaultproject.io/docs/secrets/transit)
- [Go crypto/aes Documentation](https://pkg.go.dev/crypto/aes)
- **Internal**: `internal/modules/audit/` - Existing audit infrastructure
- **Internal**: `proto/audit/v1/audit.proto` - Audit event definitions
