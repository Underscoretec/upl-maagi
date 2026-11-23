# Agency-Managed Renter Workflow Proposal

## Executive Summary

This proposal addresses critical workflow gaps in the MAAGI system for agency-managed renter onboarding. Currently, agencies must execute 5+ separate API calls to onboard a single renter, with no bulk operations or invitation systems available. This document proposes streamlined solutions using existing modules.

## Current State Analysis

### Existing Workflow (5-Step Manual Process)

The current system requires agencies to manually coordinate multiple API calls across different modules:

#### Step 1: Create User Account
```bash
POST /api/v1/auth/register
```
```json
{
  "email": "tenant@example.com",
  "password": "temporaryPassword123",
  "first_name": "John",
  "last_name": "Doe",
  "preferred_language": "en"
}
```

#### Step 2: Assign Renter Role
```bash
POST /api/v1/users/{user_id}/roles
```
```json
{
  "role_ids": ["renter_role_uuid"]
}
```

#### Step 3: Create Tenant Profile
```bash
POST /api/v1/rental/tenant-profiles
```
```json
{
  "tenant_user_id": "user_uuid_from_step1",
  "phone_number": "+1234567890",
  "date_of_birth": "1990-01-01",
  "employment_status": "employed",
  "monthly_income": {"amount": 5000, "currency": "USD"}
}
```

#### Step 4: Verify Tenant
```bash
POST /api/v1/rental/tenant-profiles/{id}/verify
```

#### Step 5: Create Lease Agreement
```bash
POST /api/v1/rental/leases
```
```json
{
  "property_id": "uuid",
  "tenant_user_id": "uuid",
  "landlord_id": "uuid",
  "monthly_rent": {"amount": 500000, "currency": "XOF"},
  "start_date": "2024-01-01",
  "end_date": "2024-12-31"
}
```

### Current Architecture

**Existing Modules:**
- `auth` - User registration and authentication
- `user` - User management and roles
- `rental` - Tenant profiles and lease management
- `property` - Property management

**Note:** There is no dedicated `agency` module currently in the system.

### Identified Workflow Gaps

1. **No Streamlined User Creation** - Agencies cannot create users with pre-assigned roles
2. **No Invitation System** - Agencies must set passwords for renters
3. **No Bulk Operations** - Each renter requires individual API calls
4. **No Progress Tracking** - No visibility into incomplete profiles
5. **No Automated Notifications** - Manual communication required
6. **No Transaction Rollback** - Partial failures leave inconsistent state

## Proposed Solutions

### Solution 1: Extend Rental Module (Recommended)

Since the rental module already manages tenant profiles and leases, extend it to handle the complete onboarding workflow.

#### New Endpoints in Rental Module

##### 1. Streamlined Renter Onboarding
```bash
POST /api/v1/rental/renters/onboard
```

**Request:**
```json
{
  "email": "tenant@example.com",
  "first_name": "John",
  "last_name": "Doe",
  "phone_number": "+1234567890",
  "date_of_birth": "1990-01-01",
  "employment_status": "employed",
  "monthly_income": {"amount": 5000, "currency": "USD"},
  "send_invitation": true,
  "auto_verify": false
}
```

**Response:**
```json
{
  "user_id": "uuid",
  "tenant_profile_id": "uuid",
  "invitation_status": "sent",
  "onboarding_status": "pending_activation"
}
```

**Implementation Logic:**
```go
func (s *RentalService) OnboardRenter(ctx context.Context, req OnboardRenterRequest) (*OnboardRenterResponse, error) {
    // 1. Begin transaction
    tx := s.db.Begin()
    
    // 2. Create user via auth service
    user, err := s.authService.CreateUser(ctx, req.ToUserRequest())
    if err != nil {
        tx.Rollback()
        return nil, err
    }
    
    // 3. Assign renter role
    err = s.userService.AssignRole(ctx, user.ID, "renter")
    if err != nil {
        tx.Rollback()
        return nil, err
    }
    
    // 4. Create tenant profile
    profile, err := s.CreateTenantProfile(ctx, req.ToProfileRequest(user.ID))
    if err != nil {
        tx.Rollback()
        return nil, err
    }
    
    // 5. Send invitation if requested
    if req.SendInvitation {
        err = s.notificationService.SendRenterInvitation(ctx, user.Email)
        if err != nil {
            // Log but don't fail transaction
            log.Errorf("Failed to send invitation: %v", err)
        }
    }
    
    // 6. Commit transaction
    tx.Commit()
    
    // 7. Publish event
    s.eventBus.Publish("rental.renter.onboarded", RenterOnboardedEvent{
        UserID: user.ID,
        ProfileID: profile.ID,
    })
    
    return &OnboardRenterResponse{...}, nil
}
```

##### 2. Bulk Renter Import
```bash
POST /api/v1/rental/renters/bulk-import
```

**Request:**
```json
{
  "renters": [
    {
      "email": "tenant1@example.com",
      "first_name": "John",
      "last_name": "Doe",
      "phone_number": "+1234567890"
    },
    {
      "email": "tenant2@example.com",
      "first_name": "Jane",
      "last_name": "Smith",
      "phone_number": "+0987654321"
    }
  ],
  "send_invitations": true,
  "skip_on_error": true
}
```

**Response:**
```json
{
  "successful": 2,
  "failed": 0,
  "results": [
    {
      "email": "tenant1@example.com",
      "user_id": "uuid1",
      "tenant_profile_id": "uuid2",
      "status": "success"
    },
    {
      "email": "tenant2@example.com",
      "user_id": "uuid3",
      "tenant_profile_id": "uuid4",
      "status": "success"
    }
  ]
}
```

##### 3. Renter Invitation System
```bash
POST /api/v1/rental/renters/{tenant_profile_id}/invite
```

**Request:**
```json
{
  "invitation_type": "profile_completion",
  "custom_message": "Welcome to our property management system",
  "expiry_days": 7
}
```

##### 4. Onboarding Status Tracking
```bash
GET /api/v1/rental/renters/{tenant_profile_id}/onboarding-status
```

**Response:**
```json
{
  "tenant_profile_id": "uuid",
  "status": "in_progress",
  "steps_completed": {
    "user_created": true,
    "role_assigned": true,
    "profile_created": true,
    "documents_uploaded": false,
    "verification_complete": false,
    "lease_signed": false
  },
  "next_action": "upload_documents",
  "completion_percentage": 50
}
```

### Solution 2: Create Agency Management Service (Alternative)

Create a new orchestration service that coordinates between existing modules.

#### New Agency Service Structure
```
internal/modules/agency/
├── domain/
│   └── agency_workflows.go
├── application/
│   └── services/
│       ├── renter_onboarding_service.go
│       └── bulk_operations_service.go
├── infrastructure/
│   └── orchestrator/
│       └── workflow_coordinator.go
└── interfaces/
    └── http/
        └── handlers/
            └── agency_handler.go
```

**Pros:**
- Clean separation of concerns
- Dedicated agency workflows
- Easier to extend with agency-specific features

**Cons:**
- Adds complexity with new module
- Requires coordination between more services
- Potential for distributed transaction issues

### Solution 3: Extend User Module (Not Recommended)

Add renter management to the existing user module.

**Why Not Recommended:**
- Violates single responsibility principle
- User module should focus on authentication/authorization
- Rental-specific logic doesn't belong in user management

## Implementation Recommendations

### Phase 1: Quick Wins (Week 1-2)
1. Implement streamlined onboarding endpoint in rental module
2. Add basic invitation system using existing notification infrastructure
3. Create onboarding status tracking

### Phase 2: Enhanced Features (Week 3-4)
1. Implement bulk import functionality
2. Add CSV upload support
3. Create progress dashboard APIs
4. Implement retry mechanisms for failed operations

### Phase 3: Advanced Workflows (Week 5-6)
1. Add workflow templates for different property types
2. Implement automated document verification
3. Create agency dashboard endpoints
4. Add comprehensive audit logging

## Database Schema Changes

### New Tables Required

```sql
-- Invitation tracking
CREATE TABLE rental.renter_invitations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_profile_id UUID NOT NULL REFERENCES rental.tenant_profiles(id),
    invitation_token VARCHAR(255) UNIQUE NOT NULL,
    invitation_type VARCHAR(50) NOT NULL,
    sent_at TIMESTAMP NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMP NOT NULL,
    accepted_at TIMESTAMP,
    status VARCHAR(50) DEFAULT 'pending',
    created_by UUID NOT NULL,
    metadata JSONB
);

-- Onboarding status tracking
CREATE TABLE rental.onboarding_status (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_profile_id UUID UNIQUE NOT NULL REFERENCES rental.tenant_profiles(id),
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    steps_completed JSONB NOT NULL DEFAULT '{}',
    started_at TIMESTAMP NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMP,
    last_updated TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Bulk import tracking
CREATE TABLE rental.bulk_import_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    agency_id UUID NOT NULL,
    total_records INTEGER NOT NULL,
    successful_records INTEGER DEFAULT 0,
    failed_records INTEGER DEFAULT 0,
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    error_log JSONB,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMP
);
```

## Event-Driven Integration

### New NATS Events

```go
// Onboarding events
type RenterOnboardedEvent struct {
    UserID           domain.ID
    TenantProfileID  domain.ID
    AgencyID         domain.ID
    Timestamp        time.Time
}

type BulkImportCompletedEvent struct {
    JobID            domain.ID
    AgencyID         domain.ID
    SuccessfulCount  int
    FailedCount      int
    Timestamp        time.Time
}

type InvitationAcceptedEvent struct {
    TenantProfileID  domain.ID
    AcceptedAt       time.Time
}
```

## API Documentation

### OpenAPI Specification Example

```yaml
/api/v1/rental/renters/onboard:
  post:
    summary: Onboard a new renter with streamlined workflow
    tags:
      - Rental Management
    security:
      - bearerAuth: []
    requestBody:
      required: true
      content:
        application/json:
          schema:
            $ref: '#/components/schemas/OnboardRenterRequest'
    responses:
      201:
        description: Renter successfully onboarded
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/OnboardRenterResponse'
      400:
        description: Invalid request data
      409:
        description: User already exists
```

## Security Considerations

1. **Role-Based Access**: Only users with `agency_manager` or `property_manager` roles can access onboarding endpoints
2. **Invitation Tokens**: Use cryptographically secure random tokens with expiration
3. **Rate Limiting**: Implement rate limits on bulk operations (max 100 records per request)
4. **Audit Logging**: Log all onboarding operations for compliance
5. **Data Validation**: Validate email uniqueness, phone number formats, and required fields
6. **Transaction Integrity**: Use database transactions to ensure atomic operations

## Performance Considerations

1. **Bulk Operations**: Process in batches of 10-20 records to avoid timeouts
2. **Async Processing**: Use background jobs for large bulk imports
3. **Caching**: Cache role IDs and common lookups
4. **Database Indexes**: Add indexes on invitation_token and tenant_profile_id
5. **Connection Pooling**: Ensure proper database connection management

## Migration Strategy

### For Existing Agencies

1. **Data Migration**: Create tenant profiles for existing users with renter role
2. **Backward Compatibility**: Maintain existing endpoints while transitioning
3. **Gradual Rollout**: Enable new endpoints per agency with feature flags
4. **Documentation**: Provide migration guides and API documentation

## Success Metrics

1. **Efficiency Gains**:
   - Reduce API calls from 5+ to 1 per renter
   - Decrease onboarding time by 70%
   - Enable bulk operations for 100+ renters

2. **User Experience**:
   - Self-service renter activation
   - Progress visibility for agencies
   - Automated retry for failed operations

3. **System Health**:
   - Transaction success rate > 99%
   - API response time < 500ms
   - Bulk import processing < 30 seconds for 100 records

## Conclusion

The recommended approach is to extend the rental module with streamlined onboarding endpoints. This maintains architectural consistency while solving the immediate workflow gaps. The proposed solution reduces agency workload, improves data consistency, and provides a foundation for future enhancements.

## Next Steps

1. Review and approve this proposal
2. Create detailed technical specifications
3. Implement Phase 1 endpoints
4. Deploy to staging for testing
5. Gather agency feedback
6. Iterate and deploy to production

---

**Document Version**: 1.0  
**Date**: December 2024  
**Author**: MAAGI Development Team  
**Status**: Proposal