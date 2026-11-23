# 10 — Backend audit: documents, files/storage, OCR (prefix DOC-)

## Status: complete

Static audit at commit `4a1761f32`. Nothing was run. Paths are relative to the repo root; `docs/` = `internal/modules/documents/`, `files/` = `internal/modules/files/`, `ocr/` = `internal/shared/infrastructure/ocr/`.

Findings already covered elsewhere are referenced by ID and not repeated: AZA-01 (template versions across tenants), AZA-06 (renter/owner file grants, uncapped `?expiry`), AZA-07 (no staff gates), AZA-08 (system-tenant template rows), AZA-11 (public/secure routes are stubs), AZB-04 (OCR ungated), AZA lead 4 (`?token=`).

## 1. Scope covered

**Documents** (`docs/**`, `cmd/api/bootstrap/modules/documents.go`): all 33 routes (`documents.go:735-797`); handlers (`document_handler.go`, `template_handler.go`, `brand_settings_handler.go`, `automation_settings_handler.go`, `setup_handler.go`); services (generation lifecycle/render, template, brand); rendering (`handlebars_engine.go`, `security_validator.go`, `rendering_service.go`, `pdf_converter_chromedp.go`; `sanitizer.go` and `pdf_converter.go` are dead); document repository and sequence SQL; payment adapter; event handlers; scheduler/batch generation adapters (read for how `data` reaches the pipeline).

**Files and storage** (`files/**`, `cmd/api/bootstrap/modules/files.go`): `file_routes.go`, `file_handler.go`, `secure_file_serving_handler.go`, `file_service.go`, `file_validation.go`, `image_processing.go`, S3 / MinIO / local backends, migration tool, `storage.files` and `storage.tenant_storage_usage` (baseline DDL + RLS), the reserve/reconcile path (`entitlement_service.go`, `postgres_entitlement_store.go`, `storage_reconcile_worker.go`), `cmd/encrypt-documents`, `cmd/file-migrate`, `CLAUDE-STORAGE.md`, `docker/backend/Dockerfile`.

**OCR** (`ocr/**`, `docker/ocr/**`, `docker-compose.production-infra.yml:519-560`): service, handler, cache, job store, provider, sidecar `main.py`, deployment.

**Skipped / shallow, with reason:**
- `files/application/services/secure_file_service.go`, `encrypted_file_service.go`, `files/infrastructure/cdn`, `bucket_manager.go`, `secure_path_generator.go`, `files/presentation/handlers/file_serving_handler.go` and `routes/file_serving_routes.go`. Grep shows no constructor call outside their own packages, so they are dead code.
- `cmd/encrypt-data`, `cmd/key-rotation` (not in slice); the import module's `DocumentEncryptor` use (`cmd/api/bootstrap/modules/import.go:273`, import slice); property and reporting storage writers; `owner` document upload.
- Shallow: `workflow_document_output_service.go` and the `/workflow-outputs` handlers (tenant config only, AZA-05 covers reach); `template_variable` repository; `document_event_handlers.go` beyond `document.generated`; `rental_event_handlers.go` auto-generation (tenant comes from the event, not traced further); gRPC services that touch files/documents; Chrome and Go image behaviour was reasoned from code, not run.
- Frontend rendering of HTML previews was read only to the extent needed to show the XSS sinks (DOC-02, DOC-03).

## 2. Summary

| ID | Severity | Area | Title | Confidence |
|---|---|---|---|---|
| DOC-01 | High | Files/Documents | Storage paths and bucket names are accepted from clients (brand `logo_url`/`stamp_url`, `custom_branding`, upload `bucket`): presign or download of any bucket and key, no tenant check | Confirmed (primitive); Needs verification (S3 credential reach) |
| DOC-02 | High | Files | SVG upload plus `ServeFileInline` with client-declared `Content-Type` gives stored XSS on the SPA origin, plantable by a renter | Confirmed |
| DOC-03 | High | Documents | Template stored XSS: no validation on save, render-time blacklist is bypassable, output sanitiser is commented out, previews go into unsandboxed `srcdoc` iframes | Confirmed |
| DOC-04 | High | Documents/Payments | `POST /documents/:id/pay` trusts the client amount and currency, never loads the document, and creates an orphan `document` payment (no ledger, no invoice allocation, receipt issued) | Confirmed |
| DOC-05 | High | Documents | `POST /documents/:id/regenerate` replaces an issued document with an empty render and deletes the old file records | Confirmed |
| DOC-06 | High | Files | `DELETE /files/bulk` lets any staff user hard-delete any file of the agency (100 per call); single delete is uploader-only | Confirmed |
| DOC-07 | High | Files | Image decompression bomb: `process_image` and renter maintenance uploads decode untrusted images without a dimension check, so one file can OOM the shared API process | Likely |
| DOC-08 | High | Tooling | `cmd/encrypt-documents` flags real files `is_encrypted=true` without encrypting or uploading anything | Confirmed |
| DOC-09 | Medium | Documents | Headless Chrome PDF: JS enabled, `--no-sandbox` hard-coded, blind SSRF to the internal network, no concurrency cap, same container as the API | Confirmed (config) / Likely (exploit) |
| DOC-10 | Medium | Documents | Template engine has no loop, size, depth or time bounds; the size and nesting checks are non-blocking | Confirmed / Likely |
| DOC-11 | Medium | Documents | Client `data` overrides assembled entity data, so official receipts, invoices and statements can be forged; `related_entity` attaches the PDF to any entity | Confirmed |
| DOC-12 | Medium | Files | `ValidateTenantAccess` is a substring check (S3) or a bare `Contains(tenantID)` with `filepath.Join` traversal (local, MinIO), and the file service never calls it | Confirmed |
| DOC-13 | Medium | Files | Upload validation relies on extension and client `Content-Type`: no sniffing, scanner is a stub that marks files clean, MD5 never verified, `category` flows into the key unsanitised | Confirmed |
| DOC-14 | Medium | Files | Upload resource limits: body spooled to disk before the size check, whole file buffered in RAM, no per-user limit | Confirmed |
| DOC-15 | Medium | Documents | `POST /documents/:id/send`: arbitrary external recipient, email sent before the state check, `Subject` header injection from the document title | Confirmed / Likely |
| DOC-16 | Medium | Tooling | `cmd/file-migrate` never updates `storage.files`; `-delete-after` can strand or delete data; checksum mismatch only warns | Confirmed |
| DOC-17 | Medium | Files/Docs | Encryption, privacy and ACL claims in `CLAUDE-STORAGE.md` are not implemented (no SSE, app-level encryption unwired, public thumbnails, silent local fallback) | Confirmed |
| DOC-18 | Medium | OCR | Sidecar is unauthenticated on the shared network, runs as root from a `latest` image, can be OOMed by a PDF, takes free-text `document_type`; unbounded jobs; PII kept forever | Confirmed / Likely |
| DOC-19 | Medium | Documents/Events | `document.generated` is broadcast to every subscriber in the tenant with `pdf_path` and `related_entity`; any tenant user, renters included, can subscribe | Likely |
| DOC-20 | Medium | Documents | Pipeline integrity: dedupe is check-then-act, sequence consumed before render, first-use race, PDF stored twice, orphan objects | Confirmed / Likely |
| DOC-21 | Medium | Errors | ~120 `SendErrorResponse(..., err)` sites in documents (11 in OCR) return raw `err.Error()` incl. S3, bucket and tenant details | Confirmed |
| DOC-22 | Medium | Secrets | `CLAUDE-STORAGE.md` contains a Garage S3 access-key pair (`GK92…` / `2bba…`) | Confirmed (present); Needs verification (reuse) |
| DOC-23 | Low | Files | Storage quota under-counts and fails open; reconcile can drop in-flight reservations | Confirmed |
| DOC-24 | Low | Files | `storage_path`, bucket, ETag, `uploaded_by`, `access_key`, `encryption_iv` are serialised to every caller, renters and owners included | Confirmed |
| DOC-25 | Low | Documents | Presigned URL lifetime is client-controlled and uncapped on `/documents/:id/presigned` | Confirmed |
| DOC-26 | Low | Documents | Brand images: SVG accepted on the data-URI prefix alone, `public-read` stamp, 2 MB images can exceed Chrome's data-URL limit | Confirmed / Needs verification |
| DOC-27 | Info | Documents/Files | Dead and unmounted code; event payload points at a route that does not exist | Confirmed |
| DOC-28 | Info | Documents/Files/OCR | Controls verified as sound (tenant predicates and RLS, sort whitelist, atomic quota reserve, tenant-scoped OCR cache, no static file serving) | Confirmed |

Counts: **Critical 0 · High 8 · Medium 14 · Low 4 · Info 2** (28).

## 3. Findings

### DOC-01 | High | Files/Documents | Client-supplied storage addressing: any bucket and key can be presigned or inlined
**Evidence:**
- `docs/application/services/brand_management_service.go:263,291` store `logo_url` / `stamp_url` verbatim; the domain setters (`docs/domain/brand_settings.go` `UpdateLogo`/`UpdateStamp`) validate nothing.
- `brand_management_service.go:110,451-466` (`GetBrandSettings` → `resolveImageURLs`):
```go
if settings.LogoURL != "" && !strings.HasPrefix(settings.LogoURL, "http") {
    url, err := s.storageService.GetFileURL(ctx, settings.LogoURL, imageURLExpiry) // 1 h presigned GET
```
- `files/infrastructure/storage/s3_storage.go:343-356` `parseStoragePath` returns `bucket, key` from any `s3://bucket/key` string. `GetFileURL` and `DownloadFile` do no tenant check.
- Render path: `docs/application/services/document_generation_render.go:201-240` `resolveImageToDataURI` does `storageService.DownloadFile(ctx, storagePath)` on the same value and inlines the bytes as `data:` into `html_preview`. `GenerateDocumentRequest.CustomBranding` is bound from the JSON body (`docs/interfaces/http/document_handler.go:95,172`).
- `files/presentation/handlers/file_handler.go:77,91` also take the upload `bucket` from the form (`bucketName := c.PostForm("bucket")` → `UploadFileRequest.BucketName`).

**Impact:** any staff user (no permission gate, AZA-07) can read or overwrite-by-prefix any object their S3 credentials can reach, by naming it. Tenant keys are `tenants/<uuid>/<category>/<y>/<m>/<d>/<8hex>_<name>` (`s3_storage.go:310-337`), so another tenant's object needs a leaked key. The exposure that needs no leak is another **bucket**: the DB backup bucket defaults to `maagi-db-backups` and its keys are `backups/<db>_<YYYYMMDDTHHMMSS>.sql.gz` from a 02:00 cron (`docker/backup/backup.sh:9-12`, `docker-compose.production-db.yml:100-105`). If the app's S3 key can read that bucket (Hetzner Object Storage keys are project-wide), the all-tenant dump is retrievable by trying about 60 timestamps per night. `bucket` on upload also lets staff write into any reachable bucket.
**Confidence:** Confirmed (presign/download/upload primitive, route to handler to storage). Needs verification: which buckets the production app credential can read; resolve with the Hetzner/Garage key policy.
**Suggested direction:** Never accept a bucket or path from a client. Store only server-generated keys for the caller's tenant, require the `tenants/<caller>/` prefix before every presign and download (prefix match, not `Contains`), and give the backup bucket credentials the app cannot use.

### DOC-02 | High | Files | SVG (or any client-declared type) stored and re-served inline from the API origin: stored XSS on the SPA origin, plantable by a renter
**Evidence:**
- Allow-list: `files/infrastructure/storage/file_validation.go:158-176` (`.svg` allowed for image, listing and default categories); `files/domain/file.go:383-392` (`image/svg+xml`). `ContentType` is the multipart part header (`file_handler.go:83`); `DetectContentType` (`file_validation.go:224`) is never called.
- A renter reaches the upload through `POST /api/v1/renters/me/maintenance` (multipart `attachments`, `files`, `before_images`): `maintenance/presentation/handlers/renter_maintenance_handler.go:234` → `maintenance_request_handler.go:365-410` (`Category: maintenance_photo`, which falls into the default branch that allows `.svg`/`.zip`).
- Serving, `file_handler.go:399-466` (route `file_routes.go:51-56`, accepts `?token=`):
```go
c.Header("Content-Type", file.ContentType)
c.Header("Content-Disposition", fmt.Sprintf("inline; filename=\"%s\"", displayName))
c.Header("Content-Security-Policy", "frame-ancestors 'self'")   // only CSP
```
- Same origin: `configs/deployment/traefik/dynamic/routing.yml:10,31` (`/api` and `/` on one host, no CSP in `middlewares.yml:21-31`); `configs/deployment/nginx.conf:117,203`. The SPA keeps both tokens in localStorage.

**Impact:** a renter uploads `x.svg` containing a script and obtains its id from `GET /files/entity/maintenance_request/<id>` (persona grant, AZA-06). The renter then sends a staff member or agency admin `https://<agency-host>/api/v1/files/<id>/inline?token=<renter's own JWT>`. The link authenticates as the renter, so the server serves the SVG, which runs in the SPA origin of whoever opened it and reads their `maagi_access_token` and refresh token. Result: renter to agency-admin takeover. `FilePreviewModal.vue:41-53,160-166` shows images through `<img>`, which is safe; the risk is direct navigation to the URL.
**Confidence:** Confirmed (upload, headers, routing, token fallback `auth_middleware.go:405-421`).
**Suggested direction:** Sniff magic bytes on upload and drop SVG from the general allow-list (or sanitise it). Serve user content with `Content-Disposition: attachment` plus `Content-Security-Policy: sandbox; default-src 'none'`, or from a cookieless origin, and remove `?token=` authentication.

### DOC-03 | High | Documents | Template stored XSS: nothing is validated on save, the render-time blacklist is bypassable, the sanitiser is disabled, previews run in unsandboxed iframes
**Evidence:**
- `RenderingService.ValidateTemplateSecurity` / `ValidateTemplateSyntax` have no caller (`git grep`): `CreateTemplate`, `CreateNewVersion`, `PublishVersion`, `POST /documents/setup` (`docs/application/commands/setup_template_command.go:55-120`) store any text.
- Render-time check, `docs/infrastructure/rendering/security_validator.go:28-48,98-128`: substring blacklist of `<script`, `<iframe`, `javascript:`, and exactly `onerror=`, `onload=`, `onclick=`, `onmouseover=`, `onfocus=`. `<img src=x onerror =…>` (space before `=`), `<svg onanimationstart=…>`, `ontoggle`, `onpointer*`, and entity-encoded `&#106;avascript:` all pass. `file://` is case-sensitive and `\.\./` is matched as a literal backslash string, so it never fires. Only `critical` blocks (`rendering_service.go:70-77`).
- `rendering_service.go:84-98`: the sanitise-the-output step is commented out; `NewTemplateSanitizer`/`NewStrictSanitizer` are built and never called.
- Letter, notice and report templates use `{{{data.body}}}`, `{{{data.executiveSummary}}}`, `{{{this.content}}}` (`configs/reference/document_templates.json`), so request `data` is injected unescaped and is never checked.
- Sinks: `frontend/maagi-ui-final/src/components/templates/BasicTemplateEditor.vue:946` (`<iframe :srcdoc="currentTemplate">`, no `sandbox`), `DragDropTemplateBuilder.vue:898`, `CanvasTemplateEditor.vue:1692`, `GenerateRenterInvoiceModal.vue:1239`, `GenerateInvoicePage.vue:963`, `GenerateStatementPage.vue:1759`, `TemplatePreview.vue:204` (`v-html`). A `srcdoc` iframe without `sandbox` inherits the parent origin. No DOMPurify in either frontend.

**Impact:** any staff user can save a template (or `POST /documents/generate` with HTML in `data.body`) that runs script when an admin opens the editor, the gallery or a preview. The script reads the admin's localStorage tokens: staff to agency-admin takeover, with no server-side check in the path for the editors. With AZA-08 (writable system-tenant rows) the same payload would reach every agency.
**Confidence:** Confirmed (server code and the frontend sinks were both read; exploitation is a browser behaviour).
**Suggested direction:** Validate on save, not on render. Sanitise template HTML with an allow-list (bluemonday is already a dependency) or render previews in `sandbox=""` iframes on a separate origin. Remove `{{{ }}}` for request-supplied fields.

### DOC-04 | High | Documents/Payments | `POST /documents/:id/pay`: client amount, document never loaded, orphan `document` payment (business-logic follow-up to AZA lead 3)
**Evidence:**
- `docs/interfaces/http/document_handler.go:532-544`: `Currency` defaults to `"USD"`, `Amount` only has to be `> 0`, then `InitiatePaymentForDocument(... req.Amount, req.Currency, req.Provider, req.PaymentMethod, req.ReturnURL, req.PayerEmail, req.PayerPhone)`; `log.Println("Payment integrator result:", res)` prints `PaymentData` (Stripe `client_secret`).
- `docs/infrastructure/adapters/payment_adapter.go:42`: the only code that reads the document (`FindByID`, invoice lookup) is inside `if amount == 0`, which the handler makes unreachable. The document id is never validated.
- It builds `InitiatePaymentRequest{PaymentType: "document", Metadata: {document_id}}` with no `InvoiceID`, `ContractID` or `PropertyID`, and calls `PaymentService.InitiatePayment` (`financial/application/services/payment_service.go:237-390`), which creates a `financial.payments` row with random payer/payee UUIDs and, when a gateway is configured, **starts a real collection** (mobile-money push to the client-chosen `payer_phone`, or the mock providers of FPAY-02).
- On `payment.completed`: `PostCompletedPaymentToLedger` returns early (`payment_service.go:835-840`, "no contract ID, skipping auto-ledger"); `ApplyCompletedPaymentToInvoice` returns `nil` when there is no invoice or contract (`:716-719`); `ReceiptIssuer.IssueForPayment` still issues a numbered "basic" receipt (`receipt_issuer.go:160-215`).
- The only consumer is `frontend/maagi-ui-final/src/services/paymentApi.ts:145` called from `RenterPaymentPage.vue:165` with an **invoice** id and a client-computed "rental + service fee" amount. Renter tokens get 403 on `/documents/*` (persona gate), so only staff can use it.

**Impact:** any staff role can (a) push a payment request of any amount and currency to any phone number under the agency's gateway account, (b) cause money to be collected that never reaches the ledger, the invoice or owner balances (reconciliation break, no allocation), and (c) generate numbered receipts for it. A staff-initiated invoice payment through this page leaves the invoice unpaid while the money is taken. Another tenant: blocked, the payment row is written in the caller's tenant.
**Confidence:** Confirmed (route to handler to adapter to payment service to completion handlers).
**Suggested direction:** Retire the endpoint, or load the document and its invoice, derive amount and currency server-side, set `InvoiceID`/`ContractID`, and gate it with a payments permission. Remove the raw `log.Println` of provider data.

### DOC-05 | High | Documents | `POST /documents/:id/regenerate` replaces an issued document with an empty render and deletes the old file records
**Evidence:** `docs/application/services/document_generation_lifecycle.go:346-480`:
```go
// Reconstruct data from existing document (this is simplified - in reality, you'd store the original data)
data := map[string]interface{}{"document_number": ..., "title": ..., "description": ...}
...
s.fileService.DeleteFile(ctx, f.ID)        // old Files rows for entity "document" (storage object removed too)
...
existingDoc.SetContent(htmlContent, storagePath, fileSize)   // html_content and pdf_path overwritten
```
No status check (`commands/document_commands.go:142-163`) and no stored original data; the render also uses the template's *current* version, not `existingDoc.TemplateVersion`. The UI exposes it (`documentApi.ts:837`).
**Impact:** any staff user can turn a receipt, invoice, rent notice or lease agreement (including `sent` and `archived` ones) into a document with blank fields. `html_content` and `pdf_path` point to the empty copy; the original PDF is orphaned or, for documents registered under entity `document`, deleted. Editing a template silently changes already-issued documents on the next regenerate. Legal and accounting record loss.
**Confidence:** Confirmed.
**Suggested direction:** Refuse regenerate for issued documents, persist the generation inputs and the template version with the document, and never delete the previous PDF.

### DOC-06 | High | Files | `DELETE /files/bulk`: any staff user hard-deletes any file of the agency
**Evidence:** `files/presentation/handlers/file_handler.go:467-560`: the loop checks only `file.TenantID != userClaims.TenantID` (`:529`) and calls `fileService.DeleteFile`. The single delete has `file.UploadedBy != userClaims.UserID && !userClaims.HasRole("admin")` (`:240`), and no seeded role is named `admin` (AZA-11). `FileService.DeleteFile` (`file_service.go:392-428`) removes the storage object first, then soft-deletes the row; the thumbnail is never deleted (`// This is simplified`). Route has no permission gate (`file_routes.go:33`). Renters and owners are blocked (`DELETE` is not in `routes.yaml`).
**Impact:** an accountant or agency_staff user can erase up to 100 files per call: lease contracts, KYC scans, receipts, owner statements. Objects are gone from storage immediately (no versioning is configured by the code). Another tenant: blocked.
**Confidence:** Confirmed. Mitigation outside the code, if any, would be bucket versioning (not in repo).
**Suggested direction:** Apply the same ownership/permission rule as single delete, add a `files:delete` permission, and soft-delete with delayed purge.

### DOC-07 | High | Files | Image decompression bomb reachable by a renter and by any staff user
**Evidence:** `files/infrastructure/storage/image_processing.go:32-35` `image.Decode(req.OriginalData)` with no `DecodeConfig` dimension or pixel limit (`GetImageDimensions` exists but is not used). It runs when `process_image=true` (`file_handler.go:76`, any staff) and **always** for renter maintenance attachments (`maintenance_request_handler.go:409`, `ProcessImage: true`, reachable through `POST /renters/me/maintenance`). `imaging` registers PNG, JPEG, GIF, BMP and TIFF decoders, and the format is chosen by content, not by extension. Validation is only extension plus client content type (`file_validation.go:40-111`).
**Impact:** a small crafted PNG, GIF or TIFF with a huge declared size allocates gigabytes inside the shared API process; a cgroup OOM kill takes all tenants down and the request can be repeated. Reachable with the lowest authenticated persona of any agency.
**Confidence:** Likely (Go allocation behaviour under a memory limit; not run).
**Suggested direction:** Read `image.DecodeConfig` first and reject over a pixel budget, cap upload size per category, and decode in a bounded worker.

### DOC-08 | High | Tooling | `cmd/encrypt-documents` marks real files as encrypted without touching storage
**Evidence:** `cmd/encrypt-documents/main.go:395-430`:
```go
// This is a placeholder for actual storage integration ...
simulatedContent := make([]byte, file.FileSize)
encReader, metadata, err := encryptor.EncryptDocument(ctx, bytes.NewReader(simulatedContent), file.FileSize)
_, err = io.Copy(io.Discard, encReader)
_, err = pool.Exec(ctx, `UPDATE storage.files SET is_encrypted = true, encryption_iv = $1, ... WHERE id = $5`, ...)
```
With both `-storage-url` and `-bucket` set (the documented non-dry-run path) every unencrypted row of the sensitive categories gets `is_encrypted=true` plus IV, key version and algorithm, while the object stays plaintext. `-verify` then prints "All sensitive documents are encrypted". The tool uses `DATABASE_URL` directly against FORCE-RLS tables, so it needs a BYPASSRLS/owner login, and it takes `LIMIT batchSize` per category in one pass.
**Impact:** production data is mutated to claim encryption that does not exist: false compliance assurance for passports, IDs and contracts; and if a decrypting reader is ever wired (`EncryptedFileService` exists, unwired), those files become undecryptable (data loss).
**Confidence:** Confirmed.
**Suggested direction:** Remove the update until real download, encrypt, upload and verify steps exist, and gate the tool behind an explicit confirmation flag.

### DOC-09 | Medium | Documents | Headless Chrome PDF rendering: JS on, `--no-sandbox`, blind SSRF, no concurrency cap
**Evidence:** `docs/infrastructure/rendering/pdf_converter_chromedp.go:36-44` starts a new Chrome per call with `chromedp.Flag("no-sandbox", true)` hard-coded (the `CHROMEDP_NO_SANDBOX=true` in `docker/backend/Dockerfile:54` is never read) and the default allocator options, which leave JavaScript on (`PDFGenerationOptions.EnableJavaScript` is never used). The page is `data:text/html;base64,…` (`:56`). Timeout 30 s (`pdf_converter.go:46`). Chromium lives in the API image/user (`Dockerfile:50-73`) and inherits the process environment. The template validator allows `<link>`, `<meta>` and `<base>` explicitly (`security_validator.go:32-36`), `fetch(` and `<form` are only `high` (not blocking, `:122-138`), and the output is never checked (DOC-03). There is no semaphore anywhere in `docs/` (grep).
**Impact:** template HTML or `{{{ }}}` data can make the server fetch any `http(s)` URL (internal services such as Garage `:3902`/`:3903`, the OCR sidecar, cloud metadata) as blind SSRF; `file://` from a `data:` page is blocked by Chrome. With the blacklist bypasses of DOC-03, script runs in an unsandboxed renderer inside the API container. Each `POST /documents/generate` launches a Chrome process; concurrent calls exhaust memory (renters can trigger batch runs through AZA-04).
**Confidence:** Confirmed (configuration); Likely (exploitation).
**Suggested direction:** Disable JS, block non-`data:` requests with `--host-resolver-rules` or request interception, drop `no-sandbox` by running Chrome as a separate unprivileged service, and cap concurrent renders.

### DOC-10 | Medium | Documents | Template engine has no bounds: nested `{{#each}}` over request data
**Evidence:** `rendering_service.go:44-79` calls `raymond.Render` with no timeout, loop or output limit. The size (`security_validator.go:63-69`, 500 KB) and nesting (`:96-104`, depth 10) checks are `high`/`medium`, and only `critical` blocks (`rendering_service.go:70-77`). `POST /templates/:id/preview` and `POST /documents/generate` accept an arbitrary `data` map (`template_handler.go:738`, `document_handler.go:111`); nothing limits the request body.
**Impact:** a template with five nested `{{#each data.items}}` (or `@root`) and a 100-element array does 10^10 iterations in the API process: CPU and memory exhaustion for every tenant, from any staff account. `POST /documents/setup` and `CreateTemplate` store templates of any size.
**Confidence:** Confirmed (no bound in code); Likely (impact, not run).
**Suggested direction:** Enforce size and depth at save as hard errors, bound render time and output size, and limit `data` size.

### DOC-11 | Medium | Documents | Client `data` overrides assembled entity data: official documents can be forged; `related_entity` attaches the PDF anywhere
**Evidence:** `document_generation_lifecycle.go:128-140` ("explicit data overrides assembled"): `for key, value := range assembledData { if _, exists := req.Data[key]; !exists { req.Data[key] = value } }`. `entity_ref` fixes only the keys the caller omits. Receipts skip the dedupe (`:55`), so each call takes the next official number. The PDF is registered in the Files module under the entity type and id parsed from the client's `related_entity` (`:250-281`). The scheduler path takes the same inputs from schedule config (`integration/scheduler_action_handler.go:18-110`), which renters can create (AZA-04).
**Impact:** any staff user (and a renter through AZA-04 schedules) can issue a numbered, branded, stamped receipt or invoice for a real lease with amounts that do not match the ledger, and file it under any lease or owner. Another tenant: blocked (assemblers use `GetByIDWithTenant`).
**Confidence:** Confirmed.
**Suggested direction:** For entity-driven types, ignore request `data` keys that an assembler produces, and bind `related_entity` to an entity the caller can see.

### DOC-12 | Medium | Files | `ValidateTenantAccess` is weak and rarely called
**Evidence:**
- S3: `s3_storage.go:383-398` accepts any path that contains `tenants/<id>/` anywhere, in any bucket.
- Local and MinIO: `local_storage.go:204-227`, `minio_storage.go:259-279` accept any path that merely contains the tenant UUID, then `filepath.Join(basePath, storagePath)` resolves `..`: `x/<my-tenant>/../tenants/<victim>/f.pdf` passes and reads the victim's file. `DownloadFile` itself (`local_storage.go:92-103`) has no containment check.
- Callers: only the three document-PDF call sites (`document_generation_lifecycle.go:519`, `document_generation_render.go:37,91`), all with DB-sourced paths. `FileService` never calls it, although `CLAUDE-STORAGE.md:140-143` says it is run on every operation.

**Impact:** latent today, because the paths come from RLS-protected rows; it fails as soon as a client path reaches it (DOC-01 shows one that bypasses it entirely). The local backend also makes upload `bucket` / `category` a traversal write (see DOC-13).
**Confidence:** Confirmed (code); latent.
**Suggested direction:** Parse the path, compare the cleaned key prefix `tenants/<caller>/` exactly, reject `..`, absolute paths and foreign buckets, and call it from `FileService`.

### DOC-13 | Medium | Files | Upload validation: extension and client MIME only; stub scanner; unsanitised `category` and `bucket`
**Evidence:** `file_validation.go:40-111` (extension allow-list; content type is the client's; mismatch only logs); `ScanForVirus` (`:114-133`) is a placeholder returning clean (`FileValidatorConfig.VirusScanning` is never set in `files.go:159-161`), and `FileService` records the scan (`file_service.go:332-346`, `UpdateScanResult` sets `is_scanned=true`); MD5 is stored (`CalculateChecksum`, `file_validation.go:136-153`) but never compared on download; `generateSecureStoragePath` puts `req.Metadata["category"]` straight into the key (`s3_storage.go:310-337`) and the local and MinIO `generateStoragePath` (`minio_storage.go:313-336`) do the same, with `filepath.Join` collapsing `..` on the local backend (`local_storage.go:47`); `ProcessImage` re-encodes to JPEG under the original `.png` name and content type; `Content-Disposition` quotes the original name unescaped (`file_handler.go:443`).
**Impact:** wrong-type and malicious content is stored under trusted types; `is_scanned=true` is meaningless; on the local backend (the fallback when S3 variables are absent) `bucket=../..` or `category=../..` writes `<uuid>.<allowed-ext>` files outside the base path.
**Confidence:** Confirmed.
**Suggested direction:** Sniff content and compare with the extension, drop the scan flag until a scanner exists, whitelist `category` against `FileCategory` before building keys, and reject any `bucket` not in a server list.

### DOC-14 | Medium | Files | Upload resource limits
**Evidence:** `file_handler.go:44` `ParseMultipartForm(32 << 20)` spools the rest of the body to temp disk with no `http.MaxBytesReader`; the 100 MB limit is checked afterwards (`files.go:159-161`, `file_validation.go:40-62`); `FileService.UploadFile` copies the whole content into a `bytes.Buffer` (`file_service.go:142`), and the image path holds up to three copies. nginx limits `client_max_body_size 50M` (`nginx.conf:28`); the Traefik path has no such limit in the repo. Renter maintenance uploads accept 3 field names with unbounded counts (`maintenance_request_handler.go:376-390`). No per-user upload rate limit.
**Impact:** a staff or renter user can fill `/tmp` or memory with large or numerous uploads.
**Confidence:** Confirmed (code); proxy limits vary by deployment.
**Suggested direction:** Cap the body per route, stream to storage, and limit files per request and per hour.

### DOC-15 | Medium | Documents | `POST /documents/:id/send`: arbitrary recipient, side effect before state check, header injection
**Evidence:** `document_generation_lifecycle.go:491-570`: `recipient` only goes through `ValidateEmail` (`shared/domain/utils.go:78-89`, "contains `@` and `.`"); the 24 h presigned URL is mailed (`:518-536`); `SendEmail` runs at `:538` and `doc.MarkAsSent()` at `:552`, which fails unless `status == generated` (`document.go:143-148`). `Subject: fmt.Sprintf("%s (%s)", doc.Title, …)` where `Title` is free text (`NewDocument`, no CR/LF check). The mail builder writes `Subject: %s\r\n` raw (`notifications/infrastructure/email/email_service.go:78-84`).
**Impact:** any staff user can mail a link to any document to any external address; an already `sent`, `archived` or voided document is mailed again and the call returns 500 (resend loop with fresh links). A title such as `x\r\nContent-Type: text/html\r\n\r\n<phishing>` controls headers and body of a mail sent from the platform's shared SMTP identity (reputation impact on all tenants).
**Confidence:** Confirmed (ordering, raw header); Likely (SMTP library behaviour on CR/LF in the subject).
**Suggested direction:** Check state before sending, restrict recipients to known contacts of the entity, reject or encode control characters in headers, and add a send permission.

### DOC-16 | Medium | Tooling | `cmd/file-migrate` is not safe to run with `-delete-after`
**Evidence:** `files/infrastructure/migration/migrator.go:260-310`: after `UploadFile`, a checksum mismatch only logs ("may be multipart", `:285-293`) and `os.Remove(file.SourcePath)` follows (`:298-304`). The migrator has no database dependency, so `storage.files.storage_path`, `storage_url` and `storage_provider` are never updated; the new object key is `generateSecureStoragePath` of the passed `DestPath` (slashes become `_`), so it matches nothing in the DB. `extractPathMetadata` (`file_info.go:171-212`) takes tenant and category from the path unvalidated (`unknown` when absent) and can index `parts[len(parts)-4]` out of range. Secrets are CLI flags (`cmd/file-migrate/main.go:61-67`). The S3 source branch uses `config.SourcePath` as the region (`migrator.go:344`).
**Impact:** following `CLAUDE-STORAGE.md` (`-delete-after` is available) strands every migrated file, or deletes sources whose copies are corrupt.
**Confidence:** Confirmed.
**Suggested direction:** Verify the destination object (HEAD plus checksum) before deleting, write the new path back to `storage.files` in the same step, and read secrets from the environment only.

### DOC-17 | Medium | Files/Docs | Storage security claims not implemented
**Evidence:** against `CLAUDE-STORAGE.md:140-153`:
- "AES-256 server-side encryption": `UploadInput` sets no `ServerSideEncryption` (`s3_storage.go:112-125`); `EncryptedFileService` has no caller (grep), so `is_encrypted` is false for every file (DOC-08).
- "Private ACLs, public access blocked at bucket level": `is_public` upload field sets `public-read` (`file_service.go:282-285`); brand logo/stamp are `public-read` (`brand_management_service.go:424`); thumbnails are uploaded `public-read` with **no tenant metadata**, so they land under `tenants//general/…` and are never deleted with the file (`file_service.go:255-271`, `DeleteFile`).
- "Fallback to local filesystem": `files.go:83-122` silently falls back to `./uploads` in the container when `S3_ACCESS_KEY_ID`/`S3_SECRET_ACCESS_KEY` are unset, including in production.
- "Checksum verification (MD5)": never verified.

**Impact:** sensitive uploads (IDs, contracts) are plaintext at application level and depend entirely on provider settings; a misconfigured production silently writes to ephemeral disk; thumbnails of deleted KYC images stay reachable.
**Confidence:** Confirmed (code); provider-side SSE is a deployment fact not visible here.
**Suggested direction:** Set SSE on `PutObject`, fail startup when S3 is not configured in production, and tenant-prefix and delete thumbnails.

### DOC-18 | Medium | OCR | Sidecar and pipeline hardening
**Evidence:**
- Sidecar: `docker/ocr/app/main.py` has no authentication (`/extract`, `/metrics`); `Dockerfile` has no `USER`; production image is `ghcr.io/ethoscloud/maagi/ocr:latest` on the shared `maagi-network` with Postgres, Vault, NATS (`docker-compose.production-infra.yml:530-560`). PDFs are rendered at 200 DPI with no page-count or page-size limit (`main.py:_load_images`); the container is capped at 1.5 GB.
- `ocr/providers/selfhosted_http.go:79-96` puts client `document_type` and `language` into the URL unescaped; `ocr/http/handler.go` accepts any `document_type` string and the sidecar uses it as a Prometheus label (unbounded cardinality).
- `service.go:150-153` starts one goroutine per `Submit` with no queue bound, rate limit or budget (`DailyBudgetPerTenant` unused); jobs lost on restart stay `pending`.
- `service.go:259-262`: `__file_url__` metadata is forwarded as the file bytes (`readFileContent`), which the sidecar then cannot decode (no SSRF, but a broken contract).
- `LookupCached` keys by `sha256(file_id)` (`cache.go:62`), not content, contrary to the table comment; rows live 365 days and `ocr_jobs.result_json` keeps `raw_text` indefinitely, with no purge when the file is deleted.
- Sidecar exception text is returned to the client through `SendErrorResponse(…, err)` (11 sites).

**Impact:** anyone who can call the OCR routes (renters and owners, AZB-04) can crash the OCR service with a crafted PDF, flood the job table and goroutines, and read sidecar error text. A parser exploit in PaddleOCR, PyMuPDF or Pillow runs as root on the infra network. Cross-tenant: the cache and jobs are RLS-scoped, the file fetch is tenant-scoped, so no cross-tenant read.
**Confidence:** Confirmed (config, code); Likely (PDF memory DoS).
**Suggested direction:** Authenticate the sidecar, run it as non-root on its own network with a pinned image digest, bound PDF pages and pixels, use a bounded job queue, and validate `document_type` against an enum.

### DOC-19 | Medium | Documents/Events | `document.generated` leaks to every tenant subscriber
**Evidence:** `docs/infrastructure/events/document_event_handlers.go:93-128` broadcasts `pdf_path` (full storage key), `document_number`, `document_type`, `related_entity` (`lease:<id>`, `owner:<id>`, `prospect:<id>`) and `download_url` with `BroadcastToTenant`. `realtime/hub/client.go:291-336` lets any authenticated client subscribe to any topic that is not `admin.*`, `health*`, `tenant.*` or `system.*`; `hub/client.go` has no persona filter (the SSE handler has one, the WebSocket hub does not).
**Impact:** a renter or owner holding a WebSocket (the route is token-validated in the handler, outside the persona gate) sees entity ids and storage keys of every document generated in the agency. Those ids are exactly what AZA-06 needs (`GET /files/entity/lease/<id>`).
**Confidence:** Likely (needs the WS route's persona handling confirmed; realtime slice).
**Suggested direction:** Send these events per user or role, drop `pdf_path` from the payload, and apply persona filtering to WebSocket topics.

### DOC-20 | Medium | Documents | Pipeline integrity: duplicates, gaps, double storage, orphans
**Evidence:**
- Dedupe is check-then-act: `FindLatestByRelatedEntity` then generate (`document_generation_lifecycle.go:55-77`), while the sync generator and the async NATS handler race on the same entity (the bug the guard was added for); there is no unique constraint on `(tenant_id, related_entity, document_type)` (baseline `documents.documents` has only `UNIQUE(tenant_id, document_number)`).
- `GetNextSequence` runs before render and PDF (`:150-153`) in its own tx; failures leave gaps, and on first use `SELECT … FOR UPDATE` locks nothing, so a concurrent first call loses on the unique index `idx_doc_seq_tenant_type_year_entity_period` and returns 500 (`document_repository.go:289-345`). The year comes from the server clock (`time.Now().Year()`, `:150`).
- Each document stores its PDF twice: `savePDF` (`document_generation_render.go:323-350`, untracked, not counted in quota) and `fileService.UploadFile` (`document_generation_lifecycle.go:300-325`, tracked). A failed transaction after the first upload leaves an orphan; `RegenerateDocument` only cleans Files rows of entity `document`.
- No cleanup job for orphan objects, expired files (`GetExpiredFiles` has no caller), or thumbnails.

**Impact:** duplicate documents with different official numbers, gaps in legally sequential numbering, wasted and uncounted storage.
**Confidence:** Confirmed (structure); Likely (race frequency).
**Suggested direction:** Add a partial unique index plus `ON CONFLICT`, allocate the number in the same transaction as the insert, store the PDF once, and add an orphan sweeper.

### DOC-21 | Medium | Errors | Raw `err.Error()` in responses
**Evidence:** `shared/presentation/errors.go:53-65` puts `err.Error()` into `details`. Count: ~122 `SendErrorResponse(c, …, err)` sites in `docs/interfaces/http`, 11 in `ocr`; `files/presentation` is clean (passes `nil`). Examples that carry internals: `ValidateTenantAccess` errors name another tenant (`"cross-tenant access denied: metadata tenant %s does not match %s"`, `s3_storage.go:393`), S3 errors with bucket and key, `"failed to download PDF from S3: …"`, DB errors from `ListDocuments` (`date_from` is passed to SQL as text, `document_repository.go:240-250`), and sidecar bodies (`selfhosted: sidecar returned %d: %s`). Documents handlers also map every service error to 500 (`GenerateDocument`, `SendDocument`, …) and `GetDocument` maps every error to 404.
**Impact:** information disclosure to any caller, and wrong status codes for client mistakes.
**Confidence:** Confirmed.
**Suggested direction:** Map domain errors to codes, return generic messages, log details server-side.

### DOC-22 | Medium | Secrets | Garage S3 key pair printed in `CLAUDE-STORAGE.md`
**Evidence:** `CLAUDE-STORAGE.md:56-63` and `:84-88` show `S3_ACCESS_KEY_ID=GK92…` and `S3_SECRET_ACCESS_KEY=2bba…` (values not reproduced here), described as the development Garage key.
**Impact:** a credential in a committed file. If the same key was provisioned on staging or production Garage (the production `env.template` leaves it as a placeholder), it grants read, write and delete on all tenant objects.
**Confidence:** Confirmed (present); Needs verification (whether the key exists outside local dev; compare with `garage key list` on staging).
**Suggested direction:** Rotate it, replace it with a placeholder, and scan history for the same pair.

### DOC-23 | Low | Files | Quota accounting
**Evidence:** only `FileService.UploadFile` reserves bytes (`file_service.go:156-175`); not counted: document PDFs saved by `savePDF`, brand images, thumbnails, report results (`reporting/application/services/result_writer.go:543`). `file_size` records the original size while `ProcessImage` stores a re-encoded copy. Quota is fail-open when the entitlement service is missing (`files.go:190-195`). `ReconcileStorageUsage` (`entitlement.sql.go:76-84`) overwrites the counter with the sum of rows and can drop an in-flight reservation. The reserve itself is atomic (single `UPDATE … WHERE used + n <= limit`, `entitlement.sql.go:102-114`).
**Impact:** plan caps are exceeded in practice, by roughly 2x for generated documents.
**Confidence:** Confirmed.
**Suggested direction:** Count every stored object, or measure from the bucket.

### DOC-24 | Low | Files | Internal storage fields exposed to personas
**Evidence:** `files/domain/file.go:20-75` serialises `storage_path`, `storage_url`, `bucket_name`, `object_key`, `etag`, `access_key`, `uploaded_by` and `encryption_iv`; `GetFilesByEntity` and `GetFile` return the struct. Renters and owners reach both (AZA-06).
**Impact:** full S3 keys and staff user ids to external personas; combined with DOC-01 it removes the guessing step for same-tenant keys.
**Confidence:** Confirmed.
**Suggested direction:** Return a DTO without storage internals.

### DOC-25 | Low | Documents | Presigned expiry uncapped
**Evidence:** `document_handler.go:360` `expires := parseIntQueryParam(c.Query("expires"), 3600)`; `GetDocumentPDFURL` uses it as given. The provider's own 7-day SigV4 limit is the only cap. (Files `?expiry` is AZA-06.)
**Impact:** a staff user can mint 7-day bearer links to any document PDF.
**Confidence:** Confirmed.
**Suggested direction:** Cap at a short maximum.

### DOC-26 | Low | Documents | Brand image handling
**Evidence:** `brand_management_service.go:398-406`: `data:image/svg+xml` in the request prefix overrides sniffing, so any bytes are stored as `image/svg+xml` with `public-read` (the company stamp is therefore publicly readable where ACLs are honoured). On render, `resolveImageToDataURI` re-sniffs (`http.DetectContentType`), so SVG logos become `data:text/xml` and do not render. A 2 MB logo plus a 2 MB stamp inline as base64 into a `data:` URL that Chrome may refuse above its URL length limit (`pdf_converter_chromedp.go:56`).
**Impact:** broken SVG logos; possible silent PDF failure for tenants with large images; public stamp image (forgery aid).
**Confidence:** Confirmed (sniff override); Needs verification (Chrome data-URL limit with real sizes).
**Suggested direction:** Validate SVG content, keep brand objects private, and load images through the renderer, not inline.

### DOC-27 | Info | Documents/Files | Dead and unmounted code
**Evidence:** `DownloadDocument` and `VoidDocument` handlers exist (`document_handler.go:567-612,650-690`) but are not mounted (`documents.go:738-766`), yet the `document.generated` payload advertises `/api/v1/documents/<id>/download` (`document_generation_lifecycle.go:214`). `secure/files/:fileId` serves an empty body (AZA-11). `TemplateSanitizer`, `StrictSanitizer`, `PDFConverter` (wkhtmltopdf, not installed), `EncryptedFileService`, `SecureFileService`, CDN and bucket managers are unreferenced. The `tenant_token` in `GetSignedURL` is a placeholder built from ID prefixes and checked nowhere (`secure_file_serving_handler.go:285-297`).
**Impact:** none directly; consumers of the event get 404, and the dead code advertises controls that do not run.
**Confidence:** Confirmed.
**Suggested direction:** Delete or finish, and correct the payload.

### DOC-28 | Info | Documents/Files/OCR | Controls verified as sound
- Documents, templates, sequences, brand and automation settings run under `InTenantTx` with the JWT tenant plus explicit `tenant_id` predicates (`docs/infrastructure/sqlc/queries/document.sql`); document sort columns are whitelisted (`document_repository.go:164-176`) and the filter uses bind parameters.
- `storage.files`, `storage.tenant_storage_usage`, `ocr.ocr_cache`, `ocr.ocr_jobs`, `documents.documents`, `document_sequences` are FORCE-RLS on `tenant_id` (baseline `:27759`, `:27765`, `:27015`, `:27021`, `:26091`). `ocr_cache` is unique on `(tenant_id, file_hash, document_type)`, so there is **no cross-tenant OCR cache hit**.
- The OCR background job seeds the tenant from the job (`service.go:187-193`) and downloads through the tenant-scoped file service; another tenant's file id returns not found.
- No static file serving and no filesystem path built from user input on the S3 backend; `/public/files/*filepath` returns 500 before any lookup (AZA-11).
- The quota reserve is a single atomic statement; tenant GUCs are tx-local.
- `S3Storage.sanitizeFileName` strips unsafe characters; `FileHeader.Filename` is already base-named by `mime/multipart`.

## 4. AuthZ matrix

Legend: ✅ blocked · ❌ reachable · ⚠️ partial. A = `RequireAuth`, TC = `TenantContextMiddleware`, DA = `DataAccessMiddleware` (persona default-deny, `routes.yaml`). Vendors cannot obtain a token (`persona.CanSignIn`), so they are ✅ everywhere. Rows add to AZA-06 and AZA matrix; they do not repeat it.

| Route group | Route-level gate | Handler/service check | Renter | Owner | Vendor | Other tenant |
|---|---|---|---|---|---|---|
| `GET /documents`, `/:id`, `/by-number/:n`, `/:id/presigned`, `/:id/content` (`documents.go:738-746`) | A+TC+DA, no permission | `FindByID(id, tenant)`; RLS | ✅ (`/documents/*` not granted) | ✅ | ✅ | ✅ RLS + predicate; DOC-25 expiry |
| `POST /documents/generate`, `/:id/regenerate`, `/:id/send`, `/:id/archive` (`documents.go:738,744-749`) | A+TC+DA, none | tenant-scoped; no state or ownership check | ✅ | ✅ | ✅ | ✅ (DOC-01 via `custom_branding` ⚠️) |
| `POST /documents/:id/pay` (`:750`) | A+TC+DA, none | none; document not loaded | ✅ | ✅ | ✅ | ✅ (row in caller tenant) — DOC-04 |
| Templates CRUD, versions, preview, publish (`:753-768`) | A+TC+DA, none | tenant-scoped templates; no content validation | ✅ | ✅ | ✅ | ❌ versions (AZA-01); ⚠️ DOC-03 reaches all via AZA-08 |
| `PUT /settings/brand`, `GET /settings/brand` (`:774-780`) | A+TC+DA, none | none; paths accepted as given | ✅ | ✅ | ✅ | ⚠️ DOC-01 (needs key or bucket reach) |
| `/documents/automation-settings`, `/workflow-outputs/*` (`:785-795`) | A+TC+DA, none | tenant only | ✅ | ✅ | ✅ | ✅ RLS |
| `POST /files` (`file_routes.go:23`) | A+TC+DA | tenant from JWT; client `bucket`, `category`, `is_public` | ✅ (POST not granted) | ✅ | ✅ | ✅ (⚠️ DOC-01 bucket) |
| `GET /files`, `/:id`, `/:id/url`, `/:id/download`, `GET /files/entity/*` | A+TC+DA (GET grant) | tenant equality only | ❌ AZA-06; DOC-24 leaks storage fields | ❌ | ✅ | ✅ RLS |
| `GET /files/:id/inline` (`:51-56`) | A (`?token=`)+TC, no DA | tenant equality; `Content-Type` from DB | ❌ AZA-06 + **DOC-02** | ❌ | ✅ | ✅ RLS |
| `DELETE /files/:id` (`:36`) | A+TC+DA | uploader only (`HasRole("admin")` dead) | ✅ | ✅ | ✅ | ✅ |
| `DELETE /files/bulk` (`:33`) | A+TC+DA | tenant only, **no uploader check** | ✅ (DELETE not granted) | ✅ | ✅ | ✅ — staff ❌ DOC-06 |
| `GET /files/stats/usage` (`:42`) | A+TC+DA (GET grant) | `HasRole("admin")` never true | ✅ (403) | ✅ (403) | ✅ | ✅ |
| `/secure/files/*` (`:61-69`) | A+TC, no DA; persona any method | `canUserAccessFile`: uploader, `user` entity = self; serving is a stub; signed URL is the plain presigned URL | ⚠️ own uploads only | ⚠️ own uploads | ✅ | ✅ |
| `/public/files/*filepath` (`:74-78`) | none | 500 (no tenant); no traversal | ✅ | ✅ | ✅ | ✅ |
| `/ocr/*` (`ocr_routes.go:17-32`) | B+TC, no DA | RLS only; DOC-18 | ❌ AZB-04 | ❌ | ✅ | ✅ RLS (cache and jobs) |
| `document.generated` WebSocket event | per-topic check only for `admin.*` etc. | tenant-wide broadcast | ❌ DOC-19 (Likely) | ❌ | ✅ | ✅ tenant map |

Staff below admin (accountant, collections_agent, agency_staff, leasing_agent, property_agent): ❌ on every documents and files write above (AZA-07), including DOC-04, DOC-05, DOC-06.

## 5. Cross-module leads
1. **Auth.** `RequireAuthWithQueryToken` (`auth_middleware.go:405-421`) accepts a renter JWT in the URL; the DOC-02 link works because the server authenticates the link's token, not the viewer's.
2. **Frontend (Phase 3).** `<iframe :srcdoc>` without `sandbox` in six `maagi-ui-final` components, `v-html` in `TemplatePreview.vue`, no sanitiser dependency (DOC-03). `FilePreviewModal.vue` builds the `?token=` URL from localStorage.
3. **Financial-payments.** `PaymentService.InitiatePayment` accepts any `PaymentType` string and creates unlinked payments; `payment.completed` issues receipts for payments with no invoice or contract (DOC-04); `log.Println("Gateway response:", gatewayResponse)` (`payment_service.go`, FPAY-20).
4. **Realtime.** WebSocket hub has no persona filter; any non-reserved topic is subscribable by any tenant user, and `handlePublish` may let clients publish into tenant topics (DOC-19).
5. **Notifications.** `email_service.go:prepareMessage` writes `Subject`, `To` and custom header values raw (header injection for every caller, not just documents).
6. **Secrets and infra (Phase 2).** DOC-22 key pair; `ghcr.io/ethoscloud/maagi/ocr:latest` mutable tag; sidecar on the shared `maagi-network`; `aws-sdk-go` v1 (`go.mod:35`, end of support) is the only S3 SDK for the app; Hetzner project-wide S3 keys vs the backup bucket (DOC-01).
7. **Import.** `cmd/api/bootstrap/modules/import.go:1047-1099` uploads import files through `FileService.UploadFile` with the same validation gaps (DOC-13/DOC-14).
8. **Maintenance / owner / property.** Their own upload handlers (`maintenance_request_handler.go:399`, `owner_handler_documents.go:97`, `property_file_handler.go:120,265`) inherit DOC-02, DOC-07 and DOC-13.

## 6. Doc vs code mismatches
1. `CLAUDE-STORAGE.md:140-143` "`ValidateTenantAccess()` on every file operation": only the three document-PDF call sites call it, and the S3 version is a substring check (DOC-12).
2. `:144` "AES-256 at rest (SSE-S3/SSE-KMS)": no SSE is requested; app-level encryption is unwired (DOC-17, DOC-08).
3. `:152-153` "Private ACLs by default / public access blocked at bucket level": client `is_public`, brand images and thumbnails are `public-read` (DOC-17).
4. `:20-21,90-93` "Automatic fallback to local filesystem": silent, and in production it means ephemeral container disk (DOC-17).
5. `:167` "Checksum verification (MD5)": computed, stored, never verified; migration checksum mismatch only warns (DOC-13, DOC-16).
6. `:168` "Circuit breaker pattern with fallback": nothing in the files module implements it.
7. `:171-177` migration tool "Checksum verification / resume": no DB update, so a completed migration is not reachable from the app (DOC-16).
8. `routes.yaml:20,22` "read-only listing by entity ref (RLS-scoped)": any method, tenant-only RLS (already AZA mismatch 2).
9. OCR `routes/ocr_routes.go:1-9` "requires `ocr:read`/`ocr:write`": no permission check (AZB-04); `cache.go:19-20,34` "content hash" and "same document never runs through OCR twice": the key is `sha256(file_id)`; `Submit` never consults the cache.
10. `rendering_service.go:84-98` "Sanitize rendered HTML unless explicitly trusted": commented out.
11. `Dockerfile:54` `CHROMEDP_NO_SANDBOX=true`: never read; the flag is hard-coded (`pdf_converter_chromedp.go:39`).
12. `file_handler.go:240,327` "uploader or admin" and "admin only": `HasRole("admin")` never matches a seeded role (AZA-11).

## 7. Not verified statically and why
- Whether the production app S3 credential can read or list the DB backup bucket (DOC-01): needs the Hetzner/Garage key policy.
- Whether the Garage key in `CLAUDE-STORAGE.md` exists on staging or production (DOC-22): needs `garage key list`.
- Whether production buckets have versioning or lifecycle rules that soften DOC-05, DOC-06 and DOC-20: not in the repo.
- Chrome behaviour: data-URL size limit and what `--no-sandbox` plus the container's seccomp profile permit (DOC-09, DOC-26): needs a runtime test.
- Memory behaviour of Go `image.Decode` under the container memory limit (DOC-07): needs a run with a crafted PNG/TIFF.
- SMTP library handling of CR/LF in `Subject` (DOC-15): needs the actual SMTP sender (`net/smtp` rejects CR/LF only in addresses).
- Whether renter tokens can open `/api/v1/realtime/ws` and receive `document.generated` (DOC-19): the WS route's auth is in the realtime slice.
- Which proxy limits (`client_max_body_size`) apply on the Traefik-only production path (DOC-14).
- Whether any DB row has `documents.templates.tenant_id = system tenant` with `is_system_template = false` (AZA-08), which would widen DOC-03.
