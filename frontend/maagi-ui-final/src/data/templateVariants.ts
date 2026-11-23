/**
 * Template variants data
 * 50 templates total: 10 variants × 5 document types (invoice, receipt, lease, statement, notice)
 * Generated programmatically from existing default templates with CSS theme variations
 */

export interface TemplateVariant {
  id: string
  name: string
  category: string // Document type: invoice, receipt, lease, notice, statement
  template: string // Full HTML template
  description: string
  styleVariant?: string // Legacy theme identifier (for backward compatibility)
  industry?: string // Industry type: 'real-estate', 'retail', 'service', 'european', 'african', 'modern', 'corporate', etc.
  layout?: string // Layout type: 'single-column', 'two-column', 'sidebar', 'banner', 'grid', etc.
  previewImage?: string // Optional thumbnail URL
}

/** Relevé de compte – design aligned with Relv_proprietaire M. KOUAME.pdf: logo/company, full-width black title bar, property info box, Encaissements by location (Loyers/Recouvrements two-row header), Dépenses, Récapitulatif Général, Reversement de solde in light blue panel. */
const RELEVE_DE_COMPTE_STATEMENT_TEMPLATE = `<!DOCTYPE html>
<html>
<head>
  <meta charset="UTF-8">
  <style>
    @page { size: A4; margin: 15mm; }
    html, body { margin: 0; padding: 0; min-height: 100%; }
    body { font-family: Arial, Helvetica, sans-serif; font-size: 10pt; color: #333; line-height: 1.4; padding: 20px; box-sizing: border-box; overflow-x: hidden; }
    * { box-sizing: border-box; }
    .header { display: flex; justify-content: space-between; align-items: flex-start; margin-bottom: 20px; padding-bottom: 12px; border-bottom: 4px solid #000; }
    .logo { width: 120px; flex-shrink: 0; }
    .logo img { max-width: 100%; height: auto; display: block; }
    .header-right { text-align: right; font-size: 12px; }
    .header-right .company { font-weight: bold; color: #000; margin-bottom: 2px; }
    .header-right .tagline { color: #555; margin: 0; }
    .document-title { text-align: center; background-color: #000; color: #fff; padding: 14px 16px; font-size: 14pt; font-weight: bold; margin: 0 -20px 16px -20px; }
    .issue-date { text-align: center; font-size: 12pt; font-weight: bold; margin-bottom: 18px; color: #000; }
    .info-box { border: 1px solid #000; padding: 14px 16px; margin-bottom: 18px; }
    .info-box table { width: 100%; border-collapse: collapse; }
    .info-box tr { border-bottom: 1px solid #ddd; }
    .info-box tr:last-child { border-bottom: none; }
    .info-box td { padding: 6px 0; vertical-align: top; }
    .info-box td:first-child { font-weight: bold; width: 38%; color: #333; }
    .section-title { background-color: #000; color: #fff; padding: 8px 12px; font-weight: bold; font-size: 11pt; margin: 18px 0 6px 0; text-align: left; }
    .section-title.accent { background-color: #00a0e9; color: #fff; }
    .remittance-panel { background-color: #e6f4fc; border: 1px solid #00a0e9; margin-top: 0; padding: 0 0 12px 0; }
    .remittance-panel .section-title.accent { margin-top: 0; }
    .location-title { font-weight: bold; color: #000; margin: 14px 0 4px 0; font-size: 11pt; }
    table.data-table { width: 100%; border-collapse: collapse; margin-bottom: 14px; font-size: 10pt; border: 1px solid #000; }
    table.data-table th { border: 1px solid #000; padding: 6px 8px; font-weight: bold; background-color: #e8e8e8; }
    table.data-table th.col-group { background-color: #e0e0e0; text-align: center; }
    table.data-table td { border: 1px solid #000; padding: 6px 8px; }
    table.data-table .amount { text-align: right; }
    table.data-table .total-row td { background-color: #000; color: #fff; font-weight: bold; border-color: #000; }
    .summary-table { width: 100%; border-collapse: collapse; border: 2px solid #000; margin: 14px 0; font-size: 11pt; }
    .summary-table td { padding: 8px 12px; border-bottom: 1px solid #ddd; }
    .summary-table tr:last-child td { border-bottom: none; }
    .summary-table .label { font-weight: normal; color: #333; }
    .summary-table .value { text-align: right; font-weight: 600; }
    .summary-table .final-row td { background-color: #000; color: #fff; font-weight: bold; padding: 12px; font-size: 12pt; }
    .remittance-table { width: 100%; border-collapse: collapse; margin: 0 12px; font-size: 10pt; background: #fff; }
    .remittance-table td { padding: 6px 10px; border: 1px solid #b3d9f2; }
    .remittance-table td:first-child { font-weight: bold; width: 180px; background: #f0f9ff; }
    .remittance-table .amount { text-align: right; }
    .footer { margin-top: 28px; padding-top: 12px; text-align: center; font-size: 9pt; color: #666; border-top: 1px solid #999; }
  </style>
</head>
<body>
  <div class="header">
    <div class="logo">
      {{#if data.brand.logoUrl}}
      <img src="{{data.brand.logoUrl}}" alt="{{data.brand.companyName}}">
      {{else}}
      <div style="width:120px;min-height:56px;background:#e8f4fc;color:#0066cc;font-weight:bold;font-size:14px;display:flex;align-items:center;justify-content:center;padding:8px;">{{data.brand.companyName}}</div>
      {{/if}}
    </div>
    <div class="header-right">
      <div class="company">{{data.brand.companyName}}</div>
      <p class="tagline">Gestion Immobilière</p>
      <p class="tagline">{{data.brand.email}}</p>
    </div>
  </div>
  <div class="document-title">Relevé de compte mois de : {{data.period}}</div>
  <div class="issue-date">{{data.issue_date}}</div>
  <div class="info-box">
    <table>
      <tr><td>Référence du propriétaire</td><td>{{data.owner.code}}</td></tr>
      <tr><td>Commune</td><td>{{data.city}}</td></tr>
      <tr><td>Nature du bien</td><td>{{data.property_nature}}</td></tr>
      <tr><td>Nombre de locataire</td><td>{{data.tenant_count}}</td></tr>
    </table>
  </div>
  <div class="section-title">Encaissements</div>
  {{#each data.sites}}
  <div class="location-title">{{this.name}}</div>
  <table class="data-table">
    <thead>
      <tr>
        <th rowspan="2">#</th>
        <th rowspan="2">Nom &amp; prénoms</th>
        <th colspan="3" class="col-group">Loyers</th>
        <th colspan="4" class="col-group">Recouvrements</th>
      </tr>
      <tr>
        <th>Loyer Mensuel</th><th>Arriérés loyer</th><th>Loyer dû</th>
        <th>Montant recouvré</th><th>Mois recouvrés</th><th>Commission Agence</th><th>Montant Impayés</th>
      </tr>
    </thead>
    <tbody>
      {{#each this.tenants}}
      <tr>
        <td>{{this.number}}</td><td>{{this.name}}</td>
        <td class="amount">{{this.monthlyRent}}</td><td class="amount">{{this.arrears}}</td><td class="amount">{{this.rentDue}}</td>
        <td class="amount">{{this.amountRecovered}}</td><td>{{this.monthsRecovered}}</td><td class="amount">{{this.agencyCommission}}</td><td class="amount">{{this.unpaidAmount}}</td>
      </tr>
      {{/each}}
      <tr class="total-row">
        <td colspan="2">TOTAL</td>
        <td class="amount">{{this.totalMonthlyRent}}</td><td class="amount">{{this.totalArrears}}</td><td class="amount">{{this.totalRentDue}}</td>
        <td class="amount">{{this.totalRecovered}}</td><td>-</td><td class="amount">{{this.totalCommission}}</td><td class="amount">{{this.totalUnpaid}}</td>
      </tr>
    </tbody>
  </table>
  {{/each}}
  {{#if data.expenses.length}}
  <div class="section-title">Dépenses</div>
  <table class="data-table">
    <thead><tr><th>Date</th><th>Libellés</th><th class="amount">Montant</th></tr></thead>
    <tbody>
      {{#each data.expenses}}
      <tr><td>{{this.date}}</td><td>{{this.description}}</td><td class="amount">{{this.amount}}</td></tr>
      {{/each}}
      <tr class="total-row"><td colspan="2">Total</td><td class="amount">{{data.totalExpenses}}</td></tr>
    </tbody>
  </table>
  {{/if}}
  <div class="section-title">Récapitulatif Général</div>
  <table class="summary-table">
    <tr><td class="label">Solde antérieur à reverser</td><td class="value">{{data.previousBalance}}</td></tr>
    <tr><td class="label">Total loyers encaissés</td><td class="value">{{data.totalRentsCollected}}</td></tr>
    <tr><td class="label">Total cautions encaissées</td><td class="value">{{data.totalDeposits}}</td></tr>
    <tr><td class="label">Total dépenses</td><td class="value">{{data.totalExpenses}}</td></tr>
    <tr><td class="label">Total commission agence</td><td class="value">{{data.totalCommission}}</td></tr>
    <tr class="final-row"><td>Solde à reverser au {{data.issue_date}}</td><td class="value">{{data.balanceToRemit}}</td></tr>
  </table>
  <div class="remittance-panel">
    <div class="section-title accent">Reversement de solde</div>
    <table class="remittance-table">
      <tr><td>Mode</td><td>{{data.remittance.mode}}</td></tr>
      <tr><td>Montant</td><td class="amount">{{data.balanceToRemit}}</td></tr>
      <tr><td>Sur votre compte</td><td>{{data.remittance.bank_name}}</td></tr>
      <tr><td>Références</td><td>{{data.remittance.references}}</td></tr>
      <tr><td>Date de dépôt ODV</td><td>{{data.remittance.deposit_date}}</td></tr>
    </table>
  </div>
  <div class="footer">
    <p>Ce document est généré automatiquement par le système de gestion {{data.brand.companyName}}</p>
    {{#if data.brand.email}}<p>Pour toute question, contactez-nous à {{data.brand.email}}</p>{{/if}}
  </div>
</body>
</html>`

/** Statement variant 2: Modern clean – lighter header, rounded corners, teal accent, recap per site table */
const STATEMENT_MODERN_CLEAN_TEMPLATE = `<!DOCTYPE html>
<html>
<head>
  <meta charset="UTF-8">
  <style>
    @page { size: A4; margin: 15mm; }
    html, body { margin: 0; padding: 0; }
    body { font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; font-size: 10pt; color: #1a1a2e; line-height: 1.5; padding: 24px; }
    * { box-sizing: border-box; }
    .header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 24px; padding-bottom: 16px; border-bottom: 3px solid #3B82F6; }
    .logo img { max-width: 100px; height: auto; }
    .company-info { text-align: right; }
    .company-info .name { font-size: 16pt; font-weight: 700; color: #3B82F6; }
    .company-info .detail { font-size: 9pt; color: #64748b; }
    .title-bar { background: linear-gradient(135deg, #3B82F6, #60A5FA); color: #fff; padding: 16px 20px; border-radius: 8px; text-align: center; font-size: 14pt; font-weight: 700; margin-bottom: 20px; }
    .owner-card { background: #f0fdfa; border: 1px solid #99f6e4; border-radius: 8px; padding: 16px; margin-bottom: 20px; display: flex; gap: 32px; flex-wrap: wrap; }
    .owner-card .field { font-size: 9pt; }
    .owner-card .field-label { font-weight: 600; color: #3B82F6; text-transform: uppercase; font-size: 8pt; letter-spacing: 0.5px; }
    .section-head { font-size: 11pt; font-weight: 700; color: #3B82F6; border-bottom: 2px solid #3B82F6; padding-bottom: 4px; margin: 20px 0 10px 0; }
    .site-name { font-weight: 600; color: #1a1a2e; margin: 12px 0 6px 0; font-size: 10.5pt; }
    table.t { width: 100%; border-collapse: collapse; margin-bottom: 12px; font-size: 9.5pt; }
    table.t th { background: #f0fdfa; color: #3B82F6; padding: 7px 8px; text-align: left; font-weight: 600; border-bottom: 2px solid #99f6e4; }
    table.t td { padding: 6px 8px; border-bottom: 1px solid #e2e8f0; }
    table.t .amt { text-align: right; font-variant-numeric: tabular-nums; }
    table.t .tot td { background: #3B82F6; color: #fff; font-weight: 700; border: none; }
    .recap-box { background: #f8fafc; border: 1px solid #e2e8f0; border-radius: 8px; padding: 16px; margin: 16px 0; }
    .recap-box table { width: 100%; font-size: 10pt; }
    .recap-box td { padding: 6px 0; }
    .recap-box .lbl { color: #475569; }
    .recap-box .val { text-align: right; font-weight: 600; }
    .recap-box .final td { font-size: 12pt; font-weight: 700; color: #3B82F6; border-top: 2px solid #3B82F6; padding-top: 10px; }
    .remit { background: #f0fdfa; border: 1px solid #99f6e4; border-radius: 8px; padding: 14px; margin-top: 16px; }
    .remit h3 { color: #3B82F6; font-size: 10.5pt; margin: 0 0 8px 0; }
    .remit table td { padding: 4px 8px; font-size: 9.5pt; }
    .remit table td:first-child { font-weight: 600; color: #3B82F6; width: 160px; }
    .foot { text-align: center; font-size: 8pt; color: #94a3b8; margin-top: 24px; padding-top: 10px; border-top: 1px solid #e2e8f0; }
  </style>
</head>
<body>
  <div class="header">
    <div>
      {{#if data.brand.logoUrl}}<img src="{{data.brand.logoUrl}}" alt="{{data.brand.companyName}}" class="logo">{{else}}<div style="font-size:18pt;font-weight:700;color:#3B82F6;">{{data.brand.companyName}}</div>{{/if}}
    </div>
    <div class="company-info">
      <div class="name">{{data.brand.companyName}}</div>
      <div class="detail">{{data.brand.email}}</div>
    </div>
  </div>
  <div class="title-bar">Relevé de compte — {{data.period}} {{data.statementDate}}</div>
  <div class="owner-card">
    <div class="field"><div class="field-label">Propriétaire</div>{{data.owner.name}}</div>
    <div class="field"><div class="field-label">Réf.</div>{{data.owner.code}}</div>
    <div class="field"><div class="field-label">Ville</div>{{data.city}}</div>
    <div class="field"><div class="field-label">Biens</div>{{data.owner.propertyCount}}</div>
    <div class="field"><div class="field-label">Locataires</div>{{data.tenant_count}}</div>
  </div>
  <div class="section-head">Encaissements</div>
  {{#each data.sites}}
  <div class="site-name">{{this.name}}</div>
  <table class="t">
    <thead>
      <tr><th>#</th><th>Locataire</th><th class="amt">Loyer</th><th class="amt">Arriérés</th><th class="amt">Dû</th><th class="amt">Recouvré</th><th>Mois</th><th class="amt">Commission</th><th class="amt">Impayés</th></tr>
    </thead>
    <tbody>
      {{#each this.tenants}}
      <tr><td>{{this.number}}</td><td>{{this.name}}</td><td class="amt">{{this.monthlyRent}}</td><td class="amt">{{this.arrears}}</td><td class="amt">{{this.rentDue}}</td><td class="amt">{{this.amountRecovered}}</td><td>{{this.monthsRecovered}}</td><td class="amt">{{this.agencyCommission}}</td><td class="amt">{{this.unpaidAmount}}</td></tr>
      {{/each}}
      <tr class="tot"><td colspan="2">TOTAL</td><td class="amt">{{this.totalMonthlyRent}}</td><td class="amt">{{this.totalArrears}}</td><td class="amt">{{this.totalRentDue}}</td><td class="amt">{{this.totalRecovered}}</td><td>-</td><td class="amt">{{this.totalCommission}}</td><td class="amt">{{this.totalUnpaid}}</td></tr>
    </tbody>
  </table>
  {{/each}}
  {{#if data.expenses.length}}
  <div class="section-head">Dépenses</div>
  <table class="t">
    <thead><tr><th>Date</th><th>Libellé</th><th class="amt">Montant</th></tr></thead>
    <tbody>
      {{#each data.expenses}}<tr><td>{{this.date}}</td><td>{{this.description}}</td><td class="amt">{{this.amount}}</td></tr>{{/each}}
      <tr class="tot"><td colspan="2">Total</td><td class="amt">{{data.totalExpenses}}</td></tr>
    </tbody>
  </table>
  {{/if}}
  <div class="section-head">Récapitulatif</div>
  <div class="recap-box">
    <table>
      <tr><td class="lbl">Solde antérieur</td><td class="val">{{data.previousBalance}}</td></tr>
      <tr><td class="lbl">Total loyers encaissés</td><td class="val">{{data.totalRentsCollected}}</td></tr>
      <tr><td class="lbl">Total cautions</td><td class="val">{{data.totalDeposits}}</td></tr>
      <tr><td class="lbl">Total dépenses</td><td class="val">{{data.totalExpenses}}</td></tr>
      <tr><td class="lbl">Commission agence</td><td class="val">{{data.totalCommission}}</td></tr>
      <tr class="final"><td>Solde à reverser</td><td class="val">{{data.balanceToRemit}}</td></tr>
    </table>
  </div>
  <div class="remit">
    <h3>Reversement</h3>
    <table><tr><td>Mode</td><td>{{data.remittance.mode}}</td></tr><tr><td>Montant</td><td>{{data.balanceToRemit}}</td></tr><tr><td>Banque</td><td>{{data.remittance.bank_name}}</td></tr><tr><td>Références</td><td>{{data.remittance.references}}</td></tr><tr><td>Date dépôt</td><td>{{data.remittance.deposit_date}}</td></tr></table>
  </div>
  <div class="foot">Document généré par {{data.brand.companyName}} {{#if data.brand.email}}· {{data.brand.email}}{{/if}}</div>
</body>
</html>`

/** Statement variant 3: Compact summary – single recap table with per-site rows, no per-tenant detail. Ideal for multi-property owners. */
const STATEMENT_COMPACT_SUMMARY_TEMPLATE = `<!DOCTYPE html>
<html>
<head>
  <meta charset="UTF-8">
  <style>
    @page { size: A4; margin: 15mm; }
    body { font-family: Arial, sans-serif; font-size: 10pt; color: #222; padding: 20px; }
    * { box-sizing: border-box; }
    .hdr { display: flex; justify-content: space-between; align-items: flex-start; border-bottom: 2px solid #1e3a5f; padding-bottom: 12px; margin-bottom: 16px; }
    .hdr img { max-width: 90px; }
    .hdr .co { text-align: right; }
    .hdr .co .nm { font-size: 14pt; font-weight: 700; color: #1e3a5f; }
    .hdr .co .sub { font-size: 9pt; color: #666; }
    .title { background: #1e3a5f; color: #fff; text-align: center; padding: 12px; font-size: 13pt; font-weight: 700; margin-bottom: 16px; }
    .meta { display: flex; gap: 20px; flex-wrap: wrap; margin-bottom: 16px; font-size: 9.5pt; }
    .meta .item { background: #f1f5f9; padding: 8px 12px; border-radius: 4px; }
    .meta .item strong { color: #1e3a5f; }
    table.main { width: 100%; border-collapse: collapse; margin-bottom: 16px; }
    table.main th { background: #1e3a5f; color: #fff; padding: 8px; text-align: left; font-size: 9pt; text-transform: uppercase; }
    table.main td { padding: 7px 8px; border-bottom: 1px solid #e2e8f0; font-size: 9.5pt; }
    table.main .amt { text-align: right; font-variant-numeric: tabular-nums; }
    table.main tfoot td { background: #f1f5f9; font-weight: 700; border-top: 2px solid #1e3a5f; }
    .balance { background: #f8fafc; border: 2px solid #1e3a5f; padding: 16px; margin: 16px 0; }
    .balance table { width: 100%; font-size: 10.5pt; }
    .balance td { padding: 5px 0; }
    .balance .lbl { color: #475569; }
    .balance .val { text-align: right; font-weight: 600; }
    .balance .total td { font-size: 13pt; font-weight: 700; color: #1e3a5f; border-top: 2px solid #1e3a5f; padding-top: 10px; }
    .remit-box { background: #eef2ff; border: 1px solid #818cf8; padding: 12px; margin-top: 12px; font-size: 9.5pt; }
    .remit-box strong { color: #1e3a5f; }
    .ft { text-align: center; font-size: 8pt; color: #94a3b8; margin-top: 20px; border-top: 1px solid #e2e8f0; padding-top: 8px; }
  </style>
</head>
<body>
  <div class="hdr">
    <div>{{#if data.brand.logoUrl}}<img src="{{data.brand.logoUrl}}" alt="">{{else}}<div style="font-size:16pt;font-weight:700;color:#1e3a5f;">{{data.brand.companyName}}</div>{{/if}}</div>
    <div class="co"><div class="nm">{{data.brand.companyName}}</div><div class="sub">{{data.brand.email}}</div></div>
  </div>
  <div class="title">Relevé de compte — {{data.period}}</div>
  <div class="meta">
    <div class="item"><strong>Propriétaire :</strong> {{data.owner.name}} ({{data.owner.code}})</div>
    <div class="item"><strong>Ville :</strong> {{data.city}}</div>
    <div class="item"><strong>Date :</strong> {{data.issue_date}}</div>
    <div class="item"><strong>Biens :</strong> {{data.owner.propertyCount}}</div>
  </div>
  <table class="main">
    <thead><tr><th>Site</th><th class="amt">Loyers mensuels</th><th class="amt">Recouvré</th><th class="amt">Caution</th><th class="amt">Total encaissé</th><th class="amt">Impayés</th></tr></thead>
    <tbody>
      {{#each data.recap}}
      <tr><td>{{this.site}}</td><td class="amt">{{this.monthlyRents}}</td><td class="amt">{{this.rentsRecovered}}</td><td class="amt">{{this.deposit}}</td><td class="amt">{{this.totalCollected}}</td><td class="amt">{{this.totalUnpaid}}</td></tr>
      {{/each}}
    </tbody>
    <tfoot>
      <tr><td>TOTAL</td><td class="amt">{{data.recapTotalMonthlyRents}}</td><td class="amt">{{data.recapTotalRecovered}}</td><td class="amt">{{data.recapTotalDeposit}}</td><td class="amt">{{data.recapTotalCollected}}</td><td class="amt">{{data.recapTotalUnpaid}}</td></tr>
    </tfoot>
  </table>
  <div class="balance">
    <table>
      <tr><td class="lbl">Solde antérieur</td><td class="val">{{data.previousBalance}}</td></tr>
      <tr><td class="lbl">Total encaissements</td><td class="val">{{data.recapTotalCollected}}</td></tr>
      <tr><td class="lbl">Total dépenses</td><td class="val">{{data.totalExpenses}}</td></tr>
      <tr><td class="lbl">Commission agence</td><td class="val">{{data.totalCommission}}</td></tr>
      <tr class="total"><td>Solde à reverser</td><td class="val">{{data.balanceToRemit}}</td></tr>
    </table>
  </div>
  <div class="remit-box">
    <strong>Reversement :</strong> {{data.remittance.mode}} · Banque : {{data.remittance.bank_name}} · Réf : {{data.remittance.references}} · Montant : {{data.balanceToRemit}} · Date : {{data.remittance.deposit_date}}
  </div>
  <div class="ft">{{data.brand.companyName}} {{#if data.brand.email}}· {{data.brand.email}}{{/if}}</div>
</body>
</html>`

/** Statement variant 4: Two-column sidebar – owner info in a left sidebar, financial details on the right. Warm orange accent. */
const STATEMENT_SIDEBAR_TEMPLATE = `<!DOCTYPE html>
<html>
<head>
  <meta charset="UTF-8">
  <style>
    @page { size: A4; margin: 12mm; }
    body { font-family: 'Segoe UI', Tahoma, sans-serif; font-size: 10pt; color: #333; margin: 0; padding: 0; }
    * { box-sizing: border-box; }
    .page { display: flex; min-height: 100vh; }
    .sidebar { width: 220px; background: #1e293b; color: #f1f5f9; padding: 24px 16px; flex-shrink: 0; }
    .sidebar .logo { margin-bottom: 20px; text-align: center; }
    .sidebar .logo img { max-width: 80px; }
    .sidebar h2 { font-size: 11pt; color: #f97316; margin: 0 0 16px 0; text-transform: uppercase; letter-spacing: 1px; font-weight: 600; }
    .sidebar .info { font-size: 9pt; margin-bottom: 10px; line-height: 1.6; }
    .sidebar .info .lbl { color: #94a3b8; font-size: 8pt; text-transform: uppercase; letter-spacing: 0.5px; }
    .sidebar .divider { border-top: 1px solid #334155; margin: 16px 0; }
    .sidebar .balance-block { background: #f97316; color: #fff; padding: 12px; border-radius: 6px; text-align: center; margin-top: 16px; }
    .sidebar .balance-block .amount { font-size: 16pt; font-weight: 700; }
    .sidebar .balance-block .label { font-size: 8pt; text-transform: uppercase; letter-spacing: 1px; }
    .main { flex: 1; padding: 24px; }
    .main .title { font-size: 14pt; font-weight: 700; color: #1e293b; margin-bottom: 4px; }
    .main .subtitle { font-size: 10pt; color: #64748b; margin-bottom: 20px; }
    .section { margin-bottom: 18px; }
    .section h3 { font-size: 10.5pt; font-weight: 700; color: #f97316; margin: 0 0 8px 0; padding-bottom: 4px; border-bottom: 2px solid #fed7aa; }
    table.dt { width: 100%; border-collapse: collapse; font-size: 9pt; margin-bottom: 10px; }
    table.dt th { background: #fff7ed; color: #9a3412; padding: 6px 8px; text-align: left; font-weight: 600; font-size: 8.5pt; text-transform: uppercase; }
    table.dt td { padding: 5px 8px; border-bottom: 1px solid #f1f5f9; }
    table.dt .amt { text-align: right; font-variant-numeric: tabular-nums; }
    table.dt .tot td { background: #1e293b; color: #fff; font-weight: 600; }
    .recap-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 8px; margin-bottom: 12px; }
    .recap-grid .card { background: #f8fafc; border: 1px solid #e2e8f0; border-radius: 6px; padding: 10px; }
    .recap-grid .card .val { font-size: 12pt; font-weight: 700; color: #1e293b; }
    .recap-grid .card .lbl { font-size: 8pt; color: #64748b; text-transform: uppercase; }
    .remit-row { background: #fff7ed; border: 1px solid #fed7aa; border-radius: 6px; padding: 10px 14px; font-size: 9pt; margin-top: 12px; }
    .ft { font-size: 8pt; color: #94a3b8; text-align: center; margin-top: 16px; }
  </style>
</head>
<body>
  <div class="page">
    <div class="sidebar">
      <div class="logo">
        {{#if data.brand.logoUrl}}<img src="{{data.brand.logoUrl}}" alt="">{{else}}<div style="font-size:14pt;font-weight:700;color:#f97316;">{{data.brand.companyName}}</div>{{/if}}
      </div>
      <h2>Propriétaire</h2>
      <div class="info"><div class="lbl">Nom</div>{{data.owner.name}}</div>
      <div class="info"><div class="lbl">Réf.</div>{{data.owner.code}}</div>
      <div class="info"><div class="lbl">Tél.</div>{{data.owner.phone}}</div>
      <div class="info"><div class="lbl">Email</div>{{data.owner.email}}</div>
      <div class="divider"></div>
      <div class="info"><div class="lbl">Ville</div>{{data.city}}</div>
      <div class="info"><div class="lbl">Biens</div>{{data.owner.propertyCount}}</div>
      <div class="info"><div class="lbl">Locataires</div>{{data.tenant_count}}</div>
      <div class="balance-block">
        <div class="label">Solde à reverser</div>
        <div class="amount">{{data.balanceToRemit}}</div>
      </div>
    </div>
    <div class="main">
      <div class="title">Relevé de compte — {{data.period}}</div>
      <div class="subtitle">Émis le {{data.issue_date}} · {{data.city}}</div>
      {{#each data.sites}}
      <div class="section">
        <h3>{{this.name}}</h3>
        <table class="dt">
          <thead><tr><th>#</th><th>Locataire</th><th class="amt">Loyer</th><th class="amt">Dû</th><th class="amt">Recouvré</th><th class="amt">Commission</th><th class="amt">Impayés</th></tr></thead>
          <tbody>
            {{#each this.tenants}}
            <tr><td>{{this.number}}</td><td>{{this.name}}</td><td class="amt">{{this.monthlyRent}}</td><td class="amt">{{this.rentDue}}</td><td class="amt">{{this.amountRecovered}}</td><td class="amt">{{this.agencyCommission}}</td><td class="amt">{{this.unpaidAmount}}</td></tr>
            {{/each}}
            <tr class="tot"><td colspan="2">Total</td><td class="amt">{{this.totalMonthlyRent}}</td><td class="amt">{{this.totalRentDue}}</td><td class="amt">{{this.totalRecovered}}</td><td class="amt">{{this.totalCommission}}</td><td class="amt">{{this.totalUnpaid}}</td></tr>
          </tbody>
        </table>
      </div>
      {{/each}}
      <div class="section">
        <h3>Récapitulatif</h3>
        <div class="recap-grid">
          <div class="card"><div class="val">{{data.previousBalance}}</div><div class="lbl">Solde antérieur</div></div>
          <div class="card"><div class="val">{{data.totalRentsCollected}}</div><div class="lbl">Loyers encaissés</div></div>
          <div class="card"><div class="val">{{data.totalCommission}}</div><div class="lbl">Commission agence</div></div>
          <div class="card"><div class="val">{{data.totalExpenses}}</div><div class="lbl">Dépenses</div></div>
        </div>
      </div>
      <div class="remit-row">
        <strong>Reversement :</strong> {{data.remittance.mode}} · Banque : {{data.remittance.bank_name}} · Réf : {{data.remittance.references}} · Date : {{data.remittance.deposit_date}}
      </div>
      <div class="ft">{{data.brand.companyName}} {{#if data.brand.email}}· {{data.brand.email}}{{/if}}</div>
    </div>
  </div>
</body>
</html>`

/** Statement variant 5: Formal bordered – traditional bordered design with serif headings, dark blue theme, suitable for formal correspondence */
const STATEMENT_FORMAL_TEMPLATE = `<!DOCTYPE html>
<html>
<head>
  <meta charset="UTF-8">
  <style>
    @page { size: A4; margin: 18mm; }
    body { font-family: 'Times New Roman', Georgia, serif; font-size: 10.5pt; color: #1a1a1a; padding: 0; margin: 0; }
    * { box-sizing: border-box; }
    .border-frame { border: 3px double #1e3a5f; padding: 20px; min-height: calc(100vh - 36mm); }
    .header { text-align: center; margin-bottom: 20px; }
    .header img { max-width: 80px; margin-bottom: 8px; }
    .header .company { font-size: 16pt; font-weight: 700; color: #1e3a5f; letter-spacing: 2px; text-transform: uppercase; }
    .header .tagline { font-size: 9pt; color: #64748b; font-style: italic; }
    .header hr { border: none; border-top: 2px solid #1e3a5f; margin: 12px 40px; }
    .doc-title { text-align: center; font-size: 14pt; font-weight: 700; color: #1e3a5f; margin: 16px 0 6px 0; text-transform: uppercase; letter-spacing: 3px; }
    .doc-subtitle { text-align: center; font-size: 11pt; color: #475569; margin-bottom: 18px; }
    .info-grid { display: flex; justify-content: space-between; margin-bottom: 18px; font-size: 9.5pt; }
    .info-grid .col { width: 48%; }
    .info-grid .row { display: flex; justify-content: space-between; padding: 4px 0; border-bottom: 1px dotted #cbd5e1; }
    .info-grid .row .k { font-weight: 600; color: #1e3a5f; }
    .sec-title { font-size: 11pt; font-weight: 700; color: #1e3a5f; border-bottom: 1px solid #1e3a5f; padding-bottom: 3px; margin: 18px 0 8px 0; text-transform: uppercase; letter-spacing: 1px; }
    .site-label { font-weight: 700; font-size: 10pt; margin: 10px 0 4px 0; color: #334155; }
    table.formal { width: 100%; border-collapse: collapse; margin-bottom: 10px; font-size: 9.5pt; }
    table.formal th { background: #1e3a5f; color: #fff; padding: 6px 8px; font-weight: 600; text-align: left; }
    table.formal td { padding: 5px 8px; border: 1px solid #cbd5e1; }
    table.formal .amt { text-align: right; font-variant-numeric: tabular-nums; }
    table.formal .total-r td { background: #f1f5f9; font-weight: 700; }
    .summary-block { border: 2px solid #1e3a5f; margin: 16px 0; }
    .summary-block table { width: 100%; font-size: 10.5pt; border-collapse: collapse; }
    .summary-block td { padding: 7px 12px; border-bottom: 1px solid #e2e8f0; }
    .summary-block .lbl { color: #475569; }
    .summary-block .val { text-align: right; font-weight: 600; }
    .summary-block .grand td { background: #1e3a5f; color: #fff; font-size: 12pt; font-weight: 700; }
    .remit-section { margin-top: 14px; font-size: 9.5pt; }
    .remit-section table { width: 100%; }
    .remit-section td { padding: 4px 8px; }
    .remit-section td:first-child { font-weight: 600; color: #1e3a5f; width: 150px; }
    .footer-formal { text-align: center; font-size: 8pt; color: #94a3b8; margin-top: 20px; font-style: italic; }
  </style>
</head>
<body>
  <div class="border-frame">
    <div class="header">
      {{#if data.brand.logoUrl}}<img src="{{data.brand.logoUrl}}" alt="">{{/if}}
      <div class="company">{{data.brand.companyName}}</div>
      <div class="tagline">Gestion Immobilière</div>
      <hr>
    </div>
    <div class="doc-title">Relevé de compte</div>
    <div class="doc-subtitle">Période : {{data.period}} — Émis le {{data.issue_date}}</div>
    <div class="info-grid">
      <div class="col">
        <div class="row"><span class="k">Propriétaire</span><span>{{data.owner.name}}</span></div>
        <div class="row"><span class="k">Référence</span><span>{{data.owner.code}}</span></div>
        <div class="row"><span class="k">Téléphone</span><span>{{data.owner.phone}}</span></div>
      </div>
      <div class="col">
        <div class="row"><span class="k">Email</span><span>{{data.owner.email}}</span></div>
        <div class="row"><span class="k">Ville</span><span>{{data.city}}</span></div>
        <div class="row"><span class="k">Biens / Locataires</span><span>{{data.owner.propertyCount}} / {{data.tenant_count}}</span></div>
      </div>
    </div>
    <div class="sec-title">Encaissements</div>
    {{#each data.sites}}
    <div class="site-label">{{this.name}}</div>
    <table class="formal">
      <thead><tr><th>#</th><th>Locataire</th><th class="amt">Loyer</th><th class="amt">Arriérés</th><th class="amt">Dû</th><th class="amt">Recouvré</th><th>Mois</th><th class="amt">Commission</th><th class="amt">Impayés</th></tr></thead>
      <tbody>
        {{#each this.tenants}}
        <tr><td>{{this.number}}</td><td>{{this.name}}</td><td class="amt">{{this.monthlyRent}}</td><td class="amt">{{this.arrears}}</td><td class="amt">{{this.rentDue}}</td><td class="amt">{{this.amountRecovered}}</td><td>{{this.monthsRecovered}}</td><td class="amt">{{this.agencyCommission}}</td><td class="amt">{{this.unpaidAmount}}</td></tr>
        {{/each}}
        <tr class="total-r"><td colspan="2">TOTAL</td><td class="amt">{{this.totalMonthlyRent}}</td><td class="amt">{{this.totalArrears}}</td><td class="amt">{{this.totalRentDue}}</td><td class="amt">{{this.totalRecovered}}</td><td>-</td><td class="amt">{{this.totalCommission}}</td><td class="amt">{{this.totalUnpaid}}</td></tr>
      </tbody>
    </table>
    {{/each}}
    {{#if data.expenses.length}}
    <div class="sec-title">Dépenses</div>
    <table class="formal">
      <thead><tr><th>Date</th><th>Libellé</th><th class="amt">Montant</th></tr></thead>
      <tbody>
        {{#each data.expenses}}<tr><td>{{this.date}}</td><td>{{this.description}}</td><td class="amt">{{this.amount}}</td></tr>{{/each}}
        <tr class="total-r"><td colspan="2">Total</td><td class="amt">{{data.totalExpenses}}</td></tr>
      </tbody>
    </table>
    {{/if}}
    <div class="sec-title">Récapitulatif Général</div>
    <div class="summary-block">
      <table>
        <tr><td class="lbl">Solde antérieur à reverser</td><td class="val">{{data.previousBalance}}</td></tr>
        <tr><td class="lbl">Total loyers encaissés</td><td class="val">{{data.totalRentsCollected}}</td></tr>
        <tr><td class="lbl">Total cautions encaissées</td><td class="val">{{data.totalDeposits}}</td></tr>
        <tr><td class="lbl">Total dépenses</td><td class="val">{{data.totalExpenses}}</td></tr>
        <tr><td class="lbl">Commission agence</td><td class="val">{{data.totalCommission}}</td></tr>
        <tr class="grand"><td>Solde à reverser au {{data.issue_date}}</td><td class="val">{{data.balanceToRemit}}</td></tr>
      </table>
    </div>
    <div class="sec-title">Reversement</div>
    <div class="remit-section">
      <table>
        <tr><td>Mode</td><td>{{data.remittance.mode}}</td></tr>
        <tr><td>Montant</td><td>{{data.balanceToRemit}}</td></tr>
        <tr><td>Banque</td><td>{{data.remittance.bank_name}}</td></tr>
        <tr><td>Références</td><td>{{data.remittance.references}}</td></tr>
        <tr><td>Date de dépôt</td><td>{{data.remittance.deposit_date}}</td></tr>
      </table>
    </div>
    <div class="footer-formal">{{data.brand.companyName}} {{#if data.brand.email}}· {{data.brand.email}}{{/if}}</div>
  </div>
</body>
</html>`

/** Facture (AGIRE-style) – rental invoice: FACTURE title, correspondent (left) and recipient (right) boxes, Objet, Descriptif table, Désignation/Qté/PU/Montant, Montant Net à Payer, SOLDÉE stamp, NB notes, Service Recouvrement, footer.
 * Left box = "Correspondant" (agency contact): use data.correspondent.name/phone/email when provided; else fallback to branding.company_name and branding.phone.
 * Right box = recipient (renter): data.renter or data.customer (name, phone, email). Uses branding.* and data.* (invoice, renter/customer, property, items). */
const FACTURE_AGIRE_INVOICE_TEMPLATE = `<!DOCTYPE html>
<html lang="fr">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>FACTURE {{data.invoiceNumber}}</title>
  <style>
    * { margin: 0; padding: 0; box-sizing: border-box; }
    body { font-family: Arial, Helvetica, sans-serif; font-size: 11px; line-height: 1.5; color: #333; padding: 24px; }
    .header { display: flex; justify-content: space-between; align-items: flex-start; margin-bottom: 20px; }
    .header-left { flex: 1; max-width: 50%; }
    .company-logo img { max-height: 56px; max-width: 160px; display: block; }
    .company-name { font-size: 18px; font-weight: bold; color: #1e3a5f; margin-top: 6px; }
    .correspondent-box { border: 1px solid #000; padding: 10px 12px; margin-top: 12px; max-width: 320px; }
    .correspondent-box .title { font-size: 10px; font-weight: bold; text-transform: uppercase; color: #555; margin-bottom: 8px; border-bottom: 1px solid #ddd; padding-bottom: 4px; }
    .correspondent-box .name { font-weight: bold; margin-bottom: 4px; }
    .correspondent-box .line { margin: 2px 0; }
    .header-right { text-align: right; }
    .doc-title { font-size: 22px; font-weight: bold; color: #1e3a5f; margin-bottom: 8px; }
    .date-city { color: #555; margin-bottom: 12px; }
    .recipient-box { border: 1px solid #000; padding: 10px 12px; text-align: left; max-width: 280px; margin-left: auto; }
    .recipient-box .name { font-weight: bold; margin-bottom: 4px; }
    .recipient-box .line { margin: 2px 0; }
    .objet { font-weight: bold; margin: 18px 0 10px 0; }
    .descriptif-table { width: 100%; border-collapse: collapse; border: 1px solid #000; margin-bottom: 20px; }
    .descriptif-table td { padding: 6px 10px; border: 1px solid #000; vertical-align: top; }
    .descriptif-table td:first-child { font-weight: bold; width: 32%; background: #f5f5f5; }
    .financial-table { width: 100%; border-collapse: collapse; margin-bottom: 16px; }
    .financial-table th { background: #e0e0e0; padding: 8px 10px; text-align: left; border: 1px solid #000; font-size: 10px; }
    .financial-table th.qte, .financial-table th.pu, .financial-table th.montant { text-align: right; }
    .financial-table td { padding: 6px 10px; border: 1px solid #000; }
    .financial-table td.qte, .financial-table td.pu, .financial-table td.montant { text-align: right; }
    .financial-table .total-row td { background: #e0e0e0; font-weight: bold; padding: 10px; }
    .financial-table .total-row .montant { text-align: right; }
    .total-words { margin: 14px 0; font-style: italic; color: #333; }
    .stamp-soldee { margin: 16px 0; padding: 8px 0; }
    .stamp-soldee .text { font-size: 24px; font-weight: bold; color: #c00; transform: rotate(-12deg); display: inline-block; border: 3px solid #c00; padding: 8px 24px; letter-spacing: 2px; }
    .notes-nb { margin: 14px 0; font-size: 10px; color: #555; }
    .notes-nb p { margin: 4px 0; }
    .service-recouvrement { margin-top: 16px; font-size: 11px; }
    .footer { margin-top: 28px; padding-top: 12px; border-top: 1px solid #ccc; font-size: 9px; color: #666; text-align: center; }
    .footer p { margin: 3px 0; }
    @media print { body { padding: 16px; } }
  </style>
</head>
<body>
  <div class="header">
    <div class="header-left">      <div class="company-logo"><img src="{{data.brand.logo_url}}" alt="{{data.brand.company_name}}"></div>
      <div class="company-name">{{data.brand.company_name}}</div>
      <div class="correspondent-box">
        <div class="title">Correspondant</div>
        {{#if data.correspondent.name}}
        <div class="name">{{data.correspondent.name}}</div>
        {{#if data.correspondent.phone}}<div class="line">Tél: {{data.correspondent.phone}}</div>{{/if}}
        {{#if data.correspondent.email}}<div class="line">Email: {{data.correspondent.email}}</div>{{/if}}
        {{else}}
        <div class="name">{{data.brand.company_name}}</div>
        {{#if data.brand.phone}}<div class="line">Tél: {{data.brand.phone}}</div>{{/if}}
        {{#if data.brand.email}}<div class="line">Email: {{data.brand.email}}</div>{{/if}}
        {{/if}}
      </div>
    </div>
    <div class="header-right">
      <div class="doc-title">FACTURE</div>
      <div class="date-city">{{#if branding.city}}{{branding.city}}{{else}}Abidjan{{/if}} le, {{formatDate data.invoiceDate "DD MMMM YYYY"}}</div>
      <div class="recipient-box">
        <div class="name">{{#if data.renter.name}}{{data.renter.name}}{{else}}{{data.customer.name}}{{/if}}</div>
        {{#if data.renter.phone}}<div class="line">Tél: {{data.renter.phone}}</div>{{else}}{{#if data.customer.phone}}<div class="line">Tél: {{data.customer.phone}}</div>{{/if}}{{/if}}
        {{#if data.renter.email}}<div class="line">Email: {{data.renter.email}}</div>{{else}}{{#if data.customer.email}}<div class="line">Email: {{data.customer.email}}</div>{{/if}}{{/if}}
      </div>
    </div>
  </div>
  <div class="objet">Objet : Location {{#if data.property}}{{data.property.address}}{{#if data.property.unit}} {{data.property.unit}}{{/if}}{{else}}Appartement{{/if}}</div>
  <table class="descriptif-table">
    <tr><td>Situation géographique</td><td>{{#if data.property}}{{data.property.address}}{{#if data.property.city}}, {{data.property.city}}{{/if}}{{else}}—{{/if}}</td></tr>
    <tr><td>Nature du bien</td><td>{{#if data.property.type}}{{data.property.type}}{{else}}Appartement{{/if}}</td></tr>
    <tr><td>Nombre de pièces</td><td>{{#if data.property.rooms}}{{data.property.rooms}}{{else}}—{{/if}}</td></tr>
    <tr><td>Type de bail</td><td>Habitation</td></tr>
    <tr><td>Durée du bail</td><td>1 an(s)</td></tr>
    <tr><td>Date de prise d'effet</td><td>{{formatDate data.invoiceDate "DD MMM YYYY"}}</td></tr>
    <tr><td>Loyer mensuel</td><td>{{#if data.items}}{{#each data.items}}{{#if @first}}{{formatCurrency this.unitPrice ../data.currency}}{{/if}}{{/each}}{{else}}—{{/if}}</td></tr>
    <tr><td>Modalité de paiement</td><td>Mensuel</td></tr>
  </table>
  <table class="financial-table">
    <thead>
      <tr>
        <th>Désignation</th>
        <th class="qte">Qté/Taux</th>
        <th class="pu">PU</th>
        <th class="montant">Montant</th>
      </tr>
    </thead>
    <tbody>
      {{#each data.items}}
      <tr>
        <td>{{this.name}}</td>
        <td class="qte">{{#if this.quantity}}{{this.quantity}}{{else}}—{{/if}}</td>
        <td class="pu">{{#if this.unitPrice}}{{formatCurrency this.unitPrice ../data.currency}}{{else}}—{{/if}}</td>
        <td class="montant">{{formatCurrency this.totalAmount ../data.currency}}</td>
      </tr>
      {{/each}}
      <tr class="total-row">
        <td colspan="3">Montant Net à Payer</td>
        <td class="montant">{{formatCurrency data.total data.currency}}</td>
      </tr>
    </tbody>
  </table>
  <div class="total-words">Arrêté la présente facture à la somme de : {{formatCurrency data.total data.currency}}</div>
  {{#if data.isPaid}}
  <div class="stamp-soldee"><span class="text">SOLDÉE</span></div>
  {{/if}}
  <div class="notes-nb">
    <p>NB : En cas de désistement, les frais de dossiers et les honoraires d'Agence ne sont pas remboursés.</p>
    <p>Les autres frais de location seront remboursés après relocation du bien.</p>
  </div>
  <div class="service-recouvrement">Service Recouvrement</div>
  <div class="footer">
    {{#if data.brand.footer_text}}<p>{{data.brand.footer_text}}</p>{{/if}}
    <p>{{data.brand.company_name}}</p>
    {{#if data.brand.company_address}}<p>Siège social : {{data.brand.company_address}}</p>{{/if}}
    {{#if branding.city}}<p>{{branding.city}}{{#if branding.zip_code}} {{branding.zip_code}}{{/if}}</p>{{/if}}
    {{#if data.brand.phone}}<p>Std: {{data.brand.phone}}</p>{{/if}}
    {{#if data.brand.email}}<p>{{data.brand.email}}</p>{{/if}}
    {{#if data.brand.company_website}}<p>Site Web: {{data.brand.company_website}}</p>{{/if}}
  </div>
</body>
</html>`

/** Invoice variant 2: Modern Blue — navy header bar, tenant card, property details table,
 *  items table with Rent/Charges/Penalties/Total, summary totals, total in words, signature area.
 *  Uses branding.* (not data.brand.*) and data.* field names matching the working FRESH INVOICE pattern. */
const INVOICE_MODERN_BLUE_TEMPLATE = `<style>
  @import url('https://fonts.googleapis.com/css2?family=Inter:wght@400;600;700&display=swap');
  body { font-family: 'Inter', -apple-system, BlinkMacSystemFont, sans-serif; color: #1a1a1a; line-height: 1.5; margin: 0; padding: 0; background: #fff; font-size: 12px; }
  .banner { background: #1e3a5f; color: #fff; padding: 28px 40px; display: flex; justify-content: space-between; align-items: flex-start; }
  .banner .logo img { max-height: 48px; margin-bottom: 6px; }
  .banner .company { font-size: 18px; font-weight: 700; letter-spacing: -0.3px; }
  .banner .contact { font-size: 10px; opacity: 0.8; margin-top: 4px; }
  .banner-right { text-align: right; }
  .banner-right .title { font-size: 26px; font-weight: 800; letter-spacing: 1px; }
  .banner-right .meta { font-size: 11px; opacity: 0.85; margin-top: 3px; }
  .content { padding: 30px 40px; }
  .tenant-box { background: #f9fafb; padding: 20px; border-radius: 8px; border: 1px solid #edf2f7; margin-bottom: 28px; max-width: 50%; }
  .tenant-box .label { font-size: 10px; text-transform: uppercase; letter-spacing: 1px; color: #718096; margin-bottom: 4px; }
  .tenant-box .name { font-size: 16px; font-weight: 700; color: #1a202c; }
  .tenant-box .line { font-size: 11px; color: #4a5568; margin-top: 2px; }
  .invoice-meta { margin-bottom: 28px; }
  .invoice-meta .doc-title { font-size: 22px; font-weight: 700; color: #1a1a1a; margin-bottom: 6px; }
  .invoice-meta .ref { color: #4a5568; font-weight: 500; margin-bottom: 2px; font-size: 12px; }
  .property-table { width: 100%; border-collapse: collapse; margin-bottom: 28px; }
  .property-table td { padding: 8px 0; border-bottom: 1px solid #f0f0f0; font-size: 12px; }
  .property-table td:first-child { color: #718096; width: 30%; }
  .property-table td:last-child { font-weight: 600; text-align: right; }
  .currency-note { font-size: 10px; color: #718096; text-align: right; margin-bottom: 8px; }
  .items-table { width: 100%; border-collapse: collapse; margin-bottom: 20px; }
  .items-table th { background: #1e3a5f; color: #fff; text-align: left; padding: 12px 15px; font-weight: 600; font-size: 11px; }
  .items-table th.amount { text-align: right; }
  .items-table td { padding: 12px 15px; border-bottom: 1px solid #edf2f7; font-size: 12px; }
  .items-table td.amount { text-align: right; font-variant-numeric: tabular-nums; }
  .total-row { background: #f8fafc; font-weight: 700; }
  .total-row td { border-bottom: 2px solid #1e3a5f; color: #1e3a5f; font-size: 13px; }
  .total-words { margin: 20px 0; padding: 15px; border-left: 4px solid #1e3a5f; background: #f1f5f9; font-style: italic; font-size: 11px; }
  .signature-area { margin-top: 40px; text-align: right; }
  .signature-area .sig-title { font-weight: 700; margin-bottom: 50px; }
  .penalty-notice { margin-top: 28px; font-size: 11px; color: #e53e3e; background: #fff5f5; padding: 10px; border-radius: 4px; }
  .footer { margin-top: 50px; padding-top: 16px; border-top: 1px solid #edf2f7; text-align: center; color: #a0aec0; font-size: 10px; }
  .footer p { margin: 2px 0; }
  @media print { .banner { -webkit-print-color-adjust: exact; print-color-adjust: exact; } }
</style>
<body>
  <div class="banner">
    <div>
      {{#if branding.logo_url}}<div class="logo"><img src="{{branding.logo_url}}" alt="{{branding.company_name}}"></div>{{/if}}
      <div class="company">{{branding.company_name}}</div>
      {{#if branding.company_phone}}<div class="contact">{{branding.company_phone}}{{#if branding.company_email}} · {{branding.company_email}}{{/if}}</div>{{/if}}
    </div>
    <div class="banner-right">
      <div class="title">FACTURE</div>
      <div class="meta">N° {{data.invoiceNumber}}</div>
      {{#if data.period}}<div class="meta">{{data.period}}</div>{{/if}}
    </div>
  </div>
  <div class="content">
    <div class="tenant-box">
      <div class="label">Code locataire: {{data.tenant.code}}</div>
      <div class="name">{{data.tenant.name}}</div>
      {{#if data.tenant.phone}}<div class="line">Tél: {{data.tenant.phone}}</div>{{/if}}
    </div>
    <div class="invoice-meta">
      <div class="doc-title">Avis d'Échéance / Facture de Loyer</div>
      <div class="ref">N°: {{data.invoiceNumber}}</div>
      <div class="ref">Période: {{data.period}}</div>
      <div class="ref">Échéance: {{data.dueDateShort}}</div>
    </div>
    <table class="property-table">
      <tr><td>Code propriétaire</td><td>{{data.property.ownerCode}}</td></tr>
      <tr><td>Type de bien</td><td>{{data.property.type}}</td></tr>
      <tr><td>Localisation</td><td>{{data.property.location}}</td></tr>
      {{#if data.property.contractCode}}<tr><td>Réf. contrat</td><td>{{data.property.contractCode}}</td></tr>{{/if}}
      {{#if data.property.startDateShort}}<tr><td>Date d'effet</td><td>{{data.property.startDateShort}}</td></tr>{{/if}}
      {{#if data.property.duration}}<tr><td>Durée du bail</td><td>{{data.property.duration}}</td></tr>{{/if}}
      <tr><td>Loyer mensuel</td><td>{{data.monthlyRentNum}}{{#if data.currencyLabel}} {{data.currencyLabel}}{{/if}}</td></tr>
      {{#if data.property.charges}}<tr><td>Charges</td><td>{{data.property.charges}}{{#if data.currencyLabel}} {{data.currencyLabel}}{{/if}}</td></tr>{{/if}}
      {{#if data.property.paymentMode}}<tr><td>Mode de paiement</td><td>{{data.property.paymentMode}}</td></tr>{{/if}}
    </table>
    {{#if data.currencyLabel}}<p class="currency-note">Montants en {{data.currencyLabel}}</p>{{/if}}
    <table class="items-table">
      <thead><tr><th>Désignation</th><th class="amount">Loyer</th><th class="amount">Charges</th><th class="amount">Pénalités</th><th class="amount">Total</th></tr></thead>
      <tbody>
        {{#each data.items}}
        <tr>
          <td>{{this.label}}</td>
          <td class="amount">{{this.rentNum}}</td>
          <td class="amount">{{this.chargesNum}}</td>
          <td class="amount">{{this.penaltiesNum}}</td>
          <td class="amount">{{this.totalNum}}</td>
        </tr>
        {{/each}}
        <tr class="total-row">
          <td>Montant Total Dû</td>
          <td class="amount">{{data.totalRentNum}}</td>
          <td class="amount">{{data.totalChargesNum}}</td>
          <td class="amount">{{data.totalPenaltiesNum}}</td>
          <td class="amount">{{data.totalNum}}</td>
        </tr>
      </tbody>
    </table>
    {{#if data.totalInWords}}<div class="total-words">Arrêté la présente facture à la somme de : <strong>{{data.totalInWords}}</strong></div>{{/if}}
    <div class="signature-area">
      <div class="sig-title">{{#if data.signatureTitle}}{{data.signatureTitle}}{{else}}Service Comptabilité{{/if}}</div>
      <div>[ Signature & Cachet ]</div>
    </div>
    {{#if data.penaltyRate}}<div class="penalty-notice"><p><strong>NB :</strong> Conformément au bail, tout paiement reçu après l'échéance entraîne une pénalité de <strong>{{data.penaltyRate}}%</strong> du loyer mensuel, soit <strong>{{data.penaltyAmountNum}}{{#if data.currencyLabel}} {{data.currencyLabel}}{{/if}}</strong> par mois de retard.</p></div>{{/if}}
    <div class="footer">
      {{#if branding.footer_text}}<p>{{branding.footer_text}}</p>{{/if}}
      <p><strong>{{branding.company_name}}</strong></p>
      {{#if branding.company_address}}<p>{{branding.company_address}}</p>{{/if}}
      {{#if branding.company_phone}}<p>Tél: {{branding.company_phone}}</p>{{/if}}
      {{#if branding.company_website}}<p>{{branding.company_website}}</p>{{/if}}
    </div>
  </div>
</body>`

/** Invoice variant 3: Minimal Clean — lightweight, no header background, fine borders,
 *  compact property row, items table, right-aligned totals. Same field names for compatibility. */
const INVOICE_MINIMAL_TEMPLATE = `<style>
  @import url('https://fonts.googleapis.com/css2?family=Inter:wght@400;600;700&display=swap');
  body { font-family: 'Inter', -apple-system, BlinkMacSystemFont, sans-serif; color: #1a1a1a; line-height: 1.5; margin: 0; padding: 40px; background: #fff; font-size: 12px; }
  .header { display: flex; justify-content: space-between; align-items: flex-start; margin-bottom: 36px; padding-bottom: 18px; border-bottom: 2px solid #e2e8f0; }
  .company-logo img { max-height: 44px; margin-bottom: 6px; }
  .company-name { font-size: 18px; font-weight: 700; color: #1a202c; letter-spacing: -0.3px; }
  .company-address { font-size: 10px; color: #a0aec0; margin-top: 4px; max-width: 240px; }
  .header-right { text-align: right; }
  .header-right .label { font-size: 10px; font-weight: 600; text-transform: uppercase; letter-spacing: 1px; color: #718096; }
  .header-right .value { font-size: 12px; color: #1a202c; font-weight: 600; }
  .header-right .row { margin: 3px 0; }
  .parties { display: flex; gap: 40px; margin-bottom: 24px; }
  .party { flex: 1; }
  .party .title { font-size: 9px; font-weight: 700; text-transform: uppercase; letter-spacing: 1px; color: #718096; margin-bottom: 6px; padding-bottom: 4px; border-bottom: 1px solid #e2e8f0; }
  .party .name { font-size: 14px; font-weight: 700; color: #1a202c; }
  .party .info { font-size: 11px; color: #4a5568; margin: 2px 0; }
  .property-strip { display: flex; flex-wrap: wrap; gap: 20px; padding: 14px 18px; background: #f7fafc; border: 1px solid #e2e8f0; border-radius: 6px; margin-bottom: 24px; }
  .property-strip .item .lbl { font-size: 9px; font-weight: 600; text-transform: uppercase; letter-spacing: 0.5px; color: #a0aec0; }
  .property-strip .item .val { font-size: 11px; font-weight: 600; color: #2d3748; }
  .currency-note { font-size: 10px; color: #718096; text-align: right; margin-bottom: 6px; }
  .items-table { width: 100%; border-collapse: collapse; margin-bottom: 16px; }
  .items-table th { font-size: 10px; font-weight: 700; text-transform: uppercase; letter-spacing: 0.5px; color: #4a5568; padding: 10px 14px; border-bottom: 2px solid #cbd5e0; text-align: left; }
  .items-table th.amount { text-align: right; }
  .items-table td { padding: 10px 14px; border-bottom: 1px solid #edf2f7; font-size: 11px; }
  .items-table td.amount { text-align: right; font-variant-numeric: tabular-nums; }
  .total-row { font-weight: 700; }
  .total-row td { border-top: 2px solid #2d3748; border-bottom: none; color: #1a202c; font-size: 12px; padding-top: 12px; }
  .total-words { margin: 18px 0; font-style: italic; font-size: 11px; color: #718096; }
  .signature-area { margin-top: 40px; text-align: right; }
  .signature-area .sig-title { font-weight: 700; margin-bottom: 50px; }
  .penalty-notice { margin-top: 24px; font-size: 11px; color: #e53e3e; background: #fff5f5; padding: 10px; border-radius: 4px; }
  .notes { margin-top: 20px; font-size: 10px; color: #a0aec0; padding-top: 14px; border-top: 1px solid #edf2f7; }
  .notes p { margin: 3px 0; }
  .footer { margin-top: 40px; padding-top: 14px; border-top: 1px solid #edf2f7; text-align: center; font-size: 9px; color: #cbd5e0; }
  .footer p { margin: 2px 0; }
  @media print { body { padding: 24px; } }
</style>
<body>
  <div class="header">
    <div>
      {{#if branding.logo_url}}<div class="company-logo"><img src="{{branding.logo_url}}" alt="{{branding.company_name}}"></div>{{/if}}
      <div class="company-name">{{branding.company_name}}</div>
      {{#if branding.company_address}}<div class="company-address">{{branding.company_address}}</div>{{/if}}
    </div>
    <div class="header-right">
      <div class="row"><span class="label">Facture N°</span></div>
      <div class="row"><span class="value">{{data.invoiceNumber}}</span></div>
      <div class="row" style="margin-top:6px;"><span class="label">Date</span></div>
      <div class="row"><span class="value">{{data.invoiceDateShort}}</span></div>
      <div class="row" style="margin-top:6px;"><span class="label">Échéance</span></div>
      <div class="row"><span class="value">{{data.dueDateShort}}</span></div>
      {{#if data.period}}<div class="row" style="margin-top:6px;"><span class="label">Période</span></div><div class="row"><span class="value">{{data.period}}</span></div>{{/if}}
    </div>
  </div>
  <div class="parties">
    <div class="party">
      <div class="title">Émetteur</div>
      <div class="name">{{branding.company_name}}</div>
      {{#if branding.company_phone}}<div class="info">{{branding.company_phone}}</div>{{/if}}
      {{#if branding.company_email}}<div class="info">{{branding.company_email}}</div>{{/if}}
    </div>
    <div class="party">
      <div class="title">Locataire</div>
      <div class="name">{{data.tenant.name}}</div>
      {{#if data.tenant.code}}<div class="info">Code: {{data.tenant.code}}</div>{{/if}}
      {{#if data.tenant.phone}}<div class="info">{{data.tenant.phone}}</div>{{/if}}
    </div>
  </div>
  <div class="property-strip">
    {{#if data.property.location}}<div class="item"><div class="lbl">Bien</div><div class="val">{{data.property.location}}</div></div>{{/if}}
    {{#if data.property.type}}<div class="item"><div class="lbl">Type</div><div class="val">{{data.property.type}}</div></div>{{/if}}
    {{#if data.property.monthlyRent}}<div class="item"><div class="lbl">Loyer</div><div class="val">{{data.monthlyRentNum}}{{#if data.currencyLabel}} {{data.currencyLabel}}{{/if}}</div></div>{{/if}}
    {{#if data.property.paymentMode}}<div class="item"><div class="lbl">Paiement</div><div class="val">{{data.property.paymentMode}}</div></div>{{/if}}
  </div>
  {{#if data.currencyLabel}}<p class="currency-note">Montants en {{data.currencyLabel}}</p>{{/if}}
  <table class="items-table">
    <thead><tr><th>Désignation</th><th class="amount">Loyer</th><th class="amount">Charges</th><th class="amount">Pénalités</th><th class="amount">Total</th></tr></thead>
    <tbody>
      {{#each data.items}}
      <tr>
        <td>{{this.label}}</td>
        <td class="amount">{{this.rentNum}}</td>
        <td class="amount">{{this.chargesNum}}</td>
        <td class="amount">{{this.penaltiesNum}}</td>
        <td class="amount">{{this.totalNum}}</td>
      </tr>
      {{/each}}
      <tr class="total-row">
        <td>Net à Payer</td>
        <td class="amount">{{data.totalRentNum}}</td>
        <td class="amount">{{data.totalChargesNum}}</td>
        <td class="amount">{{data.totalPenaltiesNum}}</td>
        <td class="amount">{{data.totalNum}}</td>
      </tr>
    </tbody>
  </table>
  {{#if data.totalInWords}}<div class="total-words">Arrêté à la somme de : <strong>{{data.totalInWords}}</strong></div>{{/if}}
  <div class="signature-area">
    <div class="sig-title">{{#if data.signatureTitle}}{{data.signatureTitle}}{{else}}Service Comptabilité{{/if}}</div>
    <div>[ Signature & Cachet ]</div>
  </div>
  {{#if data.penaltyRate}}<div class="penalty-notice"><p><strong>NB :</strong> Tout paiement reçu après l'échéance entraîne une pénalité de <strong>{{data.penaltyRate}}%</strong> du loyer, soit <strong>{{data.penaltyAmountNum}}{{#if data.currencyLabel}} {{data.currencyLabel}}{{/if}}</strong> par mois de retard.</p></div>{{/if}}
  <div class="notes">
    {{#if data.notes}}<p>{{data.notes}}</p>{{/if}}
    <p>NB : En cas de désistement, les frais de dossiers et honoraires d'Agence ne sont pas remboursés.</p>
  </div>
  <div class="footer">
    {{#if branding.footer_text}}<p>{{branding.footer_text}}</p>{{/if}}
    <p><strong>{{branding.company_name}}</strong></p>
    {{#if branding.company_address}}<p>{{branding.company_address}}</p>{{/if}}
    {{#if branding.company_phone}}<p>{{branding.company_phone}}</p>{{/if}}
    {{#if branding.company_website}}<p>{{branding.company_website}}</p>{{/if}}
  </div>
</body>`

/**
 * Quittance de Loyer (AGIRE-style) – rent receipt: QUITTANCE DE LOYER n°, date, tenant/property boxes,
 * Période Appel / Montant Appel / Loyer mensuel / Charges, payment table (Loyer/Charges/Total),
 * Montant Total réglé (in words), Mode de règlement, Reste à payer, Agent, Service Recouvrement stamp, footer.
 *
 * Dynamic fields to fill when generating receipts (data.* and branding.*):
 * - data.receiptNumber (e.g. QL016868-25)
 * - data.issueDate (date of receipt)
 * - data.tenant.name, data.tenant.address (optional)
 * - data.property.situation (e.g. Cocody / 2 Plateaux Vallon)
 * - data.property.descriptif (e.g. Appartement 4 pièce(s))
 * - data.callPeriod (e.g. Septembre 2025)
 * - data.callAmount (Montant Appel – total due for period)
 * - data.monthlyRent (Loyer mensuel)
 * - data.charges (Charges locatives)
 * - data.paymentTable.periodLabel (e.g. Octobre-2025)
 * - data.paymentTable.rent, data.paymentTable.charges, data.paymentTable.total
 * - data.amountInWords (Montant total réglé en lettres)
 * - data.paymentMethod (e.g. Especes, Virement)
 * - data.amountRemaining (Reste à payer, typically 0)
 * - data.currency (e.g. XOF)
 * - data.agentName (Agent signature name)
 * - branding.* (logo_url, company_name, address, phone, email, website, footer_text)
 */
const QUITTANCE_AGIRE_RECEIPT_TEMPLATE = `<!DOCTYPE html>
<html lang="fr">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>QUITTANCE DE LOYER {{data.receiptNumber}}</title>
  <style>
    * { margin: 0; padding: 0; box-sizing: border-box; }
    body { font-family: Arial, Helvetica, sans-serif; font-size: 11px; line-height: 1.5; color: #333; padding: 24px; }
    .header { display: flex; justify-content: space-between; align-items: flex-start; margin-bottom: 16px; }
    .company-logo img { max-height: 56px; max-width: 160px; display: block; }
    .header-center { text-align: center; flex: 1; }
    .doc-title { font-size: 18px; font-weight: bold; color: #1e3a5f; margin-bottom: 4px; }
    .doc-date { color: #555; font-size: 12px; }
    .two-cols { display: flex; gap: 20px; margin-bottom: 18px; flex-wrap: wrap; }
    .box { border: 1px solid #000; padding: 12px 14px; flex: 1; min-width: 200px; }
    .box .title { font-size: 10px; font-weight: bold; text-transform: uppercase; color: #555; margin-bottom: 8px; border-bottom: 1px solid #ddd; padding-bottom: 4px; }
    .box .line { margin: 4px 0; }
    .payment-table { width: 100%; border-collapse: collapse; margin-bottom: 16px; border: 1px solid #000; }
    .payment-table th, .payment-table td { padding: 8px 10px; border: 1px solid #000; text-align: left; }
    .payment-table th:last-child, .payment-table td:last-child { text-align: right; }
    .payment-table th { background: #e0e0e0; font-size: 10px; }
    .total-paid { margin: 12px 0; font-style: italic; }
    .payment-method { margin: 8px 0; }
    .rest-to-pay { background: #e8e8e8; padding: 10px 12px; margin: 12px 0; font-weight: bold; }
    .signatures { display: flex; justify-content: space-between; margin-top: 24px; padding-top: 16px; border-top: 1px solid #ccc; }
    .signatures .agent { font-size: 11px; }
    .signatures .stamp { width: 80px; height: 80px; border: 2px solid #1e3a5f; border-radius: 50%; display: flex; align-items: center; justify-content: center; font-size: 9px; text-align: center; color: #1e3a5f; }
    .footer { margin-top: 28px; padding-top: 12px; border-top: 1px solid #ccc; font-size: 9px; color: #666; text-align: center; }
    .footer p { margin: 3px 0; }
    @media print { body { padding: 16px; } }
  </style>
</head>
<body>
  <div class="header">
    <div>
      {{#if branding.logo_url}}
      <div class="company-logo"><img src="{{data.brand.logo_url}}" alt="{{data.brand.company_name}}"></div>
      {{else}}
      <div style="font-size: 18px; font-weight: bold; color: #1e3a5f;">{{data.brand.company_name}}</div>
      {{/if}}
    </div>
    <div class="header-center">
      <div class="doc-title">QUITTANCE DE LOYER n° {{data.receiptNumber}}</div>
      <div class="doc-date">Du {{formatDate data.issueDate "DD MMMM YYYY"}}</div>
    </div>
    <div></div>
  </div>
  <div class="two-cols">
    <div class="box">
      <div class="title">Locataire</div>
      <div class="line"><strong>{{#if data.tenant.name}}{{data.tenant.name}}{{else}}—{{/if}}</strong></div>
      <div class="line"><strong>Situation</strong> {{#if data.property.situation}}{{data.property.situation}}{{else}}—{{/if}}</div>
      <div class="line"><strong>Descriptif</strong> {{#if data.property.descriptif}}{{data.property.descriptif}}{{else}}—{{/if}}</div>
    </div>
    <div class="box">
      <div class="title">Période Appel &amp; Montants</div>
      <div class="line"><strong>Période Appel</strong> {{#if data.callPeriod}}{{data.callPeriod}}{{else}}—{{/if}}</div>
      <div class="line"><strong>Montant Appel</strong> {{formatCurrency data.callAmount data.currency}}</div>
      <div class="line">Loyer mensuel {{formatCurrency data.monthlyRent data.currency}}</div>
      <div class="line">Charges locatives {{formatCurrency data.charges data.currency}}</div>
    </div>
  </div>
  <div class="two-cols">
    <div class="box" style="flex: 0 0 auto;">
      <div class="title">Détail paiement {{#if data.paymentTable.periodLabel}}({{data.paymentTable.periodLabel}}){{/if}}</div>
      <table class="payment-table">
        <thead>
          <tr><th>Désignation</th><th>Montant</th></tr>
        </thead>
        <tbody>
          <tr><td>LOYER</td><td>{{formatCurrency data.paymentTable.rent data.currency}}</td></tr>
          <tr><td>CHARGES</td><td>{{formatCurrency data.paymentTable.charges data.currency}}</td></tr>
          <tr><td><strong>TOTAL</strong></td><td><strong>{{formatCurrency data.paymentTable.total data.currency}}</strong></td></tr>
        </tbody>
      </table>
    </div>
  </div>
  <div class="total-paid"><strong>Montant Total réglé</strong> {{#if data.amountInWords}}{{data.amountInWords}}{{else}}{{formatCurrency data.callAmount data.currency}}{{/if}}</div>
  <div class="payment-method"><strong>Mode de règlement</strong> {{#if data.paymentMethod}}{{data.paymentMethod}}{{else}}—{{/if}}</div>
  <div class="rest-to-pay"><strong>Reste à payer</strong> {{formatCurrency data.amountRemaining data.currency}}</div>
  <div class="signatures">
    <div class="agent">{{#if data.agentName}}{{data.agentName}}{{else}}Agent{{/if}}</div>
    <div class="stamp">{{#if branding.company_name}}{{data.brand.company_name}}{{else}}Direction{{/if}}<br>Direction</div>
    <div class="agent">Locataire</div>
  </div>
  <div class="footer">
    {{#if data.brand.footer_text}}<p>{{data.brand.footer_text}}</p>{{/if}}
    <p>{{data.brand.company_name}}</p>
    {{#if data.brand.company_address}}<p>{{data.brand.company_address}}</p>{{/if}}
    {{#if data.brand.phone}}<p>Std: {{data.brand.phone}}</p>{{/if}}
    {{#if data.brand.email}}<p>{{data.brand.email}}</p>{{/if}}
    {{#if data.brand.company_website}}<p>Site Web: {{data.brand.company_website}}</p>{{/if}}
  </div>
</body>
</html>`

/**
 * Apply CSS theme to template HTML
 * Now supports 10 distinct themes per document type
 */
function applyCssTheme(templateHtml: string, theme: string): string {
  if (!templateHtml) return templateHtml

  // Extract existing CSS
  const styleMatch = templateHtml.match(/<style[^>]*>([\s\S]*?)<\/style>/i)
  if (!styleMatch) return templateHtml

  let css = styleMatch[1]

  // Define 10 distinct theme CSS overrides
  const themeOverrides: Record<string, Record<string, string>> = {
    'professional-modern': {
      body: `
        font-family: 'Inter', 'Segoe UI', 'Roboto', sans-serif;
        color: #1a1a1a;
        font-size: 13px;
        line-height: 1.6;
      `,
      h1: `
        color: #60A5FA;
        font-weight: 600;
        letter-spacing: -0.5px;
      `,
      border: '1px solid #e5e7eb',
      'border-bottom': '2px solid #60A5FA',
      background: '#f8fafc',
      'table-header-bg': '#60A5FA',
      'table-header-color': '#ffffff',
    },
    'classic-formal': {
      body: `
        font-family: 'Georgia', 'Times New Roman', serif;
        color: #000000;
        font-size: 12px;
        line-height: 1.5;
      `,
      h1: `
        color: #000000;
        font-weight: 700;
        text-transform: uppercase;
        letter-spacing: 2px;
      `,
      border: '2px solid #000000',
      'border-bottom': '3px solid #000000',
      background: '#ffffff',
      'table-header-bg': '#333333',
      'table-header-color': '#ffffff',
    },
    'minimal-simple': {
      body: `
        font-family: 'Helvetica Neue', 'Arial', sans-serif;
        color: #333333;
        font-size: 11px;
        line-height: 1.4;
      `,
      h1: `
        color: #333333;
        font-weight: 500;
        letter-spacing: 0;
      `,
      border: '1px solid #cccccc',
      'border-bottom': '1px solid #cccccc',
      background: '#ffffff',
      'table-header-bg': '#f5f5f5',
      'table-header-color': '#333333',
    },
    'bold-statement': {
      body: `
        font-family: 'Arial Black', 'Arial', sans-serif;
        color: #000000;
        font-size: 12px;
        line-height: 1.5;
      `,
      h1: `
        color: #dc2626;
        font-weight: 900;
        letter-spacing: 1px;
        text-transform: uppercase;
      `,
      border: '3px solid #dc2626',
      'border-bottom': '4px solid #dc2626',
      background: '#ffffff',
      'table-header-bg': '#dc2626',
      'table-header-color': '#ffffff',
    },
    'elegant-premium': {
      body: `
        font-family: 'Playfair Display', 'Georgia', serif;
        color: #1a1a1a;
        font-size: 12px;
        line-height: 1.7;
      `,
      h1: `
        color: #d4af37;
        font-weight: 700;
        letter-spacing: 1px;
      `,
      border: '2px solid #d4af37',
      'border-bottom': '3px solid #d4af37',
      background: '#faf9f6',
      'table-header-bg': '#d4af37',
      'table-header-color': '#1a1a1a',
    },
    'quick-service': {
      body: `
        font-family: 'Arial', sans-serif;
        color: #2d3748;
        font-size: 11px;
        line-height: 1.4;
      `,
      h1: `
        color: #2d3748;
        font-weight: 700;
        letter-spacing: 0.5px;
      `,
      border: '1px solid #cbd5e0',
      'border-bottom': '2px solid #4299e1',
      background: '#ffffff',
      'table-header-bg': '#4299e1',
      'table-header-color': '#ffffff',
    },
    'detailed-itemized': {
      body: `
        font-family: 'Courier New', monospace;
        color: #1a1a1a;
        font-size: 10px;
        line-height: 1.5;
      `,
      h1: `
        color: #1a1a1a;
        font-weight: 700;
        letter-spacing: 0;
      `,
      border: '1px solid #718096',
      'border-bottom': '2px solid #718096',
      background: '#ffffff',
      'table-header-bg': '#4a5568',
      'table-header-color': '#ffffff',
    },
    'colorful-branded': {
      body: `
        font-family: 'Comic Sans MS', 'Arial', sans-serif;
        color: #1a1a1a;
        font-size: 12px;
        line-height: 1.6;
      `,
      h1: `
        color: #8b5cf6;
        font-weight: 700;
        letter-spacing: 0.5px;
      `,
      border: '2px solid #8b5cf6',
      'border-bottom': '3px solid #ec4899',
      background: '#fef3c7',
      'table-header-bg': '#8b5cf6',
      'table-header-color': '#ffffff',
    },
    'corporate-standard': {
      body: `
        font-family: 'Calibri', 'Arial', sans-serif;
        color: #2c3e50;
        font-size: 12px;
        line-height: 1.5;
      `,
      h1: `
        color: #2c3e50;
        font-weight: 600;
        letter-spacing: 0.5px;
      `,
      border: '1px solid #bdc3c7',
      'border-bottom': '2px solid #34495e',
      background: '#ecf0f1',
      'table-header-bg': '#34495e',
      'table-header-color': '#ffffff',
    },
    'compact-efficient': {
      body: `
        font-family: 'Verdana', sans-serif;
        color: #1a1a1a;
        font-size: 9px;
        line-height: 1.3;
      `,
      h1: `
        color: #1a1a1a;
        font-weight: 600;
        letter-spacing: 0;
      `,
      border: '1px solid #d1d5db',
      'border-bottom': '1px solid #9ca3af',
      background: '#ffffff',
      'table-header-bg': '#6b7280',
      'table-header-color': '#ffffff',
    },
  }

  const overrides = themeOverrides[theme]
  if (!overrides) return templateHtml

  // Apply body styles
  if (overrides.body && css) {
    css = css.replace(/body\s*\{[^}]*\}/i, `body {${overrides.body}}`)
  }

  // Apply h1 styles
  if (overrides.h1 && css) {
    // Update existing h1 styles or add new ones
    if (css.match(/h1\s*\{/i)) {
      css = css.replace(/h1\s*\{[^}]*\}/i, `h1 {${overrides.h1}}`)
    } else {
      css += `\nh1 {${overrides.h1}}`
    }
  }

  // Update border styles
  if (overrides.border && css) {
    css = css.replace(/border:\s*[^;]+/gi, `border: ${overrides.border}`)
    if (overrides['border-bottom']) {
      css = css.replace(/border-bottom:\s*[^;]+/gi, `border-bottom: ${overrides['border-bottom']}`)
    }
  }

  // Update table header styles (for various table classes)
  if (overrides['table-header-bg'] && css) {
    // Update charges-table, summary-table, transactions-table, etc.
    css = css.replace(/\.charges-table\s+th\s*\{[^}]*background:\s*[^;]+/i, (match) => {
      return match.replace(/background:\s*[^;]+/i, `background: ${overrides['table-header-bg']}`)
    })
    css = css.replace(/\.summary-table\s+th\s*\{[^}]*background:\s*[^;]+/i, (match) => {
      return match.replace(/background:\s*[^;]+/i, `background: ${overrides['table-header-bg']}`)
    })
    css = css.replace(/\.transactions-table\s+th\s*\{[^}]*background:\s*[^;]+/i, (match) => {
      return match.replace(/background:\s*[^;]+/i, `background: ${overrides['table-header-bg']}`)
    })
  }

  if (overrides['table-header-color'] && css) {
    css = css.replace(/\.charges-table\s+th\s*\{[^}]*color:\s*[^;]+/i, (match) => {
      return match.replace(/color:\s*[^;]+/i, `color: ${overrides['table-header-color']}`)
    })
    css = css.replace(/\.summary-table\s+th\s*\{[^}]*color:\s*[^;]+/i, (match) => {
      return match.replace(/color:\s*[^;]+/i, `color: ${overrides['table-header-color']}`)
    })
    css = css.replace(/\.transactions-table\s+th\s*\{[^}]*color:\s*[^;]+/i, (match) => {
      return match.replace(/color:\s*[^;]+/i, `color: ${overrides['table-header-color']}`)
    })
  }

  // Replace CSS in template
  return templateHtml.replace(/<style[^>]*>[\s\S]*?<\/style>/i, `<style>${css}</style>`)
}

// Template definitions with names and descriptions (10 per document type)
const templateDefinitions: Record<
  string,
  Array<{ theme: string; name: string; description: string }>
> = {
  invoice: [
    {
      theme: 'professional-modern',
      name: 'Professional Modern Invoice',
      description: 'Clean, contemporary design perfect for professional services',
    },
    {
      theme: 'classic-formal',
      name: 'Classic Formal Invoice',
      description: 'Traditional serif fonts, formal layout for established businesses',
    },
    {
      theme: 'minimal-simple',
      name: 'Minimal Simple Invoice',
      description: 'Ultra-clean, minimal borders and spacing for modern businesses',
    },
    {
      theme: 'bold-statement',
      name: 'Bold Statement Invoice',
      description: 'Strong colors, prominent totals for impactful presentation',
    },
    {
      theme: 'elegant-premium',
      name: 'Elegant Premium Invoice',
      description: 'Sophisticated design with gold accents for luxury services',
    },
    {
      theme: 'quick-service',
      name: 'Quick Service Invoice',
      description: 'Compact layout optimized for fast service businesses',
    },
    {
      theme: 'detailed-itemized',
      name: 'Detailed Itemized Invoice',
      description: 'Extensive line items, detailed breakdowns for complex billing',
    },
    {
      theme: 'colorful-branded',
      name: 'Colorful Branded Invoice',
      description: 'Vibrant colors, brand-focused design for creative industries',
    },
    {
      theme: 'corporate-standard',
      name: 'Corporate Standard Invoice',
      description: 'Professional, corporate-friendly format for large organizations',
    },
    {
      theme: 'compact-efficient',
      name: 'Compact Efficient Invoice',
      description: 'Space-efficient, information-dense layout for high-volume billing',
    },
  ],
  receipt: [
    {
      theme: 'minimal-simple',
      name: 'Minimal Quick Receipt',
      description: 'Simple, fast-printing design for quick transactions',
    },
    {
      theme: 'professional-modern',
      name: 'Professional Detailed Receipt',
      description: 'Comprehensive payment information with modern styling',
    },
    {
      theme: 'classic-formal',
      name: 'Classic Formal Receipt',
      description: 'Traditional receipt format with formal presentation',
    },
    {
      theme: 'quick-service',
      name: 'Modern Clean Receipt',
      description: 'Contemporary, clean design for modern businesses',
    },
    {
      theme: 'compact-efficient',
      name: 'Compact Service Receipt',
      description: 'Space-efficient layout optimized for service businesses',
    },
    {
      theme: 'elegant-premium',
      name: 'Elegant Premium Receipt',
      description: 'Sophisticated, high-end appearance for premium services',
    },
    {
      theme: 'bold-statement',
      name: 'Bold Payment Receipt',
      description: 'Strong visual emphasis on payment confirmation',
    },
    {
      theme: 'detailed-itemized',
      name: 'Detailed Transaction Receipt',
      description: 'Full transaction breakdown with comprehensive details',
    },
    {
      theme: 'corporate-standard',
      name: 'Simple Basic Receipt',
      description: 'No-frills, straightforward format for standard transactions',
    },
    {
      theme: 'colorful-branded',
      name: 'Branded Custom Receipt',
      description: 'Customizable branding elements with vibrant design',
    },
  ],
  lease: [
    {
      theme: 'classic-formal',
      name: 'Formal Classic Lease',
      description: 'Traditional legal document format with formal styling',
    },
    {
      theme: 'professional-modern',
      name: 'Modern Professional Lease',
      description: 'Contemporary legal design with professional appearance',
    },
    {
      theme: 'detailed-itemized',
      name: 'Comprehensive Detailed Lease',
      description: 'Extensive terms and conditions with detailed sections',
    },
    {
      theme: 'minimal-simple',
      name: 'Minimal Simple Lease',
      description: 'Clean, easy-to-read format with minimal distractions',
    },
    {
      theme: 'elegant-premium',
      name: 'Elegant Premium Lease',
      description: 'Sophisticated, high-quality appearance for premium properties',
    },
    {
      theme: 'corporate-standard',
      name: 'Standard Corporate Lease',
      description: 'Corporate-friendly format for business leases',
    },
    {
      theme: 'compact-efficient',
      name: 'Compact Efficient Lease',
      description: 'Space-efficient layout with clear information hierarchy',
    },
    {
      theme: 'bold-statement',
      name: 'Bold Clear Lease',
      description: 'Strong visual hierarchy for important lease terms',
    },
    {
      theme: 'classic-formal',
      name: 'Traditional Formal Lease',
      description: 'Classic legal document style with traditional formatting',
    },
    {
      theme: 'quick-service',
      name: 'Contemporary Modern Lease',
      description: 'Current design trends with modern legal formatting',
    },
  ],
  statement: [
    {
      theme: 'detailed-itemized',
      name: 'Detailed Financial Statement',
      description: 'Comprehensive account details with full transaction history',
    },
    {
      theme: 'minimal-simple',
      name: 'Minimal Clean Statement',
      description: 'Simple, easy-to-read format with essential information',
    },
    {
      theme: 'professional-modern',
      name: 'Professional Modern Statement',
      description: 'Contemporary professional design for modern accounting',
    },
    {
      theme: 'classic-formal',
      name: 'Classic Formal Statement',
      description: 'Traditional statement format with formal presentation',
    },
    {
      theme: 'compact-efficient',
      name: 'Compact Summary Statement',
      description: 'Condensed information for quick review',
    },
    {
      theme: 'elegant-premium',
      name: 'Elegant Premium Statement',
      description: 'Sophisticated appearance for premium accounts',
    },
    {
      theme: 'bold-statement',
      name: 'Bold Clear Statement',
      description: 'Strong visual emphasis on key financial information',
    },
    {
      theme: 'detailed-itemized',
      name: 'Comprehensive Account Statement',
      description: 'Full account breakdown with detailed analysis',
    },
    {
      theme: 'corporate-standard',
      name: 'Simple Basic Statement',
      description: 'No-frills format for standard account statements',
    },
    {
      theme: 'corporate-standard',
      name: 'Corporate Standard Statement',
      description: 'Corporate-friendly design for business accounts',
    },
  ],
  notice: [
    {
      theme: 'bold-statement',
      name: 'Urgent Bold Notice',
      description: 'Strong visual impact for urgent notices and warnings',
    },
    {
      theme: 'classic-formal',
      name: 'Formal Official Notice',
      description: 'Traditional legal notice format with official appearance',
    },
    {
      theme: 'professional-modern',
      name: 'Modern Professional Notice',
      description: 'Contemporary design for professional communications',
    },
    {
      theme: 'minimal-simple',
      name: 'Minimal Clear Notice',
      description: 'Simple, direct communication with minimal styling',
    },
    {
      theme: 'classic-formal',
      name: 'Classic Formal Notice',
      description: 'Traditional formal style for official notifications',
    },
    {
      theme: 'bold-statement',
      name: 'Attention-Grabbing Notice',
      description: 'High-visibility design for important notices',
    },
    {
      theme: 'elegant-premium',
      name: 'Elegant Premium Notice',
      description: 'Sophisticated appearance for premium communications',
    },
    {
      theme: 'corporate-standard',
      name: 'Standard Corporate Notice',
      description: 'Corporate-friendly format for business notices',
    },
    {
      theme: 'compact-efficient',
      name: 'Compact Efficient Notice',
      description: 'Space-efficient layout with clear messaging',
    },
    {
      theme: 'detailed-itemized',
      name: 'Detailed Comprehensive Notice',
      description: 'Extensive information display with detailed sections',
    },
  ],
}

// Base templates (will be imported from CreateTemplatePage or defined here)
// For now, we'll create a function that takes the base template and generates variants
async function createTemplateVariants(
  baseTemplates: Record<string, string>,
): Promise<TemplateVariant[]> {
  const variants: TemplateVariant[] = []
  const documentTypes = ['invoice', 'receipt', 'lease', 'notice', 'statement']

  // Use CSS theme system for all document types
  documentTypes.forEach((category) => {
    const baseTemplate = baseTemplates[category]
    if (!baseTemplate) return

    const templates = templateDefinitions[category] || []

    templates.forEach((templateDef) => {
      const variantId = `${category}-${templateDef.theme}`

      variants.push({
        id: variantId,
        name: templateDef.name,
        category,
        template: applyCssTheme(baseTemplate, templateDef.theme),
        description: templateDef.description,
        styleVariant: templateDef.theme as any,
      })
    })
  })

  // Statement designs (5 variants with correct field names matching buildBaseStatementData)
  if (baseTemplates.statement) {
    variants.push(
      {
        id: 'statement-releve-de-compte',
        name: 'Relevé de compte – Classique',
        category: 'statement',
        template: RELEVE_DE_COMPTE_STATEMENT_TEMPLATE,
        description: 'Classic black/blue owner statement with full tenant detail tables, expenses and balance remittance panel',
        styleVariant: 'releve-de-compte',
        layout: 'single-column',
      },
      {
        id: 'statement-modern-clean',
        name: 'Relevé de compte – Moderne',
        category: 'statement',
        template: STATEMENT_MODERN_CLEAN_TEMPLATE,
        description: 'Modern teal-accented statement with rounded cards, owner info strip and clean recap section',
        styleVariant: 'modern-clean',
        layout: 'single-column',
      },
      {
        id: 'statement-compact-summary',
        name: 'Relevé de compte – Compact',
        category: 'statement',
        template: STATEMENT_COMPACT_SUMMARY_TEMPLATE,
        description: 'Compact summary-only statement showing recap per site — ideal for multi-property owners',
        styleVariant: 'compact-summary',
        layout: 'single-column',
      },
      {
        id: 'statement-sidebar',
        name: 'Relevé de compte – Sidebar',
        category: 'statement',
        template: STATEMENT_SIDEBAR_TEMPLATE,
        description: 'Two-column layout with dark sidebar for owner info and warm orange accent — modern agency feel',
        styleVariant: 'sidebar',
        layout: 'two-column',
      },
      {
        id: 'statement-formal',
        name: 'Relevé de compte – Formel',
        category: 'statement',
        template: STATEMENT_FORMAL_TEMPLATE,
        description: 'Formal double-bordered statement with serif fonts and navy theme — professional correspondence style',
        styleVariant: 'formal',
        layout: 'single-column',
      },
    )
  }

  // Invoice variants
  if (baseTemplates.invoice) {
    variants.push(
      {
        id: 'invoice-facture-agire',
        name: 'Facture – Classique',
        category: 'invoice',
        template: FACTURE_AGIRE_INVOICE_TEMPLATE,
        description: 'Facture classique avec Descriptif du bien, tableau Désignation/Qté/PU/Montant, total en lettres et tampon SOLDÉE',
        styleVariant: 'facture-agire',
      },
      {
        id: 'invoice-modern-blue',
        name: 'Facture – Moderne',
        category: 'invoice',
        template: INVOICE_MODERN_BLUE_TEMPLATE,
        description: 'Facture moderne avec en-tête bleu, bande propriété, tableau Loyer/Charges/Pénalités/Total et résumé',
        styleVariant: 'modern-blue',
      },
      {
        id: 'invoice-minimal',
        name: 'Facture – Minimaliste',
        category: 'invoice',
        template: INVOICE_MINIMAL_TEMPLATE,
        description: 'Facture épurée avec lignes fines, tableau compact Loyer/Charges/Pénalités/Total — idéale pour impression et email',
        styleVariant: 'minimal',
      },
    )
  }

  // Quittance de Loyer (AGIRE-style) receipt: QUITTANCE DE LOYER, tenant/property boxes, Période Appel, payment table, amount in words, agent
  if (baseTemplates.receipt) {
    variants.push({
      id: 'receipt-quittance-agire',
      name: 'Quittance de Loyer (AGIRE style)',
      category: 'receipt',
      template: QUITTANCE_AGIRE_RECEIPT_TEMPLATE,
      description:
        'Rent receipt (Quittance de Loyer) with tenant/property info, call period, payment breakdown, amount in words, and agent signature',
      styleVariant: 'quittance-agire',
    })
  }

  return variants
}

/**
 * Get template variants from base templates
 * This function is called from CreateTemplatePage with the defaultTemplates
 */
export async function getTemplateVariants(
  baseTemplates: Record<string, string>,
): Promise<TemplateVariant[]> {
  if (!baseTemplates || Object.keys(baseTemplates).length === 0) {
    return []
  }
  return await createTemplateVariants(baseTemplates)
}

/**
 * Synchronous version for backward compatibility
 * Returns empty array for invoices (use async version for diverse designs)
 */
export function getTemplateVariantsSync(baseTemplates: Record<string, string>): TemplateVariant[] {
  if (!baseTemplates || Object.keys(baseTemplates).length === 0) {
    return []
  }
  const variants: TemplateVariant[] = []
  const documentTypes = ['invoice', 'receipt', 'lease', 'notice', 'statement']

  documentTypes.forEach((category) => {
    const baseTemplate = baseTemplates[category]
    if (!baseTemplate) return

    const templates = templateDefinitions[category] || []

    templates.forEach((templateDef) => {
      const variantId = `${category}-${templateDef.theme}`

      variants.push({
        id: variantId,
        name: templateDef.name,
        category,
        template: applyCssTheme(baseTemplate, templateDef.theme),
        description: templateDef.description,
        styleVariant: templateDef.theme as any,
      })
    })
  })

  // Statement designs (5 variants)
  if (baseTemplates.statement) {
    variants.push(
      {
        id: 'statement-releve-de-compte',
        name: 'Relevé de compte – Classique',
        category: 'statement',
        template: RELEVE_DE_COMPTE_STATEMENT_TEMPLATE,
        description: 'Classic black/blue owner statement with full tenant detail tables, expenses and balance remittance panel',
        styleVariant: 'releve-de-compte',
        layout: 'single-column',
      },
      {
        id: 'statement-modern-clean',
        name: 'Relevé de compte – Moderne',
        category: 'statement',
        template: STATEMENT_MODERN_CLEAN_TEMPLATE,
        description: 'Modern teal-accented statement with rounded cards, owner info strip and clean recap section',
        styleVariant: 'modern-clean',
        layout: 'single-column',
      },
      {
        id: 'statement-compact-summary',
        name: 'Relevé de compte – Compact',
        category: 'statement',
        template: STATEMENT_COMPACT_SUMMARY_TEMPLATE,
        description: 'Compact summary-only statement showing recap per site — ideal for multi-property owners',
        styleVariant: 'compact-summary',
        layout: 'single-column',
      },
      {
        id: 'statement-sidebar',
        name: 'Relevé de compte – Sidebar',
        category: 'statement',
        template: STATEMENT_SIDEBAR_TEMPLATE,
        description: 'Two-column layout with dark sidebar for owner info and warm orange accent — modern agency feel',
        styleVariant: 'sidebar',
        layout: 'two-column',
      },
      {
        id: 'statement-formal',
        name: 'Relevé de compte – Formel',
        category: 'statement',
        template: STATEMENT_FORMAL_TEMPLATE,
        description: 'Formal double-bordered statement with serif fonts and navy theme — professional correspondence style',
        styleVariant: 'formal',
        layout: 'single-column',
      },
    )
  }

  // Invoice variants
  if (baseTemplates.invoice) {
    variants.push(
      {
        id: 'invoice-facture-agire',
        name: 'Facture – Classique',
        category: 'invoice',
        template: FACTURE_AGIRE_INVOICE_TEMPLATE,
        description: 'Facture classique avec Descriptif du bien, tableau Désignation/Qté/PU/Montant, total en lettres et tampon SOLDÉE',
        styleVariant: 'facture-agire',
      },
      {
        id: 'invoice-modern-blue',
        name: 'Facture – Moderne',
        category: 'invoice',
        template: INVOICE_MODERN_BLUE_TEMPLATE,
        description: 'Facture moderne avec en-tête bleu, bande propriété, tableau Loyer/Charges/Pénalités/Total et résumé',
        styleVariant: 'modern-blue',
      },
      {
        id: 'invoice-minimal',
        name: 'Facture – Minimaliste',
        category: 'invoice',
        template: INVOICE_MINIMAL_TEMPLATE,
        description: 'Facture épurée avec lignes fines, tableau compact Loyer/Charges/Pénalités/Total — idéale pour impression et email',
        styleVariant: 'minimal',
      },
    )
  }

  // Quittance de Loyer (AGIRE-style) receipt
  if (baseTemplates.receipt) {
    variants.push({
      id: 'receipt-quittance-agire',
      name: 'Quittance de Loyer (AGIRE style)',
      category: 'receipt',
      template: QUITTANCE_AGIRE_RECEIPT_TEMPLATE,
      description:
        'Rent receipt (Quittance de Loyer) with tenant/property info, call period, payment breakdown, amount in words, and agent signature',
      styleVariant: 'quittance-agire',
    })
  }

  return variants
}

/**
 * Get template variant by ID
 */
export function getTemplateVariantById(
  variants: TemplateVariant[],
  id: string,
): TemplateVariant | undefined {
  return variants.find((v) => v.id === id)
}

/**
 * Get template variants by category (document type)
 */
export function getTemplateVariantsByCategory(
  variants: TemplateVariant[],
  category: string,
): TemplateVariant[] {
  return variants.filter((v) => v.category === category)
}

/**
 * Generate CSS thumbnail data for gallery preview
 */
export function getThumbnailData(variant: TemplateVariant): {
  primary: string
  secondary: string
  background: string
} {
  // Map theme to colors for thumbnail preview
  const themeColors: Record<string, { primary: string; secondary: string; bg: string }> = {
    'professional-modern': { primary: '#60A5FA', secondary: '#e5e7eb', bg: '#f8fafc' },
    'classic-formal': { primary: '#000000', secondary: '#333333', bg: '#ffffff' },
    'minimal-simple': { primary: '#333333', secondary: '#cccccc', bg: '#ffffff' },
    'bold-statement': { primary: '#dc2626', secondary: '#fca5a5', bg: '#ffffff' },
    'elegant-premium': { primary: '#d4af37', secondary: '#f4e4bc', bg: '#faf9f6' },
    'quick-service': { primary: '#4299e1', secondary: '#bee3f8', bg: '#ffffff' },
    'detailed-itemized': { primary: '#4a5568', secondary: '#cbd5e0', bg: '#ffffff' },
    'colorful-branded': { primary: '#8b5cf6', secondary: '#e9d5ff', bg: '#fef3c7' },
    'corporate-standard': { primary: '#34495e', secondary: '#bdc3c7', bg: '#ecf0f1' },
    'compact-efficient': { primary: '#6b7280', secondary: '#d1d5db', bg: '#ffffff' },
    'releve-de-compte': { primary: '#000000', secondary: '#00a0e9', bg: '#ffffff' },
    'facture-agire': { primary: '#1e3a5f', secondary: '#e0e0e0', bg: '#ffffff' },
    'quittance-agire': { primary: '#1e3a5f', secondary: '#e0e0e0', bg: '#ffffff' },
  }

  const styleVariant = variant.styleVariant
  if (!styleVariant) {
    return {
      primary: '#333333',
      secondary: '#cccccc',
      background: '#ffffff',
    }
  }

  const themeColor = themeColors[styleVariant]
  if (themeColor) {
    return {
      primary: themeColor.primary,
      secondary: themeColor.secondary,
      background: themeColor.bg,
    }
  }

  return {
    primary: '#333333',
    secondary: '#cccccc',
    background: '#ffffff',
  }
}
