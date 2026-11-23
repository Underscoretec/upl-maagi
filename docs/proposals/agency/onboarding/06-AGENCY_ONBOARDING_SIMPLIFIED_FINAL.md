# Simplified Agency Onboarding - Email-First Activation

## Overview
The simplest, most logical flow: **Verify email ownership FIRST, then collect information**. This leverages the existing activation system and reduces abandonment by requiring minimal initial commitment.

## Core Principle
**Prove you own the email → Then build your profile**

---

## User Journey Flow

### Step 1: Email Entry (Minimal Commitment)
**URL**: `http://localhost:5173/signup` → Select "Start Your Agency" → `http://localhost:5173/signup/agency`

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
│  │   Send Activation Code →         │   │
│  └─────────────────────────────────┘   │
│                                         │
│  Already have an account? Sign in      │
└─────────────────────────────────────────┘
```

**Backend Action**:
- Validate email format
- Check if email already exists
- Generate activation code (e.g., "PHG7-3GHG")
- Send activation email (existing i18n system)
- Create temporary session

---

### Step 2: Activation Code Entry
**URL**: `http://localhost:5173/signup/agency/verify`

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
│  │ PHG7-3GHG                        │   │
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
│                                         │
│  Wrong email? Change email             │
└─────────────────────────────────────────┘
```

**Backend Action** (Existing):
- Verify activation code
- Mark email as verified
- Create verified session token
- Proceed to profile setup

**Email Template** (Existing - Already has i18n):
```
Subject: Welcome to MAAGI - Activate Your Account

Your Activation Code: PHG7-3GHG

[Activate Your Account Button]

This code expires in 24 hours.
```

---

### Step 3: Complete Profile (After Email Verified)
**URL**: `http://localhost:5173/signup/agency/profile`

```
┌─────────────────────────────────────────┐
│  ✅ Email Verified: you@company.com     │
│                                         │
│     Complete Your Agency Profile        │
│                                         │
│  Your Information                       │
│  ┌─────────────┐  ┌─────────────────┐  │
│  │ First Name  │  │ Last Name       │  │
│  │             │  │                 │  │
│  └─────────────┘  └─────────────────┘  │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Company Name                     │   │
│  │                                  │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Phone Number (optional)          │   │
│  │                                  │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │        Continue →                │   │
│  └─────────────────────────────────┘   │
└─────────────────────────────────────────┘
```

---

### Step 4: Plan Selection
**URL**: `http://localhost:5173/signup/agency/plan`

```
┌─────────────────────────────────────────┐
│  ← Back                                 │
│                                         │
│     Choose Your Plan                    │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ ○ Starter - $49/month            │   │
│  │   • Up to 50 properties          │   │
│  │   • 5 team members               │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ ● Professional - $149/month      │   │
│  │   • Up to 500 properties         │   │
│  │   • Unlimited team members       │   │
│  │   • Advanced features            │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ ○ Enterprise - Custom            │   │
│  │   • Unlimited everything         │   │
│  │   [Contact Sales]                │   │
│  └─────────────────────────────────┘   │
│                                         │
│  Billing: ○ Monthly  ● Yearly (Save 20%) │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │        Continue →                │   │
│  └─────────────────────────────────┘   │
└─────────────────────────────────────────┘
```

---

### Step 5: Set Password
**URL**: `http://localhost:5173/signup/agency/security`

```
┌─────────────────────────────────────────┐
│  ← Back                                 │
│                                         │
│     Secure Your Account                 │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Create Password                  │   │
│  │ ••••••••••••                    │   │
│  └─────────────────────────────────┘   │
│  Strong ████████░░                     │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Confirm Password                 │   │
│  │ ••••••••••••                    │   │
│  └─────────────────────────────────┘   │
│                                         │
│  Preferences                            │
│  Language: [English ▼]                  │
│  Currency: [USD ▼]                      │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │   Complete Setup →               │   │
│  └─────────────────────────────────┘   │
│                                         │
│  💡 Tip: Use a passkey instead for     │
│     faster, more secure sign-in        │
│     [Set up passkey]                   │
└─────────────────────────────────────────┘
```

**Backend Action**:
```
POST /api/v1/tenants/express
{
  "admin_email": "you@company.com",  // Already verified
  "admin_first_name": "John",
  "admin_last_name": "Smith",
  "organization_name": "Acme Property",
  "admin_phone": "+15551234567",
  "plan_type": "professional",
  "billing_cycle": "yearly",
  "password": "hashed_value",
  "preferred_language": "en",
  "default_currency": "USD"
}
```

Response: Create tenant, user, and activate immediately (email already verified)

---

### Step 6: Welcome & Onboarding
**URL**: `http://localhost:5173/dashboard` (with welcome tour)

```
┌─────────────────────────────────────────┐
│                                         │
│     🎉 Welcome to MAAGI, John!          │
│                                         │
│  Your agency "Acme Property" is ready! │
│                                         │
│  Let's get you started:                │
│                                         │
│  1. ┌─────────────────────────────┐   │
│     │ 👥 Invite Your Team          │   │
│     │ [Invite Members]  [Skip]     │   │
│     └─────────────────────────────┘   │
│                                         │
│  2. ┌─────────────────────────────┐   │
│     │ 🏠 Add Your First Property   │   │
│     │ [Add Property]    [Skip]     │   │
│     └─────────────────────────────┘   │
│                                         │
│  3. ┌─────────────────────────────┐   │
│     │ 📊 Watch Quick Tour (3 min)  │   │
│     │ [▶ Watch]        [Skip]      │   │
│     └─────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │   Go to Dashboard                │   │
│  └─────────────────────────────────┘   │
└─────────────────────────────────────────┘
```

---

## Why This Flow Works Better

### ✅ Advantages

1. **Psychological Trust**
   - Email verification proves legitimacy upfront
   - Users trust system more after verification
   - Less worry about spam/fake signups

2. **Lower Abandonment**
   - Minimal initial commitment (just email)
   - Users invested after verification
   - More likely to complete full profile

3. **Better Security**
   - Email verified before ANY data collected
   - No fake accounts with unverified emails
   - Password set only after email confirmed

4. **Simpler Logic**
   - No need to store unverified user data
   - No cleanup of abandoned partial signups
   - Clear state: verified = can proceed

5. **Matches User Expectation**
   - Standard pattern users understand
   - "Verify email first" is familiar
   - Reduces confusion

### 📊 Conversion Funnel
```
Email Entry          →  95%  →  Email Sent
Activation Code      →  85%  →  Email Verified
Profile Info         →  90%  →  Info Completed
Plan Selection       →  95%  →  Plan Selected
Password Setup       →  98%  →  Account Created
Overall:             95% × 85% × 90% × 95% × 98% = 64% completion
```

---

## Technical Implementation

### Frontend Flow (Simple State Machine)
```typescript
// signup/agency/index.vue
const steps = [
  { name: 'email', path: '/signup/agency', component: EmailEntry },
  { name: 'verify', path: '/signup/agency/verify', component: VerifyCode },
  { name: 'profile', path: '/signup/agency/profile', component: ProfileInfo },
  { name: 'plan', path: '/signup/agency/plan', component: PlanSelection },
  { name: 'security', path: '/signup/agency/security', component: SetPassword }
]

const currentStep = ref(0)
const sessionToken = ref(null) // From email verification

// Each step validates and proceeds
function nextStep() {
  if (currentStep.value < steps.length - 1) {
    currentStep.value++
  }
}
```

### Backend APIs (Simplified)

#### 1. Send Activation Code
```
POST /api/v1/auth/send-activation
Request:
{
  "email": "you@company.com",
  "user_type": "agency"
}

Response:
{
  "success": true,
  "message": "Activation code sent",
  "session_id": "temp_session_xyz"
}
```

#### 2. Verify Code (Existing)
```
POST /api/v1/auth/verify-activation
Request:
{
  "session_id": "temp_session_xyz",
  "code": "PHG7-3GHG"
}

Response:
{
  "success": true,
  "verified_token": "verified_token_abc",
  "email": "you@company.com"
}
```

#### 3. Complete Signup (Existing - Enhanced)
```
POST /api/v1/tenants/express
Headers:
  Authorization: Bearer verified_token_abc

Request:
{
  "admin_first_name": "John",
  "admin_last_name": "Smith",
  "organization_name": "Acme Property",
  "admin_phone": "+15551234567",
  "plan_type": "professional",
  "billing_cycle": "yearly",
  "password": "hashed_value",
  "preferred_language": "en",
  "default_currency": "USD"
}

Response:
{
  "success": true,
  "user": { ... },
  "tenant": { ... },
  "access_token": "jwt_token",
  "refresh_token": "refresh_token"
}
```

### Database (Minimal Changes)

```sql
-- Add to existing tenants table
ALTER TABLE tenant.tenants
ADD COLUMN subscription_plan_id UUID REFERENCES billing.plans(id),
ADD COLUMN billing_cycle VARCHAR(20) DEFAULT 'monthly';

-- Create plans table
CREATE TABLE billing.plans (
  id UUID PRIMARY KEY,
  name VARCHAR(100),
  slug VARCHAR(50) UNIQUE,
  base_price DECIMAL(10,2),
  max_properties INTEGER,
  max_users INTEGER,
  features JSONB
);

-- Seed plans
INSERT INTO billing.plans (name, slug, base_price, max_properties, max_users) VALUES
  ('Starter', 'starter', 49.00, 50, 5),
  ('Professional', 'professional', 149.00, 500, NULL),
  ('Enterprise', 'enterprise', 0.00, NULL, NULL);
```

---

## Implementation Timeline

### Week 1: Backend
**Days 1-2: Email System**
- [ ] Debug existing activation email delivery
- [ ] Test i18n activation emails
- [ ] Verify code generation and validation

**Days 3-4: Plan Selection**
- [ ] Create billing.plans table
- [ ] Seed plan data
- [ ] Add plan fields to `/api/v1/tenants/express`
- [ ] Update API validation

**Day 5: Testing**
- [ ] Test complete flow end-to-end
- [ ] Verify email delivery
- [ ] Test plan selection
- [ ] Integration testing

### Week 2: Frontend
**Days 6-7: Core Flow**
- [ ] Email entry screen (reuse existing)
- [ ] Activation code verification screen
- [ ] Update routing

**Days 8-9: Profile & Plan**
- [ ] Profile completion screen
- [ ] Plan selection screen
- [ ] Password setup screen

**Day 10: Polish**
- [ ] Welcome/onboarding screen
- [ ] Error handling
- [ ] Loading states
- [ ] UX refinement

---

## Success Metrics

### Primary Metrics
- Email verification rate: >85%
- Profile completion rate: >90%
- Plan selection rate: >95%
- Overall signup completion: >60%

### Time Metrics
- Email to verification: <5 minutes (median)
- Verification to completion: <10 minutes
- Total signup time: <15 minutes

### Quality Metrics
- Email delivery success: >98%
- Activation code accuracy: 100%
- Zero unverified accounts
- Support tickets: <5% of signups

---

## Comparison: Complex vs Simple

| Aspect | Previous Complex Flow | This Simple Flow |
|--------|----------------------|-----------------|
| **Steps** | 4 screens (collect first) | 5 screens (verify first) |
| **Email Verification** | After data collection | FIRST (blocking) |
| **User Trust** | Lower (data before verify) | Higher (verify proves real) |
| **Abandonment Risk** | Higher (more upfront ask) | Lower (minimal start) |
| **Security** | Unverified data stored | Only verified users exist |
| **Implementation** | Complex state management | Simple linear flow |
| **Cleanup Needed** | Yes (abandoned partial data) | No (verified users only) |
| **User Understanding** | Requires explanation | Familiar pattern |

---

## Migration from Old Flow

### Old URLs (Keep for backwards compatibility)
```
/signup → Landing
/signup/agency → Old multi-step (redirect to new)
/signup/owner → Old flow (update later)
/signup/renter → Old flow (update later)
```

### New URLs
```
/signup → Landing
/signup/agency → Email entry
/signup/agency/verify → Code verification
/signup/agency/profile → Profile info
/signup/agency/plan → Plan selection
/signup/agency/security → Password setup
```

---

## Future Enhancements (Post-Launch)

### Phase 2: Passkey Option
- Offer passkey setup instead of password
- Show during security step
- "Use passkey instead" option

### Phase 3: Smart Features
- Auto-populate company from email domain
- Pre-select plan based on company size
- Industry-specific onboarding

### Phase 4: Social Auth
- "Continue with Google" option
- Still require email verification
- Faster for Gmail users

---

## Recommendation

### ✅ This Simplified Flow Because:

1. **Matches User Mental Model**
   - Everyone expects "verify email first"
   - Familiar from countless other signups
   - No confusion about process

2. **Leverages Existing Infrastructure**
   - Uses existing activation system perfectly
   - Minimal backend changes needed
   - Just add plan selection

3. **Better Security Posture**
   - Email verified before ANY data stored
   - No fake/spam accounts
   - Clean user database

4. **Easier to Implement**
   - Simple linear flow
   - No complex state management
   - 2 weeks to ship

5. **Higher Completion Rate**
   - Low initial commitment
   - Users invested after verification
   - Clear progress indication

### 🚀 Launch Timeline: 2 Weeks

**Week 1**: Fix email + Add plan selection
**Week 2**: Build 5-screen frontend flow
**Result**: Production-ready, simple, effective agency onboarding
