# Agency Security Implementation

This folder contains implementation plans and progress tracking for security-related features in the agency portal.

## Current Initiatives

### 1. Sensitive Data Protection

Protects owner PII (passports, national IDs), banking information, and identity document images through encryption at rest, API response masking, and comprehensive audit logging.

| Document | Description |
|----------|-------------|
| [Implementation Plan](./sensitive-data-protection-implementation-plan.md) | Detailed technical plan with code locations and acceptance criteria |
| [Progress Tracker](./sensitive-data-protection-progress.md) | Task-by-task progress tracking with checklists |

**Related Proposal**: [Sensitive Data Protection Proposal](../../../proposals/agency-portal/security/sensitive-data-protection.md)

**Status**: Owner encryption implemented, file encryption implemented

---

### 2. Identity Document Management

Extends sensitive data protection to renter profiles, adds explicit file security classification, and enhances bulk import with identity columns.

| Document | Description |
|----------|-------------|
| [Implementation Plan](./identity-document-management-implementation-plan.md) | Detailed technical plan for remaining gaps |
| [Progress Tracker](./identity-document-management-progress.md) | Phase-by-phase progress tracking |

**Related Proposal**: [Identity Document Management Proposal](../../../proposals/security/identity-document-management-proposal.md)

**Status**: Ready for implementation

#### Key Gaps Being Addressed

| Gap | Description | Phase |
|-----|-------------|-------|
| Renter Identity Encryption | Add encrypted columns to `rental.renter_profiles` | Phase 1 |
| File Security Classification | Add explicit `security_classification` column with user override | Phase 2 |
| Bulk Import Enhancement | Append optional identity columns to CSV templates | Phase 3 |

## Implementation Phases

### Sensitive Data Protection (Original)

| Phase | Description | Duration | Status |
|-------|-------------|----------|--------|
| Phase 1 | Foundation (Encryption Infrastructure) | 4-6 weeks | **Complete** |
| Phase 2 | Document Security | 3-4 weeks | **Complete** |
| Phase 3 | API Security | 2-3 weeks | Partial |
| Phase 4 | Compliance & Monitoring | 2-3 weeks | Not Started |

### Identity Document Management (New)

| Phase | Description | Duration | Status |
|-------|-------------|----------|--------|
| Phase 1 | Renter Identity Encryption | 3-4 days | Not Started |
| Phase 2 | File Security Classification Enhancement | 2-3 days | Not Started |
| Phase 3 | Bulk Import Enhancement | 3-4 days | Not Started |
| Phase 4 | Testing & Documentation | 2-3 days | Not Started |

**Estimated Total Remaining**: 1.5-2 weeks

## Key Components

### Encryption

- **Field Encryptor**: AES-256-GCM encryption for database columns
- **Document Encryptor**: AES-256-CTR streaming encryption for S3 files
- **Key Provider**: Interface for key management (Vault/local implementations)

### Audit

- **Sensitive Data Auditor**: Specialized wrapper using existing `audit_management` schema
- **Compliance Events**: `COMPLIANCE_EVENT` type for PII access tracking

### API Security

- **Redacted DTOs**: Masked response types for sensitive data
- **Role-Based Filtering**: Permission-based access to full vs masked data

## Quick Links

- [Existing Audit Infrastructure](../../../../internal/modules/audit/)
- [File Storage Service](../../../../internal/modules/files/)
- [Owner Module](../../../../internal/modules/owner/)
- [API Guidelines](../../../../CLAUDE-API-GUIDELINES.md)
