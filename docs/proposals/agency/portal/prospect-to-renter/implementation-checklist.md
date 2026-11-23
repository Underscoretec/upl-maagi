# Implementation Checklist: Prospect-to-Renter Workflow

**Date:** 2025-11-09
**Status:** Shipped — code-verified 2026-08-08 (see docs/BACKLOG.md §B).
**Target Completion:** 24 weeks (6 months)

---

## Revision History

| Date | Change |
|------|--------|
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Ready for Development"). Evidence: prospect_service.go:467 ConvertToRenter + POST /:id/convert-to-renter. Tracked in docs/BACKLOG.md §B. |

## How to Use This Checklist

This document provides actionable tasks organized by implementation phase. Each task includes:
- **Owner:** Backend (BE), Frontend (FE), DevOps (DO), All
- **Estimated Effort:** Hours or days
- **Dependencies:** What must be completed first
- **Acceptance Criteria:** How to verify completion

**Status Legend:**
- ⏸️ Not Started
- 🔵 In Progress
- ✅ Complete
- 🔴 Blocked

---

## Phase 1: Foundation (Weeks 1-4)

### Backend Tasks

#### Domain Models

- [ ] **Create PropertyVisit domain model** (BE, 1 day)
  - Fields: id, property_id, prospect_id, scheduled_at, completed_at, assigned_staff_id, status (scheduled/completed/cancelled/no-show), duration_minutes
  - Status: ⏸️
  - Acceptance: Unit tests pass, migration runs successfully

- [ ] **Create VisitFeedback domain model** (BE, 0.5 day)
  - Fields: id, visit_id, rating (1-5), comments, likes (array), dislikes (array), created_at
  - Status: ⏸️
  - Acceptance: Unit tests pass, linked to PropertyVisit

- [ ] **Create Interview domain model** (BE, 1 day)
  - Fields: id, prospect_id, scheduled_at, interviewer_id (staff), location, status, questionnaire_responses (JSONB), notes, decision (approve/request_docs/reject), created_at
  - Status: ⏸️
  - Acceptance: Unit tests pass, migration runs

- [ ] **Create ProformaInvoice domain model** (BE, 1 day)
  - Fields: id, prospect_id, property_id, monthly_rent, advance_months, security_deposit, agency_fees, legal_fees, registration_fees, total_due, payment_due_date, valid_until, created_at
  - Status: ⏸️
  - Acceptance: Unit tests pass, fee calculations verified

- [ ] **Create ContractTemplate domain model** (BE, 1 day)
  - Fields: id, name, template_type (standard/short_term/corporate/furnished/custom), content (text with merge fields), version, active, created_at, updated_at
  - Status: ⏸️
  - Acceptance: Unit tests pass, template versioning works

- [ ] **Create UtilityTransfer domain model** (BE, 1 day)
  - Fields: id, lease_id, utility_type (electricity/water), provider (CIE/SODECI), previous_owner, new_owner, transfer_request_date, transfer_completion_date, old_account_number, new_account_number, initial_meter_reading, status (not_started/requested/completed), documents (array of URLs)
  - Status: ⏸️
  - Acceptance: Unit tests pass, status workflow validated

- [ ] **Create TerminationRequest domain model** (BE, 1 day)
  - Fields: id, lease_id, requested_by (renter/owner), requested_move_out_date, notice_given_date, notice_period_days, meets_notice_requirement (boolean), reason, reason_details, status (pending/approved/denied), approval_date, created_at
  - Status: ⏸️
  - Acceptance: Unit tests pass, notice period validation works

- [ ] **Create ExitInspection domain model** (BE, 2 days)
  - Fields: id, lease_id, inspection_date, inspector_id, move_in_inspection_id (reference), room_inspections (JSONB array), damages (JSONB array with cost estimates), final_meter_readings (JSONB), renter_signature, inspector_signature, created_at
  - Status: ⏸️
  - Acceptance: Unit tests pass, comparison logic works

- [ ] **Create FinalAccount domain model** (BE, 1 day)
  - Fields: id, lease_id, exit_inspection_id, outstanding_rent, utility_arrears, damage_repair_costs (itemized JSONB), cleaning_fees, other_charges, total_charges, security_deposit_held, refund_amount, refund_method (bank/mobile_money/check), refund_status, refund_date, created_at
  - Status: ⏸️
  - Acceptance: Unit tests pass, calculations verified

#### Repositories & Services

- [ ] **Implement PropertyVisitRepository** (BE, 0.5 day)
  - Methods: Create, FindByID, FindByProspectID, FindByPropertyID, Update, List (with filters)
  - Status: ⏸️
  - Dependencies: PropertyVisit model
  - Acceptance: Repository tests pass

- [ ] **Implement PropertyVisitService** (BE, 1 day)
  - Methods: ScheduleVisit, CancelVisit, CompleteVisit, AddFeedback, GetVisitHistory, GetPreferenceSummary
  - Status: ⏸️
  - Dependencies: PropertyVisitRepository
  - Acceptance: Service tests pass, preference analysis works

- [ ] **Implement InterviewService** (BE, 1 day)
  - Methods: ScheduleInterview, CompleteInterview, GenerateFileOpeningForm
  - Status: ⏸️
  - Dependencies: Interview model
  - Acceptance: Service tests pass, PDF generation works

- [ ] **Implement ProformaInvoiceService** (BE, 1 day)
  - Methods: GenerateInvoice, CalculateFees, SendToProspect
  - Status: ⏸️
  - Dependencies: ProformaInvoice model
  - Acceptance: Fee calculations correct, PDF generates

- [ ] **Implement ContractService** (BE, 2 days)
  - Methods: GenerateContract, CustomizeContract, GetTemplates
  - Status: ⏸️
  - Dependencies: ContractTemplate model
  - Acceptance: Merge fields work, PDF renders correctly

- [ ] **Implement TerminationService** (BE, 2 days)
  - Methods: SubmitRequest, ValidateNoticePeriod, ApproveRequest, DenyRequest
  - Status: ⏸️
  - Dependencies: TerminationRequest model
  - Acceptance: Notice period validation accurate

- [ ] **Implement ExitInspectionService** (BE, 2 days)
  - Methods: ScheduleInspection, ConductInspection, AssessDamages, GenerateReport
  - Status: ⏸️
  - Dependencies: ExitInspection model
  - Acceptance: Photo comparison works, damage costs calculated

- [ ] **Implement FinalAccountService** (BE, 2 days)
  - Methods: CalculateFinalAccount, GenerateStatement, ProcessRefund
  - Status: ⏸️
  - Dependencies: FinalAccount model, ExitInspection
  - Acceptance: All charges/credits calculated correctly

#### API Endpoints

- [ ] **Property Visit API endpoints** (BE, 1 day)
  - POST /api/v1/property-visits (schedule visit)
  - GET /api/v1/property-visits/:id
  - GET /api/v1/prospects/:id/visits
  - PUT /api/v1/property-visits/:id (update/cancel)
  - POST /api/v1/property-visits/:id/feedback
  - Status: ⏸️
  - Dependencies: PropertyVisitService
  - Acceptance: API tests pass, documented in Swagger

- [ ] **Interview API endpoints** (BE, 1 day)
  - POST /api/v1/interviews
  - GET /api/v1/interviews/:id
  - PUT /api/v1/interviews/:id
  - POST /api/v1/interviews/:id/complete
  - GET /api/v1/interviews/:id/file-opening-form (download PDF)
  - Status: ⏸️
  - Dependencies: InterviewService
  - Acceptance: API tests pass

- [ ] **Proforma Invoice API endpoints** (BE, 0.5 day)
  - POST /api/v1/proforma-invoices
  - GET /api/v1/proforma-invoices/:id
  - GET /api/v1/proforma-invoices/:id/pdf
  - POST /api/v1/proforma-invoices/:id/send
  - Status: ⏸️
  - Dependencies: ProformaInvoiceService
  - Acceptance: Invoice generation and email delivery work

- [ ] **Contract API endpoints** (BE, 1 day)
  - GET /api/v1/contract-templates
  - POST /api/v1/leases/:id/generate-contract
  - GET /api/v1/leases/:id/contract
  - PUT /api/v1/leases/:id/contract
  - POST /api/v1/leases/:id/contract/preview (PDF)
  - Status: ⏸️
  - Dependencies: ContractService
  - Acceptance: Contract CRUD and PDF preview work

- [ ] **Termination API endpoints** (BE, 1 day)
  - POST /api/v1/leases/:id/termination-request
  - GET /api/v1/termination-requests/:id
  - PUT /api/v1/termination-requests/:id/approve
  - PUT /api/v1/termination-requests/:id/deny
  - Status: ⏸️
  - Dependencies: TerminationService
  - Acceptance: Workflow state transitions work

- [ ] **Exit Inspection API endpoints** (BE, 1 day)
  - POST /api/v1/exit-inspections
  - GET /api/v1/exit-inspections/:id
  - PUT /api/v1/exit-inspections/:id
  - POST /api/v1/exit-inspections/:id/damage-assessment
  - GET /api/v1/exit-inspections/:id/report (PDF)
  - Status: ⏸️
  - Dependencies: ExitInspectionService
  - Acceptance: Photo upload and comparison work

- [ ] **Final Account API endpoints** (BE, 0.5 day)
  - GET /api/v1/leases/:id/final-account
  - POST /api/v1/final-accounts/:id/approve
  - GET /api/v1/final-accounts/:id/statement (PDF)
  - POST /api/v1/final-accounts/:id/process-refund
  - Status: ⏸️
  - Dependencies: FinalAccountService
  - Acceptance: Calculation and PDF generation work

#### Database Migrations

- [ ] **Create property_visits table** (BE, 0.5 day)
  - Status: ⏸️
  - Acceptance: Migration runs without errors, indexes created

- [ ] **Create visit_feedback table** (BE, 0.5 day)
  - Status: ⏸️
  - Acceptance: Foreign key to property_visits works

- [ ] **Create interviews table** (BE, 0.5 day)
  - Status: ⏸️
  - Acceptance: JSONB fields for questionnaire work

- [ ] **Create proforma_invoices table** (BE, 0.5 day)
  - Status: ⏸️
  - Acceptance: Decimal fields for amounts precise

- [ ] **Create contract_templates table** (BE, 0.5 day)
  - Status: ⏸️
  - Acceptance: Version control fields work

- [ ] **Create utility_transfers table** (BE, 0.5 day)
  - Status: ⏸️
  - Acceptance: Enum for utility_type and provider

- [ ] **Create termination_requests table** (BE, 0.5 day)
  - Status: ⏸️
  - Acceptance: Notice period calculation fields correct

- [ ] **Create exit_inspections table** (BE, 0.5 day)
  - Status: ⏸️
  - Acceptance: JSONB fields for room data work

- [ ] **Create final_accounts table** (BE, 0.5 day)
  - Status: ⏸️
  - Acceptance: All calculation fields present

### Frontend Tasks

#### Components

- [ ] **Create PropertyVisitScheduler component** (FE, 2 days)
  - Features: Calendar picker, staff assignment, property selection, time slots
  - Status: ⏸️
  - Dependencies: Backend API
  - Acceptance: Can schedule visit, see availability

- [ ] **Create VisitHistoryList component** (FE, 1 day)
  - Features: Timeline view, visit cards with status, feedback display
  - Status: ⏸️
  - Dependencies: Backend API
  - Acceptance: Shows all visits, can add feedback

- [ ] **Create VisitFeedbackForm component** (FE, 1 day)
  - Features: Star rating, comments, likes/dislikes tags
  - Status: ⏸️
  - Dependencies: Backend API
  - Acceptance: Can submit feedback after visit

- [ ] **Create InterviewQuestionnaire component** (FE, 2 days)
  - Features: Multi-section form, checklist items, notes, decision radio buttons
  - Status: ⏸️
  - Dependencies: Backend API
  - Acceptance: Can complete interview, save draft

- [ ] **Create ProformaInvoiceGenerator component** (FE, 2 days)
  - Features: Property selection, fee inputs, auto-calculation, PDF preview
  - Status: ⏸️
  - Dependencies: Backend API
  - Acceptance: Generates accurate invoice, sends email

- [ ] **Create ContractGeneratorWizard component** (FE, 3 days)
  - Features: 5-step wizard, template selection, parties input, terms, preview, signatures
  - Status: ⏸️
  - Dependencies: Backend API
  - Acceptance: Can generate contract, customize, preview PDF

- [ ] **Create TerminationRequestForm component** (FE, 1 day)
  - Features: Date picker, notice period validation, reason selection
  - Status: ⏸️
  - Dependencies: Backend API
  - Acceptance: Notice validation works, shows earliest move-out

- [ ] **Create ExitInspectionChecklist component** (FE, 3 days)
  - Features: Room-by-room checklist, photo upload, damage notes, signatures
  - Status: ⏸️
  - Dependencies: Backend API
  - Acceptance: Can conduct inspection, upload photos, sign

- [ ] **Create FinalAccountSummary component** (FE, 2 days)
  - Features: Charges/credits breakdown, refund calculation, statement preview
  - Status: ⏸️
  - Dependencies: Backend API
  - Acceptance: Displays accurate calculations, generates PDF

#### Views/Pages

- [ ] **Create VisitManagement page** (FE, 1 day)
  - Location: /agency/prospects/:id/visits
  - Status: ⏸️
  - Dependencies: Visit components
  - Acceptance: Agency staff can manage all visits

- [ ] **Create InterviewProcess page** (FE, 1 day)
  - Location: /agency/prospects/:id/interview
  - Status: ⏸️
  - Dependencies: Interview component
  - Acceptance: Legal staff can conduct interview

- [ ] **Create TerminationProcess page** (FE, 1 day)
  - Location: /renter/lease/terminate
  - Status: ⏸️
  - Dependencies: Termination component
  - Acceptance: Renter can request termination

- [ ] **Create ExitProcess page** (FE, 2 days)
  - Location: /agency/leases/:id/exit-process
  - Status: ⏸️
  - Dependencies: Exit inspection, Final account components
  - Acceptance: Full exit workflow works

#### Services/Composables

- [ ] **Create usePropertyVisits composable** (FE, 0.5 day)
  - Methods: scheduleVisit, getVisitHistory, addFeedback
  - Status: ⏸️
  - Dependencies: API endpoints
  - Acceptance: All CRUD operations work

- [ ] **Create useInterview composable** (FE, 0.5 day)
  - Methods: scheduleInterview, completeInterview, downloadFileForm
  - Status: ⏸️
  - Dependencies: API endpoints
  - Acceptance: Interview workflow complete

- [ ] **Create useContract composable** (FE, 0.5 day)
  - Methods: getTemplates, generateContract, customizeContract, previewPDF
  - Status: ⏸️
  - Dependencies: API endpoints
  - Acceptance: Contract generation works

- [ ] **Create useTermination composable** (FE, 0.5 day)
  - Methods: submitRequest, approveRequest, denyRequest
  - Status: ⏸️
  - Dependencies: API endpoints
  - Acceptance: Termination workflow works

- [ ] **Create useExitProcess composable** (FE, 0.5 day)
  - Methods: conductInspection, calculateFinalAccount, processRefund
  - Status: ⏸️
  - Dependencies: API endpoints
  - Acceptance: Exit process complete

### Infrastructure Tasks

- [ ] **Set up cloud storage for photos/videos** (DO, 1 day)
  - Solution: AWS S3 or Azure Blob Storage
  - Configuration: Buckets for move-in/move-out photos, maintenance photos, visit photos
  - Status: ⏸️
  - Acceptance: Upload, download, signed URLs work

- [ ] **Configure PDF generation service** (DO, 0.5 day)
  - Solution: wkhtmltopdf, Puppeteer, or PDFKit
  - Status: ⏸️
  - Acceptance: Can generate PDFs from HTML templates

- [ ] **Implement background job system** (DO, 1 day)
  - Solution: Go routine scheduler or external (e.g., Asynq, Machinery)
  - Use cases: Scheduled reminders, document expiration checks
  - Status: ⏸️
  - Acceptance: Jobs run on schedule, can be monitored

---

## Phase 2: Automation & Integration (Weeks 5-8)

### Backend Tasks

#### Third-Party Integrations

- [ ] **WhatsApp Business API integration** (BE, 3 days)
  - Provider: Twilio / MessageBird / Meta Cloud API
  - Features: Send message, template management, delivery status
  - Status: ⏸️
  - Dependencies: Provider account setup
  - Acceptance: Can send WhatsApp messages, track delivery

- [ ] **SMS Gateway integration** (BE, 2 days)
  - Provider: MTN CI, Orange CI, Moov, or aggregator (e.g., Africa's Talking)
  - Features: Send SMS, delivery confirmation
  - Status: ⏸️
  - Dependencies: Provider account
  - Acceptance: Can send SMS, delivery tracked

- [ ] **Email service integration** (BE, 1 day)
  - Provider: SendGrid / Mailgun / AWS SES
  - Features: Transactional emails, template management
  - Status: ⏸️
  - Dependencies: Provider account
  - Acceptance: Emails sent and tracked

#### Automated Reminders

- [ ] **Create RentReminderService** (BE, 2 days)
  - Methods: ScheduleReminders, SendWhatsAppReminder, SendSMSReminder, SendEmailReminder
  - Logic: 5 days before (WhatsApp), day of (SMS), day after (Email)
  - Status: ⏸️
  - Dependencies: Messaging integrations
  - Acceptance: Reminders sent on schedule

- [ ] **Create reminder templates** (BE, 1 day)
  - Templates: WhatsApp (5 days), SMS (day of), Email (day after), Late payment notice
  - Languages: French, English
  - Status: ⏸️
  - Acceptance: Templates render with merge fields

- [ ] **Implement rent reminder scheduler** (BE, 1 day)
  - Schedule: Daily job checks upcoming rent due dates
  - Status: ⏸️
  - Dependencies: Background job system
  - Acceptance: Reminders queued correctly

- [ ] **Create LatePaymentPenaltyService** (BE, 2 days)
  - Methods: CalculatePenalty, GeneratePenaltyInvoice
  - Logic: Grace period check, penalty rate calculation
  - Status: ⏸️
  - Dependencies: Payment module
  - Acceptance: Penalties calculated accurately

#### Enhanced Maintenance

- [ ] **Update MaintenanceRequest model for media** (BE, 0.5 day)
  - Add fields: photos (array of URLs), videos (array of URLs), priority (auto-assigned)
  - Status: ⏸️
  - Acceptance: Migration runs, media URLs stored

- [ ] **Implement media upload for maintenance** (BE, 1 day)
  - Features: Image compression, upload to cloud storage, thumbnail generation
  - Status: ⏸️
  - Dependencies: Cloud storage
  - Acceptance: Photos/videos upload successfully

- [ ] **Add maintenance status notifications** (BE, 1 day)
  - Channels: WhatsApp, SMS, Email
  - Triggers: Request created, vendor assigned, work scheduled, work completed
  - Status: ⏸️
  - Dependencies: Messaging integrations
  - Acceptance: Renter receives updates at each status change

### Frontend Tasks

- [ ] **Create MaintenanceRequestForm with media** (FE, 2 days)
  - Features: Camera integration, photo/video upload, category selection, priority
  - Status: ⏸️
  - Dependencies: Backend API
  - Acceptance: Can capture and upload media from mobile

- [ ] **Create MaintenanceStatusTracker component** (FE, 1 day)
  - Features: Timeline view, status badges, notification history
  - Status: ⏸️
  - Dependencies: Backend API
  - Acceptance: Real-time status updates displayed

- [ ] **Create RentReminderSettings page** (FE, 2 days)
  - Location: /agency/settings/rent-reminders
  - Features: Template editor, channel selection, schedule configuration
  - Status: ⏸️
  - Dependencies: Backend API
  - Acceptance: Agency can customize reminders

### Infrastructure Tasks

- [ ] **Set up WhatsApp Business account** (DO, 1 day)
  - Provider: Twilio / MessageBird / Meta
  - Configuration: Business profile, phone number, webhooks
  - Status: ⏸️
  - Acceptance: Account verified, can send/receive messages

- [ ] **Set up SMS gateway account** (DO, 0.5 day)
  - Provider: Local or aggregator
  - Configuration: Sender ID registration
  - Status: ⏸️
  - Acceptance: Can send SMS with custom sender ID

- [ ] **Configure email service** (DO, 0.5 day)
  - Provider: SendGrid / Mailgun
  - Configuration: Domain verification, SPF/DKIM records
  - Status: ⏸️
  - Acceptance: Emails delivered to inbox (not spam)

---

## Phase 3: Contract Management (Weeks 9-12)

### Backend Tasks

- [ ] **Integrate electronic signature provider** (BE, 3-4 days)
  - Provider: DocuSign / Adobe Sign / HelloSign
  - Features: Create envelope, add signers, send for signature, webhook for status
  - Status: ⏸️
  - Dependencies: Provider account
  - Acceptance: Can initiate signature workflow, track completion

- [ ] **Create SignatureWorkflowService** (BE, 2 days)
  - Methods: InitiateSignature, AddSigner, TrackStatus, HandleWebhook
  - Logic: Multi-party signature order, notifications
  - Status: ⏸️
  - Dependencies: E-signature integration
  - Acceptance: All parties receive signature requests in order

- [ ] **Create ContractRegistrationService** (BE, 2 days)
  - Methods: SubmitForRegistration, UpdateStatus, TrackProgress
  - Features: Checklist management, document upload, status tracking
  - Status: ⏸️
  - Acceptance: Registration workflow tracked

### Frontend Tasks

- [ ] **Create SignatureWorkflow component** (FE, 2 days)
  - Features: Signature order display, status tracking, reminder sending
  - Status: ⏸️
  - Dependencies: Backend API
  - Acceptance: Shows signature progress, can send reminders

- [ ] **Create ContractRegistration component** (FE, 2 days)
  - Features: Checklist, document upload, status timeline
  - Status: ⏸️
  - Dependencies: Backend API
  - Acceptance: Can track registration from submission to completion

### Infrastructure Tasks

- [ ] **Set up e-signature provider account** (DO, 1 day)
  - Provider: DocuSign / Adobe Sign
  - Configuration: API credentials, webhook endpoints
  - Status: ⏸️
  - Acceptance: Can create and send envelopes via API

---

## Phase 4: Exit Process (Weeks 13-16)

### Backend Tasks

- [ ] **Enhance ExitInspectionService with photo comparison** (BE, 2 days)
  - Features: Load move-in photos, side-by-side comparison, damage delta calculation
  - Status: ⏸️
  - Acceptance: Can compare photos, identify new damages

- [ ] **Implement refund processing** (BE, 2 days)
  - Integration: Bank transfer API or mobile money API (if available)
  - Fallback: Manual refund tracking
  - Status: ⏸️
  - Acceptance: Refunds can be processed and tracked

### Frontend Tasks

- [ ] **Create PhotoComparison component** (FE, 2 days)
  - Features: Side-by-side image viewer, zoom, annotations
  - Status: ⏸️
  - Dependencies: Backend API
  - Acceptance: Can visually compare move-in vs move-out

- [ ] **Create mobile PWA for inspections** (FE, 3 days)
  - Features: Offline mode, camera integration, sync when online
  - Status: ⏸️
  - Dependencies: Service worker, IndexedDB
  - Acceptance: Works offline, syncs when connection restored

---

## Phase 5: Analytics & Optimization (Weeks 17-20)

### Backend Tasks

- [ ] **Implement preference analysis algorithm** (BE, 2 days)
  - Logic: Analyze visit ratings, comments, property features to identify patterns
  - Status: ⏸️
  - Dependencies: Visit feedback data
  - Acceptance: Generates accurate preference summary

- [ ] **Create analytics dashboards** (BE, 2 days)
  - Metrics: Conversion rates, rent collection effectiveness, maintenance trends
  - Status: ⏸️
  - Acceptance: Dashboards display meaningful insights

### Frontend Tasks

- [ ] **Create ProspectSourcingDashboard** (FE, 2 days)
  - Features: Lead source breakdown, conversion funnel, quality scores
  - Status: ⏸️
  - Dependencies: Backend analytics
  - Acceptance: Displays actionable marketing insights

---

## Phase 6: Social Media Integration (Weeks 21-24)

### Backend Tasks

- [ ] **Integrate Facebook Lead Ads API** (BE, 3 days)
  - Features: Webhook for new leads, lead import, deduplication
  - Status: ⏸️
  - Dependencies: Facebook Business Manager
  - Acceptance: Leads automatically imported from Facebook

- [ ] **Integrate Instagram Graph API** (BE, 2 days)
  - Features: DM monitoring, lead capture
  - Status: ⏸️
  - Dependencies: Instagram Business Account
  - Acceptance: DM leads captured

- [ ] **Integrate LinkedIn Marketing API** (BE, 2 days)
  - Features: Lead form integration
  - Status: ⏸️
  - Dependencies: LinkedIn Company Page
  - Acceptance: LinkedIn leads imported

### Frontend Tasks

- [ ] **Create SocialMediaConfig page** (FE, 2 days)
  - Features: Connect accounts, map fields, test connection
  - Status: ⏸️
  - Dependencies: Backend integrations
  - Acceptance: Agency can configure all social platforms

---

## Testing Checklist

### Unit Tests
- [ ] All new domain models have unit tests (BE)
- [ ] All new services have unit tests (BE)
- [ ] All new composables have unit tests (FE)
- [ ] All new components have unit tests (FE)

### Integration Tests
- [ ] API endpoints tested with real database
- [ ] Messaging integrations tested with sandbox accounts
- [ ] E-signature workflow tested end-to-end
- [ ] File upload/download tested

### E2E Tests
- [ ] Prospect visit scheduling workflow (Playwright)
- [ ] Interview process workflow (Playwright)
- [ ] Contract generation and signature (Playwright)
- [ ] Termination and exit process (Playwright)
- [ ] Maintenance request with media (Playwright)
- [ ] Rent reminder delivery (manual verification)

### Performance Tests
- [ ] Photo upload performance (target: <5s for 5MB image)
- [ ] PDF generation performance (target: <3s for 10-page contract)
- [ ] Dashboard load time (target: <2s)

### Security Tests
- [ ] File upload validates file types and sizes
- [ ] API endpoints require authentication
- [ ] E-signature workflow validates user identity
- [ ] Personal data encrypted at rest and in transit

---

## Deployment Checklist

### Phase 1 Deployment
- [ ] Database migrations run successfully
- [ ] Backend API deployed with new endpoints
- [ ] Frontend deployed with new components
- [ ] Cloud storage configured
- [ ] PDF generation service working
- [ ] Smoke tests pass

### Phase 2 Deployment
- [ ] WhatsApp Business API connected
- [ ] SMS gateway connected
- [ ] Email service connected
- [ ] Reminder scheduler running
- [ ] Test reminders sent successfully

### Phase 3 Deployment
- [ ] E-signature provider connected
- [ ] Signature workflow tested end-to-end
- [ ] Contract templates loaded
- [ ] Registration tracking enabled

### Phase 4 Deployment
- [ ] Inspection PWA deployed
- [ ] Photo comparison working
- [ ] Refund processing tested
- [ ] Final account calculations verified

### Phase 5 Deployment
- [ ] Analytics dashboards live
- [ ] Preference analysis running
- [ ] Performance metrics tracked

### Phase 6 Deployment
- [ ] Facebook Lead Ads connected
- [ ] Instagram integration active
- [ ] LinkedIn integration active
- [ ] Lead deduplication working

---

## Post-Deployment Monitoring

### Week 1 After Each Phase
- [ ] Monitor error rates (target: <1%)
- [ ] Monitor API response times (target: <500ms p95)
- [ ] Monitor user adoption (track feature usage)
- [ ] Collect user feedback via surveys

### Week 2-4 After Each Phase
- [ ] Analyze feature effectiveness (conversion rates, time savings)
- [ ] Identify and fix bugs
- [ ] Optimize slow queries
- [ ] Iterate based on feedback

---

## Success Metrics Tracking

### Efficiency Metrics
- [ ] Track prospect-to-lease conversion time (baseline: 45 days, target: 30 days)
- [ ] Track contract generation time (baseline: 2 hours, target: 15 minutes)
- [ ] Track maintenance response time (baseline: 48 hours, target: 24 hours)
- [ ] Track rent collection rate (baseline: 78%, target: 95%)

### User Satisfaction Metrics
- [ ] Renter portal NPS score (target: >70)
- [ ] Maintenance satisfaction (target: >4.5/5)
- [ ] Communication delivery rate (target: >90%)

### Business Impact Metrics
- [ ] Administrative overhead reduction (target: 60%)
- [ ] Dispute rate (baseline: 15%, target: <5%)
- [ ] Occupancy rate (baseline: 85%, target: >95%)

---

**Checklist Version:** 1.0
**Last Updated:** 2025-11-09
**Next Review:** 2025-11-16
