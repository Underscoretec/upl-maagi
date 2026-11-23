# Workflow Engine Architecture

> **Status**: Production
> **Last Updated**: 2026-03-22
> **Module**: `internal/shared/domain/` (cross-cutting)

## 1. Overview

MAAGI implements a **configurable, multi-tenant workflow engine** that drives business process pipelines across the platform. The engine provides a single source of truth for workflow definitions while allowing three layers of customization: platform-level definitions, regional regulatory profiles, and per-tenant overrides.

### Design Goals

- **Configurable**: Platform admins define stages, transitions, and terminal states — no code changes required
- **Multi-tenant**: Each tenant can enable/disable optional stages without affecting other tenants
- **Regulatory-aware**: Country-specific profiles enforce regional compliance requirements
- **Backwards-compatible**: Modules that pre-date the engine retain hardcoded fallback logic
- **Resilient**: Graceful degradation when optional layers (regulatory, tenant) are unavailable

### Workflows Currently Managed

| Workflow Type | Module | Stages | Description |
|---|---|---|---|
| `prospect_to_renter` | rental | 11 | Prospect pipeline from inquiry to key handover |
| `lease_lifecycle` | rental | 6 | Lease from draft through termination/renewal |
| `maintenance_request` | maintenance | 9 | Work order from submission to closure |
| `owner_account_payout` | financial | 5 | Owner payout processing |
| `renter_account_settlement` | financial | 8 | Renter account settlement at lease end |

---

## 2. Domain Model

### Core Types

```
internal/shared/domain/workflow.go
```

```go
type WorkflowDefinition struct {
    ID                   ID
    WorkflowType         string            // Unique key (e.g., "prospect_to_renter")
    Name                 string            // Display name
    Module               string            // Owning DDD module
    Version              int               // Bumped on structural changes
    Stages               []StageConfig     // Ordered pipeline stages
    UniversalTransitions []string          // Exits from any non-terminal state
    TerminalStates       []string          // No further transitions allowed
    ReopenableStates     []string          // Can revert to earlier stages
    SuspendableStates    []string          // Can be paused (e.g., on_hold)
    IsActive             bool              // Soft-delete flag
    CreatedAt            time.Time
    UpdatedAt            time.Time
}

type StageConfig struct {
    ID       string   // Machine-readable identifier (e.g., "in_vetting")
    Required bool     // Cannot be disabled by tenant overrides
    Label    string   // i18n key path (e.g., "prospects.status.in_vetting")
}
```

### Tenant Customization Types

```go
type TenantWorkflowOverrides struct {
    EnabledStages map[string]bool  // true/false per optional stage
}

type RegulatoryProfile struct {
    ID        string                    // Stable slug (e.g., "france_default")
    Name      string
    Region    string
    Countries []string                  // ISO 3166-1 alpha-2
    Config    RegulatoryProfileConfig
    IsActive  bool
}

type RegulatoryProfileConfig struct {
    Workflows map[string]TenantWorkflowOverrides
}
```

### Effective Workflow (Resolved Output)

```go
type EffectiveWorkflow struct {
    WorkflowType         string
    ActiveStages         []StageConfig   // After overrides applied
    UniversalTransitions []string
    TerminalStates       []string
    ReopenableStates     []string
    SuspendableStates    []string
}
```

**Key methods on `EffectiveWorkflow`:**

| Method | Description |
|---|---|
| `NextActiveStage(current)` | Returns the next enabled stage, skipping disabled ones |
| `IsTerminal(stageID)` | Checks if a state is final (no outbound transitions) |
| `IsUniversalTransition(target)` | Validates exit transitions (reject, cancel) |
| `CanTransition(current, target)` | Full transition legality check |
| `IsReopenable(stageID)` | Whether a terminal state can be reopened |
| `IsSuspendable(stageID)` | Whether a state supports pause/resume |

---

## 3. Three-Layer Resolution Hierarchy

Workflow resolution follows a strict override chain:

```
┌─────────────────────────────────────────────────┐
│              Platform Definition                 │  Source of truth
│  (tenant.workflow_definitions table)             │  All stages, transitions
├─────────────────────────────────────────────────┤
│         Regulatory Profile Overrides             │  By tenant's country
│  (tenant.regulatory_profiles table)              │  Enforces compliance
├─────────────────────────────────────────────────┤
│          Tenant-Specific Overrides               │  Per-tenant settings
│  (tenant.settings.Workflows JSONB)               │  Agency customization
└─────────────────────────────────────────────────┘
```

### Resolution Rules

1. Start with the platform definition (all stages)
2. Apply regulatory profile overrides (if tenant's country matches a profile)
3. Apply tenant-specific overrides (highest priority)
4. **Required stages are ALWAYS included** — overrides cannot disable them
5. Optional stages default to enabled if no override entry exists

### Graceful Degradation

| Failure | Behavior |
|---|---|
| Tenant provider is nil | Platform definition only (no overrides) |
| Country lookup fails | Skip regulatory layer, apply tenant overrides |
| Regulatory profile not found | Skip to tenant layer |
| Tenant overrides not set | Use platform definition + regulatory profile |

---

## 4. Architecture Diagram

```
                           ┌──────────────────────┐
                           │    System Admin UI    │
                           │  (WorkflowDefinitions │
                           │      View.vue)        │
                           └──────────┬───────────┘
                                      │ CRUD
                           ┌──────────▼───────────┐
                           │  AdminWorkflowHandler │
                           │  /admin/workflow-     │
                           │   definitions         │
                           └──────────┬───────────┘
                                      │
┌──────────────────┐       ┌──────────▼───────────┐       ┌──────────────────┐
│  Tenant Admin UI │       │  WorkflowDefinition  │       │   Database        │
│ (WorkflowSettings│       │     Repository       │◄─────►│ tenant.workflow_  │
│    View.vue)     │       │                      │       │  definitions      │
└────────┬─────────┘       └──────────▲───────────┘       │ tenant.regulatory │
         │                            │                    │  _profiles        │
         │ GET effective              │                    │ tenant.settings   │
         │ PUT overrides              │                    │  .Workflows       │
┌────────▼─────────┐       ┌──────────┴───────────┐       └──────────────────┘
│ WorkflowConfig   │       │  WorkflowConfig      │
│   Handler        ├──────►│    Service            │
│ /workflows/      │       │                      │
│  :type/effective │       │ ResolveWorkflow()    │
└──────────────────┘       │ GetDefinition()      │
                           │ SaveOverrides()      │
                           └──────────┬───────────┘
                                      │
               ┌──────────────────────┼──────────────────────┐
               │                      │                      │
    ┌──────────▼──────┐    ┌──────────▼──────┐    ┌──────────▼──────┐
    │ ProspectService │    │ Maintenance     │    │ LeaseService    │
    │                 │    │ RequestService  │    │                 │
    │ GetAvailable    │    │                 │    │ Uses resolved   │
    │  Transitions()  │    │ Config-driven   │    │ workflow for    │
    │                 │    │ OR hardcoded    │    │ state machine   │
    │ Forward/        │    │ fallback        │    │                 │
    │ Universal/      │    │                 │    │                 │
    │ Reopen actions  │    │                 │    │                 │
    └─────────────────┘    └─────────────────┘    └─────────────────┘
```

---

## 5. Transition Validation Rules

### Forward Transitions

- Only to the **immediate next active stage** in the ordered pipeline
- Disabled optional stages are **skipped** (e.g., if `visiting` is disabled, `prospect` transitions directly to `applicant`)
- Returns empty string if no next stage exists (already at last stage)

### Universal Transitions

- Available from **any non-terminal state** without explicit per-stage configuration
- NOT available from terminal states
- Defined once on the workflow definition, applied universally
- Examples: `rejected`, `cancelled`, `on_hold`

### Terminal States

- **No outbound transitions** — the workflow is complete
- Examples: `renter` (prospect pipeline), `closed` (maintenance), `settled` (account settlement)
- Cannot be modified by tenant overrides

### Reopenable States

- A subset of terminal states that can be **reverted** to restart the workflow
- Use case: A rejected prospect can be reconsidered
- Examples: `rejected`, `closed`

### Suspendable States

- States that support a **pause/resume** cycle
- The entity remains in the same stage but with a suspended flag
- Examples: `on_hold` in maintenance workflows

### Transition Matrix Example (Prospect Pipeline)

```
FROM \ TO          → visiting  applicant  in_vetting  approved  ...  renter  rejected  closed
prospect           ✓(forward)                                                ✓(univ)   ✓(univ)
visiting                      ✓(forward)                                     ✓(univ)   ✓(univ)
applicant                                ✓(forward)                          ✓(univ)   ✓(univ)
in_vetting                                           ✓(forward)              ✓(univ)   ✓(univ)
...
renter             —(terminal)                                               —         —
rejected           ✓(reopen)                                                 —         —
```

---

## 6. Database Schema

### `tenant.workflow_definitions`

```sql
CREATE TABLE IF NOT EXISTS tenant.workflow_definitions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workflow_type   TEXT UNIQUE NOT NULL,
    name            TEXT NOT NULL,
    module          TEXT NOT NULL,
    version         INTEGER NOT NULL DEFAULT 1,
    config          JSONB NOT NULL DEFAULT '{}',
    is_active       BOOLEAN NOT NULL DEFAULT true,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_workflow_definitions_module ON tenant.workflow_definitions(module);
```

The `config` JSONB column stores:

```json
{
  "stages": [
    { "id": "submitted", "required": true, "label": "maintenance.status.submitted" },
    { "id": "reviewing", "required": false, "label": "maintenance.status.reviewing" }
  ],
  "universal_transitions": ["rejected", "cancelled", "on_hold"],
  "terminal_states": ["closed", "cancelled"],
  "reopenable_states": ["closed"],
  "suspendable_states": ["on_hold"]
}
```

### `tenant.regulatory_profiles`

```sql
CREATE TABLE IF NOT EXISTS tenant.regulatory_profiles (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL,
    region      TEXT NOT NULL,
    countries   TEXT[] NOT NULL DEFAULT '{}',
    config      JSONB NOT NULL DEFAULT '{}',
    is_active   BOOLEAN NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ DEFAULT NOW(),
    updated_at  TIMESTAMPTZ DEFAULT NOW(),
    updated_by  UUID
);
CREATE INDEX idx_regulatory_profiles_region ON tenant.regulatory_profiles(region);
```

**Row-Level Security (RLS):**
- All authenticated users can **read** regulatory profiles
- Only the **system tenant** (`00000000-0000-0000-0000-000000000001`) can **write**

### Tenant Settings (Embedded JSONB)

Tenant-specific overrides are stored within the tenant record's `settings` JSONB field:

```json
{
  "workflows": {
    "prospect_to_renter": {
      "enabled_stages": {
        "visiting": false,
        "in_vetting": true,
        "pre_delivery": false
      }
    },
    "maintenance_request": {
      "enabled_stages": {
        "reviewing": false,
        "assessing": false
      }
    }
  }
}
```

---

## 7. API Endpoints

### Tenant-Facing (Workflow Configuration)

| Method | Path | Description | Auth |
|---|---|---|---|
| `GET` | `/api/v1/workflows` | List active workflow definitions | Tenant user |
| `GET` | `/api/v1/workflows/:workflowType/effective` | Get resolved effective workflow for tenant | Tenant user |
| `PUT` | `/api/v1/workflows/:workflowType/overrides` | Save tenant stage overrides | Tenant admin |

### System Admin (Workflow Definition Management)

| Method | Path | Description | Auth |
|---|---|---|---|
| `GET` | `/api/v1/admin/workflow-definitions` | List all definitions (including inactive) | System admin |
| `GET` | `/api/v1/admin/workflow-definitions/:id` | Get definition by UUID | System admin |
| `POST` | `/api/v1/admin/workflow-definitions` | Create new workflow definition | System admin |
| `PUT` | `/api/v1/admin/workflow-definitions/:id` | Update definition (bumps version) | System admin |
| `DELETE` | `/api/v1/admin/workflow-definitions/:id` | Soft-delete (sets `is_active=false`) | System admin |

---

## 8. Module Integration

### Pattern: Optional Service Injection

Modules receive `WorkflowConfigService` optionally. If nil, they fall back to hardcoded logic. This enables gradual adoption.

```go
type MaintenanceRequestService struct {
    workflowService *sharedServices.WorkflowConfigService  // Optional
}

func (s *MaintenanceRequestService) GetAvailableTransitions(ctx, tenantID, status) {
    if s.workflowService != nil {
        return s.computeConfigDrivenTransitions(ctx, tenantID, status)
    }
    return s.hardcodedTransitions(status)  // Legacy fallback
}
```

### Prospect Module (rental)

- **Fully integrated** with the workflow engine
- `GetAvailableTransitions()` resolves the effective workflow and computes three action categories:
  - **Forward**: Next enabled stage mapped to a domain action
  - **Universal**: Reject/close from any non-terminal state
  - **Reopen**: Available when in a reopenable terminal state

### Maintenance Module

- **Dual-mode**: Config-driven or hardcoded fallback
- Stage-to-action mapping translates generic stages to domain-specific actions (e.g., `assessing` → `approve`, `assigned` → `start_work`)
- Hardcoded fallback preserves pre-engine behavior

### Lease Module (rental)

- **Integrated** — uses `ResolveWorkflow(ctx, tenantID, "lease_lifecycle")` for state validation

### Self-Contained Workflows (Not Using the Engine)

Two modules maintain their own workflow state machines that are separate from the configurable engine:

| Workflow | Module | Reason |
|---|---|---|
| **VettingWorkflow** | rental | Complex scoring, verification steps, retry logic, manual review — too specialized for the generic engine |
| **PaymentWorkflow** | financial | Infrastructure-level state machine with timeouts, retries, expiry, priority — operational rather than business-process |

These may be migrated to the configurable engine in the future if their complexity can be abstracted.

---

## 9. Frontend Architecture

### Service Layer

| Service | Path | Purpose |
|---|---|---|
| `workflowConfigApi.ts` | `src/services/` | Tenant-facing workflow config API |
| `adminWorkflowApi.ts` | `src/services/` | System admin CRUD API |

### Views

| View | Path | Role | Purpose |
|---|---|---|---|
| `WorkflowSettingsView.vue` | `src/views/` | Agency admin | Toggle optional stages per workflow |
| `WorkflowSettingsCard.vue` | `src/components/configuration/` | Agency admin | Dashboard card linking to settings |
| `WorkflowDefinitionsView.vue` | `src/features/admin/views/` | System admin | CRUD workflow definitions |

### i18n Strategy

Stage labels store i18n key paths (e.g., `prospects.status.in_vetting`). The frontend resolves them:

```vue
<!-- Tenant settings view -->
{{ t(stage.label, stage.label) }}

<!-- Admin view uses resolveLabel() helper -->
{{ resolveLabel(stage.label) }}
```

Translation files per module:
- `locales/enhanced/{lang}/prospects.json` → `prospects.status.*`
- `locales/enhanced/{lang}/leases.json` → `leases.status.*`
- `locales/enhanced/{lang}/maintenance.json` → `maintenance.status.*`
- `locales/enhanced/{lang}/accounts.json` → `accounts.status.*`

Workflow type names and module names are translated via:
- `locales/enhanced/{lang}/admin.json` → `admin.workflowDefinitions.types.*`
- `locales/enhanced/{lang}/admin.json` → `admin.workflowDefinitions.modules.*`

---

## 10. Testing

### Backend Tests

| Test File | Coverage |
|---|---|
| `internal/shared/domain/workflow_test.go` | Resolution rules, transitions, terminal/reopen/suspend checks |
| `internal/shared/infrastructure/repositories/workflow_repositories_test.go` | CRUD operations, JSONB persistence |

### Frontend E2E Tests (Playwright)

| Test File | Coverage |
|---|---|
| `tests/e2e/agency/workflow-settings.spec.ts` | Stage toggle UI, save/load overrides |
| `tests/e2e/agency/prospect-workflow-transitions.spec.ts` | Prospect pipeline transitions |
| `tests/e2e/agency/maintenance-workflow.spec.ts` | Maintenance request lifecycle |
| `tests/e2e/agency/lease-workflow-transitions.spec.ts` | Lease status transitions |

---

## 11. Seeded Workflow Definitions

### prospect_to_renter (Rental)

| # | Stage ID | Required | Label Key |
|---|---|---|---|
| 1 | prospect | **Yes** | `prospects.status.prospect` |
| 2 | visiting | No | `prospects.status.visiting` |
| 3 | applicant | **Yes** | `prospects.status.applicant` |
| 4 | in_vetting | No | `prospects.status.in_vetting` |
| 5 | approved | **Yes** | `prospects.status.approved` |
| 6 | lease_created | No | `prospects.status.lease_created` |
| 7 | payment_received | No | `prospects.status.payment_received` |
| 8 | pre_delivery | No | `prospects.status.pre_delivery` |
| 9 | delivering | No | `prospects.status.delivering` |
| 10 | keys_handed_over | No | `prospects.status.keys_handed_over` |
| 11 | renter | **Yes** | `prospects.status.renter` |

- **Universal transitions**: rejected, closed
- **Terminal states**: renter, rejected
- **Reopenable states**: closed, rejected

### lease_lifecycle (Rental)

| # | Stage ID | Required | Label Key |
|---|---|---|---|
| 1 | draft | **Yes** | `leases.status.draft` |
| 2 | pending | No | `leases.status.pending` |
| 3 | active | **Yes** | `leases.status.active` |
| 4 | expired | No | `leases.status.expired` |
| 5 | terminated | No | `leases.status.terminated` |
| 6 | renewed | No | `leases.status.renewed` |

### maintenance_request (Maintenance)

| # | Stage ID | Required | Label Key |
|---|---|---|---|
| 1 | submitted | **Yes** | `maintenance.status.submitted` |
| 2 | reviewing | No | `maintenance.status.reviewing` |
| 3 | assessing | No | `maintenance.status.assessing` |
| 4 | approved | No | `maintenance.status.approved` |
| 5 | assigned | No | `maintenance.status.assigned` |
| 6 | scheduled | No | `maintenance.status.scheduled` |
| 7 | in_progress | **Yes** | `maintenance.status.in_progress` |
| 8 | completed | **Yes** | `maintenance.status.completed` |
| 9 | closed | **Yes** | `maintenance.status.closed` |

- **Universal transitions**: rejected, cancelled, on_hold
- **Terminal states**: closed, cancelled
- **Suspendable states**: on_hold

### owner_account_payout (Financial)

| # | Stage ID | Required | Label Key |
|---|---|---|---|
| 1 | active | **Yes** | `accounts.status.active` |
| 2 | pending_payout | **Yes** | `accounts.status.pending_payout` |
| 3 | payout_processing | **Yes** | `accounts.status.payout_processing` |
| 4 | overpaid | No | `accounts.status.overpaid` |
| 5 | closed | **Yes** | `accounts.status.closed` |

### renter_account_settlement (Financial)

| # | Stage ID | Required | Label Key |
|---|---|---|---|
| 1 | current | **Yes** | `accounts.status.current` |
| 2 | in_arrears | No | `accounts.status.in_arrears` |
| 3 | settling | **Yes** | `accounts.status.settling` |
| 4 | awaiting_payment | No | `accounts.status.awaiting_payment` |
| 5 | awaiting_refund | No | `accounts.status.awaiting_refund` |
| 6 | in_collections | No | `accounts.status.in_collections` |
| 7 | settled | **Yes** | `accounts.status.settled` |
| 8 | written_off | No | `accounts.status.written_off` |

---

## 12. Future Expansion

### Short-Term Enhancements

#### Conditional Transitions
Currently, transitions are purely position-based (next active stage). Future enhancement: define guard conditions on transitions based on entity state.

```go
type TransitionRule struct {
    From      string
    To        string
    Condition string   // Expression (e.g., "entity.score >= 80")
    Action    string   // Side effect (e.g., "send_notification")
}
```

#### Parallel Stages
Some business processes have stages that can execute concurrently (e.g., background check AND credit check during vetting). The current model assumes a linear pipeline.

```go
type StageConfig struct {
    ID         string
    Required   bool
    Label      string
    ParallelOf string   // Groups stages that execute concurrently
}
```

#### SLA / Timeout Configuration
Define maximum time allowed in each stage before escalation.

```go
type StageConfig struct {
    // ... existing fields
    MaxDuration   time.Duration   // SLA for this stage
    EscalationTo  string          // Target stage or user on timeout
}
```

### Medium-Term Enhancements

#### Workflow Instance Tracking
Currently, entities (prospects, leases, maintenance requests) track their own status. A dedicated `workflow_instances` table would provide:
- Full audit trail of all transitions
- Time-in-stage metrics
- Bottleneck identification
- Cross-workflow analytics

```go
type WorkflowInstance struct {
    ID              ID
    WorkflowType    string
    EntityID        ID
    EntityType      string
    TenantID        ID
    CurrentStage    string
    History         []TransitionRecord
    StartedAt       time.Time
    CompletedAt     *time.Time
}

type TransitionRecord struct {
    From       string
    To         string
    Actor      ID
    Reason     string
    Timestamp  time.Time
    Metadata   map[string]interface{}
}
```

#### Webhooks on Transitions
Allow tenants to register HTTP webhooks triggered on specific transitions.

```go
type WebhookTrigger struct {
    WorkflowType string
    FromStage    string   // "*" for any
    ToStage      string
    URL          string
    Headers      map[string]string
}
```

#### Approval Gates
Some transitions require explicit approval from designated users before proceeding.

```go
type StageConfig struct {
    // ... existing fields
    RequiresApproval  bool
    ApproverRoles     []string   // Roles that can approve
    MinApprovals      int        // Quorum
}
```

### Long-Term Vision

#### Visual Workflow Builder
A drag-and-drop UI for system admins to design workflow pipelines, replacing the current form-based editor.

#### Migrate Self-Contained Workflows
The vetting and payment workflows currently use their own state machines. Long-term, evaluate abstracting their patterns into the configurable engine:
- Vetting: Scoring steps, parallel verification, retry logic
- Payment: Timeouts, retry with backoff, priority queuing

#### Cross-Workflow Orchestration
Some business processes span multiple workflows (e.g., prospect approval triggers lease creation which triggers account setup). A saga/orchestration layer would coordinate cross-workflow handoffs.

```
prospect_to_renter [renter] ──triggers──► lease_lifecycle [draft]
lease_lifecycle [active]    ──triggers──► renter_account_settlement [current]
lease_lifecycle [terminated]──triggers──► renter_account_settlement [settling]
```

#### Workflow Versioning and Migration
When a workflow definition changes, existing in-flight instances need a migration strategy:
- **Pin version**: Instances continue on the version they started with
- **Migrate forward**: Apply new definition to in-flight instances where safe
- **Hybrid**: Allow manual migration by admins

---

## 13. Key Files Reference

| Purpose | Path |
|---|---|
| Domain types | `internal/shared/domain/workflow.go` |
| Repository interfaces | `internal/shared/domain/interfaces.go` |
| Domain tests | `internal/shared/domain/workflow_test.go` |
| PostgreSQL repository | `internal/shared/infrastructure/repositories/postgres_workflow_definition_repository.go` |
| Repository tests | `internal/shared/infrastructure/repositories/workflow_repositories_test.go` |
| Application service | `internal/shared/application/services/workflow_config_service.go` |
| Tenant settings provider | `internal/modules/tenant/infrastructure/workflow_settings_provider.go` |
| Config handler (tenant) | `internal/shared/presentation/handlers/workflow_config_handler.go` |
| Admin handler (sysadmin) | `internal/shared/presentation/handlers/admin_workflow_handler.go` |
| Route registration | `internal/shared/presentation/routes/workflow_routes.go` |
| Schema migration | `internal/infrastructure/database/migrations/20260321000001_create_workflow_tables.sql` |
| Seed: prospect + maintenance | `internal/infrastructure/database/migrations/20260321000002_seed_workflow_definitions.sql` |
| Seed: lease lifecycle | `internal/infrastructure/database/migrations/20260321000007_seed_lease_workflow_definition.sql` |
| Seed: financial settlements | `internal/infrastructure/database/migrations/20260321000008_seed_settlement_workflow_definitions.sql` |
| Frontend: tenant config API | `frontend/maagi-ui/src/services/workflowConfigApi.ts` |
| Frontend: admin API | `frontend/maagi-ui/src/services/adminWorkflowApi.ts` |
| Frontend: tenant settings UI | `frontend/maagi-ui/src/views/WorkflowSettingsView.vue` |
| Frontend: admin definitions UI | `frontend/maagi-ui/src/features/admin/views/WorkflowDefinitionsView.vue` |
| Frontend: dashboard card | `frontend/maagi-ui/src/components/configuration/WorkflowSettingsCard.vue` |
| OpenAPI spec | `docs/api/openapi.yaml` |
| Prospect integration | `internal/modules/rental/application/services/prospect_service.go` |
| Maintenance integration | `internal/modules/maintenance/application/services/maintenance_request_service.go` |
| Lease integration | `internal/modules/rental/application/services/lease_service.go` |
| Vetting workflow (standalone) | `internal/modules/rental/domain/vetting_workflow.go` |
| Payment workflow (standalone) | `internal/modules/financial/domain/workflow.go` |
