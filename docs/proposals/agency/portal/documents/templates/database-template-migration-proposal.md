# Proposal: Migrate Default Document Templates from Filesystem to Database

**Date**: 2026-03-19
**Status**: Draft
**Author**: Engineering

---

## Problem Statement

The 11 default Handlebars document templates are loaded from the filesystem at API startup via `loadDefaultTemplates()` in `cmd/api/bootstrap/modules/documents.go`. In production (Docker), the template files at `internal/modules/documents/templates/defaults/*.hbs` do not exist inside the container, causing startup errors:

```
Failed to load default template: open internal/modules/documents/templates/defaults/invoice.hbs: no such file or directory
```

These errors are non-fatal (the API continues), but no system default templates are available until manually created.

## Current Architecture

### Filesystem Loading (`loadDefaultTemplates`)

At startup, the API:
1. Iterates over 11 hard-coded template definitions (name, document type, fixed UUID, file path)
2. Reads each `.hbs` file from disk via `os.ReadFile()`
3. Creates a `documents_management.templates` row (system template, `tenant_id = NULL`)
4. Creates a published `template_versions` row (version 1)
5. Sets the template as the default for its document type

**System User**: `00000000-0000-0000-0000-000000000001`

### Template Files (11 total)

| File | Document Type | Fixed UUID |
|------|--------------|------------|
| `contract.hbs` | contract | Pre-assigned |
| `inspection.hbs` | inspection | Pre-assigned |
| `invoice.hbs` | invoice | Pre-assigned |
| `lease.hbs` | lease | Pre-assigned |
| `letter.hbs` | letter | Pre-assigned |
| `notice.hbs` | notice | Pre-assigned |
| `proposal_invoice.hbs` | proposal_invoice | Pre-assigned |
| `receipt.hbs` | receipt | Pre-assigned |
| `report.hbs` | report | Pre-assigned |
| `statement.hbs` | statement | Pre-assigned |
| `work_order.hbs` | work_order | Pre-assigned |

### Database Schema (already exists)

- **`documents_management.templates`**: Stores template metadata, Handlebars content, CSS styles, versioning metadata. Currently `tenant_id = NULL` indicates a system-level template.
- **`documents_management.template_versions`**: Version history with status tracking (draft/published/archived).
- **`documents_management.template_variables`**: Variable definitions per template.
- **`documents_management.brand_settings`**: Per-tenant branding (logo, colors, fonts).

### Custom Template Flow (already works)

Tenants create custom templates via `POST /api/v1/documents/setup` (multipart form upload). This:
1. Creates a tenant-scoped template (`tenant_id = <tenant UUID>`)
2. Publishes version 1
3. Optionally sets as default for the document type within that tenant

**Current template resolution order**: tenant default -> system default (`tenant_id IS NULL`).

---

## Design Decision: System Tenant ID Instead of NULL

### Current State

System templates currently use `tenant_id = NULL` to indicate they are global/system-level. This introduces `IS NULL` semantics throughout the codebase and is inconsistent with how other system-level entities (roles, users) are handled — those belong to the well-known system tenant.

### Proposed Change

Assign system templates to the **system tenant** (`00000000-0000-0000-0000-000000000001`) instead of using `NULL`. This aligns with the existing architecture where:

- System roles belong to the system tenant (`is_system_role = true`)
- The `sysadmin@maagi.com` user belongs to the system tenant
- The system tenant has `is_system_tenant = true` in the `tenant.organizations` table

### Benefits

| Aspect | NULL tenant_id (current) | System Tenant ID (proposed) |
|--------|--------------------------|----------------------------|
| **Query syntax** | `tenant_id = ? OR tenant_id IS NULL` | `tenant_id IN (?, ?)` |
| **FK integrity** | No FK validation on NULL | Real FK to `tenant.organizations` |
| **Consistency** | Special NULL semantics | Same pattern as roles, users |
| **Immutability guard** | `TenantID.IsEmpty()` check | `IsSystemTemplate` flag (already exists) |
| **Index usage** | NULL values handled differently by indexes | Standard equality index lookup |

The `is_system_template` boolean flag already exists on the `templates` table and is the authoritative marker for immutability. The NULL tenant_id was a redundant signal.

---

## Proposed Solution: Database Seeding via SQL Migration

Seed the 11 default templates directly into the database via a SQL migration using the system tenant ID, and update repository queries to use the system tenant ID instead of NULL.

### Why This Approach

1. **Already aligned**: The database schema fully supports storing template content (the `html_template` and `css_content` columns exist). The filesystem was only a loading mechanism.
2. **Idempotent**: SQL migrations run once and are tracked by Goose. No risk of duplicate inserts on restart.
3. **Consistent**: System templates get the same fixed UUIDs already defined in `loadDefaultTemplates()`, so any existing references remain valid.
4. **No runtime dependency**: Templates exist in the database before the API starts. No filesystem access, no startup timing issues.
5. **Custom templates unaffected**: Tenant-scoped templates created via `POST /api/v1/documents/setup` continue to work identically.

### Implementation Steps

#### Step 1: Create SQL Migration — Seed Templates

Create `internal/infrastructure/database/migrations/YYYYMMDDHHMMSS_seed_default_document_templates.sql`.

The migration does two things:
1. Updates any existing system templates from `tenant_id = NULL` to the system tenant ID
2. Seeds any missing templates with the system tenant ID

```sql
-- ============================================================
-- Part A: Migrate existing NULL-tenant system templates
-- ============================================================
UPDATE documents_management.templates
SET tenant_id = '00000000-0000-0000-0000-000000000001',
    updated_at = NOW()
WHERE tenant_id IS NULL AND is_system_template = true;

-- ============================================================
-- Part B: Seed system default templates
-- ============================================================
-- Uses ON CONFLICT to be idempotent if templates already exist

INSERT INTO documents_management.templates (
    id, tenant_id, name, document_type,
    html_template, css_content,
    version_number, is_default, is_active, is_system_template,
    created_by, updated_by, created_at, updated_at
) VALUES (
    '<fixed-uuid>',
    '00000000-0000-0000-0000-000000000001',  -- System Tenant
    '<Template Name>', '<document_type>',
    '<full handlebars content>', '<css content>',
    1, true, true, true,
    '00000000-0000-0000-0000-000000000001',
    '00000000-0000-0000-0000-000000000001',
    NOW(), NOW()
) ON CONFLICT (id) DO UPDATE SET
    html_template = EXCLUDED.html_template,
    css_content = EXCLUDED.css_content,
    tenant_id = '00000000-0000-0000-0000-000000000001',
    updated_at = NOW();

-- Repeat for each of the 11 templates...

-- Seed initial published version for each template
INSERT INTO documents_management.template_versions (
    id, template_id, version_number,
    handlebars_template, css_content,
    status, published_at, created_by, created_at
) VALUES (
    gen_random_uuid(), '<fixed-uuid>', 1,
    '<full handlebars content>', '<css content>',
    'published', NOW(),
    '00000000-0000-0000-0000-000000000001', NOW()
) ON CONFLICT (template_id, version_number) DO NOTHING;
```

The `ON CONFLICT` clauses ensure:
- If templates were already loaded by a prior `loadDefaultTemplates()` call, the migration updates the content and sets the system tenant ID.
- If versions already exist, they are left as-is (preserving publish timestamps).

#### Step 2: Update Repository Queries — Replace NULL Checks with System Tenant ID

**Impacted file: `internal/modules/documents/infrastructure/repositories/template_repository.go`**

This is the only repository file that needs changes. Six query locations must be updated:

| Method | Line | Current Query | Updated Query |
|--------|------|--------------|---------------|
| `FindByID` | ~123 | `tenant_id = ? OR tenant_id IS NULL` | `tenant_id IN (?, '00000000-0000-0000-0000-000000000001')` |
| `List` | ~140 | `tenant_id = ? OR tenant_id IS NULL` | `tenant_id IN (?, '00000000-0000-0000-0000-000000000001')` |
| `GetDefault` (fallback) | ~218 | `tenant_id IS NULL AND document_type = ?` | `tenant_id = '00000000-0000-0000-0000-000000000001' AND document_type = ?` |
| `SetAsDefault` | ~233 | Comment references "tenant_id IS NULL" | Update comment to reference system tenant |

The system tenant ID should be defined as a constant (e.g., in `internal/shared/domain/constants.go`) to avoid hard-coding the UUID string in queries:

```go
const SystemTenantID = "00000000-0000-0000-0000-000000000001"
```

#### Step 3: Update Domain Immutability Guards

**Impacted file: `internal/modules/documents/application/services/template_service.go`**

Two methods check `template.TenantID.IsEmpty()` as a proxy for "is system template". Since system templates will now have a non-empty tenant ID, these guards must rely solely on the `IsSystemTemplate` flag:

| Method | Line | Current Guard | Updated Guard |
|--------|------|--------------|---------------|
| `UpdateTemplate` | ~138 | `template.TenantID.IsEmpty() \|\| template.IsSystemTemplate` | `template.IsSystemTemplate` |
| `CreateNewVersion` | ~206 | `template.TenantID.IsEmpty() \|\| template.IsSystemTemplate` | `template.IsSystemTemplate` |
| `PublishVersion` | ~264 | `template.TenantID.IsEmpty() \|\| template.IsSystemTemplate` | `template.IsSystemTemplate` |

The `IsSystemTemplate` flag is already the authoritative check. The `TenantID.IsEmpty()` was a redundant guard that becomes incorrect after this change.

#### Step 4: Update Domain Entity Validation

**Impacted file: `internal/modules/documents/domain/template.go`**

The `NewTemplate()` constructor (line 55) currently allows empty `tenantID` for system templates:

```go
if !isSystemTemplate && tenantID.IsEmpty() {
    return nil, domain.NewValidationError("tenant_id", "tenant ID is required for non-system templates")
}
```

Update to require a tenant ID for all templates (system templates use the system tenant ID):

```go
if tenantID.IsEmpty() {
    return nil, domain.NewValidationError("tenant_id", "tenant ID is required")
}
```

#### Step 5: Remove Filesystem Loading Code

**Impacted file: `cmd/api/bootstrap/modules/documents.go`**

- Remove `loadDefaultTemplates()` function (lines ~286-390)
- Remove `loadTemplateFromFile()` function (lines ~392-487)
- Remove the Phase 4 startup call to `loadDefaultTemplates()`
- Remove the `.hbs` files from `internal/modules/documents/templates/defaults/` (optional; can keep for reference)

### Summary of Impacted Files

| File | Change Type | Description |
|------|------------|-------------|
| `internal/infrastructure/database/migrations/YYYYMMDDHHMMSS_seed_default_document_templates.sql` | **New** | Seeds 11 templates with system tenant ID; migrates existing NULL rows |
| `internal/modules/documents/infrastructure/repositories/template_repository.go` | **Modify** | Replace `tenant_id IS NULL` with system tenant ID in 4 query methods |
| `internal/modules/documents/application/services/template_service.go` | **Modify** | Remove `TenantID.IsEmpty()` from 3 immutability guards |
| `internal/modules/documents/domain/template.go` | **Modify** | Require tenant ID for all templates (remove system template exception) |
| `cmd/api/bootstrap/modules/documents.go` | **Modify** | Remove `loadDefaultTemplates()` and `loadTemplateFromFile()` |
| `internal/shared/domain/constants.go` (or similar) | **Modify** | Add `SystemTenantID` constant |
| `internal/modules/documents/templates/defaults/*.hbs` | **Optional delete** | No longer needed at runtime |

**Versioning/publishing fix (Option B — see detailed breakdown in "Design Issue" section below):**

| File | Change Type | Description |
|------|------------|-------------|
| `internal/modules/documents/domain/template.go` | **Modify** | Replace `PublishVersion()` with `SetPublishedVersion()` |
| `internal/modules/documents/domain/template_version.go` | **Modify** | Make `Publish()` idempotent |
| `internal/modules/documents/application/services/template_service.go` | **Modify** | Add `SetActiveVersion()`; simplify `RollbackTemplate()` |
| `internal/modules/documents/interfaces/http/template_handler.go` | **Modify** | Add `PublishSpecificVersion` handler |
| `internal/modules/documents/interfaces/http/routes.go` | **Modify** | Add publish-version route |
| `internal/modules/documents/infrastructure/repositories/template_repository.go` | **Modify** | GORM tag `default:1` → `default:0` |
| SQL migration | **Include** | Fix column default, fix v2 data, sync version numbers |
| `frontend/maagi-ui/src/services/documentTemplatesApi.ts` | **Modify** | Add `publishVersion()` method |
| `frontend/maagi-ui/src/features/documents/components/TemplateVersionHistory.vue` | **Modify** | Add "Publish" button per version |
| `frontend/maagi-ui/src/features/documents/components/TemplateRollbackDialog.vue` | **Modify** | Version picker dropdown instead of number input |
| `frontend/maagi-ui/src/features/documents/views/TemplateManagementView.vue` | **Modify** | Wire publish-version event |
| `frontend/maagi-ui/src/features/documents/composables/useTemplateManagement.ts` | **Modify** | Add `publishVersion()` |
| i18n files (`en/`, `fr/`) | **Modify** | Add version publish translation keys |

### Alignment with Custom Template Flow

| Aspect | System Templates (this proposal) | Custom Tenant Templates (existing) |
|--------|----------------------------------|-------------------------------------|
| **Creation** | SQL migration (one-time) | `POST /api/v1/documents/setup` |
| **`tenant_id`** | System tenant (`00000000-...0001`) | Agency/company tenant UUID |
| **`is_system_template`** | `true` | `false` |
| **Versioning** | Version 1 seeded; future updates via new migrations | Version 1 on creation; updates via API |
| **Resolution priority** | Fallback (lowest priority) | Tenant-specific (highest priority) |
| **Editable by tenants** | No (read-only, can clone) | Yes (full CRUD) |
| **Fixed UUIDs** | Yes (consistent across environments) | Auto-generated |

The two flows are fully complementary:
- System templates provide sensible defaults for all document types, owned by the system tenant.
- Tenants customize by creating their own templates (via upload or cloning a system template), which take precedence in resolution.
- No conflict between the two: the unique constraint is `(tenant_id, name)`, so a tenant can have a template with the same name as a system template since they have different `tenant_id` values.

---

## Design Issue: Versioning, Publishing, and Active Version Resolution

### Background: Design Intent

The simplified PDF generation proposal (`docs/proposals/agency/templates/simplified-pdf-generation-proposals.md`) chose **Proposal C (Hybrid)** with a clear simplification philosophy:

- **Auto-publish on upload** — no manual draft → publish ceremony
- **Rollback as the escape hatch** — the only version navigation operation
- **`POST /api/v1/documents/templates/:id/versions/:versionId/publish`** was explicitly listed as a **deprecated endpoint**

The intent was to reduce the 8-step workflow to 2-3 steps. Versioning is automatic and invisible to agencies — they upload a template, it's live; if something breaks, they rollback.

### Current State: Three Independent Mechanisms

Investigation reveals three version-related mechanisms that are disconnected from each other:

#### 1. `VersionNumber` on `templates` table — a publish counter

```go
// domain/template.go:92 — increments on every PublishVersion() call
func (t *Template) PublishVersion(versionID domain.ID, userID domain.ID) error {
    t.CurrentVersionID = &versionID
    t.VersionNumber++           // counter, not a version pointer
    ...
}
```

This is what the UI displays as "v2", "v3", etc. It has no relationship to which version's content is actually being used.

#### 2. `CurrentVersionID` on `templates` table — a pointer, but unused

Set by `PublishVersion()` to point to a specific `template_versions` row. However, **document generation never reads this field**. It's written but never consumed.

#### 3. `GetLatestPublished()` — the actual resolution mechanism

```go
// template_version_repository.go:156 — what document generation actually uses
func (r *templateVersionRepository) GetLatestPublished(ctx context.Context, templateID sharedDomain.ID) {
    r.db.Where("template_id = ? AND status = ?", templateID.String(), "published").
        Order("version_number DESC").
        First(&model)
}
```

Document generation (`document_generation_service.go:143`) calls `GetLatestPublished()` — it queries for the highest `version_number` with `status = 'published'`. It ignores both `VersionNumber` on the template and `CurrentVersionID`.

#### Consequence: Multiple versions can be `status = 'published'` simultaneously

The current `Publish()` method on `TemplateVersion` sets a version's status to `published` but never archives the previously published version. `GetLatestPublished()` works anyway because it picks the highest `version_number`, but the data model allows an ambiguous state.

### The Four Bugs/Issues

| # | Issue | Severity | Root Cause |
|---|-------|----------|------------|
| 1 | **v2 on first creation** | Visible bug | GORM `default:1` overrides domain's `VersionNumber: 0`, then `PublishVersion()` increments to 2 |
| 2 | **VersionNumber inflates** | Data integrity | `VersionNumber++` is a counter, not tied to the actual content version being used |
| 3 | **Rollback creates copies** | Waste/clutter | `RollbackTemplate()` copies content into a new version instead of re-pointing |
| 4 | **`CurrentVersionID` is dead code** | Technical debt | Set but never read by document generation |

### Proposed Approaches

The approaches below are ordered from least to most change. They are **cumulative** — each builds on the previous.

---

#### Approach 1: Fix the v2 Bug (Minimal — Hotfix)

Fix the GORM default mismatch. Nothing else changes.

##### Changes

| Layer | File | Change |
|-------|------|--------|
| **Infra** | `infrastructure/repositories/template_repository.go` | GORM tag `default:1` → `default:0` |
| **DB** | SQL migration | `ALTER COLUMN version_number SET DEFAULT 0`; fix existing v2 rows with only 1 version |
| **FE** | None | Display already reads `version_number` — correct once backend is fixed |

##### Pros/Cons

| Pros | Cons |
|------|------|
| 1 file + 1 migration | VersionNumber still inflates on rollback |
| Zero risk | `CurrentVersionID` remains dead code |
| Can ship immediately | Agencies still can't select a version |
| | Rollback still copies content |

---

#### Approach 2: Fix Version Display + Clean Up Rollback (Recommended)

Fix the v2 bug, make `VersionNumber` reflect reality, simplify rollback to a pointer operation, and make `GetLatestPublished()` use `CurrentVersionID` as the source of truth.

**Key design choice**: Preserve auto-publish-on-upload (honors the Proposal C simplification), but make the internal version pointer accurate and rollback clean.

##### How It Works

1. **Upload via `POST /documents/setup`** — auto-creates version N+1, auto-publishes, sets `CurrentVersionID` → still 1 step for agencies (no change to UX)
2. **`VersionNumber`** on the template reflects the `version_number` of the active version (assigned, not incremented)
3. **Rollback** re-points `CurrentVersionID` to an older version (no content copy)
4. **`GetLatestPublished()`** becomes `GetPublishedVersion()` — reads from `CurrentVersionID` instead of querying by status + highest version_number

##### Backend Changes

**`internal/modules/documents/domain/template.go`**

```go
// Before: increments a counter
func (t *Template) PublishVersion(versionID domain.ID, userID domain.ID) error {
    t.CurrentVersionID = &versionID
    t.VersionNumber++
    ...
}

// After: assigns the actual version number
func (t *Template) SetActiveVersion(versionID domain.ID, versionNumber int, userID domain.ID) error {
    t.CurrentVersionID = &versionID
    t.VersionNumber = versionNumber   // reflects actual version
    t.UpdatedAt = time.Now()
    t.UpdatedBy = userID
    t.AddEvent(NewTemplatePublishedEvent(t, userID))
    return nil
}
```

**`internal/modules/documents/application/services/template_service.go`**

Update `PublishVersion()` to use the new domain method:

```go
func (s *TemplateService) PublishVersion(...) error {
    ...
    version.Publish(publishedBy)
    s.versionRepo.Update(ctx, version)

    template.SetActiveVersion(version.ID, version.VersionNumber, publishedBy)
    s.templateRepo.Update(ctx, template)
}
```

Simplify `RollbackTemplate()` — pointer operation instead of content copy:

```go
// Before: copies content into a NEW version, auto-publishes the copy
// After:  re-points to the existing target version
func (s *TemplateService) RollbackTemplate(...) (*domain.TemplateVersion, error) {
    // ... find target version (same logic) ...

    // Just re-point — no content copy, no new version creation
    template.SetActiveVersion(targetVersion.ID, targetVersion.VersionNumber, rolledBackBy)
    s.templateRepo.Update(ctx, template)

    return targetVersion, nil
}
```

**`internal/modules/documents/infrastructure/repositories/template_version_repository.go`**

Update `GetLatestPublished()` to use `CurrentVersionID` (or deprecate in favor of a direct `FindByID` call in the generation service):

```go
// Option A: Generation service fetches version directly via CurrentVersionID
version, err := s.versionRepo.FindByID(ctx, *template.CurrentVersionID)

// Option B: Keep GetLatestPublished but make it a fallback
// (for backward compat if CurrentVersionID is null on old data)
```

**`internal/modules/documents/infrastructure/repositories/template_repository.go`**

Fix GORM tag `default:1` → `default:0`.

**`internal/modules/documents/domain/template_version.go`**

Make `Publish()` idempotent (allow re-activating a previously published version):

```go
func (tv *TemplateVersion) Publish(publishedBy domain.ID) error {
    now := time.Now()
    tv.Status = VersionPublished
    tv.PublishedAt = &now
    tv.PublishedBy = publishedBy
    return nil
}
```

##### Frontend Changes

**`frontend/maagi-ui/src/features/documents/components/TemplateRollbackDialog.vue`**

Replace the number input with a version picker. Currently the dialog asks for a version number as a plain integer — this is fragile and doesn't map to the actual version data:

```vue
<!-- Before: plain number input -->
<input type="number" v-model.number="targetVersion" :max="template.version_number - 1" />

<!-- After: dropdown of actual versions -->
<select v-model="targetVersionId" class="...">
  <option v-for="v in versions" :key="v.id" :value="v.id">
    v{{ v.version_number }} — {{ formatDate(v.created_at) }}
  </option>
</select>
```

Add `versions: TemplateVersion[]` prop. Update API call to send `target_version_id` instead of `target_version` number.

**`frontend/maagi-ui/src/services/documentTemplatesApi.ts`**

Update rollback types:

```typescript
// Before:
export interface RollbackTemplatePayload {
  target_version?: number
}
export interface RollbackTemplateResponse {
  new_version_id: string        // was a newly created copy
  new_version_number: number
  ...
}

// After:
export interface RollbackTemplatePayload {
  target_version_id?: string    // points to existing version
}
export interface RollbackTemplateResponse {
  version_id: string            // the existing version now active
  version_number: number
  ...
}
```

**`frontend/maagi-ui/src/features/documents/components/TemplateVersionHistory.vue`**

Add an "Active" badge on the version matching `CurrentVersionID` (instead of always marking index 0 as "Current"):

```vue
<!-- Before: assumes first version is current -->
<span v-if="index === 0" class="... bg-blue-100 text-blue-800">Current</span>

<!-- After: based on actual active version -->
<span v-if="version.id === activeVersionId" class="... bg-blue-100 text-blue-800">Active</span>
```

Add `activeVersionId` prop.

No other frontend changes needed — the auto-publish-on-upload flow remains unchanged.

##### Database Migration

```sql
-- Fix column default
ALTER TABLE documents_management.templates
ALTER COLUMN version_number SET DEFAULT 0;

-- Fix v2 bug: templates with version_number=2 but only 1 actual version
UPDATE documents_management.templates t
SET version_number = 1, updated_at = NOW()
WHERE t.is_system_template = false
  AND t.version_number = 2
  AND (SELECT COUNT(*) FROM documents_management.template_versions tv
       WHERE tv.template_id = t.id) = 1;

-- Sync version_number to match the actual published version
-- (fixes inflated counters from repeated publish/rollback cycles)
UPDATE documents_management.templates t
SET version_number = COALESCE(
    (SELECT tv.version_number
     FROM documents_management.template_versions tv
     WHERE tv.template_id = t.id AND tv.status = 'published'
     ORDER BY tv.version_number DESC LIMIT 1),
    1
), updated_at = NOW()
WHERE t.is_system_template = false
  AND t.version_number != COALESCE(
    (SELECT tv.version_number
     FROM documents_management.template_versions tv
     WHERE tv.template_id = t.id AND tv.status = 'published'
     ORDER BY tv.version_number DESC LIMIT 1),
    1
);
```

##### Full Impact Summary

| Layer | File | Change |
|-------|------|--------|
| **Domain** | `domain/template.go` | Replace `PublishVersion()` with `SetActiveVersion()` |
| **Domain** | `domain/template_version.go` | Make `Publish()` idempotent |
| **Service** | `application/services/template_service.go` | Update `PublishVersion()`; simplify `RollbackTemplate()` to pointer operation |
| **Infra** | `infrastructure/repositories/template_repository.go` | GORM tag `default:1` → `default:0` |
| **Infra** | `infrastructure/repositories/template_version_repository.go` | Update or deprecate `GetLatestPublished()` |
| **Service** | `application/services/document_generation_service.go` | Use `CurrentVersionID` directly (3 call sites) |
| **DB** | SQL migration | Fix column default, fix v2 data, sync version numbers |
| **FE** | `components/TemplateRollbackDialog.vue` | Version picker dropdown instead of number input |
| **FE** | `components/TemplateVersionHistory.vue` | "Active" badge based on `activeVersionId` prop |
| **FE** | `services/documentTemplatesApi.ts` | Update rollback payload/response types |
| **i18n** | `locales/enhanced/{en,fr}/` | Add `versions.active` key |

##### Pros/Cons

| Pros | Cons |
|------|------|
| Fixes all 4 issues | ~12 files changed |
| `VersionNumber` reflects reality | Rollback response contract changes (minor) |
| Rollback is clean (no content copies) | |
| `CurrentVersionID` becomes the source of truth | |
| Preserves auto-publish UX (Proposal C intent) | |
| No new endpoints needed | |

---

#### Approach 3: Approach 2 + Explicit "Set Active Version" Endpoint

Everything in Approach 2, plus expose the ability for agencies to pick any version as active — beyond just rollback.

##### Why This Might Be Needed

Approach 2's rollback is already a "set active version" operation internally. But the UX is framed as "rollback" — a recovery action. Some agencies may want to:
- Preview v1 and v2 side by side, then consciously choose which one to use
- Switch between seasonal/campaign template variants without the "something broke" connotation of rollback
- Test a new version, revert to the old one, then switch back to the new one

This adds a `PUT /templates/:id/active-version` endpoint and a "Use this version" button in the version history UI.

##### Additional Changes Beyond Approach 2

**Backend:**

| File | Change |
|------|--------|
| `interfaces/http/template_handler.go` | Add `SetActiveVersion` handler |
| `interfaces/http/routes.go` | Add `PUT /templates/:id/active-version` route |

```go
// PUT /api/v1/documents/templates/:id/active-version
// Body: { "version_id": "uuid" }
func (h *TemplateHandler) SetActiveVersion(c *gin.Context) {
    // Calls the same templateService.SetActiveVersion() from Approach 2's rollback
}
```

**Frontend:**

| File | Change |
|------|--------|
| `services/documentTemplatesApi.ts` | Add `setActiveVersion(templateId, versionId)` method |
| `components/TemplateVersionHistory.vue` | Add "Use this version" button per row |
| `views/TemplateManagementView.vue` | Wire `set-active-version` event |
| `composables/useTemplateManagement.ts` | Add `setActiveVersion()` |
| i18n files | Add `versions.useThisVersion`, `versions.useThisVersionConfirm` |

**Note on Proposal C alignment:** The simplified PDF proposal deprecated `POST /templates/:id/versions/:versionId/publish` because it was part of the draft→publish ceremony. This new endpoint is different — it's not about publishing a draft, it's about switching which published version is active. The auto-publish-on-upload flow remains the primary path; this is an advanced operation for agencies that want explicit version control.

##### Pros/Cons

| Pros | Cons |
|------|------|
| Everything from Approach 2 | ~5 more files than Approach 2 |
| Agencies can explicitly choose any version | Adds complexity to the version management UI |
| "Use this version" is more intuitive than "rollback" | Two ways to switch versions (rollback + set-active) — could consolidate |
| Future-proof for campaign/seasonal templates | May conflict with the "keep it simple" intent |

---

#### Approach 4: Approach 3 + Remove Content Duplication

Everything in Approach 3, plus remove `html_template` and `css_content` from the `templates` table. Content lives exclusively in `template_versions`.

##### Additional Changes Beyond Approach 3

| Layer | File | Change |
|-------|------|--------|
| **Domain** | `domain/template.go` | Remove `HTMLTemplate`, `CSSContent` fields |
| **Infra** | `template_repository.go` | Remove GORM content fields |
| **Service** | `template_service.go` | `CreateTemplate()` writes content only to version |
| **Service** | `document_generation_service.go` | Already resolves through version — minimal change |
| **Adapter** | `receipt_generator_adapter.go` | Resolve content through version |
| **DB** | Migration | Drop `html_template`, `css_content` columns |
| **FE** | `CreateTemplatePage.vue` | Read content from version, not template |
| **FE** | `InvoiceGenerationPage.vue` | Read content from version for preview |

##### Pros/Cons

| Pros | Cons |
|------|------|
| Single source of truth for content | ~25 total files |
| No sync risk between template and version | Irreversible column drop |
| Cleaner data model | Every content-read path must be audited |
| | Higher risk of breaking document generation |
| | Can be done later as follow-up |

---

### Recommendation

**Approach 2** is the recommended starting point. It fixes all 4 issues, preserves the Proposal C auto-publish simplification, and keeps the change set focused (~12 files).

The key decision is whether to also add Approach 3's explicit "Set Active Version" endpoint. The argument for it:

| Factor | Approach 2 only | Approach 2 + 3 |
|--------|-----------------|-----------------|
| **Version switching** | Via "Rollback" dialog only | Via "Rollback" or "Use this version" button |
| **UX connotation** | "Something broke, go back" | "I want this version active" |
| **Implementation cost** | ~12 files | ~17 files (+5 for the endpoint + UI button) |
| **Proposal C alignment** | Fully aligned | Minor addition beyond original scope |
| **Future flexibility** | Rollback covers most cases | Better for campaign/seasonal template management |

**Suggested phasing:**
1. **Ship Approach 2 first** — fixes all bugs, cleans up rollback, aligns version numbers
2. **Evaluate Approach 3** after agencies use the corrected rollback — if "use this version" is requested, it's a small incremental addition since the backend `SetActiveVersion` logic already exists
3. **Approach 4** (content dedup) is a separate, independent cleanup — do it when convenient, not as a blocker

---

## Migration Considerations

### Environments with Existing Data

If the API has previously run `loadDefaultTemplates()` successfully (e.g., dev environments), the templates already exist with `tenant_id = NULL`. The migration handles this in two steps:
1. **Part A**: Updates existing NULL-tenant system templates to use the system tenant ID.
2. **Part B**: `ON CONFLICT` ensures no duplicates if templates are already present.

### Environments without Existing Data (Production)

The migration seeds all 11 templates fresh with the system tenant ID. No prior filesystem loading needed.

### Template Content Updates

After this migration, updating a system template's content requires either:
1. A new SQL migration (preferred for system templates — keeps them version-controlled in git).
2. Future enhancement: admin API endpoint for system template management.

### Risks and Mitigations

| Risk | Mitigation |
|------|-----------|
| Large SQL migration file (11 templates with full HTML content) | Acceptable trade-off; migration runs once. Content is well-structured Handlebars HTML. |
| Template content diverges between git and database | System templates are immutable in the database (no tenant can edit them). Updates go through new migrations. |
| Existing template versions overwritten | `ON CONFLICT ... DO NOTHING` on `template_versions` preserves existing versions. |
| Repository query changes break template resolution | Limited to 4 query methods in one file; straightforward find-and-replace with clear test cases. |

---

## Verification Plan

1. **Dev environment**: Run migration, verify all 11 templates appear in `documents_management.templates` with `tenant_id = '00000000-0000-0000-0000-000000000001'` and `is_system_template = true`.
2. **Template resolution**: Log in as a tenant user, verify system templates appear in the template list. Create a tenant-specific override, verify it takes precedence.
3. **Immutability**: Attempt to edit/version a system template via API — confirm it is rejected.
4. **Document generation**: Generate a document for each type, confirm Handlebars rendering works with migration-seeded content.
5. **Custom template flow**: Upload a new template via `POST /api/v1/documents/setup` — confirm it works identically to before.
6. **Production deploy**: Migration runs automatically on startup. API starts without filesystem template errors.

## Recommendation

Proceed with this approach. It eliminates the production filesystem errors, replaces inconsistent NULL semantics with the system tenant pattern already used elsewhere, and requires changes to only one repository file and one service file.
