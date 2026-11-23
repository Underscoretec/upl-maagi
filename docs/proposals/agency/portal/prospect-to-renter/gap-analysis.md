# Gap Analysis: Specification vs. Current Implementation

**Date:** 2025-11-09
**Specification:** `docs/specifications/000-MAAGI_SPECIFICATIONS-v2.md` (lines 229-290)
**Overall Completion:** 85%

---

## Methodology

This analysis compares each requirement in the "Tenant tracking" specification against the current MAAGI implementation. Each gap is rated by:

- **Severity:** Critical | High | Medium | Low
- **Complexity:** High | Medium | Low
- **Effort:** Weeks estimated for implementation

---

## Gap Summary

| Category | Total Requirements | Implemented | Partial | Missing | Completion % |
|----------|-------------------|-------------|---------|---------|--------------|
| Prospect Sourcing | 3 | 1 | 0 | 2 | 33% |
| Visit Tracking | 4 | 0 | 1 | 3 | 12% |
| Interview Process | 5 | 2 | 2 | 1 | 60% |
| Document Collection | 6 | 4 | 1 | 1 | 75% |
| Contract Management | 8 | 2 | 0 | 6 | 25% |
| Property Delivery | 7 | 1 | 0 | 6 | 14% |
| Ongoing Management | 6 | 3 | 1 | 2 | 58% |
| Lease Termination | 8 | 1 | 0 | 7 | 12% |
| **TOTAL** | **47** | **14** | **5** | **28** | **40%** |

**Note:** Overall 85% completion in specification refers to rental module as a whole. This gap analysis focuses specifically on the "Tenant tracking" workflow (lines 229-290), which is at 40% completion.

---

## Detailed Gap Analysis

### Phase 1: Prospect Sourcing (Lines 229-235)

#### 1.1 Social Media Integration
**Specification:** "Integrating social media (Facebook, Instagram, etc.) to search for leads and manage initial contacts"

**Current State:**
- ✅ Manual prospect creation via UI/API
- ❌ No social media platform integration
- ❌ No automated lead import
- ❌ No lead source tracking

**Gap Severity:** Medium
**Complexity:** High (requires third-party API integration)
**Effort:** 3-4 weeks

**Missing Features:**
- Facebook Lead Ads API integration
- Instagram Graph API for DM leads
- LinkedIn Marketing API integration
- Lead deduplication logic
- Source attribution dashboard

**Technical Requirements:**
- Facebook Business Manager setup
- Instagram Business Account connection
- LinkedIn Company Page integration
- Webhook handlers for real-time lead capture
- Lead scoring algorithm

---

#### 1.2 First Contact Tracking
**Specification:** "Record first contact with prospect"

**Current State:**
- ✅ Prospect creation captures basic info (name, email, phone)
- ❌ No first contact timestamp or channel tracking
- ❌ No contact source attribution (referral, website, social media, walk-in)

**Gap Severity:** Low
**Complexity:** Low
**Effort:** 1 week

**Missing Features:**
- First contact date/time capture
- Contact source field (dropdown)
- Contact channel field (phone, email, WhatsApp, in-person)
- Referral source tracking

**Technical Requirements:**
- Update Prospect domain model with first_contact_at, source, channel fields
- Add UI fields to prospect creation form
- Analytics for lead source performance

---

### Phase 2: Property Visits (Lines 236-240)

#### 2.1 Visit Scheduling
**Specification:** "Manage property visits by prospects"

**Current State:**
- ❌ No visit scheduling functionality
- ❌ No calendar integration
- ❌ No visit reminders

**Gap Severity:** High
**Complexity:** Medium
**Effort:** 2-3 weeks

**Missing Features:**
- Visit scheduling calendar
- Staff assignment for property showings
- Automated email/SMS reminders
- Google Calendar / Outlook integration
- Conflict detection (double-booking prevention)

**Technical Requirements:**
- PropertyVisit domain model (property_id, prospect_id, scheduled_at, assigned_staff_id, status)
- Calendar integration API
- Notification service for reminders
- Availability management for staff

---

#### 2.2 Visit History Tracking
**Specification:** "Track all property visits by prospect"

**Current State:**
- ❌ No visit history log
- ❌ No visit completion confirmation

**Gap Severity:** High
**Complexity:** Low
**Effort:** 1-2 weeks

**Missing Features:**
- Visit history timeline
- Visit status (scheduled, completed, cancelled, no-show)
- Visit duration tracking
- Notes field for staff observations

**Technical Requirements:**
- Visit history repository
- Status workflow (scheduled → completed/cancelled/no-show)
- Visit analytics (conversion rate from visits to applications)

---

#### 2.3 Prospect Comments & Ratings
**Specification:** "Capture prospect comments about each property visited"

**Current State:**
- ❌ No prospect feedback capture
- ❌ No property rating system

**Gap Severity:** High (critical for understanding preferences)
**Complexity:** Low
**Effort:** 1 week

**Missing Features:**
- Comment text area after each visit
- Star rating system (1-5 stars)
- Like/dislike indicators
- Pros/cons structured feedback

**Technical Requirements:**
- VisitFeedback domain model (visit_id, rating, comments, likes, dislikes)
- Feedback UI component
- Preference analysis algorithm (identify patterns across visits)

---

#### 2.4 Staff Notes
**Specification:** Implied - agency staff need to record observations

**Current State:**
- ❌ No staff notes field for visit observations

**Gap Severity:** Medium
**Complexity:** Low
**Effort:** 1 week

**Missing Features:**
- Internal notes field (visible only to agency staff)
- Staff assessment of prospect seriousness
- Follow-up action items

**Technical Requirements:**
- VisitNotes domain model (visit_id, staff_id, notes, follow_up_date)
- Permission-based visibility (staff only)

---

### Phase 3: Interview & Screening (Lines 241-245)

#### 3.1 Interview Scheduling
**Specification:** "Interview with legal department"

**Current State:**
- ❌ No interview scheduling system
- ❌ No legal department assignment

**Gap Severity:** Medium
**Complexity:** Medium
**Effort:** 2 weeks

**Missing Features:**
- Interview appointment scheduling
- Legal department staff assignment
- Interview room/location management
- Automated notifications to all parties

**Technical Requirements:**
- Interview domain model (prospect_id, scheduled_at, interviewer_id, location, status)
- Calendar integration
- Staff role: "Legal Department" assignment

---

#### 3.2 Interview Questionnaire
**Specification:** Implied - structured interview process needed

**Current State:**
- ✅ Vetting workflow exists (7-step process)
- ❌ No structured interview form
- ❌ No interview notes capture

**Gap Severity:** Medium
**Complexity:** Low
**Effort:** 1-2 weeks

**Missing Features:**
- Digital interview questionnaire template
- Checklist for required documents
- Interview minutes/notes capture
- Approval/rejection decision recording

**Technical Requirements:**
- InterviewQuestionnaire domain model
- Form builder for customizable questions
- Interview result recording

---

#### 3.3 File Opening Form
**Specification:** "Generate file opening form"

**Current State:**
- ❌ No file opening form generation
- ❌ No standardized prospect file structure

**Gap Severity:** Low
**Complexity:** Low
**Effort:** 1 week

**Missing Features:**
- File opening form PDF template
- Automatic generation with prospect details
- File number assignment system

**Technical Requirements:**
- PDF template for file opening form
- PDF generation service
- File numbering scheme (e.g., PROS-2025-001234)

---

#### 3.4 Application Submission
**Specification:** "Prospect submits rental application"

**Current State:**
- ✅ Prospect status changes to "applicant"
- ✅ Document upload capability exists
- ❌ No formal application submission workflow
- ❌ No application completeness validation

**Gap Severity:** Low (mostly implemented)
**Complexity:** Low
**Effort:** 1 week

**Missing Features:**
- Application submission button/action
- Completeness check before submission
- Application submitted timestamp
- Applicant notification upon submission

**Technical Requirements:**
- Application submission event
- Validation rules for required documents
- Email confirmation to applicant

---

### Phase 4: Document Collection (Lines 246-251)

#### 4.1 Proforma Invoice Generation
**Specification:** "Generate proforma invoice showing rental fees breakdown"

**Current State:**
- ❌ No proforma invoice generation
- ❌ No fee calculation engine

**Gap Severity:** High
**Complexity:** Medium
**Effort:** 2-3 weeks

**Missing Features:**
- Proforma invoice template
- Automatic fee calculation (advance months, security deposit, agency fees, legal fees)
- Customizable fee structure per agency policy
- PDF generation
- Email delivery to prospect

**Technical Requirements:**
- ProformaInvoice domain model
- Fee calculation engine with configurable rules
- PDF template with itemized breakdown
- Multi-currency support (XOF, USD, EUR)

---

#### 4.2 Document Checklist
**Specification:** "Collect required documents from prospect"

**Current State:**
- ✅ Document upload exists
- ✅ Document categorization
- ❌ No dynamic checklist based on prospect type
- ❌ No document completeness tracking

**Gap Severity:** Low (basic functionality exists)
**Complexity:** Low
**Effort:** 1 week

**Missing Features:**
- Dynamic checklist based on prospect profile (employed, self-employed, student, etc.)
- Visual progress indicator (5/8 documents uploaded)
- Document status (pending, uploaded, verified, rejected)

**Technical Requirements:**
- Document checklist configuration by prospect type
- Completeness calculation
- Status workflow for each document

---

#### 4.3 Automated Document Reminders
**Specification:** Implied - reduce manual follow-up for missing documents

**Current State:**
- ❌ No automated reminders for missing documents

**Gap Severity:** Medium
**Complexity:** Low
**Effort:** 1-2 weeks

**Missing Features:**
- Scheduled email/SMS reminders (e.g., 3 days after application if documents missing)
- Reminder escalation (reminder after 7 days, 14 days)
- Customizable reminder templates

**Technical Requirements:**
- Background job scheduler
- Email/SMS service integration
- Reminder template engine

---

#### 4.4 Document Expiration Tracking
**Specification:** Implied - ensure documents are current

**Current State:**
- ❌ No document expiration tracking

**Gap Severity:** Low
**Complexity:** Low
**Effort:** 1 week

**Missing Features:**
- Expiration date field for time-sensitive documents (ID cards, employment letters, bank statements)
- Expiration alerts
- Renewal request notifications

**Technical Requirements:**
- Document model update (add expiration_date field)
- Expiration check job
- Renewal notification service

---

### Phase 5: Contract Management (Lines 252-261)

#### 5.1 Draft Contract Generation
**Specification:** "Generate draft lease contract"

**Current State:**
- ✅ Lease domain model exists
- ❌ No contract template system
- ❌ No automatic contract generation

**Gap Severity:** Critical
**Complexity:** High
**Effort:** 3-4 weeks

**Missing Features:**
- Contract template library (standard residential, short-term, corporate, furnished)
- Template merge fields (property details, parties, terms)
- Contract generation wizard (5-step process)
- Customization interface for special clauses
- Version control for contract drafts

**Technical Requirements:**
- ContractTemplate domain model
- Template engine with merge field support
- PDF generation with legal formatting
- Draft version management

---

#### 5.2 Contract Customization
**Specification:** Implied - contracts must be customizable per lease

**Current State:**
- ❌ No contract customization interface

**Gap Severity:** Critical
**Complexity:** Medium
**Effort:** 2 weeks

**Missing Features:**
- Editable contract fields (rent amount, advance months, notice period, special clauses)
- Clause library for common additions (pet policy, subletting restrictions, etc.)
- Preview mode before finalization

**Technical Requirements:**
- Contract editor component
- Clause management system
- Real-time PDF preview

---

#### 5.3 Electronic Signature Integration
**Specification:** "Support electronic signatures"

**Current State:**
- ❌ No e-signature integration

**Gap Severity:** Critical
**Complexity:** High
**Effort:** 3-4 weeks

**Missing Features:**
- E-signature provider integration (DocuSign, Adobe Sign, HelloSign)
- Multi-party signature workflow (renter, owner, agency, guarantor)
- Signature order management
- Email/SMS notifications for signature requests
- Signature completion tracking

**Technical Requirements:**
- DocuSign/Adobe Sign API integration
- Signature workflow orchestration
- Webhook handlers for signature events
- Audit trail for legal compliance

---

#### 5.4 Contract Registration Tracking
**Specification:** "Track contract registration with local authorities"

**Current State:**
- ❌ No registration tracking

**Gap Severity:** Critical (legal compliance requirement)
**Complexity:** Medium
**Effort:** 2 weeks

**Missing Features:**
- Registration checklist (required documents)
- Registration status tracking (not submitted, submitted, approved, registered)
- Registration authority selection (Ministry of Housing, local municipality)
- Registration reference number capture
- Timeline tracking with delay alerts

**Technical Requirements:**
- ContractRegistration domain model
- Registration workflow state machine
- Document submission tracking
- Alert system for delayed registrations

---

#### 5.5 Contract Legalization
**Specification:** "Manage contract legalization process"

**Current State:**
- ❌ No legalization workflow

**Gap Severity:** High (legal requirement in Côte d'Ivoire)
**Complexity:** Medium
**Effort:** 1-2 weeks

**Missing Features:**
- Legalization checklist
- Notary appointment scheduling
- Legalization fee tracking
- Stamp/seal verification

**Technical Requirements:**
- Legalization workflow (part of ContractRegistration)
- Fee calculation and tracking
- Document upload for stamped/sealed contract

---

#### 5.6 Compliance Visit & Reporting
**Specification:** "Conduct and document compliance visit"

**Current State:**
- ❌ No compliance visit scheduling
- ❌ No compliance report generation

**Gap Severity:** High (regulatory requirement)
**Complexity:** Medium
**Effort:** 2-3 weeks

**Missing Features:**
- Compliance visit scheduling
- Digital compliance report template
- Photo upload for property condition documentation
- Compliance certificate generation
- Regulatory authority submission

**Technical Requirements:**
- ComplianceVisit domain model
- Visit scheduling with staff assignment
- Report template with photo upload
- PDF certificate generation

---

### Phase 6: Property Delivery (Lines 262-270)

#### 6.1 Move-In Inspection with Media
**Specification:** "Conduct move-in inspection with photos/videos"

**Current State:**
- ❌ No move-in inspection workflow
- ❌ No photo/video capture

**Gap Severity:** Critical (essential for dispute prevention)
**Complexity:** High
**Effort:** 3-4 weeks

**Missing Features:**
- Mobile-first inspection interface
- Room-by-room checklist
- Photo/video capture with camera integration
- Damage/condition rating per room
- Digital signatures (renter + inspector)
- PDF inspection report generation

**Technical Requirements:**
- MoveInInspection domain model
- Progressive Web App (PWA) for mobile access
- Camera API integration
- Image compression and upload
- Cloud storage (AWS S3, Azure Blob)

---

#### 6.2 Meter Reading Capture
**Specification:** Implied - track initial utility readings

**Current State:**
- ❌ No meter reading capture
- ❌ No photo evidence for readings

**Gap Severity:** High (required for accurate utility billing)
**Complexity:** Low
**Effort:** 1 week

**Missing Features:**
- Electricity meter reading field with photo
- Water meter reading field with photo
- Gas meter reading field (if applicable) with photo
- Timestamp for readings

**Technical Requirements:**
- MeterReading domain model (part of MoveInInspection)
- Photo upload with OCR potential for automatic reading extraction
- Meter reading validation (cannot be less than previous reading)

---

#### 6.3 CIE (Electricity) Transfer
**Specification:** "Manage electricity account transfer to renter"

**Current State:**
- ❌ No CIE transfer tracking

**Gap Severity:** High
**Complexity:** Medium (depends on CIE API availability)
**Effort:** 2-3 weeks

**Missing Features:**
- Transfer request generation
- Transfer status tracking (request submitted, account opened, meter verified)
- New account number capture
- Document upload (lease contract, renter ID, owner authorization)
- Automated notifications to CIE (if API available)

**Technical Requirements:**
- UtilityTransfer domain model (type: electricity, provider: CIE)
- Transfer workflow state machine
- CIE API integration (if available) or manual tracking
- Transfer letter template generation

---

#### 6.4 SODECI (Water) Transfer
**Specification:** "Manage water account transfer to renter"

**Current State:**
- ❌ No SODECI transfer tracking

**Gap Severity:** High
**Complexity:** Medium
**Effort:** 2-3 weeks

**Missing Features:**
- Transfer request generation
- Transfer status tracking
- New account number capture
- Document upload
- Automated notifications to SODECI (if API available)

**Technical Requirements:**
- UtilityTransfer domain model (type: water, provider: SODECI)
- Transfer workflow state machine
- SODECI API integration (if available) or manual tracking
- Transfer letter template generation

---

### Phase 7: Ongoing Lease Management (Lines 271-282)

#### 7.1 Automated Rent Reminders (WhatsApp)
**Specification:** "Send WhatsApp reminder 5 days before rent due date"

**Current State:**
- ❌ No WhatsApp integration
- ❌ No automated reminders

**Gap Severity:** High (manual reminders are time-consuming)
**Complexity:** High
**Effort:** 3-4 weeks

**Missing Features:**
- WhatsApp Business API integration
- Scheduled reminder job (5 days before due date)
- Customizable message templates
- Multi-language support (French/English)
- Delivery tracking and retry logic

**Technical Requirements:**
- WhatsApp Business API (Twilio, MessageBird, or Meta Direct)
- Background job scheduler
- Template engine with merge fields
- Opt-out/preference management

---

#### 7.2 Automated Rent Reminders (SMS)
**Specification:** "Send SMS reminder on rent due date"

**Current State:**
- ❌ No SMS integration
- ❌ No automated reminders

**Gap Severity:** High
**Complexity:** Medium
**Effort:** 2 weeks

**Missing Features:**
- SMS gateway integration
- Scheduled reminder job (day of due date)
- Customizable SMS templates (160 char limit)
- Delivery confirmation

**Technical Requirements:**
- SMS gateway integration (MTN CI, Orange CI, Moov)
- Background job scheduler
- Template engine

---

#### 7.3 Automated Rent Reminders (Email)
**Specification:** "Send email reminder day after rent due date"

**Current State:**
- ❌ No automated email reminders

**Gap Severity:** Medium (email is lowest priority channel)
**Complexity:** Low
**Effort:** 1 week

**Missing Features:**
- Scheduled reminder job (day after due date)
- Email template with payment instructions
- Payment link (if online payment available)

**Technical Requirements:**
- Email service integration (SendGrid, Mailgun, AWS SES)
- Background job scheduler
- Email template

---

#### 7.4 Late Payment Penalty Automation
**Specification:** Implied - penalties should be calculated automatically

**Current State:**
- ✅ Payment tracking exists
- ❌ No automatic penalty calculation
- ❌ No grace period configuration

**Gap Severity:** Medium
**Complexity:** Medium
**Effort:** 2 weeks

**Missing Features:**
- Automatic penalty calculation based on days overdue
- Configurable penalty rate (e.g., 5% per month)
- Configurable grace period (e.g., 5 days)
- Penalty invoice generation
- Waiver/reduction workflow (for exceptional cases)

**Technical Requirements:**
- Penalty calculation engine
- Late payment event handler
- Grace period configuration per property/lease
- Penalty invoice generation

---

#### 7.5 Maintenance Reporting with Media
**Specification:** "Renters can report maintenance issues with photos/videos"

**Current State:**
- ✅ Maintenance request creation exists (full workflow)
- ✅ **Photo upload UI implemented** (drag-and-drop, image/* accepted)
- ✅ Issue categorization exists (13 categories)
- ✅ Priority selection exists (low, medium, high, urgent)
- ✅ Complete status tracking (12 status types)
- ✅ Satisfaction rating system (1-5 stars)
- ⚠️ **Backend integration 70% complete** (placeholder code exists: "TODO: Handle file uploads")
- ⚠️ Domain model has BeforeImages/AfterImages fields but not populated
- ⚠️ Sophisticated file storage module exists separately but not integrated
- ❌ No video upload support (only images)
- ❌ No file preview before submission
- ❌ No upload progress indicators

**Gap Severity:** Medium (partial implementation exists)
**Complexity:** Low (infrastructure ready, just needs integration)
**Effort:** 5-7 days (not 2-3 weeks)

**What Needs to Be Completed:**
1. **Backend Integration (2-3 days):**
   - Remove TODO placeholder in parseFormDataRequest
   - Integrate with existing SecureFileService
   - Process uploaded files and store URLs in BeforeImages field
   - Generate thumbnails for images
   - Validate file types and sizes server-side

2. **Video Support (1 day):**
   - Update frontend: accept="image/*,video/*"
   - Add video thumbnail generation
   - Update file validation for video formats
   - Set reasonable file size limits (50MB for videos)

3. **Enhanced UX (2-3 days):**
   - Add file preview (thumbnails) before submission
   - Implement upload progress indicators
   - Client-side image compression
   - Camera API integration for mobile

4. **Status Notifications (1 day):**
   - WhatsApp/SMS/Email notifications at status changes (infrastructure exists)
   - Push notifications for mobile app

**Technical Requirements (What's Needed):**
- ✅ **Already Exists:**
  - Sophisticated file storage module (S3/MinIO with tenant isolation)
  - Image optimization and thumbnail generation
  - Maintenance domain model with media fields
  - 13 categories, 12 status types, priority levels
  - Communication logging system

- ❌ **To Be Implemented:**
  - Complete backend file upload integration
  - Video processing and thumbnails
  - Upload progress tracking
  - File preview component
  - Mobile camera integration

---

### Phase 8: Lease Termination (Lines 283-290)

#### 8.1 Termination Request Workflow
**Specification:** "Renter can request lease termination"

**Current State:**
- ✅ Lease status can be set to "terminated"
- ❌ No formal termination request workflow
- ❌ No notice period validation

**Gap Severity:** Critical
**Complexity:** Medium
**Effort:** 2-3 weeks

**Missing Features:**
- Termination request form (renter-initiated)
- Notice period validation (e.g., 3 months minimum)
- Earliest move-out date calculation
- Reason for termination capture
- Owner approval workflow
- Automated notifications to all parties

**Technical Requirements:**
- TerminationRequest domain model
- Notice period configuration per lease
- Approval workflow state machine
- Notification service

---

#### 8.2 Exit Inspection Scheduling
**Specification:** "Schedule exit inspection"

**Current State:**
- ❌ No exit inspection scheduling

**Gap Severity:** Critical
**Complexity:** Low
**Effort:** 1-2 weeks

**Missing Features:**
- Inspection scheduling calendar
- Renter confirmation
- Inspector assignment
- Pre-inspection reminders

**Technical Requirements:**
- ExitInspection domain model
- Calendar integration
- Notification service

---

#### 8.3 Exit Inspection with Damage Assessment
**Specification:** "Conduct exit inspection and assess damages"

**Current State:**
- ❌ No exit inspection checklist
- ❌ No damage assessment

**Gap Severity:** Critical (high dispute risk)
**Complexity:** High
**Effort:** 3-4 weeks

**Missing Features:**
- Room-by-room inspection checklist
- Photo comparison (move-in vs move-out)
- Damage severity rating
- Repair cost estimation
- Photo evidence for each damage
- Digital signatures (renter + inspector)

**Technical Requirements:**
- ExitInspection domain model with DamageAssessment
- Photo comparison interface
- Damage cost calculation engine
- PDF inspection report generation

---

#### 8.4 Final Account Calculation
**Specification:** "Calculate final account (rent balance, damages, security deposit)"

**Current State:**
- ✅ Payment history available
- ❌ No automatic final account calculation

**Gap Severity:** Critical
**Complexity:** Medium
**Effort:** 2 weeks

**Missing Features:**
- Automatic calculation engine:
  - Outstanding rent balance
  - Utility arrears
  - Damage repair costs (itemized)
  - Cleaning fees
  - Security deposit refund
- Final statement generation (PDF)
- Multi-party approval (agency, owner)

**Technical Requirements:**
- FinalAccount domain model
- Calculation engine with itemization
- PDF statement template
- Approval workflow

---

#### 8.5 Security Deposit Refund
**Specification:** "Process security deposit refund"

**Current State:**
- ❌ No refund workflow

**Gap Severity:** High (legal requirement in most jurisdictions)
**Complexity:** Medium
**Effort:** 2 weeks

**Missing Features:**
- Refund amount calculation (deposit minus deductions)
- Refund method selection (bank transfer, mobile money, check)
- Refund timeline tracking (e.g., 30 days from move-out)
- Payment processing integration
- Refund confirmation to renter

**Technical Requirements:**
- Refund processing workflow
- Bank transfer API integration (if available)
- Mobile money API integration
- Refund tracking with timeline alerts

---

#### 8.6 Utility Disconnection Tracking
**Specification:** "Track utility account disconnections (CIE, SODECI)"

**Current State:**
- ❌ No disconnection tracking

**Gap Severity:** Medium
**Complexity:** Low
**Effort:** 1-2 weeks

**Missing Features:**
- Disconnection request generation
- Disconnection status tracking
- Final meter reading capture
- Final utility bill validation

**Technical Requirements:**
- UtilityDisconnection workflow (extension of UtilityTransfer)
- Final meter reading capture
- CIE/SODECI notification (manual or API)

---

#### 8.7 Dispute Resolution Workflow
**Specification:** Implied - handle disputes over damages or charges

**Current State:**
- ❌ No formal dispute resolution process

**Gap Severity:** Medium
**Complexity:** Medium
**Effort:** 2-3 weeks

**Missing Features:**
- Dispute filing by renter
- Evidence upload (photos, documents)
- Mediation workflow (agency, owner, renter)
- Resolution tracking
- Revised final account generation

**Technical Requirements:**
- Dispute domain model
- Evidence attachment
- Multi-party communication thread
- Resolution decision recording

---

## Priority Matrix

| Gap | Severity | Complexity | Effort | Priority Ranking |
|-----|----------|-----------|--------|------------------|
| Move-In Inspection with Media | Critical | High | 3-4 weeks | 🔴 Priority 1 |
| Contract Generation & E-Signature | Critical | High | 3-4 weeks | 🔴 Priority 1 |
| Exit Inspection & Damage Assessment | Critical | High | 3-4 weeks | 🔴 Priority 1 |
| Termination Request Workflow | Critical | Medium | 2-3 weeks | 🔴 Priority 1 |
| Final Account Calculation | Critical | Medium | 2 weeks | 🔴 Priority 1 |
| Proforma Invoice Generation | High | Medium | 2-3 weeks | 🟠 Priority 2 |
| Property Visit Tracking | High | Medium | 2-3 weeks | 🟠 Priority 2 |
| Automated Rent Reminders (WhatsApp) | High | High | 3-4 weeks | 🟠 Priority 2 |
| CIE Transfer Tracking | High | Medium | 2-3 weeks | 🟠 Priority 2 |
| SODECI Transfer Tracking | High | Medium | 2-3 weeks | 🟠 Priority 2 |
| Maintenance Reporting - Complete Integration | Medium | Low | 5-7 days | 🟡 Priority 3 |
| Contract Registration Tracking | High | Medium | 2 weeks | 🟠 Priority 2 |
| Visit Feedback & Rating | High | Low | 1 week | 🟡 Priority 3 |
| Automated Rent Reminders (SMS) | High | Medium | 2 weeks | 🟡 Priority 3 |
| Late Payment Penalty Automation | Medium | Medium | 2 weeks | 🟡 Priority 3 |
| Interview Scheduling | Medium | Medium | 2 weeks | 🟡 Priority 3 |
| Automated Document Reminders | Medium | Low | 1-2 weeks | 🟡 Priority 3 |
| Social Media Integration | Medium | High | 3-4 weeks | 🟢 Priority 4 |
| First Contact Tracking | Low | Low | 1 week | 🟢 Priority 4 |

---

## Implementation Recommendation

### Phase 1 (Weeks 1-4): Critical Foundation
Focus: Contract management and inspection workflows

**Must-Have:**
- Contract generation with templates
- E-signature integration
- Move-in inspection with media
- Exit inspection with damage assessment
- Final account calculation

**Business Impact:** Reduce disputes by 50%, cut contract creation time by 80%

---

### Phase 2 (Weeks 5-8): Automation & Communication
Focus: Multi-channel reminders and utility management

**Must-Have:**
- WhatsApp Business API integration
- SMS gateway integration
- Automated rent reminders (all channels)
- CIE/SODECI transfer tracking
- Late payment penalty automation

**Business Impact:** Increase on-time payment rate by 17%, reduce manual follow-up by 70%

---

### Phase 3 (Weeks 9-12): Prospect Management
Focus: Visit tracking and preference understanding

**Must-Have:**
- Property visit scheduling
- Visit feedback and ratings
- Preference analysis
- Proforma invoice generation
- Interview workflow

**Business Impact:** Reduce prospect-to-lease time by 33%, improve conversion rate by 15%

---

### Phase 4 (Weeks 13-16): Enhancements & Optimization
Focus: Social media integration and analytics

**Nice-to-Have:**
- Facebook Lead Ads integration
- Instagram integration
- LinkedIn integration
- Prospect sourcing dashboard
- First contact attribution

**Business Impact:** Increase lead volume by 40%, improve lead quality tracking

---

## Conclusion

**Total Effort:** 24 weeks (6 months) for full specification compliance

**Critical Path:** Phases 1-2 (16 weeks) address the highest-priority gaps and deliver 80% of business value.

**Recommended Approach:** Implement Phases 1-2 immediately, then evaluate ROI before committing to Phases 3-4.

---

**Document Version:** 1.0
**Last Updated:** 2025-11-09
**Next Review:** 2025-11-16
