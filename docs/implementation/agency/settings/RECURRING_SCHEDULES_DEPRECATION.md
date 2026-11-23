# Recurring Invoice Schedules Deprecation & Migration Plan

**Date**: 2025-11-22
**Purpose**: Define deprecation strategy for `/api/v1/recurring-schedules` and migration to universal scheduling framework
**Status**: Planning Phase

---

## Table of Contents

1. [Overview](#overview)
2. [Current Implementation Analysis](#current-implementation-analysis)
3. [Why Deprecation is Needed](#why-deprecation-is-needed)
4. [Migration Strategy](#migration-strategy)
5. [Deprecation Timeline](#deprecation-timeline)
6. [Backward Compatibility](#backward-compatibility)
7. [Data Migration](#data-migration)
8. [Frontend Impact](#frontend-impact)
9. [Testing Strategy](#testing-strategy)
10. [Rollback Plan](#rollback-plan)

---

## Overview

The existing `/api/v1/recurring-schedules` endpoints were designed specifically for **recurring invoice generation**. With the introduction of the **universal scheduling framework** (`/api/v1/schedules`), we need to:

1. **Deprecate** the invoice-specific endpoints
2. **Migrate** recurring invoice schedules to the new framework
3. **Maintain** backward compatibility during transition
4. **Provide** clear migration paths for existing integrations

### Key Decisions

| Aspect | Decision |
|--------|----------|
| **Deprecation Approach** | Soft deprecation with sunset headers |
| **Coexistence Period** | 6 months (2 release cycles) |
| **Data Migration** | Automatic with opt-in manual verification |
| **API Versioning** | Add `Sunset` and `Deprecation` headers |
| **Fallback Support** | Full backward compatibility during coexistence |

---

## Current Implementation Analysis

### Existing Endpoints (Invoice-Specific)

**Base Path**: `/api/v1/recurring-schedules`

| Method | Endpoint | Purpose | Status |
|--------|----------|---------|--------|
| **POST** | `/api/v1/recurring-schedules` | Create invoice schedule | ⚠️ To deprecate |
| **GET** | `/api/v1/recurring-schedules/:id` | Get invoice schedule | ⚠️ To deprecate |
| **PUT** | `/api/v1/recurring-schedules/:id` | Update invoice schedule | ⚠️ To deprecate |
| **POST** | `/api/v1/recurring-schedules/:id/pause` | Pause schedule | ⚠️ To deprecate |
| **POST** | `/api/v1/recurring-schedules/:id/resume` | Resume schedule | ⚠️ To deprecate |
| **POST** | `/api/v1/recurring-schedules/:id/cancel` | Cancel schedule | ⚠️ To deprecate |
| **GET** | `/api/v1/recurring-schedules` | List schedules | ⚠️ To deprecate |
| **GET** | `/api/v1/recurring-schedules/:id/preview` | Preview next invoice | ⚠️ Invoice-specific |
| **GET** | `/api/v1/recurring-schedules/stats` | Get stats | ⚠️ To deprecate |
| **POST** | `/api/v1/recurring-schedules/trigger-generation` | Manual trigger | ⚠️ Admin/testing only |
| **POST** | `/api/v1/recurring-schedules/generate-and-schedule` | Generate immediate + schedule | ⚠️ Invoice-specific |

**Total Endpoints**: 11 (10 generic + 1 admin/testing)

### Database Schema

**Table**: `financial.recurring_invoice_schedules`

```sql
CREATE TABLE financial.recurring_invoice_schedules (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,

    -- Schedule identification
    name VARCHAR(255) NOT NULL,
    description TEXT,

    -- CLIENT-SPECIFIC (invoice-only)
    client_id UUID NOT NULL,
    client_name VARCHAR(255) NOT NULL,
    client_email VARCHAR(255),
    client_phone VARCHAR(50),

    -- INVOICE-SPECIFIC
    invoice_title VARCHAR(255) NOT NULL,
    invoice_description TEXT,
    currency VARCHAR(3) NOT NULL,
    items_template JSONB, -- Invoice line items
    tax_rate DECIMAL(5, 2),
    payment_terms TEXT,
    payment_methods JSONB,

    -- GENERIC SCHEDULE FIELDS (reusable)
    frequency VARCHAR(50) NOT NULL,
    interval_value INTEGER NOT NULL DEFAULT 1,
    start_date DATE NOT NULL,
    end_date DATE,
    next_generation_date TIMESTAMP WITH TIME ZONE NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'active',
    max_occurrences INTEGER,
    current_occurrence INTEGER DEFAULT 0,

    -- INVOICE GENERATION SETTINGS
    days_in_advance INTEGER DEFAULT 0,
    due_days_offset INTEGER DEFAULT 30,
    auto_send BOOLEAN DEFAULT FALSE,

    -- TRACKING (generic, reusable)
    last_generated_at TIMESTAMP WITH TIME ZONE,
    total_generated INTEGER DEFAULT 0,
    last_error TEXT,
    failure_count INTEGER DEFAULT 0,

    -- METADATA (generic, reusable)
    tags JSONB,
    metadata JSONB,

    -- AUDIT (generic, reusable)
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID
);
```

**Key Indexes**:
- `idx_recurring_schedules_tenant_id` (tenant isolation)
- `idx_recurring_schedules_status` (status filtering)
- `idx_recurring_schedules_next_generation` (execution scheduling)
- `idx_recurring_schedules_client_id` (invoice-specific)

### Domain Model

**File**: `internal/modules/financial/domain/recurring_schedule.go`

```go
type RecurringInvoiceSchedule struct {
    sharedDomain.AggregateRoot

    // INVOICE-SPECIFIC FIELDS (not reusable)
    ClientID           sharedDomain.ID
    ClientName         string
    ClientEmail        string
    ClientPhone        string
    InvoiceTitle       string
    InvoiceDescription string
    Currency           string
    ItemsTemplate      datatypes.JSON // Invoice items
    TaxRate            float64
    PaymentTerms       string
    PaymentMethods     []string
    DaysInAdvance      int
    DueDaysOffset      int
    AutoSend           bool

    // GENERIC FIELDS (reusable for notifications)
    Name               string
    Description        string
    Frequency          RecurringScheduleFrequency
    Interval           int
    StartDate          time.Time
    EndDate            *time.Time
    NextGeneration     time.Time
    Status             RecurringScheduleStatus
    MaxOccurrences     *int
    CurrentOccurrence  int
    LastGeneratedAt    *time.Time
    TotalGenerated     int
    LastError          string
    FailureCount       int
    Tags               []string
    Metadata           datatypes.JSON
}
```

**Status Lifecycle**:
```
active → paused → active (resume)
active → completed (max occurrences reached or end date passed)
active/paused → cancelled (permanent)
```

**Frequency Types**:
- `weekly`, `biweekly`, `monthly`, `quarterly`, `semiannual`, `annually`

---

## Why Deprecation is Needed

### 1. **Single-Purpose Design** ❌

The current implementation is **tightly coupled to invoice generation**:
- Client-specific fields (client_id, client_name, client_email)
- Invoice-specific fields (invoice_title, items_template, tax_rate)
- Payment-specific fields (payment_terms, payment_methods)
- Cannot be reused for notifications, reports, or other scheduled tasks

### 2. **Duplication of Scheduling Logic** ⚠️

Invoice schedules implement their own scheduling logic:
- Cron-like frequency calculation (`calculateNextGeneration()`)
- Status management (`active`, `paused`, `completed`)
- Failure tracking and retry logic
- This logic should be **abstracted and reused** across modules

### 3. **Limited Extensibility** ❌

Adding new schedule types requires:
- New database tables (e.g., `notification_schedules`, `report_schedules`)
- Duplicated domain models and handlers
- Duplicated scheduling infrastructure

### 4. **Module Coupling** ⚠️

Financial module owns scheduling logic:
- Other modules cannot reuse scheduling without coupling to financial module
- Violates DDD module boundaries

### 5. **Missing Modern Patterns** ❌

Current implementation lacks:
- **Event-driven architecture** - Direct invoice generation instead of events
- **Outbox/Inbox pattern** - No reliable event delivery guarantees
- **Horizontal scalability** - Tied to single instance
- **Generic schedule definitions** - No template system

---

## Migration Strategy

### High-Level Approach

```
┌─────────────────────────────────────────────────────────────────┐
│                    Migration Timeline                            │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  Phase 1: Soft Deprecation (Month 1-2)                          │
│  ├─ Add Sunset headers to old endpoints                         │
│  ├─ Add deprecation warnings in API responses                   │
│  ├─ Create migration guide documentation                        │
│  └─ Announce deprecation in release notes                       │
│                                                                  │
│  Phase 2: Parallel Run (Month 2-4)                              │
│  ├─ Universal scheduler framework deployed                      │
│  ├─ Data migration scripts available                            │
│  ├─ Both endpoints coexist and fully functional                 │
│  ├─ Invoice schedules can be migrated incrementally             │
│  └─ Monitoring of both systems                                  │
│                                                                  │
│  Phase 3: Migration Assistance (Month 4-5)                      │
│  ├─ Automated migration tools provided                          │
│  ├─ Migration verification endpoints                            │
│  ├─ Support for manual migrations                               │
│  └─ Migration dashboard in admin UI                             │
│                                                                  │
│  Phase 4: Sunset (Month 6)                                      │
│  ├─ Old endpoints return 410 Gone                               │
│  ├─ All data migrated to new system                             │
│  ├─ Legacy code archived                                        │
│  └─ Database table retained (read-only for audit)               │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

### Technical Migration Approach

#### Option 1: Automatic Migration (Recommended) ✅

**Trigger**: Background job migrates all invoice schedules automatically

```go
// Migration service runs on scheduler framework deployment
type RecurringScheduleMigrator struct {
    legacyRepo   *RecurringScheduleRepository
    newScheduler *UniversalSchedulerService
    logger       Logger
}

func (m *RecurringScheduleMigrator) MigrateAll(ctx context.Context) error {
    // 1. Fetch all active invoice schedules
    legacySchedules, err := m.legacyRepo.GetAllActive(ctx)

    // 2. For each schedule, create new schedule definition + tenant schedule
    for _, legacy := range legacySchedules {
        newSchedule := m.convertToUniversalSchedule(legacy)

        // 3. Create in new system
        created, err := m.newScheduler.CreateSchedule(ctx, newSchedule)

        // 4. Mark legacy schedule as migrated (add metadata flag)
        legacy.Metadata["migrated_to_id"] = created.ID
        legacy.Metadata["migrated_at"] = time.Now()
        m.legacyRepo.Update(ctx, legacy)

        // 5. Keep legacy schedule active for verification period
        // Will be soft-deleted after verification
    }

    return nil
}

func (m *RecurringScheduleMigrator) convertToUniversalSchedule(legacy *RecurringInvoiceSchedule) *TenantScheduleRequest {
    return &TenantScheduleRequest{
        ScheduleDefinitionID: "invoice_generation", // Pre-defined schedule type
        Config: map[string]interface{}{
            // Generic schedule config
            "frequency":        legacy.Frequency,
            "interval":         legacy.Interval,
            "start_date":       legacy.StartDate,
            "end_date":         legacy.EndDate,

            // Invoice-specific config (stored in JSONB)
            "invoice_config": map[string]interface{}{
                "client_id":           legacy.ClientID,
                "client_name":         legacy.ClientName,
                "invoice_title":       legacy.InvoiceTitle,
                "items_template":      legacy.GetItemsTemplate(),
                "tax_rate":            legacy.TaxRate,
                "payment_terms":       legacy.PaymentTerms,
                "currency":            legacy.Currency,
                "days_in_advance":     legacy.DaysInAdvance,
                "due_days_offset":     legacy.DueDaysOffset,
                "auto_send":           legacy.AutoSend,
            },
        },
        IsActive: legacy.Status == ScheduleStatusActive,
    }
}
```

#### Option 2: Manual Migration (Opt-In) ⚠️

**Trigger**: Admin manually migrates selected schedules via UI

```http
POST /api/v1/admin/migrations/recurring-schedules/:id/migrate
Authorization: Bearer <admin-token>
```

**Response**:
```json
{
  "success": true,
  "message": "Schedule migrated successfully",
  "data": {
    "legacy_schedule_id": "uuid-old",
    "new_schedule_id": "uuid-new",
    "verification_period_ends": "2025-12-22T00:00:00Z",
    "migration_details": {
      "fields_migrated": ["frequency", "interval", "start_date", ...],
      "config_stored_as_json": true,
      "legacy_schedule_status": "migrated_active"
    }
  }
}
```

---

## Deprecation Timeline

### Month 1-2: Soft Deprecation Announcement

**Actions**:
1. ✅ Add `Sunset` and `Deprecation` HTTP headers to all `/api/v1/recurring-schedules` endpoints
2. ✅ Update API documentation with deprecation notices
3. ✅ Send email notifications to API consumers
4. ✅ Add banner in admin UI: "Recurring invoice schedules are being migrated to the new universal scheduler"

**Example Response Headers**:
```http
HTTP/1.1 200 OK
Sunset: Wed, 22 May 2026 00:00:00 GMT
Deprecation: true
Link: </api/v1/schedules>; rel="successor-version"
Warning: 299 - "This endpoint will be sunset on 2026-05-22. Migrate to /api/v1/schedules"
Content-Type: application/json
```

**Response Body Addition**:
```json
{
  "success": true,
  "message": "Schedule created successfully",
  "data": { ... },
  "_deprecation": {
    "deprecated": true,
    "sunset_date": "2026-05-22T00:00:00Z",
    "migration_guide": "https://docs.maagi.io/migration/recurring-schedules",
    "new_endpoint": "/api/v1/schedules"
  }
}
```

### Month 2-4: Parallel Run

**Actions**:
1. ✅ Deploy universal scheduling framework
2. ✅ Create `schedule_definitions` entry for invoice generation:
   ```sql
   INSERT INTO messaging.schedule_definitions
   (schedule_type, name, category, event_type)
   VALUES
   ('invoice_generation', 'Recurring Invoice Generation', 'financial', 'schedule.invoice_generation.triggered');
   ```
3. ✅ Both systems run in parallel - no forced migration yet
4. ✅ Provide migration dashboard showing:
   - Total legacy schedules
   - Migrated schedules count
   - Unmigrated schedules requiring attention
   - Migration health checks

### Month 4-5: Active Migration

**Actions**:
1. ✅ Run automatic migration background job
2. ✅ Send notification emails about automatic migration
3. ✅ Provide rollback mechanism for 30 days
4. ✅ Admin UI allows manual review of migrated schedules

**Migration Dashboard Example**:
```
┌─────────────────────────────────────────────────────┐
│         Recurring Schedule Migration Status          │
├─────────────────────────────────────────────────────┤
│                                                      │
│  Total Legacy Schedules:        247                 │
│  ✅ Successfully Migrated:      245 (99.2%)         │
│  ⚠️  Migration Warnings:        2   (0.8%)          │
│  ❌ Failed Migrations:          0   (0.0%)          │
│                                                      │
│  Next Action:                                        │
│  [Review Warnings] [Rollback All] [Complete]        │
│                                                      │
│  Sunset Date: 2026-05-22 (45 days remaining)        │
└─────────────────────────────────────────────────────┘
```

### Month 6: Sunset

**Actions**:
1. ❌ Old endpoints return `410 Gone`
2. ✅ Legacy table archived (read-only, kept for audit)
3. ✅ Code cleanup - remove old handlers and services
4. ✅ Final migration report sent to all tenants

**410 Gone Response**:
```http
HTTP/1.1 410 Gone
Content-Type: application/json

{
  "success": false,
  "error": {
    "code": "ENDPOINT_SUNSET",
    "message": "This endpoint was sunset on 2026-05-22. Please use /api/v1/schedules",
    "migration_guide": "https://docs.maagi.io/migration/recurring-schedules",
    "support_email": "api-support@maagi.io"
  }
}
```

---

## Backward Compatibility

### Endpoint Mapping

| Legacy Endpoint | New Endpoint | Notes |
|-----------------|--------------|-------|
| `POST /api/v1/recurring-schedules` | `POST /api/v1/schedules` | Use `schedule_definition_id: "invoice_generation"` |
| `GET /api/v1/recurring-schedules` | `GET /api/v1/schedules?category=financial` | Filter by category |
| `GET /api/v1/recurring-schedules/:id` | `GET /api/v1/schedules/:id` | Direct replacement |
| `PUT /api/v1/recurring-schedules/:id` | `PUT /api/v1/schedules/:id` | Update config JSONB |
| `POST /recurring-schedules/:id/pause` | `POST /api/v1/schedules/:id/pause` | Direct replacement |
| `POST /recurring-schedules/:id/resume` | `POST /api/v1/schedules/:id/resume` | Direct replacement |
| `POST /recurring-schedules/:id/cancel` | `DELETE /api/v1/schedules/:id` | Use DELETE instead |
| `GET /recurring-schedules/:id/preview` | **New endpoint needed** | Invoice-specific preview |
| `GET /recurring-schedules/stats` | `GET /api/v1/schedules/stats?category=financial` | Filter by category |

### Invoice-Specific Endpoints (Keep) ✅

These endpoints are **invoice-specific** and will **NOT be deprecated**:

1. `GET /api/v1/recurring-schedules/:id/preview` - Preview next invoice (invoice-specific)
2. `POST /api/v1/recurring-schedules/generate-and-schedule` - Generate immediate + schedule (invoice-specific)

**Recommendation**: Move these to `/api/v1/invoices/schedules/*` to clarify they are invoice-specific helpers.

### Adapter Layer (Temporary)

During coexistence period, add adapter layer to translate between systems:

```go
// RecurringScheduleAdapter translates between legacy and new systems
type RecurringScheduleAdapter struct {
    legacyService *RecurringScheduleService
    newScheduler  *UniversalSchedulerService
}

func (a *RecurringScheduleAdapter) CreateSchedule(ctx context.Context, req CreateScheduleRequest) (*RecurringScheduleResponse, error) {
    // Check if tenant has opted into new system
    if a.isTenantMigrated(ctx, req.TenantID) {
        // Route to new system
        return a.createInNewSystem(ctx, req)
    }

    // Fallback to legacy system
    return a.legacyService.CreateSchedule(ctx, req)
}
```

---

## Data Migration

### Migration Script

**File**: `internal/infrastructure/database/migrations/20251201000001_migrate_recurring_schedules.sql`

```sql
-- +goose Up

-- 1. Create schedule definition for invoice generation
INSERT INTO messaging.schedule_definitions (
    id,
    schedule_type,
    name,
    description,
    category,
    event_type,
    event_stream,
    default_cron_expression,
    is_system_schedule,
    created_at
) VALUES (
    gen_random_uuid(),
    'invoice_generation',
    'Recurring Invoice Generation',
    'Automated recurring invoice generation based on schedule configuration',
    'financial',
    'schedule.invoice_generation.triggered',
    'financial-events',
    NULL, -- Dynamic based on frequency
    true,
    NOW()
) ON CONFLICT (schedule_type) DO NOTHING;

-- 2. Migrate active recurring invoice schedules to new system
INSERT INTO messaging.tenant_schedules (
    id,
    tenant_id,
    schedule_definition_id,
    name,
    description,
    timezone,
    cron_expression,
    config,
    is_active,
    next_run_at,
    last_run_at,
    total_runs,
    successful_runs,
    failed_runs,
    last_error,
    created_at,
    updated_at,
    created_by
)
SELECT
    gen_random_uuid() AS id,
    ris.tenant_id,
    (SELECT id FROM messaging.schedule_definitions WHERE schedule_type = 'invoice_generation') AS schedule_definition_id,
    ris.name,
    ris.description,
    COALESCE(
        (SELECT setting_value::text FROM tenant.tenant_settings WHERE tenant_id = ris.tenant_id AND setting_key = 'agency_timezone'),
        'America/New_York'
    ) AS timezone,
    -- Generate cron expression from frequency
    CASE
        WHEN ris.frequency = 'weekly' THEN '0 9 * * 1'
        WHEN ris.frequency = 'biweekly' THEN '0 9 * * 1'
        WHEN ris.frequency = 'monthly' THEN '0 9 1 * *'
        WHEN ris.frequency = 'quarterly' THEN '0 9 1 */3 *'
        WHEN ris.frequency = 'semiannual' THEN '0 9 1 */6 *'
        WHEN ris.frequency = 'annually' THEN '0 9 1 1 *'
    END AS cron_expression,
    -- Store invoice-specific config as JSONB
    jsonb_build_object(
        'frequency', ris.frequency,
        'interval', ris.interval_value,
        'start_date', ris.start_date,
        'end_date', ris.end_date,
        'max_occurrences', ris.max_occurrences,
        'invoice_config', jsonb_build_object(
            'client_id', ris.client_id,
            'client_name', ris.client_name,
            'client_email', ris.client_email,
            'client_phone', ris.client_phone,
            'invoice_title', ris.invoice_title,
            'invoice_description', ris.invoice_description,
            'currency', ris.currency,
            'items_template', ris.items_template,
            'tax_rate', ris.tax_rate,
            'payment_terms', ris.payment_terms,
            'payment_methods', ris.payment_methods,
            'days_in_advance', ris.days_in_advance,
            'due_days_offset', ris.due_days_offset,
            'auto_send', ris.auto_send,
            'property_id', ris.property_id,
            'contract_id', ris.contract_id,
            'project_id', ris.project_id,
            'template', ris.template,
            'language', ris.language,
            'notes', ris.notes,
            'terms', ris.terms
        ),
        'legacy_schedule_id', ris.id
    ) AS config,
    (ris.status = 'active') AS is_active,
    ris.next_generation_date AS next_run_at,
    ris.last_generated_at AS last_run_at,
    ris.total_generated AS total_runs,
    ris.total_generated - ris.failure_count AS successful_runs,
    ris.failure_count AS failed_runs,
    ris.last_error,
    ris.created_at,
    ris.updated_at,
    ris.created_by
FROM financial.recurring_invoice_schedules ris
WHERE ris.status IN ('active', 'paused')
  AND ris.deleted_at IS NULL
  AND NOT EXISTS (
      SELECT 1 FROM messaging.tenant_schedules ts
      WHERE ts.config->>'legacy_schedule_id' = ris.id::text
  );

-- 3. Add migration metadata to legacy schedules
ALTER TABLE financial.recurring_invoice_schedules
ADD COLUMN IF NOT EXISTS migrated_to_schedule_id UUID;

UPDATE financial.recurring_invoice_schedules ris
SET migrated_to_schedule_id = ts.id
FROM messaging.tenant_schedules ts
WHERE ts.config->>'legacy_schedule_id' = ris.id::text;

-- 4. Add index for migration tracking
CREATE INDEX IF NOT EXISTS idx_recurring_schedules_migrated
ON financial.recurring_invoice_schedules(migrated_to_schedule_id)
WHERE migrated_to_schedule_id IS NOT NULL;

-- +goose Down

-- Remove migrated schedules from new system
DELETE FROM messaging.tenant_schedules
WHERE config ? 'legacy_schedule_id';

-- Remove migration tracking from legacy table
DROP INDEX IF EXISTS financial.idx_recurring_schedules_migrated;
ALTER TABLE financial.recurring_invoice_schedules
DROP COLUMN IF EXISTS migrated_to_schedule_id;

-- Remove schedule definition
DELETE FROM messaging.schedule_definitions
WHERE schedule_type = 'invoice_generation';
```

### Verification Query

```sql
-- Check migration completeness
SELECT
    COUNT(*) FILTER (WHERE ris.migrated_to_schedule_id IS NULL) AS unmigrated_count,
    COUNT(*) FILTER (WHERE ris.migrated_to_schedule_id IS NOT NULL) AS migrated_count,
    COUNT(*) AS total_count
FROM financial.recurring_invoice_schedules ris
WHERE ris.status IN ('active', 'paused')
  AND ris.deleted_at IS NULL;
```

---

## Frontend Impact

### UI Changes Required

#### 1. **Invoice Schedule Management Page**

**Before Migration**:
```
/financial/recurring-schedules
  → Uses: /api/v1/recurring-schedules
```

**After Migration**:
```
/financial/recurring-schedules
  → Uses: /api/v1/schedules?category=financial
  → Filter: schedule_definition_id = "invoice_generation"
```

#### 2. **Service Adapter Updates**

**File**: `frontend/maagi-ui/src/services/recurringScheduleApi.ts`

```typescript
// BEFORE (legacy)
export const recurringScheduleApi = {
  list: (params) => apiClient.get('/api/v1/recurring-schedules', { params }),
  create: (data) => apiClient.post('/api/v1/recurring-schedules', data),
  update: (id, data) => apiClient.put(`/api/v1/recurring-schedules/${id}`, data),
  pause: (id) => apiClient.post(`/api/v1/recurring-schedules/${id}/pause`),
  resume: (id) => apiClient.post(`/api/v1/recurring-schedules/${id}/resume`),
}

// AFTER (migrated)
export const recurringScheduleApi = {
  list: (params) => apiClient.get('/api/v1/schedules', {
    params: { ...params, category: 'financial' }
  }),
  create: (data) => {
    // Transform legacy format to new schedule config
    return apiClient.post('/api/v1/schedules', {
      schedule_definition_id: 'invoice_generation',
      config: {
        frequency: data.frequency,
        interval: data.interval,
        start_date: data.start_date,
        end_date: data.end_date,
        invoice_config: {
          client_id: data.client_id,
          invoice_title: data.invoice_title,
          items_template: data.items,
          // ... other invoice fields
        }
      },
      is_active: data.status === 'active'
    })
  },
  update: (id, data) => apiClient.put(`/api/v1/schedules/${id}`, {
    config: {
      frequency: data.frequency,
      // ... transform fields
    }
  }),
  pause: (id) => apiClient.post(`/api/v1/schedules/${id}/pause`),
  resume: (id) => apiClient.post(`/api/v1/schedules/${id}/resume`),
}
```

#### 3. **Migration Banner**

Add banner during coexistence period:

```vue
<template>
  <div v-if="showMigrationBanner" class="migration-banner">
    <InfoIcon />
    <span>
      {{ $t('financial.schedules.migration_notice') }}
      <a href="/docs/migration/recurring-schedules" target="_blank">
        {{ $t('common.learn_more') }}
      </a>
    </span>
    <button @click="dismissBanner">{{ $t('common.dismiss') }}</button>
  </div>
</template>
```

---

## Testing Strategy

### 1. **Migration Testing**

```go
// Test: Verify legacy schedule migrates correctly
func TestMigrateLegacyScheduleToNewSystem(t *testing.T) {
    // Setup
    legacySchedule := createLegacyInvoiceSchedule(...)

    // Execute migration
    migrator := NewRecurringScheduleMigrator(...)
    err := migrator.MigrateSchedule(ctx, legacySchedule.ID)
    assert.NoError(t, err)

    // Verify new schedule created
    newSchedule := getNewSchedule(ctx, legacySchedule.ID)
    assert.NotNil(t, newSchedule)
    assert.Equal(t, legacySchedule.Frequency, newSchedule.Config["frequency"])

    // Verify invoice config stored in JSONB
    invoiceConfig := newSchedule.Config["invoice_config"]
    assert.Equal(t, legacySchedule.ClientID, invoiceConfig["client_id"])

    // Verify legacy schedule marked as migrated
    legacy := getLegacySchedule(ctx, legacySchedule.ID)
    assert.NotNil(t, legacy.MigratedToScheduleID)
}
```

### 2. **Backward Compatibility Testing**

```go
// Test: Ensure both endpoints return equivalent data
func TestBackwardCompatibilityDuringCoexistence(t *testing.T) {
    // Create schedule via legacy endpoint
    legacyResp := POST("/api/v1/recurring-schedules", legacyData)

    // Fetch via new endpoint
    newResp := GET("/api/v1/schedules/" + legacyResp.Data.ID)

    // Verify data equivalence
    assert.Equal(t, legacyResp.Data.Frequency, newResp.Data.Config["frequency"])
}
```

### 3. **E2E Frontend Testing**

```typescript
// Playwright test
test('Invoice schedule CRUD works with migrated endpoints', async ({ page }) => {
  await page.goto('/financial/recurring-schedules')

  // Create schedule
  await page.click('[data-testid="create-schedule-btn"]')
  await page.fill('[name="schedule_name"]', 'Test Schedule')
  await page.selectOption('[name="frequency"]', 'monthly')
  await page.click('[data-testid="submit-btn"]')

  // Verify created via new endpoint
  const response = await page.waitForResponse(/\/api\/v1\/schedules/)
  expect(response.status()).toBe(201)
})
```

---

## Rollback Plan

### Scenario 1: Migration Fails for Some Schedules

**Action**:
1. Keep legacy endpoint active
2. Retry migration for failed schedules
3. Manual intervention for edge cases

### Scenario 2: Critical Bug in New System

**Action**:
1. Feature flag to disable new scheduler: `USE_LEGACY_INVOICE_SCHEDULER=true`
2. Traffic routes back to legacy endpoints
3. Fix issue in new system
4. Re-enable gradual rollout

### Scenario 3: User Requests Rollback

**Action** (within 30-day rollback period):
```http
POST /api/v1/admin/migrations/recurring-schedules/:id/rollback
Authorization: Bearer <admin-token>
```

**What Happens**:
1. Deactivate new schedule
2. Reactivate legacy schedule
3. Remove migration metadata
4. Email confirmation sent

---

## Checklist

### Pre-Migration (Month 1-2)
- [ ] Add deprecation headers to legacy endpoints
- [ ] Create migration documentation
- [ ] Notify API consumers via email
- [ ] Add banner in admin UI

### Migration Implementation (Month 2-4)
- [ ] Deploy universal scheduling framework
- [ ] Create `invoice_generation` schedule definition
- [ ] Implement migration script
- [ ] Create migration dashboard UI
- [ ] Write automated tests

### Active Migration (Month 4-5)
- [ ] Run migration background job
- [ ] Monitor migration success rate
- [ ] Provide rollback support
- [ ] Send migration completion emails

### Post-Migration (Month 6+)
- [ ] Return 410 Gone from legacy endpoints
- [ ] Archive legacy table (read-only)
- [ ] Remove legacy code
- [ ] Document lessons learned

---

## Conclusion

### Summary

| Aspect | Details |
|--------|---------|
| **Deprecation Duration** | 6 months (soft deprecation) |
| **Coexistence Period** | 4 months (both systems active) |
| **Migration Approach** | Automatic with manual verification option |
| **Backward Compatibility** | Full compatibility during coexistence |
| **Data Preservation** | Legacy table archived (not deleted) |
| **Rollback Support** | 30-day rollback window |

### Success Criteria

- ✅ 100% of active invoice schedules migrated
- ✅ Zero downtime during migration
- ✅ <5% support tickets related to migration
- ✅ All automated tests passing
- ✅ Documentation complete and accurate

---

**Last Updated**: 2025-11-22
**Next Review**: 2025-12-01
**Owner**: Backend Team, API Working Group
