# Tenant Module Gap Analysis & Implementation Roadmap

## Executive Summary
This document analyzes the gaps between the current tenant module implementation and the requirements specified in `tenant-management-guide.md`, providing a structured roadmap for alignment.

## Current State vs. Requirements

### 🔴 Major Gaps Identified

#### 1. Registration Process Structure
**Documentation Expects:**
- Complex registration with `agency_type`, admin user creation, payment method, localization settings, and initial data import options
- Multi-step onboarding with status tracking

**Current Implementation:**
- Simplified registration with just name, domain, and company info
- No admin user creation during registration
- No payment method integration
- No localization options in registration

#### 2. Missing Core Features

| Feature | Documentation | Current Implementation | Gap |
|---------|--------------|----------------------|-----|
| **Agency Types** | `independent_agency`, `franchise`, etc. | Not implemented | ❌ Missing |
| **Admin User Creation** | Created during registration | Separate process | ❌ Missing |
| **Payment Integration** | Stripe, Orange Money, bank transfer | Basic billing info only | ❌ Missing |
| **Data Import** | Excel/CSV import with validation | Not implemented | ❌ Missing |
| **Branding** | Logo, colors, fonts, templates | Not implemented | ❌ Missing |
| **Multi-location** | Support for franchise networks | Not implemented | ❌ Missing |
| **Document Templates** | Customizable templates | Not implemented | ❌ Missing |
| **Integrations** | Payment gateways, portals, accounting | Not implemented | ❌ Missing |

#### 3. API Endpoint Mismatches

**Documentation Endpoints:**
```
POST /api/v1/tenants/register
GET  /api/v1/tenants/{id}/onboarding/status
POST /api/v1/tenants/{id}/branding
POST /api/v1/tenants/{id}/property-config
POST /api/v1/tenants/{id}/import/validate
POST /api/v1/tenants/{id}/import/execute
PATCH /api/v1/tenants/{id}/localization
POST /api/v1/tenants/{id}/notifications/config
POST /api/v1/tenants/{id}/templates
POST /api/v1/tenants/{id}/integrations
POST /api/v1/tenants/{id}/offboarding/notice
POST /api/v1/tenants/{id}/data/export
```

**Current Implementation:**
- Only basic CRUD and onboarding endpoints
- Missing configuration, import/export, offboarding endpoints

#### 4. User Management Within Tenants
**Documentation:** Comprehensive user lifecycle management with roles, permissions, departments, supervisors
**Current:** Not integrated with tenant module

#### 5. Offboarding Process
**Documentation:** Detailed 4-phase offboarding with data export, retention policies
**Current:** Simple delete operation only

### 🟡 Partial Implementations

1. **Onboarding Workflow**
   - ✅ Has onboarding stages and steps
   - ❌ Missing detailed tracking per documentation
   - ❌ Missing estimated completion times

2. **Subscription Management**
   - ✅ Basic subscription structure exists
   - ❌ Missing plan tiers (professional, enterprise)
   - ❌ Missing usage tracking and billing

3. **Localization**
   - ✅ Basic language and currency fields
   - ❌ Missing comprehensive regional settings
   - ❌ Missing date/number formatting options

## Implementation Roadmap

### 🎯 Quick Wins (Immediate Implementation)

1. **Add agency_type field** to tenant model
2. **Link admin user** during registration
3. **Expand subscription plans** (basic, professional, enterprise)
4. **Add business_hours** to company info
5. **Implement tenant stats endpoint** properly
6. **Add webhook support** for tenant events

### Phase 1: Core Structure Enhancement (Priority: High)

#### 1. Extend Tenant Domain Model
```go
type Tenant struct {
    // ... existing fields ...
    AgencyType      AgencyType       `json:"agency_type"`
    AdminUserID     domain.ID        `json:"admin_user_id"`
    PaymentMethods  []PaymentMethod  `json:"payment_methods"`
    Localization    Localization     `json:"localization"`
    Branding        Branding         `json:"branding"`
    Integrations    []Integration    `json:"integrations"`
    DataImportInfo  DataImportInfo   `json:"data_import_info"`
}
```

#### 2. Implement Missing Types
- AgencyType enum (independent_agency, franchise, network)
- PaymentMethod structure with provider details
- Localization with full regional settings
- Branding configuration
- Integration configurations

### Phase 2: Registration & Onboarding (Priority: High)

#### 1. Enhanced Registration Endpoint
- Accept full registration payload per documentation
- Create admin user atomically with tenant
- Initialize payment method
- Set up localization

#### 2. Onboarding Improvements
- Add email verification step
- Implement branding configuration
- Add property type configuration
- Track estimated completion times

### Phase 3: Configuration Management (Priority: Medium)

#### 1. Configuration Endpoints
- `/branding` - Logo, colors, fonts
- `/property-config` - Property types and features
- `/localization` - Regional settings
- `/notifications/config` - Email/SMS setup
- `/templates` - Document templates

#### 2. Integration Framework
- Payment gateway integrations
- Property portal connections
- Accounting system sync

### Phase 4: Data Management (Priority: Medium)

#### 1. Import/Export
- Template generation
- Data validation
- Batch import with progress tracking
- Full data export for offboarding

#### 2. User Management Integration
- Link users to tenants properly
- Implement department/supervisor hierarchy
- Role-based access per tenant

### Phase 5: Offboarding & Compliance (Priority: Low)

#### 1. Offboarding Workflow
- Notice period management
- Data export generation
- Service suspension steps
- Data retention policies

#### 2. Audit & Compliance
- Activity logging
- Data retention compliance
- GDPR/privacy support

## Architecture Recommendation

Consider splitting the tenant module into sub-modules for better maintainability:

```
internal/modules/tenant/
├── core/           # Basic tenant management
├── onboarding/     # Onboarding workflow
├── config/         # Configuration management
├── billing/        # Subscription & billing
├── integration/    # External integrations
└── migration/      # Import/export/offboarding
```

This modular approach allows for:
- Gradual implementation of missing features
- Better separation of concerns
- Easier testing and maintenance
- Independent deployment of sub-modules

## Implementation Status

### Completed
- [x] Gap analysis documentation
- [ ] Quick Wins implementation
- [ ] Phase 1: Core Structure Enhancement
- [ ] Phase 2: Registration & Onboarding
- [ ] Phase 3: Configuration Management
- [ ] Phase 4: Data Management
- [ ] Phase 5: Offboarding & Compliance

## Next Steps

1. Implement Quick Wins (immediate)
2. Complete Phase 1 Core Structure Enhancement
3. Create unit tests for new functionality
4. Update API documentation
5. Plan Phase 2 implementation timeline

## Risk Mitigation

### Backward Compatibility
- Maintain existing endpoints while adding new ones
- Use versioning for breaking changes
- Provide migration scripts for existing data

### Data Migration
- Create migration scripts for existing tenants
- Ensure zero downtime during updates
- Provide rollback procedures

### Testing Strategy
- Unit tests for all new domain logic
- Integration tests for new endpoints
- End-to-end tests for critical workflows
- Performance tests for bulk operations

## Success Metrics

- **Coverage**: % of documented features implemented
- **Quality**: Test coverage > 80% for new code
- **Performance**: API response time < 200ms for 95% of requests
- **Adoption**: Successful migration of existing tenants
- **Stability**: Zero critical bugs in production

## Appendix

### Sample Enhanced Registration Request
```json
{
  "agency_name": "Premium Real Estate Dakar",
  "agency_type": "independent_agency",
  "admin_email": "admin@premiumrealestate.sn",
  "admin_first_name": "Aminata",
  "admin_last_name": "Diallo",
  "admin_password": "SecurePassword123!",
  "address": {
    "street": "Avenue Léopold Sédar Senghor",
    "city": "Dakar",
    "region": "Dakar",
    "postal_code": "12500",
    "country": "SN"
  },
  "contact": {
    "phone": "+221771234567",
    "email": "contact@premiumrealestate.sn",
    "website": "https://premiumrealestate.sn"
  },
  "subscription_plan": "professional",
  "payment_method": {
    "type": "card",
    "provider": "stripe"
  },
  "localization": {
    "primary_language": "fr",
    "timezone": "Africa/Dakar",
    "currency": "XOF"
  }
}
```

### Timeline Estimate
- Quick Wins: 1-2 days
- Phase 1: 3-5 days
- Phase 2: 5-7 days
- Phase 3: 7-10 days
- Phase 4: 10-14 days
- Phase 5: 5-7 days

Total estimated time: 31-45 days for full implementation

---
*Document created: 2025-08-15*
*Last updated: 2025-08-15*
*Author: System Architecture Team*