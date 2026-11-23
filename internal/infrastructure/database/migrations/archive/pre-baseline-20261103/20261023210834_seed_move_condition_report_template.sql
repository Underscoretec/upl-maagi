-- +goose Up
-- +goose StatementBegin
-- Migration: Retire the standalone move_condition_comparison template and seed the
--            signed move-out condition report ("état des lieux de sortie",
--            document_type move_condition_report, prefix EDL-).
-- Purpose:   s1 of docs/proposals/agency/move-out-inspection-and-settlement.md —
--   the comparison is FOLDED INTO the signed exit report (no separate comparison
--   document). This supersedes 20261022131630_seed_move_comparison_template.sql.
--   Bilingual FR/EN via (eq language ...); pre-formatted strings in the assembler;
--   no currency helper. Renders header, the entry-vs-exit comparison grid, meter
--   deltas, keys (clefs remises), general comment, and the two-party signatures.
-- Date: 2026-10-23

-- Remove the old comparison system template (seeded by the superseded migration).
DELETE FROM documents_management.template_versions WHERE template_id = 'cc000000-0000-0000-0000-000000000001';
DELETE FROM documents_management.templates WHERE id = 'cc000000-0000-0000-0000-000000000001';

INSERT INTO documents_management.templates (
    id, tenant_id, name, document_type, description,
    html_template, css_content, version_number,
    is_default, is_active, is_system_template,
    created_at, updated_at, created_by
) VALUES (
    'ce000000-0000-0000-0000-000000000001',
    NULL,
    'Move-out Condition Report - Default',
    'move_condition_report',
    'Default template for the signed move-out condition report (état des lieux de sortie)',
    E'<!DOCTYPE html>
<html lang="{{language}}">
<head><meta charset="UTF-8"><title>{{#if (eq language "fr")}}État des lieux de sortie{{else}}Move-out condition report{{/if}}</title></head>
<body>
  <div class="document">
    <header class="header">
      <div class="agency">
        {{#if brand.logo_url}}<img src="{{brand.logo_url}}" alt="{{brand.company_name}}" class="logo">{{/if}}
        <div><h1>{{brand.company_name}}</h1>{{#if brand.company_address}}<p>{{brand.company_address}}</p>{{/if}}</div>
      </div>
      <div class="doc-info">
        <h2>{{#if (eq language "fr")}}ÉTAT DES LIEUX DE SORTIE{{else}}MOVE-OUT CONDITION REPORT{{/if}}</h2>
        <p>{{#if (eq language "fr")}}Établi le{{else}}Issued{{/if}}: {{generatedAt}}</p>
      </div>
    </header>

    <section class="meta">
      <table class="meta-table">
        <tr><td class="k">{{#if (eq language "fr")}}Locataire{{else}}Tenant{{/if}}</td><td>{{renterName}}</td>
            <td class="k">{{#if (eq language "fr")}}Bien{{else}}Property{{/if}}</td><td>{{propertyTitle}}</td></tr>
        <tr><td class="k">{{#if (eq language "fr")}}Entrée{{else}}Move-in{{/if}}</td>
            <td>{{#if moveInDate}}{{moveInDate}}{{else}}—{{/if}}{{#unless entrySigned}} <span class="warn">{{#if (eq language "fr")}}(entrée non signée){{else}}(entry unsigned){{/if}}</span>{{/unless}}</td>
            <td class="k">{{#if (eq language "fr")}}Sortie{{else}}Move-out{{/if}}</td><td>{{moveOutDate}}</td></tr>
      </table>
      <p class="summary">{{#if (eq language "fr")}}Éléments modifiés depuis l''entrée{{else}}Items changed since move-in{{/if}}: <strong>{{changedCount}}</strong></p>
    </section>

    <section>
      <h3>{{#if (eq language "fr")}}État par pièce (entrée → sortie){{else}}Room-by-room (move-in → move-out){{/if}}</h3>
      <table class="grid">
        <thead><tr>
          <th>{{#if (eq language "fr")}}Pièce{{else}}Room{{/if}}</th>
          <th>{{#if (eq language "fr")}}Élément{{else}}Item{{/if}}</th>
          <th>{{#if (eq language "fr")}}Entrée{{else}}Move-in{{/if}}</th>
          <th>{{#if (eq language "fr")}}Sortie{{else}}Move-out{{/if}}</th>
          <th>{{#if (eq language "fr")}}Observations{{else}}Notes{{/if}}</th>
        </tr></thead>
        <tbody>
          {{#each rows}}
          <tr class="{{#if this.changed}}changed{{/if}}">
            <td>{{this.area}}</td><td>{{this.item}}</td>
            <td>{{#if this.entry}}{{this.entry}}{{else}}—{{/if}}</td>
            <td>{{#if this.exit}}{{this.exit}}{{else}}—{{/if}}</td>
            <td>{{this.notes}}</td>
          </tr>
          {{/each}}
          {{#unless hasRows}}<tr><td colspan="5" class="empty">{{#if (eq language "fr")}}Aucun élément inspecté{{else}}No inspected items{{/if}}</td></tr>{{/unless}}
        </tbody>
      </table>
    </section>

    {{#if hasMeters}}
    <section>
      <h3>{{#if (eq language "fr")}}Relevé des compteurs{{else}}Meter readings{{/if}}</h3>
      <table class="grid">
        <thead><tr>
          <th>{{#if (eq language "fr")}}Compteur{{else}}Meter{{/if}}</th>
          <th>{{#if (eq language "fr")}}Entrée{{else}}Move-in{{/if}}</th>
          <th>{{#if (eq language "fr")}}Sortie{{else}}Move-out{{/if}}</th>
          <th>{{#if (eq language "fr")}}Consommation{{else}}Consumption{{/if}}</th>
        </tr></thead>
        <tbody>
          {{#each meters}}
          <tr><td>{{this.utility}}</td><td>{{this.entry}}</td><td>{{this.exit}}</td><td>{{#if this.delta}}{{this.delta}}{{else}}—{{/if}}</td></tr>
          {{/each}}
        </tbody>
      </table>
    </section>
    {{/if}}

    {{#if hasKeys}}
    <section>
      <h3>{{#if (eq language "fr")}}Clefs remises{{else}}Keys{{/if}}</h3>
      <ul class="keys">
        {{#each keys}}<li>{{this.label}} × {{this.count}} — {{#if (eq this.action "returned")}}{{#if (eq ../language "fr")}}rendue{{else}}returned{{/if}}{{else}}{{#if (eq ../language "fr")}}remise{{else}}handed over{{/if}}{{/if}}</li>{{/each}}
      </ul>
    </section>
    {{/if}}

    {{#if hasComment}}
    <section>
      <h3>{{#if (eq language "fr")}}Commentaire général{{else}}General comments{{/if}}</h3>
      <p class="comment">{{commentGeneral}}</p>
    </section>
    {{/if}}

    <section class="signatures">
      <div class="sig">
        {{#if renterSignature}}<p class="signed">{{renterSignature.name}}</p><p class="small">{{#if (eq language "fr")}}signé le{{else}}signed{{/if}} {{renterSignature.signed_at}}</p>{{else}}<div class="line"></div>{{/if}}
        <p class="role">{{#if (eq language "fr")}}Le locataire{{else}}Tenant{{/if}}</p>
      </div>
      <div class="sig">
        {{#if agencySignature}}<p class="signed">{{agencySignature.name}}</p><p class="small">{{#if (eq language "fr")}}signé le{{else}}signed{{/if}} {{agencySignature.signed_at}}</p>{{else}}<div class="line"></div>{{/if}}
        <p class="role">{{#if (eq language "fr")}}Le mandataire{{else}}Agent{{/if}}</p>
      </div>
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
h3 { font-size:11pt; color:#1e40af; margin-bottom:8px; border-bottom:1px solid #e5e7eb; padding-bottom:3px; }
.meta-table { width:100%; border-collapse:collapse; font-size:9.5pt; }
.meta-table td { padding:3px 6px; vertical-align:top; }
.meta-table .k { color:#64748b; font-weight:600; width:18%; }
.summary { margin-top:8px; font-size:10pt; }
.warn { color:#b45309; font-size:8.5pt; }
table.grid { width:100%; border-collapse:collapse; font-size:9pt; }
table.grid th { background:#f8fafc; text-align:left; padding:5px 7px; border-bottom:1px solid #e5e7eb; color:#475569; }
table.grid td { padding:4px 7px; border-bottom:1px solid #f1f5f9; }
table.grid tr.changed td { background:#fef2f2; }
table.grid .empty { text-align:center; color:#94a3b8; padding:10px; }
ul.keys { list-style:none; font-size:9.5pt; color:#334155; }
ul.keys li { padding:2px 0; }
.comment { font-size:9.5pt; color:#334155; white-space:pre-wrap; }
.signatures { display:flex; gap:40px; margin-top:40px; }
.sig { flex:1; }
.sig .line { border-top:1px solid #334155; height:40px; margin-bottom:4px; }
.sig .signed { font-style:italic; font-size:11pt; color:#111827; border-bottom:1px solid #334155; padding-bottom:6px; margin-bottom:4px; }
.sig .small { font-size:8pt; color:#94a3b8; }
.sig .role { font-size:9pt; color:#475569; margin-top:2px; }
.footer { margin-top:30px; padding-top:10px; border-top:1px solid #e5e7eb; text-align:center; font-size:8pt; color:#94a3b8; }
@media print { body { print-color-adjust:exact; -webkit-print-color-adjust:exact; } .document { padding:0; } }',
    1, true, true, true,
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP,
    '00000000-0000-0000-0000-000000000001'
)
ON CONFLICT (tenant_id, name) DO UPDATE SET
    html_template = EXCLUDED.html_template,
    css_content = EXCLUDED.css_content,
    updated_at = CURRENT_TIMESTAMP;

INSERT INTO documents_management.template_versions (
    id, template_id, version_number, html_template, css_content,
    changelog, status, published_at, created_at, created_by
) VALUES (
    'cf000000-0000-0000-0000-000000000001',
    'ce000000-0000-0000-0000-000000000001',
    1,
    (SELECT html_template FROM documents_management.templates WHERE id = 'ce000000-0000-0000-0000-000000000001'),
    (SELECT css_content FROM documents_management.templates WHERE id = 'ce000000-0000-0000-0000-000000000001'),
    'Initial move-out condition report template',
    'published', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP,
    '00000000-0000-0000-0000-000000000001'
)
ON CONFLICT (template_id, version_number) DO NOTHING;

UPDATE documents_management.templates SET version_number = 1
WHERE id = 'ce000000-0000-0000-0000-000000000001';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM documents_management.template_versions WHERE template_id = 'ce000000-0000-0000-0000-000000000001';
DELETE FROM documents_management.templates WHERE id = 'ce000000-0000-0000-0000-000000000001';
-- +goose StatementEnd
