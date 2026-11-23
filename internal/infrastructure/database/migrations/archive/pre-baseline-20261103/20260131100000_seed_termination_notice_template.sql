-- +goose Up

-- +goose StatementBegin

-- Migration: Seed Termination Notice Template
-- Date: 2026-01-31
-- Description: Creates default termination notice template for PDF generation

-- Insert the termination notice template (system template)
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
    'a0000000-0000-0000-0000-000000000002',
    NULL,  -- System template
    'Termination Notice - Default',
    'notice',
    'Default template for lease termination notices',
    E'<!DOCTYPE html>
<html lang="{{language}}">
<head>
    <meta charset="UTF-8">
    <title>{{title}}</title>
</head>
<body>
    <div class="document">
        <!-- Header -->
        <header class="header">
            <div class="agency-info">
                {{#if brand.logo_url}}
                <img src="{{brand.logo_url}}" alt="{{brand.company_name}}" class="logo">
                {{/if}}
                <div class="agency-details">
                    <h1>{{brand.company_name}}</h1>
                    {{#if brand.company_address}}<p>{{brand.company_address}}</p>{{/if}}
                    <p>{{#if brand.company_phone}}{{brand.company_phone}}{{/if}} {{#if brand.company_email}}| {{brand.company_email}}{{/if}}</p>
                </div>
            </div>
            <div class="document-info">
                <h2>{{#if (eq language "fr")}}AVIS DE RÉSILIATION DE BAIL{{else}}LEASE TERMINATION NOTICE{{/if}}</h2>
                <p><strong>{{#if (eq language "fr")}}Date{{else}}Date{{/if}}:</strong> {{format_date generated_at "DD/MM/YYYY"}}</p>
            </div>
        </header>

        <!-- Recipient -->
        <section class="recipient-section">
            <div class="recipient-details">
                <p><strong>{{#if (eq language "fr")}}À{{else}}To{{/if}}:</strong> {{tenantName}}</p>
                <p><strong>{{#if (eq language "fr")}}Propriété{{else}}Property{{/if}}:</strong> {{propertyAddress}}</p>
            </div>
        </section>

        <!-- Content -->
        <section class="content-section">
            <p>{{#if (eq language "fr")}}Cher(e) Locataire,{{else}}Dear Tenant,{{/if}}</p>
            
            <p>
                {{#if (eq language "fr")}}
                Cette lettre sert d''avis officiel que votre bail pour la propriété mentionnée ci-dessus sera résilié le <strong>{{format_date terminationDate "DD/MM/YYYY"}}</strong>.
                {{else}}
                This letter serves as official notice that your lease agreement for the above-mentioned property will be terminated on <strong>{{format_date terminationDate "DD/MM/YYYY"}}</strong>.
                {{/if}}
            </p>

            {{#if reason}}
            <p>
                <strong>{{#if (eq language "fr")}}Motif de la résiliation{{else}}Reason for termination{{/if}}:</strong><br>
                {{reason}}
            </p>
            {{/if}}

            {{#if noticeDays}}
            <p>
                {{#if (eq language "fr")}}
                Conformément à votre contrat de bail, vous êtes tenu de fournir un préavis de {{noticeDays}} jours avant la résiliation.
                {{else}}
                As per your lease agreement, a notice period of {{noticeDays}} days is required before termination.
                {{/if}}
            </p>
            {{/if}}

            {{#if securityDepositInfo}}
            <p>
                {{#if (eq language "fr")}}
                <strong>Dépôt de garantie:</strong> {{securityDepositInfo}}
                {{else}}
                <strong>Security Deposit:</strong> {{securityDepositInfo}}
                {{/if}}
            </p>
            {{/if}}

            <p>
                {{#if (eq language "fr")}}Veuillez vous assurer de:{{else}}Please ensure that you:{{/if}}
            </p>
            
            <ul>
                {{#if nextSteps}}
                    {{#each nextSteps}}
                    <li>{{this}}</li>
                    {{/each}}
                {{else}}
                    <li>{{#if (eq language "fr")}}Planifier une inspection de fin de bail{{else}}Schedule a move-out inspection{{/if}}</li>
                    <li>{{#if (eq language "fr")}}Rendre toutes les clés et cartes d''accès{{else}}Return all keys and access cards{{/if}}</li>
                    <li>{{#if (eq language "fr")}}Fournir une adresse de réexpédition{{else}}Provide forwarding address{{/if}}</li>
                    <li>{{#if (eq language "fr")}}Libérer les lieux de tous biens personnels{{else}}Clear all personal belongings{{/if}}</li>
                {{/if}}
            </ul>

            <p>
                {{#if (eq language "fr")}}
                Si vous avez des questions concernant cet avis, veuillez contacter notre bureau immédiatement.
                {{else}}
                If you have any questions regarding this notice, please contact our office immediately.
                {{/if}}
            </p>
        </section>

        <!-- Signature -->
        <section class="signature-section">
            <p>{{#if (eq language "fr")}}Cordialement,{{else}}Sincerely,{{/if}}</p>
            <br>
            <p><strong>{{brand.company_name}}</strong></p>
            <p>{{#if (eq language "fr")}}Équipe de Gestion Immobilière{{else}}Property Management Team{{/if}}</p>
        </section>

        <!-- Footer -->
        <footer class="footer">
            <p>{{#if (eq language "fr")}}Généré le{{else}}Generated on{{/if}} {{format_date generated_at "DD/MM/YYYY HH:mm"}} | {{brand.company_name}}</p>
            {{#if brand.footer_text}}
            <p>{{brand.footer_text}}</p>
            {{/if}}
        </footer>
    </div>
</body>
</html>',
    E'/* Termination Notice Styles */
:root {
    --primary-color: {{brand.primary_color|default:"#1e40af"}};
    --secondary-color: {{brand.secondary_color|default:"#64748b"}};
}

* {
    margin: 0;
    padding: 0;
    box-sizing: border-box;
}

body {
    font-family: "Helvetica Neue", Helvetica, Arial, sans-serif;
    font-size: 11pt;
    line-height: 1.5;
    color: #1f2937;
    background: white;
}

.document {
    max-width: 210mm;
    margin: 0 auto;
    padding: 20mm;
}

/* Header */
.header {
    display: flex;
    justify-content: space-between;
    margin-bottom: 40px;
    padding-bottom: 20px;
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
    font-size: 14pt;
    color: var(--primary-color);
    margin-bottom: 5px;
}

.agency-details p {
    color: var(--secondary-color);
    font-size: 9pt;
}

.document-info {
    text-align: right;
}

.document-info h2 {
    font-size: 16pt;
    color: var(--primary-color);
    margin-bottom: 8px;
    text-transform: uppercase;
}

.document-info p {
    font-size: 10pt;
}

/* Content */
section {
    margin-bottom: 25px;
}

.recipient-section {
    margin-bottom: 30px;
}

.recipient-details p {
    margin-bottom: 5px;
}

.content-section p {
    margin-bottom: 15px;
    text-align: justify;
}

ul {
    margin-left: 20px;
    margin-bottom: 20px;
}

li {
    margin-bottom: 5px;
}

/* Signature */
.signature-section {
    margin-top: 50px;
}

/* Footer */
.footer {
    margin-top: 50px;
    padding-top: 15px;
    border-top: 1px solid #e5e7eb;
    text-align: center;
    font-size: 8pt;
    color: var(--secondary-color);
}

@media print {
    body {
        print-color-adjust: exact;
        -webkit-print-color-adjust: exact;
    }
    .document {
        padding: 0;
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
    'b0000000-0000-0000-0000-000000000002',
    'a0000000-0000-0000-0000-000000000002',
    1,
    (SELECT html_template FROM documents_management.templates WHERE id = 'a0000000-0000-0000-0000-000000000002'),
    (SELECT css_content FROM documents_management.templates WHERE id = 'a0000000-0000-0000-0000-000000000002'),
    'Initial version of termination notice template',
    'published',
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP,
    '00000000-0000-0000-0000-000000000001'
)
ON CONFLICT (template_id, version_number) DO NOTHING;

-- Update template to reference the version
UPDATE documents_management.templates
SET version_number = 1
WHERE id = 'a0000000-0000-0000-0000-000000000002';

-- +goose StatementEnd

-- +goose Down

-- +goose StatementBegin
DELETE FROM documents_management.template_versions WHERE template_id = 'a0000000-0000-0000-0000-000000000002';
DELETE FROM documents_management.templates WHERE id = 'a0000000-0000-0000-0000-000000000002';
-- +goose StatementEnd
