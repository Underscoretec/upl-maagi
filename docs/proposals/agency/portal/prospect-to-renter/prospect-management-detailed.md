# Prospect Management: Comprehensive Onboarding & Visit Workflow

**Date:** 2025-11-09
**Status:** Shipped — code-verified 2026-08-08 (see docs/BACKLOG.md §B).
**Focus:** Complete prospect journey from first contact to lease signing

---

## Revision History

| Date | Change |
|------|--------|
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Detailed Design Proposal"). Evidence: prospect_service.go:467 ConvertToRenter + POST /:id/convert-to-renter. Tracked in docs/BACKLOG.md §B. |

## Table of Contents

1. [Overview](#overview)
2. [Access Control & Permissions](#access-control--permissions)
3. [Prospect Lifecycle](#prospect-lifecycle)
4. [First Contact & Initial Screening](#first-contact--initial-screening)
5. [Property Visit Management](#property-visit-management)
6. [Multi-Staff Scheduling & Coordination](#multi-staff-scheduling--coordination)
7. [Visit Feedback & Preference Analysis](#visit-feedback--preference-analysis)
8. [Application & Vetting Integration](#application--vetting-integration)
9. [Prospect Dashboard & Analytics](#prospect-dashboard--analytics)
10. [Mobile Experience](#mobile-experience)
11. [Technical Architecture](#technical-architecture)
12. [Implementation Roadmap](#implementation-roadmap)

---

## Overview

The prospect management system bridges the gap between lead generation and lease signing. Currently, MAAGI has strong vetting and lease management capabilities, but lacks structured workflows for:
- **First contact tracking** and source attribution
- **Property visit scheduling** and coordination
- **Prospect feedback collection** and preference analysis
- **Conversion optimization** through data-driven insights

This document expands on these critical missing pieces with detailed UI/UX designs and workflows.

---

## Access Control & Permissions

### IMPORTANT: Prospect Access Model

**Prospects do NOT have portal access until they become renters.** All prospect-facing features are delivered via:
- **Public web forms** (embedded links, no authentication required)
- **WhatsApp/SMS links** (time-limited, tokenized URLs)
- **Email links** (magic links with temporary tokens)

### Access Levels

#### 1. **Agency Staff (Internal Portal)**
**Who:** Property managers, agents, admin staff
**Access:** Full agency dashboard with all features
**Authentication:** Standard login (email/password + 2FA)

**Features Available:**
- ✅ Lead capture and prospect management
- ✅ Visit scheduling calendar (all staff)
- ✅ Prospect timeline and notes
- ✅ Property matching and recommendations
- ✅ Application review and vetting
- ✅ Analytics and reporting
- ✅ Staff performance dashboards

**URL Pattern:** `https://app.maagi.com/agency/*`

---

#### 2. **Prospects (No Portal Access)**
**Who:** Leads and applicants (before becoming renters)
**Access:** Limited, temporary, tokenized access only
**Authentication:** None (public) or magic links (tokenized)

**Features Available:**
- ✅ **Property browsing** (public website, no login)
- ✅ **Visit feedback form** (WhatsApp/Email magic link, 24-hour expiration)
- ✅ **Visit confirmation** (WhatsApp/Email/SMS with calendar invite)
- ✅ **Application submission** (public form or magic link)
- ✅ **Application status tracking** (magic link sent after submission)
- ❌ **NO dashboard access**
- ❌ **NO property comparison tool** (available only after becoming renter)
- ❌ **NO visit history view** (agency internal only)

**URL Pattern:**
- Public: `https://maagi.com/properties` (no auth)
- Magic Links: `https://app.maagi.com/public/feedback/{token}` (temporary)
- Status Tracking: `https://app.maagi.com/public/application/{token}/status` (temporary)

**Token Characteristics:**
- Generated when visit scheduled or application submitted
- 24-48 hour expiration
- Single-use or limited-use (e.g., 3 views max)
- Tied to prospect ID + specific resource (visit, application)

---

#### 3. **Applicants (Vetting in Progress)**
**Who:** Prospects who have submitted applications
**Access:** Application status tracking via magic link
**Authentication:** Magic link sent via email/WhatsApp

**Features Available:**
- ✅ **Application status tracking** (read-only, real-time updates)
- ✅ **Document upload** (if additional documents requested)
- ✅ **Interview scheduling confirmation** (respond to interview invite)
- ❌ **NO property browsing** (assumed they've chosen property)
- ❌ **NO dashboard access**

**URL Pattern:** `https://app.maagi.com/public/application/{token}/status`

---

#### 4. **Approved Prospects (Pre-Lease)**
**Who:** Prospects approved but haven't signed lease yet
**Access:** Contract review and signature via magic link
**Authentication:** DocuSign/Adobe Sign embedded auth

**Features Available:**
- ✅ **Contract review** (e-signature platform)
- ✅ **Proforma invoice viewing** (payment link)
- ✅ **Payment processing** (mobile money, bank transfer)
- ❌ **NO portal access yet** (granted upon lease activation)

**URL Pattern:** E-signature platform URL (DocuSign, Adobe Sign)

---

#### 5. **Renters (Portal Access Granted)**
**Who:** Active tenants with signed leases
**Access:** Full renter portal
**Authentication:** Standard login (email/password + 2FA)

**Features Available:**
- ✅ **Full renter dashboard**
- ✅ **Lease management**
- ✅ **Payment history**
- ✅ **Maintenance requests**
- ✅ **Document center**
- ✅ **Communication with agency**
- ✅ **Visit history** (now visible for reference)
- ✅ **Property comparison** (for future moves)

**URL Pattern:** `https://app.maagi.com/renter/*`

**Account Creation Trigger:** Automatically when lease status changes to `active`

---

### Access Transition Flow

```
┌────────────────────────────────────────────────────────────────┐
│                   PROSPECT ACCESS PROGRESSION                  │
├────────────────────────────────────────────────────────────────┤
│                                                                 │
│  Lead                                                          │
│  └─> Public website browsing (no auth)                        │
│      WhatsApp messages with property links                    │
│                                                                 │
│  ↓ Schedule visit                                             │
│                                                                 │
│  Viewing                                                       │
│  └─> Visit confirmation (WhatsApp/Email/SMS)                  │
│      Magic link for feedback form (24h expiration)            │
│      Property details via WhatsApp                            │
│                                                                 │
│  ↓ Submit application                                         │
│                                                                 │
│  Applicant                                                     │
│  └─> Magic link for application status (48h expiration)       │
│      Document upload link (if needed)                         │
│      Interview invite link                                    │
│                                                                 │
│  ↓ Application approved                                       │
│                                                                 │
│  Approved                                                      │
│  └─> E-signature link (DocuSign/Adobe Sign)                   │
│      Proforma invoice link                                    │
│      Payment link                                             │
│                                                                 │
│  ↓ Lease signed & activated                                   │
│                                                                 │
│  Renter ⭐                                                     │
│  └─> FULL PORTAL ACCESS GRANTED                               │
│      Account created automatically                            │
│      Welcome email with login credentials                     │
│      All historical data visible (visits, application)        │
│                                                                 │
└────────────────────────────────────────────────────────────────┘
```

---

### Updated Interface Labels

All prospect-facing interfaces will be clearly labeled:

- ❌ **Wrong:** "Prospect Portal" (implies authentication)
- ✅ **Correct:** "Property Visit Feedback" (public form)
- ✅ **Correct:** "Application Status - John Doe" (personalized, no login)
- ✅ **Correct:** "Welcome to MAAGI Renter Portal" (after lease activation)

---

### Security & Privacy

#### Magic Link Implementation
```typescript
// Backend: Generate magic link
const token = generateSecureToken({
  prospect_id: prospect.id,
  resource_type: 'visit_feedback', // or 'application_status'
  resource_id: visit.id,
  expires_at: Date.now() + (24 * 60 * 60 * 1000), // 24 hours
  max_uses: 3, // Optional: limit number of accesses
  ip_restriction: request.ip, // Optional: tie to IP
})

// URL: https://app.maagi.com/public/feedback/{token}
```

#### Token Validation
```typescript
// Backend: Validate magic link
const validateToken = (token: string): TokenPayload => {
  const payload = decryptToken(token)

  // Check expiration
  if (Date.now() > payload.expires_at) {
    throw new Error('Link expired. Please contact agency for new link.')
  }

  // Check usage limit
  if (payload.uses >= payload.max_uses) {
    throw new Error('Link usage limit exceeded.')
  }

  // Increment usage counter
  incrementTokenUsage(token)

  return payload
}
```

#### Data Visibility Rules
- Prospects can only see their own data (scoped by token)
- No cross-prospect data leakage
- Agency staff see all prospects in their tenant
- Audit logging for all magic link access

---

### Why This Model?

**Benefits:**
1. **No Account Sprawl:** Don't create accounts for prospects who may not convert
2. **Reduced Friction:** No password creation, no login required for simple tasks
3. **Better UX:** WhatsApp-first experience (preferred in Côte d'Ivoire)
4. **Security:** Time-limited, single-purpose access
5. **Clean Transition:** Seamless upgrade to full portal when lease activates

**Conversion Rate Impact:**
- Industry data shows 30% drop-off when account creation required upfront
- Magic links have 85%+ engagement rate vs. 45% for email/password
- WhatsApp links have 95%+ open rate vs. 20% for email

---

## Prospect Lifecycle

### Current State Machine (Existing)

```
prospect → applicant → in_vetting → approved → renter
     ↓                                  ↓
  rejected                         rejected
```

**Existing States:**
- `prospect` - Initial contact, browsing properties
- `applicant` - Submitted application with documents
- `in_vetting` - Undergoing 7-step vetting process
- `approved` - Vetting passed, ready for lease
- `renter` - Active lease signed
- `rejected` - Failed vetting or application rejected

### Enhanced State Machine (Proposed)

```
lead → contacted → viewing → interested → applicant → in_vetting → approved → renter
  ↓        ↓          ↓          ↓            ↓           ↓
lost   not_interested  lost   not_interested rejected  rejected
```

**New States:**
- `lead` - Initial contact received (social media, website, referral, walk-in)
- `contacted` - First follow-up made by agency
- `viewing` - Scheduled or completed property visits
- `interested` - Expressed interest after visits, ready to apply
- *Then existing states: applicant → in_vetting → approved → renter*

**New Transition Events:**
- `LeadCaptured` - First contact recorded
- `FirstContactMade` - Agency reached out
- `VisitScheduled` - Visit appointment booked
- `VisitCompleted` - Visit finished with feedback
- `InterestExpressed` - Prospect wants to proceed
- `ApplicationStarted` - Prospect begins application
- *Then existing events for vetting and lease*

---

## First Contact & Initial Screening

### 1. Lead Capture Interface

**Purpose:** Record first contact from any source with complete attribution

```
┌─────────────────────────────────────────────────────────────┐
│  📝 New Prospect / Lead Capture           [Agency Dashboard] │
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  👤 Contact Information                      [Required]      │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  First Name: [_____________________]  *Required      │   │
│  │  Last Name:  [_____________________]  *Required      │   │
│  │  Email:      [_____________________]  *Required      │   │
│  │  Phone:      [+225 __ __ __ __ __]   *Required      │   │
│  │  WhatsApp:   [Same as phone ☑] [+225 __ __ __ __ __]│   │
│  │                                                        │   │
│  │  Preferred Language: ● French  ○ English             │   │
│  │  Preferred Contact: ☑ WhatsApp ☑ Phone ☐ Email      │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📊 Lead Source Attribution                  [Required]      │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Source Category: [Select source ▼]                  │   │
│  │  ● Social Media                                       │   │
│  │  ○ Website Form                                       │   │
│  │  ○ Referral                                           │   │
│  │  ○ Walk-in                                            │   │
│  │  ○ Phone Call                                         │   │
│  │  ○ Email Inquiry                                      │   │
│  │  ○ Partner/Agency                                     │   │
│  │  ○ Other                                              │   │
│  │                                                        │   │
│  │  Specific Source: [Select platform ▼]                │   │
│  │  ● Facebook Ad Campaign                               │   │
│  │  ○ Facebook Organic Post                              │   │
│  │  ○ Instagram Story                                    │   │
│  │  ○ Instagram Post                                     │   │
│  │  ○ LinkedIn InMail                                    │   │
│  │  ○ Google Ads                                         │   │
│  │                                                        │   │
│  │  Campaign/Ad: [FB_2025_Q1_Cocody_Apartments]         │   │
│  │  Referrer: [________________________]  (if referral) │   │
│  │                                                        │   │
│  │  First Contact Date: [2025-11-09 ▼] [14:30 ▼]       │   │
│  │  Contact Channel: ● WhatsApp ○ Phone ○ Email ○ In-person│   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  🏠 Property Interests                       [Optional]      │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Looking for:                                         │   │
│  │  ☑ Apartment   ☐ House   ☐ Villa   ☐ Studio         │   │
│  │                                                        │   │
│  │  Preferred Locations:                                │   │
│  │  [+ Add Location]                                    │   │
│  │  • Cocody               [x Remove]                   │   │
│  │  • Plateau              [x Remove]                   │   │
│  │                                                        │   │
│  │  Budget Range (XOF/month):                           │   │
│  │  Min: [200,000] - Max: [400,000]                     │   │
│  │                                                        │   │
│  │  Bedrooms: [Any ▼]  Bathrooms: [Any ▼]              │   │
│  │  Move-in Date: [Flexible ▼] / [Pick Date]           │   │
│  │                                                        │   │
│  │  Special Requirements:                               │   │
│  │  ☐ Furnished  ☐ Parking  ☐ Security  ☐ Generator    │   │
│  │  ☐ Pool  ☐ Garden  ☐ Pets Allowed                   │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📝 Notes                                    [Optional]      │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Initial inquiry notes, specific questions, etc.     │   │
│  │  ________________________________________________     │   │
│  │  ________________________________________________     │   │
│  │  ________________________________________________     │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  🎯 Next Steps                               [Auto-suggested]│
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Recommended Actions:                                │   │
│  │  ☑ Send welcome WhatsApp message                     │   │
│  │  ☑ Send available properties matching criteria       │   │
│  │  ☐ Schedule follow-up call in 2 days                 │   │
│  │  ☐ Schedule property visit                           │   │
│  │                                                        │   │
│  │  Assigned To: [Auto-assign ▼] / [Select staff ▼]    │   │
│  │               • Marie Laurent (Property Manager)     │   │
│  │               • Sophie Koné (Senior Agent)           │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  [Cancel]  [Save as Lead]              [Save & Schedule Visit]│
└─────────────────────────────────────────────────────────────┘
```

**Key Features:**
1. **Comprehensive Contact Info:** Phone, WhatsApp, Email with preference tracking
2. **Source Attribution:** Multi-level tracking (category → platform → campaign)
3. **Property Preferences:** Detailed criteria for automatic matching
4. **Next Steps Automation:** Suggested actions based on source and preferences
5. **Staff Assignment:** Automatic round-robin or manual assignment

---

### 2. Automated Welcome Workflow

**Trigger:** New prospect created with source = social media

**WhatsApp Welcome Message (Auto-sent):**
```
┌─────────────────────────────────────────┐
│  MAAGI Real Estate                      │
│  Sent at 2:35 PM                        │
├─────────────────────────────────────────┤
│                                          │
│  Bonjour John! 👋                       │
│                                          │
│  Merci pour votre intérêt dans nos     │
│  propriétés à Cocody.                   │
│                                          │
│  Nous avons **5 appartements**          │
│  disponibles qui correspondent à vos    │
│  critères:                               │
│  • 2-3 chambres                         │
│  • Cocody/Plateau                       │
│  • 200,000 - 400,000 XOF/mois           │
│                                          │
│  [📱 Voir les propriétés]               │
│  [📅 Planifier une visite]              │
│  [💬 Parler à un agent]                 │
│                                          │
│  Cordialement,                          │
│  L'équipe MAAGI                         │
└─────────────────────────────────────────┘
```

**Email Welcome (Auto-sent):**
- Subject: "Bienvenue chez MAAGI - Vos propriétés sélectionnées"
- Personalized property list with photos
- Call-to-action buttons: Schedule Visit, Contact Agent, View More
- Agent contact information

---

### 3. Prospect Quick Profile View

**Purpose:** At-a-glance prospect overview for agency staff

```
┌─────────────────────────────────────────────────────────────┐
│  👤 John Doe                            [Status: Lead 🟡]   │
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  📊 Quick Stats                                              │
│  ┌────────────┬────────────┬────────────┬────────────┐      │
│  │ Lead Age   │ Visits     │ Properties │ Engagement │      │
│  │ 2 days     │ 0 scheduled│ 5 sent     │ High 🔥    │      │
│  └────────────┴────────────┴────────────┴────────────┘      │
│                                                               │
│  📞 Contact                                                  │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Phone: +225 07 12 34 56 78  [📞 Call] [💬 WhatsApp]│   │
│  │  Email: john.doe@email.com   [📧 Email]             │   │
│  │  Preferred: WhatsApp (French)                        │   │
│  │  Last Contact: Today at 2:35 PM (Welcome message)   │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  🏠 Looking For                                              │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Type: Apartment (2-3 bedrooms)                      │   │
│  │  Locations: Cocody, Plateau                          │   │
│  │  Budget: 200,000 - 400,000 XOF/month                 │   │
│  │  Move-in: Flexible (within 3 months)                 │   │
│  │  Requirements: Parking, Security                     │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📊 Source Attribution                                       │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Facebook Ad → Campaign: FB_2025_Q1_Cocody          │   │
│  │  First Contact: Nov 9, 2025 via WhatsApp            │   │
│  │  Assigned to: Marie Laurent                          │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  ⚡ Quick Actions                                            │
│  [📅 Schedule Visit] [📤 Send Properties] [💬 Message]      │
│  [☎️ Call] [📧 Email] [📝 Add Note] [👁️ View Full Profile]  │
└─────────────────────────────────────────────────────────────┘
```

---

## Property Visit Management

### 1. Visit Scheduling Calendar

**Purpose:** Coordinate property showings efficiently with staff availability

```
┌─────────────────────────────────────────────────────────────┐
│  📅 Visit Scheduler - November 2025     [Agency Dashboard]  │
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  [← Week 45] [Today] [Week 47 →]  [Month View] [Week View]  │
│                                                               │
│  ┌──────────────────────────────────────────────────────┐   │
│  │        Mon 11    Tue 12    Wed 13    Thu 14    Fri 15│   │
│  ├──────────────────────────────────────────────────────┤   │
│  │ 9:00   ─────     ─────     ─────     ─────     ───── │   │
│  │ 10:00  [John]    ─────     ─────     [Sarah]   ───── │   │
│  │        Cocody                         Plateau         │   │
│  │ 11:00  ─────     [Mike]    ─────     ─────     ───── │   │
│  │                  Marcory                              │   │
│  │ 12:00  ─────     ─────     ─────     ─────     ───── │   │
│  │ 13:00  ─────     ─────     ─────     ─────     ───── │   │
│  │ 14:00  ─────     ─────     [Emma]    ─────     [Tom] │   │
│  │                            Cocody              Yopougon│   │
│  │ 15:00  ─────     ─────     ─────     ─────     ───── │   │
│  │ 16:00  ─────     [Lisa]    ─────     ─────     ───── │   │
│  │                  Plateau                              │   │
│  │ 17:00  ─────     ─────     ─────     ─────     ───── │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📍 Today's Visits (Thursday, Nov 14)            [2 visits]  │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  10:00 AM - Sarah Johnson                            │   │
│  │  📍 3BR Apartment, Plateau                           │   │
│  │  👤 Assigned: Marie Laurent                          │   │
│  │  [View Details] [Reschedule] [Cancel] [Navigate 🗺️]  │   │
│  │                                                        │   │
│  │  ────────────────────────────────────────────────     │   │
│  │                                                        │   │
│  │  2:00 PM - Tom Wilson                                │   │
│  │  📍 2BR Villa, Yopougon                              │   │
│  │  👤 Assigned: Sophie Koné                            │   │
│  │  [View Details] [Reschedule] [Cancel] [Navigate 🗺️]  │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  [+ Schedule New Visit]                                      │
└─────────────────────────────────────────────────────────────┘
```

**Scheduling Features:**
- Week/Month view toggle
- Drag-and-drop rescheduling
- Staff availability blocking
- Property location clustering (optimize routes)
- Automatic conflict detection
- Integration with Google Calendar/Outlook

---

### 2. Visit Scheduling Wizard

**Purpose:** Guide through visit booking with smart suggestions

```
┌─────────────────────────────────────────────────────────────┐
│  📅 Schedule Property Visit                    [Step 1 of 4]│
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  👤 Select Prospect                                          │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  [Search prospect... 🔍]                             │   │
│  │                                                        │   │
│  │  Recent Prospects:                                   │   │
│  │  ● John Doe (Lead - 2 days old)                      │   │
│  │    Looking for: 2-3BR Apartment, Cocody              │   │
│  │    Contact: +225 07 12 34 56 78                      │   │
│  │                                                        │   │
│  │  ○ Sarah Johnson (Contacted - 5 days old)            │   │
│  │    Looking for: 3BR Apartment, Plateau               │   │
│  │    Contact: +225 05 98 76 54 32                      │   │
│  │                                                        │   │
│  │  ○ Mike Anderson (Viewing - 1 week old)              │   │
│  │    Looking for: Villa, Marcory                       │   │
│  │    Contact: +225 07 11 22 33 44                      │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  [Cancel]                                           [Next →] │
└─────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────┐
│  📅 Schedule Property Visit                    [Step 2 of 4]│
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  🏠 Select Property                                          │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Matching John's Criteria (5 properties):            │   │
│  │                                                        │   │
│  │  ● 3BR Modern Apartment - Cocody                     │   │
│  │    350,000 XOF/month • Available now                 │   │
│  │    [📷 Photos] Parking ✓ Security ✓                  │   │
│  │    Match Score: 95% 🔥                               │   │
│  │                                                        │   │
│  │  ○ 2BR Luxury Apartment - Cocody                     │   │
│  │    380,000 XOF/month • Available Dec 1               │   │
│  │    [📷 Photos] Parking ✓ Security ✓ Pool ✓          │   │
│  │    Match Score: 88%                                  │   │
│  │                                                        │   │
│  │  ○ 3BR Apartment - Plateau                           │   │
│  │    320,000 XOF/month • Available now                 │   │
│  │    [📷 Photos] Security ✓                            │   │
│  │    Match Score: 82%                                  │   │
│  │                                                        │   │
│  │  [+ Add Custom Property] [View All Properties]       │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  [← Back]                                           [Next →] │
└─────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────┐
│  📅 Schedule Property Visit                    [Step 3 of 4]│
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  🗓️ Select Date & Time                                      │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Prospect's Preferred Times:                         │   │
│  │  • Weekdays: Afternoons (after 2 PM)                 │   │
│  │  • Weekends: Mornings                                │   │
│  │                                                        │   │
│  │  ─────────────────────────────────────────────────   │   │
│  │                                                        │   │
│  │  📅 Date: [November 14, 2025 ▼]                      │   │
│  │                                                        │   │
│  │  ⏰ Available Time Slots:                            │   │
│  │                                                        │   │
│  │  Morning:                                            │   │
│  │  ○ 9:00 AM - 10:00 AM                                │   │
│  │  ○ 10:00 AM - 11:00 AM  (Marie - Conflict)          │   │
│  │  ○ 11:00 AM - 12:00 PM                               │   │
│  │                                                        │   │
│  │  Afternoon:  (Recommended ⭐)                        │   │
│  │  ● 2:00 PM - 3:00 PM    ✓ Available                 │   │
│  │  ○ 3:00 PM - 4:00 PM    ✓ Available                 │   │
│  │  ○ 4:00 PM - 5:00 PM    ✓ Available                 │   │
│  │                                                        │   │
│  │  Evening:                                            │   │
│  │  ○ 5:00 PM - 6:00 PM                                 │   │
│  │                                                        │   │
│  │  Duration: [1 hour ▼]                                │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  [← Back]                                           [Next →] │
└─────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────┐
│  📅 Schedule Property Visit                    [Step 4 of 4]│
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  👤 Assign Staff & Confirm                                   │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Assign To: [Auto-assign based on availability ▼]   │   │
│  │                                                        │   │
│  │  Recommended: Marie Laurent (Property Manager)       │   │
│  │  • Available at this time ✓                          │   │
│  │  • Familiar with Cocody area ✓                       │   │
│  │  • 4.8★ average rating                               │   │
│  │  • 15 successful conversions this month              │   │
│  │                                                        │   │
│  │  ○ Sophie Koné (Senior Agent)                        │   │
│  │    • Available at this time ✓                        │   │
│  │    • 4.9★ average rating                             │   │
│  │                                                        │   │
│  │  ○ [Manual selection...]                             │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📝 Visit Summary                                            │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Prospect: John Doe (+225 07 12 34 56 78)           │   │
│  │  Property: 3BR Modern Apartment, Cocody              │   │
│  │  Date: Thursday, November 14, 2025                   │   │
│  │  Time: 2:00 PM - 3:00 PM                             │   │
│  │  Assigned: Marie Laurent                             │   │
│  │  Meeting Point: Property entrance                    │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📧 Automatic Notifications (will be sent):                 │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  ☑ WhatsApp to John (confirmation with details)     │   │
│  │  ☑ Email to John (calendar invite .ics)             │   │
│  │  ☑ SMS to John (24h before reminder)                │   │
│  │  ☑ Notification to Marie Laurent (assignment)       │   │
│  │  ☑ Add to Marie's Google Calendar                   │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📍 Additional Options                                       │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  ☐ Send property details/photos in advance          │   │
│  │  ☐ Prepare property keys                            │   │
│  │  ☐ Schedule follow-up call (2 days after visit)     │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  [← Back]                             [Confirm & Schedule ✓] │
└─────────────────────────────────────────────────────────────┘
```

**Smart Features:**
1. **Property Matching:** Auto-suggest properties based on prospect criteria with match scores
2. **Time Optimization:** Show available slots considering prospect preferences and staff availability
3. **Staff Recommendation:** Suggest best agent based on availability, expertise, performance
4. **Automatic Notifications:** Multi-channel confirmations and reminders
5. **Calendar Integration:** Auto-sync with Google Calendar, Outlook

---

### 3. Visit Confirmation Messages

**WhatsApp Confirmation (Auto-sent):**
```
┌─────────────────────────────────────────┐
│  MAAGI Real Estate                      │
│  Sent at 3:10 PM                        │
├─────────────────────────────────────────┤
│                                          │
│  ✅ Visite confirmée!                   │
│                                          │
│  📅 Jeudi 14 novembre 2025              │
│  ⏰ 14h00 - 15h00                       │
│                                          │
│  🏠 3BR Modern Apartment                │
│  📍 Cocody, près de la Riviera Golf    │
│                                          │
│  👤 Votre agent: Marie Laurent          │
│  📞 +225 07 99 88 77 66                 │
│                                          │
│  📍 Point de rencontre:                 │
│  Entrée de la résidence                 │
│  [🗺️ Voir sur Google Maps]             │
│                                          │
│  [📅 Ajouter au calendrier]             │
│  [📷 Voir les photos]                   │
│  [📞 Appeler Marie]                     │
│  [🔄 Modifier]                          │
│                                          │
│  À jeudi! 😊                            │
└─────────────────────────────────────────┘
```

**Email Confirmation with Calendar Invite (.ics file attached):**
- Subject: "Visite confirmée - 3BR Apartment, Cocody - Nov 14 at 2:00 PM"
- Property photos and details
- Agent contact information
- Directions and parking instructions
- Calendar invite (.ics) for easy import
- "What to bring" checklist

**SMS Reminder (24h before):**
```
MAAGI: Rappel visite demain 14h00:
3BR Apartment, Cocody
Agent: Marie (+225 07 99 88 77 66)
Modifiez: app.maagi.com/visit/V123
```

---

### 4. Visit Day - Mobile Agent View

**Purpose:** Mobile-first interface for agents conducting property visits

```
┌─────────────────────────────────────────┐
│  📱 Visit: John Doe              [Active]│
├─────────────────────────────────────────┤
│                                          │
│  ⏰ Today at 2:00 PM (In 15 minutes)    │
│  📍 3BR Modern Apartment, Cocody        │
│                                          │
│  ─────────────────────────────────────  │
│                                          │
│  👤 Prospect Information                │
│  ┌──────────────────────────────────┐  │
│  │  John Doe                         │  │
│  │  📞 +225 07 12 34 56 78          │  │
│  │  [📞 Call] [💬 WhatsApp]         │  │
│  │                                   │  │
│  │  Looking for:                    │  │
│  │  • 2-3 bedrooms                  │  │
│  │  • Parking required              │  │
│  │  • Security important            │  │
│  │  • Budget: 200K-400K XOF         │  │
│  │                                   │  │
│  │  [👁️ View Full Profile]          │  │
│  └──────────────────────────────────┘  │
│                                          │
│  🏠 Property Quick Facts                │
│  ┌──────────────────────────────────┐  │
│  │  3 Bedrooms • 2 Bathrooms        │  │
│  │  120 m² • 4th floor with elevator│  │
│  │  Rent: 350,000 XOF/month         │  │
│  │  Available: Immediately          │  │
│  │                                   │  │
│  │  ✓ Parking (2 spaces)            │  │
│  │  ✓ 24/7 Security                 │  │
│  │  ✓ Generator backup              │  │
│  │  ✓ Modern kitchen                │  │
│  │                                   │  │
│  │  [📷 View Photos]                │  │
│  │  [📄 Full Details]               │  │
│  └──────────────────────────────────┘  │
│                                          │
│  🗺️ Navigation                          │
│  ┌──────────────────────────────────┐  │
│  │  📍 Riviera Golf, Cocody          │  │
│  │  🚗 12 min drive from office      │  │
│  │                                   │  │
│  │  [🗺️ Open in Google Maps]        │  │
│  │  [🧭 Start Navigation]           │  │
│  └──────────────────────────────────┘  │
│                                          │
│  📝 Visit Actions                        │
│  [✅ Mark as Started]                   │
│  [📸 Take Photos]                       │
│  [📝 Add Notes]                         │
│  [⏰ Reschedule]                        │
│  [❌ Cancel]                            │
│                                          │
└─────────────────────────────────────────┘
```

**During Visit:**
```
┌─────────────────────────────────────────┐
│  📱 Visit In Progress            [2:15 PM]│
├─────────────────────────────────────────┤
│                                          │
│  ✅ Visit Started: 2:05 PM              │
│  ⏱️ Duration: 10 minutes                │
│                                          │
│  ─────────────────────────────────────  │
│                                          │
│  📸 Photo Gallery (Optional)            │
│  ┌──────────────────────────────────┐  │
│  │  [📷][📷][📷]    [+ Add Photo]   │  │
│  │  Living  Kitchen Bedroom         │  │
│  └──────────────────────────────────┘  │
│                                          │
│  📝 Quick Notes                          │
│  ┌──────────────────────────────────┐  │
│  │  Prospect is very interested in  │  │
│  │  the modern kitchen and parking. │  │
│  │  Concerned about distance to work│  │
│  │  (15km). Wants to think about it│  │
│  │  overnight.                      │  │
│  │  ________________________________│  │
│  └──────────────────────────────────┘  │
│                                          │
│  💬 Prospect Verbal Feedback            │
│  ┌──────────────────────────────────┐  │
│  │  "I really like this apartment,  │  │
│  │  especially the kitchen and the  │  │
│  │  security. The only concern is   │  │
│  │  the commute to my office."      │  │
│  │  ________________________________│  │
│  └──────────────────────────────────┘  │
│                                          │
│  🎯 Prospect Interest Level             │
│  ┌──────────────────────────────────┐  │
│  │  ○ Not Interested                │  │
│  │  ○ Somewhat Interested           │  │
│  │  ● Very Interested               │  │
│  │  ○ Ready to Apply                │  │
│  └──────────────────────────────────┘  │
│                                          │
│  📋 Follow-up Actions                    │
│  ┌──────────────────────────────────┐  │
│  │  ☑ Send property details by email│  │
│  │  ☑ Schedule follow-up call (tomorrow)│  │
│  │  ☐ Show similar properties       │  │
│  │  ☐ Schedule second visit          │  │
│  └──────────────────────────────────┘  │
│                                          │
│  [Complete Visit & Request Feedback]    │
│                                          │
└─────────────────────────────────────────┘
```

---

## Multi-Staff Scheduling & Coordination

### Overview

The MAAGI system supports multi-agent agencies with comprehensive scheduling coordination to prevent conflicts, optimize staff workload, and maximize conversion rates. The system intelligently manages visit assignments across all staff members while considering availability, expertise, location proximity, and performance metrics.

**Key Capabilities:**
- Real-time staff availability tracking
- Intelligent auto-assignment algorithms
- Conflict detection and prevention
- Calendar integration (Google Calendar, Outlook, iCal)
- Geographic optimization for route planning
- Performance-based assignment options
- Mobile-first staff interface

---

### 1. Staff Availability Management

**Purpose:** Maintain accurate availability schedules for all agency staff members

#### Staff Availability Settings Interface

```
┌─────────────────────────────────────────────────────────────┐
│  ⚙️ Staff Availability Settings - Marie Laurent             │
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  📅 Working Hours                                            │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Standard Schedule:                                  │   │
│  │                                                        │   │
│  │  Monday:    ☑ [09:00 ▼] to [18:00 ▼]  Lunch: 12-13  │   │
│  │  Tuesday:   ☑ [09:00 ▼] to [18:00 ▼]  Lunch: 12-13  │   │
│  │  Wednesday: ☑ [09:00 ▼] to [18:00 ▼]  Lunch: 12-13  │   │
│  │  Thursday:  ☑ [09:00 ▼] to [18:00 ▼]  Lunch: 12-13  │   │
│  │  Friday:    ☑ [09:00 ▼] to [18:00 ▼]  Lunch: 12-13  │   │
│  │  Saturday:  ☑ [09:00 ▼] to [13:00 ▼]  Half-day      │   │
│  │  Sunday:    ☐ Day Off                                │   │
│  │                                                        │   │
│  │  [Apply to all staff] [Save Schedule]                │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  🚫 Time Off / Blocked Periods                               │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Upcoming Blocked Periods:                           │   │
│  │                                                        │   │
│  │  ● Dec 15-20, 2025 - Annual Leave                    │   │
│  │    📅 6 days • [Edit] [Delete]                       │   │
│  │                                                        │   │
│  │  ● Nov 22, 2025 - Training (9 AM - 12 PM)           │   │
│  │    ⏰ Half-day • [Edit] [Delete]                     │   │
│  │                                                        │   │
│  │  [+ Add Time Off] [+ Add Personal Appointment]       │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  🌍 Service Areas & Expertise                                │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Primary Areas:                                      │   │
│  │  ☑ Cocody     ☑ Plateau    ☐ Marcory                │   │
│  │  ☑ 2-Plateaux ☐ Yopougon   ☐ Abobo                  │   │
│  │                                                        │   │
│  │  Property Specializations:                           │   │
│  │  ☑ Apartments (2BR-4BR)                              │   │
│  │  ☑ Modern/Luxury properties                          │   │
│  │  ☐ Villas/Houses                                     │   │
│  │  ☐ Commercial properties                             │   │
│  │                                                        │   │
│  │  Languages:                                          │   │
│  │  ☑ French  ☑ English  ☐ Other: [_________]          │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📊 Performance Metrics (Last 30 Days)                       │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Visits Conducted: 24                                │   │
│  │  Conversion Rate: 38% (9 applications)               │   │
│  │  Average Rating: 4.8/5.0 ⭐⭐⭐⭐⭐                   │   │
│  │  Response Time: 12 minutes average                   │   │
│  │  Workload This Week: 6 visits (Medium 🟡)            │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  🔗 Calendar Integration                                     │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Google Calendar: ✓ Connected (marie@maagi.com)     │   │
│  │  Two-way sync enabled • Last sync: 2 mins ago       │   │
│  │  [Disconnect] [Sync Now] [Settings]                 │   │
│  │                                                        │   │
│  │  Outlook Calendar: ⚠️ Not Connected                  │   │
│  │  [Connect Outlook]                                   │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  [Save All Changes] [Cancel]                                 │
└─────────────────────────────────────────────────────────────┘
```

**Availability Features:**
- Flexible working hours per day of week
- Automatic lunch break blocking (configurable)
- Time-off management (vacation, sick days, training)
- Personal appointment blocking
- Service area and expertise definitions
- Calendar integration with popular platforms
- Performance metrics display for assignment optimization

---

### 2. Scheduling Algorithms & Auto-Assignment

**Purpose:** Intelligently assign visits to staff based on multiple criteria

#### Auto-Assignment Configuration

```
┌─────────────────────────────────────────────────────────────┐
│  🤖 Auto-Assignment Settings            [Agency Dashboard]  │
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  Assignment Strategy:                                        │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  ● Intelligent (Recommended)                         │   │
│  │    Combines all factors below with ML optimization   │   │
│  │                                                        │   │
│  │  ○ Round-Robin                                       │   │
│  │    Distribute evenly across all available staff     │   │
│  │                                                        │   │
│  │  ○ Performance-Based                                 │   │
│  │    Prioritize high-converting agents                │   │
│  │                                                        │   │
│  │  ○ Geographic Proximity                              │   │
│  │    Assign based on property location & staff area   │   │
│  │                                                        │   │
│  │  ○ Manual Only                                       │   │
│  │    Disable auto-assignment, always require manual   │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  ⚖️ Weighting Factors (Intelligent Mode):                   │
│  ┌──────────────────────────────────────────────────────┐   │
│  │                                                        │   │
│  │  Availability:       ████████████ 60%                │   │
│  │  (Must be free at requested time)                    │   │
│  │                                                        │   │
│  │  Workload Balance:   ████████░░░░ 40%                │   │
│  │  (Distribute evenly to prevent burnout)              │   │
│  │                                                        │   │
│  │  Performance:        ███████░░░░░ 35%                │   │
│  │  (Conversion rate, ratings)                          │   │
│  │                                                        │   │
│  │  Geographic Match:   ██████░░░░░░ 30%                │   │
│  │  (Property in staff's primary service area)          │   │
│  │                                                        │   │
│  │  Expertise Match:    █████░░░░░░░ 25%                │   │
│  │  (Property type matches staff specialization)        │   │
│  │                                                        │   │
│  │  Language Match:     ████░░░░░░░░ 20%                │   │
│  │  (Prospect language = Staff language)                │   │
│  │                                                        │   │
│  │  Previous Interaction: ███░░░░░░░░ 15%               │   │
│  │  (Staff has contacted this prospect before)          │   │
│  │                                                        │   │
│  │  [Reset to Defaults] [Advanced Settings]             │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  ⚙️ Additional Rules                                         │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  ☑ Prevent same-day double-booking                  │   │
│  │  ☑ Require 30-minute buffer between visits          │   │
│  │  ☑ Calculate travel time between properties         │   │
│  │  ☑ Respect staff maximum visits per day (default: 6)│   │
│  │  ☑ Distribute weekend/evening visits fairly         │   │
│  │  ☐ Allow manual override after auto-assignment      │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  [Save Configuration] [Test Assignment Algorithm]            │
└─────────────────────────────────────────────────────────────┘
```

#### Assignment Decision Matrix Example

**Scenario:** Schedule visit for 3BR Apartment in Cocody on Thursday, Nov 14 at 2:00 PM

```
┌─────────────────────────────────────────────────────────────┐
│  🔍 Auto-Assignment Analysis                                │
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  Staff Member Rankings:                                      │
│                                                               │
│  1️⃣ Marie Laurent                             Score: 92/100 │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  ✓ Available (2:00 PM - 3:00 PM) ................. 60│   │
│  │  ✓ Workload: 6 visits this week (Medium) ......... 35│   │
│  │  ✓ Conversion Rate: 38% (Above avg 32%) .......... 32│   │
│  │  ✓ Primary Area: Cocody ............................. 30│   │
│  │  ✓ Expertise: Apartments 2BR-4BR ................. 25│   │
│  │  ✓ Language: French/English ....................... 20│   │
│  │  ✓ Previous contact with prospect ................ 15│   │
│  │  ─────────────────────────────────────────────────  │   │
│  │  Total Score: 92/100                               │   │
│  │  [✓ Assign to Marie] [View Calendar]                 │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  2️⃣ Sophie Koné                               Score: 78/100 │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  ✓ Available (2:00 PM - 3:00 PM) ................. 60│   │
│  │  ✓ Workload: 4 visits this week (Low) ............. 40│   │
│  │  ✓ Conversion Rate: 42% (Above avg) ............... 35│   │
│  │  ⚠️ Secondary Area: Cocody ......................... 15│   │
│  │  ✓ Expertise: All property types ................. 25│   │
│  │  ✓ Language: French only ........................... 10│   │
│  │  ✗ No previous contact ............................. 0│   │
│  │  ─────────────────────────────────────────────────  │   │
│  │  Total Score: 78/100                               │   │
│  │  [Assign to Sophie] [View Calendar]                  │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  3️⃣ Jean-Paul Mensah                          Score: 45/100 │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  ✗ NOT Available (2:00 PM - 3:00 PM) .............. 0│   │
│  │    Already has visit: Villa Marcory (2-3 PM)      │   │
│  │    Could reschedule to 4:00 PM (Score would be 82)│   │
│  │  [View Conflicts] [Suggest Alternatives]             │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  💡 Recommendation: Assign to Marie Laurent                 │
│  Confidence: High (92% match)                                │
│                                                               │
│  [Confirm Assignment] [Manual Selection] [Cancel]            │
└─────────────────────────────────────────────────────────────┘
```

---

### 3. Conflict Detection & Resolution

**Purpose:** Prevent double-booking and optimize scheduling with intelligent conflict detection

#### Conflict Detection Interface

```
┌─────────────────────────────────────────────────────────────┐
│  ⚠️ Scheduling Conflict Detected                            │
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  Attempting to schedule:                                     │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  📅 Thursday, Nov 14, 2025 at 2:00 PM                │   │
│  │  🏠 Property: 3BR Apartment, Cocody                  │   │
│  │  👤 Prospect: John Doe                               │   │
│  │  👨‍💼 Assigned to: Marie Laurent                       │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  ⚠️ Conflict #1: Existing Visit                             │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  📅 Thursday, Nov 14, 2025 at 2:00 PM                │   │
│  │  🏠 Property: 2BR Villa, Plateau                     │   │
│  │  👤 Prospect: Sarah Johnson                          │   │
│  │  👨‍💼 Assigned to: Marie Laurent                       │   │
│  │  ⏰ Duration: 1 hour (2:00 PM - 3:00 PM)             │   │
│  │                                                        │   │
│  │  Conflict Type: Direct Time Overlap                 │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  ⚠️ Conflict #2: Travel Time Constraint                     │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  📅 Thursday, Nov 14, 2025 at 1:00 PM                │   │
│  │  🏠 Property: Villa, Marcory                         │   │
│  │  ⏰ Ends at: 1:00 PM + 30 min buffer = 1:30 PM       │   │
│  │  🚗 Travel to Cocody: 45 minutes                     │   │
│  │  ⚠️ Would arrive at 2:15 PM (15 min late)           │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  💡 Suggested Resolutions:                                  │
│                                                               │
│  Option 1: Reassign to Available Staff                      │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  ● Sophie Koné                                       │   │
│  │    ✓ Available at 2:00 PM                           │   │
│  │    ✓ 4 visits this week (low workload)              │   │
│  │    ✓ 4.9★ rating, 42% conversion rate               │   │
│  │    [✓ Assign to Sophie]                              │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  Option 2: Reschedule to Different Time                     │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Available slots for Marie Laurent on Nov 14:       │   │
│  │  ○ 9:00 AM - 10:00 AM                                │   │
│  │  ○ 11:00 AM - 12:00 PM                               │   │
│  │  ● 4:00 PM - 5:00 PM (Recommended)                  │   │
│  │    - After existing 2 PM visit                      │   │
│  │    - Matches prospect's afternoon preference        │   │
│  │  [Reschedule to 4:00 PM]                             │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  Option 3: Notify Prospect of Alternative Times             │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  ○ Send WhatsApp with 3 alternative time slots      │   │
│  │  ○ Allow prospect to choose preferred time          │   │
│  │  [Send Alternatives to Prospect]                     │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  Option 4: Override (Requires Manager Approval)             │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  ⚠️ Force schedule despite conflicts                │   │
│  │  Requires: Agency Administrator approval            │   │
│  │  [Request Override] (not recommended)                │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  [Cancel Scheduling] [Apply Suggested Resolution]            │
└─────────────────────────────────────────────────────────────┘
```

#### Travel Time Calculation

The system automatically calculates travel time between consecutive visits using:

1. **Geographic Distance Matrix:**
   - Pre-calculated distances between Abidjan neighborhoods
   - Average travel times considering traffic patterns
   - Time-of-day adjustments (morning/afternoon/evening traffic)

2. **Buffer Time Rules:**
   - Default: 30 minutes between visits
   - Short distance (same neighborhood): 15 minutes
   - Long distance (cross-city): 60 minutes
   - Configurable per agency

3. **Travel Time Matrix Example:**
```
                Cocody  Plateau  Marcory  Yopougon  2-Plateaux
Cocody            -      25 min   35 min   45 min    15 min
Plateau          25 min    -      30 min   50 min    30 min
Marcory          35 min  30 min     -      40 min    40 min
Yopougon         45 min  50 min   40 min     -       50 min
2-Plateaux       15 min  30 min   40 min   50 min      -

(Times assume moderate traffic, 10:00 AM - 4:00 PM)
```

---

### 4. Agency-Wide Team Calendar

**Purpose:** Visualize all staff schedules and visit allocations in a unified view

#### Multi-Staff Calendar Dashboard

```
┌─────────────────────────────────────────────────────────────┐
│  📅 Team Calendar - Week of November 11-15, 2025            │
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  View: ● Week  ○ Month  ○ Day    Staff Filter: [All Staff ▼]│
│                                                               │
│  ┌──────────────────────────────────────────────────────┐   │
│  │        Mon 11   Tue 12   Wed 13   Thu 14   Fri 15   │   │
│  ├──────────────────────────────────────────────────────┤   │
│  │ Marie Laurent (6 visits this week) 🟡 Medium         │   │
│  ├──────────────────────────────────────────────────────┤   │
│  │ 9:00   ─────    ─────    ─────    ─────    ─────    │   │
│  │ 10:00  ┌────┐   ─────    ─────    ┌────┐   ─────    │   │
│  │        │JD  │                      │SJ  │            │   │
│  │        │Cocody                     │Plat│            │   │
│  │ 11:00  └────┘   ─────    ─────    └────┘   ─────    │   │
│  │ 12:00  ─────    ─────    ─────    ─────    ─────    │   │
│  │ 13:00  ─────    ─────    ─────    ─────    ─────    │   │
│  │ 14:00  ─────    ─────    ┌────┐   ─────    ┌────┐   │   │
│  │                          │MA  │            │TW  │   │   │
│  │                          │Cocody          │Yop │   │   │
│  │ 15:00  ─────    ─────    └────┘   ─────    └────┘   │   │
│  │ 16:00  ─────    ─────    ─────    ─────    ─────    │   │
│  ├──────────────────────────────────────────────────────┤   │
│  │ Sophie Koné (4 visits this week) 🟢 Low              │   │
│  ├──────────────────────────────────────────────────────┤   │
│  │ 9:00   ─────    ─────    ─────    ─────    ─────    │   │
│  │ 10:00  ─────    ┌────┐   ─────    ─────    ─────    │   │
│  │                 │PL  │                               │   │
│  │                 │Marcory                             │   │
│  │ 11:00  ─────    └────┘   ─────    ─────    ─────    │   │
│  │ 12:00  ─────    ─────    ─────    ─────    ─────    │   │
│  │ 13:00  ─────    ─────    ─────    ─────    ─────    │   │
│  │ 14:00  ─────    ─────    ─────    ─────    ─────    │   │
│  │ 15:00  ─────    ─────    ─────    ─────    ─────    │   │
│  │ 16:00  ─────    ┌────┐   ─────    ─────    ┌────┐   │   │
│  │                 │RS  │                      │KM  │   │   │
│  │                 │Plat│                      │Cocody  │   │
│  │ 17:00  ─────    └────┘   ─────    ─────    └────┘   │   │
│  ├──────────────────────────────────────────────────────┤   │
│  │ Jean-Paul Mensah (8 visits this week) 🔴 High       │   │
│  ├──────────────────────────────────────────────────────┤   │
│  │ 9:00   ┌────┐   ┌────┐   ─────    ┌────┐   ┌────┐   │   │
│  │        │AB  │   │CD  │            │EF  │   │GH  │   │   │
│  │ 10:00  └────┘   └────┘   ─────    └────┘   └────┘   │   │
│  │ 11:00  ─────    ─────    ┌────┐   ─────    ─────    │   │
│  │                          │IJ  │                      │   │
│  │ 12:00  ─────    ─────    └────┘   ─────    ─────    │   │
│  │ 13:00  ─────    ─────    ─────    ─────    ─────    │   │
│  │ 14:00  ┌────┐   ─────    ─────    ┌────┐   ─────    │   │
│  │        │KL  │                      │MN  │            │   │
│  │ 15:00  └────┘   ─────    ─────    └────┘   ─────    │   │
│  │ 16:00  ─────    ┌────┐   ─────    ─────    ┌────┐   │   │
│  │                 │OP  │                      │QR  │   │   │
│  │ 17:00  ─────    └────┘   ─────    ─────    └────┘   │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📊 Week Summary                                             │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Total Visits: 18                                    │   │
│  │  Staff Utilization: 65% (average)                    │   │
│  │  ⚠️ Jean-Paul: Overloaded (8 visits, 89% capacity)  │   │
│  │  ✓ Sophie: Available capacity (4 visits, 44% cap)   │   │
│  │  💡 Suggestion: Redistribute 2 visits from Jean-Paul│   │
│  │     to Sophie for better balance                     │   │
│  │  [View Recommendations] [Rebalance Workload]         │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  Legend: 🟢 Low (0-50%) 🟡 Medium (50-75%) 🔴 High (75%+)   │
│  Click any visit block to view details or reassign          │
└─────────────────────────────────────────────────────────────┘
```

#### Visit Density Heatmap

```
┌─────────────────────────────────────────────────────────────┐
│  🗺️ Visit Density Heatmap - November 2025                   │
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  Geographic Distribution of Scheduled Visits:                │
│                                                               │
│  ┌──────────────────────────────────────────────────────┐   │
│  │                 Abidjan Map View                     │   │
│  │                                                        │   │
│  │         🔴 Cocody (12 visits)                         │   │
│  │         ├─ Marie: 5 visits                            │   │
│  │         ├─ Sophie: 3 visits                           │   │
│  │         └─ Jean-Paul: 4 visits                        │   │
│  │                                                        │   │
│  │    🟡 Plateau (8 visits)                              │   │
│  │    ├─ Marie: 3 visits                                 │   │
│  │    ├─ Sophie: 2 visits                                │   │
│  │    └─ Jean-Paul: 3 visits                             │   │
│  │                                                        │   │
│  │              🟢 Marcory (4 visits)                    │   │
│  │              ├─ Sophie: 2 visits                      │   │
│  │              └─ Jean-Paul: 2 visits                   │   │
│  │                                                        │   │
│  │  🟢 Yopougon (3 visits)                               │   │
│  │  └─ Marie: 2 visits, Jean-Paul: 1 visit              │   │
│  │                                                        │   │
│  │         🟢 2-Plateaux (2 visits)                      │   │
│  │         └─ Marie: 1 visit, Sophie: 1 visit            │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  💡 Optimization Suggestions:                                │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  1. Cluster Cocody visits:                           │   │
│  │     Marie has 2 visits in Cocody on Thu (10 AM, 4 PM)│   │
│  │     Suggest adding 2 PM slot for efficiency          │   │
│  │                                                        │   │
│  │  2. Reduce cross-city travel:                        │   │
│  │     Jean-Paul: Marcory (1 PM) → Cocody (3 PM)       │   │
│  │     Travel time: 45 min + buffer = inefficient      │   │
│  │     [Swap with Sophie's Cocody visit?]               │   │
│  │                                                        │   │
│  │  3. Weekend availability gap:                        │   │
│  │     Only 2 visits scheduled for Saturday             │   │
│  │     Consider promoting weekend viewings              │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  [Apply Optimizations] [Export Report] [Share with Team]     │
└─────────────────────────────────────────────────────────────┘
```

---

### 5. Calendar Integration & Synchronization

**Purpose:** Seamless integration with external calendar platforms for real-time availability

#### Calendar Sync Configuration

```
┌─────────────────────────────────────────────────────────────┐
│  🔗 Calendar Integration Settings          [Agency Settings]│
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  Connected Calendars:                                        │
│                                                               │
│  1️⃣ Google Calendar                                         │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Status: ✓ Connected (3 staff members)              │   │
│  │                                                        │   │
│  │  Marie Laurent: marie.laurent@maagi.com              │   │
│  │  ├─ Sync Mode: Two-way (MAAGI ↔ Google)             │   │
│  │  ├─ Last Sync: 3 minutes ago                         │   │
│  │  ├─ Events Synced: 12 upcoming visits                │   │
│  │  └─ [Disconnect] [Settings]                          │   │
│  │                                                        │   │
│  │  Sophie Koné: sophie.kone@maagi.com                  │   │
│  │  ├─ Sync Mode: Two-way (MAAGI ↔ Google)             │   │
│  │  ├─ Last Sync: 1 minute ago                          │   │
│  │  └─ [Disconnect] [Settings]                          │   │
│  │                                                        │   │
│  │  Jean-Paul Mensah: jpmensah@maagi.com                │   │
│  │  ├─ Sync Mode: One-way (MAAGI → Google only)        │   │
│  │  ├─ Last Sync: 5 minutes ago                         │   │
│  │  └─ [Disconnect] [Settings]                          │   │
│  │                                                        │   │
│  │  [+ Add Google Calendar Account]                     │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  2️⃣ Microsoft Outlook / Office 365                          │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Status: ⚠️ Not Connected                            │   │
│  │                                                        │   │
│  │  [Connect Microsoft Account]                         │   │
│  │  Supports: Outlook.com, Office 365, Exchange        │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  3️⃣ iCal Export                                             │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Status: ✓ Enabled                                   │   │
│  │                                                        │   │
│  │  Feed URLs (per staff member):                       │   │
│  │  Marie: https://maagi.com/ical/marie-laurent-abc123 │   │
│  │  [Copy URL] [QR Code] [Email to Staff]              │   │
│  │                                                        │   │
│  │  Compatible with: Apple Calendar, Thunderbird,      │   │
│  │  Samsung Calendar, and other iCal-compatible apps   │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  ⚙️ Sync Settings                                            │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Sync Frequency: ● Real-time  ○ Every 5 min         │   │
│  │                  ○ Every 15 min  ○ Every hour        │   │
│  │                                                        │   │
│  │  Conflict Handling:                                  │   │
│  │  ● MAAGI takes priority (external events marked busy)│   │
│  │  ○ External calendar takes priority                 │   │
│  │  ○ Manual resolution required                        │   │
│  │                                                        │   │
│  │  External Event Blocking:                            │   │
│  │  ☑ Block time for external "Busy" events            │   │
│  │  ☑ Respect "Out of Office" status                   │   │
│  │  ☐ Sync personal events (family, appointments)      │   │
│  │                                                        │   │
│  │  Visit Event Details (sent to external calendars):  │   │
│  │  ☑ Prospect name                                     │   │
│  │  ☑ Property address                                  │   │
│  │  ☑ Contact phone number                              │   │
│  │  ☑ Meeting notes / special instructions             │   │
│  │  ☑ Navigation link (Google Maps)                    │   │
│  │  ☐ Financial information                            │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📊 Sync Statistics (Last 7 Days)                            │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Events Created: 24                                  │   │
│  │  Events Updated: 12                                  │   │
│  │  Events Deleted: 3                                   │   │
│  │  Sync Errors: 0                                      │   │
│  │  Average Sync Time: 1.2 seconds                      │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  [Save Settings] [Test Sync Now] [View Sync Logs]           │
└─────────────────────────────────────────────────────────────┘
```

#### Mobile Calendar Integration Example

When a visit is scheduled in MAAGI, staff members receive:

**Google Calendar Event:**
```
Subject: Property Visit - John Doe (3BR Apartment, Cocody)

When: Thursday, November 14, 2025
      2:00 PM - 3:00 PM (GMT)

Where: 123 Rue des Jardins, Cocody, Abidjan
       [View in Google Maps]

Description:
👤 Prospect: John Doe
📞 Phone: +225 07 12 34 56 78
🏠 Property: 3BR Modern Apartment - Cocody
💰 Rent: 350,000 XOF/month

📋 Prospect Preferences:
- Looking for: 2-3BR Apartment
- Budget: 300K-400K XOF
- Move-in: ASAP
- Priority: Security, Parking

🎯 Visit Goals:
- Showcase security features
- Highlight parking availability
- Discuss lease terms

📍 Meeting Point: Property main entrance
⏰ Arrive 10 minutes early for preparation

[View Full Details in MAAGI] [Cancel/Reschedule]

---
Powered by MAAGI Real Estate Management
```

**Apple Calendar / iCal Event:**
- Same information formatted for Apple devices
- Includes GPS coordinates for Apple Maps integration
- Supports Siri reminders and notifications

---

### 6. Staff Performance & Workload Dashboard

**Purpose:** Monitor team performance and ensure balanced workload distribution

```
┌─────────────────────────────────────────────────────────────┐
│  📊 Staff Performance Dashboard - November 2025             │
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  Team Overview:                                              │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Total Staff: 5 agents                               │   │
│  │  Active This Month: 5                                │   │
│  │  Total Visits Conducted: 67                          │   │
│  │  Overall Conversion Rate: 36%                        │   │
│  │  Average Response Time: 18 minutes                   │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  Individual Performance:                                     │
│                                                               │
│  1️⃣ Marie Laurent - Property Manager                        │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Visits This Month: 24 visits                        │   │
│  │  Conversion Rate: 38% ████████░░ (9 applications)    │   │
│  │  Average Rating: 4.8/5.0 ⭐⭐⭐⭐⭐ (18 reviews)      │   │
│  │  Response Time: 12 min (⚡ Fast)                     │   │
│  │  Current Workload: 6 visits scheduled (Medium 🟡)    │   │
│  │                                                        │   │
│  │  Strengths:                                          │   │
│  │  • Highest prospect satisfaction ratings             │   │
│  │  • Fastest response to inquiries                     │   │
│  │  • Strong performance in Cocody area (45% conv.)     │   │
│  │                                                        │   │
│  │  Areas for Improvement:                              │   │
│  │  • Conversion rate for budget properties (<300K)    │   │
│  │                                                        │   │
│  │  [View Details] [Schedule 1-on-1] [Assign Training]  │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  2️⃣ Sophie Koné - Senior Agent                              │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Visits This Month: 18 visits                        │   │
│  │  Conversion Rate: 42% ██████████ (Top performer!)    │   │
│  │  Average Rating: 4.9/5.0 ⭐⭐⭐⭐⭐ (15 reviews)      │   │
│  │  Response Time: 15 min (Fast)                        │   │
│  │  Current Workload: 4 visits scheduled (Low 🟢)       │   │
│  │                                                        │   │
│  │  Strengths:                                          │   │
│  │  • Highest conversion rate on the team               │   │
│  │  • Excellent with luxury properties (>500K)          │   │
│  │  • Multilingual (French, English, Baoulé)           │   │
│  │                                                        │   │
│  │  💡 Recommendation: Increase workload (capacity      │   │
│  │     available, high performance)                     │   │
│  │                                                        │   │
│  │  [View Details] [Assign More Visits]                 │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  3️⃣ Jean-Paul Mensah - Agent                                │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Visits This Month: 25 visits                        │   │
│  │  Conversion Rate: 28% ██████░░░░ (Below avg)         │   │
│  │  Average Rating: 4.3/5.0 ⭐⭐⭐⭐ (20 reviews)        │   │
│  │  Response Time: 28 min (Slow ⚠️)                     │   │
│  │  Current Workload: 8 visits scheduled (High 🔴)      │   │
│  │                                                        │   │
│  │  ⚠️ Concerns:                                        │   │
│  │  • Workload exceeding recommended capacity          │   │
│  │  • Below-average conversion rate                    │   │
│  │  • Response time trending slower                    │   │
│  │                                                        │   │
│  │  💡 Recommendations:                                 │   │
│  │  • Reduce workload by 2-3 visits this week          │   │
│  │  • Schedule coaching session on closing techniques  │   │
│  │  • Review time management practices                 │   │
│  │                                                        │   │
│  │  [Rebalance Workload] [Schedule Coaching] [Details]  │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📈 Trend Analysis (Last 3 Months)                          │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Conversion Rate Trends:                             │   │
│  │                                                        │   │
│  │  50% │                                               │   │
│  │      │              ●  Sophie (42%, +3%)             │   │
│  │  40% │         ●  Marie (38%, +1%)                   │   │
│  │      │                                                │   │
│  │  30% │    ●  Jean-Paul (28%, -5% ⚠️)                │   │
│  │      │                                                │   │
│  │  20% │                                               │   │
│  │      └─────────────────────────────────────         │   │
│  │       Sep       Oct       Nov                        │   │
│  │                                                        │   │
│  │  💡 Action Items:                                    │   │
│  │  • Investigate Jean-Paul's declining conversion     │   │
│  │  • Share Sophie's best practices with team          │   │
│  │  • Recognize Marie's consistent performance         │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  [Export Report] [Schedule Team Meeting] [View All Staff]    │
└─────────────────────────────────────────────────────────────┘
```

---

### 7. Technical Implementation

#### Database Schema Extensions

**Staff Availability Table:**
```sql
CREATE TABLE staff_availability (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    user_id UUID NOT NULL REFERENCES users(id),

    -- Working hours (stored as JSON)
    working_hours JSONB NOT NULL DEFAULT '{
        "monday": {"enabled": true, "start": "09:00", "end": "18:00", "lunch": "12:00-13:00"},
        "tuesday": {"enabled": true, "start": "09:00", "end": "18:00", "lunch": "12:00-13:00"},
        "wednesday": {"enabled": true, "start": "09:00", "end": "18:00", "lunch": "12:00-13:00"},
        "thursday": {"enabled": true, "start": "09:00", "end": "18:00", "lunch": "12:00-13:00"},
        "friday": {"enabled": true, "start": "09:00", "end": "18:00", "lunch": "12:00-13:00"},
        "saturday": {"enabled": false},
        "sunday": {"enabled": false}
    }',

    -- Service areas and expertise
    service_areas TEXT[] DEFAULT ARRAY[]::TEXT[], -- ['Cocody', 'Plateau', '2-Plateaux']
    property_specializations TEXT[] DEFAULT ARRAY[]::TEXT[], -- ['apartments', 'luxury']
    languages TEXT[] DEFAULT ARRAY['French']::TEXT[],

    -- Performance settings
    max_visits_per_day INTEGER DEFAULT 6,
    max_visits_per_week INTEGER DEFAULT 30,
    buffer_time_minutes INTEGER DEFAULT 30,

    -- Calendar integration
    google_calendar_connected BOOLEAN DEFAULT FALSE,
    google_calendar_email VARCHAR(255),
    outlook_calendar_connected BOOLEAN DEFAULT FALSE,
    ical_feed_token VARCHAR(255) UNIQUE,

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_staff_availability_user ON staff_availability(user_id);
CREATE INDEX idx_staff_availability_tenant ON staff_availability(tenant_id);
```

**Staff Time Off Table:**
```sql
CREATE TABLE staff_time_off (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    user_id UUID NOT NULL REFERENCES users(id),

    start_datetime TIMESTAMP NOT NULL,
    end_datetime TIMESTAMP NOT NULL,
    all_day BOOLEAN DEFAULT TRUE,

    type VARCHAR(50) NOT NULL, -- 'vacation', 'sick', 'training', 'personal', 'other'
    reason TEXT,
    status VARCHAR(20) DEFAULT 'approved', -- 'pending', 'approved', 'rejected'

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_staff_time_off_user ON staff_time_off(user_id);
CREATE INDEX idx_staff_time_off_dates ON staff_time_off(start_datetime, end_datetime);
```

**Visit Assignment Updates:**
```sql
-- Add to existing property_visits table
ALTER TABLE property_visits ADD COLUMN IF NOT EXISTS assigned_by UUID REFERENCES users(id);
ALTER TABLE property_visits ADD COLUMN IF NOT EXISTS assignment_method VARCHAR(50); -- 'manual', 'auto_round_robin', 'auto_performance', 'auto_geographic', 'auto_intelligent'
ALTER TABLE property_visits ADD COLUMN IF NOT EXISTS assignment_score INTEGER; -- 0-100 for algorithm confidence
ALTER TABLE property_visits ADD COLUMN IF NOT EXISTS travel_time_minutes INTEGER; -- calculated travel time from previous visit
```

#### Auto-Assignment Algorithm (Go Implementation)

```go
package scheduler

import (
    "context"
    "time"
    "github.com/maagi/internal/modules/prospect/domain"
)

type AssignmentWeights struct {
    Availability      float64 // 0.60
    WorkloadBalance   float64 // 0.40
    Performance       float64 // 0.35
    GeographicMatch   float64 // 0.30
    ExpertiseMatch    float64 // 0.25
    LanguageMatch     float64 // 0.20
    PreviousContact   float64 // 0.15
}

type StaffAssignmentScore struct {
    UserID          string
    UserName        string
    Score           int // 0-100
    Available       bool
    ConflictReason  string
    Factors         map[string]int
}

type IntelligentScheduler struct {
    staffRepo       domain.StaffRepository
    visitRepo       domain.PropertyVisitRepository
    availabilityRepo domain.StaffAvailabilityRepository
    weights         AssignmentWeights
}

func (s *IntelligentScheduler) AssignStaffMember(
    ctx context.Context,
    visit *domain.PropertyVisit,
    prospect *domain.Prospect,
    property *domain.Property,
) (*StaffAssignmentScore, error) {

    // 1. Get all active staff members
    staff, err := s.staffRepo.GetActiveStaff(ctx, visit.TenantID)
    if err != nil {
        return nil, err
    }

    // 2. Score each staff member
    scores := []StaffAssignmentScore{}
    for _, member := range staff {
        score := s.calculateStaffScore(ctx, member, visit, prospect, property)
        scores = append(scores, score)
    }

    // 3. Sort by score (descending)
    sort.Slice(scores, func(i, j int) bool {
        return scores[i].Score > scores[j].Score
    })

    // 4. Return top recommendation
    if len(scores) > 0 {
        return &scores[0], nil
    }

    return nil, errors.New("no available staff found")
}

func (s *IntelligentScheduler) calculateStaffScore(
    ctx context.Context,
    staff *domain.User,
    visit *domain.PropertyVisit,
    prospect *domain.Prospect,
    property *domain.Property,
) StaffAssignmentScore {

    score := StaffAssignmentScore{
        UserID:   staff.ID,
        UserName: staff.FullName(),
        Factors:  make(map[string]int),
    }

    // 1. Availability Check (Required)
    available, conflictReason := s.checkAvailability(ctx, staff, visit)
    score.Available = available
    score.ConflictReason = conflictReason
    if !available {
        score.Score = 0
        return score
    }
    score.Factors["availability"] = 60

    // 2. Workload Balance (0-40 points)
    workloadScore := s.calculateWorkloadScore(ctx, staff, visit.VisitDate)
    score.Factors["workload_balance"] = workloadScore

    // 3. Performance Score (0-35 points)
    performanceScore := s.calculatePerformanceScore(ctx, staff)
    score.Factors["performance"] = performanceScore

    // 4. Geographic Match (0-30 points)
    geoScore := s.calculateGeographicScore(staff, property)
    score.Factors["geographic_match"] = geoScore

    // 5. Expertise Match (0-25 points)
    expertiseScore := s.calculateExpertiseScore(staff, property)
    score.Factors["expertise_match"] = expertiseScore

    // 6. Language Match (0-20 points)
    languageScore := s.calculateLanguageScore(staff, prospect)
    score.Factors["language_match"] = languageScore

    // 7. Previous Interaction (0-15 points)
    previousScore := s.calculatePreviousContactScore(ctx, staff, prospect)
    score.Factors["previous_contact"] = previousScore

    // Total score
    score.Score = score.Factors["availability"] +
                   workloadScore +
                   performanceScore +
                   geoScore +
                   expertiseScore +
                   languageScore +
                   previousScore

    return score
}

// ... implementation of scoring functions ...
```

#### Conflict Detection System

```go
func (s *IntelligentScheduler) DetectConflicts(
    ctx context.Context,
    staff *domain.User,
    proposedVisit *domain.PropertyVisit,
) ([]ConflictDetails, error) {

    conflicts := []ConflictDetails{}

    // 1. Check for direct time overlap
    existingVisits, err := s.visitRepo.GetVisitsByStaffAndDate(
        ctx,
        staff.ID,
        proposedVisit.VisitDate,
    )
    if err != nil {
        return nil, err
    }

    for _, existing := range existingVisits {
        if s.hasTimeOverlap(existing, proposedVisit) {
            conflicts = append(conflicts, ConflictDetails{
                Type: "direct_overlap",
                ExistingVisit: existing,
                Message: "Direct time conflict with existing visit",
            })
        }
    }

    // 2. Check for travel time violations
    if len(existingVisits) > 0 {
        sorted := s.sortVisitsByTime(existingVisits)

        // Find visits before and after proposed visit
        previousVisit := s.findPreviousVisit(sorted, proposedVisit)
        nextVisit := s.findNextVisit(sorted, proposedVisit)

        if previousVisit != nil {
            travelTime := s.calculateTravelTime(
                previousVisit.PropertyAddress,
                proposedVisit.PropertyAddress,
            )
            bufferTime := time.Duration(staff.BufferTimeMinutes) * time.Minute
            requiredGap := travelTime + bufferTime

            actualGap := proposedVisit.VisitTime.Sub(previousVisit.EndTime)
            if actualGap < requiredGap {
                conflicts = append(conflicts, ConflictDetails{
                    Type: "travel_time_insufficient",
                    ExistingVisit: previousVisit,
                    RequiredGap: requiredGap,
                    ActualGap: actualGap,
                    Message: fmt.Sprintf(
                        "Insufficient travel time: need %d min, only have %d min",
                        int(requiredGap.Minutes()),
                        int(actualGap.Minutes()),
                    ),
                })
            }
        }
    }

    // 3. Check workload limits
    dailyVisits := len(existingVisits) + 1
    if dailyVisits > staff.MaxVisitsPerDay {
        conflicts = append(conflicts, ConflictDetails{
            Type: "daily_limit_exceeded",
            Message: fmt.Sprintf(
                "Exceeds daily visit limit: %d/%d",
                dailyVisits,
                staff.MaxVisitsPerDay,
            ),
        })
    }

    // 4. Check for time-off blocks
    timeOff, err := s.availabilityRepo.GetTimeOff(
        ctx,
        staff.ID,
        proposedVisit.VisitDate,
    )
    if err == nil && timeOff != nil {
        conflicts = append(conflicts, ConflictDetails{
            Type: "time_off_block",
            Message: fmt.Sprintf("Staff has time off: %s", timeOff.Reason),
        })
    }

    return conflicts, nil
}
```

---

### 8. Best Practices & Recommendations

#### Agency Configuration Guidelines

**Small Agencies (1-3 Staff):**
- Use simple round-robin assignment
- Weekly team calendar sync meetings
- Manual override when needed
- Google Calendar integration sufficient

**Medium Agencies (4-10 Staff):**
- Enable intelligent auto-assignment
- Performance-based weighting at 35%
- Geographic optimization for route efficiency
- Both Google Calendar and Outlook support
- Weekly workload rebalancing

**Large Agencies (10+ Staff):**
- Full intelligent assignment with ML optimization
- Specialized staff roles (luxury, commercial, residential)
- Real-time conflict detection and resolution
- Dedicated scheduling coordinator role
- Daily automated workload reports
- Integration with CRM and external calendars

#### Performance Optimization Tips

1. **Cluster Visits Geographically:**
   - Group visits in same neighborhood on same day
   - Reduces travel time and fuel costs
   - Increases visits per day capacity

2. **Balance Workload Proactively:**
   - Monitor staff workload weekly
   - Redistribute before burnout occurs
   - Recognize and reward high performers

3. **Use Performance Data for Training:**
   - Identify low-converting agents early
   - Share best practices from top performers
   - Provide targeted coaching and mentoring

4. **Optimize for Prospect Preferences:**
   - Match agent expertise to property type
   - Assign multilingual agents when needed
   - Consider prospect's preferred communication style

5. **Monitor Calendar Sync Health:**
   - Set up alerts for sync failures
   - Verify bidirectional sync is working
   - Test mobile calendar notifications

---

## Visit Feedback & Preference Analysis

### 1. Prospect Feedback Form (Mobile-First)

**Purpose:** Capture prospect's honest impressions immediately after visit

**Sent via WhatsApp Link (2 hours after visit):**
```
┌─────────────────────────────────────────┐
│  MAAGI Real Estate                      │
│  Sent at 5:00 PM                        │
├─────────────────────────────────────────┤
│                                          │
│  Bonjour John! 👋                       │
│                                          │
│  Merci d'avoir visité l'appartement     │
│  de Cocody aujourd'hui avec Marie.      │
│                                          │
│  Aidez-nous à mieux vous servir:        │
│  Donnez votre avis sur la propriété     │
│  (2 minutes)                             │
│                                          │
│  [📝 Donnez votre avis]                 │
│                                          │
│  (Votre retour nous aide à vous         │
│  proposer des propriétés qui            │
│  correspondent mieux à vos besoins)     │
│                                          │
└─────────────────────────────────────────┘
```

**Feedback Form (Mobile Web):**
```
┌─────────────────────────────────────────┐
│  📝 Feedback: 3BR Apartment, Cocody     │
├─────────────────────────────────────────┤
│                                          │
│  Comment avez-vous trouvé cette         │
│  propriété?                              │
│                                          │
│  ⭐ Note Générale                        │
│  ┌──────────────────────────────────┐  │
│  │  ☆ ☆ ☆ ☆ ☆  →  ⭐⭐⭐⭐⭐        │  │
│  │  (Touchez pour noter)             │  │
│  └──────────────────────────────────┘  │
│                                          │
│  ─────────────────────────────────────  │
│                                          │
│  Ce que vous avez aimé:                 │
│  ┌──────────────────────────────────┐  │
│  │  ☑ Emplacement                   │  │
│  │  ☑ Cuisine moderne               │  │
│  │  ☑ Parking                       │  │
│  │  ☑ Sécurité                      │  │
│  │  ☐ Taille des chambres           │  │
│  │  ☐ Luminosité                    │  │
│  │  ☐ Vue                           │  │
│  │  ☐ Calme du quartier             │  │
│  │  ☐ Proximité services            │  │
│  │  ☐ État général                  │  │
│  └──────────────────────────────────┘  │
│                                          │
│  Ce qui vous préoccupe:                 │
│  ┌──────────────────────────────────┐  │
│  │  ☑ Distance au travail           │  │
│  │  ☐ Loyer trop élevé              │  │
│  │  ☐ Taille insuffisante           │  │
│  │  ☐ Besoin de rénovations         │  │
│  │  ☐ Bruit                         │  │
│  │  ☐ Sécurité insuffisante         │  │
│  │  ☐ Parking insuffisant           │  │
│  │  ☐ Autre: [____________]         │  │
│  └──────────────────────────────────┘  │
│                                          │
│  Commentaires (optionnel):              │
│  ┌──────────────────────────────────┐  │
│  │  Très bel appartement, j'adore   │  │
│  │  la cuisine et le parking. Mon   │  │
│  │  seul souci est la distance à    │  │
│  │  mon bureau (15km).              │  │
│  │  ________________________________│  │
│  └──────────────────────────────────┘  │
│                                          │
│  Niveau d'intérêt:                      │
│  ┌──────────────────────────────────┐  │
│  │  ○ Pas intéressé                 │  │
│  │  ○ Peut-être                     │  │
│  │  ● Très intéressé                │  │
│  │  ○ Prêt à postuler               │  │
│  └──────────────────────────────────┘  │
│                                          │
│  Prochaines étapes?                     │
│  ┌──────────────────────────────────┐  │
│  │  ● Je veux réfléchir             │  │
│  │  ☐ Montrez-moi des options       │  │
│  │    plus proches de mon travail   │  │
│  │  ☐ Programmer une 2ème visite    │  │
│  │  ☐ Je veux postuler              │  │
│  └──────────────────────────────────┘  │
│                                          │
│  [Soumettre le feedback ✓]              │
│                                          │
└─────────────────────────────────────────┘
```

---

### 2. Visit History & Comparison View

**Purpose:** Help prospect compare all properties they've visited

```
┌─────────────────────────────────────────────────────────────┐
│  📊 My Property Visits - John Doe              [Prospect Portal]│
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  [All Visits (3)] [High Rated (1)] [Interested (2)] [Applied (0)]│
│                                                               │
│  ─────────────────────────────────────────────────────────  │
│                                                               │
│  ⭐⭐⭐⭐⭐ Very Interested                                     │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  📷                3BR Modern Apartment                │   │
│  │  [IMG]             Cocody, near Riviera Golf           │   │
│  │                                                         │   │
│  │  Visited: Nov 14, 2025 at 2:00 PM                     │   │
│  │  Agent: Marie Laurent                                 │   │
│  │                                                         │   │
│  │  Your Rating: ⭐⭐⭐⭐⭐ (5/5)                            │   │
│  │                                                         │   │
│  │  ✓ What you liked:                                    │   │
│  │    • Modern kitchen  • Parking  • Security            │   │
│  │                                                         │   │
│  │  ⚠️ Your concerns:                                     │   │
│  │    • Distance to work (15km)                          │   │
│  │                                                         │   │
│  │  💰 350,000 XOF/month                                 │   │
│  │  🏠 3 beds • 2 baths • 120m²                          │   │
│  │                                                         │   │
│  │  Status: Thinking about it                            │   │
│  │                                                         │   │
│  │  [📅 Schedule 2nd Visit] [📋 Apply Now] [📷 Photos]   │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  ⭐⭐⭐ Somewhat Interested                                   │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  📷                2BR Luxury Apartment                │   │
│  │  [IMG]             Cocody, with Pool                   │   │
│  │                                                         │   │
│  │  Visited: Nov 12, 2025 at 10:00 AM                    │   │
│  │  Agent: Sophie Koné                                   │   │
│  │                                                         │   │
│  │  Your Rating: ⭐⭐⭐ (3/5)                               │   │
│  │                                                         │   │
│  │  ✓ What you liked:                                    │   │
│  │    • Pool  • Location  • Modern                       │   │
│  │                                                         │   │
│  │  ⚠️ Your concerns:                                     │   │
│  │    • Only 2 bedrooms  • Rent too high                 │   │
│  │                                                         │   │
│  │  💰 420,000 XOF/month (Above budget)                  │   │
│  │  🏠 2 beds • 2 baths • 95m²                           │   │
│  │                                                         │   │
│  │  Status: Above budget                                 │   │
│  │                                                         │   │
│  │  [📷 Photos] [❌ Not Interested]                       │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  ⭐⭐ Not Interested                                         │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  📷                3BR Apartment                       │   │
│  │  [IMG]             Plateau                             │   │
│  │                                                         │   │
│  │  Visited: Nov 10, 2025 at 4:00 PM                     │   │
│  │  Agent: Marie Laurent                                 │   │
│  │                                                         │   │
│  │  Your Rating: ⭐⭐ (2/5)                                │   │
│  │                                                         │   │
│  │  ⚠️ Your concerns:                                     │   │
│  │    • Too noisy  • Needs renovation  • No parking      │   │
│  │                                                         │   │
│  │  💰 280,000 XOF/month (Below budget)                  │   │
│  │  🏠 3 beds • 1 bath • 100m²                           │   │
│  │                                                         │   │
│  │  Status: Not interested                               │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📊 [Compare All Properties]                                 │
└─────────────────────────────────────────────────────────────┘
```

---

### 3. Side-by-Side Property Comparison

**Purpose:** Visual comparison tool for decision-making

```
┌─────────────────────────────────────────────────────────────┐
│  📊 Compare Properties (2 selected)          [Prospect Portal]│
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  ┌─────────────────────┬─────────────────────┐             │
│  │ 3BR Modern, Cocody  │ 2BR Luxury, Cocody  │             │
│  ├─────────────────────┼─────────────────────┤             │
│  │ [Photo Gallery]     │ [Photo Gallery]     │             │
│  ├─────────────────────┼─────────────────────┤             │
│  │ Your Rating         │ Your Rating         │             │
│  │ ⭐⭐⭐⭐⭐ (5/5)        │ ⭐⭐⭐ (3/5)          │             │
│  ├─────────────────────┼─────────────────────┤             │
│  │ Monthly Rent        │ Monthly Rent        │             │
│  │ 350,000 XOF ✓       │ 420,000 XOF ⚠️      │             │
│  │ (In budget)         │ (Above budget)      │             │
│  ├─────────────────────┼─────────────────────┤             │
│  │ Bedrooms            │ Bedrooms            │             │
│  │ 3 ✓                 │ 2 ⚠️                │             │
│  ├─────────────────────┼─────────────────────┤             │
│  │ Bathrooms           │ Bathrooms           │             │
│  │ 2 ✓                 │ 2 ✓                 │             │
│  ├─────────────────────┼─────────────────────┤             │
│  │ Size                │ Size                │             │
│  │ 120 m² ✓            │ 95 m²               │             │
│  ├─────────────────────┼─────────────────────┤             │
│  │ Parking             │ Parking             │             │
│  │ Yes (2 spaces) ✓    │ Yes (1 space) ✓     │             │
│  ├─────────────────────┼─────────────────────┤             │
│  │ Security            │ Security            │             │
│  │ 24/7 ✓              │ 24/7 ✓              │             │
│  ├─────────────────────┼─────────────────────┤             │
│  │ Pool                │ Pool                │             │
│  │ No                  │ Yes ⭐              │             │
│  ├─────────────────────┼─────────────────────┤             │
│  │ Distance to Work    │ Distance to Work    │             │
│  │ 15 km ⚠️            │ 12 km ⚠️            │             │
│  ├─────────────────────┼─────────────────────┤             │
│  │ What You Liked      │ What You Liked      │             │
│  │ • Modern kitchen    │ • Pool              │             │
│  │ • Parking           │ • Location          │             │
│  │ • Security          │ • Modern            │             │
│  ├─────────────────────┼─────────────────────┤             │
│  │ Your Concerns       │ Your Concerns       │             │
│  │ • Distance to work  │ • Only 2 bedrooms   │             │
│  │                     │ • Above budget      │             │
│  ├─────────────────────┼─────────────────────┤             │
│  │ Interest Level      │ Interest Level      │             │
│  │ Very Interested ❤️  │ Somewhat Interested │             │
│  ├─────────────────────┼─────────────────────┤             │
│  │ [📋 Apply Now]      │ [❌ Remove]          │             │
│  │ [📅 2nd Visit]      │ [📷 View Photos]     │             │
│  └─────────────────────┴─────────────────────┘             │
│                                                               │
│  [+ Add Property to Compare] [Print Comparison] [Share]      │
└─────────────────────────────────────────────────────────────┘
```

**Comparison Features:**
- Side-by-side visual layout
- Highlight differences (✓ advantage, ⚠️ concern)
- Your ratings and feedback displayed
- Budget compatibility check
- Direct action buttons (Apply, Schedule visit)

---

### 4. Preference Learning Algorithm

**Purpose:** Backend service that analyzes visit data to understand prospect preferences

**Data Points Collected:**
- Properties visited (location, type, size, price, features)
- Star ratings (1-5 for each property)
- Liked features (checkboxes selected)
- Concerns raised (checkboxes selected + text)
- Interest level (not interested → ready to apply)
- Next steps chosen (think, see more, revisit, apply)
- Time spent viewing property details
- Questions asked during visit (from agent notes)

**Preference Profile Generated:**
```json
{
  "prospect_id": "uuid",
  "preference_profile": {
    "locations": {
      "preferred": ["Cocody", "Plateau"],
      "avoided": ["Marcory"],
      "confidence": 0.85
    },
    "property_type": {
      "preferred": "apartment",
      "confidence": 1.0
    },
    "bedrooms": {
      "min": 2,
      "max": 3,
      "ideal": 3,
      "confidence": 0.9
    },
    "budget": {
      "stated_max": 400000,
      "actual_comfort_zone": 360000,
      "will_stretch_for": ["modern_kitchen", "parking", "security"],
      "confidence": 0.75
    },
    "must_have_features": [
      {"feature": "parking", "importance": 0.95},
      {"feature": "security", "importance": 0.92},
      {"feature": "modern_kitchen", "importance": 0.88}
    ],
    "nice_to_have_features": [
      {"feature": "pool", "importance": 0.6},
      {"feature": "generator", "importance": 0.55}
    ],
    "deal_breakers": [
      {"issue": "no_parking", "severity": 0.9},
      {"issue": "distance_to_work_over_20km", "severity": 0.85},
      {"issue": "needs_major_renovation", "severity": 0.8}
    ],
    "price_sensitivity": 0.7,
    "decision_speed": "deliberate",
    "conversion_probability": 0.78,
    "predicted_close_date": "2025-11-30",
    "recommended_next_properties": [
      "PROP-2025-003456",
      "PROP-2025-003789"
    ]
  },
  "last_updated": "2025-11-14T17:30:00Z"
}
```

**Usage:**
- Auto-recommend properties with high match scores
- Prioritize properties that meet must-haves and avoid deal-breakers
- Alert agents when perfect-match properties become available
- Segment prospects for targeted marketing campaigns

---

## Application & Vetting Integration

### 1. Transition from Interested Prospect to Applicant

**Trigger:** Prospect clicks "Apply Now" after visit

**Application Initiation Flow:**
```
┌─────────────────────────────────────────────────────────────┐
│  📋 Start Application - 3BR Modern Apartment    [Prospect Portal]│
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  🎉 Great choice! Let's get your application started.        │
│                                                               │
│  📋 Application Checklist                                    │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  To apply for this property, you'll need:            │   │
│  │                                                        │   │
│  │  Personal Information:                               │   │
│  │  ☐ Full legal name and date of birth                │   │
│  │  ☐ Current address                                   │   │
│  │  ☐ National ID (CNI) or Passport                    │   │
│  │                                                        │   │
│  │  Employment Information:                             │   │
│  │  ☐ Current employer and position                    │   │
│  │  ☐ Employment letter (last 3 months)                │   │
│  │  ☐ Salary slips (last 3 months)                     │   │
│  │                                                        │   │
│  │  Financial Information:                              │   │
│  │  ☐ Bank statements (last 3 months)                  │   │
│  │  ☐ Tax clearance certificate (optional)             │   │
│  │                                                        │   │
│  │  Rental History (if applicable):                    │   │
│  │  ☐ Previous landlord contact                        │   │
│  │  ☐ Proof of rent payments                           │   │
│  │                                                        │   │
│  │  Guarantor Information:                              │   │
│  │  ☐ Guarantor full name and contact                  │   │
│  │  ☐ Guarantor ID copy                                │   │
│  │  ☐ Guarantor employment/income proof                │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  ⏱️ Estimated Time to Complete: 20-30 minutes               │
│  (You can save and return anytime)                          │
│                                                               │
│  💰 Application Fees                                         │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Application processing fee: 10,000 XOF              │   │
│  │  (Refundable if application is rejected)             │   │
│  │                                                        │   │
│  │  Background check fee: 15,000 XOF                    │   │
│  │  (Non-refundable - covers credit & employment check) │   │
│  │                                                        │   │
│  │  Total Due Now: 25,000 XOF                           │   │
│  │  Payment Methods: Mobile Money, Bank Transfer        │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  ℹ️ Application Process Timeline                            │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  1. Submit application & documents    (Today)        │   │
│  │  2. Document verification             (1-2 days)     │   │
│  │  3. Background & credit check         (3-5 days)     │   │
│  │  4. Interview with legal dept         (After check)  │   │
│  │  5. Approval decision                 (1-2 days)     │   │
│  │                                                        │   │
│  │  Total: 7-10 business days typically                │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  [📱 Save for Later]                   [Continue to Apply →] │
└─────────────────────────────────────────────────────────────┘
```

**Status Update (Auto-sent when application submitted):**
```
┌─────────────────────────────────────────┐
│  MAAGI Real Estate                      │
│  Sent at 6:45 PM                        │
├─────────────────────────────────────────┤
│                                          │
│  ✅ Application reçue!                  │
│                                          │
│  Merci John! Votre candidature pour     │
│  le 3BR Apartment à Cocody a été        │
│  soumise avec succès.                   │
│                                          │
│  📋 Numéro de dossier: APP-2025-001234  │
│                                          │
│  Prochaines étapes:                     │
│  1. Vérification documents (1-2 jours)  │
│  2. Enquête de solvabilité (3-5 jours)  │
│  3. Entretien                           │
│  4. Décision finale                     │
│                                          │
│  Vous recevrez des mises à jour par     │
│  WhatsApp à chaque étape.               │
│                                          │
│  [📊 Suivre ma candidature]             │
│  [💬 Questions? Contactez-nous]         │
│                                          │
└─────────────────────────────────────────┘
```

---

### 2. Application Status Tracking (Prospect View)

**Purpose:** Real-time visibility into application progress

```
┌─────────────────────────────────────────────────────────────┐
│  📊 Application Status - APP-2025-001234    [Prospect Portal]│
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  🏠 Property: 3BR Modern Apartment, Cocody                   │
│  📅 Applied: November 14, 2025                               │
│  ⏱️ Processing Time: 3 days (of 7-10 days estimated)        │
│                                                               │
│  ─────────────────────────────────────────────────────────  │
│                                                               │
│  📋 Application Timeline                                     │
│  ┌──────────────────────────────────────────────────────┐   │
│  │                                                        │   │
│  │  ✅ Application Submitted           Nov 14, 6:30 PM   │   │
│  │     All required documents received                   │   │
│  │                                                        │   │
│  │  ✅ Document Verification           Nov 15, 10:00 AM  │   │
│  │     ✓ ID verified                                     │   │
│  │     ✓ Employment letter approved                     │   │
│  │     ✓ Bank statements reviewed                       │   │
│  │                                                        │   │
│  │  ⏳ Background Check                In Progress       │   │
│  │     ✓ Credit check: Complete (Score: Good)           │   │
│  │     ✓ Employment verification: Complete              │   │
│  │     ⏳ Reference check: Pending (2 of 2 contacted)    │   │
│  │     ○ Rental history: Pending                        │   │
│  │                                                        │   │
│  │  ○ Interview Scheduled              Pending           │   │
│  │     Will be scheduled after background check         │   │
│  │                                                        │   │
│  │  ○ Final Decision                   Pending           │   │
│  │                                                        │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📊 Vetting Score: 78/100                  [Good Standing ✓] │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Identity Verification:    ████████████████░░ 95/100  │   │
│  │  Employment Status:        ██████████████░░░░ 85/100  │   │
│  │  Financial Capacity:       ████████████░░░░░░ 75/100  │   │
│  │  Credit History:           ██████████████░░░░ 80/100  │   │
│  │  Rental History:           ░░░░░░░░░░░░░░░░░░ Pending │   │
│  │  References:               ░░░░░░░░░░░░░░░░░░ Pending │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  ℹ️ Next Step: Reference Check                              │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  We're currently contacting your references:         │   │
│  │  • Previous employer ⏳ Contacted today               │   │
│  │  • Previous landlord ⏳ Contacted today               │   │
│  │                                                        │   │
│  │  Expected completion: November 17, 2025              │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📧 Recent Updates                           [View All (5)]  │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Nov 16, 2:15 PM - Employment verified successfully  │   │
│  │  Nov 16, 10:30 AM - Credit check complete (Good)     │   │
│  │  Nov 15, 3:45 PM - Reference contacts sent           │   │
│  │  Nov 15, 10:00 AM - Documents approved               │   │
│  │  Nov 14, 6:30 PM - Application submitted             │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  💬 Questions or Updates?                                    │
│  [📞 Call Agent] [💬 Send Message] [📧 Email Support]        │
│                                                               │
└─────────────────────────────────────────────────────────────┘
```

**WhatsApp Status Updates (Auto-sent at each stage):**
1. Application Received
2. Documents Verified
3. Background Check Started
4. Background Check Complete
5. Interview Scheduled
6. Interview Complete
7. Final Decision (Approved/Rejected)

---

## Prospect Dashboard & Analytics

### 1. Agency Prospect Pipeline Dashboard

**Purpose:** High-level overview of all prospects and conversion funnel

```
┌─────────────────────────────────────────────────────────────┐
│  📊 Prospect Pipeline Dashboard          [Agency Dashboard]  │
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  [November 2025 ▼] [This Month] [Last 30 Days] [Custom]     │
│                                                               │
│  📈 Conversion Funnel                                        │
│  ┌──────────────────────────────────────────────────────┐   │
│  │                                                        │   │
│  │  Leads          ████████████████████████ 145  100%   │   │
│  │                 ↓ 82% conversion                      │   │
│  │  Contacted      ████████████████████░░░░ 119  82%    │   │
│  │                 ↓ 71% conversion                      │   │
│  │  Viewing        ████████████████░░░░░░░░  85  59%    │   │
│  │                 ↓ 48% conversion                      │   │
│  │  Interested     ██████████░░░░░░░░░░░░░░  41  28%    │   │
│  │                 ↓ 78% conversion                      │   │
│  │  Applicant      ████████░░░░░░░░░░░░░░░░  32  22%    │   │
│  │                 ↓ 91% conversion                      │   │
│  │  In Vetting     ███████░░░░░░░░░░░░░░░░░  29  20%    │   │
│  │                 ↓ 86% conversion                      │   │
│  │  Approved       ██████░░░░░░░░░░░░░░░░░░  25  17%    │   │
│  │                 ↓ 92% conversion                      │   │
│  │  Renter         █████░░░░░░░░░░░░░░░░░░░  23  16%    │   │
│  │                                                        │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  🎯 Key Metrics (vs. Last Month)                            │
│  ┌────────────┬────────────┬────────────┬────────────┐      │
│  │ New Leads  │ Visit Rate │ Apply Rate │ Close Rate │      │
│  │ 145        │ 59%        │ 22%        │ 16%        │      │
│  │ +12% ↑     │ +5% ↑      │ -3% ↓      │ +2% ↑      │      │
│  └────────────┴────────────┴────────────┴────────────┘      │
│                                                               │
│  📊 Lead Sources (November 2025)                             │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Facebook Ads          67  │██████████████░░ 46%     │   │
│  │  Instagram Organic     29  │██████░░░░░░░░░░ 20%     │   │
│  │  Website Form          22  │█████░░░░░░░░░░░ 15%     │   │
│  │  Referrals             15  │███░░░░░░░░░░░░░ 10%     │   │
│  │  Walk-in               12  │██░░░░░░░░░░░░░░  8%     │   │
│  │  LinkedIn               0  │░░░░░░░░░░░░░░░░  0%     │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  ⏱️ Average Time to Convert                                 │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Lead → First Contact:      1.2 days  (Target: <1)   │   │
│  │  First Contact → Visit:     3.5 days  (Target: <3)   │   │
│  │  Visit → Application:       5.8 days  (Target: <7)   │   │
│  │  Application → Approval:    8.2 days  (Target: <10)  │   │
│  │  Approval → Lease Signed:   4.1 days  (Target: <5)   │   │
│  │  ────────────────────────────────────────────────     │   │
│  │  TOTAL (Lead → Lease):     22.8 days  (Target: <30) ✓│   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  🚨 Attention Needed (23)                    [View All →]   │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  🔴 Hot leads not contacted (8)                       │   │
│  │     Action: Assign and reach out within 24h          │   │
│  │                                                        │   │
│  │  🟡 Visits scheduled but no follow-up (15)           │   │
│  │     Action: Send feedback request                    │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  [📊 Detailed Reports] [📧 Export] [⚙️ Configure Alerts]     │
└─────────────────────────────────────────────────────────────┘
```

---

### 2. Staff Performance Dashboard

**Purpose:** Track individual agent performance with prospects

```
┌─────────────────────────────────────────────────────────────┐
│  👥 Agent Performance - November 2025    [Agency Dashboard]  │
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  Top Performers 🏆                                           │
│  ┌──────────────────────────────────────────────────────┐   │
│  │                                                        │   │
│  │  1. Marie Laurent                     25 conversions  │   │
│  │     📊 Stats: 78 leads → 25 renters (32% rate) 🔥     │   │
│  │     ⭐ Rating: 4.8/5 (from 67 prospect reviews)       │   │
│  │     ⏱️ Avg. time to convert: 19 days                  │   │
│  │     💰 Revenue: 8,750,000 XOF (commissions)           │   │
│  │                                                        │   │
│  │  2. Sophie Koné                       21 conversions  │   │
│  │     📊 Stats: 89 leads → 21 renters (24% rate)        │   │
│  │     ⭐ Rating: 4.9/5 (from 54 prospect reviews)       │   │
│  │     ⏱️ Avg. time to convert: 22 days                  │   │
│  │     💰 Revenue: 7,350,000 XOF                         │   │
│  │                                                        │   │
│  │  3. Jean Kouadio                      18 conversions  │   │
│  │     📊 Stats: 95 leads → 18 renters (19% rate)        │   │
│  │     ⭐ Rating: 4.6/5 (from 48 prospect reviews)       │   │
│  │     ⏱️ Avg. time to convert: 25 days                  │   │
│  │     💰 Revenue: 6,300,000 XOF                         │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📊 Detailed Metrics by Agent                [View All (12)] │
│  ┌──────────────────────────────────────────────────────┐   │
│  │ Agent           Leads  Visits  Apps  Closed  Rate    │   │
│  ├──────────────────────────────────────────────────────┤   │
│  │ Marie Laurent    78     52     38     25    32% 🔥   │   │
│  │ Sophie Koné      89     48     32     21    24%      │   │
│  │ Jean Kouadio     95     41     27     18    19%      │   │
│  │ Emma Diallo      42     28     19     12    29%      │   │
│  │ Yao Mensah       56     31     18      9    16%      │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  ⭐ Prospect Satisfaction by Agent                           │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Sophie Koné       ████████████████████ 4.9/5        │   │
│  │  Marie Laurent     ████████████████████ 4.8/5        │   │
│  │  Emma Diallo       ███████████████████░ 4.7/5        │   │
│  │  Jean Kouadio      ██████████████████░░ 4.6/5        │   │
│  │  Yao Mensah        █████████████████░░░ 4.5/5        │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  [📊 Full Performance Report] [📧 Export] [🎯 Set Targets]   │
└─────────────────────────────────────────────────────────────┘
```

---

## Mobile Experience

All prospect management features are mobile-responsive with:
- **Progressive Web App (PWA)** for offline capability
- **Native-like experience** on mobile browsers
- **Camera integration** for document capture
- **Push notifications** for visit reminders and status updates
- **WhatsApp deep linking** for seamless communication
- **Google Maps integration** for navigation to properties

---

## Technical Architecture

### Domain Models

#### Prospect (Enhanced)
```go
type Prospect struct {
    BaseModel

    // Identity
    FirstName         string
    LastName          string
    Email             string
    Phone             string
    WhatsApp          string
    PreferredLanguage string // "fr" or "en"
    PreferredContact  []string // ["whatsapp", "phone", "email"]

    // Source Attribution
    SourceCategory    string // social_media, website, referral, walk_in, etc.
    SourcePlatform    string // facebook, instagram, linkedin, etc.
    SourceCampaign    string // Campaign/ad identifier
    ReferrerName      string // If referral
    FirstContactDate  time.Time
    FirstContactChannel string // whatsapp, phone, email, in_person

    // Assignment
    AssignedTo        domain.ID // Staff member
    AssignedAt        *time.Time

    // Property Preferences
    PropertyType      []string // apartment, house, villa, studio
    PreferredLocations []string // Cocody, Plateau, etc.
    BudgetMin         int64
    BudgetMax         int64
    BedroomsMin       int
    BedroomsMax       int
    BathroomsMin      int
    RequiredFeatures  []string // parking, security, pool, etc.
    MoveInDate        string // flexible, asap, specific_date
    MoveInDateSpecific *time.Time

    // Status
    Status            ProspectStatus
    QualityScore      int // 0-100 (based on profile completeness, engagement)
    EngagementLevel   string // cold, warm, hot
    ConversionProbability float64 // 0-1

    // Tracking
    VisitCount        int
    ApplicationCount  int
    LastActivity      time.Time
    Notes             []Note // Staff notes
}

type ProspectStatus string
const (
    ProspectStatusLead          ProspectStatus = "lead"
    ProspectStatusContacted     ProspectStatus = "contacted"
    ProspectStatusViewing       ProspectStatus = "viewing"
    ProspectStatusInterested    ProspectStatus = "interested"
    ProspectStatusApplicant     ProspectStatus = "applicant"
    ProspectStatusInVetting     ProspectStatus = "in_vetting"
    ProspectStatusApproved      ProspectStatus = "approved"
    ProspectStatusRenter        ProspectStatus = "renter"
    ProspectStatusNotInterested ProspectStatus = "not_interested"
    ProspectStatusLost          ProspectStatus = "lost"
    ProspectStatusRejected      ProspectStatus = "rejected"
)
```

#### PropertyVisit (New)
```go
type PropertyVisit struct {
    BaseModel

    // Participants
    ProspectID        domain.ID
    PropertyID        domain.ID
    AssignedStaffID   domain.ID

    // Scheduling
    ScheduledAt       time.Time
    Duration          int // minutes
    MeetingPoint      string

    // Status
    Status            VisitStatus // scheduled, completed, cancelled, no_show
    CompletedAt       *time.Time
    CancelledAt       *time.Time
    CancellationReason string

    // Agent Notes (during visit)
    AgentNotes        string
    ProspectInterestLevel string // not_interested, somewhat, very, ready_to_apply

    // Follow-up
    FollowUpScheduled bool
    FollowUpDate      *time.Time
    FollowUpNotes     string
}

type VisitStatus string
const (
    VisitStatusScheduled VisitStatus = "scheduled"
    VisitStatusCompleted VisitStatus = "completed"
    VisitStatusCancelled VisitStatus = "cancelled"
    VisitStatusNoShow    VisitStatus = "no_show"
)
```

#### VisitFeedback (New)
```go
type VisitFeedback struct {
    BaseModel

    // Reference
    VisitID           domain.ID
    ProspectID        domain.ID
    PropertyID        domain.ID

    // Ratings
    OverallRating     int // 1-5 stars

    // Liked/Disliked Features
    LikedFeatures     []string // parking, kitchen, security, etc.
    Concerns          []string // distance, price, size, etc.
    Comments          string

    // Interest Level
    InterestLevel     string // not_interested, maybe, very_interested, ready_to_apply

    // Next Steps
    WantToSeeMore     bool
    WantSecondVisit   bool
    ReadyToApply      bool
    NeedTimeToThink   bool

    // Submission
    SubmittedAt       time.Time
    SubmittedVia      string // whatsapp_link, email_link, portal, sms_link
}
```

#### PreferenceProfile (New)
```go
type PreferenceProfile struct {
    BaseModel

    // Owner
    ProspectID        domain.ID

    // Learned Preferences
    PreferredLocations map[string]float64 // location: confidence_score
    AvoidedLocations  map[string]float64
    PreferredPropertyTypes map[string]float64

    // Budget Analysis
    StatedBudgetMax   int64
    ActualComfortZone int64
    WillStretchFor    []string // Features worth paying more for

    // Feature Importance (0-1 scores)
    MustHaveFeatures  map[string]float64
    NiceToHaveFeatures map[string]float64
    DealBreakers      map[string]float64

    // Behavioral
    PriceSensitivity  float64 // 0-1 (how much budget matters)
    DecisionSpeed     string // impulsive, normal, deliberate
    ConversionProbability float64 // 0-1
    PredictedCloseDate *time.Time

    // Recommendations
    RecommendedProperties []domain.ID
    MatchScores       map[domain.ID]float64 // property_id: match_score

    // Metadata
    LastUpdated       time.Time
    DataPoints        int // Number of visits analyzed
}
```

---

### API Endpoints

#### Prospect Management
```
POST   /api/v1/prospects                    # Create prospect/lead
GET    /api/v1/prospects/{id}               # Get prospect details
PUT    /api/v1/prospects/{id}               # Update prospect
GET    /api/v1/prospects                    # List prospects (paginated, filtered)
POST   /api/v1/prospects/search             # Advanced search
PUT    /api/v1/prospects/{id}/status        # Update status (lead → contacted → ...)
PUT    /api/v1/prospects/{id}/assign        # Assign to staff member
POST   /api/v1/prospects/{id}/notes         # Add note
GET    /api/v1/prospects/{id}/timeline      # Activity timeline
GET    /api/v1/prospects/{id}/preference-profile # Get preference analysis
```

#### Property Visits
```
POST   /api/v1/property-visits              # Schedule visit
GET    /api/v1/property-visits/{id}         # Get visit details
PUT    /api/v1/property-visits/{id}         # Update visit (reschedule)
DELETE /api/v1/property-visits/{id}         # Cancel visit
GET    /api/v1/property-visits              # List visits (filtered by prospect, property, agent, date)
POST   /api/v1/property-visits/{id}/complete # Mark as completed
POST   /api/v1/property-visits/{id}/no-show # Mark as no-show
GET    /api/v1/property-visits/calendar     # Calendar view for agent
```

#### Visit Feedback
```
POST   /api/v1/visit-feedback               # Submit feedback (prospect or agent)
GET    /api/v1/visit-feedback/{id}          # Get feedback
GET    /api/v1/visit-feedback?visit_id=X    # Get feedback for visit
GET    /api/v1/visit-feedback?prospect_id=X # Get all feedback by prospect
```

#### Analytics
```
GET    /api/v1/analytics/prospect-pipeline  # Conversion funnel data
GET    /api/v1/analytics/lead-sources       # Lead source performance
GET    /api/v1/analytics/agent-performance  # Staff performance metrics
GET    /api/v1/analytics/conversion-times   # Time-to-convert metrics
GET    /api/v1/analytics/property-popularity # Most-visited/liked properties
```

---

## Implementation Roadmap

### Phase 1: Core Prospect Management (Week 1-2)
- [ ] Create Prospect domain model with source attribution
- [ ] Implement prospect CRUD API
- [ ] Build lead capture form with source tracking
- [ ] Implement prospect quick profile view
- [ ] Add staff assignment logic

### Phase 2: Property Visit System (Week 3-4)
- [ ] Create PropertyVisit and VisitFeedback models
- [ ] Build visit scheduling wizard (4-step)
- [ ] Implement calendar view for agents
- [ ] Add visit confirmation notifications (WhatsApp, Email, SMS)
- [ ] Build mobile agent visit view
- [ ] Create prospect feedback form (mobile-first)

### Phase 3: Preference Analysis (Week 5)
- [ ] Create PreferenceProfile model
- [ ] Implement preference learning algorithm
- [ ] Build property recommendation engine with match scores
- [ ] Add visit history comparison view
- [ ] Implement side-by-side property comparison

### Phase 4: Application Integration (Week 6)
- [ ] Create application initiation flow
- [ ] Build application status tracking (prospect view)
- [ ] Integrate with existing vetting workflow
- [ ] Add progress notifications at each vetting stage

### Phase 5: Analytics & Dashboard (Week 7)
- [ ] Build prospect pipeline dashboard
- [ ] Implement conversion funnel visualization
- [ ] Create staff performance dashboard
- [ ] Add lead source attribution reports
- [ ] Build conversion time analytics

### Phase 6: Mobile Optimization (Week 8)
- [ ] Create PWA manifest and service worker
- [ ] Optimize all views for mobile
- [ ] Add camera integration for document capture
- [ ] Implement push notifications
- [ ] Add offline capability for visit feedback

---

**Document Version:** 1.0
**Last Updated:** 2025-11-09
**Status:** Shipped — code-verified 2026-08-08 (see docs/BACKLOG.md §B).
**Next Review:** 2025-11-16
