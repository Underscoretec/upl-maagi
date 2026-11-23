# Cheque Payment Capture — Progress Tracker

**Plan:** `IMPLEMENTATION_PLAN.md`  
**Started:** 2026-04-18

---

## Phase 1: Database Foundation — Bank Catalog + FK Wiring

| Task | Status | Notes |
|------|--------|-------|
| 1.1 Goose: `financial.bank_catalog` table | Done | No RLS, GRANT SELECT to app_user |
| 1.2 Goose: seed CI banks (18 entries) | Done | ON CONFLICT DO NOTHING |
| 1.3 Goose: FK wiring + backfill | Done | FK + index + backfill paid rows. Fixed: added `payment_type = 'rent'` |
| 1.4 Domain: `BankCatalogEntry` entity | Done | |
| 1.5 Repository: `BankCatalogRepository` | Done | No RLS context (global table) |
| 1.6 Handler: bank catalog API | Done | 3 endpoints, API guidelines compliant |
| 1.7 Routes: wire into financial routes | Done | SetupBankCatalogRoutes |
| 1.8 Tests: repo + handler | Done | 13 handler tests pass |
| 1.9 RLS inventory update | Done | Rev 15, bank_catalog in "no tenant_id" section |

## Phase 2: Event Bridge

| Task | Status | Notes |
|------|--------|-------|
| 2.1 Domain: `ChequeDetails` on Payment | Done | On both RentPayment (metadata) and Payment (payment_method_details) |
| 2.2 Extend `PaymentReceivedEvent` | Done | ChequeBank, ChequeNumber, ChequeScanID |
| 2.3 Extend `PaymentReceivedEventHandler` | Done | Creates financial.payments + links back; non-fatal |
| 2.4 Extend payment service | Done | ProcessPaymentRequest accepts cheque fields |
| 2.5 Payment recording handler | Done | DTO updated |
| 2.6 Tests | Done | 31 event handler tests pass |

## Phase 3: Receipt Templates + Assembler

| Task | Status | Notes |
|------|--------|-------|
| 3.1 Receipt assembler: load cheque data | Done | Reads from rent_payment metadata |
| 3.2 Template updates | Done | A5 format + cheque line + footnote |
| 3.3 Tests | Done | 2 assembler tests (cheque + cash) |

## Phase 4: Frontend — Cheque Payment Fields

| Task | Status | Notes |
|------|--------|-------|
| 4.1 ChequePaymentFields component | Done | Bank dropdown + number input + scan upload with OCR |
| 4.2 Wire into payment recording form | Done | RecordPaymentModal.vue, conditional on method='check' |
| 4.3 Bank catalog API service | Done | bankCatalogApi.ts |
| 4.4 i18n (EN + FR) | Done | payments.json cheque section |
| 4.5 Build verification | Done | Production build passes |

## Phase 5: OCR Check Extractor

| Task | Status | Notes |
|------|--------|-------|
| 5.1 Check extractor implementation | Done | Full parser with bank fuzzy matching + number extraction |
| 5.2 Register extractor | Done | dispatch.go maps DocumentTypeCheck → ToCheckResult |
| 5.3 Tests | Done | 16 tests pass |

## Phase 6: OpenAPI + Final Verification

| Task | Status | Notes |
|------|--------|-------|
| 6.1 Update openapi.yaml | Done | Bank catalog + lease numbering + cheque schemas |
| 6.2 Final verification | Done | All builds + tests pass |

---

## Verification Checklist

| Check | Status |
|-------|--------|
| `go build ./...` compiles | Pass (core modules) |
| Bank catalog handler tests (13) | Pass |
| Event handler tests (31) | Pass |
| OCR extractor tests (16) | Pass |
| Receipt assembler tests (2) | Pass |
| `npx vite build` passes | Pass |
| Goose migrations syntax valid | Pass (fixed payment_type NOT NULL) |
| RLS inventory updated | Done (Rev 15) |
| OpenAPI spec updated | Done |
| API follows CLAUDE-API-GUIDELINES.md | Pass |
| All UI text uses i18n (EN + FR) | Pass |

---

## Files Created/Modified

### Goose Migrations
- `20260418000001_create_bank_catalog.sql` — table + index + GRANT
- `20260418000002_seed_bank_catalog_ci.sql` — 18 CI banks
- `20260418000003_wire_rent_payments_financial_payments.sql` — FK + backfill

### Backend
- `financial/domain/bank_catalog.go` — entity + repository interface
- `financial/domain/payment.go` — ChequeDetails accessor
- `financial/infrastructure/repositories/bank_catalog_repo.go` — GORM impl
- `financial/presentation/handlers/bank_catalog_handler.go` — 3 API endpoints
- `financial/presentation/routes/financial_routes.go` — bank routes
- `financial/infrastructure/events/payment_received_event_handler.go` — creates financial.payments + links
- `rental/domain/events.go` — cheque fields on PaymentReceivedEvent
- `rental/domain/rent_payment.go` — ChequePaymentDetails on metadata
- `rental/application/services/payment_service.go` — cheque fields in ProcessPaymentRequest
- `documents/application/services/assemblers/lease_receipt_assembler.go` — cheque data in template
- `shared/infrastructure/ocr/extractors/check_extractor.go` — full OCR parser
- `shared/infrastructure/ocr/extractors/dispatch.go` — extractor registry
- `cmd/api/bootstrap/modules/financial.go` — wiring

### Frontend
- `services/bankCatalogApi.ts` — bank API service
- `features/payments/components/ChequePaymentFields.vue` — cheque UI
- `features/leases/components/RecordPaymentModal.vue` — wired cheque fields
- `features/renters/services/paymentApi.ts` — cheque params
- `locales/enhanced/en/payments.json` — EN cheque i18n
- `locales/enhanced/fr/payments.json` — FR cheque i18n

### Docs
- `docs/openapi.yaml` — bank catalog + lease numbering + cheque schemas
- `docs/implementation/security/dynamic-credentials/rls-table-inventory.md` — Rev 15
- Receipt templates — A5 format + structured cheque line + footnote
