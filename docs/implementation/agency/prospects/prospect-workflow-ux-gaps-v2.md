# Prospect Workflow UX Gaps — V2

**Date:** 2026-04-26  
**Status:** In Progress

## Revision History

| Rev | Date | Changes |
|-----|------|---------|
| 1.0 | 2026-04-26 | Initial document: duplicate proforma fix, UI validation fixes, lease creation gap analysis |
| 1.1 | 2026-04-26 | Added workflow architecture overview, prospect lifecycle after conversion, property availability checks |
| 1.2 | 2026-04-26 | Added full gap analysis vs revised proposal, agency-configurable checklist design |
| 1.3 | 2026-04-26 | Implementation: migration for lease_id, domain field, auto-create draft lease in TransitionProspect, unit reservation via LeaseService |
| 1.7 | 2026-04-26 | Calendar MVP (FullCalendar + CreateEventModal + visit scheduling), prospect detail 2-column redesign, property card matching maintenance pattern |
| 1.8 | 2026-04-26 | Fixes: section title, unit status translation, property separators, application unit details, lease tied to one property, receipt visibility |
| 1.4 | 2026-04-26 | Implementation: ConvertToRenter creates renter profile, links to lease via LinkRenterAndActivate, auto-activates lease + unit status |
| 1.5 | 2026-04-26 | Implementation: Record Payment step uses RecordPaymentModal with prospect's lease, auto-transitions to payment_received, receipt auto-generated |
| 1.6 | 2026-04-26 | Fixes: native validation i18n, approval notes textarea, payment pre-populated from budget, generated documents table in prospect detail |

---

## Workflow Architecture: Prospect-to-Renter Pipeline

### Overview

The prospect-to-renter workflow is a **status pipeline** tracking a prospect's journey from
initial contact to active renter. It connects to the **lease lifecycle** workflow at the
`lease_created` stage and to the **renter entity** at the `renter` (conversion) stage.

```
prospect → visiting → applicant → in_vetting → approved → lease_created → payment_received
         → pre_delivery → delivering → keys_handed_over → renter
```

### Current State vs Proposed State

| Stage | Current Behavior | Proposed Behavior |
|-------|-----------------|-------------------|
| `prospect` | Creates prospect record | No change |
| `visiting` | Status change only | Select up to 3 properties (sets `InterestedProperties`) |
| `applicant` | Application form submitted | Pick ONE property+unit from interested list |
| `in_vetting` | Vetting workflow started | No change |
| `approved` | Status change, proforma generated (sync) | No change |
| `lease_created` | **Status change only — no lease created** | **Auto-create draft lease** from prospect data |
| `payment_received` | **Status change only — no payment recorded** | Record payment against the draft lease |
| `renter` | **Manual form: property ID, lease ID, move-in** | **Auto: activate lease, create renter profile** |

### Key Gap: lease_created doesn't create a lease

The `lease_created` stage was designed as a status flag but never connected to the lease
lifecycle. This causes:
- No lease entity to generate the first invoice against
- No lease entity for the payment step to record payment against
- Convert-to-renter asks for property ID and lease ID manually (should be automatic)

### Two Workflows, One Connection Point

```
PROSPECT PIPELINE                    LEASE LIFECYCLE
─────────────────                    ───────────────
prospect                             
  → visiting                         
  → applicant                        
  → in_vetting                       
  → approved (proforma)              
  → lease_created ──────────────────→ draft (auto-created)
  → payment_received                   │
  → ... delivery steps ...             │
  → renter (conversion) ────────────→ active (auto-activated)
                                       → expired
                                       → terminated
                                       → renewed
```

### What Happens to the Prospect After Conversion?

The prospect record is **NOT deleted**. It stays in `rental.prospects` with:
- Status: `renter` (terminal state)
- `RenterProfileID`: links to the new renter profile in `rental.renters`
- `ConvertedToRenterAt`: timestamp
- `LeaseID`: links to the activated lease (proposed)
- All historical data preserved (status history, application data, vetting results)

The prospect serves as the **audit trail** of the journey. A **separate renter profile**
is created as the active entity for ongoing lease management (payments, renewals, etc.).

```
rental.prospects (archived)          rental.renters (active)
┌─────────────────────────┐          ┌────────────────────────┐
│ id: prospect-uuid       │          │ id: renter-uuid        │
│ status: renter          │──────────│ prospect_id: (backref) │
│ renter_profile_id: ─────│──────────│ lease_id: lease-uuid   │
│ lease_id: lease-uuid    │          │ email, name, phone     │
│ status_history: [...]   │          │ status: active         │
│ application_data: {...} │          └────────────────────────┘
│ vetting_results: {...}  │
└─────────────────────────┘
```

---

## Critical Issues

### 1. Duplicate proforma on approval — FIXED
- **Root cause:** Both synchronous adapter (in `TransitionProspect`) and async NATS handler
  generated documents for the same stage.
- **Fix:** Removed async handlers from registration. Synchronous path is the primary generator
  for `approved` and `lease_created` stages. NATS events still published for WebSocket
  notification to the frontend.

### 2. Lease creation step doesn't create an actual lease

**Proposed implementation:**

When `TransitionProspect` processes the `create_lease` action:

1. **Validate prerequisites:**
   - Prospect must have at least one `InterestedProperties` entry (from visit step)
   - Prospect must be in `approved` status

2. **Create draft lease** in `rental.leases`:
   - `PropertyID` + `UnitID` from `prospect.InterestedProperties[0]`
   - `RenterID` left empty (renter profile doesn't exist yet — linked at conversion)
   - `MonthlyRent` from prospect's `BudgetRange.Max` or the property/unit's `MarketRent`
   - `StartDate` from prospect's `DesiredMoveDate` (or default: 1st of next month)
   - `EndDate` = `StartDate` + 1 year (standard lease duration)
   - `Status` = `draft`
   - `CreatedBy` = current user

3. **Store lease reference on prospect:**
   - New field: `LeaseID *domain.ID` on the `Prospect` entity
   - Migration to add `lease_id UUID` column to `rental.prospects`

4. **Generate first invoice** using the lease entity ref instead of prospect entity ref:
   - Entity ref changes from `prospect:{id}` to `lease:{leaseID}`
   - This allows the `RentalInvoiceAssembler` to assemble full lease data

5. **Downstream stages use the lease:**
   - `payment_received`: record payment against `prospect.LeaseID`
   - `renter` (conversion): activate the lease, create renter profile linked to it

**Files to modify:**
- `internal/modules/rental/domain/prospect.go` — add `LeaseID` field
- `internal/modules/rental/application/services/prospect_service.go` — create draft lease in `TransitionProspect`
- `internal/modules/rental/domain/lease.go` — ensure `NewLease` supports draft creation from prospect data
- `internal/infrastructure/database/migrations/` — add `lease_id` column to `rental.prospects`
- Frontend: `ConvertToRenterModal.vue` — auto-populate from draft lease

**Dependencies:**
- `LeaseRepository.Create()` — already exists
- `PropertyRepository.GetByID()` — already exists for fetching property details
- `StageDocumentGenerator` — already wired for synchronous generation

### 3. Convert to renter form — needs redesign

**Current:** Manual form with Property ID (text input), Move-in Date, Lease ID (optional), Notes.

**Proposed:** After implementing #2:
- The draft lease already exists with property, unit, rent, dates
- The form shows **read-only lease summary** (property name, unit, rent, start date)
- Single "Convert to Renter" confirmation button
- On confirmation:
  1. Create renter profile from prospect data (name, email, phone, employment info)
  2. Link renter profile to the lease (`lease.RenterID = renterProfile.ID`)
  3. Activate the lease (`lease.Status = active`)
  4. Set `prospect.RenterProfileID` and `prospect.Status = renter`
- Form fully translated to French

---

## Important (UX/Validation) — ALL FIXED

### 4. Status pill colors in list view — FIXED
- Each of the 14 statuses now has a distinct color (blue, indigo, amber, purple, green, teal, etc.)

### 5. Budget validation (frontend + backend) — FIXED
- `isFormValid` computed guards on min < max
- Inline error message + disabled create button

### 6. Application form validation — FIXED
- Age 18-100 validation on date of birth
- Non-mandatory fields confirmed optional
- Submit button disabled until valid

### 7. Form translations — FIXED
- "HR Department" placeholder translated
- "Revenue verified" checkbox replaced with toggle switch
- Credit consent uses `t('prospects.consentCreditCheck')` with French text

### 8. Modal timing for PDF viewer
- After approval, the success modal shows the spinner for ~2-3 seconds before PDF appears
- This is the expected latency of synchronous PDF generation (template rendering + chromedp)
- Could be improved by showing a progress indicator instead of a generic spinner

---

---

## Property/Unit Availability Check

Before creating a draft lease, the system must verify:
1. The property exists and is managed by the tenant
2. The unit (if multi-unit property) has status `available` — not `rented`, `maintenance`, or `reserved`
3. If the unit is already reserved by another prospect in the pipeline, warn but allow (soft conflict)

**Where to enforce:**
- At `visiting` stage: only show available properties/units in the PropertySelectorModal (already done via `filterStatus: ['available', 'partially_rented']`)
- At `lease_created` stage: re-verify availability before creating the draft lease. If the unit was rented between approval and lease creation, return an error.
- When draft lease is created: set the unit status to `reserved` to prevent double-booking
- When lease is activated (renter conversion): set the unit status to `rented`

---

## Agency-Configurable Stage Checklists

### Problem

Different agencies have different requirements at each stage. For example:
- Agency A requires ID + 3 pay stubs at application, Agency B requires only ID + employment letter
- Agency A checks property availability at lease creation, Agency B allows reservations with deposits
- Some agencies require owner approval, others don't
- Document requirements differ by prospect type (employee vs entrepreneur)

Hardcoding these checks makes the system rigid and forces all agencies into the same process.

### Proposed Approach: Configurable Checklist per Stage

Each workflow stage can have a **checklist** — a list of items that must be completed before
the prospect can advance to the next stage. Agencies configure their own checklists.

**Data model:**

Extend `StageConfig` (already has `DocumentOutputs`) with a `Checklist`:

```go
type StageChecklist struct {
    Items []ChecklistItem `json:"items,omitempty"`
}

type ChecklistItem struct {
    ID          string `json:"id"`            // unique within the stage
    Label       string `json:"label"`         // display label (i18n key or plain text)
    Type        string `json:"type"`          // "manual", "auto_property_available", "auto_document_uploaded", "auto_payment_received"
    Required    bool   `json:"required"`      // must be checked before advancing
    Description string `json:"description,omitempty"`
}
```

**Checklist item types:**

| Type | Behavior | Example |
|------|----------|---------|
| `manual` | Agent manually checks the box | "ID document verified", "Owner approval received" |
| `auto_property_available` | System auto-checks if the selected property/unit is available | Blocks lease creation if unit is rented |
| `auto_document_uploaded` | System auto-checks if a specific document type is uploaded | "3 pay stubs uploaded" |
| `auto_payment_received` | System auto-checks if payment was recorded | Blocks delivery if unpaid |
| `auto_document_generated` | System auto-checks if a document was generated | "Proforma invoice generated" |

**Default checklists (seeded per stage):**

| Stage | Default Checklist Items |
|-------|------------------------|
| `visiting` | (none — just schedule the visit) |
| `applicant` | `manual: ID document provided`, `manual: Supporting documents collected` |
| `in_vetting` | `manual: Interview conducted`, `manual: Report generated` |
| `approved` | `manual: Owner approval received` (optional, agency decides) |
| `lease_created` | `auto_property_available: Unit is available`, `manual: Lease terms agreed` |
| `payment_received` | `auto_payment_received: Initial payment confirmed` |
| `pre_delivery` | `manual: Inspection report completed` |
| `delivering` | `manual: Property condition accepted by prospect` |
| `keys_handed_over` | `manual: Keys transmitted`, `manual: Handover document signed` |

**Agency customization:**

Agencies override checklists the same way they override document outputs — via
`TenantWorkflowOverrides`. The UI shows the checklist in the workflow settings page
alongside the document outputs.

**Frontend behavior:**

When advancing a prospect to the next stage, the system checks:
1. All `required` checklist items with `auto_*` types are satisfied (system-verified)
2. All `required` checklist items with `manual` type are checked by the agent
3. If any required item is unchecked, the transition is blocked with a clear message

The prospect detail view shows the current stage's checklist with check/uncheck status.

### Implementation Notes

- This is a **future enhancement** — not required for the draft lease creation work
- The property availability check for lease creation can be hardcoded initially, then
  migrated to the checklist system later
- The checklist configuration reuses the existing `TenantWorkflowOverrides` JSONB storage
- No new tables needed — extends `StageConfig` like `DocumentOutputs` did

---

## Gap Analysis vs Revised Proposal

Reference: `docs/proposals/agency/portal/prospect-to-renter/prospect-onboarding-workflow-revised.md`

### Implemented

| Feature | Proposal Section | Status |
|---------|-----------------|--------|
| Prospect creation with type and source | Phase 1 | Done |
| Property visit scheduling (status change) | Phase 1 | Done (property selection added) |
| Application submission with documents | Phase 2 | Done (form with personal info, employment, references) |
| Vetting/interview workflow | Phase 3 | Done (StartVetting, vetting workflow entity) |
| Approval with proforma generation | Phase 4+5 | Done (synchronous document generation) |
| Lease creation stage | Phase 5 | Partial — status change only, no actual lease |
| First invoice generation | Phase 5 | Done (synchronous, premiere_facture template) |
| Payment recording stage | Phase 6 | Partial — status change, no receipt or statement |
| Pre-delivery, delivering, keys_handed_over stages | Phase 7 | Status changes only |
| Renter conversion | Phase 8 | Partial — manual form, not auto-populated |
| Rejection flow | Rejection Flow | Done (reject from any stage, capture reason) |
| Closed/reopen flow | State Machine | Done |
| Workflow-driven stage transitions | State Machine | Done (config-driven via workflow definitions) |
| Document outputs per stage | Phase 5 | Done (template-workflow integration) |
| Status pill colors | — | Done (14 distinct colors) |
| Budget/age validation | — | Done |

### Not Yet Implemented

| Feature | Proposal Section | Gap | Priority |
|---------|-----------------|-----|----------|
| **Prospect types** (Client, Agent, Registered Agency, Unregistered Agency) | §3 | Prospect entity has `source` but no `prospect_type` field. No type-specific document requirements. | Medium |
| **Self-service entry** (QR code, booking link, time slot selection) | §1.2 | No self-service booking page. Prospects are created manually by staff. | Low (needs public-facing page) |
| **Visit scheduling with calendar** | §1.2 | Visit is a status change, not a calendar event. No time slot picker, no staff availability check. Agency-Wide Calendar proposal addresses this. | High (see calendar proposal) |
| **Owner approval decision** | §4 | Approval is done by the agency agent, not the property owner. No owner review step or report sharing. | Medium |
| **Lease agreement document** | §5.1 | `lease_agreement` output exists in workflow config but no lease agreement template or assembler. | Medium |
| **Actual lease creation at `lease_created`** | §5 | **Critical gap** — only status changes, no `rental.leases` record. | **High** |
| **Payment collection + statement** | §6.1 | Status change only. No payment recording against a lease, no receipt/statement generated. | High (depends on lease creation) |
| **Lease legalization tracking** | §6.2 | Not implemented. No legalization status field or stamp tracking. | Low |
| **Pre-delivery inspection report** | §7.1 | Status change only. No inspection checklist, photos, or report generation. | Medium |
| **Delivery acceptance loop** | §7.3 | No issue tracking or re-delivery scheduling. Just a status change. | Low |
| **Key handover document** | §7.4 | No key handover form or document generation. | Low |
| **Utility bill transfer tracking** | §8.2 | Not implemented. No water/electricity transfer workflow. | Low |
| **Renter portal account creation** | §8.1 | Renter profile is created but no user account or welcome email. | Medium |
| **Document requirements by prospect type** | §13 | No type-specific document checklist (employee vs entrepreneur docs). | Medium |
| **Notification strategy** (WhatsApp, SMS, Email per stage) | §14 | Basic email support exists but no WhatsApp integration, no stage-specific notifications. | Medium |
| **Voice-to-text for rejection comments** | Rejection Flow | Not implemented. | Low |
| **Property/unit availability check** | Implicit | PropertySelector filters by status but no re-validation at lease creation. Unit not reserved. | **High** |

### Key Takeaways

1. **Phases 1-4 are largely implemented** (prospect creation through approval). Main gaps are
   calendar integration and owner approval involvement.

2. **Phase 5 (Lease & Invoice) is the critical gap.** The `lease_created` stage needs to actually
   create a lease entity. This unblocks phases 6-8.

3. **Phases 6-8 are status changes only.** Each needs integration with the lease lifecycle:
   payment against the lease, pre-delivery inspection report, key handover document, and
   renter conversion with lease activation.

4. **Self-service features** (QR code, booking links, time slots) and **external integrations**
   (WhatsApp, utility transfers) are future enhancements beyond the core workflow.

---

## Implementation Priority

1. ~~Duplicate proforma~~ — FIXED
2. ~~UI validation + translations~~ — FIXED
3. **Draft lease creation at `lease_created`** — Next priority (unblocks #4, #5)
4. **Convert to renter redesign** — Depends on #3
5. **Payment step integration** — Depends on #3
6. **Property/unit availability check + reservation** — Part of #3
7. Modal timing — Minor polish
