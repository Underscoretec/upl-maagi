# Prospect Vetting Workflow (Backend)

## Prospect Status Flow (Backend Authority)

The backend defines **allowed status transitions** in `internal/modules/rental/domain/prospect.go` via `ProspectStatus.CanTransitionTo()`.

### Statuses (domain)

| Status        | Value           | Description                          |
| ------------- | --------------- | ------------------------------------ |
| prospect      | `prospect`      | Initial interest, no application yet |
| applicant     | `applicant`     | Formal application submitted         |
| in_vetting    | `in_vetting`    | Vetting workflow in progress         |
| approved      | `approved`      | Passed vetting, ready for conversion |
| renter        | `renter`        | Active lease holder                  |
| former_renter | `former_renter` | Lease ended                          |
| rejected      | `rejected`      | Failed vetting or manual reject      |

**Note:** The API and docs do **not** use a separate `application_submitted` status; after submit-application the backend sets status to **applicant**.

### Allowed transitions

- **prospect** → `applicant` (submit application), `rejected`
- **applicant** → `in_vetting`, **`approved`**, `rejected`
- **in_vetting** → **`approved`**, `rejected`
- **approved** → **`renter`** (promote to renter), `rejected`
- **renter** → `former_renter`
- **former_renter** → `prospect`
- **rejected** → `prospect`

### Approve and Promote to Renter

- **Approve** (`POST /api/v1/rental/prospects/:id/approve`) is allowed **only** when current status is **applicant** or **in_vetting**. If the prospect is still **prospect**, the backend returns **409 Conflict** with "invalid prospect status transition".
- **Promote to Renter** (convert prospect to renter) is allowed **only** when status is **approved** and the prospect does not yet have a `renter_profile_id`.

**Practical flow to get to "approved" then "renter":**

1. Create prospect → status **prospect**
2. **Submit application** (Vetting tab, required: DOB, employment status, at least one reference) → status **applicant**
3. **Approve** (or run vetting and then approve) → status **approved**
4. **Promote to Renter** → status **renter** and renter profile created

If you see `409 "invalid prospect status transition"` on approve, the prospect is not in `applicant` or `in_vetting` (most often still **prospect**). Submit an application first.

---

## Why the Vetting Tab Shows "Application submitted" With No Progress

After submitting an application, the **Vetting** tab shows:

> Application submitted. The application has been received. Progress and score will appear here once the vetting workflow runs.

**Reason:** The backend is designed so that a **vetting workflow is not created inside `SubmitApplication`**. It is supposed to be started by an **event handler** when it receives `ApplicationSubmittedEvent`. In the current codebase:

1. **Submit application**
   - `POST /rental/prospects/:id/submit-application` saves the prospect (status → `applicant`), stores personal_info, employment_info, references, etc., and adds `ApplicationSubmittedEvent` to the aggregate.
   - The prospect repository saves the prospect and writes domain events to the **transactional outbox** (not directly to NATS).

2. **Outbox → NATS**
   - A separate outbox processor reads from the outbox and publishes events to **NATS** (e.g. `rental.application.submitted`).
   - If NATS is not running at startup, event system init fails and events are not published.

3. **Missing subscriber**
   - `ProspectEventHandler.HandleApplicationSubmitted` is the handler that would:
     - Send application confirmation (optional),
     - Call `vettingService.StartAutomatedVetting(ctx, prospectID)` to create and start a vetting workflow.
   - **This handler is not registered** in `cmd/api/bootstrap/modules/rental.go` → `RegisterEventHandlers()`. Only `RenterStatusEventHandler` and `PortalInviteEventHandler` are registered there.

4. **No `StartAutomatedVetting`**
   - The handler expects a `VettingService` with `StartAutomatedVetting(ctx, prospectID)`.
   - `VettingWorkflowService` only exposes **`StartVetting(ctx, req StartVettingRequest, tenantID)`**, which needs workflow type, vetting rules, tenant ID, etc.
   - There is no adapter that implements `StartAutomatedVetting` by calling `StartVetting` with default workflow type and rules.

So no vetting workflow is created after submit, and `GET /rental/prospects/:id/vetting-status` correctly returns “no workflow” (e.g. `total_steps: 0`, `overall_score: 0`). The frontend empty state is correct for what the API returns.

---

## Intended Vetting Workflows (From Domain and Tests)

Once a workflow **is** created and started, the domain defines:

### Workflow types

- **basic** – Identity + employment
- **standard** – + credit, references
- **comprehensive** – + background, rental history
- **renewal** – Lighter checks
- **custom**

### Verification steps (examples)

- Identity verification
- Employment verification
- Income verification
- Credit check
- Background check
- Reference check
- Rental history

### After a workflow is started

- **VettingWorkflowStartedEvent** (`rental.vetting.workflow_started`) is published.
- Subscribers that **are** registered (in the rental module’s vetting event subscribers):
  - **BackgroundCheckHandler**
  - **EmploymentVerificationHandler**
  - **CreditCheckHandler**
  - **ReferenceCheckHandler**
  - **VettingSagaCoordinator**

These handlers run the actual checks and update the workflow steps. So “what vetting workflows are to be running” are these automated checks, but they only run **after** a workflow has been created and started.

---

## What Would Be Needed for Vetting to Run After Submit

Without changing product decisions, the missing pieces on the backend are:

1. **Register `ProspectEventHandler`** in `RegisterEventHandlers` (rental module) and subscribe it to `rental.application.submitted` (or equivalent), **and**
2. **Implement `StartAutomatedVetting`** (e.g. an adapter that calls `VettingWorkflowService.StartVetting` with a default workflow type such as `standard` and default `VettingRules` for the tenant), **and**
3. **NATS (and outbox processor) running** so that `ApplicationSubmittedEvent` is actually published and the handler is invoked.

There is currently **no HTTP endpoint** to “start vetting” for a prospect (e.g. no `POST .../start-vetting`). So the only way to get a workflow today is via this event-driven path once the above is in place.

---

## Frontend

The Vetting tab already reflects the API:

- If the API returns no workflow (`total_steps === 0`, `status === 'pending'`), it shows the “Application submitted” message and does not show progress or score.
- When the backend eventually creates a workflow and returns `total_steps > 0` and step/score data, the same tab will show progress and score without frontend changes.
