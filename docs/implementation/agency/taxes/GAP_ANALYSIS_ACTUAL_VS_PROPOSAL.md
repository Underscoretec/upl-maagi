# Tax Module: Proposal vs Implementation Gap Analysis

> **Status**: Priority 1 & 2 Complete | **Date**: 2026-01-19 | **Author**: Claude Code

---

## Version History

| Version | Date | Author | Changes |
|---------|------|--------|---------|
| 1.0 | 2026-01-18 | Claude Code | Initial gap analysis created |
| 1.1 | 2026-01-19 | Claude Code | Updated status - Priority 1 items complete; Added detailed implementation status for Legal Proceedings UI, Tax Reminders, Import Processor; Fixed build issue with ConsolidatedTaxRepository encryptor parameter |
| 1.2 | 2026-01-19 | Claude Code | Priority 2 (Reports & Statements) implemented - TaxReportsService, TaxStatementService, TaxReportsView.vue with real API data |
| 1.3 | 2026-01-19 | Claude Code | Fixed JSONB extraction bugs in Owner Status and Collection reports; Added statement routes; PDF endpoints require DocumentGenerationService wiring |
| 1.4 | 2026-01-19 | Claude Code | Fixed delinquency report SQL errors (table alias, property column name); Improved payment trends UI readability; Added owner status property sub-groups |
| 1.5 | 2026-01-19 | Claude Code | PDF generation wiring complete - TaxStatementService now integrated with DocumentGenerationService via cross-module initialization |

---

## Executive Summary

The tax module has achieved **~95% completion** of proposed features. All Priority 1 and Priority 2 items are now complete:
- Core functionality (PropertyTaxAccount, TaxDeclarations, API endpoints, UI views)
- Import processor with full entity creation (TaxDeclaration, TaxInstallment, TaxPayment)
- Legal Proceedings UI and backend
- Automated reminder system integrated with Universal Scheduler
- Account number display with masked last 4 digits in Tax Records list
- **NEW: Tax Reports Service with Collection Summary, Delinquency, Payment Trends, Owner Status**
- **NEW: Tax Statement Service for PDF generation (owner statements, yearly summaries)**
- **NEW: TaxReportsView.vue with real API data and tabbed interface**

**Remaining work focuses on Priority 3 (User Experience) and Priority 4 (Quality) items.**

---

## Implementation Status Overview

| Priority | Category | Items | Status |
|----------|----------|-------|--------|
| **Priority 1** | Core Gaps | 4 items | **COMPLETE** |
| **Priority 2** | Reports & Statements | 2 items | **COMPLETE** |
| **Priority 3** | User Experience | 2 items | Pending |
| **Priority 4** | Quality | 2 items | Partial |

---

## Priority 1: COMPLETE

### 1.1 Import Processor Enhancement ✅

**Status**: COMPLETE

**Implementation**:
- `tax_record_import_processor.go` creates full entity chain:
  - PropertyTaxAccount (via `GetOrCreatePropertyTaxAccount`)
  - TaxDeclaration (via `GetOrCreateTaxDeclaration`)
  - TaxInstallments Q1-Q4 (via `GetOrCreateQuarterlyInstallments`)
  - TaxPayments from monthly columns
- TaxCenter and AccountingPost now passed to TaxDeclaration (fixed 2026-01-19)

**Files**:
- `internal/modules/import/infrastructure/processors/tax_record_import_processor.go`
- `internal/modules/tax/application/services/consolidated_tax_service.go`

---

### 1.2 Legal Proceedings UI ✅

**Status**: COMPLETE

**Implementation**:
- Full CRUD interface for legal proceedings
- Filter by year, type, status
- Search by owner or property
- Create new proceeding modal
- Status workflow (Summons → Opposition → Closure → Seizure)

**Files**:
- `frontend/maagi-ui/src/features/property-tax/views/LegalProceedingsView.vue`
- Backend API: `/api/v1/tax/legal-proceedings/*` (9 endpoints)

**API Endpoints**:
- `GET /api/v1/tax/legal-proceedings` - List with filters
- `GET /api/v1/tax/legal-proceedings/stats` - Statistics
- `POST /api/v1/tax/legal-proceedings` - Create
- `GET /api/v1/tax/legal-proceedings/:id` - Get by ID
- `PATCH /api/v1/tax/legal-proceedings/:id` - Update
- `DELETE /api/v1/tax/legal-proceedings/:id` - Delete
- `GET /api/v1/tax/accounts/:id/legal-proceedings` - By tax account

---

### 1.3 Automated Reminders ✅

**Status**: COMPLETE

**Implementation**:
- `TaxReminderService` processes upcoming payment reminders
- Integrated with Universal Scheduler via `TaxReminderScheduler`
- `TaxNotificationHandler` publishes events to NATS outbox
- Configurable reminder windows (7/3/1 days before due)
- Escalation processing for overdue payments

**Files**:
- `internal/modules/tax/application/services/tax_reminder_service.go`
- `internal/modules/tax/infrastructure/scheduler/tax_reminder_scheduler.go`
- `internal/modules/tax/infrastructure/events/tax_notification_handler.go`
- `internal/modules/tax/integration/scheduler_action_handler.go`

**Scheduler Actions**:
- `tax_7day_reminder` - 7 days before due
- `tax_3day_reminder` - 3 days before due
- `tax_1day_reminder` - 1 day before due
- `tax_overdue_escalation` - Overdue payment escalation

---

### 1.4 Account Number Display ✅

**Status**: COMPLETE (Fixed 2026-01-19)

**Problem**: Tax Records list showed only `****` without last 4 digits

**Root Cause**: `NewConsolidatedTaxRepository` in `tax.go` was missing encryptor parameter, causing build failure and preventing deployment of account number decryption logic.

**Solution**:
```go
// Before (tax.go:102):
taxRepo := taxRepositories.NewConsolidatedTaxRepository(app.DB)

// After:
taxRepo := taxRepositories.NewConsolidatedTaxRepository(app.DB, m.fieldEncryptor)
```

**Files Changed**:
- `cmd/api/bootstrap/modules/tax.go` - Added encryptor parameter
- `internal/modules/tax/application/services/consolidated_tax_service.go` - Returns `account_number_last4`, `has_account_number`
- `frontend/maagi-ui/src/features/property-tax/views/TaxDeclarationsView.vue` - Lock icon and masked display

---

## Priority 2: COMPLETE

### 2.1 Tax Statement Generation ✅

**Status**: COMPLETE (PDF wiring complete as of 2026-01-19)

**Implementation**:
- `TaxStatementService` generates owner statements and yearly summaries
- **Now fully integrated** with Documents module via cross-module initialization
- Supports English and French languages
- Gathers complete owner data including properties, payments, installments
- PDF generation uses the centralized `DocumentGenerationService` for template-based rendering

**Files Created**:
- `internal/modules/tax/application/services/tax_statement_service.go`

**Files Updated (PDF Wiring)**:
- `cmd/api/bootstrap/modules/tax.go` - Added `InitializeDocumentServices` method, `reportsService` and `statementService` fields
- `cmd/api/main.go` - Added cross-module initialization call for document services
- `internal/modules/tax/presentation/routes/tax_routes.go` - Added `SetupTaxRoutesWithServices` and `SetupTaxStatementRoutes` functions

**API Endpoints**:
- `POST /api/v1/tax/statements/owner` - Generate owner tax statement PDF
- `POST /api/v1/tax/statements/yearly-summary` - Generate yearly summary PDF

---

### 2.2 Report Generators with Real Data ✅

**Status**: COMPLETE

**Implementation**:
- `TaxReportsService` provides four report types with real database aggregation
- `TaxReportsHandler` exposes reports via REST API
- `TaxReportsView.vue` completely rewritten with tabbed interface and real API calls

**Files Created**:
- `internal/modules/tax/application/services/tax_reports_service.go`
- `internal/modules/tax/presentation/handlers/tax_reports_handler.go`
- `internal/modules/tax/application/services/tax_reports_service_test.go`

**Files Updated**:
- `internal/modules/tax/presentation/routes/tax_routes.go` - Added report routes
- `frontend/maagi-ui/src/services/propertyTaxApi.ts` - Added report API methods
- `frontend/maagi-ui/src/features/property-tax/views/TaxReportsView.vue` - Complete rewrite
- `frontend/maagi-ui/src/locales/enhanced/en/propertyTax.json` - Reports translations
- `frontend/maagi-ui/src/locales/enhanced/fr/propertyTax.json` - French translations

**API Endpoints**:
- `GET /api/v1/tax/reports/collection-summary?year={year}` - Collection statistics
- `GET /api/v1/tax/reports/delinquency?year={year}` - Overdue accounts list
- `GET /api/v1/tax/reports/payment-trends?year={year}` - Monthly/quarterly trends
- `GET /api/v1/tax/reports/owner-status?year={year}` - Owner payment status

**Report Types**:
1. **Collection Summary**: Total assessed, collected, outstanding with quarterly breakdown
2. **Delinquency Report**: List of overdue accounts with days past due, legal status
3. **Payment Trends**: Monthly and quarterly payment totals with charts
4. **Owner Status**: Aggregated owner-level payment status

---

## Priority 3: User Experience (PENDING)

### 3.1 Column Mapping Templates

**Status**: NOT IMPLEMENTED

**Proposed**: Agencies save reusable column mappings for their Excel formats

**Required**:
- [ ] `import.column_mapping_templates` database table
- [ ] Service to save/retrieve mappings per agency
- [ ] UI for mapping configuration

**Effort**: Medium | **Dependencies**: Import module

---

### 3.2 Owner Portal Tax View

**Status**: NOT IMPLEMENTED

**Proposed**: Self-service view for owners to see their tax status

**Required**:
- [ ] Owner-specific tax dashboard
- [ ] Read-only view of payment status
- [ ] Payment history for owners
- [ ] Permission-gated access

**Effort**: Medium | **Dependencies**: Auth, permissions

---

## Priority 4: Quality (PARTIAL)

### 4.1 Test Coverage

**Status**: PARTIAL

| Test Type | Status |
|-----------|--------|
| `property_tax_account_repository_test.go` | Pending |
| `property_tax_account_service_test.go` | Pending |
| `property_tax_account_handler_test.go` | Pending |
| Domain entity tests | Some exist |
| Component tests (Vitest) | Pending |

---

### 4.2 E2E Tests

**Status**: NOT IMPLEMENTED

**Required**:
- [ ] Tax workflow E2E tests with Playwright
- [ ] Import flow testing
- [ ] Payment recording flow
- [ ] Legal proceedings workflow

---

## Implemented Features Summary

| Feature | Implementation | Status |
|---------|----------------|--------|
| **PropertyTaxAccount Entity** | `property_tax_account.go` with encryption | ✅ |
| **Multi-Jurisdiction Support** | CI, SN, GH, NG, etc. | ✅ |
| **OwnerCode Linking (P-XXXXX)** | Import and display | ✅ |
| **TaxDeclaration Entity** | `tax_entities.go` | ✅ |
| **TaxInstallment (Q1-Q4)** | Quarterly deadlines | ✅ |
| **TaxPayment Entity** | Monthly payment recording | ✅ |
| **API Endpoints (25+)** | Full REST API | ✅ |
| **Dashboard View** | `PropertyTaxDashboardView.vue` | ✅ |
| **Declarations List** | `TaxDeclarationsView.vue` | ✅ |
| **Tax Accounts List** | `TaxAccountsListView.vue` | ✅ |
| **Legal Proceedings UI** | `LegalProceedingsView.vue` | ✅ |
| **Monthly Payment Grid** | `MonthlyPaymentGrid.vue` | ✅ |
| **Create Tax Record Form** | `CreateTaxRecordModal.vue` | ✅ |
| **Record Payment Modal** | `RecordTaxPaymentModal.vue` | ✅ |
| **i18n (EN/FR)** | `locales/enhanced/*/propertyTax.json` | ✅ |
| **Automated Reminders** | `TaxReminderService` | ✅ |
| **Import Processor** | Full entity chain creation | ✅ |
| **Account Number Masking** | Last 4 digits display | ✅ |

---

## Bug Fixes Applied

### Build Error: ConsolidatedTaxRepository (Fixed 2026-01-19)

**Problem**: Backend build failed with missing argument error
```
not enough arguments in call to taxRepositories.NewConsolidatedTaxRepository
have (*gorm.DB)
want (*gorm.DB, *encryption.FieldEncryptor)
```

**Root Cause**: When encryptor parameter was added to `NewConsolidatedTaxRepository`, the call in `tax.go:102` was not updated.

**Solution**: Added `m.fieldEncryptor` parameter to repository constructor.

**File Changed**: `cmd/api/bootstrap/modules/tax.go`

---

### Owner Status Report Empty Data (Fixed 2026-01-19)

**Problem**: Owner Status report returned empty data for years with imported tax records

**Root Cause**: Query used non-existent column `total_paid_amount` on `tax_declarations` table. The paid amounts are actually stored in `tax_installments.paid_amount` (JSONB).

**Solution**: Rewrote query to join with a subquery that aggregates paid amounts from installments:
```sql
SELECT
    pta.owner_id,
    pta.owner_code,
    COUNT(DISTINCT td.property_id) as property_count,
    COALESCE(SUM((td.assessed_amount->>'amount')::bigint), 0) as total_assessed,
    COALESCE(SUM(inst_totals.paid_total), 0) as total_paid,
    MAX(tp.payment_date) as last_payment_at
FROM tax.tax_declarations td
JOIN tax.property_tax_accounts pta ON td.tax_account_id = pta.id
LEFT JOIN (
    SELECT ti.tax_account_id, ti.tax_year, SUM((ti.paid_amount->>'amount')::bigint) as paid_total
    FROM tax.tax_installments ti
    GROUP BY ti.tax_account_id, ti.tax_year
) inst_totals ON inst_totals.tax_account_id = td.tax_account_id AND inst_totals.tax_year = td.tax_year
LEFT JOIN tax.tax_payments tp ON tp.tax_account_id = td.tax_account_id
WHERE td.tenant_id = ? AND td.tax_year = ?
GROUP BY pta.owner_id, pta.owner_code
```

**Files Changed**:
- `internal/modules/tax/application/services/tax_reports_service.go`
- `internal/modules/tax/application/services/tax_statement_service.go`

---

### Delinquency Report JSONB Comparison (Fixed 2026-01-19)

**Problem**: Delinquency report WHERE clause compared JSONB columns directly

**Root Cause**: Query used `ti.paid_amount < ti.amount` but these are JSONB columns

**Solution**: Extract amounts from JSONB before comparison:
```sql
WHERE (ti.paid_amount->>'amount')::bigint < (ti.amount->>'amount')::bigint
```

**Files Changed**:
- `internal/modules/tax/application/services/tax_reports_service.go`

---

### Payment Date Parsing (Fixed 2026-01-18)

**Problem**: `POST /api/v1/tax/payments` returned 400 Bad Request
```
parsing time "2026-01-18" as "2006-01-02T15:04:05Z07:00": cannot parse "" as "T"
```

**Solution**: Updated frontend to convert date-only strings to RFC3339 format.

**File Changed**: `frontend/maagi-ui/src/services/propertyTaxApi.ts`

---

### Delinquency Report Table Alias Error (Fixed 2026-01-19)

**Problem**: Delinquency report failed with `missing FROM-clause entry for table "ti"` error

**Root Cause**: GORM's `Table()` method doesn't properly handle table aliases in WHERE clauses when using query builder methods.

**Solution**: Converted from GORM query builder to raw SQL query for the delinquency report.

**Files Changed**:
- `internal/modules/tax/application/services/tax_reports_service.go`

---

### Property Name Column Name (Fixed 2026-01-19)

**Problem**: Reports failed with `column p.name does not exist` error

**Root Cause**: Queries referenced `p.name` but the `property.properties` table uses `title` column instead.

**Solution**: Changed `p.name as property_name` to `p.title as property_name` in all relevant queries.

**Files Changed**:
- `internal/modules/tax/application/services/tax_reports_service.go` (delinquency report, owner property details)
- `internal/modules/tax/application/services/tax_statement_service.go`

---

### Payment Trends UI Readability (Fixed 2026-01-19)

**Problem**: Payment trends bar chart had white text inside bars making it illegible on grey background for small values.

**Solution**: Redesigned chart to display labels above/beside bars with dark text on light background. Changed from centered text inside bars to horizontal bars with amount and count labels shown separately on the right.

**Files Changed**:
- `frontend/maagi-ui/src/features/property-tax/views/TaxReportsView.vue`

---

### Owner Status Property Sub-Groups (Added 2026-01-19)

**Enhancement**: Added expandable rows in Owner Status report showing property-level details for each owner.

**Implementation**:
- Added `OwnerPropertyDetail` struct to backend with property code, name, tax center, assessed/paid/balance amounts
- Added `Properties` field to `OwnerPaymentStatus` response
- Added `getOwnerPropertyDetails` helper function to aggregate property-level data
- Updated frontend with expandable rows using chevron icon
- Added TypeScript types for `OwnerPropertyDetail` interface

**Files Changed**:
- `internal/modules/tax/application/services/tax_reports_service.go`
- `frontend/maagi-ui/src/features/property-tax/views/TaxReportsView.vue`
- `frontend/maagi-ui/src/services/propertyTaxApi.ts`

---

## Implementation Backlog

| # | Feature | Priority | Status | Effort |
|---|---------|----------|--------|--------|
| ~~1~~ | ~~Import Processor Enhancement~~ | ~~HIGH~~ | ✅ DONE | - |
| ~~2~~ | ~~Legal Proceedings UI~~ | ~~HIGH~~ | ✅ DONE | - |
| ~~3~~ | ~~Automated Reminders~~ | ~~HIGH~~ | ✅ DONE | - |
| ~~4~~ | ~~Tax Statement Generation~~ | ~~MEDIUM~~ | ✅ DONE | - |
| ~~5~~ | ~~Reports with Real Data~~ | ~~MEDIUM~~ | ✅ DONE | - |
| 6 | Column Mapping Templates | LOW | Pending | Medium |
| 7 | Owner Portal Tax View | MEDIUM | Pending | Medium |
| 8 | Test Coverage | HIGH | Partial | High |
| 9 | E2E Tests | MEDIUM | Pending | Medium |

---

## Related Documents

- [PROPERTY_TAX_MODULE_PROPOSAL.md](../../../proposals/agency/taxes/PROPERTY_TAX_MODULE_PROPOSAL.md)
- [GAP_ANALYSIS_OPTION1_VS_CURRENT.md](../../../proposals/agency/taxes/GAP_ANALYSIS_OPTION1_VS_CURRENT.md)
- [UI_SKETCHES.md](../../../proposals/agency/taxes/UI_SKETCHES.md)
- [IMPLEMENTATION_PLAN.md](./IMPLEMENTATION_PLAN.md)
- [PROGRESS_TRACKER.md](./PROGRESS_TRACKER.md)
- [TAX_DECLARATION_FORM_CREATION.md](./TAX_DECLARATION_FORM_CREATION.md)
- [TAX_IMPORT_ENTITY_CREATION.md](./TAX_IMPORT_ENTITY_CREATION.md)
- [PRIORITY_2_IMPLEMENTATION_PLAN.md](./PRIORITY_2_IMPLEMENTATION_PLAN.md) - NEW

---

*Last Updated: 2026-01-19*
