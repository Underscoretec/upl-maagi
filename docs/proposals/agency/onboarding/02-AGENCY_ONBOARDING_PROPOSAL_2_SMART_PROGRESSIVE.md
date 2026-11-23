# Proposal 2: Smart Progressive Registration with Contextual Intelligence

## Overview
An intelligent, adaptive registration flow that balances minimal initial commitment with smart data collection. This proposal uses contextual hints and progressive profiling to create a seamless experience while gathering complete information efficiently.

## Key Principles
- **Smart email collection**: Extract context from email domain
- **Adaptive form fields**: Show/hide fields based on user type and domain
- **Parallel verification**: Verify email while user completes other fields
- **Contextual defaults**: Auto-populate based on email domain intelligence
- **One cohesive flow**: Unified URL with smart branching (`/signup`)

---

## User Journey Flow

### Phase 1: Intelligent Initial Capture

#### Screen 1: Smart Email Entry
**URL**: `http://localhost:5173/signup`

```
┌─────────────────────────────────────────┐
│                                         │
│         Start Your MAAGI Journey        │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Work Email Address               │   │
│  │ you@company.com                 │   │
│  └─────────────────────────────────┘   │
│                                         │
│  I am signing up as:                   │
│  ┌─────┐ ┌─────┐ ┌─────┐              │
│  │ 🏢  │ │ 🏠  │ │ 👤  │              │
│  │Agency│ │Owner│ │Renter│             │
│  └─────┘ └─────┘ └─────┘              │
│                                         │
│  ☐ I agree to Terms & Privacy Policy   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │        Continue →                │   │
│  └─────────────────────────────────┘   │
│                                         │
│  Already have an account? Sign in      │
└─────────────────────────────────────────┘
```

**Smart Backend Processing**:
1. Email domain analysis:
   - Extract company name from domain (acmeprop.com → "Acme Prop")
   - Check against known agency databases
   - Identify industry type from domain
   - Detect if corporate vs personal email

2. Generate 6-digit activation code
3. Send verification email immediately
4. Create preliminary user record

**Intelligence Layer**:
```javascript
// Domain Intelligence Example
{
  email: "john@acmeproperty.com",
  domain_info: {
    company_name: "Acme Property",
    industry: "real_estate",
    is_corporate: true,
    confidence: 0.85
  },
  suggested_data: {
    organization_name: "Acme Property",
    business_type: "property_management"
  }
}
```

---

### Phase 2: Parallel Verification + Data Collection

#### Screen 2: Smart Profile Builder (Agency Path)
*Email verification happens in background while user fills form*

```
┌─────────────────────────────────────────┐
│  ✉️ Verification email sent to:         │
│     you@acmeproperty.com                │
│                                         │
│     Create Your Agency Profile          │
│                                         │
│  Your Information                       │
│  ┌─────────────┐  ┌─────────────────┐  │
│  │ First Name  │  │ Last Name       │  │
│  │ John        │  │                 │  │
│  └─────────────┘  └─────────────────┘  │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Phone Number                     │   │
│  │ +1 (___) ___-____               │   │
│  └─────────────────────────────────┘   │
│                                         │
│  Agency Information                     │
│  ┌─────────────────────────────────┐   │
│  │ Company Name                     │   │
│  │ Acme Property ✨ (auto-detected)│   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Business License # (optional)    │   │
│  │                                  │   │
│  └─────────────────────────────────┘   │
│                                         │
│  Setup & Preferences                    │
│  ┌─────────────────────────────────┐   │
│  │ Create Password                  │   │
│  │ ••••••••••••                    │   │
│  └─────────────────────────────────┘   │
│  ✓ Secure  ✓ Mixed case  ✓ Number     │
│                                         │
│  Language: [English ▼]  Currency: [USD ▼] │
│                                         │
│  ⚠️ Please verify your email before    │
│     completing registration             │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │  Complete Registration (disabled)│   │
│  └─────────────────────────────────┘   │
└─────────────────────────────────────────┘
```

**Smart Features**:
- Auto-populate company name from email domain
- Real-time password strength indicator
- Phone number formatting as user types
- Save draft progress automatically
- Submit button enables only after email verified

---

#### Screen 2B: Verification Reminder Modal
*Appears if user tries to submit without verifying*

```
┌─────────────────────────────────────────┐
│                                         │
│     📧 Verify Your Email First          │
│                                         │
│  Please verify your email address      │
│  before completing registration         │
│                                         │
│  We sent a 6-digit code to:            │
│  you@acmeproperty.com                  │
│                                         │
│  Enter verification code:              │
│  ┌───┐ ┌───┐ ┌───┐ ┌───┐ ┌───┐ ┌───┐  │
│  │ _ │ │ _ │ │ _ │ │ _ │ │ _ │ │ _ │  │
│  └───┘ └───┘ └───┘ └───┘ └───┘ └───┘  │
│                                         │
│  Didn't receive it?                    │
│  ┌─────────────────────────────────┐   │
│  │      Resend Code (0:45)          │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │         Verify & Continue        │   │
│  └─────────────────────────────────┘   │
│                                         │
│  I'll verify later (save as draft)     │
└─────────────────────────────────────────┘
```

**UX Intelligence**:
- Non-blocking modal (can dismiss and continue filling)
- Auto-verify if code entered in background
- Real-time code validation
- One-click resend with countdown

---

### Phase 3: Immediate Activation (Smart Approval)

#### Screen 3: Smart Status Decision

**Path A: Auto-Approved** (if criteria met)
```
┌─────────────────────────────────────────┐
│                                         │
│      🎉 Welcome to MAAGI, John!         │
│                                         │
│  Your agency account is ready!         │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ ✅ Account Status: ACTIVE        │   │
│  └─────────────────────────────────┘   │
│                                         │
│  Acme Property is now live on MAAGI    │
│                                         │
│  Quick Start Guide:                    │
│                                         │
│  1. ┌─────────────────────────────┐   │
│     │ 👥 Invite Your Team          │   │
│     │ [Add Team Members]           │   │
│     └─────────────────────────────┘   │
│                                         │
│  2. ┌─────────────────────────────┐   │
│     │ 🏠 Add First Property        │   │
│     │ [Add Property]               │   │
│     └─────────────────────────────┘   │
│                                         │
│  3. ┌─────────────────────────────┐   │
│     │ 📊 Watch 3-min Tutorial      │   │
│     │ [Watch Video]                │   │
│     └─────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │     Go to Dashboard              │   │
│  └─────────────────────────────────┘   │
└─────────────────────────────────────────┘
```

**Auto-Approval Criteria**:
- Corporate email domain (not Gmail/Yahoo/etc.)
- Valid business license provided
- Email domain matches company name
- No fraud risk indicators
- First 50 agencies (beta program)

**Path B: Manual Review Required**
```
┌─────────────────────────────────────────┐
│                                         │
│    ✅ Account Created Successfully!     │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ 📋 Status: Pending Review        │   │
│  │                                  │   │
│  │ Why? We need to verify:          │   │
│  │ • Business registration          │   │
│  │                                  │   │
│  │ Review time: 24-48 hours         │   │
│  └─────────────────────────────────┘   │
│                                         │
│  While you wait, you can:              │
│                                         │
│  ✓ Explore dashboard (read-only)       │
│  ✓ Set up team roles & permissions     │
│  ✓ Watch training videos               │
│  ✓ Import property data (preview)      │
│                                         │
│  Speed up approval:                    │
│  ┌─────────────────────────────────┐   │
│  │ Upload Business Registration     │   │
│  │ [Drop files or click]            │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │   Continue to Dashboard          │   │
│  └─────────────────────────────────┘   │
└─────────────────────────────────────────┘
```

---

## Email Verification Intelligence

### Smart Email Verification Flow

**Verification Email Template**:
```
Subject: Verify your email for MAAGI - Code: [123456]

Hi there,

Welcome to MAAGI! Here's your verification code:

┌─────────────────┐
│                 │
│     123456      │
│                 │
└─────────────────┘

This code expires in 15 minutes.

Already filling out the form? The verification will happen automatically!

Quick tip: Complete your profile while this tab is open -
your email will be verified in the background.

Can't see the code? Click here to verify: [Link]

Questions? Reply to this email.

Best,
The MAAGI Team
```

**Smart Verification Options**:
1. **Auto-verification**: User enters code in modal
2. **Link click**: Click link in email (instant verify)
3. **Background polling**: Check verification status every 5 seconds
4. **Draft save**: Allow user to save and return later

---

## Technical Implementation

### API Endpoints

#### 1. Smart Signup Initiation
```
POST /api/v1/auth/signup/smart-init
Request:
{
  "email": "john@acmeproperty.com",
  "user_type": "agency",
  "accept_terms": true
}

Response:
{
  "success": true,
  "data": {
    "email": "john@acmeproperty.com",
    "verification_sent": true,
    "domain_intelligence": {
      "suggested_company_name": "Acme Property",
      "is_corporate_email": true,
      "industry_hints": ["real_estate", "property_management"],
      "auto_approval_eligible": true
    },
    "session_token": "temp_token_xyz",
    "code_expires_at": "2025-10-04T14:00:00Z"
  }
}
```

#### 2. Save Profile Draft (Pre-verification)
```
POST /api/v1/auth/signup/save-draft
Headers:
  Authorization: Bearer [session_token]

Request:
{
  "first_name": "John",
  "last_name": "Smith",
  "phone": "+15551234567",
  "company_name": "Acme Property",
  "business_license": "LIC-12345",
  "password_hash": "hashed_value",
  "preferred_language": "en",
  "default_currency": "USD"
}

Response:
{
  "success": true,
  "data": {
    "draft_id": "uuid",
    "email_verified": false,
    "can_submit": false,
    "missing_requirements": ["email_verification"]
  }
}
```

#### 3. Verify Email (Multiple Methods)
```
# Method A: Code verification
POST /api/v1/auth/signup/verify-code
Request:
{
  "email": "john@acmeproperty.com",
  "code": "123456"
}

# Method B: Link click verification
GET /api/v1/auth/signup/verify-link?token=unique_token

# Method C: Check verification status (polling)
GET /api/v1/auth/signup/verification-status
Headers:
  Authorization: Bearer [session_token]

Response (all methods):
{
  "success": true,
  "data": {
    "email_verified": true,
    "can_complete_registration": true,
    "verified_at": "2025-10-04T13:45:00Z"
  }
}
```

#### 4. Complete Registration (Post-verification)
```
POST /api/v1/auth/signup/complete
Headers:
  Authorization: Bearer [session_token]

Request:
{
  "draft_id": "uuid",  // Optional: if saved draft exists
  "confirm_data": true
}

Response:
{
  "success": true,
  "data": {
    "user": {
      "id": "uuid",
      "email": "john@acmeproperty.com",
      "status": "active" | "pending_approval"
    },
    "tenant": {
      "id": "uuid",
      "name": "Acme Property",
      "status": "active" | "pending_approval"
    },
    "auto_approved": true,
    "access_token": "jwt_token",
    "refresh_token": "refresh_token",
    "approval_decision": {
      "approved": true,
      "reason": "corporate_email_domain",
      "criteria_met": [
        "valid_business_license",
        "corporate_email",
        "domain_match"
      ]
    }
  }
}
```

### Auto-Approval Logic

```python
def evaluate_auto_approval(signup_data):
    """
    Intelligent auto-approval decision engine
    """
    criteria_score = 0
    max_score = 100

    # Email domain check (30 points)
    if is_corporate_domain(signup_data.email):
        criteria_score += 30

    # Business license provided (25 points)
    if signup_data.business_license:
        criteria_score += 25

    # Domain-company name match (20 points)
    domain_company = extract_company_from_domain(signup_data.email)
    if similarity(domain_company, signup_data.company_name) > 0.8:
        criteria_score += 20

    # Phone number validation (10 points)
    if is_valid_business_phone(signup_data.phone):
        criteria_score += 10

    # Known agency database check (15 points)
    if is_in_known_agencies_db(signup_data.company_name):
        criteria_score += 15

    # Auto-approve if score >= 75
    return {
        "auto_approve": criteria_score >= 75,
        "score": criteria_score,
        "confidence": criteria_score / max_score,
        "criteria_met": get_met_criteria(signup_data)
    }
```

### Database Schema

#### signup_drafts table
```sql
CREATE TABLE user_management.signup_drafts (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  email VARCHAR(255) NOT NULL,
  user_type VARCHAR(50) NOT NULL,

  -- Draft data (JSONB for flexibility)
  form_data JSONB NOT NULL,

  -- Verification tracking
  email_verified BOOLEAN DEFAULT false,
  verification_code VARCHAR(6),
  verification_code_expires_at TIMESTAMP,
  verification_token TEXT UNIQUE,
  verified_at TIMESTAMP,

  -- Session management
  session_token TEXT UNIQUE,
  session_expires_at TIMESTAMP,

  -- Intelligence data
  domain_intelligence JSONB,
  auto_approval_score INTEGER,

  -- Metadata
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW(),
  completed_at TIMESTAMP,
  ip_address INET,
  user_agent TEXT,

  INDEX idx_email (email),
  INDEX idx_session_token (session_token),
  INDEX idx_verification_token (verification_token)
);
```

#### agency_approvals table
```sql
CREATE TABLE user_management.agency_approvals (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID REFERENCES user_management.users(id),
  tenant_id UUID REFERENCES tenant.tenants(id),

  -- Approval decision
  auto_approved BOOLEAN DEFAULT false,
  approval_score INTEGER,
  approval_criteria JSONB,
  approval_reason TEXT,

  -- Manual review
  requires_manual_review BOOLEAN DEFAULT false,
  reviewed_by UUID REFERENCES user_management.users(id),
  reviewed_at TIMESTAMP,
  review_notes TEXT,

  -- Status
  status VARCHAR(50) DEFAULT 'pending', -- pending, approved, rejected

  -- Documents
  uploaded_documents JSONB,

  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW()
);
```

---

## User Experience Advantages

### ✅ Pros
1. **Fastest Time to Value**: One screen, immediate progress
2. **Parallel Processing**: Email verification doesn't block form completion
3. **Smart Defaults**: Auto-population reduces typing
4. **Flexible Verification**: Multiple ways to verify email
5. **Draft Saving**: Can return later without losing progress
6. **Intelligent Approval**: Many agencies get instant access
7. **Progressive Enhancement**: More info = better experience
8. **Mobile Optimized**: Single screen flow works on small screens

### ⚙️ Smart Features
1. **Domain Intelligence**: Extract company info from email
2. **Background Verification**: Check email while user works
3. **Adaptive Forms**: Show/hide fields based on context
4. **Risk Scoring**: Automatic fraud detection
5. **Known Entity Recognition**: Fast-track recognized companies
6. **Document Upload**: Speed up manual review

### ⚠️ Considerations
1. **Technical Complexity**: Requires sophisticated backend logic
2. **Privacy Concerns**: Domain analysis might feel invasive
3. **False Positives**: Auto-approval might approve bad actors
4. **API Dependencies**: Email verification service must be reliable
5. **State Management**: Complex frontend state for parallel flows

---

## Success Metrics

### Conversion Funnel
- Email entry → Form completion: >70%
- Form completion → Email verification: >85%
- Email verification → Account activation: >95%
- Overall signup completion: >60%

### Intelligent Features
- Auto-approval accuracy: >95%
- Domain intelligence accuracy: >80%
- Draft save → Completion rate: >40%
- Average time to completion: <3 minutes

### Quality Indicators
- Fraud detection rate
- Manual review queue size
- User satisfaction (NPS)
- Support ticket volume

---

## Security & Privacy

### Data Protection
1. **Draft Encryption**: Encrypt stored draft data
2. **Session Security**: Short-lived tokens (1 hour)
3. **Privacy Compliance**: GDPR/CCPA compliant data handling
4. **Domain Analysis Transparency**: Inform users about auto-population

### Fraud Prevention
1. **Risk Scoring**: Multi-factor fraud detection
2. **Velocity Checks**: Limit signups per IP/device
3. **Disposable Email Blocking**: Block temporary email services
4. **Known Bad Actors**: Blacklist database integration
5. **Behavioral Analysis**: Track suspicious patterns

---

## Future Enhancements

### Phase 2 Intelligence
1. **AI-Powered Verification**: Image recognition for license verification
2. **Social Proof Integration**: LinkedIn company verification
3. **Government Database Lookup**: Automatic business registration verification
4. **Credit Check Integration**: Financial credibility assessment
5. **Predictive Approval**: ML model for approval prediction
6. **Smart Onboarding Paths**: Personalized next steps based on company profile

### Advanced Features
1. **API Integrations**: Import existing property data during signup
2. **Team Pre-provisioning**: Suggest team structure based on company size
3. **Industry Templates**: Pre-configured workflows by industry
4. **Partner Fast-Track**: Instant approval for partner referrals
