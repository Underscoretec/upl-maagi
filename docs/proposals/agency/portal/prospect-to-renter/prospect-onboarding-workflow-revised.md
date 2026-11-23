# Prospect-to-Renter Onboarding Workflow (Revised)

**Date:** 2026-03-20
**Status:** Shipped — code-verified 2026-08-08 (see docs/BACKLOG.md §B).
**Supersedes:** prospect-management-detailed.md (2025-11-09)
**Focus:** End-to-end prospect journey from property listing through key handover to renter conversion

---

## Revision History

| Date | Change |
|------|--------|
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Revised Design Proposal"). Evidence: prospect_service.go:467 ConvertToRenter + POST /:id/convert-to-renter. Tracked in docs/BACKLOG.md §B. |

## Table of Contents

1. [Summary of Changes](#summary-of-changes)
2. [Complete Workflow Overview](#complete-workflow-overview)
3. [Prospect Types & Entry Points](#prospect-types--entry-points)
4. [Revised State Machine](#revised-state-machine)
5. [Phase 1: Property Discovery & Visit Scheduling](#phase-1-property-discovery--visit-scheduling)
6. [Phase 2: Interest Qualification & Application](#phase-2-interest-qualification--application)
7. [Phase 3: Interview & Vetting Report](#phase-3-interview--vetting-report)
8. [Phase 4: Owner Approval Decision](#phase-4-owner-approval-decision)
9. [Phase 5: Lease & Invoice Creation](#phase-5-lease--invoice-creation)
10. [Phase 6: Payment & Lease Legalization](#phase-6-payment--lease-legalization)
11. [Phase 7: Pre-delivery Inspection & Handover](#phase-7-pre-delivery-inspection--handover)
12. [Phase 8: Renter Conversion & Utility Transfer](#phase-8-renter-conversion--utility-transfer)
13. [Rejection Flow](#rejection-flow)
14. [Document Requirements by Prospect Type](#document-requirements-by-prospect-type)
15. [Notification Strategy](#notification-strategy)
16. [Implementation Roadmap](#implementation-roadmap)
17. [Gap Analysis vs. Previous Proposal](#gap-analysis-vs-previous-proposal)

---

## Summary of Changes

The previous proposal (2025-11-09) focused heavily on visit scheduling, staff management, and analytics. This revision aligns the workflow with the actual business process as practiced by agencies, adding several critical post-approval steps that were missing:

| Area | Previous Proposal | This Revision |
|------|-------------------|---------------|
| **Workflow end point** | Stopped at "approved" | Carries through to key handover and utility transfer |
| **Prospect types** | Single type | 4 types: Client, Agent, Registered Agency, Unregistered Agency |
| **Owner involvement** | Not addressed | Owner reviews vetting report and makes approval decision |
| **Lease creation** | Mentioned briefly | Full step: lease + invoice created upon approval |
| **Payment processing** | Not covered | Statement sent after payment received |
| **Lease legalization** | Not covered | Official stamp or submission to tax authorities |
| **Pre-delivery inspection** | Not covered | Property inspection report before handover |
| **Key handover** | Not covered | Formal delivery acceptance with issue resolution loop |
| **Utility transfer** | Not covered | Water & electricity bills transitioned to renter |
| **Rejection flow** | Simple rejection | Capture reasons/comments with voice-to-text consideration |
| **Self-service entry** | Not covered | QR code, phone call, or link for prospect self-service scheduling |
| **Interview step** | Listed in timeline | Explicitly modeled as "Generate Report and share with Owner" |

Items **retained** from the previous proposal:
- Access control model (prospects have no portal access until renter conversion)
- Magic link / tokenized URL approach for prospect-facing interactions
- Multi-staff scheduling and availability management
- Visit feedback collection and preference analysis
- WhatsApp-first notification strategy
- Staff performance dashboards
- Calendar integration

---

## Complete Workflow Overview

```
                                    Prospect Types:
                                    - Client (direct)
                                    - Agent (representing client)
                                    - Registered Agency
  Property ──1:M──> Prospect        - Unregistered Agency
  For Rent            │
                      │              Entry points:
                      │              - Phone call
                      │              - QR code scan
                      │              - Self-service link with time slots
                      ▼
              ┌───────────────┐
              │ Schedule       │  Scheduled by Agency
              │ Property Visit │  (or self-service booking)
              └───────┬───────┘
                      │
                      ▼
              ┌───────────────┐
              │ Client        │
              │ Interested?   │
              └───┬───────┬───┘
                No│       │Yes
                  │       ▼
                  │  ┌──────────────────┐
                  │  │ Submit Application│  - Supporting documents
                  │  │ for Interview     │  - Additional information
                  │  └────────┬─────────┘  (Scheduled by Agency)
                  │           │
                  │           ▼
                  │  ┌──────────────────┐
                  │  │ Generate Report   │
                  │  │ & Share with Owner│
                  │  └────────┬─────────┘
                  │           │
                  │           ▼
                  │  ┌──────────────────┐
                  │  │   Approved?       │
                  │  └───┬──────────┬───┘
                  │    No│          │Yes
                  │      │          ▼
                  │      │  ┌──────────────────┐
                  │      │  │ Email/SMS         │
                  │      │  │ Notification      │
                  │      │  └────────┬─────────┘
                  │      │           │
                  │      │           ▼
                  │      │  ┌──────────────────┐
                  │      │  │ Lease & Invoice   │  Required documents vary by type:
                  │      │  │ Created           │  - Employee: ID, employment status,
                  │      │  └────────┬─────────┘    3 pay stubs, 3 landlord statements
                  │      │           │             - Entrepreneur: Commercial Register,
                  │      │           ▼               Tax Reporting
                  │      │  ┌──────────────────┐
                  │      │  │ Statement Sent    │
                  │      │  │ After Payment     │  Lease legalized (official stamp)
                  │      │  └────────┬─────────┘  or sent to tax authorities
                  │      │           │
                  │      │           ▼
                  │      │  ┌──────────────────┐
                  │      │  │ Pre-delivery      │
                  │      │  │ Visit & Report    │
                  │      │  └────────┬─────────┘
                  │      │           │
                  │      │           ▼
                  │      │  ┌──────────────────┐
                  │      │  │ Schedule Delivery │
                  │      │  │ with Client       │
                  │      │  └────────┬─────────┘
                  │      │           │
                  │      │           ▼
                  │      │  ┌──────────────────┐
                  │      │  │ Delivery          │──No──> Fix Remaining
                  │      │  │ Accepted?         │        Issues
                  │      │  └────────┬─────────┘         │
                  │      │           │                    │
                  │      │          Yes <─────────────────┘
                  │      │           │
                  │      │           ▼
                  │      │  ┌──────────────────┐
                  │      │  │ Keys Transmitted  │
                  │      │  └────────┬─────────┘
                  │      │           │
                  │      │      ┌────┴────┐
                  │      │      ▼         ▼
                  │      │  ┌────────┐ ┌────────────────┐
                  │      │  │Convert │ │Water/Electricity│
                  │      │  │to      │ │Bills Transitioned│
                  │      │  │Renter  │ │to Renter        │
                  │      │  │+ Welcome│└────────────────┘
                  │      │  │Email/SMS│
                  │      │  └────────┘
                  ▼      ▼
           ┌──────────────────┐
           │ Capture Reasons / │  Consider voice-to-text
           │ Comments          │  translation
           └────────┬─────────┘
                    │
                    ▼
           ┌──────────────────┐
           │ Prospect Closed   │
           └──────────────────┘
```

---

## Prospect Types & Entry Points

### 1. Prospect Types

A single property can have multiple prospects (1:M relationship). Each prospect has a type that determines the documentation requirements and communication channel:

| Type | Description | Primary Contact | Document Requirements |
|------|-------------|-----------------|----------------------|
| **Client** | Individual seeking rental directly | The prospect themselves | Full personal documents |
| **Agent** | Individual real estate agent representing a client | The agent (intermediary) | Agent credentials + client documents |
| **Registered Agency** | Licensed real estate agency referring a prospect | Agency representative | Agency license + client documents |
| **Unregistered Agency** | Informal referral source / unlicensed agent | The referring party | Referrer ID + client documents |

### 2. Entry Points

Prospects can enter the system through multiple channels:

| Channel | Flow | Self-Service? |
|---------|------|---------------|
| **Phone call** | Agency staff creates prospect manually after call | No |
| **QR code** | Prospect scans code on property signage or marketing material, lands on self-service booking page | Yes |
| **Self-service link** | Agency shares a link (WhatsApp, email, SMS) to prospect; prospect selects available time slots | Yes |
| **Walk-in** | Staff creates prospect at the office | No |
| **Social media** | Lead captured from Facebook, Instagram, etc. | No |
| **Website form** | Prospect fills inquiry form on agency website | Partial |
| **Referral** | Agent or agency refers a prospect | No |

**Self-Service Booking:**
- Agency provides available time slots per property
- Prospect selects a slot and confirms contact details
- Confirmation sent via WhatsApp/SMS/Email
- Agency staff is notified of the new booking

---

## Revised State Machine

### Previous state machine (existing in code)

```
prospect -> applicant -> in_vetting -> approved -> renter
    |                                      |
    v                                      v
 rejected                              rejected
```

### Revised state machine (this proposal)

```
prospect -> visiting -> applicant -> in_vetting -> approved -> lease_created
    |          |           |            |              |            |
    v          v           v            v              v            v
 closed     closed      closed       rejected       rejected   payment_received
                                                                   |
                                                                   v
                                                              pre_delivery
                                                                   |
                                                                   v
                                                              delivering
                                                                   |
                                                                   v
                                                              keys_handed_over
                                                                   |
                                                                   v
                                                               renter
```

### State Definitions

| State | Description | Actions Available |
|-------|-------------|-------------------|
| `prospect` | Initial contact captured. No visit scheduled yet. | Schedule Visit, Edit, Close |
| `visiting` | Property visit scheduled or completed. Awaiting interest decision. | Record Interest/No Interest, Reschedule, Close |
| `applicant` | Client is interested. Application for interview submitted with supporting documents. | Review Application, Schedule Interview, Close |
| `in_vetting` | Interview conducted. Vetting report generated and shared with property owner. | View Report, Send to Owner, Close |
| `approved` | Owner approved the prospect. Notification sent. | Create Lease & Invoice, Close |
| `lease_created` | Lease and proforma invoice generated. Awaiting payment. | Record Payment, Close |
| `payment_received` | Payment confirmed. Statement sent. Lease sent for legalization. | Schedule Pre-delivery, Close |
| `pre_delivery` | Pre-delivery inspection scheduled or completed. Report generated. | Schedule Delivery, Record Issues, Close |
| `delivering` | Delivery meeting scheduled with client. | Accept Delivery, Report Issues, Close |
| `keys_handed_over` | Keys transmitted. Property delivered. | Convert to Renter |
| `renter` | Prospect fully converted. Renter account created. Welcome notification sent. Utility bills transitioned. | (Terminal state) |
| `closed` | Prospect closed at any stage. Reasons/comments captured. | Reopen (back to previous state) |
| `rejected` | Prospect rejected during vetting or by owner. Reasons captured. | (Terminal state, or Reopen) |

### Transition Events

| Event | From | To | Trigger |
|-------|------|----|---------|
| `VisitScheduled` | prospect | visiting | Agency schedules visit |
| `InterestConfirmed` | visiting | applicant | Client confirms interest after visit |
| `NotInterested` | visiting | closed | Client declines after visit |
| `ApplicationSubmitted` | applicant | applicant | Documents uploaded (stays in applicant) |
| `InterviewConducted` | applicant | in_vetting | Interview completed, report generated |
| `ReportSharedWithOwner` | in_vetting | in_vetting | Report sent to owner (stays in vetting) |
| `OwnerApproved` | in_vetting | approved | Owner approves prospect |
| `OwnerRejected` | in_vetting | rejected | Owner rejects prospect |
| `LeaseCreated` | approved | lease_created | Lease and invoice generated |
| `PaymentReceived` | lease_created | payment_received | Payment confirmed, statement sent |
| `PreDeliveryCompleted` | payment_received | pre_delivery | Inspection report filed |
| `DeliveryScheduled` | pre_delivery | delivering | Delivery meeting set with client |
| `DeliveryAccepted` | delivering | keys_handed_over | Client accepts property condition |
| `DeliveryIssuesFound` | delivering | delivering | Issues found, fix and retry loop |
| `KeysTransmitted` | keys_handed_over | renter | Keys given, convert to renter |
| `Closed` | any (except renter) | closed | Prospect closed with reason |

---

## Phase 1: Property Discovery & Visit Scheduling

### 1.1 Property-Prospect Association

Each available rental property can have multiple prospects. The system tracks which properties a prospect is interested in and schedules visits accordingly.

**Data model:**
- A prospect is linked to one or more properties via `prospect_properties` (interest list)
- A visit is scheduled for one prospect + one property + one time slot + one staff member

### 1.2 Visit Scheduling

**Agency-initiated flow:**
1. Staff receives inquiry (phone, walk-in, social media)
2. Creates prospect record with type and contact info
3. Selects property/properties to show
4. Picks available time slot (checks staff availability)
5. Confirms with prospect via WhatsApp/SMS/Email

**Self-service flow:**
1. Prospect scans QR code or clicks self-service link
2. Sees available time slots for the property
3. Fills basic contact info (name, phone, email)
4. Selects time slot
5. Receives confirmation with calendar invite
6. Agency staff notified of new booking

### 1.3 Visit Day

- Agent conducts property showing
- Records notes, photos, prospect reactions
- Captures interest level at end of visit

**After the visit, the agency asks: "Is the client interested?"**
- **Yes** -> Move to Phase 2 (Application)
- **No** -> Capture reason/comments -> Close prospect

---

## Phase 2: Interest Qualification & Application

### 2.1 Application Submission

When a prospect expresses interest, the agency schedules an interview and requests supporting documents. This is the "Submit Application for Interview" step.

**Required information:**
- Supporting documents (varies by prospect employment type, see [Document Requirements](#document-requirements-by-prospect-type))
- Additional personal information
- Guarantor details (if required by agency policy)

**The interview is scheduled by the agency**, not self-service. The agency coordinates a time for the prospect to meet with the legal/vetting department.

### 2.2 Interview

During the interview:
- Agency reviews submitted documents
- Conducts in-person or video verification
- Asks qualifying questions
- Fills out the vetting checklist

**Output:** A vetting report is generated.

---

## Phase 3: Interview & Vetting Report

### 3.1 Report Generation

After the interview, the system generates a structured vetting report containing:

- **Identity verification result** (ID/passport confirmed)
- **Employment verification** (employer contacted, pay stubs reviewed)
- **Financial assessment** (bank statements, income-to-rent ratio)
- **Rental history** (previous landlord references)
- **Credit assessment** (if available in the market)
- **Overall recommendation** (approve / reject / conditional)
- **Risk score** (numerical)

### 3.2 Share Report with Owner

The vetting report is shared with the property owner for their approval decision. This can be done via:
- Email with PDF attachment
- Owner portal (if the owner has portal access)
- WhatsApp message with summary and link to full report

The owner reviews the report and responds with an approval or rejection decision.

---

## Phase 4: Owner Approval Decision

### 4.1 Approved

If the owner approves:

1. **Email/SMS Notification** sent to the prospect confirming approval
2. System transitions prospect to `approved` status
3. Agency proceeds to create lease and invoice

### 4.2 Rejected

If the owner rejects:

1. **Capture rejection reasons/comments** (structured fields + free text)
2. Consider **voice-to-text translation** for phone-based rejections (owner calls to reject)
3. Notification sent to prospect (diplomatic language, no detailed reasons)
4. Prospect status set to `rejected` or `closed`

---

## Phase 5: Lease & Invoice Creation

Upon approval, the agency creates:

### 5.1 Lease Agreement

- Pre-populated from prospect data and property details
- Includes all terms: rent amount, deposit, duration, special conditions
- Generated from lease template configured per agency

### 5.2 Proforma Invoice

- Security deposit
- First month's rent (or advance rent per policy)
- Agency fees
- Any other charges (parking, maintenance fund, etc.)

### 5.3 Document Requirements at This Stage

The specific documents required depend on the prospect's employment type:

**Employee:**
1. Identification (CNI or Passport)
2. Employment status letter
3. Last 3 pay stubs
4. Last 3 statements from previous landlord (if applicable)

**Entrepreneur / Company:**
1. Identification (CNI or Passport)
2. Commercial Register (Registre de Commerce / RCCM)
3. Tax Reporting documents (Attestation Fiscale)

---

## Phase 6: Payment & Lease Legalization

### 6.1 Payment Collection

- Invoice sent to prospect (mobile money, bank transfer, or in-person)
- Payment confirmation recorded in the system
- **Statement sent to prospect after payment is received**

### 6.2 Lease Legalization

After payment, the lease agreement must be legalized:
- **Option A:** Lease legalized with official stamp (timbre fiscal)
- **Option B:** Lease sent to tax authorities for registration

This is a legal requirement in many jurisdictions (e.g., Cote d'Ivoire). The system should track legalization status.

---

## Phase 7: Pre-delivery Inspection & Handover

### 7.1 Pre-delivery Visit and Report

Before handing over the property:
1. Agency conducts a **pre-delivery inspection**
2. Documents property condition (photos, checklist)
3. Notes any existing issues or defects
4. Generates an **inspection report** (etat des lieux d'entree)
5. Both parties sign the report

### 7.2 Schedule Delivery with Client

- Agency coordinates a delivery date/time with the prospect
- All parties present: agency staff, prospect (future renter), optionally the owner

### 7.3 Delivery Acceptance

At the delivery meeting:
- Walk through the property together
- Prospect verifies condition matches the report
- **Delivery Accepted?**
  - **Yes** -> Proceed to key handover
  - **No** -> Agency notes issues, schedules fixes, reschedules delivery (loop back)

### 7.4 Key Handover

- Keys formally transmitted to the prospect
- Key handover document signed
- Photo evidence captured (optional)

---

## Phase 8: Renter Conversion & Utility Transfer

### 8.1 Convert to Renter

Upon key handover:
1. System creates a **Renter profile** from prospect data
2. **User account** created for the renter portal
3. **Welcome Email/SMS** sent with login credentials
4. Lease linked to the new renter profile
5. Prospect status set to `renter` (terminal state)

### 8.2 Utility Bill Transfer

In parallel with renter conversion:
1. **Water bill** account transferred to renter's name
2. **Electricity bill** account transferred to renter's name
3. Agency initiates the transfer process with utility providers
4. Transfer confirmation tracked in the system

---

## Rejection Flow

Rejection can happen at multiple points in the workflow. At any stage, the flow is:

1. **Capture reasons/comments** — structured dropdown + free text
2. **Consider voice-to-text translation** — for phone-based rejections where the agent records verbal feedback
3. **Prospect status** set to `closed` (can be reopened) or `rejected` (terminal)
4. **Notification** sent to prospect (if appropriate for the stage)

### Rejection Reasons (Structured)

| Category | Example Reasons |
|----------|-----------------|
| **Not Interested** | Budget mismatch, Location not suitable, Property doesn't meet needs |
| **Financial** | Insufficient income, Poor credit history, Cannot provide guarantor |
| **Documents** | Missing documents, Documents not verifiable, Expired identification |
| **Owner Decision** | Owner prefers another candidate, Owner changed rental terms |
| **Behavioral** | Did not show for interview, Unresponsive to follow-ups |
| **Other** | Free text with optional voice-to-text |

---

## Document Requirements by Prospect Type

### Employee

| Document | Required | Stage |
|----------|----------|-------|
| National ID (CNI) or Passport | Yes | Application |
| Employment status letter (current employer) | Yes | Application |
| Last 3 pay stubs | Yes | Application |
| Last 3 statements from previous landlord | If applicable | Application |
| Bank statements (last 3 months) | Recommended | Vetting |
| Guarantor ID + proof of income | Per agency policy | Application |

### Entrepreneur / Company

| Document | Required | Stage |
|----------|----------|-------|
| National ID (CNI) or Passport | Yes | Application |
| Commercial Register (RCCM) | Yes | Application |
| Tax Reporting (Attestation Fiscale) | Yes | Application |
| Company bank statements (last 3 months) | Recommended | Vetting |
| Guarantor ID + proof of income | Per agency policy | Application |

---

## Notification Strategy

Notifications are sent at each major transition. The primary channel is **WhatsApp** (highest engagement in target market), with email and SMS as fallbacks.

| Event | Recipient | Channel | Content |
|-------|-----------|---------|---------|
| Visit Scheduled | Prospect | WhatsApp + Email + Calendar invite | Date, time, property, agent contact, map link |
| Visit Reminder (24h) | Prospect | SMS | Short reminder with time and location |
| Application Received | Prospect | WhatsApp | Confirmation with timeline |
| Interview Scheduled | Prospect | WhatsApp + Email | Date, time, documents to bring |
| Report Shared | Owner | Email + Owner Portal | Vetting report PDF, approval buttons |
| Approved | Prospect | Email + SMS | Congratulations, next steps |
| Rejected | Prospect | Email | Diplomatic notification |
| Invoice Sent | Prospect | Email + WhatsApp | Payment details, mobile money instructions |
| Payment Confirmed | Prospect | WhatsApp | Receipt, lease processing status |
| Pre-delivery Scheduled | Prospect | WhatsApp + Email | Date, time, what to expect |
| Delivery Scheduled | Prospect | WhatsApp + Email + Calendar invite | Date, time, checklist |
| Keys Handed Over | Prospect (now Renter) | Email + SMS | Welcome, portal credentials, utility transfer info |

---

## Implementation Roadmap

### Phase A: Core Workflow States (Week 1-2)
- [ ] Update prospect state machine with new states (`visiting`, `lease_created`, `payment_received`, `pre_delivery`, `delivering`, `keys_handed_over`)
- [ ] Add prospect type field (client, agent, registered_agency, unregistered_agency)
- [ ] Implement state transition validations and events
- [ ] Update prospect list/detail views with actions matching each state
- [ ] Add close/rejection flow with structured reason capture

### Phase B: Visit & Interest Phase (Week 3-4)
- [ ] Self-service booking page (QR code / link flow)
- [ ] Visit scheduling with staff availability
- [ ] Visit completion and interest capture
- [ ] Interest decision branching (interested -> applicant, not interested -> closed)

### Phase C: Application & Vetting (Week 5-6)
- [ ] Document upload by prospect type (employee vs entrepreneur)
- [ ] Interview scheduling
- [ ] Vetting report generation (PDF)
- [ ] Share report with owner (email + owner portal)
- [ ] Owner approval/rejection capture

### Phase D: Lease & Payment (Week 7-8)
- [ ] Auto-generate lease from template + prospect/property data
- [ ] Proforma invoice generation
- [ ] Payment recording and receipt generation
- [ ] Lease legalization tracking
- [ ] Statement generation after payment

### Phase E: Delivery & Handover (Week 9-10)
- [ ] Pre-delivery inspection form and report (etat des lieux)
- [ ] Delivery scheduling
- [ ] Delivery acceptance with issue loop
- [ ] Key handover documentation
- [ ] Renter conversion (auto-create renter profile + user account)
- [ ] Utility transfer tracking

### Phase F: Notifications & Self-Service (Week 11-12)
- [ ] WhatsApp integration for all notification events
- [ ] Email templates for each stage
- [ ] SMS fallback
- [ ] Self-service booking page with QR code generation
- [ ] Voice-to-text consideration for rejection comments

---

## Gap Analysis vs. Previous Proposal

### Features in previous proposal to retain as-is
- Access control model (Section "Access Control & Permissions")
- Magic link approach for prospect-facing features
- Multi-staff scheduling & auto-assignment algorithm
- Visit feedback forms and preference analysis
- Calendar integration (Google, Outlook, iCal)
- Staff performance dashboards
- Prospect analytics & conversion funnels
- Mobile agent view during visits

### Features in previous proposal that need revision
- **State machine**: Previous had `lead -> contacted -> viewing -> interested -> applicant -> ...`. Revised to simpler `prospect -> visiting -> applicant -> ...` to match actual agency practice.
- **Post-approval flow**: Previously stopped at "approved". Now continues through lease creation, payment, inspection, delivery, key handover, and renter conversion.

### Features new in this proposal
- Prospect types (Client, Agent, Registered Agency, Unregistered Agency)
- Self-service booking via QR code / link
- Owner approval step with vetting report sharing
- Lease creation and invoice generation step
- Payment tracking and statement generation
- Lease legalization tracking
- Pre-delivery inspection (etat des lieux)
- Delivery acceptance with issue resolution loop
- Key handover documentation
- Utility bill transfer tracking
- Structured rejection reasons with voice-to-text consideration
- Document requirements differentiated by employment type (Employee vs Entrepreneur)

---

**Document Version:** 2.0
**Last Updated:** 2026-03-20
**Status:** Shipped — code-verified 2026-08-08 (see docs/BACKLOG.md §B).
**Previous Version:** prospect-management-detailed.md v1.0 (2025-11-09)
