# Migration Guide: Prospect Module → Configurable Workflow

**Date:** 2026-03-21
**Status:** Reference Guide
**Relates to:** [Configurable Workflows & Regulatory Profiles](./configurable-workflows-and-regulatory-profiles.md)

---

## Overview

This guide walks through how the configurable workflow approach supersedes the prospect module's currently hardcoded state machine. Unlike the maintenance module (which already has a unified transition endpoint), the prospect module uses **per-action endpoints** exclusively — so this migration also introduces the unified `POST /transition` + `GET /transitions` pattern.

---

## What Exists Today

The prospect module has **three layers** of transition logic:

### Layer 1 — Transition Map (`CanTransitionTo`)

A single method on the `ProspectStatus` type that defines all valid transitions as a hardcoded map:

```go
// internal/modules/rental/domain/prospect.go

func (ps ProspectStatus) CanTransitionTo(target ProspectStatus) bool {
    transitions := map[ProspectStatus][]ProspectStatus{
        ProspectStatusProspect:     {ProspectStatusApplicant, ProspectStatusRejected},
        ProspectStatusApplicant:    {ProspectStatusInVetting, ProspectStatusApproved, ProspectStatusRejected},
        ProspectStatusInVetting:    {ProspectStatusApproved, ProspectStatusRejected},
        ProspectStatusApproved:     {ProspectStatusRenter, ProspectStatusRejected},
        ProspectStatusRenter:       {ProspectStatusFormerRenter},
        ProspectStatusFormerRenter: {ProspectStatusProspect},
        ProspectStatusRejected:     {ProspectStatusProspect},
    }

    allowedTargets, exists := transitions[ps]
    if !exists {
        return false
    }
    for _, allowed := range allowedTargets {
        if target == allowed {
            return true
        }
    }
    return false
}
```

### Layer 2 — Domain Transition Methods (per-action)

Each transition has its own domain method with action-specific validation and side effects:

```go
// SubmitApplication — prospect → applicant
func (p *Prospect) SubmitApplication(
    personalInfo PersonalInformation,
    employmentInfo EmploymentInformation,
    references []Reference,
    consentCreditCheck bool,
    submittedBy domain.ID,
) error {
    if !p.Status.CanTransitionTo(ProspectStatusApplicant) { return error }
    // Validate required fields (DOB, employment status, references)
    // Set application data on prospect
    // Call transitionStatus()
    // Publish ApplicationSubmittedEvent
}

// StartVetting — applicant → in_vetting
func (p *Prospect) StartVetting(startedBy domain.ID, reason string) error {
    if !p.Status.CanTransitionTo(ProspectStatusInVetting) { return error }
    // Call transitionStatus()
}

// Approve — applicant|in_vetting → approved
func (p *Prospect) Approve(approvedBy domain.ID, reason string) error {
    if !p.Status.CanTransitionTo(ProspectStatusApproved) { return error }
    // Set ApprovedAt timestamp
    // Call transitionStatus()
    // Publish ProspectApprovedEvent
}

// Reject — prospect|applicant|in_vetting|approved → rejected
func (p *Prospect) Reject(rejectedBy domain.ID, reason string) error {
    if !p.Status.CanTransitionTo(ProspectStatusRejected) { return error }
    // Require reason
    // Set RejectedAt timestamp
    // Call transitionStatus()
}

// ConvertToRenter — approved → renter
func (p *Prospect) ConvertToRenter(renterProfileID domain.ID, convertedBy domain.ID) error {
    if !p.Status.CanTransitionTo(ProspectStatusRenter) { return error }
    // Set ConvertedToRenterAt, RenterProfileID
    // Call transitionStatus()
    // Publish RenterActivatedEvent
}
```

### Layer 3 — `transitionStatus()` Core Method

All domain methods delegate to this method which handles status history tracking:

```go
func (p *Prospect) transitionStatus(newStatus ProspectStatus, reason string, transitionBy domain.ID) error {
    if !p.Status.CanTransitionTo(newStatus) {
        return fmt.Errorf("invalid status transition from %s to %s", p.Status, newStatus)
    }

    transition := StatusTransition{
        FromStatus:   &p.Status,
        ToStatus:     newStatus,
        TransitionAt: time.Now(),
        TransitionBy: transitionBy,
        Reason:       reason,
    }

    p.StatusHistory = append(p.StatusHistory, transition)
    p.Status = newStatus
    p.UpdatedBy = transitionBy
    p.UpdatedAt = time.Now()

    // Set lifecycle timestamps based on target status
    now := time.Now()
    switch newStatus {
    case ProspectStatusApplicant:
        p.ApplicationSubmittedAt = &now
    case ProspectStatusInVetting:
        if p.VettingStartedAt == nil { p.VettingStartedAt = &now }
    case ProspectStatusApproved:
        if p.ApprovedAt == nil { p.ApprovedAt = &now }
    case ProspectStatusRenter:
        if p.ConvertedToRenterAt == nil { p.ConvertedToRenterAt = &now }
    case ProspectStatusRejected:
        if p.RejectedAt == nil { p.RejectedAt = &now }
    }
    return nil
}
```

### Current Status Enum (7 States)

```go
const (
    ProspectStatusProspect     ProspectStatus = "prospect"
    ProspectStatusApplicant    ProspectStatus = "applicant"
    ProspectStatusInVetting    ProspectStatus = "in_vetting"
    ProspectStatusApproved     ProspectStatus = "approved"
    ProspectStatusRenter       ProspectStatus = "renter"
    ProspectStatusFormerRenter ProspectStatus = "former_renter"
    ProspectStatusRejected     ProspectStatus = "rejected"
)
```

### Current Route Registration

```go
// Per-action endpoints only — no unified transition endpoint
prospects.POST("/:id/submit-application", prospectHandler.SubmitApplication)
prospects.POST("/:id/start-vetting", prospectHandler.StartVetting)
prospects.POST("/:id/approve", prospectHandler.ApproveProspect)
prospects.POST("/:id/reject", prospectHandler.RejectProspect)
prospects.POST("/:id/convert-to-renter", prospectHandler.ConvertToRenter)
prospects.GET("/:id/vetting-status", prospectHandler.GetVettingStatus)
```

### Current Domain Events

| Event | Trigger | Published in |
|-------|---------|-------------|
| `rental.prospect.created` | `CreateProspect` | Domain entity |
| `rental.application.submitted` | `SubmitApplication` | Domain entity |
| `rental.prospect.approved` | `Approve` | Domain entity |
| `rental.prospect.rejected` | `Reject` | Domain entity (via service) |
| `rental.renter.activated` | `ConvertToRenter` | Domain entity |

### Current Service Layer

Each transition has its own service method:

```go
func (s *ProspectService) SubmitApplication(ctx, prospectID, tenantID, submittedBy, req) (*ProspectResponse, error)
func (s *ProspectService) ApproveProspect(ctx, prospectID, tenantID, req) (*ProspectResponse, error)
func (s *ProspectService) RejectProspect(ctx, prospectID, tenantID, req) (*ProspectResponse, error)
func (s *ProspectService) ConvertToRenter(ctx, prospectID, tenantID, req) (*ProspectResponse, error)
```

Each follows the same pattern: fetch prospect → validate transition → call domain method → save → return response.

---

## Target State: Expanded Pipeline (11 Stages)

The revised prospect-to-renter workflow adds stages for lease creation, payment, inspection, delivery, and key handover:

```
prospect → visiting → applicant → in_vetting → approved →
lease_created → payment_received → pre_delivery → delivering →
keys_handed_over → renter
```

With universal transitions: `rejected`, `closed`

---

## Step-by-Step Migration

### Step 1: Add New Status Constants

Expand the `ProspectStatus` enum with the new pipeline stages:

```go
const (
    // Existing
    ProspectStatusProspect     ProspectStatus = "prospect"
    ProspectStatusApplicant    ProspectStatus = "applicant"
    ProspectStatusInVetting    ProspectStatus = "in_vetting"
    ProspectStatusApproved     ProspectStatus = "approved"
    ProspectStatusRenter       ProspectStatus = "renter"
    ProspectStatusFormerRenter ProspectStatus = "former_renter"
    ProspectStatusRejected     ProspectStatus = "rejected"

    // New stages
    ProspectStatusVisiting        ProspectStatus = "visiting"
    ProspectStatusLeaseCreated    ProspectStatus = "lease_created"
    ProspectStatusPaymentReceived ProspectStatus = "payment_received"
    ProspectStatusPreDelivery     ProspectStatus = "pre_delivery"
    ProspectStatusDelivering      ProspectStatus = "delivering"
    ProspectStatusKeysHandedOver  ProspectStatus = "keys_handed_over"
    ProspectStatusClosed          ProspectStatus = "closed"
)
```

Also add a database migration to ensure the status column accepts the new values (if using a CHECK constraint or enum type).

---

### Step 2: Seed the `prospect_to_renter` Workflow Definition

Create a database migration that seeds the workflow definition:

```jsonc
{
  "workflow_type": "prospect_to_renter",
  "name": "Prospect to Renter",
  "module": "rental",
  "version": 1,
  "stages": [
    { "id": "prospect",          "required": true,  "label": "prospects.status.prospect" },
    { "id": "visiting",          "required": false, "label": "prospects.status.visiting" },
    { "id": "applicant",         "required": true,  "label": "prospects.status.applicant" },
    { "id": "in_vetting",        "required": false, "label": "prospects.status.in_vetting" },
    { "id": "approved",          "required": true,  "label": "prospects.status.approved" },
    { "id": "lease_created",     "required": false, "label": "prospects.status.lease_created" },
    { "id": "payment_received",  "required": false, "label": "prospects.status.payment_received" },
    { "id": "pre_delivery",      "required": false, "label": "prospects.status.pre_delivery" },
    { "id": "delivering",        "required": false, "label": "prospects.status.delivering" },
    { "id": "keys_handed_over",  "required": false, "label": "prospects.status.keys_handed_over" },
    { "id": "renter",            "required": true,  "label": "prospects.status.renter" }
  ],
  "universal_transitions": ["rejected", "closed"],
  "terminal_states": ["renter", "rejected"],
  "reopenable_states": ["closed", "rejected"]
}
```

---

### Step 3: Wire `WorkflowConfigService` into the Prospect Service

```go
type ProspectService struct {
    prospectRepo    ProspectRepository
    eventPublisher  EventPublisher
    workflowService *WorkflowConfigService  // NEW
}
```

---

### Step 4: Replace `CanTransitionTo()` with Config-Driven Logic

**Before** (hardcoded transition map):
```go
func (ps ProspectStatus) CanTransitionTo(target ProspectStatus) bool {
    transitions := map[ProspectStatus][]ProspectStatus{
        ProspectStatusProspect:  {ProspectStatusApplicant, ProspectStatusRejected},
        ProspectStatusApplicant: {ProspectStatusInVetting, ProspectStatusApproved, ProspectStatusRejected},
        // ... hardcoded
    }
}
```

**After** (config-driven, moved to the service layer):
```go
func (s *ProspectService) canTransition(
    ctx context.Context, current, target ProspectStatus, tenantID domain.ID,
) bool {
    workflow, _ := s.workflowService.ResolveWorkflow(ctx, tenantID, "prospect_to_renter")

    // Check universal transitions (rejected, closed)
    for _, ut := range workflow.UniversalTransitions {
        if string(target) == ut {
            return true
        }
    }

    // Check if target is the next active stage
    return nextActiveStage(string(current), workflow) == string(target)
}
```

The old `CanTransitionTo()` method on the status type is **kept temporarily** for backward compatibility with legacy per-action endpoints, but marked as deprecated.

---

### Step 5: Add Unified Transition Endpoint

The prospect module currently has no unified transition endpoint. Add one, mirroring the maintenance module's pattern:

**New DTO:**
```go
type TransitionProspectRequest struct {
    Action string         `json:"action" binding:"required"`
    Reason string         `json:"reason,omitempty"`

    // Action-specific fields
    PersonalInfo    *PersonalInformation    `json:"personal_info,omitempty"`     // for submit_application
    EmploymentInfo  *EmploymentInformation  `json:"employment_info,omitempty"`   // for submit_application
    References      []Reference             `json:"references,omitempty"`        // for submit_application
    ConsentCreditCheck *bool                `json:"consent_credit_check,omitempty"`
    PropertyID      *domain.ID              `json:"property_id,omitempty"`       // for convert_to_renter
    WorkflowType    string                  `json:"workflow_type,omitempty"`     // for start_vetting
}
```

**New service method:**
```go
func (s *ProspectService) TransitionProspect(
    ctx context.Context, prospectID domain.ID, req *TransitionProspectRequest,
    userID, tenantID domain.ID,
) (*ProspectResponse, error) {
    prospect, _ := s.prospectRepo.GetByIDWithTenant(ctx, prospectID, tenantID)

    // Validate via workflow config
    available := s.GetAvailableTransitions(ctx, prospect.Status, tenantID)
    if !contains(available, req.Action) {
        return nil, fmt.Errorf("action '%s' not available from status '%s'", req.Action, prospect.Status)
    }

    // Dispatch to existing domain methods
    switch req.Action {
    case "submit_application":
        prospect.SubmitApplication(req.PersonalInfo, req.EmploymentInfo, req.References, *req.ConsentCreditCheck, userID)
    case "start_vetting":
        prospect.StartVetting(userID, req.Reason)
    case "approve":
        prospect.Approve(userID, req.Reason)
    case "reject":
        prospect.Reject(userID, req.Reason)
    case "convert_to_renter":
        prospect.ConvertToRenter(*req.PropertyID, userID)

    // New stages — simple advance (no action-specific data needed)
    case "schedule_visit":
        prospect.transitionStatus(ProspectStatusVisiting, req.Reason, userID)
    case "create_lease":
        prospect.transitionStatus(ProspectStatusLeaseCreated, req.Reason, userID)
    case "record_payment":
        prospect.transitionStatus(ProspectStatusPaymentReceived, req.Reason, userID)
    case "schedule_inspection":
        prospect.transitionStatus(ProspectStatusPreDelivery, req.Reason, userID)
    case "start_delivery":
        prospect.transitionStatus(ProspectStatusDelivering, req.Reason, userID)
    case "hand_over_keys":
        prospect.transitionStatus(ProspectStatusKeysHandedOver, req.Reason, userID)
    }

    s.prospectRepo.Save(ctx, prospect)
    return &ProspectResponse{Prospect: prospect}, nil
}
```

**New `GetAvailableTransitions` method:**
```go
func (s *ProspectService) GetAvailableTransitions(
    ctx context.Context, status ProspectStatus, tenantID domain.ID,
) []string {
    workflow, _ := s.workflowService.ResolveWorkflow(ctx, tenantID, "prospect_to_renter")

    var actions []string

    // Forward transition — next enabled stage
    if next := nextActiveStage(string(status), workflow); next != "" {
        actions = append(actions, stageToAction(string(status), next))
    }

    // Universal transitions from non-terminal states
    if !isTerminal(string(status), workflow) {
        for _, ut := range workflow.UniversalTransitions {
            actions = append(actions, ut)
        }
    }

    // Reopenable: rejected/closed can restart as prospect
    if status == ProspectStatusRejected || status == ProspectStatusClosed {
        actions = append(actions, "reopen")
    }

    return actions
}
```

**Stage-to-action mapping:**
```go
var prospectStageToActionMap = map[string]string{
    "visiting":          "schedule_visit",
    "applicant":         "submit_application",
    "in_vetting":        "start_vetting",
    "approved":          "approve",
    "lease_created":     "create_lease",
    "payment_received":  "record_payment",
    "pre_delivery":      "schedule_inspection",
    "delivering":        "start_delivery",
    "keys_handed_over":  "hand_over_keys",
    "renter":            "convert_to_renter",
}
```

---

### Step 6: Register New Routes

```go
// New unified transition endpoints
prospects.POST("/:id/transition", prospectHandler.TransitionProspect)
prospects.GET("/:id/transitions", prospectHandler.GetAvailableTransitions)

// Legacy per-action endpoints — keep for backward compatibility
prospects.POST("/:id/submit-application", prospectHandler.SubmitApplication)
prospects.POST("/:id/start-vetting", prospectHandler.StartVetting)
prospects.POST("/:id/approve", prospectHandler.ApproveProspect)
prospects.POST("/:id/reject", prospectHandler.RejectProspect)
prospects.POST("/:id/convert-to-renter", prospectHandler.ConvertToRenter)
```

---

### Step 7: Domain Methods for New Stages

The new stages (`visiting`, `lease_created`, `payment_received`, `pre_delivery`, `delivering`, `keys_handed_over`) are simple status transitions with no action-specific data. They all delegate to `transitionStatus()` which already handles status history tracking and lifecycle timestamps.

Add new timestamp fields to the `Prospect` struct as needed:

```go
// New lifecycle timestamps
LeaseCreatedAt      *time.Time `json:"lease_created_at,omitempty"`
PaymentReceivedAt   *time.Time `json:"payment_received_at,omitempty"`
KeysHandedOverAt    *time.Time `json:"keys_handed_over_at,omitempty"`
```

Update the `transitionStatus()` switch to set them:

```go
switch newStatus {
// ... existing cases
case ProspectStatusLeaseCreated:
    if p.LeaseCreatedAt == nil { p.LeaseCreatedAt = &now }
case ProspectStatusPaymentReceived:
    if p.PaymentReceivedAt == nil { p.PaymentReceivedAt = &now }
case ProspectStatusKeysHandedOver:
    if p.KeysHandedOverAt == nil { p.KeysHandedOverAt = &now }
}
```

---

### Step 8: New Domain Events for New Stages

Add events for transitions that other modules need to react to:

```go
// Existing events stay unchanged
// New events for cross-module integration:

type LeaseCreatedForProspectEvent struct { ... }    // → financial module listens
type PaymentReceivedForProspectEvent struct { ... }  // → financial module listens
type KeysHandedOverEvent struct { ... }              // → property module updates occupancy
```

Not every stage needs a domain event. `visiting`, `pre_delivery`, `delivering` are internal workflow stages with no cross-module side effects — they just update status.

---

### Step 9: Database Migration for New Columns

```sql
-- Migration: Add new prospect lifecycle columns for expanded pipeline
-- Purpose: Support the new stages in the prospect-to-renter workflow

ALTER TABLE rental.prospects
ADD COLUMN IF NOT EXISTS lease_created_at TIMESTAMPTZ,
ADD COLUMN IF NOT EXISTS payment_received_at TIMESTAMPTZ,
ADD COLUMN IF NOT EXISTS keys_handed_over_at TIMESTAMPTZ;

COMMENT ON COLUMN rental.prospects.lease_created_at IS 'When lease was created for this prospect';
COMMENT ON COLUMN rental.prospects.payment_received_at IS 'When initial payment was received';
COMMENT ON COLUMN rental.prospects.keys_handed_over_at IS 'When keys were handed over to the renter';
```

No changes needed for `status` column — it's already `TEXT` (not an enum type).

---

### Step 10: Frontend — Update `prospectApi.ts`

Add the unified transition methods:

```typescript
// New unified endpoints
async advanceProspect(id: string, data: { action: string; reason?: string; [key: string]: any }): Promise<Prospect> {
    const response = await apiClient.post<ProspectResponse>(`${BASE_PATH}/${id}/transition`, data)
    return response.data.data.prospect
},

async getAvailableTransitions(id: string): Promise<{ current_status: string; transitions: string[] }> {
    const response = await apiClient.get(`${BASE_PATH}/${id}/transitions`)
    return response.data.data
},
```

Existing per-action methods (`submitApplication`, `approveProspect`, etc.) stay for backward compatibility.

---

### Step 11: Frontend — `useWorkflow` Composable

The `ProspectListView` and `ProspectDetailView` switch from hardcoded button visibility (`canSubmitApplication`, `canStartVetting`, `canApprove`, etc.) to config-driven rendering:

**Before** (hardcoded):
```typescript
const canSubmitApplication = computed(() => currentProspect.value?.status === 'prospect')
const canStartVetting = computed(() => currentProspect.value?.status === 'applicant')
const canApprove = computed(() => ['applicant', 'in_vetting'].includes(currentProspect.value?.status || ''))
const canConvertToRenter = computed(() => currentProspect.value?.status === 'approved')
```

**After** (config-driven):
```typescript
const { nextStage, canAdvance, isTerminal, loadWorkflow } = useWorkflow('prospect_to_renter')

onMounted(() => loadWorkflow())

// Single advance button replaces all individual action buttons
function advanceLabel(status: string): string {
    const next = nextStage(status)
    return next ? t(`prospects.action.advance_to_${next}`) : ''
}
```

---

### Step 12: i18n — Add Translation Keys

Add keys for all new stages (see [main proposal, i18n section](./configurable-workflows-and-regulatory-profiles.md#internationalization-i18n)):

```json
// en/prospects.json — new keys
{
  "status": {
    "visiting": "Visiting",
    "lease_created": "Lease Created",
    "payment_received": "Payment Received",
    "pre_delivery": "Pre-Delivery Inspection",
    "delivering": "Delivery Meeting",
    "keys_handed_over": "Keys Handed Over",
    "closed": "Closed"
  },
  "action": {
    "advance_to_visiting": "Schedule Visit",
    "advance_to_lease_created": "Create Lease",
    "advance_to_payment_received": "Record Payment",
    "advance_to_pre_delivery": "Schedule Inspection",
    "advance_to_delivering": "Start Delivery",
    "advance_to_keys_handed_over": "Hand Over Keys"
  },
  "timeline": {
    "visiting": "Property visit scheduled",
    "lease_created": "Lease created",
    "payment_received": "Payment received",
    "pre_delivery": "Pre-delivery inspection completed",
    "delivering": "Delivery meeting held",
    "keys_handed_over": "Keys handed over",
    "closed": "Prospect closed"
  }
}
```

Mirror structure in `fr/prospects.json`.

---

## What Does NOT Change

| Aspect | Status |
|--------|--------|
| `SubmitApplication()` domain method | **Unchanged** — validates personal info, employment, references |
| `Approve()` domain method | **Unchanged** — sets timestamp, publishes event |
| `Reject()` domain method | **Unchanged** — requires reason, sets timestamp |
| `ConvertToRenter()` domain method | **Unchanged** — links renter profile, publishes event |
| `transitionStatus()` core method | **Extended** — new timestamp cases added, but existing logic unchanged |
| `StatusTransition` / `ProspectStatusHistory` | **Unchanged** — same JSONB structure |
| Domain events (existing) | **Unchanged** — same events published |
| Legacy per-action endpoints | **Unchanged** — deprecated but not removed |
| Vetting workflow integration | **Unchanged** — `StartVetting` still calls vetting service |

## What Actually Changes

| Aspect | Before | After |
|--------|--------|-------|
| Status enum | 7 statuses | 14 statuses (7 new stages + `closed`) |
| `CanTransitionTo()` | Hardcoded 7-entry map | Deprecated; replaced by config-driven `canTransition()` in service |
| Available transitions | No endpoint | New `GET /:id/transitions` (config-driven, tenant-aware) |
| Unified transition | No endpoint | New `POST /:id/transition` (dispatches to domain methods) |
| Forward transition path | Fixed: `prospect → applicant → in_vetting → approved → renter` | Configurable: tenant can skip `visiting`, `in_vetting`, `lease_created`, etc. |
| Action buttons (frontend) | Hardcoded per-status computed properties | Config-driven via `useWorkflow('prospect_to_renter')` |
| Prospect struct | 5 lifecycle timestamps | 8 lifecycle timestamps (+3 for new stages) |
| Database | No change | New columns: `lease_created_at`, `payment_received_at`, `keys_handed_over_at` |

---

## Key Difference from Maintenance Migration

| Aspect | Maintenance | Prospect |
|--------|-------------|----------|
| Unified transition endpoint | **Already exists** — just wire in workflow config | **Must be created** — new handler, route, DTO |
| `GetAvailableTransitions` | **Already exists** — replace switch with config | **Must be created** — new method |
| Pipeline expansion | Same stages, just configurable | **New stages added** (visiting, lease, payment, inspection, delivery, keys) |
| Action-specific data | Complex (work orders, costs, images) | Moderate (application data on submit, property on convert) |
| Special control flow | `follow_up` loop, `ApprovalRequired` skip | `former_renter → prospect` reopen loop |
| On-hold/resume | Built-in with `PreviousStatus` | Not needed (use `closed` universal transition instead) |

---

## Files Modified

| File | Change | Effort |
|------|--------|--------|
| `internal/modules/rental/domain/prospect.go` | Add 7 new status constants; add lifecycle timestamps; extend `transitionStatus()`; deprecate `CanTransitionTo()` | Medium |
| `internal/modules/rental/application/services/prospect_service.go` | Add `TransitionProspect()`, `GetAvailableTransitions()`; inject `WorkflowConfigService`; add `stageToActionMap` | Medium |
| `internal/modules/rental/presentation/handlers/prospect_handler.go` | Add `TransitionProspect` and `GetAvailableTransitions` handlers | Medium |
| `internal/modules/rental/presentation/routes/rental_routes.go` | Register `POST /:id/transition` and `GET /:id/transitions` | Trivial |
| `internal/modules/rental/domain/events.go` | Add events for new cross-module stages (lease, payment, keys) | Small |
| `cmd/api/bootstrap/modules/rental.go` | Inject `WorkflowConfigService` into prospect service | Trivial |
| Database migration | Add `lease_created_at`, `payment_received_at`, `keys_handed_over_at` columns; seed workflow definition | Small |
| `frontend/maagi-ui/src/services/prospectApi.ts` | Add `advanceProspect()`, `getAvailableTransitions()` | Small |
| `frontend/maagi-ui/src/features/prospects/views/ProspectListView.vue` | Replace hardcoded action buttons with `useWorkflow`-driven rendering | Medium |
| `frontend/maagi-ui/src/features/prospects/views/ProspectDetailView.vue` | Replace hardcoded action buttons; add workflow progress indicator | Medium |
| `frontend/maagi-ui/src/locales/enhanced/en/prospects.json` | Add status, action, timeline keys for 7 new stages | Small |
| `frontend/maagi-ui/src/locales/enhanced/fr/prospects.json` | French translations for 7 new stages | Small |

---

## Migration Order

This migration is **larger than maintenance** because it adds new stages and a new unified endpoint. Recommended order:

1. **Database migration** — add columns + seed workflow definition (no behavioral change)
2. **Backend: new status constants** — add to enum, extend `transitionStatus()` (no behavioral change)
3. **Backend: `WorkflowConfigService` wiring** — inject dependency (no behavioral change)
4. **Backend: unified transition endpoint** — add `POST /transition` + `GET /transitions` (additive, no breaking change)
5. **Backend: `GetAvailableTransitions`** — config-driven (all stages enabled = same behavior as hardcoded)
6. **Frontend: `useWorkflow` composable** — switch views to config-driven buttons
7. **Frontend: i18n keys** — add translations for new stages
8. **Deprecate legacy endpoints** — mark as deprecated in OpenAPI docs
9. **Tenant configuration** — agencies can now toggle stages via settings UI

---

## Verification

1. **Before migration:** Run existing tests — all pass (baseline)
2. **After Steps 1-3:** No behavioral change — all tests still pass
3. **After Step 4:** New endpoint works; legacy endpoints still work
4. **After Step 5:** `GET /transitions` returns same results as before (all stages enabled)
5. **Tenant override test:** Disable `visiting` and `in_vetting` for test tenant → verify `prospect` shows `submit_application` as forward transition (skipping visit)
6. **Full pipeline test:** Walk a prospect through all 11 stages → verify status history records each transition
7. **Reopen test:** Reject → reopen as prospect → verify cycle works
8. **Frontend test:** Toggle stages in agency settings → verify buttons update dynamically

---

**Document Version:** 1.0
**Last Updated:** 2026-03-21
