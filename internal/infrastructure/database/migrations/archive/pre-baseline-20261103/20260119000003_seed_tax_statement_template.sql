-- +goose Up

-- +goose StatementBegin

-- Migration: Seed Tax Statement Template
-- Date: 2026-01-19
-- Description: Creates default tax statement template for PDF generation

-- Insert the tax statement template (system template - tenant_id is NULL)
INSERT INTO documents_management.templates (
    id,
    tenant_id,
    name,
    document_type,
    description,
    html_template,
    css_content,
    version_number,
    is_default,
    is_active,
    is_system_template,
    created_at,
    updated_at,
    created_by
) VALUES (
    'a0000000-0000-0000-0000-000000000001',
    NULL,  -- System template
    'Tax Statement - Default',
    'statement',
    'Default template for property tax statements. Displays owner information, property summaries, payment history, and installment details.',
    E'<!DOCTYPE html>
<html lang="{{language}}">
<head>
    <meta charset="UTF-8">
    <title>{{#if (eq language "fr")}}Relevé Fiscal{{else}}Tax Statement{{/if}} - {{owner_name}} - {{tax_year}}</title>
</head>
<body>
    <div class="statement">
        <!-- Header -->
        <header class="header">
            <div class="agency-info">
                {{#if brand.logo_url}}
                <img src="{{brand.logo_url}}" alt="{{agency_name}}" class="logo">
                {{/if}}
                <div class="agency-details">
                    <h1>{{agency_name}}</h1>
                    <p>{{agency_address}}</p>
                    <p>{{agency_phone}} | {{agency_email}}</p>
                </div>
            </div>
            <div class="statement-info">
                <h2>{{#if (eq language "fr")}}RELEVÉ FISCAL{{else}}TAX STATEMENT{{/if}}</h2>
                <p><strong>{{#if (eq language "fr")}}N°{{else}}No.{{/if}}</strong> {{statement_number}}</p>
                <p><strong>{{#if (eq language "fr")}}Année Fiscale{{else}}Tax Year{{/if}}:</strong> {{tax_year}}</p>
                <p><strong>{{#if (eq language "fr")}}Date{{else}}Date{{/if}}:</strong> {{format_date generated_date "DD/MM/YYYY"}}</p>
            </div>
        </header>

        <!-- Owner Information -->
        <section class="owner-section">
            <h3>{{#if (eq language "fr")}}Informations du Propriétaire{{else}}Owner Information{{/if}}</h3>
            <div class="owner-details">
                <p><strong>{{#if (eq language "fr")}}Code Propriétaire{{else}}Owner Code{{/if}}:</strong> {{owner_code}}</p>
                <p><strong>{{#if (eq language "fr")}}Nom{{else}}Name{{/if}}:</strong> {{owner_name}}</p>
                {{#if owner_address}}
                <p><strong>{{#if (eq language "fr")}}Adresse{{else}}Address{{/if}}:</strong> {{owner_address}}</p>
                {{/if}}
                {{#if owner_email}}
                <p><strong>{{#if (eq language "fr")}}Email{{else}}Email{{/if}}:</strong> {{owner_email}}</p>
                {{/if}}
                {{#if owner_phone}}
                <p><strong>{{#if (eq language "fr")}}Téléphone{{else}}Phone{{/if}}:</strong> {{owner_phone}}</p>
                {{/if}}
            </div>
        </section>

        <!-- Financial Summary -->
        <section class="summary-section">
            <h3>{{#if (eq language "fr")}}Résumé Financier{{else}}Financial Summary{{/if}}</h3>
            <div class="summary-grid">
                <div class="summary-item">
                    <span class="label">{{#if (eq language "fr")}}Total Imposé{{else}}Total Assessed{{/if}}</span>
                    <span class="value">{{total_assessed}}</span>
                </div>
                <div class="summary-item">
                    <span class="label">{{#if (eq language "fr")}}Total Payé{{else}}Total Paid{{/if}}</span>
                    <span class="value paid">{{total_paid}}</span>
                </div>
                <div class="summary-item">
                    <span class="label">{{#if (eq language "fr")}}Solde Restant{{else}}Outstanding Balance{{/if}}</span>
                    <span class="value {{#if (gt outstanding_amount 0)}}outstanding{{/if}}">{{total_outstanding}}</span>
                </div>
                <div class="summary-item status-{{overall_status}}">
                    <span class="label">{{#if (eq language "fr")}}Statut{{else}}Status{{/if}}</span>
                    <span class="value status">
                        {{#if (eq overall_status "paid")}}{{#if (eq language "fr")}}Payé{{else}}Paid{{/if}}{{/if}}
                        {{#if (eq overall_status "partial")}}{{#if (eq language "fr")}}Partiel{{else}}Partial{{/if}}{{/if}}
                        {{#if (eq overall_status "overdue")}}{{#if (eq language "fr")}}En Retard{{else}}Overdue{{/if}}{{/if}}
                        {{#if (eq overall_status "pending")}}{{#if (eq language "fr")}}En Attente{{else}}Pending{{/if}}{{/if}}
                    </span>
                </div>
            </div>
        </section>

        <!-- Properties Summary -->
        <section class="properties-section">
            <h3>{{#if (eq language "fr")}}Propriétés ({{property_count}}){{else}}Properties ({{property_count}}){{/if}}</h3>
            <table class="properties-table">
                <thead>
                    <tr>
                        <th>{{#if (eq language "fr")}}Code{{else}}Code{{/if}}</th>
                        <th>{{#if (eq language "fr")}}Propriété{{else}}Property{{/if}}</th>
                        <th>{{#if (eq language "fr")}}Centre Fiscal{{else}}Tax Center{{/if}}</th>
                        <th class="amount">{{#if (eq language "fr")}}Imposé{{else}}Assessed{{/if}}</th>
                        <th class="amount">{{#if (eq language "fr")}}Payé{{else}}Paid{{/if}}</th>
                        <th class="amount">{{#if (eq language "fr")}}Solde{{else}}Balance{{/if}}</th>
                        <th>{{#if (eq language "fr")}}Statut{{else}}Status{{/if}}</th>
                    </tr>
                </thead>
                <tbody>
                    {{#each properties}}
                    <tr>
                        <td>{{property_code}}</td>
                        <td>{{property_name}}</td>
                        <td>{{tax_center}}</td>
                        <td class="amount">{{assessed_amount}}</td>
                        <td class="amount">{{paid_amount}}</td>
                        <td class="amount">{{outstanding_amount}}</td>
                        <td><span class="status-badge status-{{status}}">{{status}}</span></td>
                    </tr>
                    {{/each}}
                </tbody>
            </table>
        </section>

        <!-- Installments -->
        {{#if installments}}
        <section class="installments-section">
            <h3>{{#if (eq language "fr")}}Échéances Trimestrielles{{else}}Quarterly Installments{{/if}}</h3>
            <table class="installments-table">
                <thead>
                    <tr>
                        <th>{{#if (eq language "fr")}}Propriété{{else}}Property{{/if}}</th>
                        <th>{{#if (eq language "fr")}}Trimestre{{else}}Quarter{{/if}}</th>
                        <th>{{#if (eq language "fr")}}Échéance{{else}}Due Date{{/if}}</th>
                        <th class="amount">{{#if (eq language "fr")}}Montant Dû{{else}}Amount Due{{/if}}</th>
                        <th class="amount">{{#if (eq language "fr")}}Payé{{else}}Paid{{/if}}</th>
                        <th class="amount">{{#if (eq language "fr")}}Solde{{else}}Balance{{/if}}</th>
                        <th>{{#if (eq language "fr")}}Statut{{else}}Status{{/if}}</th>
                    </tr>
                </thead>
                <tbody>
                    {{#each installments}}
                    <tr class="{{#if is_past_due}}past-due{{/if}}">
                        <td>{{property_code}}</td>
                        <td>{{quarter}}</td>
                        <td>{{due_date_str}}</td>
                        <td class="amount">{{amount_due}}</td>
                        <td class="amount">{{amount_paid}}</td>
                        <td class="amount">{{balance}}</td>
                        <td><span class="status-badge status-{{status}}">{{status}}</span></td>
                    </tr>
                    {{/each}}
                </tbody>
            </table>
        </section>
        {{/if}}

        <!-- Payment History -->
        {{#if payments}}
        <section class="payments-section">
            <h3>{{#if (eq language "fr")}}Historique des Paiements{{else}}Payment History{{/if}}</h3>
            <table class="payments-table">
                <thead>
                    <tr>
                        <th>{{#if (eq language "fr")}}Date{{else}}Date{{/if}}</th>
                        <th>{{#if (eq language "fr")}}Propriété{{else}}Property{{/if}}</th>
                        <th>{{#if (eq language "fr")}}Trimestre{{else}}Quarter{{/if}}</th>
                        <th class="amount">{{#if (eq language "fr")}}Montant{{else}}Amount{{/if}}</th>
                        <th>{{#if (eq language "fr")}}Méthode{{else}}Method{{/if}}</th>
                        <th>{{#if (eq language "fr")}}Référence{{else}}Reference{{/if}}</th>
                    </tr>
                </thead>
                <tbody>
                    {{#each payments}}
                    <tr>
                        <td>{{payment_date_str}}</td>
                        <td>{{property_code}}</td>
                        <td>{{quarter}}</td>
                        <td class="amount">{{amount}}</td>
                        <td>{{payment_method}}</td>
                        <td>{{reference}}</td>
                    </tr>
                    {{/each}}
                </tbody>
            </table>
        </section>
        {{/if}}

        <!-- Notes -->
        {{#if due_message}}
        <section class="notes-section">
            <div class="alert alert-warning">
                {{due_message}}
            </div>
        </section>
        {{/if}}

        {{#if thank_you}}
        <section class="thank-you-section">
            <p class="thank-you">{{thank_you}}</p>
        </section>
        {{/if}}

        <!-- Footer -->
        <footer class="footer">
            <p>{{#if (eq language "fr")}}Généré le{{else}}Generated on{{/if}} {{format_date generated_date "DD/MM/YYYY HH:mm"}} | {{agency_name}}</p>
            {{#if brand.footer_text}}
            <p>{{brand.footer_text}}</p>
            {{/if}}
        </footer>
    </div>
</body>
</html>',
    E'/* Tax Statement Styles */
:root {
    --primary-color: {{brand.primary_color|default:"#1e40af"}};
    --secondary-color: {{brand.secondary_color|default:"#64748b"}};
    --success-color: #16a34a;
    --warning-color: #ca8a04;
    --danger-color: #dc2626;
}

* {
    margin: 0;
    padding: 0;
    box-sizing: border-box;
}

body {
    font-family: "Helvetica Neue", Helvetica, Arial, sans-serif;
    font-size: 10pt;
    line-height: 1.4;
    color: #1f2937;
    background: white;
}

.statement {
    max-width: 210mm;
    margin: 0 auto;
    padding: 15mm;
}

/* Header */
.header {
    display: flex;
    justify-content: space-between;
    margin-bottom: 20px;
    padding-bottom: 15px;
    border-bottom: 2px solid var(--primary-color);
}

.agency-info {
    display: flex;
    align-items: flex-start;
    gap: 15px;
}

.logo {
    max-height: 60px;
    max-width: 120px;
}

.agency-details h1 {
    font-size: 16pt;
    color: var(--primary-color);
    margin-bottom: 5px;
}

.agency-details p {
    color: var(--secondary-color);
    font-size: 9pt;
}

.statement-info {
    text-align: right;
}

.statement-info h2 {
    font-size: 14pt;
    color: var(--primary-color);
    margin-bottom: 8px;
}

.statement-info p {
    font-size: 9pt;
    margin: 2px 0;
}

/* Sections */
section {
    margin-bottom: 20px;
}

section h3 {
    font-size: 11pt;
    color: var(--primary-color);
    margin-bottom: 10px;
    padding-bottom: 5px;
    border-bottom: 1px solid #e5e7eb;
}

/* Owner Section */
.owner-details {
    background: #f8fafc;
    padding: 12px;
    border-radius: 4px;
}

.owner-details p {
    margin: 4px 0;
}

/* Summary Section */
.summary-grid {
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    gap: 15px;
}

.summary-item {
    background: #f8fafc;
    padding: 12px;
    border-radius: 4px;
    text-align: center;
}

.summary-item .label {
    display: block;
    font-size: 9pt;
    color: var(--secondary-color);
    margin-bottom: 5px;
}

.summary-item .value {
    display: block;
    font-size: 14pt;
    font-weight: bold;
}

.summary-item .value.paid {
    color: var(--success-color);
}

.summary-item .value.outstanding {
    color: var(--danger-color);
}

.summary-item.status-paid {
    background: #dcfce7;
}

.summary-item.status-partial {
    background: #fef3c7;
}

.summary-item.status-overdue {
    background: #fee2e2;
}

/* Tables */
table {
    width: 100%;
    border-collapse: collapse;
    font-size: 9pt;
}

th, td {
    padding: 8px 10px;
    text-align: left;
    border-bottom: 1px solid #e5e7eb;
}

th {
    background: #f1f5f9;
    font-weight: 600;
    color: var(--secondary-color);
}

.amount {
    text-align: right;
    font-family: "Courier New", monospace;
}

tr.past-due {
    background: #fef2f2;
}

/* Status Badges */
.status-badge {
    display: inline-block;
    padding: 2px 8px;
    border-radius: 12px;
    font-size: 8pt;
    font-weight: 500;
}

.status-badge.status-paid {
    background: #dcfce7;
    color: #166534;
}

.status-badge.status-partial {
    background: #fef3c7;
    color: #92400e;
}

.status-badge.status-overdue {
    background: #fee2e2;
    color: #991b1b;
}

.status-badge.status-pending {
    background: #e0e7ff;
    color: #3730a3;
}

/* Alerts */
.alert {
    padding: 12px;
    border-radius: 4px;
    margin: 10px 0;
}

.alert-warning {
    background: #fef3c7;
    border-left: 4px solid #f59e0b;
    color: #92400e;
}

/* Thank You */
.thank-you {
    text-align: center;
    font-style: italic;
    color: var(--secondary-color);
    padding: 15px;
}

/* Footer */
.footer {
    margin-top: 30px;
    padding-top: 15px;
    border-top: 1px solid #e5e7eb;
    text-align: center;
    font-size: 8pt;
    color: var(--secondary-color);
}

/* Print Styles */
@media print {
    body {
        print-color-adjust: exact;
        -webkit-print-color-adjust: exact;
    }

    .statement {
        padding: 10mm;
    }

    .summary-grid {
        break-inside: avoid;
    }

    table {
        break-inside: auto;
    }

    tr {
        break-inside: avoid;
        break-after: auto;
    }
}',
    1,
    true,  -- is_default
    true,  -- is_active
    true,  -- is_system_template
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP,
    '00000000-0000-0000-0000-000000000001'  -- System user
)
ON CONFLICT (tenant_id, name) DO UPDATE SET
    html_template = EXCLUDED.html_template,
    css_content = EXCLUDED.css_content,
    updated_at = CURRENT_TIMESTAMP;

-- Insert initial version
INSERT INTO documents_management.template_versions (
    id,
    template_id,
    version_number,
    html_template,
    css_content,
    changelog,
    status,
    published_at,
    created_at,
    created_by
) VALUES (
    'b0000000-0000-0000-0000-000000000001',
    'a0000000-0000-0000-0000-000000000001',
    1,
    (SELECT html_template FROM documents_management.templates WHERE id = 'a0000000-0000-0000-0000-000000000001'),
    (SELECT css_content FROM documents_management.templates WHERE id = 'a0000000-0000-0000-0000-000000000001'),
    'Initial version of tax statement template',
    'published',
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP,
    '00000000-0000-0000-0000-000000000001'
)
ON CONFLICT (template_id, version_number) DO NOTHING;

-- Update template to reference the version
UPDATE documents_management.templates
SET version_number = 1
WHERE id = 'a0000000-0000-0000-0000-000000000001';

-- +goose StatementEnd

-- +goose Down

-- +goose StatementBegin
DELETE FROM documents_management.template_versions WHERE template_id = 'a0000000-0000-0000-0000-000000000001';
DELETE FROM documents_management.templates WHERE id = 'a0000000-0000-0000-0000-000000000001';
-- +goose StatementEnd
