# Document Generation — Frontend Alignment Notes

Notes for aligning the frontend with the **new document generation flow** (see `docs/proposals/agency/templates/document-generation-api-guide.md` and `simplified-pdf-generation-proposals.md`).

---

## New API Workflow (Simplified)

| Step | Endpoint | Purpose |
|------|----------|---------|
| 1. Branding | `PUT /api/v1/documents/brand-settings` | One-time (or update) — logo, stamp, colors, company info |
| 2. Setup template | `POST /api/v1/documents/setup` | **New.** Multipart upload of `.hbs` file; auto-publishes and can set default |
| 3. Generate PDF | `POST /api/v1/documents/generate` | Per document; **response includes `download_url`** |
| 4. Send email | `POST /api/v1/documents/:id/send` | Optional, per document |

**Important:** Setup replaces the old flow of create template → publish version → set default. Generate response now includes `download_url` and `download_url_expires_at` — no separate presigned URL call needed when the URL is still valid.

---

## 1. Brand Settings (Alignment)

**Current:** `documentBrandApi` + `DocumentBrandSettings` in `@/types/documentBrand`.

**Backend now supports (see guide):**

- **Logo:** `logo_url` | `logo_base64`, `logo_width`, `logo_height`
- **Stamp (company seal):** `stamp_url` | `stamp_base64`, `stamp_width`, `stamp_height`
- **Colors:** `primary_color`, `secondary_color`, `text_color`, `background_color`
- **Company:** `company_name`, `company_phone`, `company_email`, `company_website`, `company_address`, `tax_id`
- **Typography:** `primary_font`, `font_size`, `page_size`
- **Footer:** `footer_text`

**Frontend updates:**

- Extend `DocumentBrandSettings` (and any merged/display types) with: `stamp_url`, `stamp_base64`, `stamp_width`, `stamp_height`, `logo_base64`, `company_phone`, `company_email`, `company_website`, `company_address`, `tax_id`, `primary_font`, `font_size`, `page_size` (and any renames to match backend, e.g. `primary_color` vs `primaryColor` if backend uses snake_case).
- Branding UI: allow optional **stamp** upload (for stamped receipt/statement templates); support **logo/stamp via base64** for single-call upload if we don’t use a separate file upload endpoint.
- Keep using `PUT /documents/brand-settings`; ensure request body matches backend (snake_case if that’s what the API expects).

---

## 2. Template Setup (New Flow)

**Old flow:** Create template with JSON body (`html_template` string, escaped) → create version → publish → set default.

**New flow:** One call — `POST /api/v1/documents/setup` with **multipart/form-data**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `template` | file | Yes | `.hbs` file |
| `document_type` | string | Yes | `receipt`, `invoice`, `statement`, `lease`, `contract`, etc. |
| `name` | string | Yes | Human-readable name |
| `description` | string | No | |
| `category` | string | No | e.g. `rental`, `owner` |
| `supported_languages` | string | No | e.g. `"fr"` or `"en,fr"` |
| `set_default` | string | No | `"true"` to set as default for this document type |

**Response (201):** `template_id`, `version_id`, `version_number`.

**Frontend updates:**

- Add `documentApi.setupTemplate(formData: FormData): Promise<{ template_id, version_id, version_number }>` that POSTs to `/documents/setup` with `Content-Type: multipart/form-data` and the file + fields.
- Template management UI: add path for “Setup from file” (upload `.hbs`) that calls `setupTemplate` instead of the old create-with-HTML flow. Keep existing list/detail/edit for templates that already exist.
- Document types in the guide: `receipt`, `invoice`, `statement`, `lease`, `contract`, `letter`, `notice`, `report`, `work_order`, `inspection`. Align dropdowns/options with this list where applicable.

---

## 3. Generate Document (Response Shape)

**Current:** `documentApi.generateDocument()` → returns `GeneratedDocument`; download often requires a separate `getDocumentPresignedURL(documentId)`.

**New:** Generate response includes:

- `document_id`, `document_number`, `pdf_path`, `html_preview`
- **`download_url`** — presigned URL for the PDF
- **`download_url_expires_at`** — expiry (e.g. 1 hour)

**Frontend updates:**

- In `GeneratedDocument` (or the type used for generate response), add `download_url?: string` and `download_url_expires_at?: string`.
- In `generateDocument()`: map `download_url` and `download_url_expires_at` from response into the returned object.
- **Download flow:** After generate, if `download_url` is present and (optionally) not expired, use it directly for “Download PDF” (open in new tab or trigger download). Only call `getDocumentPresignedURL(documentId)` when we need a fresh URL (e.g. document was generated earlier and we’re loading from list/detail).
- Same for `getDocument(documentId)`: if backend returns `download_url` / `download_url_expires_at`, expose them and use in the UI so we don’t need an extra presigned call when the URL is still valid.

---

## 4. Template Types and Naming

From the guide, these templates are referenced:

- **Rent receipt:** `rent_receipt.hbs` (plain), `rent_receipt_stamped.hbs` (with stamp)
- **Rental invoice:** `rental_invoice.hbs`, `rental_invoice_modern.hbs` (Avis d’Echeance)
- **Owner statement:** `owner_statement.hbs`, `owner_statement_modern.hbs` (Releve de Compte)

Document types: `receipt`, `invoice`, `statement`, `lease`, `contract`, `letter`, `notice`, `report`, `work_order`, `inspection`. Use these in setup and generate request/UI where we pass `document_type`.

---

## 5. Data Contracts (Generate Payload)

The guide defines exact `data` shapes for:

- **Receipt:** `receiptNumber`, `receiptDate`, `tenantName`, `propertyLocation`, `billingPeriod`, `billingAmount`, `monthlyRent`, `currency`, `lineItems`, `totalAmount`, `totalAmountWords`, `paymentMethod`, `agentName`, etc.
- **Invoice (Avis d’Echeance):** `invoiceNumber`, `period`, `tenant`, `property`, `items`, `total`, `totalInWords`, `penaltyRate`, etc.
- **Owner statement:** `period`, `owner`, `sites[]`, `recap[]`, `expenses[]`, `remittance`, etc.

Frontend currently assembles `data` in various places (invoice generation, receipt generation, etc.). Align those payloads with the guide’s contracts so generated PDFs match the new templates. Any new “Generate receipt/invoice/statement” UI should use these contracts (and preferably get data from backend/assemblers if/when the API supports entity-driven generation).

---

## 6. Send by Email

`POST /api/v1/documents/:document_id/send` — unchanged. Ensure we use `document_id` (not a different id) and that the UI still has a “Send by email” action after generation where appropriate.

---

## 7. Checklist for Implementation

- [ ] **Types:** `DocumentBrandSettings` + stamp/base64 and company/typography fields; `GeneratedDocument` + `download_url`, `download_url_expires_at`.
- [ ] **documentBrandApi:** Send new fields; support optional logo/stamp base64 if we want single-call upload.
- [ ] **documentApi:** Add `setupTemplate(formData)` (multipart); normalize generate/get response to include `download_url` / `download_url_expires_at`; use `download_url` in download flow when present and not expired.
- [ ] **UI – Branding:** Stamp upload/URL; company and typography fields as in guide.
- [ ] **UI – Templates:** “Setup from .hbs file” using `setupTemplate`; document type dropdown aligned with backend.
- [ ] **UI – Generate/Download:** Use `download_url` from generate (and from get document) when available; fallback to presigned endpoint only when needed.
- [ ] **Data assembly:** Align receipt/invoice/statement payloads with the guide’s data contracts.

---

## References

- **API guide:** `docs/proposals/agency/templates/document-generation-api-guide.md`
- **Proposals (A/B/C):** `docs/proposals/agency/templates/simplified-pdf-generation-proposals.md`
- **Sample templates:** `docs/proposals/agency/templates/*.hbs` (e.g. `rent_receipt.hbs`, `owner_statement_modern.hbs`, `rental_invoice_modern.hbs`)
- **Unified architecture:** `docs/architecture/unified-documents-module-architecture.md` (if present)
- **Backend alignment:** `frontend/maagi-ui-final/BACKEND_ALIGNMENT.md`
