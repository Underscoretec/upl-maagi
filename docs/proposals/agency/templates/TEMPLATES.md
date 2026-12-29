# Agency Document Templates — Catalog

Handlebars (`.hbs`) templates for agency PDF document generation. Each document type has a **standard** variant (classic/traditional layout) and a **modern** variant (contemporary design with accent bars, rounded cards, and improved typography). Some also have **stamped** variants that include a company seal overlay.

**Naming convention**: `{document_type}[_modern][_stamped].hbs`

---

## Template Inventory

| Document Type | Standard | Modern | Stamped |
|---|---|---|---|
| [Première Facture](#première-facture) (First Invoice) | `premiere_facture.hbs` | `premiere_facture_modern.hbs` | — |
| [Facture Proforma](#facture-proforma) (Proforma Invoice) | `facture_proforma.hbs` | `facture_proforma_modern.hbs` | `facture_proforma_modern_stamped.hbs` |
| [Rental Invoice](#rental-invoice) (Avis d'Échéance) | `rental_invoice.hbs` | `rental_invoice_modern.hbs` | — |
| [Rent Notice](#rent-notice) (Avis d'Échéance) | — | `rent_notice_modern.hbs` | — |
| [Rent Receipt](#rent-receipt) (Quittance de Loyer) | `rent_receipt.hbs` | `rent_receipt_modern.hbs` | `rent_receipt_stamped.hbs`, `rent_receipt_modern_stamped.hbs` |
| [Owner Statement](#owner-statement) (Relevé de Compte) | `owner_statement.hbs` | `owner_statement_modern.hbs` | — |
| [Owner Account Statement](#owner-account-statement) (Relevé de Compte Consolidé) | — | `owner_account_statement_modern.hbs` | — |
| [Renter Account Statement](#renter-account-statement) (Relevé de Compte Locataire) | — | `renter_account_statement_modern.hbs` | — |
| [Lease Agreement](#lease-agreement) (Contrat de bail) | `contrat_bail.hbs` | — | — |
| [Lease Renewal](#lease-renewal) (Renouvellement de bail) | `renouvellement_bail.hbs` | — | — |

---

## Agency details (`agency.*`)

Every document receives an `agency` object alongside `data` and `branding`, filled from Agency Configuration: the agency's legal details (Edit profile → Legal details) and its collection accounts (Payments → Collection accounts). Empty values print nothing.

| Field | Content |
|---|---|
| `agency.name`, `agency.address`, `agency.city`, `agency.phone`, `agency.email`, `agency.website` | Identity and contact details (brand settings first, then the agency profile) |
| `agency.legal.line` | The letterhead line for footers: "SARL au capital de 1 000 000 FCFA · RCCM CI-ABJ-2005-B-3439 · NCC 0532236X" (plus the licence when recorded) |
| `agency.legal.summary`, `agency.legal.registration_number`, `agency.legal.licence` | Legal form and capital; the IDU, else the RCCM; the licence order ("N°… du 12/11/2018"), optional |
| `agency.legal.<field>` | Each value of the country's legal details form (`rccm`, `ncc`, `postal_box`, `representative_name`, …), and `<field>_label` for choices (`legal_form_label`) |
| `agency.collection.accounts[]` | Accounts marked "shown on documents", in order: `kind`, `label`, `bank_name`, `account_name`, `rib` (bank, branch, account, key), `iban`, `swift_code`, `provider`, `phone` |
| `agency.collection.bank`, `agency.collection.mobile_money[]` | The default bank account; the Mobile Money numbers |

The notices, invoices and proformas print the payment details block (`agency-payment`) before the signature, and every renter document prints `agency.legal.line` in its footer. Agencies that typed their RCCM or bank details into the brand settings' footer text should remove them there, or they print twice.

---

## How to Test

### Via the UI (Generate Document modal)

1. Upload the `.hbs` file as a new template via **Setup Template** (document type: `invoice`, `receipt`, etc.)
2. Click the **Generate Document** icon on the template card
3. Fill in the title
4. In the **Custom Data** textarea, paste the contents of the corresponding `_sample.json` file
5. Click Generate

The sample JSON is the `data` payload — the rendering engine maps it to `{{data.xxx}}` in the template. Branding (`logo_url`, `primary_color`) is injected separately from the tenant's branding settings.

### Via the API (curl)

```bash
curl -X POST http://localhost:8080/api/v1/documents/generate \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "document_type": "invoice",
    "title": "Facture - SOW Alassane",
    "template_id": "<template-uuid>",
    "data": <contents of _sample.json>
  }'
```

### Notes

- The sample JSON file contains the **`data` object only** — paste it directly into the Custom Data field or the `"data"` key in the API request.
- Branding (logo, colors) is provided automatically by the system. To override, configure branding on the tenant settings.
- If the PDF renders with empty values, the `data` field was not included in the generate request.

---

## Branding Variables

All templates support these branding fields, injected automatically from tenant settings:

| Field | Path | Default | Notes |
|---|---|---|---|
| Logo | `branding.logo_url` | *(none)* | Falls back to text company name |
| Primary color | `branding.primary_color` | `#1e3a5f` | Headers, accents, borders |
| Secondary color | `branding.secondary_color` | `#3b82f6` | Gradient end (modern only) |
| Company name | `branding.company_name` | — | Used in stamp placeholder |
| Stamp image | `branding.stamp_url` | *(none)* | Company seal |

---

## Standard vs Modern Design

### Standard (`document.hbs`)
- Dense tables with gray backgrounds (`#d9d9d9`, `#b0b0b0`)
- Arial/Helvetica font stack
- Fixed margins (12–14mm)
- Black borders, traditional business appearance

### Modern (`document_modern.hbs`)
- Top accent bar (5px gradient)
- Segoe UI / Roboto font stack
- Rounded corners (6px), soft borders (`#e2e8f0`)
- Card-based layout with light backgrounds (`#f8fafc`)
- `font-variant-numeric: tabular-nums` for aligned numbers
- Notes in warm amber callout box
- Fixed footer with colored top border

### Stamped (`document_[modern_]stamped.hbs`)
- Adds stamp/seal handling in the signature area
- Placeholder circular stamp when no image is provided (modern stamped)
- Stamp image positioned with `opacity: 0.85`

---

## Première Facture

**Template files**: `premiere_facture.hbs`, `premiere_facture_modern.hbs`
**Document type**: `first_invoice`
**Sample data**: `premiere_facture_sample.json`
**Language**: French

### Purpose

First invoice issued to a **confirmed tenant** at lease signing. Lists all entry costs (deposit, advance rent, agency fees, stamp duty, renewal fees) that the tenant must pay. This follows a different layout from the standard recurring rental invoices (Avis d'Échéance) — it is a one-time document produced at the start of a tenancy.

### Business Context

- Recipient is a **tenant** (locataire), not a prospect — they have committed to the lease.
- This is a **binding financial document** — the tenant owes the amounts listed.
- Issued at lease signing, before move-in.
- Follows a different template from the standard monthly Avis d'Échéance: includes a property descriptif section and uses the same line-item structure as the proforma (deposit, advance rent, fees, etc.).
- The "Honoraires de renouvellement du bail" line may show a rate (e.g., 1.5%) with a dash for the amount, indicating it applies at renewal time, not at signing.

### Data Contract

#### Agency

| Field | Path | Example |
|---|---|---|
| Agency name | `data.agency.name` | AGIRE Group |
| Agency city | `data.agency.city` | Abidjan |
| Agency legal info | `data.agency.legalInfo` | Sarl au capital de 2 000 000 FCFA... |
| Agency website | `data.agency.website` | www.agiregroup.com |
| Agency tagline | `data.agency.tagline` | *(optional, modern only)* |

#### Document

| Field | Path | Example |
|---|---|---|
| Invoice number | `data.invoiceNumber` | *(optional)* |
| Invoice date | `data.invoiceDate` | 17 décembre 2025 |
| Currency | `data.currency` | FCFA |
| Reason/object | `data.reason` | Location studio Abobo Plateau Dokui |
| Total amount | `data.totalAmount` | 209 000 |
| Total in words | `data.totalAmountInWords` | DEUX CENT NEUF MILLE FRANCS CFA |
| Notes | `data.notes` | En cas de désistement... |

#### Correspondent (agency contact)

| Field | Path | Example |
|---|---|---|
| Name | `data.correspondent.name` | Duvale N'TAYE |
| Phone | `data.correspondent.phone` | 07 09 00 49 49 / 27 22 41 00 16 |

#### Tenant (recipient)

| Field | Path | Example |
|---|---|---|
| Civility | `data.tenant.civility` | M. |
| Full name | `data.tenant.name` | SOW Alassane |
| Phone | `data.tenant.phone` | 07 07 26 92 94 |
| Email | `data.tenant.email` | sowalessaneh20@gmail.com |

#### Property

| Field | Path | Example |
|---|---|---|
| Location | `data.property.location` | Cocody Abobo Plateau Dokui |
| Type | `data.property.type` | studio |
| Rooms | `data.property.rooms` | 01 pièce |

#### Lease terms

| Field | Path | Example |
|---|---|---|
| Lease type | `data.lease.type` | Habitation |
| Duration | `data.lease.duration` | 1 an |
| Start date | `data.lease.startDate` | 1er janvier 2026 |
| Monthly rent (excl. charges) | `data.lease.rentAmount` | 40 000 |
| Monthly charges | `data.lease.chargesAmount` | *(optional)* |
| Payment frequency | `data.lease.paymentFrequency` | Mensuel |

#### Line items (array)

| Field | Path | Example |
|---|---|---|
| Designation | `data.lineItems[].designation` | Dépôt de garantie |
| Quantity/rate | `data.lineItems[].quantity` | 2 |
| Unit price | `data.lineItems[].unitPrice` | 40 000 |
| Amount | `data.lineItems[].amount` | 80 000 |

#### Signatory

| Field | Path | Example |
|---|---|---|
| Name | `data.signatory.name` | René KOUAME |
| Title | `data.signatory.title` | Gérant |
| Stamp image URL | `data.signatory.stampUrl` | *(optional)* |

### Key differences from related templates

| | Première Facture | Facture Proforma | Rental Invoice (Avis d'Échéance) |
|---|---|---|---|
| Recipient | `data.tenant` (confirmed) | `data.prospect` (not committed) | `data.tenant` (confirmed) |
| Binding? | Yes | No — estimate/quote | Yes |
| When issued | Once, at lease signing | Before lease signing | Monthly, recurring |
| Layout | Descriptif + line items | Descriptif + line items | Property details + rent/charges/penalties table |
| Charges locatives | Optional | Always shown | Separate column |

---

## Facture Proforma

**Template files**: `facture_proforma.hbs`, `facture_proforma_modern.hbs`, `facture_proforma_modern_stamped.hbs`
**Document type**: `proforma_invoice`
**Sample data**: `facture_proforma_sample.json`
**Language**: French

### Purpose

Pre-lease cost breakdown issued to a **prospect** (not yet a tenant). Gives the prospect an overall view of all costs associated with entering a lease — deposit, advance rent, agency fees, stamp duty, etc. — before they commit.

### Business Context

- The recipient is a **prospect**, not a confirmed tenant. This document is issued during the prospecting phase, before lease signature.
- The proforma invoice is **not a binding financial document** — it is an estimate/quote for the prospect to review.
- Once the prospect accepts and pays, they become a tenant and a formal lease + facture are created.

### Data Contract

#### Agency

| Field | Path | Example |
|---|---|---|
| Agency name | `data.agency.name` | AGIRE Group |
| Agency city | `data.agency.city` | Abidjan |
| Agency legal info | `data.agency.legalInfo` | Sarl au capital de 2 000 000 FCFA... |
| Agency website | `data.agency.website` | www.agiregroup.com |

#### Document

| Field | Path | Example |
|---|---|---|
| Invoice number | `data.invoiceNumber` | FP-2026-0001 |
| Invoice date | `data.invoiceDate` | 04 mars 2026 |
| Currency | `data.currency` | FCFA |
| Reason | `data.reason` | Location Studio Cocody Cité BNETD |
| Total amount | `data.totalAmount` | 570 000 |
| Total in words | `data.totalAmountInWords` | CINQ CENT SOIXANTE-DIX MILLE FRANCS CFA |
| Notes | `data.notes` | En cas de désistement... |

#### Correspondent

| Field | Path | Example |
|---|---|---|
| Name | `data.correspondent.name` | Tatiana YOUAN LOU |
| Phone | `data.correspondent.phone` | 07 88 18 02 02 / 27 22 41 00 16 |

#### Prospect (recipient)

| Field | Path | Example |
|---|---|---|
| Civility | `data.prospect.civility` | Monsieur |
| Full name | `data.prospect.name` | BAMBA Abdoul Kader |
| Phone | `data.prospect.phone` | 07 77 73 25 73 |
| Email | `data.prospect.email` | bambaak225@gmail.com |

#### Property

| Field | Path | Example |
|---|---|---|
| Location | `data.property.location` | Cocody Faya Cité BNETD |
| Type | `data.property.type` | Studio |
| Rooms | `data.property.rooms` | 01 pièce |

#### Lease terms

| Field | Path | Example |
|---|---|---|
| Lease type | `data.lease.type` | Habitation |
| Duration | `data.lease.duration` | 1 an |
| Start date | `data.lease.startDate` | 05 mars 2026 |
| Monthly rent (excl. charges) | `data.lease.rentAmount` | 110 000 |
| Monthly charges | `data.lease.chargesAmount` | 2 000 |
| Payment frequency | `data.lease.paymentFrequency` | Mensuelle |

#### Line items (array)

| Field | Path | Example |
|---|---|---|
| Designation | `data.lineItems[].designation` | Dépôt de garantie |
| Quantity/rate | `data.lineItems[].quantity` | 2 |
| Unit price | `data.lineItems[].unitPrice` | 110 000 |
| Amount | `data.lineItems[].amount` | 220 000 |

#### Signatory

| Field | Path | Example |
|---|---|---|
| Name | `data.signatory.name` | René KOUAME |
| Title | `data.signatory.title` | Gérant |
| Stamp image URL | `data.signatory.stampUrl` | *(optional)* |

---

## Rental Invoice

**Template files**: `rental_invoice.hbs`, `rental_invoice_modern.hbs`
**Document type**: `invoice`
**Sample data**: `rental_invoice_sample.json`
**Language**: French

### Purpose

Monthly payment due notice (Avis d'Échéance) sent to tenants. Lists rent, charges, any penalties, and payment terms for a given billing period.

### Data Contract

| Field | Path | Example |
|---|---|---|
| Invoice number | `data.invoiceNumber` | AE0205.18/0061 |
| Period | `data.period` | Octobre 2025 |
| Invoice date | `data.invoiceDate` | 2025-10-01 |
| Due date | `data.dueDate` | 2025-10-05 |
| City | `data.city` | Abidjan |
| Currency | `data.currency` | XOF |
| Tenant code | `data.tenant.code` | 183-17 |
| Tenant name | `data.tenant.name` | M. DIABATE Fousseni |
| Tenant phone | `data.tenant.phone` | 07 09 96 36 92 |
| Property owner code | `data.property.ownerCode` | 0042AE-17 |
| Property type | `data.property.type` | Appartement 3 pièce(s) |
| Property location | `data.property.location` | Riviera Palmeraie |
| Contract code | `data.property.contractCode` | *(optional)* |
| Lease start date | `data.property.startDate` | 2018-06-01 |
| Lease duration | `data.property.duration` | 1 an |
| Monthly rent | `data.property.monthlyRent` | 150000 |
| Monthly charges | `data.property.charges` | 10000 *(optional)* |
| Payment mode | `data.property.paymentMode` | Mensuel |
| Line items | `data.items[]` | `{label, rent, charges, penalties, total}` |
| Total rent | `data.totalRent` | 300000 |
| Total charges | `data.totalCharges` | 20000 |
| Total penalties | `data.totalPenalties` | 15000 |
| Total | `data.total` | 335000 |
| Total in words | `data.totalInWords` | TROIS CENT TRENTE-CINQ MILLE FRANCS CFA |
| Signature title | `data.signatureTitle` | Service Comptabilité |
| Penalty rate | `data.penaltyRate` | 10 *(optional, triggers penalty notice)* |
| Penalty amount | `data.penaltyAmount` | 15000 *(optional)* |

---

## Rent Receipt

**Template files**: `rent_receipt.hbs`, `rent_receipt_modern.hbs`, `rent_receipt_stamped.hbs`, `rent_receipt_modern_stamped.hbs`
**Document type**: `receipt`
**Sample data**: `rent_receipt_sample.json`
**Language**: French

### Purpose

Payment receipt (Quittance de Loyer) confirming rent payment. Issued to tenants after payment is received and recorded.

### Data Contract

| Field | Path | Example |
|---|---|---|
| Company name | `data.companyName` | AGIRE Group |
| Receipt number | `data.receiptNumber` | QR-2025-0001 |
| Receipt date | `data.receiptDate` | 15 octobre 2025 |
| Tenant name | `data.tenantName` | M. DIABATE Fousseni |
| Property | `data.propertyDescription` | Appartement 3P — Riviera Palmeraie |
| Billing period | `data.billingPeriod` | Octobre 2025 |
| Monthly rent | `data.monthlyRent` | 150 000 |
| Line items | `data.lineItems[]` | `{period, amount}` |
| Total amount | `data.totalAmount` | 150 000 |
| Total in words | `data.totalAmountInWords` | CENT CINQUANTE MILLE FRANCS CFA |
| Payment method | `data.paymentMethod` | Virement bancaire |
| Remaining balance | `data.remainingBalance` | 0 |
| Agent name | `data.agentName` | René KOUAME |

### Special features

- Side watermark: "E-reçu de paiement - généré par [company] le, [date]"
- Three signature blocks: Agent, Service de Recouvrement, Tenant

---

## Built-in generic owner statement

The platform ships its own owner account statement: the **Default Owner Statement Template** (document type `statement`, version 3 and later). An agency that has not uploaded a statement template of its own gets it.

**What it shows**: the agency header (logo or name, tagline, address, contact, brand colour as the accent), the owner and the period, the rent collected per property (with a summary by property when there are several), expenses and deductions (including advance recoveries and tax reserve set-aside and release lines), the general summary and the balance to remit, the **Property tax** section (reserve summary and the period's payments, kept apart from the expenses and from the balance), the remittance details when known, the note on lines still under review, signature blocks, and a footer with the agency's legal line. Sections with no data are left out.

**Generic and bilingual**: it names no agency, city or country, formats amounts with the statement's currency and language, and prints every static label in English or French according to the document language. The Property tax wording comes from the statement language's message bundle (the `labels` object under `data.propertyTax`). It reads the same data as the agency templates below, plus `data.periodStart` and `data.periodEnd` for the period. Optional columns (`hasCharges`, `hasSecurityDeposits`, `hasRentWithholding`) print only when the data sets the flag. Without brand colours it uses a neutral slate accent; it works without a logo.

The owner's yearly property tax statement is a separate document type, `tax_statement`, with its own platform default, so an agency's own `statement` template never stands in for it and the reverse.

**Your own template**: an agency may upload its own statement template and make it the default; it then replaces the built-in one for that agency. The `owner_account_statement_modern.hbs` file in this folder is one agency's template (French wording, its own layout choices), not the platform default: other agencies are free to upload it as a starting point.

**Changes to the built-in template** ship as a new version appended to its `versions` list in `configs/reference/document_templates.json` (the next number, with a changelog); a shipped version is never edited. The seeder adds versions above the database's highest and makes the newest published one current, so existing environments pick it up on the next start. Copies that agencies made of the template are separate templates and keep their own text.

---

## Owner Statement

**Template files**: `owner_statement.hbs`, `owner_statement_modern.hbs`
**Document type**: `statement`
**Sample data**: `owner_statement_sample.json`
**Language**: French

### Purpose

Monthly account statement (Relevé de Compte) for property owners. Summarizes rent collections, expenses, and agency commissions across all properties for a period.

### Data Contract

| Field | Path | Example |
|---|---|---|
| City | `data.city` | Abidjan |
| Statement date | `data.statementDate` | 31 octobre 2025 |
| Statement period | `data.period` | 1er au 31 Octobre 2025 |
| Currency | `data.currency` | XOF |
| Owner name | `data.owner.name` | M. KOFFI Jean-Baptiste |
| Owner code | `data.owner.code` | PROP-0042 |
| Owner phone | `data.owner.phone` | 07 08 09 10 11 |
| Owner email | `data.owner.email` | koffi.jb@example.com |
| Property count | `data.owner.propertyCount` | 2 |
| Sites (collections) | `data.sites[]` | `{name, tenants[], totals...}` |
| Site tenants | `data.sites[].tenants[]` | `{number, name, monthlyRent, arrears, rentDue, amountRecovered, monthsRecovered, agencyCommission, unpaidAmount}` |
| Collections recap | `data.recap[]` | `{site, monthlyRents, rentsRecovered, deposit, totalCollected, totalUnpaid}` |
| Recap totals | `data.recapTotal*` | Aggregate fields for recap footer row |
| Expenses | `data.expenses[]` | `{date, description, amount}` |
| Total expenses | `data.totalExpenses` | 40000 |
| Previous balance | `data.previousBalance` | 0 |
| Total rents collected | `data.totalRentsCollected` | 470000 |
| Total deposits | `data.totalDeposits` | 0 *(optional)* |
| Total commission | `data.totalCommission` | 47000 |
| Balance to remit | `data.balanceToRemit` | 383000 |
| Remittance | `data.remittance` | `{method, amount, bank, reference, date}` *(optional)* |

### Special features

- Per-site tenant breakdown tables (rent, arrears, amounts recovered, commission, unpaid)
- Summary reconciliation card
- Two signature blocks: Manager (Le Gérant), Owner (Le Propriétaire)

---

## Owner Account Statement

**Template files**: `owner_account_statement_modern.hbs`
**Document type**: `statement`
**Sample data**: `owner_account_statement_sample.json` (with caution), `owner_account_statement_sample_no_caution.json` (without caution)
**Source PDFs**: `source/Relv_proprietaire_caution.pdf`, `source/Relv_proprietaire_charge.pdf`
**Language**: French

### Purpose

Consolidated monthly account statement (Relevé de Compte) for property owners. Extends the [Owner Statement](#owner-statement) with column group headers (Loyers / Recouvrements), a charges column, a **conditional security deposit (caution) column**, and confidentiality-aware owner identification (code only, no name).

### Differences from Owner Statement

| Feature | Owner Statement | Owner Account Statement |
|---|---|---|
| Owner identification | Name + code + contact | **Code only** (confidentiality) |
| Table headers | Flat column headers | **Column group headers** (Loyers / Recouvrements) |
| Charges column | Not present | **Charge Recouvrée** column |
| Caution column | Not present | **Conditional** — appears only when `hasSecurityDeposits` is `true` |
| Pas de porte | Not present | Conditional summary line when `totalPasDePorte > 0` |
| Currency formatting | English locale (`150,000.00`) | **French locale** (`150 000 FCFA`, no decimals for XOF) |
| Layout | A4 portrait | **A4 landscape** |

### Conditional Caution Column

The "Caution" column in the Encaissements table is **only rendered** when `data.hasSecurityDeposits` is `true`. This flag should be set to `true` when at least one tenant has a non-zero `securityDeposit` value for the statement period. When `false`, the column is completely removed from the table header and all data rows.

### Data Contract

#### Common fields

| Field | Path | Example |
|---|---|---|
| City | `data.city` | Abidjan |
| Statement date | `data.statementDate` | 30 novembre 2025 |
| Statement period | `data.period` | 1er au 30 Novembre 2025 |
| Currency | `data.currency` | XOF |
| Has security deposits | `data.hasSecurityDeposits` | `true` or `false` |

#### Owner (confidential — code only, no name displayed)

| Field | Path | Example | Displayed? |
|---|---|---|---|
| Owner name | `data.owner.name` | M. KOFFI Jean-Baptiste | **No** — present in data for internal use, not rendered |
| Owner code | `data.owner.code` | PROP-0042 | Yes |
| Owner phone | `data.owner.phone` | 07 08 09 10 11 | Yes *(optional)* |
| Owner email | `data.owner.email` | koffi.jb@example.com | Yes *(optional)* |
| Property count | `data.owner.propertyCount` | 1 | Yes |

#### Sites & Tenants

| Field | Path | Example |
|---|---|---|
| Sites (array) | `data.sites[]` | One entry per property/site |
| Site name | `data.sites[].name` | Résidence Les Palmiers — Riviera Palmeraie |
| Site tenants (array) | `data.sites[].tenants[]` | Tenant rows for the encaissements table |
| Tenant number | `data.sites[].tenants[].number` | 1 |
| Tenant name | `data.sites[].tenants[].name` | DIABATE Fousseni |
| Monthly rent | `data.sites[].tenants[].monthlyRent` | 150000 |
| Arrears | `data.sites[].tenants[].arrears` | 0 |
| Rent due | `data.sites[].tenants[].rentDue` | 150000 |
| Amount recovered | `data.sites[].tenants[].amountRecovered` | 150000 |
| Months recovered | `data.sites[].tenants[].monthsRecovered` | 1 |
| Agency commission | `data.sites[].tenants[].agencyCommission` | 15000 |
| Unpaid amount | `data.sites[].tenants[].unpaidAmount` | 0 |
| Charge recovered | `data.sites[].tenants[].chargeRecovered` | 10000 |
| Security deposit | `data.sites[].tenants[].securityDeposit` | 150000 *(only when `hasSecurityDeposits`)* |

#### Per-site totals

| Field | Path | Example |
|---|---|---|
| Total monthly rent | `data.sites[].totalMonthlyRent` | 650000 |
| Total arrears | `data.sites[].totalArrears` | 120000 |
| Total rent due | `data.sites[].totalRentDue` | 770000 |
| Total recovered | `data.sites[].totalRecovered` | 650000 |
| Total commission | `data.sites[].totalCommission` | 65000 |
| Total unpaid | `data.sites[].totalUnpaid` | 120000 |
| Total charge recovered | `data.sites[].totalChargeRecovered` | 45000 |
| Total security deposit | `data.sites[].totalSecurityDeposit` | 330000 |

#### Expenses & Summary

| Field | Path | Example |
|---|---|---|
| Expenses | `data.expenses[]` | `{date, description, amount}` |
| Total expenses | `data.totalExpenses` | 48000 |
| Previous balance | `data.previousBalance` | 85000 |
| Total rents collected | `data.totalRentsCollected` | 650000 |
| Total deposits (cautions) | `data.totalDeposits` | 330000 *(optional)* |
| Total pas de porte | `data.totalPasDePorte` | 0 *(conditional — shown only when > 0)* |
| Total commission | `data.totalCommission` | 65000 |
| Balance to remit | `data.balanceToRemit` | 952000 |
| Remittance | `data.remittance` | `{method, amount, bank, reference, date}` *(optional)* |

### Special features

- **A4 landscape** layout for wider tables
- **Owner code only** — owner name intentionally omitted from output for confidentiality
- **Column group headers**: "Loyers" (3 cols) and "Recouvrements" (5–6 cols depending on caution)
- **Conditional caution column** controlled by `hasSecurityDeposits` flag
- **Charge Recouvrée column** for recovered charges per tenant
- **French locale currency** formatting — `locale="fr"` on all `formatCurrency` calls (space thousands separator, no decimals for XOF)
- **Conditional Pas de porte** line in Récapitulatif Général
- Per-site tenant breakdown with site heading bar
- Summary reconciliation card with balance badge
- Remittance card (optional)
- Two signature blocks: Le Gérant, Le Propriétaire

---

## Rent Notice

**Template files**: `rent_notice_modern.hbs`
**Document type**: `renter_statement` (the current customer-facing per-period notice; see [renter-statements-and-document-culture.md](../renter-statements-and-document-culture.md))
**Language**: French
**Supersedes**: `renter_statement_modern.hbs` (same content; renamed to align with the English term **"Rent Notice"**)

### Purpose

Per-period **Rent Notice** (Avis d'Échéance) — the **primary customer-facing document** in the francophone/OHADA market. A *call for payment*, not a fiscal invoice: it lists the period's rent + charges **plus the account's arrears/net to pay**. In notice-first tenants the invoice is an internal record and this is what the renter receives; in Anglo (invoice-first-presentation) tenants the invoice doubles as the notice and this template is unused.

This is a direct duplicate of `renter_statement_modern.hbs` — see its data contract (it reuses `data.invoiceNumber`, `data.period`, `data.dueDate`, `data.tenant.*`, `data.property.*`, `data.items[]`, `data.total*`, and the net-settlement rows `data.hasCurrentPaid`/`data.currentPaid`/`data.netTotalDue`/`data.netTotalInWords`). The rename only aligns file/doc-type vocabulary; the rendered French document keeps "Avis d'échéance".

---

## Renter Account Statement

**Template files**: `renter_account_statement_modern.hbs`
**Document type**: `statement`
**Sample data**: `renter_account_statement_sample.json`
**Language**: French
**Design**: [renter-statements-and-document-culture.md](../renter-statements-and-document-culture.md) §4

### Purpose

Cumulative **Renter Account Statement** (Relevé de Compte Locataire) — the renter-side counterpart to the [Owner Account Statement](#owner-account-statement). A bank-statement-style ledger for one renter: opening balance → every charge (Rent Notices) → every payment (Receipts) and credit → running balance → closing balance due. **Computed live on demand** (not a persisted/numbered snapshot), generated by the agency for any renter or self-served by the renter in the portal. Answers "what is the renter's remaining balance, and how did we get here."

### Data Contract

| Field | Path | Example |
|---|---|---|
| City | `data.city` | Abidjan |
| Statement date | `data.statementDate` | 16 octobre 2026 |
| Period / range | `data.period` | Depuis le début du bail au 16/10/2026 |
| Currency | `data.currency` | XOF |
| Renter name | `data.renter.name` | M. KOUAME Yao |
| Renter code | `data.renter.code` | LOC-0042 |
| Renter phone / email | `data.renter.phone`, `data.renter.email` | *(optional)* |
| Property location | `data.lease.propertyLocation` | Cocody Riviera Palmeraie |
| Property type | `data.lease.propertyType` | Appartement 3 pièces |
| Contract code | `data.lease.contractCode` | AE0205.18/0061 |
| Monthly rent | `data.lease.monthlyRent` | 450000 |
| Lease start | `data.lease.startDate` | 01/06/2024 |
| Opening date | `data.openingDate` | 01/08/2026 |
| Opening balance | `data.openingBalance` | 0 |
| Transactions | `data.transactions[]` | `{date, docType (notice\|receipt\|adjustment\|credit), reference, label, debit, credit, balance}` |
| Total charged (debits) | `data.totalCharged` | 1350000 |
| Total paid (credits) | `data.totalPaid` | 650000 |
| Closing balance due | `data.closingBalance` | 700000 |
| Closing balance in words | `data.closingBalanceInWords` | SEPT CENT MILLE FRANCS CFA |
| Signature title | `data.signatureTitle` | Service Comptabilité *(optional)* |

### Special features

- **Running-balance ledger**: Date · Pièce (AV-… / RCPT-…) · Libellé · Débit · Crédit · Solde, with an opening "Report à nouveau" row and a totals row.
- Credits (payments/avoirs) highlighted green; zero cells shown as em-dash.
- Summary card with the balance-due badge; amount-in-words line.
- **French locale currency** (`locale="fr"`) — space thousands separator, no decimals for XOF.
- A4 portrait; single signature block (Service Comptabilité).

---

## Lease Agreement

**Template files**: `contrat_bail.hbs`
**Document type**: `lease`
**Sample data**: `contrat_bail_sample.json`
**Language**: French
**Design**: [lease-agreement-template.md](./lease-agreement-template.md) · **Source**: [`source/Contrat_final_valide_Renouvellement_de_bail_2025_POOL_FINANCES.pdf`](./source/Contrat_final_valide_Renouvellement_de_bail_2025_POOL_FINANCES.pdf)

### Purpose

The lease contract (bail à usage habitation/professionnel) generated **from the lease form** at `create_lease` (unsigned draft) and attached **signed** at `sign`. Legal-prose layout (parties → objet → durée → loyer → dépôt → enregistrement/frais → obligations → dispositions). The **same lease form inputs** drive both this contract and the first invoice (one form, two artefacts); the registration/honoraires clauses (`data.fees.*`) resolve from the **same L0→L3 fee catalog as the first invoice** and must not be hardcoded. `contrat_bail.hbs` is a **placeholder** base contract — refine against a real first-lease sample when available.

### Data Contract (shared with Lease Renewal)

| Group | Paths |
|---|---|
| Agency / bailleur | `data.agency.{name, legalInfo, registeredOffice, rccm, postalBox, phone, mobile, email, agrement, representative}` |
| Owner | `data.owner.{name, capacity}` |
| Tenant (preneur) | `data.tenant.{isCompany, civility, name, legalForm, capital, registeredOffice, rccm, email, representative, idType, idNumber, phone}` |
| Property | `data.property.{description, type, rooms, location, city}` |
| Lease terms | `data.lease.{usage, contractCode, duration, startDate, endDate, renewalClause, rentAmount, rentAmountWords, chargesAmount, currency, paymentFrequency, specialConditions}` |
| Deposit (base only) | `data.deposit.{amount, amountWords}` |
| Fees (from the shared catalog) | `data.fees.{registrationRate, agencyRate, borneBy}` |
| Execution | `data.execution.{place, copies, date, mention}` |

`data.tenant.isCompany` switches the preneur block (company vs individual). Branding (`logo_url`, `primary_color`) is injected from tenant settings as for other templates.

---

## Lease Renewal

**Template files**: `renouvellement_bail.hbs`
**Document type**: `lease` (renewal variant — an *avenant*)
**Sample data**: `renouvellement_bail_sample.json` (the POOL FINANCES 2025 renewal)
**Language**: French

### Purpose

Renewal amendment (avenant au bail) — this is the provided real sample. Adds the renewal recitals (RAPPEL: original registration refs + rent revision history) on top of the shared lease data contract. Extra renewal-only fields:

| Group | Paths |
|---|---|
| Original lease | `data.original.{registrationDate, registre, folio, bordereau}` |
| Rent revision | `data.rent.{previousAmount, previousAmountWords, revisionDate}` |

Articles mirror the source: Article 1 Renouvellement, Article 2 Révision du loyer, Article 3 Enregistrement et frais, Article 4 Dispositions générales.
