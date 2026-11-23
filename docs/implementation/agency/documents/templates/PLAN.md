# Implementation Plan: Template Versioning & System Tenant (Approach 3)

**Date**: 2026-03-19
**Branch**: `fix/agency-bugs`
**Proposal**: `docs/proposals/agency/portal/documents/templates/database-template-migration-proposal.md`

---

## Overview

Implement Approach 3 from the proposal: Fix the v2 GORM bug, make `CurrentVersionID` the source of truth for version resolution, simplify rollback to a pointer operation, update system templates to use system tenant ID, and add an explicit "Set Active Version" endpoint.

## Phases

### Phase 1: Domain Layer Changes

**1.1** Add `SystemTenantID` constant to `internal/shared/domain/constants.go` (new file).

**1.2** Update `internal/modules/documents/domain/template.go`:
- Replace `PublishVersion()` with `SetActiveVersion(versionID, versionNumber, userID)` that assigns (not increments) the version number.
- Update `NewTemplate()` validation: require tenant ID for all templates (system templates use system tenant ID).

**1.3** Update `internal/modules/documents/domain/template_version.go`:
- Make `Publish()` idempotent — remove the "already published" error. Allow re-activating previously published versions.

**1.4** Add domain unit tests:
- `internal/modules/documents/domain/template_test.go` — test `SetActiveVersion()`, `NewTemplate()` validation.
- `internal/modules/documents/domain/template_version_test.go` — test idempotent `Publish()`.

### Phase 2: Infrastructure Layer Changes

**2.1** Fix GORM tag in `internal/modules/documents/infrastructure/repositories/template_repository.go`:
- Change `VersionNumber int gorm:"column:version_number;default:1"` → `default:0`.

**2.2** Update repository queries to use system tenant ID instead of `IS NULL`:
- `FindByID()` line 123: `tenant_id IS NULL` → `tenant_id = ?` with `SystemTenantID`.
- `List()` line 140: same pattern.
- `GetDefault()` line 218: system default fallback uses `SystemTenantID`.
- `SetAsDefault()` comment update.

**2.3** Update `document_generation_service.go` (3 call sites at lines 143, 332, 847):
- Replace `GetLatestPublished()` with `CurrentVersionID`-based resolution:
  - Use `template.CurrentVersionID` → `versionRepo.FindByID()`.
  - Fall back to `GetLatestPublished()` for backward compat with old data.

### Phase 3: Service Layer Changes

**3.1** Update `internal/modules/documents/application/services/template_service.go`:
- `PublishVersion()`: Call `template.SetActiveVersion()` instead of `template.PublishVersion()`.
- `RollbackTemplate()`: Simplify to pointer operation — re-point `CurrentVersionID` to target version, no content copy.
- Immutability guards: Replace `template.TenantID.IsEmpty() || template.IsSystemTemplate` with just `template.IsSystemTemplate` in `UpdateTemplate()`, `CreateNewVersion()`, `PublishVersion()`, `SetAsDefaultTemplate()`, `DeleteTemplate()`, `RollbackTemplate()`.

**3.2** Add `SetActiveVersion()` method to `TemplateService`:
- Validates ownership, system template protection.
- Calls `template.SetActiveVersion()` and saves.

**3.3** Add service-level tests for rollback and SetActiveVersion.

### Phase 4: Command & HTTP Handler Layer

**4.1** Create `internal/modules/documents/application/commands/set_active_version_command.go`:
- `SetActiveVersionCommand` struct with `TemplateID`, `VersionID`, `TenantID`, `SetBy`.
- `SetActiveVersionHandler` that calls `templateService.SetActiveVersion()`.

**4.2** Update `internal/modules/documents/interfaces/http/template_handler.go`:
- Add `SetActiveVersion` HTTP handler method (`PUT /templates/:id/active-version`).
- Wire the new `SetActiveVersionHandler` into the handler struct.

**4.3** Update `internal/modules/documents/interfaces/http/routes.go`:
- Add `v1.PUT("/templates/:id/active-version", rt.templateHandler.SetActiveVersion)`.

**4.4** Update `cmd/api/bootstrap/modules/documents.go`:
- Wire `SetActiveVersionHandler` into `TemplateHandler`.

### Phase 5: Database Migration

**5.1** Create `internal/infrastructure/database/migrations/YYYYMMDDHHMMSS_fix_template_versioning.sql`:
- Fix column default: `ALTER COLUMN version_number SET DEFAULT 0`.
- Fix v2 bug: Update templates with `version_number=2` but only 1 actual version.
- Sync `version_number` to match actual published version for all custom templates.
- Update system templates from `tenant_id IS NULL` to system tenant ID.
- Update RLS policy to use system tenant ID instead of `tenant_id IS NULL`.

### Phase 6: Frontend Changes (maagi-ui)

**6.1** Update `frontend/maagi-ui/src/services/documentTemplatesApi.ts`:
- Add `setActiveVersion(templateId, versionId)` method.
- Update `RollbackTemplatePayload` to use `target_version_id`.

**6.2** Update `frontend/maagi-ui/src/features/documents/composables/useTemplateManagement.ts`:
- Add `setActiveVersion(templateId, versionId)` method.

**6.3** Update `frontend/maagi-ui/src/features/documents/components/TemplateVersionHistory.vue`:
- Add "Active" badge based on `activeVersionId` prop (instead of `index === 0`).
- Add "Use this version" button per version row.

**6.4** Update `frontend/maagi-ui/src/features/documents/components/TemplateRollbackDialog.vue`:
- Replace number input with version picker dropdown.

**6.5** Update `frontend/maagi-ui/src/features/documents/views/TemplateManagementView.vue`:
- Wire `set-active-version` event from TemplateVersionHistory.

**6.6** Update i18n files (`en/documents.json`, `fr/documents.json`):
- Add `versions.active`, `versions.useThisVersion`, `versions.useThisVersionConfirm` keys.

---

## Template Card Actions (UI)

Each template card in the management view displays action icons (left to right):

| # | Icon | Action | Visibility | API Call | Description |
|---|------|--------|-----------|----------|-------------|
| 1 | Document arrow | Generate Document | All templates | `POST /api/v1/documents/generate` | Generate a PDF using this template |
| 2 | Pencil | Upload New Version | Non-system only | `POST /api/v1/templates/:id/versions` | Upload new `.hbs` file as next version (file read client-side, sent as JSON) |
| 3 | Clock | Version History | All templates | `GET /api/v1/templates/:id/versions` | Shows version timeline; each version has "Use this version" (`PUT /api/v1/templates/:id/active-version`) |
| 4 | Return arrow | Rollback | All templates | `POST /api/v1/templates/:id/rollback` | Revert active version to a previous one (pointer re-point, no content copy) |
| 5 | Duplicate | Clone | All templates | `POST /api/v1/templates/:id/clone` | Create a copy of this template under a new name |
| 6 | Eye / Eye-slash | Toggle Active | Non-system only | `PUT /api/v1/templates/:id` | Activate or deactivate the template |
| 7 | Trash | Delete | Non-system only | `DELETE /api/v1/templates/:id` | Delete the template (cannot delete system templates) |

**Setup Template** (header button): `POST /api/v1/documents/setup` — multipart upload to create a brand-new template with auto-publish.

---

## Template Status Badges

### Badge Definitions

| Badge | Field | Description |
|-------|-------|-------------|
| **Active** | `is_active = true` | Template is available for use. When active, the template appears in document generation dropdowns and can be selected by users. |
| **Inactive** | `is_active = false` | Template is hidden from document generation. Existing documents that used this template are unaffected, but no new documents can be generated with it. Toggled via the eye icon. |
| **Default** | `is_default = true` | The auto-selected template when generating a document of this type. There can be **at most one default per tenant per document type** (enforced by unique partial index `idx_unique_default_template_per_tenant_document_type`). When a user generates an invoice without specifying a template, the default invoice template is used. |
| **System** | `is_system_template = true` | Shipped with MAAGI and owned by the system tenant (`00000000-0000-0000-0000-000000000001`). System templates cannot be edited, deleted, or deactivated by agency users. They serve as built-in defaults that every tenant can use. Agencies can clone a system template to create a customizable copy. |

### Badge Combinations

| Combination | Meaning | Example |
|-------------|---------|---------|
| Active | Custom template, available for use, not the default | A secondary invoice layout |
| Active + Default | Custom template, auto-selected for its document type | Agency's preferred lease agreement |
| Active + System | Built-in template, available but not the default for this tenant | System invoice template after agency set their own default |
| Active + Default + System | Built-in template that is the auto-selected default | System lease template (no agency override exists) |
| Inactive | Template disabled by agency, hidden from generation | Retired seasonal notice template |
| *(no badge)* | Should not occur — every template is at least Active or Inactive | — |

### How "Default" Works

1. **One default per tenant per document type**: The database enforces `UNIQUE(tenant_id, document_type) WHERE is_default = true` for tenant templates, and a separate index for system templates.
2. **Tenant default overrides system default**: When generating a document, the system first looks for a tenant-specific default. If none exists, it falls back to the system default for that document type.
3. **Setting a new default**: When a template is set as default (via `POST /api/v1/templates/:id/set-default`), all other templates of the same document type in the same tenant have `is_default` cleared atomically in a transaction.
4. **System templates as defaults**: System templates serve as the fallback default. If an agency hasn't set their own default for a document type, the system template is used.

### How "Active" vs "Default" Differ

| Aspect | Active | Default |
|--------|--------|---------|
| **Purpose** | Controls visibility/availability | Controls auto-selection |
| **Scope** | Per template | Per tenant + document type |
| **Cardinality** | Any number of templates can be active | At most one per document type per tenant |
| **Effect of disabling** | Template disappears from generation options | Another template must be set as default, or system default is used |
| **Relationship** | A default template must also be active | An active template is not necessarily the default |

### Version-Level Statuses (inside Version History panel)

| Badge | Field | Description |
|-------|-------|-------------|
| **Draft** | `status = 'draft'` | New version uploaded but not yet published. Cannot be used for document generation. |
| **Published** | `status = 'published'` | Version has been finalized and is eligible for use. Multiple versions can be published. |
| **Active** | `current_version_id = version.id` | The specific published version currently used for document generation. Only one version is active at a time. Set via "Use this version" button or `PUT /api/v1/templates/:id/active-version`. |

---

## File Impact Summary

| # | File | Action | Phase |
|---|------|--------|-------|
| 1 | `internal/shared/domain/constants.go` | **New** | 1.1 |
| 2 | `internal/modules/documents/domain/template.go` | **Modify** | 1.2 |
| 3 | `internal/modules/documents/domain/template_version.go` | **Modify** | 1.3 |
| 4 | `internal/modules/documents/domain/template_test.go` | **New** | 1.4 |
| 5 | `internal/modules/documents/domain/template_version_test.go` | **New** | 1.4 |
| 6 | `internal/modules/documents/infrastructure/repositories/template_repository.go` | **Modify** | 2.1, 2.2 |
| 7 | `internal/modules/documents/application/services/document_generation_service.go` | **Modify** | 2.3 |
| 8 | `internal/modules/documents/application/services/template_service.go` | **Modify** | 3.1, 3.2 |
| 9 | `internal/modules/documents/application/services/template_service_test.go` | **New** | 3.3 |
| 10 | `internal/modules/documents/application/commands/set_active_version_command.go` | **New** | 4.1 |
| 11 | `internal/modules/documents/interfaces/http/template_handler.go` | **Modify** | 4.2 |
| 12 | `internal/modules/documents/interfaces/http/routes.go` | **Modify** | 4.3 |
| 13 | `cmd/api/bootstrap/modules/documents.go` | **Modify** | 4.4 |
| 14 | `internal/infrastructure/database/migrations/20260319000001_fix_template_versioning.sql` | **New** | 5.1 |
| 15 | `frontend/maagi-ui/src/services/documentTemplatesApi.ts` | **Modify** | 6.1 |
| 16 | `frontend/maagi-ui/src/features/documents/composables/useTemplateManagement.ts` | **Modify** | 6.2 |
| 17 | `frontend/maagi-ui/src/features/documents/components/TemplateVersionHistory.vue` | **Modify** | 6.3 |
| 18 | `frontend/maagi-ui/src/features/documents/components/TemplateRollbackDialog.vue` | **Modify** | 6.4 |
| 19 | `frontend/maagi-ui/src/features/documents/views/TemplateManagementView.vue` | **Modify** | 6.5 |
| 20 | `frontend/maagi-ui/src/locales/enhanced/en/documents.json` | **Modify** | 6.6 |
| 21 | `frontend/maagi-ui/src/locales/enhanced/fr/documents.json` | **Modify** | 6.6 |

---

## Verification Checklist

- [ ] `make test` passes — all unit tests green
- [ ] Domain tests cover `SetActiveVersion`, idempotent `Publish`, `NewTemplate` validation
- [ ] Service tests cover rollback-as-pointer, SetActiveVersion, immutability guards
- [ ] `make build` succeeds
- [ ] SQL migration is idempotent (can run multiple times safely)
- [ ] Frontend builds without TypeScript errors
