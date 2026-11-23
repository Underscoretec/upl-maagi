# Configurable Workflows & Regulatory Profiles — Implementation Plan

**Date:** 2026-03-21
**Status:** Active
**Source Proposals:**
- [Configurable Workflows & Regulatory Profiles](../../../proposals/agency/workflows/configurable-workflows-and-regulatory-profiles.md)
- [Migration Guide: Maintenance](../../../proposals/agency/workflows/migration-guide-maintenance.md)
- [Migration Guide: Prospect](../../../proposals/agency/workflows/migration-guide-prospect.md)

---

## Implementation Phases

### Phase 1: Foundation — WorkflowConfigService + Regulatory Profiles + Prospect Pipeline

The core shared infrastructure, database tables, seed data, and the first module migration (prospect — larger scope, proves the full pattern).

### Phase 2: Maintenance Module Migration

Wire existing maintenance module into the configurable workflow system. Maintenance already has unified transition endpoints, so this is primarily replacing `GetAvailableTransitions` with config-driven logic.

### Phase 3: Payment & Lease Workflows (Future)

Extend the pattern to financial workflows. Not detailed here — depends on Phase 1+2 learnings.

### Phase 4: Agency Settings UI (Future)

Frontend settings page for agencies to toggle optional stages. Not detailed here — depends on Phase 1+2 completion.

---

## Phase 1: Foundation + Prospect Pipeline

### 1.1 — Database Migration: Workflow Tables + Regulatory Profiles

**Migration file:** `internal/infrastructure/database/migrations/20260321000001_create_workflow_tables.sql`

Create the shared infrastructure tables:

```sql
-- tenant.workflow_definitions — platform-level workflow definitions
CREATE TABLE IF NOT EXISTS tenant.workflow_definitions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workflow_type   TEXT NOT NULL UNIQUE,
    name            TEXT NOT NULL,
    module          TEXT NOT NULL,
    version         INTEGER NOT NULL DEFAULT 1,
    config          JSONB NOT NULL,     -- { stages, universal_transitions, terminal_states, ... }
    is_active       BOOLEAN DEFAULT true,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

-- tenant.regulatory_profiles — country-level config bundles
CREATE TABLE IF NOT EXISTS tenant.regulatory_profiles (
    id              TEXT PRIMARY KEY,
    name            TEXT NOT NULL,
    region          TEXT NOT NULL,
    countries       TEXT[] NOT NULL,
    config          JSONB NOT NULL,
    is_active       BOOLEAN DEFAULT true,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_by      UUID
);

-- RLS on regulatory_profiles: all tenants read; only system tenant writes
ALTER TABLE tenant.regulatory_profiles ENABLE ROW LEVEL SECURITY;
CREATE POLICY regulatory_profiles_read ON tenant.regulatory_profiles FOR SELECT USING (true);
CREATE POLICY regulatory_profiles_write ON tenant.regulatory_profiles FOR ALL
    USING (app.current_tenant() = '00000000-0000-0000-0000-000000000001'::UUID);
```

**Tests:**
- Migration applies cleanly (Goose up)
- Migration rolls back cleanly (Goose down)
- RLS: non-system tenant can SELECT but not INSERT/UPDATE/DELETE
- RLS: system tenant can full CRUD

**Parallelization:** Can run alongside 1.2 (Go domain types).

---

### 1.2 — Shared Domain Types

**Files:**
- `internal/shared/domain/workflow.go` — Core workflow types

```go
// WorkflowDefinition — platform-level definition stored in DB
type WorkflowDefinition struct {
    ID                   ID              `json:"id"`
    WorkflowType         string          `json:"workflow_type"`
    Name                 string          `json:"name"`
    Module               string          `json:"module"`
    Version              int             `json:"version"`
    Stages               []StageConfig   `json:"stages"`
    UniversalTransitions []string        `json:"universal_transitions"`
    TerminalStates       []string        `json:"terminal_states"`
    ReopenableStates     []string        `json:"reopenable_states,omitempty"`
    SuspendableStates    []string        `json:"suspendable_states,omitempty"`
}

type StageConfig struct {
    ID       string `json:"id"`
    Required bool   `json:"required"`
    Label    string `json:"label"`
}

// TenantWorkflowOverrides — per-tenant stage toggles
type TenantWorkflowOverrides struct {
    EnabledStages map[string]bool `json:"enabled_stages"`
}

// EffectiveWorkflow — resolved workflow for a specific tenant
type EffectiveWorkflow struct {
    WorkflowType         string        `json:"workflow_type"`
    ActiveStages         []StageConfig `json:"active_stages"`
    UniversalTransitions []string      `json:"universal_transitions"`
    TerminalStates       []string      `json:"terminal_states"`
    ReopenableStates     []string      `json:"reopenable_states,omitempty"`
    SuspendableStates    []string      `json:"suspendable_states,omitempty"`
}

// RegulatoryProfile — country-level config bundle
type RegulatoryProfile struct {
    ID        string                 `json:"id"`
    Name      string                 `json:"name"`
    Region    string                 `json:"region"`
    Countries []string               `json:"countries"`
    Config    map[string]interface{} `json:"config"`
    IsActive  bool                   `json:"is_active"`
}
```

**Tests:**
- `internal/shared/domain/workflow_test.go` — Unit tests for EffectiveWorkflow resolution helpers (`NextActiveStage`, `IsTerminal`, `CanTransition`)

**Parallelization:** Can run alongside 1.1 (migration) and 1.3 (repository interface).

---

### 1.3 — Repository Interface + PostgreSQL Implementation

**Files:**
- `internal/shared/domain/interfaces.go` — Add `WorkflowDefinitionRepository` interface
- `internal/shared/infrastructure/repositories/workflow_definition_repository.go` — PostgreSQL implementation

```go
type WorkflowDefinitionRepository interface {
    GetByWorkflowType(ctx context.Context, workflowType string) (*WorkflowDefinition, error)
    List(ctx context.Context) ([]WorkflowDefinition, error)
    Create(ctx context.Context, def *WorkflowDefinition) error
    Update(ctx context.Context, def *WorkflowDefinition) error
}

type RegulatoryProfileRepository interface {
    GetByCountry(ctx context.Context, country string) (*RegulatoryProfile, error)
    GetByID(ctx context.Context, id string) (*RegulatoryProfile, error)
    List(ctx context.Context) ([]RegulatoryProfile, error)
    Create(ctx context.Context, profile *RegulatoryProfile) error
    Update(ctx context.Context, profile *RegulatoryProfile) error
}
```

**Tests:**
- Repository integration tests (testify suite, real DB via testcontainers or dev DB)
- CRUD operations on both tables
- `GetByCountry` returns correct profile for multi-country profiles

**Depends on:** 1.1 (tables must exist), 1.2 (domain types).

---

### 1.4 — WorkflowConfigService

**File:** `internal/shared/application/services/workflow_config_service.go`

Core service that resolves the effective workflow for a tenant:

```go
type WorkflowConfigService struct {
    workflowRepo    WorkflowDefinitionRepository
    regulatoryRepo  RegulatoryProfileRepository
    tenantRepo      TenantRepository  // existing — reads tenant settings
}

// ResolveWorkflow returns the effective workflow for a tenant
// Resolution order: platform definition → regulatory profile → tenant overrides
func (s *WorkflowConfigService) ResolveWorkflow(
    ctx context.Context, tenantID domain.ID, workflowType string,
) (*EffectiveWorkflow, error)

// GetWorkflowDefinition returns the raw platform definition
func (s *WorkflowConfigService) GetWorkflowDefinition(
    ctx context.Context, workflowType string,
) (*WorkflowDefinition, error)
```

**Tests:**
- `internal/shared/application/services/workflow_config_service_test.go`
- testify suite with mock repositories
- Test cases:
  - No overrides → all stages active (platform defaults)
  - Regulatory profile disables stages → reflected in effective workflow
  - Tenant overrides disable stages → reflected in effective workflow
  - Required stages cannot be disabled (forced active)
  - Tenant override takes precedence over regulatory profile
  - Unknown workflow type → error
  - Terminal states, universal transitions pass through correctly

**Depends on:** 1.2, 1.3.

---

### 1.5 — Seed Workflow Definitions (Migration)

**Migration file:** `internal/infrastructure/database/migrations/20260321000002_seed_workflow_definitions.sql`

Seeds both the `prospect_to_renter` and `maintenance_request` workflow definitions.

```sql
INSERT INTO tenant.workflow_definitions (workflow_type, name, module, version, config)
VALUES
('prospect_to_renter', 'Prospect to Renter', 'rental', 1, '{
  "stages": [
    {"id": "prospect", "required": true, "label": "prospects.status.prospect"},
    {"id": "visiting", "required": false, "label": "prospects.status.visiting"},
    {"id": "applicant", "required": true, "label": "prospects.status.applicant"},
    {"id": "in_vetting", "required": false, "label": "prospects.status.in_vetting"},
    {"id": "approved", "required": true, "label": "prospects.status.approved"},
    {"id": "lease_created", "required": false, "label": "prospects.status.lease_created"},
    {"id": "payment_received", "required": false, "label": "prospects.status.payment_received"},
    {"id": "pre_delivery", "required": false, "label": "prospects.status.pre_delivery"},
    {"id": "delivering", "required": false, "label": "prospects.status.delivering"},
    {"id": "keys_handed_over", "required": false, "label": "prospects.status.keys_handed_over"},
    {"id": "renter", "required": true, "label": "prospects.status.renter"}
  ],
  "universal_transitions": ["rejected", "closed"],
  "terminal_states": ["renter", "rejected"],
  "reopenable_states": ["closed", "rejected"]
}'::JSONB),
('maintenance_request', 'Maintenance Request', 'maintenance', 1, '{
  "stages": [
    {"id": "submitted", "required": true, "label": "maintenance.status.submitted"},
    {"id": "reviewing", "required": false, "label": "maintenance.status.reviewing"},
    {"id": "assessing", "required": false, "label": "maintenance.status.assessing"},
    {"id": "approved", "required": false, "label": "maintenance.status.approved"},
    {"id": "assigned", "required": false, "label": "maintenance.status.assigned"},
    {"id": "scheduled", "required": false, "label": "maintenance.status.scheduled"},
    {"id": "in_progress", "required": true, "label": "maintenance.status.in_progress"},
    {"id": "completed", "required": true, "label": "maintenance.status.completed"},
    {"id": "closed", "required": true, "label": "maintenance.status.closed"}
  ],
  "universal_transitions": ["rejected", "cancelled", "on_hold"],
  "suspendable_states": ["on_hold"],
  "terminal_states": ["closed", "cancelled"]
}'::JSONB)
ON CONFLICT (workflow_type) DO NOTHING;
```

**Tests:**
- Migration applies cleanly
- Both definitions queryable after migration
- Idempotent (re-run doesn't fail)

**Depends on:** 1.1.

---

### 1.6 — Seed Default Regulatory Profiles (Migration)

**Migration file:** `internal/infrastructure/database/migrations/20260321000003_seed_default_regulatory_profiles.sql`

Seeds regulatory profiles for initial countries (Canada, France, etc.):

```sql
INSERT INTO tenant.regulatory_profiles (id, name, region, countries, config)
VALUES
('north_america_default', 'North America Default', 'north_america', ARRAY['CA', 'US'], '{
  "workflows": {
    "prospect_to_renter": {
      "enabled_stages": {
        "visiting": true,
        "in_vetting": true,
        "lease_created": true,
        "payment_received": true,
        "pre_delivery": false,
        "delivering": false,
        "keys_handed_over": false
      }
    },
    "maintenance_request": {
      "enabled_stages": {
        "reviewing": true,
        "assessing": true,
        "approved": true,
        "assigned": true,
        "scheduled": true
      }
    }
  }
}'::JSONB),
('france_default', 'France (Loi ALUR)', 'europe', ARRAY['FR'], '{
  "workflows": {
    "prospect_to_renter": {
      "enabled_stages": {
        "visiting": true,
        "in_vetting": true,
        "lease_created": true,
        "payment_received": true,
        "pre_delivery": true,
        "delivering": true,
        "keys_handed_over": true
      }
    }
  }
}'::JSONB)
ON CONFLICT (id) DO NOTHING;
```

**Tests:**
- Migration applies cleanly
- Profiles queryable by country

**Parallelization:** Can run alongside 1.5.

---

### 1.7 — TenantSettings Extension

**File:** `internal/modules/tenant/domain/organization.go` (or equivalent)

Add workflow-related fields to `TenantSettings`:

```go
type TenantSettings struct {
    // ... existing fields
    RegulatoryProfile string                              `json:"regulatory_profile,omitempty"`
    Workflows         map[string]TenantWorkflowOverrides  `json:"workflows,omitempty"`
}
```

**Tests:**
- Settings serialization/deserialization with workflow overrides
- Missing `workflows` key → empty map (backward compatible)

**Parallelization:** Can run alongside 1.4-1.6.

---

### 1.8 — Prospect Domain: New Status Constants + Lifecycle Timestamps

**Files:**
- `internal/modules/rental/domain/prospect.go` — Add 7 new status constants, 3 new timestamp fields, extend `transitionStatus()` switch

**Tests:**
- `internal/modules/rental/domain/prospect_test.go` — New test cases for:
  - Transition to new statuses (visiting, lease_created, etc.)
  - Lifecycle timestamps set correctly on transition
  - Status history records new transitions

**Parallelization:** Can run alongside 1.1-1.7 (no dependency on workflow tables for domain constants).

---

### 1.9 — Prospect Database Migration: New Columns

**Migration file:** `internal/infrastructure/database/migrations/20260321000004_add_prospect_lifecycle_columns.sql`

```sql
ALTER TABLE rental.prospects
ADD COLUMN IF NOT EXISTS lease_created_at TIMESTAMPTZ,
ADD COLUMN IF NOT EXISTS payment_received_at TIMESTAMPTZ,
ADD COLUMN IF NOT EXISTS keys_handed_over_at TIMESTAMPTZ;

COMMENT ON COLUMN rental.prospects.lease_created_at IS 'When lease was created for this prospect';
COMMENT ON COLUMN rental.prospects.payment_received_at IS 'When initial payment was received';
COMMENT ON COLUMN rental.prospects.keys_handed_over_at IS 'When keys were handed over to the renter';
```

**Tests:**
- Migration applies cleanly
- Columns exist and accept TIMESTAMPTZ values
- Existing prospects unaffected (NULL values)

**Depends on:** 1.8 (domain types should be ready first for consistency, but migration itself is independent).

---

### 1.10 — Prospect Service: Unified Transition Endpoint + Config-Driven Transitions

**Files:**
- `internal/modules/rental/application/services/prospect_service.go` — Add:
  - `WorkflowConfigService` dependency
  - `TransitionProspect()` method (unified dispatch)
  - `GetAvailableTransitions()` method (config-driven)
  - `prospectStageToActionMap` mapping

**Tests:**
- `internal/modules/rental/application/services/prospect_service_test.go` — testify suite:
  - `TestProspectService_TransitionProspect_SubmitApplication` — existing behavior via unified endpoint
  - `TestProspectService_TransitionProspect_NewStages` — visiting, lease_created, etc.
  - `TestProspectService_GetAvailableTransitions_AllStagesEnabled` — matches hardcoded behavior
  - `TestProspectService_GetAvailableTransitions_StagesDisabled` — skips disabled stages
  - `TestProspectService_TransitionProspect_InvalidAction` — rejected with error
  - `TestProspectService_TransitionProspect_UniversalTransitions` — reject/close from any non-terminal state

**Depends on:** 1.2, 1.3, 1.4, 1.8.

---

### 1.11 — Prospect Handler + Routes: Unified Transition Endpoint

**Files:**
- `internal/modules/rental/presentation/handlers/prospect_handler.go` — Add:
  - `TransitionProspect` handler
  - `GetAvailableTransitions` handler
- `internal/modules/rental/presentation/routes/rental_routes.go` — Register new routes

**Tests:**
- Handler unit tests with mock service
- Route integration tests verifying endpoint registration

**Depends on:** 1.10.

---

### 1.12 — Prospect Domain Events: New Stages

**File:** `internal/modules/rental/domain/events.go`

Add events for cross-module stages:
- `LeaseCreatedForProspectEvent`
- `PaymentReceivedForProspectEvent`
- `KeysHandedOverEvent`

**Tests:**
- Event creation and serialization tests

**Parallelization:** Can run alongside 1.10-1.11.

---

### 1.13 — Bootstrap Wiring

**File:** `cmd/api/bootstrap/modules/rental.go`

Inject `WorkflowConfigService` into `ProspectService` during the 4-phase bootstrap.

**Tests:**
- Application starts without errors
- Prospect transition endpoint callable end-to-end

**Depends on:** 1.10, 1.11.

---

### 1.14 — Platform Admin API: Regulatory Profile Management

**Files:**
- `internal/modules/tenant/presentation/handlers/regulatory_profile_handler.go` — CRUD handlers
- `internal/modules/tenant/presentation/routes/tenant_routes.go` — Register under `/api/v1/tenants/regulatory-profiles/`

Endpoints:
- `GET /api/v1/tenants/regulatory-profiles` — List all profiles (SystemAdminOnly)
- `GET /api/v1/tenants/regulatory-profiles/:id` — Get profile
- `PUT /api/v1/tenants/regulatory-profiles/:id` — Update profile
- `POST /api/v1/tenants/regulatory-profiles` — Create profile

**Tests:**
- Handler tests with mock repository
- Authorization: non-system-admin gets 403
- CRUD operations return correct responses

**Parallelization:** Can run alongside 1.10-1.13.

---

### 1.15 — Frontend: Prospect i18n Keys

**Files:**
- `frontend/maagi-ui/src/locales/enhanced/en/prospects.json` — Add status, action, timeline keys for 7 new stages
- `frontend/maagi-ui/src/locales/enhanced/fr/prospects.json` — French translations

**Parallelization:** Can run alongside all backend tasks.

---

### 1.16 — Frontend: `prospectApi.ts` Updates

**File:** `frontend/maagi-ui/src/services/prospectApi.ts`

Add:
- `advanceProspect(id, data)` — calls `POST /:id/transition`
- `getAvailableTransitions(id)` — calls `GET /:id/transitions`

**Depends on:** 1.11 (backend endpoints exist).

---

### 1.17 — Frontend: `useWorkflow` Composable

**File:** `frontend/maagi-ui/src/composables/useWorkflow.ts`

Config-driven composable replacing hardcoded button visibility:

```typescript
export function useWorkflow(workflowType: string) {
    // Fetches workflow config for current tenant
    // Provides: nextStage(), canAdvance(), isTerminal(), loadWorkflow()
}
```

**Tests:**
- Vitest unit tests for composable logic

**Depends on:** 1.16.

---

### 1.18 — Frontend: Update ProspectDetailView + ProspectListView

**Files:**
- `frontend/maagi-ui/src/features/prospects/views/ProspectDetailView.vue`
- `frontend/maagi-ui/src/features/prospects/views/ProspectListView.vue`

Replace hardcoded `canSubmitApplication`, `canStartVetting`, etc. with `useWorkflow`-driven rendering.

**Tests:**
- Vitest component tests
- E2E: Playwright test for prospect workflow traversal

**Depends on:** 1.15, 1.17.

---

## Phase 2: Maintenance Module Migration

### 2.1 — Replace `GetAvailableTransitions` with Config-Driven Logic

**File:** `internal/modules/maintenance/application/services/maintenance_request_service.go`

Replace the ~70-line switch statement with `WorkflowConfigService.ResolveWorkflow()` + `nextActiveStage()`.

Add:
- `stageToActionMap` for maintenance
- Pre-validation in `TransitionMaintenanceRequest`

**Tests:**
- `TestMaintenanceService_GetAvailableTransitions_ConfigDriven` — same output as hardcoded (all stages enabled)
- `TestMaintenanceService_GetAvailableTransitions_StagesDisabled` — skips disabled stages
- `TestMaintenanceService_TransitionPreValidation` — invalid action rejected
- Existing tests continue to pass (regression)

**Depends on:** Phase 1 (1.1-1.5 at minimum).

---

### 2.2 — Simplify Domain Guard Methods

**File:** `internal/modules/maintenance/domain/maintenance_request.go`

Remove or simplify `CanBeApproved()`, `CanBeRejected()`, `CanBeAssigned()`, `CanBeCancelled()` — service now validates via workflow config.

**Tests:**
- Existing domain tests still pass
- Guard methods no longer block valid transitions

---

### 2.3 — Handler Update: Pass `tenantID` to `GetAvailableTransitions`

**File:** `internal/modules/maintenance/presentation/handlers/maintenance_request_handler.go`

Thread `tenantID` through to the config-driven `GetAvailableTransitions`.

Add `workflow_type` to the transitions response.

**Tests:**
- Handler test with mock service
- Response includes `workflow_type: "maintenance_request"`

---

### 2.4 — Bootstrap Wiring

**File:** `cmd/api/bootstrap/modules/maintenance.go`

Inject `WorkflowConfigService` into `MaintenanceRequestService`.

**Tests:**
- Application starts without errors
- Maintenance transitions endpoint callable end-to-end

---

### 2.5 — Verification

Full regression test suite:
- All existing maintenance tests pass
- On-hold/resume still works (module-specific, not config-driven)
- Follow-up loop still works
- Legacy per-action endpoints still work
- Tenant override: disable `reviewing` + `assessing` → verify forward transitions skip them

---

## Parallelization Strategy

### Phase 1 Parallelization Graph

```
1.1 (migration) ──┬──→ 1.3 (repository) ──→ 1.4 (service) ──→ 1.10 (prospect svc) ──→ 1.11 (handler) ──→ 1.13 (bootstrap)
                   │                                              ↑
1.2 (domain types)─┤                                              │
                   │                                              │
1.5 (seed wf) ────┘                                              │
1.6 (seed reg) ───────────────────────────────────────────────────┘
1.7 (tenant settings) ────────────────────────────────────────────┘
1.8 (prospect domain) ────────────────→ 1.10
1.9 (prospect migration) ─────────────────────────────────────────→ (deploy)
1.12 (events) ────────────────────────────────────────────────────→ (independent)
1.14 (admin API) ─────────────────────────────────────────────────→ (independent)
1.15 (i18n) ──────────────────────────────────────────────────────→ 1.18 (frontend views)
1.16 (prospectApi) ───→ 1.17 (useWorkflow) ───→ 1.18 (frontend views)
```

**Parallel agent groups:**

| Group | Tasks | Can Run Simultaneously |
|-------|-------|----------------------|
| A | 1.1, 1.2, 1.8, 1.15 | Yes — no dependencies between them |
| B | 1.3, 1.5, 1.6, 1.7, 1.9, 1.12 | Yes — depend only on Group A |
| C | 1.4, 1.10, 1.14, 1.16 | Partial — 1.4 needs 1.2+1.3; 1.10 needs 1.4+1.8 |
| D | 1.11, 1.13, 1.17 | After C |
| E | 1.18 | After D + 1.15 |

### Phase 2 Parallelization

Phase 2 tasks (2.1-2.4) are mostly sequential within the maintenance module but can overlap:
- 2.1 + 2.2 can run in parallel (service vs domain changes)
- 2.3 depends on 2.1
- 2.4 depends on 2.1 + 2.3

---

## Migration Script Naming

All migrations follow the Goose timestamp convention (`YYYYMMDDHHmmss`):

| Migration | Filename |
|-----------|----------|
| Workflow tables + regulatory profiles | `20260321000001_create_workflow_tables.sql` |
| Seed workflow definitions | `20260321000002_seed_workflow_definitions.sql` |
| Seed regulatory profiles | `20260321000003_seed_default_regulatory_profiles.sql` |
| Prospect lifecycle columns | `20260321000004_add_prospect_lifecycle_columns.sql` |

All migrations must include `-- +goose Down` sections for rollback.

---

## Test Requirements

### Backend Tests

| Layer | Pattern | Location |
|-------|---------|----------|
| Domain unit tests | testify assertions | `*_test.go` alongside source |
| Service tests | testify suite + mock repos | `*_service_test.go` |
| Repository integration tests | testify suite + real DB | `*_repository_test.go` |
| Handler tests | httptest + mock service | `*_handler_test.go` |
| Migration tests | Goose up/down verification | Part of `migrations_test.go` |

### Frontend Tests

| Layer | Tool | Location |
|-------|------|----------|
| Composable unit tests | Vitest | `src/composables/__tests__/` |
| Component tests | Vitest + vue-test-utils | `src/features/prospects/__tests__/` |
| E2E tests | Playwright | `tests/e2e/` |

### Minimum Coverage

- All new service methods have at least 3 test cases (happy path, error, edge case)
- All new domain types have serialization tests
- All new API endpoints have handler tests
- Frontend composables have unit tests
- i18n keys validated (exist in both en/fr)

---

## Risk Mitigation

| Risk | Mitigation |
|------|-----------|
| Breaking existing prospect behavior | All stages default to enabled — identical behavior until tenant customizes |
| Migration failure on production | All migrations use `IF NOT EXISTS` / `IF EXISTS`; include `-- +goose Down` |
| Regulatory profile misconfiguration | Required stages cannot be disabled; validation in `WorkflowConfigService` |
| Frontend regression | Existing per-action endpoints stay; new unified endpoint is additive |
| Stranded entities at disabled stages | Forward exit: entities can advance to next active stage; warning on save |

---

**Document Version:** 1.0
**Last Updated:** 2026-03-21
