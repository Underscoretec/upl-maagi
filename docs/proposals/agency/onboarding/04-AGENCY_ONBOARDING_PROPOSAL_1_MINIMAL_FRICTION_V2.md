# Proposal 1: Minimal Friction Email-First Registration (Revised)

## Overview
A streamlined, email-first approach leveraging MAAGI's existing activation infrastructure. This proposal minimizes initial friction while maintaining security through the proven asynchronous email verification system already in place.

## Key Principles
- **Minimal initial commitment**: Email + basic info to start
- **Leverage existing activation system**: Reuse `/api/v1/tenants/express` endpoint
- **Non-blocking verification**: User completes profile while activation email is sent
- **Plan selection integrated**: Required for agency billing setup
- **Existing URL structure**: `/signup/agency`, `/signup/owner`, `/signup/renter`

---

## User Journey Flow

### Phase 1: Initial Signup Landing
**URL**: `http://localhost:5173/signup`

#### Screen 1: User Type Selection (Existing)
```
┌─────────────────────────────────────────┐
│           Join the MAAGI Community       │
│   Choose your path to streamline your   │
│      real estate management experience  │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ 🏢 Start Your Agency            │   │
│  │ Create and manage your real     │   │
│  │ estate agency                   │   │
│  │ [Create Agency Account]         │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ 🏠 Property Owner                │   │
│  │ Join an agency to manage        │   │
│  │ your properties                 │   │
│  │ [Create Owner Account]          │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ 👤 Renter Portal                 │   │
│  │ Access your rental information  │   │
│  │ and services                    │   │
│  │ [Create Renter Account]         │   │
│  └─────────────────────────────────┘   │
│                                         │
│  Already have an account? Sign in      │
└─────────────────────────────────────────┘
```

---

### Phase 2: Agency Registration Flow
**URL**: `http://localhost:5173/signup/agency`

#### Screen 2: Basic Information
```
┌─────────────────────────────────────────┐
│  ← Back to selection                    │
│                                         │
│     Create Your Agency Account          │
│                                         │
│  Step 1 of 4: Basic Information        │
│  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━  │
│                                         │
│  Your Information                       │
│  ┌─────────────┐  ┌─────────────────┐  │
│  │ First Name  │  │ Last Name       │  │
│  │             │  │                 │  │
│  └─────────────┘  └─────────────────┘  │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Work Email Address               │   │
│  │ you@company.com                 │   │
│  └─────────────────────────────────┘   │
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
│  ☐ I agree to Terms & Privacy Policy   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │       Continue →                 │   │
│  └─────────────────────────────────┘   │
└─────────────────────────────────────────┘
```

**Backend Action**:
- Validate email format and domain
- Check if email already exists
- Store draft data in session
- No email sent yet

---

#### Screen 3: Plan Selection (NEW - Required for Billing)
```
┌─────────────────────────────────────────┐
│  ← Back                                 │
│                                         │
│     Create Your Agency Account          │
│                                         │
│  Step 2 of 4: Choose Your Plan         │
│  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━  │
│                                         │
│  Select the plan that fits your needs  │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ ○ Starter                        │   │
│  │   $49/month                      │   │
│  │                                  │   │
│  │   ✓ Up to 50 properties          │   │
│  │   ✓ 5 team members               │   │
│  │   ✓ Basic reporting              │   │
│  │   ✓ Email support                │   │
│  │   ✓ Mobile app access            │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ ● Professional (Popular)         │   │
│  │   $149/month                     │   │
│  │                                  │   │
│  │   ✓ Up to 500 properties         │   │
│  │   ✓ Unlimited team members       │   │
│  │   ✓ Advanced analytics           │   │
│  │   ✓ Priority support             │   │
│  │   ✓ API access                   │   │
│  │   ✓ Custom branding              │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ ○ Enterprise                     │   │
│  │   Custom pricing                 │   │
│  │                                  │   │
│  │   ✓ Unlimited properties         │   │
│  │   ✓ Unlimited users              │   │
│  │   ✓ Dedicated support            │   │
│  │   ✓ White-label options          │   │
│  │   ✓ Custom integrations          │   │
│  │   [Contact Sales]                │   │
│  └─────────────────────────────────┘   │
│                                         │
│  Billing: Monthly ○ / Yearly ● (Save 20%) │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │       Continue →                 │   │
│  └─────────────────────────────────┘   │
└─────────────────────────────────────────┘
```

**Backend Action**:
- Store selected plan in session
- Calculate pricing based on billing cycle
- Prepare subscription data for tenant creation

---

#### Screen 4: Security Setup
```
┌─────────────────────────────────────────┐
│  ← Back                                 │
│                                         │
│     Create Your Agency Account          │
│                                         │
│  Step 3 of 4: Security Setup           │
│  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━  │
│                                         │
│  Choose how you'll sign in:            │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ ● Passkey (Recommended)          │   │
│  │   🔐 Secure & passwordless       │   │
│  │                                  │   │
│  │   ✓ Face ID / Touch ID / Security Key │
│  │   ✓ Faster sign-in               │   │
│  │   ✓ Phishing-resistant           │   │
│  │   ✓ No passwords to remember     │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ ○ Password (Traditional)         │   │
│  │   🔑 Classic authentication      │   │
│  └─────────────────────────────────┘   │
│                                         │
│  [Learn about passkeys]                │
│                                         │
│  Preferences                            │
│  Language: [English ▼] Currency: [USD ▼] │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │       Continue →                 │   │
│  └─────────────────────────────────┘   │
└─────────────────────────────────────────┘
```

---

#### Screen 4A: Passkey Setup (if selected)
```
┌─────────────────────────────────────────┐
│  ← Back                                 │
│                                         │
│        Set Up Your Passkey              │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │  🔐                              │   │
│  │                                  │   │
│  │  Use your device's built-in     │   │
│  │  security to sign in to MAAGI   │   │
│  │                                  │   │
│  │  No passwords needed!            │   │
│  └─────────────────────────────────┘   │
│                                         │
│  How it works:                         │
│  1. Click "Create Passkey" below       │
│  2. Authenticate with Face ID, Touch ID,│
│     Windows Hello, or security key     │
│  3. Your passkey is saved to your      │
│     device securely                    │
│                                         │
│  Your passkey information:             │
│  • Device: MacBook Pro                 │
│  • Browser: Chrome 118                 │
│  • Security: Hardware-backed           │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │      Create Passkey              │   │
│  └─────────────────────────────────┘   │
│                                         │
│  Use password instead                  │
└─────────────────────────────────────────┘
```

**Backend Action** (WebAuthn):
- Generate challenge
- Create credential
- Store public key
- Associate with pending account

---

#### Screen 4B: Password Setup (if selected)
```
┌─────────────────────────────────────────┐
│  ← Back                                 │
│                                         │
│     Create Your Agency Account          │
│                                         │
│  Step 3 of 4: Security Setup           │
│  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━  │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Create Password                  │   │
│  │ ••••••••••••                    │   │
│  └─────────────────────────────────┘   │
│                                         │
│  Password strength: ████████░░ Strong  │
│                                         │
│  Requirements:                          │
│  ✓ At least 8 characters               │
│  ✓ Uppercase & lowercase               │
│  ✓ At least one number                 │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Confirm Password                 │   │
│  │ ••••••••••••                    │   │
│  └─────────────────────────────────┘   │
│                                         │
│  Preferences                            │
│  Language: [English ▼] Currency: [USD ▼] │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │       Continue →                 │   │
│  └─────────────────────────────────┘   │
│                                         │
│  Use passkey instead (recommended)     │
└─────────────────────────────────────────┘
```

---

#### Screen 5: Review & Create
```
┌─────────────────────────────────────────┐
│  ← Back                                 │
│                                         │
│     Create Your Agency Account          │
│                                         │
│  Step 4 of 4: Review & Create          │
│  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━  │
│                                         │
│  Please review your information        │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Account Details                  │   │
│  │                                  │   │
│  │ Name: John Smith                 │   │
│  │ Email: john@acmeprop.com         │   │
│  │ Company: Acme Property Mgmt      │   │
│  │ Phone: +1 (555) 123-4567         │   │
│  │                                  │   │
│  │ [Edit]                           │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Subscription Plan                │   │
│  │                                  │   │
│  │ Professional Plan                │   │
│  │ $149/month (Yearly billing)      │   │
│  │ Save $358/year                   │   │
│  │                                  │   │
│  │ [Change Plan]                    │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Security                         │   │
│  │                                  │   │
│  │ ✓ Passkey configured             │   │
│  │ Device: MacBook Pro (Chrome)     │   │
│  │                                  │   │
│  │ [Change]                         │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │    Create Agency Account         │   │
│  └─────────────────────────────────┘   │
└─────────────────────────────────────────┘
```

**Backend Action** (Uses existing infrastructure):
```
POST /api/v1/tenants/express
{
  "admin_email": "john@acmeprop.com",
  "admin_first_name": "John",
  "admin_last_name": "Smith",
  "organization_name": "Acme Property Mgmt",
  "admin_phone": "+15551234567",
  "plan_type": "professional",
  "billing_cycle": "yearly",
  "auth_method": "passkey",
  "passkey_credential_id": "...",
  "passkey_public_key": "...",
  "preferred_language": "en",
  "default_currency": "USD"
}
```

**Backend Processing** (Existing):
1. Create tenant record
2. Create admin user (status: `pending_activation`)
3. Generate alphanumeric activation code (e.g., "PHG7-3GHG")
4. Send activation email asynchronously (with i18n support)
5. Create subscription record
6. Return success response

---

### Phase 3: Email Verification (Asynchronous)

#### Screen 6: Activation Sent
```
┌─────────────────────────────────────────┐
│                                         │
│    ✅ Account Created Successfully!     │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │  📧 Activation Email Sent        │   │
│  │                                  │   │
│  │  We've sent an activation link   │   │
│  │  to: john@acmeprop.com          │   │
│  │                                  │   │
│  │  Check your inbox and click      │   │
│  │  "Activate Your Account"         │   │
│  └─────────────────────────────────┘   │
│                                         │
│  What happens next:                    │
│                                         │
│  1. ✉️ Check your email inbox          │
│     (Check spam folder if needed)      │
│                                         │
│  2. 🔗 Click the activation link       │
│     Your account will be activated     │
│                                         │
│  3. 🚀 Start using MAAGI               │
│     Begin managing your properties     │
│                                         │
│  Didn't receive the email?             │
│  ┌─────────────────────────────────┐   │
│  │      Resend Activation Email     │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │     Sign In to Your Account      │   │
│  └─────────────────────────────────┘   │
│                                         │
│  Need help? Contact support@maagi.io   │
└─────────────────────────────────────────┘
```

---

### Email Template (Existing - with i18n support)

**Subject**: Welcome to MAAGI - Activate Your Account

```html
MAAGI
Real Estate Management Platform

Welcome to Post Inc!

Hello Post Inc,

Your account has been created successfully! To get started with your
real estate management platform, please activate your account using
the activation code below.

┌─────────────────────────────────────┐
│                                     │
│      Your Activation Code:          │
│                                     │
│           PHG7-3GHG                 │
│                                     │
└─────────────────────────────────────┘

        [Activate Your Account]

This activation code expires in 24 hours.

If the button doesn't work, copy and paste this link:
https://maagi.io/auth/activate?code=PHG7-3GHG

If you didn't create this account, please ignore this email.

Need help? Contact us at support@maagi.io

Best regards,
The MAAGI Team
```

---

### Activation Flow

#### User clicks activation link or signs in
**URL**: `https://maagi.io/auth/activate?code=PHG7-3GHG`

```
POST /api/v1/auth/activate
{
  "activation_code": "PHG7-3GHG"
}

Response:
{
  "success": true,
  "data": {
    "user": { /* user data */ },
    "tenant": { /* tenant data */ },
    "access_token": "jwt_token",
    "refresh_token": "refresh_token"
  }
}
```

**Redirects to**: Dashboard with welcome tour

---

## Technical Implementation

### Leveraging Existing Infrastructure

#### Existing API: `/api/v1/tenants/express`
Already implements:
- ✅ Tenant creation
- ✅ Admin user creation
- ✅ Activation code generation
- ✅ Asynchronous email sending
- ✅ i18n support for emails
- ✅ Multi-language activation

**Enhancement Needed**:
- Add `plan_type` field
- Add `billing_cycle` field
- Add `auth_method` field
- Add passkey credential storage

#### Existing Activation System
- ✅ Alphanumeric codes (e.g., "PHG7-3GHG")
- ✅ Email template infrastructure
- ✅ Activation endpoint
- ✅ Token expiration (24 hours)

**Fix Required**:
- Debug email delivery issue

### New Features Required

#### 1. Plan Selection
```sql
ALTER TABLE tenant.tenants
ADD COLUMN subscription_plan_id UUID REFERENCES billing.plans(id),
ADD COLUMN billing_cycle VARCHAR(20) DEFAULT 'monthly'; -- 'monthly' or 'yearly'

CREATE TABLE billing.plans (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name VARCHAR(100) NOT NULL,
  slug VARCHAR(50) UNIQUE NOT NULL,
  description TEXT,
  base_price DECIMAL(10,2) NOT NULL,
  max_properties INTEGER,
  max_users INTEGER,
  features JSONB,
  is_active BOOLEAN DEFAULT true,
  created_at TIMESTAMP DEFAULT NOW()
);

-- Seed initial plans
INSERT INTO billing.plans (name, slug, base_price, max_properties, max_users, features)
VALUES
  ('Starter', 'starter', 49.00, 50, 5, '{"reporting": "basic", "support": "email", "api_access": false}'),
  ('Professional', 'professional', 149.00, 500, NULL, '{"reporting": "advanced", "support": "priority", "api_access": true}'),
  ('Enterprise', 'enterprise', 0.00, NULL, NULL, '{"reporting": "custom", "support": "dedicated", "api_access": true}');
```

#### 2. Passkey Support (WebAuthn)
```sql
CREATE TABLE user_management.passkeys (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID REFERENCES user_management.users(id) NOT NULL,

  -- WebAuthn data
  credential_id TEXT UNIQUE NOT NULL,
  public_key TEXT NOT NULL,
  counter BIGINT DEFAULT 0,

  -- Device info
  device_name VARCHAR(255),
  browser VARCHAR(100),
  os VARCHAR(100),

  -- Metadata
  created_at TIMESTAMP DEFAULT NOW(),
  last_used_at TIMESTAMP,
  is_primary BOOLEAN DEFAULT false,

  INDEX idx_user_id (user_id),
  INDEX idx_credential_id (credential_id)
);

CREATE TABLE user_management.user_auth_methods (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID REFERENCES user_management.users(id) NOT NULL,
  auth_method VARCHAR(50) NOT NULL, -- 'passkey', 'password', 'magic_link'
  is_primary BOOLEAN DEFAULT false,
  enabled BOOLEAN DEFAULT true,
  created_at TIMESTAMP DEFAULT NOW(),

  UNIQUE(user_id, auth_method)
);
```

#### 3. Enhanced Express Tenant API
```go
// Update existing endpoint
POST /api/v1/tenants/express
Request:
{
  // Existing fields
  "admin_email": "john@acmeprop.com",
  "admin_first_name": "John",
  "admin_last_name": "Smith",
  "organization_name": "Acme Property",
  "admin_phone": "+15551234567",

  // NEW: Plan selection
  "plan_type": "professional",
  "billing_cycle": "yearly",

  // NEW: Auth method
  "auth_method": "passkey" | "password",

  // If passkey
  "passkey_credential_id": "base64_string",
  "passkey_public_key": "base64_string",
  "passkey_device_info": {
    "name": "MacBook Pro",
    "browser": "Chrome 118",
    "os": "macOS 14"
  },

  // If password
  "password": "hashed_password",

  // Existing fields
  "preferred_language": "en",
  "default_currency": "USD"
}
```

#### 4. WebAuthn Registration Endpoints
```
POST /api/v1/auth/passkey/register/options
Request:
{
  "email": "john@acmeprop.com",
  "user_id": "temp_or_pending_user_id"
}

Response:
{
  "success": true,
  "options": {
    "challenge": "base64_challenge",
    "rp": {
      "name": "MAAGI",
      "id": "maagi.io"
    },
    "user": {
      "id": "base64_user_id",
      "name": "john@acmeprop.com",
      "displayName": "John Smith"
    },
    "pubKeyCredParams": [...],
    "timeout": 60000,
    "attestation": "direct"
  }
}

POST /api/v1/auth/passkey/register/verify
Request:
{
  "credential": { /* WebAuthn credential response */ },
  "user_id": "pending_user_id"
}

Response:
{
  "success": true,
  "credential_id": "saved_credential_id"
}
```

---

## URL Structure

### Updated Routes
```
/signup                          → Main landing (user type selection)
/signup/agency                   → Agency registration flow
/signup/owner                    → Owner registration flow
/signup/renter                   → Renter registration flow
/auth/activate?code=XXX          → Activation via email link
/auth/activate                   → Manual activation code entry
```

### Route Implementation
```typescript
// router/index.ts
{
  path: '/signup',
  name: 'signup-landing',
  component: () => import('@/features/auth/views/SignupLandingView.vue')
},
{
  path: '/signup/agency',
  name: 'agency-signup',
  component: () => import('@/features/auth/views/AgencySignupView.vue')
},
{
  path: '/signup/owner',
  name: 'owner-signup',
  component: () => import('@/features/auth/views/OwnerSignupView.vue')
},
{
  path: '/signup/renter',
  name: 'renter-signup',
  component: () => import('@/features/auth/views/RenterSignupView.vue')
},
{
  path: '/auth/activate',
  name: 'activate-account',
  component: () => import('@/features/auth/views/ActivateAccountView.vue')
}
```

---

## User Experience Advantages

### ✅ Pros
1. **Leverages Existing Infrastructure**: Minimal backend changes needed
2. **Plan Selection Integrated**: Billing setup from day 1
3. **Modern Auth Options**: Passkey support future-proofs authentication
4. **Non-Blocking Activation**: Users complete form while email is sent
5. **Proven Email System**: i18n-ready activation already working
6. **Familiar URL Structure**: Uses existing `/signup/agency` pattern
7. **Progressive Enhancement**: Password as fallback for passkey

### ⚠️ Considerations
1. **Email Delivery Fix Required**: Current activation emails not being sent
2. **Passkey Browser Support**: Not all browsers support WebAuthn yet
3. **Plan Complexity**: Users might need guidance on plan selection
4. **Activation Dependency**: Users can't access system until activated

---

## Success Metrics

### Conversion Funnel
- Landing → Agency selection: >80%
- Agency selection → Basic info completion: >75%
- Basic info → Plan selection: >90%
- Plan selection → Security setup: >85%
- Security setup → Account creation: >95%
- Overall completion: >50%

### Activation Metrics
- Email delivery success: >98%
- Activation link click rate: >70%
- Time to activation: <2 hours (median)
- Activation completion: >85%

### Auth Method Adoption
- Passkey selection rate: 30-40% (initial)
- Password fallback rate: 60-70%
- Passkey migration (over 6 months): >50%

---

## Implementation Timeline

### Week 1: Fix & Enhance Backend
- Debug email delivery issue
- Add plan selection to `/api/v1/tenants/express`
- Create billing.plans table and seed data
- Test activation flow end-to-end

### Week 2: Passkey Infrastructure
- Implement WebAuthn registration endpoints
- Create passkeys database tables
- Build passkey verification logic
- Test passkey flow

### Week 3: Frontend - Steps 1-2
- Update SignupLandingView (existing)
- Build basic info screen
- Build plan selection screen
- Integrate with backend

### Week 4: Frontend - Steps 3-4
- Build security setup screen
- Implement passkey UI/UX
- Build review & create screen
- Implement activation sent screen

### Week 5: Testing & Polish
- E2E testing all flows
- Cross-browser passkey testing
- Email template verification (all languages)
- UX refinement

### Week 6: Launch Preparation
- Documentation
- Support training
- Analytics setup
- Soft launch / beta testing

---

## Risk Mitigation

### Risk 1: Email Delivery Failures
**Mitigation**:
- Fix existing email service issues
- Add retry logic
- Implement SMS fallback for critical activations
- Manual activation option via admin dashboard

### Risk 2: Passkey Adoption
**Mitigation**:
- Clear education on passkey benefits
- Password as always-available fallback
- Progressive rollout (offer to subset of users first)
- Support documentation and videos

### Risk 3: Plan Selection Confusion
**Mitigation**:
- Clear feature comparison
- "Most Popular" badge on recommended plan
- "Contact Sales" for enterprise
- Plan change option after signup

---

## Future Enhancements

### Phase 2 (Months 3-4)
1. **Plan Usage Analytics**: Show real-time usage vs limits
2. **Auto-Upgrade Prompts**: Suggest upgrades when approaching limits
3. **Trial Period**: 14-day trial for Professional plan
4. **Plan Downgrades**: Allow plan changes with prorated billing

### Phase 3 (Months 5-6)
1. **Multi-Passkey Support**: Register multiple devices
2. **Passkey Migration Tools**: Help password users switch
3. **Biometric Preference**: Remember Face ID vs Touch ID choice
4. **Platform-Specific Passkeys**: Sync across user's devices
