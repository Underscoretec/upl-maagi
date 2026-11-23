# Migration Guide: Maintenance Module → Configurable Workflow

**Date:** 2026-03-21
**Status:** Reference Guide
**Relates to:** [Configurable Workflows & Regulatory Profiles](./configurable-workflows-and-regulatory-profiles.md)

---

## Overview

This guide walks through how the configurable workflow approach supersedes the maintenance module's currently hardcoded state machine, step by step. The maintenance module already has a unified transition API (`POST /transition` + `GET /transitions`), making it the closest to the target architecture.

---

## What Exists Today

The maintenance module has **three layers** of transition logic:

### Layer 1 — Domain Guard Methods (per-action validation)

Individual boolean methods on `MaintenanceRequest` that check if a specific action is allowed from the current status:

```go
// internal/modules/maintenance/domain/maintenance_request.go

func (mr *MaintenanceRequest) CanBeApproved() bool {
    return mr.Status == StatusReviewing || mr.Status == StatusAssessing
}

func (mr *MaintenanceRequest) CanBeRejected() bool {
    return mr.Status == StatusSubmitted ||
           mr.Status == StatusReviewing ||
           mr.Status == StatusAssessing
}

func (mr *MaintenanceRequest) CanBeAssigned() bool {
    return mr.Status == StatusApproved ||
           (mr.Status == StatusSubmitted && !mr.ApprovalRequired)
}

func (mr *MaintenanceRequest) CanBeCancelled() bool {
    return mr.Status != StatusCompleted &&
           mr.Status != StatusCancelled
}
```

Plus inline status checks in `PutOnHold()`, `Resume()`, `StartReview()`, `StartAssessment()`, `StartWork()`, etc.

### Layer 2 — Service Switch Dispatch (`TransitionMaintenanceRequest`)

A `switch req.Action` block in the application service that dispatches to the correct domain method, validates action-specific fields (e.g., "reason required for reject"), and handles side effects (e.g., create work order on assign):

```go
// internal/modules/maintenance/application/services/maintenance_request_service.go

func (s *MaintenanceRequestService) TransitionMaintenanceRequest(
    ctx context.Context, requestID domain.ID, req *TransitionMaintenanceRequestRequest,
    userID, tenantID domain.ID,
) (*MaintenanceRequestResponse, error) {
    request, _ := s.requestRepo.GetByIDWithTenant(ctx, requestID, tenantID)

    switch req.Action {
    case TransitionActionStartReview:
        request.StartReview(userID)
    case TransitionActionStartAssessment:
        request.StartAssessment(userID)
    case TransitionActionApprove:
        request.Approve(userID, req.EstimatedCost)
    case TransitionActionAssign:
        request.Assign(*req.AssignedTo, userID)
        if req.CreateWorkOrder { ... }
    case TransitionActionComplete:
        request.Complete(req.CompletionNotes, req.ActualCost)
    case TransitionActionPutOnHold:
        request.PutOnHold(req.Reason)
    case TransitionActionResume:
        request.Resume()
    // ... etc
    }

    s.requestRepo.Update(ctx, request)
    // publish domain event
}
```

### Layer 3 — Hardcoded Available Transitions (`GetAvailableTransitions`)

A switch on current status returning a fixed list of `TransitionAction` values. This is what the frontend calls via `GET /requests/:id/transitions`:

```go
func (s *MaintenanceRequestService) GetAvailableTransitions(
    status MaintenanceRequestStatus,
) []TransitionAction {
    switch status {
    case StatusSubmitted:
        return []TransitionAction{StartReview, StartAssessment, Approve, Reject, PutOnHold, Cancel}
    case StatusReviewing:
        return []TransitionAction{StartAssessment, Approve, Reject, PutOnHold, Cancel}
    case StatusAssessing:
        return []TransitionAction{Approve, Reject, PutOnHold, Cancel}
    case StatusApproved:
        return []TransitionAction{Assign, PutOnHold, Cancel}
    case StatusAssigned:
        return []TransitionAction{StartWork, PutOnHold, Cancel}
    case StatusScheduled:
        return []TransitionAction{StartWork, PutOnHold, Cancel}
    case StatusInProgress:
        return []TransitionAction{Complete, PutOnHold, Cancel}
    case StatusOnHold:
        return []TransitionAction{Resume, Cancel}
    case StatusCompleted:
        return []TransitionAction{RequireFollowUp}
    case StatusFollowUp:
        return []TransitionAction{StartWork, Complete}
    default:
        return []TransitionAction{}
    }
}
```

### Current Status Enum (12 States)

```go
const (
    StatusSubmitted   = "submitted"
    StatusReviewing   = "reviewing"
    StatusAssessing   = "assessing"
    StatusApproved    = "approved"
    StatusRejected    = "rejected"
    StatusAssigned    = "assigned"
    StatusScheduled   = "scheduled"
    StatusInProgress  = "in_progress"
    StatusOnHold      = "on_hold"
    StatusCompleted   = "completed"
    StatusCancelled   = "cancelled"
    StatusFollowUp    = "follow_up"
)
```

### Current Route Registration

```go
// Unified transition endpoint (preferred)
requests.POST("/:id/transition", handler.TransitionMaintenanceRequest)
requests.GET("/:id/transitions", handler.GetAvailableTransitions)

// Legacy per-action endpoints (deprecated but still registered)
requests.POST("/:id/approve", handler.ApproveMaintenanceRequest)
requests.POST("/:id/reject", handler.RejectMaintenanceRequest)
requests.POST("/:id/assign", handler.AssignMaintenanceRequest)
requests.POST("/:id/complete", handler.CompleteMaintenanceRequest)
requests.POST("/:id/cancel", handler.CancelMaintenanceRequest)
```

---

## Step-by-Step Migration

### Step 1: Seed the `maintenance_request` Workflow Definition

Create a database migration that inserts the workflow definition. This replaces the hardcoded `GetAvailableTransitions()` switch:

```jsonc
{
  "workflow_type": "maintenance_request",
  "name": "Maintenance Request",
  "module": "maintenance",
  "version": 1,
  "stages": [
    { "id": "submitted",       "required": true,  "label": "maintenance.status.submitted" },
    { "id": "reviewing",       "required": false, "label": "maintenance.status.reviewing" },
    { "id": "assessing",       "required": false, "label": "maintenance.status.assessing" },
    { "id": "approved",        "required": false, "label": "maintenance.status.approved" },
    { "id": "assigned",        "required": false, "label": "maintenance.status.assigned" },
    { "id": "scheduled",       "required": false, "label": "maintenance.status.scheduled" },
    { "id": "in_progress",     "required": true,  "label": "maintenance.status.in_progress" },
    { "id": "completed",       "required": true,  "label": "maintenance.status.completed" },
    { "id": "closed",          "required": true,  "label": "maintenance.status.closed" }
  ],
  "universal_transitions": ["rejected", "cancelled", "on_hold"],
  "suspendable_states": ["on_hold"],
  "terminal_states": ["closed", "cancelled"]
}
```

**What changes:** The fixed list of stages moves from a Go switch statement to a database-backed definition that tenants can toggle.

**What doesn't change:** Nothing at runtime yet. All stages default to enabled — behavior is identical to today.

---

### Step 2: Wire `WorkflowConfigService` into the Maintenance Service

The maintenance service gets a new dependency:

```go
type MaintenanceRequestService struct {
    requestRepo      MaintenanceRequestRepository
    eventPublisher   EventPublisher
    workflowService  *WorkflowConfigService  // NEW
}
```

Injected during bootstrap in `cmd/api/bootstrap/modules/maintenance.go`.

---

### Step 3: Replace `GetAvailableTransitions()` with Config-Driven Lookup

This is where the hardcoded ~70-line switch disappears.

**Before** (hardcoded):
```go
func (s *MaintenanceRequestService) GetAvailableTransitions(
    status MaintenanceRequestStatus,
) []TransitionAction {
    switch status {
    case StatusSubmitted:
        return []TransitionAction{StartReview, StartAssessment, Approve, Reject, PutOnHold, Cancel}
    // ... 8 more cases
    }
}
```

**After** (config-driven):
```go
func (s *MaintenanceRequestService) GetAvailableTransitions(
    ctx context.Context, status MaintenanceRequestStatus, tenantID domain.ID,
) []TransitionAction {
    workflow, _ := s.workflowService.ResolveWorkflow(ctx, tenantID, "maintenance_request")

    var actions []TransitionAction

    // Forward transition — next enabled stage in the pipeline
    if next := nextActiveStage(string(status), workflow); next != "" {
        actions = append(actions, stageToAction(string(status), next))
    }

    // Universal transitions (on_hold, cancel, reject) — from any non-terminal state
    if !isTerminal(string(status), workflow) {
        for _, ut := range workflow.UniversalTransitions {
            actions = append(actions, TransitionAction(ut))
        }
    }

    // Suspendable: resume from on_hold
    if status == StatusOnHold {
        actions = []TransitionAction{TransitionActionResume, TransitionActionCancel}
    }

    // Follow-up loop: completed → follow_up → re-enter work
    if status == StatusFollowUp {
        actions = []TransitionAction{TransitionActionStartWork, TransitionActionComplete}
    }

    return actions
}
```

The key change: which stages exist in the forward path now depends on the tenant's workflow config. An agency that disabled `reviewing` and `assessing` would see `submitted → approved` (or `submitted → assigned` if approval is also disabled) instead of `submitted → reviewing → assessing → approved → assigned`.

**Signature change:** The method now requires `ctx` and `tenantID` parameters. The handler already has both — it just needs to pass them through.

---

### Step 4: The `stageToAction` Mapping — Bridging Stages and Actions

The pipeline engine uses stage IDs (`"reviewing"`, `"approved"`, `"assigned"`), but the maintenance module uses action names (`"start_review"`, `"approve"`, `"assign"`). A mapping bridges them:

```go
// Maps "what stage are we entering" to "what action triggers that entry"
var stageToActionMap = map[string]TransitionAction{
    "reviewing":   TransitionActionStartReview,
    "assessing":   TransitionActionStartAssessment,
    "approved":    TransitionActionApprove,
    "assigned":    TransitionActionAssign,
    "scheduled":   TransitionActionSchedule,
    "in_progress": TransitionActionStartWork,
    "completed":   TransitionActionComplete,
}

func stageToAction(currentStage, nextStage string) TransitionAction {
    if action, ok := stageToActionMap[nextStage]; ok {
        return action
    }
    return TransitionAction(nextStage) // fallback
}
```

This mapping is specific to the maintenance module. Each module defines its own. The pipeline engine doesn't need to know about actions — it only knows stages.

---

### Step 5: Domain Guard Methods Become Thin or Removed

The individual `CanBeApproved()`, `CanBeRejected()`, etc. methods currently encode which statuses they accept. These are either removed (service layer validates via workflow config before calling domain methods) or simplified:

**Option A — Remove guards (service validates):**
```go
// The service already validated via GetAvailableTransitions before calling Approve()
// Domain method trusts the service and focuses on business logic only
func (mr *MaintenanceRequest) Approve(userID domain.ID, cost *Money) error {
    mr.ApprovedBy = &userID
    mr.ApprovedAt = timeNow()
    mr.EstimatedCost = cost
    mr.Status = StatusApproved
    // ... add communication entry, domain event
    return nil
}
```

**Option B — Delegate to workflow (domain stays self-validating):**
```go
func (mr *MaintenanceRequest) Approve(userID domain.ID, cost *Money, workflow *EffectiveWorkflow) error {
    if !canTransition(string(mr.Status), "approved", workflow) {
        return errors.New("cannot approve from current status")
    }
    // ... rest unchanged
}
```

**Recommended:** Option A. The service is already the gatekeeper. Duplicating validation in the domain adds maintenance burden without safety benefit.

---

### Step 6: The Service Switch Dispatch Stays — with Pre-Validation

The `switch req.Action` in `TransitionMaintenanceRequest` **does not go away**. Each action has different parameters (`Assign` needs `assigned_to`, `Reject` needs `reason`, `Complete` needs `completion_notes`). This is module-specific business logic.

What changes: add a pre-validation step using the workflow config.

```go
func (s *MaintenanceRequestService) TransitionMaintenanceRequest(
    ctx context.Context, requestID domain.ID, req *TransitionRequest,
    userID, tenantID domain.ID,
) (*Response, error) {
    request, _ := s.requestRepo.GetByIDWithTenant(ctx, requestID, tenantID)

    // NEW: Validate that the action is allowed by the tenant's workflow config
    available := s.GetAvailableTransitions(ctx, request.Status, tenantID)
    if !contains(available, req.Action) {
        return nil, fmt.Errorf("%w: action '%s' not available from status '%s'",
            ErrInvalidMaintenanceRequestTransition, req.Action, request.Status)
    }

    // Existing switch dispatch — UNCHANGED
    switch req.Action {
    case TransitionActionStartReview:
        request.StartReview(userID)
    case TransitionActionApprove:
        request.Approve(userID, req.EstimatedCost)
    case TransitionActionAssign:
        request.Assign(*req.AssignedTo, userID)
        if req.CreateWorkOrder { ... }
    case TransitionActionComplete:
        request.Complete(req.CompletionNotes, req.ActualCost)
    case TransitionActionPutOnHold:
        request.PutOnHold(req.Reason)
    case TransitionActionResume:
        request.Resume()
    // ... rest unchanged
    }

    s.requestRepo.Update(ctx, request)
    // ... event publishing unchanged
}
```

---

### Step 7: Handler Update — Pass `tenantID` to `GetAvailableTransitions`

The `GetAvailableTransitions` handler needs a minor change to pass `tenantID`:

```go
// Before:
transitions := h.maintenanceRequestService.GetAvailableTransitions(response.Status)

// After:
transitions := h.maintenanceRequestService.GetAvailableTransitions(
    c.Request.Context(), response.Status, tenantIDParsed,
)
```

The handler already extracts `tenantID` from the auth context — this is just threading it through.

---

### Step 8: The `GET /transitions` Response Shape Changes Slightly

**Before:**
```json
{
  "current_status": "submitted",
  "transitions": ["start_review", "start_assessment", "approve", "reject", "put_on_hold", "cancel"]
}
```

**After** (for a tenant that disabled `reviewing` and `assessing`):
```json
{
  "current_status": "submitted",
  "workflow_type": "maintenance_request",
  "transitions": ["approve", "rejected", "cancelled", "on_hold"]
}
```

`start_review` and `start_assessment` disappear from the list because those stages are disabled. The frontend already renders buttons based on this response — it automatically adapts without changes.

---

### Step 9: On-Hold / Resume — No Change

The `PutOnHold()` and `Resume()` methods store/restore `PreviousStatus`:

```go
func (mr *MaintenanceRequest) PutOnHold(reason string) error {
    // ... status validation
    mr.PreviousStatus = mr.Status            // store
    mr.Status = MaintenanceRequestStatusOnHold
    return nil
}

func (mr *MaintenanceRequest) Resume() error {
    // ... only from on_hold
    if mr.PreviousStatus != "" {
        mr.Status = mr.PreviousStatus        // restore
    } else {
        mr.Status = StatusSubmitted          // fallback
    }
    mr.PreviousStatus = ""
    return nil
}
```

This is module-specific domain logic. The pipeline engine marks `on_hold` as a `suspendable_state` (universal transition, not part of the linear stage sequence). The existing code is already correct.

---

### Step 10: `follow_up` — Special Case, Stays in the Module

`follow_up` is not a linear pipeline stage — it's a loop: `completed → follow_up → in_progress → completed`. The pipeline engine handles linear progression; this loop is module-specific business logic. It stays as a special case in the service's `GetAvailableTransitions`, outside the config-driven forward path:

```go
// After config-driven forward transition logic...
if status == StatusFollowUp {
    // Override: follow_up loops back, not handled by the linear pipeline
    actions = []TransitionAction{TransitionActionStartWork, TransitionActionComplete}
}
```

---

### Step 11: Legacy Per-Action Endpoints Remain (Deprecated)

The existing endpoints (`POST /:id/approve`, `POST /:id/reject`, etc.) already coexist with the unified `POST /:id/transition`. They stay as-is — no breaking change. They internally call the same domain methods. Over time, frontend migrates fully to the unified endpoint.

---

### Step 12: `ApprovalRequired` Logic — Stays in the Module

The conditional skip logic (`CanBeAssigned` allows direct assignment from `submitted` when `!ApprovalRequired`) is a module-specific business rule. It coexists with the pipeline:

```go
// In GetAvailableTransitions, after computing the config-driven next stage:
if next == "approved" && !request.ApprovalRequired {
    // Skip approved stage — offer assign directly
    next = nextActiveStageAfter("approved", workflow)
    actions = append(actions, stageToAction(string(status), next))
}
```

The pipeline engine owns **which stages exist**; the module owns **whether a stage can be skipped based on business context**.

---

## What Does NOT Change

| Aspect | Status |
|--------|--------|
| Domain methods (`Approve`, `Reject`, `Assign`, `Complete`, `PutOnHold`, `Resume`, etc.) | **Unchanged** — business logic stays in the domain |
| Service dispatch switch (`switch req.Action`) | **Unchanged** — action-specific validation/side effects stay |
| Domain events (`MaintenanceRequestApprovedEvent`, etc.) | **Unchanged** — same events published |
| Work order creation on assign | **Unchanged** — module-specific side effect |
| `PreviousStatus` for on-hold/resume | **Unchanged** — module-specific pattern |
| `follow_up` loop | **Unchanged** — module-specific special case |
| Legacy per-action endpoints | **Unchanged** — deprecated but not removed |
| Route registration | **Unchanged** — same routes |
| Communication log entries | **Unchanged** — added by domain methods |
| `TransitionMaintenanceRequestRequest` DTO | **Unchanged** — same action-specific fields |

## What Actually Changes

| Aspect | Before | After |
|--------|--------|-------|
| `GetAvailableTransitions()` | Hardcoded ~70-line switch | Config-driven via `WorkflowConfigService` |
| `CanBeApproved()` etc. | Hardcoded status checks in domain | Removed or simplified — service validates via workflow config |
| Available transitions | Same for all tenants | Per-tenant based on enabled/disabled stages |
| Forward transition path | Fixed: `submitted → reviewing → assessing → approved → assigned → ...` | Configurable: tenant can skip `reviewing`, `assessing`, etc. |
| `GetAvailableTransitions` signature | `(status)` | `(ctx, status, tenantID)` |
| `GET /transitions` response | No `workflow_type` field | Includes `workflow_type: "maintenance_request"` |
| New dependency | None | `WorkflowConfigService` injected into service |

---

## Files Modified

| File | Change | Effort |
|------|--------|--------|
| `internal/modules/maintenance/application/services/maintenance_request_service.go` | Replace `GetAvailableTransitions` switch; add pre-validation in `TransitionMaintenanceRequest`; add `stageToActionMap` | Medium |
| `internal/modules/maintenance/domain/maintenance_request.go` | Remove or simplify `CanBeApproved`, `CanBeRejected`, `CanBeAssigned`, `CanBeCancelled` | Small |
| `internal/modules/maintenance/presentation/handlers/maintenance_request_handler.go` | Pass `tenantID` to `GetAvailableTransitions`; add `workflow_type` to response | Small |
| `cmd/api/bootstrap/modules/maintenance.go` | Inject `WorkflowConfigService` into maintenance service | Trivial |
| Database migration | Seed `maintenance_request` workflow definition | Small |

**No changes to:** routes, domain events, DTOs, repository, on-hold/resume, work order logic, legacy endpoints.

---

## Verification

1. **Before migration:** Run existing integration tests — all pass (baseline)
2. **After Step 1-2:** All stages enabled by default — behavior identical to today, tests still pass
3. **After Step 3:** `GetAvailableTransitions` returns same results as before (all stages enabled = same output)
4. **Tenant override test:** Disable `reviewing` and `assessing` for a test tenant → verify `submitted` only shows `approve` as forward transition
5. **On-hold test:** Put a request on hold → resume → verify it returns to previous status (unchanged behavior)
6. **Follow-up test:** Complete → require follow-up → start work → complete again (loop still works)
7. **Legacy endpoint test:** `POST /:id/approve` still works (delegates to same domain method)

---

**Document Version:** 1.0
**Last Updated:** 2026-03-21
