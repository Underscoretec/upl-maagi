# Design Proposal: Tenant-Property Assignment Workflow Gap

**Date**: September 8, 2025  
**Author**: Claude  
**Status**: Draft  
**Priority**: High

## Executive Summary

This proposal addresses a critical workflow gap in the MAAGI property management system where tenant users cannot access lease information or submit maintenance requests because they lack associated tenant profiles and active lease agreements in the rental module.

## Table of Contents

1. [Problem Statement](#problem-statement)
2. [Current State Analysis](#current-state-analysis)
3. [Proposed Solutions](#proposed-solutions)
4. [Recommended Implementation Plan](#recommended-implementation-plan)
5. [Technical Implementation Details](#technical-implementation-details)
6. [Benefits and Impact](#benefits-and-impact)
7. [Risk Assessment](#risk-assessment)
8. [Timeline and Milestones](#timeline-and-milestones)

## Problem Statement

### Current Issues
- **Disconnected User Types**: Tenant users exist in `user_management.users` but have no corresponding `rental.tenant_profiles`
- **Missing Lease Agreements**: No lease records exist to link tenants with properties
- **Broken User Journey**: Tenant users cannot:
  - View their lease information
  - Submit maintenance requests for their properties
  - Access property-specific features
- **Frontend Expectations**: The maintenance request form assumes tenants have active leases

### Impact
- **User Experience**: Tenant users face a broken experience with 403 errors
- **Business Operations**: Property managers cannot properly manage tenant relationships
- **System Integrity**: Incomplete data model prevents core functionality

## Current State Analysis

### Database State
```sql
-- Current situation:
-- ✅ Properties exist: 3 demo properties available
-- ✅ Tenant user exists: tenant01@maagi-demo.com with 'tenant' role
-- ❌ No tenant profiles in rental.tenant_profiles
-- ❌ No leases in rental.leases
-- ❌ No property-tenant associations
```

### System Architecture
```mermaid
graph TD
    A[User Management] -->|User Account| B["tenant01@maagi-demo.com"]
    C[Rental Module] -->|Tenant Profile| D[MISSING]
    E[Property Module] -->|Properties| F[3 Demo Properties]
    D -->|Lease Agreement| G[MISSING]
    G -->|Links| F
    B -.->|No Connection| D
```

### API Workflow Gap
1. **Authentication**: ✅ Tenant can login
2. **Authorization**: ✅ Tenant has correct role and permissions
3. **Tenant Profile**: ❌ Missing in rental module
4. **Lease Agreement**: ❌ No property assignment
5. **Feature Access**: ❌ Cannot use tenant features

## Proposed Solutions

### Option A: Automated Tenant Profile Creation (Recommended)

#### Overview
Automatically create tenant profiles when tenant users first login or when they are created in the system.

#### Implementation
```typescript
// Authentication Service Enhancement
export class AuthService {
  async login(credentials: LoginCredentials): Promise<LoginResponse> {
    const user = await this.validateCredentials(credentials);
    
    // Auto-create tenant profile for tenant users
    if (user.userType === 'tenant' && !user.tenantProfile) {
      await this.createTenantProfile(user);
    }
    
    return this.generateTokens(user);
  }

  private async createTenantProfile(user: User): Promise<void> {
    await this.rentalService.createTenantProfile({
      user_id: user.id,
      first_name: user.firstName,
      last_name: user.lastName,
      email: user.email,
      phone: user.phone,
      status: 'active',
      verification_status: 'auto_verified'
    });
  }
}
```

#### Pros
- Seamless user experience
- No manual intervention required
- Consistent data integrity
- Scalable solution

#### Cons
- May create profiles for inactive tenants
- Requires careful permission management

### Option B: Admin-Managed Tenant Assignment

#### Overview
Provide administrative tools for property managers to assign tenants to properties through a management interface.

#### Implementation
```vue
<!-- Admin Dashboard Component -->
<template>
  <div class="tenant-lease-management">
    <h2>Assign Tenant to Property</h2>
    
    <form @submit="createLease">
      <SelectField
        label="Tenant User"
        :options="tenantUsers"
        v-model="leaseForm.tenantUserId"
        display-key="email"
      />
      
      <SelectField
        label="Property"
        :options="availableProperties"
        v-model="leaseForm.propertyId"
        display-key="property_code"
      />
      
      <MoneyField
        label="Monthly Rent"
        v-model="leaseForm.monthlyRent"
        currency="XOF"
      />
      
      <DateField label="Start Date" v-model="leaseForm.startDate" />
      <DateField label="End Date" v-model="leaseForm.endDate" />
      
      <Checkbox 
        label="Auto-activate lease"
        v-model="leaseForm.autoActivate"
      />
      
      <button type="submit">Create & Assign Lease</button>
    </form>
  </div>
</template>
```

#### API Endpoint
```typescript
POST /api/v1/rental/leases/assign-tenant
{
  "property_id": "550e8400-e29b-41d4-a716-446655440401",
  "tenant_user_email": "tenant01@maagi-demo.com",
  "monthly_rent": { "amount": 75000000, "currency": "XOF" },
  "security_deposit": { "amount": 150000000, "currency": "XOF" },
  "start_date": "2024-01-01",
  "end_date": "2024-12-31",
  "auto_activate": true
}
```

#### Pros
- Full control over tenant assignments
- Verification process can be enforced
- Audit trail of assignments
- Flexible lease terms

#### Cons
- Manual process required
- Potential bottleneck for large operations
- Delayed tenant access to features

### Option C: Self-Service Tenant Registration

#### Overview
Allow tenants to apply for properties through a self-service portal with landlord approval workflow.

#### Implementation
```typescript
// Enhanced Tenant Registration
POST /api/v1/auth/register/tenant
{
  "email": "newten   ant@example.com",
  "password": "securePassword123",
  "first_name": "New",
  "last_name": "Tenant",
  "phone": "+2251771234567",
  "property_interest": {
    "property_code": "TST01-DEMO1-X",
    "desired_move_in": "2024-02-01",
    "lease_duration_months": 12
  },
  "documents": {
    "id_verification": "base64_encoded_id",
    "proof_of_income": "base64_encoded_document"
  }
}
```

#### Workflow
1. Tenant registers and selects property
2. System creates pending tenant profile
3. Landlord/Manager reviews application
4. Upon approval, lease is created
5. Tenant gains access to features

#### Pros
- Scalable for multiple properties
- Built-in verification process
- Tenant data collection upfront
- Modern user experience

#### Cons
- Complex implementation
- Requires approval workflow
- Longer time to tenant activation

## Recommended Implementation Plan

### Phase 1: Immediate Resolution (1-2 days)

#### Objective
Fix the immediate issue for existing tenant users like tenant01@maagi-demo.com

#### Implementation Steps

1. **Create Migration for Sample Data**
```sql
-- Migration: 20250908_add_tenant_profile_and_lease.sql
-- +goose Up
-- +goose StatementBegin

-- Create tenant profile for existing tenant01 user
INSERT INTO rental.tenant_profiles (
  id, 
  tenant_id, 
  user_id, 
  first_name, 
  last_name, 
  email, 
  phone, 
  status, 
  verification_status,
  employment_status,
  created_at, 
  updated_at,
  created_by,
  updated_by
) VALUES (
  uuid_generate_v4(),
  '550e8400-e29b-41d4-a716-446655440001', -- Organization tenant ID
  '90ce7777-6748-43fb-a179-87a667834fe9', -- User ID
  'Tenant', 
  'One', 
  'tenant01@maagi-demo.com', 
  '+2251771234567',
  'active', 
  'verified',
  'employed',
  NOW(), 
  NOW(),
  '550e8400-e29b-41d4-a716-446655440001',
  '550e8400-e29b-41d4-a716-446655440001'
) ON CONFLICT (user_id) DO NOTHING;

-- Create active lease for tenant01
WITH tenant_profile AS (
  SELECT id FROM rental.tenant_profiles 
  WHERE user_id = '90ce7777-6748-43fb-a179-87a667834fe9'
)
INSERT INTO rental.leases (
  id,
  tenant_id,
  lease_number,
  property_id,
  tenant_profile_id,
  lease_type,
  status,
  start_date,
  end_date,
  monthly_rent,
  security_deposit,
  payment_day,
  auto_renew,
  created_at,
  updated_at,
  created_by,
  updated_by
) SELECT
  uuid_generate_v4(),
  '550e8400-e29b-41d4-a716-446655440001',
  'LEASE-2024-DEMO-001',
  '550e8400-e29b-41d4-a716-446655440401', -- Demo property TST01-DEMO1-X
  tenant_profile.id,
  'residential',
  'active',
  '2024-01-01'::date,
  '2024-12-31'::date,
  750000.00, -- 750,000 XOF monthly rent
  1500000.00, -- 1,500,000 XOF security deposit
  5, -- Payment due on 5th of each month
  true,
  NOW(),
  NOW(),
  '550e8400-e29b-41d4-a716-446655440001',
  '550e8400-e29b-41d4-a716-446655440001'
FROM tenant_profile
WHERE NOT EXISTS (
  SELECT 1 FROM rental.leases 
  WHERE tenant_profile_id = tenant_profile.id
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM rental.leases 
WHERE lease_number = 'LEASE-2024-DEMO-001';

DELETE FROM rental.tenant_profiles 
WHERE user_id = '90ce7777-6748-43fb-a179-87a667834fe9';
-- +goose StatementEnd
```

2. **Run Migration**
```bash
goose -dir internal/infrastructure/database/migrations postgres \
  "host=localhost user=maagi_user dbname=maagi_db password=maagi_password sslmode=disable" up
```

3. **Test Maintenance Request Flow**
- Login as tenant01@maagi-demo.com
- Navigate to maintenance request form
- Verify property is loaded from lease
- Submit test maintenance request

### Phase 2: Automated Profile Creation (1 week)

#### Objective
Implement automatic tenant profile creation for all tenant users

#### Implementation Steps

1. **Enhance Authentication Service**
```go
// internal/modules/auth/application/services/auth_service.go
func (s *AuthService) PostLoginHook(user *User) error {
    if user.UserType == "tenant" {
        // Check if tenant profile exists
        profile, err := s.rentalService.GetTenantProfileByUserID(user.ID)
        if err == ErrNotFound {
            // Create tenant profile
            _, err = s.rentalService.CreateTenantProfile(&CreateTenantProfileRequest{
                UserID:    user.ID,
                FirstName: user.FirstName,
                LastName:  user.LastName,
                Email:     user.Email,
                Phone:     user.Phone,
                Status:    "active",
            })
            if err != nil {
                return fmt.Errorf("failed to create tenant profile: %w", err)
            }
        }
    }
    return nil
}
```

2. **Add Database Trigger**
```sql
-- Trigger to auto-create tenant profiles
CREATE OR REPLACE FUNCTION auto_create_tenant_profile()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.user_type = 'tenant' THEN
        INSERT INTO rental.tenant_profiles (
            id, tenant_id, user_id, first_name, last_name, 
            email, phone, status, verification_status, 
            created_at, updated_at
        ) VALUES (
            uuid_generate_v4(),
            NEW.tenant_id,
            NEW.id,
            NEW.first_name,
            NEW.last_name,
            NEW.email,
            NEW.phone,
            'active',
            'pending',
            NOW(),
            NOW()
        ) ON CONFLICT (user_id) DO NOTHING;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER create_tenant_profile_on_user_insert
AFTER INSERT ON user_management.users
FOR EACH ROW
EXECUTE FUNCTION auto_create_tenant_profile();
```

### Phase 3: Admin Management Interface (2 weeks)

#### Objective
Build comprehensive admin tools for tenant-property management

#### Features
- Tenant assignment dashboard
- Bulk import functionality
- Lease management interface
- Reporting and analytics

#### Components

1. **Tenant Assignment Dashboard**
```vue
<!-- src/features/admin/views/TenantAssignmentView.vue -->
<template>
  <div class="tenant-assignment">
    <PageHeader title="Tenant Property Assignment" />
    
    <div class="assignment-stats">
      <StatCard 
        title="Unassigned Tenants" 
        :value="unassignedTenants.length"
        icon="users"
      />
      <StatCard 
        title="Available Properties" 
        :value="availableProperties.length"
        icon="building"
      />
      <StatCard 
        title="Active Leases" 
        :value="activeLeases.length"
        icon="file-text"
      />
    </div>

    <div class="assignment-interface">
      <TenantList 
        :tenants="unassignedTenants"
        @select="selectTenant"
      />
      
      <PropertyList 
        :properties="availableProperties"
        @select="selectProperty"
      />
      
      <LeaseCreationForm
        :tenant="selectedTenant"
        :property="selectedProperty"
        @create="createLease"
      />
    </div>
  </div>
</template>
```

2. **Bulk Import API**
```typescript
// POST /api/v1/rental/tenants/bulk-import
export interface BulkTenantImportRequest {
  tenants: Array<{
    email: string;
    first_name: string;
    last_name: string;
    phone?: string;
    property_code: string;
    monthly_rent: number;
    lease_start: string;
    lease_end: string;
  }>;
  options: {
    auto_create_users: boolean;
    auto_activate_leases: boolean;
    send_welcome_emails: boolean;
  };
}
```

## Technical Implementation Details

### Database Schema Enhancements

```sql
-- Add metadata to track assignment method
ALTER TABLE rental.leases
ADD COLUMN assignment_method VARCHAR(50) DEFAULT 'manual',
ADD COLUMN assigned_by UUID REFERENCES user_management.users(id),
ADD COLUMN assignment_notes TEXT;

-- Add auto-creation tracking
ALTER TABLE rental.tenant_profiles
ADD COLUMN auto_created BOOLEAN DEFAULT FALSE,
ADD COLUMN auto_created_at TIMESTAMP;

-- Index for faster lookups
CREATE INDEX idx_leases_tenant_profile ON rental.leases(tenant_profile_id);
CREATE INDEX idx_tenant_profiles_user ON rental.tenant_profiles(user_id);
```

### API Service Enhancements

```go
// internal/modules/rental/application/services/tenant_assignment_service.go
package services

type TenantAssignmentService struct {
    leaseRepo         LeaseRepository
    tenantProfileRepo TenantProfileRepository
    propertyRepo      PropertyRepository
    userRepo          UserRepository
}

func (s *TenantAssignmentService) AssignTenantToProperty(
    ctx context.Context,
    req *AssignTenantRequest,
) (*Lease, error) {
    // 1. Validate property exists and is available
    property, err := s.propertyRepo.GetByID(ctx, req.PropertyID)
    if err != nil {
        return nil, fmt.Errorf("property not found: %w", err)
    }
    
    if property.Status != "available" {
        return nil, ErrPropertyNotAvailable
    }
    
    // 2. Get or create tenant profile
    profile, err := s.ensureTenantProfile(ctx, req.TenantUserID)
    if err != nil {
        return nil, fmt.Errorf("failed to ensure tenant profile: %w", err)
    }
    
    // 3. Create lease agreement
    lease := &Lease{
        PropertyID:       req.PropertyID,
        TenantProfileID:  profile.ID,
        MonthlyRent:      req.MonthlyRent,
        SecurityDeposit:  req.SecurityDeposit,
        StartDate:        req.StartDate,
        EndDate:          req.EndDate,
        Status:           "pending",
        AssignmentMethod: req.AssignmentMethod,
        AssignedBy:       req.AssignedBy,
    }
    
    if err := s.leaseRepo.Create(ctx, lease); err != nil {
        return nil, fmt.Errorf("failed to create lease: %w", err)
    }
    
    // 4. Auto-activate if requested
    if req.AutoActivate {
        if err := s.activateLease(ctx, lease.ID); err != nil {
            return nil, fmt.Errorf("failed to activate lease: %w", err)
        }
        lease.Status = "active"
    }
    
    return lease, nil
}

func (s *TenantAssignmentService) ensureTenantProfile(
    ctx context.Context,
    userID uuid.UUID,
) (*TenantProfile, error) {
    // Check if profile exists
    profile, err := s.tenantProfileRepo.GetByUserID(ctx, userID)
    if err == nil {
        return profile, nil
    }
    
    if err != ErrNotFound {
        return nil, err
    }
    
    // Get user details
    user, err := s.userRepo.GetByID(ctx, userID)
    if err != nil {
        return nil, fmt.Errorf("user not found: %w", err)
    }
    
    // Create profile
    profile = &TenantProfile{
        UserID:             userID,
        FirstName:          user.FirstName,
        LastName:           user.LastName,
        Email:              user.Email,
        Phone:              user.Phone,
        Status:             "active",
        VerificationStatus: "pending",
        AutoCreated:        true,
        AutoCreatedAt:      time.Now(),
    }
    
    if err := s.tenantProfileRepo.Create(ctx, profile); err != nil {
        return nil, fmt.Errorf("failed to create profile: %w", err)
    }
    
    return profile, nil
}
```

### Frontend Integration

```typescript
// src/services/TenantAssignmentService.ts
export class TenantAssignmentService {
  private api: ApiClient;

  constructor(api: ApiClient) {
    this.api = api;
  }

  async assignTenant(request: TenantAssignmentRequest): Promise<Lease> {
    const response = await this.api.post('/api/v1/rental/leases/assign-tenant', request);
    return response.data;
  }

  async bulkImportTenants(file: File): Promise<BulkImportResult> {
    const formData = new FormData();
    formData.append('file', file);
    
    const response = await this.api.post('/api/v1/rental/tenants/bulk-import', formData, {
      headers: { 'Content-Type': 'multipart/form-data' }
    });
    
    return response.data;
  }

  async getUnassignedTenants(): Promise<TenantUser[]> {
    const response = await this.api.get('/api/v1/rental/tenants/unassigned');
    return response.data;
  }

  async getAvailableProperties(): Promise<Property[]> {
    const response = await this.api.get('/api/v1/properties/available');
    return response.data;
  }
}
```

## Benefits and Impact

### Immediate Benefits
- **Restored Functionality**: Tenant users can access all features
- **Improved UX**: No more 403 errors or broken workflows
- **Data Integrity**: Complete tenant-property relationships

### Long-term Benefits
- **Scalability**: Automated processes handle growth
- **Efficiency**: Reduced manual administration
- **Compliance**: Proper audit trails and data tracking
- **Analytics**: Better insights into tenant-property relationships

### Business Impact
- **Customer Satisfaction**: Tenants have seamless experience
- **Operational Efficiency**: Reduced support tickets
- **Revenue Protection**: Proper lease tracking ensures rent collection
- **Growth Enablement**: System can handle more properties and tenants

## Risk Assessment

### Technical Risks
| Risk | Probability | Impact | Mitigation |
|------|------------|--------|------------|
| Data migration errors | Low | High | Comprehensive testing, rollback plan |
| Performance impact | Low | Medium | Database indexing, caching |
| Integration issues | Medium | Medium | Phased rollout, feature flags |

### Business Risks
| Risk | Probability | Impact | Mitigation |
|------|------------|--------|------------|
| User confusion | Low | Low | Clear documentation, training |
| Data privacy concerns | Low | High | Proper access controls, audit logs |
| Compliance issues | Low | Medium | Legal review, data retention policies |

## Timeline and Milestones

### Week 1: Immediate Fix
- Day 1: Create and test migration
- Day 2: Deploy to production
- Day 3: Verify tenant access
- Day 4-5: Monitor and support

### Week 2-3: Automated Profile Creation
- Week 2: Implement service changes
- Week 3: Testing and deployment

### Week 4-6: Admin Interface
- Week 4: UI development
- Week 5: API integration
- Week 6: Testing and deployment

### Success Criteria
- ✅ All tenant users can access their properties
- ✅ Maintenance requests work for all tenants
- ✅ Admin can assign tenants to properties
- ✅ Bulk import functionality operational
- ✅ Zero 403 errors for valid tenant operations

## Conclusion

This proposal provides a comprehensive solution to the tenant-property assignment workflow gap. The phased approach ensures immediate problem resolution while building towards a robust, scalable system for managing tenant-property relationships.

### Next Steps
1. Review and approve proposal
2. Implement Phase 1 (immediate fix)
3. Plan Phase 2 implementation
4. Gather feedback from stakeholders

### Approval

| Role | Name | Date | Signature |
|------|------|------|-----------|
| Technical Lead | | | |
| Product Manager | | | |
| Engineering Manager | | | |

---

**Document Version**: 1.0  
**Last Updated**: September 8, 2025  
**Distribution**: Engineering, Product, Operations
