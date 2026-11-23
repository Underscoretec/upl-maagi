# Historical Transaction Import for Agencies

| Field | Value |
|-------|-------|
| **Status** | Draft |
| **Date** | 2026-02-21 |
| **Author** | Engineering Team |
| **Priority** | High |
| **Effort Estimate** | 1.5-2 weeks (phased) |
| **Depends On** | Import Module (completed), File Storage Module (completed), Financial Ledger (completed) |
| **Modules Affected** | Import, Rental, Financial |

---

## 1. Executive Summary

Agencies migrating to MAAGI carry years of historical payment data -- rent collected from renters, disbursements to property owners, and supporting documents (PDF receipts, bank statements, photos of cheques). Today, the import module handles prospects, renters, owners, properties, leases, tax records, and documents, but **no import path exists for financial transactions**.

This proposal extends the existing import module to support two new entity types:

1. **Renter Payment Import** (`renter_payments`) -- historical rent payments linked to existing leases.
2. **Owner Disbursement Import** (`owner_disbursements`) -- historical payouts to property owners linked to existing properties/engagements.

Each row in the import can optionally reference one or more file attachments (PDFs, images) that are uploaded alongside the CSV inside a ZIP archive.

### Key Design Decision: Two-Phase Import with CSV-Level Ledger Control

To mitigate the financial risks of bulk-importing historical data, the import follows a **two-phase approach** with per-row ledger control via a `skip_ledger` CSV column:

1. **Phase A -- Import**: Each CSV row has a `skip_ledger` field that **defaults to `true`**. Rows with `skip_ledger=true` are created with `ledger_status = 'pending'` -- no ledger entries, no balance impact. Rows with `skip_ledger=false` are posted to the ledger immediately during import. This lets the agency pre-decide in their spreadsheet which records should hit the ledger.

2. **Phase B -- Selective Ledger Posting**: After reviewing the remaining `pending` records, the agency can post additional rows to the ledger via a "Post to Ledger" action, or permanently skip them.

This gives agencies full control at two levels: in the CSV before upload (bulk decision), and in the UI after import (fine-grained review).

### Key Design Decision: Full Reuse of Existing Import Infrastructure

The existing `internal/modules/import/` module already provides:

| Capability | Existing Component | Reuse Strategy |
|---|---|---|
| Upload endpoint | `POST /api/v1/imports/jobs` | Use as-is with `entity_type=renter_payments` or `entity_type=owner_disbursements` |
| ZIP extraction + security | `ZipExtractor` (bomb detection, path traversal, extension whitelist) | Use as-is |
| Async processing pipeline | `ImportOrchestrator` + NATS events + Outbox | Use as-is (with one small generalization) |
| Processor registry | `ImportProcessorRegistry` | Register 2 new processors |
| Template system | `GetTemplate()` / `DownloadTemplate()` | New processors return their own templates |
| Job management (status, list, cancel) | `ImportHandlerV2` | Use as-is |
| Entity resolvers | `EntityResolverRegistry` (lease, owner, property, renter) | Reuse existing resolvers |
| File storage | `fileServiceAdapter` wrapping `FileService` | Use as-is for attachment storage |
| Frontend import UI | Existing import page with type selection, progress tracking | Extend type dropdown |

**No new endpoints, no new ZIP handling, no new async infrastructure.** The only new code is:

1. Two `ImportProcessor` implementations (one per entity type)
2. New `EntityType` / `ImportJobType` constants + domain validation updates
3. A `source` column on `rental.rent_payments`
4. A small generalization in `ImportOrchestrator.ProcessImportJob()` to handle ZIP files for any entity type (not just documents)
5. Registration in `cmd/api/bootstrap/modules/import.go`

---

## 2. Current State Analysis

### Existing Import Infrastructure (fully reusable)

| Component | File | Description |
|---|---|---|
| `ImportProcessor` interface | `import/domain/import_processor.go` | `GetEntityType()`, `GetTemplate()`, `ValidateRecord()`, `ProcessRecord()`, `PreProcess()`, `PostProcess()`, `SupportsOperation()` |
| `ImportProcessorRegistry` | `import/application/services/import_registry.go` | Thread-safe registry, `Register()`, `GetProcessor()`, `GetTemplate()`, `ListEntityTypes()` |
| `ImportOrchestrator` | `import/application/services/import_orchestrator.go` | `CreateImportJob()`, `ProcessImportJob()`, CSV streaming, progress events, retry logic |
| `ZipExtractor` / `ZipArchive` | `import/application/services/zip_extractor.go` | ZIP bomb detection (500MB limit), path traversal prevention, `manifest.csv` parsing, extension whitelist, `GetFile()`, `HasFile()` |
| `ImportHandlerV2` | `import/interfaces/http/handlers/import_handler_v2.go` | `POST /jobs`, `GET /jobs/:id`, `GET /jobs`, `DELETE /jobs/:id`, template endpoints |
| `ImportJobEventHandler` | `import/application/import_job_event_handler.go` | NATS subscription handlers, RLS-aware async processing |
| Entity resolvers | `import/application/services/resolvers/` | Lease (by number), Owner (by email/code), Property (by code), Renter (by email/code) |
| `ImportJob` domain entity | `import/domain/import_job.go` | Status lifecycle, `Options` JSONMap, domain events |
| Bootstrap wiring | `cmd/api/bootstrap/modules/import.go` | Processor registration, NATS subscriptions, route setup |

### What Is Missing

| Gap | Impact | Effort |
|---|---|---|
| No `renter_payments` / `owner_disbursements` `EntityType` constants | Cannot register processors for these types | Small (add constants + validation) |
| No `RenterPaymentImportProcessor` | No processing pipeline for rent payments | Medium (new processor) |
| No `OwnerDisbursementImportProcessor` | No processing pipeline for owner disbursements | Medium (new processor) |
| No `source` field on `RentPayment` entity | Cannot distinguish imported vs. manually recorded payments | Small (1 migration + 1 field) |
| `ProcessImportJob()` only handles ZIP for `EntityTypeDocuments` | Transaction ZIPs with attachments won't trigger ZIP path | Small (generalize condition) |
| No CSV templates for new types | Agencies can't download template CSVs | Small (processor `GetTemplate()`) |

---

## 3. Proposed Solution

### 3.1 High-Level Architecture

```
                                ZIP Archive
                               (manifest.csv + files/)
                               or plain CSV
                                     |
                                     v
                         +--------------------------+
                         |  Existing Upload Endpoint |
                         |  POST /api/v1/imports/    |
                         |  jobs                     |
                         |  entity_type=             |
                         |    renter_payments         |
                         +--------------------------+
                                     |
                          (auto-detects ZIP vs CSV)
                                     |
                      +--------------+--------------+
                      |                             |
                      v                             v
               CSV -> S3              ZIP -> temp file
               (existing path)        (existing path)
                      |                             |
                      v                             v
               +------------------+     +------------------+
               | ImportJob        |     | ImportJob        |
               | (import_mgmt    |     | Options.zip_     |
               |  schema)         |     |  temp_path set   |
               +------------------+     +------------------+
                      |
                      v  (Outbox -> NATS)
               +----------------------------+
               | ImportOrchestrator.         |
               | ProcessImportJob()          |
               | (existing - generalized    |
               |  ZIP handling)              |
               +----------------------------+
                      |
          +-----------+-----------+
          |                       |
          v                       v
   +-----------------+    +-------------------+
   | RenterPayment   |    | OwnerDisbursement |
   | ImportProcessor |    | ImportProcessor   |
   | (NEW)           |    | (NEW)             |
   +-----------------+    +-------------------+
          |                       |
          |  reads skip_ledger    |  reads skip_ledger
          |  from CSV row         |  from CSV row
          |                       |
     +----+----+             +----+----+
     |         |             |         |
     v         v             v         v
  skip=true  skip=false   skip=true  skip=false
     |         |             |         |
     v         v             v         v
  pending    posted       pending    posted
  (no ledger) (ledger     (no ledger) (ledger
              posted                  posted
              immediately)            immediately)
          |                       |
          v                       v
   +-----------------+    +-------------------+
   | File Attachment |    | File Attachment   |
   | (via FileService|    | (via FileService  |
   |  adapter)       |    |  adapter)         |
   +-----------------+    +-------------------+

       === PHASE B: Post Remaining Pending Records ===

   Agency reviews pending records in UI, selects rows to post:

   +-----------------------------------------+
   | POST /api/v1/imports/jobs/:id/post-ledger|
   | { "payment_ids": [...] }                |
   +-----------------------------------------+
          |
          v
   +----------------------------+
   | LedgerService.             |
   | PostRentPaymentDoubleEntry |
   | (per selected payment)     |
   +----------------------------+
          |
          v
   +----------------------------+
   | RentPayment.ledger_status  |
   |  = 'posted'                |
   | Account balances updated   |
   +----------------------------+
```

### 3.2 New Import Record Types

#### 3.2.1 Renter Payment CSV Columns

Represents a historical rent payment collected from a renter.

| CSV Column | Type | Required | Description | Example |
|---|---|---|---|---|
| `lease_id` | UUID or Lease Number | Conditional | Existing lease reference. Accepts UUID or human-readable lease number (resolved via existing `LeaseResolver`). **Required unless `renter_code` is provided.** | `L-2024-0042` |
| `renter_code` | String | Conditional | Renter code (e.g. `R-ABCDE`) assigned during onboarding import. **Alternative to `lease_id`** -- when provided without `lease_id`, the processor resolves the renter via existing `RenterResolver`, then finds the active lease for that renter. If the renter has multiple active leases, `property_id` must also be provided to disambiguate. | `R-XYZKL` |
| `property_id` | UUID or Property Code | No | Property reference used to disambiguate when `renter_code` is provided and the renter has multiple active leases. Also accepts property codes via existing `PropertyResolver`. | `PROP-2024-001` |
| `amount_due` | Decimal | Yes | Original amount due for this period. | `150000` |
| `amount_paid` | Decimal | Yes | Amount actually collected. | `150000` |
| `currency` | String | No | ISO 4217 currency code. Defaults to tenant's default currency. | `XOF` |
| `due_date` | Date | Yes | When the payment was originally due. | `2024-03-01` |
| `paid_date` | Date | Conditional | Date payment was received. Required if `status` is `paid` or `partial`. | `2024-03-05` |
| `status` | Enum | Yes | Payment status: `paid`, `partial`, `overdue`, `cancelled`, `pending`. | `paid` |
| `payment_method` | Enum | No | How the renter paid: `cash`, `bank_transfer`, `orange_money`, `wave`, `mtn_momo`, `check`, `card`, `other`. | `cash` |
| `transaction_reference` | String | No | External receipt or transfer reference number. | `TR-2024-0312` |
| `late_fee_amount` | Decimal | No | Late fee charged, if any. Defaults to `0`. | `5000` |
| `notes` | String | No | Free-text notes about this payment. | `Paid in two instalments` |
| `recorded_by_email` | Email | No | Email of the staff member who originally recorded this payment. Resolved to user ID for `updated_by`. | `agent@maagi-demo.com` |
| `attachment_files` | String | No | Semicolon-separated filenames referencing files in the uploaded ZIP's `files/` directory. | `receipt_march_2024.pdf;cheque_photo.jpg` |
| `skip_ledger` | Boolean | No | Whether to skip ledger posting for this row. **Defaults to `true`** (no ledger impact). Set to `false` to post this row to the ledger during import. | `true` |

#### 3.2.2 Owner Disbursement CSV Columns

Represents a historical payment made by the agency to a property owner.

| CSV Column | Type | Required | Description | Example |
|---|---|---|---|---|
| `property_id` | UUID or Property Code | Yes | Property the disbursement relates to. Accepts UUID or property code (resolved via existing `PropertyResolver`). | `PROP-2024-001` |
| `owner_email` | Email | Yes | Email of the owner. Resolved via existing `OwnerResolver`. | `owner@example.com` |
| `amount` | Decimal | Yes | Gross amount disbursed to the owner. | `135000` |
| `currency` | String | No | ISO 4217 currency code. Defaults to tenant's default currency. | `XOF` |
| `commission_amount` | Decimal | No | Agency commission deducted before disbursement. | `15000` |
| `commission_rate` | Decimal | No | Commission rate applied (percentage, e.g. `10` for 10%). | `10` |
| `net_amount` | Decimal | No | Net amount after commission. Auto-calculated if omitted: `amount - commission_amount`. | `120000` |
| `disbursement_date` | Date | Yes | Date the payment was made to the owner. | `2024-03-10` |
| `period_start` | Date | No | Start of the rental period this disbursement covers. | `2024-03-01` |
| `period_end` | Date | No | End of the rental period this disbursement covers. | `2024-03-31` |
| `payment_method` | Enum | No | How the agency paid: `bank_transfer`, `cash`, `check`, `orange_money`, `wave`, `other`. | `bank_transfer` |
| `transaction_reference` | String | No | External transfer reference or cheque number. | `VIR-2024-0045` |
| `status` | Enum | Yes | Disbursement status: `completed`, `pending`, `cancelled`. | `completed` |
| `notes` | String | No | Free-text notes. | `March 2024 rent minus commission` |
| `engagement_id` | UUID | No | Engagement/management contract ID, if applicable. | |
| `recorded_by_email` | String | No | Email of the staff member who recorded this disbursement. | `finance@maagi-demo.com` |
| `attachment_files` | String | No | Semicolon-separated filenames from the ZIP's `files/` directory. | `bank_transfer_march.pdf` |
| `skip_ledger` | Boolean | No | Whether to skip ledger posting for this row. **Defaults to `true`** (no ledger impact). Set to `false` to post this row to the ledger during import. | `true` |

### 3.3 File Attachment Handling (Reuses Existing ZIP Infrastructure)

#### Upload Format

Agencies upload a **ZIP archive** via the existing `POST /api/v1/imports/jobs` endpoint with `entity_type=renter_payments` or `entity_type=owner_disbursements`.

The ZIP must follow the existing convention: a `manifest.csv` at root plus optional supporting files.

```
import_package.zip
  |-- manifest.csv          (the payment/disbursement CSV data)
  |-- files/
       |-- receipt_march_2024.pdf
       |-- cheque_photo.jpg
       |-- bank_transfer_march.pdf
       |-- ...
```

**How it flows through existing infrastructure:**

1. **Handler** (`import_handler_v2.go`): Auto-detects ZIP by extension/content-type. Writes to temp file. Creates `ImportJob` with `Options.zip_temp_path`. Returns 202.
2. **NATS Event**: `ImportJobCreatedEvent` published via outbox pattern.
3. **Event Handler**: Receives event, calls `orchestrator.ProcessImportJob()`.
4. **Orchestrator**: Reads ZIP from temp file (existing logic), validates with `ZipExtractor`, extracts `manifest.csv` as CSV source, passes ZIP data to processor via `SetZipData()` interface.
5. **Processor**: Iterates CSV rows. For rows with `attachment_files`, uses `ZipArchive.GetFile()` to extract files and `fileServiceAdapter.SaveUploadedFile()` to store them.
6. **Cleanup**: Temp file deleted after processing (existing `defer os.Remove`).

**Alternatively**, if an agency has no attachments, they can upload a plain CSV file directly -- the handler's existing CSV path handles this automatically.

#### File Validation (Inherited from `ZipExtractor`)

| Check | Rule | Source |
|---|---|---|
| ZIP bomb detection | Max 500MB decompressed, max 20x compression ratio | `ZipExtractor.ValidateAndOpen()` |
| Path traversal | Reject filenames with `..` | `ZipExtractor.ValidateAndOpen()` |
| Extension whitelist | `.pdf`, `.jpg`, `.jpeg`, `.png`, `.doc`, `.docx`, `.xls`, `.xlsx`, `.txt`, `.csv`, `.gif`, `.bmp`, `.tiff`, `.tif`, `.webp` | `ZipExtractor.allowedExtensions` |
| ZIP size limit | Max 200MB compressed (configurable via `IMPORT_MAX_CSV_SIZE_BYTES`) | `import_handler_v2.go` |
| Missing files | If `attachment_files` references a file not in ZIP, log warning and continue | Processor logic (new) |

### 3.4 Domain Model Changes

#### 3.4.1 New `EntityType` Constants

**File:** `internal/modules/import/domain/value_objects.go`

```go
EntityTypeRenterPayments      EntityType = "renter_payments"
EntityTypeOwnerDisbursements   EntityType = "owner_disbursements"
```

Add to `IsValid()`, `ValidEntityTypes()`, and `ParseEntityType()`.

#### 3.4.2 New `ImportJobType` Validation

**File:** `internal/modules/import/domain/import_job.go`

Add `"renter_payments"` and `"owner_disbursements"` to the `validTypes` slice in `NewImportJob()`.

#### 3.4.3 New `EntityType` -> `ImportJobType` Mapping

**File:** `internal/modules/import/application/services/import_orchestrator.go`

Add cases to `CreateImportJob()` and `convertJobTypeToEntityType()` for the new types.

#### 3.4.4 New `source` and `ledger_status` Fields on `RentPayment`

```go
// In rental/domain/rent_payment.go
type RentPayment struct {
    // ... existing fields ...
    Source       string `json:"source" gorm:"type:varchar(20);default:'manual'"`
    // Values: "manual" (default, UI-recorded), "import" (bulk import), "api" (external API)

    LedgerStatus string `json:"ledger_status" gorm:"type:varchar(20);default:'posted'"`
    // Values: "posted" (default - normal payments are immediately posted via event),
    //         "pending" (imported payments awaiting selective ledger posting),
    //         "skipped" (agency chose not to post this record to the ledger)
    ImportJobID  *string `json:"import_job_id,omitempty" gorm:"type:uuid"`
    // References the ImportJob that created this record (null for manual/API records)
}
```

**Note on default value**: Normal payments created via the UI use `ledger_status = 'posted'` (the default) because the `PaymentReceivedEvent` handler posts them to the ledger immediately. Imported payments are created with `ledger_status = 'pending'` to defer ledger posting.

**Migration**: Two new columns with defaults -- non-breaking, no backfill needed. Existing payments get `source = 'manual'` and `ledger_status = 'posted'`.

#### 3.4.5 Generalize ZIP Handling in Orchestrator

**File:** `internal/modules/import/application/services/import_orchestrator.go`

Change the condition in `ProcessImportJob()` from:

```go
if entityType == importDomain.EntityTypeDocuments {
```

To:

```go
zipTempPath := ""
if job.Options != nil {
    if tp, ok := job.Options["zip_temp_path"].(string); ok {
        zipTempPath = tp
    }
}
if zipTempPath != "" {
```

This allows any entity type to use the ZIP processing path when the upload was a ZIP file. The `SetZipData()` interface check inside is already generic.

### 3.5 Validation Rules

#### Renter Payment Validation

| Rule | Severity | Description |
|---|---|---|
| `lease_id` or `renter_code` present | Critical | At least one of `lease_id` or `renter_code` must be provided. |
| `lease_id` resolves | Critical | If provided, lease must exist and belong to the current tenant (uses existing `LeaseResolver`). |
| `renter_code` resolves | Critical | If provided (without `lease_id`), renter must exist (uses existing `RenterResolver`: tries UUID, email, then code). |
| Renter has active lease | Critical | If resolved via `renter_code`, the renter must have at least one active lease. If multiple active leases exist, `property_id` must be provided to disambiguate. |
| `amount_due` > 0 | Critical | Due amount must be positive. |
| `amount_paid` >= 0 | Critical | Paid amount must be non-negative. |
| `amount_paid` <= `amount_due` + `late_fee_amount` | Warning | Overpayment detection (allowed but flagged). |
| `due_date` is valid date | Critical | Must parse to a valid date. |
| `paid_date` present when status is `paid` or `partial` | Critical | Cannot mark as paid without a payment date. |
| `paid_date` >= `due_date` - 60 days | Warning | Payment date suspiciously early. |
| `status` is valid enum | Critical | Must be one of the allowed statuses. |
| `payment_method` is valid enum | Warning | Unknown methods are accepted but flagged. |
| `currency` is valid ISO 4217 | Critical | If provided, must be a valid currency code. |
| `recorded_by_email` resolves to user | Warning | If provided and unresolvable, `updated_by` is set to the importing user. |
| `late_fee_amount` >= 0 | Critical | Cannot be negative. |
| `skip_ledger` is valid boolean | Warning | Must be `true`, `false`, `1`, `0`, or empty (defaults to `true`). Invalid values treated as `true`. |
| Duplicate detection | Warning | Same `lease_id` + `due_date` + `amount_due` combination flags potential duplicate. |

#### Owner Disbursement Validation

| Rule | Severity | Description |
|---|---|---|
| `property_id` resolves | Critical | Property must exist and belong to the current tenant (uses existing `PropertyResolver`). |
| `owner_email` resolves | Critical | Must match an existing owner within the tenant (uses existing `OwnerResolver`). |
| `amount` > 0 | Critical | Disbursement amount must be positive. |
| `disbursement_date` is valid date | Critical | Must parse to a valid date. |
| `commission_amount` >= 0 | Critical | Cannot be negative. |
| `commission_amount` <= `amount` | Critical | Commission cannot exceed disbursement amount. |
| `net_amount` consistency | Warning | If all three provided: `net_amount` should equal `amount - commission_amount`. |
| `period_start` < `period_end` | Critical | Start date must precede end date, if both provided. |
| `status` is valid enum | Critical | Must be one of the allowed statuses. |
| `engagement_id` exists | Warning | If provided, must match an existing engagement for the property. |
| `skip_ledger` is valid boolean | Warning | Must be `true`, `false`, `1`, `0`, or empty (defaults to `true`). Invalid values treated as `true`. |
| Duplicate detection | Warning | Same `property_id` + `owner_email` + `disbursement_date` + `amount` flags potential duplicate. |

### 3.6 Processing Pipeline

#### Renter Payment Import Processor

Implements `importDomain.ImportProcessor`. For each CSV row:

1. **Resolve Lease** (two paths, reuses existing resolvers):

   **Path A -- `lease_id` provided** (direct):
   - Resolve via existing `LeaseResolver` (tries UUID, then lease number).

   **Path B -- `renter_code` provided** (indirect):
   - Resolve renter via existing `RenterResolver` (tries UUID, email, then renter code).
   - Query `LeaseRepository.FindByTenant(renterID, tenantID)` to get the renter's leases.
   - Filter to active leases (`LeaseStatusActive`).
   - If exactly one active lease: use it.
   - If multiple active leases and `property_id` is provided: match by property.
   - If multiple active leases and no `property_id`: fail with "renter has multiple active leases, provide property_id to disambiguate".
   - If no active leases: fail with "renter has no active lease".

   Optionally resolve `recorded_by_email` to a `User` ID via user repository.

2. **Create `RentPayment`**:
   ```go
   payment := rentalDomain.NewRentPayment(lease.ID, amountDue, dueDate, tenantID, importingUserID)
   payment.Source = "import"
   payment.ImportJobID = &importJobID

   if skipLedger {
       payment.LedgerStatus = "pending"   // ← Default: no ledger impact
   } else {
       payment.LedgerStatus = "posted"    // ← Agency pre-marked this row for ledger
   }
   ```
   - If `status == "paid"` or `status == "partial"`: call `payment.RecordPayment(amountPaid, method, txRef, processedBy)`.
   - If `status == "overdue"` and `late_fee_amount > 0`: call `payment.MarkAsOverdue(lateFee, importingUserID)`.
   - If `status == "cancelled"`: call `payment.Cancel("Historical import - cancelled", importingUserID)`.

   **Critical**: The processor does **NOT** publish `PaymentReceivedEvent` for any row (whether `skip_ledger` is true or false). This prevents the normal event-driven ledger flow from firing.

3. **Conditional Ledger Posting** (based on `skip_ledger` CSV value):

   - **`skip_ledger=true` (default)**: No ledger entry. The payment exists in `rental.rent_payments` with `ledger_status = 'pending'`. Can be posted later via Phase B.
   - **`skip_ledger=false`**: The processor calls `LedgerService.PostRentPaymentDoubleEntry()` directly, creating the triple-entry (renter, owner, agency commission) and updating account balances. `ledger_status` is set to `'posted'`.

4. **Link Attachments**: If `attachment_files` is populated and processor has ZIP data, extract files via `ZipArchive.GetFile()`, upload via `fileServiceAdapter`, and create document metadata.

5. **Return** `ProcessResult` with `Success`, `EntityID`, or errors.

#### Owner Disbursement Import Processor

Implements `importDomain.ImportProcessor`. For each CSV row:

1. **Resolve References** (reuses existing resolvers):
   - Look up `Property` by ID or code via `PropertyResolver`.
   - Look up `Owner` by email via `OwnerResolver`.
   - Optionally resolve `engagement_id`.

2. **Create `Transaction`** (financial module):
   ```go
   tx := financialDomain.NewTransaction(
       transactionNumber,
       "owner_disbursement",
       "disbursement",
       amount, currency,
       ...)
   tx.Source = "import"
   tx.ImportJobID = &importJobID
   tx.PropertyID = &propertyID
   tx.ClientID = ownerID

   if skipLedger {
       tx.LedgerStatus = "pending"
   } else {
       tx.LedgerStatus = "posted"
   }
   ```

3. **Conditional Ledger Posting** (same logic as renter payments):
   - **`skip_ledger=true`**: No ledger entries. Transaction exists but no double-entry bookkeeping occurs.
   - **`skip_ledger=false`**: Double-entry posted immediately (agency debit, owner credit, commission).

4. **Link Attachments**: Same pattern as renter payments.

5. **Return** `ProcessResult`.

### 3.7 Phase B: Selective Ledger Posting for Remaining Records

After the import completes (Phase A), records marked `skip_ledger=false` in the CSV are already posted to the ledger. The remaining records (`skip_ledger=true`, which is the default) have `ledger_status = 'pending'` and can be reviewed and selectively posted.

#### 3.7.1 Review Pending Imported Payments

Imported payments with `ledger_status = 'pending'` appear in the payment list with a visual badge. The agency can:

- **Filter by import job**: `GET /api/v1/payments?source=import&import_job_id={id}&ledger_status=pending`
- **Review individual rows**: Verify amounts, dates, and lease mappings.
- **Select rows for posting**: Check individual rows or "Select All" for batch posting.
- **Skip rows**: Mark rows as `ledger_status = 'skipped'` if they should NOT be posted (e.g., duplicates, errors).

#### 3.7.2 Post Selected Payments to Ledger

**New endpoint** for batch ledger posting of imported records:

```
POST /api/v1/imports/jobs/:id/post-ledger
```

**Request body**:
```json
{
  "payment_ids": ["uuid-1", "uuid-2", "uuid-3"],
  "post_all": false
}
```

- `payment_ids`: Specific records to post. Must belong to the referenced import job.
- `post_all`: If `true`, posts ALL records from this job that have `ledger_status = 'pending'`. Ignores `payment_ids`.

**Processing** (for each selected payment):
1. Verify `payment.LedgerStatus == "pending"` (idempotent -- skip if already `"posted"`).
2. Look up renter account by lease ID.
3. Call `LedgerService.PostRentPaymentDoubleEntry()` -- creates triple-entry (renter, owner, agency commission).
4. Update `payment.LedgerStatus = "posted"`.
5. Update account balances.

**Response** (HTTP 200):
```json
{
  "success": true,
  "data": {
    "posted": 45,
    "skipped": 2,
    "failed": 1,
    "errors": [
      { "payment_id": "uuid-x", "error": "renter account not found for lease L-2024-0099" }
    ]
  }
}
```

For owner disbursements, the same endpoint handles both types -- it inspects the import job's `entity_type` to determine whether to call `PostRentPaymentDoubleEntry()` or the owner disbursement equivalent.

#### 3.7.3 Skip / Exclude Payments from Ledger

```
PATCH /api/v1/imports/jobs/:id/skip-ledger
```

**Request body**:
```json
{
  "payment_ids": ["uuid-4", "uuid-5"],
  "reason": "Already recorded manually in MAAGI"
}
```

Updates `ledger_status = 'skipped'` for the specified records. Skipped records remain visible in the payment list but are visually distinguished and permanently excluded from ledger posting.

#### 3.7.4 Why This Design

The two-phase approach with CSV-level control works because:

1. **The payment → ledger flow in MAAGI is already decoupled**: The payment service publishes `PaymentReceivedEvent`, and a separate event handler creates ledger entries. A `RentPayment` CAN exist without a corresponding ledger entry.

2. **The `skip_ledger` CSV column gives agencies upfront control**: Agencies know their data best. They can mark recent, verified payments as `skip_ledger=false` to post immediately, while keeping older or uncertain records as `pending` (the default) for later review.

3. **Phase B provides a safety net**: Any row left as `pending` can be reviewed in the UI and posted individually or in batch. This catches anything the agency missed in their CSV preparation.

The import processor skips publishing `PaymentReceivedEvent` for all rows. For `skip_ledger=false` rows, it calls `LedgerService` directly. For `skip_ledger=true` rows (default), no ledger action occurs until Phase B.

### 3.8 API Endpoints

#### Existing Endpoints (No Changes)


| Method | Path | Handler | Status |
|---|---|---|---|
| `POST` | `/api/v1/imports/jobs` | `ImportHandlerV2.CreateImportJob` | **Existing** -- use with `entity_type=renter_payments` or `entity_type=owner_disbursements` |
| `GET` | `/api/v1/imports/jobs/:id` | `ImportHandlerV2.GetImportJob` | **Existing** |
| `GET` | `/api/v1/imports/jobs` | `ImportHandlerV2.ListImportJobs` | **Existing** -- filter by `type=renter_payments` |
| `DELETE` | `/api/v1/imports/jobs/:id` | `ImportHandlerV2.CancelImportJob` | **Existing** |
| `GET` | `/api/v1/imports/templates/renter_payments` | `ImportHandlerV2.GetTemplate` | **Existing** -- auto-serves from registry |
| `GET` | `/api/v1/imports/templates/renter_payments/download` | `ImportHandlerV2.DownloadTemplate` | **Existing** -- auto-generates CSV from template |
| `GET` | `/api/v1/imports/templates/owner_disbursements` | `ImportHandlerV2.GetTemplate` | **Existing** |
| `GET` | `/api/v1/imports/templates/owner_disbursements/download` | `ImportHandlerV2.DownloadTemplate` | **Existing** |
| `GET` | `/api/v1/imports/templates` | `ImportHandlerV2.ListTemplates` | **Existing** -- new types auto-appear |

#### New Endpoints (Selective Ledger Posting)

| Method | Path | Handler | Description |
|---|---|---|---|
| `POST` | `/api/v1/imports/jobs/:id/post-ledger` | `ImportHandlerV2.PostToLedger` | **NEW** -- Post selected imported records to the financial ledger |
| `PATCH` | `/api/v1/imports/jobs/:id/skip-ledger` | `ImportHandlerV2.SkipLedger` | **NEW** -- Mark selected imported records as skipped (excluded from ledger) |
| `GET` | `/api/v1/imports/jobs/:id/ledger-status` | `ImportHandlerV2.GetLedgerStatus` | **NEW** -- Summary of posted/pending/skipped counts for an import job |

#### Example: Upload Renter Payment ZIP

```bash
curl -X POST /api/v1/imports/jobs \
  -H "Authorization: Bearer $TOKEN" \
  -F "file=@renter_payments_2024.zip" \
  -F "entity_type=renter_payments" \
  -F "skip_duplicates=true" \
  -F "continue_on_error=true"
```

Response (HTTP 202 Accepted):
```json
{
  "success": true,
  "data": {
    "job": {
      "id": "abc123-...",
      "type": "renter_payments",
      "file_name": "renter_payments_2024.zip",
      "total_rows": 342,
      "status": "pending"
    },
    "message": "Import processing will begin shortly. Use the polling URL to check status.",
    "polling_url": "/api/v1/imports/jobs/abc123-..."
  }
}
```

---

## 4. Database Migrations

### 4.1 Add Import Tracking Columns to `rental.rent_payments`

```sql
-- Migration: Add source and ledger tracking to rent payments
-- Purpose: Support two-phase import (import without ledger, then selective posting)

ALTER TABLE rental.rent_payments
ADD COLUMN IF NOT EXISTS source VARCHAR(20) NOT NULL DEFAULT 'manual';

ALTER TABLE rental.rent_payments
ADD COLUMN IF NOT EXISTS ledger_status VARCHAR(20) NOT NULL DEFAULT 'posted';

ALTER TABLE rental.rent_payments
ADD COLUMN IF NOT EXISTS import_job_id UUID;

COMMENT ON COLUMN rental.rent_payments.source IS
  'Origin of the payment record: manual (UI), import (bulk import), api (external integration)';

COMMENT ON COLUMN rental.rent_payments.ledger_status IS
  'Ledger posting status: posted (default for normal payments), pending (imported, awaiting review), skipped (excluded from ledger by agency)';

COMMENT ON COLUMN rental.rent_payments.import_job_id IS
  'References the import_management.import_jobs record that created this payment (null for manual/API records)';

CREATE INDEX IF NOT EXISTS idx_rent_payments_source
ON rental.rent_payments(source);

CREATE INDEX IF NOT EXISTS idx_rent_payments_ledger_status
ON rental.rent_payments(ledger_status);

CREATE INDEX IF NOT EXISTS idx_rent_payments_import_job_id
ON rental.rent_payments(import_job_id)
WHERE import_job_id IS NOT NULL;
```

### 4.2 Add New Job Types to Validation (Application-Level Only)

The `ImportJobType` is a Go string type validated in application code. No migration required -- just add the new constants and update validation logic in `import_job.go`.

### 4.3 Permissions Grant (If New Schema)

No new schema is being created. All records go into existing `rental.*` and `financial.*` tables. The `maagi_app` role already has the necessary grants.

---

## 5. Implementation Plan

### Phase 1: Domain + Processors (Week 1)

**Goal**: New entity types, processors, and template generation.

| Task | Files | Description |
|---|---|---|
| Add `EntityType` constants | `import/domain/value_objects.go` | Add `EntityTypeRenterPayments`, `EntityTypeOwnerDisbursements`. Update `IsValid()`, `ValidEntityTypes()`. |
| Add valid job types | `import/domain/import_job.go` | Add `"renter_payments"`, `"owner_disbursements"` to `validTypes`. |
| Add orchestrator mappings | `import/application/services/import_orchestrator.go` | Add cases to `CreateImportJob()` and `convertJobTypeToEntityType()`. |
| Generalize ZIP handling | `import/application/services/import_orchestrator.go` | Change `EntityTypeDocuments` guard to `zip_temp_path` check. |
| Add `source`, `ledger_status`, `import_job_id` fields | `rental/domain/rent_payment.go` | New fields. Imported payments created with `ledger_status = 'pending'`. |
| Database migration | `infrastructure/database/migrations/` | Add `source`, `ledger_status`, `import_job_id` columns to `rental.rent_payments`. |
| `RenterPaymentImportProcessor` | `import/infrastructure/processors/renter_payment_import_processor.go` | Implements `ImportProcessor`. Validates rows, creates `RentPayment` with `ledger_status='pending'` (NO ledger entries), links attachments. |
| `OwnerDisbursementImportProcessor` | `import/infrastructure/processors/owner_disbursement_import_processor.go` | Implements `ImportProcessor`. Validates rows, creates `Transaction` with `ledger_status='pending'` (NO ledger entries), links attachments. |
| Selective ledger posting endpoint | `import/interfaces/http/handlers/import_handler_v2.go` | `POST /jobs/:id/post-ledger`, `PATCH /jobs/:id/skip-ledger`, `GET /jobs/:id/ledger-status` |
| Register processors + routes | `cmd/api/bootstrap/modules/import.go` | Wire dependencies (lease service, payment repo, financial services, entity resolvers). Register both processors. Add ledger posting routes. |

**Deliverable**: End-to-end two-phase import: upload via `POST /api/v1/imports/jobs` (creates records without ledger), then selectively post via `POST /jobs/:id/post-ledger`.

### Phase 2: Polish and Testing (Week 2)

| Task | Files | Description |
|---|---|---|
| Duplicate detection | Both processors | Check existing payments/transactions before creating. |
| Batch optimisation | Both processors | Pre-fetch referenced entities (leases, owners, properties) in `PreProcess()`. |
| Unit tests | `*_test.go` | Validation, processing, edge cases (partial payments, zero amounts, missing files). |
| Integration tests | `integration_tests/` | Full flow: upload ZIP -> records in DB (pending) -> selective post-ledger -> ledger entries created. |
| Template CSV samples | Both processors | `GetTemplate()` returns proper `ProcessorTemplate` with field metadata and sample rows. |
| Frontend type dropdown | `frontend/` | Add "Renter Payments" and "Owner Disbursements" to import type selector (if not auto-populated). |
| Frontend import review UI | `frontend/` | After import, show list of imported records with `ledger_status` badge, select/deselect for posting, "Post to Ledger" batch action. |
| Year filter on ledger views | `frontend/` | Add year-selector dropdown to ledger/statement pages that sets `from_date` and `to_date` query params. |

**Deliverable**: Production-ready two-phase import with review UI, selective ledger posting, year-based ledger filtering, and comprehensive testing.

---

## 6. CSV Template Examples

### Renter Payment Template (Using Lease Number)

```csv
lease_id,renter_code,property_id,amount_due,amount_paid,currency,due_date,paid_date,status,payment_method,transaction_reference,late_fee_amount,notes,recorded_by_email,attachment_files,skip_ledger
L-2024-0042,,150000,150000,XOF,2024-03-01,2024-03-05,paid,cash,TR-2024-0312,0,March rent - paid on time,agent@maagi-demo.com,receipt_march_2024.pdf,true
L-2024-0042,,,150000,100000,XOF,2024-04-01,2024-04-15,partial,orange_money,OM-20240415-9921,5000,Partial payment - balance pending,agent@maagi-demo.com,,true
L-2024-0042,,,150000,0,XOF,2024-05-01,,overdue,,,,Renter notified on May 5th,,,true
```

Note: `skip_ledger` defaults to `true` if omitted. To post specific rows to the ledger during import, set `skip_ledger=false`:

```csv
lease_id,renter_code,property_id,amount_due,amount_paid,currency,due_date,paid_date,status,payment_method,transaction_reference,late_fee_amount,notes,recorded_by_email,attachment_files,skip_ledger
L-2024-0042,,150000,150000,XOF,2024-12-01,2024-12-03,paid,cash,TR-2024-1201,0,Recent payment - post to ledger,agent@maagi-demo.com,receipt_dec_2024.pdf,false
L-2024-0042,,150000,150000,XOF,2024-01-01,2024-01-05,paid,cash,TR-2024-0105,0,Old payment - review later,agent@maagi-demo.com,,true
```

### Renter Payment Template (Using Renter Code -- Alternative)

When agencies don't have MAAGI lease numbers but imported renters via the onboarding flow, they can use the renter code instead:

```csv
lease_id,renter_code,property_id,amount_due,amount_paid,currency,due_date,paid_date,status,payment_method,transaction_reference,late_fee_amount,notes,recorded_by_email,attachment_files,skip_ledger
,R-XYZKL,,150000,150000,XOF,2024-03-01,2024-03-05,paid,cash,TR-2024-0312,0,March rent,agent@maagi-demo.com,receipt_march_2024.pdf,true
,R-XYZKL,,150000,100000,XOF,2024-04-01,2024-04-15,partial,orange_money,OM-20240415-9921,5000,Partial payment,agent@maagi-demo.com,,true
,R-ABCDE,PROP-2024-001,200000,200000,XOF,2024-03-01,2024-03-03,paid,bank_transfer,VIR-0042,0,Renter with multiple leases - disambiguated by property,,,true
```

### Owner Disbursement Template

```csv
property_id,owner_email,amount,currency,commission_amount,commission_rate,net_amount,disbursement_date,period_start,period_end,payment_method,transaction_reference,status,notes,engagement_id,recorded_by_email,attachment_files,skip_ledger
PROP-2024-001,owner@example.com,150000,XOF,15000,10,135000,2024-03-10,2024-03-01,2024-03-31,bank_transfer,VIR-2024-0045,completed,March 2024 rent minus commission,,finance@maagi-demo.com,bank_transfer_march.pdf,true
PROP-2024-001,owner@example.com,150000,XOF,15000,10,135000,2024-04-12,2024-04-01,2024-04-30,bank_transfer,VIR-2024-0089,completed,April 2024 disbursement,,finance@maagi-demo.com,bank_transfer_april.pdf;statement_april.pdf,false
```

### ZIP Structure (When Attachments Are Needed)

```
renter_payments_2024.zip
  |-- manifest.csv          <- the renter payment CSV above
  |-- files/
       |-- receipt_march_2024.pdf
       |-- cheque_photo.jpg
       |-- bank_transfer_march.pdf
       |-- bank_transfer_april.pdf
       |-- statement_april.pdf
```

---

## 7. Benefits

### For Agencies
- **Zero-downtime migration**: Import years of data without manual entry.
- **Zero financial risk during import**: Phase A creates records without affecting ledger balances. Agencies review and verify before any financial impact occurs.
- **Selective ledger control**: Agencies choose exactly which imported records to post to the ledger. Problematic rows can be skipped without affecting other records.
- **Audit trail preserved**: Every imported record carries `source = "import"`, `ledger_status`, the original `recorded_by`, and linked supporting documents.
- **Year-based ledger navigation**: Ledger views support year filtering, essential for browsing multi-year historical data.
- **Flexible references**: Lease references accept both UUIDs and human-readable numbers; renter codes as alternative to lease IDs -- all via existing resolvers.
- **Familiar UI**: Same import page and progress tracking used for other bulk imports.

### For the Platform
- **Zero new infrastructure**: Reuses existing upload endpoint, ZIP extractor, async orchestrator, NATS events, outbox pattern, and file storage.
- **Consistent patterns**: New processors follow the exact same `ImportProcessor` interface as the 10 existing processors.
- **Extensible**: The same pattern can be used for future import types (maintenance records, inspection reports).

### For Data Quality
- **Three-layer validation**: (1) `validate_only = true` for pre-flight checks, (2) Phase A import with duplicate detection, (3) Phase B review before ledger posting.
- **Duplicate detection**: Prevents accidentally double-importing the same payment.
- **Error reporting**: First 100 errors stored on `ImportJob.ErrorDetails` and visible via `GET /api/v1/imports/jobs/:id`.
- **Progress tracking**: Real-time progress via existing NATS events + WebSocket notifications.
- **Ledger status tracking**: `GET /imports/jobs/:id/ledger-status` provides a summary of posted/pending/skipped counts.

---

## 8. Ledger Impact and Reconciliation

### 8.1 How the Financial Ledger Works Today

The MAAGI financial system uses a **hybrid running-balance architecture**:

| Component | How Balance Is Tracked | Where Stored |
|---|---|---|
| **Renter Account** | Running balance stored directly on the account aggregate | `financial.renter_accounts.balance` (JSONB) |
| **Owner Account** | Running balance stored directly on the account aggregate | `financial.owner_accounts.balance` (JSONB) |
| **Agency Account** | Running balance stored directly on the account aggregate | `financial.agency_accounts.balance` (JSONB) |
| **Ledger Entries** | Each entry stores the account's running balance *after* that entry, for audit trail | `financial.ledger_entries.balance` (JSONB) |

**Critical detail**: Account balances are **not computed** from ledger entries. They are maintained via explicit `UpdateBalance()` calls after each entry is posted. There is no "recalculate from ledger" method today.

**Double-entry flow for a rent payment** (what `LedgerService.PostRentPaymentDoubleEntry()` does):

```
1. Load renter account (current balance: e.g., 300,000 XOF owed)
2. Create renter payment entry:       -150,000 XOF → renter balance becomes 150,000
3. Create owner credit entry:         +135,000 XOF → owner balance increases
4. Create agency commission entry:     +15,000 XOF → agency balance increases
5. All 3 entries share one TransactionID
6. Reconciliation view validates: -150,000 + 135,000 + 15,000 = 0 ✓
```

### 8.2 What Happens When Historical Transactions Are Imported

#### Phase A: Import (Per-Row Ledger Control)

When an agency imports, say, 24 months of historical rent payments (500+ rows), each row is processed according to its `skip_ledger` value:

**For rows with `skip_ledger=true` (the default):**
1. **`RentPayment` record created** in `rental.rent_payments` with `source = 'import'` and `ledger_status = 'pending'`.
2. **No ledger entries created. No account balances changed.** The record is purely archival until explicitly posted.

**For rows with `skip_ledger=false`:**
1. **`RentPayment` record created** with `source = 'import'` and `ledger_status = 'posted'`.
2. **Ledger entries posted** via `LedgerService.PostRentPaymentDoubleEntry()` -- triple-entry (renter, owner, agency commission).
3. **Account balances updated** immediately.

The same logic applies to owner disbursements.

**Net effect on account balances after Phase A**: Depends on the agency's CSV. If they leave the default (`skip_ledger=true` for all rows), the balance impact is **zero**. If they mark specific rows as `skip_ledger=false`, only those rows affect balances. This lets agencies choose their risk level directly in their spreadsheet.

#### Phase B: Selective Ledger Posting (Agency-Controlled)

After reviewing the imported data, the agency selects which records to post. For each selected record:

**For each posted renter payment:**
1. `LedgerService.PostRentPaymentDoubleEntry()` creates triple-entry (renter, owner, agency commission).
2. Account balances updated: `RenterAccount.Balance`, `OwnerAccount.Balance`, `AgencyAccount.Balance`.
3. `payment.LedgerStatus` updated from `'pending'` to `'posted'`.

**For each posted owner disbursement:**
1. Ledger entries posted (double-entry: agency debit, owner credit, commission).
2. Account balances updated.
3. `transaction.LedgerStatus` updated from `'pending'` to `'posted'`.

#### Net Effect on Account Balances (After Phase B)

The effect depends on **which records the agency chooses to post**:

| Scenario | Account Balance Impact |
|---|---|
| Agency posts ALL imported records | Balances reflect full historical + current activity. Equivalent to if all payments had been recorded manually. |
| Agency posts only recent records (e.g., last 6 months) | Balances reflect recent history + current. Older records exist for audit but don't affect balances. |
| Agency posts NONE (keeps all as "pending") | Zero balance impact. Records are purely archival. |
| Agency selectively skips problematic rows | Balance reflects only the clean, verified subset. |

### 8.3 Reconciliation Challenges (Significantly Reduced by Two-Phase Design)

The two-phase approach eliminates or reduces most of the risks that would exist with automatic ledger posting:

#### Challenge 1: Chronological Ordering of Ledger Entries

**Problem**: Ledger entries store a running balance (`Balance` field) calculated at the time of posting. When the agency posts historical entries to the ledger (Phase B), the running balance on those entries will be based on the *current* account balance, not what the balance was historically.

**Severity**: **Reduced** -- the agency controls *when* and *which* entries are posted.

**Mitigation strategy**:
- The "Post to Ledger" endpoint processes selected entries sorted by `occurred_at` (ascending) to maintain correct chronological ordering within the batch.
- **Do NOT attempt to backdate running balances** -- the `Balance` field on posted entries will reflect "balance at time of posting". The `occurred_at` field preserves the true historical date.
- If the agency posts historical data *before* any live activity, the running balances will be correct from the start.
- After posting, a **balance recalculation** re-derives the account balance from the sum of all ledger entries.

#### Challenge 2: Overlap with Existing Live Activity

**Problem**: If an agency has been using MAAGI for 2 months and imports 24 months of history, then posts overlapping records to the ledger, there will be **double-counting**.

**Severity**: **Reduced** -- the agency can review imported records before posting and skip duplicates.

**Mitigation strategy**:
- **Duplicate detection** during import (Phase A): Check `lease_id + due_date + amount_due` before creating. If a matching payment exists, skip with a warning.
- **Import cutoff date**: Recommend agencies specify a cutoff date in their CSV. The processor can enforce this via `ImportJob.Options["cutoff_date"]`.
- **Review before posting** (Phase B): The "Post to Ledger" UI shows imported records alongside existing payments, making duplicates visible before they affect balances.
- **Validation report**: `validate_only = true` mode shows which rows would be duplicates *before* committing any data.

#### Challenge 3: Financial Dashboards and Reports

**Problem**: Once imported records are posted to the ledger (Phase B), financial dashboards and reports will reflect the historical data.

**Severity**: **Low** -- the agency explicitly triggers this by posting to the ledger, so the change is expected and controlled.

**What changes after Phase B posting**:

| Report / Dashboard | Impact |
|---|---|
| **Renter Payment History** | Shows all imported payments. Timeline extends backward. |
| **Owner Statement** | Shows all imported disbursements. Cumulative totals jump. |
| **Financial Dashboard KPIs** | Revenue, collection rate, outstanding balances all change. |
| **Renter Balance** | Correctly reflects net of all charges and payments. |
| **Transaction Reconciliation View** | Remains balanced (each posted transaction nets to zero). |

**Mitigation strategy**:
- Financial reports already support **date range filtering** and the new **year-based view** (see Section 8.6).
- Add a `source` filter to financial reports so agencies can view "import-only" vs. "live-only" data.
- Display an info banner after posting: "Historical data posted on [date]. Financial totals include imported records."

**Note**: During Phase A (before posting), dashboards are completely unaffected. Imported payments with `ledger_status = 'pending'` do not appear in ledger-based reports.

#### Challenge 4: Settlement and Payout Flow Integrity

**Problem**: The settlement flow uses the current account balance. If historical payments are posted to the ledger *after* a renter has been settled, the settlement amounts would be wrong in retrospect.

**Severity**: **Reduced** -- the agency controls when posting happens.

**Mitigation strategy**:
- **Import and post before first settlement**: Recommend agencies complete Phase B posting *before* processing any settlements.
- **Warn during posting**: If a renter has an existing settlement record, show a warning before posting historical entries to their account.
- **Post-import settlement recalculation**: If settlements have already occurred, flag them for manual review.

### 8.4 Recommended Import Sequence for Agencies

The order in which data is imported matters. Agencies should follow this sequence:

```
Step 1: Import owners           (prerequisite: none)
Step 2: Import properties       (prerequisite: owners)
Step 3: Import renters          (prerequisite: none)
Step 4: Import leases           (prerequisite: properties, renters)
Step 5: Create financial accounts (automatic during lease creation)
         ↓
   === PHASE A: FINANCIAL HISTORY IMPORT (this proposal) ===
         ↓
Step 6: Import renter payments  → records created with ledger_status='pending'
Step 7: Import owner disbursements → records created with ledger_status='pending'
         ↓
   === REVIEW ===
         ↓
Step 8: Review imported records in UI (filter, verify, check for duplicates)
         ↓
   === PHASE B: SELECTIVE LEDGER POSTING ===
         ↓
Step 9: Select records to post → POST /imports/jobs/:id/post-ledger
Step 10: Skip/exclude unwanted rows → PATCH /imports/jobs/:id/skip-ledger
Step 11: Run reconciliation report (verify balances)
         ↓
   === LIVE OPERATIONS ===
         ↓
Step 12: Begin live operations (record new payments, process settlements)
```

**Note**: Since Phase A does not affect balances, agencies can safely import historical data even after live operations have begun. The risk only materializes during Phase B (posting), which the agency controls.

### 8.5 Post-Posting Reconciliation

After the agency completes Phase B (posting selected records to the ledger), the system runs reconciliation:

1. **Verify double-entry balance**: Query the `financial.transaction_reconciliation` view for all posted transactions from this import job. Every transaction must net to zero.

2. **Recalculate account balances**: Since entries may be posted in non-historical order, re-derive each affected account's balance from the sum of all ledger entries:
   ```sql
   UPDATE financial.renter_accounts ra SET balance = (
     SELECT jsonb_build_object('amount', COALESCE(SUM((le.amount->>'amount')::NUMERIC), 0), 'currency', ra.balance->>'currency')
     FROM financial.ledger_entries le
     WHERE le.account_id = ra.id
   ) WHERE ra.id IN (SELECT DISTINCT account_id FROM financial.ledger_entries WHERE source_type = 'rent_payment_import');
   ```

3. **Generate reconciliation report** returned in the `post-ledger` response and stored in `ImportJob.Options["reconciliation"]`:
   ```json
   {
     "accounts_updated": 42,
     "transactions_balanced": 500,
     "transactions_unbalanced": 0,
     "total_posted_revenue": 75000000,
     "total_posted_commissions": 7500000,
     "total_posted_disbursements": 67500000,
     "records_still_pending": 12,
     "records_skipped": 3
   }
   ```

4. **Warn on anomalies**: Flag accounts where the post-import balance is negative (renter overpaid) or unexpectedly large.

### 8.6 Year-Based Ledger View

The existing ledger API already supports date range filtering:

```
GET /api/v1/accounts/renters/{id}/ledger?from_date=2024-01-01&to_date=2024-12-31
GET /api/v1/accounts/owners/{id}/ledger?from_date=2025-01-01&to_date=2025-12-31
```

The `LedgerRepository.GetEntriesByDateRange()` method powers this. With historical data imported, year-based filtering becomes essential for navigating large ledger histories.

#### Frontend Year Selector

Add a year-selector dropdown to ledger and statement pages:

```
┌──────────────────────────────────────────────────┐
│  Renter Ledger: Amadou Diallo                    │
│                                                  │
│  Year: [2024 ▼]  Source: [All ▼]                 │
│                                                  │
│  Date       │ Description    │ Amount   │ Balance│
│  2024-01-05 │ Rent payment   │ -150,000 │  0     │
│  2024-02-03 │ Rent payment   │ -150,000 │  0     │
│  ...        │                │          │        │
└──────────────────────────────────────────────────┘
```

The year dropdown populates from the range of `occurred_at` dates in the ledger. Selecting a year sets `from_date = YYYY-01-01` and `to_date = YYYY-12-31`. A "Source" filter allows viewing `import` vs. `manual` entries.

**Implementation**: This is a frontend-only change -- no backend modifications needed. The backend already returns ledger entries filtered by date range.

---

## 9. Risks and Guidance for Agencies

### 9.1 Risks Agencies Should Be Aware Of

| Risk | Severity | Description | Recommendation |
|---|---|---|---|
| **Double-counting at posting time** | Medium (was High) | If a payment was already recorded manually in MAAGI *and* appears in the import CSV, posting it to the ledger will double-count it. | Run with `validate_only = true` first. During Phase B review, check for duplicates before posting. The UI shows existing payments alongside imported ones. |
| **Balances unaffected until posting** | Info | Phase A (import) does NOT change any account balances. Balances only change when the agency explicitly posts records to the ledger in Phase B. | This is by design -- agencies have full control over when balances are affected. |
| **No undo for posted ledger entries** | High | Once records are posted to the ledger (Phase B), the ledger entries and balance changes are permanent. However, records that are still in `pending` status can be safely deleted or skipped. | Start by posting a small test batch (one month). Verify balances are correct before posting the full history. Use "Skip" for any problematic rows. |
| **Attachment files are permanent** | Low | Files uploaded from the ZIP are stored permanently in S3. Deleting the import job does not delete the stored files. | Only include attachments that should be permanently retained. |
| **Currency mismatches** | Medium | If the CSV contains amounts in a different currency than the tenant's default, and the `currency` column is omitted, all amounts will be recorded in the wrong currency. | Always specify the `currency` column if any doubt exists. Verify the first few rows in `validate_only` mode. |
| **Commission recalculation** | Medium | Imported owner disbursements include historical commission amounts that may differ from the agency's current commission rate. The system accepts the imported values as-is (it does not recalculate commissions). | This is correct behavior for historical data. If the agency changed rates over time, each row should reflect the rate that was active at that time. |
| **Renter with multiple leases** | Low | If using `renter_code` instead of `lease_id`, and the renter has multiple active leases, the import will fail for that row unless `property_id` is also provided. | Include `property_id` in the CSV for any renter known to have multiple active leases. |
| **Large pending backlog** | Low | If an agency imports thousands of records and never posts them to the ledger, the pending records accumulate indefinitely. | Encourage agencies to complete Phase B within a reasonable timeframe. The ledger-status summary endpoint tracks progress. |

### 9.2 Pre-Import Checklist for Agencies

**Before Phase A (Import):**

- [ ] **All owners, properties, renters, and leases are already imported** into MAAGI.
- [ ] **Financial accounts exist** for all renters and owners referenced in the CSV (these are created automatically during lease creation).
- [ ] **The CSV has been validated** using `validate_only = true` with zero critical errors.
- [ ] **Duplicate payments have been excluded** -- any payments already recorded manually in MAAGI should not appear in the CSV.
- [ ] **A cutoff date is established** -- the CSV should not include payments for periods where MAAGI was already in active use.
- [ ] **Attachment files are verified** -- all filenames referenced in `attachment_files` exist in the ZIP's `files/` directory.

**Before Phase B (Posting to Ledger):**

- [ ] **Imported records have been reviewed** in the UI -- amounts, dates, and lease mappings are correct.
- [ ] **No settlements or payouts are in progress** for any of the referenced renters/owners.
- [ ] **All team members are informed** that financial dashboards will change after posting.
- [ ] **A backup of current account balances** has been taken (for manual comparison if needed).
- [ ] **Start with a small batch** -- post one month of data first and verify balances before posting the full history.

---

## 10. Trade-offs and Technical Risks

| Trade-off / Risk | Impact | Mitigation |
|---|---|---|
| **ZIP size limit** (200MB compressed) may be restrictive for agencies with thousands of scanned receipts | Agencies with very large attachment volumes need multiple uploads | Allow multiple ZIPs per entity type; chunk by month/year. Configurable via `IMPORT_MAX_CSV_SIZE_BYTES` env. |
| **Imported payments bypass normal business rules** (e.g., no late fee auto-calculation, no notifications) | Historical data may not match what the system would have calculated | Accept imported values as-is; document this clearly. No events are published during import (Phase A). Only `LedgerService` is called directly during posting (Phase B). |
| **Running balance on ledger entries is non-historical** | `Balance` field on posted entries reflects posting-time balance, not the true historical balance at `occurred_at` | Acceptable trade-off. Reports should use `occurred_at` for date-based queries. Account-level balance is correct after post-posting recalculation. |
| **Two-phase UX adds complexity** | Agencies must complete both import AND selective posting | The review step is valuable -- it prevents accidental balance corruption. The UI can offer "Post All" for agencies confident in their data. |
| **Large imports consume memory** during ZIP extraction | A 200MB ZIP extracted holds data in memory | `ZipExtractor` already validates decompressed size (500MB cap). Process files one-at-a-time via `ZipArchive.GetFile()`. |
| **Reference resolution adds DB queries per row** | Lease/owner/property lookups on every row | Pre-fetch all referenced entities in bulk during `PreProcess()` hook; cache in a map for `ProcessRecord()`. |
| **Partial posting on error** | If a "Post to Ledger" batch fails mid-way, some records are posted and some aren't. Account balances are partially updated. | Each record is posted individually with independent success/failure. The endpoint returns a detailed report (posted/skipped/failed). Unposted records remain in `pending` state for retry. Balance recalculation runs after the batch regardless. |

---

## 11. Alternatives Considered

### A. New Upload Endpoints (Rejected -- per assessment)

Creating separate `POST /api/v1/import/transactions/upload` and `GET /api/v1/import/transactions/template` endpoints was the original proposal. After assessing the existing import module, this is **unnecessary** because:
- `POST /api/v1/imports/jobs` already handles CSV and ZIP uploads with auto-detection.
- Template download works automatically via the processor registry.
- Job listing, status, and cancellation are already implemented.

### B. Direct Database Insert (Rejected)

Bypassing the domain layer and inserting directly into tables would be faster but:
- Skips validation and business rules.
- Does not create ledger entries.
- Does not publish domain events.
- Creates maintenance debt and audit gaps.

### C. API Replay (Rejected)

Replaying the `POST /api/v1/payments/record` endpoint for each row:
- Would work but is extremely slow (HTTP round-trip per record).
- Does not support file attachments in batch.
- Would flood audit logs and event streams with synthetic "live" events.

### D. Single CSV Without ZIP (Supported as Fallback)

The existing handler auto-detects CSV vs. ZIP by file extension and content type. If an agency has no attachments, they can upload a plain CSV file -- the handler saves it to S3 and the orchestrator processes it via the standard CSV path. Both paths are supported with zero additional code.

---

## 12. Success Metrics

| Metric | Target | How Measured |
|---|---|---|
| Import throughput | >= 100 records/second (without attachments) | `ImportJob.ProcessedRecords` / duration |
| Import throughput | >= 20 records/second (with attachments) | Measured during integration tests |
| Validation accuracy | 0 false positives on valid data | Validated against 3 agency sample datasets |
| Ledger consistency | 100% of posted payments have corresponding balanced ledger entries | Post-posting reconciliation query |
| Phase B completion rate | 95%+ of imported records posted or skipped within 7 days | `GET /imports/jobs/:id/ledger-status` tracking |
| File storage reliability | 100% of referenced files accessible after import | Verify all attachment references resolve to valid stored files |
| Error reporting clarity | Agencies can fix and re-import failed rows without engineering help | User testing with sample error reports |
| Zero data loss | No imported records lost during processing | Compare `total_records` with `successful + failed` counts |

---

## 13. Future Enhancements

Out of scope for this proposal but natural next steps:

1. **Column Mapping UI**: Allow agencies to map their own CSV column names to MAAGI fields (e.g., "Montant" -> `amount_due`). The orchestrator already has French header mapping infrastructure that could be extended.
2. **Import Rollback**: Delete all records from an import job that are still in `ledger_status = 'pending'` (safe, no ledger impact). For posted records, create reversal entries in the ledger.
3. **Bulk Ledger Unpost**: Allow agencies to reverse ledger entries for a specific import job (creates offsetting entries, returns balances to pre-posting state).
4. **Cross-Entity Import**: Single ZIP containing renter payments and owner disbursements in separate CSV files, processed in dependency order.
5. **Excel Support**: Accept `.xlsx` files in addition to CSV (existing `ZipExtractor` already allows `.xlsx` extensions).
6. **Bulk `skip_ledger` Override**: A job-level option `default_skip_ledger=false` that overrides the per-row default, posting all rows to the ledger during import. For agencies confident in their entire dataset.

---

## 14. Open Questions

1. ~~**Should imported payments trigger domain events?**~~ **Resolved**: No. The import processor skips event publishing entirely. Ledger posting happens explicitly via the `post-ledger` endpoint, which calls `LedgerService` directly without events.

2. **Currency handling for multi-currency agencies**: Should each row specify its own currency, or should the import enforce a single currency per job? Recommendation: Per-row currency with a job-level default (passed via `ImportJob.Options["default_currency"]`).

3. **Idempotency key**: Should we require a unique `external_reference` per row to enable safe re-imports? Recommendation: Yes for owner disbursements (use `transaction_reference`); optional for renter payments (use `lease_id + due_date` as natural key).

4. **Historical date ordering**: Should imported payments be required in chronological order? Recommendation: No, but the "Post to Ledger" endpoint sorts selected entries by `occurred_at` before processing to maintain correct running balances.

5. **Pending record retention**: How long should records with `ledger_status = 'pending'` be retained? Recommendation: Indefinitely, but show a dashboard reminder if records are pending for more than 30 days.

---

## 15. Approval Checklist

- [ ] Product Owner -- confirms agency requirements and priorities
- [ ] Backend Lead -- approves domain model changes and ledger integration
- [ ] Frontend Lead -- confirms import UI scope (or defers to Phase 2)
- [ ] Security -- reviews file upload handling (existing `ZipExtractor` security measures apply)
- [ ] DevOps -- confirms S3 storage capacity for attachment volumes

---

## 16. Files Changed Summary

| File | Action | Description |
|------|--------|-------------|
| `internal/modules/import/domain/value_objects.go` | Modify | Add `EntityTypeRenterPayments`, `EntityTypeOwnerDisbursements` |
| `internal/modules/import/domain/value_objects_test.go` | Modify | Update test expectations for new types |
| `internal/modules/import/domain/import_job.go` | Modify | Add new types to `validTypes` slice |
| `internal/modules/import/application/services/import_orchestrator.go` | Modify | Add type mappings, generalize ZIP condition |
| `internal/modules/rental/domain/rent_payment.go` | Modify | Add `Source`, `LedgerStatus`, `ImportJobID` fields |
| `internal/infrastructure/database/migrations/YYYYMMDDHHMMSS_add_import_tracking_to_rent_payments.sql` | **NEW** | Add `source`, `ledger_status`, `import_job_id` columns |
| `internal/modules/import/infrastructure/processors/renter_payment_import_processor.go` | **NEW** | Processor implementation (creates payments with `ledger_status='pending'`, no events) |
| `internal/modules/import/infrastructure/processors/owner_disbursement_import_processor.go` | **NEW** | Processor implementation (creates transactions with `ledger_status='pending'`, no events) |
| `internal/modules/import/interfaces/http/handlers/import_handler_v2.go` | Modify | Add `PostToLedger`, `SkipLedger`, `GetLedgerStatus` handlers |
| `internal/modules/import/application/services/ledger_posting_service.go` | **NEW** | Service for selective ledger posting of imported records |
| `cmd/api/bootstrap/modules/import.go` | Modify | Register both new processors, add ledger posting routes |
| `frontend/maagi-ui/src/features/imports/components/ImportLedgerReview.vue` | **NEW** | UI for reviewing and selectively posting imported records |
| `frontend/maagi-ui/src/features/financial/components/LedgerYearSelector.vue` | **NEW** | Year-selector dropdown for ledger views |

---

## 17. References

| Document | Path |
|---|---|
| Import Module (domain) | `internal/modules/import/domain/` |
| ImportProcessor Interface | `internal/modules/import/domain/import_processor.go` |
| ImportOrchestrator | `internal/modules/import/application/services/import_orchestrator.go` |
| ZipExtractor | `internal/modules/import/application/services/zip_extractor.go` |
| Import Handler V2 | `internal/modules/import/interfaces/http/handlers/import_handler_v2.go` |
| Import Bootstrap | `cmd/api/bootstrap/modules/import.go` |
| Entity Resolvers | `internal/modules/import/application/services/resolvers/` |
| RentPayment Domain Entity | `internal/modules/rental/domain/rent_payment.go` |
| Financial Ledger Model | `internal/modules/financial/domain/ledger_entry.go` |
| Financial Transaction Model | `internal/modules/financial/domain/transaction.go` |
| Renter Account Domain | `internal/modules/financial/domain/renter_account.go` |
| Owner Account Domain | `internal/modules/financial/domain/owner_account.go` |
| Ledger Service (Double-Entry) | `internal/modules/financial/application/services/ledger_service.go` |
| Renter Account Service | `internal/modules/financial/application/services/renter_account_service.go` |
| Account & Ledger Migration | `internal/infrastructure/database/migrations/20260211000001_account_ledger_tables.sql` |
| Transaction Reconciliation View | `financial.transaction_reconciliation` (SQL view in migration above) |
| File Storage Service | `internal/modules/documents/files/application/interfaces/storage_service.go` |
| API Guidelines | `CLAUDE-API-GUIDELINES.md` |
