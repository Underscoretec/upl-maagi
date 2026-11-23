# Custom Template: Rental Invoice / Avis d'Echeance

## Context

Custom Handlebars invoice template for West African rental invoicing, based on the AGIRE Group invoice format used in Cote d'Ivoire. This template is uploaded as a custom template by agency administrators (e.g., `admin@uatllc.com`) through the Documents Module template management API — it is NOT a system default.

### Source Reference
PDF: `facture 2.pdf` — Standard "Avis d'echeance" from Abidjan rental agency

### Upload Method
Admin uploads via `POST /api/v1/documents/templates` with document type `invoice` and the `.hbs` content as the template body.

## Template Data Contract (`data.*`)

```
data.invoiceNumber        - "AE0205.18/0061" (Avis d'echeance reference)
data.period               - "Octobre 2025"
data.invoiceDate          - "2025-10-01"
data.dueDate              - "2025-10-05"
data.city                 - "Abidjan"
data.currency             - "XOF"

data.tenant.code          - "183-17"
data.tenant.name          - "M. DIABATE Fousseni"
data.tenant.phone         - "07 09 96 36 92"

data.property.ownerCode   - "0042AE-17"
data.property.type        - "Appartement 3 piece(s)"
data.property.location    - "Riviera Palmeraie"
data.property.contractCode - ""
data.property.startDate   - "2017-10-01"
data.property.duration    - "1 an(s)"
data.property.monthlyRent - 200000
data.property.charges     - 0
data.property.paymentMode - "Avant consommation"

data.items[]              - Line items array
  .label                  - "Impayes Jul-2025 - Sept-2025"
  .rent                   - 600000
  .charges                - 0
  .penalties              - 0
  .total                  - 600000

data.totalRent            - 800000
data.totalCharges         - 0
data.totalPenalties       - 0
data.total                - 800000
data.totalInWords         - "HUIT CENT MILLE FRANCS CFA"

data.penaltyRate          - 10 (percentage)
data.penaltyAmount        - 20000
data.signatureTitle       - "Service Comptabilite"
```

## Layout Structure (matching PDF)

1. **Header row**: Company logo (left) | City + Date (right)
2. **Tenant box**: Bordered box, right-aligned — code, name, phone
3. **Invoice meta**: Avis d'echeance reference, period, due date
4. **Property details**: Grey box with label-value pairs (owner, type, location, contract, dates, rent, charges, payment mode)
5. **Line items table**: Columns: Libelle | Loyer | Charges | Penalites | Total
6. **Montant total row**: Bold summary row
7. **Amount in words**: "Arrete la presente facture a la somme de: ..."
8. **Signature area**: Right-aligned "Service Comptabilite"
9. **Penalty notice**: Small-print NB with late fee warning
10. **Company footer**: Legal registration (SARL, capital, RCCM, address, website)

## Handlebars Helpers Used

All already implemented in `internal/modules/documents/infrastructure/rendering/handlebars_engine.go`:

- `{{formatCurrency amount "XOF"}}` — outputs "800,000 FCFA" (0 decimals for XOF)
- `{{formatDate date "DD/MM/YYYY"}}` — outputs "01/10/2025"
- `{{formatNumber value 0}}` — plain number formatting
- `{{#each data.items}}...{{/each}}` — line item iteration
- `{{#if value}}...{{/if}}` — conditional rendering
- `{{branding.*}}` — company branding (logo_url, company_name, primary_color, etc.)
- `{{branding.footer_text}}` — legal company registration footer

## Template File

`docs/proposals/agency/templates/rental_invoice.hbs`

---

## API Integration Guide

All API calls require a valid JWT token in the `Authorization` header. The tenant context is extracted automatically from the token by `AuthMiddleware` and `TenantContextMiddleware`.

```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

### Step 1 — Configure Branding (one-time)

Set the agency's branding so templates render with the correct logo, colors, and legal footer.

```
PUT /api/v1/documents/brand-settings
```

#### Option A — Logo via URL (if already hosted)

```json
{
  "logo_url": "https://storage.example.com/branding/agire-logo.png",
  "logo_width": 160,
  "logo_height": 56,
  "primary_color": "#1e3a5f",
  "secondary_color": "#f5f5f5",
  "text_color": "#333333",
  "background_color": "#ffffff",
  "primary_font": "Arial",
  "font_size": 11,
  "page_size": "A4",
  "footer_text": "AGIRE GROUP SARL au capital de 5.000.000 FCFA — RCCM: CI-ABJ-2015-B-12345 — CC: 1234567 A — Siege: Cocody, Abidjan"
}
```

#### Option B — Logo via base64 (upload in a single call)

Use `logo_base64` to upload the logo image inline. The server decodes the image, validates it, uploads it to storage at `branding/{tenantID}/logo.{ext}`, and sets the resulting URL as `logo_url` automatically.

```json
{
  "logo_base64": "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAA...",
  "logo_width": 160,
  "logo_height": 56,
  "primary_color": "#1e3a5f",
  "secondary_color": "#f5f5f5",
  "text_color": "#333333",
  "background_color": "#ffffff",
  "primary_font": "Arial",
  "font_size": 11,
  "page_size": "A4",
  "footer_text": "AGIRE GROUP SARL au capital de 5.000.000 FCFA — RCCM: CI-ABJ-2015-B-12345 — CC: 1234567 A — Siege: Cocody, Abidjan"
}
```

**`logo_base64` rules:**
- Accepted types: `image/png`, `image/jpeg`, `image/webp`, `image/svg+xml`
- Max size: 2 MB after decode
- Data-URI prefix (`data:image/...;base64,`) is optional — raw base64 also accepted
- If both `logo_base64` and `logo_url` are provided, `logo_base64` takes precedence

**Generating base64 from a local file (macOS/Linux):**

```bash
# Raw base64 string
base64 -i logo.png

# With data-URI prefix (ready to paste into JSON)
echo "data:image/png;base64,$(base64 -i logo.png)"

# For JPEG
echo "data:image/jpeg;base64,$(base64 -i logo.jpg)"

# For WebP
echo "data:image/webp;base64,$(base64 -i logo.webp)"
```

**Full curl example with a local file:**

```bash
curl -X PUT http://localhost:8080/api/v1/documents/brand-settings \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d "$(cat <<EOF
{
  "logo_base64": "data:image/png;base64,$(base64 -i logo.png)",
  "logo_width": 160,
  "logo_height": 56,
  "primary_color": "#1e3a5f",
  "footer_text": "AGIRE GROUP SARL au capital de 5.000.000 FCFA ..."
}
EOF
)"
```

The data-URI prefix is optional — the server detects the actual image type from the decoded bytes.

**Response** (200):
```json
{
  "status": "success",
  "message": "Brand settings updated successfully"
}
```

### Step 2 — Upload the Template

Upload the `.hbs` file content as a new custom template.

```
POST /api/v1/documents/templates
```

```json
{
  "name": "Avis d'Echeance - Location",
  "document_type": "invoice",
  "description": "Modele Avis d'echeance pour factures de loyer, format Cote d'Ivoire (FCFA/XOF)",
  "category": "rental",
  "html_template": "<!DOCTYPE html>\n<html lang=\"fr\">... (full contents of rental_invoice.hbs) ...",
  "supported_languages": ["fr"]
}
```

**Building the payload from a local `.hbs` file:**

The `html_template` field requires all newlines, quotes, and special characters to be JSON-escaped. Use `jq` to handle this automatically:

```bash
# Build the complete JSON payload from the local .hbs file
jq -n --rawfile tpl rental_invoice.hbs '{
  name: "Avis d'\''Echeance - Location",
  document_type: "invoice",
  description: "Modele Avis d'\''echeance pour factures de loyer",
  category: "rental",
  html_template: $tpl,
  supported_languages: ["fr"]
}' > create-template.json

# Upload it
curl -X POST http://localhost:8080/api/v1/documents/templates \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d @create-template.json
```

`jq --rawfile varname file` reads the file into a variable as a raw string and handles all JSON escaping (newlines, quotes, backslashes, etc.).
```

**Response** (201):
```json
{
  "status": "success",
  "message": "Template created successfully",
  "data": {
    "template_id": "a1b2c3d4-...",
    "version_id": "e5f6a7b8-...",
    "version_number": 1
  }
}
```

> Save the `template_id` — you'll use it in Steps 3-5.

The template is created with **version 1 in draft status**. It must be published before it can generate documents.

### Step 3 — Publish the Template Version

A template version must be published before it can be used for document generation.

```
POST /api/v1/documents/templates/:template_id/versions/:version_id/publish
```

**Response** (200):
```json
{
  "status": "success",
  "message": "Template version published successfully"
}
```

### Step 4 (Optional) — Set as Default for Invoices

If this should be the default template when generating invoices for this tenant:

```
POST /api/v1/documents/templates/:template_id/set-default
```

After this, any `POST /api/v1/documents/generate` with `"document_type": "invoice"` that omits `template_id` will use this template.

### Step 5 — Preview the Template

Render the template with sample data to verify the layout before generating real documents.

```
POST /api/v1/documents/templates/:template_id/preview?language=fr
```

```json
{
  "data": {
    "invoiceNumber": "AE0205.18/0061",
    "period": "Octobre 2025",
    "invoiceDate": "2025-10-01",
    "dueDate": "2025-10-05",
    "city": "Abidjan",
    "currency": "XOF",
    "tenant": {
      "code": "183-17",
      "name": "M. DIABATE Fousseni",
      "phone": "07 09 96 36 92"
    },
    "property": {
      "ownerCode": "0042AE-17",
      "type": "Appartement 3 piece(s)",
      "location": "Riviera Palmeraie",
      "startDate": "2017-10-01",
      "duration": "1 an(s)",
      "monthlyRent": 200000,
      "charges": 0,
      "paymentMode": "Avant consommation"
    },
    "items": [
      {
        "label": "Impayes Jul-2025 - Sept-2025",
        "rent": 600000,
        "charges": 0,
        "penalties": 0,
        "total": 600000
      },
      {
        "label": "Loyer Octobre 2025",
        "rent": 200000,
        "charges": 0,
        "penalties": 0,
        "total": 200000
      }
    ],
    "totalRent": 800000,
    "totalCharges": 0,
    "totalPenalties": 0,
    "total": 800000,
    "totalInWords": "HUIT CENT MILLE FRANCS CFA",
    "penaltyRate": 10,
    "penaltyAmount": 20000,
    "signatureTitle": "Service Comptabilite"
  }
}
```

**Response** (200) — returns rendered HTML:
```json
{
  "status": "success",
  "data": {
    "html_preview": "<!DOCTYPE html><html lang=\"fr\">..."
  }
}
```

### Step 6 — Generate a PDF Document

Create a real document with tenant data. The system renders the HTML, converts it to PDF via headless Chrome, stores it in S3, and returns a document record.

```
POST /api/v1/documents/generate
```

```json
{
  "document_type": "invoice",
  "template_id": "a1b2c3d4-...",
  "title": "Avis d'Echeance - Octobre 2025 - DIABATE Fousseni",
  "description": "Loyer et impayes pour la periode Octobre 2025",
  "language": "fr",
  "related_entity": "lease:9f8e7d6c-...",
  "data": {
    "invoiceNumber": "AE0205.18/0061",
    "period": "Octobre 2025",
    "invoiceDate": "2025-10-01",
    "dueDate": "2025-10-05",
    "city": "Abidjan",
    "currency": "XOF",
    "tenant": {
      "code": "183-17",
      "name": "M. DIABATE Fousseni",
      "phone": "07 09 96 36 92"
    },
    "property": {
      "ownerCode": "0042AE-17",
      "type": "Appartement 3 piece(s)",
      "location": "Riviera Palmeraie",
      "startDate": "2017-10-01",
      "duration": "1 an(s)",
      "monthlyRent": 200000,
      "charges": 0,
      "paymentMode": "Avant consommation"
    },
    "items": [
      {
        "label": "Impayes Jul-2025 - Sept-2025",
        "rent": 600000,
        "charges": 0,
        "penalties": 0,
        "total": 600000
      },
      {
        "label": "Loyer Octobre 2025",
        "rent": 200000,
        "charges": 0,
        "penalties": 0,
        "total": 200000
      }
    ],
    "totalRent": 800000,
    "totalCharges": 0,
    "totalPenalties": 0,
    "total": 800000,
    "totalInWords": "HUIT CENT MILLE FRANCS CFA",
    "penaltyRate": 10,
    "penaltyAmount": 20000,
    "signatureTitle": "Service Comptabilite"
  }
}
```

**Response** (201):
```json
{
  "status": "success",
  "message": "Document generated successfully",
  "data": {
    "document_id": "f1e2d3c4-...",
    "document_number": "INV-2025-00042",
    "pdf_path": "documents/INV-2025-00042.pdf",
    "html_preview": "<!DOCTYPE html>..."
  }
}
```

### Step 7 — Download the PDF

Get a presigned URL to download the generated PDF.

```
GET /api/v1/documents/:document_id/presigned
```

Returns a JSON response with a time-limited presigned URL for downloading the PDF from storage.

### Step 8 (Optional) — Send by Email

Send the generated document to the tenant via email.

```
POST /api/v1/documents/:document_id/send
```

This changes the document status from `generated` to `sent`.

---

## Template Versioning

To update the template without breaking existing documents:

| Action | Endpoint | Notes |
|--------|----------|-------|
| Create new draft version | `POST /api/v1/documents/templates/:id/versions` | Copies current published HTML |
| Edit the draft | `PUT /api/v1/documents/templates/:id` | Update `html_template` field |
| Publish | `POST /api/v1/documents/templates/:id/versions/:versionId/publish` | Becomes the active version |
| Rollback | Publish an older version | Previous versions remain available |

Previously generated documents retain the HTML/PDF from the version that was active at generation time — updating the template does not retroactively change existing PDFs.

## Rendering Pipeline

```
┌─────────────┐    ┌──────────────┐    ┌─────────────┐    ┌─────────┐
│  API Request │───>│  Handlebars  │───>│  Chromium    │───>│   S3    │
│  (JSON data) │    │  Engine      │    │  PDF Render  │    │  Upload │
└─────────────┘    └──────────────┘    └─────────────┘    └─────────┘
                          │                    │
                    ┌─────┴─────┐        ┌─────┴─────┐
                    │ Template  │        │ PDF Opts   │
                    │ + Brand   │        │ A4, 300dpi │
                    │ + Data    │        │ margins    │
                    └───────────┘        └───────────┘
```

1. **Request** → `POST /documents/generate` with `data` payload
2. **Template resolution** → Load published version (by `template_id` or default for `document_type`)
3. **Branding injection** → Fetch tenant's `BrandSettings` (or use `custom_branding` from request)
4. **Handlebars render** → Merge `data.*`, `branding.*`, `language` into HTML
5. **PDF conversion** → Headless Chrome renders HTML to PDF (A4, 300 DPI, portrait)
6. **Storage** → Upload PDF to S3/local, register in Files module
7. **Response** → Return `document_id`, `document_number`, `pdf_path`

## Key Files

| Purpose | Path |
|---------|------|
| Template file | `docs/proposals/agency/templates/rental_invoice.hbs` |
| Handlebars engine & helpers | `internal/modules/documents/infrastructure/rendering/handlebars_engine.go` |
| HTTP handlers | `internal/modules/documents/interfaces/http/` |
| Route registration | `internal/modules/documents/interfaces/http/routes.go` |
| Domain models | `internal/modules/documents/domain/` |
| Application services | `internal/modules/documents/application/services/` |
| PDF generator | `internal/modules/invoice/infrastructure/chromedp_pdf_generator.go` |
| Existing invoice template (reference) | `frontend/maagi-ui-final/public/templates/facture-agire-invoice.html` |
