## Status: complete

# Backend audit — import module (wave 2, prefix `IMP-`)

Commit audited: `4a1761f32`. Static only. Severity per the phase-1 brief. "Confirmed" = call path traced in code; anything that depends on Postgres lock/runtime behaviour is marked Likely / Needs verification.

## 1. Scope covered

- `internal/modules/import/**` (domain, application services incl. orchestrator, registry, ZIP extractor, ledger posting service; infrastructure repositories/sqlc/resolvers; all processors; interfaces/http handlers incl. admin handler). Test files read only where they document behaviour.
- Wiring: `cmd/api/bootstrap/modules/import.go` (routes `:870-925`, processors, adapters, drain loop), `import_file_encryption.go`, `invoice_import_wiring.go`.
- Cross-reads (only to trace import calls): `shared/infrastructure/database/{pgx_tenant_context,pgx_tx_context}.go`, `shared/infrastructure/encryption/*`, `files/.../file_service.go` (UploadFile/DownloadFile), `rental/domain/rent_payment.go` (RecordPayment), `rental/.../lease_crud.go`, `financial/.../legacy_invoice_import_service.go`, `invoice_numberer.go`, `shared/numbering/pgx_repository.go`, `configs/roles/*.yaml`, `configs/reference/role_catalog.json`, event stream definitions (3 sources), baseline migration for `import.*`.
- Importers that exist (registry, 17 entity types = `chk_import_jobs_type`): owners, properties, properties_with_units, prospects, renters, leases, lease_onboarding, tax_records, legacy_combo, documents (ZIP), renter_payments (legacy rent_payments path + matcher hook), renter_payments_invoice (invoice-native), owner_disbursements, expenses, invoices, renter_opening_balances, owner_opening_balances. Plus 4 synchronous endpoints (`owners`, `owners-properties`, `owners-renters`, `migration`) that bypass the job queue.
- **No XLSX/XLS parser exists in the module** (CSV and ZIP only), so XXE / XLSX zip-bomb / XLSX formula parsing are N/A. XLSX appears only as an allowed *attachment* extension in ZIP imports.
- Skimmed, not line-audited: `legacy_combo_*` (≈3.4k LOC), `tax_record_import_*`, `property_*`, `prospect_*`, `matcher_import_hook.go`, `preview_report.go`, `zip_manifest_parser.go`, `first_payment_composition_validator.go`. Tests not audited. Rental bulk import (`rental.bulk_import_*`) is out of scope (rental-ops report).

## 2. Summary

Counts: **Critical 0 · High 8 · Medium 16 · Low 7 · Info 2** (33 findings).

| ID | Sev | Area | Title | Confidence |
|---|---|---|---|---|
| IMP-01 | High | Job lifecycle | Whole import job runs in ONE ambient DB transaction: status/progress invisible, failure status rolled back, 30-min timeout discards everything | Confirmed |
| IMP-02 | High | Job lifecycle | Cancel does not stop processing; it blocks on the row lock and then overwrites the finished job as `failed` with stale counters | Likely |
| IMP-03 | High | Tenant isolation / concurrency | Singleton processors keep per-job state; concurrent jobs (same or different tenants) cross-contaminate (legacy ids → foreign owner/property IDs, job ids, resolver maps) | Confirmed |
| IMP-04 | High | Tenant isolation | A ZIP archive stays on the singleton processors after the job: a later CSV-only job of another tenant can import the previous tenant's files | Confirmed (code) |
| IMP-05 | High | Availability | Unrecovered panic in the job goroutine kills the whole API process (documents type with a CSV; concurrent map writes) | Confirmed |
| IMP-06 | High | Idempotency / money | Re-import or double submit of a legacy `renter_payments` file doubles `amount_paid` and the ledger postings | Confirmed |
| IMP-07 | High | Money | `parseAmount` mis-parses locale numbers (`150 000,00` → 15 000 000, `150.000` → 150), truncates, accepts negatives, ignores currency exponent | Confirmed |
| IMP-08 | High | Encryption / data loss | Documents/attachments imported from ZIP are stored in the import-only encrypted envelope; the Files module serves ciphertext | Confirmed (static) |
| IMP-09 | Medium | Admin | `POST /imports/post-pending-payments` always returns 500 (`user_id` asserted as `string`, it is `domain.ID`) | Confirmed |
| IMP-10 | Medium | Concurrency | The long tx holds numbering-counter row locks and thousands of savepoints: live invoicing/leasing for the tenant stalls during an import | Likely |
| IMP-11 | Medium | Idempotency | No job-level idempotency (no file hash, no key, no per-tenant concurrency cap); dedup reads cannot see a concurrent job's rows; disbursement dedup ignores amount | Confirmed |
| IMP-12 | Medium | AuthZ (in-tenant) | Ledger post/skip endpoints are not bound to the job: arbitrary `payment_ids` of the tenant, unvalidated job id, idempotency key built from the URL job id | Confirmed |
| IMP-13 | Medium | Error handling | Rows whose `ProcessRecord` returns a Go error vanish (not failed, not reported, row numbers shift); `PreProcess`/`PostProcess` errors are swallowed | Confirmed |
| IMP-14 | Medium | Validation | `validate_only` creates a job that never runs; `skip_duplicates`/`continue_on_error` form fields are ignored | Confirmed |
| IMP-15 | Medium | DoS / uploads | Everything is buffered in memory (ZIP 200 MB ×2, files up to 500 MB ×3+), size checks are declared-size based, no concurrency cap, sync endpoints have no cap, ZIP temp file is plaintext and leaks | Confirmed |
| IMP-16 | Medium | Error handling | Raw `err.Error()` (service/DB text) and raw cell values are returned to clients and persisted in job rows | Confirmed |
| IMP-17 | Medium | PII in logs | 137 raw `fmt.Printf` in import code, many with owner/renter email, phone, names | Confirmed |
| IMP-18 | Medium | Money | Currency defaults to `XOF` in ~25 places regardless of tenant; `NewMoney(float)` truncates; major/minor unit meaning differs between processors | Confirmed |
| IMP-19 | Medium | Dates | Invalid dates silently replaced (paid_date → now, issue_date → year 0001); dd/mm-first ambiguity; no agency time zone | Confirmed |
| IMP-20 | Medium | Data integrity | Owner de-dup merges distinct owners that share a name; identity documents silently dropped when the key is missing | Confirmed |
| IMP-21 | Medium | Notifications | Import WebSocket notifications are silently dropped (adapter type assertion) | Confirmed |
| IMP-22 | Medium | Events / resumability | Job start rides a non-durable core-NATS subscription + fire-and-forget goroutine; no recovery, no file reference on the job row | Confirmed |
| IMP-23 | Medium | Data integrity | Legacy-combo PostProcess rewrites `status` of every owner in the tenant, not only the imported ones | Confirmed |
| IMP-24 | Medium | Concurrency / load | Pending-payment drain loop runs on every instance, caps at 1000 tenants, and re-runs expense posting + owner reconciliation per tenant every 15 min | Confirmed |
| IMP-25 | Low | Encryption | AES-256-CTR with no integrity tag, single global key, unauthenticated envelope, silent plaintext pass-through | Confirmed |
| IMP-26 | Low | Validation | Document manifest rows are unvalidated (`entity_type` free text, UUID fallback accepts foreign IDs, `security_classification` ignored) | Confirmed |
| IMP-27 | Low | Parsing | CSV header mapping is non-deterministic and over-broad; only UTF-8 BOM; no encoding detection; no column cap | Confirmed |
| IMP-28 | Low | API | `total` in job list = page size; `dataRowIndex` drift; misc | Confirmed |
| IMP-29 | Low | Output safety | Raw cell text stored and later exported to CSV without formula neutralisation (reporting writer) | Likely |
| IMP-30 | Low | Data hygiene | Import files land in tenant Files (`uploaded_by = tenantID`), never deleted; job rows never purged | Confirmed |
| IMP-31 | Low | Money | Commission rule → effective rate (float) → amount round-trip can be off by 1 minor unit | Likely |
| IMP-32 | Info | AuthZ | `tenant:bulk_import` is held only by `agency_owner`/`agency_admin` (YAML + DB catalog); persona gate not mounted, single permission check | Confirmed |
| IMP-33 | Info | Tenant isolation | Resolvers and legacy prefetch rely 100 % on RLS (no explicit `tenant_id` predicate) | Confirmed |

## 3. Findings

### IMP-01 | High | Job lifecycle | Whole import job runs in one ambient DB transaction
**Evidence:** `import_event_handler.go:149-156` runs `ProcessImportJob` inside `rlsRunner.RunInBackgroundRLS`, wired at `cmd/api/bootstrap/modules/import.go:726`; `repositories/background_rls_runner.go:30-35` is `database.RunInTenantTx`, which stashes the tx in ctx; `database.InTenantTx` (`pgx_tx_context.go:77-97`) then makes every repo/service call a savepoint inside it. The code says so itself: `legacy_combo_lifecycle.go:246-249` "the whole import is one RunInBackgroundRLS tx, so the owners/engagements created by this run are uncommitted". The orchestrator comment `import_orchestrator_jobs.go:332-335` ("each row in its own tenant-scoped transaction") is stale.
**Impact:** (1) `GET /imports/jobs/:id` runs on another connection and sees only the committed row: status `pending`, 0 processed, for the whole run (up to 30 min). (2) Every failure path (`job.FailWithMessage` + `Save` then `return err`, e.g. unreadable ZIP/CSV, `failed to update job completion`, ctx deadline) is rolled back with the tx, so the job stays `pending` forever with no error visible. (3) At the 30-min `context.WithTimeout` (`:149`) all remaining rows fail, the final `Save` fails, and **all work done is discarded**. (4) Side effects outside the tx survive a rollback: S3 document objects, `SaveSkippedRows` (own `RunInTenantTx`, `import_skipped_row_store.go:38`), direct-bus progress events (`publishProgressEvent`). (5) Atomicity is the only upside (crash = no partial data); it is accidental and undocumented.
**Confidence:** Confirmed.
**Suggested direction:** Decide the contract explicitly: either commit per row/batch (job row on its own tx, resumable by row offset) or keep one tx but persist job status/progress on a separate tx and bound the job size; add a reaper for `pending`/`processing` jobs.

### IMP-02 | High | Job lifecycle | Cancel is cosmetic and can corrupt the finished job
**Evidence:** `import_orchestrator_jobs.go:703-725` `CancelJob`: `FindByID` → `job.FailWithMessage("Job cancelled by user")` → `Save`, with a `// TODO: Implement cancellation logic`. The processing loop (`:403-540`) never re-reads status. `UpdateImportJob` (`sqlc/queries/import_jobs.sql:15-21`) is `WHERE id AND tenant_id` only (no status/version guard) and writes all counters from the in-memory object.
**Impact:** The import keeps creating owners/leases/payments (and auto-posts to the ledger) after the user cancelled. Because the processing tx holds the row lock from `StartProcessing`'s UPDATE until commit, the cancel request's UPDATE blocks (HTTP request hangs) and, when the import commits, overwrites the job with status `failed` and the **stale pre-run counters/validation_errors** while all data is imported. Cancel of a still-`pending` job works (`CanStart` then refuses).
**Confidence:** Likely (static inference of the row-lock wait; the non-cancellation itself is Confirmed).
**Suggested direction:** Cooperative cancel flag checked per row; guarded UPDATE (`WHERE status IN (...)`/version); return 409 for `processing`.

### IMP-03 | High | Tenant isolation / concurrency | Singleton processors with per-job mutable state
**Evidence:** Processors are registered once (`import.go:112-300`) and the orchestrator runs each job in its own goroutine with no serialisation (`import_event_handler.go:137`). State written per job and read per row: `legacy_combo_lifecycle.go:37-46` (PreProcess **wipes** `ownerCache/propertyCache/unitCache/renterCache/engagementCache`), caches keyed only by legacy id (`legacy_combo_entities.go:36,53,161`: `p.ownerCache[legacyOwnerID]`, no tenant in key); `legacy_lease_resolution.go:36-45` (`l.maps`, per-tenant prefetch, shared by invoices/payments/opening balances); `renter_payment_import_core.go:1040-1062` (`seenLeases`, `installmentSeq`, `currentImportJobID`, `tenantRegulatoryProfile`); `owner_disbursement_import_processor.go:335-367` (`currentJobID`, `currentTenantID`, `legacyMaps`); `owner_import_processor` (`seenIdentityKeys`).
**Impact:** Two jobs at once (two tenants importing on the same instance, or one tenant double-submitting) share this state. Examples: tenant B's legacy_combo row with legacy owner `1` resolves to tenant A's cached owner UUID, then B's property/engagement/owner-account rows reference A's owner (FKs do not honour RLS; ledger legs can land on A's owner account); B's PreProcess clears A's caches mid-run; payments are stamped with the other job's `ImportJobID`, so the end-of-job `FindByImportJobID` auto-post misses them and idempotency keys point at the wrong job; legacy-id maps/regulatory profile of the wrong tenant are used. Maps are written without locks (see IMP-05).
**Confidence:** Confirmed (shared state + concurrent execution); exploit needs overlapping jobs with colliding legacy ids (common ids like `1`, `2`).
**Suggested direction:** Make processors stateless (per-job context object created in PreProcess and passed to ProcessRecord), key every cache by tenant, and cap import concurrency per tenant/global.

### IMP-04 | High | Tenant isolation | Stale ZIP archive reused across jobs and tenants
**Evidence:** `zipArchive` is a field on `DocumentImportProcessor` (`document_import_processor.go:31,55`), `RenterPaymentImportProcessor` (`renter_payment_import_processor.go:29,328`) and `OwnerDisbursementImportProcessor` (`owner_disbursement_import_processor.go:45,509`), set only by `SetZipData` and **never reset** (not in PreProcess/PostProcess; `grep zipArchive` shows no `= nil`). A CSV-only job never calls `SetZipData` (`import_orchestrator_jobs.go:229-262` runs it only when `zip_temp_path` is set). Document processor: `PreProcess` returns an error when `zipArchive == nil` (`:334`) but the orchestrator ignores it (`:385-388`), and `ProcessRecord` uses `p.zipArchive.HasFile/GetFile` (`:197,234`). Renter payments/disbursements: `attachment_files` column + `p.zipArchive != nil` (`renter_payment_import_core.go:988-1013`, `owner_disbursement_import_processor_process.go:398-422`).
**Impact:** Tenant A runs one ZIP import; the archive (up to 500 MB) stays in memory. Tenant B (any agency admin) uploads a CSV with `entity_type=documents` (the handler accepts it, `import_handler_v2.go:75-100`, `isZipUpload` only by extension/content-type) whose `file_name` values guess A's file names: the files are imported into **B's** tenant as documents linked to B's entities. For renter payments/disbursements the same happens through `attachment_files`. "file not found in ZIP archive" vs success is also an oracle on A's file names. Needs: another tenant ran a ZIP import since the last process start, and guessable names. Critical by the severity guide (cross-tenant read); rated High for the preconditions.
**Confidence:** Confirmed (code path); runtime exploitation not tested.
**Suggested direction:** Hold the archive in a per-job object, clear it in PostProcess/defer, reject ZIP-dependent entity types when no ZIP was supplied, and make the orchestrator abort on PreProcess errors (IMP-13).

### IMP-05 | High | Availability | Unrecovered panic in the job goroutine takes down the API
**Evidence:** The job runs in `go func()` at `import_event_handler.go:137`; there is no `recover()` anywhere in `internal/modules/import` or the bootstrap import files (`grep recover()` → none), and `RunInTenantTx` only `defer tx.Rollback`. Triggers: (a) `entity_type=documents` with a CSV on a fresh process: `zipArchive` is nil, PreProcess error ignored, then `p.zipArchive.HasFile(...)` dereferences a nil `*ZipArchive` (`zip_extractor.go:154-160`, called at `document_import_processor.go:197`); (b) two overlapping `renter_payments` jobs: `p.installmentSeq[seqKey]++` and `p.seenLeases[...]` are unsynchronised maps (`renter_payment_import_core.go:955-958,656`) → Go's fatal "concurrent map writes" (not recoverable); (c) any other nil/index panic from a malformed row.
**Impact:** Any holder of `tenant:bulk_import` (agency_owner/agency_admin of any tenant; TEN-03 lets any authenticated user create an agency and become its owner) can crash the whole multi-tenant API, repeatedly, with a one-line CSV.
**Confidence:** Confirmed (a); (b) Confirmed code, needs two concurrent jobs.
**Suggested direction:** `recover()` per job and per row with job failure recorded; fix the nil/state causes; add a global concurrency limit.

### IMP-06 | High | Idempotency / money | Re-import doubles legacy renter payments and ledger postings
**Evidence:** `renter_payment_import_core.go:671-715`: an existing `source='import'` row for (lease, due_date) is treated as an installment (`case ep.Source == "import"` → `isInstallmentSum = true`) and `payment.RecordPayment` **adds** the CSV `amount_paid` again (`:828`; `rent_payment.go:268` `newTotalPaid = AmountPaid + amountPaid`, no reference check). Then `PostInstallment` (`:967`) posts another transaction with key `import:<importJobID>:<paymentID>:<ref>` (`ledger_posting_service.go:252`), which contains the **new** job id, so the unique index `uq_transactions_tenant_idempotency_key` does not fire. The code comment concedes the trade-off ("every second-installment CSV row was silently dropped… during re-import").
**Impact:** Uploading the same payments file twice (double click, retry after an uncertain failure, re-run to fix other rows) doubles `amount_paid` (status flips to `overpaid`) and, with `skip_ledger=false`, doubles renter credits, owner credits and agency commission in the ledger. The invoice-native path acknowledges the same exposure for rows without `transaction_reference` (`renter_payment_invoice_import_processor.go:181-185`, `renter_payment_invoice_bridge.go:188`) and the reference is not required by `ValidateRecord`.
**Confidence:** Confirmed.
**Suggested direction:** Key payments on (tenant, lease, due_date, transaction_reference/row hash) independent of job id; require a stable reference or a file-level fingerprint; make re-import of the same fingerprint a no-op.

### IMP-07 | High | Money | `parseAmount` locale and unit handling
**Evidence:** `infrastructure/processors/validation_utils.go:53-84`: removes spaces and **every comma**, then `ParseFloat` if a `.` remains, then `int64(f)`; used by payments, invoices (`invoice_import_processor.go:208,288`), opening balances, disbursements, payment bridge (`grep parseAmount(`: 20 sites). No upper bound, negatives accepted (callers check `< 0` inconsistently; invoices/opening balances accept negatives), no currency exponent.
**Impact:** French/West-African exports (the main market): `150 000,00` → `15000000` (×100); `1.234,56` → `1`; `150.000` (dot thousands) → `150` (÷1000); `149999.99` → `149999` (truncation). All silent: validation passes, rows succeed, wrong money posts to renter/owner ledgers. For EUR/USD-type tenants the amount is used as minor units (`150.50` → 150 = 1.50). Compare FLED-01/02 (×100 elsewhere); this is import-specific.
**Confidence:** Confirmed.
**Suggested direction:** One locale-aware decimal-string parser returning minor units by currency exponent, rejecting ambiguous separators, negatives where invalid and values above a sanity cap; show the parsed value in the dry-run preview.

### IMP-08 | High | Encryption / data loss | Import envelope applied to documents served by the Files module
**Evidence:** `import.go:1068-1095` `SaveUploadedFileWithEntity` calls `a.encryptContent(...)` (`MAAGIENC1` + JSON meta + AES-CTR) before `fileService.UploadFile`; used by documents import (`document_import_processor.go:273`), renter-payment attachments (`renter_payment_import_core.go:1011`) and disbursement attachments (`owner_disbursement_import_processor_process.go:422`). Only `fileServiceAdapter.GetFileReader` decrypts (`import_file_encryption.go:52-73`); `grep MAAGIENC1` finds no other reader, and `FileService.DownloadFile` returns raw storage bytes (`file_service.go:459-487`). Introduced by #504 (`d3a72047e`, 2026-10-14).
**Impact:** Every contract/ID/receipt imported via ZIP since #504 is stored as ciphertext under a normal `files` row with `application/pdf` etc.; users download garbage (and upload-time validation/virus scan ran on ciphertext). Size/checksum metadata describe the ciphertext.
**Confidence:** Confirmed (static); verify with one download of an imported document.
**Suggested direction:** Encrypt only the job source CSV; for entity documents use the Files module's own encryption path; add a migration/re-import plan for affected tenants.

### IMP-09 | Medium | Admin | `post-pending-payments` always fails with 500
**Evidence:** `admin_handler.go:70-80`: `userIDVal.(string)` else `500 invalid_user_context`; `RequireAuth` stores `user_id` as `domain.ID` (`auth_middleware.go:127`; `domain.ID` is a struct, `value_objects.go:15`). Route `import.go:919-923`. Gate itself is correct (`SystemAdminOnlyMiddleware`, `data_access.go:451-491`).
**Impact:** The documented break-glass drain never runs; only the 15-minute loop (IMP-24) drains. If it were fixed: `?tenant_id=` is applied through `InTenantTx(tenantID)` (new tx with that tenant's GUCs and the caller's role string), so the tenant switch itself goes through RLS as designed.
**Confidence:** Confirmed.
**Suggested direction:** Assert `domain.ID`; add a handler test with the real middleware; fold into the BACKLOG item for tenant-admin self-service.

### IMP-10 | Medium | Concurrency | Long transaction blocks live numbering and bloats subtransactions
**Evidence:** `shared/numbering/pgx_repository.go:61-65` `INSERT … ON CONFLICT DO UPDATE SET next_value = next_value + 1` inside the caller tx; `invoice_numberer.go:64-78` requires the ambient tx; invoice import uses it per row. Every enlisted repo call is a savepoint (`pgx_tx_context.go:84-96`).
**Impact:** The first imported invoice/lease/receipt number takes the counter row lock until the import commits; the same agency's staff creating invoices/leases/receipts wait (or time out) for the whole import, and lock-order inversion with live transactions can deadlock and abort one side (possibly the 30-minute import). Thousands of savepoints with writes exceed 64 sub-XIDs per top-level tx, a known cause of cluster-wide snapshot slowdown (SubtransSLRU).
**Confidence:** Likely (needs runtime check of lock waits / `pg_stat_slru`).
**Suggested direction:** Batch commits (see IMP-01) and run imports off-peak/queued per tenant.

### IMP-11 | Medium | Idempotency | No job-level idempotency; dedup is row-heuristic
**Evidence:** `import_handler_v2.go:62-345` has no idempotency key, no file hash (`import.import_jobs` has no hash/file column, baseline `:7069-7093`), no per-tenant "one active job" rule. Disbursements: key `import:<jobID>:<rowIdx>` (`owner_disbursement_import_processor_process.go:463-466`) plus a (property, owner, date) check that **ignores amount** (`:260`, `FindByPropertyOwnerDate`), so a legitimate second payout the same day is skipped as a duplicate while re-imports of the same file in the same job are not caught (the check runs on a separate tx and cannot see this job's uncommitted rows). Two concurrent jobs of the same file cannot see each other's uncommitted rows, so entities without a unique index are created twice. Invoices are the good case: external id + `uq_invoice_lease_role_period` (`invoice_import_processor.go:327-340,384-390`), opening balances use deterministic ids (`invoice_import_wiring.go:77-96`), the matcher path uses a content-hash receipt id.
**Impact:** Double submit / retry / overlapping jobs create duplicate payments, disbursements, expenses (dedup only if `reference` is filled) and renters.
**Confidence:** Confirmed (code); concurrency effect Likely.
**Suggested direction:** Store a content hash per tenant+type and refuse an identical active/completed job unless forced; serialise jobs per tenant; use business-key idempotency independent of job id.

### IMP-12 | Medium | AuthZ (in-tenant) | Ledger post/skip not bound to the import job
**Evidence:** `import_handler_v2.go:882-935` (PatchLedger) only `ParseID`s the job id. `ledger_posting_service.go:1116-1150`: with `payment_ids` set, `getPaymentsByIDs` loads any payment of the tenant (`GetByIDWithTenant`) regardless of job; `effectiveJobID` (the URL id) goes into the idempotency key `:626`; `SkipLedger` (`:1036-1083`) marks any payment `skipped` ("will never be posted") and appends an unbounded `reason` to notes; `GET /jobs/:id/ledger-status` works for non-existent job ids.
**Impact:** A `tenant:bulk_import` holder (agency_admin/owner only, so limited) can post or permanently exclude arbitrary rent payments, including non-import ones, and can defeat the idempotency key by varying the URL job id while two requests race (the in-memory `LedgerStatus` guard is not atomic). Cross-tenant is blocked (RLS + tenant param).
**Confidence:** Confirmed.
**Suggested direction:** Load the job first, require payments to carry `import_job_id = :id`, claim rows with `UPDATE … WHERE ledger_status='pending' RETURNING`.

### IMP-13 | Medium | Error handling | Dropped rows and swallowed hook errors
**Evidence:** `import_orchestrator_jobs.go:427-437`: `ProcessRecord` error → log and `continue` without `IncrementFailed`, `ValidationErrors` entry, or `dataRowIndex++` (all later row numbers drift by one per such row); `Complete()` then counts them as skipped (`SkippedCount: SkippedRecords + (Total - Processed)`, `import_job.go:211`). `:385-389` and `:591-594` log PreProcess/PostProcess errors and continue (prefetch failure leaves legacy maps nil → rows silently fall back to renter-code matching; document processor with no ZIP → panic, IMP-05).
**Impact:** Rows can disappear from every counter and from the report; operators reconcile on wrong numbers; degraded matching can attach payments to the wrong/no lease.
**Confidence:** Confirmed.
**Suggested direction:** Count and report Go-error rows as failed with the row number; make PreProcess failure fail the job.

### IMP-14 | Medium | Validation | Request options are not honoured
**Evidence:** `import_orchestrator_jobs.go:339-345` hard-codes `SkipDuplicates:true, ContinueOnError:true, ValidateOnly:false`; `validate_only` only reaches the created event, where `import_event_handler.go:123` returns without processing, so the job stays `pending` forever and the ZIP temp file is never removed. `skip_duplicates=false` and `continue_on_error=false` (parsed at `import_handler_v2.go:191-194`) are dead.
**Impact:** "Validate only" never validates; users expecting duplicates to be created or the run to stop on first error get the opposite.
**Confidence:** Confirmed.
**Suggested direction:** Persist options on the job and pass them through, or remove them from the API/UI.

### IMP-15 | Medium | DoS / uploads | Memory amplification and weak upload limits
**Evidence:** Handler: ZIP read fully (`io.ReadAll`, `import_handler_v2.go:151`, cap 200 MB `:116-134`), again `os.ReadFile` in the orchestrator (`import_orchestrator_jobs.go:239`); CSV upload `io.ReadAll` + encrypt (3 copies, `import.go:1031-1066`) + `UploadFile` copy; decrypt reads the whole blob (`import_file_encryption.go:52`). `ZipExtractor` limits are 500 MB total declared size and ratio 20 (`zip_extractor.go:30-31`) from header fields only; each entry then `io.ReadAll` + `encryptContent` + `UploadFile` copies (≈4× entry size). `ParseCSV` and the legacy owners path build all rows in memory (`import_orchestrator.go`), row cap 2 M. Size gate runs after the whole multipart body is spooled (`fileHeader.Size`, `:134`); no `MaxBytesReader`; `router.Run` sets no server timeouts (`bootstrap/server.go:60`); nginx caps at 50 MB (`configs/deployment/nginx.conf:28`) so the 200 MB ZIP path is unreachable in production, while direct access has no cap. `IMPORT_MAX_CSV_SIZE_BYTES` overrides both limits upward. The synchronous endpoints (`owners`, `owners-properties`, `owners-renters`, `migration`, `owners_properties_handler_v2_owners.go:56-100`) have no size/row cap and run inside the request (per-row commits, partial result on disconnect). The ZIP is written to `os.CreateTemp` in plaintext (`import_handler_v2.go:242`) and is only removed once processing starts: cancelled, validate-only, lost-event or crashed jobs leave it behind.
**Impact:** A single admin can exhaust API memory/disk with a few concurrent maximum-size uploads; plaintext tenant documents persist in `/tmp`.
**Confidence:** Confirmed (code); sizes at runtime Needs verification.
**Suggested direction:** Stream to storage, enforce `MaxBytesReader`, per-entry read limits (`io.LimitReader` with the declared size), one active import per tenant, encrypt or avoid the temp file, cleanup on all exit paths.

### IMP-16 | Medium | Error handling | Raw errors and raw cell values returned and stored
**Evidence:** `presentation.SendErrorResponse` always sets `details = err.Error()` (`shared/presentation/errors.go:53-62`); import handlers pass raw errors (`import_handler_v2.go:160,277`, `handleError` default `:960-974`, `owners_properties_handler_v2_owners.go:55-70` `"file missing: "+err.Error()`, sync endpoints echo `perr`). Processors persist `err.Error()` of service/DB failures into `ProcessingErrors` (e.g. `owner_import_processor.go` `Message: err.Error()`, `lease_import_processing.go:373`) which land in `import_jobs.error_details`/`validation_errors` and are returned by `GET /jobs/:id` and `/report`, together with `ve.Value` (raw cell content, `import_handler_v2.go:446`).
**Impact:** Internal table/constraint names and SQL text reach tenant admins; raw PII cell values are stored in JSONB indefinitely (no purge). The WebSocket error broadcast (`sendErrorNotification`) would add `err.Error()` to every tenant client but is currently dead (IMP-21).
**Confidence:** Confirmed.
**Suggested direction:** Map errors to codes + safe messages; redact/truncate cell values; add retention for job rows.

### IMP-17 | Medium | PII in logs | Raw `fmt.Printf` logging
**Evidence:** 137 `fmt.Printf/Println` in non-test import code (top: `tax_record_import_processing.go` 23, `legacy_combo_lifecycle.go` 18, `renter_payment_import_core.go` 17); e.g. `legacy_combo_entities.go:68,90,138` (owner email/phone), `renter_import_processor.go:515` (renter phone+email on failure), `expense_import_processor.go:450` (owner email), `legacy_combo_processing.go`. Bypasses `domain.Logger`, levels and redaction.
**Impact:** Owner/renter contact data and financial context in stdout/Loki for every import.
**Confidence:** Confirmed.
**Suggested direction:** Replace with the structured logger and redact identifiers.

### IMP-18 | Medium | Money | Currency defaults and float conversion
**Evidence:** `"XOF"` default/hard-code in ~25 import sites (`legacy_combo_entities.go:254,588`, `renter_payment_import_resolve.go:204`, `lease_import_processing.go:650`, `tax_record_import_processing.go:354`, agency account provisioning `EnsureAccountsProvisioned(..., "XOF")` in 4 PreProcess hooks) ignoring the tenant's currency; `domain.NewMoney(float64, cur)` = `int64(amount*multiplier)` truncation (`shared/domain/value_objects.go:467-476`) used by expenses (`expense_import_processor.go:393-410`), invoices (`invoice_import_processor.go:288,452`), opening balances; payments use `Money{Amount: parsed}` as **minor** units while invoice-native paths pass the same number as **major** units to `NewMoney`.
**Impact:** Non-XOF/XAF tenants import into XOF accounts; for exponent-2 currencies `19.99` → 1998 and the legacy-vs-invoice payment paths disagree by ×100. XOF/XAF (exponent 0) are unaffected, which is why it is not High. Same class as FLED-01/02/16.
**Confidence:** Confirmed.
**Suggested direction:** Resolve currency from tenant config, parse to minor units once, reject mixed currency.

### IMP-19 | Medium | Dates | Silent date substitution
**Evidence:** `renter_payment_invoice_import_processor.go:213-218` invalid `paid_date` → zero → service defaults to now; `:319` and `invoice_import_processor.go:258` ignore parse errors → year-0001 issue date; `renter_payment_import_core.go:589-595` same for legacy payments; `parseDate` order tries `DD/MM/YYYY` before `MM/DD/YYYY` (`validation_utils.go:93-101`) so `04/05/2025` is always 4 May and mixed-format files mis-parse row by row; `time.Parse` yields UTC midnight, no agency time zone.
**Impact:** Ledger/period dating errors without any error report.
**Confidence:** Confirmed.
**Suggested direction:** Fail the row on unparsable dates; require one date format per job (or ISO only).

### IMP-20 | Medium | Data integrity | Owner identity merge and silent identity-doc drop
**Evidence:** `owner_import_processor.go:560-625` and `legacy_combo_entities.go:119-140`: owners are "unique on (first_name,last_name)" / company; a name match skips the row and reuses the existing owner; `:701-717` on "encryption key not found" the row is retried **without** passport/national/tax id and only a `WARNING` code is added.
**Impact:** Two distinct owners with the same common name are merged and their properties attach to the wrong owner (and, via ownership, payouts); identity documents vanish if the key is missing. (Storing plaintext instead would be worse; fail-safe but silent.)
**Confidence:** Confirmed.
**Suggested direction:** Dedup on a stable business key (owner_code/email/legacy id), surface "merged" rows in the report, fail rows when identity encryption is unavailable.

### IMP-21 | Medium | Notifications | Import WebSocket events never delivered
**Evidence:** `import.go:992-998` `realtimeHubAdapter.BroadcastToTenant` forwards only when `message.(*realtimeHub.Message)`; the import handler passes `map[string]interface{}` (`import_event_handler.go:224-250,306-329,393-411`).
**Impact:** The UI gets no live progress/failure; combined with IMP-01 the only signal (polling) shows `pending` until the end.
**Confidence:** Confirmed.
**Suggested direction:** Build `*hub.Message` in the handler; add a test.

### IMP-22 | Medium | Events / resumability | Non-durable start and no recovery
**Evidence:** `import.go:736-762` uses core `natsConn.Subscribe` (no JetStream consumer, no queue group) on subjects of stream `import-events`, which is `retention=interest`; the handler spawns a goroutine and returns, so the inbox row marks the message handled before work finishes (`import_event_handler.go:96-176`). `import.import_jobs` has no file id/hash column; the file id lives only in the event (`import_orchestrator_jobs.go:121-130`). No sweeper for `pending`/`processing` jobs. All three event definitions agree on the import subjects (checked `event_streams.json:235-248`, `event_type_registrar.go:670-695`, `nats_event_bus_streams.go:128-133`).
**Impact:** An app restart/outage at event time, or any crash, leaves jobs `pending`; they cannot be retried because the file reference is lost; `FileID`/`TenantID` are trusted from the NATS payload (anyone able to publish on NATS can point a pending job at another file of the same tenant).
**Confidence:** Confirmed.
**Suggested direction:** Persist `file_id` and a claim (`UPDATE … WHERE status='pending'`) on the job; use a JetStream durable consumer or River; add a reaper.

### IMP-23 | Medium | Data integrity | Tenant-wide owner status rewrite after legacy combo
**Evidence:** `legacy_combo_lifecycle.go:259-266`: `UPDATE owner.owners o SET status = CASE …` for **all** owners of the tenant (`WHERE tenant_id = $1 AND status <> 'deleted' AND status <> derived`), called from PostProcess (`:114`); `PostProcess` also marks renters "former" from a per-job map (`:76-100`).
**Impact:** Owners not in the file (draft/onboarding, manually suspended) are flipped to `inactive`/`active` by importing any legacy file.
**Confidence:** Confirmed.
**Suggested direction:** Restrict to owner ids touched by this job.

### IMP-24 | Medium | Concurrency / load | Pending-payment drain loop
**Evidence:** `import.go:930,1156-1198` `go m.runPendingDrainLoop` on every instance (no leader election), 15-min ticker, `FindAll(…,1000,0)` silently ignores tenants beyond 1000; each tick per tenant calls `PostToLedger("")`, which also runs `postImportExpensesToLedger` (lists up to 10 000 expenses, `ledger_posting_service.go:908`) and `runOwnerBalanceReconciliation` (1000 owner accounts × a latest-entry query, `:960-1010`) even when nothing is pending.
**Impact:** Redundant load multiplying with instances/tenants; duplicate posting attempts rely on the unique idempotency index (second attempt reported as `Failed`); tenants >1000 never drained.
**Confidence:** Confirmed.
**Suggested direction:** Leader election/River schedule, paginate tenants, run reconciliation only when something was posted.

### IMP-25 | Low | Encryption | At-rest scheme weaknesses
**Evidence:** `shared/infrastructure/encryption/document_encryptor.go:84-142` AES-256-CTR, random 16-byte IV per blob (no IV reuse), no MAC; metadata header (iv/key_version/sizes) is plain JSON in the blob and unauthenticated (`import_file_encryption.go:25-47`); decrypt returns plaintext untouched when the magic is absent (`:56-58`); key from `ENCRYPTION_MASTER_KEY` or Vault, one key for all tenants; `shouldUseVault()` silently selects the local key if Vault env is incomplete (`key_provider_factory.go:75-90`).
**Impact:** An actor with bucket write access can flip bits in CSV amounts undetected or swap in a plaintext blob; no per-tenant key isolation. Key never appears in logs (NoOpLogger) and startup fails if no key is configured (good).
**Confidence:** Confirmed.
**Suggested direction:** AES-GCM (or CTR+HMAC) with the header as AAD; per-tenant data keys.

### IMP-26 | Low | Validation | Document manifest rows unvalidated
**Evidence:** `document_import_processor.go:151-180` never calls `ValidateRecord`; `entity_type` is free text stored on the file (`:273`); resolvers exist for owner/renter/property/lease/tax types, everything else falls back to `UUIDResolver`, which returns any UUID without existence/tenant check (`resolvers/uuid_resolver.go`); `security_classification` is validated only in `ValidateRecord` and never applied to the stored file.
**Impact:** Files can be linked to foreign/non-existent entity ids inside the importer's own tenant; "highly_sensitive" classification is silently ignored.
**Confidence:** Confirmed.
**Suggested direction:** Validate entity type allow-list + tenant-scoped existence; apply classification.

### IMP-27 | Low | Parsing | Header mapping and encoding
**Evidence:** `import_orchestrator.go:49-110` skips up to 10 "metadata" rows heuristically; header partial matching iterates a Go map (non-deterministic) with substring aliases ≥4 chars (`:473,532`), e.g. `solde`, `actions`, `bien`, `notes` match inside longer non-snake_case headers (`Transactions` → `action_items`, `Solde propriétaire` → random of `balance`/`owner_name`); only a UTF-8 BOM is stripped (UTF-16/Latin-1 from French Excel are not detected, invalid UTF-8 later fails row by row); `LazyQuotes=true`, `FieldsPerRecord=-1`, no column cap.
**Impact:** Occasional wrong column mapping (data in the wrong field) and confusing failures.
**Confidence:** Confirmed.
**Suggested direction:** Exact-match aliases only, deterministic ordering, explicit encoding option, caps on columns/field length.

### IMP-28 | Low | API | List/paging and numbering quirks
**Evidence:** `import_orchestrator_jobs.go:699` `return jobs, len(jobs), nil` (total = page size) feeding `SendPaginatedResponse`; row index drift (IMP-13); `ImportJobFilters` status/type taken as raw strings (SQL-safe via sqlc, but no enum check); `DownloadTemplate` filename from a validated entity type only.
**Impact:** Wrong pagination totals in the UI.
**Confidence:** Confirmed.
**Suggested direction:** Add a count query.

### IMP-29 | Low | Output safety | CSV formula injection downstream
**Evidence:** The import module produces no CSV/XLSX export (only static templates, `import_handler_v2.go:703-723`), and the report is JSON. Imported cell text is stored raw in names/notes; `reporting/api/csv/writer.go` writes cells with `encoding/csv` and no `=+-@\t` neutralisation (no hit in the other export writers either).
**Impact:** A hostile/legacy value such as `=HYPERLINK(...)` in a renter name reaches Excel through downstream exports. Same exposure exists for manually typed names, import just scales it.
**Confidence:** Likely (export code is outside this slice).
**Suggested direction:** Neutralise at export time in the shared CSV writers.

### IMP-30 | Low | Data hygiene | Retention and attribution
**Evidence:** `import.go:1031-1066` stores the source CSV as a normal tenant file, `Category: other`, `UploadedBy: tenantID` (`:1053,1093`, tenant id used as user id); never deleted after the job; `import.import_jobs`/`import_skipped_rows` have no purge (the existing cleanup function targets `rental.bulk_import_jobs`).
**Impact:** Encrypted-but-retained PII files visible in the Files list (AZA-06 lets personas enumerate files); audit attribution wrong.
**Confidence:** Confirmed.
**Suggested direction:** Pass the real user id; retention policy for source files and job rows.

### IMP-31 | Low | Money | Commission rate round-trip
**Evidence:** `ledger_posting_service.go:384` `float64(amt)/float64(recovered)*100` converts a rule's computed amount back into a float percentage for the rate-based double entry; `fmt.Sprintf("%.1f", commissionRate)` in descriptions; owner disbursement `int64(float64(amount)*commissionRate/100)` (`owner_disbursement_import_processor_process.go:~294`).
**Impact:** Possible ±1 minor-unit differences and sum-of-parts drift on fixed/tiered rules (FLED-16/FBIL-08 class).
**Confidence:** Likely.
**Suggested direction:** Carry the computed amount, not a derived rate.

### IMP-32 | Info | AuthZ | `tenant:bulk_import` scope
Granted only to `agency_owner` and `agency_admin` in `configs/roles/real-estate-{starter,professional,enterprise}.yaml` (+ `tenant:*` on owner, `*:*` on enterprise) and identically in `configs/reference/role_catalog.json`; `permissions.json` carries the slug. `agency_manager`, `property_agent`, `leasing_agent`, `agency_staff`, `finance_manager`, `accountant`, `collections_agent`, `property_manager` do not hold it, so no low-privilege staff escalation. `/api/v1/imports/*` is not in `authz/persona/routes.yaml`, but the group does not mount `DataAccessMiddleware` (`import.go:870-879`); personas are stopped only by the `RequirePermission("tenant","bulk_import")` check (middleware A; enforcement mode depends on Casbin/legacy `CanAccessResource`, see auth reports). Bulk import by design bypasses lease approval (`leases:approve_terms`), lifecycle states and maker-checker for historical payments/payouts.

### IMP-33 | Info | Tenant isolation | RLS-only lookups
`legacy_entity_resolver.go:157-226` queries `rental.renters`, `property.properties`, `owner.owners`, `rental.leases` with no `tenant_id` predicate; `FindPropertyByCode`/tax lookups (`property_repository.go:375`, `consolidated_tax_repository.go:151`) likewise. All those tables are `FORCE ROW LEVEL SECURITY` with `tenant_isolation` policies (baseline), and import runs through `RunInTenantTx(tenantID)` (tenant from the job row/event), so isolation holds in prod; it depends on `executionRole`/FORCE RLS (map L6) and would leak across tenants in a dev setup with an empty role.

## 4. AuthZ matrix — `/api/v1/imports/*`

Group A middleware (`import.go:870-879`): `RequireAuth` → `TenantContextMiddleware` → `RequirePermission("tenant","bulk_import")`. Group B adds `SystemAdminOnlyMiddleware` instead of the permission (`:914-923`). Legend: ✅ blocked, ❌ reachable, ⚠️ partial.

| Route | Route-level gate | Handler/service check | renter | owner | vendor | other tenant |
|---|---|---|---|---|---|---|
| POST `/jobs` (`:882`) | A | tenant/user from ctx; entity type allow-list; size caps (IMP-15) | ✅ | ✅ | ✅ (no token) | ✅ own tenant only |
| GET `/jobs/:id` | A | `FindByID(id, tenantID)` + RLS | ✅ | ✅ | ✅ | ✅ 404 |
| GET `/jobs/:id/report` | A | same + skipped rows via RLS | ✅ | ✅ | ✅ | ✅ |
| GET `/jobs` | A | tenant-scoped list, limit ≤100 | ✅ | ✅ | ✅ | ✅ |
| DELETE `/jobs/:id` | A | tenant-scoped; no ownership/creator check; ineffective (IMP-02) | ✅ | ✅ | ✅ | ✅ |
| PATCH `/jobs/:id` (post/skip ledger) | A | tenant-scoped payments; **not bound to job** (IMP-12) | ✅ | ✅ | ✅ | ✅ |
| GET `/jobs/:id/ledger-status` | A | tenant-scoped; job id not verified | ✅ | ✅ | ✅ | ✅ |
| GET `/templates`, `/templates/:t`, `/templates/:t/download` | A | static, entity type allow-listed | ✅ | ✅ | ✅ | n/a |
| POST `/owners`, `/owners-properties`, `/owners-renters`, `/migration` | A | tenant/user from ctx; no size/row cap, sync (IMP-15) | ✅ | ✅ | ✅ | ✅ |
| POST `/post-pending-payments` (`:922`) | RequireAuth + TenantContext + SystemAdminOnly (role-string match, `data_access.go:296-301`) | `?tenant_id=` UUID only; broken (IMP-09) | ✅ | ✅ | ✅ | ⚠️ SysAdmin can target any tenant by design |

All persona rows rely on one permission check (see IMP-32). Cross-tenant job IDOR: blocked by explicit `tenant_id` in every sqlc query plus FORCE RLS (`import_jobs`, `import_skipped_rows` policies at baseline `:26859-26877`).

## 5. Cross-module leads

- `shared/presentation/errors.go:53-62` `SendErrorResponse` puts `err.Error()` in `details` for every module (systemic raw-error leak).
- `shared/infrastructure/database/pgx_tx_context.go:77` `InTenantTx` savepoint-per-call design + long ambient txs (import, possibly others using `RunInBackgroundRLS`-style runners): subtransaction overflow and lock retention.
- `shared/numbering/pgx_repository.go:61` counter-row locks held for the whole outer tx (anything wrapping numbering in a long tx).
- `shared/domain/value_objects.go:467` `NewMoney(float64)` truncation (FLED-16 class), used by import and others.
- `files`: `UploadFile` validates/scans after import encryption (IMP-08); persona grants on `/files/*` (AZA-06) expose import source files; `DownloadFile` has no decrypt hook.
- `reporting/api/csv/writer.go` and other CSV exports: no formula neutralisation.
- `encryption/key_provider_factory.go:75`: silent fallback to the local key when Vault vars are incomplete; one global document key.
- `cmd/api/bootstrap/server.go:60` `router.Run` with no server timeouts or body limit; nginx 50 MB vs handler 200 MB.
- TEN-03 chain: any authenticated user can create an agency and then holds `tenant:bulk_import` (feeds IMP-04/05/15).
- `rental`/`owner`/`notifications`: lease/renter/owner creation via import fires the same domain events (Temporal activation, schedule generation, notifications to imported contact data); no import-mode suppression found; verify handlers.

## 6. Doc vs code mismatches

1. `import_orchestrator_jobs.go:332-335`: "each row in its own tenant-scoped transaction" vs one ambient tx (`legacy_combo_lifecycle.go:246`).
2. `owner_disbursement_import_processor_process.go:450-453`: "at-most-once semantics on import reruns" vs key containing the job id.
3. `import.go:942-951` startup log lists `POST /jobs/:id/post-ledger` and `PATCH /jobs/:id/skip-ledger` (removed) and "HTTP Routes: 14" (15 registered).
4. `domain.ProcessorTemplate.SupportedFormats` doc says csv/xlsx; no XLSX parsing exists.
5. `import_skipped_row_store.go:12-17` calls the import job repository "still-GORM"; it is sqlc/pgx (`import_job_repository.go:19-33`); `import_job.go:62-76` still carries GORM tags/comments.
6. `admin_handler.go:34` "Idempotent — already-posted rows are skipped" while the handler always 500s.
7. `import.go:871-877` comment "Only agency_owner/agency_admin hold this by default" is accurate.

## 7. Not verified statically

- Lock-wait behaviour of Cancel and of counter rows (IMP-02, IMP-10), subtransaction overflow, real durations of 30-min runs: needs Postgres + a load import.
- Whether a download of an imported ZIP document really returns ciphertext (IMP-08) and whether any proxy/CDN layer decrypts; whether the UI polls or relies on WS (IMP-21).
- Production value of `DB_EXECUTION_ROLE` / FORCE RLS effectiveness (IMP-33), Casbin vs legacy `CanAccessResource` for `tenant:bulk_import`.
- Whether `PgxUoW`/`TenantContextMiddleware` request tx interacts with `InTenantTx` in sync endpoints (assumed each call opens its own tx).
- Behaviour of `database.TenantFromContext` for repos used inside the background goroutine without a tenant in ctx (works only because of the ambient tx; breaks if a call path uses `RunInTenantTx` with an empty tenant, e.g. the drain loop and admin handler).
- Temporal/River/notification side effects triggered by imported leases/renters/owners; tax-record, property and prospect processors were skimmed only.
- Outbox relay semantics for the `import.job.*` events (at-least-once, duplicate event ids) and multi-instance behaviour of the non-queued NATS subscriptions.
