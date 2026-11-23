# Platform Admin Dashboard - Self-Registration Design

**Date:** September 30, 2025
**Status:** Design Proposal
**Version:** 2.0
**Supersedes:** Original Express Tenant Creation Design

## Executive Summary

This document outlines the **complete redesign** of the Platform Administrator dashboard to support **agency self-registration**. The original design assumed Platform Admin initiates all tenant creation. With self-registration, the role shifts from **proactive provisioning** to **reactive approval and governance**.

**Key Changes:**
- Registration Request Queue → Approval Workflow
- Express Creation → Self-Service + Admin Override
- Lifecycle Management → Onboarding → Active → Offboarding
- Security Oversight → Custom Role Monitoring + Compliance

---

## Design Principles

### 1. **Approval-First Mindset**
Platform Admin reviews and approves rather than creates. Interface optimized for rapid decision-making with AI-assisted verification.

### 2. **Progressive Trust**
- Auto-approve low-risk registrations (>90% verification score)
- Manual review for moderate-risk (60-89%)
- Reject high-risk (<60%) with option for appeals

### 3. **Lifecycle Visibility**
Track tenant journey from registration → approval → provisioning → onboarding → active → offboarding.

### 4. **Security-Centric**
Continuous monitoring of tenant-created custom roles and cross-tenant permission escalation.

---

## Information Architecture

### **Updated Navigation Structure**

```
┌─ MAAGI Platform Administration ────────────────────────────────────────┐
│                                                                         │
│ 🎯 REGISTRATION CENTER (NEW)                    [🔔 12 Pending]       │
│ ┌───────────────────────────────────────────────────────────────────┐ │
│ │ 📋 Pending Registrations (12)                                     │ │
│ │ ✅ Auto-Verified (8)                                              │ │
│ │ 🔍 Manual Review (3)                                              │ │
│ │ ⏰ Provisioning (2)                                               │ │
│ └───────────────────────────────────────────────────────────────────┘ │
│                                                                         │
│ 🏢 TENANT OPERATIONS CENTER                     [47 Active]            │
│ ┌───────────────────────────────────────────────────────────────────┐ │
│ │ Active Tenants: 47       🟢 Healthy: 42    🟡 Warning: 4          │ │
│ │ Users: 1,247             Response: 145ms   Uptime: 99.94%         │ │
│ └───────────────────────────────────────────────────────────────────┘ │
│                                                                         │
│ ├─ Tenant Overview                                                     │
│ ├─ Health Monitoring                                                   │
│ ├─ Bulk Operations                                                     │
│ └─ Advanced Filters                                                    │
│                                                                         │
│ 🚪 OFFBOARDING CENTER (NEW)                     [3 Scheduled]          │
│ ├─ Active Offboarding (3)                                             │
│ ├─ Completed This Month (7)                                           │
│ └─ Scheduled Future (5)                                                │
│                                                                         │
│ 🛡️ SECURITY & COMPLIANCE (NEW)                  [⚠️ 2 Alerts]         │
│ ├─ Custom Role Monitoring                                             │
│ ├─ Permission Analysis                                                 │
│ ├─ Compliance Dashboard                                                │
│ └─ Security Alerts                                                     │
│                                                                         │
│ 📊 SYSTEM ANALYTICS                                                    │
│ ├─ Platform Health                                                     │
│ ├─ Usage Trends                                                        │
│ └─ Performance Metrics                                                 │
│                                                                         │
│ ⚙️ SYSTEM ADMINISTRATION                                               │
│ ├─ Platform Configuration                                              │
│ ├─ User Management                                                     │
│ └─ Audit Trail                                                         │
│                                                                         │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## Registration Center Design

### **Main Registration Queue Interface**

```
┌─ Registration Center ──────────────────────────────────────────────────┐
│ 📋 Tenant Registration Requests                      [🔄 Auto-Refresh] │
├────────────────────────────────────────────────────────────────────────┤
│                                                                         │
│ ┌─ Quick Stats ─────────────────────────────────────────────────────┐ │
│ │ 📥 Total Pending: 12    ✅ Approved Today: 5    ❌ Rejected: 2    │ │
│ │ ⚡ Avg Review Time: 8 min    🤖 Auto-Approval Rate: 67%          │ │
│ └───────────────────────────────────────────────────────────────────┘ │
│                                                                         │
│ ┌─ Filters & Actions ───────────────────────────────────────────────┐ │
│ │ Status: [All ▼] [Auto-Verified ▼] [Manual Review ▼] [Rejected ▼] │ │
│ │ Sort by: [Verification Score ▼] [Date ▼] [Risk Level ▼]          │ │
│ │                                                                    │ │
│ │ [🔍 Search]  [⚙️ Bulk Actions (3 selected)]  [📊 Export Queue]   │ │
│ └───────────────────────────────────────────────────────────────────┘ │
│                                                                         │
│ ┌─ HIGH PRIORITY: Auto-Verified (Ready for Quick Approval) ─────────┐ │
│ │                                                                    │ │
│ │  ┌────────────────────────────────────────────────────────────┐  │ │
│ │  │ 🏢 Metro Real Estate Services              [Score: 92%]    │  │ │
│ │  │ 📧 john.smith@metrorealestate.com         🟢 High Trust    │  │ │
│ │  │ 📅 Submitted: 2 hours ago                 Plan: Pro        │  │ │
│ │  │                                                             │  │ │
│ │  │ ✅ Verification Checks (5/5 passed):                       │  │ │
│ │  │   ✅ Email domain verified (metrorealestate.com)           │  │ │
│ │  │   ✅ Business registration found (TX #12345678)            │  │ │
│ │  │   ✅ Tax ID validated (EIN: 12-3456789)                    │  │ │
│ │  │   ✅ Address verified (123 Main St, Dallas, TX)            │  │ │
│ │  │   ✅ No fraud indicators detected                          │  │ │
│ │  │                                                             │  │ │
│ │  │ [🔍 Review Details] [✅ Approve] [⏸️ More Info] [❌ Reject] │  │ │
│ │  └────────────────────────────────────────────────────────────┘  │ │
│ │                                                                    │ │
│ │  ┌────────────────────────────────────────────────────────────┐  │ │
│ │  │ 🏢 Skyline Property Management             [Score: 88%]    │  │ │
│ │  │ 📧 sarah.jones@skylineprop.com            🟢 High Trust    │  │ │
│ │  │ 📅 Submitted: 4 hours ago                 Plan: Enterprise │  │ │
│ │  │                                                             │  │ │
│ │  │ ✅ Verification Checks (5/5 passed)                        │  │ │
│ │  │ [🔍 Review Details] [✅ Approve] [⏸️ More Info] [❌ Reject] │  │ │
│ │  └────────────────────────────────────────────────────────────┘  │ │
│ │                                                                    │ │
│ │  [Show 6 more auto-verified requests]                             │ │
│ └────────────────────────────────────────────────────────────────────┘ │
│                                                                         │
│ ┌─ NEEDS REVIEW: Manual Verification Required ──────────────────────┐ │
│ │                                                                    │ │
│ │  ┌────────────────────────────────────────────────────────────┐  │ │
│ │  │ 🏢 Urban Homes LLC                         [Score: 67%]    │  │ │
│ │  │ 📧 contact@urbanhomes.biz                 🟡 Medium Risk   │  │ │
│ │  │ 📅 Submitted: 1 day ago                   Plan: Starter    │  │ │
│ │  │                                                             │  │ │
│ │  │ ⚠️ Verification Issues (3/5 passed):                       │  │ │
│ │  │   ✅ Email domain verified                                 │  │ │
│ │  │   ❌ Business registration not found                       │  │ │
│ │  │   ❌ Tax ID not provided                                   │  │ │
│ │  │   ✅ Address verified                                      │  │ │
│ │  │   ⚠️  Domain age < 1 year (potential red flag)            │  │ │
│ │  │                                                             │  │ │
│ │  │ [🔍 Full Review] [⏸️ Request Documents] [❌ Reject]        │  │ │
│ │  └────────────────────────────────────────────────────────────┘  │ │
│ │                                                                    │ │
│ │  [Show 2 more requests needing review]                            │ │
│ └────────────────────────────────────────────────────────────────────┘ │
│                                                                         │
└─────────────────────────────────────────────────────────────────────────┘
```

---

### **Registration Detail Review Modal**

```
┌─ Registration Review: Metro Real Estate Services ──────────────────────┐
│ [✅ Approve] [⏸️ Request More Info] [❌ Reject] [💬 Add Notes]    [✕] │
├────────────────────────────────────────────────────────────────────────┤
│                                                                         │
│ ┌─ Applicant Information ────────────────────────────────────────────┐ │
│ │ Organization: Metro Real Estate Services                          │ │
│ │ Business Type: Real Estate Agency                                 │ │
│ │ Contact: John Smith (john.smith@metrorealestate.com)             │ │
│ │ Phone: +1 (214) 555-0123                                          │ │
│ │ Address: 123 Main Street, Suite 500, Dallas, TX 75201            │ │
│ │ Requested Plan: Professional ($199/month)                         │ │
│ │ Requested Users: 50 licenses                                      │ │
│ └───────────────────────────────────────────────────────────────────┘ │
│                                                                         │
│ ┌─ AI Verification Analysis ────────────────────────────────────────┐ │
│ │ Overall Score: 92% 🟢 HIGH CONFIDENCE                             │ │
│ │                                                                    │ │
│ │ Email Verification: ✅ PASSED                                     │ │
│ │   • Domain: metrorealestate.com (active 8 years)                 │ │
│ │   • MX records valid                                              │ │
│ │   • No spam/fraud history found                                   │ │
│ │                                                                    │ │
│ │ Business Registration: ✅ VERIFIED                                │ │
│ │   • State: Texas                                                  │ │
│ │   • Registration #: 12345678                                      │ │
│ │   • Status: Active, Good Standing                                 │ │
│ │   • Registered: March 15, 2017                                    │ │
│ │   • Type: Limited Liability Company                               │ │
│ │                                                                    │ │
│ │ Tax Identification: ✅ VALIDATED                                  │ │
│ │   • EIN: 12-3456789                                               │ │
│ │   • Status: Active                                                │ │
│ │   • Issued: March 2017                                            │ │
│ │                                                                    │ │
│ │ Address Verification: ✅ CONFIRMED                                │ │
│ │   • USPS validated                                                │ │
│ │   • Commercial property                                           │ │
│ │   • No red flags                                                  │ │
│ │                                                                    │ │
│ │ Fraud Check: ✅ CLEAN                                             │ │
│ │   • No known fraud patterns                                       │ │
│ │   • Email not on blacklists                                       │ │
│ │   • IP reputation: Good                                           │ │
│ │   • Device fingerprint: Normal                                    │ │
│ └───────────────────────────────────────────────────────────────────┘ │
│                                                                         │
│ ┌─ Uploaded Documents (3) ───────────────────────────────────────────┐ │
│ │ 📄 Business_Registration_TX.pdf      (512 KB)  [👁️ View]         │ │
│ │ 📄 EIN_Letter_IRS.pdf                (256 KB)  [👁️ View]         │ │
│ │ 📄 Proof_of_Address_Lease.pdf        (1.2 MB)  [👁️ View]         │ │
│ └───────────────────────────────────────────────────────────────────┘ │
│                                                                         │
│ ┌─ Recommended Action ───────────────────────────────────────────────┐ │
│ │ 🤖 AI Recommendation: APPROVE                                      │ │
│ │                                                                    │ │
│ │ Reasoning:                                                         │ │
│ │ • All verification checks passed with high confidence             │ │
│ │ • Business history shows 8+ years of operation                    │ │
│ │ • Documents are authentic and up-to-date                          │ │
│ │ • No fraud indicators detected                                    │ │
│ │ • Requested plan matches business size (50 users)                 │ │
│ │                                                                    │ │
│ │ Confidence: 92% (Very High)                                        │ │
│ └───────────────────────────────────────────────────────────────────┘ │
│                                                                         │
│ ┌─ Admin Notes (Internal) ───────────────────────────────────────────┐ │
│ │ [Text area for internal notes]                                    │ │
│ │                                                                    │ │
│ │ Previous Notes: None                                               │ │
│ └───────────────────────────────────────────────────────────────────┘ │
│                                                                         │
│ ┌─ Decision Options ─────────────────────────────────────────────────┐ │
│ │                                                                    │ │
│ │ ✅ Approve Registration                                           │ │
│ │    • Immediate provisioning (estimated: 3-5 minutes)              │ │
│ │    • Welcome email sent automatically                             │ │
│ │    • Admin user created with credentials                          │ │
│ │                                                                    │ │
│ │ ⏸️ Request Additional Information                                 │ │
│ │    [Specify what documents/info needed]                           │ │
│ │    • Applicant notified via email                                 │ │
│ │    • Request held for 7 days before auto-rejection                │ │
│ │                                                                    │ │
│ │ ❌ Reject Registration                                            │ │
│ │    [Required: Rejection reason]                                   │ │
│ │    • Applicant notified with reason                               │ │
│ │    • Option to reapply in 30 days                                 │ │
│ │                                                                    │ │
│ │ [🔙 Back to Queue]  [✅ Approve & Provision]  [💬 Add Note First] │ │
│ └───────────────────────────────────────────────────────────────────┘ │
│                                                                         │
└─────────────────────────────────────────────────────────────────────────┘
```

---

### **Auto-Approval Configuration**

```
┌─ Auto-Approval Rules Configuration ────────────────────────────────────┐
│ ⚙️ Registration Auto-Approval Settings              [💾 Save Changes] │
├────────────────────────────────────────────────────────────────────────┤
│                                                                         │
│ ☑ Enable Auto-Approval                                                 │
│   Automatically approve registrations meeting criteria below           │
│                                                                         │
│ ┌─ Verification Score Threshold ─────────────────────────────────────┐ │
│ │ Minimum score for auto-approval: [90]%                             │ │
│ │                                                                     │ │
│ │ Score Calculation Weights:                                          │ │
│ │ • Email Verification:       [20]%                                   │ │
│ │ • Business Registration:    [30]%                                   │ │
│ │ • Tax ID Validation:        [25]%                                   │ │
│ │ • Address Verification:     [15]%                                   │ │
│ │ • Fraud Check:              [10]%                                   │ │
│ │                              ─────                                   │ │
│ │                              100%                                    │ │
│ └─────────────────────────────────────────────────────────────────────┘ │
│                                                                         │
│ ┌─ Required Verification Checks ─────────────────────────────────────┐ │
│ │ ☑ Email domain must be verified                                    │ │
│ │ ☑ Business registration must be found                              │ │
│ │ ☐ Tax ID must be validated (optional)                              │ │
│ │ ☑ No fraud indicators detected                                     │ │
│ │ ☐ Minimum domain age: [1] year(s)                                  │ │
│ └─────────────────────────────────────────────────────────────────────┘ │
│                                                                         │
│ ┌─ Automatic Reject Criteria ────────────────────────────────────────┐ │
│ │ ☑ Verification score below 40%                                     │ │
│ │ ☑ Email on spam/fraud blacklist                                    │ │
│ │ ☑ Business registration shows "Dissolved" status                   │ │
│ │ ☑ Multiple failed registration attempts (>3)                       │ │
│ └─────────────────────────────────────────────────────────────────────┘ │
│                                                                         │
│ ┌─ Plan-Specific Rules ──────────────────────────────────────────────┐ │
│ │ Starter Plan:   Auto-approve if score ≥ [85]%                      │ │
│ │ Pro Plan:       Auto-approve if score ≥ [90]%                      │ │
│ │ Enterprise:     Always require manual review ☑                     │ │
│ └─────────────────────────────────────────────────────────────────────┘ │
│                                                                         │
│ ┌─ Notifications ────────────────────────────────────────────────────┐ │
│ │ ☑ Notify Platform Admin of all auto-approvals                      │ │
│ │ ☑ Send daily summary of auto-approved registrations                │ │
│ │ ☑ Alert on unusual patterns (e.g., 5+ approvals same domain)       │ │
│ └─────────────────────────────────────────────────────────────────────┘ │
│                                                                         │
│ ┌─ Safety Controls ──────────────────────────────────────────────────┐ │
│ │ Maximum auto-approvals per day: [10]                                │ │
│ │ Require admin review after reaching limit ☑                         │ │
│ │                                                                     │ │
│ │ ☑ Enable audit trail for all auto-approval decisions               │ │
│ │ ☑ Allow admin override/review within 24 hours                      │ │
│ └─────────────────────────────────────────────────────────────────────┘ │
│                                                                         │
│ [🔙 Cancel]  [⚙️ Test Rules]  [💾 Save & Apply]                       │
│                                                                         │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## Tenant Onboarding Tracking

### **Post-Approval Provisioning Dashboard**

```
┌─ Tenant Provisioning Status ───────────────────────────────────────────┐
│ 🔄 Active Provisioning (2)                           [🔄 Auto-Refresh] │
├────────────────────────────────────────────────────────────────────────┤
│                                                                         │
│ ┌─ Metro Real Estate Services ───────────────────────────────────────┐ │
│ │ Status: Provisioning (Step 3 of 7)                Progress: 43%   │ │
│ │ Started: 3 minutes ago                             ETA: 2 minutes  │ │
│ │                                                                    │ │
│ │ ✅ 1. Tenant record created                       (5 seconds)     │ │
│ │ ✅ 2. Database schema provisioned                 (45 seconds)    │ │
│ │ 🔄 3. Default roles configured                    (in progress)   │ │
│ │ ⏳ 4. Admin user account created                  (pending)       │ │
│ │ ⏳ 5. Email templates customized                  (pending)       │ │
│ │ ⏳ 6. Welcome email sent                          (pending)       │ │
│ │ ⏳ 7. Onboarding tasks generated                  (pending)       │ │
│ │                                                                    │ │
│ │ [📋 View Logs] [⚠️ Retry Failed Step] [🚫 Cancel Provisioning]   │ │
│ └────────────────────────────────────────────────────────────────────┘ │
│                                                                         │
│ ┌─ Skyline Property Management ──────────────────────────────────────┐ │
│ │ Status: Onboarding (Step 5 of 7)                 Progress: 71%   │ │
│ │ Started: 12 minutes ago                           ETA: 1 minute   │ │
│ │                                                                    │ │
│ │ ✅ All provisioning steps complete                               │ │
│ │ 🔄 5. Email templates customized                  (in progress)   │ │
│ │ ⏳ 6. Welcome email sent                          (pending)       │ │
│ │ ⏳ 7. Onboarding tasks generated                  (pending)       │ │
│ │                                                                    │ │
│ │ [📋 View Logs] [🚀 Complete & Activate]                           │ │
│ └────────────────────────────────────────────────────────────────────┘ │
│                                                                         │
└─────────────────────────────────────────────────────────────────────────┘

┌─ Recently Activated (Last 24 Hours) ───────────────────────────────────┐
│                                                                         │
│ ┌─ Urban Properties LLC ──────────────────────────────────────────────┐│
│ │ ✅ Activated: 2 hours ago                   Onboarding: 15% complete││
│ │                                                                      ││
│ │ Onboarding Checklist:                                                ││
│ │ ✅ Admin logged in (2 hours ago)                                     ││
│ │ ✅ Dashboard tour started                                            ││
│ │ ⏳ First property added                                              ││
│ │ ⏳ Team members invited                                              ││
│ │ ⏳ Payment method configured                                         ││
│ │ ⏳ Subscription activated                                            ││
│ │                                                                      ││
│ │ [📧 Send Reminder] [👁️ View Dashboard] [📊 Onboarding Progress]    ││
│ └──────────────────────────────────────────────────────────────────────┘│
│                                                                         │
│ [Show 4 more recently activated tenants]                               │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## Tenant Offboarding Workflow

### **Offboarding Center Interface**

```
┌─ Tenant Offboarding Center ────────────────────────────────────────────┐
│ 🚪 Active & Scheduled Offboarding                     [+ New Offboard] │
├────────────────────────────────────────────────────────────────────────┤
│                                                                         │
│ ┌─ Status Overview ──────────────────────────────────────────────────┐ │
│ │ 🔄 In Progress: 3        📅 Scheduled: 5        ✅ Completed: 7     │ │
│ │ This Month                                                          │ │
│ └─────────────────────────────────────────────────────────────────────┘ │
│                                                                         │
│ ┌─ ACTIVE OFFBOARDING ───────────────────────────────────────────────┐ │
│ │                                                                     │ │
│ │  ┌──────────────────────────────────────────────────────────────┐ │ │
│ │  │ 🏢 Coastal Property Management                               │ │ │
│ │  │ Type: Soft Deactivation (30-day grace period)                │ │ │
│ │  │ Scheduled: October 15, 2025                                  │ │ │
│ │  │ Progress: 65%                                                │ │ │
│ │  │                                                              │ │ │
│ │  │ ✅ User notifications sent (45/45)                           │ │ │
│ │  │ ✅ Data export completed (2.3 GB)                            │ │ │
│ │  │ ✅ Final invoice generated ($1,234.56)                       │ │ │
│ │  │ 🔄 Access suspended (in 2 days)                             │ │ │
│ │  │ ⏳ Data retention configured (90 days)                       │ │ │
│ │  │ ⏳ Final audit report                                        │ │ │
│ │  │                                                              │ │ │
│ │  │ Reason: Customer requested migration to another platform    │ │ │
│ │  │                                                              │ │ │
│ │  │ [📋 View Details] [✏️ Edit Schedule] [⏸️ Pause] [❌ Cancel]  │ │ │
│ │  └──────────────────────────────────────────────────────────────┘ │ │
│ │                                                                     │ │
│ │  [Show 2 more active offboarding processes]                        │ │
│ └─────────────────────────────────────────────────────────────────────┘ │
│                                                                         │
│ ┌─ SCHEDULED FOR FUTURE ─────────────────────────────────────────────┐ │
│ │                                                                     │ │
│ │  • ABC Realty - Scheduled: Nov 1, 2025 (Soft) - Trial expired     │ │
│ │  • XYZ Management - Scheduled: Nov 5, 2025 (Hard) - Non-payment   │ │
│ │  • Prime Estate - Scheduled: Dec 1, 2025 (Soft) - Downsizing      │ │
│ │                                                                     │ │
│ │  [📅 View Calendar] [📊 Export Schedule]                           │ │
│ └─────────────────────────────────────────────────────────────────────┘ │
│                                                                         │
└─────────────────────────────────────────────────────────────────────────┘
```

---

### **Offboarding Wizard** (Continues in Part 2...)

---
**Document continues in:** `02-SELF-REGISTRATION-DESIGN-PART2.md`
