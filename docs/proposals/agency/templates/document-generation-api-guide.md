# Document Generation API Guide

Complete API reference for generating PDFs from the MAAGI Documents Module using the **simplified API** (Proposal C). Covers Handlebars templates: **Rent Receipt**, **Rent Receipt with Stamp**, **Rental Invoice (Avis d'Echeance)**, and **Owner Statement (Releve de Compte)**.

---

## Table of Contents

1. [Authentication](#authentication)
2. [Template Overview](#template-overview)
3. [API Workflow](#api-workflow)
4. [Step 1 — Configure Branding](#step-1--configure-branding)
5. [Step 2 — Setup Template](#step-2--setup-template)
6. [Step 3 — Generate a PDF](#step-3--generate-a-pdf)
7. [Step 4 — Send by Email](#step-4--send-by-email-optional)
8. [Template Data Contracts](#template-data-contracts)
9. [Branding Variables](#branding-variables)
10. [Handlebars Helpers](#handlebars-helpers)
11. [Template Management](#template-management)
12. [Rendering Pipeline](#rendering-pipeline)

---

## Authentication

All API calls require a valid JWT token. The tenant context is extracted automatically from the token by `AuthMiddleware` and `TenantContextMiddleware`.

```
Authorization: Bearer <jwt_token>
```

Base URL: `http://localhost:8080/api/v1/documents`

---

## Template Overview

| Template File | Document Type | Description | Stamp |
|---------------|---------------|-------------|-------|
| `rent_receipt.hbs` | `receipt` | Quittance de Loyer — rent payment receipt without official seal | No |
| `rent_receipt_stamped.hbs` | `receipt` | Quittance de Loyer — rent payment receipt with company seal overlay | Yes |
| `rental_invoice.hbs` | `invoice` | Avis d'Echeance — rental invoice with property details, line items, and penalty notice | No |
| `owner_statement.hbs` | `statement` | Releve de Compte — owner statement with collections, expenses, and remittance details | No |
| `owner_statement_modern.hbs` | `statement` | Releve de Compte (modern) — same data, modern card-based design with stamp support | Optional |

All templates are in French (`fr`), designed for A4 paper, and use the `branding.*` variables for company identity.

### Difference Between Receipt Templates

Both receipt templates share the same layout and data contract. The only difference is the **stamped** variant includes:

```html
<!-- Only in rent_receipt_stamped.hbs -->
{{#if branding.stamp_url}}
<div class="stamp">
  <img src="{{branding.stamp_url}}" alt="{{branding.company_name}} — Cachet">
</div>
{{/if}}
```

This renders the company seal/stamp image overlaid on the signature area. To use the stamped variant, configure `stamp_url` (or upload via `stamp_base64`) in branding settings.

---

## API Workflow

The simplified API reduces first-time setup from 8 steps to **3 steps** (2 one-time + 1 per document):

```
┌──────────────┐     ┌──────────────┐     ┌──────────────┐
│ 1. Configure │────>│ 2. Setup     │────>│ 3. Generate  │
│    Branding  │     │    Template  │     │    PDF       │
└──────────────┘     └──────────────┘     └──────────────┘
     (one-time)           (one-time)        (per document)
                    auto-publishes +       returns download
                    sets as default         URL in response
```

| Step | Endpoint | Calls |
|------|----------|-------|
| 1. Branding | `PUT /api/v1/documents/brand-settings` | One-time |
| 2. Setup template | `POST /api/v1/documents/setup` | One-time per template |
| 3. Generate PDF | `POST /api/v1/documents/generate` | Per document |
| 4. Send email (optional) | `POST /api/v1/documents/:id/send` | Per document |

The `setup` endpoint **auto-publishes** the template and **sets it as default** — no separate publish or set-default calls needed. The `generate` response **includes a download URL** — no separate presigned URL call needed.

---

## Step 1 — Configure Branding

Set the agency's branding so templates render with the correct logo, colors, stamp, and legal footer. This is a one-time setup (update as needed).

```
PUT /api/v1/documents/brand-settings
Content-Type: application/json
```

### Option A — Logo and stamp via URL (if already hosted)

```json
{
  "logo_url": "https://storage.example.com/branding/logo.png",
  "logo_width": 160,
  "logo_height": 56,
  "stamp_url": "https://storage.example.com/branding/stamp.png",
  "stamp_width": 120,
  "stamp_height": 120,
  "primary_color": "#1e3a5f",
  "secondary_color": "#f5f5f5",
  "text_color": "#333333",
  "background_color": "#ffffff",
  "company_name": "AGIRE GROUP",
  "company_phone": "27 22 41 88 88",
  "company_email": "contact@agire-group.com",
  "company_website": "www.agire-group.com",
  "company_address": "Cocody, Riviera Palmeraie, Abidjan, Cote d'Ivoire",
  "tax_id": "CC: 1234567 A",
  "primary_font": "Arial",
  "font_size": 11,
  "page_size": "A4",
  "footer_text": "AGIRE GROUP SARL au capital de 5.000.000 FCFA — RCCM: CI-ABJ-2015-B-12345 — CC: 1234567 A — Siege: Cocody, Abidjan"
}
```

### Option B — Logo and stamp via base64 (upload in a single call)

Use `logo_base64` and `stamp_base64` to upload images inline. The server decodes the images, validates them, uploads to storage at `branding/{tenantID}/logo.{ext}` and `branding/{tenantID}/stamp.{ext}`, and sets the resulting URLs automatically.

```json
{
  "logo_base64": "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAA...",
  "logo_width": 160,
  "logo_height": 56,
  "stamp_base64": "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAA...",
  "stamp_width": 120,
  "stamp_height": 120,
  "primary_color": "#1e3a5f",
  "company_name": "AGIRE GROUP",
  "company_address": "Cocody, Riviera Palmeraie, Abidjan",
  "company_phone": "27 22 41 88 88",
  "tax_id": "CC: 1234567 A",
  "footer_text": "AGIRE GROUP SARL au capital de 5.000.000 FCFA ..."
}
```

**Image upload rules:**
- Accepted types: `image/png`, `image/jpeg`, `image/webp`, `image/svg+xml`
- Max size: 2 MB after decode
- Data-URI prefix (`data:image/...;base64,`) is optional — raw base64 also accepted
- If both `logo_base64` and `logo_url` are provided, `logo_base64` takes precedence (same for stamp)

**Generating base64 from a local file:**

```bash
# Logo
echo "data:image/png;base64,$(base64 -i logo.png)"

# Stamp / seal
echo "data:image/png;base64,$(base64 -i stamp.png)"
```

**Response** (200):
```json
{
  "status": "success",
  "message": "Brand settings updated successfully"
}
```

### Verify branding

```
GET /api/v1/documents/brand-settings
```

Returns the current branding settings including the resolved `logo_url` and `stamp_url`.

---

## Step 2 — Setup Template

Upload a `.hbs` template file via **multipart form upload**. The server automatically creates the template, publishes it, and optionally sets it as the default for its document type — all in one call.

```
POST /api/v1/documents/setup
Content-Type: multipart/form-data
```

### Form Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `template` | file | **Yes** | The `.hbs` template file |
| `document_type` | string | **Yes** | `receipt`, `invoice`, `statement`, `lease`, `contract`, `letter`, `notice`, `report`, `work_order`, `inspection` |
| `name` | string | **Yes** | Human-readable template name |
| `description` | string | No | Template description |
| `category` | string | No | Template category (e.g., `rental`) |
| `supported_languages` | string | No | Comma-separated: `"fr"` or `"en,fr"`. Defaults to `"en,fr"` |
| `set_default` | string | No | `"true"` to set as default for this document type. Recommended. |

### Setup: Rent Receipt (without stamp)

```bash
curl -X POST http://localhost:8080/api/v1/documents/setup \
  -H "Authorization: Bearer $TOKEN" \
  -F "template=@rent_receipt.hbs" \
  -F "document_type=receipt" \
  -F "name=Quittance de Loyer" \
  -F "description=Quittance de loyer standard sans cachet" \
  -F "category=rental" \
  -F "supported_languages=fr" \
  -F "set_default=true"
```

### Setup: Rent Receipt with Stamp

```bash
curl -X POST http://localhost:8080/api/v1/documents/setup \
  -H "Authorization: Bearer $TOKEN" \
  -F "template=@rent_receipt_stamped.hbs" \
  -F "document_type=receipt" \
  -F "name=Quittance de Loyer (Cachet)" \
  -F "description=Quittance de loyer avec cachet officiel" \
  -F "category=rental" \
  -F "supported_languages=fr"
```

> Note: Only one template per document type can be the default. If you want the stamped variant as default instead, add `-F "set_default=true"` here. Otherwise, keep the plain receipt as default and pass `template_id` explicitly when generating a stamped receipt.

### Setup: Rental Invoice (Avis d'Echeance)

```bash
curl -X POST http://localhost:8080/api/v1/documents/setup \
  -H "Authorization: Bearer $TOKEN" \
  -F "template=@rental_invoice.hbs" \
  -F "document_type=invoice" \
  -F "name=Avis d'Echeance - Location" \
  -F "description=Modele Avis d'echeance pour factures de loyer (FCFA/XOF)" \
  -F "category=rental" \
  -F "supported_languages=fr" \
  -F "set_default=true"
```

### Setup: Owner Statement (Releve de Compte)

```bash
curl -X POST http://localhost:8080/api/v1/documents/setup \
  -H "Authorization: Bearer $TOKEN" \
  -F "template=@owner_statement.hbs" \
  -F "document_type=statement" \
  -F "name=Releve de Compte Proprietaire" \
  -F "description=Releve mensuel pour proprietaires avec encaissements, depenses et reversements" \
  -F "category=owner" \
  -F "supported_languages=fr" \
  -F "set_default=true"
```

### Setup: Owner Statement (Modern Variant)

```bash
curl -X POST http://localhost:8080/api/v1/documents/setup \
  -H "Authorization: Bearer $TOKEN" \
  -F "template=@owner_statement_modern.hbs" \
  -F "document_type=statement" \
  -F "name=Releve de Compte Proprietaire (Moderne)" \
  -F "description=Releve mensuel moderne avec design carte, support cachet" \
  -F "category=owner" \
  -F "supported_languages=fr"
```

> Only one template per document type can be the default. If you prefer the modern variant as default, add `-F "set_default=true"` here instead.

**Response** (201):
```json
{
  "status": "success",
  "message": "Template setup complete",
  "data": {
    "template_id": "a1b2c3d4-...",
    "version_id": "e5f6a7b8-...",
    "version_number": 1
  }
}
```

> Save the `template_id` if you need to generate documents with a non-default template (e.g., stamped vs plain receipt).

### What setup does internally

1. Creates the template record
2. **Auto-publishes** the initial version (no separate publish call needed)
3. **Sets as default** for the document type if `set_default=true` (no separate set-default call needed)

To update a template later, simply call `POST /api/v1/documents/setup` again with the same `document_type` and `name` — a new version is created and auto-published.

---

## Step 3 — Generate a PDF

Generate a document. The system renders HTML via Handlebars, converts to PDF via headless Chrome, stores in S3, and returns a document record **with a download URL included in the response**.

```
POST /api/v1/documents/generate
Content-Type: application/json
```

### Request Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `document_type` | string | **Yes** | `receipt`, `invoice`, etc. |
| `template_id` | string | No | Specific template UUID. If omitted, uses the **default template** for the document type (set during setup). |
| `title` | string | **Yes** | Document title |
| `description` | string | No | Document description |
| `language` | string | **Yes** | `"en"` or `"fr"` |
| `data` | object | **Yes** | Template variables (see [Data Contracts](#template-data-contracts)) |
| `related_entity` | string | No | Reference to related entity (e.g., `"lease:9f8e7d6c-..."`) |
| `custom_branding` | object | No | Override tenant branding for this document only |

### Generate: Rent Receipt

Since the plain receipt was set as default for `receipt` during setup, `template_id` can be omitted:

```json
{
  "document_type": "receipt",
  "title": "Quittance de Loyer - Octobre 2025 - DIABATE Fousseni",
  "language": "fr",
  "related_entity": "lease:9f8e7d6c-...",
  "data": {
    "receiptNumber": "QT-2025-00042",
    "receiptDate": "15/10/2025",
    "printedDate": "15 Oct 2025",
    "tenantName": "M. DIABATE Fousseni",
    "propertyLocation": "Riviera Palmeraie, Cocody, Abidjan",
    "propertyDescription": "Appartement 3 pieces, 2eme etage",
    "billingPeriod": "Octobre 2025",
    "billingAmount": "200 000",
    "monthlyRent": "200 000",
    "currency": "FCFA",
    "lineItems": [
      { "period": "Loyer Octobre 2025", "amount": "200 000 FCFA" }
    ],
    "totalAmount": "200 000 FCFA",
    "totalAmountWords": "DEUX CENT MILLE FRANCS CFA",
    "paymentMethod": "Virement bancaire",
    "remainingBalance": "0",
    "agentName": "Mme. KOUASSI Marie"
  }
}
```

### Generate: Rent Receipt with Stamp

Use the stamped template's `template_id` (returned by setup) since it's not the default:

```json
{
  "document_type": "receipt",
  "template_id": "<stamped_receipt_template_id>",
  "title": "Quittance de Loyer (Cachet) - Octobre 2025 - DIABATE Fousseni",
  "language": "fr",
  "related_entity": "lease:9f8e7d6c-...",
  "data": {
    "receiptNumber": "QT-2025-00042",
    "receiptDate": "15/10/2025",
    "printedDate": "15 Oct 2025",
    "tenantName": "M. DIABATE Fousseni",
    "propertyLocation": "Riviera Palmeraie, Cocody, Abidjan",
    "propertyDescription": "Appartement 3 pieces, 2eme etage",
    "billingPeriod": "Octobre 2025",
    "billingAmount": "200 000",
    "monthlyRent": "200 000",
    "currency": "FCFA",
    "lineItems": [
      { "period": "Loyer Octobre 2025", "amount": "200 000 FCFA" }
    ],
    "totalAmount": "200 000 FCFA",
    "totalAmountWords": "DEUX CENT MILLE FRANCS CFA",
    "paymentMethod": "Virement bancaire",
    "remainingBalance": "0",
    "agentName": "Mme. KOUASSI Marie"
  }
}
```

> The stamp image is rendered automatically from `branding.stamp_url`. No additional data field needed — just ensure branding has a stamp configured (Step 1).

### Generate: Rental Invoice (Avis d'Echeance)

Since the invoice template was set as default during setup, `template_id` can be omitted:

```json
{
  "document_type": "invoice",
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
      "contractCode": "",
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

### Generate: Owner Statement (Releve de Compte)

Since the owner statement template was set as default for `statement` during setup, `template_id` can be omitted:

```json
{
  "document_type": "statement",
  "title": "Releve de Compte - Octobre 2025 - TCHIMOU",
  "description": "Releve mensuel proprietaire pour la periode Octobre 2025",
  "language": "fr",
  "related_entity": "owner:a1b2c3d4-...",
  "data": {
    "period": "Octobre 2025",
    "statementDate": "31/10/2025",
    "city": "Abidjan",
    "currency": "XOF",
    "owner": {
      "name": "M. TCHIMOU Konan",
      "code": "PROP-0042",
      "phone": "07 88 55 12 34",
      "email": "tchimou@email.com",
      "propertyCount": 3
    },
    "sites": [
      {
        "name": "Residence Les Palmiers - Cocody",
        "tenants": [
          {
            "number": 1,
            "name": "DIABATE Fousseni",
            "monthlyRent": 150000,
            "arrears": 0,
            "rentDue": 150000,
            "amountRecovered": 150000,
            "monthsRecovered": "1",
            "agencyCommission": 15000,
            "unpaidAmount": 0
          },
          {
            "number": 2,
            "name": "KOUAME Affoue Marie",
            "monthlyRent": 200000,
            "arrears": 200000,
            "rentDue": 400000,
            "amountRecovered": 200000,
            "monthsRecovered": "1",
            "agencyCommission": 20000,
            "unpaidAmount": 200000
          }
        ],
        "totalMonthlyRent": 350000,
        "totalArrears": 200000,
        "totalRentDue": 550000,
        "totalRecovered": 350000,
        "totalCommission": 35000,
        "totalUnpaid": 200000
      },
      {
        "name": "Villa Yopougon - Bloc A",
        "tenants": [
          {
            "number": 1,
            "name": "TRAORE Ibrahim",
            "monthlyRent": 100000,
            "arrears": 0,
            "rentDue": 100000,
            "amountRecovered": 100000,
            "monthsRecovered": "1",
            "agencyCommission": 10000,
            "unpaidAmount": 0
          }
        ],
        "totalMonthlyRent": 100000,
        "totalArrears": 0,
        "totalRentDue": 100000,
        "totalRecovered": 100000,
        "totalCommission": 10000,
        "totalUnpaid": 0
      }
    ],
    "recap": [
      {
        "site": "Residence Les Palmiers - Cocody",
        "monthlyRents": 350000,
        "rentsRecovered": 350000,
        "deposit": 0,
        "totalCollected": 350000,
        "totalUnpaid": 200000
      },
      {
        "site": "Villa Yopougon - Bloc A",
        "monthlyRents": 100000,
        "rentsRecovered": 100000,
        "deposit": 0,
        "totalCollected": 100000,
        "totalUnpaid": 0
      }
    ],
    "recapTotalMonthlyRents": 450000,
    "recapTotalRecovered": 450000,
    "recapTotalDeposit": 0,
    "recapTotalCollected": 450000,
    "recapTotalUnpaid": 200000,
    "expenses": [
      {
        "date": "05/10/2025",
        "description": "Reparation plomberie - Res. Les Palmiers Apt 3",
        "amount": 45000
      },
      {
        "date": "18/10/2025",
        "description": "Taxe fonciere annuelle (quote-part Oct.)",
        "amount": 25000
      }
    ],
    "totalExpenses": 70000,
    "previousBalance": 0,
    "totalRentsCollected": 450000,
    "totalDeposits": 0,
    "totalCommission": 45000,
    "balanceToRemit": 335000,
    "remittance": {
      "method": "Virement bancaire",
      "amount": 335000,
      "bank": "SGBCI",
      "reference": "VIR-2025-10-TCHIMOU",
      "date": "05/11/2025"
    }
  }
}
```

> Document number prefix: `STM-` for statements.
> The general summary formula: `balanceToRemit = previousBalance + totalRentsCollected + totalDeposits - totalExpenses - totalCommission`

### Response (201)

The response includes a **presigned download URL** directly — no separate download call needed:

```json
{
  "status": "success",
  "message": "Document generated successfully",
  "data": {
    "document_id": "f1e2d3c4-...",
    "document_number": "RCP-2025-00042",
    "pdf_path": "documents/RCP-2025-00042.pdf",
    "html_preview": "<!DOCTYPE html>...",
    "download_url": "https://storage.example.com/documents/RCP-2025-00042.pdf?X-Amz-Signature=...",
    "download_url_expires_at": "2025-10-15T15:00:00Z"
  }
}
```

> Document number prefixes: `RCP-` for receipts, `INV-` for invoices, `STM-` for statements.
> The `download_url` expires in 1 hour. If expired, use `GET /api/v1/documents/:document_id` to get a fresh URL.

---

## Step 4 — Send by Email (Optional)

Send the generated document to the tenant via email.

```
POST /api/v1/documents/:document_id/send
```

This changes the document status from `generated` to `sent`.

---

## Template Data Contracts

### Rent Receipt (`rent_receipt.hbs` / `rent_receipt_stamped.hbs`)

Both templates use the same data contract:

```
data.receiptNumber        - "QT-2025-00042" (receipt reference number)
data.receiptDate          - "15/10/2025" (formatted date string)
data.printedDate          - "15 Oct 2025" (used in side watermark)
data.tenantName           - "M. DIABATE Fousseni"
data.propertyLocation     - "Riviera Palmeraie, Cocody, Abidjan"
data.propertyDescription  - "Appartement 3 pieces, 2eme etage"
data.billingPeriod        - "Octobre 2025"
data.billingAmount        - "200 000" (formatted number, no currency symbol)
data.monthlyRent          - "200 000" (formatted number, no currency symbol)
data.currency             - "FCFA"

data.lineItems[]          - Payment line items array
  .period                 - "Loyer Octobre 2025"
  .amount                 - "200 000 FCFA" (formatted with currency)

data.totalAmount          - "200 000 FCFA" (formatted total with currency)
data.totalAmountWords     - "DEUX CENT MILLE FRANCS CFA" (amount spelled out)
data.paymentMethod        - "Virement bancaire" / "Especes" / "Cheque" / "Mobile Money"
data.remainingBalance     - "0" (remaining balance after payment)
data.agentName            - "Mme. KOUASSI Marie" (collection agent name)
```

**Layout:**
1. Header: Logo (left) | "QUITTANCE DE LOYER n. {number}" (center) | Date (right)
2. Info grid: Tenant info (left) | Billing info (right)
3. Payment table: Period | Amount rows with TOTAL footer
4. Summary: Total in words, payment method, remaining balance
5. Signatures: Agent | Service Recouvrement | Locataire (+ stamp overlay for stamped variant)
6. Footer: Company address, phone, tax ID, website

**Note on formatting:** The receipt template uses pre-formatted strings for amounts (e.g., `"200 000 FCFA"`) rather than the `{{formatCurrency}}` helper. This gives the caller full control over number formatting.

### Rental Invoice (`rental_invoice.hbs`)

```
data.invoiceNumber        - "AE0205.18/0061" (Avis d'echeance reference)
data.period               - "Octobre 2025"
data.invoiceDate          - "2025-10-01" (ISO date, formatted by {{formatDate}})
data.dueDate              - "2025-10-05" (ISO date, formatted by {{formatDate}})
data.city                 - "Abidjan" (defaults to "Abidjan" if omitted)
data.currency             - "XOF" (used by {{formatCurrency}} helper)

data.tenant.code          - "183-17"
data.tenant.name          - "M. DIABATE Fousseni"
data.tenant.phone         - "07 09 96 36 92" (optional)

data.property.ownerCode   - "0042AE-17"
data.property.type        - "Appartement 3 piece(s)"
data.property.location    - "Riviera Palmeraie"
data.property.contractCode - "" (optional, hidden if empty)
data.property.startDate   - "2017-10-01" (ISO date, formatted by {{formatDate}})
data.property.duration    - "1 an(s)"
data.property.monthlyRent - 200000 (numeric, formatted by {{formatCurrency}})
data.property.charges     - 0 (numeric, optional, hidden if 0)
data.property.paymentMode - "Avant consommation"

data.items[]              - Line items array
  .label                  - "Impayes Jul-2025 - Sept-2025"
  .rent                   - 600000 (numeric)
  .charges                - 0 (numeric)
  .penalties              - 0 (numeric)
  .total                  - 600000 (numeric)

data.totalRent            - 800000 (numeric)
data.totalCharges         - 0 (numeric)
data.totalPenalties       - 0 (numeric)
data.total                - 800000 (numeric)
data.totalInWords         - "HUIT CENT MILLE FRANCS CFA"

data.penaltyRate          - 10 (percentage, optional — penalty notice hidden if omitted)
data.penaltyAmount        - 20000 (numeric)
data.signatureTitle       - "Service Comptabilite" (defaults if omitted)
```

**Layout:**
1. Header: Logo + company name (left) | City + date (right)
2. Tenant box: Bordered box with code, name, phone
3. Invoice meta: "AVIS D'ECHEANCE" title, reference, period, due date
4. Property details: Grey table with label-value pairs
5. Line items table: Libelle | Loyer | Charges | Penalites | Total
6. Total row: Bold summary
7. Amount in words: "Arrete la presente facture a la somme de: ..."
8. Signature area: Right-aligned title
9. Penalty notice: Dashed border box with late fee warning
10. Company footer: Legal registration details

**Note on formatting:** The invoice template uses `{{formatCurrency amount "XOF"}}` and `{{formatDate date "DD/MM/YYYY"}}` helpers for number/date formatting. Pass raw numeric values and ISO date strings — the helpers handle display formatting.

### Owner Statement (`owner_statement.hbs` / `owner_statement_modern.hbs`)

Both templates use the same data contract:

```
data.period                       - "Octobre 2025" (statement period label)
data.statementDate                - "31/10/2025" (formatted date string)
data.city                         - "Abidjan" (defaults to "Abidjan" if omitted)
data.currency                     - "XOF" (used by {{formatCurrency}} helper)

data.owner.name                   - "M. TCHIMOU Konan"
data.owner.code                   - "PROP-0042" (owner reference code)
data.owner.phone                  - "07 88 55 12 34" (optional)
data.owner.email                  - "tchimou@email.com" (optional)
data.owner.propertyCount          - 3 (number of managed properties)

data.sites[]                      - Array of property sites/locations
  .name                           - "Residence Les Palmiers - Cocody" (site heading)
  .tenants[]                      - Tenant rows for this site
    .number                       - 1 (row number)
    .name                         - "DIABATE Fousseni"
    .monthlyRent                  - 150000 (numeric)
    .arrears                      - 0 (numeric, prior unpaid amount)
    .rentDue                      - 150000 (numeric, monthlyRent + arrears)
    .amountRecovered              - 150000 (numeric, amount collected)
    .monthsRecovered              - "1" (string, number of months covered)
    .agencyCommission             - 15000 (numeric)
    .unpaidAmount                 - 0 (numeric, remaining unpaid)
  .totalMonthlyRent               - 350000 (numeric, site total)
  .totalArrears                   - 200000 (numeric, site total)
  .totalRentDue                   - 550000 (numeric, site total)
  .totalRecovered                 - 350000 (numeric, site total)
  .totalCommission                - 35000 (numeric, site total)
  .totalUnpaid                    - 200000 (numeric, site total)

data.recap[]                      - Summary rows per site
  .site                           - "Residence Les Palmiers - Cocody"
  .monthlyRents                   - 350000 (numeric)
  .rentsRecovered                 - 350000 (numeric)
  .deposit                        - 0 (numeric, security deposits collected)
  .totalCollected                 - 350000 (numeric, rents + deposits)
  .totalUnpaid                    - 200000 (numeric)

data.recapTotalMonthlyRents       - 450000 (numeric, grand total)
data.recapTotalRecovered          - 450000 (numeric, grand total)
data.recapTotalDeposit            - 0 (numeric, grand total)
data.recapTotalCollected          - 450000 (numeric, grand total)
data.recapTotalUnpaid             - 200000 (numeric, grand total)

data.expenses[]                   - Property-related expenses
  .date                           - "05/10/2025" (formatted date string)
  .description                    - "Reparation plomberie - Res. Les Palmiers Apt 3"
  .amount                         - 45000 (numeric)

data.totalExpenses                - 70000 (numeric, sum of expenses)

data.previousBalance              - 0 (numeric, carry-over from prior month)
data.totalRentsCollected          - 450000 (numeric, total rents collected this month)
data.totalDeposits                - 0 (numeric, total deposits collected, optional)
data.totalCommission              - 45000 (numeric, total agency commission)
data.balanceToRemit               - 335000 (numeric, net amount to pay owner)

data.remittance                   - Remittance details (optional, hidden if omitted)
  .method                         - "Virement bancaire" / "Cheque" / "Especes"
  .amount                         - 335000 (numeric)
  .bank                           - "SGBCI" (optional)
  .reference                      - "VIR-2025-10-TCHIMOU" (optional)
  .date                           - "05/11/2025" (optional, deposit date)
```

**Layout:**
1. Header: Logo + company name (left) | City + date (right)
2. Title: "RELEVE DE COMPTE" with period subtitle
3. Owner info: Table with name, code, phone, email, property count
4. Collections (Encaissements): Per-site tables with tenant rows — #, Name, Monthly Rent, Arrears, Rent Due, Amount Recovered, Months Recovered, Commission, Unpaid — with TOTAL row per site
5. Recap: Summary table per site — Monthly Rents, Rents Recovered, Deposits, Total Collected, Total Unpaid
6. Expenses: Date, Description, Amount table with TOTAL row
7. General Summary: Previous balance, total rents, deposits, expenses, commission, balance to remit
8. Remittance box: Payment method, amount, bank, reference, deposit date
9. Signatures: Le Gerant | Le Proprietaire (+ stamp in modern variant)
10. Company footer: Legal registration details

**Note on formatting:** The statement template uses `{{formatCurrency amount "XOF"}}` for all numeric amounts. Pass raw numeric values and the currency code.

**Modern variant differences:** The modern template (`owner_statement_modern.hbs`) uses:
- Top accent bar with primary color
- Card-based owner info section
- Rounded table borders and colored headers
- Amber-themed remittance card (similar to penalty notice style)
- Stamp overlay support via `branding.stamp_url`
- Fixed footer with primary color top border

---

## Branding Variables

These variables are automatically injected from the tenant's brand settings (configured via `PUT /api/v1/documents/brand-settings`). They are available in all templates under the `branding.*` namespace.

| Variable | Used In | Description |
|----------|---------|-------------|
| `branding.logo_url` | All | Company logo image URL |
| `branding.company_name` | All | Company name (header + watermark + footer) |
| `branding.primary_color` | All | Used for company name color, highlighted borders |
| `branding.stamp_url` | Stamped receipt only | Company seal/stamp image URL |
| `branding.stamp_width` | Stamped receipt only | Stamp image width in px (default: 120) |
| `branding.stamp_height` | Stamped receipt only | Stamp image height in px (default: 120) |
| `branding.company_address` | All (footer) | Full company address |
| `branding.company_phone` | All (footer) | Company phone number |
| `branding.company_website` | All (footer) | Company website |
| `branding.tax_id` | All (footer) | Tax registration number |
| `branding.footer_text` | Invoice (footer) | Full legal registration line |

---

## Handlebars Helpers

All helpers are implemented in `internal/modules/documents/infrastructure/rendering/handlebars_engine.go`.

| Helper | Syntax | Example | Output |
|--------|--------|---------|--------|
| `formatCurrency` | `{{formatCurrency amount currency}}` | `{{formatCurrency 800000 "XOF"}}` | `800,000 FCFA` |
| `formatDate` | `{{formatDate date format}}` | `{{formatDate "2025-10-01" "DD/MM/YYYY"}}` | `01/10/2025` |
| `formatNumber` | `{{formatNumber value decimals}}` | `{{formatNumber 10 0}}` | `10` |
| `#each` | `{{#each array}}...{{/each}}` | Iterate over line items | — |
| `#if` | `{{#if value}}...{{/if}}` | Conditional rendering | — |
| `../` | `{{../data.currency}}` | Access parent context inside `#each` | — |

---

## Template Management

### Update a Template

Re-upload via the same `setup` endpoint. A new version is automatically created and published:

```bash
curl -X POST http://localhost:8080/api/v1/documents/setup \
  -H "Authorization: Bearer $TOKEN" \
  -F "template=@rent_receipt_v2.hbs" \
  -F "document_type=receipt" \
  -F "name=Quittance de Loyer" \
  -F "set_default=true"
```

### Rollback to a Previous Version

```
POST /api/v1/documents/templates/:template_id/rollback
```

Previously generated documents retain the PDF from the version active at generation time — updating the template does not retroactively change existing PDFs.

### Preview a Template

Render a template with sample data to verify layout before generating real documents:

```
POST /api/v1/documents/templates/:template_id/preview?language=fr
```

```json
{
  "data": {
    "receiptNumber": "QT-2025-SAMPLE",
    "receiptDate": "01/01/2025",
    "tenantName": "John Doe",
    "..."
  }
}
```

**Response** (200):
```json
{
  "status": "success",
  "data": {
    "html_preview": "<!DOCTYPE html><html lang=\"fr\">..."
  }
}
```

### List Templates

```
GET /api/v1/documents/templates
```

### Get Default Template for a Document Type

```
GET /api/v1/documents/templates/default/:documentType
```

---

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
7. **Response** → Return `document_id`, `document_number`, `download_url`

---

## Key Files

| Purpose | Path |
|---------|------|
| Receipt template | `docs/proposals/agency/templates/rent_receipt.hbs` |
| Receipt template (stamped) | `docs/proposals/agency/templates/rent_receipt_stamped.hbs` |
| Invoice template | `docs/proposals/agency/templates/rental_invoice.hbs` |
| Owner statement template | `docs/proposals/agency/templates/owner_statement.hbs` |
| Owner statement (modern) | `docs/proposals/agency/templates/owner_statement_modern.hbs` |
| Setup handler | `internal/modules/documents/interfaces/http/setup_handler.go` |
| Setup command | `internal/modules/documents/application/commands/setup_template_command.go` |
| Generate handler | `internal/modules/documents/interfaces/http/document_handler.go` |
| Brand settings handler | `internal/modules/documents/interfaces/http/brand_settings_handler.go` |
| Handlebars engine & helpers | `internal/modules/documents/infrastructure/rendering/handlebars_engine.go` |
| Route registration | `cmd/api/bootstrap/modules/documents.go` |
| Domain models | `internal/modules/documents/domain/` |
| PDF generator | `internal/modules/invoice/infrastructure/chromedp_pdf_generator.go` |

---

## Quick Reference: curl Examples

### Login and get token

```bash
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@maagi-demo.com","password":"password123"}' \
  | jq -r '.data.token')
```

### Full setup + generate flow (3 commands)

```bash
# 1. Configure branding (one-time)
curl -X PUT http://localhost:8080/api/v1/documents/brand-settings \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "company_name": "AGIRE GROUP",
    "primary_color": "#1e3a5f",
    "logo_base64": "data:image/png;base64,'"$(base64 -i logo.png)"'",
    "stamp_base64": "data:image/png;base64,'"$(base64 -i stamp.png)"'",
    "footer_text": "AGIRE GROUP SARL au capital de 5.000.000 FCFA"
  }'

# 2. Upload template (one-time)
curl -X POST http://localhost:8080/api/v1/documents/setup \
  -H "Authorization: Bearer $TOKEN" \
  -F "template=@rent_receipt_stamped.hbs" \
  -F "document_type=receipt" \
  -F "name=Quittance de Loyer (Cachet)" \
  -F "supported_languages=fr" \
  -F "set_default=true"

# 3. Generate PDF (repeat per document)
curl -X POST http://localhost:8080/api/v1/documents/generate \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "document_type": "receipt",
    "title": "Quittance Oct 2025 - DIABATE",
    "language": "fr",
    "data": {
      "receiptNumber": "QT-2025-00042",
      "receiptDate": "15/10/2025",
      "printedDate": "15 Oct 2025",
      "tenantName": "M. DIABATE Fousseni",
      "propertyLocation": "Riviera Palmeraie, Abidjan",
      "propertyDescription": "Appartement 3 pieces",
      "billingPeriod": "Octobre 2025",
      "billingAmount": "200 000",
      "monthlyRent": "200 000",
      "currency": "FCFA",
      "lineItems": [{"period": "Loyer Oct 2025", "amount": "200 000 FCFA"}],
      "totalAmount": "200 000 FCFA",
      "totalAmountWords": "DEUX CENT MILLE FRANCS CFA",
      "paymentMethod": "Virement bancaire",
      "remainingBalance": "0",
      "agentName": "Mme. KOUASSI Marie"
    }
  }'
```

### Full owner statement flow (setup + generate)

```bash
# 1. Upload owner statement template (one-time)
curl -X POST http://localhost:8080/api/v1/documents/setup \
  -H "Authorization: Bearer $TOKEN" \
  -F "template=@owner_statement.hbs" \
  -F "document_type=statement" \
  -F "name=Releve de Compte Proprietaire" \
  -F "category=owner" \
  -F "supported_languages=fr" \
  -F "set_default=true"

# 2. Generate owner statement PDF
curl -X POST http://localhost:8080/api/v1/documents/generate \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d @generate-statement.json
```

**Sample `generate-statement.json`:**

```json
{
  "document_type": "statement",
  "title": "Releve de Compte - Octobre 2025 - TCHIMOU Konan",
  "description": "Releve mensuel proprietaire Octobre 2025",
  "language": "fr",
  "related_entity": "owner:a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "data": {
    "period": "Octobre 2025",
    "statementDate": "31/10/2025",
    "city": "Abidjan",
    "currency": "XOF",
    "owner": {
      "name": "M. TCHIMOU Konan Jean-Baptiste",
      "code": "PROP-0042",
      "phone": "07 88 55 12 34",
      "email": "tchimou.konan@email.com",
      "propertyCount": 5
    },
    "sites": [
      {
        "name": "Residence Les Palmiers - Cocody Riviera",
        "tenants": [
          {
            "number": 1,
            "name": "DIABATE Fousseni",
            "monthlyRent": 150000,
            "arrears": 0,
            "rentDue": 150000,
            "amountRecovered": 150000,
            "monthsRecovered": "1",
            "agencyCommission": 15000,
            "unpaidAmount": 0
          },
          {
            "number": 2,
            "name": "KOUAME Affoue Marie",
            "monthlyRent": 200000,
            "arrears": 200000,
            "rentDue": 400000,
            "amountRecovered": 200000,
            "monthsRecovered": "1",
            "agencyCommission": 20000,
            "unpaidAmount": 200000
          },
          {
            "number": 3,
            "name": "OUATTARA Seydou",
            "monthlyRent": 120000,
            "arrears": 0,
            "rentDue": 120000,
            "amountRecovered": 120000,
            "monthsRecovered": "1",
            "agencyCommission": 12000,
            "unpaidAmount": 0
          }
        ],
        "totalMonthlyRent": 470000,
        "totalArrears": 200000,
        "totalRentDue": 670000,
        "totalRecovered": 470000,
        "totalCommission": 47000,
        "totalUnpaid": 200000
      },
      {
        "name": "Villa Yopougon Selmer - Bloc A",
        "tenants": [
          {
            "number": 1,
            "name": "TRAORE Ibrahim",
            "monthlyRent": 100000,
            "arrears": 0,
            "rentDue": 100000,
            "amountRecovered": 100000,
            "monthsRecovered": "1",
            "agencyCommission": 10000,
            "unpaidAmount": 0
          },
          {
            "number": 2,
            "name": "KONE Aminata",
            "monthlyRent": 85000,
            "arrears": 85000,
            "rentDue": 170000,
            "amountRecovered": 0,
            "monthsRecovered": "0",
            "agencyCommission": 0,
            "unpaidAmount": 170000
          }
        ],
        "totalMonthlyRent": 185000,
        "totalArrears": 85000,
        "totalRentDue": 270000,
        "totalRecovered": 100000,
        "totalCommission": 10000,
        "totalUnpaid": 170000
      }
    ],
    "recap": [
      {
        "site": "Residence Les Palmiers - Cocody Riviera",
        "monthlyRents": 470000,
        "rentsRecovered": 470000,
        "deposit": 0,
        "totalCollected": 470000,
        "totalUnpaid": 200000
      },
      {
        "site": "Villa Yopougon Selmer - Bloc A",
        "monthlyRents": 185000,
        "rentsRecovered": 100000,
        "deposit": 100000,
        "totalCollected": 200000,
        "totalUnpaid": 170000
      }
    ],
    "recapTotalMonthlyRents": 655000,
    "recapTotalRecovered": 570000,
    "recapTotalDeposit": 100000,
    "recapTotalCollected": 670000,
    "recapTotalUnpaid": 370000,
    "expenses": [
      {
        "date": "03/10/2025",
        "description": "Reparation fuite d'eau - Res. Les Palmiers Apt 2",
        "amount": 45000
      },
      {
        "date": "12/10/2025",
        "description": "Remplacement serrure - Villa Yopougon Bloc A, Apt 1",
        "amount": 15000
      },
      {
        "date": "20/10/2025",
        "description": "Quote-part taxe fonciere (Octobre)",
        "amount": 35000
      },
      {
        "date": "28/10/2025",
        "description": "Entretien espaces verts - Res. Les Palmiers",
        "amount": 20000
      }
    ],
    "totalExpenses": 115000,
    "previousBalance": 50000,
    "totalRentsCollected": 570000,
    "totalDeposits": 100000,
    "totalCommission": 57000,
    "balanceToRemit": 548000,
    "remittance": {
      "method": "Virement bancaire",
      "amount": 548000,
      "bank": "SGBCI - Agence Cocody",
      "reference": "VIR-2025-10-0042-TCHIMOU",
      "date": "05/11/2025"
    }
  }
}
```

> **General summary formula:** `balanceToRemit = previousBalance + totalRentsCollected + totalDeposits - totalExpenses - totalCommission`
>
> Verify: 50,000 + 570,000 + 100,000 - 115,000 - 57,000 = **548,000**

### Download the PDF (from generate response)

The `download_url` is already in the generate response. To download directly:

```bash
# Extract download URL from generate response and download
curl -s -X POST http://localhost:8080/api/v1/documents/generate \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d @generate-receipt.json \
  | jq -r '.data.download_url' \
  | xargs curl -o receipt.pdf
```

If the download URL has expired, get a fresh one:

```bash
curl -s "http://localhost:8080/api/v1/documents/$DOCUMENT_ID" \
  -H "Authorization: Bearer $TOKEN" \
  | jq -r '.data.download_url' \
  | xargs curl -o receipt.pdf
```
