# ADR-001: Tax Module Architecture

**Status:** Accepted  
**Date:** 2025-08-13  
**Deciders:** Claude Code Development Team  

## Context

The MAAGI platform needs a comprehensive tax management system to handle property tax obligations across multiple West African countries (Senegal, Ghana, Nigeria, Sierra Leone, Liberia). Each country has different tax rates, payment schedules, legal systems, and compliance requirements.

## Decision

We will implement a domain-driven design (DDD) approach for the tax module with the following architectural decisions:

### 1. Modular Architecture
- **Tax Module** as a bounded context within the MAAGI system
- Clean separation from other modules (Property, Rental, Financial)
- Well-defined interfaces for cross-module communication

### 2. Layered Architecture
```
Presentation Layer (API/Handlers)
├── Application Layer (Services)
├── Domain Layer (Business Logic)
└── Infrastructure Layer (Repositories/Database)
```

### 3. Core Domain Models
- **TaxAccount**: Represents a property's tax obligation
- **TaxPayment**: Records tax payments and penalties
- **TaxInstallment**: Manages payment schedules
- **TaxDeclaration**: Handles tax declarations and amendments
- **CountryTaxConfig**: Country-specific tax configurations

### 4. Multi-Country Support
- Configuration-driven approach for different tax systems
- Built-in support for 5 West African countries
- Extensible design for future countries

## Consequences

### Positive
- ✅ **Maintainable**: Clear separation of concerns
- ✅ **Testable**: Each layer can be tested independently
- ✅ **Scalable**: Easy to add new countries and tax types
- ✅ **Domain-focused**: Business logic encapsulated in domain models
- ✅ **Integration-ready**: Well-defined interfaces for other modules

### Negative
- ❌ **Complexity**: More complex than a simple CRUD approach
- ❌ **Learning curve**: Requires understanding of DDD principles
- ❌ **Initial overhead**: More upfront design and implementation effort

## Alternatives Considered

1. **Simple CRUD approach**: Rejected due to complex business rules
2. **Single-country design**: Rejected due to multi-country requirements
3. **Microservice approach**: Rejected due to system size and complexity

## Related ADRs
- ADR-002: Country Configuration Strategy
- ADR-003: Payment Processing Architecture
- ADR-004: Tax Compliance and Reporting