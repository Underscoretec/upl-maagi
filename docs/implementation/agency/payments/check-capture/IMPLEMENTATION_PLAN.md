# Cheque Payment Capture with OCR — Implementation Plan

**Proposal:** `docs/proposals/agency/payments/cheque-payment-capture-with-ocr.md`  
**Date:** 2026-04-18  
**Status:** In Progress

---

## Overview

Implement structured cheque payment capture with OCR auto-fill, a global bank catalog,
and the missing `rental.rent_payments` ↔ `financial.payments` bridge. This fills the
empty `financial.payments` table (0 rows) by wiring the event integration that was
architecturally designed but never completed.

---

## Phase 1: Database Foundation — Bank Catalog + FK Wiring

**Goal:** Create `financial.bank_catalog`, seed CI banks, wire the FK, and backfill
historical payments.

### 1.1 Goose Migration: `financial.bank_catalog` table

File: `migrations/20260418000001_create_bank_catalog.sql`
- Table in `financial` schema (follows existing pattern)
- No RLS (global catalog, no `tenant_id`)
- `GRANT SELECT` to `app_user`
- Columns: `id`, `country`, `short_name`, `full_name`, `swift_code`, `active`
- `UNIQUE(country, short_name)`
- Index on `country WHERE active = true`

### 1.2 Goose Migration: Seed CI banks

File: `migrations/20260418000002_seed_bank_catalog_ci.sql`
- 18 banks for Côte d'Ivoire
- `ON CONFLICT DO NOTHING` for idempotency

### 1.3 Goose Migration: Wire FK + backfill

File: `migrations/20260418000003_wire_rent_payments_financial_payments.sql`
- Add FK constraint on `rental.rent_payments.payment_id → financial.payments.id`
- Add partial index on `payment_id WHERE NOT NULL`
- Backfill: INSERT into `financial.payments` from 60 paid `rent_payments` rows
- UPDATE `rent_payments.payment_id` to link them
- Idempotent: `WHERE payment_id IS NULL` guards

### 1.4 Domain Entity: `BankCatalog`

File: `internal/modules/financial/domain/bank_catalog.go`
- `BankCatalogEntry` struct with GORM tags
- `BankCatalogRepository` interface: `ListByCountry`, `Search`, `Create`

### 1.5 Repository: `BankCatalogRepository`

File: `internal/modules/financial/infrastructure/repositories/bank_catalog_repo.go`
- `ListByCountry(ctx, country)` — active banks filtered by country
- `Search(ctx, query, country)` — search by short_name or full_name
- `Create(ctx, entry)` — for admin API
- No RLS context needed (global table)

### 1.6 Bank Catalog API Handler

File: `internal/modules/financial/presentation/handlers/bank_catalog_handler.go`
- `GET /api/v1/banks?country=CI` — list banks (all authenticated users)
- `GET /api/v1/banks/search?q=BNI&country=CI` — search banks
- `POST /api/v1/admin/banks` — add bank (system admin only)
- Follows `CLAUDE-API-GUIDELINES.md`: `SendSuccessResponse`, `SendErrorResponse`, tenant from JWT

### 1.7 Routes

File: `internal/modules/financial/presentation/routes/financial_routes.go`
- Add bank catalog routes to the financial route group

### 1.8 Tests

- `bank_catalog_repo_test.go` — unit tests
- `bank_catalog_handler_test.go` — HTTP handler tests
- Migration applies cleanly on fresh DB

### 1.9 RLS Inventory Update

File: `docs/implementation/security/dynamic-credentials/rls-table-inventory.md`
- Add `financial.bank_catalog` to "Tables without tenant_id" section
- Update summary counts

---

## Bank Catalog — Cote d'Ivoire (CI)

18 banks seeded via Goose migration `20260418000002_seed_bank_catalog_ci.sql`.
The OCR check extractor (`check_extractor.go`) uses these abbreviations for fuzzy
matching against raw OCR text extracted from scanned cheques.

| # | Short Name | Full Name | SWIFT Code | OCR Match Key |
|---|-----------|-----------|------------|---------------|
| 1 | BNI | Banque Nationale d'Investissement | ABORCIAB | `BNI` |
| 2 | SIB | Societe Ivoirienne de Banque | SIBICIAB | `SIB` |
| 3 | SGBCI | Societe Generale Cote d'Ivoire | SGABCIAB | `SGBCI` |
| 4 | BICICI | Banque Internationale pour le Commerce et l'Industrie de CI | BICICIAS | `BICICI` |
| 5 | Ecobank | Ecobank Cote d'Ivoire | EABORCIA | `ECOBANK` |
| 6 | Orabank | Orabank Cote d'Ivoire | OABORCIA | `ORABANK` (via generic caps) |
| 7 | BOA | Bank of Africa Cote d'Ivoire | AFRICIAS | `BOA` |
| 8 | NSIA | NSIA Banque | NSIACIAB | `NSIA` |
| 9 | Coris | Coris Bank International Cote d'Ivoire | -- | `CORIS` |
| 10 | Bridge | Bridge Bank Group | -- | `BRIDGE` |
| 11 | UBA | United Bank for Africa Cote d'Ivoire | UNABCIAS | `UBA` |
| 12 | Versus | Versus Bank | -- | `VERSUS` |
| 13 | BACI | Banque Atlantique Cote d'Ivoire | ATLACIAM | `BACI` (via generic caps) |
| 14 | GTBank | Guaranty Trust Bank Cote d'Ivoire | -- | `GTB` |
| 15 | Access | Access Bank Cote d'Ivoire | -- | `ACCESS` (via generic caps) |
| 16 | BHCI | Banque de l'Habitat de Cote d'Ivoire | BHAOCIAB | `BHCI` (via generic caps) |
| 17 | BIAO | BIAO Cote d'Ivoire | BIAOCIAB | `BIAO` |
| 18 | SCB | Standard Chartered Bank CI | -- | `SCB` (via generic caps) |

### OCR Matching Strategy

The check extractor (`internal/shared/infrastructure/ocr/extractors/check_extractor.go`)
uses a prioritized matching approach:

1. **Structured field** -- if the OCR sidecar returns a `bank_name` field, use it directly
2. **Inline pattern** -- `Cheque <BANK> N. <NUMBER>` parsed via regex
3. **Known abbreviations** -- scan each OCR line for tokens in `knownBankAbbrevs` map
   (case-insensitive, includes CI + Senegal/UEMOA banks + generic abbreviations)
4. **`BANQUE ...` phrase** -- matches "BANQUE NATIONALE D'INVESTISSEMENT" etc.
5. **Generic ALL-CAPS** -- 2-6 char uppercase words on the first 4 lines, filtered against
   a deny-list (`FCFA`, `SARL`, `TVA`, `DATE`, etc.) to avoid false positives

The `knownBankAbbrevs` map in the extractor includes additional UEMOA/Senegal banks
(CBAO, BNDE, BHS, ATB) and generic abbreviations (BCI, BCA, BCB, BDU, BMS) for
broader regional coverage beyond CI.

### Adding New Banks

1. **Seed migration** -- create a new Goose migration (e.g., `seed_bank_catalog_sn.sql`)
   following the CI seed pattern with `ON CONFLICT DO NOTHING`
2. **Admin API** -- `POST /api/v1/admin/banks` (system admin only) for one-off additions
3. **OCR extractor** -- add the new bank abbreviation to `knownBankAbbrevs` in
   `check_extractor.go` for OCR matching (only needed for scan-based auto-detection,
   not for dropdown selection which reads from the DB catalog)

---

## Phase 2: Event Bridge -- `rental.rent_payments` <-> `financial.payments`

**Goal:** Extend `PaymentReceivedEventHandler` to create `financial.payments` rows and
link them back to `rent_payments.payment_id`.

### 2.1 Domain: `ChequeDetails` accessor

File: `internal/modules/financial/domain/payment.go`
- `ChequeDetails` struct: `Bank`, `Number`, `ScanFileID`
- `GetChequeDetails()` method on `Payment`
- `BuildPaymentMethodDetails(method, chequeBank, chequeNumber, scanID)` helper

### 2.2 Extend `PaymentReceivedEvent`

File: `internal/modules/rental/domain/events.go`
- Add `ChequeBank`, `ChequeNumber`, `ChequeScanID` optional fields to `PaymentReceivedEvent`

### 2.3 Extend `PaymentReceivedEventHandler`

File: `internal/modules/financial/infrastructure/events/payment_received_event_handler.go`
- After posting to renter ledger, create a `financial.payments` row
- Store cheque details in `payment_method_details` JSONB
- UPDATE `rental.rent_payments.payment_id` to link back
- All within the same RLS context

### 2.4 Extend Payment Service

File: `internal/modules/rental/application/services/payment_service.go`
- Accept `cheque_bank`, `cheque_number`, `cheque_scan_id` in `RecordPaymentRequest`
- Pass through the `PaymentReceivedEvent`

### 2.5 Payment Recording Handler

File: `internal/modules/rental/presentation/handlers/payment_handler.go`
- Accept cheque fields in the request DTO when `payment_method = "check"`
- Validate: if method is "check", cheque_number should be provided

### 2.6 Tests

- `payment_received_event_handler_test.go` — verify financial.payments row created + linked
- `payment_service_test.go` — verify cheque fields pass through event
- Existing tests still pass

---

## Phase 3: Receipt Templates + Assembler

**Goal:** Render structured cheque line in receipts.

### 3.1 Receipt Assembler

File: `internal/modules/documents/application/services/assemblers/lease_receipt_assembler.go`
- Load linked `financial.payments` record when building template data
- Pass `chequeBank`, `chequeNumber` to template if available
- `isChequePayment` flag (already implemented)

### 3.2 Template Updates

Already partially done — verify and finalize:
- `rent_receipt_modern.hbs` — structured cheque line + A5 format + footnote
- `rent_receipt_modern_stamped.hbs` — same changes

### 3.3 Tests

- `lease_receipt_assembler_test.go` — verify cheque data passes through to template

---

## Phase 4: Frontend — Cheque Payment Fields

**Goal:** Conditional UI for cheque payments with bank dropdown + OCR upload.

### 4.1 Cheque Payment Fields Component

File: `frontend/.../payments/ChequePaymentFields.vue`
- Shown when payment_method === 'check'
- Bank searchable dropdown (from `/api/v1/banks` API)
- Cheque number text input
- Cheque scan upload (file upload + OCR trigger)
- OCR pre-fill with confidence indicators
- i18n: EN + FR

### 4.2 Wire into Payment Recording Form

- Integrate `ChequePaymentFields` into the rent payment recording view
- Pass cheque fields to the API on submit

### 4.3 Bank Catalog API Service

File: `frontend/.../services/bankCatalogApi.ts`
- `listBanks(country)`, `searchBanks(query, country)`

### 4.4 i18n

Files: `locales/enhanced/en/payments.json`, `locales/enhanced/fr/payments.json`
- All cheque-related labels, placeholders, OCR messages

### 4.5 Tests

- `npm run type-check` — no new errors
- Production build passes

---

## Phase 5: OCR Check Extractor

**Goal:** Go-side parser for check OCR results with bank fuzzy matching.

### 5.1 Check Extractor

File: `internal/shared/infrastructure/ocr/extractors/check_extractor.go`
- Replace stub with full implementation
- Parse bank name from raw OCR text
- Fuzzy-match against `financial.bank_catalog` entries for tenant's country
- Extract cheque number (pattern: N°, No, N: followed by digits)
- Return confidence scores

### 5.2 Register Extractor

Wire `ToCheckResult` into the OCR service's extractor registry for `DocumentTypeCheck`

### 5.3 Tests

- `check_extractor_test.go` — test parsing, fuzzy matching, edge cases

---

## Phase 6: OpenAPI Spec + Final Verification

### 6.1 Update `docs/openapi.yaml`

- Add `GET /banks` endpoint
- Add `GET /banks/search` endpoint
- Add `POST /admin/banks` endpoint
- Add `BankCatalogEntry` schema
- Add cheque fields to payment recording request schema
- Add `ChequeDetails` schema under payment response

### 6.2 Final Verification

- `make test` — all Go tests pass
- `make lint` — no lint errors
- `npm run type-check` — no new TS errors
- `npx vite build` — production build passes
- Goose migrations apply cleanly
- RLS inventory up to date

---

## Parallelization

```
Phase 1 (DB + Bank API)
    │
    ├──> Phase 2 (Event bridge)  ──> Phase 3 (Templates)
    │                                    │
    │                                    └──> Phase 5 (OCR extractor)
    │
    └──────────────────────────────────> Phase 4 (Frontend)
                                             │
                                         Phase 6 (OpenAPI + verify)
```

- **Phases 1+2** are sequential (Phase 2 needs the FK from Phase 1)
- **Phase 3** depends on Phase 2 (assembler loads from financial.payments)
- **Phase 4** can start after Phase 1 (needs bank API)
- **Phase 5** is independent (Go-side only, no DB dependency)
- **Phase 6** runs last (needs all APIs finalized)

### Agent Allocation

| Phase | Agent | Dependencies |
|-------|-------|-------------|
| 1 | Backend agent A | None |
| 2 | Backend agent A | Phase 1 |
| 3 | Backend agent B | Phase 2 |
| 4 | Frontend agent | Phase 1 (bank API) |
| 5 | Backend agent B | None (can parallel with 3) |
| 6 | Main | All phases |
