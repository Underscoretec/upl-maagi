# Prospect-to-Renter Workflow: UI/UX Proposal
**Date:** 2025-11-09
**Status:** Proposal
**Specification Reference:** `docs/specifications/000-MAAGI_SPECIFICATIONS-v2.md` (lines 229-290)

---

## Executive Summary

This document analyzes the current MAAGI prospect-to-renter implementation against the specification requirements in section "Tenant tracking" and proposes UI/UX enhancements to achieve full compliance.

### Current Implementation Status: 85% Complete

**Strengths:**
- ✅ Comprehensive 7-state prospect lifecycle state machine
- ✅ 7-step vetting workflow with external provider integration
- ✅ Saga pattern orchestration for workflow reliability
- ✅ Quality scoring (0-100) based on profile completeness
- ✅ Income-to-rent ratio validation (3x requirement)
- ✅ 51+ renter portal views with full self-service capabilities
- ✅ 100+ REST API endpoints for complete CRUD operations
- ✅ Event-driven architecture with NATS JetStream
- ✅ Multi-language support (English/French)

**Critical Gaps Identified:**
- ❌ Social media integration for prospect sourcing
- ❌ Property visit tracking with prospect comments/ratings
- ❌ Interview process workflow and documentation
- ❌ Automated proforma invoice generation for rental fees
- ❌ Draft lease contract generation and customization
- ❌ Electronic signature integration for contracts
- ❌ Contract registration/legalization tracking with authorities
- ❌ Compliance visit reporting
- ❌ Move-in/move-out inspection workflows with media capture
- ❌ CIE/SODECI utility transfer tracking
- ❌ Automated rent reminders (WhatsApp/SMS/Email)
- ❌ Maintenance reporting with image/video upload
- ❌ Lease termination request workflow
- ❌ Exit inspection checklist
- ❌ Final account settlement with automatic calculations

---

## Detailed Gap Analysis

### Phase 1: Prospect Sourcing & Initial Contact
**Specification:** Lines 229-235 (Social media integration, first contact tracking)

**Current State:**
- ✅ Manual prospect creation via API/UI
- ✅ Basic contact information capture
- ✅ Prospect status tracking (prospect → applicant → in_vetting)
- ❌ No social media integration (Facebook, Instagram, LinkedIn)
- ❌ No first contact tracking (source, channel, referrer)
- ❌ No automated lead import from social platforms

**Gap Severity:** Medium - Manual workarounds exist but inefficient

---

### Phase 2: Property Visits & Interest Tracking
**Specification:** Lines 236-240 (Visit tracking, prospect comments/ratings)

**Current State:**
- ✅ Property listings available in system
- ✅ Prospect can view available properties
- ❌ No visit scheduling functionality
- ❌ No visit history tracking (date, time, duration)
- ❌ No prospect comments after visits
- ❌ No property rating by prospects
- ❌ No visit notes by agency staff

**Gap Severity:** High - Critical for understanding prospect preferences

**Proposed Solution:**
- Visit scheduling calendar integration
- Visit history log with timestamps
- Comment/rating interface for prospects
- Staff notes interface for internal observations
- Property comparison tool based on visit history

---

### Phase 3: Interview & Screening Process
**Specification:** Lines 241-245 (Interview with legal department, application submission)

**Current State:**
- ✅ Vetting workflow exists (7-step process)
- ✅ Identity verification, employment check, income verification
- ✅ Credit check, background check, reference verification
- ❌ No interview scheduling with legal department
- ❌ No interview notes/minutes capture
- ❌ No file opening form generation
- ❌ No structured interview questionnaire

**Gap Severity:** Medium - Vetting covers compliance but lacks interview documentation

**Proposed Solution:**
- Interview scheduling system with calendar integration
- Digital interview form with structured questions
- File opening form template generation
- Interview minutes recording and attachment
- Legal department assignment and notification

---

### Phase 4: Document Collection & File Management
**Specification:** Lines 246-251 (Document collection, proforma invoice)

**Current State:**
- ✅ Document upload capability exists in renter portal
- ✅ Document categorization and storage
- ✅ Document verification status tracking
- ❌ No automated proforma invoice generation
- ❌ No document checklist specific to prospect type
- ❌ No automated reminder for missing documents
- ❌ No document expiration tracking (e.g., ID cards, employment letters)

**Gap Severity:** Medium - Document system exists but lacks automation

**Proposed Solution:**
- Proforma invoice generation with rental fee calculations
- Dynamic document checklist based on prospect profile
- Automated email/SMS reminders for missing documents
- Document expiration alerts and renewal requests
- Bulk document download for complete prospect files

---

### Phase 5: Contract Generation & Signing
**Specification:** Lines 252-261 (Draft contract, electronic signature, registration)

**Current State:**
- ✅ Lease domain model exists with comprehensive attributes
- ✅ Lease status tracking (draft → active → terminated)
- ❌ No draft contract generation from templates
- ❌ No contract customization interface
- ❌ No electronic signature integration (DocuSign, Adobe Sign, etc.)
- ❌ No contract registration tracking with authorities
- ❌ No legalization workflow

**Gap Severity:** Critical - Manual contract creation is time-consuming and error-prone

**Proposed Solution:**
- Contract template library with merge fields
- Contract generation wizard with customization options
- Electronic signature integration (recommend DocuSign or Adobe Sign)
- Multi-party signature workflow (renter, owner, agency, guarantor)
- Contract registration tracking with local authorities
- Legalization checklist and status tracking
- Automated notifications for signature completion

---

### Phase 6: Property Delivery & Move-In
**Specification:** Lines 262-270 (Compliance visit, move-in inspection, utility transfers)

**Current State:**
- ✅ Lease activation tracked in system
- ❌ No compliance visit scheduling
- ❌ No compliance visit report generation
- ❌ No move-in inspection checklist
- ❌ No photo/video capture during inspection
- ❌ No meter reading capture (electricity, water)
- ❌ No CIE (electricity) transfer tracking
- ❌ No SODECI (water) transfer tracking
- ❌ No utility company notification automation

**Gap Severity:** Critical - Essential for legal compliance and dispute prevention

**Proposed Solution:**
- Compliance visit scheduling with agency staff assignment
- Digital compliance visit report with photos
- Move-in inspection mobile app with:
  - Room-by-room checklist
  - Photo/video capture for each area
  - Meter reading capture with photos
  - Digital signatures (renter + agency representative)
- Utility transfer workflow:
  - CIE transfer request generation
  - SODECI transfer request generation
  - Tracking of transfer completion
  - Integration with utility company APIs (if available)
- Automated notifications to utility companies

---

### Phase 7: Ongoing Lease Management
**Specification:** Lines 271-282 (Rent reminders, payment tracking, maintenance reporting)

**Current State:**
- ✅ Payment tracking exists in financial module
- ✅ Invoice generation for rent charges
- ✅ Payment history and receipts
- ✅ Maintenance request creation by renters
- ❌ No automated rent reminders (WhatsApp/SMS/Email)
- ❌ No multi-channel reminder system (5 days before, day of, day after)
- ❌ No late payment penalty automation
- ❌ No maintenance reporting with photo/video upload
- ❌ No maintenance priority assignment based on issue type

**Gap Severity:** High - Reminders are manual and time-consuming

**Proposed Solution:**
- Automated rent reminder system:
  - WhatsApp Business API integration (5 days before due date)
  - SMS gateway integration (day of due date)
  - Email reminders (day after due date if unpaid)
  - Customizable reminder templates with merge fields
- Enhanced maintenance reporting:
  - Mobile-first interface with camera integration
  - Photo/video upload with compression
  - Issue categorization and priority assignment
  - Real-time status updates
  - Renter notification when work is scheduled/completed
- Late payment tracking:
  - Automatic penalty calculation
  - Grace period configuration
  - Payment plan creation for overdue amounts

---

### Phase 8: Lease Termination & Move-Out
**Specification:** Lines 283-290 (Termination request, exit inspection, final account)

**Current State:**
- ✅ Lease termination status exists in domain model
- ✅ Lease end date tracking
- ❌ No termination request workflow
- ❌ No notice period validation (e.g., 3 months)
- ❌ No exit inspection scheduling
- ❌ No exit inspection checklist with damage assessment
- ❌ No final account calculation (rent balance, damages, security deposit)
- ❌ No security deposit refund workflow
- ❌ No utility disconnection tracking

**Gap Severity:** Critical - High dispute risk without proper exit process

**Proposed Solution:**
- Lease termination request system:
  - Renter-initiated termination request form
  - Notice period validation and countdown
  - Owner approval workflow
  - Automated notifications to all parties
- Exit inspection workflow:
  - Scheduling system with renter confirmation
  - Room-by-room inspection checklist
  - Damage assessment with photo evidence
  - Comparison with move-in inspection photos
  - Digital signatures
- Final account settlement:
  - Automatic calculation engine:
    - Outstanding rent balance
    - Utility arrears
    - Damage repair costs (with itemization)
    - Security deposit refund calculation
  - Final statement generation (PDF)
  - Payment request for amounts owed
  - Refund processing for security deposit
- Utility disconnection tracking:
  - CIE disconnection request
  - SODECI disconnection request
  - Final meter reading capture

---

## Proposed UI/UX Enhancements

### 1. Prospect Sourcing Dashboard (NEW)
**Location:** Agency Dashboard → Prospects → Sourcing

**Purpose:** Centralize lead generation and first contact tracking

**Key Features:**
```
┌─────────────────────────────────────────────────────────────┐
│  Prospect Sourcing Dashboard                    [+ Import]  │
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  📊 Lead Sources (Last 30 Days)                              │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Facebook Ads          45  │████████████░░░░░  60%   │   │
│  │  Instagram Organic     20  │█████░░░░░░░░░░░░  27%   │   │
│  │  LinkedIn              10  │██░░░░░░░░░░░░░░░  13%   │   │
│  │  Website Form           0  │░░░░░░░░░░░░░░░░░   0%   │   │
│  │  Referrals              0  │░░░░░░░░░░░░░░░░░   0%   │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📋 Recent Prospects                          [View All →]   │
│  ┌──────────────────────────────────────────────────────┐   │
│  │ Name         Source      First Contact  Status       │   │
│  ├──────────────────────────────────────────────────────┤   │
│  │ John Doe     Facebook    2025-11-08     New          │   │
│  │ Jane Smith   Instagram   2025-11-07     Contacted    │   │
│  │ Bob Johnson  LinkedIn    2025-11-06     Scheduled    │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  🔗 Social Media Integrations                                │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Facebook Lead Ads    [Connected ✓]  [Configure]    │   │
│  │  Instagram DMs        [Not Connected] [Connect]      │   │
│  │  LinkedIn InMail      [Not Connected] [Connect]      │   │
│  └──────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────┘
```

**Technical Requirements:**
- Facebook Lead Ads API integration
- Instagram Graph API integration
- LinkedIn Marketing API integration
- Webhook handlers for real-time lead capture
- Lead deduplication logic
- Source attribution tracking

---

### 2. Property Visit Tracking Interface (NEW)
**Location:** Agency Dashboard → Prospects → [Prospect Detail] → Visits

**Purpose:** Schedule visits, capture feedback, track property preferences

**Key Features:**
```
┌─────────────────────────────────────────────────────────────┐
│  Property Visits - John Doe                 [+ Schedule Visit]│
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  📅 Upcoming Visits                                          │
│  ┌──────────────────────────────────────────────────────┐   │
│  │ Nov 12, 2025 - 10:00 AM                              │   │
│  │ 📍 3-Bedroom Apartment, Cocody                       │   │
│  │ 👤 Assigned: Marie Laurent (Property Manager)       │   │
│  │ [View Details] [Reschedule] [Cancel]                │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📝 Visit History                                            │
│  ┌──────────────────────────────────────────────────────┐   │
│  │ ✓ Nov 8, 2025 - 2-Bedroom Villa, Plateau            │   │
│  │   Rating: ⭐⭐⭐⭐⭐ (5/5)                              │   │
│  │   Prospect Comment: "Love the location and modern    │   │
│  │   kitchen. Concerned about parking space."           │   │
│  │                                                        │   │
│  │   Staff Notes: "Very interested. Discussed lease     │   │
│  │   terms. Willing to pay 6 months advance."           │   │
│  │   [View Photos] [Edit Notes]                         │   │
│  │                                                        │   │
│  │ ✓ Nov 5, 2025 - 3-Bedroom Apartment, Marcory        │   │
│  │   Rating: ⭐⭐⭐ (3/5)                                 │   │
│  │   Prospect Comment: "Too far from work. Not enough   │   │
│  │   natural light in bedrooms."                        │   │
│  │                                                        │   │
│  │   Staff Notes: "Not a good fit. Prospect prefers     │   │
│  │   central locations."                                │   │
│  │   [View Photos]                                      │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📊 Preferences Summary                                      │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Preferred Locations: Cocody, Plateau                │   │
│  │  Preferred Type: Apartment (modern)                  │   │
│  │  Budget Range: 300,000 - 400,000 XOF/month          │   │
│  │  Key Requirements: Parking, Modern kitchen, Central  │   │
│  └──────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────┘
```

**Technical Requirements:**
- Calendar integration (Google Calendar, Outlook)
- Property visit domain model (VisitSchedule, VisitFeedback)
- Rating and comment storage
- Staff assignment and notifications
- Photo upload and storage for visit documentation
- Preference analysis algorithm

---

### 3. Interview Workflow (NEW)
**Location:** Agency Dashboard → Prospects → [Prospect Detail] → Interview

**Purpose:** Schedule, conduct, and document interviews with legal department

**Key Features:**
```
┌─────────────────────────────────────────────────────────────┐
│  Interview Process - John Doe                  [Interview Status: Scheduled]│
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  📅 Interview Details                                        │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Date: November 15, 2025                             │   │
│  │  Time: 11:00 AM - 12:00 PM                           │   │
│  │  Location: MAAGI Office - Conference Room 2          │   │
│  │  Interviewer: Sophie Koné (Legal Department)         │   │
│  │  [Reschedule] [Send Reminder]                        │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📋 Interview Questionnaire                    [Start Interview]│
│  ┌──────────────────────────────────────────────────────┐   │
│  │  1. Employment Information                           │   │
│  │     ☐ Current employer verified                      │   │
│  │     ☐ Salary documentation provided                  │   │
│  │     ☐ Employment letter obtained                     │   │
│  │                                                        │   │
│  │  2. Rental History                                   │   │
│  │     ☐ Previous landlord reference checked            │   │
│  │     ☐ Rental payment history reviewed                │   │
│  │     ☐ Reason for moving clarified                    │   │
│  │                                                        │   │
│  │  3. Financial Assessment                             │   │
│  │     ☐ Income-to-rent ratio calculated (3x minimum)   │   │
│  │     ☐ Bank statements reviewed (3 months)            │   │
│  │     ☐ Other income sources documented                │   │
│  │                                                        │   │
│  │  4. Legal Compliance                                 │   │
│  │     ☐ ID documents verified (CNI/Passport)           │   │
│  │     ☐ Proof of address validated                     │   │
│  │     ☐ Guarantor information collected                │   │
│  │                                                        │   │
│  │  5. Interview Notes                                  │   │
│  │     [Text area for interviewer notes...]             │   │
│  │                                                        │   │
│  │  6. Recommendation                                   │   │
│  │     ( ) Approve for lease                            │   │
│  │     ( ) Request additional documentation             │   │
│  │     ( ) Reject application                           │   │
│  │                                                        │   │
│  │  [Save Draft] [Complete Interview] [Cancel]          │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📄 File Opening Form                          [Generate PDF]│
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Prospect File: PROS-2025-001234                     │   │
│  │  Opened: November 8, 2025                            │   │
│  │  Status: Interview Scheduled                         │   │
│  │  [Download Form] [Email to Prospect]                 │   │
│  └──────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────┘
```

**Technical Requirements:**
- Interview domain model (Interview, InterviewQuestionnaire, InterviewNotes)
- Calendar integration for scheduling
- Digital form with structured questions
- File opening form template (PDF generation)
- Email/SMS interview reminders
- Decision tracking and approval workflow

---

### 4. Proforma Invoice Generation (NEW)
**Location:** Agency Dashboard → Prospects → [Prospect Detail] → Finances → Generate Proforma

**Purpose:** Automatically generate rental fee breakdown for prospect review

**Key Features:**
```
┌─────────────────────────────────────────────────────────────┐
│  Generate Proforma Invoice - John Doe          [Property: 3BR Cocody Apartment]│
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  📄 Proforma Invoice Details                                │
│  ┌──────────────────────────────────────────────────────┐   │
│  │                                                        │   │
│  │  Property: 3-Bedroom Apartment, Cocody               │   │
│  │  Monthly Rent: 350,000 XOF                           │   │
│  │  Lease Start Date: December 1, 2025                  │   │
│  │  Advance Payment: [6] months                         │   │
│  │                                                        │   │
│  │  ─────────────────────────────────────────────────   │   │
│  │  COST BREAKDOWN                                      │   │
│  │  ─────────────────────────────────────────────────   │   │
│  │                                                        │   │
│  │  Rent (6 months advance)      2,100,000 XOF         │   │
│  │  Security Deposit (2 months)    700,000 XOF         │   │
│  │  Agency Fees (1 month)          350,000 XOF         │   │
│  │  Legal Fees                      50,000 XOF         │   │
│  │  Contract Registration          100,000 XOF         │   │
│  │  ─────────────────────────────────────────────────   │   │
│  │  TOTAL DUE                    3,300,000 XOF         │   │
│  │  ─────────────────────────────────────────────────   │   │
│  │                                                        │   │
│  │  Payment Due Date: November 25, 2025                 │   │
│  │  Valid Until: November 30, 2025                      │   │
│  │                                                        │   │
│  │  [Customize Fees] [Preview PDF]                      │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  💳 Payment Options                                          │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  ☐ Bank Transfer (Provide bank details)             │   │
│  │  ☐ Mobile Money (MTN/Orange/Moov)                   │   │
│  │  ☐ Cash Payment (At office)                         │   │
│  │  ☐ Payment Plan (Split into installments)           │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  [Generate Invoice] [Send to Prospect] [Save Draft]         │
└─────────────────────────────────────────────────────────────┘
```

**Technical Requirements:**
- Proforma invoice template with customizable fee structure
- Automatic calculation based on property rent and agency policies
- PDF generation with company branding
- Email delivery with payment instructions
- Payment tracking integration
- Multi-currency support (XOF, USD, EUR)

---

### 5. Contract Generation Wizard (NEW)
**Location:** Agency Dashboard → Leases → [Create Lease] → Generate Contract

**Purpose:** Generate customizable lease contracts from templates with electronic signature

**Key Features:**
```
┌─────────────────────────────────────────────────────────────┐
│  Lease Contract Generator - Step 1 of 5      [Progress: ████░░░░░ 20%]│
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  📝 Select Contract Template                                │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  ○ Standard Residential Lease (12 months)            │   │
│  │  ● Short-Term Lease (6 months)                       │   │
│  │  ○ Corporate Lease (Company renter)                  │   │
│  │  ○ Furnished Apartment Lease                         │   │
│  │  ○ Custom Template (Upload your own)                 │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  🏠 Property & Parties                                       │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Property: 3-Bedroom Apartment, Cocody               │   │
│  │  Owner: Marie Kouassi                                │   │
│  │  Renter: John Doe                                    │   │
│  │  Agency: MAAGI Real Estate                           │   │
│  │  Guarantor: [Add Guarantor +]                        │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📅 Lease Terms                                              │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Start Date: December 1, 2025                        │   │
│  │  Duration: 12 months                                 │   │
│  │  End Date: November 30, 2026 (Auto-calculated)       │   │
│  │  Renewal Option: ☑ Auto-renew unless terminated     │   │
│  │  Notice Period: 3 months                             │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  💰 Financial Terms                                          │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Monthly Rent: 350,000 XOF                           │   │
│  │  Security Deposit: 700,000 XOF (2 months)            │   │
│  │  Payment Day: 1st of each month                      │   │
│  │  Late Payment Penalty: 5% per month overdue          │   │
│  │  Grace Period: 5 days                                │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  [Cancel] [Save Draft]                    [Next: Special Clauses →]│
└─────────────────────────────────────────────────────────────┘
```

**Contract Preview & Customization (Step 3):**
```
┌─────────────────────────────────────────────────────────────┐
│  Lease Contract Generator - Step 3 of 5      [Progress: ████████░ 60%]│
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  📄 Contract Preview                         [Edit Mode ▼]  │
│  ┌──────────────────────────────────────────────────────┐   │
│  │                                                        │   │
│  │  RESIDENTIAL LEASE AGREEMENT                         │   │
│  │                                                        │   │
│  │  This Lease Agreement ("Agreement") is entered into  │   │
│  │  on November 15, 2025 between:                       │   │
│  │                                                        │   │
│  │  LESSOR: Marie Kouassi                               │   │
│  │  Address: [Owner Address]                            │   │
│  │  ID: [Owner ID Number]                               │   │
│  │                                                        │   │
│  │  LESSEE: John Doe                                    │   │
│  │  Address: [Renter Address]                           │   │
│  │  ID: [Renter ID Number]                              │   │
│  │                                                        │   │
│  │  AGENT: MAAGI Real Estate                            │   │
│  │  License: [Agency License]                           │   │
│  │                                                        │   │
│  │  PROPERTY: 3-Bedroom Apartment                       │   │
│  │  Location: Cocody, Abidjan                           │   │
│  │  Description: [Full property description...]         │   │
│  │                                                        │   │
│  │  [Click any field to edit]                           │   │
│  │                                                        │   │
│  │  [Scroll for full contract...]                       │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📎 Attachments                                [+ Add File]  │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  ✓ Property Title Deed (Scan)                        │   │
│  │  ✓ Property Inspection Report                        │   │
│  │  ✓ Renter ID (CNI Front & Back)                      │   │
│  │  ✓ Guarantor Letter                                  │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  [← Back] [Save Draft] [Download PDF]    [Next: Signatures →]│
└─────────────────────────────────────────────────────────────┘
```

**Electronic Signature Flow (Step 4):**
```
┌─────────────────────────────────────────────────────────────┐
│  Lease Contract Generator - Step 4 of 5      [Progress: ████████▓░ 80%]│
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  ✍️ Electronic Signature Process                             │
│  ┌──────────────────────────────────────────────────────┐   │
│  │                                                        │   │
│  │  Signature Order:                                    │   │
│  │                                                        │   │
│  │  1. ✓ Agency Representative (MAAGI)                  │   │
│  │     Signed: Nov 15, 2025 10:30 AM                    │   │
│  │     By: Sophie Koné (Legal Department)               │   │
│  │                                                        │   │
│  │  2. ⏳ Property Owner (Marie Kouassi)                 │   │
│  │     Status: Pending signature                        │   │
│  │     Email sent: Nov 15, 2025 10:35 AM                │   │
│  │     [Send Reminder]                                  │   │
│  │                                                        │   │
│  │  3. ⏸️  Renter (John Doe)                             │   │
│  │     Status: Waiting for owner signature              │   │
│  │     Will be sent after owner signs                   │   │
│  │                                                        │   │
│  │  4. ⏸️  Guarantor (To be added)                       │   │
│  │     Status: Not yet invited                          │   │
│  │     [Add Guarantor Email]                            │   │
│  │                                                        │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📧 Notification Settings                                    │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  ☑ Send email to each party when it's their turn     │   │
│  │  ☑ Send SMS reminder if not signed within 24 hours   │   │
│  │  ☑ CC agency on all signature notifications          │   │
│  │  ☑ Notify all parties when contract is fully signed  │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  🔐 Security & Compliance                                    │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Signature Provider: DocuSign (256-bit encryption)   │   │
│  │  Legal Validity: ✓ Compliant with Ivorian e-signature law│
│  │  Audit Trail: ✓ Enabled (IP, timestamp, device)      │   │
│  │  Certificate: Will be generated upon completion      │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  [← Back] [Save Draft]           [Initiate Signature Process]│
└─────────────────────────────────────────────────────────────┘
```

**Registration & Legalization (Step 5):**
```
┌─────────────────────────────────────────────────────────────┐
│  Lease Contract Generator - Step 5 of 5      [Progress: ██████████ 100%]│
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  📋 Contract Registration & Legalization                    │
│  ┌──────────────────────────────────────────────────────┐   │
│  │                                                        │   │
│  │  Registration Authority:                             │   │
│  │  ● Ministry of Housing (Abidjan)                     │   │
│  │  ○ Local Municipality Office                         │   │
│  │                                                        │   │
│  │  Registration Checklist:                             │   │
│  │  ☑ Signed contract (all parties)                     │   │
│  │  ☑ Property title deed copy                          │   │
│  │  ☑ Owner ID copy                                     │   │
│  │  ☑ Renter ID copy                                    │   │
│  │  ☐ Registration fee paid (50,000 XOF)                │   │
│  │  ☐ Tax clearance certificate                         │   │
│  │                                                        │   │
│  │  Registration Status:                                │   │
│  │  ○ Not submitted                                     │   │
│  │  ○ Submitted - awaiting approval                     │   │
│  │  ○ Approved - awaiting stamp                         │   │
│  │  ○ Registered (Ref #: _____________)                 │   │
│  │                                                        │   │
│  │  Legalization Timeline:                              │   │
│  │  Estimated processing time: 5-10 business days       │   │
│  │  [Set Reminder for Follow-up]                        │   │
│  │                                                        │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📄 Documents to Submit                       [+ Upload]     │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  ✓ Fully Signed Contract (PDF)                       │   │
│  │  ✓ Registration Form (Auto-generated)                │   │
│  │  ☐ Payment Receipt (Upload after payment)            │   │
│  │  ☐ Notarized Owner Authorization                     │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  [← Back] [Save & Complete Later]  [Submit for Registration]│
└─────────────────────────────────────────────────────────────┘
```

**Technical Requirements:**
- Contract template engine with merge fields (property, parties, terms)
- PDF generation with legal formatting
- Electronic signature integration (DocuSign, Adobe Sign, or HelloSign)
- Multi-party signature workflow orchestration
- Email/SMS notification system
- Registration tracking with status updates
- Document storage and retrieval
- Audit trail for compliance

---

### 6. Move-In Inspection Mobile Interface (NEW)
**Location:** Mobile App → Inspections → Move-In

**Purpose:** Conduct detailed property inspections with photo/video documentation

**Key Features:**
```
┌─────────────────────────────────────────────────────────────┐
│  📱 Move-In Inspection                      [John Doe - 3BR Cocody]│
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  📍 Property: 3-Bedroom Apartment, Cocody                    │
│  👤 Renter: John Doe                                         │
│  📅 Move-In Date: December 1, 2025                           │
│  👷 Inspector: Marie Laurent                                 │
│                                                               │
│  ─────────────────────────────────────────────────────────  │
│  INSPECTION CHECKLIST                        [Overall: 45%]  │
│  ─────────────────────────────────────────────────────────  │
│                                                               │
│  🛋️ Living Room                              [✓ Complete]    │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Walls: ● Excellent  ○ Good  ○ Fair  ○ Poor         │   │
│  │  Floor: ● Excellent  ○ Good  ○ Fair  ○ Poor         │   │
│  │  Windows: ● Excellent  ○ Good  ○ Fair  ○ Poor       │   │
│  │  Doors: ○ Excellent  ● Good  ○ Fair  ○ Poor         │   │
│  │  Ceiling: ● Excellent  ○ Good  ○ Fair  ○ Poor       │   │
│  │                                                        │   │
│  │  📷 Photos (4):                                       │   │
│  │  [📷][📷][📷][📷]                       [+ Add Photo] │   │
│  │                                                        │   │
│  │  📝 Notes: Minor scratch on door frame               │   │
│  │            (See photo #3)                            │   │
│  │  [Edit]                                              │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  🍳 Kitchen                                  [⏳ In Progress] │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Cabinets: ● Excellent  ○ Good  ○ Fair  ○ Poor      │   │
│  │  Countertop: ● Excellent  ○ Good  ○ Fair  ○ Poor    │   │
│  │  Sink: ● Excellent  ○ Good  ○ Fair  ○ Poor          │   │
│  │  Appliances:                                         │   │
│  │    Refrigerator: ● Working  ○ Not Working            │   │
│  │    Stove: ● Working  ○ Not Working                   │   │
│  │    Oven: ● Working  ○ Not Working                    │   │
│  │                                                        │   │
│  │  📷 Photos (2):                                       │   │
│  │  [📷][📷]                               [+ Add Photo] │   │
│  │                                                        │   │
│  │  📝 Notes: [Add notes...]                            │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  🛏️ Master Bedroom                          [○ Not Started]  │
│  🛏️ Bedroom 2                               [○ Not Started]  │
│  🛏️ Bedroom 3                               [○ Not Started]  │
│  🚿 Bathroom 1                              [○ Not Started]  │
│  🚿 Bathroom 2                              [○ Not Started]  │
│  🚪 Balcony/Terrace                         [○ Not Started]  │
│  ⚡ Utilities                                [○ Not Started]  │
│                                                               │
│  ⚡ Utility Meter Readings                                   │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Electricity (CIE): [_________] kWh     [📷 Photo]   │   │
│  │  Water (SODECI): [_________] m³         [📷 Photo]   │   │
│  │  [Save Readings]                                     │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  ✍️ Signatures                                               │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Renter: [____________________]  [Sign]              │   │
│  │  Inspector: [____________________]  [Sign]           │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  [Save Draft] [Complete Inspection] [Cancel]                │
└─────────────────────────────────────────────────────────────┘
```

**Technical Requirements:**
- Mobile-responsive progressive web app (PWA)
- Camera integration for photo/video capture
- Image compression and upload
- Offline mode with sync when connection restored
- Digital signature capture
- Comparison view (move-in vs move-out photos)
- PDF report generation
- Meter reading validation

---

### 7. Utility Transfer Tracking (NEW)
**Location:** Agency Dashboard → Leases → [Lease Detail] → Utilities

**Purpose:** Track CIE (electricity) and SODECI (water) transfer processes

**Key Features:**
```
┌─────────────────────────────────────────────────────────────┐
│  Utility Transfers - John Doe                [Lease: LSE-2025-001234]│
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  ⚡ Electricity Transfer (CIE)                                │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Status: ⏳ Transfer in progress                      │   │
│  │                                                        │   │
│  │  ✓ Transfer request submitted    Nov 20, 2025        │   │
│  │  ✓ Previous owner disconnected    Nov 25, 2025        │   │
│  │  ⏳ New account opened             Pending            │   │
│  │  ○ Meter reading verified         Pending            │   │
│  │  ○ First bill issued               Pending            │   │
│  │                                                        │   │
│  │  Transfer Details:                                   │   │
│  │  Previous Owner: Marie Kouassi                       │   │
│  │  Account #: CIE-1234-5678                            │   │
│  │  New Owner: John Doe                                 │   │
│  │  New Account #: Pending assignment                   │   │
│  │  Initial Meter Reading: 12,450 kWh                   │   │
│  │                                                        │   │
│  │  [View Transfer Letter] [Contact CIE] [Upload Docs]  │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  💧 Water Transfer (SODECI)                                  │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Status: ○ Not started                                │   │
│  │                                                        │   │
│  │  ○ Transfer request submitted                         │   │
│  │  ○ Previous owner disconnected                        │   │
│  │  ○ New account opened                                 │   │
│  │  ○ Meter reading verified                             │   │
│  │  ○ First bill issued                                  │   │
│  │                                                        │   │
│  │  Transfer Details:                                   │   │
│  │  Previous Owner: Marie Kouassi                       │   │
│  │  Account #: SOD-9876-5432                            │   │
│  │  New Owner: John Doe                                 │   │
│  │  New Account #: Not assigned                         │   │
│  │  Initial Meter Reading: Not recorded                 │   │
│  │                                                        │   │
│  │  [Start Transfer] [Generate Transfer Letter]         │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📋 Required Documents                        [Upload Status: 2/4]│
│  ┌──────────────────────────────────────────────────────┐   │
│  │  ✓ Lease contract (signed)                           │   │
│  │  ✓ Renter ID (CNI copy)                              │   │
│  │  ○ Property title deed (owner authorization)         │   │
│  │  ○ Previous utility bills (final readings)           │   │
│  │  [Upload Missing Documents]                          │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📧 Automated Notifications                   [Configure]    │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  ☑ Email renter when transfer is initiated           │   │
│  │  ☑ SMS renter with new account numbers               │   │
│  │  ☑ Remind renter to pay first utility bills          │   │
│  │  ☑ Alert agency if transfer delays > 10 days         │   │
│  └──────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────┘
```

**Technical Requirements:**
- Utility transfer workflow state machine
- Integration with CIE/SODECI APIs (if available) or manual status tracking
- Document upload and storage
- Transfer letter template generation
- Automated email/SMS notifications
- Timeline tracking with delay alerts

---

### 8. Automated Rent Reminder System (NEW)
**Location:** Backend Service (Automated) + Agency Dashboard → Settings → Rent Reminders

**Purpose:** Send multi-channel reminders (WhatsApp, SMS, Email) for upcoming rent payments

**Configuration Interface:**
```
┌─────────────────────────────────────────────────────────────┐
│  Rent Reminder Configuration                 [System-Wide Settings]│
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  📅 Reminder Schedule                                        │
│  ┌──────────────────────────────────────────────────────┐   │
│  │                                                        │   │
│  │  First Reminder (5 days before due date):            │   │
│  │  ☑ WhatsApp  ☑ Email  ☐ SMS                          │   │
│  │                                                        │   │
│  │  Second Reminder (Day of payment):                   │   │
│  │  ☑ WhatsApp  ☑ Email  ☑ SMS                          │   │
│  │                                                        │   │
│  │  Overdue Reminder (Day after due date):              │   │
│  │  ☑ WhatsApp  ☑ Email  ☑ SMS                          │   │
│  │                                                        │   │
│  │  Late Payment Notice (3 days overdue):               │   │
│  │  ☑ WhatsApp  ☑ Email  ☑ SMS  ☑ Phone Call           │   │
│  │                                                        │   │
│  │  Final Notice (7 days overdue):                      │   │
│  │  ☑ WhatsApp  ☑ Email  ☑ SMS  ☑ Registered Mail      │   │
│  │                                                        │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  💬 Message Templates                          [Customize]   │
│  ┌──────────────────────────────────────────────────────┐   │
│  │                                                        │   │
│  │  WhatsApp Template (5 days before):                  │   │
│  │  ┌────────────────────────────────────────────────┐  │   │
│  │  │ Bonjour {{renter_name}},                       │  │   │
│  │  │                                                  │  │   │
│  │  │ Rappel amical: votre loyer de {{rent_amount}}  │  │   │
│  │  │ XOF pour {{property_address}} est dû le        │  │   │
│  │  │ {{due_date}}.                                   │  │   │
│  │  │                                                  │  │   │
│  │  │ Modes de paiement:                              │  │   │
│  │  │ - Mobile Money: {{phone_number}}               │  │   │
│  │  │ - Virement bancaire: {{bank_details}}          │  │   │
│  │  │                                                  │  │   │
│  │  │ Merci!                                          │  │   │
│  │  │ {{agency_name}}                                 │  │   │
│  │  └────────────────────────────────────────────────┘  │   │
│  │  [Edit Template] [Preview] [Test Send]              │   │
│  │                                                        │   │
│  │  Email Template (Day of payment):                   │   │
│  │  Subject: Rent Payment Due Today - {{property}}    │   │
│  │  [Edit Template] [Preview] [Test Send]              │   │
│  │                                                        │   │
│  │  SMS Template (Overdue):                            │   │
│  │  "URGENT: Votre loyer de {{amount}} XOF est en     │   │
│  │  retard. Payez maintenant pour éviter les pénalités."│   │
│  │  [Edit Template] [Preview] [Test Send]              │   │
│  │                                                        │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  🔗 Integration Settings                                     │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  WhatsApp Business API                               │   │
│  │  Status: [Connected ✓]  [Configure]                 │   │
│  │  Provider: Twilio / MessageBird / Meta Direct        │   │
│  │  Phone Number: +225 XX XX XX XX XX                   │   │
│  │                                                        │   │
│  │  SMS Gateway                                         │   │
│  │  Status: [Connected ✓]  [Configure]                 │   │
│  │  Provider: MTN Côte d'Ivoire / Orange CI             │   │
│  │  Sender ID: MAAGI                                    │   │
│  │                                                        │   │
│  │  Email Service                                       │   │
│  │  Status: [Connected ✓]  [Configure]                 │   │
│  │  Provider: SendGrid / Mailgun / AWS SES              │   │
│  │  From: noreply@maagi.com                             │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📊 Reminder Statistics (Last 30 Days)                       │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Total Reminders Sent: 1,245                         │   │
│  │  WhatsApp: 823 (66%)  SMS: 312 (25%)  Email: 110 (9%)│   │
│  │  On-Time Payments After Reminder: 87%                │   │
│  │  Delivery Rate: WhatsApp 98% | SMS 95% | Email 92%   │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  [Save Settings] [Test All Channels] [View Reminder Log]    │
└─────────────────────────────────────────────────────────────┘
```

**Renter View (Mobile Notification):**
```
┌─────────────────────────────────────────┐
│  WhatsApp Notification                  │
├─────────────────────────────────────────┤
│                                          │
│  MAAGI Real Estate                      │
│  Today at 9:00 AM                       │
│                                          │
│  Bonjour John,                          │
│                                          │
│  Rappel amical: votre loyer de          │
│  350,000 XOF pour 3BR Apartment,        │
│  Cocody est dû le 1er décembre 2025.    │
│                                          │
│  Modes de paiement:                     │
│  • Mobile Money: +225 07 XX XX XX XX    │
│  • Virement: [Bank Details]            │
│                                          │
│  [💳 Pay Now] [📄 View Invoice]         │
│                                          │
│  Merci!                                 │
│  MAAGI Real Estate                      │
│                                          │
└─────────────────────────────────────────┘
```

**Technical Requirements:**
- Scheduled job system (cron or similar) for automated reminder dispatch
- WhatsApp Business API integration (Twilio, MessageBird, or Meta Direct)
- SMS gateway integration (local providers: MTN CI, Orange CI, Moov)
- Email service integration (SendGrid, Mailgun, AWS SES)
- Template engine with merge fields (renter name, amount, property, dates)
- Multi-language support (French/English based on renter preference)
- Delivery tracking and retry logic
- Opt-out/preference management for renters
- Analytics dashboard for reminder effectiveness

---

### 9. Maintenance Reporting with Media Upload (ENHANCED)
**Location:** Renter Portal → Maintenance → [Create Request]

**Purpose:** Enhanced maintenance request with photo/video upload capabilities

**Current State:**
- ✅ Basic maintenance request creation exists
- ✅ **Photo upload UI implemented** (image/* accepted)
- ✅ Issue categorization exists (13 categories: plumbing, electrical, HVAC, etc.)
- ✅ Priority selection exists (low, medium, high, urgent)
- ⚠️ **Photo upload NOT fully integrated** with file storage module (placeholder code exists)
- ❌ **No video support** (only images accepted currently)
- ❌ **No file preview** before submission
- ❌ **No progress indicators** for upload
- ⚠️ Limited renter visibility into request status (basic timeline exists)

**Enhanced Interface:**
```
┌─────────────────────────────────────────────────────────────┐
│  📱 Report Maintenance Issue                [Renter Portal]  │
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  🏠 Property: 3-Bedroom Apartment, Cocody                    │
│  📅 Issue Date: November 9, 2025                             │
│                                                               │
│  📋 Issue Category                                           │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  ● Plumbing (Leak, clog, water pressure)             │   │
│  │  ○ Electrical (Outage, socket, wiring)               │   │
│  │  ○ HVAC (AC, heating, ventilation)                   │   │
│  │  ○ Appliances (Fridge, stove, washer)                │   │
│  │  ○ Structural (Walls, floors, doors, windows)        │   │
│  │  ○ Security (Locks, gates, alarm)                    │   │
│  │  ○ Other                                              │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📍 Location in Property                                     │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  ● Kitchen        ○ Living Room    ○ Master Bedroom  │   │
│  │  ○ Bedroom 2      ○ Bedroom 3      ○ Bathroom 1      │   │
│  │  ○ Bathroom 2     ○ Balcony        ○ Exterior        │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  🔴 Priority                                                 │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  ● Urgent (No water/electricity, security issue)      │   │
│  │  ○ High (Significant inconvenience, needs quick fix) │   │
│  │  ○ Medium (Minor inconvenience, can wait few days)   │   │
│  │  ○ Low (Cosmetic, non-urgent)                        │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📝 Description                                              │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Kitchen sink is leaking from the pipe underneath.   │   │
│  │  Water is pooling under the cabinet. Started this    │   │
│  │  morning around 7 AM. Leak is getting worse.         │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📷 Photos/Videos                             [+ Add Media]  │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  [📷 Photo 1]  [📷 Photo 2]  [🎥 Video 1]            │   │
│  │   Leak close-up  Water damage  Leak in action        │   │
│  │                                                        │   │
│  │  [📷 Take Photo] [🎥 Record Video] [📁 Upload File]   │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  ⏰ Preferred Visit Time (Optional)                          │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Date: [___________]  Time: [Morning ▼]              │   │
│  │  ☑ I'm flexible with timing                          │   │
│  │  ☐ Emergency - available anytime                     │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📞 Contact Method                                           │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  ● WhatsApp (+225 07 XX XX XX XX)                    │   │
│  │  ○ Phone Call                                        │   │
│  │  ○ Email (john.doe@email.com)                        │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  [Cancel]                              [Submit Request 📤]   │
└─────────────────────────────────────────────────────────────┘
```

**Request Tracking View:**
```
┌─────────────────────────────────────────────────────────────┐
│  My Maintenance Requests                     [Renter Portal] │
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  🚨 Active Requests (2)                                      │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  🔴 URGENT - Kitchen Sink Leak                        │   │
│  │  Submitted: Nov 9, 2025 10:30 AM                     │   │
│  │  Status: ⏳ Vendor assigned - visit scheduled        │   │
│  │                                                        │   │
│  │  ▼ Timeline:                                         │   │
│  │  ✓ Request submitted        Nov 9, 10:30 AM          │   │
│  │  ✓ Reviewed by agency       Nov 9, 11:00 AM          │   │
│  │  ✓ Vendor assigned          Nov 9, 11:15 AM          │   │
│  │  ⏳ Visit scheduled          Nov 10, 2:00 PM          │   │
│  │  ○ Work completed           Pending                  │   │
│  │  ○ Renter confirmation      Pending                  │   │
│  │                                                        │   │
│  │  👷 Assigned Vendor: ABC Plumbing Services           │   │
│  │  📞 Contact: +225 05 XX XX XX XX                      │   │
│  │                                                        │   │
│  │  📷 [View Photos] 📝 [Add Comment] 📞 [Call Vendor]   │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  🟡 MEDIUM - Bedroom AC Not Cooling                  │   │
│  │  Submitted: Nov 7, 2025 4:15 PM                      │   │
│  │  Status: ⏳ Awaiting vendor availability             │   │
│  │  [View Details →]                                    │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  ✅ Completed Requests (5)                   [View All →]   │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  ✓ Electrical outlet fixed      Completed Nov 3      │   │
│  │  ✓ Door lock repaired            Completed Oct 28    │   │
│  │  ✓ Window screen replaced        Completed Oct 15    │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  [+ New Request]                                             │
└─────────────────────────────────────────────────────────────┘
```

**Technical Requirements:**
- Mobile-first interface with camera integration
- Photo/video upload with client-side compression
- Cloud storage for media files (AWS S3, Azure Blob Storage)
- Issue categorization with auto-priority suggestion
- Vendor assignment automation based on issue type
- Real-time status tracking with push notifications
- WhatsApp/SMS/Email updates at each status change
- Renter confirmation workflow upon work completion
- Rating system for vendor performance

---

### 10. Lease Termination Workflow (NEW)
**Location:** Renter Portal → My Lease → Request Termination

**Purpose:** Renter-initiated lease termination with notice period validation and exit process

**Termination Request Interface:**
```
┌─────────────────────────────────────────────────────────────┐
│  Request Lease Termination                   [Renter Portal] │
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  📋 Current Lease Information                                │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Property: 3-Bedroom Apartment, Cocody               │   │
│  │  Lease Start: December 1, 2024                       │   │
│  │  Lease End: November 30, 2025                        │   │
│  │  Monthly Rent: 350,000 XOF                           │   │
│  │  Notice Period Required: 3 months                    │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📅 Proposed Move-Out Date                                  │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  [____________]   [Calendar 📅]                       │   │
│  │                                                        │   │
│  │  ⚠️  Notice Period Validation:                        │   │
│  │  • Notice period: 3 months required                  │   │
│  │  • Today: November 9, 2025                           │   │
│  │  • Earliest move-out: February 9, 2026               │   │
│  │                                                        │   │
│  │  ℹ️  If you move out before February 9, 2026, you    │   │
│  │     will be responsible for rent until that date.    │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📝 Reason for Termination                                  │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  ○ Relocating for work                               │   │
│  │  ○ Purchasing own property                           │   │
│  │  ○ Moving to different area                          │   │
│  │  ○ Rent too high                                     │   │
│  │  ○ Property issues                                   │   │
│  │  ● Other (please specify)                            │   │
│  │                                                        │   │
│  │  Additional Details (Optional):                      │   │
│  │  ┌────────────────────────────────────────────────┐  │   │
│  │  │ Moving back to my home country for family     │  │   │
│  │  │ reasons. Will need to vacate by mid-February.  │  │   │
│  │  └────────────────────────────────────────────────┘  │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  ⚠️  Important Reminders                                     │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  ✓ You must continue paying rent during notice period│   │
│  │  ✓ Exit inspection will be scheduled before move-out │   │
│  │  ✓ Property must be returned in original condition   │   │
│  │  ✓ Utility accounts must be closed/transferred       │   │
│  │  ✓ Security deposit refund subject to inspection     │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📞 Contact Information for Exit Process                    │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Preferred Contact: ● WhatsApp  ○ Phone  ○ Email    │   │
│  │  Phone: +225 07 XX XX XX XX                          │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  [Cancel]                        [Submit Termination Request]│
└─────────────────────────────────────────────────────────────┘
```

**Agency Review Interface:**
```
┌─────────────────────────────────────────────────────────────┐
│  Lease Termination Request - John Doe        [Agency Dashboard]│
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  📋 Request Details                                          │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Renter: John Doe                                    │   │
│  │  Property: 3-Bedroom Apartment, Cocody               │   │
│  │  Current Lease End: November 30, 2025                │   │
│  │  Requested Move-Out: February 15, 2026               │   │
│  │  Notice Given: November 9, 2025                      │   │
│  │  Notice Period: 98 days (✓ Meets 90-day requirement) │   │
│  │  Reason: Moving abroad for family reasons            │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  💰 Financial Summary                                        │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Current Rent Balance: 0 XOF (All paid up)          │   │
│  │  Security Deposit Held: 700,000 XOF                  │   │
│  │  Rent Due Until: February 15, 2026                   │   │
│  │  Estimated Exit Charges: TBD (pending inspection)    │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  📅 Exit Process Timeline                                   │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  ○ Request received          Nov 9, 2025             │   │
│  │  ○ Agency review             Pending                 │   │
│  │  ○ Owner notification        Pending                 │   │
│  │  ○ Exit inspection scheduled Pending                 │   │
│  │  ○ Utilities disconnection   Pending                 │   │
│  │  ○ Final inspection          Pending                 │   │
│  │  ○ Final account settlement  Pending                 │   │
│  │  ○ Termination complete      Feb 15, 2026 (expected) │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  ✅ Agency Action Required                                  │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Decision:                                           │   │
│  │  ● Approve termination request                       │   │
│  │  ○ Request additional documentation                  │   │
│  │  ○ Deny request (requires justification)            │   │
│  │                                                        │   │
│  │  If Approved:                                        │   │
│  │  ☑ Notify property owner                             │   │
│  │  ☑ Schedule exit inspection                          │   │
│  │  ☑ Initiate utility disconnection process            │   │
│  │  ☑ Send termination confirmation to renter           │   │
│  │                                                        │   │
│  │  Internal Notes:                                     │   │
│  │  [_______________________________________________]    │   │
│  │                                                        │   │
│  │  [Save Draft] [Approve & Process] [Request More Info]│   │
│  └──────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────┘
```

**Technical Requirements:**
- Termination request domain model (TerminationRequest, ExitProcess)
- Notice period validation engine
- Multi-party notification (renter, owner, agency)
- Exit inspection scheduling integration
- Financial calculation for outstanding balances
- Approval workflow with owner consent
- Document generation (termination agreement, final statements)

---

### 11. Exit Inspection & Final Account Settlement (NEW)
**Location:** Agency Dashboard → Leases → [Terminating Lease] → Exit Process

**Purpose:** Conduct exit inspection, assess damages, calculate final account

**Exit Inspection Interface:**
```
┌─────────────────────────────────────────────────────────────┐
│  Exit Inspection - John Doe                  [Agency Dashboard]│
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  📍 Property: 3-Bedroom Apartment, Cocody                    │
│  📅 Inspection Date: February 10, 2026                       │
│  👷 Inspector: Marie Laurent                                 │
│  📋 Move-In Report: [View Original]                          │
│                                                               │
│  ─────────────────────────────────────────────────────────  │
│  ROOM-BY-ROOM COMPARISON                                     │
│  ─────────────────────────────────────────────────────────  │
│                                                               │
│  🛋️ Living Room                                              │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  ┌─────────────────────┬─────────────────────────┐   │   │
│  │  │ Move-In (Dec 2024)  │ Move-Out (Feb 2026)     │   │   │
│  │  ├─────────────────────┼─────────────────────────┤   │   │
│  │  │ Walls: Excellent    │ Walls: Good             │   │   │
│  │  │ [📷 Photo]          │ [📷 Photo] ⚠️ Marks     │   │   │
│  │  │                     │                          │   │   │
│  │  │ Floor: Excellent    │ Floor: Fair             │   │   │
│  │  │ [📷 Photo]          │ [📷 Photo] ⚠️ Scratches │   │   │
│  │  │                     │                          │   │   │
│  │  │ Windows: Excellent  │ Windows: Excellent      │   │   │
│  │  │ [📷 Photo]          │ [📷 Photo] ✓            │   │   │
│  │  └─────────────────────┴─────────────────────────┘   │   │
│  │                                                        │   │
│  │  Damages Identified:                                 │   │
│  │  ☑ Wall marks/scuffs (repainting required)           │   │
│  │  ☑ Floor scratches (minor repair needed)             │   │
│  │                                                        │   │
│  │  Repair Cost Estimate: 45,000 XOF                    │   │
│  │  [Add Itemized Quote] [Upload Vendor Estimate]       │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  🍳 Kitchen [View Comparison]                                │
│  🛏️ Master Bedroom [View Comparison]                         │
│  🛏️ Bedroom 2 [View Comparison]                              │
│  🛏️ Bedroom 3 [View Comparison]                              │
│  🚿 Bathroom 1 [View Comparison]                             │
│  🚿 Bathroom 2 [View Comparison]                             │
│                                                               │
│  ⚡ Final Utility Meter Readings                             │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Move-In Reading         │  Move-Out Reading         │   │
│  │  Electricity: 12,450 kWh │  Electricity: 15,230 kWh │   │
│  │  [📷 Photo]              │  [📷 Photo]              │   │
│  │                          │  Consumption: 2,780 kWh   │   │
│  │                          │                            │   │
│  │  Water: 1,200 m³         │  Water: 1,450 m³          │   │
│  │  [📷 Photo]              │  [📷 Photo]              │   │
│  │                          │  Consumption: 250 m³      │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  💰 Final Account Calculation                [Auto-Calculate]│
│  ┌──────────────────────────────────────────────────────┐   │
│  │  CHARGES                                             │   │
│  │  ────────────────────────────────────────────────    │   │
│  │  Repair costs (itemized):                           │   │
│  │    Living room repainting          45,000 XOF       │   │
│  │    Kitchen faucet replacement      25,000 XOF       │   │
│  │    Bedroom door handle fix          5,000 XOF       │   │
│  │                                     ─────────        │   │
│  │  Total Repairs:                    75,000 XOF       │   │
│  │                                                       │   │
│  │  Outstanding Rent: 0 XOF (Paid through Feb 15)      │   │
│  │  Utility Arrears: 0 XOF (All paid)                  │   │
│  │  Cleaning Fees: 30,000 XOF                          │   │
│  │  ────────────────────────────────────────────────    │   │
│  │  TOTAL CHARGES:                   105,000 XOF       │   │
│  │                                                       │   │
│  │  CREDITS                                             │   │
│  │  ────────────────────────────────────────────────    │   │
│  │  Security Deposit Held:           700,000 XOF       │   │
│  │  ────────────────────────────────────────────────    │   │
│  │                                                       │   │
│  │  REFUND DUE TO RENTER:            595,000 XOF       │   │
│  │  ═══════════════════════════════════════════════    │   │
│  │                                                       │   │
│  │  Refund Method:                                      │   │
│  │  ● Bank Transfer (within 7 business days)           │   │
│  │  ○ Mobile Money (within 24 hours)                   │   │
│  │  ○ Check (pickup at office)                         │   │
│  │                                                       │   │
│  │  Bank Details: [Auto-filled from renter profile]    │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  ✍️ Signatures & Agreement                                   │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  I confirm that:                                     │   │
│  │  ☑ Exit inspection was conducted jointly            │   │
│  │  ☑ Damage assessment is fair and accurate           │   │
│  │  ☑ Final account calculation is correct              │   │
│  │  ☑ I agree to the refund amount and timeline        │   │
│  │                                                        │   │
│  │  Renter Signature: [_____________________]  [Sign]  │   │
│  │  Inspector Signature: [_____________________]  [Sign]│   │
│  │  Date: February 10, 2026                             │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
│  [Save Draft] [Generate Final Statement] [Process Refund]   │
└─────────────────────────────────────────────────────────────┘
```

**Final Statement (PDF Generated):**
```
═══════════════════════════════════════════════════════════════
                        MAAGI REAL ESTATE
                    FINAL ACCOUNT STATEMENT
═══════════════════════════════════════════════════════════════

Lease Details:
──────────────────────────────────────────────────────────────
Property:      3-Bedroom Apartment, Cocody, Abidjan
Renter:        John Doe
Lease Period:  December 1, 2024 - February 15, 2026
Move-Out Date: February 15, 2026

Exit Inspection Details:
──────────────────────────────────────────────────────────────
Inspection Date:    February 10, 2026
Inspector:          Marie Laurent (Property Manager)
Inspection Type:    Joint inspection with renter present

CHARGES:
══════════════════════════════════════════════════════════════
Damage Repairs (Itemized):
    Living room wall repainting                    45,000 XOF
    Kitchen faucet replacement                     25,000 XOF
    Bedroom door handle repair                      5,000 XOF
                                                   ───────────
    Subtotal:                                      75,000 XOF

Additional Charges:
    Professional cleaning service                  30,000 XOF
    Outstanding rent balance                            0 XOF
    Utility arrears                                     0 XOF
                                                   ───────────
    Subtotal:                                      30,000 XOF

TOTAL CHARGES:                                    105,000 XOF
══════════════════════════════════════════════════════════════

CREDITS:
══════════════════════════════════════════════════════════════
Security Deposit (held from lease start):         700,000 XOF

TOTAL CREDITS:                                    700,000 XOF
══════════════════════════════════════════════════════════════

NET REFUND DUE TO RENTER:                         595,000 XOF
══════════════════════════════════════════════════════════════

Refund Details:
──────────────────────────────────────────────────────────────
Method:         Bank Transfer
Bank:           Banque Atlantique
Account:        CI93 XXXX XXXX XXXX XXXX XXXX XX
Timeline:       Within 7 business days (by Feb 22, 2026)

Signatures:
──────────────────────────────────────────────────────────────
Renter: ______________________    Date: February 10, 2026
        John Doe

Inspector: ___________________    Date: February 10, 2026
           Marie Laurent

Agency: ______________________    Date: February 10, 2026
        MAAGI Real Estate

═══════════════════════════════════════════════════════════════
This document constitutes the final settlement of Lease #LSE-2025-001234.
Both parties acknowledge the accuracy of this statement and agree to the
terms outlined above.

For questions or disputes, contact: legal@maagi.com
═══════════════════════════════════════════════════════════════
```

**Technical Requirements:**
- Exit inspection domain model (ExitInspection, DamageAssessment, FinalAccount)
- Photo comparison interface (side-by-side move-in vs move-out)
- Damage cost calculation engine with itemization
- Security deposit refund workflow
- PDF generation for final statement
- Digital signature capture
- Bank transfer integration or payment processing
- Email/SMS notification for refund status
- Dispute resolution workflow (if renter contests charges)

---

## Technical Implementation Roadmap

### Phase 1: Foundation (Weeks 1-4)
**Priority: High - Core workflow enhancements**

**Backend:**
- Create new domain models:
  - `PropertyVisit` (visit scheduling, feedback, ratings)
  - `Interview` (legal interview tracking)
  - `ProformaInvoice` (rental fee breakdown)
  - `ContractTemplate` (lease contract templates)
  - `UtilityTransfer` (CIE/SODECI tracking)
  - `TerminationRequest` (lease termination)
  - `ExitInspection` (exit process)

**Frontend:**
- Build visit tracking interface
- Create interview workflow screens
- Implement proforma invoice generator
- Design termination request form

**Infrastructure:**
- Set up cloud storage for photos/videos (AWS S3 or Azure Blob)
- Configure PDF generation service
- Implement background job system for scheduled tasks

---

### Phase 2: Automation & Integration (Weeks 5-8)
**Priority: High - Multi-channel communication**

**Backend:**
- Integrate WhatsApp Business API (Twilio/MessageBird)
- Integrate SMS gateway (MTN CI, Orange CI, Moov)
- Integrate email service (SendGrid/Mailgun)
- Implement rent reminder scheduler
- Build template engine for multi-language messages

**Frontend:**
- Enhanced maintenance reporting with media upload
- Real-time status tracking for maintenance requests
- Notification preferences management

**Third-Party Integrations:**
- Calendar integration (Google Calendar, Outlook)
- Electronic signature provider (DocuSign, Adobe Sign, or HelloSign)

---

### Phase 3: Contract Management (Weeks 9-12)
**Priority: Critical - Legal compliance**

**Backend:**
- Contract generation engine with template merging
- Multi-party signature workflow orchestration
- Contract registration tracking
- Audit trail for compliance

**Frontend:**
- Contract generation wizard (5-step process)
- Customization interface for contract clauses
- Electronic signature flow
- Registration status dashboard

**Infrastructure:**
- DocuSign/Adobe Sign API integration
- Document version control
- Secure document storage with encryption

---

### Phase 4: Exit Process (Weeks 13-16)
**Priority: Critical - Dispute prevention**

**Backend:**
- Exit inspection workflow with photo comparison
- Damage assessment calculation engine
- Final account settlement automation
- Security deposit refund processing

**Frontend:**
- Mobile inspection app (PWA)
- Photo comparison interface (move-in vs move-out)
- Final account review screen
- Dispute resolution workflow

**Infrastructure:**
- Image compression and optimization
- Payment processing integration for refunds
- Bank transfer API (if available)

---

### Phase 5: Analytics & Optimization (Weeks 17-20)
**Priority: Medium - Data-driven insights**

**Backend:**
- Prospect preference analysis algorithm
- Maintenance request analytics
- Rent collection effectiveness tracking
- Vendor performance metrics

**Frontend:**
- Prospect sourcing dashboard with analytics
- Maintenance trends visualization
- Rent collection reports
- Termination reason analysis

**Infrastructure:**
- Data warehouse for analytics
- Business intelligence dashboards

---

### Phase 6: Social Media Integration (Weeks 21-24)
**Priority: Low - Lead generation enhancement**

**Backend:**
- Facebook Lead Ads API integration
- Instagram Graph API for DM leads
- LinkedIn Marketing API
- Lead deduplication and attribution

**Frontend:**
- Social media integration configuration
- Lead import interface
- Source attribution dashboard

**Third-Party Integrations:**
- Facebook Business Manager
- Instagram Business Account
- LinkedIn Company Page

---

## Success Metrics

### Efficiency Gains
- **Prospect-to-Lease Conversion Time:** Target <30 days (from first contact to lease signing)
- **Maintenance Response Time:** Target <24 hours for urgent issues, <72 hours for non-urgent
- **Rent Collection Rate:** Target >95% on-time payment rate with automated reminders
- **Contract Generation Time:** Target <15 minutes (from approved prospect to signed contract)
- **Exit Process Duration:** Target <7 days (from termination request to refund processed)

### User Satisfaction
- **Renter Portal NPS Score:** Target >70 (Net Promoter Score)
- **Maintenance Request Satisfaction:** Target >4.5/5 stars
- **Communication Effectiveness:** Target >90% delivery rate for WhatsApp/SMS/Email

### Business Impact
- **Manual Task Reduction:** Target 60% reduction in administrative overhead
- **Dispute Rate:** Target <5% of lease terminations result in disputes
- **Lead Quality Score:** Target >70/100 average prospect quality score
- **Occupancy Rate:** Target >95% property occupancy through efficient prospect pipeline

---

## Open Questions & Decisions Needed

### 1. Electronic Signature Provider
**Options:**
- **DocuSign:** Industry leader, comprehensive features, higher cost
- **Adobe Sign:** Strong PDF integration, mid-tier pricing
- **HelloSign (Dropbox):** Affordable, good API, limited to PDF workflows
- **Local Provider:** Investigate Ivorian e-signature solutions for legal compliance

**Recommendation:** DocuSign for international standards, or explore Ivorian-compliant provider for local legal validity.

---

### 2. WhatsApp Business API Provider
**Options:**
- **Twilio:** Robust API, good documentation, higher pricing
- **MessageBird:** Competitive pricing, multi-channel
- **Meta Direct (Cloud API):** Official Meta solution, newer platform

**Recommendation:** MessageBird for cost-effectiveness with WhatsApp + SMS bundling.

---

### 3. CIE/SODECI Integration
**Question:** Are there official APIs available from CIE (electricity) and SODECI (water) for automated transfer requests?

**Options:**
- **API Integration (if available):** Fully automated transfer requests and status tracking
- **Manual Tracking:** Digital workflow with manual submission to utility companies

**Action Required:** Research API availability and legal requirements for utility account transfers.

---

### 4. Social Media Lead Priority
**Question:** Which social media platform should be prioritized first?

**Options:**
- **Facebook Lead Ads:** Highest volume, mature API, good targeting
- **Instagram Organic:** Growing platform in Côte d'Ivoire, visual appeal
- **LinkedIn:** Professional renters, higher quality leads but lower volume

**Recommendation:** Start with Facebook Lead Ads (Phase 6) for maximum lead volume.

---

### 5. Multi-Language Content
**Question:** Should all prospect-facing communications support both French and English?

**Current State:** System supports both languages in UI.

**Recommendation:** Yes - default to French for Ivorian market, English for expats. Use renter language preference for all automated messages.

---

## Next Steps

1. **Stakeholder Review:** Present this proposal to product owners and key stakeholders
2. **Priority Refinement:** Validate phasing and adjust priorities based on business needs
3. **Resource Allocation:** Assign backend, frontend, and DevOps resources to each phase
4. **Third-Party Vendor Selection:** Finalize electronic signature, WhatsApp, and SMS providers
5. **Legal Review:** Ensure compliance with Ivorian rental law and e-signature regulations
6. **Prototype Development:** Build Phase 1 prototypes for user testing
7. **User Acceptance Testing:** Test with actual renters and agency staff before full rollout

---

**Document Version:** 1.0
**Author:** Claude Code (MAAGI Development Team)
**Date:** 2025-11-09
**Review Status:** Awaiting stakeholder approval
**Next Review Date:** 2025-11-16
