# Template-Workflow Integration — Implementation Progress

**Proposal:** [template-workflow-integration-proposals.md](../../../proposals/agency/templates/template-workflow-integration-proposals.md)  
**Started:** 2026-04-24  
**Status:** Complete (2026-04-25)

## Overview

Implements Proposal C (Smart Defaults) + Workflow Document Outputs from the proposal document.
Template lifecycle simplification was already shipped — this covers variant selection, workflow-triggered
document generation, and the settings UI.

## Phase Tracker

| Phase | Description | Status | Agent | Notes |
|-------|-------------|--------|-------|-------|
| 1 | Database migrations (variant, preferences, document_outputs) | Done | backend | 3 migration files |
| 2 | Domain layer (DocumentOutput, Variant, GetByVariant) | Done | backend | workflow.go, template.go, repositories.go, 4 tests pass |
| 3 | Repository layer (template variant, automation prefs) | Done | backend | Variant GORM mapping, GetByVariant impl, TemplatePreferences JSONB marshal |
| 4 | Smart template selection (enhanced getTemplate) | Done | backend | 4-step getTemplate + tenantHasStamp + 5 tests passing |
| 5 | Proforma assembler | Done | backend | proforma_assembler.go + 10 tests passing |
| 6 | Workflow document output service + ProspectApprovedHandler | Done | backend | WorkflowDocumentOutputService + ProspectApprovedHandler + 4 tests + bootstrap wiring |
| 7 | API endpoints (workflow document outputs) | Done | backend | GET/PUT workflow-outputs handler + automation settings TemplatePreferences wired |
| 8 | Frontend UI (settings component) | Done | frontend | API service + settings component + view + route + i18n (en/fr) |
| 8b | Design A: Inline expansion into WorkflowSettingsView | Done | frontend | Document outputs merged into existing workflow settings page |
| 9 | Final verification | Done | — | Build clean, 14 test packages pass, vue-tsc clean |
| 9b | Fix: workflow overrides not persisting (RLS) | Done | backend | workflow_settings_provider.go: use database.GetDB() instead of db.WithContext() |
| 10 | Phase A: Documents section on Prospect Detail | Done | frontend | EntityDocumentBrowser added to ProspectDetailView + i18n |
| 11 | Phase B: Post-transition document notification | Done | frontend | GeneratedDocumentCard + approval success modal with doc fetch |

## Files Created

| File | Phase | Purpose |
|------|-------|---------|
| `migrations/20260424000001_add_variant_to_templates.sql` | 1 | Add variant column |
| `migrations/20260424000002_add_template_preferences.sql` | 1 | Add template_preferences JSONB |
| `migrations/20260424000003_seed_workflow_document_outputs.sql` | 1 | Seed document_outputs on stages |

## Files Created (cont.)

| File | Phase | Purpose |
|------|-------|---------|
| `assemblers/proforma_assembler.go` | 5 | Prospect → proforma invoice data assembly |
| `assemblers/proforma_assembler_test.go` | 5 | 10 unit tests for proforma assembler |
| `domain/workflow_document_output_test.go` | 2 | DocumentOutput + workflow resolve tests |

## Files Created (full list)

| File | Phase | Purpose |
|------|-------|---------|
| `migrations/20260424000001_add_variant_to_templates.sql` | 1 | Add variant column to templates |
| `migrations/20260424000002_add_template_preferences.sql` | 1 | Add template_preferences JSONB to automation settings |
| `migrations/20260424000003_seed_workflow_document_outputs.sql` | 1 | Seed document_outputs on workflow stages |
| `domain/workflow_document_output_test.go` | 2 | 4 tests for DocumentOutput + workflow resolve |
| `assemblers/proforma_assembler.go` | 5 | Prospect -> proforma invoice data assembly |
| `assemblers/proforma_assembler_test.go` | 5 | 10 tests for proforma assembler |
| `services/workflow_document_output_service.go` | 6 | ProcessStageOutputs service |
| `services/workflow_document_output_service_test.go` | 6 | 4 tests for output service |
| `services/export_test.go` | 4 | Test shim for unexported getTemplate |
| `services/get_template_test.go` | 4 | 5 tests for smart template selection |
| `http/workflow_document_outputs_handler.go` | 7 | GET/PUT API handler |
| `frontend/services/workflowDocumentOutputsApi.ts` | 8 | Frontend API service |
| `frontend/components/WorkflowDocumentOutputsSettings.vue` | 8 | Settings UI component |
| `frontend/views/WorkflowDocumentOutputsView.vue` | 8 | Page wrapper view |

## Files Modified

| File | Phase | Changes |
|------|-------|---------|
| `internal/shared/domain/workflow.go` | 2 | Add DocumentOutput struct, extend StageConfig + TenantWorkflowOverrides |
| `internal/modules/documents/domain/template.go` | 2 | Add Variant field |
| `internal/modules/documents/domain/repositories.go` | 2 | Add GetByVariant to interface |
| `internal/modules/documents/domain/automation_settings.go` | 2 | Add TemplatePreferences |
| `infrastructure/repositories/template_repository.go` | 3 | Variant GORM model + GetByVariant impl |
| `infrastructure/repositories/automation_settings_repository.go` | 3 | TemplatePreferences JSONB marshal |
| `services/document_generation_service.go` | 4 | Enhanced getTemplate with variant + stamp auto-detect |
| `infrastructure/events/rental_event_handlers.go` | 6 | Add ProspectApprovedHandler + RegisterProspectDocumentHandlers |
| `interfaces/http/automation_settings_handler.go` | 7 | Wire TemplatePreferences to request/response |
| `services/automation_settings_service.go` | 7 | Wire TemplatePreferences in UpdateSettings |
| `cmd/api/bootstrap/modules/documents.go` | 5,6,7 | Wire proforma assembler, output service, event handler, routes |
| `cmd/api/bootstrap/modules/tenant.go` | 7 | Register WorkflowConfigService in ServiceRegistry |
| `frontend/router/index.ts` | 8 | Add /documents/workflow-outputs route |
| `frontend/locales/enhanced/en/documents.json` | 8 | English translations for workflow outputs |
| `frontend/locales/enhanced/fr/documents.json` | 8 | French translations for workflow outputs |

## Tests Added

| File | Phase | Coverage |
|------|-------|---------|
| `internal/shared/domain/workflow_document_output_test.go` | 2 | DocumentOutput JSON, StageConfig with outputs, resolve with overrides |

## Backward Compatibility

- Existing 3 event handlers (payment → receipt, lease → invoice, overdue → notice) remain unchanged
- Existing automation settings boolean flags continue to work
- New document_outputs on stages default to matching current behavior (receipt enabled, others disabled)
- TenantWorkflowOverrides gains optional DocumentOutputOverrides field (omitempty, no breaking change)
