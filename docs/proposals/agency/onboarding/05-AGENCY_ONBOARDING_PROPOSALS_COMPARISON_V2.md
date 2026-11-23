# Agency Onboarding Proposals - Updated Comparison & Recommendation

## Executive Summary

Based on the existing MAAGI infrastructure, three proposals have been refined to unify and streamline the agency registration flow. All proposals leverage the existing `/api/v1/tenants/express` endpoint and activation system while addressing identified gaps.

### Key Clarifications from Existing System
✅ **Existing URLs**: `/signup/agency`, `/signup/owner`, `/signup/renter` (keep these)
✅ **Activation API**: `/api/v1/tenants/express` already exists and works
✅ **Activation Codes**: Alphanumeric format (e.g., "PHG7-3GHG"), not 6-digit
✅ **Email System**: i18n-ready, asynchronous (currently broken - needs fix)
✅ **Missing Feature**: Plan selection for billing

### New Requirements Identified
🆕 **Plan Selection**: Required for agency billing calculations
🆕 **Passkey Support**: Modern authentication (with password fallback)
🔧 **Email Fix**: Debug and restore activation email delivery

---

## Revised Proposal Comparison Matrix

| Feature | Proposal 1 (Revised) | Proposal 2 (Revised) | Proposal 3 (Revised) |
|---------|---------------------|---------------------|---------------------|
| **Core Approach** | Info → Plan → Auth → Create → Activate | Smart Info → Plan → Auth → Auto-Approve | Info → Plan → Passkey-First → Smart Activate |
| **Existing Infrastructure** | ✅ Full reuse | ✅ Full reuse + enhancements | ✅ Full reuse + passkey |
| **URL Structure** | `/signup/agency` ✅ | `/signup/agency` ✅ | `/signup/agency` ✅ |
| **Activation System** | Existing alphanumeric ✅ | Existing alphanumeric ✅ | Existing alphanumeric ✅ |
| **Email i18n** | Existing system ✅ | Existing system ✅ | Existing system ✅ |
| **Plan Selection** | Step 2 of 4 | Step 2 of 3 | Step 2 of 3 |
| **Auth Options** | Passkey OR Password | Passkey OR Password | Passkey (primary) + Password fallback |
| **Activation** | Async email (non-blocking) | Async email + auto-approve | Async email + smart status |
| **Steps Count** | 4 screens | 3 screens | 3 screens |
| **Backend Changes** | Minimal (add plan, passkey) | Moderate (add intelligence) | Moderate (passkey-first logic) |
| **Implementation Time** | 2 weeks (email fix + features) | 3-4 weeks | 3 weeks |
| **Risk Level** | Low | Medium | Low-Medium |

---

## Detailed Proposal Summaries

### Proposal 1 (Revised): Minimal Friction with Existing Infrastructure

#### Flow
```
Landing → Basic Info → Plan Selection → Auth Choice → Review → Create
                                                              ↓
                                              Async Email Activation
```

#### Key Features
- **4-step flow**: Info, Plan, Security, Review
- **Uses existing `/api/v1/tenants/express`** with minor enhancements
- **Reuses activation code system** (alphanumeric)
- **Plan selection integrated** (Step 2)
- **Passkey as option** (with password fallback)
- **Non-blocking activation**: User submits, receives email asynchronously

#### Changes Required
✅ Fix email delivery
✅ Add plan_type and billing_cycle fields to API
✅ Add passkey storage tables
✅ Update frontend to 4-step flow
✅ Add plan selection UI

#### Timeline: **2 weeks**
- Week 1: Backend (email fix, plan fields, passkey tables)
- Week 2: Frontend (4-step flow, plan selection, passkey UI)

---

### Proposal 2 (Revised): Smart Progressive with Auto-Approval

#### Flow
```
Smart Landing → Info + Plan → Auth → Create → Auto-Approve Decision
                                                ↓
                              Instant Access OR Email Activation
```

#### Key Features
- **3-step flow**: Combined info+plan, Auth, Review
- **Domain intelligence**: Auto-populate company from email
- **Smart approval scoring**: Auto-approve qualified agencies
- **Plan selection**: Integrated with step 1
- **Conditional activation**: Skip email if auto-approved

#### Changes Required
✅ All from Proposal 1
✅ Domain intelligence service
✅ Auto-approval scoring engine
✅ Smart form pre-population
✅ Conditional activation logic

#### Timeline: **3-4 weeks**
- Week 1-2: Proposal 1 features
- Week 3: Domain intelligence + auto-approval
- Week 4: Testing + refinement

---

### Proposal 3 (Revised): Passkey-First with Smart Activation

#### Flow
```
Landing → Info → Plan → Passkey Setup → Create → Smart Activation
                                                  ↓
                                    Status-based access (pending/active)
```

#### Key Features
- **3-step flow**: Info, Plan, Passkey-first auth
- **Passkey encouraged**: Primary option, password as fallback
- **Smart activation status**: Different UX for pending vs active
- **Plan-aware onboarding**: Next steps based on plan type

#### Changes Required
✅ All from Proposal 1
✅ Enhanced passkey onboarding flow
✅ Passkey education/promotion UI
✅ Status-aware post-activation screens
✅ Plan-specific onboarding paths

#### Timeline: **3 weeks**
- Week 1-2: Proposal 1 features
- Week 3: Enhanced passkey UX + smart onboarding

---

## Technical Comparison

### Shared Infrastructure (All Proposals)

#### Existing APIs to Reuse
```
POST /api/v1/tenants/express
- ✅ Tenant creation
- ✅ Admin user creation
- ✅ Activation code generation
- ✅ Async email sending
- ✅ i18n support

GET/POST /api/v1/auth/activate
- ✅ Code verification
- ✅ Account activation
```

#### Required Enhancements
```
POST /api/v1/tenants/express (enhanced)
{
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
  "passkey_credential_id": "...",
  "passkey_public_key": "...",
  "password": "hashed_value",

  "preferred_language": "en",
  "default_currency": "USD"
}
```

### Database Changes Required

#### All Proposals
```sql
-- Plans table
CREATE TABLE billing.plans (
  id UUID PRIMARY KEY,
  name VARCHAR(100) NOT NULL,
  slug VARCHAR(50) UNIQUE NOT NULL,
  base_price DECIMAL(10,2),
  max_properties INTEGER,
  max_users INTEGER,
  features JSONB,
  is_active BOOLEAN DEFAULT true
);

-- Add to tenants table
ALTER TABLE tenant.tenants
ADD COLUMN subscription_plan_id UUID REFERENCES billing.plans(id),
ADD COLUMN billing_cycle VARCHAR(20) DEFAULT 'monthly';

-- Passkey support
CREATE TABLE user_management.passkeys (
  id UUID PRIMARY KEY,
  user_id UUID REFERENCES user_management.users(id),
  credential_id TEXT UNIQUE NOT NULL,
  public_key TEXT NOT NULL,
  device_name VARCHAR(255),
  created_at TIMESTAMP DEFAULT NOW()
);
```

#### Proposal 2 Additional
```sql
-- Domain intelligence cache
CREATE TABLE user_management.domain_intelligence (
  domain VARCHAR(255) PRIMARY KEY,
  company_name VARCHAR(255),
  industry VARCHAR(100),
  is_corporate BOOLEAN,
  confidence DECIMAL(3,2),
  last_updated TIMESTAMP
);

-- Auto-approval tracking
CREATE TABLE user_management.approval_decisions (
  id UUID PRIMARY KEY,
  tenant_id UUID REFERENCES tenant.tenants(id),
  auto_approved BOOLEAN,
  approval_score INTEGER,
  criteria_met JSONB,
  created_at TIMESTAMP
);
```

---

## Implementation Priorities

### Priority 1: Core Fixes (Week 1)
**Must Have - All Proposals**
1. 🔧 **Debug email delivery** - Fix activation email sending
2. 📊 **Add plan selection** - Create plans table, UI, integration
3. 🔐 **Basic passkey support** - WebAuthn registration endpoints

**APIs**:
- Fix email service
- Enhance `/api/v1/tenants/express` with plan fields
- Create `/api/v1/auth/passkey/register/*` endpoints

**Database**:
- Create `billing.plans` table
- Seed plan data
- Create `passkeys` table

### Priority 2: Frontend Flow (Week 2)
**Must Have - Proposal 1**
1. Update `/signup/agency` route to 4-step flow
2. Build plan selection screen
3. Build passkey setup UI
4. Update activation email template

**Components**:
- PlanSelectionStep.vue
- PasskeySetupStep.vue
- ReviewStep.vue
- ActivationSentView.vue

### Priority 3: Intelligence (Weeks 3-4)
**Optional - Proposal 2**
1. Domain intelligence service
2. Auto-approval scoring
3. Smart form defaults

---

## Recommendation: **Phased Approach**

### ✅ Phase 1: Launch Proposal 1 (Week 1-2)
**Why**:
- Fastest to market
- Leverages existing infrastructure
- Minimal risk
- Addresses all core requirements

**Delivers**:
- Working activation flow (email fixed)
- Plan selection integrated
- Passkey option available
- Production-ready in 2 weeks

### 🎯 Phase 2: Add Proposal 2 Features (Week 3-6)
**Why**:
- Improve conversion rates
- Reduce manual approvals
- Better user experience

**Delivers**:
- Domain intelligence
- Auto-approval for qualified agencies
- Smart defaults
- Faster time-to-value

### 🚀 Phase 3: Enhance with Proposal 3 Elements (Week 7-8)
**Why**:
- Promote modern auth
- Reduce password support
- Better security

**Delivers**:
- Passkey-first education
- Enhanced passkey onboarding
- Multi-passkey support
- Passkey migration tools

---

## Success Metrics by Phase

### Phase 1 Metrics (Proposal 1)
- Activation email delivery: >98%
- Overall signup completion: >60%
- Plan selection completion: >90%
- Passkey adoption: 20-30%
- Time to activation: <24 hours

### Phase 2 Metrics (+ Proposal 2)
- Auto-approval rate: 40-50%
- Signup completion: >70%
- Time to first access: <10 min (auto-approved)
- Domain intelligence accuracy: >80%

### Phase 3 Metrics (+ Proposal 3)
- Passkey adoption: >50%
- Password support tickets: -40%
- Multi-device passkey usage: >30%
- User satisfaction (NPS): >8

---

## Risk Assessment

### Phase 1 Risks (Proposal 1)

| Risk | Impact | Likelihood | Mitigation |
|------|--------|-----------|------------|
| Email delivery still broken | High | Low | Dedicated debugging, fallback SMS |
| Passkey browser compatibility | Medium | Medium | Password fallback, browser detection |
| Plan confusion | Low | Medium | Clear comparison, help text |

### Phase 2 Risks (Proposal 2)

| Risk | Impact | Likelihood | Mitigation |
|------|--------|-----------|------------|
| Auto-approve false positives | High | Medium | Conservative scoring, manual review queue |
| Domain intelligence inaccuracy | Medium | Medium | Confidence threshold, user override |
| Privacy concerns | Low | Low | Transparent communication, opt-out |

---

## Immediate Next Steps

### Week 1: Foundation
1. ✅ **Email Debug Session** (Day 1-2)
   - Review email service logs
   - Test SMTP connection
   - Verify template rendering
   - Test i18n activation emails

2. ✅ **Database Setup** (Day 2-3)
   - Create billing.plans table
   - Seed plan data (Starter, Professional, Enterprise)
   - Create passkeys table
   - Migration scripts

3. ✅ **API Enhancement** (Day 3-5)
   - Update `/api/v1/tenants/express` schema
   - Add plan_type validation
   - Add passkey credential storage
   - Test activation flow end-to-end

### Week 2: Frontend
1. ✅ **Update Signup Flow** (Day 6-8)
   - Refactor AgencySignupView to 4 steps
   - Build PlanSelectionStep component
   - Build PasskeySetupStep component
   - Build ReviewStep component

2. ✅ **Integration** (Day 9-10)
   - Connect to enhanced API
   - Test passkey registration
   - Test plan selection
   - E2E testing

---

## Decision Matrix

### Choose Proposal 1 If:
- ✅ Need to launch within 2 weeks
- ✅ Limited engineering resources
- ✅ Want to minimize risk
- ✅ Existing infrastructure is priority
- ✅ Can iterate later

### Add Proposal 2 If:
- ✅ High signup volume expected
- ✅ Manual approvals are bottleneck
- ✅ Have 4+ weeks timeline
- ✅ Want competitive advantage
- ✅ Resources for intelligence layer

### Include Proposal 3 If:
- ✅ Passwordless is strategic priority
- ✅ Mobile-first user base
- ✅ Security is key differentiator
- ✅ Want to reduce support burden
- ✅ Planning long-term auth strategy

---

## Final Recommendation

### 🏆 Start with Proposal 1, Evolve to Full Solution

**Timeline**: 8 weeks total

**Week 1-2**: Proposal 1 Launch
- Fix email delivery
- Add plan selection
- Enable passkey option
- **Ship to production**

**Week 3-4**: Proposal 2 Intelligence
- Build domain analysis
- Implement auto-approval
- Add smart defaults
- **Release as enhancement**

**Week 5-6**: Proposal 3 Passkey-First
- Enhance passkey onboarding
- Add passkey education
- Build migration tools
- **Release as upgrade**

**Week 7-8**: Polish & Optimize
- Analytics review
- UX refinement
- Performance optimization
- Documentation

### Expected ROI

**Phase 1** (Week 2):
- ✅ Working activation flow
- ✅ Plan-based billing ready
- ✅ Modern auth option
- 60% signup completion

**Phase 2** (Week 4):
- ✅ 50% auto-approval rate
- ✅ Faster time-to-value
- ✅ Better conversion
- 70% signup completion

**Phase 3** (Week 6):
- ✅ 50%+ passkey adoption
- ✅ Reduced support load
- ✅ Enhanced security
- 75%+ signup completion

---

## Appendix: Email Activation System

### Existing Email Template (i18n-ready)
**Location**: Already implemented in backend
**Format**: Alphanumeric code (e.g., "PHG7-3GHG")
**Languages**: EN, FR (via i18n)
**Expiration**: 24 hours

### Email Troubleshooting Checklist
- [ ] SMTP credentials valid
- [ ] Email service connectivity
- [ ] Template rendering works
- [ ] i18n translations load
- [ ] Queue processing active
- [ ] Retry logic functional
- [ ] Logs show email attempts
- [ ] Test email delivery

### Fallback Options
1. **Manual Activation**: Admin can activate via dashboard
2. **SMS Code**: Send activation code via SMS
3. **Support Activation**: Support team assists via ticket
4. **Link Resend**: User can request new activation link
