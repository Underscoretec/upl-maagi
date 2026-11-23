-- +goose Up
-- Migration: Seed system-default rent_notice + renter_account_statement templates
-- Purpose: The avis PDF handler (invoice.created -> TypeRentNotice) and the renter
--          account-statement preview (TypeRenterAccountStatement) resolve the DEFAULT
--          template via GetSystemDefaultTemplate, which matches on
--          (system tenant, document_type, is_default=true, is_active=true). No such
--          system default existed for these two renter-billing types, so a tenant
--          with no uploaded template got "default template not found" — the avis PDF
--          handler then errored and NAK/redelivered on invoice.created. These seeds
--          provide a generic, branding-parameterized fallback so PDFs render
--          gracefully until a tenant uploads its own. is_default=true is REQUIRED for
--          the system-default lookup to find them. Idempotent (WHERE NOT EXISTS).
-- Date: 2026-10-25
-- +goose StatementBegin
INSERT INTO documents_management.templates
  (id, tenant_id, name, document_type, description, html_template, css_content,
   version_number, is_default, is_active, is_system_template, created_at, updated_at, created_by)
SELECT 'f1a2b3c4-d5e6-4789-8abc-000000000001',
       '00000000-0000-0000-0000-000000000001',
       'Default Rent Notice Template',
       'rent_notice',
       'System default rent-notice (avis) template — fallback so avis PDFs render for tenants that have not uploaded one.',
       $rentnotice$
<!DOCTYPE html>
<html lang="fr">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Avis d'Echeance {{data.invoiceNumber}}</title>
  <style>
    @page {
      size: A4;
      margin: 0;
    }
    * { margin: 0; padding: 0; box-sizing: border-box; }
    body {
      font-family: 'Segoe UI', Roboto, Arial, sans-serif;
      font-size: 11px;
      line-height: 1.6;
      color: #2d3748;
      padding: 0;
      max-width: 210mm;
    }

    /* ── Top accent bar ── */
    .accent-bar {
      height: 6px;
      background: {{#if branding.primary_color}}{{branding.primary_color}}{{else}}#2563eb{{/if}};
    }

    /* ── Content wrapper ── */
    .content {
      padding: 28px 36px 20px 36px;
    }

    /* ── Header ── */
    .header {
      display: flex;
      justify-content: space-between;
      align-items: flex-start;
      margin-bottom: 20px;
    }
    .header-left { flex: 0 0 auto; }
    .company-logo img {
      max-height: 52px;
      max-width: 160px;
      display: block;
    }
    .company-name {
      font-size: 18px;
      font-weight: 700;
      color: {{#if branding.primary_color}}{{branding.primary_color}}{{else}}#2563eb{{/if}};
    }
    .company-tagline {
      font-size: 10px;
      color: #94a3b8;
      margin-top: 2px;
    }
    .header-right {
      text-align: right;
    }
    .invoice-badge {
      display: inline-block;
      background: {{#if branding.primary_color}}{{branding.primary_color}}{{else}}#2563eb{{/if}};
      color: #fff;
      font-size: 9px;
      font-weight: 700;
      text-transform: uppercase;
      letter-spacing: 1.5px;
      padding: 4px 14px;
      border-radius: 3px;
    }
    .invoice-number {
      font-size: 14px;
      font-weight: 700;
      color: #1e293b;
      margin-top: 6px;
    }
    .invoice-date {
      font-size: 11px;
      color: #64748b;
      margin-top: 2px;
    }

    /* ── Divider ── */
    .divider {
      height: 1px;
      background: #e2e8f0;
      margin: 18px 0;
    }

    /* ── Tenant card (right-aligned) ── */
    .tenant-card {
      background: #f8fafc;
      border: 1px solid #e2e8f0;
      border-radius: 6px;
      padding: 14px 18px;
      max-width: 280px;
      margin-left: auto;
      margin-bottom: 24px;
    }
    .tenant-card-title {
      font-size: 9px;
      font-weight: 700;
      text-transform: uppercase;
      letter-spacing: 1px;
      color: #94a3b8;
      margin-bottom: 8px;
    }
    .tenant-code {
      font-size: 10px;
      color: #64748b;
      margin-bottom: 2px;
    }
    .tenant-name {
      font-size: 13px;
      font-weight: 700;
      color: #1e293b;
      margin-bottom: 4px;
    }
    .tenant-phone {
      font-size: 11px;
      color: #64748b;
    }

    /* ── Invoice meta ── */
    .invoice-meta {
      text-align: center;
      margin-bottom: 22px;
    }
    .invoice-meta .title {
      font-size: 16px;
      font-weight: 700;
      text-transform: uppercase;
      color: {{#if branding.primary_color}}{{branding.primary_color}}{{else}}#2563eb{{/if}};
      letter-spacing: 1px;
      margin-bottom: 8px;
    }
    .meta-pills {
      display: flex;
      justify-content: center;
      gap: 12px;
    }
    .meta-pill {
      display: inline-flex;
      align-items: center;
      gap: 6px;
      background: #f1f5f9;
      border: 1px solid #e2e8f0;
      border-radius: 20px;
      padding: 4px 14px;
      font-size: 10px;
      color: #475569;
    }
    .meta-pill strong {
      color: #1e293b;
    }

    /* ── Property details ── */
    .property-table {
      width: 100%;
      border-collapse: separate;
      border-spacing: 0;
      margin-bottom: 22px;
      border-radius: 6px;
      overflow: hidden;
      border: 1px solid #e2e8f0;
    }
    .property-table td {
      padding: 7px 14px;
      border-bottom: 1px solid #f1f5f9;
      vertical-align: top;
      font-size: 11px;
    }
    .property-table tr:last-child td {
      border-bottom: none;
    }
    .property-table td:first-child {
      font-weight: 600;
      width: 36%;
      background: #f8fafc;
      color: #64748b;
    }
    .property-table td:last-child {
      color: #1e293b;
      font-weight: 500;
    }

    /* ── Line items ── */
    .items-table {
      width: 100%;
      border-collapse: separate;
      border-spacing: 0;
      margin-bottom: 6px;
      border-radius: 6px;
      overflow: hidden;
      border: 1px solid #e2e8f0;
    }
    .items-table th {
      background: {{#if branding.primary_color}}{{branding.primary_color}}{{else}}#2563eb{{/if}};
      color: #fff;
      padding: 10px 12px;
      text-align: left;
      font-size: 9px;
      font-weight: 600;
      text-transform: uppercase;
      letter-spacing: 0.8px;
    }
    .items-table th.amount { text-align: right; }
    .items-table td {
      padding: 8px 12px;
      font-size: 11px;
      border-bottom: 1px solid #f1f5f9;
    }
    .items-table td.amount {
      text-align: right;
      font-variant-numeric: tabular-nums;
    }
    .items-table .total-row td {
      background: #f8fafc;
      font-weight: 700;
      font-size: 11px;
      border-top: 2px solid #e2e8f0;
      border-bottom: none;
    }
    .items-table .total-row td.amount {
      color: {{#if branding.primary_color}}{{branding.primary_color}}{{else}}#2563eb{{/if}};
    }

    /* ── Total in words ── */
    .total-words {
      margin: 16px 0;
      padding: 10px 16px;
      background: #f8fafc;
      border-left: 3px solid {{#if branding.primary_color}}{{branding.primary_color}}{{else}}#2563eb{{/if}};
      border-radius: 0 6px 6px 0;
      font-size: 11px;
      color: #475569;
    }
    .total-words strong {
      color: #1e293b;
    }

    /* ── Signature ── */
    .signature-area {
      margin-top: 30px;
      text-align: right;
      padding-right: 30px;
    }
    .sig-line-right {
      width: 160px;
      height: 1px;
      background: #cbd5e1;
      margin-left: auto;
      margin-bottom: 6px;
    }
    .signature-area .sig-label {
      font-size: 9px;
      font-weight: 600;
      text-transform: uppercase;
      letter-spacing: 0.8px;
      color: #94a3b8;
    }

    /* ── Penalty notice ── */
    .penalty-notice {
      margin-top: 24px;
      padding: 12px 16px;
      background: #fffbeb;
      border: 1px solid #fde68a;
      border-radius: 6px;
      font-size: 10px;
      color: #92400e;
      line-height: 1.6;
    }
    .penalty-notice strong {
      color: #78350f;
    }

    /* ── Footer ── */
    .footer {
      position: fixed;
      bottom: 0;
      left: 0;
      right: 0;
      padding: 10px 36px;
      border-top: 2px solid {{#if branding.primary_color}}{{branding.primary_color}}{{else}}#2563eb{{/if}};
      background: #f8fafc;
      font-size: 8px;
      color: #94a3b8;
      text-align: center;
      line-height: 1.7;
    }
    .footer p { margin: 1px 0; }

    @media print {
      body { padding: 0; }
      .penalty-notice { break-inside: avoid; }
    }
  </style>
</head>
<body>

  <!-- Top accent bar -->
  <div class="accent-bar"></div>

  <div class="content">

    <!-- ═══ 1. HEADER ═══ -->
    <div class="header">
      <div class="header-left">
        {{#if branding.logo_url}}
        <div class="company-logo">
          <img src="{{branding.logo_url}}" alt="{{branding.company_name}}">
        </div>
        {{else}}
        <div class="company-name">{{branding.company_name}}</div>
        {{/if}}
        {{#if branding.company_tagline}}
        <div class="company-tagline">{{branding.company_tagline}}</div>
        {{/if}}
      </div>
      <div class="header-right">
        <div class="invoice-badge">Avis d'&eacute;ch&eacute;ance</div>
        <div class="invoice-date">
          {{#if data.city}}{{data.city}}{{else}}Abidjan{{/if}}, le {{formatDate data.invoiceDate "DD/MM/YYYY"}}
        </div>
      </div>
    </div>

    <!-- ═══ 2. TENANT CARD ═══ -->
    <div class="tenant-card">
      <div class="tenant-card-title">Locataire</div>
      <div class="tenant-name">{{data.tenant.name}}</div>
      {{#if data.tenant.code}}
      <div class="tenant-code">Code : {{data.tenant.code}}</div>
      {{/if}}
      {{#if data.tenant.phone}}
      <div class="tenant-phone">Tel : {{data.tenant.phone}}</div>
      {{/if}}
    </div>

    <!-- ═══ 3. INVOICE META ═══ -->
    <div class="invoice-meta">
      <div class="title">Avis d'&Eacute;ch&eacute;ance</div>
      <div class="meta-pills">
        <span class="meta-pill">N&deg; <strong>{{data.invoiceNumber}}</strong></span>
        <span class="meta-pill">P&eacute;riode <strong>{{data.period}}</strong></span>
        <span class="meta-pill">&Eacute;ch&eacute;ance <strong>{{formatDate data.dueDate "DD/MM/YYYY"}}</strong></span>
      </div>
    </div>

    <!-- ═══ 4. PROPERTY DETAILS ═══ -->
    <table class="property-table">
      <tr>
        <td>Code propri&eacute;taire</td>
        <td>{{data.property.ownerCode}}</td>
      </tr>
      <tr>
        <td>Nature du bien</td>
        <td>{{data.property.type}}</td>
      </tr>
      <tr>
        <td>Situation g&eacute;ographique</td>
        <td>{{data.property.location}}</td>
      </tr>
      {{#if data.property.contractCode}}
      <tr>
        <td>Code contrat</td>
        <td>{{data.property.contractCode}}</td>
      </tr>
      {{/if}}
      <tr>
        <td>Date de prise d'effet</td>
        <td>{{formatDate data.property.startDate "DD/MM/YYYY"}}</td>
      </tr>
      <tr>
        <td>Dur&eacute;e du bail</td>
        <td>{{data.property.duration}}</td>
      </tr>
      <tr>
        <td>Loyer mensuel</td>
        <td>{{formatCurrency data.property.monthlyRent data.currency}}</td>
      </tr>
      {{#if data.property.charges}}
      <tr>
        <td>Charges mensuelles</td>
        <td>{{formatCurrency data.property.charges data.currency}}</td>
      </tr>
      {{/if}}
      <tr>
        <td>Mode de r&egrave;glement</td>
        <td>{{data.property.paymentMode}}</td>
      </tr>
    </table>

    <!-- ═══ 5. LINE ITEMS TABLE ═══ -->
    <table class="items-table">
      <thead>
        <tr>
          <th>Libell&eacute;</th>
          <th class="amount">Loyer</th>
          <th class="amount">Charges</th>
          <th class="amount">P&eacute;nalit&eacute;s</th>
          <th class="amount">Total</th>
        </tr>
      </thead>
      <tbody>
        {{#each data.items}}
        <tr>
          <td>{{this.label}}</td>
          <td class="amount">{{formatCurrency this.rent ../data.currency}}</td>
          <td class="amount">{{formatCurrency this.charges ../data.currency}}</td>
          <td class="amount">{{formatCurrency this.penalties ../data.currency}}</td>
          <td class="amount">{{formatCurrency this.total ../data.currency}}</td>
        </tr>
        {{/each}}
        <tr class="total-row">
          <td>Montant Total</td>
          <td class="amount">{{formatCurrency data.totalRent data.currency}}</td>
          <td class="amount">{{formatCurrency data.totalCharges data.currency}}</td>
          <td class="amount">{{formatCurrency data.totalPenalties data.currency}}</td>
          <td class="amount">{{formatCurrency data.total data.currency}}</td>
        </tr>
      </tbody>
    </table>

    <!-- ═══ 7. AMOUNT IN WORDS ═══ -->
    <div class="total-words">
      Arr&ecirc;t&eacute; la pr&eacute;sente facture &agrave; la somme de : <strong>{{data.totalInWords}}</strong>
    </div>

    <!-- ═══ 8. SIGNATURE AREA ═══ -->
    <div class="signature-area">
      <div class="sig-line-right"></div>
      <div class="sig-label">{{#if data.signatureTitle}}{{data.signatureTitle}}{{else}}Service Comptabilit&eacute;{{/if}}</div>
    </div>

    <!-- ═══ 9. PENALTY NOTICE ═══ -->
    {{#if data.penaltyRate}}
    <div class="penalty-notice">
      <strong>NB :</strong> Conform&eacute;ment aux dispositions de votre contrat de bail, tout retard de paiement
      au-del&agrave; de la date d'&eacute;ch&eacute;ance entra&icirc;nera l'application d'une p&eacute;nalit&eacute; de <strong>{{data.penaltyRate}}%</strong>
      du montant du loyer mensuel, soit <strong>{{formatCurrency data.penaltyAmount data.currency}}</strong> par mois de retard.
    </div>
    {{/if}}

  </div>

  <!-- ═══ 10. FOOTER ═══ -->
  <div class="footer">
    {{#if branding.footer_text}}<p>{{branding.footer_text}}</p>{{/if}}
    <p>{{branding.company_name}}</p>
    {{#if branding.company_address}}<p>Si&egrave;ge social : {{branding.company_address}}</p>{{/if}}
    {{#if branding.company_phone}}<p>Std : {{branding.company_phone}}</p>{{/if}}
    {{#if branding.company_website}}<p>{{branding.company_website}}</p>{{/if}}
  </div>

</body>
</html>

$rentnotice$,
       '', 1, true, true, true, now(), now(), '00000000-0000-0000-0000-000000000001'
WHERE NOT EXISTS (
  SELECT 1 FROM documents_management.templates
  WHERE tenant_id = '00000000-0000-0000-0000-000000000001'
    AND document_type = 'rent_notice' AND is_default = true
);
-- +goose StatementEnd
-- +goose StatementBegin
INSERT INTO documents_management.templates
  (id, tenant_id, name, document_type, description, html_template, css_content,
   version_number, is_default, is_active, is_system_template, created_at, updated_at, created_by)
SELECT 'f1a2b3c4-d5e6-4789-8abc-000000000002',
       '00000000-0000-0000-0000-000000000001',
       'Default Renter Account Statement Template',
       'renter_account_statement',
       'System default renter account-statement template — fallback so statement PDFs render for tenants that have not uploaded one.',
       $rastmt$
<!DOCTYPE html>
<html lang="fr">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Relev&eacute; de Compte Locataire &mdash; {{data.period}}</title>
  <style>
    @page {
      size: A4 portrait;
      margin: 0;
    }
    * { margin: 0; padding: 0; box-sizing: border-box; }
    body {
      font-family: 'Segoe UI', Roboto, Arial, sans-serif;
      font-size: 10px;
      line-height: 1.5;
      color: #2d3748;
      padding: 0;
      max-width: 210mm;
    }

    /* ── Top accent bar ── */
    .accent-bar {
      height: 5px;
      background: linear-gradient(90deg,
        {{#if branding.primary_color}}{{branding.primary_color}}{{else}}#2563eb{{/if}} 0%,
        {{#if branding.secondary_color}}{{branding.secondary_color}}{{else}}#7c3aed{{/if}} 100%
      );
    }

    /* ── Content wrapper ── */
    .content { padding: 20px 28px 16px 28px; }

    /* ── Header ── */
    .header {
      display: flex;
      justify-content: space-between;
      align-items: flex-start;
      margin-bottom: 14px;
    }
    .header-left { flex: 0 0 auto; }
    .company-logo img { max-height: 44px; max-width: 140px; display: block; }
    .company-name {
      font-size: 16px;
      font-weight: 700;
      color: {{#if branding.primary_color}}{{branding.primary_color}}{{else}}#2563eb{{/if}};
    }
    .company-tagline { font-size: 8px; color: #94a3b8; margin-top: 2px; }
    .header-right { text-align: right; }
    .statement-badge {
      display: inline-block;
      background: {{#if branding.primary_color}}{{branding.primary_color}}{{else}}#2563eb{{/if}};
      color: #fff;
      font-size: 8px;
      font-weight: 700;
      text-transform: uppercase;
      letter-spacing: 1.5px;
      padding: 4px 14px;
      border-radius: 3px;
    }
    .statement-period { font-size: 13px; font-weight: 700; color: #1e293b; margin-top: 5px; }
    .statement-date { font-size: 9px; color: #64748b; margin-top: 2px; }

    /* ── Divider ── */
    .divider { height: 1px; background: #e2e8f0; margin: 10px 0; }

    /* ── Info card ── */
    .info-card {
      display: flex;
      gap: 32px;
      background: #f8fafc;
      border: 1px solid #e2e8f0;
      border-radius: 6px;
      padding: 12px 18px;
      margin-bottom: 14px;
    }
    .info-group { flex: 1; }
    .info-group-title {
      font-size: 8px;
      font-weight: 700;
      text-transform: uppercase;
      letter-spacing: 1px;
      color: #94a3b8;
      margin-bottom: 6px;
    }
    .info-row {
      display: flex;
      justify-content: space-between;
      margin-bottom: 3px;
      font-size: 10px;
    }
    .info-label { color: #64748b; }
    .info-value { font-weight: 600; color: #1e293b; text-align: right; }
    .info-value-accent {
      font-weight: 700;
      color: {{#if branding.primary_color}}{{branding.primary_color}}{{else}}#2563eb{{/if}};
      text-align: right;
    }

    /* ── Section headings ── */
    .section-heading {
      font-size: 10px;
      font-weight: 700;
      text-transform: uppercase;
      letter-spacing: 0.8px;
      color: {{#if branding.primary_color}}{{branding.primary_color}}{{else}}#2563eb{{/if}};
      margin: 14px 0 8px 0;
      padding-bottom: 3px;
      border-bottom: 2px solid {{#if branding.primary_color}}{{branding.primary_color}}{{else}}#2563eb{{/if}};
      display: inline-block;
    }
    .section-heading-wrapper { margin: 14px 0 8px 0; }

    /* ── Ledger table ── */
    .ledger-table {
      width: 100%;
      border-collapse: separate;
      border-spacing: 0;
      margin-bottom: 10px;
      border-radius: 6px;
      overflow: hidden;
      border: 1px solid #e2e8f0;
    }
    .ledger-table th {
      background: #f1f5f9;
      padding: 5px 8px;
      text-align: left;
      border-bottom: 1px solid #e2e8f0;
      font-size: 7.5px;
      text-transform: uppercase;
      letter-spacing: 0.5px;
      font-weight: 600;
      color: #64748b;
      white-space: nowrap;
    }
    .ledger-table th.amount { text-align: right; }
    .ledger-table td {
      padding: 4px 8px;
      font-size: 9px;
      border-bottom: 1px solid #f1f5f9;
      color: #334155;
    }
    .ledger-table td.amount {
      text-align: right;
      font-variant-numeric: tabular-nums;
      white-space: nowrap;
    }
    .ledger-table td.ref { font-size: 8px; color: #64748b; white-space: nowrap; }
    .ledger-table tr:last-child td { border-bottom: none; }
    .ledger-table .dash { color: #cbd5e1; }
    .ledger-table .credit-amount { color: #065f46; font-weight: 600; }
    .ledger-table .opening-row td {
      background: #f8fafc;
      font-weight: 600;
      color: #475569;
      border-bottom: 1px solid #e2e8f0;
    }
    .ledger-table .total-row td {
      background: #f8fafc;
      font-weight: 700;
      font-size: 9.5px;
      color: #1e293b;
      border-top: 2px solid #e2e8f0;
    }
    .ledger-table .balance-col {
      font-weight: 600;
      color: #1e293b;
    }

    /* ── Summary card ── */
    .summary-card {
      background: #f8fafc;
      border: 1px solid #e2e8f0;
      border-radius: 6px;
      padding: 14px 18px;
      margin-bottom: 16px;
      max-width: 420px;
    }
    .summary-row {
      display: flex;
      justify-content: space-between;
      align-items: center;
      padding: 4px 0;
    }
    .summary-row + .summary-row { border-top: 1px solid #e2e8f0; }
    .summary-label { font-size: 10px; color: #64748b; }
    .summary-value {
      font-size: 10px;
      font-weight: 600;
      color: #1e293b;
      font-variant-numeric: tabular-nums;
    }
    .summary-balance-row {
      display: flex;
      justify-content: space-between;
      align-items: center;
      padding: 8px 0 0 0;
      margin-top: 4px;
      border-top: 2px solid {{#if branding.primary_color}}{{branding.primary_color}}{{else}}#2563eb{{/if}};
    }
    .summary-balance-label { font-size: 11px; font-weight: 700; color: #1e293b; }
    .summary-balance-amount {
      display: inline-block;
      background: {{#if branding.primary_color}}{{branding.primary_color}}{{else}}#2563eb{{/if}};
      color: #fff;
      font-size: 12px;
      font-weight: 700;
      padding: 3px 14px;
      border-radius: 3px;
      font-variant-numeric: tabular-nums;
    }

    /* ── Amount in words ── */
    .total-words {
      margin: 14px 0;
      padding: 10px 16px;
      background: #f8fafc;
      border-left: 3px solid {{#if branding.primary_color}}{{branding.primary_color}}{{else}}#2563eb{{/if}};
      border-radius: 0 6px 6px 0;
      font-size: 10px;
      color: #475569;
      max-width: 420px;
    }
    .total-words strong { color: #1e293b; }

    /* ── Signatures + stamp ── */
    .stamp-container { position: relative; }
    .stamp { position: absolute; right: 16px; top: -10px; opacity: 0.85; }
    .stamp img { width: 80px; height: 80px; object-fit: contain; }
    .signatures { display: flex; justify-content: flex-end; margin-top: 30px; }
    .sig-block { text-align: center; min-width: 150px; }
    .sig-label {
      font-size: 8px;
      font-weight: 600;
      text-transform: uppercase;
      letter-spacing: 0.8px;
      color: #94a3b8;
      margin-bottom: 4px;
    }
    .sig-line { width: 130px; height: 1px; background: #cbd5e1; margin: 36px auto 5px auto; }

    /* ── Footer ── */
    .footer {
      position: fixed;
      bottom: 0;
      left: 0;
      right: 0;
      padding: 6px 28px;
      border-top: 2px solid {{#if branding.primary_color}}{{branding.primary_color}}{{else}}#2563eb{{/if}};
      background: #f8fafc;
      font-size: 7px;
      color: #94a3b8;
      text-align: center;
      line-height: 1.7;
    }
    .footer p { margin: 1px 0; }

    @media print {
      body { padding: 0; }
      .summary-card { break-inside: avoid; }
      .total-words { break-inside: avoid; }
    }
  </style>
</head>
<body>

  <!-- Top accent bar -->
  <div class="accent-bar"></div>

  <div class="content">

    <!-- ═══ 1. HEADER ═══ -->
    <div class="header">
      <div class="header-left">
        {{#if branding.logo_url}}
        <div class="company-logo">
          <img src="{{branding.logo_url}}" alt="{{branding.company_name}}">
        </div>
        {{else}}
        <div class="company-name">{{branding.company_name}}</div>
        {{/if}}
        {{#if branding.company_tagline}}
        <div class="company-tagline">{{branding.company_tagline}}</div>
        {{/if}}
      </div>
      <div class="header-right">
        <div class="statement-badge">Relev&eacute; de Compte</div>
        <div class="statement-period">{{data.period}}</div>
        <div class="statement-date">
          {{#if data.city}}{{data.city}}{{else}}Abidjan{{/if}}, le {{data.statementDate}}
        </div>
      </div>
    </div>

    <div class="divider"></div>

    <!-- ═══ 2. RENTER / LEASE INFO CARD ═══ -->
    <div class="info-card">
      <div class="info-group">
        <div class="info-group-title">Locataire</div>
        <div class="info-row">
          <span class="info-label">Nom &amp; Pr&eacute;noms</span>
          <span class="info-value">{{data.renter.name}}</span>
        </div>
        {{#if data.renter.code}}
        <div class="info-row">
          <span class="info-label">Code locataire</span>
          <span class="info-value-accent">{{data.renter.code}}</span>
        </div>
        {{/if}}
        {{#if data.renter.phone}}
        <div class="info-row">
          <span class="info-label">T&eacute;l&eacute;phone</span>
          <span class="info-value">{{data.renter.phone}}</span>
        </div>
        {{/if}}
        {{#if data.renter.email}}
        <div class="info-row">
          <span class="info-label">Email</span>
          <span class="info-value">{{data.renter.email}}</span>
        </div>
        {{/if}}
      </div>
      <div class="info-group">
        <div class="info-group-title">Bien &amp; Bail</div>
        {{#if data.lease.propertyLocation}}
        <div class="info-row">
          <span class="info-label">Situation</span>
          <span class="info-value">{{data.lease.propertyLocation}}</span>
        </div>
        {{/if}}
        {{#if data.lease.propertyType}}
        <div class="info-row">
          <span class="info-label">Nature du bien</span>
          <span class="info-value">{{data.lease.propertyType}}</span>
        </div>
        {{/if}}
        {{#if data.lease.contractCode}}
        <div class="info-row">
          <span class="info-label">Code contrat</span>
          <span class="info-value">{{data.lease.contractCode}}</span>
        </div>
        {{/if}}
        {{#if data.lease.monthlyRent}}
        <div class="info-row">
          <span class="info-label">Loyer mensuel</span>
          <span class="info-value">{{formatCurrency data.lease.monthlyRent data.currency locale="fr"}}</span>
        </div>
        {{/if}}
        {{#if data.lease.startDate}}
        <div class="info-row">
          <span class="info-label">Prise d'effet</span>
          <span class="info-value">{{data.lease.startDate}}</span>
        </div>
        {{/if}}
      </div>
    </div>

    <!-- ═══ 3. ACCOUNT LEDGER ═══ -->
    <div class="section-heading-wrapper">
      <div class="section-heading">Mouvements du compte</div>
    </div>
    <table class="ledger-table">
      <thead>
        <tr>
          <th style="width:12%">Date</th>
          <th style="width:16%">Pi&egrave;ce</th>
          <th>Libell&eacute;</th>
          <th class="amount" style="width:14%">D&eacute;bit</th>
          <th class="amount" style="width:14%">Cr&eacute;dit</th>
          <th class="amount" style="width:16%">Solde</th>
        </tr>
      </thead>
      <tbody>
        <!-- Opening balance -->
        <tr class="opening-row">
          <td>{{#if data.openingDate}}{{data.openingDate}}{{else}}&mdash;{{/if}}</td>
          <td class="ref">&mdash;</td>
          <td>Report &agrave; nouveau (solde ant&eacute;rieur)</td>
          <td class="amount"><span class="dash">&mdash;</span></td>
          <td class="amount"><span class="dash">&mdash;</span></td>
          <td class="amount balance-col">{{formatNumber data.openingBalance 0 locale="fr"}}</td>
        </tr>

        {{#each data.transactions}}
        <tr>
          <td>{{this.date}}</td>
          <td class="ref">{{#if this.reference}}{{this.reference}}{{else}}<span class="dash">&mdash;</span>{{/if}}</td>
          <td>{{this.label}}</td>
          <td class="amount">
            {{#if this.debit}}
              {{formatNumber this.debit 0 locale="fr"}}
            {{else}}
              <span class="dash">&mdash;</span>
            {{/if}}
          </td>
          <td class="amount">
            {{#if this.credit}}
              <span class="credit-amount">{{formatNumber this.credit 0 locale="fr"}}</span>
            {{else}}
              <span class="dash">&mdash;</span>
            {{/if}}
          </td>
          <td class="amount balance-col">{{formatNumber this.balance 0 locale="fr"}}</td>
        </tr>
        {{/each}}

        <!-- Totals -->
        <tr class="total-row">
          <td colspan="3" style="text-align:right">Totaux</td>
          <td class="amount">{{formatNumber data.totalCharged 0 locale="fr"}}</td>
          <td class="amount">{{formatNumber data.totalPaid 0 locale="fr"}}</td>
          <td class="amount balance-col">{{formatNumber data.closingBalance 0 locale="fr"}}</td>
        </tr>
      </tbody>
    </table>

    <!-- ═══ 4. SUMMARY ═══ -->
    <div class="section-heading-wrapper">
      <div class="section-heading">R&eacute;capitulatif</div>
    </div>
    <div class="summary-card">
      <div class="summary-row">
        <span class="summary-label">Solde ant&eacute;rieur</span>
        <span class="summary-value">{{formatCurrency data.openingBalance data.currency locale="fr"}}</span>
      </div>
      <div class="summary-row">
        <span class="summary-label">Total factur&eacute; (loyers &amp; charges)</span>
        <span class="summary-value">{{formatCurrency data.totalCharged data.currency locale="fr"}}</span>
      </div>
      <div class="summary-row">
        <span class="summary-label">Total r&eacute;gl&eacute; (paiements &amp; avoirs)</span>
        <span class="summary-value">{{formatCurrency data.totalPaid data.currency locale="fr"}}</span>
      </div>
      <div class="summary-balance-row">
        <span class="summary-balance-label">
          Solde d&ucirc; au {{data.statementDate}}
        </span>
        <span class="summary-balance-amount">
          {{formatCurrency data.closingBalance data.currency locale="fr"}}
        </span>
      </div>
    </div>

    <!-- ═══ 5. AMOUNT IN WORDS ═══ -->
    {{#if data.closingBalanceInWords}}
    <div class="total-words">
      Solde d&ucirc; arr&ecirc;t&eacute; &agrave; la somme de : <strong>{{data.closingBalanceInWords}}</strong>
    </div>
    {{/if}}

    <!-- ═══ 6. SIGNATURE + STAMP ═══ -->
    <div class="stamp-container">
      {{#if branding.stamp_url}}
      <div class="stamp">
        <img src="{{branding.stamp_url}}" alt="{{branding.company_name}} &mdash; Cachet">
      </div>
      {{/if}}
      <div class="signatures">
        <div class="sig-block">
          <div class="sig-line"></div>
          <div class="sig-label">{{#if data.signatureTitle}}{{data.signatureTitle}}{{else}}Service Comptabilit&eacute;{{/if}}</div>
        </div>
      </div>
    </div>

  </div>

  <!-- ═══ 7. FOOTER ═══ -->
  <div class="footer">
    {{#if branding.footer_text}}<p>{{branding.footer_text}}</p>{{/if}}
    <p>{{branding.company_name}}</p>
    {{#if branding.company_address}}<p>Si&egrave;ge social : {{branding.company_address}}</p>{{/if}}
    {{#if branding.company_phone}}<p>Std : {{branding.company_phone}}</p>{{/if}}
    {{#if branding.company_website}}<p>{{branding.company_website}}</p>{{/if}}
  </div>

</body>
</html>

$rastmt$,
       '', 1, true, true, true, now(), now(), '00000000-0000-0000-0000-000000000001'
WHERE NOT EXISTS (
  SELECT 1 FROM documents_management.templates
  WHERE tenant_id = '00000000-0000-0000-0000-000000000001'
    AND document_type = 'renter_account_statement' AND is_default = true
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM documents_management.templates
WHERE id IN ('f1a2b3c4-d5e6-4789-8abc-000000000001',
             'f1a2b3c4-d5e6-4789-8abc-000000000002');
-- +goose StatementEnd
