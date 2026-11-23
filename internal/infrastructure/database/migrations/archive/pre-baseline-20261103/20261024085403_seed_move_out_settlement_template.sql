-- +goose Up
-- +goose StatementBegin
-- Migration: Seed the move-out final settlement statement template (document_type
--            move_out_settlement, prefix STC-) — the "solde de tout compte".
-- Purpose:   s4 of docs/proposals/agency/move-out-inspection-and-settlement.md §4.
--            A Ressources/Dépenses ledger with a signed net balance (refund or
--            owed). Bilingual via an isFR flag; each render is SINGLE-language
--            (no FR/EN mixing) — amount-in-words is shown only on the FR render
--            (French legal convention). All figures are pre-formatted strings in
--            the assembler (no currency helper).
-- Date: 2026-10-24

INSERT INTO documents_management.templates (
    id, tenant_id, name, document_type, description,
    html_template, css_content, version_number, is_default, is_active, is_system_template,
    created_at, updated_at, created_by
) VALUES (
    'd0000000-0000-0000-0000-000000000001', NULL,
    'Move-out Settlement Statement - Default', 'move_out_settlement',
    'Default template for the move-out final settlement (solde de tout compte)',
    E'<!DOCTYPE html>
<html lang="{{language}}">
<head><meta charset="UTF-8"><title>{{#if isFR}}Solde de tout compte{{else}}Final settlement statement{{/if}}</title></head>
<body>
  <div class="document">
    <header class="header">
      <div class="agency">
        {{#if brand.logo_url}}<img src="{{brand.logo_url}}" alt="{{brand.company_name}}" class="logo">{{/if}}
        <div><h1>{{brand.company_name}}</h1>{{#if brand.company_address}}<p>{{brand.company_address}}</p>{{/if}}</div>
      </div>
      <div class="doc-info">
        <h2>{{#if isFR}}SOLDE DE TOUT COMPTE{{else}}FINAL SETTLEMENT STATEMENT{{/if}}</h2>
        <p>{{#if isFR}}Date d''arrêté{{else}}Issued{{/if}}: {{generatedAt}}</p>
      </div>
    </header>

    <section class="meta">
      <table class="meta-table">
        <tr><td class="k">{{#if isFR}}Locataire{{else}}Tenant{{/if}}</td><td>{{renterName}}</td>
            <td class="k">{{#if isFR}}Bien{{else}}Property{{/if}}</td><td>{{propertyTitle}}</td></tr>
        <tr><td class="k">{{#if isFR}}Date d''entrée{{else}}Move-in{{/if}}</td><td>{{#if moveInDate}}{{moveInDate}}{{else}}—{{/if}}</td>
            <td class="k">{{#if isFR}}Date de sortie{{else}}Move-out{{/if}}</td><td>{{#if moveOutDate}}{{moveOutDate}}{{else}}—{{/if}}</td></tr>
      </table>
    </section>

    <section>
      <table class="grid">
        <thead><tr>
          <th>{{#if isFR}}Libellé{{else}}Item{{/if}}</th>
          <th class="num">{{#if isFR}}Ressources{{else}}Credits{{/if}}</th>
          <th class="num">{{#if isFR}}Dépenses{{else}}Charges{{/if}}</th>
        </tr></thead>
        <tbody>
          <tr><td>{{depositLabel}}</td><td class="num">{{deposit}}</td><td class="num"></td></tr>
          {{#each lines}}
          <tr><td>{{this.section}}{{#if this.label}} — {{this.label}}{{/if}}</td><td class="num"></td><td class="num">{{this.amount}}</td></tr>
          {{/each}}
          <tr class="total"><td>{{#if isFR}}Total{{else}}Total{{/if}}</td><td class="num">{{resourcesTotal}}</td><td class="num">{{expensesTotal}}</td></tr>
        </tbody>
      </table>
    </section>

    <section class="solde">
      <table class="solde-table">
        <tr><td class="k">{{#if isFR}}SOLDE DE TOUT COMPTE{{else}}FINAL BALANCE{{/if}}</td><td class="num">{{solde}}</td></tr>
      </table>
      <p class="dir">
        {{#if isFR}}
          {{#if isOwed}}Solde en faveur de l''agence (dû par le locataire).{{/if}}{{#if isRefund}}Solde en faveur du locataire (à rembourser).{{/if}}
        {{else}}
          {{#if isOwed}}Balance owed by the tenant.{{/if}}{{#if isRefund}}Balance to refund to the tenant.{{/if}}
        {{/if}}
      </p>
      {{#if isFR}}<p class="words">Arrêté le présent solde à la somme de {{amountInWordsFR}}.</p>{{/if}}
    </section>

    <footer class="footer"><p>{{brand.company_name}} · {{generatedAt}}</p>{{#if brand.footer_text}}<p>{{brand.footer_text}}</p>{{/if}}</footer>
  </div>
</body>
</html>',
    E'* { margin:0; padding:0; box-sizing:border-box; }
body { font-family:"Helvetica Neue",Helvetica,Arial,sans-serif; font-size:10.5pt; line-height:1.45; color:#1f2937; background:#fff; }
.document { max-width:210mm; margin:0 auto; padding:16mm; }
.header { display:flex; justify-content:space-between; align-items:flex-start; border-bottom:2px solid #1e40af; padding-bottom:14px; margin-bottom:18px; }
.agency { display:flex; gap:12px; align-items:flex-start; }
.logo { max-height:54px; max-width:120px; }
.agency h1 { font-size:13pt; color:#1e40af; }
.agency p { font-size:8.5pt; color:#64748b; }
.doc-info { text-align:right; }
.doc-info h2 { font-size:14pt; color:#1e40af; text-transform:uppercase; margin-bottom:4px; }
.doc-info p { font-size:9pt; color:#64748b; }
section { margin-bottom:18px; }
.meta-table { width:100%; border-collapse:collapse; font-size:9.5pt; }
.meta-table td { padding:3px 6px; vertical-align:top; }
.meta-table .k { color:#64748b; font-weight:600; width:16%; }
table.grid { width:100%; border-collapse:collapse; font-size:10pt; }
table.grid th { background:#f8fafc; text-align:left; padding:6px 8px; border-bottom:1px solid #e5e7eb; color:#475569; }
table.grid th.num, table.grid td.num { text-align:right; font-variant-numeric:tabular-nums; }
table.grid td { padding:5px 8px; border-bottom:1px solid #f1f5f9; }
table.grid tr.total td { border-top:2px solid #334155; font-weight:700; }
.solde-table { width:100%; border-collapse:collapse; margin-top:4px; }
.solde-table .k { font-weight:700; color:#1e40af; padding:8px; border:2px solid #1e40af; }
.solde-table .num { text-align:right; font-weight:700; font-size:12pt; padding:8px; border:2px solid #1e40af; font-variant-numeric:tabular-nums; }
.dir { margin-top:8px; font-size:10pt; color:#334155; }
.words { margin-top:4px; font-size:10pt; font-style:italic; color:#111827; }
.footer { margin-top:30px; padding-top:10px; border-top:1px solid #e5e7eb; text-align:center; font-size:8pt; color:#94a3b8; }
@media print { body { print-color-adjust:exact; -webkit-print-color-adjust:exact; } .document { padding:0; } }',
    1, true, true, true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, '00000000-0000-0000-0000-000000000001'
)
ON CONFLICT (tenant_id, name) DO UPDATE SET html_template = EXCLUDED.html_template, css_content = EXCLUDED.css_content, updated_at = CURRENT_TIMESTAMP;

INSERT INTO documents_management.template_versions (
    id, template_id, version_number, html_template, css_content, changelog, status, published_at, created_at, created_by
) VALUES (
    'd1000000-0000-0000-0000-000000000001', 'd0000000-0000-0000-0000-000000000001', 1,
    (SELECT html_template FROM documents_management.templates WHERE id = 'd0000000-0000-0000-0000-000000000001'),
    (SELECT css_content FROM documents_management.templates WHERE id = 'd0000000-0000-0000-0000-000000000001'),
    'Initial move-out settlement statement template', 'published', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, '00000000-0000-0000-0000-000000000001'
) ON CONFLICT (template_id, version_number) DO NOTHING;

UPDATE documents_management.templates SET version_number = 1 WHERE id = 'd0000000-0000-0000-0000-000000000001';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM documents_management.template_versions WHERE template_id = 'd0000000-0000-0000-0000-000000000001';
DELETE FROM documents_management.templates WHERE id = 'd0000000-0000-0000-0000-000000000001';
-- +goose StatementEnd
