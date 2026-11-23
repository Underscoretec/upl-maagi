# Prospect Onboarding Example

**Version**: 1.0
**Date**: October 31, 2025
**Purpose**: Show complete example of onboarding a prospect from initial contact to activated renter
**Related Documents**:
- `IMPLEMENTATION_STATUS_CURRENT_VS_REQUIRED.md`
- `CONSOLIDATED_IMPLEMENTATION_PLAN.md`

---

## Overview

This document demonstrates the complete prospect-to-renter workflow using the MAAGI rental module, including all database interactions, domain events, and API calls.

## Prerequisites

1. **Running MAAGI server** with all migrations applied
2. **Valid tenant** context (agency)
3. **Authenticated user** with appropriate permissions
4. **Database access** to rental schema

---

## Phase 1: Creating a Prospect

### 1.1 Initial Contact (API Call)

**Scenario**: Agency staff member creates a new prospect from a property inquiry.

```bash
# POST /api/v1/rental/prospects
curl -X POST http://localhost:8080/api/v1/rental/prospects \
  -H "Authorization: Bearer $AGENCY_STAFF_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "fatou.diop@example.com",
    "first_name": "Fatou",
    "last_name": "Diop",
    "phone_number": "+221771234567",
    "interested_properties": ["550e8400-e29b-41d4-a716-446655440050"],
    "desired_move_date": "2025-12-01T00:00:00Z",
    "budget_range": {
      "min_amount": 200000,
      "max_amount": 350000,
      "currency": "XOF"
    },
    "source": "property_website",
    "source_details": {
      "referrer_url": "https://maagi.com/properties/almadies-2br",
      "utm_source": "website"
    },
    "notes": "Looking for 2-bedroom apartment in Almadies area",
    "tags": ["2-bedroom", "almadies", "family"]
  }'
```

**Expected Response**:
```json
{
  "success": true,
  "data": {
    "id": "7a3c5e10-9f8b-4d2c-a1e6-3b4f5c6d7e8f",
    "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
    "email": "fatou.diop@example.com",
    "first_name": "Fatou",
    "last_name": "Diop",
    "status": "prospect",
    "lifecycle_stage": "prospect",
    "created_at": "2025-10-31T10:30:00Z",
    "inquiry_date": "2025-10-31T10:30:00Z"
  }
}
```

### 1.2 Database State After Creation

**Table: `rental.prospects`**
```sql
SELECT id, email, first_name, last_name, status, lifecycle_stage, inquiry_date
FROM rental.prospects
WHERE email = 'fatou.diop@example.com';

-- Result:
-- id: 7a3c5e10-9f8b-4d2c-a1e6-3b4f5c6d7e8f
-- email: fatou.diop@example.com
-- first_name: Fatou
-- last_name: Diop
-- status: prospect
-- lifecycle_stage: prospect
-- inquiry_date: 2025-10-31 10:30:00
```

**Table: `rental.prospect_lifecycle_events`**
```sql
SELECT event_type, lifecycle_stage, occurred_at, notes
FROM rental.prospect_lifecycle_events
WHERE prospect_id = '7a3c5e10-9f8b-4d2c-a1e6-3b4f5c6d7e8f'
ORDER BY occurred_at;

-- Result:
-- event_type: inquiry_received
-- lifecycle_stage: prospect
-- occurred_at: 2025-10-31 10:30:00
-- notes: Initial inquiry from property website
```

### 1.3 Domain Events Published

**Event 1: ProspectCreatedEvent**
```json
{
  "event_id": "evt_001",
  "event_type": "rental.prospect.created",
  "aggregate_id": "7a3c5e10-9f8b-4d2c-a1e6-3b4f5c6d7e8f",
  "occurred_at": "2025-10-31T10:30:00Z",
  "payload": {
    "prospect_id": "7a3c5e10-9f8b-4d2c-a1e6-3b4f5c6d7e8f",
    "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
    "email": "fatou.diop@example.com",
    "contact_source": "property_website",
    "interested_property_id": "550e8400-e29b-41d4-a716-446655440050"
  }
}
```

---

## Phase 2: Prospect Engagement

### 2.1 Schedule Property Viewing

```bash
# POST /api/v1/rental/prospects/{id}/schedule-viewing
curl -X POST http://localhost:8080/api/v1/rental/prospects/7a3c5e10-9f8b-4d2c-a1e6-3b4f5c6d7e8f/schedule-viewing \
  -H "Authorization: Bearer $AGENCY_STAFF_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "property_id": "550e8400-e29b-41d4-a716-446655440050",
    "scheduled_date": "2025-11-05T14:00:00Z",
    "agent_id": "550e8400-e29b-41d4-a716-446655440010",
    "notes": "Confirmed via phone call"
  }'
```

### 2.2 Update Prospect Information

```bash
# PUT /api/v1/rental/prospects/{id}
curl -X PUT http://localhost:8080/api/v1/rental/prospects/7a3c5e10-9f8b-4d2c-a1e6-3b4f5c6d7e8f \
  -H "Authorization: Bearer $AGENCY_STAFF_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "+221771234567",
    "preferred_contact_method": "whatsapp",
    "employment_status": "employed",
    "employer_name": "Sonatel SA",
    "monthly_income": {
      "amount": 500000,
      "currency": "XOF"
    }
  }'
```

---

## Phase 3: Application Submission

### 3.1 Prospect Submits Application

**Scenario**: After viewing the property, Fatou decides to apply.

```bash
# POST /api/v1/rental/prospects/{id}/submit-application
curl -X POST http://localhost:8080/api/v1/rental/prospects/7a3c5e10-9f8b-4d2c-a1e6-3b4f5c6d7e8f/submit-application \
  -H "Authorization: Bearer $AGENCY_STAFF_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "property_id": "550e8400-e29b-41d4-a716-446655440050",
    "desired_move_in_date": "2025-12-01",
    "lease_duration_months": 12,
    "employment_info": {
      "employer_name": "Sonatel SA",
      "job_title": "Network Engineer",
      "employment_type": "full_time",
      "start_date": "2020-03-15",
      "employer_contact": "+221338692000",
      "employer_address": "46 Boulevard de la République, Dakar",
      "years_employed": 5,
      "is_current_job": true
    },
    "financial_info": {
      "monthly_income": {
        "amount": 500000,
        "currency": "XOF"
      },
      "bank_info": {
        "bank_name": "BICIS",
        "account_type": "checking",
        "account_exists": true
      }
    },
    "emergency_contact": {
      "name": "Aminata Diop",
      "relationship": "sister",
      "phone": "+221775551234",
      "email": "aminata.diop@example.com"
    },
    "references": [
      {
        "name": "Mamadou Fall",
        "relationship": "previous_landlord",
        "phone": "+221776667788",
        "email": "mamadou.fall@example.com",
        "address": "Mermoz, Dakar"
      }
    ]
  }'
```

**Expected Response**:
```json
{
  "success": true,
  "data": {
    "prospect_id": "7a3c5e10-9f8b-4d2c-a1e6-3b4f5c6d7e8f",
    "status": "applicant",
    "lifecycle_stage": "applicant",
    "application_date": "2025-11-05T15:30:00Z",
    "vetting_workflow_id": "vw_a1b2c3d4e5f6",
    "message": "Application submitted successfully. Vetting process initiated."
  }
}
```

### 3.2 Database State After Application

**Table: `rental.prospects` (Updated)**
```sql
SELECT status, lifecycle_stage, application_date, vetting_workflow_id
FROM rental.prospects
WHERE id = '7a3c5e10-9f8b-4d2c-a1e6-3b4f5c6d7e8f';

-- Result:
-- status: applicant
-- lifecycle_stage: applicant
-- application_date: 2025-11-05 15:30:00
-- vetting_workflow_id: vw_a1b2c3d4e5f6
```

**Table: `rental.vetting_workflows` (New Record)**
```sql
SELECT id, prospect_id, status, started_at,
       background_check_status, employment_verification_status,
       credit_check_status, reference_check_status
FROM rental.vetting_workflows
WHERE prospect_id = '7a3c5e10-9f8b-4d2c-a1e6-3b4f5c6d7e8f';

-- Result:
-- id: vw_a1b2c3d4e5f6
-- prospect_id: 7a3c5e10-9f8b-4d2c-a1e6-3b4f5c6d7e8f
-- status: in_progress
-- started_at: 2025-11-05 15:30:00
-- background_check_status: pending
-- employment_verification_status: pending
-- credit_check_status: pending
-- reference_check_status: pending
```

### 3.3 Domain Events Published

**Event 2: ApplicationSubmittedEvent**
```json
{
  "event_id": "evt_002",
  "event_type": "rental.prospect.application_submitted",
  "aggregate_id": "7a3c5e10-9f8b-4d2c-a1e6-3b4f5c6d7e8f",
  "occurred_at": "2025-11-05T15:30:00Z",
  "payload": {
    "prospect_id": "7a3c5e10-9f8b-4d2c-a1e6-3b4f5c6d7e8f",
    "property_id": "550e8400-e29b-41d4-a716-446655440050",
    "application_date": "2025-11-05T15:30:00Z",
    "vetting_workflow_id": "vw_a1b2c3d4e5f6"
  }
}
```

**Event 3: VettingWorkflowStartedEvent**
```json
{
  "event_id": "evt_003",
  "event_type": "rental.vetting.workflow_started",
  "aggregate_id": "vw_a1b2c3d4e5f6",
  "occurred_at": "2025-11-05T15:30:00Z",
  "payload": {
    "workflow_id": "vw_a1b2c3d4e5f6",
    "prospect_id": "7a3c5e10-9f8b-4d2c-a1e6-3b4f5c6d7e8f",
    "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
    "checks_required": [
      "background_check",
      "employment_verification",
      "credit_check",
      "reference_check"
    ]
  }
}
```

---

## Phase 4: Automated Vetting Process

### 4.1 Background Check Processing

**Background Event Handler** (automatically triggered):
```go
// This runs automatically when VettingWorkflowStartedEvent is published
func (h *BackgroundCheckHandler) Handle(ctx context.Context, event VettingWorkflowStartedEvent) error {
    // 1. Call third-party background check service
    result := h.backgroundCheckService.RunCheck(ctx, BackgroundCheckRequest{
        FirstName: event.ProspectFirstName,
        LastName:  event.ProspectLastName,
        Email:     event.ProspectEmail,
        DOB:       event.ProspectDOB,
    })

    // 2. Update vetting workflow
    vetting.UpdateBackgroundCheck(result)

    // 3. Publish completion event
    h.eventBus.Publish(ctx, BackgroundCheckCompletedEvent{
        WorkflowID: event.WorkflowID,
        Result:     result,
    })

    return nil
}
```

**Database Update**:
```sql
-- After background check completes
UPDATE rental.vetting_workflows
SET background_check_status = 'completed',
    background_check_completed_at = NOW(),
    background_check_data = '{"status": "clear", "criminal_record": false, "verified_at": "2025-11-05T16:00:00Z"}'::jsonb
WHERE id = 'vw_a1b2c3d4e5f6';
```

### 4.2 Employment Verification Processing

**Employment Verification Handler** (automatically triggered):
```go
func (h *EmploymentVerificationHandler) Handle(ctx context.Context, event VettingWorkflowStartedEvent) error {
    // 1. Contact employer for verification
    result := h.verificationService.VerifyEmployment(ctx, EmploymentVerificationRequest{
        EmployerName:    event.EmploymentInfo.EmployerName,
        EmployerContact: event.EmploymentInfo.EmployerContact,
        ApplicantName:   event.ProspectFullName,
        JobTitle:        event.EmploymentInfo.JobTitle,
    })

    // 2. Update vetting workflow
    vetting.UpdateEmploymentVerification(result)

    // 3. Publish completion event
    h.eventBus.Publish(ctx, EmploymentVerificationCompletedEvent{
        WorkflowID: event.WorkflowID,
        Result:     result,
    })

    return nil
}
```

**Database Update**:
```sql
UPDATE rental.vetting_workflows
SET employment_verification_status = 'completed',
    employment_verification_completed_at = NOW(),
    employment_verification_data = '{"verified": true, "employer_confirmed": true, "income_range_confirmed": true}'::jsonb
WHERE id = 'vw_a1b2c3d4e5f6';
```

### 4.3 Credit Check Processing

**Database Update**:
```sql
UPDATE rental.vetting_workflows
SET credit_check_status = 'completed',
    credit_check_completed_at = NOW(),
    credit_check_data = '{"score": 720, "rating": "good", "payment_history": "positive"}'::jsonb
WHERE id = 'vw_a1b2c3d4e5f6';
```

### 4.4 Reference Check Processing

**Database Update**:
```sql
UPDATE rental.vetting_workflows
SET reference_check_status = 'completed',
    reference_check_completed_at = NOW(),
    reference_check_data = '{"references_contacted": 1, "positive_responses": 1, "landlord_recommendation": "positive"}'::jsonb
WHERE id = 'vw_a1b2c3d4e5f6';
```

### 4.5 Check Vetting Status

```bash
# GET /api/v1/rental/prospects/{id}/vetting-status
curl -X GET http://localhost:8080/api/v1/rental/prospects/7a3c5e10-9f8b-4d2c-a1e6-3b4f5c6d7e8f/vetting-status \
  -H "Authorization: Bearer $AGENCY_STAFF_TOKEN"
```

**Response**:
```json
{
  "success": true,
  "data": {
    "workflow_id": "vw_a1b2c3d4e5f6",
    "status": "completed",
    "started_at": "2025-11-05T15:30:00Z",
    "completed_at": "2025-11-05T18:45:00Z",
    "checks": {
      "background_check": {
        "status": "completed",
        "result": "clear",
        "completed_at": "2025-11-05T16:00:00Z"
      },
      "employment_verification": {
        "status": "completed",
        "result": "verified",
        "completed_at": "2025-11-05T17:15:00Z"
      },
      "credit_check": {
        "status": "completed",
        "result": "good",
        "score": 720,
        "completed_at": "2025-11-05T17:45:00Z"
      },
      "reference_check": {
        "status": "completed",
        "result": "positive",
        "completed_at": "2025-11-05T18:30:00Z"
      }
    },
    "overall_result": "approved",
    "recommendation": "Proceed with lease agreement"
  }
}
```

---

## Phase 5: Approval & RenterProfile Creation

### 5.1 Approve Application

**Scenario**: All vetting checks passed, agency manager approves the application.

```bash
# POST /api/v1/rental/prospects/{id}/approve
curl -X POST http://localhost:8080/api/v1/rental/prospects/7a3c5e10-9f8b-4d2c-a1e6-3b4f5c6d7e8f/approve \
  -H "Authorization: Bearer $AGENCY_MANAGER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "approved_by": "550e8400-e29b-41d4-a716-446655440010",
    "approval_notes": "All vetting checks passed. Excellent employment history and references.",
    "create_renter_profile": true
  }'
```

**Expected Response**:
```json
{
  "success": true,
  "data": {
    "prospect_id": "7a3c5e10-9f8b-4d2c-a1e6-3b4f5c6d7e8f",
    "status": "approved",
    "lifecycle_stage": "approved",
    "approved_at": "2025-11-06T09:00:00Z",
    "approved_by": "550e8400-e29b-41d4-a716-446655440010",
    "renter_profile_id": "rp_550e8400-1234-5678-abcd-ef0123456789",
    "message": "Application approved. RenterProfile created."
  }
}
```

### 5.2 Database State After Approval

**Table: `rental.prospects` (Updated)**
```sql
SELECT status, lifecycle_stage, approved_at, approved_by, renter_profile_id
FROM rental.prospects
WHERE id = '7a3c5e10-9f8b-4d2c-a1e6-3b4f5c6d7e8f';

-- Result:
-- status: approved
-- lifecycle_stage: approved
-- approved_at: 2025-11-06 09:00:00
-- approved_by: 550e8400-e29b-41d4-a716-446655440010
-- renter_profile_id: rp_550e8400-1234-5678-abcd-ef0123456789
```

**Table: `rental.renter_profiles` (New Record Created)**
```sql
SELECT id, tenant_id, user_id, email, first_name, last_name,
       status, monthly_income, bank_name, employer_name, job_title
FROM rental.renter_profiles
WHERE id = 'rp_550e8400-1234-5678-abcd-ef0123456789';

-- Result:
-- id: rp_550e8400-1234-5678-abcd-ef0123456789
-- tenant_id: 550e8400-e29b-41d4-a716-446655440001
-- user_id: NULL (not yet activated)
-- email: fatou.diop@example.com
-- first_name: Fatou
-- last_name: Diop
-- status: pending_activation
-- monthly_income: 500000
-- bank_name: BICIS
-- employer_name: Sonatel SA
-- job_title: Network Engineer
```

### 5.3 Domain Events Published

**Event 4: ProspectApprovedEvent**
```json
{
  "event_id": "evt_004",
  "event_type": "rental.prospect.approved",
  "aggregate_id": "7a3c5e10-9f8b-4d2c-a1e6-3b4f5c6d7e8f",
  "occurred_at": "2025-11-06T09:00:00Z",
  "payload": {
    "prospect_id": "7a3c5e10-9f8b-4d2c-a1e6-3b4f5c6d7e8f",
    "approved_by": "550e8400-e29b-41d4-a716-446655440010",
    "approval_notes": "All vetting checks passed.",
    "renter_profile_id": "rp_550e8400-1234-5678-abcd-ef0123456789"
  }
}
```

**Event 5: RenterProfileCreatedEvent**
```json
{
  "event_id": "evt_005",
  "event_type": "rental.renter_profile.created",
  "aggregate_id": "rp_550e8400-1234-5678-abcd-ef0123456789",
  "occurred_at": "2025-11-06T09:00:00Z",
  "payload": {
    "renter_profile_id": "rp_550e8400-1234-5678-abcd-ef0123456789",
    "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
    "email": "fatou.diop@example.com",
    "status": "pending_activation",
    "created_from_prospect_id": "7a3c5e10-9f8b-4d2c-a1e6-3b4f5c6d7e8f"
  }
}
```

---

## Phase 6: Renter Activation (Passwordless)

### 6.1 Generate Activation Code

**Scenario**: System automatically generates passwordless activation code and sends email to Fatou.

```bash
# POST /api/v1/rental/renter-profiles/{id}/generate-activation
curl -X POST http://localhost:8080/api/v1/rental/renter-profiles/rp_550e8400-1234-5678-abcd-ef0123456789/generate-activation \
  -H "Authorization: Bearer $AGENCY_STAFF_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "user_550e8400-abcd-1234-5678-ef0123456789",
    "send_email": true,
    "email_template": "renter_activation_welcome"
  }'
```

**Expected Response**:
```json
{
  "success": true,
  "data": {
    "activation_id": "act_a1b2c3d4e5f6g7h8",
    "renter_profile_id": "rp_550e8400-1234-5678-abcd-ef0123456789",
    "code_sent_to": "fatou.diop@example.com",
    "expires_at": "2025-11-13T09:00:00Z",
    "message": "Activation code generated and sent via email"
  }
}
```

### 6.2 Database State After Code Generation

**Table: `rental.renter_activations`**
```sql
SELECT id, renter_profile_id, user_id, activation_code_hash,
       expires_at, is_activated, created_at
FROM rental.renter_activations
WHERE renter_profile_id = 'rp_550e8400-1234-5678-abcd-ef0123456789';

-- Result:
-- id: act_a1b2c3d4e5f6g7h8
-- renter_profile_id: rp_550e8400-1234-5678-abcd-ef0123456789
-- user_id: user_550e8400-abcd-1234-5678-ef0123456789
-- activation_code_hash: $2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy
-- expires_at: 2025-11-13 09:00:00
-- is_activated: false
-- created_at: 2025-11-06 09:00:00
```

### 6.3 Email Sent to Renter

**Email Subject**: Welcome to MAAGI - Activate Your Renter Account

**Email Body**:
```
Bonjour Fatou,

Félicitations! Votre candidature a été approuvée.

Pour activer votre compte locataire, veuillez cliquer sur le lien ci-dessous:

https://app.maagi.com/activate?code=ABC123XYZ789

Ce lien expirera le 13 novembre 2025 à 09:00.

Cordialement,
L'équipe MAAGI
```

### 6.4 Renter Activates Account

**Scenario**: Fatou clicks the activation link and sets up her profile.

```bash
# POST /api/v1/rental/renter-activations/activate
curl -X POST http://localhost:8080/api/v1/rental/renter-activations/activate \
  -H "Content-Type: application/json" \
  -d '{
    "activation_code": "ABC123XYZ789",
    "preferred_language": "fr",
    "profile_updates": {
      "phone": "+221771234567",
      "preferred_contact_method": "whatsapp"
    },
    "ip_address": "196.200.123.45",
    "user_agent": "Mozilla/5.0 (iPhone; CPU iPhone OS 14_6 like Mac OS X)"
  }'
```

**Expected Response**:
```json
{
  "success": true,
  "data": {
    "renter_profile_id": "rp_550e8400-1234-5678-abcd-ef0123456789",
    "user_id": "user_550e8400-abcd-1234-5678-ef0123456789",
    "status": "active",
    "activated_at": "2025-11-06T14:30:00Z",
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "message": "Account activated successfully. Welcome to MAAGI!"
  }
}
```

### 6.5 Final Database State

**Table: `rental.renter_profiles` (Updated)**
```sql
SELECT id, user_id, status, email, phone, activated_at
FROM rental.renter_profiles
WHERE id = 'rp_550e8400-1234-5678-abcd-ef0123456789';

-- Result:
-- id: rp_550e8400-1234-5678-abcd-ef0123456789
-- user_id: user_550e8400-abcd-1234-5678-ef0123456789
-- status: active
-- email: fatou.diop@example.com
-- phone: +221771234567
-- activated_at: 2025-11-06 14:30:00
```

**Table: `rental.renter_activations` (Updated)**
```sql
SELECT is_activated, activated_at, activation_ip, activation_user_agent
FROM rental.renter_activations
WHERE id = 'act_a1b2c3d4e5f6g7h8';

-- Result:
-- is_activated: true
-- activated_at: 2025-11-06 14:30:00
-- activation_ip: 196.200.123.45
-- activation_user_agent: Mozilla/5.0 (iPhone; CPU iPhone OS 14_6...)
```

**Table: `user_management.users` (Created by User Module)**
```sql
SELECT id, email, first_name, last_name, primary_role_id, email_verified
FROM user_management.users
WHERE id = 'user_550e8400-abcd-1234-5678-ef0123456789';

-- Result:
-- id: user_550e8400-abcd-1234-5678-ef0123456789
-- email: fatou.diop@example.com
-- first_name: Fatou
-- last_name: Diop
-- primary_role_id: <renter_role_id>
-- email_verified: true
```

### 6.6 Final Domain Events

**Event 6: RenterActivatedEvent**
```json
{
  "event_id": "evt_006",
  "event_type": "rental.renter.activated",
  "aggregate_id": "rp_550e8400-1234-5678-abcd-ef0123456789",
  "occurred_at": "2025-11-06T14:30:00Z",
  "payload": {
    "renter_profile_id": "rp_550e8400-1234-5678-abcd-ef0123456789",
    "user_id": "user_550e8400-abcd-1234-5678-ef0123456789",
    "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
    "email": "fatou.diop@example.com",
    "activation_method": "passwordless_code",
    "activated_at": "2025-11-06T14:30:00Z"
  }
}
```

---

## Complete Event Timeline

| Time | Event Type | Description |
|------|-----------|-------------|
| 2025-10-31 10:30:00 | ProspectCreatedEvent | Fatou created as prospect |
| 2025-11-05 15:30:00 | ApplicationSubmittedEvent | Application submitted for property |
| 2025-11-05 15:30:00 | VettingWorkflowStartedEvent | Automated vetting initiated |
| 2025-11-05 16:00:00 | BackgroundCheckCompletedEvent | Background check cleared |
| 2025-11-05 17:15:00 | EmploymentVerificationCompletedEvent | Employment verified |
| 2025-11-05 17:45:00 | CreditCheckCompletedEvent | Credit check passed |
| 2025-11-05 18:30:00 | ReferenceCheckCompletedEvent | References confirmed positive |
| 2025-11-05 18:45:00 | VettingWorkflowCompletedEvent | All checks completed successfully |
| 2025-11-06 09:00:00 | ProspectApprovedEvent | Application approved by manager |
| 2025-11-06 09:00:00 | RenterProfileCreatedEvent | RenterProfile created |
| 2025-11-06 09:00:00 | ActivationCodeGeneratedEvent | Passwordless code generated |
| 2025-11-06 14:30:00 | RenterActivatedEvent | Fatou activated her account |

---

## Database Tables Summary

### Final State of All Tables

```sql
-- 1. Prospect record
SELECT * FROM rental.prospects
WHERE id = '7a3c5e10-9f8b-4d2c-a1e6-3b4f5c6d7e8f';

-- 2. Vetting workflow
SELECT * FROM rental.vetting_workflows
WHERE prospect_id = '7a3c5e10-9f8b-4d2c-a1e6-3b4f5c6d7e8f';

-- 3. RenterProfile
SELECT * FROM rental.renter_profiles
WHERE id = 'rp_550e8400-1234-5678-abcd-ef0123456789';

-- 4. Activation record
SELECT * FROM rental.renter_activations
WHERE renter_profile_id = 'rp_550e8400-1234-5678-abcd-ef0123456789';

-- 5. Lifecycle events
SELECT * FROM rental.prospect_lifecycle_events
WHERE prospect_id = '7a3c5e10-9f8b-4d2c-a1e6-3b4f5c6d7e8f'
ORDER BY occurred_at;

-- 6. User record (created by user module)
SELECT * FROM user_management.users
WHERE email = 'fatou.diop@example.com';
```

---

## API Endpoints Used

| Method | Endpoint | Purpose |
|--------|----------|---------|
| POST | `/api/v1/rental/prospects` | Create new prospect |
| PUT | `/api/v1/rental/prospects/{id}` | Update prospect info |
| POST | `/api/v1/rental/prospects/{id}/submit-application` | Submit rental application |
| GET | `/api/v1/rental/prospects/{id}/vetting-status` | Check vetting progress |
| POST | `/api/v1/rental/prospects/{id}/approve` | Approve application |
| POST | `/api/v1/rental/renter-profiles/{id}/generate-activation` | Generate activation code |
| POST | `/api/v1/rental/renter-activations/activate` | Activate renter account |

---

## Next Steps After Activation

1. **Lease Creation**: Create lease agreement for Fatou
   ```bash
   POST /api/v1/rental/leases
   ```

2. **Payment Setup**: Link payment methods
   ```bash
   POST /api/v1/financial/payment-methods
   ```

3. **Move-in Checklist**: Create property inspection checklist
   ```bash
   POST /api/v1/property/inspections
   ```

4. **Renter Portal Access**: Fatou can now log in to renter portal at:
   - https://app.maagi.com/renter/dashboard
   - View her lease details
   - Make rent payments
   - Submit maintenance requests
   - Communicate with property manager

---

## Key Takeaways

### Automated Steps (No Manual Intervention)
1. ✅ Vetting workflow creation
2. ✅ Background checks processing
3. ✅ Employment verification
4. ✅ Credit checks
5. ✅ Reference checks
6. ✅ RenterProfile creation on approval
7. ✅ Activation code generation
8. ✅ Email sending
9. ✅ Event publishing to outbox
10. ✅ Cross-module event propagation

### Manual Steps (Agency Staff/Renter Actions)
1. 👤 Creating initial prospect record
2. 👤 Updating prospect information
3. 👤 Submitting application (renter action)
4. 👤 Approving/rejecting application (manager action)
5. 👤 Activating account (renter action via email link)

### Total Journey Time
- **Fastest Path**: ~4 hours (if all vetting checks are instant)
- **Typical Path**: 2-5 business days
- **Breakdown**:
  - Prospect creation: Instant
  - Property viewing: 1-3 days
  - Application submission: Instant
  - Vetting process: 2-48 hours (depending on third-party response times)
  - Approval: Same day
  - Activation: Within minutes of email receipt

---

**Last Updated**: October 31, 2025
**Author**: MAAGI Development Team (via Claude Code)
**Status**: Complete Example - Ready for Implementation
