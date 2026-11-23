# Agency Onboarding - Ultimate Simplified Flow

## Overview
**The simplest possible flow**: Email verification proves authenticity, then collect ONLY what's needed to create the tenant. Everything else happens after login.

## Core Insight
Once email is verified, the user is legitimate. Create their account immediately and let them complete their profile inside the app.

---

## Streamlined Flow (3 Steps Total)

### Step 1: Email Verification
**URL**: `/signup/agency`

```
┌─────────────────────────────────────────┐
│  ← Back                                 │
│                                         │
│     Create Your Agency Account          │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Work Email Address               │   │
│  │ you@company.com                 │   │
│  └─────────────────────────────────┘   │
│                                         │
│  We'll send you a verification code    │
│                                         │
│  ☐ I agree to Terms & Privacy Policy   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │   Send Verification Code         │   │
│  └─────────────────────────────────┘   │
└─────────────────────────────────────────┘
```

**Then immediately show code entry:**

```
┌─────────────────────────────────────────┐
│                                         │
│     Enter Your Verification Code        │
│                                         │
│  Sent to: you@company.com              │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │                                  │   │
│  └─────────────────────────────────┘   │
│                                         │
│  [Resend Code]                         │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │         Verify                   │   │
│  └─────────────────────────────────┘   │
└─────────────────────────────────────────┘
```

---

### Step 2: Minimal Info (Only What's Required to Create Tenant)
**URL**: `/signup/agency/setup`

After email verified, collect ONLY the bare minimum:

```
┌─────────────────────────────────────────┐
│  ✅ Email Verified                      │
│                                         │
│     Set Up Your Agency                  │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Your First Name                  │   │
│  │                                  │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Your Last Name                   │   │
│  │                                  │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Company Name                     │   │
│  │                                  │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Create Password                  │   │
│  │ ••••••••••••                    │   │
│  └─────────────────────────────────┘   │
│  Strong ████████░░                     │
│                                         │
│  Choose Your Plan                       │
│  ○ Starter  ● Professional  ○ Enterprise│
│                                         │
│  ┌─────────────────────────────────┐   │
│  │    Create My Agency →            │   │
│  └─────────────────────────────────┘   │
└─────────────────────────────────────────┘
```

**That's it! Only 5 fields:**
1. First Name
2. Last Name
3. Company Name
4. Password
5. Plan Selection

---

### Step 3: Immediate Login & Progressive Onboarding
**URL**: `/dashboard`

Account created → Auto-login → Show onboarding wizard INSIDE the app:

```
┌─────────────────────────────────────────┐
│  🎉 Welcome to MAAGI, John!             │
│                                         │
│  Your agency is ready! Let's complete   │
│  your setup:                           │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ 📍 Location & Preferences        │   │
│  │                                  │   │
│  │ Country: [Select ▼]             │   │
│  │ Timezone: [Auto-detected ▼]     │   │
│  │ Language: [English ▼]           │   │
│  │                                  │   │
│  │ [Save & Continue]  [Skip]        │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ 👥 Invite Your Team              │   │
│  │ [Add Members]  [Skip]            │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ 🏠 Add Your First Property       │   │
│  │ [Add Property]  [Skip]           │   │
│  └─────────────────────────────────┘   │
│                                         │
│  [Complete These Later - Go to Dashboard]│
└─────────────────────────────────────────┘
```

**Everything else (phone, location, business size, etc.) collected inside the app as progressive onboarding.**

---

## Why This Works Better

### ✅ Removed Double Activation
**Before**: Email verify → Create account → Send activation email → Click link → Login
**Now**: Email verify → Create account → **Auto-login immediately**

**Why it works:**
- Email verification already proved legitimacy
- No need for second activation
- User gets instant access
- Better conversion (no second email dependency)

### ✅ Minimal Signup Form
**Before**: 20+ fields in registration
**Now**: Only 5 fields needed to create tenant
- First Name, Last Name (for user record)
- Company Name (for tenant)
- Password (for auth)
- Plan (for billing)

**Everything else:**
- Phone → Collected in profile settings
- Location → Collected in onboarding wizard
- Business size → Collected later (optional)
- Preferences → Set in settings

### ✅ Progressive Onboarding
Instead of blocking signup with tons of fields, show optional setup wizard after login:
1. User immediately sees their dashboard
2. Friendly wizard guides them through setup
3. Each step is skippable
4. Can return anytime to complete

---

## Backend Changes Required

### Simplified Registration Request

```go
// MinimalRegistrationRequest - only what's needed to create tenant + user
type MinimalRegistrationRequest struct {
    // Required for tenant creation
    OrganizationName string `json:"organization_name" validate:"required"`
    PlanType         string `json:"plan_type" validate:"required,oneof=starter professional enterprise"`

    // Required for user creation
    AdminFirstName   string `json:"admin_first_name" validate:"required"`
    AdminLastName    string `json:"admin_last_name" validate:"required"`
    AdminEmail       string `json:"admin_email" validate:"required,email"` // Already verified
    AdminPassword    string `json:"admin_password" validate:"required,min=8"`

    // Defaults
    TemplateType     string `json:"template_type" default:"real-estate"`
    BillingPeriod    string `json:"billing_period" default:"monthly"`
    PreferredLanguage string `json:"preferred_language" default:"en"`

    // Auto-generated
    OrganizationSlug string `json:"-"` // Generated from OrganizationName
    Timezone         string `json:"-"` // Detected from IP or default
}
```

### Immediate Account Creation (No Second Activation)

```go
func (s *SelfRegistrationService) CreateAccountImmediately(
    ctx context.Context,
    req *MinimalRegistrationRequest,
) (*LoginResponse, error) {

    // 1. Create tenant
    tenant, err := s.tenantService.CreateTenantExpress(ctx, ExpressTenantRequest{
        OrganizationName: req.OrganizationName,
        AdminEmail:       req.AdminEmail,
        AdminFirstName:   req.AdminFirstName,
        AdminLastName:    req.AdminLastName,
        PlanType:         req.PlanType,
        Template:         req.TemplateType,
        Language:         req.PreferredLanguage,
        // ... minimal fields
    })

    // 2. Create admin user (ACTIVE immediately, email already verified)
    user, err := s.userService.CreateUser(ctx, CreateUserRequest{
        Email:        req.AdminEmail,
        FirstName:    req.AdminFirstName,
        LastName:     req.AdminLastName,
        PasswordHash: hashPassword(req.AdminPassword),
        TenantID:     tenant.ID,
        Status:       "active", // ← ACTIVE immediately!
        EmailVerified: true,    // ← Already verified!
    })

    // 3. Generate JWT tokens
    accessToken, refreshToken := s.authService.GenerateTokens(user)

    // 4. Publish TenantCreatedEvent via NATS
    s.eventBus.Publish(ctx, &TenantCreatedEvent{
        TenantID: tenant.ID,
        // ... event data
    })

    // 5. Return login response (auto-login)
    return &LoginResponse{
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
        User:         user,
        Tenant:       tenant,
    }, nil
}
```

**Key Changes:**
- ✅ No activation code generation
- ✅ No activation email
- ✅ User status = "active" immediately
- ✅ EmailVerified = true (already verified)
- ✅ Return JWT tokens for auto-login

---

## API Flow

### Step 1: Send Verification Code
```
POST /api/v1/auth/send-verification
{
  "email": "you@company.com"
}

Response:
{
  "session_id": "temp_xyz",
  "code_sent": true
}
```

### Step 2: Verify Code
```
POST /api/v1/auth/verify-code
{
  "session_id": "temp_xyz",
  "code": "ABC123"
}

Response:
{
  "verified": true,
  "verified_token": "verified_abc",
  "email": "you@company.com"
}
```

### Step 3: Create Account & Auto-Login
```
POST /api/v1/auth/signup/complete
Headers:
  Authorization: Bearer verified_abc

{
  "first_name": "John",
  "last_name": "Smith",
  "company_name": "Acme Property",
  "password": "SecurePass123!",
  "plan_type": "professional"
}

Response:
{
  "success": true,
  "access_token": "jwt_access_token",
  "refresh_token": "jwt_refresh_token",
  "user": {
    "id": "user_uuid",
    "email": "you@company.com",
    "first_name": "John",
    "last_name": "Smith",
    "status": "active"
  },
  "tenant": {
    "id": "tenant_uuid",
    "name": "Acme Property",
    "slug": "acme-property",
    "plan": "professional"
  },
  "onboarding_complete": false
}
```

**Frontend immediately stores tokens and redirects to dashboard.**

---

## Progressive Onboarding Inside App

### Onboarding Wizard (In-App)

**Triggered on first login, shown as modal or dedicated page:**

```typescript
// onboardingSteps.ts
export const onboardingSteps = [
  {
    id: 'location',
    title: 'Set Your Location',
    required: false,
    fields: ['country', 'timezone', 'preferred_language']
  },
  {
    id: 'contact',
    title: 'Contact Information',
    required: false,
    fields: ['phone', 'address']
  },
  {
    id: 'business_info',
    title: 'Business Details',
    required: false,
    fields: ['employee_count', 'property_count', 'business_type']
  },
  {
    id: 'team',
    title: 'Invite Your Team',
    required: false,
    action: 'invite_members'
  },
  {
    id: 'properties',
    title: 'Add Your First Property',
    required: false,
    action: 'add_property'
  }
]
```

**Each step:**
- Can be skipped
- Saved via API: `PATCH /api/v1/users/me/profile`
- Can be resumed from settings
- Progress tracked: `GET /api/v1/users/me/onboarding-status`

### Onboarding Completion Tracking

```go
type OnboardingStatus struct {
    LocationComplete    bool `json:"location_complete"`
    ContactComplete     bool `json:"contact_complete"`
    BusinessInfoComplete bool `json:"business_info_complete"`
    TeamInvited         bool `json:"team_invited"`
    PropertyAdded       bool `json:"property_added"`
    OverallProgress     int  `json:"overall_progress"` // 0-100%
}
```

**Dashboard shows progress:**
```
┌─────────────────────────────────────────┐
│  Complete Your Setup: 40% ████░░░░░░    │
│                                         │
│  ⏭ Skip for now  |  ▶ Continue Setup   │
└─────────────────────────────────────────┘
```

---

## Updated Flow Diagram

```
Email Entry
    ↓
Send Verification Code → Email Sent
    ↓
Enter Code
    ↓
Verify Code → Email Verified ✅
    ↓
Minimal Form (5 fields)
    ↓
Create Tenant + User (ACTIVE)
    ↓
Generate JWT Tokens
    ↓
Auto-Login → Dashboard
    ↓
Show Onboarding Wizard (Optional)
    ↓
User Completes Setup at Their Pace
```

**No double activation. No waiting for second email. Immediate access.**

---

## Implementation Changes

### What to Remove
- ❌ Second activation email
- ❌ Activation code for account (only for email)
- ❌ Registration status polling
- ❌ "Activation sent" screen
- ❌ Long registration form
- ❌ All optional fields from signup

### What to Add
- ✅ Immediate account activation after email verify
- ✅ Auto-login with JWT tokens
- ✅ Minimal signup form (5 fields)
- ✅ In-app onboarding wizard
- ✅ Profile completion endpoints
- ✅ Onboarding progress tracking

### Timeline: Still 2 Weeks

**Week 1: Backend**
- Email verification endpoints
- Minimal registration endpoint
- Immediate activation logic
- Profile update endpoints
- Onboarding status API

**Week 2: Frontend**
- Email verification view
- Minimal signup form (5 fields)
- Auto-login handling
- Onboarding wizard component
- Progressive profile completion

---

## Comparison: Before vs After

### Registration Flow

| Before (Complex) | After (Simple) |
|-----------------|----------------|
| 1. Email entry | 1. Email entry |
| 2. Verify code | 2. Verify code |
| 3. Long form (20+ fields) | 3. **Minimal form (5 fields)** |
| 4. Processing status | 4. **Immediate creation** |
| 5. Activation email sent | ~~Removed~~ |
| 6. Check email again | ~~Removed~~ |
| 7. Click activation link | ~~Removed~~ |
| 8. Login manually | **Auto-login** |
| 9. See dashboard | 9. Dashboard with onboarding |

**Result: 9 steps → 4 steps (55% reduction)**

### Time to Access

| Before | After |
|--------|-------|
| Email verify: 2 min | Email verify: 2 min |
| Fill long form: 5 min | Fill short form: 1 min |
| Wait for email: 1 min | **Skip** |
| Find/click link: 1 min | **Skip** |
| Manual login: 1 min | **Auto-login** |
| **Total: 10 minutes** | **Total: 3 minutes** |

**Result: 70% faster to access**

---

## Success Metrics

### Conversion Funnel
- Email verification: >85%
- Minimal form completion: >95% (only 5 fields!)
- Account creation: 100% (immediate)
- Dashboard access: 100% (auto-login)
- **Overall: >80%** (vs 60% before)

### Time Metrics
- Time to verification: <2 minutes
- Time to account creation: <3 minutes total
- Time to first property: <10 minutes (with onboarding)

### User Experience
- Steps to access: 4 (vs 9 before)
- Email dependencies: 1 (vs 2 before)
- Required fields: 5 (vs 20+ before)
- User satisfaction: Expected >9 NPS

---

## Recommendation

### ✅ Implement This Simplified Flow

**Why:**
1. **No double activation** - Email verify proves legitimacy
2. **Minimal friction** - Only 5 fields needed
3. **Immediate access** - Auto-login after creation
4. **Progressive onboarding** - Complete profile inside app
5. **Better conversion** - 80% vs 60% expected
6. **Faster time-to-value** - 3 min vs 10 min
7. **Same 2-week timeline** - Actually easier to build!

**This is the optimal balance of:**
- Security (email verified)
- Simplicity (minimal fields)
- Speed (immediate access)
- Completeness (progressive onboarding)

Let's build this! 🚀
