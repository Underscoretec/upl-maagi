# Agency Onboarding - Executive Summary

## Final Recommendation

**Proposal**: Email-First Verification with Backend-Aligned Implementation
**Document**: `AGENCY_ONBOARDING_FINAL_ALIGNED.md`

---

## Why This Approach

### ✅ Fully Leverages Existing Backend
- **SelfRegistrationService** already implements async processing
- **NATS event-driven** architecture in place
- **Activation system** working (base64 codes, 24h expiry, i18n emails)
- **Status polling** endpoint ready
- **Minimal new backend code** required

### ✅ Simplified User Flow
1. **Email verification first** (proves legitimacy)
2. **Single comprehensive form** (all info at once after verification)
3. **Async processing** (non-blocking, scalable)
4. **Email activation** (existing system)
5. **Welcome & onboard** (guided setup)

### ✅ Plan Display Without Pricing
- Shows features only, no dollar amounts
- Aligns with requirement
- Professional, Enterprise, Starter tiers
- "Contact Sales" for Enterprise

---

## User Journey (5 Screens)

```
1. Email Entry
   └→ Enter email, get activation code

2. Verify Code
   └→ Enter code from email

3. Complete Registration (Single Form)
   ├→ Organization details
   ├→ Personal info
   ├→ Plan selection (no pricing)
   ├→ Location & preferences
   └→ Submit

4. Processing Status (Async)
   └→ Poll status, show progress

5. Activation Sent
   └→ Check email for final activation link
```

---

## What Backend Already Has

### ✅ Existing Infrastructure
```go
// SelfServiceRegistrationRequest - matches all required fields
type SelfServiceRegistrationRequest struct {
  OrganizationName  string
  OrganizationSlug  string
  BusinessType      string

  PlanType          string  // starter, professional, enterprise
  TemplateType      string  // real-estate, property-management
  BillingPeriod     string  // monthly, yearly

  AdminFirstName    string
  AdminLastName     string
  AdminEmail        string
  AdminPhone        string
  AdminPassword     string

  Country           string
  State             string
  City              string
  TimeZone          string
  PreferredLanguage string  // en, fr

  EmployeeCount     string
  PropertyCount     string
  AnnualRevenue     string

  AgreeToTerms      bool
  AgreeToPrivacy    bool
  MarketingConsent  bool
}
```

### ✅ Async Event Processing (NATS)
- `RegistrationRequestEvent` - published on submission
- `RegistrationCompletedEvent` - published when done
- `RegistrationFailedEvent` - published on error
- Background goroutine processes registration
- Status polling for frontend

### ✅ Activation System
- Base64 encoded activation codes (32 bytes)
- 24-hour expiration
- i18n email templates (EN/FR)
- Resend functionality
- Activation validation

---

## What Needs to Be Added

### 🆕 Backend (Week 1)
1. **Email Verification Endpoints**
   ```
   POST /api/v1/auth/send-activation
   POST /api/v1/auth/verify-activation
   ```

2. **Verified Token Requirement**
   - Require verified token for `/api/v1/tenants/self-register`
   - Validate email was verified before registration

3. **Testing**
   - Email delivery testing
   - NATS event flow testing
   - End-to-end integration testing

### 🆕 Frontend (Week 2)
1. **New Views**
   - EmailVerificationView.vue
   - RegistrationFormView.vue (comprehensive single form)
   - ProcessingStatusView.vue (with polling)
   - ActivationSentView.vue

2. **Components**
   - PlanSelector.vue (no pricing display)
   - StatusPoller.vue (async status tracking)
   - RegistrationProgress.vue (visual progress)

3. **Services**
   - registrationService.ts (API integration)
   - Status polling logic
   - Error handling

---

## Key Differences from Previous Proposals

| Aspect | Previous Complex Proposals | Final Aligned Proposal |
|--------|---------------------------|----------------------|
| **Email Verification** | After data collection | **FIRST (blocking)** |
| **Data Collection** | Multi-step (4 screens) | **Single comprehensive form** |
| **Backend Changes** | Significant refactoring | **Minimal (just email verification)** |
| **Async Processing** | Manual implementation | **Uses existing NATS events** |
| **Activation** | New system needed | **Reuses existing activation** |
| **Plan Display** | With pricing | **No pricing (features only)** |
| **Timeline** | 4-6 weeks | **2 weeks** |

---

## Technical Architecture

### Event Flow
```
User → Email Entry → Verification → Complete Form
                                          ↓
                              POST /self-register
                                          ↓
                           Create Registration (pending)
                                          ↓
                        Publish RegistrationRequestEvent → NATS
                                          ↓
                              Return registration_id
                                          ↓
                          Frontend polls /status endpoint
                                          ↓
                        [ASYNC] Event handler processes:
                          - Create tenant
                          - Generate activation code
                          - Send email
                          - Update status (completed)
                                          ↓
                            User receives activation email
                                          ↓
                              Click link → Activate → Dashboard
```

### NATS Events Used
1. **RegistrationRequestEvent** - Triggers async processing
2. **TenantCreatedEvent** - Tenant creation complete
3. **RegistrationCompletedEvent** - Email sent, ready for activation

---

## Implementation Checklist

### Week 1: Backend
- [ ] Create email verification endpoints
- [ ] Add verified token validation
- [ ] Test activation code generation
- [ ] Verify email delivery (both languages)
- [ ] Test NATS event flow
- [ ] Integration testing

### Week 2: Frontend
- [ ] Build email verification view
- [ ] Build comprehensive registration form
- [ ] Implement plan selector (no pricing)
- [ ] Build processing status view
- [ ] Implement status polling
- [ ] Build activation confirmation
- [ ] E2E testing

---

## Success Criteria

### Functional
- ✅ Email verification before registration
- ✅ All required fields collected
- ✅ Plan selection without pricing
- ✅ Async processing with status updates
- ✅ Activation email in user's language
- ✅ Successful account activation

### Performance
- Registration processing: <10 seconds
- Email delivery: >98% success
- Status polling: <5 API calls average
- Overall completion rate: >60%

### User Experience
- Clear, simple flow
- Minimal friction (just email to start)
- Real-time status updates
- Professional, trustworthy experience

---

## Risk Mitigation

### Email Delivery Risk
**Mitigation**:
- Debug current email service
- Add retry logic
- Implement resend functionality (already exists)
- Test both EN and FR templates

### Status Polling Performance
**Mitigation**:
- WebSocket upgrade path (future)
- Efficient polling (exponential backoff)
- Cache status responses
- NATS event push (alternative)

### Registration Abandonment
**Mitigation**:
- Save form draft in session
- Email-first reduces commitment
- Clear progress indication
- Support contact readily available

---

## Go-Live Readiness

### Pre-Launch
1. ✅ Email service working (debug current issue)
2. ✅ NATS event handlers tested
3. ✅ Activation templates verified (EN/FR)
4. ✅ Status polling optimized
5. ✅ E2E testing passed

### Launch Day
1. Monitor email delivery rates
2. Track registration funnel metrics
3. Monitor NATS event processing times
4. Watch for activation completions
5. Support team briefed and ready

### Post-Launch (Week 1)
1. Analyze conversion rates at each step
2. Review support tickets
3. Gather user feedback
4. Optimize slow points
5. Plan enhancements

---

## Future Enhancements (Post-Launch)

### Phase 2 (Month 2)
- WebSocket for real-time status updates
- Social authentication (Google/Microsoft)
- Passkey/WebAuthn support
- Domain intelligence (auto-populate company)

### Phase 3 (Month 3)
- Auto-approval for qualified agencies
- Risk scoring for fraud prevention
- SMS verification option
- Multi-language expansion (ES, PT)

### Phase 4 (Month 4)
- Bulk import during registration
- API key provisioning
- Custom branding setup
- Integration marketplace

---

## Recommendation

**PROCEED with AGENCY_ONBOARDING_FINAL_ALIGNED.md**

**Rationale**:
1. Minimal backend changes (2-3 days)
2. Leverages ALL existing infrastructure
3. Email-first = better security & trust
4. Async processing = scalable
5. Proven technology stack
6. 2-week delivery timeline
7. Low risk, high reward

**Next Steps**:
1. Approve proposal ✅
2. Create technical specs
3. Begin Week 1 backend work
4. Parallel UI/UX design
5. Launch in 2 weeks

---

## Appendix: URL Structure

### Registration Flow URLs
```
/signup                           → Landing (user type selection)
/signup/agency                    → Email entry
/signup/agency/verify            → Code verification
/signup/agency/complete          → Registration form
/signup/agency/processing        → Status polling
/signup/agency/activation-sent   → Email confirmation
/auth/activate?code=XXX&id=YYY   → Activation handler
```

### API Endpoints
```
POST   /api/v1/auth/send-activation
POST   /api/v1/auth/verify-activation
POST   /api/v1/tenants/self-register
GET    /api/v1/tenants/registration/status/:id
POST   /api/v1/tenants/registration/:id/resend-activation
POST   /api/v1/tenants/activate
```
