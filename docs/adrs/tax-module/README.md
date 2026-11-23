# Tax Module Architecture Decision Records (ADRs)

This directory contains the Architecture Decision Records (ADRs) for the MAAGI Tax Module. These documents capture key architectural decisions, their context, consequences, and alternatives considered.

## ADR Index

| ADR | Title | Status | Date |
|-----|-------|--------|------|
| [001](./001-tax-module-architecture.md) | Tax Module Architecture | Accepted | 2025-08-13 |
| [002](./002-country-configuration-strategy.md) | Country Configuration Strategy | Accepted | 2025-08-13 |
| [003](./003-payment-processing-architecture.md) | Payment Processing Architecture | Accepted | 2025-08-13 |
| [004](./004-tax-compliance-reporting.md) | Tax Compliance and Reporting Architecture | Accepted | 2025-08-13 |
| [005](./005-database-design-decisions.md) | Database Design and GORM Implementation Decisions | Accepted | 2025-08-13 |

## Overview

The Tax Module is a comprehensive tax management system designed to handle property tax obligations across multiple West African countries. The module follows Domain-Driven Design (DDD) principles and integrates seamlessly with the broader MAAGI platform.

### Key Architectural Decisions

1. **Modular Architecture**: Clean separation of concerns with well-defined boundaries
2. **Multi-Country Support**: Configuration-driven approach supporting 5 West African countries
3. **Payment Processing**: Comprehensive payment handling with penalty calculations
4. **Compliance Tracking**: Automated compliance monitoring and reporting
5. **Database Design**: Optimized PostgreSQL schema with GORM ORM integration

### Supported Countries

- **Senegal (SN)**: Quarterly payments, Civil Law system, XOF currency
- **Ghana (GH)**: Annual payments, Common Law system, GHS currency
- **Nigeria (NG)**: Annual payments, Common Law system, NGN currency
- **Sierra Leone (SL)**: Annual payments, Common Law system, SLE currency
- **Liberia (LR)**: Annual payments, Common Law system, LRD currency

### Core Features

- **Tax Account Management**: Property tax account creation and lifecycle management
- **Payment Processing**: Single and bulk payment processing with reconciliation
- **Installment Management**: Automated installment generation and tracking
- **Declaration Handling**: Tax declaration submission and validation workflow
- **Compliance Monitoring**: Real-time compliance assessment and reporting
- **Legal Proceedings**: Management of tax-related legal actions
- **Multi-Currency Support**: Native support for West African currencies
- **Integration Ready**: Well-defined interfaces for module integration

### Technology Stack

- **Language**: Go 1.21+
- **Database**: PostgreSQL 17 with Row Level Security
- **ORM**: GORM v2
- **Testing**: Testify for unit and integration tests
- **Architecture**: Domain-Driven Design (DDD)
- **Patterns**: Repository, Service Layer, Command/Query Separation

## Reading Guide

1. Start with [ADR-001](./001-tax-module-architecture.md) for overall architecture overview
2. Review [ADR-002](./002-country-configuration-strategy.md) for multi-country support strategy
3. Understand payment handling in [ADR-003](./003-payment-processing-architecture.md)
4. Learn about compliance features in [ADR-004](./004-tax-compliance-reporting.md)
5. Review database design in [ADR-005](./005-database-design-decisions.md)

## Contributing

When making significant architectural changes to the Tax Module:

1. Create a new ADR following the established template
2. Use sequential numbering (006, 007, etc.)
3. Update this README index
4. Ensure all stakeholders review and approve
5. Update related documentation and code

## Template

Use this template for new ADRs:

```markdown
# ADR-XXX: [Title]

**Status:** [Proposed | Accepted | Rejected | Superseded]
**Date:** YYYY-MM-DD
**Deciders:** [List of decision makers]

## Context
[Describe the context and problem statement]

## Decision
[Describe the decision and its rationale]

## Consequences
### Positive
- [List positive consequences]

### Negative
- [List negative consequences]

## Alternatives Considered
[List alternatives and why they were rejected]

## Related ADRs
[List related ADRs]
```