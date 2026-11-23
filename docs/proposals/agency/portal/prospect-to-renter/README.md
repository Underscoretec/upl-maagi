# Prospect-to-Renter Workflow: Proposal Package

**Date:** 2025-11-09
**Status:** Shipped — code-verified 2026-08-08 (see docs/BACKLOG.md §B).
**Specification Reference:** [docs/specifications/000-MAAGI_SPECIFICATIONS-v2.md](../../specifications/000-MAAGI_SPECIFICATIONS-v2.md) (lines 229-290)

---

## Revision History

| Date | Change |
|------|--------|
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Awaiting Stakeholder Approval"). Evidence: prospect_service.go:467 ConvertToRenter + POST /:id/convert-to-renter. Tracked in docs/BACKLOG.md §B. |

## Package Contents

### 1. [UI/UX Proposal](./ui-ux-proposal.md)
Comprehensive UI/UX enhancements to achieve full compliance with "Tenant tracking" specification.

**Includes:**
- ✅ Executive summary (current state: 85% complete)
- ✅ Detailed gap analysis (15 identified gaps)
- ✅ 11 proposed UI/UX enhancements with ASCII wireframes
- ✅ Technical implementation roadmap (6 phases, 24 weeks)
- ✅ Success metrics and KPIs
- ✅ Open questions for stakeholder decisions

### 2. [Gap Analysis](./gap-analysis.md)
Detailed comparison of current implementation vs. specification requirements.

### 3. [Implementation Checklist](./implementation-checklist.md)
Actionable checklist for development teams organized by phase.

### 4. [Prospect Management Detailed Design](./prospect-management-detailed.md) ⭐ *NEW - Expanded Focus*
Comprehensive expansion on prospect onboarding, visit scheduling, and overall prospect management:
- Complete prospect lifecycle (lead → contacted → viewing → interested → applicant)
- Property visit scheduling wizard (4-step process with smart matching)
- Visit feedback & preference learning algorithm
- Side-by-side property comparison tool
- Mobile agent view for conducting visits
- Prospect pipeline dashboard & analytics
- Staff performance tracking
- **56-page detailed wireframes and workflows**

### 5. [Maintenance Current State Analysis](./maintenance-current-state.md)
Analysis of existing maintenance photo upload capability:
- ✅ Photo upload UI exists (70% complete)
- ⚠️ Backend integration incomplete (placeholder code)
- ❌ Video support missing
- Recommendations for completion (5-7 days effort)

---

## Key Findings

### Critical Gaps (High Priority)
1. **Contract Generation & Electronic Signature** - Manual process, high error risk
2. **Move-In/Move-Out Inspection with Media** - No photo/video documentation
3. **Exit Process & Final Settlement** - Manual calculations, high dispute risk
4. **Automated Rent Reminders** - No multi-channel (WhatsApp/SMS/Email) automation

### High-Impact Enhancements
1. **Property Visit Tracking** - Understand prospect preferences better
2. **Maintenance Reporting with Media** - Faster issue resolution
3. **Utility Transfer Tracking** - Reduce manual coordination overhead
4. **Lease Termination Workflow** - Reduce disputes and administrative burden

### Nice-to-Have Features
1. **Social Media Integration** - Lead generation optimization
2. **Prospect Sourcing Dashboard** - Marketing analytics
3. **Interview Process Documentation** - Legal compliance improvement

---

## Implementation Timeline

| Phase | Duration | Focus Area | Status |
|-------|----------|-----------|--------|
| Phase 1 | Weeks 1-4 | Foundation (domain models, basic UI) | 🟡 Pending Approval |
| Phase 2 | Weeks 5-8 | Automation & Multi-channel Communication | 🟡 Pending Approval |
| Phase 3 | Weeks 9-12 | Contract Management & E-Signature | 🟡 Pending Approval |
| Phase 4 | Weeks 13-16 | Exit Process & Inspections | 🟡 Pending Approval |
| Phase 5 | Weeks 17-20 | Analytics & Optimization | 🟡 Pending Approval |
| Phase 6 | Weeks 21-24 | Social Media Integration | 🟡 Pending Approval |

**Total Duration:** 24 weeks (6 months)

---

## Business Impact

### Efficiency Gains
- **60% reduction** in administrative overhead
- **<30 days** prospect-to-lease conversion time (vs. current 45+ days)
- **95%+** on-time rent collection rate (vs. current 78%)
- **<15 minutes** contract generation time (vs. current 2+ hours)

### Cost Savings
- **Reduced disputes:** Target <5% of terminations (vs. current 15%)
- **Faster maintenance resolution:** <24 hours for urgent issues
- **Lower vacancy rate:** >95% occupancy through efficient pipeline

### User Satisfaction
- **Renter Portal NPS:** Target >70
- **Maintenance Satisfaction:** Target >4.5/5 stars
- **Communication Effectiveness:** >90% delivery rate

---

## Decisions Required

### 1. Electronic Signature Provider
**Options:** DocuSign (premium), Adobe Sign (mid-tier), HelloSign (budget)
**Timeline:** Decision needed by Week 1 of implementation
**Impact:** Affects Phase 3 (Contract Management)

### 2. WhatsApp Business API Provider
**Options:** Twilio (robust), MessageBird (cost-effective), Meta Cloud API (official)
**Timeline:** Decision needed by Week 4
**Impact:** Affects Phase 2 (Automated Reminders)

### 3. CIE/SODECI Integration Approach
**Options:** API integration (if available) vs. Manual tracking
**Timeline:** Research needed before Phase 4
**Impact:** Affects Phase 4 (Exit Process)

### 4. Social Media Platform Priority
**Options:** Facebook Lead Ads (volume), Instagram (engagement), LinkedIn (quality)
**Timeline:** Decision needed by Week 16
**Impact:** Affects Phase 6 (Lead Generation)

---

## Next Steps

### Immediate Actions (This Week)
1. **Stakeholder Review:** Schedule presentation with product owners, legal, and operations teams
2. **Legal Compliance Check:** Validate e-signature and data privacy requirements for Côte d'Ivoire
3. **Resource Planning:** Identify backend, frontend, and DevOps team availability

### Short-Term Actions (Next 2 Weeks)
1. **Vendor Research:** Obtain quotes from e-signature and messaging providers
2. **User Interviews:** Conduct 5-10 interviews with renters and agency staff for validation
3. **Prototype Development:** Build Phase 1 proof-of-concept for visit tracking

### Medium-Term Actions (Next 4 Weeks)
1. **Phase 1 Kickoff:** Begin foundation work (domain models, basic UI)
2. **User Acceptance Testing:** Test prototypes with real users
3. **Phase 2 Planning:** Finalize messaging provider contracts

---

## Supporting Documents

- **Specification:** [docs/specifications/000-MAAGI_SPECIFICATIONS-v2.md](../../specifications/000-MAAGI_SPECIFICATIONS-v2.md)
- **Current Architecture:** [docs/architecture/system-tenant-and-role-architecture.md](../../architecture/system-tenant-and-role-architecture.md)
- **Deployment Docs:** [docs/deployment/component-based-deployment.md](../../deployment/component-based-deployment.md)

---

## Questions or Feedback?

Contact the development team:
- **Product Owner:** [Name] - product@maagi.com
- **Tech Lead:** [Name] - tech@maagi.com
- **Project Manager:** [Name] - pm@maagi.com

---

**Proposal Version:** 1.0
**Last Updated:** 2025-11-09
**Next Review:** 2025-11-16
