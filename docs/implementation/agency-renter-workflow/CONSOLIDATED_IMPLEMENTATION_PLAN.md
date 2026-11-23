# Consolidated Agency Renter Workflow Implementation Plan

**Version**: 1.0
**Date**: October 31, 2025
**Status**: Implementation Roadmap
**Architecture Pattern**: Event-Driven with gRPC + NATS + Minimal REST

---

## Executive Summary

This document consolidates the **original proposal** (event-driven architecture with NATS orchestration and gRPC for bulk operations) with the **current implementation reality** (40% complete with critical gaps) to create a unified, actionable implementation plan.

### Key Reconciliation Points

**Original Proposal Vision:**
- ✅ Event-driven architecture via NATS JetStream
- ✅ gRPC for high-volume bulk operations
- ✅ **Minimal REST endpoints** (9 endpoints for UI interactions)
- ✅ Passwordless activation with secure codes
- ✅ 5-stage prospect-to-renter lifecycle

**Current Implementation Status:**
- ✅ Domain layer complete (100%) - fully implements proposal
- ✅ Database migrations complete (100%) - schema matches proposal
- ⚠️ gRPC services partial (45%) - proto definitions complete, server methods incomplete
- ❌ Application services missing (0%) - critical blocker
- ❌ Repository layer missing (0%) - critical blocker
- ❌ REST API missing (25%) - bulk import exists, workflow triggers missing
- ❌ NATS event handlers not wired (0%) - implemented but not connected to runtime

### The Endpoint Explosion Problem

**Gap Analysis Approach** (before reconciliation):
- Listed 21 REST endpoints for prospect management
- Traditional CRUD-heavy REST API design
- **Result**: Would add 28 new endpoints to existing 441 endpoints

**Proposal Approach** (event-driven):
- **9 REST endpoints** for simple UI triggers
- gRPC streaming for bulk operations
- NATS events for workflow orchestration
- **Result**: Minimal endpoint growth, superior performance

**This Plan Adopts**: Event-driven approach (9 REST + gRPC + NATS)

---

## Part 1: Architecture Reconciliation

### 1.1 REST Endpoints - Final Minimal Set

**Proposal Specifies Only 9 REST Endpoints:**

```bash
# Core Prospect Management (4 endpoints)
POST   /api/v1/rental/prospects              # Create new prospect
GET    /api/v1/rental/prospects/{id}         # Get prospect details
PUT    /api/v1/rental/prospects/{id}         # Update prospect info
DELETE /api/v1/rental/prospects/{id}         # Delete prospect

# Workflow Triggers (3 endpoints)
POST   /api/v1/rental/prospects/{id}/apply   # Trigger application submission → NATS event
POST   /api/v1/rental/prospects/{id}/approve # Trigger approval → NATS event
POST   /api/v1/rental/prospects/{id}/reject  # Trigger rejection → NATS event

# Status Queries (2 endpoints)
GET    /api/v1/rental/prospects/{id}/status  # Get current lifecycle stage
GET    /api/v1/rental/prospects/{id}/vetting # Get vetting workflow progress
```

**Why Only 9 Endpoints?**
1. **Application submission** triggers NATS event → background vetting workflow (no synchronous endpoints)
2. **Vetting steps** (background check, employment verification, etc.) run via NATS event handlers (no REST endpoints)
3. **Progress monitoring** uses GET endpoints or WebSocket/SSE for real-time updates
4. **Approval/rejection** triggers NATS saga for lease creation, payment setup, activation (no separate endpoints)

**Bulk Operations Use gRPC, Not REST:**
```protobuf
service RenterManagementService {
  rpc BulkImportProspects(stream ProspectData) returns (BulkImportResponse);
  rpc BulkImportExistingRenters(stream ExistingRenterImportData) returns (BulkImportResponse);
  rpc SearchProspects(SearchProspectsRequest) returns (stream Prospect);
}
```

### 1.2 Event-Driven Workflow Orchestration

**Prospect-to-Renter Lifecycle via NATS Events:**

```
┌─────────────────────────────────────────────────────────────────────┐
│                  Prospect-to-Renter Event Flow                      │
└─────────────────────────────────────────────────────────────────────┘

REST API Call                      NATS Event Chain                    Outcome
──────────────                     ────────────────                    ───────

1. POST /prospects
   └──> publish("rental.prospect.created")
        ├──> Handler: Send welcome email (notification module)
        ├──> Handler: Create CRM record (if integrated)
        └──> Handler: Log analytics event
                                                                        ✅ Prospect created

2. POST /prospects/{id}/apply
   └──> publish("rental.application.submitted")
        ├──> Handler: Trigger vetting saga
        │    └──> publish("rental.vetting.started")
        │         ├──> publish("rental.background_check.requested")
        │         │    └──> BackgroundCheckService processes → publish("rental.background_check.completed")
        │         ├──> publish("rental.employment_verification.requested")
        │         │    └──> EmploymentService processes → publish("rental.employment_verification.completed")
        │         ├──> publish("rental.reference_check.requested")
        │         │    └──> ReferenceService processes → publish("rental.reference_check.completed")
        │         └──> publish("rental.credit_check.requested")
        │              └──> CreditService processes → publish("rental.credit_check.completed")
        │
        └──> VettingSagaCoordinator aggregates results
             ├──> All checks pass → publish("rental.application.approved")
             └──> Any check fails → publish("rental.application.rejected")
                                                                        ✅ Vetting complete (async)

3. POST /prospects/{id}/approve (manual override)
   └──> publish("rental.application.approved")
        ├──> Handler: Update prospect status to "approved"
        ├──> Handler: Notify leasing team
        └──> Handler: Prepare lease documents
                                                                        ✅ Prospect approved

4. POST /prospects/{id}/convert (convert to renter)
   └──> publish("rental.prospect.conversion.initiated")
        ├──> Handler: Create user account (user management module)
        │    └──> gRPC: CreateUser(email, name, tenant_id, skip_password=true)
        ├──> Handler: Assign renter role
        │    └──> gRPC: AssignRole(user_id, "renter")
        ├──> Handler: Create renter profile
        │    └──> Repository: CreateRenterProfile(user_id, prospect_id)
        ├──> Handler: Generate activation code
        │    └──> Repository: CreateActivation(renter_id, bcrypt_hashed_code, expires_7_days)
        ├──> Handler: Send activation email
        │    └──> publish("notification.email.activation_code")
        └──> publish("rental.prospect.converted")
             └──> Handler: Archive prospect workflow data
                                                                        ✅ Renter created with activation code

5. Renter activates (passwordless)
   POST /auth/activate
   └──> Validate activation code → Set password (optional) → Activate user
        └──> publish("auth.user.activated")
             └──> Handler: Enable renter portal access
                                                                        ✅ Renter can access platform
```

**Key Insight**: Only REST endpoints for **triggering** workflows. All **processing** happens via NATS event handlers (async, parallel, scalable).

### 1.3 Reusable Infrastructure - Bulk Import

**Existing System** (`/internal/shared/presentation/handlers/bulk_import_handler.go`):
```bash
POST   /api/v1/imports/jobs                  # Create import job (already supports "renters")
GET    /api/v1/imports/jobs                  # List import jobs
GET    /api/v1/imports/jobs/:id              # Get job status
POST   /api/v1/imports/jobs/:id/validate     # Validate CSV data
POST   /api/v1/imports/jobs/:id/process      # Process import
POST   /api/v1/imports/jobs/:id/cancel       # Cancel import
GET    /api/v1/imports/templates/:type       # Download CSV template
```

**Status**: ✅ Already wired to `RenterBulkImportService` - **No new endpoints needed**

**Usage for Existing Renters**:
```bash
# Upload CSV with existing renter data
curl -X POST http://localhost:8080/api/v1/imports/jobs \
  -F "file=@existing_renters.csv" \
  -F "job_type=renters" \
  -F "tenant_id=550e8400-e29b-41d4-a716-446655440001"

# Check progress
curl http://localhost:8080/api/v1/imports/jobs/{job_id}
```

---

## Part 2: End-to-End UI Flow - Agency Onboarding a Renter

### 2.1 User Roles and Permissions

**Agency User** (performing onboarding):
- Role: Agency Manager or Leasing Agent
- UI Profile: `AGENCY_DASHBOARD` or `PROPERTY_DASHBOARD`
- Permissions: `rental.prospects.create`, `rental.applications.manage`

**Prospect → Renter** (being onboarded):
- Initial State: Not yet a user in the system
- Final State: User account with role "Renter" and UI profile `RENTER_PORTAL`

### 2.2 Step-by-Step UI Flow

#### Step 1: Create Prospect (Agency Dashboard)

**UI Screen**: Agency Dashboard → Prospects → "Add New Prospect"

**Form Fields**:
```
Email:                   [john.doe@email.com]
First Name:              [John]
Last Name:               [Doe]
Phone Number:            [+1 234-567-8900]
Interested Properties:   [Select multiple properties from dropdown]
Desired Move-in Date:    [Date picker: 2025-02-01]
Budget Range:            Min: [$1,000]  Max: [$1,500]
Source:                  [Dropdown: Website | Referral | Walk-in | Agent]
Notes:                   [Optional text area]
```

**Backend Flow**:
```bash
POST /api/v1/rental/prospects
{
  "email": "john.doe@email.com",
  "first_name": "John",
  "last_name": "Doe",
  "phone_number": "+1234567890",
  "interested_properties": ["prop_uuid_1", "prop_uuid_2"],
  "desired_move_date": "2025-02-01",
  "budget_range": {"min": 1000, "max": 1500, "currency": "USD"},
  "source": "website"
}
```

**What Happens**:
1. REST handler creates `Prospect` domain entity
2. Repository saves to `rental.prospects` table
3. Publishes `rental.prospect.created` event
4. NATS handler sends welcome email to prospect
5. UI shows success message: "Prospect John Doe created successfully"

**Database State**:
```sql
-- rental.prospects table
INSERT INTO rental.prospects (
  id, tenant_id, email, first_name, last_name, status,
  interested_properties, desired_move_date, budget_min, budget_max, source
) VALUES (
  'prospect_uuid_1', 'agency_tenant_id', 'john.doe@email.com',
  'John', 'Doe', 'prospect',
  ARRAY['prop_uuid_1', 'prop_uuid_2'], '2025-02-01', 1000, 1500, 'website'
);
```

**UI State**: Prospect appears in "All Prospects" list with status badge "Prospect"

---

#### Step 2: Prospect Submits Application (Hybrid: Agency-Assisted or Self-Service)

**Scenario A: Agency-Assisted Application**

**UI Screen**: Agency Dashboard → Prospects → View John Doe → "Submit Application"

**Form Fields** (agency fills on behalf of prospect):
```
Employment Information:
  Employer Name:         [ABC Corp]
  Job Title:             [Software Engineer]
  Employment Length:     [3 years]
  Annual Income:         [$75,000]
  Supervisor Contact:    [supervisor@abccorp.com]

References:
  Reference 1: Name      [Jane Smith]
               Relation  [Previous Landlord]
               Phone     [+1 555-1234]
               Email     [jane@example.com]

  Reference 2: Name      [Bob Johnson]
               Relation  [Employer]
               Phone     [+1 555-5678]
               Email     [bob@abccorp.com]

Documents:
  [Upload] Pay stubs (last 3 months)
  [Upload] Employment verification letter
  [Upload] ID/Passport
  [Upload] Bank statements

Consent:
  [✓] I authorize credit check
  [✓] I authorize background check
  [✓] I authorize employment verification
```

**Scenario B: Self-Service Application**

**UI Screen**: Public Prospect Portal (magic link sent to prospect's email)

**URL**: `https://maagi.com/apply/{prospect_id}/token/{secure_token}`

**Same form as above, but prospect fills it themselves**

**Backend Flow** (same for both scenarios):
```bash
POST /api/v1/rental/prospects/{prospect_id}/apply
{
  "employment_info": {
    "employer_name": "ABC Corp",
    "job_title": "Software Engineer",
    "employment_length_years": 3,
    "annual_income": 75000,
    "supervisor_contact": "supervisor@abccorp.com"
  },
  "references": [
    {
      "name": "Jane Smith",
      "relation": "previous_landlord",
      "phone": "+15551234",
      "email": "jane@example.com"
    },
    {
      "name": "Bob Johnson",
      "relation": "employer",
      "phone": "+15555678",
      "email": "bob@abccorp.com"
    }
  ],
  "documents": [
    {"type": "pay_stub", "file_id": "file_uuid_1"},
    {"type": "employment_letter", "file_id": "file_uuid_2"},
    {"type": "id_document", "file_id": "file_uuid_3"},
    {"type": "bank_statement", "file_id": "file_uuid_4"}
  ],
  "consent_credit_check": true,
  "consent_background_check": true,
  "consent_employment_verification": true
}
```

**What Happens** (Event-Driven Workflow):
1. REST handler validates application data
2. Updates prospect status: `prospect` → `applicant`
3. Creates `VettingWorkflow` entity
4. **Publishes NATS event**: `rental.application.submitted`
5. **NATS Saga Coordinator** receives event and triggers parallel vetting:
   - Publishes `rental.background_check.requested`
   - Publishes `rental.employment_verification.requested`
   - Publishes `rental.reference_check.requested`
   - Publishes `rental.credit_check.requested`

**Database State**:
```sql
-- Update prospect status
UPDATE rental.prospects SET status = 'applicant' WHERE id = 'prospect_uuid_1';

-- Create vetting workflow
INSERT INTO rental.vetting_workflows (
  id, prospect_id, tenant_id,
  background_check_status, employment_verification_status,
  reference_check_status, credit_check_status,
  started_at
) VALUES (
  'vetting_uuid_1', 'prospect_uuid_1', 'agency_tenant_id',
  'pending', 'pending', 'pending', 'pending',
  NOW()
);

-- Create lifecycle event
INSERT INTO rental.prospect_lifecycle_events (
  prospect_id, from_status, to_status, event_type, occurred_at
) VALUES (
  'prospect_uuid_1', 'prospect', 'applicant', 'application_submitted', NOW()
);
```

**UI State**:
- Prospect status badge changes to "Applicant"
- Vetting progress indicator appears: "Vetting in progress (0% complete)"

---

#### Step 3: Automated Vetting Process (Background, No UI Interaction)

**NATS Event Handlers Process in Parallel**:

**Background Check Handler**:
```go
// Subscribes to: "rental.background_check.requested"
func (h *BackgroundCheckHandler) Handle(event BackgroundCheckRequestedEvent) {
    // Call third-party background check API
    result := h.checkProvider.RunCheck(event.ProspectID, event.ConsentData)

    // Update vetting workflow
    h.vettingRepo.UpdateBackgroundCheckStatus(event.ProspectID, result.Status, result.Data)

    // Publish completion event
    h.eventBus.Publish("rental.background_check.completed", BackgroundCheckCompletedEvent{
        ProspectID: event.ProspectID,
        Status: result.Status,
        CriminalRecords: result.CriminalRecords,
        EvictionHistory: result.EvictionHistory,
    })
}
```

**Employment Verification Handler**:
```go
// Subscribes to: "rental.employment_verification.requested"
func (h *EmploymentVerificationHandler) Handle(event EmploymentVerificationRequestedEvent) {
    // Contact employer via email/phone
    result := h.verifyEmployment(event.EmployerContact, event.ProspectID)

    // Update vetting workflow
    h.vettingRepo.UpdateEmploymentVerificationStatus(event.ProspectID, result.Verified)

    // Publish completion event
    h.eventBus.Publish("rental.employment_verification.completed", EmploymentVerificationCompletedEvent{
        ProspectID: event.ProspectID,
        Verified: result.Verified,
        EmploymentConfirmed: result.EmploymentConfirmed,
        IncomeVerified: result.IncomeVerified,
    })
}
```

**Credit Check Handler**:
```go
// Subscribes to: "rental.credit_check.requested"
func (h *CreditCheckHandler) Handle(event CreditCheckRequestedEvent) {
    // Call credit bureau API
    result := h.creditBureau.GetCreditReport(event.ProspectID, event.SSN)

    // Update vetting workflow
    h.vettingRepo.UpdateCreditCheckStatus(event.ProspectID, "completed", result.CreditScore)

    // Publish completion event
    h.eventBus.Publish("rental.credit_check.completed", CreditCheckCompletedEvent{
        ProspectID: event.ProspectID,
        CreditScore: result.CreditScore,
        DebtToIncomeRatio: result.DebtToIncomeRatio,
    })
}
```

**Vetting Saga Coordinator** (aggregates all results):
```go
// Subscribes to all "*_check.completed" events
func (s *VettingSagaCoordinator) HandleStepCompleted(event VettingStepCompletedEvent) {
    // Get current vetting workflow state
    vetting := s.vettingRepo.GetByProspectID(event.ProspectID)

    // Check if all steps are complete
    allComplete := vetting.BackgroundCheckStatus == "completed" &&
                   vetting.EmploymentVerificationStatus == "completed" &&
                   vetting.ReferenceCheckStatus == "completed" &&
                   vetting.CreditCheckStatus == "completed"

    if !allComplete {
        // Update progress and continue waiting
        s.updateVettingProgress(vetting)
        return
    }

    // All checks complete - make decision
    decision := s.evaluateVettingResults(vetting)

    vetting.Decision = decision.Outcome // "approved" or "rejected"
    vetting.DecisionReasons = decision.Reasons
    vetting.CompletedAt = time.Now()
    s.vettingRepo.Update(vetting)

    // Publish final decision event
    if decision.Outcome == "approved" {
        s.eventBus.Publish("rental.application.approved", ApplicationApprovedEvent{
            ProspectID: event.ProspectID,
            VettingResults: vetting,
            ApprovedAt: time.Now(),
        })
    } else {
        s.eventBus.Publish("rental.application.rejected", ApplicationRejectedEvent{
            ProspectID: event.ProspectID,
            RejectionReasons: decision.Reasons,
            RejectedAt: time.Now(),
        })
    }
}
```

**Database State** (updated as checks complete):
```sql
-- After background check completes
UPDATE rental.vetting_workflows
SET background_check_status = 'completed',
    background_check_data = '{"criminal_records": false, "eviction_history": false}'
WHERE prospect_id = 'prospect_uuid_1';

-- After credit check completes
UPDATE rental.vetting_workflows
SET credit_check_status = 'completed',
    credit_score = 720
WHERE prospect_id = 'prospect_uuid_1';

-- After all checks complete
UPDATE rental.vetting_workflows
SET decision = 'approved',
    decision_reasons = '{"credit_score": "excellent", "employment": "verified", "background": "clean"}',
    completed_at = NOW()
WHERE prospect_id = 'prospect_uuid_1';

-- Update prospect status
UPDATE rental.prospects SET status = 'approved' WHERE id = 'prospect_uuid_1';
```

**UI State** (real-time updates via WebSocket/SSE):
```
Vetting Progress:
  Background Check:          ✅ Complete (No issues found)
  Employment Verification:   ✅ Complete (Verified with ABC Corp)
  Reference Check:           ✅ Complete (2/2 positive references)
  Credit Check:              ✅ Complete (Score: 720)

Overall Status: ✅ APPROVED
Decision: Applicant meets all requirements
Next Step: Convert to renter and send activation code
```

**Estimated Time**: 4 hours (proposal claims 70% reduction from 48h to 4h via parallel processing)

---

#### Step 4: Manual Approval/Rejection (Optional Override)

**If Vetting is Inconclusive** (e.g., credit score borderline):

**UI Screen**: Agency Dashboard → Applications → View John Doe Application

**Agency Manager Sees**:
```
Vetting Results:
  Background Check:          ✅ Clean
  Employment Verification:   ✅ Verified ($75k/year)
  Reference Check:           ⚠️  1 positive, 1 no response
  Credit Check:              ⚠️  Score: 650 (borderline)

Decision Required:
  [Button: Approve Anyway]  [Button: Request More Info]  [Button: Reject]
```

**Backend Flow**:
```bash
# Manual approval
POST /api/v1/rental/prospects/{prospect_id}/approve
{
  "approved_by": "agency_manager_user_id",
  "approval_reason": "Applicant has strong employment and references despite borderline credit",
  "conditions": ["First and last month rent upfront", "Co-signer required"]
}

# Or manual rejection
POST /api/v1/rental/prospects/{prospect_id}/reject
{
  "rejected_by": "agency_manager_user_id",
  "rejection_reason": "Credit score below minimum threshold",
  "send_notification": true
}
```

**What Happens**:
1. REST handler updates prospect status to `approved` or `rejected`
2. Creates lifecycle event record
3. Publishes `rental.application.approved` or `rental.application.rejected` event
4. NATS handler sends email notification to prospect

---

#### Step 5: Convert Approved Prospect to Renter

**UI Screen**: Agency Dashboard → Approved Applicants → John Doe → "Convert to Renter"

**Form Fields**:
```
Lease Information:
  Property:                [Select from interested properties]
  Move-in Date:            [Date picker: 2025-02-01]
  Lease Duration:          [12 months]
  Monthly Rent:            [$1,200]
  Security Deposit:        [$1,200]
  Lease Terms:             [Select template or custom]

User Account Settings:
  Preferred Language:      [English ▾]
  Send Activation Email:   [✓]
  Activation Code Expires: [7 days ▾]
```

**Backend Flow**:
```bash
POST /api/v1/rental/prospects/{prospect_id}/convert
{
  "lease_info": {
    "property_id": "prop_uuid_1",
    "move_in_date": "2025-02-01",
    "lease_duration_months": 12,
    "monthly_rent": 1200,
    "security_deposit": 1200,
    "lease_template_id": "standard_residential_lease"
  },
  "user_settings": {
    "preferred_language": "en",
    "send_activation_email": true,
    "activation_code_expires_days": 7
  }
}
```

**What Happens** (Complex Multi-Module Saga):

**1. REST Handler publishes**: `rental.prospect.conversion.initiated`

**2. User Management Module Handler** (via gRPC):
```go
func (h *ProspectConversionHandler) Handle(event ProspectConversionInitiatedEvent) {
    // Create user account (passwordless)
    userResp, err := h.userServiceClient.CreateUser(ctx, &user.CreateUserRequest{
        Email:             event.Email,
        FirstName:         event.FirstName,
        LastName:          event.LastName,
        PreferredLanguage: event.PreferredLanguage,
        TenantId:          event.TenantID,
        SkipPasswordSetup: true,  // Key: No password yet
        CreatedBy:         event.ConvertedBy,
    })

    // Assign renter role
    h.userServiceClient.AssignRole(ctx, &user.AssignRoleRequest{
        UserId:       userResp.User.Id,
        RoleId:       h.getRenterRoleID(event.TenantID),
        SetAsPrimary: true,
        AssignedBy:   event.ConvertedBy,
    })

    // Publish user created event
    h.eventBus.Publish("user.renter.created", UserCreatedEvent{
        UserID:   userResp.User.Id,
        Email:    event.Email,
        TenantID: event.TenantID,
    })
}
```

**3. Renter Module Handler** (creates renter profile):
```go
func (h *RenterProfileHandler) HandleUserCreated(event UserCreatedEvent) {
    // Create renter profile
    renterProfile := &RenterProfile{
        ID:         domain.NewID(),
        UserID:     event.UserID,
        TenantID:   event.TenantID,
        ProspectID: event.ProspectID,
        Status:     RenterStatusActive,
        CreatedAt:  time.Now(),
    }
    h.renterRepo.Create(ctx, renterProfile)

    // Generate activation code
    activationCode := h.generateSecureCode()  // 16-char random code
    hashedCode := h.hashService.Hash(activationCode)  // bcrypt hash

    activation := &RenterActivation{
        ID:               domain.NewID(),
        RenterProfileID:  renterProfile.ID,
        UserID:           event.UserID,
        ActivationCode:   hashedCode,
        ExpiresAt:        time.Now().Add(7 * 24 * time.Hour),
        Status:           ActivationStatusPending,
    }
    h.activationRepo.Create(ctx, activation)

    // Publish renter created event
    h.eventBus.Publish("rental.renter.created", RenterCreatedEvent{
        RenterProfileID: renterProfile.ID,
        UserID:          event.UserID,
        ActivationCode:  activationCode,  // Plain text for email
        ExpiresAt:       activation.ExpiresAt,
    })
}
```

**4. Notification Module Handler** (sends activation email):
```go
func (h *ActivationEmailHandler) Handle(event RenterCreatedEvent) {
    emailData := &ActivationEmailData{
        RecipientEmail: event.Email,
        RecipientName:  event.FirstName + " " + event.LastName,
        ActivationCode: event.ActivationCode,
        ActivationLink: fmt.Sprintf("https://maagi.com/activate?code=%s", event.ActivationCode),
        ExpiresAt:      event.ExpiresAt,
        Language:       event.PreferredLanguage,
    }

    h.emailService.SendTemplate("renter_activation", emailData)
}
```

**Database State** (across multiple modules):
```sql
-- user_management.users table
INSERT INTO user_management.users (
  id, email, first_name, last_name, preferred_language,
  tenant_id, email_verified, password_hash, status
) VALUES (
  'user_uuid_1', 'john.doe@email.com', 'John', 'Doe', 'en',
  'agency_tenant_id', false, NULL, 'pending_activation'
);

-- user_management.user_roles table
INSERT INTO user_management.user_roles (
  user_id, role_id, is_primary, status
) VALUES (
  'user_uuid_1', 'renter_role_uuid', true, 'active'
);

-- rental.renter_profiles table
INSERT INTO rental.renter_profiles (
  id, user_id, tenant_id, prospect_id, status
) VALUES (
  'renter_uuid_1', 'user_uuid_1', 'agency_tenant_id', 'prospect_uuid_1', 'active'
);

-- rental.renter_activations table
INSERT INTO rental.renter_activations (
  id, renter_profile_id, user_id, activation_code, expires_at, status
) VALUES (
  'activation_uuid_1', 'renter_uuid_1', 'user_uuid_1',
  '$2a$12$hashed_activation_code_here', NOW() + INTERVAL '7 days', 'pending'
);

-- rental.prospects table (update)
UPDATE rental.prospects
SET status = 'renter',
    converted_to_renter_at = NOW(),
    renter_profile_id = 'renter_uuid_1'
WHERE id = 'prospect_uuid_1';
```

**Email Sent to Renter**:
```
Subject: Welcome to MAAGI - Activate Your Renter Portal

Dear John,

Your rental application has been approved! We're excited to have you join our community.

Your Activation Code: ABCD-1234-EFGH-5678

Click here to activate your account and set your password:
https://maagi.com/activate?code=ABCD-1234-EFGH-5678

This code expires in 7 days.

Once activated, you'll be able to:
- View your lease documents
- Pay rent online
- Submit maintenance requests
- Communicate with property management

Welcome aboard!
- The MAAGI Team
```

**UI State** (Agency Dashboard):
```
✅ John Doe successfully converted to renter
   User Account: john.doe@email.com
   Renter ID: renter_uuid_1
   Activation Code: ABCD-1234-EFGH-5678 (expires 2025-11-07)
   Status: Pending Activation

[Button: Resend Activation Email]  [Button: View Renter Profile]
```

---

#### Step 6: Renter Activates Account (Passwordless Flow)

**Public Activation Page**: `https://maagi.com/activate`

**UI Screen**:
```
┌──────────────────────────────────────────────────────┐
│            Activate Your Renter Account              │
└──────────────────────────────────────────────────────┘

Activation Code: [____-____-____-____]  [Paste from email]

[Button: Verify Code]
```

**After Code Verification**:
```
┌──────────────────────────────────────────────────────┐
│            Set Your Password (Optional)              │
└──────────────────────────────────────────────────────┘

You can set a password now, or skip and use passwordless
login (magic link) in the future.

Password:         [••••••••••]
Confirm Password: [••••••••••]

Password Requirements:
  [✓] At least 8 characters
  [✓] Contains uppercase letter
  [✓] Contains number
  [✓] Contains special character

[Button: Set Password & Activate]  [Button: Skip, Activate Without Password]
```

**Backend Flow**:
```bash
POST /api/v1/auth/activate
{
  "activation_code": "ABCD-1234-EFGH-5678",
  "new_password": "SecureP@ss123",  // Optional
  "client_ip": "192.168.1.100",
  "user_agent": "Mozilla/5.0..."
}
```

**What Happens**:
```go
func (s *ActivationService) ActivateRenter(req ActivateRenterRequest) (*ActivationResponse, error) {
    // 1. Find activation record
    activation := s.activationRepo.FindByCode(req.ActivationCode)

    // 2. Validate code (bcrypt comparison)
    if err := s.validateCode(req.ActivationCode, activation.ActivationCodeHash); err != nil {
        return nil, ErrInvalidActivationCode
    }

    // 3. Check expiration
    if activation.ExpiresAt.Before(time.Now()) {
        return nil, ErrActivationExpired
    }

    // 4. Set password if provided
    if req.NewPassword != "" {
        s.userService.SetPassword(activation.UserID, req.NewPassword)
    }

    // 5. Activate user account
    s.userService.UpdateUserStatus(activation.UserID, "active")

    // 6. Mark activation as used
    activation.Status = ActivationStatusActivated
    activation.ActivatedAt = time.Now()
    activation.ActivationIP = req.ClientIP
    s.activationRepo.Update(activation)

    // 7. Generate JWT tokens
    tokens := s.tokenService.GenerateTokens(activation.UserID)

    // 8. Publish activation event
    s.eventBus.Publish("auth.user.activated", UserActivatedEvent{
        UserID:     activation.UserID,
        RenterID:   activation.RenterProfileID,
        ActivatedAt: time.Now(),
    })

    return &ActivationResponse{
        AccessToken:  tokens.AccessToken,
        RefreshToken: tokens.RefreshToken,
        ExpiresAt:    tokens.ExpiresAt,
        RedirectURL:  "/renter-portal/dashboard",
    }, nil
}
```

**Database State**:
```sql
-- Update user status
UPDATE user_management.users
SET status = 'active',
    email_verified = true,
    password_hash = '$2a$12$...'  -- Only if password was set
WHERE id = 'user_uuid_1';

-- Update activation record
UPDATE rental.renter_activations
SET status = 'activated',
    activated_at = NOW(),
    activation_ip = '192.168.1.100',
    activation_user_agent = 'Mozilla/5.0...'
WHERE id = 'activation_uuid_1';
```

**Redirect to Renter Portal**:
```
URL: https://maagi.com/renter-portal/dashboard

JWT Token in Authorization header: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...

Decoded JWT:
{
  "user_id": "user_uuid_1",
  "tenant_id": "agency_tenant_id",
  "roles": ["Renter"],
  "ui_profile": "RENTER_PORTAL",
  "permissions": [
    "rental.lease.view_own",
    "rental.payments.view_own",
    "rental.maintenance.create",
    "rental.messages.send_receive"
  ],
  "exp": 1730419200
}
```

---

#### Step 7: Renter Accesses Platform (Renter Portal)

**UI Profile**: `RENTER_PORTAL` (adaptive UI based on role)

**Renter Portal Dashboard**:
```
┌──────────────────────────────────────────────────────────────────┐
│  Welcome, John Doe!                         [Profile] [Logout]   │
├──────────────────────────────────────────────────────────────────┤
│                                                                   │
│  My Lease                                                         │
│  ┌─────────────────────────────────────────────────────────┐    │
│  │  Property: 123 Main St, Apt 4B                          │    │
│  │  Lease Term: Feb 1, 2025 - Jan 31, 2026                 │    │
│  │  Monthly Rent: $1,200                                    │    │
│  │  Next Payment Due: Feb 1, 2025 ($1,200)                 │    │
│  │  [View Lease Document]  [Download PDF]                  │    │
│  └─────────────────────────────────────────────────────────┘    │
│                                                                   │
│  Rent Payments                                                    │
│  ┌─────────────────────────────────────────────────────────┐    │
│  │  Next Payment: $1,200 due Feb 1, 2025                   │    │
│  │  [Pay Now]  [Set Up Auto-Pay]                           │    │
│  │                                                           │    │
│  │  Payment History:                                         │    │
│  │  - Jan 2025: $1,200 (Paid) ✅                            │    │
│  │  - Dec 2024: $1,200 (Paid) ✅                            │    │
│  └─────────────────────────────────────────────────────────┘    │
│                                                                   │
│  Maintenance Requests                                             │
│  ┌─────────────────────────────────────────────────────────┐    │
│  │  [+ Create New Request]                                  │    │
│  │                                                           │    │
│  │  Open Requests (1):                                       │    │
│  │  - Leaky faucet in kitchen (Status: In Progress)         │    │
│  └─────────────────────────────────────────────────────────┘    │
│                                                                   │
│  Messages                                                         │
│  ┌─────────────────────────────────────────────────────────┐    │
│  │  Unread (2)                                               │    │
│  │  - Property Manager: "Welcome to your new home!"          │    │
│  │  - Maintenance Dept: "Faucet repair scheduled for..."    │    │
│  └─────────────────────────────────────────────────────────┘    │
└──────────────────────────────────────────────────────────────────┘
```

**Available Features** (based on `RENTER_PORTAL` UI profile):
- ✅ View own lease documents
- ✅ Pay rent online
- ✅ View payment history
- ✅ Create maintenance requests
- ✅ Message property management
- ✅ Update personal profile
- ✅ View property amenities and rules
- ❌ Cannot view other renters' information
- ❌ Cannot access agency management features
- ❌ Cannot view financial reports

---

### 2.3 Summary: Complete E2E Flow

**Total Time**: ~4-5 days from prospect creation to renter activation

**Steps Breakdown**:
1. **Create Prospect** (5 minutes) - Agency dashboard, simple form
2. **Submit Application** (30-45 minutes) - Agency-assisted or self-service
3. **Automated Vetting** (4 hours) - Parallel background checks via NATS events
4. **Manual Review** (15 minutes) - Optional, only if needed
5. **Convert to Renter** (5 minutes) - Agency dashboard, triggers multi-module saga
6. **Send Activation** (Instant) - Automated email via NATS event
7. **Renter Activates** (5 minutes) - Passwordless activation, optional password setup
8. **Access Portal** (Immediate) - JWT-authenticated renter portal access

**API Calls Made**:
- **REST**: 4 calls (create prospect, submit application, approve, convert)
- **gRPC**: 3 calls (create user, assign role, update status)
- **NATS Events**: 12+ events published (orchestration)

**Database Tables Affected**:
- `rental.prospects` (1 record created, 3 updates)
- `rental.vetting_workflows` (1 record created, 4 updates)
- `rental.prospect_lifecycle_events` (5 events recorded)
- `rental.renter_profiles` (1 record created)
- `rental.renter_activations` (1 record created, 1 update)
- `user_management.users` (1 record created, 1 update)
- `user_management.user_roles` (1 record created)
- `rental.leases` (1 record created)

---

## Part 3: Revised Implementation Roadmap

### 3.1 Updated Component Status

| Component | Proposal Alignment | Current Status | Remaining Work |
|-----------|-------------------|----------------|----------------|
| **Domain Layer** | ✅ Perfect match | 100% Complete | None |
| **Database Schema** | ✅ Perfect match | 100% Complete | None |
| **REST API (9 endpoints)** | ✅ Matches proposal | 0% Complete | Implement 9 handlers |
| **gRPC Services** | ✅ Matches proposal | 45% Complete | Complete 13 RPC methods |
| **NATS Event Handlers** | ✅ Matches proposal | Coded but not wired | Wire to NATS runtime |
| **Application Services** | ✅ Required for all | 0% Complete | Critical blocker |
| **Repository Layer** | ✅ Required for all | 0% Complete | Critical blocker |
| **Bulk Import** | ✅ Already exists | 100% Complete | None (reuse existing) |

### 3.2 Revised Effort Estimates

**Based on Event-Driven Architecture** (not REST explosion):

| Layer | Original Gap Analysis | Revised Estimate | Savings | Priority |
|-------|----------------------|------------------|---------|----------|
| **Repository Layer** | 30 hours | 30 hours | 0 hours | P0 (blocker) |
| **Application Services** | 35 hours | 30 hours | -5 hours | P0 (blocker) |
| **REST API (9 endpoints)** | 35 hours | 12 hours | **-23 hours** | P1 |
| **gRPC Services (13 methods)** | 50 hours | 35 hours | -15 hours | P1 |
| **NATS Event Wiring** | 15 hours | **20 hours** | +5 hours | P0 (critical) |
| **Testing** | 25 hours | 25 hours | 0 hours | P2 |
| **OpenAPI Docs** | 8 hours | 3 hours | -5 hours | P3 |
| **Deployment** | 5 hours | 5 hours | 0 hours | P3 |
| **TOTAL** | **226 hours** | **160 hours** | **-66 hours saved** | |

**Key Changes**:
- ✅ **REST API: 35h → 12h** (9 simple endpoints instead of 21 complex ones)
- ✅ **NATS Event Wiring: 15h → 20h** (critical for event-driven architecture)
- ✅ **gRPC: 50h → 35h** (13 methods instead of 19, reuse existing bulk import)
- ✅ **Application Services: 35h → 30h** (simpler services due to event-driven workflows)

### 3.3 Implementation Phases (Revised)

#### Phase 1: Foundation Layer (Priority P0) - 50 hours (~1.5 weeks)

**Goal**: Unblock all development by completing repository and application service layers

**Tasks**:
1. **Repository Implementations** (30 hours):
   - `ProspectRepository` (8 hours)
   - `VettingWorkflowRepository` (8 hours)
   - `RenterActivationRepository` (6 hours)
   - `BulkImportJobRepository` (already exists - reuse)
   - `LifecycleEventRepository` (8 hours)

2. **Application Services** (20 hours):
   - `ProspectService` (orchestrates prospect CRUD) (8 hours)
   - `VettingWorkflowService` (coordinates vetting saga) (6 hours)
   - `RenterActivationService` (handles activation codes) (6 hours)

**Success Criteria**:
- ✅ All domain entities can be persisted
- ✅ Application services tested with in-memory repositories
- ✅ Integration tests pass with PostgreSQL

**Blockers Removed**:
- REST handlers can now be implemented
- gRPC server methods can save data
- NATS handlers can persist events

---

#### Phase 2: NATS Event-Driven Workflows (Priority P0) - 20 hours (~0.5 weeks)

**Goal**: Wire event handlers to NATS runtime for asynchronous workflow orchestration

**Tasks**:
1. **Event Handler Registration** (8 hours):
   - Register `ProspectEventHandler` to NATS subjects
   - Register `VettingEventHandler` to vetting event subjects
   - Register `ActivationEventHandler` to activation subjects
   - Configure NATS JetStream consumers and subscriptions

2. **Saga Coordinator Implementation** (12 hours):
   - Implement `VettingSagaCoordinator` to aggregate vetting results
   - Implement state machine for prospect lifecycle transitions
   - Handle saga compensation (rollback on failures)
   - Add saga persistence for resumability

**Success Criteria**:
- ✅ Publishing `rental.application.submitted` triggers parallel vetting checks
- ✅ All vetting check completions trigger saga coordinator
- ✅ Saga coordinator publishes `rental.application.approved` or `rejected`
- ✅ Prospect status transitions automatically via events

**Testing**:
- Integration tests simulating full event flow
- Saga compensation tests (failure scenarios)

---

#### Phase 3: REST API (9 Minimal Endpoints) (Priority P1) - 12 hours (~2-3 days)

**Goal**: Implement minimal REST endpoints for UI triggers (aligned with proposal)

**Tasks**:
1. **Prospect CRUD Handlers** (4 hours):
   - `POST /api/v1/rental/prospects` - Create prospect
   - `GET /api/v1/rental/prospects/{id}` - Get prospect details
   - `PUT /api/v1/rental/prospects/{id}` - Update prospect
   - `DELETE /api/v1/rental/prospects/{id}` - Delete prospect

2. **Workflow Trigger Handlers** (4 hours):
   - `POST /api/v1/rental/prospects/{id}/apply` - Trigger application submission
   - `POST /api/v1/rental/prospects/{id}/approve` - Manual approval override
   - `POST /api/v1/rental/prospects/{id}/reject` - Manual rejection

3. **Status Query Handlers** (4 hours):
   - `GET /api/v1/rental/prospects/{id}/status` - Get lifecycle stage
   - `GET /api/v1/rental/prospects/{id}/vetting` - Get vetting progress

**Success Criteria**:
- ✅ All 9 endpoints return correct responses
- ✅ Workflow triggers publish NATS events
- ✅ Status queries aggregate real-time data from multiple tables
- ✅ Multi-tenancy enforced (tenant_id scoping)
- ✅ RBAC permissions checked

**Note**: Bulk operations use existing `/api/v1/imports/*` endpoints (no new endpoints needed)

---

#### Phase 4: gRPC Services (13 Methods) (Priority P1) - 35 hours (~1 week)

**Goal**: Complete gRPC server implementations for bulk operations and advanced queries

**Tasks**:
1. **Complete Partially Implemented Methods** (12 hours):
   - `CreateProspect` - Add repository persistence (currently missing)
   - `UpdateProspectStatus` - Add status validation and events
   - `GetProspect` - Add query implementation

2. **Implement Bulk Operation Methods** (15 hours):
   - `BulkImportProspects` - Streaming import with validation
   - `BulkUpdateProspectStatus` - Batch status updates
   - Integrate with existing `RenterBulkImportService` (reuse)

3. **Implement Search and Query Methods** (8 hours):
   - `SearchProspects` - Advanced search with filters
   - `GetProspectsByStatus` - Status-based queries
   - `GetVettingStatus` - Real-time vetting progress

**Success Criteria**:
- ✅ All 13 RPC methods functional and tested
- ✅ Bidirectional streaming works for bulk imports
- ✅ gRPC server metrics exposed to Prometheus
- ✅ gRPC error handling follows standard conventions

**Testing**:
- gRPC client integration tests
- Performance benchmarks for bulk imports (target: 1000 records/minute)

---

#### Phase 5: Testing and Documentation (Priority P2) - 28 hours

**Tasks**:
1. **Unit Tests** (10 hours):
   - Repository tests with in-memory database
   - Application service tests with mocks
   - Domain entity business logic tests

2. **Integration Tests** (10 hours):
   - End-to-end REST API tests (9 endpoints)
   - gRPC service tests with running server
   - NATS event flow tests

3. **API Documentation** (3 hours):
   - Update OpenAPI spec with 9 new REST endpoints
   - Regenerate API Blueprint
   - Update module OpenAPI file

4. **E2E Tests** (5 hours):
   - Playwright test for complete prospect-to-renter flow
   - Test all 7 UI profiles can interact with renter features appropriately

**Success Criteria**:
- ✅ 80%+ code coverage for new code
- ✅ All integration tests pass
- ✅ E2E test completes full workflow in < 30 seconds
- ✅ OpenAPI spec validated and published

---

#### Phase 6: Deployment and Monitoring (Priority P3) - 5 hours

**Tasks**:
1. **Deployment Configuration** (2 hours):
   - Environment variables for NATS configuration
   - Database migration deployment plan
   - Feature flags for gradual rollout

2. **Monitoring and Observability** (3 hours):
   - Add Prometheus metrics for NATS event processing
   - Add metrics for saga execution times
   - Create Grafana dashboard for renter workflow funnel
   - Alert rules for vetting saga failures

**Success Criteria**:
- ✅ Deployment runbook documented
- ✅ Rollback plan tested
- ✅ Metrics dashboards showing real-time workflow status
- ✅ Alerts configured for critical failures

---

### 3.4 MVP Definition (Minimum Viable Product)

**Scope**: Implement core prospect-to-renter workflow without advanced features

**MVP Includes**:
- ✅ Create prospects (REST endpoint)
- ✅ Submit applications (REST endpoint → NATS event)
- ✅ Automated vetting workflow (NATS saga orchestration)
- ✅ Manual approval/rejection (REST endpoints)
- ✅ Convert to renter with activation code (NATS saga)
- ✅ Passwordless activation (REST endpoint)
- ✅ Basic renter portal access (existing UI)

**MVP Excludes** (defer to post-MVP):
- ❌ Bulk import via gRPC streaming (use existing CSV import instead)
- ❌ Advanced search and filtering (basic GET by ID only)
- ❌ Self-service prospect application portal (agency-assisted only)
- ❌ Real-time WebSocket updates (polling instead)
- ❌ Vetting saga compensation and retry logic (fail-fast only)

**MVP Effort**: 95 hours (~2.5 weeks with 2 developers)

**MVP Phases**:
1. Phase 1: Foundation Layer (50 hours)
2. Phase 2: NATS Event Wiring (20 hours)
3. Phase 3: REST API (9 endpoints) (12 hours)
4. Phase 5 (partial): Basic integration tests (13 hours)

---

## Part 4: Inter-Module Communication Architecture

### 4.1 Module Dependency Map

```
┌─────────────────────────────────────────────────────────────────┐
│                     Renter Module (Rental)                      │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐         │
│  │  Prospects   │  │   Vetting    │  │  Activations │         │
│  └──────────────┘  └──────────────┘  └──────────────┘         │
└─────────────────────────────────────────────────────────────────┘
         │                  │                  │
         │                  │                  │
    ┌────┴────┐        ┌────┴────┐        ┌────┴────┐
    │  gRPC   │        │  NATS   │        │  gRPC   │
    │ (sync)  │        │ (async) │        │ (sync)  │
    └────┬────┘        └────┬────┘        └────┬────┘
         │                  │                  │
         ▼                  ▼                  ▼
┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐
│ User Management │  │  Notification   │  │    Property     │
│     Module      │  │     Module      │  │     Module      │
└─────────────────┘  └─────────────────┘  └─────────────────┘
         │                  │                  │
         │ gRPC (sync)      │ NATS (async)     │ gRPC (sync)
         ▼                  ▼                  ▼
┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐
│   Auth Module   │  │    Financial    │  │   Maintenance   │
│   (JWT, Roles)  │  │     Module      │  │     Module      │
└─────────────────┘  └─────────────────┘  └─────────────────┘
```

### 4.2 Communication Patterns by Use Case

| Operation | Module A | Module B | Pattern | Reason |
|-----------|----------|----------|---------|--------|
| Create user account | Renter | User Management | **gRPC (sync)** | Need immediate user_id for renter profile |
| Assign renter role | Renter | User Management | **gRPC (sync)** | Must complete before activation |
| Send activation email | Renter | Notification | **NATS (async)** | No immediate response needed |
| Trigger vetting checks | Renter | External Services | **NATS (async)** | Long-running, parallel processing |
| Assign property to renter | Renter | Property | **gRPC (sync)** | Need property availability validation |
| Create payment schedule | Renter | Financial | **gRPC (sync)** | Need schedule_id for renter profile |
| Send payment reminders | Financial | Notification | **NATS (async)** | Batch job, no immediate response |
| Log lifecycle events | Renter | Internal | **Local DB** | No cross-module dependency |

### 4.3 Data Synchronization Strategy

**Principle**: **Eventual Consistency via Events**

**User Data Synchronization**:
```
user_management.users (source of truth)
    └──> Publishes: "user.updated" event
         └──> rental.renter_profiles updates email, name, language (denormalized)

Synchronization Lag: < 1 second (NATS delivery)
Conflict Resolution: User Management module always wins
```

**Property Data Synchronization**:
```
property_management.properties (source of truth)
    └──> Publishes: "property.updated" event
         └──> rental.leases updates monthly_rent if lease allows adjustments

Synchronization Lag: < 1 second
Conflict Resolution: Lease terms override property changes (contractual)
```

**Payment Data Synchronization**:
```
financial_management.payment_schedules (source of truth)
    └──> Publishes: "payment.invoice.created" event
         └──> rental.renter_profiles updates payment_status

Synchronization Lag: Real-time via NATS
Conflict Resolution: Financial module always wins
```

### 4.4 Data Consistency Safeguards

**1. Distributed Transactions (Saga Pattern)**:
```go
// Example: Convert Prospect to Renter (Multi-Module Saga)
type ProspectConversionSaga struct {
    steps []SagaStep
    compensations []CompensationStep
}

func (s *ProspectConversionSaga) Execute(ctx context.Context, prospectID string) error {
    // Step 1: Create user account
    userID, err := s.createUser(ctx, prospectID)
    if err != nil {
        return err  // No compensation needed yet
    }

    // Step 2: Assign renter role
    if err := s.assignRole(ctx, userID); err != nil {
        s.compensateCreateUser(ctx, userID)  // Rollback: delete user
        return err
    }

    // Step 3: Create renter profile
    renterID, err := s.createRenterProfile(ctx, userID, prospectID)
    if err != nil {
        s.compensateAssignRole(ctx, userID)  // Rollback: revoke role
        s.compensateCreateUser(ctx, userID)  // Rollback: delete user
        return err
    }

    // Step 4: Generate activation code
    activationCode, err := s.generateActivation(ctx, renterID, userID)
    if err != nil {
        s.compensateCreateRenterProfile(ctx, renterID)  // Rollback: delete profile
        s.compensateAssignRole(ctx, userID)
        s.compensateCreateUser(ctx, userID)
        return err
    }

    // Step 5: Send activation email (best-effort, no rollback)
    s.sendActivationEmail(ctx, userID, activationCode)  // Async, failures logged

    return nil
}
```

**2. Idempotency Keys**:
```go
// All NATS event handlers use idempotency keys
func (h *VettingEventHandler) HandleBackgroundCheckCompleted(event BackgroundCheckCompletedEvent) error {
    // Check if event already processed
    if h.eventRepo.IsProcessed(event.EventID) {
        log.Info("Event already processed, skipping")
        return nil
    }

    // Process event
    if err := h.updateVettingWorkflow(event); err != nil {
        return err
    }

    // Mark event as processed
    h.eventRepo.MarkProcessed(event.EventID)
    return nil
}
```

**3. Consistency Validation Jobs**:
```bash
# Cron job runs nightly at 2 AM
0 2 * * * /usr/local/bin/validate-renter-data-consistency

Checks:
- All renter_profiles have valid user_id in user_management.users
- All renter_profiles with prospect_id have corresponding prospect record
- All activations with status 'activated' have user status 'active'
- All renters with leases have valid property assignments
- Email addresses match between users and renter_profiles
```

**4. Circuit Breaker Pattern** (for gRPC calls):
```go
type CircuitBreaker struct {
    failureThreshold int
    failureCount     int
    state            string  // "closed", "open", "half-open"
    lastFailureTime  time.Time
}

func (cb *CircuitBreaker) Call(fn func() error) error {
    if cb.state == "open" {
        if time.Since(cb.lastFailureTime) > 60*time.Second {
            cb.state = "half-open"  // Retry after 60 seconds
        } else {
            return ErrCircuitBreakerOpen
        }
    }

    err := fn()

    if err != nil {
        cb.failureCount++
        cb.lastFailureTime = time.Now()

        if cb.failureCount >= cb.failureThreshold {
            cb.state = "open"
            log.Error("Circuit breaker opened due to failures")
        }

        return err
    }

    // Success - reset
    cb.failureCount = 0
    cb.state = "closed"
    return nil
}

// Usage in user service client
func (c *UserServiceClient) CreateUser(ctx context.Context, req *CreateUserRequest) (*User, error) {
    var user *User
    var err error

    circuitBreakerErr := c.circuitBreaker.Call(func() error {
        user, err = c.grpcClient.CreateUser(ctx, req)
        return err
    })

    if circuitBreakerErr == ErrCircuitBreakerOpen {
        // Fallback: Queue request for retry
        c.queueForRetry(req)
        return nil, errors.New("User service temporarily unavailable, request queued")
    }

    return user, err
}
```

---

## Part 5: Success Metrics and KPIs

### 5.1 Performance Targets (from Proposal)

| Metric | Target | Current Baseline | Improvement |
|--------|--------|------------------|-------------|
| **Onboarding Time** | 9 minutes | 30 minutes | 70% reduction |
| **API Calls per Prospect** | 1-2 calls | 5+ calls | 60% reduction |
| **Bulk Import Speed** | 1000 records < 30s | N/A (not implemented) | New capability |
| **Vetting Processing Time** | 4 hours (parallel) | 48 hours (sequential) | 92% reduction |
| **gRPC Throughput** | 10,000 prospects/min | N/A | New capability |
| **NATS Event Latency** | < 100ms p95 | N/A | New capability |
| **REST Response Time** | < 200ms p95 | ~150ms (existing) | Maintain |
| **Database Query Time** | < 50ms p99 | ~40ms (existing) | Maintain |

### 5.2 System Efficiency Metrics

**API Endpoint Explosion Prevention**:
- ❌ Original REST-only approach: +28 new endpoints (441 → 469, +6.3% growth)
- ✅ Event-driven approach: +9 new endpoints (441 → 450, +2% growth)
- 🎯 **Result**: 68% reduction in endpoint proliferation

**Code Reusability**:
- ✅ Bulk import infrastructure: 100% reused (37 hours saved)
- ✅ Domain entities: 100% complete, no changes needed
- ✅ Database schema: 100% complete, no changes needed
- 🎯 **Result**: 103 hours of existing work leveraged

**Development Efficiency**:
- Original gap analysis estimate: 226 hours (~5.5 weeks)
- Event-driven approach estimate: 160 hours (~4 weeks)
- 🎯 **Result**: 66 hours saved (29% reduction)

### 5.3 Business Impact Metrics

**Prospect-to-Renter Conversion Funnel**:
```
Total Prospects Created          1000
  ↓ (90% submit application)
Applications Submitted            900
  ↓ (70% pass vetting)
Vetting Approved                  630
  ↓ (95% convert to renters)
Renters Created                   598
  ↓ (90% activate within 7 days)
Active Renters                    538

Conversion Rate: 53.8%
Average Time to Activation: 5 days
Abandonment Points:
  - Application submission: 10% (reduce with self-service portal)
  - Vetting failure: 30% (reduce with pre-qualification)
  - Activation: 10% (reduce with SMS reminders)
```

---

## Part 6: Risk Mitigation

### 6.1 Technical Risks

| Risk | Probability | Impact | Mitigation Strategy |
|------|------------|--------|---------------------|
| **NATS event handler failures** | Medium | High | Implement saga compensation, persistent event log, retry queues |
| **gRPC service downtime** | Low | Medium | Circuit breaker pattern, fallback to REST, health checks |
| **Cross-module data inconsistency** | Medium | High | Idempotency keys, consistency validation jobs, event sourcing |
| **Third-party vetting API failures** | High | Medium | Graceful degradation, manual vetting fallback, SLA monitoring |
| **Activation code security breach** | Low | Critical | bcrypt hashing, rate limiting, IP tracking, expiration enforcement |
| **Database migration issues** | Low | High | Migration rollback plan, blue-green deployment, database backups |

### 6.2 Project Delivery Risks

| Risk | Probability | Impact | Mitigation Strategy |
|------|------------|--------|---------------------|
| **Scope creep** | High | Medium | Strict MVP definition, defer advanced features to post-MVP |
| **Dependency on external services** | Medium | High | Mock services for development, fallback implementations |
| **Underestimated effort** | Medium | High | 20% time buffer, incremental delivery, weekly progress reviews |
| **Integration testing delays** | Medium | Medium | Parallel development of integration tests, testcontainers usage |

---

## Part 7: Appendices

### Appendix A: Complete API Endpoint Reference

**New REST Endpoints** (9 total):
```bash
# Prospect Management (4 endpoints)
POST   /api/v1/rental/prospects              # Create new prospect
GET    /api/v1/rental/prospects/{id}         # Get prospect details
PUT    /api/v1/rental/prospects/{id}         # Update prospect
DELETE /api/v1/rental/prospects/{id}         # Delete prospect

# Workflow Triggers (3 endpoints)
POST   /api/v1/rental/prospects/{id}/apply   # Submit application
POST   /api/v1/rental/prospects/{id}/approve # Manual approval
POST   /api/v1/rental/prospects/{id}/reject  # Manual rejection

# Status Queries (2 endpoints)
GET    /api/v1/rental/prospects/{id}/status  # Get lifecycle stage
GET    /api/v1/rental/prospects/{id}/vetting # Get vetting progress
```

**Existing Bulk Import Endpoints** (reused, 7 total):
```bash
POST   /api/v1/imports/jobs                  # Create import (supports "renters")
GET    /api/v1/imports/jobs                  # List import jobs
GET    /api/v1/imports/jobs/:id              # Get job status
POST   /api/v1/imports/jobs/:id/validate     # Validate CSV
POST   /api/v1/imports/jobs/:id/process      # Process import
POST   /api/v1/imports/jobs/:id/cancel       # Cancel import
GET    /api/v1/imports/templates/:type       # Download CSV template
```

**Total New Endpoints**: 9 (REST) + reuse 7 (existing) = 16 endpoints covering all use cases

---

### Appendix B: NATS Event Catalog

**Prospect Lifecycle Events**:
```
rental.prospect.created                      # New prospect registered
rental.application.submitted                 # Application submission triggered
rental.vetting.started                       # Vetting saga initiated
rental.vetting.step.completed                # Individual vetting step done
rental.vetting.completed                     # All vetting checks done
rental.application.approved                  # Prospect approved for rental
rental.application.rejected                  # Prospect rejected
rental.prospect.converted                    # Prospect converted to renter
```

**Cross-Module Integration Events**:
```
user.renter.created                          # User account created (from User Management)
auth.activation.required                     # Activation code needed (to Notification)
notification.email.activation_code           # Send activation email (from Notification)
auth.user.activated                          # User activated successfully
property.assigned                            # Property assigned to renter (to Property)
payment.schedule.created                     # Payment schedule created (to Financial)
```

**Vetting Workflow Events**:
```
rental.background_check.requested            # Trigger background check
rental.background_check.completed            # Background check done
rental.employment_verification.requested     # Trigger employment verification
rental.employment_verification.completed     # Employment verified
rental.reference_check.requested             # Trigger reference check
rental.reference_check.completed             # Reference check done
rental.credit_check.requested                # Trigger credit check
rental.credit_check.completed                # Credit check done
```

---

### Appendix C: gRPC Service Methods

**RenterManagementService** (13 methods):
```protobuf
service RenterManagementService {
  // Core CRUD (3 methods)
  rpc CreateProspect(CreateProspectRequest) returns (CreateProspectResponse);
  rpc GetProspect(GetProspectRequest) returns (Prospect);
  rpc UpdateProspectStatus(UpdateProspectStatusRequest) returns (UpdateProspectStatusResponse);

  // Bulk Operations (3 methods)
  rpc BulkImportProspects(stream ProspectData) returns (BulkImportResponse);
  rpc BulkUpdateProspectStatus(stream ProspectStatusUpdate) returns (BulkUpdateResponse);
  rpc BulkImportExistingRenters(stream ExistingRenterImportData) returns (BulkImportResponse);

  // Search and Query (4 methods)
  rpc SearchProspects(SearchProspectsRequest) returns (stream Prospect);
  rpc GetProspectsByStatus(ProspectStatusRequest) returns (stream Prospect);
  rpc GetVettingStatus(VettingStatusRequest) returns (VettingStatus);
  rpc GetRentersByProperty(PropertyRequest) returns (stream Renter);

  // Workflow Operations (2 methods)
  rpc ProcessVetting(VettingRequest) returns (stream VettingProgress);
  rpc GetConversionMetrics(MetricsRequest) returns (ConversionMetrics);

  // Analytics (1 method)
  rpc GenerateRenterReport(ReportRequest) returns (stream ReportData);
}
```

---

## Conclusion

This consolidated implementation plan reconciles the **event-driven architecture vision** from the original proposal with the **current implementation reality** to create a pragmatic, actionable roadmap.

**Key Achievements**:
1. ✅ **Minimized API endpoint explosion**: 9 new REST endpoints (vs 28 originally planned)
2. ✅ **Leveraged existing infrastructure**: Reused bulk import system (37 hours saved)
3. ✅ **Event-driven architecture**: NATS orchestration for complex workflows
4. ✅ **gRPC for bulk operations**: High-performance streaming for imports
5. ✅ **Realistic effort estimate**: 160 hours (4 weeks) for complete implementation
6. ✅ **MVP-first approach**: 95 hours (2.5 weeks) for core functionality
7. ✅ **Inter-module communication patterns**: Clear gRPC (sync) vs NATS (async) usage
8. ✅ **End-to-end UI flow documented**: Complete agency-to-renter onboarding journey

**Next Steps**:
1. **Approve this plan** - Confirm event-driven approach aligns with product vision
2. **Allocate resources** - Assign 2 backend developers for 4 weeks
3. **Begin Phase 1** - Repository and application service implementation
4. **Daily standups** - Track progress against 160-hour estimate
5. **Incremental delivery** - Ship MVP after Phase 1-3 completion

---

**Document Metadata**:
- **Version**: 1.0
- **Created**: October 31, 2025
- **Author**: MAAGI Development Team (via Claude Code)
- **Status**: Ready for Review
- **Related Documents**:
  - `docs/proposals/AGENCY_RENTER_WORKFLOW_PROPOSAL_V2.md` (source proposal)
  - `docs/implementation/agency-renter-workflow/IMPLEMENTATION_GAP_ANALYSIS.md` (gap analysis)
  - `docs/implementation/agency-renter-workflow/BULK_IMPORT_REUSABILITY_ANALYSIS.md` (reusability study)
