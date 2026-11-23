# ADR-002: Country Configuration Strategy

**Status:** Accepted  
**Date:** 2025-08-13  
**Deciders:** Claude Code Development Team  

## Context

Different West African countries have varying tax systems, legal frameworks, payment schedules, and compliance requirements. We need a flexible approach to handle these differences without hardcoding country-specific logic throughout the codebase.

## Decision

We will implement a **configuration-driven approach** using the `CountryTaxConfig` domain model with the following strategy:

### 1. Configuration Structure
```go
type CountryTaxConfig struct {
    CountryCode         string              // ISO country code
    CountryName         string              // Full country name
    Currency            string              // Local currency
    PaymentSchedule     PaymentScheduleType // Annual/Quarterly
    LegalSystem         LegalSystemType     // Common/Civil Law
    Language            string              // Primary language
    
    // Payment Configuration
    PaymentDeadlines    PaymentDeadlineList // Specific due dates
    GracePeriodDays     int                 // Late payment grace period
    PenaltyRate         float64             // Monthly penalty rate
    MaxPenaltyRate      float64             // Maximum penalty cap
    
    // Declaration Configuration
    DeclarationCycle    DeclarationType     // Annual/Biannual
    DeclarationDeadline string              // MM-DD format
    AmendmentPeriodDays int                 // Time to amend declarations
    
    // Tax Rates
    TaxRates           TaxRateMap          // Property type → rate mapping
    ExemptionThreshold Money               // Minimum taxable amount
}
```

### 2. Built-in Country Configurations
- **Senegal (SN)**: Quarterly payments, Civil Law, French language
- **Ghana (GH)**: Annual payments, Common Law, English language  
- **Nigeria (NG)**: Annual payments, Common Law, English language
- **Sierra Leone (SL)**: Annual payments, Common Law, English language
- **Liberia (LR)**: Annual payments, Common Law, English language

### 3. Configuration Access Patterns
- Static configurations defined in domain layer
- Runtime access via repository pattern
- Validation against country configurations during entity creation

### 4. Extensibility Approach
- New countries added by extending configuration maps
- Database-driven configurations for runtime modifications
- Version control for configuration changes

## Consequences

### Positive
- ✅ **Flexibility**: Easy to support new countries
- ✅ **Maintainability**: Country logic centralized in configuration
- ✅ **Validation**: Consistent validation across the system
- ✅ **Testability**: Configurations can be easily mocked
- ✅ **Compliance**: Accurate representation of local tax laws

### Negative
- ❌ **Configuration complexity**: Requires accurate country research
- ❌ **Maintenance overhead**: Need to update configurations when laws change
- ❌ **Validation complexity**: More validation rules to maintain

## Implementation Details

### Country-Specific Features
1. **Payment Schedules**:
   - Senegal: Quarterly (March, June, September, December)
   - Others: Annual (typically March/April)

2. **Legal Systems**:
   - Senegal: Civil Law (French-influenced)
   - Others: Common Law (British-influenced)

3. **Penalty Calculations**:
   - Grace periods: 5-30 days depending on country
   - Monthly penalty rates: 2-10% depending on country
   - Maximum penalty caps: 50% of original amount

4. **Currency Support**:
   - XOF: West African CFA franc (Senegal)
   - GHS: Ghanaian cedi (Ghana)
   - NGN: Nigerian naira (Nigeria)
   - SLE: Sierra Leonean leone (Sierra Leone)
   - LRD: Liberian dollar (Liberia)

## Alternatives Considered

1. **Hardcoded country logic**: Rejected due to maintainability issues
2. **External configuration service**: Rejected due to system complexity
3. **Plugin architecture**: Rejected due to deployment complexity

## Related ADRs
- ADR-001: Tax Module Architecture
- ADR-003: Payment Processing Architecture
- ADR-004: Tax Compliance and Reporting