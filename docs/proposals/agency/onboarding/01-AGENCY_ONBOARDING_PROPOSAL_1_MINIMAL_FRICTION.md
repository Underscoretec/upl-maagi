# Proposal 1: Minimal Friction Email-First Registration

## Overview
A streamlined, email-first approach that minimizes initial friction while maintaining security through email verification. This proposal prioritizes speed to value with progressive information collection.

## Key Principles
- **Minimal initial commitment**: Email only to start
- **Email verification via activation code**: Secure, passwordless initial verification
- **Progressive disclosure**: Collect information when needed
- **Consistent flow**: Same URL pattern for all user types (`/signup`)

---

## User Journey Flow

### Phase 1: Initial Signup (Email Only)
**URL**: `http://localhost:5173/signup`

#### Screen 1: User Type Selection
```
┌─────────────────────────────────────────┐
│           Welcome to MAAGI              │
│     Property Management Platform        │
│                                         │
│  I want to sign up as:                  │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ 🏢 Agency / Property Manager    │   │
│  │ Manage properties and teams      │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ 🏠 Property Owner                │   │
│  │ Track your investments          │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ 👤 Renter / Tenant               │   │
│  │ Manage your rental              │   │
│  └─────────────────────────────────┘   │
│                                         │
│  Already have an account? Sign in      │
└─────────────────────────────────────────┘
```

#### Screen 2: Email Capture (Agency Path)
```
┌─────────────────────────────────────────┐
│  ← Back to selection                    │
│                                         │
│     Create Your Agency Account          │
│                                         │
│  We'll send a verification code to     │
│  confirm your email                    │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Email Address                    │   │
│  │ you@company.com                 │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ☐ I agree to Terms & Privacy Policy   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │   Send Verification Code         │   │
│  └─────────────────────────────────┘   │
│                                         │
│  Already have an account? Sign in      │
└─────────────────────────────────────────┘
```

**Backend Action**:
- Validate email format
- Check if email already exists
- Generate 6-digit activation code (expires in 15 minutes)
- Send email with activation code
- Create pending user record (status: `pending_verification`)

---

### Phase 2: Email Verification

#### Screen 3: Activation Code Entry
```
┌─────────────────────────────────────────┐
│                                         │
│       Verify Your Email Address         │
│                                         │
│  We sent a 6-digit code to:            │
│  you@company.com                       │
│                                         │
│  ┌───┐ ┌───┐ ┌───┐ ┌───┐ ┌───┐ ┌───┐  │
│  │ _ │ │ _ │ │ _ │ │ _ │ │ _ │ │ _ │  │
│  └───┘ └───┘ └───┘ └───┘ └───┘ └───┘  │
│                                         │
│  Didn't receive code?                  │
│  Resend Code (available in 0:45)       │
│                                         │
│  Wrong email? Change email             │
└─────────────────────────────────────────┘
```

**Features**:
- Auto-focus first input
- Auto-advance on digit entry
- Auto-submit when 6 digits entered
- Visual countdown for resend availability
- Rate limiting (max 3 resends per 30 minutes)

**Backend Action**:
- Verify activation code
- Update user status to `verified_email`
- Generate session token
- Proceed to account setup

---

### Phase 3: Account Setup

#### Screen 4: Basic Information Collection
```
┌─────────────────────────────────────────┐
│                                         │
│     Complete Your Agency Profile        │
│                                         │
│  Step 1 of 2: Your Information         │
│                                         │
│  ┌─────────────┐  ┌─────────────────┐  │
│  │ First Name  │  │ Last Name       │  │
│  │ John        │  │ Smith           │  │
│  └─────────────┘  └─────────────────┘  │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Company Name                     │   │
│  │ Acme Property Management        │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Phone (optional)                │   │
│  │ +1 (555) 123-4567              │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │          Continue →              │   │
│  └─────────────────────────────────┘   │
│                                         │
│  Skip for now (complete later)         │
└─────────────────────────────────────────┘
```

#### Screen 5: Password & Preferences Setup
```
┌─────────────────────────────────────────┐
│                                         │
│     Complete Your Agency Profile        │
│                                         │
│  Step 2 of 2: Security & Preferences   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Create Password                  │   │
│  │ ••••••••••••                    │   │
│  └─────────────────────────────────┘   │
│  ✓ At least 8 characters             │
│  ✓ Upper & lowercase letters         │
│  ✓ At least one number               │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Confirm Password                 │   │
│  │ ••••••••••••                    │   │
│  └─────────────────────────────────┘   │
│                                         │
│  Preferred Language:                    │
│  ┌─────────────┐  ┌─────────────────┐  │
│  │ ● English   │  │ ○ Français      │  │
│  └─────────────┘  └─────────────────┘  │
│                                         │
│  Default Currency:                      │
│  ┌─────────────────────────────────┐   │
│  │ USD - US Dollar              ▼  │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │     Complete Account Setup       │   │
│  └─────────────────────────────────┘   │
└─────────────────────────────────────────┘
```

**Backend Action**:
- Hash and store password (bcrypt)
- Update user profile with name, company
- Set preferences (language, currency)
- Update user status to `active`
- Create tenant/organization record
- Assign primary role (Agency Admin)

---

### Phase 4: Platform Enablement & Onboarding

#### Screen 6: Account Under Review
```
┌─────────────────────────────────────────┐
│                                         │
│         🎉 Welcome to MAAGI!            │
│                                         │
│  Your account has been created         │
│  successfully!                         │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ ⏳ Account Status: Under Review  │   │
│  │                                  │   │
│  │ Our team will verify your agency │   │
│  │ within 24-48 hours. You'll       │   │
│  │ receive an email confirmation.   │   │
│  └─────────────────────────────────┘   │
│                                         │
│  While you wait, you can:              │
│                                         │
│  • Explore the platform features       │
│  • Watch tutorial videos               │
│  • Read the documentation              │
│  • Set up your team roles              │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │     Go to Dashboard              │   │
│  └─────────────────────────────────┘   │
│                                         │
│  Questions? Contact support@maagi.io   │
└─────────────────────────────────────────┘
```

**Backend Action**:
- Set tenant status to `pending_approval`
- Send notification to platform admin
- Send confirmation email to user
- Grant limited access to dashboard (view-only mode)

#### Screen 7: Agency Approved - Next Steps
*Displayed after platform admin approval*

```
┌─────────────────────────────────────────┐
│                                         │
│      ✅ Your Agency is Now Active!      │
│                                         │
│  You can now access all features       │
│                                         │
│  Next Steps:                           │
│                                         │
│  1. ┌───────────────────────────────┐  │
│     │ 👥 Build Your Team            │  │
│     │ Invite users with different   │  │
│     │ roles (Property Manager,      │  │
│     │ Finance, etc.)                │  │
│     │                               │  │
│     │ [Invite Team Members]         │  │
│     └───────────────────────────────┘  │
│                                         │
│  2. ┌───────────────────────────────┐  │
│     │ 🏢 Add Property Owners        │  │
│     │ Onboard property owners and   │  │
│     │ their portfolios              │  │
│     │                               │  │
│     │ [Add Owners]    [Skip]        │  │
│     └───────────────────────────────┘  │
│                                         │
│  3. ┌───────────────────────────────┐  │
│     │ 🏠 Add Properties              │  │
│     │ Start managing properties     │  │
│     │                               │  │
│     │ [Add Properties]  [Skip]      │  │
│     └───────────────────────────────┘  │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │  I'll do this later - Dashboard  │   │
│  └─────────────────────────────────┘   │
└─────────────────────────────────────────┘
```

---

## Email Templates

### Email 1: Activation Code
**Subject**: Your MAAGI Verification Code: [CODE]

```
Hi there,

Welcome to MAAGI! Your verification code is:

      [123456]

This code expires in 15 minutes.

If you didn't request this code, please ignore this email.

Best regards,
The MAAGI Team
```

### Email 2: Account Created - Under Review
**Subject**: Welcome to MAAGI - Account Under Review

```
Hi [First Name],

Thank you for creating your MAAGI agency account!

Account Details:
- Email: [user email]
- Company: [company name]
- Status: Under Review

Our team will review and activate your account within 24-48 hours.
You'll receive a confirmation email once approved.

In the meantime, feel free to explore the platform in read-only mode.

Questions? Reply to this email or contact support@maagi.io

Best regards,
The MAAGI Team
```

### Email 3: Agency Approved
**Subject**: 🎉 Your MAAGI Agency is Now Active!

```
Hi [First Name],

Great news! Your agency "[Company Name]" has been approved and is now fully active.

You can now:
✓ Invite team members
✓ Onboard property owners
✓ Add and manage properties
✓ Access all features

Get Started:
→ Build your team: [Link to Team Management]
→ Add properties: [Link to Property Management]
→ Watch tutorials: [Link to Help Center]

Need help? Our support team is here for you at support@maagi.io

Welcome aboard!
The MAAGI Team
```

---

## Technical Implementation

### API Endpoints Required

#### 1. Initiate Signup
```
POST /api/v1/auth/signup/initiate
Request:
{
  "email": "user@company.com",
  "user_type": "agency",
  "accept_terms": true
}

Response:
{
  "success": true,
  "message": "Verification code sent",
  "data": {
    "email": "user@company.com",
    "code_expires_at": "2025-10-04T13:30:00Z",
    "can_resend_after": "2025-10-04T13:15:00Z"
  }
}
```

#### 2. Verify Activation Code
```
POST /api/v1/auth/signup/verify
Request:
{
  "email": "user@company.com",
  "activation_code": "123456"
}

Response:
{
  "success": true,
  "message": "Email verified",
  "data": {
    "temp_token": "eyJhbGc...",
    "user_id": "uuid",
    "next_step": "complete_profile"
  }
}
```

#### 3. Complete Profile
```
POST /api/v1/auth/signup/complete
Headers:
  Authorization: Bearer [temp_token]

Request:
{
  "first_name": "John",
  "last_name": "Smith",
  "company_name": "Acme Property Management",
  "phone": "+15551234567",
  "password": "SecurePass123!",
  "preferred_language": "en",
  "default_currency": "USD"
}

Response:
{
  "success": true,
  "message": "Account created successfully",
  "data": {
    "user": {
      "id": "uuid",
      "email": "user@company.com",
      "first_name": "John",
      "status": "pending_approval"
    },
    "tenant": {
      "id": "uuid",
      "name": "Acme Property Management",
      "status": "pending_approval"
    },
    "access_token": "eyJhbGc...",
    "refresh_token": "eyJhbGc..."
  }
}
```

#### 4. Resend Activation Code
```
POST /api/v1/auth/signup/resend-code
Request:
{
  "email": "user@company.com"
}

Response:
{
  "success": true,
  "message": "New code sent",
  "data": {
    "code_expires_at": "2025-10-04T13:45:00Z",
    "can_resend_after": "2025-10-04T13:30:00Z"
  }
}
```

### Database Schema Changes

#### users table additions
```sql
ALTER TABLE user_management.users
ADD COLUMN activation_code VARCHAR(6),
ADD COLUMN activation_code_expires_at TIMESTAMP,
ADD COLUMN activation_code_attempts INTEGER DEFAULT 0,
ADD COLUMN temp_token TEXT,
ADD COLUMN temp_token_expires_at TIMESTAMP;
```

#### activation_attempts table (rate limiting)
```sql
CREATE TABLE user_management.activation_attempts (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  email VARCHAR(255) NOT NULL,
  attempt_type VARCHAR(20) NOT NULL, -- 'verify', 'resend'
  attempted_at TIMESTAMP NOT NULL DEFAULT NOW(),
  ip_address INET,
  user_agent TEXT,

  INDEX idx_email_time (email, attempted_at)
);
```

### Security Considerations

1. **Rate Limiting**:
   - Max 5 verification attempts per email per hour
   - Max 3 code resends per 30 minutes
   - Track by email AND IP address

2. **Code Generation**:
   - 6-digit numeric codes (000000-999999)
   - Cryptographically secure random generation
   - 15-minute expiration
   - One-time use only

3. **Email Blocking**:
   - Maintain blocked email domain list
   - Block disposable email services
   - Corporate email validation for agencies

4. **Session Security**:
   - Temporary tokens expire after 1 hour
   - Full tokens issued only after password setup
   - Refresh token rotation

---

## User Experience Advantages

### ✅ Pros
1. **Minimal Friction**: Email only to start - fastest path to signup
2. **Security First**: Email verification required before any access
3. **Progressive Disclosure**: Information collected when relevant
4. **Flexible**: Users can skip optional steps
5. **Clear Status**: Users know exactly where they are in the process
6. **Mobile Friendly**: Simple, focused screens work well on mobile
7. **Trust Building**: Platform approval process adds credibility
8. **Guided Onboarding**: Clear next steps after approval

### ⚠️ Considerations
1. **Manual Approval Required**: Platform admin must approve agencies (24-48h delay)
2. **Multiple Steps**: 3-phase process might feel long
3. **Email Dependency**: Users must have access to email during signup
4. **Waiting Period**: Users can't fully use platform until approved

---

## Success Metrics

### Signup Funnel
- Email submission rate (Screen 2)
- Email verification rate (Screen 3)
- Profile completion rate (Screen 4-5)
- Time to completion
- Drop-off points

### Activation Quality
- Approval rate (admin action)
- Time to first property added
- Team invitation rate
- Feature adoption rate

### Technical Health
- Code delivery success rate
- Code verification success rate
- API error rates
- Security incident rate

---

## Future Enhancements

### Phase 2 Features
1. **Social Login**: Google/Microsoft OAuth option
2. **Passwordless Option**: Magic link authentication
3. **Auto-Approval**: Criteria-based automatic approval
4. **Domain Verification**: Corporate domain ownership verification
5. **Bulk Import**: CSV upload for properties/owners during onboarding
6. **Video Onboarding**: Interactive tutorial videos
7. **Smart Defaults**: Pre-populate based on company domain
