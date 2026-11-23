# Tax Account Entities Documentation

This document explains the two tax account tables in MAAGI and their distinct purposes.

## Overview

MAAGI has two tax account entities that serve different granularity levels:

| Aspect | `tax.property_tax_accounts` | `tax.tax_accounts` |
|--------|---------------------------|-------------------|
| **Level** | Owner-level | Property-level |
| **Key Link** | `owner_id` | `property_id` |
| **Purpose** | Tax authority registration (NCC) | Full tax lifecycle management |
| **Primary Use** | CSV imports, bulk data | Manual entry, detailed tracking |
| **Encryption** | Yes (tax number encrypted) | No |
| **Features** | Lightweight, jurisdiction-based | Comprehensive (compliance, assessments) |

---

## `tax.property_tax_accounts` (PropertyTaxAccount)

**Purpose**: Stores the **owner's tax registration** with the tax authority.

### Entity Hierarchy

```
Owner (P-A3B5C)
  └── PropertyTaxAccount (NCC-2024-001234)
        ├── TaxDeclaration (2024)
        ├── TaxDeclaration (2025)
        ├── TaxInstallments (Q1-Q4)
        └── TaxPayments (monthly)
```

### Key Characteristics

- **Owner-centric**: One owner can have multiple properties under a single tax registration
- **Jurisdiction-based**: One account per owner per country (CI, SN, etc.)
- **Encrypted**: Tax account number (NCC) is encrypted at rest using AES-256
- **Lightweight**: Only stores registration metadata, not full tax details
- **Import-friendly**: Designed for bulk CSV imports

### Fields

| Field | Type | Description |
|-------|------|-------------|
| `id` | UUID | Primary key |
| `owner_id` | UUID | Link to property owner |
| `owner_code` | string | Owner reference code (e.g., "P-A3B5C") |
| `account_number_encrypted` | bytea | Encrypted NCC/Tax ID |
| `tax_center` | string | Tax authority office (e.g., "Centre des Impôts de Cocody") |
| `accounting_post` | string | Accounting post reference |
| `jurisdiction_code` | string | ISO country code (CI, SN, etc.) |
| `status` | enum | active, suspended, closed |
| `registration_date` | date | Date of tax registration |

### Use Case

In Côte d'Ivoire (and many West African countries), the **NCC (Numéro de Compte Contribuable)** is assigned per taxpayer (owner), not per property. An owner with 5 properties still has one NCC.

This model accurately represents how tax authorities track taxpayers in these jurisdictions.

---

## `tax.tax_accounts` (TaxAccount)

**Purpose**: Comprehensive **property-level tax management** with full lifecycle tracking.

### Entity Hierarchy

```
Property (PR-X7Y8Z9)
  └── TaxAccount
        ├── PropertyTaxAssessments
        ├── TaxPayments
        ├── TaxDeclarations
        ├── TaxInstallments
        ├── TaxExemptions
        ├── TaxNotices
        └── LegalProceedings
```

### Key Characteristics

- **Property-centric**: One TaxAccount per property
- **Comprehensive**: Includes compliance scoring, assessments, exemptions
- **Country-aware**: Has payment schedule, currency, legal system per country
- **Property manager access**: Supports delegated management
- **Designed for**: Detailed property tax tracking, official assessments

### Fields

| Field | Type | Description |
|-------|------|-------------|
| `id` | UUID | Primary key |
| `property_id` | UUID | Link to specific property |
| `owner_id` | UUID | Link to property owner |
| `tax_identifier` | string | Unique tax reference |
| `country` | string | ISO country code |
| `tax_jurisdiction` | string | State/Region/Province |
| `local_tax_code` | string | Local authority tax code |
| `payment_schedule` | enum | quarterly, biannual, annual, monthly |
| `currency` | string | XOF, GHS, NGN, etc. |
| `language` | string | en, fr, pt |
| `legal_system` | enum | civil_law, common_law, mixed |
| `current_assessment` | money | Current assessed value |
| `yearly_tax_amount` | money | Annual tax due |
| `current_tax_year` | int | Active tax year |
| `is_compliant` | bool | Compliance status |
| `compliance_score` | decimal | 0-100 compliance rating |
| `property_manager_id` | UUID | Delegated manager (optional) |

### Use Case

When you need to track taxes at the **individual property level** with full features:
- Official assessments from tax authorities
- Exemption applications and tracking
- Appeal management
- Compliance scoring and reporting
- Property manager delegation

---

## Current Usage in MAAGI

| Operation | Entity Used | Reason |
|-----------|-------------|--------|
| CSV Import | `PropertyTaxAccount` | Owner-level data from spreadsheets |
| List Tax Records | `PropertyTaxAccount` | Aggregated view via declarations |
| Record Payment | `PropertyTaxAccount` (primary) | Payments linked to owner's tax account |
| Property Assessment | `TaxAccount` | Property-specific assessment tracking |
| Compliance Tracking | `TaxAccount` | Property-level compliance scoring |
| Legal Proceedings | Both | Can be linked to either level |

---

## Relationship Diagram

```
┌─────────────────────────────────────────────────────────────────┐
│                         OWNER LEVEL                              │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │              PropertyTaxAccount                           │   │
│  │  - owner_id (required)                                    │   │
│  │  - account_number_encrypted (NCC)                         │   │
│  │  - tax_center, accounting_post                            │   │
│  │  - jurisdiction_code (CI, SN, etc.)                       │   │
│  └──────────────────────────────────────────────────────────┘   │
│              │                                                   │
│              ├── TaxDeclaration (annual filing)                 │
│              ├── TaxInstallment (Q1-Q4 quarterly)               │
│              └── TaxPayment (monthly payments)                  │
└─────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────┐
│                       PROPERTY LEVEL                             │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │                    TaxAccount                             │   │
│  │  - property_id (required)                                 │   │
│  │  - owner_id                                               │   │
│  │  - tax_identifier                                         │   │
│  │  - country, currency, legal_system                        │   │
│  │  - compliance_score, is_compliant                         │   │
│  └──────────────────────────────────────────────────────────┘   │
│              │                                                   │
│              ├── PropertyTaxAssessment (official assessments)   │
│              ├── TaxDeclaration (property-specific)             │
│              ├── TaxInstallment (property-specific)             │
│              ├── TaxPayment (property-specific)                 │
│              ├── TaxExemption (exemptions applied)              │
│              ├── TaxNotice (official notices)                   │
│              └── TaxLegalProceeding (legal matters)             │
└─────────────────────────────────────────────────────────────────┘
```

---

## When to Use Which

### Use `PropertyTaxAccount` when:

1. **Importing bulk data** from CSV/Excel files
2. **Owner has single tax registration** covering multiple properties
3. **Tracking tax authority identifiers** (NCC, Tax ID)
4. **Simple payment tracking** without detailed assessments
5. **West African jurisdictions** where tax is registered by owner

### Use `TaxAccount` when:

1. **Each property needs separate tracking**
2. **Official assessments** are received per property
3. **Compliance scoring** is required
4. **Exemptions and appeals** need to be tracked
5. **Property manager delegation** is needed
6. **Detailed reporting** by property is required

---

## Future Considerations

### Option 1: Keep Both (Current)

Maintain separation for different use cases:
- `PropertyTaxAccount` for imports and owner-level tracking
- `TaxAccount` for detailed property-level management

**Pros**: Accurate representation of real-world tax systems
**Cons**: Potential confusion, duplicate payment tracking

### Option 2: Consolidate

Merge into a single flexible entity:
- Add optional `property_id` to `PropertyTaxAccount`
- Move comprehensive features from `TaxAccount`
- Single source of truth for all tax data

**Pros**: Simpler mental model, no duplicate data
**Cons**: More complex entity, migration required

### Option 3: Hierarchical

Create explicit parent-child relationship:
- `PropertyTaxAccount` as parent (owner-level)
- `TaxAccount` as child (property-level, optional)
- Clear inheritance of data

**Pros**: Best of both worlds
**Cons**: Additional complexity in queries

---

## Related Files

- Domain: `internal/modules/tax/domain/property_tax_account.go`
- Domain: `internal/modules/tax/domain/consolidated_tax_account.go`
- Repository: `internal/modules/tax/infrastructure/repositories/consolidated_tax_repository.go`
- Service: `internal/modules/tax/application/services/consolidated_tax_service.go`
- Import: `internal/modules/import/infrastructure/processors/tax_record_import_processor.go`
