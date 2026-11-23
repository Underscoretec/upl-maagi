# Cheque Payment Capture with OCR Integration

**Status:** Proposal  
**Date:** 2026-04-18  
**Author:** Engineering

## Problem

When rent is paid by cheque, the agent manually types the bank name and cheque number
into a free-text field. This data ends up as an unstructured string in the receipt
(e.g., "Cheque BNI N° 0073141"). There is no structured capture, no cheque scan
attachment, and no validation. The current templates already display the payment method
but lack the bank/number breakdown.

Additionally, there is no scan of the physical cheque stored with the payment record,
which is needed for audit and reconciliation.

## Proposed Solution

### Overview

When the payment method is **"Chèque"**, the payment recording UI shows:

1. **Bank name** — searchable dropdown from a reference catalog, with free-text fallback
2. **Cheque number** — text input
3. **Cheque scan** — file upload (image or PDF of the cheque)
4. **OCR auto-fill** — uploading the scan triggers OCR extraction, pre-filling bank and
   number fields with agent confirmation

### User Flow

```
Agent selects payment method: "Chèque"
    ↓
Additional fields appear: Bank, Cheque Number, Scan Upload
    ↓
Agent uploads cheque photo/scan
    ↓
OCR extracts text from cheque image
    ↓
Parser fuzzy-matches bank name against reference catalog (tenant's country)
Parser extracts cheque number (pattern: N°, No, N: followed by digits)
    ↓
Pre-fill fields with confidence indicators:
  Bank:   "BNI"      ✓ high confidence (exact match)
  Number: "0073141"  ✓ high confidence (clear digits)
    ↓
Agent confirms or corrects
    ↓
Payment saved with structured cheque data + scan attachment
    ↓
Receipt template renders:
  "Mode de règlement : Chèque BNI N° 0073141"
  "*Quittance valable sous réserve de l'encaissement effectif du chèque"
```

---

## Bank Reference Catalog

### Approach: Extend Existing Patterns

The codebase already has several patterns for reference data:

- **`tenant.regulatory_profiles`** — system-level, seeded per region/country, not tenant-scoped
- **`financial.vendors`** — tenant-scoped, stores `bank_details` as JSONB
- **`financial.bank_accounts`** — tenant's own bank accounts with `bank_name` free text
- **Contractor/Renter/Owner entities** — inline `bank_name` as VARCHAR or JSONB

None of these serve as a global bank catalog. Rather than creating a new schema, we add
a **`financial.bank_catalog`** table following the `financial.expense_categories` pattern
(global seed + no tenant-scoping since banks are public institutions).

### Data Model

```sql
-- Goose migration: YYYYMMDDHHMMSS_create_bank_catalog.sql

-- +goose Up
-- Global bank reference catalog. Seeded per country, shared across all tenants.
-- No tenant_id — banks are public institutions, not tenant-specific data.
-- No RLS — read-only access for all authenticated users.

CREATE TABLE IF NOT EXISTS financial.bank_catalog (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    country     VARCHAR(2) NOT NULL,          -- ISO 3166-1 alpha-2: CI, SN, ML, BF, etc.
    short_name  VARCHAR(50) NOT NULL,         -- BNI, SIB, SGBCI
    full_name   VARCHAR(200) NOT NULL,        -- Banque Nationale d'Investissement
    swift_code  VARCHAR(11),                  -- SWIFT/BIC (optional)
    active      BOOLEAN NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(country, short_name)
);

-- No RLS (global catalog, read-only by all tenants)
-- Grant read-only to app_user
GRANT SELECT ON financial.bank_catalog TO app_user;

-- Index for country filtering
CREATE INDEX IF NOT EXISTS idx_bank_catalog_country
    ON financial.bank_catalog(country) WHERE active = true;

COMMENT ON TABLE financial.bank_catalog IS
    'Global bank reference catalog. Seeded per country. Not tenant-scoped — banks '
    'are public institutions shared across all tenants in the same country.';
```

### Why Not Tenant-Scoped

- Banks are public institutions — BNI is BNI for every agency in Côte d'Ivoire
- Avoids N copies of the same data (one per tenant)
- An admin API allows adding banks without a migration
- The free-text fallback covers unlisted banks (agent types "Other: XYZ Bank")

### Why Not a New Schema

Following the existing pattern: financial reference data lives in the `financial` schema
alongside `expense_categories`, `bank_accounts`, and `vendors`. No new schema needed.

### Seed Data: Côte d'Ivoire (Primary Market)

```sql
-- Goose migration: YYYYMMDDHHMMSS_seed_bank_catalog_ci.sql

-- +goose Up
INSERT INTO financial.bank_catalog (country, short_name, full_name, swift_code) VALUES
    ('CI', 'BNI',     'Banque Nationale d''Investissement',          'ABORCIAB'),
    ('CI', 'SIB',     'Société Ivoirienne de Banque',                'SIBICIAB'),
    ('CI', 'SGBCI',   'Société Générale Côte d''Ivoire',             'SGABCIAB'),
    ('CI', 'BICICI',  'Banque Internationale pour le Commerce et l''Industrie de Côte d''Ivoire', 'BICICIAS'),
    ('CI', 'Ecobank', 'Ecobank Côte d''Ivoire',                     'EABORCIA'),
    ('CI', 'Orabank', 'Orabank Côte d''Ivoire',                     'OABORCIA'),
    ('CI', 'BOA',     'Bank of Africa Côte d''Ivoire',               'AFRICIAS'),
    ('CI', 'NSIA',    'NSIA Banque',                                 'NSIACIAB'),
    ('CI', 'Coris',   'Coris Bank International Côte d''Ivoire',     NULL),
    ('CI', 'Bridge',  'Bridge Bank Group',                           NULL),
    ('CI', 'UBA',     'United Bank for Africa Côte d''Ivoire',       'UNABCIAS'),
    ('CI', 'Versus',  'Versus Bank',                                 NULL),
    ('CI', 'BACI',    'Banque Atlantique Côte d''Ivoire',            'ATLACIAM'),
    ('CI', 'GTBank',  'Guaranty Trust Bank Côte d''Ivoire',          NULL),
    ('CI', 'Access',  'Access Bank Côte d''Ivoire',                  NULL),
    ('CI', 'BHCI',    'Banque de l''Habitat de Côte d''Ivoire',      'BHAOCIAB'),
    ('CI', 'BIAO',    'BIAO Côte d''Ivoire',                        'BIAOCIAB'),
    ('CI', 'SCB',     'Standard Chartered Bank CI',                  NULL)
ON CONFLICT (country, short_name) DO NOTHING;

-- +goose Down
DELETE FROM financial.bank_catalog WHERE country = 'CI';
```

New countries are added with similar seed migrations as tenants onboard from those markets.

---

## Payment Data Model — Bridging `rental.rent_payments` and `financial.payments`

### Current State

The codebase has two payment tables:

| Table | Rows | Purpose |
|-------|------|---------|
| `rental.rent_payments` | 57,448 | Rent payment tracking — lease-specific (period, due date, late fees) |
| `financial.payments` | 0 | General-purpose payment processing — provider integration, compliance, method details |

`rental.rent_payments` has a `payment_id UUID` column intended to link to `financial.payments`,
but it is **NULL for all 57K rows** — the linkage was never wired.

### Root Cause: Missing Event-Driven Integration

The architecture **was designed** for this integration but it's incomplete:

1. **Event exists**: `PaymentReceivedEvent` (`rental.payment.received`) is defined in
   `rental/domain/events.go` and published by `payment_service.go` via the outbox.

2. **Financial handler exists**: `PaymentReceivedEventHandler` in
   `financial/infrastructure/events/payment_received_event_handler.go` subscribes to
   `rental.payment.received` and posts entries to the **renter's ledger** via `LedgerService`.

3. **Missing step**: The financial handler posts to the ledger but **never creates a
   `financial.payments` row**. It should be creating one and linking it back.

4. **Other subscribers exist**: The owner module (`rental_event_handler.go`) and documents
   module (`rental_event_handlers.go`) also subscribe to this event for statement sync
   and receipt generation respectively.

### The Gap

```
rental.payment_service.RecordPayment()
    ↓ publishes PaymentReceivedEvent via outbox
    ↓
    ├─→ financial/PaymentReceivedEventHandler  → posts to renter LEDGER ✓
    │                                          → creates financial.payments row ✗ MISSING
    │                                          → sets rent_payments.payment_id ✗ MISSING
    ├─→ owner/RentalEventHandler               → syncs to owner statement ✓
    └─→ documents/RentalEventHandler           → generates receipt PDF ✓
```

### Proposed Fix

Extend `PaymentReceivedEventHandler` to also create a `financial.payments` row and link it
back to `rental.rent_payments.payment_id`. This fills the empty table organically as payments
are recorded going forward.

```go
// In PaymentReceivedEventHandler.Handle(), after posting to ledger:

// 1. Create financial.payments row
financialPayment := &financialDomain.Payment{
    TenantID:      data.TenantID,
    PaymentNumber: fmt.Sprintf("PAY-%s", data.PaymentID.String()[:8]),
    PaymentMethod: data.PaymentMethod,
    Amount:        data.AmountPaid.Float64(),
    Currency:      data.AmountPaid.Currency,
    AmountJSON:    data.AmountPaid,
    PaymentDate:   data.PaidAt,
    PayerID:       &renterID,  // from lease lookup
    Status:        "completed",
    Category:      "rent_payment",
    PaymentMethodDetails: buildMethodDetails(data),  // cheque bank/number if applicable
    // ... other fields
}
err = financialPaymentRepo.Create(rlsCtx, financialPayment)

// 2. Link back to rent_payments
err = db.Exec("UPDATE rental.rent_payments SET payment_id = ? WHERE id = ?",
    financialPayment.ID, data.PaymentID).Error
```

### Why This Approach is Safe

- **No breaking changes**: `financial.payments` has 0 rows — nothing depends on it yet
- **Forward-only**: only new payments create rows; legacy 57K rows keep `payment_id = NULL`
- **Event-driven**: fits the existing NATS/outbox architecture, no synchronous coupling
- **Backfill option**: a one-time migration could create `financial.payments` rows for
  historical rent payments if needed (low priority since they don't need cheque details)

### Cheque Details in `financial.payments.payment_method_details`

`financial.payments` already has `payment_method_details JSONB` — designed for exactly this.
Cheque-specific data is stored there, not as new columns:

```json
// Cheque
{ "cheque_bank": "BNI", "cheque_number": "0073141", "cheque_scan_id": "file-uuid" }

// Mobile money (future)
{ "provider": "Orange Money", "phone": "+225...", "transaction_id": "OM12345" }

// Bank transfer (future)
{ "bank": "SIB", "iban": "CI93...", "reference": "VIR-2026-042" }
```

This JSONB approach naturally accommodates different payment methods without schema changes.

### Migration: Wire FK and Index

```sql
-- Goose migration: YYYYMMDDHHMMSS_wire_rent_payments_to_financial_payments.sql

-- +goose Up
-- Add FK constraint (the column already exists, just not constrained)
ALTER TABLE rental.rent_payments
ADD CONSTRAINT fk_rent_payments_financial_payment
    FOREIGN KEY (payment_id) REFERENCES financial.payments(id)
    ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_rent_payments_payment_id
    ON rental.rent_payments(payment_id) WHERE payment_id IS NOT NULL;

COMMENT ON COLUMN rental.rent_payments.payment_id IS
    'Links to the financial.payments record containing payment method details, '
    'provider info, and cheque data. NULL for legacy payments recorded before this linkage.';

-- +goose Down
ALTER TABLE rental.rent_payments DROP CONSTRAINT IF EXISTS fk_rent_payments_financial_payment;
DROP INDEX IF EXISTS rental.idx_rent_payments_payment_id;
```

### Domain Entity

No new columns on `RentPayment`. The cheque details live on `financial.Payment`:

```go
// In financial/domain/payment.go — PaymentMethodDetails is already JSONB
// Typed accessor for cheque-specific data:

type ChequeDetails struct {
    Bank       string  `json:"cheque_bank"`
    Number     string  `json:"cheque_number"`
    ScanFileID *string `json:"cheque_scan_id,omitempty"`
}

func (p *Payment) GetChequeDetails() *ChequeDetails {
    if p.PaymentMethodDetails == nil {
        return nil
    }
    var details ChequeDetails
    if err := json.Unmarshal(p.PaymentMethodDetails, &details); err != nil {
        return nil
    }
    if details.Bank == "" && details.Number == "" {
        return nil
    }
    return &details
}
```

### Receipt Assembler

The `lease_receipt_assembler.go` loads the linked `financial.payments` record when building
template data:

```go
if payment.PaymentID != nil {
    financialPayment, _ := financialPaymentRepo.GetByID(ctx, *payment.PaymentID)
    if financialPayment != nil {
        if cheque := financialPayment.GetChequeDetails(); cheque != nil {
            data["chequeBank"] = cheque.Bank
            data["chequeNumber"] = cheque.Number
        }
    }
}
```

### One-Time Backfill: Populate `financial.payments` from Existing Rent Payments

A Goose migration creates `financial.payments` rows for all **paid** rent payments
and links them via `payment_id`. This brings historical data into the financial table
so reporting and audit are complete from day one.

**Scope:** Only `status = 'paid'` rows (60 in dev, varies per environment). Pending
payments (57K+) are skipped — they'll get a `financial.payments` row when they're
eventually paid through the event handler.

```sql
-- Goose migration: YYYYMMDDHHMMSS_backfill_financial_payments_from_rent_payments.sql

-- +goose Up
-- Backfill financial.payments from paid rent_payments that don't already have a link.
-- Uses a CTE to generate the financial payment rows, then updates rent_payments.payment_id.

-- Step 1: Insert financial.payments rows for paid rent_payments
INSERT INTO financial.payments (
    id, tenant_id, payment_number, payment_method, amount, currency,
    amount_json, payment_date, status, reference_number, category,
    contract_id, created_at, created_by
)
SELECT
    gen_random_uuid(),
    rp.tenant_id,
    'PAY-' || LEFT(rp.id::text, 8),
    COALESCE(rp.payment_method, 'other'),
    COALESCE((rp.amount_paid->>'amount')::numeric, 0),
    COALESCE(rp.amount_paid->>'currency', 'XOF'),
    COALESCE(rp.amount_paid, '{}'::jsonb),
    COALESCE(rp.paid_date::date, rp.payment_date, rp.created_at::date),
    'completed',
    rp.reference_number,
    'rent_payment',
    rp.lease_id,
    rp.created_at,
    rp.created_by
FROM rental.rent_payments rp
WHERE rp.status = 'paid'
  AND rp.payment_id IS NULL;

-- Step 2: Link rent_payments.payment_id to the newly created financial.payments rows.
-- Match by tenant_id + payment_number (which encodes the rent_payment UUID prefix).
UPDATE rental.rent_payments rp
SET payment_id = fp.id
FROM financial.payments fp
WHERE fp.payment_number = 'PAY-' || LEFT(rp.id::text, 8)
  AND fp.tenant_id = rp.tenant_id
  AND fp.category = 'rent_payment'
  AND rp.status = 'paid'
  AND rp.payment_id IS NULL;

-- +goose Down
-- Remove backfilled links
UPDATE rental.rent_payments
SET payment_id = NULL
WHERE payment_id IN (
    SELECT id FROM financial.payments
    WHERE category = 'rent_payment'
    AND payment_number LIKE 'PAY-%'
);

-- Remove backfilled financial.payments rows
DELETE FROM financial.payments
WHERE category = 'rent_payment'
  AND payment_number LIKE 'PAY-%';
```

**Safety:**
- `WHERE rp.payment_id IS NULL` ensures idempotency — re-running won't create duplicates
- `WHERE rp.status = 'paid'` skips the 57K pending rows
- Down migration cleanly removes only backfilled rows (identifiable by `PAY-` prefix + `rent_payment` category)
- No lock contention — `pending` rows are untouched

### Unintended Consequences — Risk Assessment

| Risk | Mitigation |
|------|------------|
| FK constraint on 57K NULL rows | Safe — `ON DELETE SET NULL` + NULL is allowed |
| Event handler does more work per payment | Ledger post already runs; one additional INSERT is negligible |
| `financial.payments` starts accumulating rows | Expected — that's the table's purpose |
| Backfill creates 60 rows in financial.payments | Correct — matches the 60 paid rent_payments |
| Cross-module write (financial handler writes rental table) | Already precedented — owner module updates owner statements from rental events |

---

## OCR Cheque Parsing

### Extraction Logic

When a cheque scan is uploaded, the OCR sidecar extracts text. A Go-side parser
processes the raw text to find structured data:

```go
// In internal/shared/infrastructure/ocr/extractors/cheque_extractor.go

type ChequeExtraction struct {
    BankName     string  `json:"bank_name"`
    BankMatch    string  `json:"bank_match"`    // matched short_name from catalog
    ChequeNumber string  `json:"cheque_number"`
    Confidence   float64 `json:"confidence"`    // 0.0 – 1.0
}

func ExtractChequeData(rawText string, bankCatalog []BankEntry) *ChequeExtraction {
    // 1. Fuzzy-match bank name against catalog entries
    //    - Try exact match on short_name first (BNI, SIB, etc.)
    //    - Then partial match on full_name
    //    - Score by Levenshtein distance or string containment
    
    // 2. Extract cheque number
    //    - Pattern: N°\s*(\d+), No\s*(\d+), N:\s*(\d+)
    //    - Also: Chèque\s+\w+\s+N°?\s*(\d+) (bank name followed by number)
    //    - Take the longest digit sequence near a "N°" marker
    
    // 3. Compute confidence
    //    - High (>0.9): exact bank short_name match + clear number pattern
    //    - Medium (0.6-0.9): partial bank match or ambiguous number
    //    - Low (<0.6): no bank match, number guessed from context
}
```

### Matching Strategy

1. **Exact match**: OCR text contains "BNI" → match `bank_catalog.short_name = 'BNI'`
2. **Fuzzy match**: OCR text contains "BANQUE NAT" → partial match on `full_name ILIKE '%banque nat%'`
3. **No match**: return raw text, confidence < 0.5, agent must manually select

The catalog is filtered by the tenant's country (derived from `tenant.organizations.country`
or the regulatory profile's country array).

---

## API Endpoints

### Bank Catalog (Read-Only)

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/v1/banks?country=CI` | List banks for a country (filtered by tenant's country by default) |
| `GET` | `/api/v1/banks/search?q=BNI` | Search banks by name |

No auth-level restriction — all authenticated users can read the catalog.
Admin-only endpoint for adding banks:

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/api/v1/admin/banks` | Add a bank to the catalog (system admin only) |

### OCR Extraction (Existing Endpoint — No New Route)

The generic OCR endpoint already exists and supports `document_type: "check"`:

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/api/v1/ocr/extract` | Synchronous OCR extraction (existing) |

The `document_type` parameter determines which Go-side extractor processes the raw text.
This follows the existing pattern — no new endpoint needed.

**Existing document types** (defined in `internal/shared/infrastructure/ocr/types.go`):
`receipt`, `cheque`, `maintenance_estimate`, `maintenance_invoice`, `signed_form`,
`id_document`, `bank_statement`

**Request** (existing shape, no changes):
```json
{
    "file_id": "uuid-of-uploaded-cheque-scan",
    "document_type": "cheque",
    "language": "fr"
}
```

**Response** — `fields` are document-type-specific. For `cheque`, the Go-side
`cheque_extractor.go` post-processes the raw OCR text and returns structured fields:
```json
{
    "fields": {
        "cheque_bank": "BNI",
        "cheque_bank_full_name": "Banque Nationale d'Investissement",
        "cheque_bank_confidence": 0.95,
        "cheque_number": "0073141",
        "cheque_number_confidence": 0.92
    },
    "raw_text": "BANQUE NATIONALE D'INVESTISSEMENT\nN° 0073141\n...",
    "pages": 1,
    "language": "fr"
}
```

The frontend calls the **same endpoint** it already uses for receipt OCR, just with
`document_type: "check"` instead of `document_type: "receipt"`. The only new code
is the Go-side `cheque_extractor.go` that parses bank name + number from the raw text.

### Payment Recording (Existing, Extended)

The existing rent payment recording endpoint accepts new optional cheque fields.
These are passed through the `PaymentReceivedEvent` to the financial handler:

```json
{
    "payment_method": "check",
    "cheque_bank": "BNI",
    "cheque_number": "0073141",
    "cheque_scan_id": "uuid-of-uploaded-file"
}
```

---

## Receipt Template Integration

### Template Data

The `lease_receipt_assembler.go` passes cheque details to the template:

```go
"paymentMethod":    paymentMethod,
"isChequePayment":  isChequePayment,
"chequeBank":       chequeBank,       // "BNI"
"chequeNumber":     chequeNumber,     // "0073141"
```

### Template Rendering

In both `rent_receipt_modern.hbs` and `rent_receipt_modern_stamped.hbs`:

```handlebars
<div class="summary-row">
  <span class="summary-label">Mode de r&egrave;glement</span>
  <span class="summary-value">
    {{#if data.isChequePayment}}
      Ch&egrave;que {{data.chequeBank}} N&deg; {{data.chequeNumber}}
    {{else}}
      {{data.paymentMethod}}
    {{/if}}
  </span>
</div>
```

The cheque disclaimer footnote (already implemented):

```handlebars
{{#if data.isChequePayment}}
<div class="cheque-footnote">
  *Quittance valable sous r&eacute;serve de l'encaissement effectif du ch&egrave;que
</div>
{{/if}}
```

---

## Frontend UI

### Payment Recording Form

When `payment_method === 'check'` or `'cheque'`:

1. **Cheque scan upload** (top) — dropzone or file input
   - On upload: calls `/api/v1/ocr/extract-cheque` with the file
   - Shows extraction results with confidence indicators

2. **Bank name** — searchable dropdown
   - Populated from `/api/v1/banks?country={tenant_country}`
   - Pre-filled by OCR extraction (highlighted if auto-filled)
   - "Other" option reveals a free-text input
   - Confidence indicator: green checkmark (>0.9), amber warning (<0.9)

3. **Cheque number** — text input
   - Pre-filled by OCR extraction
   - Same confidence indicators

### Confidence Indicators

| Confidence | Visual | Behavior |
|------------|--------|----------|
| > 0.9 | Green checkmark | Auto-accepted, agent can still edit |
| 0.6 – 0.9 | Amber warning | Highlighted for review, agent should confirm |
| < 0.6 | Red X | Not pre-filled, agent must enter manually |

### i18n Keys (EN/FR)

```
chequeBank:           "Bank"             / "Banque"
chequeNumber:         "Cheque Number"    / "N° de Chèque"
chequeScan:           "Cheque Scan"      / "Scan du Chèque"
chequeScanHelp:       "Upload a photo or scan of the cheque" / "Télécharger une photo ou un scan du chèque"
chequeOcrProcessing:  "Extracting cheque details..." / "Extraction des détails du chèque..."
chequeOcrSuccess:     "Cheque details extracted" / "Détails du chèque extraits"
chequeOcrFailed:      "Could not extract details — please enter manually" / "Impossible d'extraire les détails — veuillez saisir manuellement"
chequeOtherBank:      "Other bank" / "Autre banque"
```

---

## Implementation Phases

### Phase 1: Data Model + Bank Catalog

- Goose migration: `financial.bank_catalog` table (no RLS, read-only by all tenants)
- Goose migration: seed CI banks
- Goose migration: wire `rental.rent_payments.payment_id` FK to `financial.payments`
- Domain: `ChequeDetails` typed accessor on `financial.Payment`
- API: `GET /api/v1/banks` (read-only)
- Update RLS inventory doc

### Phase 2: Bridge `rental.rent_payments` ↔ `financial.payments`

**This is the critical integration step.**

- Goose migration: backfill `financial.payments` from 60 paid `rent_payments` + link via `payment_id`
- Extend `PaymentReceivedEventHandler` to create a `financial.payments` row for every
  rent payment received going forward (not just cheque payments — all methods)
- Set `rental.rent_payments.payment_id` to link the two records
- This fills the `financial.payments` table: backfill covers history, event handler covers future
- Cheque-specific details stored in `payment_method_details` JSONB
- Tests: verify event handler creates financial payment + links back

### Phase 3: Cheque UI + Receipt Templates

- Backend: accept cheque fields (bank, number, scan) when recording a cheque payment,
  pass them through the event so the financial handler stores them in `payment_method_details`
- Backend: pass cheque data from `financial.payments` to receipt template assembler
- Templates: render structured cheque line
- Frontend: conditional cheque fields in payment form
- i18n: EN + FR

### Phase 4: OCR Integration

- Go-side cheque text parser (`cheque_extractor.go`) — registered as the extractor for
  `DocumentTypeCheque` alongside the existing `receipt_extractor.go`
- No new API endpoint — reuses `POST /api/v1/ocr/extract` with `document_type: "check"`
- Frontend: upload cheque scan → call existing OCR endpoint → pre-fill with confidence
- Fuzzy matching against `financial.bank_catalog` filtered by tenant's country

### Phase 5: Admin Bank Management

- API: `POST /api/v1/admin/banks` (system admin only)
- Frontend: admin panel for adding/editing banks per country

---

## Key Files

| File | Change |
|------|--------|
| `internal/infrastructure/database/migrations/YYYYMMDD_create_bank_catalog.sql` | New table |
| `internal/infrastructure/database/migrations/YYYYMMDD_seed_bank_catalog_ci.sql` | Seed CI banks |
| `internal/infrastructure/database/migrations/YYYYMMDD_wire_rent_payments_fk.sql` | FK + index on payment_id |
| `internal/infrastructure/database/migrations/YYYYMMDD_backfill_financial_payments.sql` | Backfill 60 paid rent_payments → financial.payments + link |
| `internal/modules/financial/infrastructure/events/payment_received_event_handler.go` | **Critical** — create `financial.payments` row + link back to `rent_payments.payment_id` |
| `internal/modules/financial/domain/payment.go` | Add `ChequeDetails` accessor |
| `internal/modules/financial/domain/bank_catalog.go` | New entity |
| `internal/modules/financial/presentation/handlers/bank_catalog_handler.go` | New read-only API |
| `internal/modules/rental/domain/events.go` | Extend `PaymentReceivedEvent` with cheque fields |
| `internal/modules/rental/application/services/payment_service.go` | Pass cheque data in event |
| `internal/shared/infrastructure/ocr/extractors/cheque_extractor.go` | New OCR parser |
| `internal/modules/documents/application/services/assemblers/lease_receipt_assembler.go` | Load cheque data from financial.payments |
| `docs/proposals/agency/templates/rent_receipt_modern.hbs` | Structured cheque line |
| `docs/proposals/agency/templates/rent_receipt_modern_stamped.hbs` | Structured cheque line |
| `frontend/.../payments/ChequePaymentFields.vue` | New conditional UI |
| `docs/implementation/security/dynamic-credentials/rls-table-inventory.md` | Add bank_catalog |

---

## RLS Inventory Update

The following changes must be reflected in
`docs/implementation/security/dynamic-credentials/rls-table-inventory.md`:

### New Table: `financial.bank_catalog`

| Table | tenant_id | RLS | FORCE | Policies | Notes |
|-------|:---------:|:---:|:-----:|----------|-------|
| bank_catalog | No | No | No | — | Global catalog, no tenant_id. Read-only (`GRANT SELECT`) by `app_user`. |

This table has **no RLS** because:
- It contains public reference data (bank names, SWIFT codes) shared across all tenants
- It has no `tenant_id` column — banks are not tenant-specific
- Access is read-only for `app_user` (no INSERT/UPDATE/DELETE grants)
- Only system admins can modify it via the admin API (uses SuperDB / system context)

### Summary Count Updates

| Metric | Change |
|--------|--------|
| Total tables | +1 (bank_catalog) |
| Tables without `tenant_id` (no RLS needed) | +1 |

### Tables Without `tenant_id` Section

Add to the `financial` row:

```
| financial | bank_catalog | Global bank catalog, read-only |
```

### Migration History

Add entry:

```
| YYYYMMDD_create_bank_catalog | — | 1 | Create financial.bank_catalog (no RLS, global catalog) |
```

### No Changes to `financial.payments`

`financial.payments` already has RLS enabled with `tenant_isolation` policy (added in the
original financial tables migration). No additional RLS work needed — cheque details stored
in `payment_method_details` JSONB are automatically tenant-isolated by the existing policy.
