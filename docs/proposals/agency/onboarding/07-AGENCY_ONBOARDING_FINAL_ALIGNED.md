# Agency Onboarding - Final Proposal (Backend-Aligned)

## Overview
Simplified agency onboarding flow aligned with the existing `SelfRegistrationService` backend implementation. This proposal leverages the asynchronous event-driven architecture with NATS for scalable, non-blocking registration processing.

## Key Alignment with Backend
✅ Uses existing `SelfServiceRegistrationRequest` structure
✅ Leverages async NATS event processing (RegistrationRequestEvent)
✅ Follows existing activation code system (base64 encoded, 24h expiry)
✅ Reuses i18n email templates
✅ Plan selection without pricing display (per requirement)
✅ Status polling for registration completion

---

## User Journey Flow

### Step 1: Email Verification First
**URL**: `/signup/agency`

```
┌─────────────────────────────────────────┐
│  ← Back to selection                    │
│                                         │
│     Create Your Agency Account          │
│                                         │
│  First, verify your email address      │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Work Email Address               │   │
│  │ you@company.com                 │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ☐ I agree to Terms & Privacy Policy   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │   Send Verification Code →       │   │
│  └─────────────────────────────────┘   │
│                                         │
│  Already have an account? Sign in      │
└─────────────────────────────────────────┘
```

**API Call**:
```
POST /api/v1/auth/send-activation
{
  "email": "you@company.com",
  "user_type": "agency"
}

Response:
{
  "success": true,
  "message": "Activation code sent to your email",
  "session_id": "temp_xyz"
}
```

---

### Step 2: Enter Activation Code
**URL**: `/signup/agency/verify`

```
┌─────────────────────────────────────────┐
│                                         │
│       Check Your Email                  │
│                                         │
│  We sent an activation code to:        │
│  you@company.com                       │
│                                         │
│  Enter your activation code:           │
│  ┌─────────────────────────────────┐   │
│  │                                  │   │
│  └─────────────────────────────────┘   │
│                                         │
│  Code expires in 24 hours              │
│                                         │
│  Didn't receive it?                    │
│  ┌─────────────────────────────────┐   │
│  │      Resend Code                 │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │         Verify →                 │   │
│  └─────────────────────────────────┘   │
└─────────────────────────────────────────┘
```

**API Call**:
```
POST /api/v1/auth/verify-activation
{
  "session_id": "temp_xyz",
  "code": "base64_encoded_code"
}

Response:
{
  "success": true,
  "verified_token": "verified_abc",
  "email": "you@company.com"
}
```

**Email Template** (Existing - i18n ready):
- Template ID: `registration_activation`
- Languages: EN, FR
- Contains: Activation code + activation URL
- Expiry: 24 hours

---

### Step 3: Complete Registration Form
**URL**: `/signup/agency/complete`

After email verification, collect all required information in ONE comprehensive form:

```
┌─────────────────────────────────────────┐
│  ✅ Email Verified: you@company.com     │
│                                         │
│     Complete Your Registration          │
│                                         │
│  ORGANIZATION DETAILS                   │
│  ┌─────────────────────────────────┐   │
│  │ Organization Name *              │   │
│  │                                  │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Organization Slug * (unique)     │   │
│  │ your-company                     │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Business Type *                  │   │
│  │ [Property Management      ▼]     │   │
│  └─────────────────────────────────┘   │
│                                         │
│  YOUR INFORMATION                       │
│  ┌─────────────┐  ┌─────────────────┐  │
│  │ First Name* │  │ Last Name*      │  │
│  │             │  │                 │  │
│  └─────────────┘  └─────────────────┘  │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Phone Number *                   │   │
│  │                                  │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Password *                       │   │
│  │ ••••••••••••                    │   │
│  └─────────────────────────────────┘   │
│  Strong ████████░░                     │
│                                         │
│  PLAN SELECTION (No Pricing Shown)     │
│  ┌─────────────────────────────────┐   │
│  │ ○ Starter                        │   │
│  │   Perfect for small agencies     │   │
│  │   • Up to 50 properties          │   │
│  │   • 5 team members               │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ ● Professional (Recommended)     │   │
│  │   For growing agencies           │   │
│  │   • Up to 500 properties         │   │
│  │   • Unlimited team members       │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ ○ Enterprise                     │   │
│  │   For large organizations        │   │
│  │   • Unlimited properties         │   │
│  │   • Custom features              │   │
│  └─────────────────────────────────┘   │
│                                         │
│  Template: [Real Estate ▼]             │
│  Billing: ○ Monthly  ● Yearly          │
│                                         │
│  LOCATION & PREFERENCES                 │
│  ┌────────────┐ ┌──────────┐ ┌───────┐ │
│  │ Country*   │ │ State    │ │ City* │ │
│  │ [Select ▼] │ │          │ │       │ │
│  └────────────┘ └──────────┘ └───────┘ │
│                                         │
│  Timezone: [Auto-detected      ▼]      │
│  Language: [English            ▼]      │
│                                         │
│  BUSINESS SIZE (Optional)               │
│  Employee Count: [1-10 ▼]              │
│  Property Count: [1-50 ▼]              │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │    Complete Registration →       │   │
│  └─────────────────────────────────┘   │
└─────────────────────────────────────────┘
```

**API Call** (Matches existing backend):
```
POST /api/v1/tenants/self-register
Headers:
  Authorization: Bearer verified_abc

Request (matches SelfServiceRegistrationRequest):
{
  "organization_name": "Acme Property Management",
  "organization_slug": "acme-property",
  "business_type": "property_management",

  "plan_type": "professional",
  "template_type": "real-estate",
  "billing_period": "yearly",

  "admin_first_name": "John",
  "admin_last_name": "Smith",
  "admin_email": "you@company.com",
  "admin_phone": "+15551234567",
  "admin_password": "hashed_password",

  "country": "US",
  "state": "CA",
  "city": "San Francisco",
  "timezone": "America/Los_Angeles",
  "preferred_language": "en",

  "employee_count": "1-10",
  "property_count": "1-50",
  "annual_revenue": "not_disclosed",

  "agree_to_terms": true,
  "agree_to_privacy": true,
  "marketing_consent": false
}

Response (from backend):
{
  "registration_id": "uuid",
  "status": "pending",
  "message": "Registration submitted successfully. Please check your email for activation instructions.",
  "estimated_completion_ms": 10000
}
```

**Backend Processing** (Existing - Async via NATS):
1. Create registration record (status: `pending`)
2. Publish `RegistrationRequestEvent` to NATS
3. Return immediately with registration_id
4. Background processing (goroutine):
   - Create tenant via `CreateTenantExpress`
   - Generate activation code (base64, 32 bytes)
   - Send activation email (i18n template)
   - Update status to `completed`
   - Publish `RegistrationCompletedEvent`

---

### Step 4: Processing Status
**URL**: `/signup/agency/processing`

Show status while backend processes async:

```
┌─────────────────────────────────────────┐
│                                         │
│    🔄 Setting Up Your Agency...         │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │  [████████████░░░░░░] 75%        │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ✓ Creating your organization          │
│  ✓ Setting up your workspace           │
│  ⏳ Configuring your account...         │
│  ⏳ Sending activation email...         │
│                                         │
│  Estimated time: 10 seconds            │
└─────────────────────────────────────────┘
```

**Frontend Polling**:
```typescript
// Poll registration status
const pollStatus = async (registrationId: string) => {
  const response = await fetch(`/api/v1/tenants/registration/status/${registrationId}`)
  const data = await response.json()

  if (data.status === 'completed') {
    // Redirect to activation sent screen
    router.push({
      name: 'activation-sent',
      params: { registrationId }
    })
  } else if (data.status === 'failed') {
    // Show error
    showError(data.failure_reason)
  } else {
    // Continue polling every 2 seconds
    setTimeout(() => pollStatus(registrationId), 2000)
  }
}
```

**API Call** (Existing):
```
GET /api/v1/tenants/registration/status/{registration_id}

Response:
{
  "registration_id": "uuid",
  "status": "completed",
  "tenant_id": "tenant_uuid",
  "admin_user_id": "user_uuid",
  "activation_code": "base64_code",
  "created_at": "2025-10-04T10:00:00Z",
  "completed_at": "2025-10-04T10:00:08Z"
}
```

---

### Step 5: Activation Email Sent
**URL**: `/signup/agency/activation-sent`

```
┌─────────────────────────────────────────┐
│                                         │
│    ✅ Registration Complete!            │
│                                         │
│  Your agency "Acme Property Management" │
│  has been created successfully!         │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │  📧 Activation Email Sent        │   │
│  │                                  │   │
│  │  Check your inbox at:            │   │
│  │  you@company.com                │   │
│  │                                  │   │
│  │  Click the activation link to    │   │
│  │  complete your setup             │   │
│  └─────────────────────────────────┘   │
│                                         │
│  What's next:                          │
│  1. 📬 Check your email                │
│  2. 🔗 Click activation link           │
│  3. 🚀 Start managing properties       │
│                                         │
│  Didn't receive the email?             │
│  ┌─────────────────────────────────┐   │
│  │      Resend Activation Email     │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │     I Already Activated - Sign In│   │
│  └─────────────────────────────────┘   │
└─────────────────────────────────────────┘
```

**Resend API** (Existing):
```
POST /api/v1/tenants/registration/{registration_id}/resend-activation

Response:
{
  "success": true,
  "message": "Activation email resent successfully"
}
```

---

### Step 6: Account Activation
**URL**: `/auth/activate?code=XXX&id=YYY` (from email link)

```
┌─────────────────────────────────────────┐
│                                         │
│    🔄 Activating Your Account...        │
│                                         │
│  Please wait while we activate your    │
│  agency account                        │
│                                         │
│  [Spinner animation]                   │
└─────────────────────────────────────────┘
```

**API Call** (Existing):
```
POST /api/v1/tenants/activate
{
  "activation_code": "base64_code",
  "registration_id": "uuid"
}

Response:
{
  "success": true,
  "message": "Account activated successfully",
  "redirect_url": "/dashboard"
}
```

**Backend** (Existing):
- Validate activation code
- Check expiration (24 hours)
- Activate admin user account
- Update registration metadata
- Return success

---

### Step 7: Welcome Dashboard
**URL**: `/dashboard`

```
┌─────────────────────────────────────────┐
│                                         │
│  🎉 Welcome to MAAGI, John!             │
│                                         │
│  Your agency "Acme Property Management" │
│  is now active!                        │
│                                         │
│  Quick Start Guide:                    │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ 1. 👥 Invite Your Team           │   │
│  │    [Invite Members] [Skip]       │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ 2. 🏠 Add First Property         │   │
│  │    [Add Property]   [Skip]       │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ 3. 📊 Watch Tutorial (3 min)     │   │
│  │    [▶ Watch Video]  [Skip]       │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │   Go to Dashboard                │   │
│  └─────────────────────────────────┘   │
└─────────────────────────────────────────┘
```

---

## Backend Architecture (Existing)

### Event-Driven Flow (NATS)

```
User Submits Form
       ↓
[API] POST /api/v1/tenants/self-register
       ↓
Create Registration Record (status: pending)
       ↓
Publish RegistrationRequestEvent → NATS
       ↓
Return Response (registration_id, status: pending)
       ↓
[ASYNC] Event Handler Picks Up Event
       ↓
Create Tenant (via TenantService.CreateTenantExpress)
       ↓
Generate Activation Code (base64, 32 bytes)
       ↓
Send Activation Email (i18n template)
       ↓
Update Registration (status: completed)
       ↓
Publish RegistrationCompletedEvent → NATS
```

### Key Backend Components

**1. SelfRegistrationService** (Existing)
- `StartRegistration()` - Accept registration, publish event
- `ProcessRegistration()` - Async event handler
- `GetRegistrationStatus()` - Status polling
- `ActivateAccount()` - Activation code verification
- `ResendActivationEmail()` - Resend activation

**2. Domain Events** (Existing)
- `RegistrationRequestEvent` - Published on registration
- `RegistrationCompletedEvent` - Published on completion
- `RegistrationFailedEvent` - Published on failure
- `TenantCreatedEvent` - Published when tenant created

**3. Registration States**
- `pending` - Initial submission
- `processing` - Being processed
- `completed` - Successfully created, email sent
- `failed` - Processing failed

---

## Plan Display (No Pricing)

### Plan Cards (Feature-focused, no $)

```
┌─────────────────────────────────┐
│ ○ Starter                        │
│   Perfect for small agencies     │
│                                  │
│   ✓ Up to 50 properties          │
│   ✓ 5 team members               │
│   ✓ Basic reporting              │
│   ✓ Email support                │
└─────────────────────────────────┘

┌─────────────────────────────────┐
│ ● Professional (Recommended)     │
│   For growing agencies           │
│                                  │
│   ✓ Up to 500 properties         │
│   ✓ Unlimited team members       │
│   ✓ Advanced analytics           │
│   ✓ Priority support             │
│   ✓ API access                   │
└─────────────────────────────────┘

┌─────────────────────────────────┐
│ ○ Enterprise                     │
│   For large organizations        │
│                                  │
│   ✓ Unlimited properties         │
│   ✓ Unlimited users              │
│   ✓ Dedicated support            │
│   ✓ White-label options          │
│   ✓ Custom integrations          │
│   [Contact Sales]                │
└─────────────────────────────────┘
```

**Note**: Pricing discussed separately with sales/billing team, not shown during signup.

---

## Technical Implementation

### Frontend Components

```
src/features/auth/
├── views/
│   ├── SignupLandingView.vue          # User type selection
│   ├── AgencySignupView.vue           # Main signup coordinator
│   ├── EmailVerificationView.vue      # Email + code entry
│   ├── RegistrationFormView.vue       # Complete form (all fields)
│   ├── ProcessingStatusView.vue       # Async processing status
│   ├── ActivationSentView.vue         # Email sent confirmation
│   └── ActivateAccountView.vue        # Activation handler
├── components/
│   ├── PlanSelector.vue               # Plan cards (no pricing)
│   ├── RegistrationProgress.vue       # Progress indicator
│   └── StatusPoller.vue               # Status polling component
└── services/
    └── registrationService.ts         # API integration
```

### API Integration

```typescript
// registrationService.ts

export const registrationService = {
  // Send activation code
  async sendActivation(email: string): Promise<{ session_id: string }> {
    const response = await api.post('/api/v1/auth/send-activation', {
      email,
      user_type: 'agency'
    })
    return response.data
  },

  // Verify code
  async verifyCode(sessionId: string, code: string): Promise<{ verified_token: string }> {
    const response = await api.post('/api/v1/auth/verify-activation', {
      session_id: sessionId,
      code
    })
    return response.data
  },

  // Submit registration (existing endpoint)
  async submitRegistration(
    data: SelfServiceRegistrationRequest,
    verifiedToken: string
  ): Promise<RegistrationResponse> {
    const response = await api.post('/api/v1/tenants/self-register', data, {
      headers: { Authorization: `Bearer ${verifiedToken}` }
    })
    return response.data
  },

  // Poll status (existing)
  async getStatus(registrationId: string): Promise<RegistrationStatusResponse> {
    const response = await api.get(`/api/v1/tenants/registration/status/${registrationId}`)
    return response.data
  },

  // Resend activation (existing)
  async resendActivation(registrationId: string): Promise<void> {
    await api.post(`/api/v1/tenants/registration/${registrationId}/resend-activation`)
  },

  // Activate account (existing)
  async activate(code: string, registrationId: string): Promise<void> {
    await api.post('/api/v1/tenants/activate', {
      activation_code: code,
      registration_id: registrationId
    })
  }
}
```

---

## NATS Event Integration

### Events to Leverage

**1. RegistrationRequestEvent** (Existing)
- Published when registration submitted
- Picked up by async worker
- Triggers tenant creation flow

**2. TenantCreatedEvent** (Existing)
- Published when tenant created
- Can trigger:
  - Welcome email
  - Analytics tracking
  - Slack notification
  - CRM integration

**3. RegistrationCompletedEvent** (Existing)
- Published when activation email sent
- Can trigger:
  - Analytics event
  - Admin notification
  - Onboarding workflow

### Event Handler Example

```go
// Registration event handler (existing pattern)
func (h *RegistrationEventHandler) HandleRegistrationRequest(
  ctx context.Context,
  event *RegistrationRequestEvent,
) error {
  return h.registrationService.ProcessRegistration(ctx, event)
}

// Additional handlers can be added:
func (h *AnalyticsEventHandler) HandleRegistrationCompleted(
  ctx context.Context,
  event *RegistrationCompletedEvent,
) error {
  // Track in analytics
  // Send to Mixpanel/Amplitude
  // Update dashboard stats
}
```

---

## Implementation Timeline

### Week 1: Backend Enhancements
**Days 1-2: Email Verification**
- [ ] Create `/api/v1/auth/send-activation` endpoint
- [ ] Create `/api/v1/auth/verify-activation` endpoint
- [ ] Test activation code generation and email sending

**Days 3-4: Frontend API Integration**
- [ ] Update `/api/v1/tenants/self-register` to require verified token
- [ ] Test NATS event flow end-to-end
- [ ] Verify email templates in both languages

**Day 5: Testing**
- [ ] Integration testing
- [ ] Email delivery testing
- [ ] Status polling testing

### Week 2: Frontend Implementation
**Days 6-7: Email Verification Flow**
- [ ] EmailVerificationView.vue
- [ ] Code entry UI
- [ ] Resend functionality

**Days 8-9: Registration Form**
- [ ] RegistrationFormView.vue (all fields)
- [ ] PlanSelector.vue (no pricing)
- [ ] Form validation

**Day 10: Status & Activation**
- [ ] ProcessingStatusView.vue
- [ ] Status polling logic
- [ ] ActivateAccountView.vue
- [ ] Welcome screen

---

## Success Metrics

### Conversion Funnel
- Email entry: 100%
- Email verification: >85%
- Form submission: >90%
- Activation completion: >80%
- **Overall: >60%**

### Technical Performance
- Registration processing: <10 seconds
- Email delivery: >98% success
- NATS event processing: <2 seconds
- Status polling efficiency: <5 API calls average

### User Experience
- Time to verification: <3 minutes
- Time to completion: <10 minutes
- Support tickets: <5% of registrations
- User satisfaction: >8 NPS

---

## Summary

### What's Already Built ✅
- SelfRegistrationService with async processing
- NATS event-driven architecture
- Activation code system (base64, 24h expiry)
- i18n email templates
- Status polling endpoint
- Resend activation functionality

### What Needs to Be Added 🆕
- Email verification endpoints (send + verify code)
- Verified token requirement for registration
- Frontend components for new flow
- Plan selector without pricing
- Status polling UI

### Timeline: **2 Weeks**
- Week 1: Backend (email verification + testing)
- Week 2: Frontend (5 views + integration)

This proposal fully aligns with the existing backend implementation while simplifying the user experience with email-first verification and comprehensive single-form registration.
